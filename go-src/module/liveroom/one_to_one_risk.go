package liveroom

import (
	"context"

	"xr-game-server/dao/userinfodao"
	liveentity "xr-game-server/entity/live"
	userentity "xr-game-server/entity/user"
	"xr-game-server/module/apppkg"
)

func oneToOneRiskHidesSeniorAnchors(ctx context.Context, viewerUserId uint64) bool {
	return apppkg.ViewerTriggeredRisk(ctx, viewerUserId)
}

func filterOutSeniorAnchors(rooms []*liveentity.LiveRoom) []*liveentity.LiveRoom {
	if len(rooms) == 0 {
		return rooms
	}
	filtered := make([]*liveentity.LiveRoom, 0, len(rooms))
	for _, room := range rooms {
		if room == nil {
			continue
		}
		anchor := userinfodao.GetUserInfoByUserId(room.ID)
		if anchor != nil && anchor.UserType == userentity.UserTypeSeniorAnchor {
			continue
		}
		filtered = append(filtered, room)
	}
	return filtered
}
