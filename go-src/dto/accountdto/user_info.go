package accountdto

import (
	"github.com/gogf/gf/v2/frame/g"
	"time"
	"xr-game-server/core/httpserver"
)

type QueryUserInfoReq struct {
	g.Meta `path:"/getUserInfo" method:"post" summary:"获取用户信息" tags:"账号"`
	httpserver.CMSQueryReq
	Key               string `json:"key" dc:"查询关键字(用户ID模糊/openId精确/绑定邮箱模糊或精确,小写)"`
	StartTime         string `json:"startTime" dc:"开始时间"`
	EndTime           string `json:"endTime" dc:"结束时间"`
	RechargeWhitelist *int   `json:"rechargeWhitelist" dc:"充值白名单:1是,0否,不传不过滤"`
	IsAnchor          *int   `json:"isAnchor" dc:"是否主播:1是,0否,不传不过滤"`
}

type UserInfoDto struct {
	ID              uint64     `json:"id,string"`
	CreatedAt       *time.Time `json:"createdAt"`
	OpenId          string     `json:"openId"`
	IP              string     `json:"ip"`
	RegisterIp      string     `json:"registerIp"`
	RegisterCountry string     `json:"registerCountry"`
	LoginCountry    string     `json:"loginCountry"`
	Channel         uint       `json:"channel"`
	Ban             bool       `json:"ban"`
	BanTime         *time.Time `json:"banTime"`
	BanApplyTime    *time.Time `json:"banApplyTime"`
	Cancel          bool       `json:"cancel"`
	PhoneAreaCode   string     `json:"phoneAreaCode"`
	// 以下字段来自 user_infos 表(LEFT JOIN,可能为空)
	Nickname          string     `json:"nickname"`
	Phone             string     `json:"phone"`
	Avatar            string     `json:"avatar"`
	Remark            string     `json:"remark"`
	Gold              float64    `json:"gold"`
	Diamond           float64    `json:"diamond"`
	ShareCode         string     `json:"shareCode"`
	InviterId         uint64     `json:"inviterId,string"`
	GuildId           uint64     `json:"guildId"`
	UserType          uint8      `json:"userType"`
	IsAnchor          bool       `json:"isAnchor"`
	VipLevel          uint32     `json:"vipLevel"`
	LastLoginTime     *time.Time `json:"lastLoginTime"`
	DeviceType        string     `json:"deviceType"`
	PackageName       string     `json:"packageName"`
	AppVersion        string     `json:"appVersion"`
	CanRank           bool       `json:"canRank"`
	RechargeWhitelist bool       `json:"rechargeWhitelist"`
	AppWhitelist      bool       `json:"appWhitelist"`
}

type SetAnchorReq struct {
	g.Meta    `path:"/setAnchor" method:"post" summary:"设为用户主播(不可回退)" tags:"账号"`
	AccountId uint64 `json:"accountId" v:"required#用户ID不能为空" dc:"用户ID"`
}

type SetAnchorRes struct {
	Success bool `json:"success"`
}

type SetSeniorAnchorReq struct {
	g.Meta    `path:"/setSeniorAnchor" method:"post" summary:"设为高级主播(不可回退)" tags:"账号"`
	AccountId uint64 `json:"accountId" v:"required#用户ID不能为空" dc:"用户ID"`
}

type SetSeniorAnchorRes struct {
	Success bool `json:"success"`
}

type BatchSetAnchorReq struct {
	g.Meta `path:"/batchSetAnchor" method:"post" summary:"批量设普通主播(不可回退)" tags:"账号"`
	IDs    []uint64 `json:"ids,string" v:"required|min-length:1#请至少填写一个用户ID"`
}

type BatchSetSeniorAnchorReq struct {
	g.Meta `path:"/batchSetSeniorAnchor" method:"post" summary:"批量设高级主播(不可回退)" tags:"账号"`
	IDs    []uint64 `json:"ids,string" v:"required|min-length:1#请至少填写一个用户ID"`
}

type BatchSetAnchorRes struct {
	SuccessCount int      `json:"successCount"`
	FailCount    int      `json:"failCount"`
	FailIds      []uint64 `json:"failIds,string"`
}

type SetUserTypeReq struct {
	g.Meta    `path:"/setUserType" method:"post" summary:"修改用户类型" tags:"账号"`
	AccountId uint64 `json:"accountId" v:"required#用户ID不能为空" dc:"用户ID"`
	UserType  uint8  `json:"userType" v:"required|in:0,4,6#用户类型不能为空|仅允许普通用户/测试人员/币商" dc:"用户类型(0普通用户,4测试人员,6币商)"`
}

type SetUserTypeRes struct {
	Success bool `json:"success"`
}

type SetUserAvatarReq struct {
	g.Meta    `path:"/setUserAvatar" method:"post" summary:"CMS设置用户头像" tags:"账号"`
	AccountId uint64 `json:"accountId" v:"required#用户ID不能为空" dc:"用户ID"`
	Avatar    string `json:"avatar" dc:"头像文件名(uploadFile返回的fileName,空字符串表示清除)"`
}

type SetUserAvatarRes struct {
	Success bool   `json:"success"`
	Avatar  string `json:"avatar"`
}

type SetCanRankReq struct {
	g.Meta    `path:"/setCanRank" method:"post" summary:"设置用户是否可上排行榜" tags:"账号"`
	AccountId uint64 `json:"accountId" v:"required#用户ID不能为空" dc:"用户ID"`
	CanRank   bool   `json:"canRank" dc:"是否可上排行榜"`
}

type SetCanRankRes struct {
	Success bool `json:"success"`
}

type SetRechargeWhitelistReq struct {
	g.Meta            `path:"/setRechargeWhitelist" method:"post" summary:"设置充值白名单" tags:"账号"`
	AccountId         uint64 `json:"accountId" v:"required#用户ID不能为空" dc:"用户ID"`
	RechargeWhitelist bool   `json:"rechargeWhitelist" dc:"是否在充值白名单"`
}

type SetRechargeWhitelistRes struct {
	Success bool `json:"success"`
}

type SetAppWhitelistReq struct {
	g.Meta    `path:"/setAppWhitelist" method:"post" summary:"标记App白名单" tags:"账号"`
	AccountId uint64 `json:"accountId" v:"required#用户ID不能为空" dc:"用户ID"`
}

type SetAppWhitelistRes struct {
	Success bool `json:"success"`
}

type SetPlatformAnchorTypeReq struct {
	g.Meta     `path:"/setPlatformAnchorType" method:"post" summary:"CMS设置平台主播类型" tags:"账号"`
	UserId     uint64 `json:"userId" v:"required#用户ID不能为空" dc:"用户ID"`
	AnchorType uint8  `json:"anchorType" v:"required#主播类型不能为空" dc:"主播类型(1=普通主播,7=高级主播)"`
}

type SetPlatformAnchorTypeRes struct {
	Success bool `json:"success"`
}
