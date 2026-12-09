package liveroom

import (
	"context"

	"xr-game-server/dao/userinfodao"
	liveentity "xr-game-server/entity/live"
	userentity "xr-game-server/entity/user"
	"xr-game-server/module/apppkg"
)

// applyOneToOneListRisk 包风控开启时按白名单拆列表：白名单只留高级主播，其余只留普通主播。
func applyOneToOneListRisk(ctx context.Context, rooms []*liveentity.LiveRoom, viewerUserId uint64) []*liveentity.LiveRoom {
	riskEnabled, appWhitelist := apppkg.OneToOneListRisk(ctx, viewerUserId)
	if !riskEnabled {
		return rooms
	}
	return filterOneToOneRoomsByRiskTier(rooms, appWhitelist)
}

func filterOneToOneRoomsByRiskTier(rooms []*liveentity.LiveRoom, seniorOnly bool) []*liveentity.LiveRoom {
	if len(rooms) == 0 {
		return rooms
	}
	filtered := make([]*liveentity.LiveRoom, 0, len(rooms))
	for _, room := range rooms {
		if room == nil {
			continue
		}
		anchor := userinfodao.FindUserInfoByUserId(room.ID)
		if anchor == nil {
			continue
		}
		if keepOneToOneRoomForRisk(anchor.UserType, seniorOnly) {
			filtered = append(filtered, room)
		}
	}
	return filtered
}

func keepOneToOneRoomForRisk(userType uint8, seniorOnly bool) bool {
	isSenior := userType == userentity.UserTypeSeniorAnchor
	if seniorOnly {
		return isSenior
	}
	return !isSenior
}
