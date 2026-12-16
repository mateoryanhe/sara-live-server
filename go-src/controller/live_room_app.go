package controller

import (
	"context"

	"github.com/gogf/gf/v2/net/ghttp"
	"xr-game-server/core/httpserver"
	"xr-game-server/dto/liveroomdto"
	"xr-game-server/dto/trackingdto"
	"xr-game-server/module/liveroom"
	"xr-game-server/module/shareappdownload"
	"xr-game-server/module/tracking"
	"xr-game-server/module/upload"
)

const (
	LiveRoomAppUrl = "/liveRoom"
)

type LiveRoomAppController struct{}

func initLiveRoomAppController() {
	httpserver.RegAPIHandler(LiveRoomAppUrl, "/create", handleCreateLiveRoom)
	httpserver.RegAPIHandler(LiveRoomAppUrl, "/uploadOneToOneCover", handleUploadOneToOneCover)
	httpserver.RegAPI(LiveRoomAppUrl, &LiveRoomAppController{})
}

// HandleCreateLiveRoom Sofie 等新前缀复用同一套创建房间 multipart 解析。
func HandleCreateLiveRoom(r *ghttp.Request) {
	handleCreateLiveRoom(r)
}

// handleCreateLiveRoom 使用原始 Handler 流式读取 multipart，避免 ParseMultipartForm 缓存整个封面文件。
func handleCreateLiveRoom(r *ghttp.Request) {
	req, coverName, err := parseCreateRoomMultipart(r.Context(), r)
	if err != nil {
		r.SetError(err)
		return
	}
	res, err := liveroom.CreateRoomWithStoredCover(r.Context(), req, coverName)
	if err != nil {
		if coverName != "" {
			upload.DeleteUploadedFile(coverName)
		}
		r.SetError(err)
		return
	}
	httpserver.SetHandlerResponseData(r, res)
}

// StartLive 开播
func (c *LiveRoomAppController) StartLive(ctx context.Context, req *liveroomdto.StartLiveReq) (res *liveroomdto.StartLiveRes, err error) {
	return liveroom.StartLive(ctx, req)
}

// StopLive 下播
func (c *LiveRoomAppController) StopLive(ctx context.Context, req *liveroomdto.StopLiveReq) (res *liveroomdto.StopLiveRes, err error) {
	return liveroom.StopLive(ctx, req)
}

// UpdateCover 修改封面
func (c *LiveRoomAppController) UpdateCover(ctx context.Context, req *liveroomdto.UpdateCoverReq) (res *liveroomdto.UpdateCoverRes, err error) {
	return liveroom.UpdateCover(ctx, req)
}

// UpdateNotice 修改公告
func (c *LiveRoomAppController) UpdateNotice(ctx context.Context, req *liveroomdto.UpdateNoticeReq) (res *liveroomdto.UpdateNoticeRes, err error) {
	return liveroom.UpdateNotice(ctx, req)
}

// JoinRoom 加入直播间
func (c *LiveRoomAppController) JoinRoom(ctx context.Context, req *liveroomdto.JoinRoomReq) (res *liveroomdto.JoinRoomRes, err error) {
	return liveroom.JoinRoom(ctx, req)
}

// ReportLiveFirstFrameRendered 上报直播首帧画面渲染完成(秀场 category=1)
func (c *LiveRoomAppController) ReportLiveFirstFrameRendered(ctx context.Context, req *trackingdto.ReportLiveFirstFrameRenderedReq) (*trackingdto.ReportLiveFirstFrameRenderedRes, error) {
	return tracking.ReportLiveFirstFrameRendered(ctx, req)
}

// ReportMiniGameExposure 上报半屏游戏窗口在直播/语聊房内曝光
func (c *LiveRoomAppController) ReportMiniGameExposure(ctx context.Context, req *trackingdto.ReportMiniGameExposureReq) (*trackingdto.ReportMiniGameExposureRes, error) {
	return tracking.ReportMiniGameExposure(ctx, req)
}

// ReportMiniGameWebViewLoadSuccess 上报游戏 WebView 成功加载
func (c *LiveRoomAppController) ReportMiniGameWebViewLoadSuccess(ctx context.Context, req *trackingdto.ReportMiniGameWebViewLoadSuccessReq) (*trackingdto.ReportMiniGameWebViewLoadSuccessRes, error) {
	return tracking.ReportMiniGameWebViewLoadSuccess(ctx, req)
}

