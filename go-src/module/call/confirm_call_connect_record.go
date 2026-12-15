package call

import (
	"context"
	"sync"
	"time"

	"xr-game-server/dao/liveroomdao"
	"xr-game-server/entity/call"
)

var callConnectSuccessRecorded sync.Map // orderId -> struct{}, 单笔订单只记一次成功接通

// tryRecordVideoCallConnectSuccess 双方均已 confirmCall 时记接通(不依赖扣费是否成功)
func tryRecordVideoCallConnectSuccess(ctx context.Context, order *entity.CallOrder, at time.Time) {
	if order == nil || order.CallType != entity.CallOrderTypeVideo {
		return
	}
	if order.AnswerConfirmCount() < callAnswerConfirmChargeThreshold {
		return
	}
	if _, loaded := callConnectSuccessRecorded.LoadOrStore(order.ID, struct{}{}); loaded {
		return
	}
	if at.IsZero() {
		at = time.Now()
	}
	pubCall1v1ConnectSuccessTracking(ctx, order, at)
	if anchorId, _, ok := resolveRoomCallPartyIds(order.CallerId, order.ReceiverId); ok {
		liveroomdao.AddOneToOneRoomCallCount(anchorId)
		liveroomdao.MirrorDailyAnchorVideoCallConnectCount(anchorId, at, 1)
	}
}