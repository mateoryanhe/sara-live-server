package liveroomdto

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"xr-game-server/dto/liverecorddto"
)

// CreateLiveRoomReq 创建直播间(主播ID由鉴权中间件提供)
type CreateLiveRoomReq struct {
	g.Meta            `path:"/create" method:"post" mime:"multipart/form-data" summary:"创建直播间" tags:"直播间"`
	Title             string            `json:"title"   dc:"直播间标题"`
	Cover             *ghttp.UploadFile `json:"cover"  type:"file" dc:"封面图片文件"`
	Notice            string            `json:"notice" dc:"公告"`
	Category          uint8             `json:"category"  dc:"分类(1=hot,2=game,5=语聊房,默认1)"`
	VoiceChatMicMode  uint8             `json:"voiceChatMicMode" dc:"语聊上麦方式(1=自由,2=申请,3=房主单麦;category=5时有效,默认1)"`
	VoiceChatMicSeatCount uint8         `json:"voiceChatMicSeatCount" dc:"语聊麦位总数(含主播位;category=5时有效,2~25,0或不传=默认25)"`
	TagId             uint64            `json:"tagId,string"  dc:"直播间标签ID"`
	GameCodes         []string          `json:"gameCodes" p:"gameCodes" dc:"推荐游戏编码列表(仅游戏直播间category=2时有效)"`
	Ticket            float64           `json:"ticket" v:"min:0#视频通话门票价格不能小于0" dc:"直播间来源视频通话门票价格(钻石)"`
	Billing           float64           `json:"billing" dc:"视频通话价格(每分钟钻石)"`
	PrivateInviteType uint8             `json:"privateInviteType" v:"in:0,1,3#视频通话邀请类型不合法" dc:"视频通话邀请类型(1=接受所有人,3=拒绝所有人,0或不传时category=1默认3其他默认1)"`
}

type CreateLiveRoomRes struct {
	RoomId  string `json:"roomId"  dc:"直播间ID"`
	GuildId string `json:"guildId" dc:"所属工会ID"`
}

// CreateOneToOneRoomReq App 开通或更新 1v1 房间(展示资料与计费独立于普通直播间)
type CreateOneToOneRoomReq struct {
	g.Meta   `path:"/createOneToOne" method:"post" summary:"开通1v1房间" tags:"直播间"`
	Billing  float64 `json:"billing" v:"min:0#通话单价不能小于0" dc:"1v1通话每分钟钻石"`
	Title string `json:"title" dc:"1v1房间标题"`
	Cover string `json:"cover" dc:"1v1封面对象名(需先上传)"`
	TagId uint64 `json:"tagId,string" dc:"标签ID"`
}

type CreateOneToOneRoomRes struct {
	RoomId string `json:"roomId" dc:"房间ID(同主播用户ID)"`
}

// UploadOneToOneCoverRes App 上传 1v1 封面(纯上传,不写头像/相册)
type UploadOneToOneCoverRes struct {
	Url   string `json:"url" dc:"1v1封面完整URL"`
	Cover string `json:"cover" dc:"1v1封面对象名(传给 createOneToOne 的 cover)"`
}

// GetOneToOneRoomReq App 按主播ID查询 1v1 房间池配置
type GetOneToOneRoomReq struct {
	g.Meta   `path:"/getOneToOne" method:"post" summary:"查询1v1房间配置" tags:"直播间"`
	AnchorId uint64 `json:"anchorId" v:"required|min:1#主播ID不能为空|主播ID无效" dc:"主播用户ID(同直播间ID)"`
}

type GetOneToOneRoomRes struct {
	RoomId       string  `json:"roomId" dc:"房间ID(同主播用户ID)"`
	Status       uint8   `json:"status" dc:"1v1池状态(0=下架,1=上架)"`
	Billing      float64 `json:"billing" dc:"1v1通话每分钟钻石"`
	Title   string `json:"title" dc:"1v1房间标题"`
	Cover   string `json:"cover" dc:"1v1封面URL"`
	TagId   string `json:"tagId" dc:"标签ID"`
	TagName      string  `json:"tagName" dc:"标签名称"`
	OnlineStatus uint8   `json:"onlineStatus" dc:"主播WebSocket在线状态(1=在线,2=离线)"`
	CallCount    uint64  `json:"callCount" dc:"累计1v1视频通话接通次数"`
}

// StartLiveReq 开播(主播自身)
type StartLiveReq struct {
	g.Meta `path:"/startLive" method:"post" summary:"开播" tags:"直播间"`
}

type StartLiveRes struct {
}

// StopLiveReq 下播(主播自身)
type StopLiveReq struct {
	g.Meta `path:"/stopLive" method:"post" summary:"下播" tags:"直播间"`
}

