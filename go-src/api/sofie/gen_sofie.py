# -*- coding: utf-8 -*-
"""Generate Sofie / Mivya / Roveya App routes and README. Run: python go-src/api/sofie/gen_sofie.py"""
from collections import defaultdict
from pathlib import Path

ROOT = Path(__file__).resolve().parent

# old_url, auth(yes/no), controller_expr, summary, sofie_module, sofie_action
APIS = [
    ("/auth/sendCode", "no", "(&controller.AuthController{}).SendCode", "发送短信验证码", "access", "dispatchSmsOtp"),
    ("/auth/sendEmailCode", "no", "(&controller.AuthController{}).SendEmailCode", "发送邮箱验证码", "access", "dispatchMailOtp"),
    ("/auth/emailLogin", "no", "(&controller.AuthController{}).EmailLogin", "邮箱登录", "access", "signInByMailbox"),
    ("/auth/firebaseLogin", "no", "(&controller.AuthController{}).FirebaseLogin", "Firebase登录", "access", "signInByFirebase"),
    ("/auth/phoneRegister", "no", "(&controller.AuthController{}).PhoneRegister", "手机号注册", "access", "createPhoneAccount"),
    ("/auth/phoneLogin", "no", "(&controller.AuthController{}).PhoneLogin", "手机号登录", "access", "signInByMobile"),
    ("/auth/coinMerchantLogin", "no", "(&controller.AuthController{}).CoinMerchantLogin", "币商登录", "access", "signInByDealer"),
    ("/auth/deviceLogin", "no", "(&controller.AuthController{}).DeviceLogin", "设备码登录", "access", "signInByDeviceCode"),
    ("/auth/h5DeviceLogin", "no", "(&controller.AuthController{}).H5DeviceLogin", "H5设备码登录", "access", "signInByH5Device"),
    ("/auth/phoneResetPassword", "no", "(&controller.AuthController{}).PhoneResetPassword", "手机号重置密码", "access", "resetMobileSecret"),
    ("/auth/phoneChangePassword", "yes", "(&controller.AuthAppController{}).PhoneChangePassword", "修改登录密码", "access", "replaceMobileSecret"),
    ("/auth/bindEmail", "yes", "(&controller.AuthAppController{}).BindEmail", "绑定邮箱", "access", "linkMailbox"),
    ("/auth/bindFirebase", "yes", "(&controller.AuthAppController{}).BindFirebase", "绑定Firebase", "access", "linkFirebase"),
    ("/userInfo/get", "yes", "(&controller.UserInfoController{}).Get", "获取当前用户信息", "profile", "fetchMine"),
    ("/userInfo/getUserExt", "yes", "(&controller.UserInfoController{}).GetUserExt", "获取用户扩展信息", "profile", "fetchExtra"),
    ("/userInfo/updateNickname", "yes", "(&controller.UserInfoController{}).UpdateNickname", "修改昵称", "profile", "renameNick"),
    ("/userInfo/updateRemark", "yes", "(&controller.UserInfoController{}).UpdateRemark", "修改备注", "profile", "replaceRemark"),
    ("/userInfo/updateGender", "yes", "(&controller.UserInfoController{}).UpdateGender", "修改性别", "profile", "changeSex"),
    ("/userInfo/updateBirthday", "yes", "(&controller.UserInfoController{}).UpdateBirthday", "修改生日", "profile", "changeBirthDate"),
    ("/userInfo/getCurrencyLog", "yes", "(&controller.UserInfoController{}).GetCurrencyLog", "查询货币流水", "profile", "browseLedger"),
    ("/userInfo/cancelAccount", "yes", "(&controller.UserInfoController{}).CancelAccount", "注销账号", "profile", "closeAccount"),
    ("/userInfo/feedback", "yes", "(&controller.UserInfoController{}).Feedback", "提交反馈", "profile", "submitOpinion"),
    ("/userInfo/report", "yes", "(&controller.UserInfoController{}).Report", "举报用户", "profile", "submitComplaint"),
    ("/userInfo/reportAttribution", "yes", "(&controller.UserInfoController{}).ReportAttribution", "上报归因", "profile", "submitAttribution"),
    ("/userInfo/reportRegisterClientIps", "yes", "(&controller.UserInfoController{}).ReportRegisterClientIps", "上报注册客户端IP", "profile", "submitRegisterClientIps"),
    ("/userInfo/getByInviteCode", "yes", "(&controller.UserInfoController{}).GetUserInfoByInviteCode", "按邀请码查用户", "profile", "lookupByInvite"),
    ("/userInfo/reportInviter", "yes", "(&controller.UserInfoController{}).ReportInviter", "上报邀请人", "profile", "submitInviter"),
    ("/userInfo/inviteeList", "yes", "(&controller.UserInfoController{}).InviteeList", "名下邀请人列表", "profile", "browseInvitees"),
    ("/userInfo/reportAnchorWorkStatus", "yes", "(&controller.UserInfoController{}).ReportAnchorWorkStatus", "主播上报工作状态", "profile", "submitAnchorWorkStatus"),
    ("/userInfo/cancelAccountByCode", "no", "(&controller.UserInfoPublicController{}).CancelAccountByCode", "官网验证码销户", "profile", "closeAccountByOtp"),
    ("/userInfo/uploadAvatar", "yes", "RAW:controller.HandleUploadAvatar", "上传头像", "profile", "changePhoto"),
    ("/liveRoom/create", "yes", "RAW:controller.HandleCreateLiveRoom", "创建/更新直播间", "studio", "openBooth"),
    ("/liveRoom/createOneToOne", "yes", "(&controller.LiveRoomAppController{}).CreateOneToOneRoom", "开通1v1房间", "studio", "openDirectBooth"),
    ("/liveRoom/uploadOneToOneCover", "yes", "RAW:controller.HandleUploadOneToOneCover", "上传1v1封面", "studio", "uploadDirectBoothCover"),
    ("/liveRoom/getOneToOne", "yes", "(&controller.LiveRoomAppController{}).GetOneToOneRoom", "查询1v1房间配置", "studio", "fetchDirectBooth"),
    ("/liveRoom/startLive", "yes", "(&controller.LiveRoomAppController{}).StartLive", "开播", "studio", "beginBroadcast"),
    ("/liveRoom/stopLive", "yes", "(&controller.LiveRoomAppController{}).StopLive", "下播", "studio", "endBroadcast"),
    ("/liveRoom/setLiveCameraEnabled", "yes", "(&controller.LiveRoomAppController{}).SetLiveCameraEnabled", "开关摄像头", "studio", "setBroadcastCamera"),
    ("/liveRoom/updateCover", "yes", "(&controller.LiveRoomAppController{}).UpdateCover", "修改封面", "studio", "replaceCover"),
    ("/liveRoom/updateNotice", "yes", "(&controller.LiveRoomAppController{}).UpdateNotice", "修改公告", "studio", "replaceNotice"),
    ("/voiceChatMicSeatTier/appTierList", "yes", "(&controller.VoiceChatMicSeatTierAppController{}).AppTierList", "语聊麦位挡位", "studio", "browseVoiceChatMicSeatTiers"),
    ("/liveRoom/join", "yes", "(&controller.LiveRoomAppController{}).JoinRoom", "加入直播间", "studio", "enterHall"),
    ("/liveRoom/reportLiveFirstFrameRendered", "yes", "(&controller.LiveRoomAppController{}).ReportLiveFirstFrameRendered", "上报直播首帧渲染完成", "studio", "notifyLiveFirstFrameReady"),
    ("/liveRoom/reportMiniGameExposure", "yes", "(&controller.LiveRoomAppController{}).ReportMiniGameExposure", "上报半屏游戏窗口曝光", "studio", "notifyMiniGameExposure"),
    ("/liveRoom/reportMiniGameWebViewLoadSuccess", "yes", "(&controller.LiveRoomAppController{}).ReportMiniGameWebViewLoadSuccess", "上报游戏WebView成功加载", "studio", "notifyMiniGameWebViewLoadSuccess"),
    ("/liveRoom/reportMiniGameControllerClick", "yes", "(&controller.LiveRoomAppController{}).ReportMiniGameControllerClick", "上报点击游戏手柄", "studio", "notifyMiniGameControllerClick"),
    ("/liveRoom/reportMiniGameSpinClick", "yes", "(&controller.LiveRoomAppController{}).ReportMiniGameSpinClick", "上报Spin点击", "studio", "notifyMiniGameSpinClick"),
    ("/liveRoom/reportMiniGamePlusClick", "yes", "(&controller.LiveRoomAppController{}).ReportMiniGamePlusClick", "上报游戏+", "studio", "notifyMiniGamePlusClick"),
    ("/liveRoom/reportVoiceRoomGiftClick", "yes", "(&controller.LiveRoomAppController{}).ReportVoiceRoomGiftClick", "上报语聊房礼物面板点击", "studio", "notifyVoiceRoomGiftClick"),
    ("/liveRoom/reportHotLiveRoomGiftClick", "yes", "(&controller.LiveRoomAppController{}).ReportHotLiveRoomGiftClick", "上报秀场直播间礼物面板点击", "studio", "notifyHotLiveRoomGiftClick"),
    ("/liveRoom/leave", "yes", "(&controller.LiveRoomAppController{}).LeaveRoom", "离开直播间", "studio", "exitHall"),
    ("/liveRoom/getLiveRecord", "yes", "(&controller.LiveRoomAppController{}).GetLiveRecord", "查询本场直播记录", "studio", "fetchRound"),
    ("/liveRoom/onlineList", "yes", "(&controller.LiveRoomAppController{}).GetOnlineUserList", "在线观众列表", "studio", "browseAudience"),
    ("/liveRoom/vipOnlineList", "yes", "(&controller.LiveRoomAppController{}).GetVipOnlineUserList", "VIP在线观众", "studio", "browseVipAudience"),
    ("/liveRoom/contributionRank", "yes", "(&controller.LiveRoomAppController{}).GetContributionRank", "贡献榜", "studio", "browseContribution"),
    ("/liveRoom/get", "yes", "(&controller.LiveRoomAppController{}).GetRoom", "查询直播间", "studio", "fetchBooth"),
    ("/liveRoom/roomList", "yes", "(&controller.LiveRoomAppController{}).RoomList", "直播间列表", "studio", "browseBooths"),
    ("/liveRoom/batchAnchorStatus", "yes", "(&controller.LiveRoomAppController{}).BatchAnchorStatus", "批量查询主播状态", "studio", "fetchHostStates"),
    ("/liveRoom/oneToOneRoomList", "yes", "(&controller.LiveRoomAppController{}).OneToOneRoomList", "1v1房间列表", "studio", "browseDirectBooths"),
    ("/liveRoom/followedOneToOneRoomList", "yes", "(&controller.LiveRoomAppController{}).FollowedOneToOneRoomList", "我关注的主播1v1房间列表", "studio", "browseFollowedDirectBooths"),
    ("/liveRoom/mergedRoomList", "yes", "(&controller.LiveRoomAppController{}).MergedRoomList", "合并直播间与1v1列表", "studio", "browseMergedBooths"),
    ("/liveRoom/serverOnlineNormalUserList", "yes", "(&controller.LiveRoomAppController{}).ServerOnlineNormalUserList", "服务器在线普通用户", "studio", "browseOnlineNormals"),
    ("/liveRoom/nearbyRoomList", "yes", "(&controller.LiveRoomAppController{}).NearbyRoomList", "相邻直播间", "studio", "browseNearbyBooths"),
    ("/liveRoom/hotRoomList", "yes", "(&controller.LiveRoomAppController{}).HotRoomList", "Hot房间列表", "studio", "browseHotBooths"),
    ("/liveRoom/voiceChatRoomList", "yes", "(&controller.LiveRoomAppController{}).VoiceChatRoomList", "语聊房列表", "studio", "browseVoiceChatBooths"),
    ("/liveRoom/voiceChatMicState", "yes", "(&controller.LiveRoomAppController{}).GetVoiceChatMicState", "语聊房麦位状态", "studio", "fetchVoiceChatMicLayout"),
    ("/liveRoom/applyVoiceChatMic", "yes", "(&controller.LiveRoomAppController{}).ApplyVoiceChatMic", "申请上麦", "studio", "requestVoiceChatMic"),
    ("/liveRoom/cancelVoiceChatMicApply", "yes", "(&controller.LiveRoomAppController{}).CancelVoiceChatMicApply", "取消上麦申请", "studio", "cancelVoiceChatMicRequest"),
    ("/liveRoom/voiceChatMicApplyList", "yes", "(&controller.LiveRoomAppController{}).VoiceChatMicApplyList", "上麦申请列表", "studio", "browseVoiceChatMicRequests"),
    ("/liveRoom/approveVoiceChatMicApply", "yes", "(&controller.LiveRoomAppController{}).ApproveVoiceChatMicApply", "同意上麦", "studio", "acceptVoiceChatMicRequest"),
    ("/liveRoom/rejectVoiceChatMicApply", "yes", "(&controller.LiveRoomAppController{}).RejectVoiceChatMicApply", "拒绝上麦", "studio", "declineVoiceChatMicRequest"),
    ("/liveRoom/leaveVoiceChatMic", "yes", "(&controller.LiveRoomAppController{}).LeaveVoiceChatMic", "下麦", "studio", "releaseVoiceChatMic"),
    ("/liveRoom/kickVoiceChatMic", "yes", "(&controller.LiveRoomAppController{}).KickVoiceChatMic", "抱下麦", "studio", "removeVoiceChatMicGuest"),
    ("/liveRoom/lockVoiceChatMicSeat", "yes", "(&controller.LiveRoomAppController{}).LockVoiceChatMicSeat", "锁麦", "studio", "applyVoiceChatMicSeatLock"),
    ("/liveRoom/unlockVoiceChatMicSeat", "yes", "(&controller.LiveRoomAppController{}).UnlockVoiceChatMicSeat", "解锁麦位", "studio", "releaseVoiceChatMicSeatLock"),
    ("/liveRoom/muteVoiceChatMicSeat", "yes", "(&controller.LiveRoomAppController{}).MuteVoiceChatMicSeat", "麦位禁音", "studio", "applyVoiceChatMicSeatMute"),
    ("/liveRoom/unmuteVoiceChatMicSeat", "yes", "(&controller.LiveRoomAppController{}).UnmuteVoiceChatMicSeat", "解除麦位禁音", "studio", "releaseVoiceChatMicSeatMute"),
    ("/liveRoom/inviteVoiceChatMic", "yes", "(&controller.LiveRoomAppController{}).InviteVoiceChatMic", "抱上麦", "studio", "seatVoiceChatMicGuest"),
    ("/liveRoom/switchVoiceChatMicSeat", "yes", "(&controller.LiveRoomAppController{}).SwitchVoiceChatMicSeat", "换麦", "studio", "relocateVoiceChatMicSeat"),
    ("/liveRoom/batchLockVoiceChatMicSeats", "yes", "(&controller.LiveRoomAppController{}).BatchLockVoiceChatMicSeats", "批量锁麦", "studio", "lockVoiceChatMicSeatsBatch"),
    ("/liveRoom/batchUnlockVoiceChatMicSeats", "yes", "(&controller.LiveRoomAppController{}).BatchUnlockVoiceChatMicSeats", "批量解锁麦位", "studio", "unlockVoiceChatMicSeatsBatch"),
    ("/liveRoom/clearVoiceChatMicApplies", "yes", "(&controller.LiveRoomAppController{}).ClearVoiceChatMicApplies", "清空上麦申请", "studio", "clearVoiceChatMicRequests"),
    ("/liveRoom/followedRoomList", "yes", "(&controller.LiveRoomAppController{}).FollowedRoomList", "关注的直播间", "studio", "browseFollowedBooths"),
    ("/liveRoom/sendGift", "yes", "(&controller.LiveRoomAppController{}).SendGift", "直播间送礼", "studio", "postPresent"),
    ("/liveRoom/sendGiftToAnchor", "yes", "(&controller.LiveRoomAppController{}).SendGiftToAnchor", "给指定主播送礼", "studio", "postPresentToHost"),
    ("/liveRoom/sendChat", "yes", "(&controller.LiveRoomAppController{}).SendChat", "直播间文字消息", "studio", "postChat"),
    ("/liveRoom/sendPrivateRoomChat", "yes", "(&controller.LiveRoomAppController{}).SendPrivateRoomChat", "私密房文字消息", "studio", "postPrivateChat"),
    ("/liveRoom/sendPaidDanmaku", "yes", "(&controller.LiveRoomAppController{}).SendPaidDanmaku", "付费弹幕", "studio", "postPaidBullet"),
    ("/liveRoom/setAudienceMute", "yes", "(&controller.LiveRoomAppController{}).SetAudienceMute", "禁言观众", "studio", "silenceViewer"),
    ("/liveRoom/cancelAudienceMute", "yes", "(&controller.LiveRoomAppController{}).CancelAudienceMute", "取消禁言", "studio", "unsilenceViewer"),
    ("/liveRoom/getAudienceRestrictStatus", "yes", "(&controller.LiveRoomAppController{}).GetAudienceRestrictStatus", "查询观众限制状态", "studio", "fetchViewerRestrict"),
    ("/liveRoom/kickAudience", "yes", "(&controller.LiveRoomAppController{}).KickAudience", "踢出观众", "studio", "removeViewer"),
    ("/liveRoom/cancelKickBan", "yes", "(&controller.LiveRoomAppController{}).CancelKickBan", "取消进入限制", "studio", "clearViewerBan"),
    ("/liveRoom/reportLiveStartStatus", "yes", "(&controller.LiveRoomAppController{}).ReportLiveStartStatus", "上报开播状态", "studio", "reportBroadcastState"),
    ("/liveRoom/gameRecommendList", "yes", "(&controller.LiveRoomAppController{}).GameRecommendList", "推荐游戏列表", "studio", "browseGamePicks"),
    ("/liveRoom/reportAnchorCode", "yes", "(&controller.LiveRoomAppController{}).ReportAnchorCode", "上报主播码", "studio", "submitHostCode"),
    ("/liveRoom/getLiveRoomShareText", "yes", "(&controller.LiveRoomAppController{}).GetLiveRoomShareText", "直播间分享文案", "studio", "fetchBoothShareCopy"),
    ("/activity/getRoomActivity", "yes", "(&controller.ActivityAppController{}).GetRoomActivity", "房间活动配置", "campaign", "fetchRoomActivity"),
    ("/call/liveRoomCall", "yes", "(&controller.CallAppController{}).LiveRoomCall", "直播间发起通话", "session", "inviteFromHall"),
    ("/call/oneToOneRoomCall", "yes", "(&controller.CallAppController{}).OneToOneRoomCall", "1v1房间发起通话", "session", "inviteDirectVideo"),
    ("/call/repushIncomingCall", "yes", "(&controller.CallAppController{}).RepushIncomingCall", "重推进行中的来电", "session", "repushIncomingInvite"),
    ("/call/batchInviteLiveRoomCall", "yes", "(&controller.CallAppController{}).BatchInviteLiveRoomCall", "批量邀请通话", "session", "inviteManyFromHall"),
    ("/call/anchorRejectCall", "yes", "(&controller.CallAppController{}).AnchorRejectCall", "拒接通话", "session", "declineInvite"),
    ("/call/acceptCall", "yes", "(&controller.CallAppController{}).AcceptCall", "接听通话", "session", "acceptInvite"),
    ("/call/confirmCall", "yes", "(&controller.CallAppController{}).ConfirmCall", "通话应答确认", "session", "ackInvite"),
    ("/call/getCallConfirmStatus", "yes", "(&controller.CallAppController{}).GetCallConfirmStatus", "查询应答确认状态", "session", "fetchAckState"),
    ("/call/callTimeout", "yes", "(&controller.CallAppController{}).CallTimeout", "呼叫超时", "session", "markInviteTimeout"),
    ("/call/callHeart", "yes", "(&controller.CallAppController{}).CallHeart", "通话心跳", "session", "keepAlive"),
    ("/call/endCall", "yes", "(&controller.CallAppController{}).EndCall", "结束通话", "session", "hangUp"),
    ("/call/saveCallScreenshot", "yes", "RAW:controller.HandleSaveCallScreenshot", "存储1v1通话截屏", "session", "saveDirectShot"),
    ("/call/getCallScreenshotInterval", "yes", "(&controller.CallAppController{}).GetCallScreenshotInterval", "查询1v1截屏频率", "session", "fetchShotPace"),
    ("/call/anchorCallRecordList", "yes", "(&controller.CallAppController{}).AnchorCallRecordList", "App主播视频通话记录", "session", "browseCallLog"),
    ("/message/sendPrivateMessage", "yes", "(&controller.MessageAppController{}).SendPrivateMessage", "发送私信", "inbox", "postDirectNote"),
    ("/message/privateMessageUnreadList", "yes", "(&controller.MessageAppController{}).PrivateMessageUnreadList", "私信未读列表", "inbox", "browseUnreadNotes"),
    ("/message/privateMessageBySender", "yes", "(&controller.MessageAppController{}).PrivateMessageBySender", "按发送者查私信", "inbox", "browseNotesByPeer"),
    ("/message/clearPrivateMessageUnread", "yes", "(&controller.MessageAppController{}).ClearPrivateMessageUnread", "清除指定私信未读", "inbox", "markPeerNotesRead"),
    ("/message/clearAllPrivateMessageUnread", "yes", "(&controller.MessageAppController{}).ClearAllPrivateMessageUnread", "清除全部私信未读", "inbox", "markAllNotesRead"),
    ("/message/batchDeletePrivateMessage", "yes", "(&controller.MessageAppController{}).BatchDeletePrivateMessage", "批量删除私信", "inbox", "removeNotesBatch"),
    ("/message/personalSystemMessageList", "yes", "(&controller.MessageAppController{}).PersonalSystemMessageList", "个人系统消息", "inbox", "browsePersonalNotices"),
    ("/message/activityMessageList", "yes", "(&controller.MessageAppController{}).ActivityMessageList", "活动消息列表", "inbox", "browseCampaignNotices"),
    ("/message/systemMessageUnreadList", "yes", "(&controller.MessageAppController{}).SystemMessageUnreadList", "系统消息未读", "inbox", "browseUnreadNotices"),
    ("/message/clearSystemMessageUnread", "yes", "(&controller.MessageAppController{}).ClearSystemMessageUnread", "系统消息已读", "inbox", "markNoticesRead"),
    ("/message/messageUnreadCount", "yes", "(&controller.MessageAppController{}).MessageUnreadCount", "未读数", "inbox", "countUnread"),
    ("/shortVideo/appPublishShortVideo", "yes", "RAW:controller.HandleAppPublishShortVideo", "发布短视频", "clip", "submitMedia"),
    ("/shortVideo/appShortVideoList", "yes", "(&controller.ShortVideoAppController{}).AppShortVideoList", "短视频列表", "clip", "browseFeed"),
    ("/shortVideo/appShortVideoScroll", "yes", "(&controller.ShortVideoAppController{}).AppShortVideoScroll", "短视频滑动列表", "clip", "browseFeedScroll"),
    ("/shortVideo/appShortVideoViewList", "yes", "(&controller.ShortVideoAppController{}).AppShortVideoViewList", "短视频观看列表", "clip", "browseViewed"),
    ("/shortVideo/appShortVideoPublishList", "yes", "(&controller.ShortVideoAppController{}).AppShortVideoPublishList", "我发布的短视频", "clip", "browsePublished"),
    ("/shortVideo/likeShortVideo", "yes", "(&controller.ShortVideoAppController{}).LikeShortVideo", "点赞短视频", "clip", "toggleLike"),
    ("/shortVideo/appShortVideoCfg", "yes", "(&controller.ShortVideoAppController{}).AppShortVideoCfg", "短视频配置", "clip", "fetchSettings"),
    ("/shortVideo/watchShortVideoStart", "yes", "(&controller.ShortVideoAppController{}).WatchShortVideoStart", "开始观看", "clip", "beginWatch"),
    ("/shortVideo/watchShortVideoEnd", "yes", "(&controller.ShortVideoAppController{}).WatchShortVideoEnd", "结束观看", "clip", "finishWatch"),
    ("/shortVideo/payShortVideo", "yes", "(&controller.ShortVideoAppController{}).PayShortVideo", "付费观看", "clip", "unlockMedia"),
    ("/shortVideo/appShortVideoWatchList", "yes", "(&controller.ShortVideoAppController{}).AppShortVideoWatchList", "观看记录", "clip", "browseWatchLog"),
    ("/shortVideo/appShortVideoCategoryList", "yes", "(&controller.ShortVideoAppController{}).AppShortVideoCategoryList", "短视频分类", "clip", "browseCategories"),
    ("/shortVideo/appShortVideoUploadRecordList", "yes", "(&controller.ShortVideoAppController{}).AppShortVideoUploadRecordList", "上传记录", "clip", "browseUploads"),
    ("/shortVideo/appShortVideoPendingReviewList", "yes", "(&controller.ShortVideoAppController{}).AppShortVideoPendingReviewList", "待审列表", "clip", "browsePendingReview"),
    ("/shortVideo/appDeleteShortVideo", "yes", "(&controller.ShortVideoAppController{}).AppDeleteShortVideo", "删除短视频", "clip", "removeMedia"),
    ("/shortVideo/appShortVideoStatList", "yes", "(&controller.ShortVideoAppController{}).AppShortVideoStatList", "短视频统计", "clip", "browseStats"),
    ("/shortVideo/appShortVideoPriceTierList", "yes", "(&controller.ShortVideoAppController{}).AppShortVideoPriceTierList", "价格档位", "clip", "browsePriceTiers"),
    ("/shortVideo/appUserShortVideoList", "yes", "(&controller.ShortVideoAppController{}).AppUserShortVideoList", "指定用户短视频", "clip", "browseUserFeed"),
    ("/game/appGameList", "yes", "(&controller.GameAppController{}).BrowseTitles", "标题列表", "play", "browseTitles"),
    ("/game/appGameStart", "yes", "(&controller.GameAppController{}).OpenTitle", "打开标题", "play", "openTitle"),
    ("/game/appGameBetList", "yes", "(&controller.GameAppController{}).AppGameBetList", "下注记录", "play", "browseBets"),
    ("/game/appGameConsumeRank", "yes", "(&controller.GameAppController{}).AppGameConsumeRank", "单场游戏消费榜", "play", "browseRoundSpend"),
    ("/gift/appGiftList", "yes", "(&controller.GiftAppController{}).GiftList", "礼物列表", "present", "browseCatalog"),
    ("/gift/receivedGiftIds", "yes", "(&controller.GiftAppController{}).ReceivedGiftIds", "主播收到过的礼物ID与数量", "present", "browseReceivedIds"),
    ("/anchorPhoto/list", "yes", "(&controller.AnchorPhotoAppController{}).List", "主播相册列表", "gallery", "browsePhotos"),
    ("/anchorPhoto/upload", "yes", "RAW:controller.HandleUploadAnchorPhoto", "上传主播相册照片", "gallery", "uploadPhoto"),
    ("/anchorPhoto/delete", "yes", "(&controller.AnchorPhotoAppController{}).Delete", "删除主播相册照片", "gallery", "removePhoto"),
    ("/anchorVideo/list", "yes", "(&controller.AnchorVideoAppController{}).List", "主播视频列表", "gallery", "browseVideos"),
    ("/anchorVideo/upload", "yes", "RAW:controller.HandleUploadAnchorVideo", "上传主播相册视频", "gallery", "uploadVideo"),
    ("/anchorVideo/update", "yes", "(&controller.AnchorVideoAppController{}).Update", "修改主播相册视频", "gallery", "updateVideo"),
    ("/anchorVideo/delete", "yes", "(&controller.AnchorVideoAppController{}).Delete", "删除主播相册视频", "gallery", "removeVideo"),
    ("/anchorVideo/unlock", "yes", "(&controller.AnchorVideoAppController{}).Unlock", "付费解锁主播相册视频", "gallery", "unlockVideo"),
    ("/anchorVideo/priceTierList", "yes", "(&controller.AnchorVideoAppController{}).PriceTierList", "主播相册短视频价格挡位", "gallery", "browseVideoPrices"),
    ("/rechargeOrder/reportChargePanelEnter", "yes", "(&controller.RechargeOrderAppController{}).ReportChargePanelEnter", "上报充值面板曝光", "topup", "notifyChargePanelEnter"),
    ("/rechargeOrder/createRechargeOrder", "yes", "(&controller.RechargeOrderAppController{}).CreateRechargeOrder", "创建充值订单", "topup", "openStoreOrder"),
    ("/rechargeOrder/createChannelRechargeOrder", "yes", "(&controller.RechargeOrderAppController{}).CreateChannelRechargeOrder", "渠道充值建单", "topup", "openChannelOrder"),
    ("/rechargeOrder/createCoinMerchantChannelRechargeOrder", "yes", "(&controller.RechargeOrderAppController{}).CreateCoinMerchantChannelRechargeOrder", "币商渠道建单", "topup", "openDealerChannelOrder"),
    ("/rechargeOrder/getChannelPayUserProfile", "yes", "(&controller.RechargeOrderAppController{}).GetChannelPayUserProfile", "查询付款人资料", "topup", "fetchPayerProfile"),
    ("/rechargeOrder/saveChannelPayUserProfile", "yes", "(&controller.RechargeOrderAppController{}).SaveChannelPayUserProfile", "保存付款人资料", "topup", "savePayerProfile"),
    ("/rechargeOrder/myRechargeOrderList", "yes", "(&controller.RechargeOrderAppController{}).MyRechargeOrderList", "我的充值订单", "topup", "browseMyOrders"),
    ("/rechargeOrder/checkRechargeOrderSuccess", "yes", "(&controller.RechargeOrderAppController{}).CheckRechargeOrderSuccess", "查询充值是否成功", "topup", "checkOrderPaid"),
    ("/rechargeCfg/rechargeCfgListForApp", "yes", "(&controller.RechargeCfgAppController{}).RechargeCfgList", "充值配置列表", "catalog", "browsePackages"),
    ("/rechargeCfg/rechargeCfgListByUserId", "no", "(&controller.RechargeCfgAppPublicController{}).RechargeCfgListByUserId", "按用户ID查充值配置", "catalog", "browsePackagesByUser"),
    ("/ticket/appTicketList", "yes", "(&controller.TicketAppController{}).AppTicketList", "门票列表", "pass", "browseTickets"),
    ("/privateRoomBilling/appBillingList", "yes", "(&controller.PrivateRoomBillingAppController{}).AppBillingList", "1v1计费档位", "rate", "browseMinutePrices"),
    ("/vip/getVipDetail", "yes", "(&controller.VipAppController{}).GetVipDetail", "VIP详情", "member", "fetchStatus"),
    ("/vipCfg/getVipCfgByLevel", "yes", "(&controller.VipCfgAppController{}).GetVipCfgByLevel", "按等级查VIP配置", "memberPlan", "fetchTier"),
    ("/vipCfg/vipCfgListForApp", "yes", "(&controller.VipCfgAppController{}).VipCfgListForApp", "VIP配置列表", "memberPlan", "browseTiers"),
    ("/banner/appBannerList", "yes", "(&controller.BannerAppController{}).AppBannerList", "首页Banner", "poster", "browseHome"),
    ("/agora/liveRoomToken", "yes", "(&controller.AgoraAppController{}).LiveRoomToken", "声网房间Token", "rtc", "issueChannelToken"),
    ("/agora/appId", "yes", "(&controller.AgoraAppController{}).AppId", "声网AppId", "rtc", "fetchVendorId"),
    ("/liveRoomTag/appLiveRoomTagList", "yes", "(&controller.LiveRoomTagAppController{}).AppLiveRoomTagList", "直播间标签", "label", "browseAll"),
    ("/liveRoomTag/appLiveRoomNormalTagList", "yes", "(&controller.LiveRoomTagAppController{}).AppLiveRoomNormalTagList", "普通直播间标签", "label", "browseNormal"),
    ("/liveFollow/follow", "yes", "(&controller.LiveFollowAppController{}).Follow", "关注主播", "social", "addHost"),
    ("/liveFollow/unfollow", "yes", "(&controller.LiveFollowAppController{}).Unfollow", "取消关注", "social", "removeHost"),
    ("/liveFollow/isFollowing", "yes", "(&controller.LiveFollowAppController{}).IsFollowing", "是否已关注", "social", "checkHost"),
    ("/liveFollow/followingList", "yes", "(&controller.LiveFollowAppController{}).FollowingList", "关注列表", "social", "browseHosts"),
    ("/liveFollow/followerList", "yes", "(&controller.LiveFollowAppController{}).FollowerList", "粉丝列表", "social", "browseFans"),
    ("/liveFollow/block", "yes", "(&controller.LiveFollowAppController{}).Block", "拉黑用户", "social", "banUser"),
    ("/liveFollow/unblock", "yes", "(&controller.LiveFollowAppController{}).Unblock", "取消拉黑", "social", "unbanUser"),
    ("/liveFollow/blockList", "yes", "(&controller.LiveFollowAppController{}).BlockList", "拉黑列表", "social", "browseBanned"),
    ("/liveRecord/appLiveRecordList", "yes", "(&controller.LiveRecordAppController{}).AppLiveRecordList", "主播直播记录", "history", "browseBroadcasts"),
    ("/liveRecord/appAnchorDailyEffectiveLiveList", "yes", "(&controller.LiveRecordAppController{}).AppAnchorDailyEffectiveLiveList", "App主播每日流水", "history", "browseDailyRevenue"),
    ("/richRank/appRichRankList", "yes", "(&controller.RichRankAppController{}).AppRichRankList", "富豪榜", "wealth", "browseBoard"),
    ("/anchorRank/appAnchorRankList", "yes", "(&controller.AnchorRankAppController{}).AppAnchorRankList", "主播红人榜", "star", "browseBoard"),
    ("/gameConsumeRank/appGameConsumeRankList", "yes", "(&controller.GameConsumeRankAppController{}).AppGameConsumeRankList", "游戏消费榜", "spend", "browseBoard"),
    ("/gold/exchangeGoldToDiamond", "yes", "(&controller.GoldAppController{}).ExchangeGoldToDiamond", "金币兑换钻石", "coin", "swapToGem"),
    ("/gold/transferGold", "yes", "(&controller.GoldAppController{}).TransferGold", "转赠金币", "coin", "sendToUser"),
    ("/gold/getCoinMerchantTransferRecordList", "yes", "(&controller.GoldAppController{}).GetCoinMerchantTransferRecordList", "币商转账记录", "coin", "browseDealerTransfers"),
    ("/userWithdraw/getWithdrawCfg", "yes", "(&controller.UserWithdrawAppController{}).GetWithdrawCfg", "用户提现配置", "payout", "fetchWithdrawPolicy"),
    ("/userWithdraw/listWithdrawCurrencies", "yes", "(&controller.UserWithdrawAppController{}).ListWithdrawCurrencies", "支持的提现币种", "payout", "browseWithdrawCurrencies"),
    ("/userWithdraw/getPayoutInfo", "yes", "(&controller.UserWithdrawAppController{}).GetPayoutInfo", "用户收款信息", "payout", "fetchPayeeProfile"),
    ("/userWithdraw/savePayoutInfo", "yes", "(&controller.UserWithdrawAppController{}).SavePayoutInfo", "保存用户收款信息", "payout", "savePayeeProfile"),
    ("/userWithdraw/applyWithdraw", "yes", "(&controller.UserWithdrawAppController{}).ApplyWithdraw", "申请提现", "payout", "requestCashOut"),
    ("/userWithdraw/listWithdrawLogs", "yes", "(&controller.UserWithdrawAppController{}).ListWithdrawLogs", "用户提现记录", "payout", "browseCashOutLogs"),
    ("/userWithdraw/listWithdrawTiers", "yes", "(&controller.UserWithdrawAppController{}).ListWithdrawTiers", "用户提现档位", "payout", "browseCashOutTiers"),
    ("/firstRechargeActivity/firstRechargeActivityCfgForApp", "yes", "(&controller.FirstRechargeActivityAppController{}).FirstRechargeActivityCfgForApp", "首充活动配置", "bonus", "fetchFirstPay"),
    ("/appVersion/appVersionQuery", "no", "(&controller.AppVersionAppController{}).AppVersionQuery", "App版本查询", "release", "lookupBuild"),
    ("/shareAppDownload/getApkDownloadUrl", "no", "(&controller.ShareAppDownloadAppController{}).GetApkDownloadUrl", "查询APK下载链接", "release", "lookupApkDownload"),
    ("/customerService/cfg", "no", "(&controller.CustomerServiceAppController{}).Cfg", "客服配置", "help", "fetchContact"),
    ("/appSwitch/getAppSwitches", "yes", "(&controller.AppSwitchAppController{}).GetAppSwitches", "App功能开关", "gates", "fetchAppGates"),
    ("/fiatCurrency/fiatCurrencyListForApp", "no", "(&controller.FiatCurrencyAppController{}).FiatCurrencyListForApp", "法币列表", "money", "browseFiats"),
    ("/firebase/getClientCfgForApp", "no", "(&controller.FirebaseAppController{}).GetClientCfgForApp", "Firebase客户端配置", "googleAuth", "fetchClientCfg"),
    ("/appsFlyer/getCfgForApp", "no", "(&controller.AppsFlyerAppController{}).GetCfgForApp", "AppsFlyer配置", "attribution", "fetchAppsFlyerCfg"),
    ("/coinMerchantRechargeCfg/coinMerchantRechargeCfgListForApp", "yes", "(&controller.CoinMerchantRechargeCfgAppController{}).CoinMerchantRechargeCfgList", "币商充值档位", "dealer", "browsePackages"),
    ("/coinMerchantRechargeCfg/paymentRegionList", "yes", "(&controller.CoinMerchantRechargeCfgAppController{}).PaymentRegionList", "币商支付区域", "dealer", "browsePayRegions"),
    ("/sysInfo/cfg", "no", "(&controller.SysInfoController{}).GetInfo", "系统配置", "boot", "loadConfig"),
]


