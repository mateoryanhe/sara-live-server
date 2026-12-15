package call

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"xr-game-server/core/httpserver"
	"xr-game-server/dao/calldao"
	"xr-game-server/dao/liveroomdao"
	"xr-game-server/dto/agoradto"
	"xr-game-server/dto/calldto"
	"xr-game-server/entity/call"
	"xr-game-server/errercode"
	"xr-game-server/module/agora"
	"xr-game-server/module/livecfg"
	"xr-game-server/module/liveroom"
	"xr-game-server/module/wallet"
)

func buildCallChannelName(callerId, receiverId uint64) string {
	return fmt.Sprintf("%d_%d", callerId, receiverId)
}

// LiveRoomCall 直播间向主播发起通话呼叫
func LiveRoomCall(ctx context.Context, req *calldto.LiveRoomCallReq) (*calldto.LiveRoomCallRes, error) {
	callerId := httpserver.GetAuthId(ctx)
	anchorId := req.AnchorId
	if callerId == 0 {
		return nil, errercode.CreateCode(errercode.EmptyUserId)
	}
	if callerId == anchorId {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	if err := ensureNotInCall(callerId, errercode.CallUserInCall); err != nil {
		return nil, err
	}
	if err := ensureNotInCall(anchorId, errercode.CallTargetUserInCall); err != nil {
		return nil, err
	}

	room := liveroomdao.GetRoomById(anchorId)
	if room == nil {
		return nil, errercode.CreateCode(errercode.LiveRoomNotExist)
	}
	if room.LiveRecordId == 0 {
		return nil, errercode.CreateCode(errercode.LiveRoomNotLive)
	}
	cfg := liveroomdao.GetLiveRoomCfg(room.ID)
	if cfg == nil {
		return nil, errercode.CreateCode(errercode.LiveRoomNotExist)
	}
	if !livecfg.OneToOneLiveRoomEnabledFor(ctx) {
		return nil, errercode.CreateCode(errercode.OneToOneLiveRoomStartDisabled)
	}
	if !liveroom.CanInitiateLiveRoomCall(ctx, room, cfg, callerId) {
		return nil, errercode.CreateCode(errercode.NoPermission)
	}

	pricePerMinute := liveroom.OneToOneVideoCallBillingPerMinute(anchorId)
	skipDiamondPrecheck := livecfg.GetOneToOneDailyFreeSeconds() > 0 &&
		isOrdinaryViewer(callerId) &&
		liveroomdao.IsOneToOneDailyFreeAvailable(callerId, anchorId)
	if pricePerMinute > 0 && !skipDiamondPrecheck {
		if err := wallet.CanPayWithGoldExchange(callerId, pricePerMinute); err != nil {
			return nil, err
		}
	}

	order := entity.NewCallOrder(
		callerId,
		anchorId,
		callerId,
		entity.CallOrderTypeVideo,
		entity.CallOrderSourceLiveRoom,
		strconv.FormatUint(room.LiveRecordId, 10),
		0,
		pricePerMinute,
	)
	calldao.AddOrderToCache(order)
	calldao.OnNewCallOrderForAnchorAppList(order)
	trackActiveCallOrder(order.ID)

	channelName := buildCallChannelName(callerId, anchorId)
	if _, err := pushCallRequest(order, channelName); err != nil {
		return nil, err
	}

	token, tokenExpireAt, err := agora.ResolveChannelToken(callerId, channelName, agoradto.RTCRolePublisher)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	order.SetUserHeartTime(callerId, now)
	callUser := entity.NewCallUser(callerId, order.ID)
	callUser.SetHeartTime(&now)
	calldao.AddUserToCache(callUser)
	calldao.FlushOrderCache(order)

	agoraCfg, _ := agora.GetAppId(ctx, nil)
	appId := ""
	if agoraCfg != nil {
		appId = agoraCfg.AppId
	}

	pubCall1v1InitiateTracking(ctx, callerId, anchorId, now)

	return &calldto.LiveRoomCallRes{
		OrderId:     strconv.FormatUint(order.ID, 10),
		ChannelName: channelName,
		Token:       token,
		AppId:       appId,
		UserAccount: strconv.FormatUint(callerId, 10),
		ExpireAt:    tokenExpireAt,
	}, nil
}
