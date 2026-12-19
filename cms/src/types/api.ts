// 通用响应类型
export interface ApiResponse<T = any> {
    code: number
    data: T
    message?: string
}

// 通用响应类型（包含null情况）
export interface ApiResponseWithNull<T = any> {
    message: string
    data: T
    code: number
}

// 登录响应类型
export interface LoginResponse {
    authId: string
    token: string
}

// 分页查询响应类型
export interface PageQuery {
    pageIndex: number
    pageSize: number
}

// 分页响应类型
export interface PageResponse<T = any> {
    total: number
    data: T[]
}

export interface SysStat {
    totalGold: number
    totalDiamond: number
    totalGoldConsume: number
    totalDiamondConsume: number
    totalRecharge: number
    totalNormalUserRecharge: number
    totalCoinMerchantRecharge: number
    totalAnchorPayout: number
    weeklyAnchorPayout: number
    totalVirtualRecharge?: number
    totalWithdraw: number
    totalRegisterUser: string | number
    todayRecharge: number
    todayGoldConsume: number
    todayDiamondConsume: number
    todayRegisterUser: string | number
    onlineCount: string | number
    gameOnlineCount?: string | number
    gameBetUserCount?: string | number
    audienceOnlineCount?: string | number
    liveAnchorCount?: string | number
}

export interface UserStatTrendPoint {
    time: string
    activeUserCount: number
    registerUserCount: number
    /** App 用户充值(USD;注册 X-Platform=android/ios) */
    appDeviceRechargeAmount?: number
    /** H5 用户充值(USD;注册 X-Platform=web) */
    h5DeviceRechargeAmount?: number
    /** Google Play 充值入账(USD) */
    googleRechargeAmount?: number
    /** HaiPay 渠道代收充值入账(USD) */
    haiPayRechargeAmount?: number
    /** App 用户登录人数(去重;注册 X-Platform=android/ios) */
    appDeviceLoginCount?: number
    /** H5 用户登录人数(去重;注册 X-Platform=web) */
    h5DeviceLoginCount?: number
    /** 柱形图指标, key 见 user-stat-bar-series.ts */
    barMetrics?: Record<string, number>
}

export interface UserStatTrendQuery {
    granularity?: 'daily' | 'weekly' | 'monthly'
    startDate?: string
    endDate?: string
    bypassDashboardCache?: boolean
}

export interface UserStatTrend {
    daily: UserStatTrendPoint[]
    weekly: UserStatTrendPoint[]
    monthly: UserStatTrendPoint[]
    rangeTruncated?: boolean
    trendMaxPoints?: number
}

export interface TrackingEventTrendPoint {
    time: string
    count: number
}

export interface HotLiveRoomJoinTrendRes {
    todayCount: number
    weekCount: number
    monthCount: number
    daily: TrackingEventTrendPoint[]
    weekly: TrackingEventTrendPoint[]
    monthly: TrackingEventTrendPoint[]
}

export interface EmailAccountTrendRes {
    todayVal: number
    daily: TrackingEventTrendPoint[]
}

export interface GoogleRechargeDailyTrendRes {
    todayCount: number
    daily: TrackingEventTrendPoint[]
}

export interface MinuteLiveActivityTrendQuery {
    startTime?: number
    endTime?: number
    limit?: number
    /** 空=全部；android / ios / web */
    platform?: string
    bypassDashboardCache?: boolean
}

export interface MinuteLiveActivityTrendPoint {
    time: string
    joinCount: number
    leaveCount: number
    giftCount: number
    chatCount: number
    betCount: number
    call1v1Count: number
    call1v1ConnectSuccessCount: number
    call1v1ConsumeCount: number
    rechargeOrderCount: number
}

export interface MinuteLiveActivityTrendRes {
    points: MinuteLiveActivityTrendPoint[]
    rangeTruncated?: boolean
    trendMaxPoints?: number
}

export interface GameBetUserTrendPoint {
    time: string
    count: number
    onlineCount?: number
}

export interface GameBetUserTrendQuery {
    granularity?: 'daily' | 'weekly' | 'monthly'
    startDate?: string
    endDate?: string
}

/** 游戏统计按日折线（与在线趋势同采样/同 limit） */
export interface GameStatTrend {
    points: GameBetUserTrendPoint[]
    rangeTruncated?: boolean
    trendMaxPoints?: number
}

/** 游戏统计：下注人数 + 在线峰值 */
export interface GameBetUserTrendRes {
    todayCount: number
    weekCount: number
    monthCount: number
    currentOnlineCount: number
    todayOnlinePeak: number
    weekOnlinePeak: number
    monthOnlinePeak: number
    daily: GameBetUserTrendPoint[]
    weekly: GameBetUserTrendPoint[]
    monthly: GameBetUserTrendPoint[]
    lastHour?: GameBetUserTrendPoint[]
    rangeTruncated?: boolean
    trendMaxPoints?: number
}

export interface ResourceMetricPoint {
    time: string
    procMemMb: number
    procHeapAllocMb: number
    procHeapInuseMb: number
    procHeapSysMb: number
    procHeapUsedPercent: number
    procHeapIdlePercent: number
    procCpuPercent: number
    sysMemUsedMb: number
    sysMemTotalMb: number
    sysMemUsedPercent: number
    sysCpuPercent: number
    onlineCount: number | string
    liveAnchorCount?: number | string
    audienceCount?: number | string
}

export interface ResourceMetricTrend {
    points: ResourceMetricPoint[]
    rangeTruncated?: boolean
    trendMaxPoints?: number
}

export interface ResourceMetricTrendQuery {
    startTime?: string
    endTime?: string
    limit?: number
    bypassDashboardCache?: boolean
}

// 登录请求类型
export interface LoginReq {
    userName: string
    pwd: string
}

// 登录响应数据类型
export interface LoginRes {
    authId: number
    token: string
    admin: boolean
    modules: Permission[]
}

// 账号相关类型
export interface BanReq {
    accountId: string
    openId: string
    channel: number
    banApplyTime?: string
}

export interface BanAnchorReq {
    accountId: string
    openId?: string
    channel?: number
    banApplyTime: string
    banReason: string
}

export interface UnBanAnchorReq {
    accountId: string
    openId?: string
    channel?: number
}

export interface UnBanReq {
    accountId: string
    openId: string
    channel: number
}

export interface CancelReq {
    accountId: string
    openId: string
    channel: number
}

export interface UnCancelReq {
    accountId: string
    openId: string
    channel: number
}

export interface QueryUserInfoReq extends PageQuery {
    key?: string
    startTime?: string
    endTime?: string
    rechargeWhitelist?: number
    isAnchor?: number
}

export interface UserInfo {
    id: string
    createdAt?: string | null
    openId: string
    ip: string
    registerIp?: string
    registerCountry?: string
    loginCountry?: string
    channel: number
    ban: boolean
    banTime?: string | null
    banApplyTime?: string | null
    cancel: boolean
    phoneAreaCode?: string
    // 来自 user_infos 表(LEFT JOIN，可能为空)
    nickname?: string
    phone?: string
    avatar?: string
    remark?: string
    gold?: number
    diamond?: number
    shareCode?: string
    inviterId?: string
    guildId?: string | number
    userType?: number
    isAnchor?: boolean
    vipLevel?: number
    lastLoginTime?: string | null
    deviceType?: string
    packageName?: string
    appVersion?: string
    canRank?: boolean
    rechargeWhitelist?: boolean
    appWhitelist?: boolean
}

export interface SetAnchorReq {
    accountId: string
}

export interface SetSeniorAnchorReq {
    accountId: string
}

export interface BatchSetAnchorReq {
    ids: string[]
}

export interface BatchSetSeniorAnchorReq {
    ids: string[]
}

export interface BatchSetAnchorRes {
    successCount: number
    failCount: number
    failIds?: string[]
}

export interface ExitGuildReq {
    anchorId: string
}

export interface ExitGuildRes {
    success: boolean
}

export interface SetLiveRoomStatusReq {
    anchorId: string
    /** 0=下架, 1=上架 */
    status: number
}

export interface SetLiveRoomStatusRes {
    success: boolean
    status: number
}

export interface OffShelfLiveRoomWithAutoOnShelfReq {
    anchorId: string
    /** 1–43200 分钟后自动上架 */
    autoOnShelfMinutes: number
}

export interface OffShelfLiveRoomWithAutoOnShelfRes {
    success: boolean
    taskId: string
    status: number
    restoreAt: string
    restoreAtUnix: number
}

export interface BatchOffShelfShowcaseLiveRoomsRes {
    successCount: number
    failCount: number
    failIds?: string[]
    totalMatched: number
}

export interface BatchOnShelfShowcaseLiveRoomsRes {
    successCount: number
    failCount: number
    failIds?: string[]
    totalMatched: number
}

export interface SetUserTypeReq {
    accountId: string
    userType: number
}

export interface SetUserAvatarReq {
    accountId: string
    avatar: string
}

export interface SetUserAvatarRes {
    success: boolean
    avatar?: string
}

export interface SetLiveRoomCoverReq {
    anchorId: string
    cover: string
}

export interface SetLiveRoomCoverRes {
    success: boolean
    cover?: string
}

export interface SetCanRankReq {
    accountId: string
    canRank: boolean
}

export interface SetRechargeWhitelistReq {
    accountId: string
    rechargeWhitelist: boolean
}

export interface SetAppWhitelistReq {
    accountId: string
}

export interface QueryAnchorListReq extends PageQuery {
    key?: string
    guildId?: string | number
    platformOnly?: boolean
    guildOnly?: boolean
    /** 工会可见性 + 平台主播可见性（非管理员） */
    visibilityScoped?: boolean
    liveStatus?: number
}

export interface QueryOffShelfLiveRoomListReq extends PageQuery {
    key?: string
}

export interface OffShelfLiveRoomItem {
    id: string
    nickname?: string
    phone?: string
    avatar?: string
    userType?: number
    guildId?: string | number
    roomTitle?: string
    roomId?: string
    category?: number
    ban?: boolean
    banApplyTime?: string | null
    banReason?: string
    status?: number
    updatedAt?: string | null
    createdAt?: string | null
}

export interface OneToOneRoomItem {
    userId: string
    nickname?: string
    avatar?: string
    phone?: string
    guildId?: string
    title?: string
    cover?: string
    tagId?: string
    liveRoomStatus?: number
    status?: number
    billing?: number
    callCount?: number
    updatedAt?: string | null
}

export interface BatchImmediateSettlePlatformAnchorsReq {
    anchorIds: Array<string | number>
}

export interface BatchImmediateSettlePlatformAnchorsRes {
    settledCount: number
    noDataCount: number
    failCount: number
    failAnchorIds: string[]
}

export interface BatchResetPlatformAnchorUnsettledIncomeReq {
    anchorIds: Array<string | number>
}

export interface BatchResetPlatformAnchorUnsettledIncomeRes {
    resetCount: number
    noDataCount: number
    failCount: number
    failAnchorIds: string[]
}

