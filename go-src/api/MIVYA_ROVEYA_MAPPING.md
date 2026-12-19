# Mivya ↔ Roveya App 接口对照表

> 数据来自 `gen_sofie.py` 映射表。修改后执行：
> `python go-src/api/sofie/gen_mivya_roveya_md.py`（或随 `gen_sofie.py` 一并生成）

- 旧 App 路径仍可用；**请求体字段**默认与旧接口相同。
- Mivya：`POST /mivya/{模块}/{动作}`
- Roveya：`POST /roveya/{模块}/{动作}`（动作名 = Mivya 动作加 `rv` 前缀；同名时追加 Roveya 模块名）
- `/sysInfo/cfg` 旧接口为 **GET**；Mivya / Roveya 为 **POST**。

| 说明 | 鉴权 | 旧 URL | Mivya 模块 | Mivya 动作 | Mivya URL | Roveya 模块 | Roveya 动作 | Roveya URL |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 发送短信验证码 | 免登录 | `POST /auth/sendCode` | `door` | `issueSmsOtp` | `POST /mivya/door/issueSmsOtp` | `gate` | `rvIssueSmsOtp` | `POST /roveya/gate/rvIssueSmsOtp` |
| 发送邮箱验证码 | 免登录 | `POST /auth/sendEmailCode` | `door` | `issueMailOtp` | `POST /mivya/door/issueMailOtp` | `gate` | `rvIssueMailOtp` | `POST /roveya/gate/rvIssueMailOtp` |
| 邮箱登录 | 免登录 | `POST /auth/emailLogin` | `door` | `logOnByMailbox` | `POST /mivya/door/logOnByMailbox` | `gate` | `rvLogOnByMailbox` | `POST /roveya/gate/rvLogOnByMailbox` |
| Firebase登录 | 免登录 | `POST /auth/firebaseLogin` | `door` | `logOnByFirebase` | `POST /mivya/door/logOnByFirebase` | `gate` | `rvLogOnByFirebase` | `POST /roveya/gate/rvLogOnByFirebase` |
| 手机号注册 | 免登录 | `POST /auth/phoneRegister` | `door` | `registerPhoneAccount` | `POST /mivya/door/registerPhoneAccount` | `gate` | `rvRegisterPhoneAccount` | `POST /roveya/gate/rvRegisterPhoneAccount` |
| 手机号登录 | 免登录 | `POST /auth/phoneLogin` | `door` | `logOnByMobile` | `POST /mivya/door/logOnByMobile` | `gate` | `rvLogOnByMobile` | `POST /roveya/gate/rvLogOnByMobile` |
| 币商登录 | 免登录 | `POST /auth/coinMerchantLogin` | `door` | `logOnByDealer` | `POST /mivya/door/logOnByDealer` | `gate` | `rvLogOnByDealer` | `POST /roveya/gate/rvLogOnByDealer` |
| 设备码登录 | 免登录 | `POST /auth/deviceLogin` | `door` | `logOnByDeviceCode` | `POST /mivya/door/logOnByDeviceCode` | `gate` | `rvLogOnByDeviceCode` | `POST /roveya/gate/rvLogOnByDeviceCode` |
| H5设备码登录 | 免登录 | `POST /auth/h5DeviceLogin` | `door` | `logOnByH5Device` | `POST /mivya/door/logOnByH5Device` | `gate` | `rvLogOnByH5Device` | `POST /roveya/gate/rvLogOnByH5Device` |
| 手机号重置密码 | 免登录 | `POST /auth/phoneResetPassword` | `door` | `renewMobileSecret` | `POST /mivya/door/renewMobileSecret` | `gate` | `rvRenewMobileSecret` | `POST /roveya/gate/rvRenewMobileSecret` |
| 修改登录密码 | 需要登录 | `POST /auth/phoneChangePassword` | `door` | `rewriteMobileSecret` | `POST /mivya/door/rewriteMobileSecret` | `gate` | `rvRewriteMobileSecret` | `POST /roveya/gate/rvRewriteMobileSecret` |
| 绑定邮箱 | 需要登录 | `POST /auth/bindEmail` | `door` | `attachMailbox` | `POST /mivya/door/attachMailbox` | `gate` | `rvAttachMailbox` | `POST /roveya/gate/rvAttachMailbox` |
| 绑定Firebase | 需要登录 | `POST /auth/bindFirebase` | `door` | `attachFirebase` | `POST /mivya/door/attachFirebase` | `gate` | `rvAttachFirebase` | `POST /roveya/gate/rvAttachFirebase` |
| 获取当前用户信息 | 需要登录 | `POST /userInfo/get` | `identity` | `pullMine` | `POST /mivya/identity/pullMine` | `avatar` | `rvPullMine` | `POST /roveya/avatar/rvPullMine` |
| 获取用户扩展信息 | 需要登录 | `POST /userInfo/getUserExt` | `identity` | `pullExtra` | `POST /mivya/identity/pullExtra` | `avatar` | `rvPullExtra` | `POST /roveya/avatar/rvPullExtra` |
| 修改昵称 | 需要登录 | `POST /userInfo/updateNickname` | `identity` | `retitleNick` | `POST /mivya/identity/retitleNick` | `avatar` | `rvRetitleNick` | `POST /roveya/avatar/rvRetitleNick` |
| 修改备注 | 需要登录 | `POST /userInfo/updateRemark` | `identity` | `rewriteRemark` | `POST /mivya/identity/rewriteRemark` | `avatar` | `rvRewriteRemark` | `POST /roveya/avatar/rvRewriteRemark` |
| 修改性别 | 需要登录 | `POST /userInfo/updateGender` | `identity` | `alterSex` | `POST /mivya/identity/alterSex` | `avatar` | `rvAlterSex` | `POST /roveya/avatar/rvAlterSex` |
| 修改生日 | 需要登录 | `POST /userInfo/updateBirthday` | `identity` | `alterBirthDate` | `POST /mivya/identity/alterBirthDate` | `avatar` | `rvAlterBirthDate` | `POST /roveya/avatar/rvAlterBirthDate` |
| 查询货币流水 | 需要登录 | `POST /userInfo/getCurrencyLog` | `identity` | `scanLedger` | `POST /mivya/identity/scanLedger` | `avatar` | `rvScanLedger` | `POST /roveya/avatar/rvScanLedger` |
| 注销账号 | 需要登录 | `POST /userInfo/cancelAccount` | `identity` | `retireAccount` | `POST /mivya/identity/retireAccount` | `avatar` | `rvRetireAccount` | `POST /roveya/avatar/rvRetireAccount` |
| 提交反馈 | 需要登录 | `POST /userInfo/feedback` | `identity` | `fileOpinion` | `POST /mivya/identity/fileOpinion` | `avatar` | `rvFileOpinion` | `POST /roveya/avatar/rvFileOpinion` |
| 举报用户 | 需要登录 | `POST /userInfo/report` | `identity` | `fileComplaint` | `POST /mivya/identity/fileComplaint` | `avatar` | `rvFileComplaint` | `POST /roveya/avatar/rvFileComplaint` |
| 上报归因 | 需要登录 | `POST /userInfo/reportAttribution` | `identity` | `fileAttribution` | `POST /mivya/identity/fileAttribution` | `avatar` | `rvFileAttribution` | `POST /roveya/avatar/rvFileAttribution` |
| 上报注册客户端IP | 需要登录 | `POST /userInfo/reportRegisterClientIps` | `identity` | `fileRegisterClientIps` | `POST /mivya/identity/fileRegisterClientIps` | `avatar` | `rvFileRegisterClientIps` | `POST /roveya/avatar/rvFileRegisterClientIps` |
| 按邀请码查用户 | 需要登录 | `POST /userInfo/getByInviteCode` | `identity` | `resolveByInvite` | `POST /mivya/identity/resolveByInvite` | `avatar` | `rvResolveByInvite` | `POST /roveya/avatar/rvResolveByInvite` |
| 上报邀请人 | 需要登录 | `POST /userInfo/reportInviter` | `identity` | `fileInviter` | `POST /mivya/identity/fileInviter` | `avatar` | `rvFileInviter` | `POST /roveya/avatar/rvFileInviter` |
| 名下邀请人列表 | 需要登录 | `POST /userInfo/inviteeList` | `identity` | `scanInvitees` | `POST /mivya/identity/scanInvitees` | `avatar` | `rvScanInvitees` | `POST /roveya/avatar/rvScanInvitees` |
| 主播上报工作状态 | 需要登录 | `POST /userInfo/reportAnchorWorkStatus` | `identity` | `fileAnchorWorkStatus` | `POST /mivya/identity/fileAnchorWorkStatus` | `avatar` | `rvFileAnchorWorkStatus` | `POST /roveya/avatar/rvFileAnchorWorkStatus` |
| 官网验证码销户 | 免登录 | `POST /userInfo/cancelAccountByCode` | `identity` | `retireAccountByOtp` | `POST /mivya/identity/retireAccountByOtp` | `avatar` | `rvRetireAccountByOtp` | `POST /roveya/avatar/rvRetireAccountByOtp` |
| 上传头像 | 需要登录 | `POST /userInfo/uploadAvatar` | `identity` | `alterPhoto` | `POST /mivya/identity/alterPhoto` | `avatar` | `rvAlterPhoto` | `POST /roveya/avatar/rvAlterPhoto` |
| 创建/更新直播间 | 需要登录 | `POST /liveRoom/create` | `venue` | `launchBooth` | `POST /mivya/venue/launchBooth` | `stagehouse` | `rvLaunchBooth` | `POST /roveya/stagehouse/rvLaunchBooth` |
| 开通1v1房间 | 需要登录 | `POST /liveRoom/createOneToOne` | `venue` | `launchDirectBooth` | `POST /mivya/venue/launchDirectBooth` | `stagehouse` | `rvLaunchDirectBooth` | `POST /roveya/stagehouse/rvLaunchDirectBooth` |
| 上传1v1封面 | 需要登录 | `POST /liveRoom/uploadOneToOneCover` | `venue` | `putDirectBoothCover` | `POST /mivya/venue/putDirectBoothCover` | `stagehouse` | `rvPutDirectBoothCover` | `POST /roveya/stagehouse/rvPutDirectBoothCover` |
| 查询1v1房间配置 | 需要登录 | `POST /liveRoom/getOneToOne` | `venue` | `pullDirectBooth` | `POST /mivya/venue/pullDirectBooth` | `stagehouse` | `rvPullDirectBooth` | `POST /roveya/stagehouse/rvPullDirectBooth` |
| 开播 | 需要登录 | `POST /liveRoom/startLive` | `venue` | `startBroadcast` | `POST /mivya/venue/startBroadcast` | `stagehouse` | `rvStartBroadcast` | `POST /roveya/stagehouse/rvStartBroadcast` |
| 下播 | 需要登录 | `POST /liveRoom/stopLive` | `venue` | `ceaseBroadcast` | `POST /mivya/venue/ceaseBroadcast` | `stagehouse` | `rvCeaseBroadcast` | `POST /roveya/stagehouse/rvCeaseBroadcast` |
| 开关摄像头 | 需要登录 | `POST /liveRoom/setLiveCameraEnabled` | `venue` | `tuneBroadcastCamera` | `POST /mivya/venue/tuneBroadcastCamera` | `stagehouse` | `rvTuneBroadcastCamera` | `POST /roveya/stagehouse/rvTuneBroadcastCamera` |
| 修改封面 | 需要登录 | `POST /liveRoom/updateCover` | `venue` | `rewriteCover` | `POST /mivya/venue/rewriteCover` | `stagehouse` | `rvRewriteCover` | `POST /roveya/stagehouse/rvRewriteCover` |
| 修改公告 | 需要登录 | `POST /liveRoom/updateNotice` | `venue` | `rewriteNotice` | `POST /mivya/venue/rewriteNotice` | `stagehouse` | `rvRewriteNotice` | `POST /roveya/stagehouse/rvRewriteNotice` |
| 语聊麦位挡位 | 需要登录 | `POST /voiceChatMicSeatTier/appTierList` | `venue` | `scanVoiceChatMicSeatTiers` | `POST /mivya/venue/scanVoiceChatMicSeatTiers` | `stagehouse` | `rvScanVoiceChatMicSeatTiers` | `POST /roveya/stagehouse/rvScanVoiceChatMicSeatTiers` |
| 加入直播间 | 需要登录 | `POST /liveRoom/join` | `venue` | `stepIntoHall` | `POST /mivya/venue/stepIntoHall` | `stagehouse` | `rvStepIntoHall` | `POST /roveya/stagehouse/rvStepIntoHall` |
| 上报直播首帧渲染完成 | 需要登录 | `POST /liveRoom/reportLiveFirstFrameRendered` | `venue` | `pingLiveFirstFrameReady` | `POST /mivya/venue/pingLiveFirstFrameReady` | `stagehouse` | `rvPingLiveFirstFrameReady` | `POST /roveya/stagehouse/rvPingLiveFirstFrameReady` |
| 上报半屏游戏窗口曝光 | 需要登录 | `POST /liveRoom/reportMiniGameExposure` | `venue` | `pingMiniGameExposure` | `POST /mivya/venue/pingMiniGameExposure` | `stagehouse` | `rvPingMiniGameExposure` | `POST /roveya/stagehouse/rvPingMiniGameExposure` |
| 上报游戏WebView成功加载 | 需要登录 | `POST /liveRoom/reportMiniGameWebViewLoadSuccess` | `venue` | `pingMiniGameWebViewLoadSuccess` | `POST /mivya/venue/pingMiniGameWebViewLoadSuccess` | `stagehouse` | `rvPingMiniGameWebViewLoadSuccess` | `POST /roveya/stagehouse/rvPingMiniGameWebViewLoadSuccess` |
| 上报点击游戏手柄 | 需要登录 | `POST /liveRoom/reportMiniGameControllerClick` | `venue` | `pingMiniGameControllerClick` | `POST /mivya/venue/pingMiniGameControllerClick` | `stagehouse` | `rvPingMiniGameControllerClick` | `POST /roveya/stagehouse/rvPingMiniGameControllerClick` |
| 上报Spin点击 | 需要登录 | `POST /liveRoom/reportMiniGameSpinClick` | `venue` | `pingMiniGameSpinClick` | `POST /mivya/venue/pingMiniGameSpinClick` | `stagehouse` | `rvPingMiniGameSpinClick` | `POST /roveya/stagehouse/rvPingMiniGameSpinClick` |
| 上报游戏+ | 需要登录 | `POST /liveRoom/reportMiniGamePlusClick` | `venue` | `pingMiniGamePlusClick` | `POST /mivya/venue/pingMiniGamePlusClick` | `stagehouse` | `rvPingMiniGamePlusClick` | `POST /roveya/stagehouse/rvPingMiniGamePlusClick` |
| 上报语聊房礼物面板点击 | 需要登录 | `POST /liveRoom/reportVoiceRoomGiftClick` | `venue` | `pingVoiceRoomGiftClick` | `POST /mivya/venue/pingVoiceRoomGiftClick` | `stagehouse` | `rvPingVoiceRoomGiftClick` | `POST /roveya/stagehouse/rvPingVoiceRoomGiftClick` |
| 上报秀场直播间礼物面板点击 | 需要登录 | `POST /liveRoom/reportHotLiveRoomGiftClick` | `venue` | `pingHotLiveRoomGiftClick` | `POST /mivya/venue/pingHotLiveRoomGiftClick` | `stagehouse` | `rvPingHotLiveRoomGiftClick` | `POST /roveya/stagehouse/rvPingHotLiveRoomGiftClick` |
| 离开直播间 | 需要登录 | `POST /liveRoom/leave` | `venue` | `stepOutHall` | `POST /mivya/venue/stepOutHall` | `stagehouse` | `rvStepOutHall` | `POST /roveya/stagehouse/rvStepOutHall` |
| 查询本场直播记录 | 需要登录 | `POST /liveRoom/getLiveRecord` | `venue` | `pullRound` | `POST /mivya/venue/pullRound` | `stagehouse` | `rvPullRound` | `POST /roveya/stagehouse/rvPullRound` |
| 在线观众列表 | 需要登录 | `POST /liveRoom/onlineList` | `venue` | `scanAudience` | `POST /mivya/venue/scanAudience` | `stagehouse` | `rvScanAudience` | `POST /roveya/stagehouse/rvScanAudience` |
| VIP在线观众 | 需要登录 | `POST /liveRoom/vipOnlineList` | `venue` | `scanVipAudience` | `POST /mivya/venue/scanVipAudience` | `stagehouse` | `rvScanVipAudience` | `POST /roveya/stagehouse/rvScanVipAudience` |
| 贡献榜 | 需要登录 | `POST /liveRoom/contributionRank` | `venue` | `scanContribution` | `POST /mivya/venue/scanContribution` | `stagehouse` | `rvScanContribution` | `POST /roveya/stagehouse/rvScanContribution` |
| 查询直播间 | 需要登录 | `POST /liveRoom/get` | `venue` | `pullBooth` | `POST /mivya/venue/pullBooth` | `stagehouse` | `rvPullBooth` | `POST /roveya/stagehouse/rvPullBooth` |
| 直播间列表 | 需要登录 | `POST /liveRoom/roomList` | `venue` | `scanBooths` | `POST /mivya/venue/scanBooths` | `stagehouse` | `rvScanBooths` | `POST /roveya/stagehouse/rvScanBooths` |
| 批量查询主播状态 | 需要登录 | `POST /liveRoom/batchAnchorStatus` | `venue` | `pullHostStates` | `POST /mivya/venue/pullHostStates` | `stagehouse` | `rvPullHostStates` | `POST /roveya/stagehouse/rvPullHostStates` |
| 1v1房间列表 | 需要登录 | `POST /liveRoom/oneToOneRoomList` | `venue` | `scanDirectBooths` | `POST /mivya/venue/scanDirectBooths` | `stagehouse` | `rvScanDirectBooths` | `POST /roveya/stagehouse/rvScanDirectBooths` |
| 我关注的主播1v1房间列表 | 需要登录 | `POST /liveRoom/followedOneToOneRoomList` | `venue` | `scanFollowedDirectBooths` | `POST /mivya/venue/scanFollowedDirectBooths` | `stagehouse` | `rvScanFollowedDirectBooths` | `POST /roveya/stagehouse/rvScanFollowedDirectBooths` |
| 合并直播间与1v1列表 | 需要登录 | `POST /liveRoom/mergedRoomList` | `venue` | `scanMergedBooths` | `POST /mivya/venue/scanMergedBooths` | `stagehouse` | `rvScanMergedBooths` | `POST /roveya/stagehouse/rvScanMergedBooths` |
| 服务器在线普通用户 | 需要登录 | `POST /liveRoom/serverOnlineNormalUserList` | `venue` | `scanOnlineNormals` | `POST /mivya/venue/scanOnlineNormals` | `stagehouse` | `rvScanOnlineNormals` | `POST /roveya/stagehouse/rvScanOnlineNormals` |
| 相邻直播间 | 需要登录 | `POST /liveRoom/nearbyRoomList` | `venue` | `scanNearbyBooths` | `POST /mivya/venue/scanNearbyBooths` | `stagehouse` | `rvScanNearbyBooths` | `POST /roveya/stagehouse/rvScanNearbyBooths` |
| Hot房间列表 | 需要登录 | `POST /liveRoom/hotRoomList` | `venue` | `scanHotBooths` | `POST /mivya/venue/scanHotBooths` | `stagehouse` | `rvScanHotBooths` | `POST /roveya/stagehouse/rvScanHotBooths` |
| 语聊房列表 | 需要登录 | `POST /liveRoom/voiceChatRoomList` | `venue` | `scanVoiceChatBooths` | `POST /mivya/venue/scanVoiceChatBooths` | `stagehouse` | `rvScanVoiceChatBooths` | `POST /roveya/stagehouse/rvScanVoiceChatBooths` |
| 语聊房麦位状态 | 需要登录 | `POST /liveRoom/voiceChatMicState` | `venue` | `pullVoiceChatMicLayout` | `POST /mivya/venue/pullVoiceChatMicLayout` | `stagehouse` | `rvPullVoiceChatMicLayout` | `POST /roveya/stagehouse/rvPullVoiceChatMicLayout` |
| 申请上麦 | 需要登录 | `POST /liveRoom/applyVoiceChatMic` | `venue` | `askVoiceChatMic` | `POST /mivya/venue/askVoiceChatMic` | `stagehouse` | `rvAskVoiceChatMic` | `POST /roveya/stagehouse/rvAskVoiceChatMic` |
| 取消上麦申请 | 需要登录 | `POST /liveRoom/cancelVoiceChatMicApply` | `venue` | `abortVoiceChatMicRequest` | `POST /mivya/venue/abortVoiceChatMicRequest` | `stagehouse` | `rvAbortVoiceChatMicRequest` | `POST /roveya/stagehouse/rvAbortVoiceChatMicRequest` |
| 上麦申请列表 | 需要登录 | `POST /liveRoom/voiceChatMicApplyList` | `venue` | `scanVoiceChatMicRequests` | `POST /mivya/venue/scanVoiceChatMicRequests` | `stagehouse` | `rvScanVoiceChatMicRequests` | `POST /roveya/stagehouse/rvScanVoiceChatMicRequests` |
| 同意上麦 | 需要登录 | `POST /liveRoom/approveVoiceChatMicApply` | `venue` | `agreeVoiceChatMicRequest` | `POST /mivya/venue/agreeVoiceChatMicRequest` | `stagehouse` | `rvAgreeVoiceChatMicRequest` | `POST /roveya/stagehouse/rvAgreeVoiceChatMicRequest` |
| 拒绝上麦 | 需要登录 | `POST /liveRoom/rejectVoiceChatMicApply` | `venue` | `refuseVoiceChatMicRequest` | `POST /mivya/venue/refuseVoiceChatMicRequest` | `stagehouse` | `rvRefuseVoiceChatMicRequest` | `POST /roveya/stagehouse/rvRefuseVoiceChatMicRequest` |
| 下麦 | 需要登录 | `POST /liveRoom/leaveVoiceChatMic` | `venue` | `freeVoiceChatMic` | `POST /mivya/venue/freeVoiceChatMic` | `stagehouse` | `rvFreeVoiceChatMic` | `POST /roveya/stagehouse/rvFreeVoiceChatMic` |
| 抱下麦 | 需要登录 | `POST /liveRoom/kickVoiceChatMic` | `venue` | `dropVoiceChatMicGuest` | `POST /mivya/venue/dropVoiceChatMicGuest` | `stagehouse` | `rvDropVoiceChatMicGuest` | `POST /roveya/stagehouse/rvDropVoiceChatMicGuest` |
| 锁麦 | 需要登录 | `POST /liveRoom/lockVoiceChatMicSeat` | `venue` | `placeVoiceChatMicSeatLock` | `POST /mivya/venue/placeVoiceChatMicSeatLock` | `stagehouse` | `rvPlaceVoiceChatMicSeatLock` | `POST /roveya/stagehouse/rvPlaceVoiceChatMicSeatLock` |
| 解锁麦位 | 需要登录 | `POST /liveRoom/unlockVoiceChatMicSeat` | `venue` | `freeVoiceChatMicSeatLock` | `POST /mivya/venue/freeVoiceChatMicSeatLock` | `stagehouse` | `rvFreeVoiceChatMicSeatLock` | `POST /roveya/stagehouse/rvFreeVoiceChatMicSeatLock` |
| 麦位禁音 | 需要登录 | `POST /liveRoom/muteVoiceChatMicSeat` | `venue` | `placeVoiceChatMicSeatMute` | `POST /mivya/venue/placeVoiceChatMicSeatMute` | `stagehouse` | `rvPlaceVoiceChatMicSeatMute` | `POST /roveya/stagehouse/rvPlaceVoiceChatMicSeatMute` |
| 解除麦位禁音 | 需要登录 | `POST /liveRoom/unmuteVoiceChatMicSeat` | `venue` | `freeVoiceChatMicSeatMute` | `POST /mivya/venue/freeVoiceChatMicSeatMute` | `stagehouse` | `rvFreeVoiceChatMicSeatMute` | `POST /roveya/stagehouse/rvFreeVoiceChatMicSeatMute` |
| 抱上麦 | 需要登录 | `POST /liveRoom/inviteVoiceChatMic` | `venue` | `placeGuestVoiceChatMicGuest` | `POST /mivya/venue/placeGuestVoiceChatMicGuest` | `stagehouse` | `rvPlaceGuestVoiceChatMicGuest` | `POST /roveya/stagehouse/rvPlaceGuestVoiceChatMicGuest` |
| 换麦 | 需要登录 | `POST /liveRoom/switchVoiceChatMicSeat` | `venue` | `shiftVoiceChatMicSeat` | `POST /mivya/venue/shiftVoiceChatMicSeat` | `stagehouse` | `rvShiftVoiceChatMicSeat` | `POST /roveya/stagehouse/rvShiftVoiceChatMicSeat` |
| 批量锁麦 | 需要登录 | `POST /liveRoom/batchLockVoiceChatMicSeats` | `venue` | `sealVoiceChatMicSeatsBatch` | `POST /mivya/venue/sealVoiceChatMicSeatsBatch` | `stagehouse` | `rvSealVoiceChatMicSeatsBatch` | `POST /roveya/stagehouse/rvSealVoiceChatMicSeatsBatch` |
| 批量解锁麦位 | 需要登录 | `POST /liveRoom/batchUnlockVoiceChatMicSeats` | `venue` | `redeemVoiceChatMicSeatsBatch` | `POST /mivya/venue/redeemVoiceChatMicSeatsBatch` | `stagehouse` | `rvRedeemVoiceChatMicSeatsBatch` | `POST /roveya/stagehouse/rvRedeemVoiceChatMicSeatsBatch` |
| 清空上麦申请 | 需要登录 | `POST /liveRoom/clearVoiceChatMicApplies` | `venue` | `wipeVoiceChatMicRequests` | `POST /mivya/venue/wipeVoiceChatMicRequests` | `stagehouse` | `rvWipeVoiceChatMicRequests` | `POST /roveya/stagehouse/rvWipeVoiceChatMicRequests` |
| 关注的直播间 | 需要登录 | `POST /liveRoom/followedRoomList` | `venue` | `scanFollowedBooths` | `POST /mivya/venue/scanFollowedBooths` | `stagehouse` | `rvScanFollowedBooths` | `POST /roveya/stagehouse/rvScanFollowedBooths` |
| 直播间送礼 | 需要登录 | `POST /liveRoom/sendGift` | `venue` | `deliverPresent` | `POST /mivya/venue/deliverPresent` | `stagehouse` | `rvDeliverPresent` | `POST /roveya/stagehouse/rvDeliverPresent` |
| 给指定主播送礼 | 需要登录 | `POST /liveRoom/sendGiftToAnchor` | `venue` | `deliverPresentToHost` | `POST /mivya/venue/deliverPresentToHost` | `stagehouse` | `rvDeliverPresentToHost` | `POST /roveya/stagehouse/rvDeliverPresentToHost` |
| 直播间文字消息 | 需要登录 | `POST /liveRoom/sendChat` | `venue` | `deliverChat` | `POST /mivya/venue/deliverChat` | `stagehouse` | `rvDeliverChat` | `POST /roveya/stagehouse/rvDeliverChat` |
| 私密房文字消息 | 需要登录 | `POST /liveRoom/sendPrivateRoomChat` | `venue` | `deliverPrivateChat` | `POST /mivya/venue/deliverPrivateChat` | `stagehouse` | `rvDeliverPrivateChat` | `POST /roveya/stagehouse/rvDeliverPrivateChat` |
| 付费弹幕 | 需要登录 | `POST /liveRoom/sendPaidDanmaku` | `venue` | `deliverPaidBullet` | `POST /mivya/venue/deliverPaidBullet` | `stagehouse` | `rvDeliverPaidBullet` | `POST /roveya/stagehouse/rvDeliverPaidBullet` |
| 禁言观众 | 需要登录 | `POST /liveRoom/setAudienceMute` | `venue` | `muteViewer` | `POST /mivya/venue/muteViewer` | `stagehouse` | `rvMuteViewer` | `POST /roveya/stagehouse/rvMuteViewer` |
| 取消禁言 | 需要登录 | `POST /liveRoom/cancelAudienceMute` | `venue` | `unmuteViewer` | `POST /mivya/venue/unmuteViewer` | `stagehouse` | `rvUnmuteViewer` | `POST /roveya/stagehouse/rvUnmuteViewer` |
| 查询观众限制状态 | 需要登录 | `POST /liveRoom/getAudienceRestrictStatus` | `venue` | `pullViewerRestrict` | `POST /mivya/venue/pullViewerRestrict` | `stagehouse` | `rvPullViewerRestrict` | `POST /roveya/stagehouse/rvPullViewerRestrict` |
| 踢出观众 | 需要登录 | `POST /liveRoom/kickAudience` | `venue` | `dropViewer` | `POST /mivya/venue/dropViewer` | `stagehouse` | `rvDropViewer` | `POST /roveya/stagehouse/rvDropViewer` |
| 取消进入限制 | 需要登录 | `POST /liveRoom/cancelKickBan` | `venue` | `wipeViewerBan` | `POST /mivya/venue/wipeViewerBan` | `stagehouse` | `rvWipeViewerBan` | `POST /roveya/stagehouse/rvWipeViewerBan` |
| 上报开播状态 | 需要登录 | `POST /liveRoom/reportLiveStartStatus` | `venue` | `signalBroadcastState` | `POST /mivya/venue/signalBroadcastState` | `stagehouse` | `rvSignalBroadcastState` | `POST /roveya/stagehouse/rvSignalBroadcastState` |
| 推荐游戏列表 | 需要登录 | `POST /liveRoom/gameRecommendList` | `venue` | `scanGamePicks` | `POST /mivya/venue/scanGamePicks` | `stagehouse` | `rvScanGamePicks` | `POST /roveya/stagehouse/rvScanGamePicks` |
| 上报主播码 | 需要登录 | `POST /liveRoom/reportAnchorCode` | `venue` | `fileHostCode` | `POST /mivya/venue/fileHostCode` | `stagehouse` | `rvFileHostCode` | `POST /roveya/stagehouse/rvFileHostCode` |
| 直播间分享文案 | 需要登录 | `POST /liveRoom/getLiveRoomShareText` | `venue` | `pullBoothShareCopy` | `POST /mivya/venue/pullBoothShareCopy` | `stagehouse` | `rvPullBoothShareCopy` | `POST /roveya/stagehouse/rvPullBoothShareCopy` |
| 房间活动配置 | 需要登录 | `POST /activity/getRoomActivity` | `event` | `pullRoomActivity` | `POST /mivya/event/pullRoomActivity` | `promo` | `rvPullRoomActivity` | `POST /roveya/promo/rvPullRoomActivity` |
| 直播间发起通话 | 需要登录 | `POST /call/liveRoomCall` | `ring` | `summonFromHall` | `POST /mivya/ring/summonFromHall` | `callpad` | `rvSummonFromHall` | `POST /roveya/callpad/rvSummonFromHall` |
| 1v1房间发起通话 | 需要登录 | `POST /call/oneToOneRoomCall` | `ring` | `summonDirectVideo` | `POST /mivya/ring/summonDirectVideo` | `callpad` | `rvSummonDirectVideo` | `POST /roveya/callpad/rvSummonDirectVideo` |
| 重推进行中的来电 | 需要登录 | `POST /call/repushIncomingCall` | `ring` | `resendIncomingInvite` | `POST /mivya/ring/resendIncomingInvite` | `callpad` | `rvResendIncomingInvite` | `POST /roveya/callpad/rvResendIncomingInvite` |
| 批量邀请通话 | 需要登录 | `POST /call/batchInviteLiveRoomCall` | `ring` | `summonManyFromHall` | `POST /mivya/ring/summonManyFromHall` | `callpad` | `rvSummonManyFromHall` | `POST /roveya/callpad/rvSummonManyFromHall` |
| 拒接通话 | 需要登录 | `POST /call/anchorRejectCall` | `ring` | `refuseInvite` | `POST /mivya/ring/refuseInvite` | `callpad` | `rvRefuseInvite` | `POST /roveya/callpad/rvRefuseInvite` |
| 接听通话 | 需要登录 | `POST /call/acceptCall` | `ring` | `agreeInvite` | `POST /mivya/ring/agreeInvite` | `callpad` | `rvAgreeInvite` | `POST /roveya/callpad/rvAgreeInvite` |
| 通话应答确认 | 需要登录 | `POST /call/confirmCall` | `ring` | `confirmInvite` | `POST /mivya/ring/confirmInvite` | `callpad` | `rvConfirmInvite` | `POST /roveya/callpad/rvConfirmInvite` |
| 查询应答确认状态 | 需要登录 | `POST /call/getCallConfirmStatus` | `ring` | `pullAckState` | `POST /mivya/ring/pullAckState` | `callpad` | `rvPullAckState` | `POST /roveya/callpad/rvPullAckState` |
| 呼叫超时 | 需要登录 | `POST /call/callTimeout` | `ring` | `ackInviteTimeout` | `POST /mivya/ring/ackInviteTimeout` | `callpad` | `rvAckInviteTimeout` | `POST /roveya/callpad/rvAckInviteTimeout` |
| 通话心跳 | 需要登录 | `POST /call/callHeart` | `ring` | `pulse` | `POST /mivya/ring/pulse` | `callpad` | `rvPulse` | `POST /roveya/callpad/rvPulse` |
| 结束通话 | 需要登录 | `POST /call/endCall` | `ring` | `dropLine` | `POST /mivya/ring/dropLine` | `callpad` | `rvDropLine` | `POST /roveya/callpad/rvDropLine` |
| 存储1v1通话截屏 | 需要登录 | `POST /call/saveCallScreenshot` | `ring` | `storeDirectShot` | `POST /mivya/ring/storeDirectShot` | `callpad` | `rvStoreDirectShot` | `POST /roveya/callpad/rvStoreDirectShot` |
| 查询1v1截屏频率 | 需要登录 | `POST /call/getCallScreenshotInterval` | `ring` | `pullShotPace` | `POST /mivya/ring/pullShotPace` | `callpad` | `rvPullShotPace` | `POST /roveya/callpad/rvPullShotPace` |
| App主播视频通话记录 | 需要登录 | `POST /call/anchorCallRecordList` | `ring` | `scanCallLog` | `POST /mivya/ring/scanCallLog` | `callpad` | `rvScanCallLog` | `POST /roveya/callpad/rvScanCallLog` |
| 发送私信 | 需要登录 | `POST /message/sendPrivateMessage` | `courier` | `deliverDirectNote` | `POST /mivya/courier/deliverDirectNote` | `relay` | `rvDeliverDirectNote` | `POST /roveya/relay/rvDeliverDirectNote` |
| 私信未读列表 | 需要登录 | `POST /message/privateMessageUnreadList` | `courier` | `scanUnreadNotes` | `POST /mivya/courier/scanUnreadNotes` | `relay` | `rvScanUnreadNotes` | `POST /roveya/relay/rvScanUnreadNotes` |
| 按发送者查私信 | 需要登录 | `POST /message/privateMessageBySender` | `courier` | `scanNotesByPeer` | `POST /mivya/courier/scanNotesByPeer` | `relay` | `rvScanNotesByPeer` | `POST /roveya/relay/rvScanNotesByPeer` |
| 清除指定私信未读 | 需要登录 | `POST /message/clearPrivateMessageUnread` | `courier` | `ackPeerNotesRead` | `POST /mivya/courier/ackPeerNotesRead` | `relay` | `rvAckPeerNotesRead` | `POST /roveya/relay/rvAckPeerNotesRead` |
| 清除全部私信未读 | 需要登录 | `POST /message/clearAllPrivateMessageUnread` | `courier` | `ackAllNotesRead` | `POST /mivya/courier/ackAllNotesRead` | `relay` | `rvAckAllNotesRead` | `POST /roveya/relay/rvAckAllNotesRead` |
| 批量删除私信 | 需要登录 | `POST /message/batchDeletePrivateMessage` | `courier` | `dropNotesBatch` | `POST /mivya/courier/dropNotesBatch` | `relay` | `rvDropNotesBatch` | `POST /roveya/relay/rvDropNotesBatch` |
| 个人系统消息 | 需要登录 | `POST /message/personalSystemMessageList` | `courier` | `scanPersonalNotices` | `POST /mivya/courier/scanPersonalNotices` | `relay` | `rvScanPersonalNotices` | `POST /roveya/relay/rvScanPersonalNotices` |
| 活动消息列表 | 需要登录 | `POST /message/activityMessageList` | `courier` | `scanCampaignNotices` | `POST /mivya/courier/scanCampaignNotices` | `relay` | `rvScanCampaignNotices` | `POST /roveya/relay/rvScanCampaignNotices` |
| 系统消息未读 | 需要登录 | `POST /message/systemMessageUnreadList` | `courier` | `scanUnreadNotices` | `POST /mivya/courier/scanUnreadNotices` | `relay` | `rvScanUnreadNotices` | `POST /roveya/relay/rvScanUnreadNotices` |
| 系统消息已读 | 需要登录 | `POST /message/clearSystemMessageUnread` | `courier` | `ackNoticesRead` | `POST /mivya/courier/ackNoticesRead` | `relay` | `rvAckNoticesRead` | `POST /roveya/relay/rvAckNoticesRead` |
| 未读数 | 需要登录 | `POST /message/messageUnreadCount` | `courier` | `tallyUnread` | `POST /mivya/courier/tallyUnread` | `relay` | `rvTallyUnread` | `POST /roveya/relay/rvTallyUnread` |
| 发布短视频 | 需要登录 | `POST /shortVideo/appPublishShortVideo` | `snippet` | `fileMedia` | `POST /mivya/snippet/fileMedia` | `reel` | `rvFileMedia` | `POST /roveya/reel/rvFileMedia` |
| 短视频列表 | 需要登录 | `POST /shortVideo/appShortVideoList` | `snippet` | `scanFeed` | `POST /mivya/snippet/scanFeed` | `reel` | `rvScanFeed` | `POST /roveya/reel/rvScanFeed` |
| 短视频滑动列表 | 需要登录 | `POST /shortVideo/appShortVideoScroll` | `snippet` | `scanFeedScroll` | `POST /mivya/snippet/scanFeedScroll` | `reel` | `rvScanFeedScroll` | `POST /roveya/reel/rvScanFeedScroll` |
| 短视频观看列表 | 需要登录 | `POST /shortVideo/appShortVideoViewList` | `snippet` | `scanViewed` | `POST /mivya/snippet/scanViewed` | `reel` | `rvScanViewed` | `POST /roveya/reel/rvScanViewed` |
| 我发布的短视频 | 需要登录 | `POST /shortVideo/appShortVideoPublishList` | `snippet` | `scanPublished` | `POST /mivya/snippet/scanPublished` | `reel` | `rvScanPublished` | `POST /roveya/reel/rvScanPublished` |
| 点赞短视频 | 需要登录 | `POST /shortVideo/likeShortVideo` | `snippet` | `flipLike` | `POST /mivya/snippet/flipLike` | `reel` | `rvFlipLike` | `POST /roveya/reel/rvFlipLike` |
| 短视频配置 | 需要登录 | `POST /shortVideo/appShortVideoCfg` | `snippet` | `pullSettings` | `POST /mivya/snippet/pullSettings` | `reel` | `rvPullSettings` | `POST /roveya/reel/rvPullSettings` |
| 开始观看 | 需要登录 | `POST /shortVideo/watchShortVideoStart` | `snippet` | `startWatch` | `POST /mivya/snippet/startWatch` | `reel` | `rvStartWatch` | `POST /roveya/reel/rvStartWatch` |
| 结束观看 | 需要登录 | `POST /shortVideo/watchShortVideoEnd` | `snippet` | `completeWatch` | `POST /mivya/snippet/completeWatch` | `reel` | `rvCompleteWatch` | `POST /roveya/reel/rvCompleteWatch` |
| 付费观看 | 需要登录 | `POST /shortVideo/payShortVideo` | `snippet` | `redeemMedia` | `POST /mivya/snippet/redeemMedia` | `reel` | `rvRedeemMedia` | `POST /roveya/reel/rvRedeemMedia` |
| 观看记录 | 需要登录 | `POST /shortVideo/appShortVideoWatchList` | `snippet` | `scanWatchLog` | `POST /mivya/snippet/scanWatchLog` | `reel` | `rvScanWatchLog` | `POST /roveya/reel/rvScanWatchLog` |
| 短视频分类 | 需要登录 | `POST /shortVideo/appShortVideoCategoryList` | `snippet` | `scanCategories` | `POST /mivya/snippet/scanCategories` | `reel` | `rvScanCategories` | `POST /roveya/reel/rvScanCategories` |
| 上传记录 | 需要登录 | `POST /shortVideo/appShortVideoUploadRecordList` | `snippet` | `scanUploads` | `POST /mivya/snippet/scanUploads` | `reel` | `rvScanUploads` | `POST /roveya/reel/rvScanUploads` |
| 待审列表 | 需要登录 | `POST /shortVideo/appShortVideoPendingReviewList` | `snippet` | `scanPendingReview` | `POST /mivya/snippet/scanPendingReview` | `reel` | `rvScanPendingReview` | `POST /roveya/reel/rvScanPendingReview` |
| 删除短视频 | 需要登录 | `POST /shortVideo/appDeleteShortVideo` | `snippet` | `dropMedia` | `POST /mivya/snippet/dropMedia` | `reel` | `rvDropMedia` | `POST /roveya/reel/rvDropMedia` |
| 短视频统计 | 需要登录 | `POST /shortVideo/appShortVideoStatList` | `snippet` | `scanStats` | `POST /mivya/snippet/scanStats` | `reel` | `rvScanStats` | `POST /roveya/reel/rvScanStats` |
| 价格档位 | 需要登录 | `POST /shortVideo/appShortVideoPriceTierList` | `snippet` | `scanPriceTiers` | `POST /mivya/snippet/scanPriceTiers` | `reel` | `rvScanPriceTiers` | `POST /roveya/reel/rvScanPriceTiers` |
| 指定用户短视频 | 需要登录 | `POST /shortVideo/appUserShortVideoList` | `snippet` | `scanUserFeed` | `POST /mivya/snippet/scanUserFeed` | `reel` | `rvScanUserFeed` | `POST /roveya/reel/rvScanUserFeed` |
| 标题列表 | 需要登录 | `POST /game/appGameList` | `titles` | `scanTitles` | `POST /mivya/titles/scanTitles` | `arcade` | `rvScanTitles` | `POST /roveya/arcade/rvScanTitles` |
| 打开标题 | 需要登录 | `POST /game/appGameStart` | `titles` | `launchTitle` | `POST /mivya/titles/launchTitle` | `arcade` | `rvLaunchTitle` | `POST /roveya/arcade/rvLaunchTitle` |
| 下注记录 | 需要登录 | `POST /game/appGameBetList` | `titles` | `scanBets` | `POST /mivya/titles/scanBets` | `arcade` | `rvScanBets` | `POST /roveya/arcade/rvScanBets` |
| 单场游戏消费榜 | 需要登录 | `POST /game/appGameConsumeRank` | `titles` | `scanRoundSpend` | `POST /mivya/titles/scanRoundSpend` | `arcade` | `rvScanRoundSpend` | `POST /roveya/arcade/rvScanRoundSpend` |
| 礼物列表 | 需要登录 | `POST /gift/appGiftList` | `offering` | `scanCatalog` | `POST /mivya/offering/scanCatalog` | `bundle` | `rvScanCatalog` | `POST /roveya/bundle/rvScanCatalog` |
| 主播收到过的礼物ID与数量 | 需要登录 | `POST /gift/receivedGiftIds` | `offering` | `scanReceivedIds` | `POST /mivya/offering/scanReceivedIds` | `bundle` | `rvScanReceivedIds` | `POST /roveya/bundle/rvScanReceivedIds` |
| 主播相册列表 | 需要登录 | `POST /anchorPhoto/list` | `album` | `scanPhotos` | `POST /mivya/album/scanPhotos` | `vault` | `rvScanPhotos` | `POST /roveya/vault/rvScanPhotos` |
| 上传主播相册照片 | 需要登录 | `POST /anchorPhoto/upload` | `album` | `putPhoto` | `POST /mivya/album/putPhoto` | `vault` | `rvPutPhoto` | `POST /roveya/vault/rvPutPhoto` |
| 删除主播相册照片 | 需要登录 | `POST /anchorPhoto/delete` | `album` | `dropPhoto` | `POST /mivya/album/dropPhoto` | `vault` | `rvDropPhoto` | `POST /roveya/vault/rvDropPhoto` |
| 主播视频列表 | 需要登录 | `POST /anchorVideo/list` | `album` | `scanVideos` | `POST /mivya/album/scanVideos` | `vault` | `rvScanVideos` | `POST /roveya/vault/rvScanVideos` |
| 上传主播相册视频 | 需要登录 | `POST /anchorVideo/upload` | `album` | `putVideo` | `POST /mivya/album/putVideo` | `vault` | `rvPutVideo` | `POST /roveya/vault/rvPutVideo` |
| 修改主播相册视频 | 需要登录 | `POST /anchorVideo/update` | `album` | `reviseVideo` | `POST /mivya/album/reviseVideo` | `vault` | `rvReviseVideo` | `POST /roveya/vault/rvReviseVideo` |
| 删除主播相册视频 | 需要登录 | `POST /anchorVideo/delete` | `album` | `dropVideo` | `POST /mivya/album/dropVideo` | `vault` | `rvDropVideo` | `POST /roveya/vault/rvDropVideo` |
| 付费解锁主播相册视频 | 需要登录 | `POST /anchorVideo/unlock` | `album` | `redeemVideo` | `POST /mivya/album/redeemVideo` | `vault` | `rvRedeemVideo` | `POST /roveya/vault/rvRedeemVideo` |
| 主播相册短视频价格挡位 | 需要登录 | `POST /anchorVideo/priceTierList` | `album` | `scanVideoPrices` | `POST /mivya/album/scanVideoPrices` | `vault` | `rvScanVideoPrices` | `POST /roveya/vault/rvScanVideoPrices` |
| 上报充值面板曝光 | 需要登录 | `POST /rechargeOrder/reportChargePanelEnter` | `refill` | `pingChargePanelEnter` | `POST /mivya/refill/pingChargePanelEnter` | `wallet` | `rvPingChargePanelEnter` | `POST /roveya/wallet/rvPingChargePanelEnter` |
| 创建充值订单 | 需要登录 | `POST /rechargeOrder/createRechargeOrder` | `refill` | `launchStoreOrder` | `POST /mivya/refill/launchStoreOrder` | `wallet` | `rvLaunchStoreOrder` | `POST /roveya/wallet/rvLaunchStoreOrder` |
| 渠道充值建单 | 需要登录 | `POST /rechargeOrder/createChannelRechargeOrder` | `refill` | `launchChannelOrder` | `POST /mivya/refill/launchChannelOrder` | `wallet` | `rvLaunchChannelOrder` | `POST /roveya/wallet/rvLaunchChannelOrder` |
| 币商渠道建单 | 需要登录 | `POST /rechargeOrder/createCoinMerchantChannelRechargeOrder` | `refill` | `launchDealerChannelOrder` | `POST /mivya/refill/launchDealerChannelOrder` | `wallet` | `rvLaunchDealerChannelOrder` | `POST /roveya/wallet/rvLaunchDealerChannelOrder` |
| 查询付款人资料 | 需要登录 | `POST /rechargeOrder/getChannelPayUserProfile` | `refill` | `pullPayerProfile` | `POST /mivya/refill/pullPayerProfile` | `wallet` | `rvPullPayerProfile` | `POST /roveya/wallet/rvPullPayerProfile` |
| 保存付款人资料 | 需要登录 | `POST /rechargeOrder/saveChannelPayUserProfile` | `refill` | `storePayerProfile` | `POST /mivya/refill/storePayerProfile` | `wallet` | `rvStorePayerProfile` | `POST /roveya/wallet/rvStorePayerProfile` |
| 我的充值订单 | 需要登录 | `POST /rechargeOrder/myRechargeOrderList` | `refill` | `scanMyOrders` | `POST /mivya/refill/scanMyOrders` | `wallet` | `rvScanMyOrders` | `POST /roveya/wallet/rvScanMyOrders` |
| 查询充值是否成功 | 需要登录 | `POST /rechargeOrder/checkRechargeOrderSuccess` | `refill` | `probeOrderPaid` | `POST /mivya/refill/probeOrderPaid` | `wallet` | `rvProbeOrderPaid` | `POST /roveya/wallet/rvProbeOrderPaid` |
| 充值配置列表 | 需要登录 | `POST /rechargeCfg/rechargeCfgListForApp` | `pricing` | `scanPackages` | `POST /mivya/pricing/scanPackages` | `shelf` | `rvScanPackages` | `POST /roveya/shelf/rvScanPackages` |
| 按用户ID查充值配置 | 免登录 | `POST /rechargeCfg/rechargeCfgListByUserId` | `pricing` | `scanPackagesByUser` | `POST /mivya/pricing/scanPackagesByUser` | `shelf` | `rvScanPackagesByUser` | `POST /roveya/shelf/rvScanPackagesByUser` |
| 门票列表 | 需要登录 | `POST /ticket/appTicketList` | `voucher` | `scanTickets` | `POST /mivya/voucher/scanTickets` | `admit` | `rvScanTickets` | `POST /roveya/admit/rvScanTickets` |
| 1v1计费档位 | 需要登录 | `POST /privateRoomBilling/appBillingList` | `tariff` | `scanMinutePrices` | `POST /mivya/tariff/scanMinutePrices` | `quote` | `rvScanMinutePrices` | `POST /roveya/quote/rvScanMinutePrices` |
| VIP详情 | 需要登录 | `POST /vip/getVipDetail` | `patron` | `pullStatus` | `POST /mivya/patron/pullStatus` | `club` | `rvPullStatus` | `POST /roveya/club/rvPullStatus` |
| 按等级查VIP配置 | 需要登录 | `POST /vipCfg/getVipCfgByLevel` | `patronTier` | `pullTier` | `POST /mivya/patronTier/pullTier` | `clubPlan` | `rvPullTier` | `POST /roveya/clubPlan/rvPullTier` |
| VIP配置列表 | 需要登录 | `POST /vipCfg/vipCfgListForApp` | `patronTier` | `scanTiers` | `POST /mivya/patronTier/scanTiers` | `clubPlan` | `rvScanTiers` | `POST /roveya/clubPlan/rvScanTiers` |
| 首页Banner | 需要登录 | `POST /banner/appBannerList` | `marquee` | `scanHome` | `POST /mivya/marquee/scanHome` | `bannerwall` | `rvScanHome` | `POST /roveya/bannerwall/rvScanHome` |
| 声网房间Token | 需要登录 | `POST /agora/liveRoomToken` | `media` | `mintChannelToken` | `POST /mivya/media/mintChannelToken` | `stream` | `rvMintChannelToken` | `POST /roveya/stream/rvMintChannelToken` |
| 声网AppId | 需要登录 | `POST /agora/appId` | `media` | `pullVendorId` | `POST /mivya/media/pullVendorId` | `stream` | `rvPullVendorId` | `POST /roveya/stream/rvPullVendorId` |
| 直播间标签 | 需要登录 | `POST /liveRoomTag/appLiveRoomTagList` | `sticker` | `scanAll` | `POST /mivya/sticker/scanAll` | `tagset` | `rvScanAll` | `POST /roveya/tagset/rvScanAll` |
| 普通直播间标签 | 需要登录 | `POST /liveRoomTag/appLiveRoomNormalTagList` | `sticker` | `scanNormal` | `POST /mivya/sticker/scanNormal` | `tagset` | `rvScanNormal` | `POST /roveya/tagset/rvScanNormal` |
| 关注主播 | 需要登录 | `POST /liveFollow/follow` | `bond` | `followHost` | `POST /mivya/bond/followHost` | `circle` | `rvFollowHost` | `POST /roveya/circle/rvFollowHost` |
| 取消关注 | 需要登录 | `POST /liveFollow/unfollow` | `bond` | `dropHost` | `POST /mivya/bond/dropHost` | `circle` | `rvDropHost` | `POST /roveya/circle/rvDropHost` |
| 是否已关注 | 需要登录 | `POST /liveFollow/isFollowing` | `bond` | `probeHost` | `POST /mivya/bond/probeHost` | `circle` | `rvProbeHost` | `POST /roveya/circle/rvProbeHost` |
| 关注列表 | 需要登录 | `POST /liveFollow/followingList` | `bond` | `scanHosts` | `POST /mivya/bond/scanHosts` | `circle` | `rvScanHosts` | `POST /roveya/circle/rvScanHosts` |
| 粉丝列表 | 需要登录 | `POST /liveFollow/followerList` | `bond` | `scanFans` | `POST /mivya/bond/scanFans` | `circle` | `rvScanFans` | `POST /roveya/circle/rvScanFans` |
| 拉黑用户 | 需要登录 | `POST /liveFollow/block` | `bond` | `blockUser` | `POST /mivya/bond/blockUser` | `circle` | `rvBlockUser` | `POST /roveya/circle/rvBlockUser` |
| 取消拉黑 | 需要登录 | `POST /liveFollow/unblock` | `bond` | `liftUser` | `POST /mivya/bond/liftUser` | `circle` | `rvLiftUser` | `POST /roveya/circle/rvLiftUser` |
| 拉黑列表 | 需要登录 | `POST /liveFollow/blockList` | `bond` | `scanBanned` | `POST /mivya/bond/scanBanned` | `circle` | `rvScanBanned` | `POST /roveya/circle/rvScanBanned` |
| 主播直播记录 | 需要登录 | `POST /liveRecord/appLiveRecordList` | `archive` | `scanBroadcasts` | `POST /mivya/archive/scanBroadcasts` | `timeline` | `rvScanBroadcasts` | `POST /roveya/timeline/rvScanBroadcasts` |
| App主播每日流水 | 需要登录 | `POST /liveRecord/appAnchorDailyEffectiveLiveList` | `archive` | `scanDailyRevenue` | `POST /mivya/archive/scanDailyRevenue` | `timeline` | `rvScanDailyRevenue` | `POST /roveya/timeline/rvScanDailyRevenue` |
| 富豪榜 | 需要登录 | `POST /richRank/appRichRankList` | `tycoon` | `scanBoard` | `POST /mivya/tycoon/scanBoard` | `rankrich` | `rvScanBoard` | `POST /roveya/rankrich/rvScanBoard` |
| 主播红人榜 | 需要登录 | `POST /anchorRank/appAnchorRankList` | `fame` | `scanBoard` | `POST /mivya/fame/scanBoard` | `rankstar` | `rvScanBoardRankstar` | `POST /roveya/rankstar/rvScanBoardRankstar` |
| 游戏消费榜 | 需要登录 | `POST /gameConsumeRank/appGameConsumeRankList` | `outlay` | `scanBoard` | `POST /mivya/outlay/scanBoard` | `rankspend` | `rvScanBoardRankspend` | `POST /roveya/rankspend/rvScanBoardRankspend` |
| 金币兑换钻石 | 需要登录 | `POST /gold/exchangeGoldToDiamond` | `purse` | `convertToGem` | `POST /mivya/purse/convertToGem` | `chips` | `rvConvertToGem` | `POST /roveya/chips/rvConvertToGem` |
| 转赠金币 | 需要登录 | `POST /gold/transferGold` | `purse` | `transferToUser` | `POST /mivya/purse/transferToUser` | `chips` | `rvTransferToUser` | `POST /roveya/chips/rvTransferToUser` |
| 币商转账记录 | 需要登录 | `POST /gold/getCoinMerchantTransferRecordList` | `purse` | `scanDealerTransfers` | `POST /mivya/purse/scanDealerTransfers` | `chips` | `rvScanDealerTransfers` | `POST /roveya/chips/rvScanDealerTransfers` |
| 用户提现配置 | 需要登录 | `POST /userWithdraw/getWithdrawCfg` | `cashout` | `pullWithdrawPolicy` | `POST /mivya/cashout/pullWithdrawPolicy` | `remit` | `rvPullWithdrawPolicy` | `POST /roveya/remit/rvPullWithdrawPolicy` |
| 支持的提现币种 | 需要登录 | `POST /userWithdraw/listWithdrawCurrencies` | `cashout` | `scanWithdrawCurrencies` | `POST /mivya/cashout/scanWithdrawCurrencies` | `remit` | `rvScanWithdrawCurrencies` | `POST /roveya/remit/rvScanWithdrawCurrencies` |
| 用户收款信息 | 需要登录 | `POST /userWithdraw/getPayoutInfo` | `cashout` | `pullPayeeProfile` | `POST /mivya/cashout/pullPayeeProfile` | `remit` | `rvPullPayeeProfile` | `POST /roveya/remit/rvPullPayeeProfile` |
| 保存用户收款信息 | 需要登录 | `POST /userWithdraw/savePayoutInfo` | `cashout` | `storePayeeProfile` | `POST /mivya/cashout/storePayeeProfile` | `remit` | `rvStorePayeeProfile` | `POST /roveya/remit/rvStorePayeeProfile` |
| 申请提现 | 需要登录 | `POST /userWithdraw/applyWithdraw` | `cashout` | `askCashOut` | `POST /mivya/cashout/askCashOut` | `remit` | `rvAskCashOut` | `POST /roveya/remit/rvAskCashOut` |
| 用户提现记录 | 需要登录 | `POST /userWithdraw/listWithdrawLogs` | `cashout` | `scanCashOutLogs` | `POST /mivya/cashout/scanCashOutLogs` | `remit` | `rvScanCashOutLogs` | `POST /roveya/remit/rvScanCashOutLogs` |
| 用户提现档位 | 需要登录 | `POST /userWithdraw/listWithdrawTiers` | `cashout` | `scanCashOutTiers` | `POST /mivya/cashout/scanCashOutTiers` | `remit` | `rvScanCashOutTiers` | `POST /roveya/remit/rvScanCashOutTiers` |
| 首充活动配置 | 需要登录 | `POST /firstRechargeActivity/firstRechargeActivityCfgForApp` | `starter` | `pullFirstPay` | `POST /mivya/starter/pullFirstPay` | `perk` | `rvPullFirstPay` | `POST /roveya/perk/rvPullFirstPay` |
| App版本查询 | 免登录 | `POST /appVersion/appVersionQuery` | `edition` | `resolveBuild` | `POST /mivya/edition/resolveBuild` | `build` | `rvResolveBuild` | `POST /roveya/build/rvResolveBuild` |
| 查询APK下载链接 | 免登录 | `POST /shareAppDownload/getApkDownloadUrl` | `edition` | `resolveApkDownload` | `POST /mivya/edition/resolveApkDownload` | `build` | `rvResolveApkDownload` | `POST /roveya/build/rvResolveApkDownload` |
| 客服配置 | 免登录 | `POST /customerService/cfg` | `support` | `pullContact` | `POST /mivya/support/pullContact` | `desk` | `rvPullContact` | `POST /roveya/desk/rvPullContact` |
| App功能开关 | 需要登录 | `POST /appSwitch/getAppSwitches` | `toggles` | `pullAppGates` | `POST /mivya/toggles/pullAppGates` | `switchboard` | `rvPullAppGates` | `POST /roveya/switchboard/rvPullAppGates` |
| 法币列表 | 免登录 | `POST /fiatCurrency/fiatCurrencyListForApp` | `currency` | `scanFiats` | `POST /mivya/currency/scanFiats` | `fiat` | `rvScanFiats` | `POST /roveya/fiat/rvScanFiats` |
| Firebase客户端配置 | 免登录 | `POST /firebase/getClientCfgForApp` | `firebaseClient` | `pullClientCfg` | `POST /mivya/firebaseClient/pullClientCfg` | `oauth` | `rvPullClientCfg` | `POST /roveya/oauth/rvPullClientCfg` |
| AppsFlyer配置 | 免登录 | `POST /appsFlyer/getCfgForApp` | `tracker` | `pullAppsFlyerCfg` | `POST /mivya/tracker/pullAppsFlyerCfg` | `trace` | `rvPullAppsFlyerCfg` | `POST /roveya/trace/rvPullAppsFlyerCfg` |
| 币商充值档位 | 需要登录 | `POST /coinMerchantRechargeCfg/coinMerchantRechargeCfgListForApp` | `reseller` | `scanPackages` | `POST /mivya/reseller/scanPackages` | `vendor` | `rvScanPackagesVendor` | `POST /roveya/vendor/rvScanPackagesVendor` |
| 币商支付区域 | 需要登录 | `POST /coinMerchantRechargeCfg/paymentRegionList` | `reseller` | `scanPayRegions` | `POST /mivya/reseller/scanPayRegions` | `vendor` | `rvScanPayRegions` | `POST /roveya/vendor/rvScanPayRegions` |
| 系统配置 | 免登录 | `GET /sysInfo/cfg` | `system` | `readConfig` | `POST /mivya/system/readConfig` | `kernel` | `rvReadConfig` | `POST /roveya/kernel/rvReadConfig` |
| AppsFlyer 购买阶段 | 需要登录 | （无旧路径） | `tracker` | `signalAppsFlyerPurchaseStage` | `POST /mivya/tracker/signalAppsFlyerPurchaseStage` | `trace` | `rvSignalAppsFlyerPurchaseStage` | `POST /roveya/trace/rvSignalAppsFlyerPurchaseStage` |

