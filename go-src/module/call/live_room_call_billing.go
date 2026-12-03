package call

import (
	"strconv"
	"time"

	"github.com/gogf/gf/v2/os/gctx"
	"xr-game-server/constants/currency"
	"xr-game-server/constants/liverevenue"
	"xr-game-server/core/math"
	"xr-game-server/dao/liveroomdao"
	callentity "xr-game-server/entity/call"
	liveentity "xr-game-server/entity/live"
	"xr-game-server/module/livecfg"
	"xr-game-server/module/liveroom"
	"xr-game-server/module/wallet"
)

// callDiamondBillingPartyIds 从订单保存的付费者确定主播与付费用户。
// payer_id=0 仅用于兼容字段上线前尚未结束的旧订单。
func callDiamondBillingPartyIds(order *callentity.CallOrder) (anchorId, payerId uint64, billable bool) {
	if order == nil {
		return 0, 0, false
	}
	switch order.Source {
	case callentity.CallOrderSourceLiveRoom:
		if order.CallerId == 0 || order.ReceiverId == 0 {
			return 0, 0, false
		}
		payerId = order.PayerId
		if payerId == 0 {
			payerId = order.CallerId
		}
		if payerId != order.CallerId {
			return 0, 0, false
		}
		return order.ReceiverId, payerId, true
	case callentity.CallOrderSourceOneToOneRoom:
		payerId = order.PayerId
		if payerId == 0 {
			resolvedAnchorId, resolvedPayerId, ok := resolveRoomCallPartyIds(order.CallerId, order.ReceiverId)
			if !ok {
				return 0, 0, false
			}
			return resolvedAnchorId, resolvedPayerId, true
		}
		switch payerId {
		case order.CallerId:
			anchorId = order.ReceiverId
		case order.ReceiverId:
			anchorId = order.CallerId
		default:
			return 0, 0, false
		}
		return anchorId, payerId, anchorId > 0
	case callentity.CallOrderSourcePrivateMessage:
		if order.CallerId == 0 || order.ReceiverId == 0 {
			return 0, 0, false
		}
		payerId = order.PayerId
		if payerId == 0 {
			payerId = order.CallerId
		}
		if payerId != order.CallerId && payerId != order.ReceiverId {
			return 0, 0, false
		}
		if payerId == order.CallerId {
			anchorId = order.ReceiverId
		} else {
			anchorId = order.CallerId
		}
		return anchorId, payerId, true
	default:
		return 0, 0, false
	}
}

func callDiamondBillingUserId(order *callentity.CallOrder) (uint64, bool) {
	if order == nil {
		return 0, false
	}
	_, payerId, billable := callDiamondBillingPartyIds(order)
	return payerId, billable
}

func liveRoomCallTicketPrice(_ *callentity.CallOrder, _ bool) float64 {
	// source=1 与 source=3 一致：直播间视频通话不扣门票(仅按分钟计费 + 每日免费秒数)。
	return 0
}

// checkLiveRoomCallDiamondOnAccept 接通时按来源校验付费用户是否可支付门票与首分钟费用。
func checkLiveRoomCallDiamondOnAccept(order *callentity.CallOrder) error {
	if canSkipOneToOneDiamondPrecheckForOrder(order) {
		return nil
	}
	payerId, billable := callDiamondBillingUserId(order)
	if !billable {
		return nil
	}

	requiredDiamond := order.PricePerMinute
	requiredDiamond = math.AddFloat64(requiredDiamond, liveRoomCallTicketPrice(order, livecfg.IsVideoCallTicketEnabled()))
	if requiredDiamond <= 0 {
		return nil
	}
	return wallet.CanPayWithGoldExchange(payerId, requiredDiamond)
}

