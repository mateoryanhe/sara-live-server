package userinfodto

import (
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"xr-game-server/constants/userstatus"
)

// GetUserInfoReq 查询当前登录用户的基础信息
type GetUserInfoReq struct {
	g.Meta `path:"/get" method:"post" summary:"获取用户基础信息" tags:"用户基础信息"`
	UserId uint64 `json:"userId"`
}

type GetUserInfoRes struct {
	UserId        uint64  `json:"userId,string"`
	Nickname      string  `json:"nickname"`
	Phone         string  `json:"phone"`
	Avatar        string  `json:"avatar"`
	Remark        string  `json:"remark"`
	Gold          float64 `json:"gold"`
	Diamond       float64 `json:"diamond"`
	ShareCode     string  `json:"shareCode" dc:"分享内容(文案\\n邀请码\\n短链;字段名兼容App)"`
	VipLevel      uint32  `json:"vipLevel"`
	IsAnchor      bool    `json:"isAnchor" dc:"是否主播"`
	UserType      uint8   `json:"userType" dc:"用户类型(0普通,1普通主播,2机器人主播,7高级主播)"`
	PrettyId      uint64  `json:"prettyId,string" dc:"靓号"`
	Gender        uint8   `json:"gender" dc:"性别(0未知,1男,2女)"`
	Birthday      string  `json:"birthday" dc:"出生日期(YYYY-MM-DD,空表示未设置)"`
	FollowCount   int     `json:"followCount" dc:"用户关注数"`
	FollowerCount int     `json:"followerCount" dc:"用户粉丝数"`
	FollowStatus  uint8   `json:"followStatus" dc:"关注状态(0未关注,1已关注,2互为好友)"`
	TotalIncome   float64 `json:"totalIncome" dc:"未结算累计总收益(钻石，包含社交流水及游戏金币折算收益)"`
	Age           int64   `json:"age"`
	FlagIcon      string  `json:"flagIcon" dc:"国旗完整URL(按注册/登录国家简码+当前国旗版本,无则空)"`
	CountryNameEn string  `json:"countryNameEn" dc:"国家英文全称(静态国家表NameEn,与flagIcon同源简码,无则空)"`
}

// GetUserExtReq 查询用户扩展信息
type GetUserExtReq struct {
	g.Meta `path:"/getUserExt" method:"post" summary:"获取用户扩展信息" tags:"用户基础信息"`
	UserId uint64 `json:"userId" dc:"用户ID,不传则查当前登录用户"`
}

type GetUserExtRes struct {
	UserId                uint64                `json:"userId,string"`
	Channel               uint                  `json:"channel" dc:"登录渠道：1=测试，2=手机号，3=机器人主播，4=设备码，5=CMS短视频作者，6=H5设备码，7=邮箱，8=币商，9=Firebase"`
	UserStatus            userstatus.UserStatus `json:"userStatus" dc:"用户状态：1=在线，2=开播，3=离线"`
	PrettyId              uint64                `json:"prettyId,string" dc:"靓号"`
	CanRank               bool                  `json:"canRank" dc:"是否可上排行榜"`
	PackageName           string                `json:"packageName" dc:"注册包名"`
	AppVersion            string                `json:"appVersion" dc:"注册版本号"`
	FollowCount           uint64                `json:"followCount" dc:"当前关注数"`
	FollowerCount         uint64                `json:"followerCount" dc:"当前粉丝数"`
	CancelCode            string                `json:"cancelCode" dc:"注销码"`
	CancelCodeExpireAt    *time.Time            `json:"cancelCodeExpireAt" dc:"注销码过期时间"`
	FirstRecharge         bool                  `json:"firstRecharge" dc:"是否首次充值(未首充为true)"`
	EmailBound            bool                  `json:"emailBound" dc:"是否已绑定邮箱"`
	Email                 string                `json:"email" dc:"已绑定邮箱(user_exts.email),未绑定为空"`
	FirebaseBound         bool                  `json:"firebaseBound" dc:"是否已绑定Firebase账号"`
	InviterId             uint64                `json:"inviterId,string" dc:"邀请者用户ID(0为无)"`
	ShortVideoViewCount   uint64                `json:"shortVideoViewCount" dc:"累计短视频观看人数"`
	ShortVideoTotalIncome float64               `json:"shortVideoTotalIncome" dc:"累计短视频收入总额(钻石)"`
	ShortVideoLikeCount   uint64                `json:"shortVideoLikeCount" dc:"累计短视频点赞总数"`
	ShareCode             string                `json:"shareCode" dc:"分享码(user_infos.share_code 原始值)"`
	RiskTriggered         bool                  `json:"riskTriggered" dc:"当前登录用户是否触发风控(与被查询userId无关;只看user_exts.app_whitelist,白名单为false)"`
}