type StopLiveRes struct {
	LiveRecord *liverecorddto.AppLiveRecordItem `json:"liveRecord" dc:"本场直播记录数据"`
}

// UpdateCoverReq 修改封面(主播自身)
type UpdateCoverReq struct {
	g.Meta `path:"/updateCover" method:"post" summary:"修改直播间封面" tags:"直播间"`
	Cover  string `json:"cover" v:"max-length:255#封面URL最长255字符" dc:"封面图URL(允许空字符串清空)"`
}

type UpdateCoverRes struct {
	Success bool `json:"success"`
}

// UpdateNoticeReq 修改公告(主播自身)
type UpdateNoticeReq struct {
	g.Meta `path:"/updateNotice" method:"post" summary:"修改直播间公告" tags:"直播间"`
	Notice string `json:"notice" v:"max-length:512#公告最长512字符" dc:"公告内容(允许空字符串清空)"`
}

type UpdateNoticeRes struct {
	Success bool `json:"success"`
}

// JoinRoomReq 加入直播间(在线玩家登记)
type JoinRoomReq struct {
	g.Meta `path:"/join" method:"post" summary:"加入直播间" tags:"直播间"`
	RoomId uint64 `json:"roomId" v:"required#直播间ID不能为空" dc:"直播间ID"`
}

type JoinRoomRes struct {
	OnlineId          string `json:"onlineId"          dc:"在线记录ID(userId_roomId)"`
	OnlineCount       int    `json:"onlineCount"       dc:"当前在线人数"`
	SysTime           int64  `json:"sysTime,string"`
	KickBanned        bool   `json:"kickBanned"        dc:"是否处于踢出封禁期(封禁期内未真正进房)"`
	KickTime          int64  `json:"kickTime"          dc:"最近踢出时间(秒,0表示无)"`
	KickBanExpireAt   int64  `json:"kickBanExpireAt"   dc:"踢出封禁截止时间(秒,0表示无)"`
	KickRemainSeconds int64  `json:"kickRemainSeconds" dc:"踢出封禁剩余秒数"`
}

// LeaveRoomReq 离开直播间
type LeaveRoomReq struct {
	g.Meta `path:"/leave" method:"post" summary:"离开直播间" tags:"直播间"`
	RoomId uint64 `json:"roomId" v:"required#直播间ID不能为空" dc:"直播间ID"`
}

type LeaveRoomRes struct {
	OnlineCount int   `json:"onlineCount" dc:"当前在线人数"`
	SysTime     int64 `json:"sysTime,string"`
}

// GetLiveRecordReq 按直播间ID查询本场直播记录
type GetLiveRecordReq struct {
	g.Meta `path:"/getLiveRecord" method:"post" summary:"查询本场直播记录" tags:"直播间"`
	RoomId uint64 `json:"roomId" v:"required#直播间ID不能为空" dc:"直播间ID"`
}

type GetLiveRecordRes struct {
	RoomId       string                           `json:"roomId"       dc:"直播间ID"`
	LiveRecordId string                           `json:"liveRecordId" dc:"本场直播记录ID"`
	LiveRecord   *liverecorddto.AppLiveRecordItem `json:"liveRecord"   dc:"本场直播记录数据"`
}

// GetOnlineUserListReq 分页查询直播间在线玩家列表
type GetOnlineUserListReq struct {
	g.Meta   `path:"/onlineList" method:"post" summary:"分页查询直播间在线玩家" tags:"直播间"`
	RoomId   uint64 `json:"roomId"   v:"required#直播间ID不能为空" dc:"直播间ID"`
	Page     int    `json:"page"     v:"min:1#页码从1开始" dc:"页码(从1开始,默认1)"`
	PageSize int    `json:"pageSize" v:"max:100#单页最多100条" dc:"每页数量(默认20,最大100)"`
}

// OnlineUserItem 在线玩家条目
type OnlineUserItem struct {
	UserId      string  `json:"userId"   dc:"用户ID"`
	Nickname    string  `json:"nickname" dc:"昵称"`
	Avatar      string  `json:"avatar"   dc:"头像URL(已拼资源域名)"`
	FlagIcon    string  `json:"flagIcon" dc:"国旗完整URL(与getUserInfo一致,无则空)"`
	JoinedAt    string  `json:"joinedAt" dc:"最近一次加入时间(秒)"`
	JoinedUnix  int64   `json:"joinedUnix" dc:"最近一次加入时间(秒)"`
	Muted       bool    `json:"muted"    dc:"是否被禁言"`
	VipLevel    uint32  `json:"vipLevel" dc:"VIP等级"`
	TotalReward float64 `json:"totalReward" dc:"打赏累计(钻石,含礼物与付费弹幕)"`
	Gender      uint8   `json:"gender"   dc:"性别(0未知,1男,2女)"`
	Age         int     `json:"age"      dc:"年龄(未设置出生日期时为0)"`
}

