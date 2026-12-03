package call

import (
	"sync"

	"xr-game-server/constants/currency"
	"xr-game-server/constants/liverevenue"
	"xr-game-server/core/event"
	"xr-game-server/core/hotrestart"
	"xr-game-server/core/math"
	"xr-game-server/dao/userinfodao"
	liveentity "xr-game-server/entity/live"
	"xr-game-server/gameevent"
)

// pendingCallBillingLog 一通通话尚未落库的扣费流水与主播收益流水.
// 通话结束或关机时合并成一条货币流水、一条收益流水.
type pendingCallBillingLog struct {
	orderId       uint64
	anchorId      uint64
	payerId       uint64
	liveRecordId  uint64
	unitPrice     float64
	minutes       int
	billingAmount float64
	ticketAmount  float64
}

var (
	callBillingLogMu            sync.Mutex
	callBillingLogs             = map[uint64]*pendingCallBillingLog{}
	latestCallBillingRevenueLog sync.Map
)

func initCallBillingLogFlush() {
	hotrestart.RegisterCallBillingLogFlush(flushAllPendingCallBillingLogs)
	event.Sub(event.PrepareRestart, func(any) {
		flushAllPendingCallBillingLogs()
	})
}

func rememberCallBillingCharge(orderId, anchorId, payerId, liveRecordId uint64, amount, unitPrice float64, ticket bool) {
	if orderId == 0 || payerId == 0 || amount <= 0 {
		return
	}
	callBillingLogMu.Lock()
	defer callBillingLogMu.Unlock()
	item := callBillingLogs[orderId]
	if item == nil {
		item = &pendingCallBillingLog{orderId: orderId}
		callBillingLogs[orderId] = item
	}
	item.anchorId = anchorId
	item.payerId = payerId
	item.liveRecordId = liveRecordId
	if ticket {
		item.ticketAmount = math.AddFloat64(item.ticketAmount, amount)
		return
	}
	item.unitPrice = unitPrice
	item.billingAmount = math.AddFloat64(item.billingAmount, amount)
	item.minutes++
}

// consumePendingBillingMinute 从内存流水扣回最后一分钟.尚未落库时返回 true.
func consumePendingBillingMinute(orderId uint64, amount float64) bool {
	if orderId == 0 || amount <= 0 {
		return false
	}
	callBillingLogMu.Lock()
	defer callBillingLogMu.Unlock()
	item := callBillingLogs[orderId]
	if item == nil || item.billingAmount+0.000001 < amount {
		return false
	}
	item.billingAmount = math.SubFloat64(item.billingAmount, amount)
	if item.minutes > 0 {
		item.minutes--
	}
	if item.billingAmount <= 0 && item.ticketAmount <= 0 {
		delete(callBillingLogs, orderId)
	}
	return true
}

func restorePendingBillingMinute(orderId, anchorId, payerId, liveRecordId uint64, amount, unitPrice float64) {
	rememberCallBillingCharge(orderId, anchorId, payerId, liveRecordId, amount, unitPrice, false)
}

// settleCallBillingLog 通话结束时把这一单的内存流水刷进入库队列.
func settleCallBillingLog(orderId uint64) {
	if orderId == 0 {
		return
	}
	callBillingLogMu.Lock()
	item := callBillingLogs[orderId]
	delete(callBillingLogs, orderId)
	callBillingLogMu.Unlock()
	writePendingCallBillingLog(item)
	latestCallBillingRevenueLog.Delete(orderId)
}

// flushAllPendingCallBillingLogs 关机/热重启时把全部未结束通话的流水刷进入库队列.
func flushAllPendingCallBillingLogs() {
	callBillingLogMu.Lock()
	pending := callBillingLogs
	callBillingLogs = map[uint64]*pendingCallBillingLog{}
	callBillingLogMu.Unlock()
	for _, item := range pending {
		writePendingCallBillingLog(item)
	}
}

func writePendingCallBillingLog(item *pendingCallBillingLog) {
	if item == nil || item.payerId == 0 {
		return
	}
	if item.billingAmount <= 0 && item.ticketAmount <= 0 {
		return
	}
	info := userinfodao.GetUserInfoByUserId(item.payerId)
	after := info.Diamond
	billingBefore := math.AddFloat64(after, item.billingAmount)
	if item.ticketAmount > 0 {
		ticketBefore := math.AddFloat64(billingBefore, item.ticketAmount)
		publishDiamondSubFlow(item.payerId, item.ticketAmount, ticketBefore, billingBefore, currency.ReasonLiveRoomVideoCallTicket)
		writeCallRevenueLog(item, item.ticketAmount, 0, 0, liverevenue.LiveRoomVideoCallTicket)
	}
	if item.billingAmount > 0 {
		publishDiamondSubFlow(item.payerId, item.billingAmount, billingBefore, after, currency.ReasonLiveRoomVideoCallBilling)
		minutes := item.minutes
		if minutes <= 0 {
			minutes = 1
		}
		writeCallRevenueLog(item, item.billingAmount, minutes, item.unitPrice, liverevenue.LiveRoomVideoCallBilling)
	}
}

func publishDiamondSubFlow(userId uint64, amount, before, after float64, reason currency.Reason) {
	event.Pub(gameevent.CurrencyChangeEvent, gameevent.NewCurrencyChangeEventData(
		userId, gameevent.CurrencyTypeDiamond, gameevent.CurrencyActionSub,
		amount, before, after, reason,
	))
}

func writeCallRevenueLog(item *pendingCallBillingLog, amount float64, count int, unitPrice float64, revenueType liverevenue.Type) {
	if item.anchorId == 0 || amount <= 0 {
		return
	}
	row := liveentity.NewLiveRevenueLogRecord(item.anchorId, item.liveRecordId, item.payerId, item.orderId, count, unitPrice, amount, uint8(revenueType))
	if revenueType == liverevenue.LiveRoomVideoCallBilling {
		latestCallBillingRevenueLog.Store(item.orderId, row)
	}
	event.Pub(gameevent.RevenueEventEvent, row)
}

func latestFlushedCallBillingRevenueLog(orderId uint64) *liveentity.LiveRevenueLog {
	v, ok := latestCallBillingRevenueLog.Load(orderId)
	if !ok || v == nil {
		return nil
	}
	log, _ := v.(*liveentity.LiveRevenueLog)
	return log
}
