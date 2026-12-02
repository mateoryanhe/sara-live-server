package apppkg

import (
	"strings"
	"sync/atomic"
	"time"

	"xr-game-server/dao/cfgdao"
	"xr-game-server/entity"
)

// PackageEntry 包名级 App 入口开关; 无记录表示沿用直播配置.
type PackageEntry struct {
	ShowcaseLiveRoomEnabled    bool
	GameLiveRoomEnabled        bool
	AudienceGameListHidden     bool
	AnchorGameListHidden       bool
	OneToOneLiveRoomEnabled    bool
	VoiceChatLiveRoomEnabled   bool
	PersonalAnchorAlbumEnabled bool
}

type pkgEntrySnapshot struct {
	byPackage map[string]*PackageEntry
}

var (
	pkgEntryCache     atomic.Value // *pkgEntrySnapshot
	emptyPkgEntrySnap = &pkgEntrySnapshot{byPackage: map[string]*PackageEntry{}}
)

func reloadPkgEntryMemory() {
	rows := cfgdao.GetAllAppPkgEntry()
	byPackage := make(map[string]*PackageEntry, len(rows))
	for _, row := range rows {
		if row == nil {
			continue
		}
		name := strings.TrimSpace(row.PackageName)
		if name == "" {
			continue
		}
		byPackage[name] = &PackageEntry{
			ShowcaseLiveRoomEnabled:    row.ShowcaseLiveRoomEnabled,
			GameLiveRoomEnabled:        row.GameLiveRoomEnabled,
			AudienceGameListHidden:     row.AudienceGameListHidden,
			AnchorGameListHidden:       row.AnchorGameListHidden,
			OneToOneLiveRoomEnabled:    row.OneToOneLiveRoomEnabled,
			VoiceChatLiveRoomEnabled:   row.VoiceChatLiveRoomEnabled,
			PersonalAnchorAlbumEnabled: row.PersonalAnchorAlbumEnabled,
		}
	}
	pkgEntryCache.Store(&pkgEntrySnapshot{byPackage: byPackage})
}

// PackageEntryByName 包名有独立入口配置时返回快照,否则 nil.
func PackageEntryByName(packageName string) *PackageEntry {
	name := strings.TrimSpace(packageName)
	if name == "" {
		return nil
	}
	v := pkgEntryCache.Load()
	snap, _ := v.(*pkgEntrySnapshot)
	if snap == nil {
		return nil
	}
	return snap.byPackage[name]
}

func renameAppPkgEntry(oldName, newName string) {
	if oldName == newName || strings.TrimSpace(oldName) == "" {
		return
	}
	row := packageEntryRow(oldName)
	if row == nil {
		return
	}
	copied := *row
	copied.PackageName = newName
	copied.UpdatedAt = time.Now()
	if err := cfgdao.SaveAppPkgEntry(&copied); err != nil {
		return
	}
	_ = cfgdao.DeleteAppPkgEntryByPackageName(oldName)
	reloadPkgEntryMemory()
}

func packageEntryRow(packageName string) *entity.AppPkgEntryCfg {
	name := strings.TrimSpace(packageName)
	if name == "" || PackageEntryByName(name) == nil {
		return nil
	}
	for _, row := range cfgdao.GetAllAppPkgEntry() {
		if row != nil && strings.TrimSpace(row.PackageName) == name {
			return row
		}
	}
	return nil
}