# Sofie 模块 -> Mivya 模块。不得与旧前缀、Sofie 模块相同。
MIVYA_MODULE = {
    "access": "door",
    "profile": "identity",
    "studio": "venue",
    "campaign": "event",
    "session": "ring",
    "inbox": "courier",
    "clip": "snippet",
    "play": "titles",
    "present": "offering",
    "gallery": "album",
    "topup": "refill",
    "catalog": "pricing",
    "pass": "voucher",
    "rate": "tariff",
    "member": "patron",
    "memberPlan": "patronTier",
    "poster": "marquee",
    "rtc": "media",
    "label": "sticker",
    "social": "bond",
    "history": "archive",
    "wealth": "tycoon",
    "star": "fame",
    "spend": "outlay",
    "coin": "purse",
    "payout": "cashout",
    "bonus": "starter",
    "release": "edition",
    "help": "support",
    "gates": "toggles",
    "money": "currency",
    "googleAuth": "firebaseClient",
    "attribution": "tracker",
    "dealer": "reseller",
    "boot": "system",
}

# 动作名前缀，长的在前。整段动作名不得与旧末段、Sofie 动作相同。
MIVYA_ACTION_PREFIX = (
    ("signIn", "logOn"),
    ("keepAlive", "pulse"),
    ("hangUp", "dropLine"),
    ("unsilence", "unmute"),
    ("unlock", "redeem"),
    ("unban", "lift"),
    ("repush", "resend"),
    ("dispatch", "issue"),
    ("create", "register"),
    ("reset", "renew"),
    ("replace", "rewrite"),
    ("browse", "scan"),
    ("submit", "file"),
    ("lookup", "resolve"),
    ("report", "signal"),
    ("notify", "ping"),
    ("change", "alter"),
    ("rename", "retitle"),
    ("upload", "put"),
    ("update", "revise"),
    ("cancel", "abort"),
    ("accept", "agree"),
    ("decline", "refuse"),
    ("request", "ask"),
    ("release", "free"),
    ("relocate", "shift"),
    ("invite", "summon"),
    ("silence", "mute"),
    ("remove", "drop"),
    ("toggle", "flip"),
    ("finish", "complete"),
    ("replace", "rewrite"),
    ("fetch", "pull"),
    ("close", "retire"),
    ("begin", "start"),
    ("enter", "stepInto"),
    ("issue", "mint"),
    ("apply", "place"),
    ("clear", "wipe"),
    ("count", "tally"),
    ("check", "probe"),
    ("save", "store"),
    ("send", "transfer"),
    ("swap", "convert"),
    ("mark", "ack"),
    ("post", "deliver"),
    ("link", "attach"),
    ("lock", "seal"),
    ("load", "read"),
    ("exit", "stepOut"),
    ("open", "launch"),
    ("seat", "placeGuest"),
    ("ack", "confirm"),
    ("add", "follow"),
    ("ban", "block"),
    ("end", "cease"),
    ("set", "tune"),
)