// ReportMiniGameControllerClick 上报点击游戏手柄
func (c *LiveRoomAppController) ReportMiniGameControllerClick(ctx context.Context, req *trackingdto.ReportMiniGameControllerClickReq) (*trackingdto.ReportMiniGameControllerClickRes, error) {
	return tracking.ReportMiniGameControllerClick(ctx, req)
}

// ReportMiniGameSpinClick 上报 Spin 点击
func (c *LiveRoomAppController) ReportMiniGameSpinClick(ctx context.Context, req *trackingdto.ReportMiniGameSpinClickReq) (*trackingdto.ReportMiniGameSpinClickRes, error) {
	return tracking.ReportMiniGameSpinClick(ctx, req)
}

// ReportMiniGamePlusClick 上报游戏+
func (c *LiveRoomAppController) ReportMiniGamePlusClick(ctx context.Context, req *trackingdto.ReportMiniGamePlusClickReq) (*trackingdto.ReportMiniGamePlusClickRes, error) {
	return tracking.ReportMiniGamePlusClick(ctx, req)
}

// ReportVoiceRoomGiftClick 上报语聊房礼物面板点击
func (c *LiveRoomAppController) ReportVoiceRoomGiftClick(ctx context.Context, req *trackingdto.ReportVoiceRoomGiftClickReq) (*trackingdto.ReportVoiceRoomGiftClickRes, error) {
	return tracking.ReportVoiceRoomGiftClick(ctx, req)
}

// ReportHotLiveRoomGiftClick 上报秀场直播间礼物面板点击
func (c *LiveRoomAppController) ReportHotLiveRoomGiftClick(ctx context.Context, req *trackingdto.ReportHotLiveRoomGiftClickReq) (*trackingdto.ReportHotLiveRoomGiftClickRes, error) {
	return tracking.ReportHotLiveRoomGiftClick(ctx, req)
}

// LeaveRoom 离开直播间
func (c *LiveRoomAppController) LeaveRoom(ctx context.Context, req *liveroomdto.LeaveRoomReq) (res *liveroomdto.LeaveRoomRes, err error) {
	return liveroom.LeaveRoom(ctx, req)
}

// GetLiveRecord 按直播间ID查询本场直播记录
func (c *LiveRoomAppController) GetLiveRecord(ctx context.Context, req *liveroomdto.GetLiveRecordReq) (res *liveroomdto.GetLiveRecordRes, err error) {
	return liveroom.GetLiveRecord(ctx, req)
}

// GetOnlineUserList 分页查询直播间在线玩家
func (c *LiveRoomAppController) GetOnlineUserList(ctx context.Context, req *liveroomdto.GetOnlineUserListReq) (res *liveroomdto.GetOnlineUserListRes, err error) {
	return liveroom.GetOnlineUserList(ctx, req)
}

// GetVipOnlineUserList 分页查询直播间VIP在线玩家
func (c *LiveRoomAppController) GetVipOnlineUserList(ctx context.Context, req *liveroomdto.GetVipOnlineUserListReq) (res *liveroomdto.GetVipOnlineUserListRes, err error) {
	return liveroom.GetVipOnlineUserList(ctx, req)
}

// GetContributionRank 查询直播间观众贡献榜
func (c *LiveRoomAppController) GetContributionRank(ctx context.Context, req *liveroomdto.GetContributionRankReq) (res *liveroomdto.GetContributionRankRes, err error) {
	return liveroom.GetContributionRank(ctx, req)
}

// GetRoom 查询直播间
func (c *LiveRoomAppController) GetRoom(ctx context.Context, req *liveroomdto.GetLiveRoomReq) (res *liveroomdto.GetLiveRoomRes, err error) {
	return liveroom.GetRoom(ctx, req)
}

// RoomList 分页查询直播间列表
func (c *LiveRoomAppController) RoomList(ctx context.Context, req *liveroomdto.GetLiveRoomListReq) (res *liveroomdto.GetLiveRoomListRes, err error) {
	return liveroom.GetRoomList(ctx, req)
}

// BatchAnchorStatus 批量查询主播状态
func (c *LiveRoomAppController) BatchAnchorStatus(ctx context.Context, req *liveroomdto.BatchAnchorStatusReq) (*liveroomdto.BatchAnchorStatusRes, error) {
	return liveroom.BatchAnchorStatus(ctx, req)
}

// OneToOneRoomList 分页查询1v1房间列表；statusFilter 按 anchor_work_status 过滤，排序为工作状态优先。
func (c *LiveRoomAppController) OneToOneRoomList(ctx context.Context, req *liveroomdto.GetOneToOneRoomListReq) (res *liveroomdto.GetOneToOneRoomListRes, err error) {
	return liveroom.GetOneToOneRoomList(ctx, req)
}

