package guilddto

import (
	"github.com/gogf/gf/v2/frame/g"
	"xr-game-server/dto/accountdto"
)

// CMSMyGuildAnchorDailyEffectiveLiveLogListReq 工会长端：指定名下主播的每日流水(复用 App 分页与缓存规则).
type CMSMyGuildAnchorDailyEffectiveLiveLogListReq struct {
	g.Meta        `path:"/cmsMyGuildAnchorDailyEffectiveLiveLogList" method:"post" summary:"工会长查询名下主播每日流水" tags:"直播工会"`
	RoomId        string `json:"roomId" v:"required#主播ID不能为空" dc:"主播用户ID(==roomId)"`
	Page          int    `json:"page" v:"min:1#页码从1开始" dc:"页码(从1开始,默认1)"`
	PageSize      int    `json:"pageSize" v:"max:100#单页最多100条" dc:"每页数量(默认20;前2页且为20时走缓存)"`
	LiveDateStart string `json:"liveDateStart" dc:"日期起(YYYY-MM-DD,可选;有筛选时不走列表缓存)"`
	LiveDateEnd   string `json:"liveDateEnd" dc:"日期止(YYYY-MM-DD,可选)"`
	Settled       int8   `json:"settled" dc:"结算状态(-1或不传全部,0未结算,1已结算)"`
}

// MyGuildAnchorDailyEffectiveLiveLogItem 每日流水条目(字段与 App appAnchorDailyEffectiveLiveList 一致).
type MyGuildAnchorDailyEffectiveLiveLogItem struct {
	ID                         string  `json:"id" dc:"日流水ID(date_roomId)"`
	LiveDate                   string  `json:"liveDate" dc:"统计日期(YYYY-MM-DD)"`
	LiveDuration               float64 `json:"liveDuration" dc:"当日有效直播时长(秒)"`
	TotalVideoCallConnectCount uint64  `json:"totalVideoCallConnectCount" dc:"当日视频通话成功接通次数"`
	TotalWsOnlineDuration      float64 `json:"totalWsOnlineDuration" dc:"当日在线时间累计(秒;工作状态且WS在线)"`
	Settled                    bool    `json:"settled" dc:"是否已周结算"`
	accountdto.LiveRoomIncomeAmountsItem
}

// CMSMyGuildAnchorDailyEffectiveLiveLogListRes 工会长每日流水分页应答.
type CMSMyGuildAnchorDailyEffectiveLiveLogListRes struct {
	Page     int                                     `json:"page" dc:"当前页码"`
	PageSize int                                     `json:"pageSize" dc:"每页数量"`
	List     []*MyGuildAnchorDailyEffectiveLiveLogItem `json:"list" dc:"每日流水列表"`
}