export interface AnchorListItem {
    id: string
    nickname?: string
    phone?: string
    avatar?: string
    /** 1=普通主播, 7=高级主播 */
    userType?: number
    guildId?: string | number
    guildName?: string
    ip?: string
    roomTitle?: string
    roomCover?: string
    roomId?: string
    category?: number
    privateInviteType?: number
    billing?: number
    liveStatus?: number
    /** 本场开播实时总收益(未开播为0) */
    liveSessionTotalIncome?: number
    totalIncome?: number
    totalSocialIncome?: number
    totalGameIncome?: number
    totalGiftIncome?: number
    totalPaidDanmakuIncome?: number
    totalVideoCallIncome?: number
    totalVideoCallBillingIncome?: number
    ban?: boolean
    banApplyTime?: string | null
    banReason?: string
    /** 0=下架, 1=上架 */
    status?: number
    hasSalary?: boolean
    salaryEffective?: boolean
    salaryEffectiveStartTime?: string | null
    salaryEffectiveEndTime?: string | null
    createdAt?: string | null
    registeredAt?: string | null
}

export interface PlatformAnchorVisibilityItem {
    id: string
    anchorId: string
    anchorName?: string
    anchorAvatar?: string
    cmsUserId: string
    cmsUserName?: string
    createdAt: string
}

export interface LiveRoomIncomeAmounts {
    totalIncome?: number
    totalSocialIncome?: number
    totalGiftIncome?: number
    totalPaidDanmakuIncome?: number
    totalVideoCallIncome?: number
    totalVideoCallBillingIncome?: number
    totalShortVideoIncome?: number
    totalAnchorVideoIncome?: number
    totalGameIncome?: number
    totalLiveDuration?: number
}

export interface AnchorLiveRoomDetail {
    id: string
    guildId?: string
    title?: string
    cover?: string
    notice?: string
    liveRecordId?: string
    heartTime?: string | null
    ban?: boolean
    banApplyTime?: string | null
    banReason?: string
    status?: number
    liveStatus?: number
    category?: number
    privateInviteType?: number
    billing?: number
    hasSalary?: boolean
    salaryEffective?: boolean
    salaryEffectiveStartTime?: string | null
    salaryEffectiveEndTime?: string | null
    createdAt?: string | null
    updatedAt?: string | null
}

export interface LiveRoomIncomeUnsettledDetail extends LiveRoomIncomeAmounts {
    effectiveLiveDays?: number
    updatedAt?: string | null
}

export interface LiveRoomIncomeSettledDetail extends LiveRoomIncomeAmounts {
    settlementSalary?: number
    settlementShareAmount?: number
    settlementShareAmountUsd?: number
    settlementReceivableUsd?: number
    settlementGuildReceivableUsd?: number
    settlementAnchorReceivableUsd?: number
    updatedAt?: string | null
}

export interface LiveRoomIncomeTotalDetail extends LiveRoomIncomeAmounts {
    settlementSalary?: number
    settlementShareAmount?: number
    settlementShareAmountUsd?: number
    settlementReceivableUsd?: number
    settlementGuildReceivableUsd?: number
    settlementAnchorReceivableUsd?: number
    updatedAt?: string | null
}

export interface LiveRoomIncomeArchiveItem extends LiveRoomIncomeAmounts {
    id: string
    roomId?: string
    guildId?: string
    settlementSalary?: number
    createdAt?: string | null
}

export interface AnchorDetail {
    anchor?: AnchorListItem
    liveRoom?: AnchorLiveRoomDetail
    oneToOneRoom?: OneToOneRoomItem | null
    incomeUnsettled?: LiveRoomIncomeUnsettledDetail | null
    incomeSettled?: LiveRoomIncomeSettledDetail | null
    incomeTotal?: LiveRoomIncomeTotalDetail | null
    incomeArchives?: LiveRoomIncomeArchiveItem[]
}

export interface GuildIncomeArchiveItem extends LiveRoomIncomeAmounts {
    id: string
    guildId?: string
    createdAt?: string | null
}

export interface GuildDetailIncome {
    incomeUnsettled?: LiveRoomIncomeUnsettledDetail | null
    incomeSettled?: LiveRoomIncomeSettledDetail | null
    incomeTotal?: LiveRoomIncomeTotalDetail | null
}

export interface GuildIncomeArchivesRes {
    list: GuildIncomeArchiveItem[]
}

export interface AnchorDailyEffectiveLiveQuery extends PageQuery {
    anchorId: string | number
    liveDateStart?: string
    liveDateEnd?: string
    settled?: number
}

export interface AnchorDailyEffectiveLiveItem extends LiveRoomIncomeAmounts {
    id: string
    roomId?: string
    liveDate?: string
    liveDuration?: number
    settled?: boolean
    createdAt?: string | null
    updatedAt?: string | null
}

export interface GuildDailyEffectiveLiveQuery extends PageQuery {
    guildId: string | number
    liveDateStart?: string
    liveDateEnd?: string
    settled?: number
}

export interface GuildDailyEffectiveLiveItem extends LiveRoomIncomeAmounts {
    id: string
    guildId?: string
    liveDate?: string
    liveDuration?: number
    settled?: boolean
    createdAt?: string | null
    updatedAt?: string | null
}

export interface GuildAnchorDailyEffectiveLiveQuery extends PageQuery {
    guildId: string | number
    roomId?: string
    liveDateStart?: string
    liveDateEnd?: string
    settled?: number
}

export interface GuildAnchorDailyEffectiveLiveItem extends LiveRoomIncomeAmounts {
    id: string
    roomId?: string
    roomNickname?: string
    roomAvatar?: string
    unsettledTotalIncome?: number
    liveDate?: string
    liveDuration?: number
    totalVideoCallConnectCount?: number
    totalWsOnlineDuration?: number
    settled?: boolean
    createdAt?: string | null
    updatedAt?: string | null
}

export interface UserAccountDetailItem {
    id: string
    openId?: string
    ip?: string
    registerIp?: string
    registerCountry?: string
    loginCountry?: string
    channel?: number
    phoneAreaCode?: string
    ban?: boolean
    banTime?: string | null
    banApplyTime?: string | null
    cancel?: boolean
    createdAt?: string | null
}

export interface UserProfileDetailItem {
    nickname?: string
    phone?: string
    avatar?: string
    remark?: string
    shareCode?: string
    userType?: number
    isAnchor?: boolean
    inviterId?: string
    vipLevel?: number
    lastLoginTime?: string | null
    liveRoomId?: string
    liveRoomVer?: string
    gender?: number
    birthday?: string | null
    botAnchorStatus?: number
    guildId?: string
    guildName?: string
    updatedAt?: string | null
}

export interface UserWalletDetailItem {
    gold?: number
    diamond?: number
}

export interface UserPromotionAttributionDetailItem {
    promotionChannelCode?: number
    promotionUrlChannelName?: string
    h5AppChannelCode?: string
    promotionLandingUrl?: string
    promotionUrlApkDownloadUrl?: string
    apkChannelCode?: string
    apkChannelName?: string
    apkChannelApkDownloadUrl?: string
}

export interface UserRegisterUrlAttrDetailItem {
    type?: string
    ch?: string
    tjuserid?: string
    acceptLanguage?: string
    acceptReported?: boolean
    clientIpv4?: string
    clientIpv6?: string
    clientIpsReported?: boolean
    adInfo?: string
    createdAt?: string | null
    updatedAt?: string | null
}

export interface UserExtDetailItem {
    canRank?: boolean
    prettyId?: string
    packageName?: string
    appVersion?: string
    followCount?: number
    followerCount?: number
    cancelCode?: string
    cancelCodeExpireAt?: string | null
    rechargeWhitelist?: boolean
    appWhitelist?: boolean
    shortVideoUnsettledIncome?: number
    email?: string
    apkPromotionChannel?: string
    apkPromotionChannelName?: string
    promotionChannelCode?: number
    registerPromotionPlatform?: string
    registerClientPlatform?: string
    updatedAt?: string | null
}

export interface UserCumulativeStatDetailItem {
    totalRecharge?: number
    totalWithdraw?: number
    totalPayCount?: number
    totalDiamondConsume?: number
    totalGoldConsume?: number
    updatedAt?: string | null
}

export interface UserLoginDeviceDetailItem {
    deviceType?: string
    deviceModel?: string
    cpuModel?: string
    osVersion?: string
    appVersion?: string
    deviceId?: string
    updatedAt?: string | null
}

export interface UserChannelPayProfileDetailItem {
    name?: string
    email?: string
}

export interface UserWithdrawPayoutDetailItem {
    countryCode?: string
    currency?: string
    accountType?: string
    payeeName?: string
    phone?: string
    email?: string
    bankName?: string
    accountNo?: string
    bankCode?: string
    identifyType?: string
    address1?: string
    address2?: string
    address3?: string
    postalCode?: string
    remark?: string
    updatedAt?: string
}

export interface CMSInviteeListQuery extends PageQuery {
    inviterId: string
    startTime?: number
    endTime?: number
}

export interface CMSInviteeItem {
    userId: string
    nickname?: string
    avatar?: string
    createdAt?: string | null
}

export interface CMSInviteLogListQuery extends PageQuery {
    keyword?: string
    startTime?: number
    endTime?: number
}

export interface CMSInviteLogItem {
    userId: string
    nickname?: string
    avatar?: string
    inviterId: string
    inviterNickname?: string
    inviterAvatar?: string
    inviterRewardGold?: number
    createdAt?: string | null
}

export interface UserAppsFlyerAttributionReportItem {
    id: string
    packageName?: string
    attributionEnabled?: boolean
    appsFlyerDevKey?: string
    source?: string
    mediaSource?: string
    campaign?: string
    creativeId?: string
    webViewUserAgent?: string
    advertisingId?: string
    createdAt?: string | null
}

export interface UserDetail {
    account?: UserAccountDetailItem | null
    profile?: UserProfileDetailItem | null
    wallet?: UserWalletDetailItem | null
    userExt?: UserExtDetailItem | null
    cumulativeStat?: UserCumulativeStatDetailItem | null
    loginDevice?: UserLoginDeviceDetailItem | null
    channelPayProfile?: UserChannelPayProfileDetailItem | null
    withdrawPayout?: UserWithdrawPayoutDetailItem | null
    promotionAttribution?: UserPromotionAttributionDetailItem | null
    registerUrlAttr?: UserRegisterUrlAttrDetailItem | null
    appsFlyerAttributionReports?: UserAppsFlyerAttributionReportItem[] | null
}

export interface QueryBotAnchorListReq extends PageQuery {
    key?: string
}

export interface BotAnchorListItem {
    id: string
    nickname?: string
    avatar?: string
    guildId?: string | number
    roomId?: string
    roomTitle?: string
    category?: number
    tagId?: string | number
    tagName?: string
    cloudPlayerVideo?: string
    cloudPlayerVideoFile?: string
    pushStream?: boolean
    isTest?: boolean
    botAnchorStatus?: number
    liveStatus?: number
    createdAt?: string | null
    updatedAt?: string | null
}

