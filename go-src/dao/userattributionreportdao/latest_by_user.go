package userattributionreportdao

import (
	userentity "xr-game-server/entity/user"

	"github.com/gogf/gf/v2/frame/g"
)

// LatestByUserId 用户最新一条 AF 归因上报(不要求 UA/MADID 齐全).
func LatestByUserId(userId uint64) *userentity.UserAttributionReport {
	if userId == 0 {
		return nil
	}
	var list []*userentity.UserAttributionReport
	err := g.DB().Model(string(userentity.TbUserAttributionReport)).
		Where("user_id", userId).
		Order("id desc").
		Limit(1).
		Scan(&list)
	if err != nil || len(list) == 0 || list[0] == nil || list[0].ID == 0 {
		return nil
	}
	return list[0]
}