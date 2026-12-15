package liveroomdao

// MirrorDailyAnchorWsOnlineDuration 同步 WebSocket 在线时长到主播每日流水(秒)
func MirrorDailyAnchorWsOnlineDuration(roomId uint64, liveDate string, sec float64) {
	if roomId == 0 || liveDate == "" || sec <= 0 {
		return
	}
	row := GetDailyAnchorEffectiveLive(liveDate, roomId)
	if row == nil {
		return
	}
	row.AddTotalWsOnlineDuration(sec)
}