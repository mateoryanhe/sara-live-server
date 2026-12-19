package apppkg

import (
	"strings"
	"sync/atomic"
	"time"

	"xr-game-server/dao/cfgdao"
	"xr-game-server/entity"
)

// PackageGooglePlayOrderVerify 包名级 Google Play 验单开关; 无记录表示沿用全局(默认校验).
type PackageGooglePlayOrderVerify struct {
	VerifyEnabled bool
}

type pkgGooglePlayOrderVerifySnapshot struct {
	byPackage map[string]*PackageGooglePlayOrderVerify
}

var pkgGooglePlayOrderVerifyCache atomic.Value // *pkgGooglePlayOrderVerifySnapshot

func reloadPkgGooglePlayOrderVerifyMemory() {
	rows := cfgdao.GetAllAppPkgGooglePlayOrderVerify()
	byPackage := make(map[string]*PackageGooglePlayOrderVerify, len(rows))
	for _, row := range rows {
		if row == nil {
			continue
		}
		name := strings.TrimSpace(row.PackageName)
		if name == "" {
			continue
		}
		byPackage[name] = &PackageGooglePlayOrderVerify{VerifyEnabled: row.VerifyEnabled}
	}
	pkgGooglePlayOrderVerifyCache.Store(&pkgGooglePlayOrderVerifySnapshot{byPackage: byPackage})
}

// PackageGooglePlayOrderVerifyByName 有包名独立配置时返回快照,否则 nil.
func PackageGooglePlayOrderVerifyByName(packageName string) *PackageGooglePlayOrderVerify {
	name := strings.TrimSpace(packageName)
	if name == "" {
		return nil
	}
	v := pkgGooglePlayOrderVerifyCache.Load()
	snap, _ := v.(*pkgGooglePlayOrderVerifySnapshot)
	if snap == nil {
		return nil
	}
	return snap.byPackage[name]
}

// GooglePlayOrderVerifyEnabledForPackage 全局默认校验; 包名配置 VerifyEnabled=false 时关闭.
func GooglePlayOrderVerifyEnabledForPackage(packageName string) bool {
	if row := PackageGooglePlayOrderVerifyByName(packageName); row != nil {
		return row.VerifyEnabled
	}
	return true
}

func renameAppPkgGooglePlayOrderVerify(oldName, newName string) {
	if oldName == newName || strings.TrimSpace(oldName) == "" {
		return
	}
	row := packageGooglePlayOrderVerifyRow(oldName)
	if row == nil {
		return
	}
	copied := *row
	copied.PackageName = newName
	copied.UpdatedAt = time.Now()
	if err := cfgdao.SaveAppPkgGooglePlayOrderVerify(&copied); err != nil {
		return
	}
	_ = cfgdao.DeleteAppPkgGooglePlayOrderVerifyByPackageName(oldName)
	reloadPkgGooglePlayOrderVerifyMemory()
}

func packageGooglePlayOrderVerifyRow(packageName string) *entity.AppPkgGooglePlayOrderVerifyCfg {
	name := strings.TrimSpace(packageName)
	if name == "" || PackageGooglePlayOrderVerifyByName(name) == nil {
		return nil
	}
	for _, row := range cfgdao.GetAllAppPkgGooglePlayOrderVerify() {
		if row != nil && strings.TrimSpace(row.PackageName) == name {
			return row
		}
	}
	return nil
}