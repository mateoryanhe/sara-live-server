package guilddto

import (
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"xr-game-server/core/httpserver"
)

// CMSMyGuildAnchorVideoCallTotalListReq 当前登录 CMS 用户名下工会主播的未结算视频通话累计。周结算清零。
type CMSMyGuildAnchorVideoCallTotalListReq struct {
	g.Meta `path:"/cmsMyGuildAnchorVideoCallTotalList" method:"post" summary:"分页查询当前用户工会名下主播未结算视频通话累计" tags:"直播工会"`
	httpserver.CMSQueryReq
	GuildId string `json:"guildId" dc:"工会ID,空则查当前用户担任会长的全部工会"`
	RoomId  string `json:"roomId" dc:"主播用户ID,空则不限"`
}

// MyGuildAnchorVideoCallTotalItem 未结算表里累计到本周的视频通话收入。周结算后清零。
type MyGuildAnchorVideoCallTotalItem struct {
	RoomId                      uint64     `json:"roomId,string"`
	GuildId                     uint64     `json:"guildId,string"`
	Nickname                    string     `json:"nickname"`
	Avatar                      string     `json:"avatar"`
	TotalVideoCallIncome        float64    `json:"totalVideoCallIncome"`
	TotalVideoCallTicketIncome  float64    `json:"totalVideoCallTicketIncome"`
	TotalVideoCallBillingIncome float64    `json:"totalVideoCallBillingIncome"`
	UpdatedAt                   *time.Time `json:"updatedAt"`
}