# Sofie 模块 -> Roveya 模块。不得与旧前缀、Sofie、Mivya 模块相同。
ROVEYA_MODULE = {
    "access": "gate",
    "profile": "avatar",
    "studio": "stagehouse",
    "campaign": "promo",
    "session": "callpad",
    "inbox": "relay",
    "clip": "reel",
    "play": "arcade",
    "present": "bundle",
    "gallery": "vault",
    "topup": "wallet",
    "catalog": "shelf",
    "pass": "admit",
    "rate": "quote",
    "member": "club",
    "memberPlan": "clubPlan",
    "poster": "bannerwall",
    "rtc": "stream",
    "label": "tagset",
    "social": "circle",
    "history": "timeline",
    "wealth": "rankrich",
    "star": "rankstar",
    "spend": "rankspend",
    "coin": "chips",
    "payout": "remit",
    "bonus": "perk",
    "release": "build",
    "help": "desk",
    "gates": "switchboard",
    "money": "fiat",
    "googleAuth": "oauth",
    "attribution": "trace",
    "dealer": "vendor",
    "boot": "kernel",
}

def mivya_module(sofie_mod: str) -> str:
    try:
        return MIVYA_MODULE[sofie_mod]
    except KeyError:
        raise SystemExit(f"missing mivya module for sofie module {sofie_mod}")


