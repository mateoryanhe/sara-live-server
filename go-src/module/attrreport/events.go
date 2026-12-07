package attrreport

import (
	"context"
	"strings"
	"time"

	"github.com/gogf/gf/v2/os/gctx"
	"xr-game-server/core/event"
	"xr-game-server/core/xrpool"
	"xr-game-server/dao/rechargeorderdao"
	"xr-game-server/dao/userinfodao"
	rechargeentity "xr-game-server/entity/recharge"
	"xr-game-server/gameevent"
)

func initEvents() {
	event.Sub(gameevent.RegisterEvent, onRegisterEvent)
	event.Sub(gameevent.RechargeGoldArrivedEvent, onRechargeGoldArrivedEvent)
	event.Sub(gameevent.RechargeOrderPayTimeoutEvent, onRechargeOrderPayTimeoutEvent)
}

// onRegisterEvent 仅写入 user_register_url_attrs; CompleteRegistration 只由 submitRegisterClientIps(含 ipv4/ipv6) 触发.
func onRegisterEvent(data any) {
	val, ok := data.(*gameevent.RegisterEventData)
	if !ok || val == nil || val.UserId == 0 {
		return
	}
	userId := val.UserId
	typ, ch, tjUserId := "", "", ""
	if val.HasRegisterUrlAttr {
		typ = val.RegisterUrlAttrType
		ch = val.RegisterUrlAttrCh
		tjUserId = val.RegisterUrlAttrTjUserId
	}
	acceptLanguage := strings.TrimSpace(val.Attribution.AcceptLanguage)

	xrpool.AddWithRecover(gctx.New(), func(ctx context.Context) {
		_ = ctx
		if typ != "" || ch != "" || tjUserId != "" {
			userinfodao.SaveRegisterUrlAttr(userId, typ, ch, tjUserId, acceptLanguage)
		}
	})
}

// onRechargeGoldArrivedEvent 充值到账上报 TJ: 首充 Purchase,非首充 Recharge; type 非空才打.
// 注册事件未成功上报过时,先补打 CompleteRegistration.
func onRechargeGoldArrivedEvent(data any) {
	val, ok := data.(*gameevent.RechargeGoldArrivedEventData)
	if !ok || val == nil || val.Order == nil || val.Order.UserId == 0 {
		return
	}
	// 排除币商 / 白名单虚拟美金
	if val.Kind == gameevent.UsdIncomeKindCoinMerchant || val.Kind == gameevent.UsdIncomeKindWhitelist {
		return
	}
	order := val.Order
	eventName := tjRechargeArrivedEventName(val.IsAccountFirst)
	paidAt := order.PaidAt
	if paidAt.IsZero() {
		paidAt = time.Now()
	}
	xrpool.AddWithRecover(gctx.New(), func(ctx context.Context) {
		postTJAcceptForRechargeOrder(ctx, order, eventName, paidAt)
	})
}

// onRechargeOrderPayTimeoutEvent 待支付超时取消后上报 InitiateCheckout.
// 注册事件未成功上报过时,先补打 CompleteRegistration.
func onRechargeOrderPayTimeoutEvent(data any) {
	val, ok := data.(*gameevent.RechargeOrderPayTimeoutEventData)
	if !ok || val == nil || val.OrderId == 0 {
		return
	}
	orderId := val.OrderId
	xrpool.AddWithRecover(gctx.New(), func(ctx context.Context) {
		order := rechargeorderdao.GetById(orderId)
		if order == nil || order.Status != rechargeentity.RechargeOrderStatusCancelled {
			return
		}
		eventAt := order.UpdatedAt
		if eventAt.IsZero() {
			eventAt = time.Now()
		}
		postTJAcceptForRechargeOrder(ctx, order, EventNameInitiateCheckout, eventAt)
	})
}