export interface CreateBotAnchorReq {
    nickname: string
    avatar?: string
    guildId?: string | number
    roomTitle?: string
    category: number
    tagId?: string | number
    cloudPlayerVideo?: string
    pushStream?: boolean
    isTest?: boolean
}

export interface UpdateBotAnchorReq {
    id: string
    nickname: string
    avatar?: string
    roomTitle?: string
    category: number
    tagId?: string | number
    cloudPlayerVideo?: string
    pushStream?: boolean
    isTest?: boolean
}

export interface SetBotAnchorStatusReq {
    id: string
    status: number
}

export interface StartBotAnchorLiveReq {
    id: string
}

export interface StopBotAnchorLiveReq {
    id: string
}

export interface BatchStartBotAnchorLiveReq {
    ids: string[]
}

export interface BatchStopBotAnchorLiveReq {
    ids: string[]
}

export interface BatchDisableBotAnchorReq {
    ids: string[]
}

export interface BatchBotAnchorLiveRes {
    successCount: number
    failCount: number
    failIds?: string[]
}

export interface CurrencyLogQuery extends PageQuery {
    userId?: string
    currencyType: number
    startTime?: number
    endTime?: number
}

export interface CurrencyLogItem {
    id: string
    userId: string
    nickname?: string
    avatar?: string
    currencyType: number
    action: number
    amount: number
    before: number
    after: number
    reason: number
    reasonText?: string
    createdAt?: string | null
}

export interface CoinMerchantTransferLogQuery extends PageQuery {
    coinMerchantUserId?: string
    startTime?: number
    endTime?: number
}

export interface CoinMerchantTransferLogItem {
    id: string
    coinMerchantUserId: string
    coinMerchantNickname?: string
    coinMerchantAvatar?: string
    targetUserId: string
    targetNickname?: string
    targetAvatar?: string
    amount: number
    senderGoldBefore: number
    senderGoldAfter: number
    targetGoldBefore: number
    targetGoldAfter: number
    createdAt?: string | null
}

export interface GameWinLogQuery extends PageQuery {
    userId?: string
    gameCode?: string
    gameCodes?: string[]
    orderId?: string
    platformType?: string
}

export interface GameWinLogItem {
    id: string
    userId: string
    nickname?: string
    gameCode: string
    nameEn?: string
    cover?: string
    amount: number
    betAmount?: number
    platformType: string
    orderId: string
    createdAt?: string | null
}

export interface GameBetLogQuery extends PageQuery {
    userId?: string
    gameCode?: string
    gameCodes?: string[]
    orderId?: string
    platformType?: string
}

export interface GameBetLogItem {
    id: string
    userId: string
    nickname?: string
    gameCode: string
    nameEn?: string
    cover?: string
    amount: number
    platformType: string
    orderId: string
    liveRoomId?: string
    liveRecordId?: string
    liveRoomTitle?: string
    anchorNickname?: string
    createdAt?: string | null
}


// App Token相关类型
export interface AppToken {
    id: string
    token: string
    expireAt?: string | null
    expired?: boolean
}

export interface GetAppTokenReq {
    userId?: string
    pageIndex?: number
    pageSize?: number
}

export interface SaveAppTokenReq {
    id: string
    token?: string
    expireAt?: string | null
}

export interface AccountCfg {
    id?: string
    cancelAccountByCodeEnabled: boolean
    blockSimulatorLogin: boolean
    envType: number
    deviceRegisterRiskEnabled: boolean
    deviceAccountMaxCount: number
    deviceCancelDailyLimit: number
    userWithdrawEnabled?: boolean
    userWithdrawAndroidVisible?: boolean
    userWithdrawMinUsd?: number
    userWithdrawDailyMaxCount?: number
    createdAt?: string
    updatedAt?: string
}

export interface SimulatorCpuKeyword {
    id: string
    keyword: string
    remark: string
    createdAt: string
    updatedAt: string
}

export interface SimulatorCpuKeywordQuery extends PageQuery {
    key?: string
}

export interface PromotionChannelUrl {
    id: string
    channelName: string
    channelCode: number
    h5AppChannelCode?: string
    shareUrl: string
    url: string
    apkFileName?: string
    apkDownloadUrl?: string
    createdAt: string
    updatedAt: string
}

export interface PromotionChannelUrlListResponse extends PageResponse<PromotionChannelUrl> {
    shareBaseHost?: string
}

export interface PromotionChannelUrlQuery extends PageQuery {
    key?: string
}

export interface PromotionChannelDailyStatRow {
    statDate: string
    channelName: string
    channelCode: number
    registerCount: number
    h5DownloadApkCount: number
    orderCount: number
    payUserCount: number
    orderTotalAmount: number
    rechargeSuccessAmount: number
}

export interface PromotionChannelDailyStatListResponse extends PageResponse<PromotionChannelDailyStatRow> {
}

export interface PromotionChannelDailyStatQuery extends PageQuery {
    startDate: string
    endDate: string
    channelCode?: number
}

export interface ApkPromotionChannel {
    id: string
    channelName: string
    h5AppChannelCode?: string
    channelCode: string
    apkFileName: string
    apkDownloadUrl: string
    shareUrl: string
    createdAt: string
    updatedAt: string
}

export interface ApkPromotionChannelListResponse extends PageResponse<ApkPromotionChannel> {
    shareBaseHost?: string
}

export interface ApkPromotionChannelQuery extends PageQuery {
    key?: string
}

export interface ApkPromotionChannelDailyStatRow {
    statDate: string
    channelName: string
    channelCode: string
    registerCount: number
    downloadClickCount: number
    orderCount: number
    payUserCount: number
    orderTotalAmount: number
    rechargeSuccessAmount: number
}

export interface ApkPromotionChannelDailyStatListResponse extends PageResponse<ApkPromotionChannelDailyStatRow> {
}

export interface ApkPromotionChannelDailyStatQuery extends PageQuery {
    startDate: string
    endDate: string
    channelCode?: string
}

export interface H5AppPromotionDailyStatRow {
    statDate: string
    channelName: string
    h5AppChannelCode: string
    registerCount: number
    orderCount: number
    payUserCount: number
    orderTotalAmount: number
    rechargeSuccessAmount: number
}

export interface H5AppPromotionDailyStatListResponse extends PageResponse<H5AppPromotionDailyStatRow> {
}

export interface H5AppPromotionDailyStatQuery extends PageQuery {
    startDate: string
    endDate: string
    channelCode?: number
    h5AppChannelCode?: string
}

export interface SimulatorDeviceWhitelist {
    id: string
    deviceId: string
    createdAt: string
    updatedAt: string
}

export interface SimulatorDeviceWhitelistQuery extends PageQuery {
    key?: string
}

export interface CMSSimulatorBlacklistLogItem {
    id: string
    ip: string
    deviceId: string
    cpuModel: string
    deviceType: string
    deviceModel: string
    osVersion: string
    appVersion: string
    packageName: string
    loginType: string
    email: string
    accountId: string
    registerAt: string
    createdAt: string
}

export interface CMSSimulatorBlacklistLogListQuery extends PageQuery {
    key?: string
    loginType?: string
    startTime?: number
    endTime?: number
}

export interface GetAccountCfgRes {
    cfg?: AccountCfg | null
}

export interface SaveAccountCfgReq {
    id?: string | number
    cancelAccountByCodeEnabled: boolean
    blockSimulatorLogin: boolean
    envType: number
    deviceRegisterRiskEnabled: boolean
    deviceAccountMaxCount: number
    deviceCancelDailyLimit: number
    userWithdrawEnabled?: boolean
    userWithdrawAndroidVisible?: boolean
    userWithdrawMinUsd?: number
    userWithdrawDailyMaxCount?: number
}

export interface SaveAccountCfgRes {
    success: boolean
    id?: string
}

export interface AppVersionUpdateDetailItem {
    content: string
    sort?: number
}

export interface AppVersionCfg {
    id?: string
    versionQueryEnabled: boolean
    version: string
    buildVersion?: string
    downloadUrl?: string
    downloadUrlArm?: string
    downloadUrlAbi?: string
    updateDetails?: AppVersionUpdateDetailItem[]
    createdAt?: string
    updatedAt?: string
}

export interface GetAppVersionCfgRes {
    cfg?: AppVersionCfg | null
}

export interface SaveAppVersionCfgReq {
    id?: string | number
    versionQueryEnabled: boolean
    version: string
    buildVersion?: string
    downloadUrl?: string
    downloadUrlArm?: string
    downloadUrlAbi?: string
    updateDetails?: AppVersionUpdateDetailItem[]
}

export interface SaveAppVersionCfgRes {
    success: boolean
    id?: string
}

export interface FirstRechargePrivilegeItem {
    icon?: string
    iconName?: string
    descEn?: string
    descEs?: string
    descPt?: string
    descHi?: string
    descId?: string
    descAr?: string
}

export interface FirstRechargeActivityCfg {
    id?: string
    enabled: boolean
    icon?: string
    iconName?: string
    titleEn?: string
    titleEs?: string
    titlePt?: string
    titleHi?: string
    titleId?: string
    titleAr?: string
    rechargeBtnTextEn?: string
    rechargeBtnTextEs?: string
    rechargeBtnTextPt?: string
    rechargeBtnTextHi?: string
    rechargeBtnTextId?: string
    rechargeBtnTextAr?: string
    firstRechargeRatio?: number
    privileges?: FirstRechargePrivilegeItem[]
    createdAt?: string
    updatedAt?: string
}

export interface GetFirstRechargeActivityCfgRes {
    cfg?: FirstRechargeActivityCfg | null
}

export interface SaveFirstRechargeActivityCfgReq {
    id?: string | number
    enabled: boolean
    icon?: string
    titleEn?: string
    titleEs?: string
    titlePt?: string
    titleHi?: string
    titleId?: string
    titleAr?: string
    rechargeBtnTextEn?: string
    rechargeBtnTextEs?: string
    rechargeBtnTextPt?: string
    rechargeBtnTextHi?: string
    rechargeBtnTextId?: string
    rechargeBtnTextAr?: string
    firstRechargeRatio?: number
    privileges?: FirstRechargePrivilegeItem[]
}

export interface SaveFirstRechargeActivityCfgRes {
    success: boolean
    id?: string
}

export interface InviteRechargeRewardCfg {
    id?: string
    enabled: boolean
    rewardPercent: number
    validDays: number
    createdAt?: string
    updatedAt?: string
}

export interface GetInviteRechargeRewardCfgRes {
    cfg?: InviteRechargeRewardCfg | null
}

export interface SaveInviteRechargeRewardCfgReq {
    id?: string | number
    enabled: boolean
    rewardPercent: number
    validDays: number
}

export interface SaveInviteRechargeRewardCfgRes {
    success: boolean
    id?: string
}