def mivya_action(sofie_act: str) -> str:
    for old, new in MIVYA_ACTION_PREFIX:
        if sofie_act.startswith(old) and (len(sofie_act) == len(old) or sofie_act[len(old)].isupper()):
            return new + sofie_act[len(old):]
    raise SystemExit(f"missing mivya action prefix for {sofie_act}")


def roveya_module(sofie_mod: str) -> str:
    try:
        return ROVEYA_MODULE[sofie_mod]
    except KeyError:
        raise SystemExit(f"missing roveya module for sofie module {sofie_mod}")


_ROVEYA_ACTION_CACHE = None


def _build_roveya_action_map():
    global _ROVEYA_ACTION_CACHE
    if _ROVEYA_ACTION_CACHE is not None:
        return _ROVEYA_ACTION_CACHE
    seen = {}
    out = {}
    for old, _, _, _, mod, act in APIS:
        mid = mivya_action(act)
        base = "rv" + mid[0].upper() + mid[1:]
        ra = base
        if ra in seen:
            rm = roveya_module(mod)
            ra = base + rm[0].upper() + rm[1:]
        if ra in seen:
            raise SystemExit(f"duplicate roveya action: {ra} ({old} vs {seen[ra]})")
        seen[ra] = old
        out[(mod, act)] = ra
    _ROVEYA_ACTION_CACHE = out
    return out


