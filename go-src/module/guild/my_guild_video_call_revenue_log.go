package guild

import (
	"context"

	"xr-game-server/dao/guilddao"
	"xr-game-server/dao/liveroomdao"
	"xr-game-server/dao/userinfodao"
	"xr-game-server/dto/guilddto"
	liveentity "xr-game-server/entity/live"
	"xr-game-server/errercode"
	"xr-game-server/module/upload"
)

// GetMyGuildAnchorVideoCallRevenueLogList 分页查询当前 CMS 用户工会名下全部主播的未结算收入(视频通话等可为0)。
// 以 live_rooms 为准；金额读 live_room_income_unsettleds（周结算清零），缓存有则回填。
func GetMyGuildAnchorVideoCallRevenueLogList(ctx context.Context, req *guilddto.CMSMyGuildAnchorVideoCallRevenueLogListReq) (*guilddto.CMSMyGuildAnchorVideoCallRevenueLogListRes, error) {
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
	return &guilddto.CMSMyGuildAnchorVideoCallRevenueLogListRes{
		Total: total,
		Data:  toVideoCallUnsettledItems(rows),
	}, nil
}

// GetMyGuildAnchorVideoCallTotalList 查询当前 CMS 用户担任会长的工会名称与未结算社交流水累计。
func GetMyGuildAnchorVideoCallTotalList(ctx context.Context, _ *guilddto.CMSMyGuildAnchorVideoCallTotalListReq) (*guilddto.CMSMyGuildAnchorVideoCallTotalListRes, error) {
	cmsUserId, err := getCMSUserId(ctx)
	if err != nil {
		return nil, err
	}
	rows := guilddao.ListGuildsByLeaderId(cmsUserId)
	list := make([]*guilddto.MyGuildSocialIncomeItem, 0, len(rows))
	for _, row := range rows {
		if row == nil || row.ID == 0 {
			continue
		}
		item := &guilddto.MyGuildSocialIncomeItem{GuildName: row.Name}
		if income := liveroomdao.GetGuildIncomeUnsettledForCMS(row.ID); income != nil {
			item.TotalSocialIncome = income.TotalSocialIncome
		}
		list = append(list, item)
	}
	return &guilddto.CMSMyGuildAnchorVideoCallTotalListRes{List: list}, nil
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
			TotalSocialIncome:           row.TotalSocialIncome,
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
			item.Avatar = upload.ResolveAvatarUrlForUser(row.ID, profile.Avatar)
		}
		list = append(list, item)
	}
	return list
}
