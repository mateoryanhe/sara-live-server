package guild

import (
	"context"

	"xr-game-server/core/httpserver"
	"xr-game-server/dao/guilddao"
	"xr-game-server/dao/liveroomdao"
	"xr-game-server/dao/userinfodao"
	"xr-game-server/dto/guilddto"
	liveentity "xr-game-server/entity/live"
	"xr-game-server/errercode"
)

// GetMyGuildAnchorVideoCallRevenueLogList 分页查询当前 CMS 用户工会名下主播的未结算视频通话收入。
// 数据在 live_room_income_unsettleds，周结算会清零。直查库，缓存有该主播则回填。
func GetMyGuildAnchorVideoCallRevenueLogList(ctx context.Context, req *guilddto.CMSMyGuildAnchorVideoCallRevenueLogListReq) (*httpserver.CMSQueryResp, error) {
	if req == nil {
		req = &guilddto.CMSMyGuildAnchorVideoCallRevenueLogListReq{}
	}
	cmsUserId, err := getCMSUserId(ctx)
	if err != nil {
		return nil, err
	}
	guildIds := collectOwnedGuildIds(guilddao.ListGuildsByLeaderId(cmsUserId))
	if filterGuildId := parseGuildIdFilter(req.GuildId); filterGuildId > 0 {
		if !containsGuildId(guildIds, filterGuildId) {
			return nil, errercode.CreateCode(errercode.NoPermission)
		}
		guildIds = []uint64{filterGuildId}
	}
	total, rows := liveroomdao.GuildAnchorUnsettledVideoCallList(guildIds, parseGuildIdFilter(req.RoomId), req.PageIndex, req.PageSize)
	return httpserver.NewCMSQueryResp(total, toVideoCallUnsettledItems(rows)), nil
}

// GetMyGuildAnchorVideoCallTotalList 分页查询当前 CMS 用户工会名下主播的未结算视频通话累计。
// 数据在 live_room_income_unsettleds，周结算清零。直查库，缓存有该主播则回填。
func GetMyGuildAnchorVideoCallTotalList(ctx context.Context, req *guilddto.CMSMyGuildAnchorVideoCallTotalListReq) (*httpserver.CMSQueryResp, error) {
	if req == nil {
		req = &guilddto.CMSMyGuildAnchorVideoCallTotalListReq{}
	}
	cmsUserId, err := getCMSUserId(ctx)
	if err != nil {
		return nil, err
	}
	guildIds := collectOwnedGuildIds(guilddao.ListGuildsByLeaderId(cmsUserId))
	if filterGuildId := parseGuildIdFilter(req.GuildId); filterGuildId > 0 {
		if !containsGuildId(guildIds, filterGuildId) {
			return nil, errercode.CreateCode(errercode.NoPermission)
		}
		guildIds = []uint64{filterGuildId}
	}
	total, rows := liveroomdao.GuildAnchorUnsettledVideoCallList(guildIds, parseGuildIdFilter(req.RoomId), req.PageIndex, req.PageSize)
	return httpserver.NewCMSQueryResp(total, toVideoCallTotalItems(rows)), nil
}

func toVideoCallUnsettledItems(rows []*liveentity.LiveRoomIncomeUnsettled) []*guilddto.MyGuildAnchorVideoCallUnsettledItem {
	ids := make([]uint64, 0, len(rows))
	for _, row := range rows {
		if row != nil && row.ID > 0 {
			ids = append(ids, row.ID)
		}
	}
	profiles := userinfodao.GetUserProfileMapByUserIds(ids)
	guildIdMap := liveroomdao.GetGuildIdMapByRoomIds(ids)
	list := make([]*guilddto.MyGuildAnchorVideoCallUnsettledItem, 0, len(rows))
	for _, row := range rows {
		if row == nil || row.ID == 0 {
			continue
		}
		item := &guilddto.MyGuildAnchorVideoCallUnsettledItem{
			RoomId:                      row.ID,
			GuildId:                     guildIdMap[row.ID],
			TotalVideoCallIncome:        row.TotalVideoCallIncome,
			TotalVideoCallTicketIncome:  row.TotalVideoCallTicketIncome,
			TotalVideoCallBillingIncome: row.TotalVideoCallBillingIncome,
		}
		if !row.UpdatedAt.IsZero() {
			updatedAt := row.UpdatedAt
			item.UpdatedAt = &updatedAt
		}
		if profile := profiles[row.ID]; profile != nil {
			item.Nickname = profile.Nickname
			item.Avatar = profile.Avatar
		}
		list = append(list, item)
	}
	return list
}

func toVideoCallTotalItems(rows []*liveentity.LiveRoomIncomeUnsettled) []*guilddto.MyGuildAnchorVideoCallTotalItem {
	ids := make([]uint64, 0, len(rows))
	for _, row := range rows {
		if row != nil && row.ID > 0 {
			ids = append(ids, row.ID)
		}
	}
	profiles := userinfodao.GetUserProfileMapByUserIds(ids)
	guildIdMap := liveroomdao.GetGuildIdMapByRoomIds(ids)
	list := make([]*guilddto.MyGuildAnchorVideoCallTotalItem, 0, len(rows))
	for _, row := range rows {
		if row == nil || row.ID == 0 {
			continue
		}
		item := &guilddto.MyGuildAnchorVideoCallTotalItem{
			RoomId:                      row.ID,
			GuildId:                     guildIdMap[row.ID],
			TotalVideoCallIncome:        row.TotalVideoCallIncome,
			TotalVideoCallTicketIncome:  row.TotalVideoCallTicketIncome,
			TotalVideoCallBillingIncome: row.TotalVideoCallBillingIncome,
		}
		if !row.UpdatedAt.IsZero() {
			updatedAt := row.UpdatedAt
			item.UpdatedAt = &updatedAt
		}
		if profile := profiles[row.ID]; profile != nil {
			item.Nickname = profile.Nickname
			item.Avatar = profile.Avatar
		}
		list = append(list, item)
	}
	return list
}