// chargeLiveRoomCallOnAccept 双方确认接通后扣费。
// source=1/3：每日免费秒数(配置)内不扣费；否则扣首分钟；不扣门票。
func chargeLiveRoomCallOnAccept(order *callentity.CallOrder, now time.Time) error {
	if order == nil {
		return nil
	}
	anchorId, payerId, billable := callDiamondBillingPartyIds(order)
	if !billable {
		return nil
	}

	liveRecordId, _ := strconv.ParseUint(order.Params, 10, 64)
	if tryApplyOneToOneDailyFreeOnAccept(order, anchorId, payerId, now) {
		order.SetTotalCost(0)
		return nil
	}
	var totalCost float64
	ticketPrice := liveRoomCallTicketPrice(order, livecfg.IsVideoCallTicketEnabled())

	if ticketPrice > 0 {
		if _, err := wallet.DiamondSubWithGoldExchangeWithoutFlow(payerId, ticketPrice, currency.ReasonLiveRoomVideoCallTicket); err != nil {
			return err
		}
		totalCost = math.AddFloat64(totalCost, ticketPrice)
		rememberCallBillingCharge(order.ID, anchorId, payerId, liveRecordId, ticketPrice, 0, true)
		recordLiveRoomCallRevenue(anchorId, liveRecordId, ticketPrice, liverevenue.LiveRoomVideoCallTicket)
	}

	if order.PricePerMinute > 0 {
		if _, err := wallet.DiamondSubWithGoldExchangeWithoutFlow(payerId, order.PricePerMinute, currency.ReasonLiveRoomVideoCallBilling); err != nil {
			return err
		}
		totalCost = math.AddFloat64(totalCost, order.PricePerMinute)
		rememberCallBillingCharge(order.ID, anchorId, payerId, liveRecordId, order.PricePerMinute, order.PricePerMinute, false)
		recordLiveRoomCallRevenue(anchorId, liveRecordId, order.PricePerMinute, liverevenue.LiveRoomVideoCallBilling)
		order.AddBillingDuration(1)
		nextCharge := now.Add(time.Minute)
		order.SetChargeTime(&nextCharge)
		pubCall1v1BillingSuccessTracking(gctx.New(), order, now)
	}

	order.SetTotalCost(totalCost)
	return nil
}

// chargeLiveRoomCallBillingIfDue 通话按来源进行分钟续费(心跳触发,加锁避免双方重复扣费)
func chargeLiveRoomCallBillingIfDue(order *callentity.CallOrder, now time.Time) error {
	if order == nil {
		return nil
	}
	anchorId, payerId, billable := callDiamondBillingPartyIds(order)
	if !billable {
		return nil
	}
	if !order.IsCallStarted() || order.PricePerMinute <= 0 {
		return nil
	}
	if order.ChargeTime == nil || now.Before(*order.ChargeTime) {
		return nil
	}

	liveRecordId, _ := strconv.ParseUint(order.Params, 10, 64)
	if _, err := wallet.DiamondSubWithGoldExchangeWithoutFlow(payerId, order.PricePerMinute, currency.ReasonLiveRoomVideoCallBilling); err != nil {
		return err
	}
	rememberCallBillingCharge(order.ID, anchorId, payerId, liveRecordId, order.PricePerMinute, order.PricePerMinute, false)
	recordLiveRoomCallRevenue(anchorId, liveRecordId, order.PricePerMinute, liverevenue.LiveRoomVideoCallBilling)
	order.SetTotalCost(math.AddFloat64(order.TotalCost, order.PricePerMinute))
	order.AddBillingDuration(1)
	nextCharge := now.Add(time.Minute)
	order.SetChargeTime(&nextCharge)
	pubCall1v1BillingSuccessTracking(gctx.New(), order, now)
	return nil
}

func recordLiveRoomCallRevenue(roomId, liveRecordId uint64, amount float64, revenueType liverevenue.Type) {
	applyLiveRoomCallRevenue(roomId, liveRecordId, amount, revenueType)
}

func applyLiveRoomCallRevenue(roomId, liveRecordId uint64, amount float64, revenueType liverevenue.Type) {
	if amount <= 0 || roomId == 0 {
		return
	}

	room := liveroomdao.GetRoomById(roomId)
	if room == nil {
		return
	}
	ticket := revenueType == liverevenue.LiveRoomVideoCallTicket
	billing := revenueType == liverevenue.LiveRoomVideoCallBilling
	if !ticket && !billing {
		return
	}
	if liveRecordId > 0 {
		if liveRecord := liveroomdao.GetLiveRecordById(liveRecordId); liveRecord != nil {
			liveRecord.ApplyVideoCallIncomeDelta(amount, ticket, billing)
			liveroomdao.PublishLiveRecord(liveRecord)
		}
	}
	applyRoomCallRevenueDelta(room, amount, ticket, billing)

	if liveRecordId > 0 {
		liveroom.NotifyLiveRecordTotalIncome(room)
	}
}

