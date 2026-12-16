package liverecorddto

import (
	"github.com/gogf/gf/v2/frame/g"
	"xr-game-server/dto/accountdto"
)

// AppAnchorDailyEffectiveLiveListReq App 主播分页查询每日流水（本人 roomId）
type AppAnchorDailyEffectiveLiveListReq struct {
	g.Meta        `path:"/appAnchorDailyEffectiveLiveList" method:"post" summary:"App主播查询每日流水" tags:"直播记录"`
	Page          int    `json:"page" v:"min:1#页码从1开始" dc:"页码(从1开始,默认1)"`
	PageSize      int    `json:"pageSize" v:"max:100#单页最多100条" dc:"每页数量(默认20,最大100;前2页且为20时走缓存)"`
	LiveDateStart string `json:"liveDateStart" dc:"日期起(YYYY-MM-DD,可选;有筛选时不走列表缓存)"`
	LiveDateEnd   string `json:"liveDateEnd" dc:"日期止(YYYY-MM-DD,可选)"`
	Settled       int8   `json:"settled" dc:"结算状态(-1或不传全部,0未结算,1已结算)"`
}

// AppAnchorDailyEffectiveLiveItem App 主播每日流水条目
type AppAnchorDailyEffectiveLiveItem struct {
	ID                         string  `json:"id" dc:"日流水ID(date_roomId)"`
	LiveDate                   string  `json:"liveDate" dc:"统计日期(YYYY-MM-DD)"`
	LiveDuration               float64 `json:"liveDuration" dc:"当日有效直播时长(秒)"`
	TotalVideoCallConnectCount uint64  `json:"totalVideoCallConnectCount" dc:"当日视频通话成功接通次数"`
	TotalWsOnlineDuration      float64 `json:"totalWsOnlineDuration" dc:"当日在线时间累计(秒;工作状态且WS在线)"`
	Settled                    bool    `json:"settled" dc:"是否已周结算"`
	accountdto.LiveRoomIncomeAmountsItem
}

// AppAnchorDailyEffectiveLiveListRes App 主播每日流水分页响应
type AppAnchorDailyEffectiveLiveListRes struct {
	Page     int                                `json:"page" dc:"当前页码"`
	PageSize int                                `json:"pageSize" dc:"每页数量"`
	List     []*AppAnchorDailyEffectiveLiveItem `json:"list" dc:"每日流水列表"`
}