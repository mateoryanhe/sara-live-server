package liveroomdao

import (
	"time"

	"xr-game-server/entity/live"
)

// MirrorDailyAnchorWorkOnlineDuration 工作状态且 WebSocket 在线时，累加当日在线时间(秒)到 total_ws_online_duration。
func MirrorDailyAnchorWorkOnlineDuration(roomId uint64, at time.Time, sec float64) {
	if sec <= 0 {
		return
	}
	withDailyAnchorEffectiveLive(roomId, at, func(row *entity.DailyAnchorEffectiveLive) {
		row.AddTotalWsOnlineDuration(sec)
	})
}