package shareappdownload

import (
	"strings"
	"sync/atomic"

	"xr-game-server/dao/cfgdao"
	"xr-game-server/entity/user"
)

type shareTextSnapshot struct {
	ByPackage map[string]string
	Default   string
}

var (
	shareTextCache       atomic.Value // *shareTextSnapshot
	emptyShareTextSnap   = &shareTextSnapshot{ByPackage: map[string]string{}}
	apkDownloadURL       atomic.Value // string
	pkgApkDownloadURL    atomic.Value // map[string]string
)

func reloadCfgMemory() {
	rows := cfgdao.GetAllShareAppDownloadCfg()
	shareTextCache.Store(toShareTextSnapshot(rows))
}

func getShareTextSnapshot() *shareTextSnapshot {
	v := shareTextCache.Load()
	if v == nil {
		return emptyShareTextSnap
	}
	snap, ok := v.(*shareTextSnapshot)
	if !ok || snap == nil {
		return emptyShareTextSnap
	}
	return snap
}

func toShareTextSnapshot(rows []*entity.ShareAppDownloadCfg) *shareTextSnapshot {
	snap := &shareTextSnapshot{ByPackage: make(map[string]string, len(rows))}
	for _, row := range rows {
		if row == nil || row.ID == 0 {
			continue
		}
		text := strings.TrimSpace(row.ShareText)
		pkg := strings.TrimSpace(row.PackageName)
		if pkg == "" {
			snap.Default = text
			continue
		}
		snap.ByPackage[pkg] = text
	}
	return snap
}

// GetShareTextForPackage 包名专属文案优先,否则默认行.
func GetShareTextForPackage(packageName string) string {
	pkg := strings.TrimSpace(packageName)
	snap := getShareTextSnapshot()
	if pkg != "" {
		if text, ok := snap.ByPackage[pkg]; ok {
			return text
		}
	}
	return snap.Default
}

// GetShareText 兼容旧调用:默认行文案.
func GetShareText() string {
	return GetShareTextForPackage("")
}

func storeApkDownloadURL(apkURL string) {
	apkDownloadURL.Store(strings.TrimSpace(apkURL))
}

func storePkgApkDownloadURLs(urls map[string]string) {
	if urls == nil {
		urls = map[string]string{}
	}
	pkgApkDownloadURL.Store(urls)
}

func getPkgApkDownloadURLMap() map[string]string {
	v := pkgApkDownloadURL.Load()
	if v == nil {
		return nil
	}
	m, _ := v.(map[string]string)
	return m
}

// GetDownloadUrl 默认官网 assets 最大 APK(内存).
func GetDownloadUrl() string {
	v := apkDownloadURL.Load()
	if v == nil {
		return ""
	}
	s, _ := v.(string)
	return strings.TrimSpace(s)
}

// GetDownloadUrlForPackage 包名官网 assets 最大 APK; 无则回落默认.
func GetDownloadUrlForPackage(packageName string) string {
	pkg := strings.TrimSpace(packageName)
	if m := getPkgApkDownloadURLMap(); m != nil && pkg != "" {
		if u := strings.TrimSpace(m[pkg]); u != "" {
			return u
		}
	}
	return GetDownloadUrl()
}