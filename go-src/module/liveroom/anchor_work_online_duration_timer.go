package liveroom

import (
	"context"
	"sync"
	"time"

	"github.com/gogf/gf/v2/os/gctx"
	"xr-game-server/constants/anchorworkstatus"
	"xr-game-server/core/push"
	"xr-game-server/core/xrtimer"
	"xr-game-server/dao/liveroomdao"
	"xr-game-server/dao/userinfodao"
	userentity "xr-game-server/entity/user"
)

const (
	anchorWorkOnlineDurationTick   = 10 * time.Second
	anchorWorkWsOfflineAutoOffline = 5 * time.Minute
)

// workingAnchorWsOfflineSince 上架且工作中、连续 WS 不在线的起点
var workingAnchorWsOfflineSince sync.Map // anchorId -> time.Time

func initAnchorWorkOnlineDurationTimer() {
	xrtimer.AddSingleton(gctx.New(), anchorWorkOnlineDurationTick, tickAnchorWorkOnlineDuration)
}

func tickAnchorWorkOnlineDuration(ctx context.Context) {
	_ = ctx
	now := time.Now()
	sec := anchorWorkOnlineDurationTick.Seconds()
	workingOnShelf := make(map[uint64]struct{}, 32)
	for _, row := range liveroomdao.GetAllOneToOneRooms() {
		if row == nil || row.ID == 0 || row.AnchorWorkStatus != anchorworkstatus.Working {
			continue
		}
		workingOnShelf[row.ID] = struct{}{}
		if push.IsOnline(row.ID) {
			workingAnchorWsOfflineSince.Delete(row.ID)
			if anchorEligibleForWorkOnlineDuration(row.ID) {
				liveroomdao.MirrorDailyAnchorWorkOnlineDuration(row.ID, now, sec)
			}
			continue
		}
		tickWorkingAnchorWsOffline(row.ID, now)
	}
	pruneWorkingAnchorWsOfflineSince(workingOnShelf)
}

func tickWorkingAnchorWsOffline(anchorId uint64, now time.Time) {
	first, loaded := workingAnchorWsOfflineSince.Load(anchorId)
	if !loaded {
		workingAnchorWsOfflineSince.Store(anchorId, now)
		return
	}
	since, ok := first.(time.Time)
	if !ok {
		workingAnchorWsOfflineSince.Store(anchorId, now)
		return
	}
	if now.Sub(since) < anchorWorkWsOfflineAutoOffline {
		return
	}
	workingAnchorWsOfflineSince.Delete(anchorId)
	liveroomdao.SetOneToOneRoomAnchorWorkStatus(anchorId, anchorworkstatus.Offline)
}

func pruneWorkingAnchorWsOfflineSince(workingOnShelf map[uint64]struct{}) {
	workingAnchorWsOfflineSince.Range(func(key, _ any) bool {
		anchorId, ok := key.(uint64)
		if !ok || anchorId == 0 {
			workingAnchorWsOfflineSince.Delete(key)
			return true
		}
		if _, still := workingOnShelf[anchorId]; !still {
			workingAnchorWsOfflineSince.Delete(anchorId)
		}
		return true
	})
}

func anchorEligibleForWorkOnlineDuration(anchorId uint64) bool {
	if anchorId == 0 {
		return false
	}
	info := userinfodao.GetUserInfoFromMemory(anchorId)
	if info == nil {
		info = userinfodao.FindUserInfoByUserId(anchorId)
	}
	if info == nil {
		return false
	}
	if userentity.UserTypeExcludedFromStat(info.UserType) {
		return false
	}
	return userentity.UserTypeIsAnchor(info.UserType)
}