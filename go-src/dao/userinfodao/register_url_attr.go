package userinfodao

import (
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"xr-game-server/constants/db"
	"xr-game-server/core/cache"
	"xr-game-server/entity/user"
)

var userRegisterUrlAttrCacheMgr *cache.RowCache[*entity.UserRegisterUrlAttr]

func initUserRegisterUrlAttrDao() {
	userRegisterUrlAttrCacheMgr = cache.NewRowCache[*entity.UserRegisterUrlAttr]()
}

// FindUserRegisterUrlAttrByUserId 只读已有有效归因.
// 缓存命中(含负缓存 val=nil)不打库; 库无记录时 PublishRow(nil) 占位,避免穿透.
func FindUserRegisterUrlAttrByUserId(userId uint64) *entity.UserRegisterUrlAttr {
	if userId == 0 || userRegisterUrlAttrCacheMgr == nil {
		return nil
	}
	ctx := gctx.New()
	if cached, ok := userRegisterUrlAttrCacheMgr.GetRowCached(ctx, userId); ok {
		if cached != nil && cached.HasValues() {
			return cached
		}
		// ok && (nil 或空行) = 负缓存命中,不再查库
		if cached != nil && !cached.HasValues() {
			// 历史空行统一收成 nil 负缓存
			userRegisterUrlAttrCacheMgr.PublishRow(ctx, userId, nil)
		}
		return nil
	}
	data := GetUserRegisterUrlAttrRow(userId)
	if data == nil || !data.HasValues() {
		if data == nil {
			userRegisterUrlAttrCacheMgr.PublishRow(ctx, userId, nil)
		}
		return nil
	}
	return data
}

// PublishUserRegisterUrlAttr 原地修改后刷新缓存(会覆盖负缓存 nil)
func PublishUserRegisterUrlAttr(data *entity.UserRegisterUrlAttr) {
	if data == nil || data.ID == 0 || userRegisterUrlAttrCacheMgr == nil {
		return
	}
	userRegisterUrlAttrCacheMgr.PublishRow(gctx.New(), data.ID, data)
}

// MarkRegisterUrlAttrAbsent 注册时未上报归因: 只写负缓存(val=nil),不上库;后续 Find 命中负缓存不打库.
func MarkRegisterUrlAttrAbsent(userId uint64) {
	if userId == 0 || userRegisterUrlAttrCacheMgr == nil {
		return
	}
	userRegisterUrlAttrCacheMgr.PublishRow(gctx.New(), userId, nil)
}

// GetUserRegisterUrlAttrRow 按 userId 读取归因行(含仅 type、未 TJ 上报行); 无库记录则 nil.
func GetUserRegisterUrlAttrRow(userId uint64) *entity.UserRegisterUrlAttr {
	if userId == 0 || userRegisterUrlAttrCacheMgr == nil {
		return nil
	}
	ctx := gctx.New()
	if cached, ok := userRegisterUrlAttrCacheMgr.GetRowCached(ctx, userId); ok {
		if cached == nil {
			return nil
		}
		if cached.ID != 0 {
			return cached
		}
	}
	var data *entity.UserRegisterUrlAttr
	_ = g.Model(string(entity.TbUserRegisterUrlAttr)).Unscoped().Where(g.Map{
		string(db.IdName): userId,
	}).Scan(&data)
	if data == nil || data.ID == 0 {
		userRegisterUrlAttrCacheMgr.PublishRow(ctx, userId, nil)
		return nil
	}
	userRegisterUrlAttrCacheMgr.PublishRow(ctx, data.ID, data)
	return data
}

// SaveRegisterUrlAttr 写入/合并注册 URL 归因; 至少 type/ch/tjuserid 之一非空才落库.
// 新建后 Publish 覆盖可能存在的负缓存.
func SaveRegisterUrlAttr(userId uint64, typ, ch, tjUserId, acceptLanguage string) *entity.UserRegisterUrlAttr {
	if userId == 0 {
		return nil
	}
	typ = strings.TrimSpace(typ)
	ch = strings.TrimSpace(ch)
	tjUserId = strings.TrimSpace(tjUserId)
	acceptLanguage = strings.TrimSpace(acceptLanguage)
	if typ == "" && ch == "" && tjUserId == "" {
		return nil
	}
	row := GetUserRegisterUrlAttrRow(userId)
	if row == nil {
		row = entity.NewUserRegisterUrlAttr(userId, typ, ch, tjUserId, acceptLanguage)
		PublishUserRegisterUrlAttr(row)
		return row
	}
	if typ != "" && strings.TrimSpace(row.Type) != typ {
		row.SetType(typ)
	}
	if ch != "" && strings.TrimSpace(row.Ch) == "" {
		row.SetCh(ch)
	}
	if tjUserId != "" && strings.TrimSpace(row.TjUserId) == "" {
		row.SetTjUserId(tjUserId)
	}
	if acceptLanguage != "" && strings.TrimSpace(row.AcceptLanguage) == "" {
		row.SetAcceptLanguage(acceptLanguage)
	}
	PublishUserRegisterUrlAttr(row)
	return row
}

// SaveRegisterUrlAttrFromDevice 注册时写入 URL 归因; deviceInfo.registerAttr 为空则不上库.
func SaveRegisterUrlAttrFromDevice(userId uint64, info *entity.DeviceInfo) *entity.UserRegisterUrlAttr {
	if userId == 0 || info == nil {
		return nil
	}
	typ, ch, tjUserId, ok := info.RegisterAttr.Normalize()
	if !ok {
		return nil
	}
	return SaveRegisterUrlAttr(userId, typ, ch, tjUserId, "")
}

// SaveRegisterUrlAttrClientReport 前端上报注册 TJ: client_ipv4/v6、ad_info.
// 各字段库中已有非空值则不再覆盖(首次写入为准).
func SaveRegisterUrlAttrClientReport(userId uint64, ipv4, ipv6, adInfo string) *entity.UserRegisterUrlAttr {
	if userId == 0 {
		return nil
	}
	ipv4 = strings.TrimSpace(ipv4)
	ipv6 = strings.TrimSpace(ipv6)
	adInfo = strings.TrimSpace(adInfo)
	row := GetUserRegisterUrlAttrRow(userId)
	if ipv4 == "" && ipv6 == "" && adInfo == "" {
		return row
	}
	if row == nil {
		row = entity.NewUserRegisterUrlAttr(userId, "", "", "", "")
	}
	changed := false
	if ipv4 != "" && strings.TrimSpace(row.ClientIPv4) == "" {
		row.SetClientIPv4(ipv4)
		changed = true
	}
	if ipv6 != "" && strings.TrimSpace(row.ClientIPv6) == "" {
		row.SetClientIPv6(ipv6)
		changed = true
	}
	if adInfo != "" && strings.TrimSpace(row.AdInfo) == "" {
		row.SetAdInfo(adInfo)
		changed = true
	}
	hasClientIP := strings.TrimSpace(row.ClientIPv4) != "" || strings.TrimSpace(row.ClientIPv6) != ""
	if hasClientIP && !row.ClientIPsReported {
		row.SetClientIPsReported(true)
		changed = true
	}
	if changed {
		PublishUserRegisterUrlAttr(row)
	}
	return row
}

// SaveRegisterUrlAttrClientIPs 兼容旧调用.
func SaveRegisterUrlAttrClientIPs(userId uint64, ipv4, ipv6 string) *entity.UserRegisterUrlAttr {
	return SaveRegisterUrlAttrClientReport(userId, ipv4, ipv6, "")
}
