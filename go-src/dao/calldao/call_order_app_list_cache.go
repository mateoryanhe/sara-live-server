package calldao

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"xr-game-server/core/cache"
	"xr-game-server/entity/call"
)

const (
	// AppAnchorCallRecordListPageSize 主播 App 通话记录固定分页大小
	AppAnchorCallRecordListPageSize = 20
	appAnchorCallRecordCachedPages  = 2
	appAnchorCallRecordCacheMaxSize = AppAnchorCallRecordListPageSize * appAnchorCallRecordCachedPages
)

var appAnchorCallRecordListCacheMgr *cache.ListCache[*entity.CallOrder]

func initAppAnchorCallRecordListCache() {
	appAnchorCallRecordListCacheMgr = cache.NewListCache[*entity.CallOrder]()
}

func appAnchorCallRecordListCacheKey(anchorId uint64) string {
	return fmt.Sprintf("call_order_anchor_app_list:%d", anchorId)
}

func getAppAnchorCallRecordListCache(anchorId uint64) []*entity.CallOrder {
	if appAnchorCallRecordListCacheMgr == nil || anchorId == 0 {
		return make([]*entity.CallOrder, 0)
	}
	list := appAnchorCallRecordListCacheMgr.MustGetList(gctx.New(), appAnchorCallRecordListCacheKey(anchorId), func(ctx context.Context) ([]*entity.CallOrder, error) {
		return loadAppAnchorCallRecordsFromDB(anchorId, 1, appAnchorCallRecordCacheMaxSize), nil
	})
	if list == nil {
		return make([]*entity.CallOrder, 0)
	}
	return list
}

func putAppAnchorCallRecordListCache(anchorId uint64, list []*entity.CallOrder) {
	if appAnchorCallRecordListCacheMgr == nil || anchorId == 0 {
		return
	}
	if list == nil {
		list = make([]*entity.CallOrder, 0)
	}
	appAnchorCallRecordListCacheMgr.PublishList(gctx.New(), appAnchorCallRecordListCacheKey(anchorId), list)
}

func cloneCallOrderForListCache(o *entity.CallOrder) *entity.CallOrder {
	if o == nil || o.ID == 0 {
		return nil
	}
	cpy := *o
	return &cpy
}

// PrependCallOrderToAnchorAppListCache 新建通话订单后插入主播端列表缓存头部
func PrependCallOrderToAnchorAppListCache(anchorId uint64, order *entity.CallOrder) {
	if appAnchorCallRecordListCacheMgr == nil || anchorId == 0 {
		return
	}
	row := cloneCallOrderForListCache(order)
	if row == nil || row.ReceiverId != anchorId {
		return
	}
	list := getAppAnchorCallRecordListCache(anchorId)
	newList := make([]*entity.CallOrder, 0, len(list)+1)
	newList = append(newList, row)
	for _, item := range list {
		if item != nil && item.ID != row.ID {
			newList = append(newList, item)
		}
	}
	if len(newList) > appAnchorCallRecordCacheMaxSize {
		newList = newList[:appAnchorCallRecordCacheMaxSize]
	}
	putAppAnchorCallRecordListCache(anchorId, newList)
}

// UpsertCallOrderInAnchorAppListCache 订单状态变更后更新主播端列表缓存中的条目
func UpsertCallOrderInAnchorAppListCache(order *entity.CallOrder) {
	if appAnchorCallRecordListCacheMgr == nil || order == nil || order.ID == 0 {
		return
	}
	anchorId := order.ReceiverId
	if anchorId == 0 {
		return
	}
	if _, ok := appAnchorCallRecordListCacheMgr.GetListCached(gctx.New(), appAnchorCallRecordListCacheKey(anchorId)); !ok {
		return
	}
	row := cloneCallOrderForListCache(order)
	if row == nil {
		return
	}
	list := getAppAnchorCallRecordListCache(anchorId)
	updated := false
	for i, item := range list {
		if item != nil && item.ID == row.ID {
			list[i] = row
			updated = true
			break
		}
	}
	if !updated {
		newList := make([]*entity.CallOrder, 0, len(list)+1)
		newList = append(newList, row)
		newList = append(newList, list...)
		if len(newList) > appAnchorCallRecordCacheMaxSize {
			newList = newList[:appAnchorCallRecordCacheMaxSize]
		}
		list = newList
	}
	putAppAnchorCallRecordListCache(anchorId, list)
}

// GetAppAnchorCallRecordsByReceiver 分页获取主播作为接听方的视频通话订单
// 缓存2页(pageSize=20);前2页走缓存,第3页起直接查库
func GetAppAnchorCallRecordsByReceiver(anchorId uint64, page, pageSize int) []*entity.CallOrder {
	list := make([]*entity.CallOrder, 0)
	if anchorId == 0 {
		return list
	}
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = AppAnchorCallRecordListPageSize
	}
	if pageSize != AppAnchorCallRecordListPageSize {
		return loadAppAnchorCallRecordsFromDB(anchorId, page, pageSize)
	}
	if page <= appAnchorCallRecordCachedPages {
		cached := getAppAnchorCallRecordListCache(anchorId)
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
	return loadAppAnchorCallRecordsFromDB(anchorId, page, pageSize)
}

func loadAppAnchorCallRecordsFromDB(anchorId uint64, page, pageSize int) []*entity.CallOrder {
	list := make([]*entity.CallOrder, 0)
	if anchorId == 0 {
		return list
	}
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = AppAnchorCallRecordListPageSize
	}
	_ = g.Model(string(entity.TbCallOrder)).Ctx(gctx.New()).
		Where(string(entity.CallOrderReceiverId)+" = ?", anchorId).
		Where(string(entity.CallOrderCallType)+" = ?", entity.CallOrderTypeVideo).
		Order("id desc").
		Limit(pageSize).
		Offset((page - 1) * pageSize).
		Scan(&list)
	return list
}
