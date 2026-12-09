package controller

import (
	"context"
	"xr-game-server/core/httpserver"
	"xr-game-server/dto/calldto"
	"xr-game-server/module/call"
)

const CallCMSUrl = "/call"

type CallCMSController struct{}

func initCallCMSController() {
	httpserver.RegCMS(CallCMSUrl, &CallCMSController{})
}

// CMSVideoCallLogList CMS分页查询视频通话日志
func (c *CallCMSController) CMSVideoCallLogList(ctx context.Context, req *calldto.CMSVideoCallLogListReq) (res *httpserver.CMSQueryResp, err error) {
	return call.GetCMSVideoCallLogList(ctx, req)
}

// CMSCallScreenshotList CMS按订单查询1v1截屏
func (c *CallCMSController) CMSCallScreenshotList(ctx context.Context, req *calldto.CMSCallScreenshotListReq) (res *httpserver.CMSQueryResp, err error) {
	return call.GetCMSCallScreenshotList(ctx, req)
}