// FollowedOneToOneRoomList 分页查询当前用户关注主播的1v1房间列表。
func (c *LiveRoomAppController) FollowedOneToOneRoomList(ctx context.Context, req *liveroomdto.GetFollowedOneToOneRoomListReq) (res *liveroomdto.GetOneToOneRoomListRes, err error) {
	return liveroom.GetFollowedOneToOneRoomList(ctx, req)
}

// MergedRoomList 合并上架直播间与上架1v1房间列表；排序开播优先，未开播再按 WebSocket 在线优先。
func (c *LiveRoomAppController) MergedRoomList(ctx context.Context, req *liveroomdto.GetMergedRoomListReq) (res *liveroomdto.GetMergedRoomListRes, err error) {
	return liveroom.GetMergedRoomList(ctx, req)
}

func (c *LiveRoomAppController) CreateOneToOneRoom(ctx context.Context, req *liveroomdto.CreateOneToOneRoomReq) (*liveroomdto.CreateOneToOneRoomRes, error) {
	return liveroom.CreateOneToOneRoom(ctx, req)
}

func (c *LiveRoomAppController) GetOneToOneRoom(ctx context.Context, req *liveroomdto.GetOneToOneRoomReq) (*liveroomdto.GetOneToOneRoomRes, error) {
	return liveroom.GetOneToOneRoom(ctx, req)
}

// ServerOnlineNormalUserList 查询当前服务器在线普通用户快照。
func (c *LiveRoomAppController) ServerOnlineNormalUserList(ctx context.Context, req *liveroomdto.GetServerOnlineNormalUserListReq) (res *liveroomdto.GetServerOnlineNormalUserListRes, err error) {
	return liveroom.GetServerOnlineNormalUserList(ctx, req)
}

// NearbyRoomList 以当前直播间为锚点查询相邻直播中直播间
func (c *LiveRoomAppController) NearbyRoomList(ctx context.Context, req *liveroomdto.GetNearbyLiveRoomListReq) (res *liveroomdto.GetNearbyLiveRoomListRes, err error) {
	return liveroom.GetNearbyLiveRoomList(ctx, req)
}

// HotRoomList 分页查询全部上架直播间(开播优先,不按房间类型过滤)
func (c *LiveRoomAppController) HotRoomList(ctx context.Context, req *liveroomdto.GetHotLiveRoomListReq) (res *liveroomdto.GetHotLiveRoomListRes, err error) {
	return liveroom.GetHotLiveRoomList(ctx, req)
}

// VoiceChatRoomList 分页查询语聊房分类直播间列表
func (c *LiveRoomAppController) VoiceChatRoomList(ctx context.Context, req *liveroomdto.GetVoiceChatLiveRoomListReq) (res *liveroomdto.GetVoiceChatLiveRoomListRes, err error) {
	return liveroom.GetVoiceChatLiveRoomList(ctx, req)
}

func (c *LiveRoomAppController) GetVoiceChatMicState(ctx context.Context, req *liveroomdto.GetVoiceChatMicStateReq) (*liveroomdto.GetVoiceChatMicStateRes, error) {
	return liveroom.GetVoiceChatMicState(ctx, req)
}

func (c *LiveRoomAppController) ApplyVoiceChatMic(ctx context.Context, req *liveroomdto.ApplyVoiceChatMicReq) (*liveroomdto.ApplyVoiceChatMicRes, error) {
	return liveroom.ApplyVoiceChatMic(ctx, req)
}

func (c *LiveRoomAppController) CancelVoiceChatMicApply(ctx context.Context, req *liveroomdto.CancelVoiceChatMicApplyReq) (*liveroomdto.CancelVoiceChatMicApplyRes, error) {
	return liveroom.CancelVoiceChatMicApply(ctx, req)
}

func (c *LiveRoomAppController) VoiceChatMicApplyList(ctx context.Context, req *liveroomdto.VoiceChatMicApplyListReq) (*liveroomdto.VoiceChatMicApplyListRes, error) {
	return liveroom.VoiceChatMicApplyList(ctx, req)
}

func (c *LiveRoomAppController) ApproveVoiceChatMicApply(ctx context.Context, req *liveroomdto.ApproveVoiceChatMicApplyReq) (*liveroomdto.ApproveVoiceChatMicApplyRes, error) {
	return liveroom.ApproveVoiceChatMicApply(ctx, req)
}

