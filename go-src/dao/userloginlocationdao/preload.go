package userloginlocationdao

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"xr-game-server/entity/user"
)

const preloadLoginLocationChunk = 500

// PreloadLoginLocationsToCache 启动时批量预热 user_login_locations 行缓存（按 user_id）。
func PreloadLoginLocationsToCache(userIds []uint64) {
	if len(userIds) == 0 || loginLocationCacheMgr == nil {
		return
	}

	ctx := gctx.New()
	unique := dedupeUserIds(userIds)
	for i := 0; i < len(unique); i += preloadLoginLocationChunk {
		end := i + preloadLoginLocationChunk
		if end > len(unique) {
			end = len(unique)
		}
		preloadLoginLocationChunkToCache(ctx, unique[i:end])
	}
	g.Log().Infof(ctx, "preload user login locations done, userIds=%d", len(unique))
}

func dedupeUserIds(userIds []uint64) []uint64 {
	seen := make(map[uint64]struct{}, len(userIds))
	unique := make([]uint64, 0, len(userIds))
	for _, userId := range userIds {
		if userId == 0 {
			continue
		}
		if _, ok := seen[userId]; ok {
			continue
		}
		seen[userId] = struct{}{}
		unique = append(unique, userId)
	}
	return unique
}

func preloadLoginLocationChunkToCache(ctx context.Context, userIds []uint64) {
	if len(userIds) == 0 {
		return
	}
	rows := make([]*entity.UserLoginLocation, 0, len(userIds))
	if err := g.Model(string(entity.TbUserLoginLocation)).Ctx(ctx).
		WhereIn(string(entity.UserLoginLocationUserId), userIds).
		Scan(&rows); err != nil {
		g.Log().Errorf(ctx, "preload user login locations chunk failed: %v", err)
		return
	}

	loaded := make(map[uint64]struct{}, len(rows))
	for _, row := range rows {
		if row == nil || row.UserId == 0 {
			continue
		}
		if cached, ok := loginLocationCacheMgr.GetRowCached(ctx, row.UserId); ok && cached != nil {
			loaded[row.UserId] = struct{}{}
			continue
		}
		loginLocationCacheMgr.PublishRow(ctx, row.UserId, row)
		loaded[row.UserId] = struct{}{}
	}
	for _, userId := range userIds {
		if _, ok := loaded[userId]; ok {
			continue
		}
		if cached, ok := loginLocationCacheMgr.GetRowCached(ctx, userId); ok && cached != nil {
			continue
		}
		loginLocationCacheMgr.PublishRow(ctx, userId, entity.NewUserLoginLocation(userId))
	}
}