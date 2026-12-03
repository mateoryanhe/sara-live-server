package accountdao

import (
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"xr-game-server/constants/db"
	"xr-game-server/core/cache"
	"xr-game-server/core/str"
	"xr-game-server/dto/accountdto"
	"xr-game-server/entity/user"
)

var accountCacheMgr *cache.ListCache[*entity.Account]

// userListCreatedRange 解析创建时间筛选，返回 UTC 区间 [start, end)。
// "2006-01-02 15:04:05" 按 UTC 原样使用。仅日期的结束日扩展到次日 0 点。
func userListCreatedRange(startRaw, endRaw string) (time.Time, time.Time, bool) {
	start, _, okStart := parseUserListFilterTime(startRaw)
	end, endDateOnly, okEnd := parseUserListFilterTime(endRaw)
	if !okStart || !okEnd {
		return time.Time{}, time.Time{}, false
	}
	if endDateOnly {
		end = end.Add(24 * time.Hour)
	}
	if !end.After(start) {
		return time.Time{}, time.Time{}, false
	}
	return start, end, true
}

func parseUserListFilterTime(raw string) (time.Time, bool, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, false, false
	}
	if parsed, err := time.ParseInLocation("2006-01-02 15:04:05", raw, time.UTC); err == nil {
		return parsed, false, true
	}
	if parsed, err := time.ParseInLocation("2006-01-02", raw, time.UTC); err == nil {
		return parsed, true, true
	}
	return time.Time{}, false, false
}

func GetAccountById(accountId uint64) *entity.Account {
	var account *entity.Account
	g.Model(string(entity.TbAccount)).Unscoped().Where(db.IdName, accountId).Scan(&account)
	if account != nil {
		return account
	}
	return nil
}

func InitAccountDao() {
	accountCacheMgr = cache.NewListCache[*entity.Account]()
}

func GetUserInfo(req *accountdto.QueryUserInfoReq) (int, []*accountdto.UserInfoDto) {
	sql := `select  a.*,
                    u.nickname, u.phone, u.avatar, u.remark,
                    u.gold, u.diamond, u.share_code, IFNULL(u.inviter_id, 0) as inviter_id,
                    IFNULL(r.guild_id, 0) as guild_id, u.user_type, u.vip_level, u.last_login_time,
                    d.device_type, e.package_name, e.app_version,
                    IFNULL(e.can_rank, 1) as can_rank,
                    IFNULL(e.recharge_whitelist, 0) as recharge_whitelist
                    from accounts a
                    left join user_infos u on u.id = a.id
                    left join live_rooms r on r.id = a.id
                    left join user_login_devices d on d.id = a.id
                    left join user_exts e on e.id = a.id
                    where 1=1 `
	param := make([]any, 0)
	ctx := gctx.New()
	ret := make([]*accountdto.UserInfoDto, 0)
	if key := strings.TrimSpace(req.Key); key != "" {
		emailKey := strings.ToLower(key)
		sql += ` and (CAST(a.id AS CHAR) LIKE ? or a.open_id = ? or IFNULL(e.email, '') LIKE ? or e.email = ?)`
		param = append(param, "%"+key+"%", key, "%"+emailKey+"%", emailKey)
	}
	if start, end, ok := userListCreatedRange(req.StartTime, req.EndTime); ok {
		sql += ` and a.created_at >= ? and a.created_at < ?`
		param = append(param, start, end)
	}
	if req.RechargeWhitelist != nil {
		if *req.RechargeWhitelist == 1 {
			sql += ` and IFNULL(e.recharge_whitelist, 0) = 1`
		} else {
			sql += ` and IFNULL(e.recharge_whitelist, 0) = 0`
		}
	}
	if req.IsAnchor != nil {
		if *req.IsAnchor == 1 {
			sql += ` and u.user_type in (?, ?, ?)`
			param = append(param, entity.UserTypeAnchor, entity.UserTypeBotAnchor, entity.UserTypeSeniorAnchor)
		} else {
			sql += ` and IFNULL(u.user_type, 0) not in (?, ?, ?)`
			param = append(param, entity.UserTypeAnchor, entity.UserTypeBotAnchor, entity.UserTypeSeniorAnchor)
		}
	}
	sql += ` order by a.id desc`
	countSql := str.GetCountSQL(sql)
	total, _ := g.DB().GetCount(ctx, countSql, param)
	sql += ` limit ` + strconv.Itoa(req.PageSize) + ` offset ` + strconv.Itoa(req.PageOffset())
	g.DB().GetScan(ctx, &ret, sql, param)
	return total, ret
}