func (c *LiveRoomAppController) RejectVoiceChatMicApply(ctx context.Context, req *liveroomdto.RejectVoiceChatMicApplyReq) (*liveroomdto.RejectVoiceChatMicApplyRes, error) {
	return liveroom.RejectVoiceChatMicApply(ctx, req)
}

func (c *LiveRoomAppController) LeaveVoiceChatMic(ctx context.Context, req *liveroomdto.LeaveVoiceChatMicReq) (*liveroomdto.LeaveVoiceChatMicRes, error) {
	return liveroom.LeaveVoiceChatMic(ctx, req)
}

func (c *LiveRoomAppController) KickVoiceChatMic(ctx context.Context, req *liveroomdto.KickVoiceChatMicReq) (*liveroomdto.KickVoiceChatMicRes, error) {
	return liveroom.KickVoiceChatMic(ctx, req)
}

func (c *LiveRoomAppController) LockVoiceChatMicSeat(ctx context.Context, req *liveroomdto.LockVoiceChatMicSeatReq) (*liveroomdto.LockVoiceChatMicSeatRes, error) {
	return liveroom.LockVoiceChatMicSeat(ctx, req)
}

func (c *LiveRoomAppController) UnlockVoiceChatMicSeat(ctx context.Context, req *liveroomdto.UnlockVoiceChatMicSeatReq) (*liveroomdto.UnlockVoiceChatMicSeatRes, error) {
	return liveroom.UnlockVoiceChatMicSeat(ctx, req)
}

func (c *LiveRoomAppController) MuteVoiceChatMicSeat(ctx context.Context, req *liveroomdto.MuteVoiceChatMicSeatReq) (*liveroomdto.MuteVoiceChatMicSeatRes, error) {
	return liveroom.MuteVoiceChatMicSeat(ctx, req)
}

func (c *LiveRoomAppController) UnmuteVoiceChatMicSeat(ctx context.Context, req *liveroomdto.UnmuteVoiceChatMicSeatReq) (*liveroomdto.UnmuteVoiceChatMicSeatRes, error) {
	return liveroom.UnmuteVoiceChatMicSeat(ctx, req)
}

func (c *LiveRoomAppController) InviteVoiceChatMic(ctx context.Context, req *liveroomdto.InviteVoiceChatMicReq) (*liveroomdto.InviteVoiceChatMicRes, error) {
	return liveroom.InviteVoiceChatMic(ctx, req)
}

func (c *LiveRoomAppController) SwitchVoiceChatMicSeat(ctx context.Context, req *liveroomdto.SwitchVoiceChatMicSeatReq) (*liveroomdto.SwitchVoiceChatMicSeatRes, error) {
	return liveroom.SwitchVoiceChatMicSeat(ctx, req)
}

func (c *LiveRoomAppController) BatchLockVoiceChatMicSeats(ctx context.Context, req *liveroomdto.BatchLockVoiceChatMicSeatsReq) (*liveroomdto.BatchLockVoiceChatMicSeatsRes, error) {
	return liveroom.BatchLockVoiceChatMicSeats(ctx, req)
}

func (c *LiveRoomAppController) BatchUnlockVoiceChatMicSeats(ctx context.Context, req *liveroomdto.BatchUnlockVoiceChatMicSeatsReq) (*liveroomdto.BatchUnlockVoiceChatMicSeatsRes, error) {
	return liveroom.BatchUnlockVoiceChatMicSeats(ctx, req)
}

func (c *LiveRoomAppController) ClearVoiceChatMicApplies(ctx context.Context, req *liveroomdto.ClearVoiceChatMicAppliesReq) (*liveroomdto.ClearVoiceChatMicAppliesRes, error) {
	return liveroom.ClearVoiceChatMicApplies(ctx, req)
}

// FollowedRoomList 分页查询我关注的直播间列表
func (c *LiveRoomAppController) FollowedRoomList(ctx context.Context, req *liveroomdto.GetFollowedLiveRoomListReq) (res *liveroomdto.GetLiveRoomListRes, err error) {
	return liveroom.GetFollowedRoomList(ctx, req)
}

// SendGift 直播间送礼
func (c *LiveRoomAppController) SendGift(ctx context.Context, req *liveroomdto.SendGiftReq) (res *liveroomdto.SendGiftRes, err error) {
	return liveroom.SendGift(ctx, req)
}

