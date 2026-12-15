package liveroom

import (
	"sync"
	"time"

	"xr-game-server/core/event"
	"xr-game-server/core/push"
	"xr-game-server/dao/liveroomdao"
	"xr-game-server/dao/userinfodao"
	liveentity "xr-game-server/entity/live"
	userentity "xr-game-server/entity/user"
)

var anchorWsOnlineSince sync.Map // userId -> time.Time 本次 WS 在线起点

func initAnchorWsOnlineDuration() {
	event.Sub(event.Online, onAnchorWsOnlineEvent)
	event.Sub(event.Offline, onAnchorWsOfflineEvent)
	event.Sub(event.PrepareRestart, func(any) {
		// 热重启：先落盘当前段在线时长，再从当前时刻续计，避免旧进程断连前丢失尾段
		settleAllAnchorWsOnlineSessionsForRestart(time.Now())
	})
	event.Sub(event.HotStart, func(any) {
		bootstrapAnchorWsOnlineSessions()
	})
	event.Sub(event.ColdStart, func(any) {
		bootstrapAnchorWsOnlineSessions()
	})
}

func onAnchorWsOnlineEvent(val any) {
	data, ok := val.(*event.OnlineData)
	if !ok || data == nil || data.RoleId == 0 {
		return
	}
	userId := data.RoleId
	if !isAnchorWsOnlineStatUser(userId) {
		return
	}
	start := time.Now()
	if since, ok := push.OnlineSince(userId); ok {
		start = since
	}
	if prev, loaded := anchorWsOnlineSince.Load(userId); loaded {
		if prevAt, ok := prev.(time.Time); ok && prevAt.Before(start) {
			settleAnchorWsOnlineSession(userId, start, false)
		}
	}
	anchorWsOnlineSince.Store(userId, start)
}

func onAnchorWsOfflineEvent(val any) {
	data, ok := val.(*event.OfflineData)
	if !ok || data == nil || data.RoleId == 0 {
		return
	}
	settleAnchorWsOnlineSession(data.RoleId, time.Now(), false)
}

func bootstrapAnchorWsOnlineSessions() {
	now := time.Now()
	for _, userId := range push.OnlineUserIds() {
		if !isAnchorWsOnlineStatUser(userId) {
			continue
		}
		start := now
		if since, ok := push.OnlineSince(userId); ok {
			start = since
		}
		anchorWsOnlineSince.LoadOrStore(userId, start)
	}
}

func settleAllAnchorWsOnlineSessionsForRestart(end time.Time) {
	anchorWsOnlineSince.Range(func(key, _ any) bool {
		userId, ok := key.(uint64)
		if ok && userId > 0 {
			settleAnchorWsOnlineSession(userId, end, true)
		}
		return true
	})
}

// settleAnchorWsOnlineSession 主播 WS 离线时结算在线时长；keepSession 用于热重启落盘后续计同一条连接
func settleAnchorWsOnlineSession(userId uint64, end time.Time, keepSession ...bool) {
	retain := len(keepSession) > 0 && keepSession[0]
	var start time.Time
	if retain {
		raw, ok := anchorWsOnlineSince.Load(userId)
		if !ok {
			return
		}
		var okTime bool
		start, okTime = raw.(time.Time)
		if !okTime {
			return
		}
	} else {
		raw, ok := anchorWsOnlineSince.LoadAndDelete(userId)
		if !ok {
			return
		}
		var okTime bool
		start, okTime = raw.(time.Time)
		if !okTime {
			return
		}
	}
	if !end.After(start) {
		if !retain {
			return
		}
		anchorWsOnlineSince.Store(userId, end)
		return
	}
	if !isAnchorWsOnlineStatUser(userId) {
		if !retain {
			return
		}
		anchorWsOnlineSince.Delete(userId)
		return
	}
	mirrorAnchorWsOnlineDuration(userId, start, end)
	if retain {
		anchorWsOnlineSince.Store(userId, end)
	}
}

func mirrorAnchorWsOnlineDuration(anchorId uint64, start, end time.Time) {
	forEachDayDurationSlice(start, end, func(liveDate string, sec float64) {
		liveroomdao.MirrorDailyAnchorWsOnlineDuration(anchorId, liveDate, sec)
	})
}

func forEachDayDurationSlice(start, end time.Time, apply func(liveDate string, sec float64)) {
	if apply == nil || !end.After(start) {
		return
	}
	cur := start
	for cur.Before(end) {
		nextDay := startOfNextLocalDay(cur)
		sliceEnd := end
		if nextDay.Before(end) {
			sliceEnd = nextDay
		}
		sec := sliceEnd.Sub(cur).Seconds()
		if sec > 0 {
			apply(liveentity.FormatDailyAnchorEffectiveLiveDate(cur), sec)
		}
		cur = sliceEnd
	}
}

func startOfNextLocalDay(t time.Time) time.Time {
	loc := t.Location()
	y, m, d := t.Date()
	return time.Date(y, m, d+1, 0, 0, 0, 0, loc)
}

func isAnchorWsOnlineStatUser(userId uint64) bool {
	if userId == 0 {
		return false
	}
	info := userinfodao.GetUserInfoFromMemory(userId)
	if info == nil {
		info = userinfodao.FindUserInfoByUserId(userId)
	}
	if info == nil {
		return false
	}
	if userentity.UserTypeExcludedFromStat(info.UserType) {
		return false
	}
	return userentity.UserTypeIsAnchor(info.UserType)
}