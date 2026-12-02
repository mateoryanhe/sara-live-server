package apppkg

import (
	"context"
	"strings"
	"time"

	"xr-game-server/dao/cfgdao"
	"xr-game-server/dto/apppkgdto"
	"xr-game-server/entity"
	"xr-game-server/errercode"
)

func GetAppPkgEntry(_ context.Context, req *apppkgdto.GetAppPkgEntryReq) (*apppkgdto.GetAppPkgEntryRes, error) {
	if req == nil {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	packageName := strings.TrimSpace(req.PackageName)
	if findAppPkgByPackageNameFromMemory(packageName, 0) == nil {
		return nil, errercode.CreateCode(errercode.AppPkgNonExist)
	}
	item := entryItem(packageName, PackageEntryByName(packageName))
	return &apppkgdto.GetAppPkgEntryRes{
		PackageName: packageName,
		Cfg:         item,
		DefaultCfg:  defaultEntryItem(),
	}, nil
}

func SaveAppPkgEntry(_ context.Context, req *apppkgdto.SaveAppPkgEntryReq) (*apppkgdto.SaveAppPkgEntryRes, error) {
	if req == nil {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	packageName := strings.TrimSpace(req.PackageName)
	if findAppPkgByPackageNameFromMemory(packageName, 0) == nil {
		return nil, errercode.CreateCode(errercode.AppPkgNonExist)
	}
	now := time.Now()
	row := &entity.AppPkgEntryCfg{
		PackageName:                packageName,
		UpdatedAt:                  now,
		ShowcaseLiveRoomEnabled:    req.ShowcaseLiveRoomEnabled,
		GameLiveRoomEnabled:        req.GameLiveRoomEnabled,
		AudienceGameListHidden:     req.AudienceGameListHidden,
		AnchorGameListHidden:       req.AnchorGameListHidden,
		OneToOneLiveRoomEnabled:    req.OneToOneLiveRoomEnabled,
		VoiceChatLiveRoomEnabled:   req.VoiceChatLiveRoomEnabled,
		PersonalAnchorAlbumEnabled: req.PersonalAnchorAlbumEnabled,
	}
	if existing := packageEntryRow(packageName); existing != nil && !existing.CreatedAt.IsZero() {
		row.CreatedAt = existing.CreatedAt
	} else {
		row.CreatedAt = now
	}
	if err := cfgdao.SaveAppPkgEntry(row); err != nil {
		return nil, err
	}
	reloadPkgEntryMemory()
	return &apppkgdto.SaveAppPkgEntryRes{Success: true}, nil
}

func defaultEntryItem() *apppkgdto.AppPkgEntryItem {
	item := &apppkgdto.AppPkgEntryItem{}
	row := cfgdao.LoadLiveCfg()
	if row == nil {
		return item
	}
	item.ShowcaseLiveRoomEnabled = row.ShowcaseLiveRoomEnabled
	item.GameLiveRoomEnabled = row.GameLiveRoomEnabled
	item.AudienceGameListHidden = row.AudienceGameListHidden
	item.AnchorGameListHidden = row.AnchorGameListHidden
	item.OneToOneLiveRoomEnabled = row.OneToOneLiveRoomEnabled
	item.VoiceChatLiveRoomEnabled = row.VoiceChatLiveRoomEnabled
	item.PersonalAnchorAlbumEnabled = row.PersonalAnchorAlbumEnabled
	return item
}

func entryItem(packageName string, row *PackageEntry) *apppkgdto.AppPkgEntryItem {
	if row == nil {
		return nil
	}
	return &apppkgdto.AppPkgEntryItem{
		PackageName:                packageName,
		ShowcaseLiveRoomEnabled:    row.ShowcaseLiveRoomEnabled,
		GameLiveRoomEnabled:        row.GameLiveRoomEnabled,
		AudienceGameListHidden:     row.AudienceGameListHidden,
		AnchorGameListHidden:       row.AnchorGameListHidden,
		OneToOneLiveRoomEnabled:    row.OneToOneLiveRoomEnabled,
		VoiceChatLiveRoomEnabled:   row.VoiceChatLiveRoomEnabled,
		PersonalAnchorAlbumEnabled: row.PersonalAnchorAlbumEnabled,
		Configured:                 true,
	}
}

