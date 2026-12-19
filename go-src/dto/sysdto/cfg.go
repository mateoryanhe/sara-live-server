package sysdto

import "github.com/gogf/gf/v2/frame/g"

type SysCfgReq struct {
	g.Meta `path:"/cfg" method:"get" summary:"获取系统配置" tags:"系统"`
}

type SysCfgResp struct {
	SysTime                    int64   `json:"sysTime"`
	T                          string  `json:"t" dc:"第三方支付域名"`
	TVisable                   bool    `json:"tVisable" dc:"安卓端是否显示第三方支付"`
	TH5Visable                 bool    `json:"tH5Visable" dc:"H5端是否显示第三方支付"`
	W                          string  `json:"w" dc:"用户提现H5域名(不含协议与路径,来自提现静态部署配置)"`
	WVisable                   bool    `json:"wVisable" dc:"是否显示用户提现入口(账户配置开关)"`
	WAndroidVisable            bool    `json:"wAndroidVisable" dc:"安卓端是否显示用户提现入口(仅客户端展示)"`
	PaidDanmakuPrice           float64 `json:"paidDanmakuPrice" dc:"直播间付费弹幕价格(钻石)"`
	AudienceListRefreshSeconds uint32  `json:"audienceListRefreshSeconds" dc:"在线观众列表刷新间隔(秒)"`
	OneToOneDailyFreeSeconds   uint32  `json:"oneToOneDailyFreeSeconds" dc:"1v1观众对单主播每日免费通话秒数(0=关闭)"`
	ShowcaseLiveRoomEnabled    bool    `json:"showcaseLiveRoomEnabled" dc:"App是否展示秀场直播间入口(category=1)，/cfg下发"`
	GameLiveRoomEnabled        bool    `json:"gameLiveRoomEnabled" dc:"App是否展示游戏直播间入口(category=2)，/cfg下发"`
	VoiceChatLiveRoomEnabled   bool    `json:"voiceChatLiveRoomEnabled" dc:"App是否展示语聊房入口(category=5)，/cfg下发"`
	OneToOneLiveRoomEnabled    bool    `json:"oneToOneLiveRoomEnabled" dc:"App是否展示1v1房间页面/入口，/cfg下发"`
	PersonalAnchorAlbumEnabled bool    `json:"personalAnchorAlbumEnabled" dc:"App是否展示个人主播相册入口，/cfg下发"`
	MaxAnchorVideoFileSizeMB   uint32  `json:"maxAnchorVideoFileSizeMB" dc:"主播相册单个视频大小上限(MB),默认100"`
	PrivacyPolicyUrl           string  `json:"privacyPolicyUrl" dc:"隐私政策页面URL"`
	TermsOfServiceUrl          string  `json:"termsOfServiceUrl" dc:"用户服务协议页面URL"`
	CreatorTermsUrl            string  `json:"creatorTermsUrl" dc:"短视频创作者上传合规条款URL"`
	RoomOwnerTermsUrl          string  `json:"roomOwnerTermsUrl" dc:"房间房主责任条款URL"`
	VipDescUrl                 string  `json:"vipDescUrl" dc:"VIP描述文档URL"`
	AppImageMaxSize            uint64  `json:"appImageMaxSize" dc:"App端图片上传大小上限(字节)"`
	GoldToDiamondRate          int     `json:"goldToDiamondRate" dc:"金币兑换钻石比例(1金币=N钻石)"`
	ExchangeFeePercent         float64 `json:"exchangeFeePercent" dc:"App手动兑换手续费(%)，从兑换钻石中扣除"`
	UsdToGoldRate              int     `json:"usdToGoldRate" dc:"美金兑换金币比例(1美金=N金币)"`
	AboutSiteUrl               string  `json:"aboutSiteUrl" dc:"About页面URL"`
	SafetyCenterUrl            string  `json:"safetyCenterUrl" dc:"安全中心页面URL"`
	EnvType                    uint8   `json:"envType" dc:"环境类型(0正式服,1提审服,2测试服)"`
	GooglePlayVisible            bool `json:"googlePlayVisible" dc:"App是否显示Google Play(Google Play配置页开关,默认关)"`
	GooglePlayOrderVerifyEnabled bool `json:"googlePlayOrderVerifyEnabled" dc:"Google Play订单是否走服务端验单(默认true;包名可关闭)"`
	AttributionEnabled         bool    `json:"attributionEnabled" dc:"是否启用归因"`
	AttributionProvider        string  `json:"attributionProvider" dc:"归因渠道"`
	AppsFlyerDevKey            string  `json:"appsFlyerDevKey" dc:"AppsFlyer Dev Key"`
	AppsFlyerAppId             string  `json:"appsFlyerAppId" dc:"AppsFlyer App ID"`
}
