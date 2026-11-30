package userinfo

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/os/gctx"
	"xr-game-server/core/httpserver"
	"xr-game-server/core/xrpool"
	"xr-game-server/dto/userinfodto"
	"xr-game-server/errercode"
	"xr-game-server/module/attrreport"
)

// ReportAttribution App 端上报归因信息: 校验后立即返回, syndb/内存/TJ 均在 xrpool 异步处理.
func ReportAttribution(ctx context.Context, req *userinfodto.ReportAttributionReq) (*userinfodto.ReportAttributionRes, error) {
	if req == nil {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	userId := httpserver.GetAuthId(ctx)
	if userId == 0 {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	enabled := false
	if req.AttributionEnabled != nil {
		enabled = *req.AttributionEnabled
	}
	job := &attrreport.AttributionSubmitJob{
		UserId:             userId,
		PackageName:        httpserver.GetPackageNameFromContext(ctx),
		AttributionEnabled: enabled,
		AppsFlyerDevKey:    strings.TrimSpace(req.AppsFlyerDevKey),
		Source:             strings.TrimSpace(req.Source),
		MediaSource:        strings.TrimSpace(req.MediaSource),
		Campaign:           strings.TrimSpace(req.Campaign),
		CreativeId:         strings.TrimSpace(req.CreativeId),
		WebViewUserAgent:   httpserver.GetWebViewUserAgentFromContext(ctx),
		AdvertisingId:      httpserver.GetAdvertisingIdFromContext(ctx),
	}
	xrpool.AddWithRecover(gctx.New(), func(poolCtx context.Context) {
		attrreport.ProcessAttributionSubmit(poolCtx, job)
	})
	return &userinfodto.ReportAttributionRes{Success: true}, nil
}