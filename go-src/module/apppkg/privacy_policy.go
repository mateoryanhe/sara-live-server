package apppkg

import (
	"strings"
	"sync/atomic"

	"xr-game-server/dao/cfgdao"
	"xr-game-server/entity"
)

type pkgPrivacySnapshot struct {
	byPackage map[string]*entity.AppPkgPrivacyPolicyCfg
}

var (
	pkgPrivacyCache     atomic.Value // *pkgPrivacySnapshot
	emptyPkgPrivacySnap = &pkgPrivacySnapshot{byPackage: map[string]*entity.AppPkgPrivacyPolicyCfg{}}
)

func reloadPkgPrivacyMemory() {
	rows := cfgdao.GetAllAppPkgPrivacyPolicy()
	byPackage := make(map[string]*entity.AppPkgPrivacyPolicyCfg, len(rows))
	for _, row := range rows {
		if row == nil || strings.TrimSpace(row.PackageName) == "" {
			continue
		}
		name := strings.TrimSpace(row.PackageName)
		if name == "" {
			continue
		}
		byPackage[name] = row
	}
	pkgPrivacyCache.Store(&pkgPrivacySnapshot{byPackage: byPackage})
}

func pkgPrivacyByName(packageName string) *entity.AppPkgPrivacyPolicyCfg {
	name := strings.TrimSpace(packageName)
	if name == "" {
		return nil
	}
	v := pkgPrivacyCache.Load()
	snap, _ := v.(*pkgPrivacySnapshot)
	if snap == nil {
		return nil
	}
	return snap.byPackage[name]
}

func pickPkgURL(packageName string, field func(*entity.AppPkgPrivacyPolicyCfg) string, fallback string) string {
	row := pkgPrivacyByName(packageName)
	if row == nil || field == nil {
		return fallback
	}
	if v := strings.TrimSpace(field(row)); v != "" {
		return v
	}
	return fallback
}

// ResolvePrivacyPolicyUrl 包级非空优先,否则用全局隐私政策 fallback.
func ResolvePrivacyPolicyUrl(packageName, fallback string) string {
	return pickPkgURL(packageName, func(r *entity.AppPkgPrivacyPolicyCfg) string { return r.PrivacyPolicyUrl }, fallback)
}

// ResolveTermsOfServiceUrl 包级非空优先,否则用全局用户协议 fallback.
func ResolveTermsOfServiceUrl(packageName, fallback string) string {
	return pickPkgURL(packageName, func(r *entity.AppPkgPrivacyPolicyCfg) string { return r.TermsOfServiceUrl }, fallback)
}

func ResolveCreatorTermsUrl(packageName, fallback string) string {
	return pickPkgURL(packageName, func(r *entity.AppPkgPrivacyPolicyCfg) string { return r.CreatorTermsUrl }, fallback)
}

func ResolveRoomOwnerTermsUrl(packageName, fallback string) string {
	return pickPkgURL(packageName, func(r *entity.AppPkgPrivacyPolicyCfg) string { return r.RoomOwnerTermsUrl }, fallback)
}

func ResolveVipDescUrl(packageName, fallback string) string {
	return pickPkgURL(packageName, func(r *entity.AppPkgPrivacyPolicyCfg) string { return r.VipDescUrl }, fallback)
}

func ResolveAboutSiteUrl(packageName, fallback string) string {
	return pickPkgURL(packageName, func(r *entity.AppPkgPrivacyPolicyCfg) string { return r.AboutSiteUrl }, fallback)
}

func ResolveSafetyCenterUrl(packageName, fallback string) string {
	return pickPkgURL(packageName, func(r *entity.AppPkgPrivacyPolicyCfg) string { return r.SafetyCenterUrl }, fallback)
}
