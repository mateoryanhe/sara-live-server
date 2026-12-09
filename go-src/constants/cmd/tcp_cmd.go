package cmd

const (
	// Enter websocket 连接
	Enter       = 1
	Heart       = 2
	Kick        = 3
	CloseServer = 4
	RepeatLogin = 5
	//无参数错误
	Error = 6
	//带参数错误
	ErrorParam = 7
	//直播间送礼推送(房间内全体在线用户)
	LiveRoomGift = 8
	//直播间文字消息推送(房间内全体在线用户)
	LiveRoomChat = 9
	//钻石余额推送(推送给指定用户)
	DiamondPush = 10
	//金币余额推送(推送给指定用户)
	GoldPush = 11
	//VIP等级推送(推送给指定用户)
	VipLevelPush = 12
	//私信推送(推送给接收者)
	PrivateMessagePush = 13
	//系统消息推送(推送给接收者)
	SystemMessagePush = 14
	//主播封禁推送(推送给主播及直播间在线观众)
	LiveRoomAnchorBan = 15
	//观众禁言状态推送(推送给被禁言/解禁的用户)
	LiveRoomAudienceMute = 17
	//观众被踢出推送(推送给被踢出的用户)
	LiveRoomAudienceKick = 18
	//取消观众进入限制推送(推送给被取消限制的用户)
	LiveRoomAudienceKickCancel = 19
	//观众进入直播间推送(房间内全体在线用户)
	LiveRoomAudienceJoin = 20
	//观众离开直播间推送(房间内全体在线用户)
	LiveRoomAudienceLeave = 21
	//直播间付费弹幕推送(房间内全体在线用户)
	LiveRoomPaidDanmaku = 22
	//主播下播推送(全服广播)
	LiveRoomStopLive = 23
	//观众列表刷新推送(房间内全体在线用户,含主播)
	LiveRoomAudienceListRefresh = 24
	//视频通话请求推送(推送给目标用户/接听方)
	LiveRoomCallRequest = 25
	//视频通话被拒接推送(推送给呼叫者)
	LiveRoomCallRejected = 26
	//视频通话被接听推送(推送给呼叫者)
	LiveRoomCallAccepted = 27
	//视频通话结束推送(推送给对方)
	LiveRoomCallEnded = 28
	//私密房文字消息推送(推送给发送者与目标用户)
	LiveRoomPrivateChat = 29
	//给指定主播送礼推送(推送给发送者与主播)
	LiveRoomDirectGift = 30
	//视频通话开始推送(推送给呼叫者与接听者)
	LiveRoomCallStarted = 31
	//视频通话呼叫超时推送(推送给呼叫者与接听者)
	LiveRoomCallTimeout = 32
	//直播间主播接听通话推送(推送给直播间在线观众,不含主播与呼叫者)
	LiveRoomCallAnchorAcceptedAudience = 33
	//主播开播推送(全服广播)
	LiveRoomStartLive = 34
	//关注数/粉丝数变更推送(推送给指定用户)
	LiveFollowCountPush = 35
	//活动消息推送(全服广播,无消息体,客户端自行拉取)
	ActivityMessagePush = 36
	//本场直播总收益推送(房间内全体在线用户,含主播)
	LiveRoomTotalIncome = 37
	//首充成功推送(推送给指定用户)
	FirstRechargeSuccessPush = 38
	//直播间主播邀请观众通话推送(推送给被邀请观众)
	LiveRoomCallInvite = 39
	//充值成功推送(推送给指定用户,每次充值到账都会推)
	RechargeSuccessPush = 40
	//语聊房麦位状态变更推送(推送给直播间在线观众与主播)
	LiveRoomVoiceChatMicState = 41
	//语聊房麦位禁音推送(推送给被禁音/解禁用户)
	LiveRoomVoiceChatMicSeatMute = 42
	//语聊房上麦申请结果推送(推送给申请人:房主同意或拒绝)
	LiveRoomVoiceChatMicApplyResult = 43
	//语聊房抱下麦推送(推送给被抱下麦的观众)
	LiveRoomVoiceChatMicKicked = 44
	//语聊房上麦申请通知(推送给房主:观众提交申请)
	LiveRoomVoiceChatMicApplyNotify = 45
	//幸运礼物返奖通知(推送给送礼人,含用户与返奖信息)
	LiveRoomLuckyGiftPayout = 46
	//直播间游戏赢钱通知(房间内全体在线用户,含主播)
	LiveRoomGameWin = 47
)
