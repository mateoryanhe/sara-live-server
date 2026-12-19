package apppkg

import (
	"strings"
	"sync/atomic"
	"time"

	"xr-game-server/dao/cfgdao"
	"xr-game-server/entity"
)

// PackageThirdPayVisibility 包名级第三方支付入口可见性; 无记录表示沿用 haipay_cfgs 全局.
type PackageThirdPayVisibility struct {
	TVisable   bool
	TH5Visable bool
}

type pkgThirdPayVisibilitySnapshot struct {
	byPackage map[string]*PackageThirdPayVisibility
}

var pkgThirdPayVisCache atomic.Value // *pkgThirdPayVisibilitySnapshot

func reloadPkgThirdPayVisibilityMemory() {
	rows := cfgdao.GetAllAppPkgThirdPayVisibility()
	byPackage := make(map[string]*PackageThirdPayVisibility, len(rows))
	for _, row := range rows {
		if row == nil {
			continue
		}
		name := strings.TrimSpace(row.PackageName)
		if name == "" {
			continue
		}
		byPackage[name] = &PackageThirdPayVisibility{
			TVisable:   row.TVisable,
			TH5Visable: row.TH5Visable,
		}
	}
	pkgThirdPayVisCache.Store(&pkgThirdPayVisibilitySnapshot{byPackage: byPackage})
}

// GlobalThirdPayVisibility 全局第三方支付可见性(haipay_cfgs).
func GlobalThirdPayVisibility() (tVisable, tH5Visable bool) {
	tVisable, tH5Visable = true, true
	if cfg := cfgdao.GetHaiPayCfgCached(); cfg != nil {
		tVisable = cfg.TVisable
		tH5Visable = cfg.TH5Visable
	}
	return tVisable, tH5Visable
}

// PackageThirdPayVisibilityByName 有包名独立配置时返回快照,否则 nil.
func PackageThirdPayVisibilityByName(packageName string) *PackageThirdPayVisibility {
	name := strings.TrimSpace(packageName)
	if name == "" {
		return nil
	}
	v := pkgThirdPayVisCache.Load()
	snap, _ := v.(*pkgThirdPayVisibilitySnapshot)
	if snap == nil {
		return nil
	}
	return snap.byPackage[name]
}

// ResolveThirdPayVisibilityForPackage App /sysInfo/cfg 按包名解析; 无覆盖则回落全局.
func ResolveThirdPayVisibilityForPackage(packageName string) (tVisable, tH5Visable bool) {
	tVisable, tH5Visable = GlobalThirdPayVisibility()
	if row := PackageThirdPayVisibilityByName(packageName); row != nil {
		return row.TVisable, row.TH5Visable
	}
	return tVisable, tH5Visable
}

func renameAppPkgThirdPayVisibility(oldName, newName string) {
	if oldName == newName || strings.TrimSpace(oldName) == "" {
		return
	}
	row := packageThirdPayVisibilityRow(oldName)
	if row == nil {
		return
	}
	copied := *row
	copied.PackageName = newName
	copied.UpdatedAt = time.Now()
	if err := cfgdao.SaveAppPkgThirdPayVisibility(&copied); err != nil {
		return
	}
	_ = cfgdao.DeleteAppPkgThirdPayVisibilityByPackageName(oldName)
	reloadPkgThirdPayVisibilityMemory()
}

func packageThirdPayVisibilityRow(packageName string) *entity.AppPkgThirdPayVisibilityCfg {
	name := strings.TrimSpace(packageName)
	if name == "" || PackageThirdPayVisibilityByName(name) == nil {
		return nil
	}
	for _, row := range cfgdao.GetAllAppPkgThirdPayVisibility() {
		if row != nil && strings.TrimSpace(row.PackageName) == name {
			return row
		}
	}
	return nil
}