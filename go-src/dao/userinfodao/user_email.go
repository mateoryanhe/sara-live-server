package userinfodao

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"xr-game-server/constants/db"
	"xr-game-server/core/cache"
	userentity "xr-game-server/entity/user"
)

var emailUserIdCacheMgr *cache.RowCache[uint64]

func initEmailUserIdCache() {
	emailUserIdCacheMgr = cache.NewRowCache[uint64]()
}

func normalizeEmailCacheKey(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// GetActiveUserIdByEmail 按绑定邮箱查未注销用户ID(带缓存);不存在返回 0.
func GetActiveUserIdByEmail(email string) uint64 {
	email = normalizeEmailCacheKey(email)
	if email == "" {
		return 0
	}
	if emailUserIdCacheMgr == nil {
		userId, _ := loadActiveUserIdByEmailFromDB(email)
		return userId
	}
	return emailUserIdCacheMgr.MustGetRow(gctx.New(), email, func(ctx context.Context) (uint64, error) {
		return loadActiveUserIdByEmailFromDB(email)
	})
}

func loadActiveUserIdByEmailFromDB(email string) (uint64, error) {
	email = normalizeEmailCacheKey(email)
	if email == "" {
		return 0, nil
	}
	// user_exts.email + accounts.cancel=0. 同一邮箱多行时取未注销里 id 最大的。
	return queryActiveUserIDByExtColumn(userentity.UserExtEmail, email)
}

// queryActiveUserIDByExtColumn 按 user_exts 列查未注销账号 id.
// 用 Value 取单列: GoFrame Scan 只接受 struct/slice, 扫进 uint64 会失败; 失败被忽略后会当成未绑定并缓存 0.
func queryActiveUserIDByExtColumn(column db.TbCol, value string) (uint64, error) {
	if column == "" || value == "" {
		return 0, nil
	}
	val, err := g.Model(string(userentity.TbUserExt)+" e").Ctx(gctx.New()).
		LeftJoin(string(userentity.TbAccount)+" a", "a.id=e.id").
		Where("e."+string(column)+" = ?", value).
		Where("IFNULL(a.cancel, 0) = 0").
		Fields("e." + string(db.IdName)).
		Order("e." + string(db.IdName) + " desc").
		Limit(1).
		Value()
	if err != nil {
		g.Log().Errorf(gctx.New(), "query active user id by %s failed: %v", column, err)
		return 0, err
	}
	if val == nil || val.IsNil() {
		return 0, nil
	}
	return val.Uint64(), nil
}

// PublishEmailUserIdCache 绑定/更新邮箱后写入 email→userId 缓存
func PublishEmailUserIdCache(email string, userId uint64) {
	email = normalizeEmailCacheKey(email)
	if email == "" || userId == 0 || emailUserIdCacheMgr == nil {
		return
	}
	emailUserIdCacheMgr.PublishRow(gctx.New(), email, userId)
}

// InvalidateEmailUserIdCache 注销或换绑时失效邮箱索引缓存
func InvalidateEmailUserIdCache(email string) {
	email = normalizeEmailCacheKey(email)
	if email == "" || emailUserIdCacheMgr == nil {
		return
	}
	emailUserIdCacheMgr.RemoveRow(gctx.New(), email)
}
