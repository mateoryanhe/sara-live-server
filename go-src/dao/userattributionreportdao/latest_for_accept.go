package userattributionreportdao

import (
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	userentity "xr-game-server/entity/user"
)

// LatestReadyForAcceptReport 最新一条同时具备 WebView UA 与广告 ID 的 AF 归因上报.
func LatestReadyForAcceptReport(userId uint64) *userentity.UserAttributionReport {
	if userId == 0 {
		return nil
	}
	var list []*userentity.UserAttributionReport
	err := g.DB().Model(string(userentity.TbUserAttributionReport)).
		Where("user_id", userId).
		Where("web_view_user_agent <> ?", "").
		Where("advertising_id <> ?", "").
		Order("id desc").
		Limit(1).
		Scan(&list)
	if err != nil || len(list) == 0 || list[0] == nil || list[0].ID == 0 {
		return nil
	}
	row := list[0]
	if strings.TrimSpace(row.WebViewUserAgent) == "" || strings.TrimSpace(row.AdvertisingId) == "" {
		return nil
	}
	return row
}