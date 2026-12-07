package guilddto

import (
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"xr-game-server/core/httpserver"
)

// CMSMyGuildAnchorVideoCallRevenueLogListReq 当前登录 CMS 用户名下工会主播的未结算视频通话收入。
type CMSMyGuildAnchorVideoCallRevenueLogListReq struct {
	g.Meta `path:"/cmsMyGuildAnchorVideoCallRevenueLogList" method:"post" summary:"分页查询当前用户工会名下主播未结算视频通话收入" tags:"直播工会"`
	httpserver.CMSQueryReq
	GuildId string `json:"guildId" dc:"工会ID,空则查当前用户担任会长的全部工会"`
	RoomId  string `json:"roomId" dc:"主播用户ID,空则不限"`
}

// MyGuildAnchorVideoCallUnsettledItem 主播未结算表中的视频通话收入。周结算后这些金额会清零。
type MyGuildAnchorVideoCallUnsettledItem struct {
	RoomId                      uint64     `json:"roomId,string"`
	GuildId                     uint64     `json:"guildId,string"`
	Nickname                    string     `json:"nickname"`
	Avatar                      string     `json:"avatar"`
	TotalVideoCallIncome        float64    `json:"totalVideoCallIncome"`
	TotalVideoCallTicketIncome  float64    `json:"totalVideoCallTicketIncome"`
	TotalVideoCallBillingIncome float64    `json:"totalVideoCallBillingIncome"`
	UpdatedAt                   *time.Time `json:"updatedAt"`
}
