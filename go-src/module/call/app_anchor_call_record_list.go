package call

import (
	"context"
	"strconv"

	"xr-game-server/core/httpserver"
	"xr-game-server/dao/calldao"
	"xr-game-server/dao/userinfodao"
	"xr-game-server/dto/calldto"
	"xr-game-server/entity/call"
	userentity "xr-game-server/entity/user"
	"xr-game-server/module/upload"
)

const anchorCallRecordListPageSize = calldao.AppAnchorCallRecordListPageSize

// GetAnchorCallRecordList App 主播分页查询视频通话记录（作为接听方）
func GetAnchorCallRecordList(ctx context.Context, req *calldto.AnchorCallRecordListReq) (*calldto.AnchorCallRecordListRes, error) {
	if req == nil {
		req = &calldto.AnchorCallRecordListReq{}
	}
	anchorId := httpserver.GetAuthId(ctx)
	page, pageSize := normalizeAnchorCallRecordPage(req.Page, req.PageSize)

	rows := calldao.GetAppAnchorCallRecordsByReceiver(anchorId, page, pageSize)
	callerIds := make([]uint64, 0, len(rows))
	for _, row := range rows {
		if row != nil && row.CallerId > 0 {
			callerIds = append(callerIds, row.CallerId)
		}
	}
	profiles := userinfodao.GetUserProfileMapByUserIds(callerIds)

	list := make([]*calldto.AnchorCallRecordItem, 0, len(rows))
	for _, row := range rows {
		if row == nil || row.ID == 0 {
			continue
		}
		order := row
		if cached := calldao.GetOrderFromCache(row.ID); cached != nil {
			order = cached
		}
		item := toAnchorCallRecordItem(order, profiles[order.CallerId])
		if item != nil {
			list = append(list, item)
		}
	}
	return &calldto.AnchorCallRecordListRes{
		Page:     page,
		PageSize: pageSize,
		List:     list,
	}, nil
}

func normalizeAnchorCallRecordPage(page, pageSize int) (int, int) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = anchorCallRecordListPageSize
	}
	if pageSize > anchorCallRecordListPageSize {
		pageSize = anchorCallRecordListPageSize
	}
	return page, pageSize
}

func toAnchorCallRecordItem(order *entity.CallOrder, caller *userentity.UserInfo) *calldto.AnchorCallRecordItem {
	if order == nil {
		return nil
	}
	item := &calldto.AnchorCallRecordItem{
		OrderId:        strconv.FormatUint(order.ID, 10),
		CallerId:       strconv.FormatUint(order.CallerId, 10),
		Source:         order.Source,
		Status:         order.GetStatus(),
		StatusText:     order.CMSStatusText(),
		CallStartTime:  order.CallStartTime.UnixMilli(),
		CallDuration:   order.CallDuration,
		TotalCost:      order.TotalCost,
		PricePerMinute: order.PricePerMinute,
	}
	if order.AnswerTime != nil && !order.AnswerTime.IsZero() {
		item.AnswerTime = order.AnswerTime.UnixMilli()
	}
	if order.OrderEndTime != nil && !order.OrderEndTime.IsZero() {
		item.OrderEndTime = order.OrderEndTime.UnixMilli()
	}
	if caller != nil {
		item.CallerNickname = caller.Nickname
		item.CallerAvatar = upload.ResolveAvatarUrlForUser(order.CallerId, caller.Avatar)
	}
	return item
}