## 模块名对照（Sofie → Mivya / Roveya）

| Sofie | Mivya | Roveya |
| --- | --- | --- |
| `access` | `door` | `gate` |
| `attribution` | `tracker` | `trace` |
| `bonus` | `starter` | `perk` |
| `boot` | `system` | `kernel` |
| `campaign` | `event` | `promo` |
| `catalog` | `pricing` | `shelf` |
| `clip` | `snippet` | `reel` |
| `coin` | `purse` | `chips` |
| `dealer` | `reseller` | `vendor` |
| `gallery` | `album` | `vault` |
| `gates` | `toggles` | `switchboard` |
| `googleAuth` | `firebaseClient` | `oauth` |
| `help` | `support` | `desk` |
| `history` | `archive` | `timeline` |
| `inbox` | `courier` | `relay` |
| `label` | `sticker` | `tagset` |
| `member` | `patron` | `club` |
| `memberPlan` | `patronTier` | `clubPlan` |
| `money` | `currency` | `fiat` |
| `pass` | `voucher` | `admit` |
| `payout` | `cashout` | `remit` |
| `play` | `titles` | `arcade` |
| `poster` | `marquee` | `bannerwall` |
| `present` | `offering` | `bundle` |
| `profile` | `identity` | `avatar` |
| `rate` | `tariff` | `quote` |
| `release` | `edition` | `build` |
| `rtc` | `media` | `stream` |
| `session` | `ring` | `callpad` |
| `social` | `bond` | `circle` |
| `spend` | `outlay` | `rankspend` |
| `star` | `fame` | `rankstar` |
| `studio` | `venue` | `stagehouse` |
| `topup` | `refill` | `wallet` |
| `wealth` | `tycoon` | `rankrich` |

## 文档与 OpenAPI

- 各自完整说明：`go-src/api/mivya/README.md`、`go-src/api/roveya/README.md`
- 本地 Apifox： `config/local` 中 `mivyaOpenapiPath` / `roveyaOpenapiPath`（测试/正式勿配置）
- 标题/游戏：`browseTitles` / `openTitle` 等在 OpenAPI 中将 `gameCode` 展示为 `titleCode`
- 主播相册视频：上传/列表/解锁见上述 README 文末补充说明
