package liverecord

import (
	"context"

	"xr-game-server/core/httpserver"
	"xr-game-server/dao/liveroomdao"
	"xr-game-server/dto/accountdto"
	"xr-game-server/dto/liverecorddto"
	liveentity "xr-game-server/entity/live"
	"xr-game-server/errercode"
)

const appAnchorDailyEffectiveLiveListPageSize = liveroomdao.AppAnchorDailyEffectiveLiveListPageSize

// GetAppAnchorDailyEffectiveLiveList App 主播分页查询本人每日流水
func GetAppAnchorDailyEffectiveLiveList(ctx context.Context, req *liverecorddto.AppAnchorDailyEffectiveLiveListReq) (*liverecorddto.AppAnchorDailyEffectiveLiveListRes, error) {
	if req == nil {
		req = &liverecorddto.AppAnchorDailyEffectiveLiveListReq{}
	}
	anchorId := httpserver.GetAuthId(ctx)
	if anchorId == 0 {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	if liveroomdao.ResolveRoom(anchorId) == nil {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	return QueryAnchorDailyEffectiveLiveList(anchorId, req), nil
}

// QueryAnchorDailyEffectiveLiveList 按主播 roomId 分页查每日流水(App/工会长端共用).
func QueryAnchorDailyEffectiveLiveList(anchorId uint64, req *liverecorddto.AppAnchorDailyEffectiveLiveListReq) *liverecorddto.AppAnchorDailyEffectiveLiveListRes {
	if req == nil {
		req = &liverecorddto.AppAnchorDailyEffectiveLiveListReq{}
	}
	page, pageSize := normalizeAppAnchorDailyEffectiveLivePage(req.Page, req.PageSize)
	rows := liveroomdao.GetAppDailyAnchorEffectiveLivesByAnchor(anchorId, page, pageSize, req.LiveDateStart, req.LiveDateEnd, req.Settled)
	list := make([]*liverecorddto.AppAnchorDailyEffectiveLiveItem, 0, len(rows))
	for _, row := range rows {
		if item := toAppAnchorDailyEffectiveLiveItem(row); item != nil {
			list = append(list, item)
		}
	}
	return &liverecorddto.AppAnchorDailyEffectiveLiveListRes{
		Page:     page,
		PageSize: pageSize,
		List:     list,
	}
}

func normalizeAppAnchorDailyEffectiveLivePage(page, pageSize int) (int, int) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = appAnchorDailyEffectiveLiveListPageSize
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return page, pageSize
}

func toAppAnchorDailyEffectiveLiveItem(row *liveentity.DailyAnchorEffectiveLive) *liverecorddto.AppAnchorDailyEffectiveLiveItem {
	if row == nil || row.ID == "" {
		return nil
	}
	amounts := row.LiveRoomIncomeAmounts
	return &liverecorddto.AppAnchorDailyEffectiveLiveItem{
		ID:                         row.ID,
		LiveDate:                   row.LiveDate,
		LiveDuration:               row.LiveDuration,
		TotalVideoCallConnectCount: row.TotalVideoCallConnectCount,
		TotalWsOnlineDuration:      row.TotalWsOnlineDuration,
		Settled:                    row.Settled,
		LiveRoomIncomeAmountsItem: accountdto.LiveRoomIncomeAmountsItem{
			TotalIncome:                 amounts.TotalIncome,
			TotalSocialIncome:           amounts.TotalSocialIncome,
			TotalGiftIncome:             amounts.TotalGiftIncome,
			TotalPaidDanmakuIncome:      amounts.TotalPaidDanmakuIncome,
			TotalVideoCallIncome:        amounts.TotalVideoCallIncome,
			TotalVideoCallBillingIncome: amounts.TotalVideoCallBillingIncome,
			TotalShortVideoIncome:       amounts.TotalShortVideoIncome,
			TotalAnchorVideoIncome:      amounts.TotalAnchorVideoIncome,
			TotalGameIncome:             amounts.TotalGameIncome,
			TotalLiveDuration:           amounts.TotalLiveDuration,
		},
	}
}