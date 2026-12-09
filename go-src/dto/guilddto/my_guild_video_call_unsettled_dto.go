package guilddto

import (
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"xr-game-server/core/httpserver"
)

// CMSMyGuildAnchorVideoCallRevenueLogListReq 当前登录 CMS 用户名下工会主播的未结算视频通话收入。
type CMSMyGuildAnchorVideoCallRevenueLogListReq struct {
	g.Meta `path:"/cmsMyGuildAnchorVideoCallRevenueLogList" method:"post" summary:"分页查询当前用户工会名下主播未结算收入(含0)" tags:"直播工会"`
	httpserver.CMSQueryReq
	GuildId string `json:"guildId" dc:"工会ID,空则查当前用户担任会长的全部工会"`
	RoomId  string `json:"roomId" dc:"主播用户ID,空则不限"`
}

// CMSMyGuildAnchorVideoCallRevenueLogListRes 分页应答(具体类型便于 OpenAPI/Apifox 导入).
type CMSMyGuildAnchorVideoCallRevenueLogListRes struct {
	Total int                                    `json:"total" dc:"总数"`
	Data  []*MyGuildAnchorVideoCallUnsettledItem `json:"data" dc:"列表"`
}

// MyGuildAnchorVideoCallUnsettledItem 主播未结算表中的视频通话收入。周结算后这些金额会清零。
type MyGuildAnchorVideoCallUnsettledItem struct {
	RoomId                      uint64     `json:"roomId,string" dc:"主播用户ID"`
	GuildId                     uint64     `json:"guildId,string" dc:"工会ID"`
	Nickname                    string     `json:"nickname" dc:"昵称"`
	Avatar                      string     `json:"avatar" dc:"头像"`
	TotalSocialIncome           float64    `json:"totalSocialIncome" dc:"未结算社交流水累计"`
	TotalVideoCallIncome        float64    `json:"totalVideoCallIncome" dc:"未结算视频通话收入"`
	TotalVideoCallTicketIncome  float64    `json:"totalVideoCallTicketIncome" dc:"未结算视频通话门票收入"`
	TotalVideoCallBillingIncome float64    `json:"totalVideoCallBillingIncome" dc:"未结算视频通话计费收入"`
	UpdatedAt                   *time.Time `json:"updatedAt" dc:"更新时间"`
}
