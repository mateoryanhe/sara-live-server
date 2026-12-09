package guilddto

import (
	"github.com/gogf/gf/v2/frame/g"
)

// CMSMyGuildAnchorVideoCallTotalListReq 查询当前登录 CMS 用户担任会长的工会名称与社交流水累计。
type CMSMyGuildAnchorVideoCallTotalListReq struct {
	g.Meta `path:"/cmsMyGuildAnchorVideoCallTotalList" method:"post" summary:"查询当前用户工会名称与社交流水累计" tags:"直播工会"`
}

// MyGuildSocialIncomeItem 工会名称 + 未结算社交流水累计。
type MyGuildSocialIncomeItem struct {
	GuildName         string  `json:"guildName" dc:"工会名称"`
	TotalSocialIncome float64 `json:"totalSocialIncome" dc:"工会社交流水累计(未结算,礼物/付费弹幕/视频通话等)"`
}

// CMSMyGuildAnchorVideoCallTotalListRes 当前用户担任会长的工会列表。
type CMSMyGuildAnchorVideoCallTotalListRes struct {
	List []*MyGuildSocialIncomeItem `json:"list" dc:"当前CMS用户作为会长管理的工会"`
}
