package userattributionreportdao

import (
	"github.com/gogf/gf/v2/os/gctx"
	userentity "xr-game-server/entity/user"
	"xr-game-server/core/cache"
)

var latestUserAttributionCache *cache.RowCache[*userentity.UserAttributionReport]

func init() {
	latestUserAttributionCache = cache.NewRowCache[*userentity.UserAttributionReport]()
}

// PublishLatestUserAttribution submitAttribution 写入 syndb 后同步刷新用户最新 AF 快照(按 userId).
func PublishLatestUserAttribution(row *userentity.UserAttributionReport) {
	if row == nil || row.UserId == 0 || latestUserAttributionCache == nil {
		return
	}
	latestUserAttributionCache.PublishRow(gctx.New(), row.UserId, row)
}

// GetLatestUserAttributionFromMemory 仅从内存读取该用户最近一次 AF 上报快照.
func GetLatestUserAttributionFromMemory(userId uint64) *userentity.UserAttributionReport {
	if userId == 0 || latestUserAttributionCache == nil {
		return nil
	}
	v, ok := latestUserAttributionCache.GetRowCached(gctx.New(), userId)
	if !ok || v == nil || v.UserId == 0 {
		return nil
	}
	return v
}