type GetOnlineUserListRes struct {
	Total    int               `json:"total"    dc:"在线总人数"`
	Page     int               `json:"page"     dc:"当前页码"`
	PageSize int               `json:"pageSize" dc:"每页数量"`
	List     []*OnlineUserItem `json:"list"     dc:"玩家列表"`
	SysTime  int64             `json:"sysTime"`
}

// AudienceListRefreshPushItem 观众列表刷新推送载荷(排序后的在线观众列表)
type AudienceListRefreshPushItem struct {
	RoomId      uint64            `json:"roomId,string"      dc:"直播间ID"`
	OnlineCount int               `json:"onlineCount" dc:"当前在线人数"`
	UpdatedAt   int64             `json:"updatedAt"   dc:"列表刷新时间(毫秒)"`
	List        []*OnlineUserItem `json:"list"        dc:"排序后的在线观众列表"`
}

// GetVipOnlineUserListReq 分页查询直播间VIP在线玩家列表
type GetVipOnlineUserListReq struct {
	g.Meta   `path:"/vipOnlineList" method:"post" summary:"分页查询直播间VIP在线玩家" tags:"直播间"`
	RoomId   uint64 `json:"roomId"   v:"required#直播间ID不能为空" dc:"直播间ID"`
	Page     int    `json:"page"     v:"min:1#页码从1开始" dc:"页码(从1开始,默认1)"`
	PageSize int    `json:"pageSize" v:"max:100#单页最多100条" dc:"每页数量(默认20,最大100)"`
}

type GetVipOnlineUserListRes = GetOnlineUserListRes

// SendGiftReq App端送礼请求
type SendGiftReq struct {
	g.Meta `path:"/sendGift" method:"post" summary:"直播间送礼" tags:"直播间"`
	RoomId uint64 `json:"roomId" v:"required#直播间ID不能为空" dc:"直播间ID"`
	GiftId uint64 `json:"giftId" v:"required#礼物ID不能为空" dc:"礼物ID"`
	Count  int    `json:"count"  v:"required|min:1|max:9999#送礼数量不合法|送礼数量需大于0|单次最多9999" dc:"送礼数量"`
}

// GiftSenderBrief 送礼用户基础信息(App 展示/推送)
type GiftSenderBrief struct {
	UserId   uint64 `json:"userId,string" dc:"用户ID"`
	Nickname string `json:"nickname"      dc:"昵称"`
	Avatar   string `json:"avatar"        dc:"头像URL"`
	VipLevel uint32 `json:"vipLevel"      dc:"VIP等级"`
}

// SendGiftRes App端送礼响应
type SendGiftRes struct {
	Cost                float64          `json:"cost"    dc:"本次实际消耗钻石数"`
	Diamond             float64          `json:"diamond" dc:"剩余钻石余额"`
	Sender              *GiftSenderBrief `json:"sender,omitempty" dc:"送礼用户基础信息"`
	LuckyGiftRtp          float64          `json:"luckyGiftRtp,omitempty" dc:"幸运礼物RTP快照(%)(仅幸运礼物)"`
	LuckyGiftPayout       float64          `json:"luckyGiftPayout,omitempty" dc:"幸运礼物返奖钻石(仅幸运礼物)"`
	LuckyGiftMultiplier   uint32           `json:"luckyGiftMultiplier,omitempty" dc:"幸运礼物返奖倍数(仅幸运礼物)"`
	LuckyGiftTierType     string           `json:"luckyGiftTierType,omitempty" dc:"返奖挡位类型(low/medium/high,未中奖为空)"`
	LuckyGiftTierSummary  *LuckyGiftBatchSummary `json:"luckyGiftTierSummary,omitempty" dc:"连抽各挡位累加(独立判奖)"`
}

// SendGiftToAnchorReq App端给指定主播送礼
type SendGiftToAnchorReq struct {
	g.Meta   `path:"/sendGiftToAnchor" method:"post" summary:"给指定主播送礼" tags:"直播间"`
	AnchorId uint64 `json:"anchorId,string" v:"required|min:1#主播ID不能为空|主播ID无效" dc:"主播用户ID"`
	GiftId   uint64 `json:"giftId" v:"required#礼物ID不能为空" dc:"礼物ID"`
	Count    int    `json:"count"  v:"required|min:1|max:9999#送礼数量不合法|送礼数量需大于0|单次最多9999" dc:"送礼数量"`
}

