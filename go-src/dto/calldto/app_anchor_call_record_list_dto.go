package calldto

import "github.com/gogf/gf/v2/frame/g"

// AnchorCallRecordListReq App 主播分页查询视频通话记录（作为接听方）
type AnchorCallRecordListReq struct {
	g.Meta   `path:"/anchorCallRecordList" method:"post" summary:"App主播查询视频通话记录" tags:"通话"`
	Page     int `json:"page" v:"min:1#页码从1开始" dc:"页码(从1开始,默认1)"`
	PageSize int `json:"pageSize" v:"max:100#单页最多100条" dc:"每页数量(默认20,最大100;前2页且为20时走缓存)"`
}

// AnchorCallRecordItem App 主播通话记录条目
type AnchorCallRecordItem struct {
	OrderId        string  `json:"orderId" dc:"通话订单ID"`
	CallerId       string  `json:"callerId" dc:"呼叫方用户ID"`
	CallerNickname string  `json:"callerNickname" dc:"呼叫方昵称"`
	CallerAvatar   string  `json:"callerAvatar" dc:"呼叫方头像"`
	Source         uint8   `json:"source" dc:"来源(1直播间,2私信,3 1v1房间)"`
	Status         uint8   `json:"status" dc:"订单状态"`
	StatusText     string  `json:"statusText" dc:"状态文案"`
	CallStartTime  int64   `json:"callStartTime" dc:"呼叫开始时间(毫秒)"`
	AnswerTime     int64   `json:"answerTime" dc:"接听时间(毫秒,0表示未接听)"`
	OrderEndTime   int64   `json:"orderEndTime" dc:"结束时间(毫秒,0表示未结束)"`
	CallDuration   uint32  `json:"callDuration" dc:"通话时长(秒)"`
	TotalCost      float64 `json:"totalCost" dc:"总费用(钻石)"`
	PricePerMinute float64 `json:"pricePerMinute" dc:"每分钟计费"`
}

// AnchorCallRecordListRes App 主播通话记录分页响应
type AnchorCallRecordListRes struct {
	Page     int                     `json:"page" dc:"当前页码"`
	PageSize int                     `json:"pageSize" dc:"每页数量"`
	List     []*AnchorCallRecordItem `json:"list" dc:"通话记录列表"`
}
