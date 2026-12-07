package userinfo

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"xr-game-server/core/httpserver"
	"xr-game-server/core/xrpool"
	"xr-game-server/dao/userinfodao"
	"xr-game-server/dto/userinfodto"
	"xr-game-server/errercode"
	"xr-game-server/module/attrreport"
)

// ReportRegisterClientIps 写入 ipv4/ipv6/ad_info(首写). 本接口即 CompleteRegistration 唯一入口:
// 前端给了的 v4/v6 优先,缺的一侧用当次请求头 IP; type 非空才打 TJ.
func ReportRegisterClientIps(ctx context.Context, req *userinfodto.ReportRegisterClientIpsReq) (*userinfodto.ReportRegisterClientIpsRes, error) {
	if req == nil {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	userId := httpserver.GetAuthId(ctx)
	if userId == 0 {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	ipv4 := attrreport.NormalizeReportedIPv4(req.IPv4)
	ipv6 := attrreport.NormalizeReportedIPv6(req.IPv6)
	adInfo := attrreport.NormalizeReportedAdInfo(req.AdInfo)
	if ipv4 == "" && ipv6 == "" && adInfo == "" {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	row := userinfodao.SaveRegisterUrlAttrClientReport(userId, ipv4, ipv6, adInfo)
	if row == nil {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	markGooglePlayInstalledIfNeeded(userId, adInfo)
	attr := userinfodao.GetUserRegisterUrlAttrRow(userId)
	if attr == nil || strings.TrimSpace(attr.Type) == "" {
		return &userinfodto.ReportRegisterClientIpsRes{Success: true}, nil
	}
	snap := &attrreport.AfAttributionSnap{
		WebViewUserAgent: strings.TrimSpace(httpserver.GetWebViewUserAgentFromContext(ctx)),
		AdvertisingId:    strings.TrimSpace(httpserver.GetAdvertisingIdFromContext(ctx)),
		HeaderClientIP:   requestClientIP(ctx),
	}
	xrpool.AddWithRecover(gctx.New(), func(_ context.Context) {
		attrreport.TryPostCompleteRegistrationAsync(userId, snap)
	})
	return &userinfodto.ReportRegisterClientIpsRes{Success: true}, nil
}

func markGooglePlayInstalledIfNeeded(userId uint64, adInfo string) {
	if userId == 0 || !attrreport.IsGooglePlayInstallAdInfo(adInfo) {
		return
	}
	ext := userinfodao.GetUserExtByUserId(userId)
	if ext == nil || ext.GooglePlayInstalled {
		return
	}
	ext.SetGooglePlayInstalled(true)
	userinfodao.PublishUserExt(ext)
}

func requestClientIP(ctx context.Context) string {
	r := g.RequestFromCtx(ctx)
	if r == nil {
		return ""
	}
	return strings.TrimSpace(r.GetClientIp())
}