// SendGiftToAnchorRes App端给指定主播送礼响应
type SendGiftToAnchorRes struct {
	Cost                float64          `json:"cost"    dc:"本次实际消耗钻石数"`
	Diamond             float64          `json:"diamond" dc:"剩余钻石余额"`
	Sender              *GiftSenderBrief `json:"sender,omitempty" dc:"送礼用户基础信息"`
	LuckyGiftRtp          float64          `json:"luckyGiftRtp,omitempty" dc:"幸运礼物RTP快照(%)(仅幸运礼物)"`
	LuckyGiftPayout       float64          `json:"luckyGiftPayout,omitempty" dc:"幸运礼物返奖钻石(仅幸运礼物)"`
	LuckyGiftMultiplier   uint32           `json:"luckyGiftMultiplier,omitempty" dc:"幸运礼物返奖倍数(仅幸运礼物)"`
	LuckyGiftTierType     string           `json:"luckyGiftTierType,omitempty" dc:"返奖挡位类型(low/medium/high,未中奖为空)"`
	LuckyGiftTierSummary  *LuckyGiftBatchSummary `json:"luckyGiftTierSummary,omitempty" dc:"连抽各挡位累加(独立判奖)"`
}

// GiftPushItem 推送给房间在线用户的送礼广播载荷
type GiftPushItem struct {
	RoomId       uint64  `json:"roomId,string"      dc:"直播间ID"`
	SenderId     uint64  `json:"senderId,string"    dc:"送礼用户ID"`
	SenderName   string  `json:"senderName"  dc:"送礼用户昵称"`
	SenderAvatar string  `json:"senderAvatar" dc:"送礼用户头像"`
	VipLevel     uint32  `json:"vipLevel"    dc:"VIP等级"`
	Sender       *GiftSenderBrief `json:"sender,omitempty" dc:"送礼用户基础信息(与上述字段一致)"`
	GiftId       uint64  `json:"giftId,string"      dc:"礼物ID"`
	GiftName     string  `json:"giftName"    dc:"礼物名称"`
	GiftIcon     string  `json:"giftIcon"    dc:"礼物图标"`
	GiftAnim     string  `json:"giftAnim"    dc:"礼物动画"`
	UnitPrice    float64 `json:"unitPrice"   dc:"礼物单价"`
	Count               int     `json:"count"       dc:"赠送数量"`
	TotalCost           float64 `json:"totalCost"   dc:"总消耗钻石数"`
	SentAt              int64   `json:"sentAt"      dc:"发送时间(秒)"`
	CategoryType        uint8   `json:"categoryType" dc:"礼物分类(0普通,1幸运)"`
	LuckyGiftRtp          float64 `json:"luckyGiftRtp,omitempty" dc:"幸运礼物RTP快照(%)"`
	LuckyGiftMultiplier   uint32  `json:"luckyGiftMultiplier,omitempty" dc:"返奖倍数"`
	LuckyGiftPayout       float64 `json:"luckyGiftPayout,omitempty" dc:"返奖钻石"`
	LuckyGiftTierType     string  `json:"luckyGiftTierType,omitempty" dc:"返奖挡位类型(low/medium/high)"`
	LuckyGiftTierSummary  *LuckyGiftBatchSummary `json:"luckyGiftTierSummary,omitempty" dc:"连抽各挡位累加(独立判奖)"`
}

// LuckyGiftTierWinSummaryDTO 某一挡位中奖次数与返奖合计
type LuckyGiftTierWinSummaryDTO struct {
	WinCount        int                              `json:"winCount" dc:"该挡位中奖次数"`
	TotalPayout     float64                          `json:"totalPayout" dc:"该挡位返奖钻石合计"`
	MaxMultiplier   uint32                           `json:"maxMultiplier,omitempty" dc:"该挡位最高中奖倍数"`
	MultiplierItems []*LuckyGiftTierMultiplierItemDTO `json:"multiplierItems,omitempty" dc:"该挡位按倍数明细"`
}

// LuckyGiftTierMultiplierItemDTO 挡位内单一倍数的中奖累加
type LuckyGiftTierMultiplierItemDTO struct {
	Multiplier  uint32  `json:"multiplier" dc:"返奖倍数"`
	WinCount    int     `json:"winCount" dc:"该倍数中奖次数"`
	TotalPayout float64 `json:"totalPayout" dc:"该倍数返奖钻石合计"`
}

// LuckyGiftBatchSummary 幸运礼物连抽累加(HTTP/推送共用)
type LuckyGiftBatchSummary struct {
	TotalPayout float64                     `json:"totalPayout" dc:"返奖钻石合计"`
	Low         *LuckyGiftTierWinSummaryDTO `json:"low,omitempty" dc:"低档"`
	Medium      *LuckyGiftTierWinSummaryDTO `json:"medium,omitempty" dc:"中档"`
	High        *LuckyGiftTierWinSummaryDTO `json:"high,omitempty" dc:"高档"`
}

