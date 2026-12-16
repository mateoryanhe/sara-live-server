package liveroomdao

import (
	"context"
	"fmt"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"xr-game-server/core/cache"
	"xr-game-server/entity/live"
)

const (
	// AppAnchorDailyEffectiveLiveListPageSize App 主播每日流水固定分页大小
	AppAnchorDailyEffectiveLiveListPageSize = 20
	appAnchorDailyEffectiveLiveCachedPages    = 2
	appAnchorDailyEffectiveLiveCacheMaxSize   = AppAnchorDailyEffectiveLiveListPageSize * appAnchorDailyEffectiveLiveCachedPages
)

var appAnchorDailyEffectiveLiveListCacheMgr *cache.ListCache[*entity.DailyAnchorEffectiveLive]

func initAppAnchorDailyEffectiveLiveListCache() {
	appAnchorDailyEffectiveLiveListCacheMgr = cache.NewListCache[*entity.DailyAnchorEffectiveLive]()
}

func appAnchorDailyEffectiveLiveListCacheKey(anchorId uint64) string {
	return fmt.Sprintf("daily_anchor_effective_live_app_list:%d", anchorId)
}

func getAppAnchorDailyEffectiveLiveListCache(anchorId uint64) []*entity.DailyAnchorEffectiveLive {
	if appAnchorDailyEffectiveLiveListCacheMgr == nil || anchorId == 0 {
		return make([]*entity.DailyAnchorEffectiveLive, 0)
	}
	list := appAnchorDailyEffectiveLiveListCacheMgr.MustGetList(gctx.New(), appAnchorDailyEffectiveLiveListCacheKey(anchorId), func(ctx context.Context) ([]*entity.DailyAnchorEffectiveLive, error) {
		rows := loadAppDailyAnchorEffectiveLivesFromDB(anchorId, 1, appAnchorDailyEffectiveLiveCacheMaxSize)
		return mergeDailyAnchorEffectiveLivesFromCache(rows), nil
	})
	if list == nil {
		return make([]*entity.DailyAnchorEffectiveLive, 0)
	}
	return list
}

func putAppAnchorDailyEffectiveLiveListCache(anchorId uint64, list []*entity.DailyAnchorEffectiveLive) {
	if appAnchorDailyEffectiveLiveListCacheMgr == nil || anchorId == 0 {
		return
	}
	if list == nil {
		list = make([]*entity.DailyAnchorEffectiveLive, 0)
	}
	appAnchorDailyEffectiveLiveListCacheMgr.PublishList(gctx.New(), appAnchorDailyEffectiveLiveListCacheKey(anchorId), list)
}

func cloneDailyAnchorEffectiveLiveForListCache(row *entity.DailyAnchorEffectiveLive) *entity.DailyAnchorEffectiveLive {
	if row == nil || row.ID == "" {
		return nil
	}
	cpy := *row
	return &cpy
}

// UpsertDailyAnchorEffectiveLiveInAppListCache 日流水变更后更新主播 App 列表缓存
func UpsertDailyAnchorEffectiveLiveInAppListCache(row *entity.DailyAnchorEffectiveLive) {
	if appAnchorDailyEffectiveLiveListCacheMgr == nil || row == nil || row.ID == "" || row.RoomId == 0 {
		return
	}
	anchorId := row.RoomId
	if _, ok := appAnchorDailyEffectiveLiveListCacheMgr.GetListCached(gctx.New(), appAnchorDailyEffectiveLiveListCacheKey(anchorId)); !ok {
		return
	}
	item := cloneDailyAnchorEffectiveLiveForListCache(row)
	if item == nil {
		return
	}
	list := getAppAnchorDailyEffectiveLiveListCache(anchorId)
	updated := false
	for i, cached := range list {
		if cached != nil && cached.ID == item.ID {
			list[i] = item
			updated = true
			break
		}
	}
	if !updated {
		newList := make([]*entity.DailyAnchorEffectiveLive, 0, len(list)+1)
		newList = append(newList, item)
		newList = append(newList, list...)
		if len(newList) > appAnchorDailyEffectiveLiveCacheMaxSize {
			newList = newList[:appAnchorDailyEffectiveLiveCacheMaxSize]
		}
		list = newList
	}
	putAppAnchorDailyEffectiveLiveListCache(anchorId, list)
}

func appDailyEffectiveLiveListHasFilters(liveDateStart, liveDateEnd string, settled int8) bool {
	if strings.TrimSpace(liveDateStart) != "" || strings.TrimSpace(liveDateEnd) != "" {
		return true
	}
	return settled == 0 || settled == 1
}

// GetAppDailyAnchorEffectiveLivesByAnchor 分页获取主播每日流水；无日期/结算筛选且 pageSize=20 时前 2 页走缓存
func GetAppDailyAnchorEffectiveLivesByAnchor(anchorId uint64, page, pageSize int, liveDateStart, liveDateEnd string, settled int8) []*entity.DailyAnchorEffectiveLive {
	list := make([]*entity.DailyAnchorEffectiveLive, 0)
	if anchorId == 0 {
		return list
	}
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = AppAnchorDailyEffectiveLiveListPageSize
	}
	if appDailyEffectiveLiveListHasFilters(liveDateStart, liveDateEnd, settled) || pageSize != AppAnchorDailyEffectiveLiveListPageSize {
		_, rows := DailyAnchorEffectiveLiveCMSList(&DailyAnchorEffectiveLiveCMSListFilter{
			RoomId:        anchorId,
			LiveDateStart: strings.TrimSpace(liveDateStart),
			LiveDateEnd:   strings.TrimSpace(liveDateEnd),
			Settled:       settled,
			PageIndex:     page,
			PageSize:      pageSize,
		})
		return rows
	}
	if page <= appAnchorDailyEffectiveLiveCachedPages {
		cached := getAppAnchorDailyEffectiveLiveListCache(anchorId)
		start := (page - 1) * pageSize
		if start >= len(cached) {
			return list
		}
		end := start + pageSize
		if end > len(cached) {
			end = len(cached)
		}
		return cached[start:end]
	}
	return mergeDailyAnchorEffectiveLivesFromCache(loadAppDailyAnchorEffectiveLivesFromDB(anchorId, page, pageSize))
}

func loadAppDailyAnchorEffectiveLivesFromDB(anchorId uint64, page, pageSize int) []*entity.DailyAnchorEffectiveLive {
	list := make([]*entity.DailyAnchorEffectiveLive, 0)
	if anchorId == 0 {
		return list
	}
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = AppAnchorDailyEffectiveLiveListPageSize
	}
	_ = g.Model(string(entity.TbDailyAnchorEffectiveLive)).Ctx(gctx.New()).
		Where(string(entity.DailyAnchorEffectiveLiveRoomId)+" = ?", anchorId).
		Order(string(entity.DailyAnchorEffectiveLiveLiveDate) + " desc, id desc").
		Limit(pageSize).
		Offset((page - 1) * pageSize).
		Scan(&list)
	return list
}