export interface PreloadCfg {
    id?: string
    recentLoginLimit: number
    hotRestartAuth?: string
    hotRestartFlushTimeout?: number
    hotRestartExitTimeout?: number
    memoryLimitM?: number
    ipGeoDbPath?: string
    resourceMetricCollectionEnabled: boolean
    userInfoMaxId?: string
    userInfoDbMaxId?: string
    createdAt?: string
    updatedAt?: string
}

export interface GetPreloadCfgRes {
    cfg?: PreloadCfg | null
}

export interface SavePreloadCfgReq {
    id?: string | number
    recentLoginLimit: number
    hotRestartAuth: string
    hotRestartFlushTimeout: number
    hotRestartExitTimeout: number
    memoryLimitM: number
    ipGeoDbPath: string
    resourceMetricCollectionEnabled: boolean
    userInfoMaxId: number
}

export interface SavePreloadCfgRes {
    success: boolean
    id?: string
}

export interface StaticCacheRule {
    id: string
    fileName: string
    remark: string
    createdAt: string
    updatedAt: string
}

export interface StaticCacheRuleQuery extends PageQuery {
    key?: string
}

// 角色相关类型
export interface Role {
    id: string
    name: string
    description: string
    roleType?: number
    status: number
    createdAt: string
    updatedAt: string
}

// 权限相关类型
export interface Permission {
    id: string
    module: string
    roleId: number
    apiPath?: string
    createdAt?: string
    updatedAt?: string
}

// 直播工会相关类型
export interface Guild {
    id: string
    name: string
    leaderId: string
    leaderName?: string
    description: string
    status: number
    guildType?: number
    sharePercent?: number
    creatorId?: string
    creatorName?: string
    unsettledTotalIncome?: number
    createdAt: string
    updatedAt: string
}

export interface GuildVisibilityItem {
    id: string
    guildId: string
    guildName?: string
    cmsUserId: string
    cmsUserName: string
    createdAt: string
}

export interface GuildTransferCountryOption {
    countryCode: string
    nameEn: string
    nameZh: string
    currency: string
    region: string
    accountTypes: string[]
    wallets?: Array<{code: string; name: string}>
    methods: Array<{
        accountType: string
        bankCode: string
        limit: string
        description: string
        identifyTypeRequired?: boolean
        identifyTypeOptions?: string[]
        countryRequired?: boolean
        addressRequired?: boolean
    }>
    icon?: string
}

export interface GuildTransferInfo {
    guildId: string
    countryCode: string
    currency: string
    accountType: string
    payeeName: string
    phone: string
    email: string
    bankName: string
    accountNo: string
    bankCode: string
    identifyType: string
    address1: string
    address2: string
    address3: string
    postalCode: string
    remark: string
    updatedAt?: string
}

export interface SaveGuildTransferInfoReq {
    guildId: string | number
    countryCode: string
    currency?: string
    accountType?: string
    payeeName?: string
    phone?: string
    email?: string
    bankName?: string
    accountNo?: string
    bankCode?: string
    identifyType?: string
    address1?: string
    address2?: string
    address3?: string
    postalCode?: string
    remark?: string
}

export interface GetGuildTransferInfoRes {
    info: GuildTransferInfo | null
    countries: GuildTransferCountryOption[]
}

export interface AnchorTransferInfo extends Omit<GuildTransferInfo, 'guildId'> {
    anchorId: string
}

export interface SaveAnchorTransferInfoReq extends Omit<SaveGuildTransferInfoReq, 'guildId'> {
    anchorId: string | number
}

export interface GetAnchorTransferInfoRes {
    info: AnchorTransferInfo | null
    countries: GuildTransferCountryOption[]
}

export interface GuildQuery extends PageQuery {
    name?: string
    /** 0 普通工会，1 经销商工会；不传则不过滤 */
    guildType?: number
}

export interface BatchImmediateSettleGuildsReq {
    guildIds: Array<string | number>
}

export interface BatchImmediateSettleGuildsRes {
    settledCount: number
    noDataCount: number
    failCount: number
    failGuildIds: string[]
}

export interface BatchResetGuildUnsettledIncomeReq {
    guildIds: Array<string | number>
}

export interface BatchResetGuildUnsettledIncomeRes {
    resetCount: number
    noDataCount: number
    failCount: number
    failGuildIds: string[]
}

export interface MyGuildProfile {
    id: string
    name: string
    description: string
    unsettledTotalIncome?: number
    totalSocialIncome?: number
    updatedAt?: string
}

export interface UpdateMyGuildProfileReq {
    id: string | number
    name: string
    description?: string
}

export interface ImportGuildAnchorRow {
    userId: string
}

export interface SetGuildAnchorTypeReq {
    guildId: string | number
    userId: string | number
    /** 1 普通主播, 7 高级主播 */
    anchorType: 1 | 7
}

export interface SetPlatformAnchorTypeReq {
    userId: string | number
    /** 1 普通主播, 7 高级主播 */
    anchorType: 1 | 7
}

export interface SetPlatformAnchorTypeRes {
    success: boolean
}

export interface SetGuildAnchorTypeRes {
    success: boolean
}

export interface JoinGuildAnchorReq {
    guildId: string | number
    userId: string | number
    /** 1 普通主播, 7 高级主播 */
    anchorType: 1 | 7
}

export interface JoinGuildAnchorRes {
    success: boolean
    reason?: number
    nickname?: string
}

export interface ImportGuildAnchorsReq {
    guildId: string | number
    /** 1 普通主播, 7 高级主播 */
    anchorType: 1 | 7
    rows: ImportGuildAnchorRow[]
}

export interface ImportGuildAnchorFailItem {
    userId: string
    nickname: string
    /** 1用户不存在 2注销码错误(废弃) 3注销码过期(废弃) 4已加入工会 5无法设为主播 6主播间缓存已存在 */
    reason: number
}

export interface ImportGuildAnchorsRes {
    successCount: number
    failCount: number
    fails: ImportGuildAnchorFailItem[]
}

export interface BatchImportSalaryAnchorsReq {
    ids: string[]
}

export interface BatchImportSalaryAnchorsRes {
    successCount: number
    failCount: number
    failIds?: string[]
}

export interface GuildAnchorImportResultState {
    guildId: string
    guildName: string
    anchorType: 1 | 7
    successCount: number
    failCount: number
    fails: ImportGuildAnchorFailItem[]
}

export interface MyGuildProfileListRes {
    list: MyGuildProfile[]
}

export interface MyGuildAnchorListItem {
    id: string
    nickname: string
    avatar: string
    unsettledTotalIncome?: number
}

export interface MyGuildAnchorListQuery extends PageQuery {
    guildId: string | number
}

export interface MyGuildAnchorDailyEffectiveLiveQuery extends PageQuery {
    guildId: string | number
    anchorId: string | number
    liveDateStart?: string
    liveDateEnd?: string
    settled?: number
}

export interface MyOwnedGuildAnchorDailyEffectiveLiveQuery extends PageQuery {
    roomId?: string
    roomIds?: string[]
    liveDateStart?: string
    liveDateEnd?: string
    settled?: number
}

export interface MyOwnedGuildAnchorListQuery extends PageQuery {
    key?: string
}

// 礼物相关类型
export interface Gift {
    id: string
    name: string
    nameEn: string
    nameEs: string
    namePt: string
    nameHi: string
    nameId: string
    icon: string
    iconName: string
    animation: string
    animationName: string
    price: number
    category: string
    categoryType: number
    luckyGiftRtp?: number
    sort: number
    status: number
    publishedAt?: string | null
    description: string
    createdAt: string
    updatedAt: string
}

export interface GiftQuery extends PageQuery {
    name?: string
    categoryType?: number
    statusFilter?: number
}

// 充值配置
export interface RechargeCfg {
    id: string
    name: string
    cfgType: number
    gold: number
    price: number
    /** 固定 USD，仅列表展示用 */
    currency?: string
    productId: string
    status: number
    description: string
    createdAt: string
    updatedAt: string
}

export interface RechargeCfgQuery extends PageQuery {
    name?: string
    typeFilter?: number
    statusFilter?: number
}

// VIP配置
export interface VipCfg {
    id: string
    level: number
    levelName: string
    levelIcon?: string
    levelIconName?: string
    animationSwitch?: number
    commentEffectSwitch?: number
    customerServiceSwitch?: number
    upgradeRechargeLimit: number
    animation?: string
    animationName?: string
    animationIcon?: string
    animationIconName?: string
    animationTitleEn?: string
    animationTitleEs?: string
    animationTitlePt?: string
    animationTitleHi?: string
    animationTitleId?: string
    animationDescEn?: string
    animationDescEs?: string
    animationDescPt?: string
    animationDescHi?: string
    animationDescId?: string
    commentEffect?: string
    commentEffectName?: string
    commentEffectIcon?: string
    commentEffectIconName?: string
    commentEffectTitleEn?: string
    commentEffectTitleEs?: string
    commentEffectTitlePt?: string
    commentEffectTitleHi?: string
    commentEffectTitleId?: string
    commentEffectDescEn?: string
    commentEffectDescEs?: string
    commentEffectDescPt?: string
    commentEffectDescHi?: string
    commentEffectDescId?: string
    customerServiceIcon?: string
    customerServiceIconName?: string
    customerServiceTitleEn?: string
    customerServiceTitleEs?: string
    customerServiceTitlePt?: string
    customerServiceTitleHi?: string
    customerServiceTitleId?: string
    customerServiceDescEn?: string
    customerServiceDescEs?: string
    customerServiceDescPt?: string
    customerServiceDescHi?: string
    customerServiceDescId?: string
    createdAt: string
    updatedAt: string
}

export interface VipCfgQuery extends PageQuery {
    levelName?: string
}

// App包管理
export interface AppPkg {
    id: string
    packageName: string
    remark: string
    attributionEnabled?: boolean
    attributionProvider?: string
    appsFlyerDevKey?: string
    appsFlyerAppId?: string
    riskCheckEnabled?: boolean
    createdAt: string
    updatedAt: string
}

export interface AppPkgQuery extends PageQuery {
    packageName?: string
}

export interface GetAppPkgAttributionRes {
    pkg: AppPkg | null
}

export interface SaveAppPkgAttributionReq {
    packageName: string
    attributionEnabled: boolean
    attributionProvider: string
    appsFlyerDevKey: string
    appsFlyerAppId: string
}

export interface SaveAppPkgAttributionRes {
    success: boolean
}

// 首页 Banner
export interface Banner {
    id: string
    title: string
    image: string
    imageName: string
    link: string
    scene: number
    direction: number
    sort: number
    status: number
    excludePackageNames?: string
    createdAt: string
    updatedAt: string
}

export interface BannerQuery extends PageQuery {
    title?: string
    sceneFilter?: number
    statusFilter?: number
}