// ReportAnchorWorkStatusReq 主播上报工作状态(仅主播本人).
type ReportAnchorWorkStatusReq struct {
	g.Meta `path:"/reportAnchorWorkStatus" method:"post" summary:"主播上报工作状态" tags:"用户基础信息"`
	Status uint8 `json:"status" v:"required|in:0,1#工作状态不能为空|工作状态仅支持0离线或1工作" dc:"0=离线,1=工作"`
}

type ReportAnchorWorkStatusRes struct {
	Status uint8 `json:"status" dc:"当前主播工作状态"`
}

// UpdateGenderReq 修改性别
type UpdateGenderReq struct {
	g.Meta `path:"/updateGender" method:"post" summary:"修改用户性别" tags:"用户基础信息"`
	Gender uint8 `json:"gender" v:"required#性别不能为空" dc:"性别(0未知,1男,2女)"`
}

type UpdateGenderRes struct {
	Gender uint8 `json:"gender"`
}

// UpdateBirthdayReq 修改出生日期
type UpdateBirthdayReq struct {
	g.Meta   `path:"/updateBirthday" method:"post" summary:"修改用户出生日期" tags:"用户基础信息"`
	Birthday string `json:"birthday" v:"required#出生日期不能为空" dc:"出生日期,格式YYYY-MM-DD"`
}

type UpdateBirthdayRes struct {
	Birthday string `json:"birthday"`
}

// UpdateNicknameReq 修改昵称
type UpdateNicknameReq struct {
	g.Meta   `path:"/updateNickname" method:"post" summary:"修改用户昵称" tags:"用户基础信息"`
	Nickname string `json:"nickname" v:"required#昵称不能为空" dc:"用户昵称"`
}

type UpdateNicknameRes struct {
	Nickname string `json:"nickname"`
}

// UpdateRemarkReq 修改备注(个人简介)
type UpdateRemarkReq struct {
	g.Meta `path:"/updateRemark" method:"post" summary:"修改用户备注" tags:"用户基础信息"`
	Remark string `json:"remark" v:"max-length:255#备注最长255字符" dc:"用户备注(可空表示清空)"`
}

type UpdateRemarkRes struct {
	Remark string `json:"remark"`
}

// GetCurrencyLogReq 查询用户货币流水
type GetCurrencyLogReq struct {
	g.Meta    `path:"/getCurrencyLog" method:"post" summary:"获取用户货币流水" tags:"用户基础信息"`
	UserId    uint64 `json:"userId" v:"required#用户ID不能为空" dc:"用户ID"`
	PageIndex int    `json:"pageIndex" dc:"页码,从1开始,默认1"`
	PageSize  int    `json:"pageSize" dc:"每页数量,默认20"`
}

type CurrencyLogItem struct {
	Id           uint64  `json:"id"`
	UserId       uint64  `json:"userId"`
	Type         uint8   `json:"type"`   // 1金币 2钻石
	Action       uint8   `json:"action"` // 1加 2减
	Amount       float64 `json:"amount"`
	Before       float64 `json:"before"`
	After        float64 `json:"after"`
	Reason       uint8   `json:"reason"`     // 货币变动原因枚举,参见 constants/currency.Reason
	ReasonText   string  `json:"reasonText"` // 按 Accept-Language 本地化文案
	GameId       string  `json:"gameId"`
	GameName     string  `json:"gameName"`
	GameCategory string  `json:"gameCategory"`
	BusinessType uint8   `json:"businessType"` // 1社交 2游戏
	CreateAt     int64   `json:"createAt"`
}

type GetCurrencyLogRes struct {
	Total int                `json:"total"`
	List  []*CurrencyLogItem `json:"list"`
}

// UploadAvatarReq 上传头像
type UploadAvatarReq struct {
	g.Meta `path:"/uploadAvatar" method:"post" mime:"multipart/form-data" summary:"上传用户头像" tags:"用户基础信息"`
	File   *ghttp.UploadFile `json:"file" type:"file" v:"required#请选择头像图片" dc:"头像图片文件"`
}