def roveya_action(sofie_mod: str, sofie_act: str) -> str:
    """Roveya 动作名：Mivya 动作加 rv 前缀；冲突时追加 Roveya 模块名。"""
    return _build_roveya_action_map()[(sofie_mod, sofie_act)]


def validate():
    global _ROVEYA_ACTION_CACHE
    _ROVEYA_ACTION_CACHE = None
    _build_roveya_action_map()
    olds, news, last_new, last_old = set(), set(), set(), set()
    old_mods = set()
    sofie_mods = set()
    for old, _auth, _fn, _sum, mod, act in APIS:
        if old in olds:
            raise SystemExit(f"duplicate old {old}")
        olds.add(old)
        new = f"/sofie/{mod}/{act}"
        if new in news:
            raise SystemExit(f"duplicate new {new}")
        news.add(new)
        old_mod = old.strip("/").split("/")[0]
        old_last = old.rsplit("/", 1)[-1]
        if act == old_last:
            raise SystemExit(f"action same as old last: {old} -> {act}")
        if mod == old_mod:
            raise SystemExit(f"module same as old prefix: {old} -> {mod}")
        last_new.add(act)
        last_old.add(old_last)
        old_mods.add(old_mod)
        sofie_mods.add(mod)
    overlap = last_new & last_old
    if overlap:
        raise SystemExit(f"new action collides with some old last segment: {sorted(overlap)}")

    mivya_paths = set()
    mivya_mods = set()
    mivya_acts = set()
    for _old, _auth, _fn, _sum, mod, act in APIS:
        mm, ma = mivya_module(mod), mivya_action(act)
        if mm.casefold() in {x.casefold() for x in old_mods | sofie_mods}:
            raise SystemExit(f"mivya module collides: {mm}")
        if ma.casefold() in {x.casefold() for x in last_old | last_new}:
            raise SystemExit(f"mivya action collides with old or sofie: {mod}/{act} -> {ma}")
        path = f"/mivya/{mm}/{ma}"
        if path in mivya_paths:
            raise SystemExit(f"duplicate mivya {path}")
        mivya_paths.add(path)
        mivya_mods.add(mm)
        mivya_acts.add(ma)
    if mivya_mods & (old_mods | sofie_mods) or mivya_acts & (last_old | last_new):
        raise SystemExit("mivya names overlap old or sofie")

    roveya_paths = set()
    roveya_mods = set()
    roveya_acts = set()
    forbidden_mods_cf = {x.casefold() for x in old_mods | sofie_mods | mivya_mods}
    forbidden_acts_cf = {x.casefold() for x in last_old | last_new | mivya_acts}
    for _old, _auth, _fn, _sum, mod, act in APIS:
        rm, ra = roveya_module(mod), roveya_action(mod, act)
        if rm.casefold() in forbidden_mods_cf:
            raise SystemExit(f"roveya module collides with old, sofie or mivya: {rm}")
        if ra.casefold() in forbidden_acts_cf:
            raise SystemExit(f"roveya action collides with old, sofie or mivya: {mod}/{act} -> {ra}")
        path = f"/roveya/{rm}/{ra}"
        if path in roveya_paths:
            raise SystemExit(f"duplicate roveya {path}")
        roveya_paths.add(path)
        roveya_mods.add(rm)
        if ra in roveya_acts:
            raise SystemExit(f"duplicate roveya action: {ra}")
        roveya_acts.add(ra)
    if roveya_mods & (old_mods | sofie_mods | mivya_mods) or roveya_acts & (last_old | last_new | mivya_acts):
        raise SystemExit("roveya names overlap old, sofie or mivya")