export interface ActivityMessage {
    id: string
    iconEn: string
    iconEnName: string
    iconEs: string
    iconEsName: string
    iconPt: string
    iconPtName: string
    iconHi: string
    iconHiName: string
    iconId: string
    iconIdName: string
    bgEn: string
    bgEnName: string
    bgEs: string
    bgEsName: string
    bgPt: string
    bgPtName: string
    bgHi: string
    bgHiName: string
    bgId: string
    bgIdName: string
    titleEn: string
    titleEs: string
    titlePt: string
    titleHi: string
    titleId: string
    contentEn: string
    contentEs: string
    contentPt: string
    contentHi: string
    contentId: string
    urlEn: string
    urlEs: string
    urlPt: string
    urlHi: string
    urlId: string
    status: number
    publishedAt: string
    createdAt: string
    updatedAt: string
}

export interface ActivityMessageQuery extends PageQuery {
    title?: string
    statusFilter?: number
}

export interface PrivateRoomBilling {
    id: string
    pricePerMinute: number
    sort: number
    status: number
    createdAt: string
    updatedAt: string
}

export interface PrivateRoomBillingQuery extends PageQuery {
    statusFilter?: number
}

export interface ShortVideo {
    id: string
    title: string
    video: string
    videoName: string
    previewVideo: string
    previewVideoName: string
    cover: string
    coverName: string
    sort: number
    status: number
    isPaid: number
    payDiamond: number
    categoryId: number
    source: number
    authorId: string
    authorNickname: string
    authorType?: number
    duration: number
    freeWatchSeconds: number
    likeCount: number
    viewCount: number
    watchCount: number
    totalDiamondIncome: number
    createdAt: string
    updatedAt: string
}

export interface ShortVideoQuery extends PageQuery {
    title?: string
    authorNickname?: string
    authorId?: string
    statusFilter?: number
    sortField?: '' | 'viewCount' | 'totalDiamondIncome'
}

export interface ShortVideoWatchRecord {
    id: string
    userId: string
    nickname: string
    videoId: string
    videoTitle: string
    payDiamond?: number
    paidTime: string
    createdAt: string
    updatedAt: string
}

export interface ShortVideoWatchQuery extends PageQuery {
    userId?: string
    startTime?: number
    endTime?: number
    onlyPaid?: boolean
}

export interface ShortVideoAuthorSettlementLogQuery extends PageQuery {
    userId?: string
    startTime?: number
    endTime?: number
}

export interface ShortVideoAuthorSettlementLogItem {
    id: string
    userId: string
    unsettledIncome: number
    settlementDiamond: number
    anchorSharePercent: number
    createdAt?: string | null
}

export interface CreateShortVideoReq {
    video: string
    coverName?: string
    title: string
    sort?: number
    isPaid: number
    payDiamond?: number
    categoryId?: number
    source: number
    duration: number
    freeWatchSeconds?: number
    authorNickname?: string
}

export interface CreateShortVideoRes {
    id: string
    video: string
    cover?: string
    authorId?: string
}

export interface ShortVideoCfg {
    id: string
    maxFileSize: number
    maxCoverFileSize: number
    maxDuration: number
    freeWatchSeconds: number
    entryEnabled: number
    anchorDailyUploadLimit: number
    normalUserDailyUploadLimit: number
    createdAt: string
    updatedAt: string
}

export interface GetShortVideoCfgRes {
    cfg: ShortVideoCfg | null
}

export interface SaveShortVideoCfgReq {
    id?: string
    maxFileSize: number
    maxCoverFileSize: number
    maxDuration: number
    freeWatchSeconds: number
    entryEnabled: number
    anchorDailyUploadLimit: number
    normalUserDailyUploadLimit: number
}

export interface SaveShortVideoCfgRes {
    success: boolean
    id: string
}

export interface ShortVideoStorageStat {
    totalCount: number
    imageDirPath: string
    imageDirUsedBytes: number
    diskTotalBytes: number
    diskFreeBytes: number
    diskFreeRatio: number
}

export interface ShortVideoCategory {
    id: string
    name: string
    sort: number
    createdAt: string
    updatedAt: string
}

export interface ShortVideoCategoryQuery extends PageQuery {
}

export interface ShortVideoPriceTier {
    id: string
    price: number
    status: number
    createdAt: string
    updatedAt: string
}

export interface ShortVideoPriceTierQuery extends PageQuery {
    statusFilter?: number
}

export interface AnchorVideoPriceTier {
    id: string
    price: number
    status: number
    createdAt: string
    updatedAt: string
}

export interface AnchorVideoPriceTierQuery extends PageQuery {
    statusFilter?: number
}

export interface LiveRoomTag {
    id: string
    name: string
    code: string
    sort: number
    isSpecial: boolean
    createdAt: string
    updatedAt: string
}

export interface LiveRoomTagQuery extends PageQuery {
}

export interface AnchorSalarySocialShareCfg {
    id: string
    level: number
    effectiveLiveDays: number
    liveBaseSalaryDiamond: number
    socialTotalDiamondRevenue: number
    anchorSocialSharePercent: number
    guildSocialSharePercent: number
    createdAt: string
    updatedAt: string
}

export interface AnchorNoSalaryShareCfg {
    id: string
    level: number
    socialTotalDiamondRevenue: number
    anchorSocialSharePercent: number
    guildSocialSharePercent: number
    createdAt: string
    updatedAt: string
}

export interface AnchorGameShareCfg {
    id: string
    salaryType: 1 | 2
    level: number
    gameTotalGoldRevenue: number
    anchorGameSharePercent: number
    guildGameSharePercent: number
    createdAt: string
    updatedAt: string
}


export interface IncomeSettlementLogAmounts {
    totalIncome: number
    totalSocialIncome: number
    totalGiftIncome: number
    totalPaidDanmakuIncome: number
    totalVideoCallIncome: number
    totalVideoCallBillingIncome: number
    totalShortVideoIncome: number
    totalAnchorVideoIncome: number
    totalGameIncome: number
    totalLiveDuration: number
    effectiveLiveDays?: number
    settlementSalary: number
    settlementShareAmount?: number
    settlementShareAmountUsd?: number
    settlementReceivableUsd?: number
    anchorSharePercent?: number
    guildSharePercent?: number
    hasSalary?: boolean
    anchorSocialSharePercent?: number
    guildSocialSharePercent?: number
    anchorGameSharePercent?: number
    guildGameSharePercent?: number
    anchorSocialShareAmount?: number
    guildSocialShareAmount?: number
    anchorGameShareAmountGold?: number
    guildGameShareAmountGold?: number
    settlementRuleType?: number
    goldToDiamondRate?: number
    usdToGoldRate?: number
    gameShareAmountDiamond?: number
    totalSettlementDiamond?: number
    guildPayoutTotalDiamond?: number
    anchorPayoutTotalDiamond?: number
}

export interface AnchorIncomeSettlementLogQuery extends PageQuery {
    settlementId?: string
    roomId?: string
    anchorIds?: string[]
    startTime?: number
    endTime?: number
    transferStartTime?: number
    transferEndTime?: number
    payoutOnly?: boolean
    hideHistoricalTransferred?: boolean
    status?: number
    directPayout?: boolean
    orderByReceivableUsdDesc?: boolean
    includeTransferInfo?: boolean
}

export interface AnchorIncomeSettlementLogItem extends IncomeSettlementLogAmounts {
    id: string
    roomId: string
    roomNickname?: string
    roomAvatar?: string
    guildId?: string
    guildName?: string
    directPayout?: boolean
    status?: number
    transferAt?: string | null
    transferOrderId?: string
    transferPlatformNo?: string
    transferLocalAmount?: number
    transferFailMsg?: string
    transferCurrency?: string
    transferPayeeName?: string
    transferBankName?: string
    transferAccountNo?: string
    transferBankCode?: string
    createdAt?: string | null
    updatedAt?: string | null
}

export interface MyGuildAnchorIncomeSettlementLogQuery extends PageQuery {
    guildId?: string
    roomId?: string
    startTime?: number
    endTime?: number
}

export interface GuildIncomeSettlementLogQuery extends PageQuery {
    guildId?: string
    guildType?: number
    normalGuildOnly?: boolean
    coinMerchantGuildOnly?: boolean
    startTime?: number
    endTime?: number
    transferStartTime?: number
    transferEndTime?: number
    payoutOnly?: boolean
    hideHistoricalTransferred?: boolean
    status?: number
    orderByReceivableUsdDesc?: boolean
    includeDetail?: boolean
    includeTransfer?: boolean
    includeTransferInfo?: boolean
}

export interface GuildIncomeSettlementLogItem extends IncomeSettlementLogAmounts {
    id: string
    guildId: string
    guildName?: string
    status?: number
    transferAt?: string | null
    transferOrderId?: string
    transferPlatformNo?: string
    transferLocalAmount?: number
    transferFailMsg?: string
    transferCurrency?: string
    transferPayeeName?: string
    transferBankName?: string
    transferAccountNo?: string
    transferBankCode?: string
    createdAt?: string | null
    updatedAt?: string | null
}

export interface GuildIncomeSettlementLogDetailRes {
    item: GuildIncomeSettlementLogItem
}

export interface AgoraCfg {
    id: string
    appId: string
    appCertificate: string
    restCustomerId: string
    restCustomerSecret: string
    cloudPlayerRegion?: string
    tokenExpireSeconds: number
    tokenRefreshSeconds: number
    createdAt: string
    updatedAt: string
}

export interface GetAgoraCfgRes {
    cfg: AgoraCfg | null
}

export interface SaveAgoraCfgReq {
    id?: number
    appId: string
    appCertificate: string
    restCustomerId: string
    restCustomerSecret: string
    cloudPlayerRegion?: string
    tokenExpireSeconds: number
    tokenRefreshSeconds: number
}

export interface SaveAgoraCfgRes {
    success: boolean
    id: string
}

export interface LiveCfg {
    id: string
    paidDanmakuPrice: number
	audienceListRefreshSeconds: number
	callScreenshotIntervalSeconds: number
	oneToOneDailyFreeSeconds: number
    showcaseLiveRoomEnabled: boolean
    audienceGameListHidden: boolean
    anchorGameListHidden: boolean
    gameLiveRoomEnabled: boolean
    voiceChatLiveRoomEnabled: boolean
    oneToOneLiveRoomEnabled: boolean
    personalAnchorAlbumEnabled: boolean
    maxAnchorPhotos: number
    maxAnchorVideos: number
    maxAnchorVideoFileSizeMB: number
    createdAt: string
    updatedAt: string
}

export interface GetLiveCfgRes {
    cfg: LiveCfg | null
}

export interface SaveLiveCfgReq {
    id?: number
    paidDanmakuPrice: number
	audienceListRefreshSeconds: number
	callScreenshotIntervalSeconds: number
	oneToOneDailyFreeSeconds: number
    showcaseLiveRoomEnabled: boolean
    audienceGameListHidden: boolean
    anchorGameListHidden: boolean
    gameLiveRoomEnabled: boolean
    voiceChatLiveRoomEnabled: boolean
    oneToOneLiveRoomEnabled: boolean
    personalAnchorAlbumEnabled: boolean
    maxAnchorPhotos: number
    maxAnchorVideos: number
    maxAnchorVideoFileSizeMB: number
}

export interface SaveLiveCfgRes {
    success: boolean
    id: string
}

