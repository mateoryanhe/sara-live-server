package call

import (
	"context"
	"strconv"
	"xr-game-server/core/httpserver"
	"xr-game-server/dao/calldao"
	"xr-game-server/dao/liveroomdao"
	"xr-game-server/dao/userinfodao"
	"xr-game-server/dto/calldto"
	"xr-game-server/entity/call"
	userentity "xr-game-server/entity/user"
	"xr-game-server/module/cmsvis"
	"xr-game-server/module/upload"
)

func parseUint64Filter(val string) uint64 {
	if val == "" {
		return 0
	}
	id, err := strconv.ParseUint(val, 10, 64)
	if err != nil {
		return 0
	}
	return id
}

func collectCallOrderUserIds(rows []*entity.CallOrder) []uint64 {
	userIds := make([]uint64, 0, len(rows)*2)
	for _, row := range rows {
		if row == nil {
			continue
		}
		if row.CallerId > 0 {
			userIds = append(userIds, row.CallerId)
		}
		if row.ReceiverId > 0 {
			userIds = append(userIds, row.ReceiverId)
		}
	}
	return userIds
}

func callTypeText(v uint8) string {
	switch v {
	case entity.CallOrderTypeVoice:
		return "语音"
	case entity.CallOrderTypeVideo:
		return "视频"
	default:
		return "未知"
	}
}

func callSourceText(v uint8) string {
	switch v {
	case entity.CallOrderSourceLiveRoom:
		return "直播间"
	case entity.CallOrderSourcePrivateMessage:
		return "私信"
	case entity.CallOrderSourceOneToOneRoom:
		return "1v1房间"
	default:
		return "未知"
	}
}

func callOrderStatusText(o *entity.CallOrder) string {
	if o == nil {
		return ""
	}
	return o.CMSStatusText()
}

func toCMSVideoCallItem(v *entity.CallOrder, nicknameMap map[uint64]string, profileMap map[uint64]*userentity.UserInfo) *calldto.CMSVideoCallLogItem {
	if v == nil {
		return nil
	}
	item := &calldto.CMSVideoCallLogItem{
		Id:                v.ID,
		CallerId:          v.CallerId,
		ReceiverId:        v.ReceiverId,
		PayerId:           v.PayerId,
		CallType:          v.CallType,
		CallTypeText:      callTypeText(v.CallType),
		Source:            v.Source,
		SourceText:        callSourceText(v.Source),
		Status:            v.GetStatus(),
		StatusText:        callOrderStatusText(v),
		CallStartTime:     &v.CallStartTime,
		AnswerTime:        v.AnswerTime,
		CallerHeartTime:   v.CallerHeartTime,
		ReceiverHeartTime: v.ReceiverHeartTime,
		OrderEndTime:      v.OrderEndTime,
		CallDuration:      v.CallDuration,
		TicketPrice:       v.TicketPrice,
		PricePerMinute:    v.PricePerMinute,
		TotalCost:         v.TotalCost,
		BillingDuration:   v.BillingDuration,
		ChargeTime:        v.ChargeTime,
		CreatedAt:         &v.CreatedAt,
	}
	if nicknameMap != nil {
		item.CallerNickname = nicknameMap[v.CallerId]
		item.ReceiverNickname = nicknameMap[v.ReceiverId]
	}
	if profileMap != nil {
		if profile := profileMap[v.CallerId]; profile != nil {
			item.CallerAvatar = upload.ResolveAvatarUrlForUser(v.CallerId, profile.Avatar)
		}
		if profile := profileMap[v.ReceiverId]; profile != nil {
			item.ReceiverIsAnchor = profile.IsAnchor()
		}
	}
	return item
}

// GetCMSVideoCallLogList CMS分页查询视频通话日志
func GetCMSVideoCallLogList(ctx context.Context, req *calldto.CMSVideoCallLogListReq) (*httpserver.CMSQueryResp, error) {
	vis := cmsvis.ResolveAnchorRoomVisibility(ctx)
	if vis.Empty {
		return httpserver.NewCMSQueryResp(0, []*calldto.CMSVideoCallLogItem{}), nil
	}
	receiverIds := liveroomdao.ParseRevenueLogReceiverIds(req.ReceiverId, req.PlatformAnchorId, req.GuildAnchorId, req.ReceiverIds)
	total, rows := calldao.CallOrderCMSList(&calldao.CallOrderCMSListFilter{
		CallerId:    parseUint64Filter(req.CallerId),
		ReceiverIds: receiverIds,
		Visibility:  liveroomdao.ScopeFromAnchorRoomVisibility(vis.Restrict, vis.GuildIds, vis.PlatformAnchorIds),
		Keyword:     req.Keyword,
		CostFilter:  req.CostFilter,
		Source:      req.Source,
		Status:      req.Status,
		CallType:    entity.CallOrderTypeVideo,
		PartyId:     parseUint64Filter(req.PartyId),
		StartTime:   req.StartTime,
		EndTime:     req.EndTime,
		PageIndex:   req.PageIndex,
		PageSize:    req.PageSize,
	})
	userIds := collectCallOrderUserIds(rows)
	nicknameMap := userinfodao.GetNicknameMapByUserIds(userIds)
	profileMap := userinfodao.GetUserProfileMapByUserIds(userIds)
	list := make([]*calldto.CMSVideoCallLogItem, 0, len(rows))
	for _, row := range rows {
		list = append(list, toCMSVideoCallItem(row, nicknameMap, profileMap))
	}
	return httpserver.NewCMSQueryResp(total, list), nil
}
