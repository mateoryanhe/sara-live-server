package apppkg

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"xr-game-server/core/httpserver"
	"xr-game-server/dao/userinfodao"
	"xr-game-server/module/ipgeo"
)

// ViewerTriggeredRisk 当前登录用户这次请求是否触发风控。
// 包风控关闭则否。开启后 Google Play 安装为是；非 Google Play 只有当前国家在解封国家里才为否。
func ViewerTriggeredRisk(ctx context.Context, userId uint64) bool {
	packageName := httpserver.GetPackageNameFromContext(ctx)
	row := GetAppPkgFromMemoryByPackageName(packageName)
	if row == nil || !row.RiskCheckEnabled {
		return false
	}
	googlePlay := false
	if userId > 0 {
		if ext := userinfodao.GetUserExtByUserId(userId); ext != nil {
			googlePlay = ext.GooglePlayInstalled
		}
	}
	return viewerTriggeredRisk(true, googlePlay, requestCountryCode(ctx), RiskCountryCodesFromMemory(packageName))
}

func viewerTriggeredRisk(riskEnabled, googlePlayInstalled bool, country string, unlockCountries []string) bool {
	if !riskEnabled {
		return false
	}
	if googlePlayInstalled {
		return true
	}
	country = strings.ToUpper(strings.TrimSpace(country))
	if country == "" {
		return true
	}
	for _, code := range unlockCountries {
		if strings.EqualFold(strings.TrimSpace(code), country) {
			return false
		}
	}
	return true
}

func requestCountryCode(ctx context.Context) string {
	r := g.RequestFromCtx(ctx)
	if r == nil {
		return ""
	}
	return ipgeo.ResolveCountryCode(strings.TrimSpace(r.GetClientIp()), r.Header.Get("CF-IPCountry"))
}