export interface TextModerationCfg {
    id: string
    enabled: boolean
    accessKeyId: string
    accessKeySecret: string
    regionId: string
    endpoint: string
    chatService: string
    nicknameService: string
    commentService: string
    createdAt: string
    updatedAt: string
}

export interface GetTextModerationCfgRes {
    cfg: TextModerationCfg | null
}

export interface SaveTextModerationCfgReq {
    id?: number
    enabled: boolean
    accessKeyId: string
    accessKeySecret: string
    regionId: string
    endpoint: string
    chatService: string
    nicknameService: string
    commentService: string
}

export interface SaveTextModerationCfgRes {
    success: boolean
    id: string
}

export interface AppPkgPrivacyPolicyItem {
    id: string
    packageName?: string
    apiBase: string
    privacyPolicyUrl: string
    termsOfServiceUrl: string
    creatorTermsUrl: string
    roomOwnerTermsUrl: string
    vipDescUrl: string
    aboutSiteUrl: string
    safetyCenterUrl: string
    createdAt: string
    updatedAt: string
}

export interface GetAppPkgPrivacyPolicyRes {
    packageName: string
    cfg: AppPkgPrivacyPolicyItem | null
    defaultCfg: AppPkgPrivacyPolicyItem | null
}

export interface SaveAppPkgPrivacyPolicyReq {
    id?: number
    packageName: string
    apiBase: string
    privacyPolicyUrl: string
    termsOfServiceUrl: string
    creatorTermsUrl: string
    roomOwnerTermsUrl: string
    vipDescUrl: string
    aboutSiteUrl: string
    safetyCenterUrl: string
}

export interface SaveAppPkgPrivacyPolicyRes {
    success: boolean
    id: string
}

export interface AppPkgEntryItem {
    packageName: string
    showcaseLiveRoomEnabled: boolean
    gameLiveRoomEnabled: boolean
    audienceGameListHidden: boolean
    anchorGameListHidden: boolean
    oneToOneLiveRoomEnabled: boolean
    voiceChatLiveRoomEnabled: boolean
    personalAnchorAlbumEnabled: boolean
    configured: boolean
}

export interface GetAppPkgEntryRes {
    packageName: string
    cfg: AppPkgEntryItem | null
    defaultCfg: AppPkgEntryItem | null
}

export interface SaveAppPkgEntryReq {
    packageName: string
    showcaseLiveRoomEnabled: boolean
    gameLiveRoomEnabled: boolean
    audienceGameListHidden: boolean
    anchorGameListHidden: boolean
    oneToOneLiveRoomEnabled: boolean
    voiceChatLiveRoomEnabled: boolean
    personalAnchorAlbumEnabled: boolean
}

export interface SaveAppPkgEntryRes {
    success: boolean
}

export interface AppPkgThirdPayVisibilityItem {
    packageName?: string
    tVisable: boolean
    tH5Visable: boolean
    configured?: boolean
}

export interface GetAppPkgThirdPayVisibilityRes {
    packageName: string
    cfg: AppPkgThirdPayVisibilityItem | null
    defaultCfg: AppPkgThirdPayVisibilityItem | null
}

export interface SaveAppPkgThirdPayVisibilityReq {
    packageName: string
    useGlobal: boolean
    tVisable: boolean
    tH5Visable: boolean
}

export interface SaveAppPkgThirdPayVisibilityRes {
    success: boolean
}

export interface AppPkgGooglePlayOrderVerifyItem {
    packageName?: string
    verifyEnabled: boolean
    configured?: boolean
}

export interface GetAppPkgGooglePlayOrderVerifyRes {
    packageName: string
    cfg: AppPkgGooglePlayOrderVerifyItem | null
    defaultCfg: AppPkgGooglePlayOrderVerifyItem | null
}

export interface SaveAppPkgGooglePlayOrderVerifyReq {
    packageName: string
    useGlobal: boolean
    verifyEnabled: boolean
}

export interface SaveAppPkgGooglePlayOrderVerifyRes {
    success: boolean
}

export interface PrivacyPolicyCfg {
    id: string
    packageName?: string
    apiBase: string
    privacyPolicyUrl: string
    termsOfServiceUrl: string
    creatorTermsUrl: string
    roomOwnerTermsUrl: string
    vipDescUrl: string
    aboutSiteUrl: string
    safetyCenterUrl: string
    createdAt: string
    updatedAt: string
}

export interface ShareAppDownloadCfg {
    id: string
    packageName?: string
    downloadUrl: string
    shortUrl?: string
    shareText: string
    previewShareCode?: string
    createdAt: string
    updatedAt: string
}

export interface CMSUserAppSubmissionRecordListQuery extends PageQuery {
    userId?: number
    startTime?: number
    endTime?: number
}

export interface CMSUserAppSubmissionRecordItem {
    id: number
    userId: number
    content: string
    createdAt: string
}

export interface CMSProcessDownLogListQuery extends PageQuery {
    host?: string
    startTime?: number
    endTime?: number
}

export interface CMSProcessDownLogItem {
    id: number
    host: string
    appName: string
    missingSince: string
    detectedAt: string
    coldStartOK: boolean
    newPid: number
    detail: string
    createdAt: string
}

export interface GetShareAppDownloadCfgRes {
    packageName?: string
    cfg: ShareAppDownloadCfg | null
    defaultCfg?: ShareAppDownloadCfg | null
}

export interface SaveShareAppDownloadCfgReq {
    id?: number
    packageName: string
    shareText: string
}

export interface SaveShareAppDownloadCfgRes {
    success: boolean
    id: string
}

export interface SofieShareAppDownloadCfgItem {
    id: string
    packageName: string
    googlePlayUrl: string
    shortUrl: string
    shareText: string
    previewShareCode: string
    createdAt: string
    updatedAt: string
}

export interface GetSofieShareAppDownloadCfgRes {
    cfg: SofieShareAppDownloadCfgItem | null
}

export interface SaveSofieShareAppDownloadCfgReq {
    id?: number
    packageName?: string
    googlePlayUrl: string
    shareText?: string
}

export interface SaveSofieShareAppDownloadCfgRes {
    success: boolean
    id: string
}

export interface LiveRoomShareCfgItem {
    id: string
    shareTextZhCN: string
    shareTextZhTW: string
    shareTextEn: string
    shareTextEs: string
    shareTextPt: string
    shareTextHi: string
    shareTextId: string
    afLink: string
    createdAt: string
    updatedAt: string
    builtinShareTextEn?: string
    builtinShareTextEs?: string
    builtinShareTextPt?: string
    builtinShareTextHi?: string
    builtinShareTextId?: string
}

export interface GetLiveRoomShareCfgRes {
    cfg: LiveRoomShareCfgItem | null
}

export interface SaveLiveRoomShareCfgReq {
    id?: number
    shareTextZhCN?: string
    shareTextZhTW?: string
    shareTextEn?: string
    shareTextEs?: string
    shareTextPt?: string
    shareTextHi?: string
    shareTextId?: string
    afLink: string
}

export interface SaveLiveRoomShareCfgRes {
    success: boolean
    id: string
}

export interface GetPrivacyPolicyCfgRes {
    cfg: PrivacyPolicyCfg | null
}

export interface SavePrivacyPolicyCfgReq {
    id?: number
    packageName?: string
    apiBase: string
    privacyPolicyUrl: string
    termsOfServiceUrl: string
    creatorTermsUrl: string
    roomOwnerTermsUrl: string
    vipDescUrl: string
    aboutSiteUrl: string
    safetyCenterUrl: string
}

export interface SavePrivacyPolicyCfgRes {
    success: boolean
    id: string
}

export interface CustomerServiceCfg {
    id: string
    telegramUrl: string
    facebookUrl: string
    whatsappUrl: string
    createdAt: string
    updatedAt: string
}

export interface GetCustomerServiceCfgRes {
    cfg: CustomerServiceCfg | null
}

export interface SaveCustomerServiceCfgReq {
    id?: number
    telegramUrl: string
    facebookUrl: string
    whatsappUrl: string
}

export interface SaveCustomerServiceCfgRes {
    success: boolean
    id: string
}

export interface AudienceOnlineAnchorGreetCfg {
    id?: string
    enabled?: boolean
    anchorCount?: number
    intervalMinSec?: number
    intervalMaxSec?: number
    contentsEn?: string[]
    contentsEs?: string[]
    contentsPt?: string[]
    contentsHi?: string[]
    contentsId?: string[]
    usingBuiltinContents?: boolean
    builtinContentsEn?: string[]
    builtinContentsEs?: string[]
    builtinContentsPt?: string[]
    builtinContentsHi?: string[]
    builtinContentsId?: string[]
    createdAt?: string
    updatedAt?: string
}

export interface GetAudienceOnlineAnchorGreetCfgRes {
    cfg: AudienceOnlineAnchorGreetCfg | null
}

export interface SaveAudienceOnlineAnchorGreetCfgReq {
    id?: number | string
    enabled?: boolean
    anchorCount: number
    intervalMinSec?: number
    intervalMaxSec?: number
}

export interface SaveAudienceOnlineAnchorGreetCfgRes {
    success: boolean
    id: string
}

export interface WalletExchangeCfg {
    id: string
    goldToDiamondRate: number
    exchangeFeePercent: number
    usdToGoldRate: number
    createdAt: string
    updatedAt: string
}

export interface GetWalletExchangeCfgRes {
    cfg: WalletExchangeCfg | null
}

export interface SaveWalletExchangeCfgReq {
    id?: number
    goldToDiamondRate: number
    exchangeFeePercent: number
    usdToGoldRate: number
}

export interface SaveWalletExchangeCfgRes {
    success: boolean
    id: string
}

export interface EffectiveLiveCfg {
    id: string
    minSessionMinutes: number
    dailyAccumulatedMinutes: number
    cameraOffCountsAsEffectiveLive?: boolean
    createdAt: string
    updatedAt: string
}

export interface GetEffectiveLiveCfgRes {
    cfg: EffectiveLiveCfg | null
}

export interface SaveEffectiveLiveCfgReq {
    id?: number
    minSessionMinutes: number
    dailyAccumulatedMinutes: number
    cameraOffCountsAsEffectiveLive?: boolean
}

export interface SaveEffectiveLiveCfgRes {
    success: boolean
    id: string
}

export interface PlatformAnchorSettlementCfg {
    id: string
    minimumSettlementUsd: number
    createdAt: string
    updatedAt: string
}

export interface GetPlatformAnchorSettlementCfgRes {
    cfg: PlatformAnchorSettlementCfg | null
}

export interface SavePlatformAnchorSettlementCfgReq {
    id?: number
    minimumSettlementUsd: number
}

export interface SavePlatformAnchorSettlementCfgRes {
    success: boolean
    id: string
}

export interface LuckyGiftSettlementCfg {
    id: string
    settlementPercent: number
    createdAt: string
    updatedAt: string
}

export interface GetLuckyGiftSettlementCfgRes {
    cfg: LuckyGiftSettlementCfg | null
}