func reverseLiveRoomCallBillingIncome(anchorId, liveRecordId uint64, refundAmount float64) {
	if anchorId == 0 || refundAmount <= 0 {
		return
	}
	room := liveroomdao.GetRoomById(anchorId)
	if room == nil {
		return
	}
	if liveRecordId > 0 {
		if liveRecord := liveroomdao.GetLiveRecordById(liveRecordId); liveRecord != nil {
			liveRecord.ApplyVideoCallIncomeDelta(-refundAmount, false, true)
			liveroomdao.PublishLiveRecord(liveRecord)
		}
	}
	applyRoomCallRevenueDelta(room, -refundAmount, false, true)
	if liveRecordId > 0 {
		liveroom.NotifyLiveRecordTotalIncome(room)
	}
}

// refundPersistedCallBillingLog 流水已经入库时,从合并后的收益流水里扣回这一分钟.
func refundPersistedCallBillingLog(orderId, payerId uint64, refundAmount float64) {
	if orderId == 0 || payerId == 0 || refundAmount <= 0 {
		return
	}
	log := latestFlushedCallBillingRevenueLog(orderId)
	if log == nil {
		log = liveroomdao.FindLatestUnrefundedVideoCallBillingLog(orderId, payerId)
	}
	if log == nil {
		return
	}
	remain := math.SubFloat64(log.TotalAmount, refundAmount)
	if remain <= 0 {
		log.SetStatus(liveentity.LiveRevenueLogStatusRefunded)
	} else {
		log.SetTotalAmount(remain)
		if log.Count > 1 {
			log.SetCount(log.Count - 1)
		}
	}
	liveroomdao.PublishRevenueLog(log)
}

func applyRoomCallRevenueDelta(room *liveentity.LiveRoom, amount float64, ticket, billing bool) {
	unsettled := liveroomdao.GetLiveRoomIncomeUnsettled(room.ID)
	total := liveroomdao.GetLiveRoomIncomeTotal(room.ID)
	if unsettled == nil || total == nil {
		return
	}
	liveentity.ApplyVideoCallIncomeDelta(liveentity.TbLiveRoomIncomeUnsettled, unsettled.ID, &unsettled.LiveRoomIncomeAmounts, &unsettled.UpdatedAt, amount, ticket, billing)
	liveentity.ApplyVideoCallIncomeDelta(liveentity.TbLiveRoomIncomeTotal, total.ID, &total.LiveRoomIncomeAmounts, &total.UpdatedAt, amount, ticket, billing)
	liveroomdao.MirrorGuildVideoCallIncomeDelta(room.ID, amount, ticket, billing)
	liveroomdao.MirrorDailyAnchorVideoCallIncomeDelta(room.ID, time.Now(), amount, ticket, billing)
}

const callBillingRefundGrace = 30 * time.Second

// refundLiveRoomCallLastMinuteIfNeeded 结束通话时,若未超过ChargeTime 30秒则退回最后一次分钟扣费
func refundLiveRoomCallLastMinuteIfNeeded(order *callentity.CallOrder, endTime time.Time) error {
	if order == nil {
		return nil
	}
	anchorId, payerId, billable := callDiamondBillingPartyIds(order)
	if !billable {
		return nil
	}
	if order.ChargeTime == nil || order.PricePerMinute <= 0 || order.BillingDuration == 0 {
		return nil
	}
	if endTime.Add(callBillingRefundGrace).After(*order.ChargeTime) {
		return nil
	}

	refundAmount := order.PricePerMinute
	liveRecordId, _ := strconv.ParseUint(order.Params, 10, 64)
	if consumePendingBillingMinute(order.ID, refundAmount) {
		if _, err := wallet.DiamondAddWithoutFlow(payerId, refundAmount, currency.ReasonRefund); err != nil {
			restorePendingBillingMinute(order.ID, anchorId, payerId, liveRecordId, refundAmount, order.PricePerMinute)
			return err
		}
		reverseLiveRoomCallBillingIncome(anchorId, liveRecordId, refundAmount)
	} else {
		if _, err := wallet.DiamondAdd(payerId, refundAmount, currency.ReasonRefund); err != nil {
			return err
		}
		refundPersistedCallBillingLog(order.ID, payerId, refundAmount)
		reverseLiveRoomCallBillingIncome(anchorId, liveRecordId, refundAmount)
	}

	order.SetTotalCost(math.SubFloat64(order.TotalCost, refundAmount))
	order.SubBillingDuration(1)
	return nil
}