def handler_expr(fn: str) -> str:
    if fn.startswith("RAW:"):
        return fn[4:]
    return f"jsonHandler({fn})"


def write_go(pkg, prefix, only_fn, setup_fn, out_dir, namer):
    groups = defaultdict(lambda: {"yes": [], "no": []})
    for row in APIS:
        old, auth, fn, summary, mod, act = row
        mod, act = namer(mod, act)
        groups[mod][auth].append((old, fn, summary, act))

    lines = [
        f"package {pkg}",
        "",
        "// Code generated by gen_sofie.py; DO NOT EDIT.",
        "",
        "import (",
        '\t"xr-game-server/controller"',
        '\t"xr-game-server/core/httpserver"',
        ")",
        "",
        "func Init() {",
    ]
    for mod in sorted(groups):
        for auth in ("yes", "no"):
            items = groups[mod][auth]
            if not items:
                continue
            reg = "RegAppRouteGroup" if auth == "yes" else "RegNonAuthAppRouteGroup"
            lines.append(f'\thttpserver.{reg}("{prefix}/{mod}", []httpserver.AppRoute{{')
            for _old, fn, _summary, act in items:
                lines.append(f'\t\t{{Path: "/{act}", Handler: {handler_expr(fn)}}},')
            lines.append("\t})")
    lines.append(f"\t{only_fn}()")
    lines.append(f"\t{setup_fn}()")
    lines.append("}")
    lines.append("")
    (out_dir / "routes_gen.go").write_text("\n".join(lines) + "\n", encoding="utf-8")


