package liveroomdao

import (
	"time"

	"xr-game-server/entity/live"
)

// MirrorDailyAnchorVideoCallConnectCount 同步视频通话成功接通次数到主播每日流水
func MirrorDailyAnchorVideoCallConnectCount(roomId uint64, at time.Time, n uint64) {
	if n == 0 {
		return
	}
	withDailyAnchorEffectiveLive(roomId, at, func(row *entity.DailyAnchorEffectiveLive) {
		row.AddTotalVideoCallConnectCount(n)
	})
}