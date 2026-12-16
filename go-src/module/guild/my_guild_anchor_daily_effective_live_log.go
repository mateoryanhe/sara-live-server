package guild

import (
	"context"

	"xr-game-server/dto/guilddto"
	"xr-game-server/dto/liverecorddto"
	"xr-game-server/errercode"
	"xr-game-server/module/liverecord"
)

// GetMyGuildAnchorDailyEffectiveLiveLogList 工会长端按主播 ID 分页查询每日流水.
func GetMyGuildAnchorDailyEffectiveLiveLogList(ctx context.Context, req *guilddto.CMSMyGuildAnchorDailyEffectiveLiveLogListReq) (*guilddto.CMSMyGuildAnchorDailyEffectiveLiveLogListRes, error) {
	if req == nil {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	anchorId := parseGuildIdFilter(req.RoomId)
	if anchorId == 0 {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	if err := validateMyOwnedGuildAnchorAccess(ctx, anchorId); err != nil {
		return nil, err
	}
	appRes := liverecord.QueryAnchorDailyEffectiveLiveList(anchorId, &liverecorddto.AppAnchorDailyEffectiveLiveListReq{
		Page:          req.Page,
		PageSize:      req.PageSize,
		LiveDateStart: req.LiveDateStart,
		LiveDateEnd:   req.LiveDateEnd,
		Settled:       req.Settled,
	})
	if appRes == nil {
		return &guilddto.CMSMyGuildAnchorDailyEffectiveLiveLogListRes{}, nil
	}
	list := make([]*guilddto.MyGuildAnchorDailyEffectiveLiveLogItem, 0, len(appRes.List))
	for _, row := range appRes.List {
		if row == nil {
			continue
		}
		list = append(list, &guilddto.MyGuildAnchorDailyEffectiveLiveLogItem{
			ID:                         row.ID,
			LiveDate:                   row.LiveDate,
			LiveDuration:               row.LiveDuration,
			TotalVideoCallConnectCount: row.TotalVideoCallConnectCount,
			TotalWsOnlineDuration:      row.TotalWsOnlineDuration,
			Settled:                    row.Settled,
			LiveRoomIncomeAmountsItem:  row.LiveRoomIncomeAmountsItem,
		})
	}
	return &guilddto.CMSMyGuildAnchorDailyEffectiveLiveLogListRes{
		Page:     appRes.Page,
		PageSize: appRes.PageSize,
		List:     list,
	}, nil
}