def old_http_method(old: str) -> str:
    if old == "/sysInfo/cfg":
        return "get"
    return "post"


def write_openapi_map(pkg, prefix, out_dir, namer):
    lines = [
        f"package {pkg}",
        "",
        "// Code generated by gen_sofie.py; DO NOT EDIT.",
        "",
        "type openAPIDocRoute struct {",
        "\tOldMethod string",
        "\tOldPath   string",
        "\tNewPath   string",
        "\tTag       string",
        "\tSummary   string",
        "}",
        "",
        "var openAPIDocRoutes = []openAPIDocRoute{",
    ]
    for old, _auth, _fn, summary, mod, act in APIS:
        method = old_http_method(old)
        mod, act = namer(mod, act)
        new = f"{prefix}/{mod}/{act}"
        lines.append(
            f'\t{{OldMethod: "{method}", OldPath: "{old}", NewPath: "{new}", Tag: "{mod}", Summary: "{summary}"}},'
        )
    lines.append("}")
    lines.append("")
    (out_dir / "openapi_map_gen.go").write_text("\n".join(lines) + "\n", encoding="utf-8")


def write_md(title, prefix, intro, notes, out_dir, namer):
    rows = [
        f"# {title} 接口对接表",
        "",
        intro,
        "",
        "| 模块 | 说明 | 鉴权 | 旧 URL | 新 URL |",
        "| --- | --- | --- | --- | --- |",
    ]
    for old, auth, _fn, summary, mod, act in APIS:
        mod, act = namer(mod, act)
        rows.append(
            f"| `{mod}` | {summary} | {'需要登录' if auth == 'yes' else '免登录'} | `POST {old}` | `POST {prefix}/{mod}/{act}` |"
        )
    rows.append("")
    rows.append("说明：")
    rows.append("")
    rows.extend(notes)
    rows.append("")
    (out_dir / "README.md").write_text("\n".join(rows), encoding="utf-8")


def same_names(mod, act):
    return mod, act