export interface SaveLuckyGiftSettlementCfgReq {
    id?: number
    settlementPercent: number
}

export interface SaveLuckyGiftSettlementCfgRes {
    success: boolean
    id: string
}

export interface LuckyGiftPoolMultiplierTier {
    id?: string
    multiplier: number
    weight: number
    type: 'low' | 'medium' | 'high'
}

export interface LuckyGiftPoolCfg {
    id: string
    poolBalance: number
    contributePercent: number
    winProbability: number
    totalConsumeAmount: number
    totalPayoutAmount: number
    tiers: LuckyGiftPoolMultiplierTier[]
    createdAt: string
    updatedAt: string
}

export interface GetLuckyGiftPoolCfgRes {
    cfg: LuckyGiftPoolCfg | null
}

export interface SaveLuckyGiftPoolCfgReq {
    id?: string
    poolBalance: number
    contributePercent: number
    winProbability: number
    tiers: LuckyGiftPoolMultiplierTier[]
}

export interface SaveLuckyGiftPoolCfgRes {
    success: boolean
    id: string
}

export interface LuckyGiftPoolPendingBalanceItem {
    id: string
    amount: number
    status: number
    createdAt: string
    updatedAt: string
}

export interface LiveRevenueShareCfg {
    id: string
    anchorSharePercent: number
    guildSharePercent: number
    createdAt: string
    updatedAt: string
}

export interface GetLiveRevenueShareCfgRes {
    cfg: LiveRevenueShareCfg | null
}

export interface SaveLiveRevenueShareCfgReq {
    id?: number
    anchorSharePercent: number
    guildSharePercent: number
}

export interface SaveLiveRevenueShareCfgRes {
    success: boolean
    id: string
}

export interface GooglePlayCfg {
    id: string
    enabled: boolean
    appVisible?: boolean
    packageName: string
    serviceAccountJson: string
    createdAt: string
    updatedAt: string
}

export interface GetGooglePlayCfgRes {
    cfg: GooglePlayCfg | null
}

export interface SaveGooglePlayCfgReq {
    id?: number
    enabled: boolean
    appVisible?: boolean
    packageName?: string
    serviceAccountJson: string
}

export interface SaveGooglePlayCfgRes {
    success: boolean
    id: string
}

export interface FirebaseCfg {
    id: string
    projectId: string
    clientConfigJson: string
    serviceAccountJson: string
    createdAt: string
    updatedAt: string
}

export interface GetFirebaseCfgRes {
    cfg: FirebaseCfg | null
}

export interface SaveFirebaseCfgReq {
    id?: number
    projectId: string
    clientConfigJson: string
    serviceAccountJson: string
}

export interface SaveFirebaseCfgRes {
    success: boolean
    id: string
}

export interface FirebasePushCfg {
    id: string
    enabled: number
    offlineCallTitle: string
    offlineCallBody: string
    offlineCallIcon: string
    createdAt: string
    updatedAt: string
}

export interface GetFirebasePushCfgRes {
    cfg: FirebasePushCfg | null
}

export interface SaveFirebasePushCfgReq {
    id?: number
    enabled: number
    offlineCallTitle: string
    offlineCallBody: string
    offlineCallIcon: string
}

export interface SaveFirebasePushCfgRes {
    success: boolean
    id: string
}

export interface GameActivityCfg {
    id: string
    buttonIcon: string
    gameListUrl: string
    createdAt: string
    updatedAt: string
}

export interface GetGameActivityCfgRes {
    cfg: GameActivityCfg | null
}

export interface SaveGameActivityCfgReq {
    id?: number
    buttonIcon: string
    gameListUrl: string
}

export interface SaveGameActivityCfgRes {
    success: boolean
    id: string
}

export interface MetaPixelCfg {
    id: string
    enabled: number
    pixelId: string
    accessToken: string
    testEventCode: string
    createdAt: string
    updatedAt: string
}

export interface AttrReportCfg {
    id: string
    baseApi: string
    secretKey: string
  /** TJ 上报总开关，默认开 */
    reportEnabled: boolean
  /** 非首充 TJ event_name=Recharge，默认关 */
    rechargeEventEnabled: boolean
    createdAt: string
    updatedAt: string
}

export interface GetAttrReportCfgRes {
    cfg: AttrReportCfg | null
}

export interface SaveAttrReportCfgReq {
    id?: number
    reportEnabled?: boolean
    baseApi: string
    secretKey: string
    rechargeEventEnabled?: boolean
}

export interface SaveAttrReportCfgRes {
    success: boolean
    id: string
}

export interface GetMetaPixelCfgRes {
    cfg: MetaPixelCfg | null
}

export interface SaveMetaPixelCfgReq {
    id?: number
    enabled: number
    pixelId: string
    accessToken: string
    testEventCode?: string
}

export interface SaveMetaPixelCfgRes {
    success: boolean
    id: string
}

export interface HaiPayCfg {
    id: string
    apiHost: string
    tVisable?: boolean
    tH5Visable?: boolean
    merchantSecretKey: string
    merchantPrivateKey: string
    callbackBaseUrl: string
    returnUrl: string
    failReturnUrl: string
    cancelUrl: string
    paymentMethods: string
    subject: string
    useProdAppID: boolean
    createdAt: string
    updatedAt: string
}

export interface GetHaiPayCfgRes {
    cfg: HaiPayCfg | null
}

export interface SaveHaiPayCfgReq {
    id?: number
    apiHost: string
    merchantSecretKey: string
    merchantPrivateKey: string
    callbackBaseUrl?: string
    returnUrl?: string
    failReturnUrl?: string
    cancelUrl?: string
    paymentMethods?: string
    subject?: string
    useProdAppID?: boolean
}

export interface SaveHaiPayCfgRes {
    success: boolean
    id: string
}

export interface CfEmailCfg {
    id: string
    enabled: boolean
    smtpHost: string
    smtpPort: number
    smtpUsername: string
    smtpPassword: string
    smtpPasswordConfigured?: boolean
    fromEmail: string
    createdAt: string
    updatedAt: string
}

export interface GetCfEmailCfgRes {
    cfg: CfEmailCfg | null
}

export interface SaveCfEmailCfgReq {
    id?: number
    enabled: boolean
    smtpHost: string
    smtpPort: number
    smtpUsername: string
    smtpPassword: string
    fromEmail: string
}

export interface SaveCfEmailCfgRes {
    success: boolean
    id: string
}

export interface SendCfEmailTestReq {
    testEmail: string
    lang?: string
}

export interface SendCfEmailTestRes {
    success: boolean
}

export interface DbBackupCfg {
    id: string
    enabled: boolean
    storagePrefix: string
    retainDays: number
    lastSuccessAt: string
    lastError: string
    lastObjectKey: string
    lastFileSize: number
    lastTargetHint: string
    s3Enabled: boolean
    sourceDatabase: string
    createdAt: string
    updatedAt: string
}

export interface GetDbBackupCfgRes {
    cfg: DbBackupCfg | null
}

export interface SaveDbBackupCfgReq {
    id?: number
    enabled: boolean
    retainDays: number
}

export interface SaveDbBackupCfgRes {
    success: boolean
    id: string
}

export interface RunDbBackupNowRes {
    success: boolean
    objectKey: string
    fileSize: number
    message: string
}

export interface DbBackupFileItem {
    objectKey: string
    fileName: string
    size: number
    lastModified: string
}

export interface ListDbBackupFilesRes {
    list: DbBackupFileItem[]
}

export interface RestoreDbBackupReq {
    objectKey: string
    targetDatabase: string
}

export interface RestoreDbBackupRes {
    success: boolean
    message: string
}

export interface DataSyncCfg {
    id: string
    targetApiBase: string
    token: string
    createdAt: string
    updatedAt: string
}

export interface GetDataSyncCfgRes {
    cfg: DataSyncCfg | null
}

export interface SaveDataSyncCfgReq {
    id?: number
    targetApiBase: string
    token: string
}

export interface SaveDataSyncCfgRes {
    success: boolean
    id: string
}

export interface SyncVipCfgReq {
    ids: number[]
}

export interface SyncVipCfgRes {
    success: boolean
    rowCount: number
    fileCount: number
    message: string
}

export interface SyncActivityMessageReq {
    ids: number[]
}

export interface SyncActivityMessageRes {
    success: boolean
    rowCount: number
    fileCount: number
    message: string
}

export interface SyncIdsReq {
    ids: number[]
}

export interface SyncBatchRes {
    success: boolean
    rowCount: number
    fileCount: number
    message: string
}

export interface SyncFirstRechargeActivityCfgRes {
    success: boolean
    rowCount: number
    fileCount: number
    message: string
}

export interface GamePlatformCfg {
    id: string
    vendorUrl: string
    token: string
    secretKey: string
    iconUrl: string
    requireRechargeForGameList?: boolean
    createdAt: string
    updatedAt: string
}

export interface GetGamePlatformCfgRes {
    cfg: GamePlatformCfg | null
}

export interface SaveGamePlatformCfgReq {
    id?: number
    vendorUrl: string
    token: string
    secretKey: string
    iconUrl?: string
    requireRechargeForGameList?: boolean
}

export interface SaveGamePlatformCfgRes {
    success: boolean
    id: string
}

export interface VendorGame {
    gameCode: string
    name: string
    nameEn: string
    category: string
    cover: string
    platform: string
    onShelf?: boolean
}

export interface VendorGameQuery extends PageQuery {
    gameCode?: string
    gameCodes?: string[]
    name?: string
    platform?: string
    category?: string
}

export interface GameShelfItem {
    id: string
    gameCode: string
    name: string
    nameEn: string
    cover: string
    liveGameName: string
    liveGameCover: string
    liveGameCoverUrl: string
    platform: string
    sort: number
}

export interface UpdateGameShelfReq {
    gameCode: string
    liveGameName?: string
    liveGameCover?: string
    sort?: number
}

export interface UpdateGameShelfRes {
    success: boolean
}

export interface GetMultiplayerConfigUrlReq {
    gameCode: string
    platform?: string
}

export interface GetMultiplayerConfigUrlRes {
    configUrl: string
    expireInMs: number
}

export interface CMSGameStartLinkReq {
    userId: string
    gameCode: string
    platform?: string
}

export interface CMSGameStartLinkRes {
    link: string
}

export interface GameShelfQuery extends PageQuery {
    gameCode?: string
    gameCodes?: string[]
    name?: string
    platform?: string
}

export interface BatchAddGameShelfItem {
    gameCode: string
    platform: string
}

export interface BatchAddGameShelfReq {
    items: BatchAddGameShelfItem[]
}

export interface BatchAddGameShelfRes {
    success: boolean
    successCount: number
    skipCount: number
}

export interface BatchDeleteGameShelfReq {
    gameCodes: string[]
}

export interface BatchDeleteGameShelfRes {
    success: boolean
    successCount: number
}

export interface DeleteGameShelfReq {
    id?: number
    gameCode?: string
}

export interface DeleteGameShelfRes {
    success: boolean
}

