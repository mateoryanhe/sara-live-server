package livecfg

import (
	"context"

	"xr-game-server/core/httpserver"
	"xr-game-server/module/apppkg"
)

func packageEntry(ctx context.Context) *apppkg.PackageEntry {
	if ctx == nil {
		return nil
	}
	return apppkg.PackageEntryByName(httpserver.GetPackageNameFromContext(ctx))
}

func ShowcaseLiveRoomEnabledFor(ctx context.Context) bool {
	if row := packageEntry(ctx); row != nil {
		return row.ShowcaseLiveRoomEnabled
	}
	return IsShowcaseLiveRoomEnabled()
}

func GameLiveRoomEnabledFor(ctx context.Context) bool {
	if row := packageEntry(ctx); row != nil {
		return row.GameLiveRoomEnabled
	}
	return IsGameLiveRoomEnabled()
}

func VoiceChatLiveRoomEnabledFor(ctx context.Context) bool {
	if row := packageEntry(ctx); row != nil {
		return row.VoiceChatLiveRoomEnabled
	}
	return IsVoiceChatLiveRoomEnabled()
}

func OneToOneLiveRoomEnabledFor(ctx context.Context) bool {
	if row := packageEntry(ctx); row != nil {
		return row.OneToOneLiveRoomEnabled
	}
	return IsOneToOneLiveRoomEnabled()
}

func PersonalAnchorAlbumEnabledFor(ctx context.Context) bool {
	if row := packageEntry(ctx); row != nil {
		return row.PersonalAnchorAlbumEnabled
	}
	return IsPersonalAnchorAlbumEnabled()
}

func AudienceGameListHiddenFor(ctx context.Context) bool {
	if row := packageEntry(ctx); row != nil {
		return row.AudienceGameListHidden
	}
	return IsAudienceGameListHidden()
}

func AnchorGameListHiddenFor(ctx context.Context) bool {
	if row := packageEntry(ctx); row != nil {
		return row.AnchorGameListHidden
	}
	return IsAnchorGameListHidden()
}
