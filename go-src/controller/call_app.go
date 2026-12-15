package controller

import (
	"context"
	"xr-game-server/core/httpserver"
	"xr-game-server/dto/calldto"
	"xr-game-server/module/call"
)

const CallAppUrl = "/call"

type CallAppController struct{}

func initCallAppController() {
	httpserver.RegAPIHandler(CallAppUrl, "/saveCallScreenshot", handleSaveCallScreenshot)
	httpserver.RegAPI(CallAppUrl, &CallAppController{})
}

// LiveRoomCall 直播间通话呼叫
func (c *CallAppController) LiveRoomCall(ctx context.Context, req *calldto.LiveRoomCallReq) (*calldto.LiveRoomCallRes, error) {
	return call.LiveRoomCall(ctx, req)
}

// OneToOneRoomCall 1v1房间视频通话呼叫
func (c *CallAppController) OneToOneRoomCall(ctx context.Context, req *calldto.OneToOneRoomCallReq) (*calldto.OneToOneRoomCallRes, error) {
	return call.OneToOneRoomCall(ctx, req)
}

// BatchInviteLiveRoomCall 主播批量邀请观众通话
func (c *CallAppController) BatchInviteLiveRoomCall(ctx context.Context, req *calldto.BatchInviteLiveRoomCallReq) (*calldto.BatchInviteLiveRoomCallRes, error) {
	return call.BatchInviteLiveRoomCall(ctx, req)
}

// AnchorRejectCall 拒接通话
func (c *CallAppController) AnchorRejectCall(ctx context.Context, req *calldto.AnchorRejectCallReq) (*calldto.AnchorRejectCallRes, error) {
	return call.AnchorRejectCall(ctx, req)
}

// AcceptCall 同意接听通话
func (c *CallAppController) AcceptCall(ctx context.Context, req *calldto.AcceptCallReq) (*calldto.AcceptCallRes, error) {
	return call.AcceptCall(ctx, req)
}

// ConfirmCall 通话应答确认
func (c *CallAppController) ConfirmCall(ctx context.Context, req *calldto.ConfirmCallReq) (*calldto.ConfirmCallRes, error) {
	return call.ConfirmCall(ctx, req)
}

// GetCallConfirmStatus 查询对方应答确认状态
func (c *CallAppController) GetCallConfirmStatus(ctx context.Context, req *calldto.GetCallConfirmStatusReq) (*calldto.GetCallConfirmStatusRes, error) {
	return call.GetCallConfirmStatus(ctx, req)
}

// CallTimeout 呼叫超时
func (c *CallAppController) CallTimeout(ctx context.Context, req *calldto.CallTimeoutReq) (*calldto.CallTimeoutRes, error) {
	return call.CallTimeout(ctx, req)
}

// CallHeart 通话心跳
func (c *CallAppController) CallHeart(ctx context.Context, req *calldto.CallHeartReq) (*calldto.CallHeartRes, error) {
	return call.CallHeart(ctx, req)
}

// EndCall 结束通话
func (c *CallAppController) EndCall(ctx context.Context, req *calldto.EndCallReq) (*calldto.EndCallRes, error) {
	return call.EndCall(ctx, req)
}

// RepushIncomingCall 重推进行中的来电(恢复通话流程)
func (c *CallAppController) RepushIncomingCall(ctx context.Context, req *calldto.RepushIncomingCallReq) (*calldto.RepushIncomingCallRes, error) {
	return call.RepushIncomingCall(ctx, req)
}

// GetCallScreenshotInterval 查询 1v1 截屏频率，只读内存。
func (c *CallAppController) GetCallScreenshotInterval(ctx context.Context, req *calldto.GetCallScreenshotIntervalReq) (*calldto.GetCallScreenshotIntervalRes, error) {
	return call.GetCallScreenshotInterval(ctx, req)
}

// AnchorCallRecordList App 主播分页查询视频通话记录
func (c *CallAppController) AnchorCallRecordList(ctx context.Context, req *calldto.AnchorCallRecordListReq) (*calldto.AnchorCallRecordListRes, error) {
	return call.GetAnchorCallRecordList(ctx, req)
}
