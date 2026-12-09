package accountdto

import (
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

// GetUserDetailReq CMS获取用户详情
type GetUserDetailReq struct {
	g.Meta `path:"/getUserDetail" method:"post" summary:"CMS获取用户详情" tags:"账号"`
	UserId uint64 `json:"userId,string" v:"required#用户ID不能为空" dc:"用户ID"`
}

// UserAccountDetailItem 账号信息(accounts，IP/国家字段来自user_login_locations)
type UserAccountDetailItem struct {
	ID              uint64     `json:"id,string"`
	OpenId          string     `json:"openId"`
	IP              string     `json:"ip"`
	RegisterIp      string     `json:"registerIp"`
	RegisterCountry string     `json:"registerCountry"`
	LoginCountry    string     `json:"loginCountry"`
	Channel         uint       `json:"channel"`
	PhoneAreaCode   string     `json:"phoneAreaCode"`
	Ban             bool       `json:"ban"`
	BanTime         *time.Time `json:"banTime"`
	BanApplyTime    *time.Time `json:"banApplyTime"`
	Cancel          bool       `json:"cancel"`
	CreatedAt       *time.Time `json:"createdAt"`
}

// UserProfileDetailItem 用户基础信息(user_infos,不含钱包)
type UserProfileDetailItem struct {
	Nickname        string     `json:"nickname"`
	Phone           string     `json:"phone"`
	Avatar          string     `json:"avatar"`
	Remark          string     `json:"remark"`
	ShareCode       string     `json:"shareCode"`
	UserType        uint8      `json:"userType"`
	IsAnchor        bool       `json:"isAnchor"`
	InviterId       uint64     `json:"inviterId,string"`
	VipLevel        uint32     `json:"vipLevel"`
	LastLoginTime   *time.Time `json:"lastLoginTime"`
	LiveRoomId      uint64     `json:"liveRoomId,string"`
	LiveRoomVer     uint64     `json:"liveRoomVer,string"`
	Gender          uint8      `json:"gender"`
	Birthday        *time.Time `json:"birthday"`
	BotAnchorStatus uint8      `json:"botAnchorStatus"`
	GuildId         uint64     `json:"guildId,string"`
	GuildName       string     `json:"guildName" dc:"工会名称"`
	UpdatedAt       *time.Time `json:"updatedAt"`
}

// UserWalletDetailItem 钱包(user_infos.gold/diamond)
type UserWalletDetailItem struct {
	Gold    float64 `json:"gold"`
	Diamond float64 `json:"diamond"`
}

// UserExtDetailItem 用户扩展信息(user_exts)
type UserExtDetailItem struct {
	CanRank                   bool       `json:"canRank"`
	PrettyId                  uint64     `json:"prettyId,string"`
	PackageName               string     `json:"packageName"`
	AppVersion                string     `json:"appVersion"`
	FollowCount               uint64     `json:"followCount"`
	FollowerCount             uint64     `json:"followerCount"`
	CancelCode                string     `json:"cancelCode"`
	CancelCodeExpireAt        *time.Time `json:"cancelCodeExpireAt"`
	RechargeWhitelist         bool       `json:"rechargeWhitelist"`
	AppWhitelist              bool       `json:"appWhitelist"`
	ShortVideoUnsettledIncome float64    `json:"shortVideoUnsettledIncome"`
	Email                     string     `json:"email" dc:"绑定邮箱(user_exts.email)"`
	ApkPromotionChannel       string     `json:"apkPromotionChannel" dc:"APK推广渠道编码(空为无)"`
	ApkPromotionChannelName   string     `json:"apkPromotionChannelName" dc:"APK推广渠道名称(CMS配置)"`
	PromotionChannelCode      int        `json:"promotionChannelCode" dc:"H5推广URL整数渠道码(0为无)"`
	RegisterPromotionPlatform string     `json:"registerPromotionPlatform" dc:"注册客户端 h5/app(优先X-Platform:web→h5,android/ios→app)"`
	RegisterClientPlatform    string     `json:"registerClientPlatform" dc:"注册时X-Platform(android/ios/web)"`
	UpdatedAt                 *time.Time `json:"updatedAt"`
}

// UserPromotionAttributionDetailItem CMS 用户详情：推广归因(对应推广URL列表与APK渠道列表)
type UserPromotionAttributionDetailItem struct {
	PromotionChannelCode       int    `json:"promotionChannelCode" dc:"推广URL整数渠道码(ch)"`
	PromotionUrlChannelName    string `json:"promotionUrlChannelName" dc:"推广URL列表-渠道名称"`
	H5AppChannelCode           string `json:"h5AppChannelCode" dc:"推广URL列表-H5-App渠道码"`
	PromotionLandingUrl        string `json:"promotionLandingUrl" dc:"H5推广落地页URL"`
	PromotionUrlApkDownloadUrl string `json:"promotionUrlApkDownloadUrl" dc:"推广URL列表-渠道APK下载地址"`
	ApkChannelCode             string `json:"apkChannelCode" dc:"App deviceInfo.apkCh"`
	ApkChannelName             string `json:"apkChannelName" dc:"APK推广渠道列表-渠道名称"`
	ApkChannelApkDownloadUrl   string `json:"apkChannelApkDownloadUrl" dc:"APK推广渠道列表-专用APK下载地址"`
}

// UserAppsFlyerAttributionReportItem CMS 用户详情：App submitAttribution / reportAttribution 上报记录
type UserAppsFlyerAttributionReportItem struct {
	ID                 uint64     `json:"id,string"`
	PackageName        string     `json:"packageName"`
	AttributionEnabled bool       `json:"attributionEnabled"`
	AppsFlyerDevKey    string     `json:"appsFlyerDevKey"`
	Source             string     `json:"source"`
	MediaSource        string     `json:"mediaSource"`
	Campaign           string     `json:"campaign"`
	CreativeId         string     `json:"creativeId"`
	WebViewUserAgent   string     `json:"webViewUserAgent" dc:"请求头 X-WebView-User-Agent"`
	AdvertisingId      string     `json:"advertisingId" dc:"请求头 X-Madid"`
	CreatedAt          *time.Time `json:"createdAt"`
}

// UserRegisterUrlAttrDetailItem CMS 用户详情：注册 URL 归因(user_register_url_attrs, accept 上报用)
type UserRegisterUrlAttrDetailItem struct {
	Type              string     `json:"type" dc:"pwa/h5/apk"`
	Ch                string     `json:"ch" dc:"渠道编号"`
	TjUserId          string     `json:"tjuserid" dc:"推广用户ID"`
	AcceptLanguage    string     `json:"acceptLanguage" dc:"注册时X-Language/Accept-Language"`
	AcceptReported    bool       `json:"acceptReported" dc:"CompleteRegistration 是否已上报 accept"`
	ClientIpv4        string     `json:"clientIpv4" dc:"前端上报 client_ipv4"`
	ClientIpv6        string     `json:"clientIpv6" dc:"前端上报 client_ipv6"`
	ClientIpsReported bool       `json:"clientIpsReported" dc:"是否已上报客户端 IP"`
	AdInfo            string     `json:"adInfo" dc:"前端上报广告信息"`
	CreatedAt         *time.Time `json:"createdAt"`
	UpdatedAt         *time.Time `json:"updatedAt"`
}

// UserCumulativeStatDetailItem 累计统计(user_cumulative_stats)
type UserCumulativeStatDetailItem struct {
	TotalRecharge       float64    `json:"totalRecharge" dc:"累计充值到账金币(total_recharge_gold)"`
	TotalWithdraw       float64    `json:"totalWithdraw"`
	TotalPayCount       uint64     `json:"totalPayCount"`
	TotalDiamondConsume float64    `json:"totalDiamondConsume"`
	TotalGoldConsume    float64    `json:"totalGoldConsume"`
	UpdatedAt           *time.Time `json:"updatedAt"`
}

// UserChannelPayProfileDetailItem 渠道付款人资料(channel_pay_user_profiles)
type UserChannelPayProfileDetailItem struct {
	Name  string `json:"name" dc:"付款人姓名(HaiPay name)"`
	Email string `json:"email" dc:"付款人邮箱"`
}

// UserLoginDeviceDetailItem 登录设备(user_login_devices)
type UserLoginDeviceDetailItem struct {
	DeviceType  string     `json:"deviceType"`
	DeviceModel string     `json:"deviceModel"`
	CpuModel    string     `json:"cpuModel"`
	OsVersion   string     `json:"osVersion"`
	AppVersion  string     `json:"appVersion"`
	DeviceId    string     `json:"deviceId"`
	UpdatedAt   *time.Time `json:"updatedAt"`
}

// UserWithdrawPayoutDetailItem 用户提现代付收款信息(user_payout_infos)
type UserWithdrawPayoutDetailItem struct {
	CountryCode  string `json:"countryCode"`
	Currency     string `json:"currency"`
	AccountType  string `json:"accountType"`
	PayeeName    string `json:"payeeName"`
	Phone        string `json:"phone"`
	Email        string `json:"email"`
	BankName     string `json:"bankName"`
	AccountNo    string `json:"accountNo"`
	BankCode     string `json:"bankCode"`
	IdentifyType string `json:"identifyType"`
	Address1     string `json:"address1"`
	Address2     string `json:"address2"`
	Address3     string `json:"address3"`
	PostalCode   string `json:"postalCode"`
	Remark       string `json:"remark"`
	UpdatedAt    string `json:"updatedAt"`
}

// GetUserDetailRes CMS用户详情
type GetUserDetailRes struct {
	Account                     *UserAccountDetailItem               `json:"account"`
	Profile                     *UserProfileDetailItem               `json:"profile"`
	Wallet                      *UserWalletDetailItem                `json:"wallet"`
	UserExt                     *UserExtDetailItem                   `json:"userExt"`
	CumulativeStat              *UserCumulativeStatDetailItem        `json:"cumulativeStat"`
	LoginDevice                 *UserLoginDeviceDetailItem           `json:"loginDevice"`
	ChannelPayProfile           *UserChannelPayProfileDetailItem     `json:"channelPayProfile"`
	WithdrawPayout              *UserWithdrawPayoutDetailItem        `json:"withdrawPayout"`
	PromotionAttribution        *UserPromotionAttributionDetailItem  `json:"promotionAttribution"`
	RegisterUrlAttr             *UserRegisterUrlAttrDetailItem       `json:"registerUrlAttr"`
	AppsFlyerAttributionReports []UserAppsFlyerAttributionReportItem `json:"appsFlyerAttributionReports"`
}