// DirectGiftPushItem 给指定主播送礼推送载荷(仅发送者与主播可见)
type DirectGiftPushItem struct {
	RoomId       uint64  `json:"roomId,string"      dc:"直播间ID(主播ID)"`
	AnchorId     uint64  `json:"anchorId,string"    dc:"主播用户ID"`
	SenderId     uint64  `json:"senderId,string"    dc:"送礼用户ID"`
	SenderName   string  `json:"senderName"  dc:"送礼用户昵称"`
	SenderAvatar string  `json:"senderAvatar" dc:"送礼用户头像"`
	VipLevel     uint32  `json:"vipLevel"    dc:"VIP等级"`
	Sender       *GiftSenderBrief `json:"sender,omitempty" dc:"送礼用户基础信息(与上述字段一致)"`
	GiftId       uint64  `json:"giftId,string"      dc:"礼物ID"`
	GiftName     string  `json:"giftName"    dc:"礼物名称"`
	GiftIcon     string  `json:"giftIcon"    dc:"礼物图标"`
	GiftAnim     string  `json:"giftAnim"    dc:"礼物动画"`
	UnitPrice    float64 `json:"unitPrice"   dc:"礼物单价"`
	Count        int     `json:"count"       dc:"赠送数量"`
	TotalCost           float64 `json:"totalCost"   dc:"总消耗钻石数"`
	SentAt              int64   `json:"sentAt"      dc:"发送时间(秒)"`
	CategoryType        uint8   `json:"categoryType" dc:"礼物分类(0普通,1幸运)"`
	LuckyGiftRtp          float64 `json:"luckyGiftRtp,omitempty" dc:"幸运礼物RTP快照(%)"`
	LuckyGiftMultiplier   uint32  `json:"luckyGiftMultiplier,omitempty" dc:"返奖倍数"`
	LuckyGiftPayout       float64 `json:"luckyGiftPayout,omitempty" dc:"返奖钻石"`
	LuckyGiftTierType     string  `json:"luckyGiftTierType,omitempty" dc:"返奖挡位类型(low/medium/high)"`
	LuckyGiftTierSummary  *LuckyGiftBatchSummary `json:"luckyGiftTierSummary,omitempty" dc:"连抽各挡位累加(独立判奖)"`
}

// LuckyGiftPayoutPushItem 幸运礼物返奖通知(按挡位 type 路由推送范围)
type LuckyGiftPayoutPushItem struct {
	RoomId              uint64           `json:"roomId,string" dc:"直播间ID"`
	Sender              *GiftSenderBrief `json:"sender" dc:"送礼用户基础信息"`
	GiftId              uint64           `json:"giftId,string" dc:"礼物ID"`
	GiftName            string           `json:"giftName" dc:"礼物名称"`
	GiftIcon            string           `json:"giftIcon" dc:"礼物图标"`
	Count               int              `json:"count" dc:"赠送数量"`
	TotalCost           float64          `json:"totalCost" dc:"总消耗钻石"`
	LuckyGiftRtp        float64          `json:"luckyGiftRtp" dc:"RTP快照(%)"`
	LuckyGiftMultiplier uint32           `json:"luckyGiftMultiplier" dc:"返奖倍数"`
	LuckyGiftPayout     float64          `json:"luckyGiftPayout" dc:"返奖钻石"`
	LuckyGiftTierType   string           `json:"luckyGiftTierType" dc:"飘屏路由挡位(取本次最高中奖挡位)"`
	LuckyGiftTierSummary *LuckyGiftBatchSummary `json:"luckyGiftTierSummary,omitempty" dc:"各挡位中奖次数与返奖合计(有返奖才推送)"`
	SentAt              int64            `json:"sentAt" dc:"发送时间(秒)"`
}

// SetAudienceMuteReq 主播对指定观众禁言/解禁
type SetAudienceMuteReq struct {
	g.Meta `path:"/setAudienceMute" method:"post" summary:"主播对观众禁言/解禁" tags:"直播间"`
	UserId uint64 `json:"userId" v:"required#观众用户ID不能为空" dc:"被操作的观众用户ID"`
	Muted  bool   `json:"muted"  dc:"true禁言,false解禁"`
}

type SetAudienceMuteRes struct {
	Success bool `json:"success"`
}

// AudienceMutePushItem 观众禁言状态推送载荷
type AudienceMutePushItem struct {
	RoomId string `json:"roomId" dc:"直播间ID"`
	UserId string `json:"userId" dc:"观众用户ID"`
	Muted  bool   `json:"muted"  dc:"是否被禁言"`
}

// CancelAudienceMuteReq 主播取消观众禁言
type CancelAudienceMuteReq struct {
	g.Meta `path:"/cancelAudienceMute" method:"post" summary:"主播取消观众禁言" tags:"直播间"`

	UserId uint64 `json:"userId" v:"required#观众用户ID不能为空" dc:"被取消禁言的观众用户ID"`
}