def mivya_names(mod, act):
    return mivya_module(mod), mivya_action(act)


def roveya_names(mod, act):
    return roveya_module(mod), roveya_action(mod, act)


if __name__ == "__main__":
    validate()
    write_go("sofie", "/sofie", "registerSofieOnlyRoutes", "setupSofieOpenApi", ROOT, same_names)
    write_openapi_map("sofie", "/sofie", ROOT, same_names)
    sofie_notes = [
        "- `/sysInfo/cfg` 旧接口为 GET，Sofie 对应接口改为 POST，请求体仍按原字段。",
        "- 创建房间、上传头像、发布短视频仍为 multipart，路径换成 Sofie 新地址即可。",
        "- Apifox/OpenAPI 仅 `config/local` 开启，独立地址见 `server.sofieOpenapiPath` / `server.sofieSwaggerPath`，不与旧 App 文档混用。",
        "- `POST /sofie/play/browseTitles`：应答列表项用 `titleCode`（旧接口为 `gameCode`），避免字段名含 game。",
        "- `POST /sofie/play/openTitle`：请求用 `titleCode`（旧接口为 `gameCode`）；`roomId`/`urlParams`/`link` 不变。",
        "- `POST /sofie/gallery/uploadVideo`：仅单个 `file`；必填 `price`（须为已上架价格挡位）、可选 `description`（最多200字）。",
        "- `POST /sofie/gallery/browseVideos`：库拉主播视频最多1000再分页；项含 `id`/`price`/`paid`（价格0或已购或本人为 true）。",
        "- `POST /sofie/gallery/unlockVideo`：入参 `videoId`；扣钻解锁并写购买记录；缓存 key=`userId_anchorId`；已购/免费/本人 `deducted=0`。",
    ]
    write_md(
        "Sofie App",
        "/sofie",
        "新旧并存：旧路径仍可用。Sofie 路径统一 `POST /sofie/{模块}/{动作}`，请求体字段默认与旧接口相同。",
        sofie_notes,
        ROOT,
        same_names,
    )
    mivya_root = ROOT.parent / "mivya"
    mivya_root.mkdir(exist_ok=True)
    write_go("mivya", "/mivya", "registerMivyaOnlyRoutes", "setupMivyaOpenApi", mivya_root, mivya_names)
    write_openapi_map("mivya", "/mivya", mivya_root, mivya_names)
    title_mod, title_list = mivya_names("play", "browseTitles")
    _, title_open = mivya_names("play", "openTitle")
    album_mod, album_put = mivya_names("gallery", "uploadVideo")
    _, album_list = mivya_names("gallery", "browseVideos")
    _, album_unlock = mivya_names("gallery", "unlockVideo")
    mivya_notes = [
        "- `/sysInfo/cfg` 旧接口为 GET，Mivya 对应接口改为 POST，请求体仍按原字段。",
        "- 创建房间、上传头像、发布短视频仍为 multipart，路径换成 Mivya 新地址即可。",
        "- Apifox/OpenAPI 仅 `config/local` 开启，独立地址见 `server.mivyaOpenapiPath` / `server.mivyaSwaggerPath`，不与旧 App、Sofie 文档混用。",
        "- 模块名、动作名与旧 App、Sofie 都不同；请求体字段默认与旧接口相同。",
        f"- `POST /mivya/{title_mod}/{title_list}`：应答列表项用 `titleCode`（旧接口为 `gameCode`），避免字段名含 game。",
        f"- `POST /mivya/{title_mod}/{title_open}`：请求用 `titleCode`（旧接口为 `gameCode`）；`roomId`/`urlParams`/`link` 不变。",
        f"- `POST /mivya/{album_mod}/{album_put}`：仅单个 `file`；必填 `price`（须为已上架价格挡位）、可选 `description`（最多200字）。",
        f"- `POST /mivya/{album_mod}/{album_list}`：库拉主播视频最多1000再分页；项含 `id`/`price`/`paid`（价格0或已购或本人为 true）。",
        f"- `POST /mivya/{album_mod}/{album_unlock}`：入参 `videoId`；扣钻解锁并写购买记录；缓存 key=`userId_anchorId`；已购/免费/本人 `deducted=0`。",
    ]
    write_md(
        "Mivya App",
        "/mivya",
        "新旧并存：旧路径仍可用。Mivya 路径统一 `POST /mivya/{模块}/{动作}`，模块名和动作名与旧 App、Sofie 都不同，请求体字段默认与旧接口相同。",
        mivya_notes,
        mivya_root,
        mivya_names,
    )
    roveya_root = ROOT.parent / "roveya"
    roveya_root.mkdir(exist_ok=True)
    write_go("roveya", "/roveya", "registerRoveyaOnlyRoutes", "setupRoveyaOpenApi", roveya_root, roveya_names)
    write_openapi_map("roveya", "/roveya", roveya_root, roveya_names)
    title_mod, title_list = roveya_names("play", "browseTitles")
    _, title_open = roveya_names("play", "openTitle")
    album_mod, album_put = roveya_names("gallery", "uploadVideo")
    _, album_list = roveya_names("gallery", "browseVideos")
    _, album_unlock = roveya_names("gallery", "unlockVideo")
    roveya_notes = [
        "- `/sysInfo/cfg` 旧接口为 GET，Roveya 对应接口改为 POST，请求体仍按原字段。",
        "- 创建房间、上传头像、发布短视频仍为 multipart，路径换成 Roveya 新地址即可。",
        "- Apifox/OpenAPI 仅 `config/local` 开启，独立地址见 `server.roveyaOpenapiPath` / `server.roveyaSwaggerPath`；导入步骤见 `go-src/api/roveya/APIFOX.md`，或 `pub-tool/go-local/export-app-openapi.bat` 导出 `go-build/roveya-openapi.json`。",
        "- 模块名、动作名与旧 App、Sofie、Mivya 都不同；请求体字段默认与旧接口相同。",
        f"- `POST /roveya/{title_mod}/{title_list}`：应答列表项用 `titleCode`（旧接口为 `gameCode`），避免字段名含 game。",
        f"- `POST /roveya/{title_mod}/{title_open}`：请求用 `titleCode`（旧接口为 `gameCode`）；`roomId`/`urlParams`/`link` 不变。",
        f"- `POST /roveya/{album_mod}/{album_put}`：仅单个 `file`；必填 `price`（须为已上架价格挡位）、可选 `description`（最多200字）。",
        f"- `POST /roveya/{album_mod}/{album_list}`：库拉主播视频最多1000再分页；项含 `id`/`price`/`paid`（价格0或已购或本人为 true）。",
        f"- `POST /roveya/{album_mod}/{album_unlock}`：入参 `videoId`；扣钻解锁并写购买记录；缓存 key=`userId_anchorId`；已购/免费/本人 `deducted=0`。",
    ]
    write_md(
        "Roveya App",
        "/roveya",
        "新旧并存：旧路径仍可用。Roveya 路径统一 `POST /roveya/{模块}/{动作}`，模块名和动作名与旧 App、Sofie、Mivya 都不同，请求体字段默认与旧接口相同。",
        roveya_notes,
        roveya_root,
        roveya_names,
    )
    try:
        from gen_mivya_roveya_md import main as _gen_mivya_roveya_md

        _gen_mivya_roveya_md()
    except ImportError:
        pass
    print(f"generated {len(APIS)} sofie, mivya and roveya routes")