type UploadAvatarRes struct {
	Avatar string `json:"avatar" dc:"头像文件名"`
}

// CancelAccountReq App端销户(需登录)
type CancelAccountReq struct {
	g.Meta `path:"/cancelAccount" method:"post" summary:"App端销户(需登录)" tags:"用户基础信息"`
}

type CancelAccountRes struct {
	Success bool `json:"success"`
}

// CancelAccountByCodeReq 通过注销码注销账号(官网)
type CancelAccountByCodeReq struct {
	g.Meta     `path:"/cancelAccountByCode" method:"post" summary:"通过注销码注销账号" tags:"用户基础信息"`
	CancelCode string `json:"cancelCode" v:"required#注销码不能为空" dc:"注销码"`
}

type CancelAccountByCodeRes struct {
	Success bool `json:"success"`
}

// AppFeedbackReq App端用户反馈(请求体原文入库,不解析 JSON 字段)
type AppFeedbackReq struct {
	g.Meta `path:"/feedback" method:"post" summary:"用户反馈" tags:"用户反馈"`
}

type AppFeedbackRes struct {
	Success bool `json:"success"`
}

// AppReportReq App端用户举报(请求体原文入库,不解析 JSON 字段)
type AppReportReq struct {
	g.Meta `path:"/report" method:"post" summary:"用户举报" tags:"用户举报"`
}

type AppReportRes struct {
	Success bool `json:"success"`
}

// ReportAttributionReq App 端上报 AppsFlyer 归因结果(与 Sofie submitAttribution Body 一致)
type ReportAttributionReq struct {
	g.Meta             `path:"/reportAttribution" method:"post" summary:"上报归因信息" tags:"用户信息"`
	AttributionEnabled *bool  `json:"attributionEnabled" dc:"是否启用归因"`
	AppsFlyerDevKey    string `json:"appsFlyerDevKey" dc:"AppsFlyer Dev Key"`
	Source             string `json:"source" dc:"AF source,如 paid/organic"`
	MediaSource        string `json:"mediaSource" dc:"AF media_source"`
	Campaign           string `json:"campaign" dc:"AF campaign"`
	CreativeId         string `json:"creativeId" dc:"AF creative_id"`
}

type ReportAttributionRes struct {
	Success bool `json:"success"`
}

// ReportRegisterClientIpsReq 注册归因: ipv4/ipv6/adInfo 至少一项; 含 ipv4 或 ipv6 且 type 非空时打 TJ(仅此入口).
type ReportRegisterClientIpsReq struct {
	g.Meta `path:"/reportRegisterClientIps" method:"post" summary:"上报注册客户端IP" tags:"用户信息"`
	IPv4   string `json:"ipv4" dc:"客户端 IPv4"`
	IPv6   string `json:"ipv6" dc:"客户端 IPv6"`
	AdInfo string `json:"adInfo" dc:"广告信息(可选,库内已有不覆盖)"`
}

type ReportRegisterClientIpsRes struct {
	Success             bool `json:"success"`
	RefreshOneToOneList bool `json:"refreshOneToOneList" dc:"本次新标记为App白名单时为true,前端刷新1v1列表;已是白名单再次请求为false"`
}

// GetUserInfoByInviteCodeReq App端根据邀请码查询邀请人基础信息
type GetUserInfoByInviteCodeReq struct {
	g.Meta     `path:"/getByInviteCode" method:"post" summary:"根据邀请码查询邀请人信息" tags:"用户信息"`
	InviteCode string `json:"inviteCode" v:"required#邀请码不能为空" dc:"邀请码,即邀请人的userId"`
}

// GetUserInfoByInviteCodeRes 与 GetUserInfoRes 保持完全一致。
type GetUserInfoByInviteCodeRes = GetUserInfoRes

// ReportInviterReq App端上报邀请码(邀请码即邀请者userId)
type ReportInviterReq struct {
	g.Meta     `path:"/reportInviter" method:"post" summary:"上报邀请码" tags:"用户信息"`
	InviteCode string `json:"inviteCode" v:"required#邀请码不能为空" dc:"邀请码,即邀请人的userId"`
}

type ReportInviterRes struct {
	Success   bool   `json:"success"`
	InviterId uint64 `json:"inviterId,string" dc:"解析后的邀请者用户ID"`
}