export interface AddGameShelfReq {
    gameCode: string
    platform: string
}

export interface AddGameShelfRes {
    success: boolean
    id: string
}

export interface ReloadVendorGameCacheRes {
    success: boolean
    count: number
    running: boolean
    started: boolean
    errorMessage: string
}

export interface ReloadVendorGameCacheReq {
    statusOnly?: boolean
}

export interface UploadResourceCfg {
    id: string
    resourceDomain: string
    storagePath?: string
    cmsExportTtlMinutes?: number
    appImageMaxSizeMB: number
    imageModerationEnabled: boolean
    imageModerationAccessKeyId: string
    imageModerationAccessKeySecret: string
    imageModerationRegionId: string
    imageModerationEndpoint: string
    imageModerationService: string
    s3Enabled?: boolean
    s3PublicDomain?: string
    s3Endpoint?: string
    s3Bucket?: string
    s3AccessKeyId?: string
    s3SecretAccessKey?: string
    s3KeyPrefix?: string
    createdAt: string
    updatedAt: string
}

export interface GetUploadResourceCfgRes {
    cfg: UploadResourceCfg | null
}

export interface SaveUploadResourceCfgReq {
    id?: number
    resourceDomain: string
    storagePath: string
    cmsExportTtlMinutes: number
    appImageMaxSizeMB: number
    imageModerationEnabled: boolean
    imageModerationAccessKeyId: string
    imageModerationAccessKeySecret: string
    imageModerationRegionId: string
    imageModerationEndpoint: string
    imageModerationService: string
    s3Enabled?: boolean
    s3PublicDomain?: string
    s3Endpoint?: string
    s3Bucket?: string
    s3AccessKeyId?: string
    s3SecretAccessKey?: string
    s3KeyPrefix?: string
}

export interface SaveUploadResourceCfgRes {
    success: boolean
    id: string
}

export interface SyncLocalToS3Status {
    running: boolean
    root?: string
    keyPrefix?: string
    startedAt?: string
    finishedAt?: string
    total: number
    done: number
    success: number
    failed: number
    skipped: number
    lastKey?: string
    lastError?: string
}

export interface SyncLocalStorageToS3Res extends SyncLocalToS3Status {
    started: boolean
    alreadyRunning: boolean
    message?: string
}

export interface GetSyncLocalStorageToS3StatusRes extends SyncLocalToS3Status {}

// 充值订单
export interface RechargeOrder {
    id: string
    userId: string
    nickname: string
    cfgId: string
    price: number
    payAmount?: number
    currency: string
    gold: number
    status: number
    source: number
    payChannel: number
    thirdOrderId: string
    remark: string
    operatorId: string
    createdAt: number
    paidAt: number
}

export interface RechargeOrderQuery extends PageQuery {
    orderId?: string
    userId?: string
    statusFilter?: number
    source?: number
    startTime?: number
    endTime?: number
}

export interface LiveRevenueLogQuery extends PageQuery {
    receiverId?: string
    receiverIds?: string[]
    liveRecordId?: string
    keyword?: string
    revenueType?: number
    startTime?: number
    endTime?: number
}

export interface LiveRevenueLogItem {
    id: string
    revenueType: number
    revenueTypeText?: string
    roomId: string
    liveRecordId: string
    senderId: string
    senderNickname?: string
    receiverId: string
    receiverNickname?: string
    receiverAvatar?: string
    bizId: string
    bizName?: string
    count: number
    unitPrice: number
    totalAmount: number
    luckyGiftRtp?: number
    luckyGiftMultiplier?: number
    luckyGiftPayout?: number
    luckyGiftSettlementAmount?: number
    status?: number
    statusText?: string
    createdAt?: string | null
}

export interface LiveRecordQuery extends PageQuery {
    anchorId?: string
    anchorIds?: string[]
    liveRecordId?: string
    keyword?: string
    startTime?: number
    endTime?: number
}

export interface DailyEffectiveLiveQuery extends PageQuery {
    anchorId?: string
    anchorIds?: string[]
    liveDateStart?: string
    liveDateEnd?: string
    keyword?: string
    settled?: number
}

export interface WeeklyUnsettledLiveQuery extends PageQuery {
    anchorId?: string
    anchorIds?: string[]
    keyword?: string
}

export interface WeeklyUnsettledLiveItem {
    id: string
    roomId: string
    roomNickname?: string
    roomAvatar?: string
    liveDate: string
    weeklyUnsettledTotalIncome: number
    liveDuration: number
    totalIncome: number
}

export interface LiveRecordItem {
    id: string
    anchorId: string
    nickname?: string
    avatar?: string
    startTime?: string | null
    endTime?: string | null
    totalAudience: number
    totalLiveDuration: number
    totalIncome: number
    totalGiftIncome: number
    totalPaidDanmakuIncome: number
    totalVideoCallIncome: number
    totalVideoCallBillingIncome: number
    totalGameBet: number
    totalGiftSender: number
    totalNewFollower: number
    createdAt?: string | null
}

export interface VideoCallLogQuery extends PageQuery {
    keyword?: string
    costFilter?: number
    callerId?: string
    receiverId?: string
    receiverIds?: string[]
    source?: number
    status?: number
    partyId?: string
    startTime?: number
    endTime?: number
}

export interface VideoCallLogItem {
    id: string
    callerId: string
    callerNickname?: string
    callerAvatar?: string
    receiverId: string
    receiverNickname?: string
    receiverIsAnchor?: boolean
    payerId: string
    callType: number
    callTypeText?: string
    source: number
    sourceText?: string
    statusText?: string
    callStartTime?: string | null
    answerTime?: string | null
    callerHeartTime?: string | null
    receiverHeartTime?: string | null
    orderEndTime?: string | null
    callDuration: number
    pricePerMinute: number
    totalCost: number
    billingDuration: number
    chargeTime?: string | null
    createdAt?: string | null
}

export interface CallScreenshotItem {
    id: string
    orderId: string
    anchorId: string
    reporterId: string
    imageUrl: string
    createdAt?: string | null
}

export interface LogPathsConfig {
    serverTime?: string
    logDir: string
    accessPrefix: string
    detailPrefix: string
    errorPrefix: string
    fileExportStaticPrefix?: string
    fileExportAbsDir?: string
    fileExportUrlPrefix: string
    fileExportTtlMinutes?: number
    linuxOnly?: boolean
}

export interface LogQueryExportResult {
    exportId: string
    fileName: string
    fileUrl: string
    total: number
    pageIndex: number
    pageSize: number
}

export interface DetailLogQuery {
    pageIndex?: number
    pageSize?: number
    startDate: string
    endDate: string
    traceId?: string
    reqId?: string
    authId?: string
    url?: string
    keyword?: string
}

/** syndb 刷盘日志明细项 */
export interface SyndbFlushDetailItem {
    table: string
    col: string
    rows: number
    reason: string
    waitMs: number
}

/** syndb 刷盘日志结构化数据 */
export interface SyndbFlushLog {
    reason: string
    sysCpu?: number
    cpuIdle?: number
    idleThreshold?: number
    batchLimit: number
    queues: number
    rows: number
    idleQueues: number
    forceQueues: number
    costMs: number
    details: SyndbFlushDetailItem[]
}

export interface DetailLogItem {
    time: string
    level: string
    traceId: string
    reqId: string
    authId: string
    url: string
    elapsedMs?: number
    message: string
    raw: string
    syndbFlush?: SyndbFlushLog
}

export interface AccessLogQuery {
    pageIndex?: number
    pageSize?: number
    startDate: string
    endDate: string
    traceId?: string
    authId?: string
    url?: string
    ip?: string
    statusCode?: number
    minHandlerMs?: number
    maxHandlerMs?: number
}

export interface AccessLogItem {
    time: string
    traceId: string
    authId?: string
    statusCode: number
    method: string
    url: string
    handlerMs: number
    ip: string
    userAgent: string
    raw: string
}

export interface TraceLogDetail {
    traceId: string
    startDate: string
    endDate: string
    detailLogs: DetailLogItem[]
    accessLogs: AccessLogItem[]
    errorLogs: ErrorLogItem[]
}

export interface ErrorLogQuery {
    pageIndex?: number
    pageSize?: number
    startDate: string
    endDate: string
    traceId?: string
    url?: string
    ip?: string
    statusCode?: number
    keyword?: string
}

export interface ErrorLogItem {
    time: string
    level: string
    traceId: string
    statusCode: number
    method: string
    url: string
    handlerMs: number
    ip: string
    authId?: string
    errorCode: number
    errorMessage: string
    detail: string
    stack: string
    raw: string
}

export interface TopStatItem {
    key: string
    count: number
}

export interface AccessLogStats {
    urlTop: TopStatItem[]
    ipTop: TopStatItem[]
}

export interface AccessTrendPoint {
    time: string
    count: number
}

export interface AccessTrendData {
    intervalMinutes: number
    points: AccessTrendPoint[]
    totalCount: number
    peakTime: string
    peakCount: number
}

export interface AccessTrendQuery {
    startDate: string
    endDate: string
    traceId?: string
    authId?: string
    url?: string
    ip?: string
    statusCode?: number
    minHandlerMs?: number
    maxHandlerMs?: number
    intervalMinutes?: number
}

export type LogQueryJobStatus = 'pending' | 'running' | 'done' | 'failed'

export interface LogQueryJobSubmitResult {
    jobId: string
    queuePosition: number
}

export interface LogQueryJobResult<T = unknown> {
    jobId: string
    queryType: string
    status: LogQueryJobStatus
    queuePosition: number
    errorMessage?: string
    result?: T
}

export type CMSExportJobStatus = 'pending' | 'running' | 'done' | 'failed'

export interface CMSExportJobSubmitResult {
    jobId: string
    queuePosition: number
}

export interface CMSExportJobProgress {
    exportedRows: number
    totalRows: number
}

export interface CMSExportResult {
    exportId: string
    fileName: string
    fileUrl: string
    total: number
    pageIndex?: number
    pageSize?: number
}

export interface CMSExportJobResult {
    jobId: string
    exportType: string
    status: CMSExportJobStatus
    queuePosition: number
    errorMessage?: string
    progress?: CMSExportJobProgress
    result?: CMSExportResult
}

// CMS用户相关类型
export interface CMSUser {
    id: string
    name: string
    pwd: string
    status: number
    admin: boolean
    roleId: string
    roleName: string
    remark: string
    createdAt: string
    updatedAt: string
}

// 随机昵称库
export interface RandomNicknameLangItem {
    lang: number
    langCode: string
    langLabel: string
    count: number
    samples: string[]
}

export interface GetRandomNicknameCfgRes {
    useDB: boolean
    langs: RandomNicknameLangItem[]
}

export interface ImportRandomNicknamesReq {
    lang: number
    content: string
    replace: boolean
}

export interface ImportRandomNicknamesRes {
    imported: number
    total: number
}

export interface ClearRandomNicknamesReq {
    lang: number
}

export interface ClearRandomNicknamesRes {
    success: boolean
    total: number
}
