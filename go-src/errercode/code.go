package errercode

import "errors"

type XRCode int

const (
	Success = 0

	EmptyUserId            = 1
	EmptyToken             = 2
	Token                  = 3
	TestEnvClose           = 4
	SysError               = 5
	LoginFail       XRCode = 6
	Ban             XRCode = 7
	AccountCanceled XRCode = 8

	CMSLoginFail    XRCode = 16
	ServerClose     XRCode = 24
	GuildExist      XRCode = 27
	GuildNonExist   XRCode = 29
	NoPermission    XRCode = 30
	GuildKickSelf   XRCode = 31
	GuildApplyExist XRCode = 34
	// DiamondAmountInvalid 钻石数量必须为正数
	DiamondAmountInvalid XRCode = 40
	// DiamondNotEnough 钻石余额不足
	DiamondNotEnough XRCode = 41
	// GoldAmountInvalid 金币数量必须为正数
	GoldAmountInvalid XRCode = 42
	// GoldNotEnough 金币余额不足
	GoldNotEnough XRCode = 43
	// DiamondOverflow 钻石数量溢出
	DiamondOverflow XRCode = 44
	// GoldOverflow 金币数量溢出
	GoldOverflow XRCode = 45
	// LiveRoomExist 主播已存在直播间
	LiveRoomExist XRCode = 50
	// LiveRoomNotAnchor 用户尚未成为主播(未加入工会)
	LiveRoomNotAnchor XRCode = 51
	// LiveRoomNotExist 直播间不存在
	LiveRoomNotExist XRCode = 52
	// LiveRoomBanned 直播间已被封禁
	LiveRoomBanned XRCode = 53
	// LiveRoomOffShelf 直播间已下架
	LiveRoomOffShelf XRCode = 54
	// GiftExist 礼物名称已存在
	GiftExist XRCode = 60
	// GiftNonExist 礼物不存在
	GiftNonExist XRCode = 61
	// GiftCountInvalid 送礼数量非法
	GiftCountInvalid XRCode = 62
	// GiftOffShelf 礼物已下架
	GiftOffShelf XRCode = 63
	// RechargeCfgExist 充值配置名称已存在
	RechargeCfgExist XRCode = 70
	// RechargeCfgNonExist 充值配置不存在
	RechargeCfgNonExist XRCode = 71
	// RechargeOrderNonExist 充值订单不存在
	RechargeOrderNonExist XRCode = 80
	// RechargeAmountInvalid 充值金额非法(必须为正)
	RechargeAmountInvalid XRCode = 81
	// RechargeGoldInvalid 充值发放金币数非法(必须为正)
	RechargeGoldInvalid XRCode = 82
	// RechargeOrderStateInvalid 订单状态不允许此操作(如重复完成)
	RechargeOrderStateInvalid XRCode = 83
	// RechargeCfgOffShelf 引用的充值配置已下架
	RechargeCfgOffShelf XRCode = 84
	// RechargeCfgProductIdExist 充值配置商品SKU已存在(Google Play/iOS 等同类型内不可重复)
	RechargeCfgProductIdExist XRCode = 85
	// InvalidParam 参数无效
	InvalidParam XRCode = 90
	// RequestTooFrequent 请求过于频繁
	RequestTooFrequent XRCode = 91
	// DailyLimitExceeded 超过每日发送限制
	DailyLimitExceeded XRCode = 92
	// VerifyCodeInvalid 验证码无效
	VerifyCodeInvalid XRCode = 93
	// VerifyCodeExpired 验证码已过期
	VerifyCodeExpired XRCode = 94
	// AccountAlreadyExists 账号已存在
	AccountAlreadyExists XRCode = 95
	// BannerExist Banner标题已存在
	BannerExist XRCode = 96
	// BannerNonExist Banner不存在
	BannerNonExist XRCode = 97
	// UserAlreadyAnchor 用户已是主播
	UserAlreadyAnchor XRCode = 98
	// ShortVideoExist 短视频标题已存在
	ShortVideoExist XRCode = 99
	// ShortVideoNonExist 短视频不存在
	ShortVideoNonExist XRCode = 100
	// ShortVideoAlreadyLiked 短视频已点赞
	ShortVideoAlreadyLiked XRCode = 101
	// VipCfgExist VIP等级已存在
	VipCfgExist XRCode = 102
	// VipCfgNonExist VIP配置不存在
	VipCfgNonExist XRCode = 103
	// ShortVideoFileTooLarge 短视频文件超过大小限制
	ShortVideoFileTooLarge XRCode = 104
	// GameCfgExist 游戏编码已存在
	GameCfgExist XRCode = 105
	// GameCfgNonExist 游戏配置不存在
	GameCfgNonExist XRCode = 106
	// AgoraCfgInvalid 声网配置无效
	AgoraCfgInvalid XRCode = 107
	// LiveRoomChatMuted 您已被禁言
	LiveRoomChatMuted XRCode = 108
	// LiveRoomCannotMuteSelf 不能禁言自己
	LiveRoomCannotMuteSelf XRCode = 109
	// LiveRoomAudienceNotOnline 观众不在该直播间
	LiveRoomAudienceNotOnline XRCode = 110
	// LiveRoomCannotKickSelf 不能踢出自己
	LiveRoomCannotKickSelf XRCode = 117
	// LiveRoomKickBanned 被踢出后暂不可进入直播间
	LiveRoomKickBanned XRCode = 118
	// TextSensitiveWord 文本包含铭感词
	TextSensitiveWord XRCode = 111
	// AliyunTextModerationCfgInvalid 阿里云文本审核配置无效
	AliyunTextModerationCfgInvalid XRCode = 112
	// AliyunTextModerationFailed 阿里云文本审核调用失败
	AliyunTextModerationFailed XRCode = 113
	// ImageSensitiveContent 图片内容不合规
	ImageSensitiveContent XRCode = 114
	// ImageModerationCfgInvalid 图片审核配置无效
	ImageModerationCfgInvalid XRCode = 115
	// ImageModerationFailed 图片审核服务调用失败
	ImageModerationFailed XRCode = 116
	// PrivateRoomBillingNonExist 1v1视频通话计费配置不存在
	PrivateRoomBillingNonExist XRCode = 123
	// LiveRoomNotLive 直播间未在直播中(未开播或已关播)
	LiveRoomNotLive XRCode = 125
	// LiveRoomPaidDanmakuDisabled 付费弹幕未开启(价格未配置)
	LiveRoomPaidDanmakuDisabled XRCode = 126
	// ShortVideoCategoryExist 短视频分类名称已存在
	ShortVideoCategoryExist XRCode = 127
	// ShortVideoCategoryNonExist 短视频分类不存在
	ShortVideoCategoryNonExist XRCode = 128
	// ShortVideoDailyUploadLimit 短视频每日上传次数已达上限
	ShortVideoDailyUploadLimit XRCode = 129
	// LiveRoomTagExist 直播间标签名称已存在
	LiveRoomTagExist XRCode = 130
	// LiveRoomTagNonExist 直播间标签不存在
	LiveRoomTagNonExist XRCode = 131
	// EntryEffectExist 进场特效名称已存在
	EntryEffectExist XRCode = 132
	// EntryEffectNonExist 进场特效不存在
	EntryEffectNonExist XRCode = 133
	// ShortVideoMustPayToWatch 短视频必须付费观看
	ShortVideoMustPayToWatch XRCode = 134
	// CallUserInCall 当前用户正在通话中(无法发起或接听新通话)
	CallUserInCall XRCode = 135
	// CallOrderNonExist 通话订单不存在
	CallOrderNonExist XRCode = 136
	// CallOrderStateInvalid 通话订单状态不允许此操作
	CallOrderStateInvalid XRCode = 137
	// BotAnchorNonExist 机器人主播不存在
	BotAnchorNonExist XRCode = 138
	// NotBotAnchor 用户不是机器人主播
	NotBotAnchor XRCode = 139
	// AgoraCloudPlayerFailed 声网云播放器调用失败
	AgoraCloudPlayerFailed XRCode = 140
	// PhoneVerifyBlocked 手机号验证码校验失败次数过多已临时拉黑
	PhoneVerifyBlocked XRCode = 141
	// AppPkgExist App包名已存在
	AppPkgExist XRCode = 142
	// AppPkgNonExist App包配置不存在
	AppPkgNonExist XRCode = 143
	// ShortVideoOnShelfCannotDelete 已审核上架的短视频不可删除
	ShortVideoOnShelfCannotDelete XRCode = 144
	// ShortVideoOnShelfCannotUpdate 已审核上架的短视频不可修改
	ShortVideoOnShelfCannotUpdate XRCode = 145
	// PrivateMessageUserBlocked 存在拉黑关系,无法发送私信
	PrivateMessageUserBlocked XRCode = 146
	// ActivityMessageNonExist 活动消息不存在
	ActivityMessageNonExist XRCode = 147
	// ShortVideoDiskSpaceInsufficient 磁盘空闲空间不足,无法上传短视频
	ShortVideoDiskSpaceInsufficient XRCode = 148
	// SimulatorLoginDenied 模拟器登录被禁止
	SimulatorLoginDenied XRCode = 149
	// ShortVideoPriceTierNonExist 短视频价格挡位不存在
	ShortVideoPriceTierNonExist XRCode = 150
	// GuildLeaderDisabled 工会长对应的CMS用户已停用
	GuildLeaderDisabled XRCode = 151
	// AppImageFileTooLarge App端图片超过大小限制
	AppImageFileTooLarge XRCode = 152
	// H5PayloadDecodeFail H5请求体解码失败
	H5PayloadDecodeFail XRCode = 153
	// FiatCurrencyExist 法币配置已存在
	FiatCurrencyExist XRCode = 154
	// FiatCurrencyNonExist 法币配置不存在
	FiatCurrencyNonExist XRCode = 155
	// FiatCurrencyDisabled 法币配置已禁用
	FiatCurrencyDisabled XRCode = 156
	// ChannelPayNotConfigured 渠道支付未配置或未启用
	ChannelPayNotConfigured XRCode = 158
	// ChannelPayCreateFailed 渠道支付创建失败
	ChannelPayCreateFailed XRCode = 159
	// ChannelPayCurrencyNotSupported 渠道支付暂不支持该币种
	ChannelPayCurrencyNotSupported XRCode = 160
	// EmailAlreadyInUse 邮箱已被未注销账号使用
	EmailAlreadyInUse XRCode = 161
	// EmailAlreadyBound 当前账号已绑定邮箱
	EmailAlreadyBound XRCode = 162
	// DeviceAccountRegisterLimit 同设备账号数量已达上限(含已注销)
	DeviceAccountRegisterLimit XRCode = 163
	// FirebaseAlreadyInUse Firebase账号已被未注销账号使用
	FirebaseAlreadyInUse XRCode = 164
	// FirebaseAlreadyBound 当前账号已绑定Firebase账号
	FirebaseAlreadyBound XRCode = 165
	// LiveRoomNotOneToOne 当前房间不是上架中的1v1房间
	LiveRoomNotOneToOne XRCode = 166
	// OneToOneRoomExist 已开通1v1房间
	OneToOneRoomExist XRCode = 167
	// OneToOneRoomNonExist 1v1房间不存在
	OneToOneRoomNonExist XRCode = 168
	// LiveRoomNotVoiceChat 当前直播间不是语聊房
	LiveRoomNotVoiceChat XRCode = 169
	// VoiceChatMicAlreadyOn 已在麦上
	VoiceChatMicAlreadyOn XRCode = 170
	// VoiceChatMicApplyExist 已提交上麦申请
	VoiceChatMicApplyExist XRCode = 171
	// VoiceChatMicApplyNotFound 上麦申请不存在
	VoiceChatMicApplyNotFound XRCode = 172
	// VoiceChatMicSeatFull 麦位已满
	VoiceChatMicSeatFull XRCode = 173
	// VoiceChatMicNotOnSeat 不在麦上
	VoiceChatMicNotOnSeat XRCode = 174
	// VoiceChatMicSeatTaken 麦位已被占用
	VoiceChatMicSeatTaken XRCode = 175
	// VoiceChatMicHostSeatLocked 主播位不可下麦或不可操作
	VoiceChatMicHostSeatLocked XRCode = 176
	// VoiceChatMicHostNoApply 主播无需申请上麦
	VoiceChatMicHostNoApply XRCode = 177
	// VoiceChatMicSeatInvalid 麦位序号无效
	VoiceChatMicSeatInvalid XRCode = 178
	// VoiceChatMicModeHostOnly 当前为房主单麦模式
	VoiceChatMicModeHostOnly XRCode = 179
	// VoiceChatMicModeNotApply 当前不是申请上麦模式
	VoiceChatMicModeNotApply XRCode = 180
	// VoiceChatMicApplyListFull 上麦申请人数已满
	VoiceChatMicApplyListFull XRCode = 181
	// VoiceChatMicSeatLocked 该麦位已锁,观众不可上麦
	VoiceChatMicSeatLocked XRCode = 182
	// VoiceChatMicSeatNotOccupied 麦位无人,无法禁音
	VoiceChatMicSeatNotOccupied XRCode = 183
	// OneToOneRoomCallBothAnchors 1v1房间通话(source=3)双方均为主播
	OneToOneRoomCallBothAnchors XRCode = 184
	// CallTargetUserInCall 对方用户正在通话中(主叫发起时对方忙线)
	CallTargetUserInCall XRCode = 185
	// UserWithdrawDisabled 用户提现功能未开启
	UserWithdrawDisabled XRCode = 186
	// UserWithdrawGameConsumeNotEnough 游戏消费累计未达提现档位要求
	UserWithdrawGameConsumeNotEnough XRCode = 187
	// ShowcaseLiveRoomStartDisabled 秀场直播间入口未开放(App 展示开关，保留错误码供兼容)
	ShowcaseLiveRoomStartDisabled XRCode = 188
	// GameLiveRoomStartDisabled 游戏直播间入口未开放(App 展示开关)
	GameLiveRoomStartDisabled XRCode = 189
	// VoiceChatLiveRoomStartDisabled 语聊房入口未开放(App 展示开关)
	VoiceChatLiveRoomStartDisabled XRCode = 190
	// OneToOneLiveRoomStartDisabled 1v1 房间入口未开放(App 展示开关)
	OneToOneLiveRoomStartDisabled XRCode = 191
	// VoiceChatMicSeatTierNonExist 语聊麦位挡位不存在
	VoiceChatMicSeatTierNonExist XRCode = 192
	// VoiceChatMicSeatTierSeatCountExist 语聊麦位挡位麦位数已存在
	VoiceChatMicSeatTierSeatCountExist XRCode = 193
	// AnchorPhotoLimit 主播相册照片数量已达上限
	AnchorPhotoLimit XRCode = 194
	// AnchorPhotoNonExist 主播相册照片不存在
	AnchorPhotoNonExist XRCode = 195
	// AnchorVideoLimit 主播相册视频数量已达上限
	AnchorVideoLimit XRCode = 196
	// AnchorVideoNonExist 主播相册视频不存在
	AnchorVideoNonExist XRCode = 197
	// AnchorVideoPriceTierNonExist 主播相册短视频价格挡位不存在
	AnchorVideoPriceTierNonExist XRCode = 198
	// AnchorWorkStatusOneToOneRequired 上报主播工作状态前须先有 one_to_one_rooms 配置
	AnchorWorkStatusOneToOneRequired XRCode = 199
)

type XError struct {
	error error // Wrapped error.
	xcode XRCode
	msg   string
	Param any
}

func (e *XError) Error() string {
	return e.msg
}

func (e *XError) Code() XRCode {
	return e.xcode
}

func CreateCode(code XRCode) error {
	return &XError{
		xcode: code,
	}
}

func CreateCodeAndParam(code XRCode, param any) error {
	return &XError{
		xcode: code,
		Param: param,
	}
}

// ParamFirebaseEmailRequired InvalidParam(90) 时 Param 为此值, GetMsgWithParam 返回 Firebase 须带 email 文案.
const ParamFirebaseEmailRequired = "firebase_email_required"

// ErrFirebaseEmailRequired Firebase 登录/绑定 token 无 email(code=90).
func ErrFirebaseEmailRequired() error {
	return CreateCodeAndParam(InvalidParam, ParamFirebaseEmailRequired)
}

// IsBusiness 是否为业务预期错误(如参数非法、余额不足等),此类错误无需记录堆栈
func IsBusiness(err error) bool {
	var bizErr *XError
	return errors.As(err, &bizErr)
}