// SendGiftToAnchor 给指定主播送礼
func (c *LiveRoomAppController) SendGiftToAnchor(ctx context.Context, req *liveroomdto.SendGiftToAnchorReq) (res *liveroomdto.SendGiftToAnchorRes, err error) {
	return liveroom.SendGiftToAnchor(ctx, req)
}

// SendChat 直播间文字消息
func (c *LiveRoomAppController) SendChat(ctx context.Context, req *liveroomdto.SendChatReq) (res *liveroomdto.SendChatRes, err error) {
	return liveroom.SendChat(ctx, req)
}

// SendPrivateRoomChat 私密房文字消息
func (c *LiveRoomAppController) SendPrivateRoomChat(ctx context.Context, req *liveroomdto.SendPrivateRoomChatReq) (res *liveroomdto.SendPrivateRoomChatRes, err error) {
	return liveroom.SendPrivateRoomChat(ctx, req)
}

// SendPaidDanmaku 直播间付费弹幕
func (c *LiveRoomAppController) SendPaidDanmaku(ctx context.Context, req *liveroomdto.SendPaidDanmakuReq) (res *liveroomdto.SendPaidDanmakuRes, err error) {
	return liveroom.SendPaidDanmaku(ctx, req)
}

// SetAudienceMute 主播对指定观众禁言/解禁
func (c *LiveRoomAppController) SetAudienceMute(ctx context.Context, req *liveroomdto.SetAudienceMuteReq) (res *liveroomdto.SetAudienceMuteRes, err error) {
	return liveroom.SetAudienceMute(ctx, req)
}

// CancelAudienceMute 主播取消观众禁言
func (c *LiveRoomAppController) CancelAudienceMute(ctx context.Context, req *liveroomdto.CancelAudienceMuteReq) (res *liveroomdto.CancelAudienceMuteRes, err error) {
	return liveroom.CancelAudienceMute(ctx, req)
}

// GetAudienceRestrictStatus 查询观众禁言与被踢状态
func (c *LiveRoomAppController) GetAudienceRestrictStatus(ctx context.Context, req *liveroomdto.GetAudienceRestrictStatusReq) (res *liveroomdto.GetAudienceRestrictStatusRes, err error) {
	return liveroom.GetAudienceRestrictStatus(ctx, req)
}

// KickAudience 主播踢出指定观众
func (c *LiveRoomAppController) KickAudience(ctx context.Context, req *liveroomdto.KickAudienceReq) (res *liveroomdto.KickAudienceRes, err error) {
	return liveroom.KickAudience(ctx, req)
}

// CancelKickBan 主播取消观众进入限制
func (c *LiveRoomAppController) CancelKickBan(ctx context.Context, req *liveroomdto.CancelKickBanReq) (res *liveroomdto.CancelKickBanRes, err error) {
	return liveroom.CancelKickBan(ctx, req)
}

// ReportLiveStartStatus 主播上报开播状态
func (c *LiveRoomAppController) ReportLiveStartStatus(ctx context.Context, req *liveroomdto.ReportLiveStartStatusReq) (res *liveroomdto.ReportLiveStartStatusRes, err error) {
	return liveroom.ReportLiveStartStatus(ctx, req)
}

// SetLiveCameraEnabled 主播开关摄像头
func (c *LiveRoomAppController) SetLiveCameraEnabled(ctx context.Context, req *liveroomdto.SetLiveCameraEnabledReq) (res *liveroomdto.SetLiveCameraEnabledRes, err error) {
	return liveroom.SetLiveCameraEnabled(ctx, req)
}

// GameRecommendList 查询直播间推荐游戏列表
func (c *LiveRoomAppController) GameRecommendList(ctx context.Context, req *liveroomdto.GetLiveRoomGameRecommendListReq) (*liveroomdto.GetLiveRoomGameRecommendListRes, error) {
	return liveroom.GetLiveRoomGameRecommendList(ctx, req)
}

// ReportAnchorCode 上报主播码成为普通主播
func (c *LiveRoomAppController) ReportAnchorCode(ctx context.Context, req *liveroomdto.ReportAnchorCodeReq) (*liveroomdto.ReportAnchorCodeRes, error) {
	return liveroom.ReportAnchorCode(ctx, req)
}

// GetLiveRoomShareText 直播间分享文案(多语言文案 + AF 链接)
func (c *LiveRoomAppController) GetLiveRoomShareText(ctx context.Context, req *liveroomdto.GetLiveRoomShareTextReq) (*liveroomdto.GetLiveRoomShareTextRes, error) {
	return shareappdownload.GetLiveRoomShareText(ctx, req)
}