type CancelAudienceMuteRes struct {
	Success bool `json:"success"`
}

// GetAudienceRestrictStatusReq 查询观众禁言与被踢状态
type GetAudienceRestrictStatusReq struct {
	g.Meta `path:"/getAudienceRestrictStatus" method:"post" summary:"查询观众禁言与被踢状态" tags:"直播间"`
	RoomId uint64 `json:"roomId" v:"required#直播间ID不能为空" dc:"直播间ID"`
	UserId uint64 `json:"userId" v:"required#观众用户ID不能为空" dc:"观众用户ID(主播可查任意观众,观众仅可查自己)"`
}

type GetAudienceRestrictStatusRes struct {
	RoomId            string `json:"roomId"            dc:"直播间ID"`
	UserId            string `json:"userId"            dc:"观众用户ID"`
	Muted             bool   `json:"muted"             dc:"是否被禁言"`
	KickBanned        bool   `json:"kickBanned"        dc:"是否处于踢出封禁期"`
	KickTime          int64  `json:"kickTime"          dc:"最近踢出时间(秒,0表示无)"`
	KickBanExpireAt   int64  `json:"kickBanExpireAt"   dc:"踢出封禁截止时间(秒,0表示无)"`
	KickRemainSeconds int64  `json:"kickRemainSeconds" dc:"踢出封禁剩余秒数"`
}

// KickAudienceReq 主播踢出指定观众
type KickAudienceReq struct {
	g.Meta `path:"/kickAudience" method:"post" summary:"主播踢出观众" tags:"直播间"`
	UserId uint64 `json:"userId" v:"required#观众用户ID不能为空" dc:"被踢出的观众用户ID"`
}

type KickAudienceRes struct {
	Success bool `json:"success"`
}

// AudienceKickPushItem 观众被踢出推送载荷
type AudienceKickPushItem struct {
	RoomId     string `json:"roomId"     dc:"直播间ID"`
	UserId     string `json:"userId"     dc:"观众用户ID"`
	KickTime   int64  `json:"kickTime"   dc:"踢出时间(秒)"`
	BanSeconds int64  `json:"banSeconds" dc:"禁止再次进入时长(秒)"`
}

// CancelKickBanReq 主播取消观众进入限制
type CancelKickBanReq struct {
	g.Meta `path:"/cancelKickBan" method:"post" summary:"主播取消观众进入限制" tags:"直播间"`
	UserId uint64 `json:"userId" v:"required#观众用户ID不能为空" dc:"被取消限制的观众用户ID"`
}

type CancelKickBanRes struct {
	Success bool `json:"success"`
}

// AudienceKickCancelPushItem 取消进入限制推送载荷
type AudienceKickCancelPushItem struct {
	RoomId string `json:"roomId" dc:"直播间ID"`
	UserId string `json:"userId" dc:"观众用户ID"`
}

// AudienceJoinPushItem 观众进入直播间广播载荷
type AudienceJoinPushItem struct {
	RoomId      string `json:"roomId"       dc:"直播间ID"`
	UserId      string `json:"userId"       dc:"观众用户ID"`
	Nickname    string `json:"nickname"     dc:"观众昵称"`
	Avatar      string `json:"avatar"       dc:"观众头像"`
	VipLevel    uint32 `json:"vipLevel"     dc:"VIP等级"`
	OnlineCount int    `json:"onlineCount"  dc:"当前在线人数"`
	JoinedAt    int64  `json:"joinedAt"     dc:"进入时间(秒)"`
}

// AudienceLeavePushItem 观众离开直播间广播载荷
type AudienceLeavePushItem struct {
	RoomId      string `json:"roomId"      dc:"直播间ID"`
	UserId      string `json:"userId"      dc:"观众用户ID"`
	Nickname    string `json:"nickname"    dc:"观众昵称"`
	Avatar      string `json:"avatar"      dc:"观众头像"`
	VipLevel    uint32 `json:"vipLevel"    dc:"VIP等级"`
	OnlineCount int    `json:"onlineCount" dc:"当前在线人数"`
	LeftAt      int64  `json:"leftAt"      dc:"离开时间(秒)"`
}

// SendChatReq App端向直播间发送文字消息
type SendChatReq struct {
	g.Meta  `path:"/sendChat" method:"post" summary:"直播间文字消息" tags:"直播间"`
	RoomId  uint64 `json:"roomId"  v:"required#直播间ID不能为空" dc:"直播间ID"`
	Content string `json:"content"  dc:"文字内容"`
}

// SendChatRes App端发送文字消息响应
type SendChatRes struct {
	Success bool `json:"success"`
}

