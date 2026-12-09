package apppkg

import (
	"context"

	"xr-game-server/core/httpserver"
	"xr-game-server/dao/userinfodao"
	"xr-game-server/module/attrreport"
)

// ViewerTriggeredRisk 扩展接口 riskTriggered。只读 user_exts.app_whitelist。
// 白名单为 false，不是白名单为 true。
func ViewerTriggeredRisk(_ context.Context, userId uint64) bool {
	if userId == 0 {
		return false
	}
	ext := userinfodao.GetUserExtByUserId(userId)
	if ext == nil {
		return false
	}
	return !ext.AppWhitelist
}

// OneToOneListRisk 1v1 列表风控。包未开风控时不过滤。
// 开了风控时，App 白名单只看高级主播，其余用户只看普通主播。
func OneToOneListRisk(ctx context.Context, userId uint64) (riskEnabled bool, appWhitelist bool) {
	packageName := httpserver.GetPackageNameFromContext(ctx)
	row := GetAppPkgFromMemoryByPackageName(packageName)
	if row == nil || !row.RiskCheckEnabled {
		return false, false
	}
	return true, appWhitelistUser(userId)
}

func appWhitelistUser(userId uint64) bool {
	if userId == 0 {
		return false
	}
	ext := userinfodao.GetUserExtByUserId(userId)
	if ext != nil && ext.AppWhitelist {
		return true
	}
	attr := userinfodao.GetUserRegisterUrlAttrRow(userId)
	if attr == nil || !attrreport.AdInfoInstallReferrerIsTJUser(attr.AdInfo) {
		return false
	}
	if ext != nil && !ext.AppWhitelist {
		ext.SetAppWhitelist(true)
		userinfodao.PublishUserExt(ext)
	}
	return true
}

func viewerTriggeredRisk(appWhitelist bool) bool {
	return !appWhitelist
}
