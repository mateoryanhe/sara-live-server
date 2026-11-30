package userinfo

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/os/gctx"
	"xr-game-server/core/httpserver"
	"xr-game-server/core/xrpool"
	"xr-game-server/dao/userinfodao"
	"xr-game-server/dto/userinfodto"
	"xr-game-server/errercode"
	"xr-game-server/module/attrreport"
)

// ReportRegisterClientIps 上报 TJ 用 client_ipv4/client_ipv6; 入库后异步尝试 CompleteRegistration.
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
	if ipv4 == "" && ipv6 == "" {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	row := userinfodao.SaveRegisterUrlAttrClientIPs(userId, ipv4, ipv6)
	if row == nil {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	snap := &attrreport.AfAttributionSnap{
		WebViewUserAgent: strings.TrimSpace(httpserver.GetWebViewUserAgentFromContext(ctx)),
		AdvertisingId:    strings.TrimSpace(httpserver.GetAdvertisingIdFromContext(ctx)),
	}
	xrpool.AddWithRecover(gctx.New(), func(_ context.Context) {
		attrreport.TryPostCompleteRegistrationAsync(userId, snap)
	})
	return &userinfodto.ReportRegisterClientIpsRes{Success: true}, nil
}