// SendPrivateRoomChatReq App端私密房文字消息
type SendPrivateRoomChatReq struct {
	g.Meta   `path:"/sendPrivateRoomChat" method:"post" summary:"私密房文字消息" tags:"直播间"`
	TargetId uint64 `json:"targetId,string" v:"required|min:1#目标用户ID不能为空|目标用户ID无效" dc:"目标用户ID"`
	Content  string `json:"content"  dc:"文字内容"`
}

// SendPrivateRoomChatRes App端私密房文字消息响应
type SendPrivateRoomChatRes struct {
	Success bool `json:"success"`
}

// PrivateRoomChatPushItem 私密房文字消息推送载荷(仅发送者与目标用户可见)
type PrivateRoomChatPushItem struct {
	RoomId       string `json:"roomId"       dc:"私密房直播间ID(主播ID)"`
	TargetId     string `json:"targetId"     dc:"目标用户ID"`
	SenderId     string `json:"senderId"     dc:"发送用户ID"`
	SenderName   string `json:"senderName"   dc:"发送用户昵称"`
	SenderAvatar string `json:"senderAvatar" dc:"发送用户头像"`
	VipLevel     uint32 `json:"vipLevel"     dc:"VIP等级"`
	Content      string `json:"content"      dc:"文字内容"`
	SentAt       int64  `json:"sentAt"       dc:"发送时间(秒)"`
}

// SendPaidDanmakuReq App端发送付费弹幕
type SendPaidDanmakuReq struct {
	g.Meta  `path:"/sendPaidDanmaku" method:"post" summary:"直播间付费弹幕" tags:"直播间"`
	RoomId  uint64 `json:"roomId"  v:"required#直播间ID不能为空" dc:"直播间ID"`
	Content string `json:"content"  dc:"弹幕内容"`
}

// SendPaidDanmakuRes App端发送付费弹幕响应
type SendPaidDanmakuRes struct {
	Success bool    `json:"success"`
	Cost    float64 `json:"cost"    dc:"本次消耗钻石数"`
	Diamond float64 `json:"diamond" dc:"剩余钻石余额"`
}

// PaidDanmakuPushItem 推送给房间在线用户的付费弹幕载荷
type PaidDanmakuPushItem struct {
	RoomId       string  `json:"roomId"       dc:"直播间ID"`
	SenderId     string  `json:"senderId"     dc:"发送用户ID"`
	SenderName   string  `json:"senderName"   dc:"发送用户昵称"`
	SenderAvatar string  `json:"senderAvatar" dc:"发送用户头像"`
	VipLevel     uint32  `json:"vipLevel"     dc:"VIP等级"`
	Content      string  `json:"content"      dc:"弹幕内容"`
	UnitPrice    float64 `json:"unitPrice"    dc:"单价(钻石)"`
	Cost         float64 `json:"cost"         dc:"本次消耗(钻石)"`
	SentAt       int64   `json:"sentAt"       dc:"发送时间(秒)"`
}

// ChatPushItem 推送给房间在线用户的文字消息载荷
type ChatPushItem struct {
	RoomId       string `json:"roomId"       dc:"直播间ID"`
	SenderId     string `json:"senderId"     dc:"发送用户ID"`
	SenderName   string `json:"senderName"   dc:"发送用户昵称"`
	SenderAvatar string `json:"senderAvatar" dc:"发送用户头像"`
	VipLevel     uint32 `json:"vipLevel"     dc:"VIP等级"`
	Content      string `json:"content"      dc:"文字内容"`
	SentAt       int64  `json:"sentAt"       dc:"发送时间(秒)"`
}

// GetLiveRoomReq 查询直播间(公开)
type GetLiveRoomReq struct {
	g.Meta `path:"/get" method:"post" summary:"查询直播间" tags:"直播间"`
	RoomId uint64 `json:"roomId" v:"required#直播间ID不能为空" dc:"直播间ID"`
}

