package gameevent

import "xr-game-server/core/event"

const (
	// RechargeOrderPayTimeoutEvent 待支付订单超时取消(30min 未付款).
	RechargeOrderPayTimeoutEvent event.Type = "RechargeOrderPayTimeoutEvent"
)

// RechargeOrderPayTimeoutEventData 充值超时取消事件载荷.
type RechargeOrderPayTimeoutEventData struct {
	OrderId uint64
}

func NewRechargeOrderPayTimeoutEventData(orderId uint64) *RechargeOrderPayTimeoutEventData {
	return &RechargeOrderPayTimeoutEventData{OrderId: orderId}
}