type GetLiveRoomRes struct {
	RoomId                      string  `json:"roomId"   dc:"直播间ID(同主播用户ID)"`
	GuildId                     string  `json:"guildId"  dc:"所属工会ID"`
	Title                       string  `json:"title"    dc:"直播间标题"`
	Cover                       string  `json:"cover"    dc:"封面图URL"`
	Notice                      string  `json:"notice"   dc:"公告"`
	Status                      uint8   `json:"status"   dc:"状态(0未开播,1直播中)"`
	Category                    uint8   `json:"category" dc:"分类(1=hot,2=game,3=语聊房)"`
	VoiceChatMicMode            uint8   `json:"voiceChatMicMode" dc:"语聊上麦方式(1=自由,2=申请,3=房主单麦;非语聊房为0)"`
	VoiceChatMicSeatCount       uint8   `json:"voiceChatMicSeatCount" dc:"语聊麦位总数(含主播位;非语聊房为0)"`
	TagId                       string  `json:"tagId" dc:"直播间标签ID"`
	TagName                     string  `json:"tagName" dc:"直播间标签名称"`
	Ticket                      float64 `json:"ticket" dc:"直播间来源视频通话门票价格(钻石;CMS关闭「视频通话扣门票」时下发的值为0)"`
	Billing                     float64 `json:"billing" dc:"视频通话价格(每分钟钻石)"`
	PrivateInviteType           uint8   `json:"privateInviteType" dc:"视频通话邀请类型(1=接受所有人,3=拒绝所有人)"`
	AllowCallIcon               bool    `json:"allowCallIcon" dc:"1v1通话按钮;CMS oneToOneLiveRoomEnabled且主播one_to_one_rooms上架"`
	CreateAt                    int64   `json:"createAt" dc:"创建时间(秒)"`
	OnlineCount                 int     `json:"onlineCount" dc:"在线观众人数(不含主播)"`
	TotalVideoCallIncome        float64 `json:"totalVideoCallIncome" dc:"累计视频通话收益(仅主播本人查询时返回)"`
	TotalVideoCallTicketIncome  float64 `json:"totalVideoCallTicketIncome" dc:"累计视频通话门票收益(仅主播本人查询时返回)"`
	TotalVideoCallBillingIncome float64 `json:"totalVideoCallBillingIncome" dc:"累计视频通话计费收益(仅主播本人查询时返回)"`
	IsBotAnchor                 bool    `json:"isBotAnchor" dc:"是否机器人主播"`
	IsTest                      bool    `json:"isTest" dc:"是否测试机器人主播"`
	CloudPlayerVideo            string  `json:"cloudPlayerVideo" dc:"云播视频地址"`
	UserType                    uint8   `json:"userType" dc:"主播用户类型(7=高级主播)"`
}

// AnchorBanPushItem 主播封禁推送载荷(推送给主播及直播间在线观众)
type AnchorBanPushItem struct {
	RoomId       string `json:"roomId"       dc:"直播间ID"`
	AnchorId     string `json:"anchorId"     dc:"主播用户ID"`
	BanApplyTime int64  `json:"banApplyTime" dc:"封禁截止时间(秒)"`
	BannedAt     int64  `json:"bannedAt"     dc:"封禁操作时间(秒)"`
	BanReason    string `json:"banReason"    dc:"封禁原因"`
}

// AnchorStopLivePushItem 主播下播推送载荷(全服广播)
type AnchorStopLivePushItem struct {
	RoomId       string `json:"roomId"       dc:"直播间ID"`
	AnchorId     string `json:"anchorId"     dc:"主播用户ID"`
	LiveRecordId string `json:"liveRecordId" dc:"本场直播记录ID"`
	StoppedAt    int64  `json:"stoppedAt"    dc:"下播时间(秒)"`
}

// AnchorStartLivePushItem 主播开播推送载荷(全服广播)
type AnchorStartLivePushItem struct {
	RoomId       string `json:"roomId"       dc:"直播间ID"`
	AnchorId     string `json:"anchorId"     dc:"主播用户ID"`
	LiveRecordId string `json:"liveRecordId" dc:"本场直播记录ID"`
	StartedAt    int64  `json:"startedAt"    dc:"开播时间(秒)"`
}

// LiveRecordTotalIncomePushItem 本场直播总收益推送载荷(房间内全体在线用户,含主播)
type LiveRecordTotalIncomePushItem struct {
	RoomId       string  `json:"roomId"       dc:"直播间ID"`
	LiveRecordId string  `json:"liveRecordId" dc:"本场直播记录ID"`
	TotalIncome  float64 `json:"totalIncome"  dc:"本场直播总收益(钻石)"`
}

// GameWinPushItem 直播间游戏赢钱广播(房间内全体在线用户,含主播)
type GameWinPushItem struct {
	RoomId    uint64  `json:"roomId,string"    dc:"直播间ID"`
	UserId    uint64  `json:"userId,string"    dc:"赢钱用户ID"`
	Nickname  string  `json:"nickname"  dc:"用户昵称"`
	GameId    string  `json:"gameId"    dc:"游戏ID/编码"`
	GameName  string  `json:"gameName"  dc:"游戏名称"`
	WinAmount float64 `json:"winAmount" dc:"赢的金额(金币)"`
}

// ReportAnchorCodeReq App 上报主播码成为普通主播
type ReportAnchorCodeReq struct {
	g.Meta     `path:"/reportAnchorCode" method:"post" summary:"上报主播码成为普通主播" tags:"直播间"`
	AnchorCode string `json:"anchorCode" v:"required#主播码不能为空" dc:"主播码"`
}

type ReportAnchorCodeRes struct {
	Success bool `json:"success"`
}
