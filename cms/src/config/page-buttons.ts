/** 页面按钮权限定义：module 存库格式为 PageName 或 PageName:action */

export interface PageButtonDef {
    key: string
    label: string
}

export const PERMISSION_SEP = ':'

export function buttonPermissionKey(page: string, action: string): string {
    return `${page}${PERMISSION_SEP}${action}`
}

export function isButtonPermissionKey(module: string): boolean {
    return module.includes(PERMISSION_SEP)
}

export function getPageFromPermissionKey(module: string): string {
    const idx = module.indexOf(PERMISSION_SEP)
    return idx === -1 ? module : module.slice(0, idx)
}

export const BTN = {
    view: {key: 'view', label: '访问页面'},
    search: {key: 'search', label: '查询'},
    create: {key: 'create', label: '新增'},
    edit: {key: 'edit', label: '编辑'},
    delete: {key: 'delete', label: '删除'},
    save: {key: 'save', label: '保存'},
    export: {key: 'export', label: '导出'},
} as const satisfies Record<string, PageButtonDef>

/** 列表 CRUD 默认按钮 */
export const DEFAULT_CRUD_BUTTONS: PageButtonDef[] = [
    BTN.view,
    BTN.search,
    BTN.create,
    BTN.edit,
    BTN.delete,
]

/** 只读列表（日志/流水） */
export const DEFAULT_READONLY_BUTTONS: PageButtonDef[] = [
    BTN.view,
    BTN.search,
    BTN.export,
]

/** 配置页（无表格 CRUD） */
export const DEFAULT_CONFIG_BUTTONS: PageButtonDef[] = [
    BTN.view,
    BTN.save,
]

/** 仅访问 */
export const DEFAULT_VIEW_BUTTONS: PageButtonDef[] = [BTN.view]

/** 埋点趋势页：访问 + 导出当前 Tab 已加载数据 */
export const TRACKING_TREND_PAGE_BUTTONS: PageButtonDef[] = [BTN.view, BTN.export]

const READONLY_PAGES = new Set([
    'GoldCurrencyLogList',
    'DiamondCurrencyLogList',
    'LiveRevenueLogList',
    'AnchorIncomeSettlementLogList',
    'GuildIncomeSettlementLogList',
    'GuildPayoutDetailList',
    'PlatformAnchorPayoutDetailList',
    'CoinMerchantPayoutDetailList',
    'CoinMerchantGuildIncomeSettlementLogList',
    'LiveRecordList',
    'LiveDailyEffectiveLiveList',
    'VideoCallLogList',
    'GameWinLogListManagement',
    'GameBetLogListManagement',
    'ResourceMonitor',
    'ProcessDownLogListManagement',
    'SimulatorBlacklistLogListManagement',
    'UserFeedbackRecordManagement',
    'UserReportRecordManagement',
    'ServerLogExplorer',
    'ShortVideoWatchManagement',
])

/** 只读列表但不含导出 */
const READONLY_NO_EXPORT_PAGES = new Set([
    'ServerLogExplorer',
    'GuildPayoutDetailList',
    'PlatformAnchorPayoutDetailList',
    'CoinMerchantPayoutDetailList',
    'CoinMerchantGuildIncomeSettlementLogList',
    'PromotionChannelDailyStatManagement',
    'PromotionInviteLogListManagement',
    'SimulatorBlacklistLogListManagement',
])

const CONFIG_PAGES = new Set([
    'AppTokenConfig',
    'AccountCfgManagement',
    'AppVersionCfgManagement',
    'SimulatorCpuKeywordManagement',
    'DeviceRegisterRiskCfgManagement',
    'UserWithdrawCfgManagement',
    'ServerRuntimeCfgManagement',
    'PreloadCfgManagement',
    'TextModerationCfgManagement',
    'PrivacyPolicyCfgManagement',
    'SofiePrivacyPolicyCfgManagement',
    'AuditCodeCfgManagement',
    'GooglePlayCfgManagement',
    'FirebaseCfgManagement',
    'AppsFlyerCfgManagement',
    'FirebasePushCfgManagement',
    'GameActivityCfgManagement',
    'MetaPixelCfgManagement',
    'AttributionReportCfgManagement',
    'HaiPayCfgManagement',
    'CfEmailCfgManagement',
    'CdnCachePurgeCfgManagement',
    'DbBackupCfgManagement',
    'UploadResourceCfgManagement',
    'CMSDomainMappingManagement',
    'ExtraDomainMappingManagement',
    'HostTlsMappingManagement',
    'DataSyncCfgManagement',
    'AgoraCfgManagement',
    'LiveCfgManagement',
    'LiveOneToOneCfgManagement',
    'RandomNicknameManagement',
    'CustomerServiceCfgManagement',
    'AudienceOnlineAnchorGreetManagement',
    'WalletExchangeCfgManagement',
    'ShortVideoCfgManagement',
    'GamePlatformCfgManagement',
    'FirstRechargeActivityManagement',
    'InviteRechargeRewardManagement',
    'PromotionShareAppDownloadCfgManagement',
    'PromotionSofieShareAppDownloadCfgManagement',
    'PromotionLiveRoomShareCfgManagement',
])

/** 各页面自定义按钮（未列出的页面按类型使用默认集） */
export const PAGE_BUTTON_OVERRIDES: Record<string, PageButtonDef[]> = {
    ExtraDomainMappingManagement: [
        BTN.view,
        BTN.save,
        BTN.delete,
    ],
    HostTlsMappingManagement: [
        BTN.view,
        BTN.save,
        BTN.delete,
    ],
    WalletExchangeCfgManagement: [
        BTN.view,
        {key: 'save', label: '保存金币兑换配置'},
        {key: 'viewEffectiveLive', label: '查询有效直播时长配置'},
        {key: 'saveEffectiveLive', label: '保存有效直播时长配置'},
        {key: 'viewPlatformAnchorSettlement', label: '查询平台主播结算配置'},
        {key: 'savePlatformAnchorSettlement', label: '保存平台主播结算配置'},
        {key: 'viewLuckyGiftSettlement', label: '查询幸运礼物结算配置'},
        {key: 'saveLuckyGiftSettlement', label: '保存幸运礼物结算配置'},
    ],
	AnchorIncomeSettlementLogList: [
		BTN.view,
		BTN.search,
		BTN.export,
	],
	PlatformAnchorPayoutList: [
		BTN.view,
		BTN.search,
		BTN.export,
		{key: 'batchApprove', label: '批量审核'},
		{key: 'batchTransfer', label: '批量代付'},
		{key: 'transferInfo', label: '编辑收款信息'},
	],
    AnchorSalarySocialShareCfgManagement: [
        ...DEFAULT_CRUD_BUTTONS,
        {key: 'sync', label: '同步数据'},
    ],
    AnchorNoSalaryShareCfgManagement: [
        ...DEFAULT_CRUD_BUTTONS,
        {key: 'sync', label: '同步数据'},
    ],
    AnchorSalaryGameShareCfgManagement: [
        ...DEFAULT_CRUD_BUTTONS,
        {key: 'sync', label: '同步数据'},
    ],
    AnchorNoSalaryGameShareCfgManagement: [
        ...DEFAULT_CRUD_BUTTONS,
        {key: 'sync', label: '同步数据'},
    ],
    StaticCacheCfgManagement: [...DEFAULT_CRUD_BUTTONS],
    DbBackupCfgManagement: [
        BTN.view,
        BTN.save,
        {key: 'runNow', label: '立即备份'},
        {key: 'list', label: '备份列表'},
        {key: 'restore', label: '还原'},
    ],
    UploadResourceCfgManagement: [
        BTN.view,
        BTN.save,
        {key: 'syncLocalToS3', label: '本地刷到云桶'},
    ],
    CfEmailCfgManagement: [
        BTN.view,
        BTN.save,
        {key: 'sync', label: '同步数据'},
        {key: 'sendTest', label: '发送测试验证码'},
    ],
    CdnCachePurgeCfgManagement: [
        BTN.view,
        BTN.save,
        {key: 'verifyToken', label: '校验 Token'},
    ],
    SofiePrivacyPolicyCfgManagement: [
        BTN.view,
        BTN.save,
        {key: 'sync', label: '同步数据'},
    ],
    GooglePlayCfgManagement: [
        BTN.view,
        BTN.save,
        {key: 'sync', label: '同步数据'},
    ],
    Dashboard: [
        BTN.view,
        {key: 'basicDataReset', label: '重置基础数据统计'},
        BTN.export,
    ],
    TrackingHotLiveRoomJoinManagement: TRACKING_TREND_PAGE_BUTTONS,
    TrackingCall1v1InitiateManagement: TRACKING_TREND_PAGE_BUTTONS,
    TrackingMiniGameRoundStartManagement: TRACKING_TREND_PAGE_BUTTONS,
    TrackingShortVideoManagement: TRACKING_TREND_PAGE_BUTTONS,
    TrackingVoiceChatRoomManagement: TRACKING_TREND_PAGE_BUTTONS,
    TrackingRechargeManagement: TRACKING_TREND_PAGE_BUTTONS,
    TrackingGoogleRechargeManagement: TRACKING_TREND_PAGE_BUTTONS,
    TrackingDownloadManagement: TRACKING_TREND_PAGE_BUTTONS,
    TrackingEmailAccountManagement: TRACKING_TREND_PAGE_BUTTONS,
    UserList: [
        BTN.view,
        BTN.search,
        BTN.export,
        {key: 'viewDetail', label: '查看详情'},
        {key: 'viewAnchorDetail', label: '查看主播详情'},
        {key: 'setAnchor', label: '设为主播'},
        {key: 'setSeniorAnchor', label: '设为高级主播'},
        {key: 'goldAdd', label: '加金币'},
        {key: 'goldSub', label: '减金币'},
        {key: 'goldReset', label: '重置金币'},
        {key: 'diamondAdd', label: '加钻石'},
        {key: 'diamondSub', label: '减钻石'},
        {key: 'diamondReset', label: '重置钻石'},
        {key: 'ban', label: '封号/解封'},
        {key: 'rankOff', label: '下榜'},
        {key: 'rankOn', label: '上榜'},
        {key: 'rechargeWhitelistOn', label: '加入充值白名单'},
        {key: 'rechargeWhitelistOff', label: '移出充值白名单'},
        {key: 'appWhitelistOn', label: '标记为App白名单'},
        {key: 'cancel', label: '注销/取消注销'},
        {key: 'setUserType', label: '修改用户类型'},
        {key: 'setCoinMerchantUserType', label: '设为经销商'},
        {key: 'uploadAvatar', label: '上传头像'},
        {key: 'setAnchorType', label: '设置主播类型'},
        {key: 'openGame', label: '打开游戏'},
        {key: 'channelRechargeTest', label: '第三方充值测试'},
    ],
    UserDetail: [
        BTN.view,
        {key: 'rechargeOrderList', label: '查看充值订单'},
        {key: 'inviteeList', label: '查看邀请列表'},
        {key: 'goldLog', label: '查看金币流水(合并表)'},
        {key: 'exportGoldLog', label: '导出金币流水'},
        {key: 'diamondLog', label: '查看钻石流水(合并表)'},
        {key: 'exportDiamondLog', label: '导出钻石流水'},
        {key: 'gameBetLog', label: '查看游戏消费记录(二级页)'},
        {key: 'exportGameBetLog', label: '导出游戏消费记录'},
        {key: 'gameWinLog', label: '查看游戏奖励记录(二级页)'},
        {key: 'exportGameWinLog', label: '导出游戏奖励记录'},
        {key: 'shortVideo', label: '查看短视频作品(二级页)'},
        {key: 'shortVideoWatch', label: '查看短视频观看记录(二级页)'},
        {key: 'shortVideoPurchase', label: '查看短视频购买记录(二级页)'},
        {key: 'shortVideoAuthorSettlementLog', label: '查看短视频作者结算日志(二级页)'},
        {key: 'exportShortVideoAuthorSettlementLog', label: '导出短视频作者结算日志'},
    ],
    AnchorListManagement: [BTN.view, BTN.search, BTN.edit, {key: 'viewDetail', label: '查看详情'}, {key: 'viewUserDetail', label: '查看用户详情'}, {key: 'viewGuildDetail', label: '查看工会详情'}, {key: 'offShelf', label: '下架'}, {key: 'onShelf', label: '上架'}, {key: 'batchOffShelf', label: '批量下架'}, {key: 'batchOnShelf', label: '批量上架'}, {key: 'batchOffShelfShowcase', label: '批量下架秀场'}, {key: 'batchOnShelfShowcase', label: '批量上架秀场'}, {key: 'uploadRoomCover', label: '上传直播间封面'}],
    GuildAnchorListManagement: [BTN.view, BTN.search, BTN.edit, {key: 'viewDetail', label: '查看详情'}, {key: 'viewUserDetail', label: '查看用户详情'}, {key: 'viewGuildDetail', label: '查看工会详情'}, {key: 'offShelf', label: '下架'}, {key: 'offShelfAutoRestore', label: '定时恢复下架'}, {key: 'onShelf', label: '上架'}, {key: 'batchOffShelf', label: '批量下架'}, {key: 'batchOnShelf', label: '批量上架'}, {key: 'batchOffShelfShowcase', label: '批量下架秀场'}, {key: 'batchOnShelfShowcase', label: '批量上架秀场'}, {key: 'uploadRoomCover', label: '上传直播间封面'}],
    PlatformAnchorList: [
        BTN.view,
        BTN.search,
        {key: 'viewDetail', label: '查看详情'},
        {key: 'viewUserDetail', label: '查看用户详情'},
        {key: 'offShelf', label: '下架'},
        {key: 'ban', label: '封禁主播'},
        {key: 'unban', label: '解封主播'},
        {key: 'setAnchorType', label: '设置主播类型'},
        {key: 'transferInfo', label: '编辑转账信息'},
        {key: 'batchImportSalaryAnchor', label: '批量导入有底薪主播'},
        {key: 'batchImmediateSettlement', label: '批量立即结算'},
        {key: 'batchResetUnsettledIncome', label: '批量重置未结算收益'},
    ],
    LiveRoomRecycleBinManagement: [BTN.view, BTN.search, {key: 'onShelf', label: '上架'}],
    OneToOneRoomManagement: [BTN.view, BTN.search, BTN.create, BTN.edit, {key: 'onShelf', label: '上架'}, {key: 'offShelf', label: '下架'}, {key: 'offShelfAutoRestore', label: '定时恢复下架'}],
    BotAnchorManagement: [
        BTN.view,
        BTN.search,
        BTN.create,
        BTN.edit,
        BTN.delete,
        {key: 'startLive', label: '开播'},
        {key: 'stopLive', label: '下播'},
        {key: 'batchStartLive', label: '批量开播'},
        {key: 'batchStopLive', label: '批量下播'},
        {key: 'batchDisable', label: '批量停用'},
    ],
    CoinMerchantManagement: [
        BTN.view,
        BTN.search,
        BTN.create,
        {key: 'resetPassword', label: '重置密码'},
        {key: 'cancel', label: '注销'},
    ],
    CoinMerchantGuildListManagement: [
        BTN.view,
        BTN.search,
        BTN.create,
        BTN.edit,
        {key: 'offShelf', label: '下架'},
        {key: 'viewMembers', label: '查看成员'},
        {key: 'viewUserDetail', label: '查看用户详情'},
        {key: 'viewAnchorSettlementLogs', label: '查看名下主播结算流水'},
        {key: 'ban', label: '封禁主播'},
        {key: 'unban', label: '解封主播'},
        {key: 'exitGuild', label: '退出工会'},
        {key: 'setAnchorType', label: '设置主播类型'},
        {key: 'joinGuildAnchor', label: '加入工会'},
        {key: 'batchSetAnchor', label: '导入普通主播'},
        {key: 'batchSetSeniorAnchor', label: '导入高级主播'},
        {key: 'batchImmediateSettlement', label: '批量立即结算'},
        {key: 'transferInfo', label: '转账信息'},
    ],
    RoleManagement: [
        BTN.view,
        BTN.search,
        BTN.create,
        BTN.edit,
        BTN.delete,
        {key: 'permission', label: '权限配置'},
    ],
    CMSUserManagement: [...DEFAULT_CRUD_BUTTONS],
    ModuleList: [BTN.view, BTN.save],
    BanUser: [BTN.view, BTN.save],
    GuildMembers: DEFAULT_VIEW_BUTTONS,
    GuildAnchorImportResult: DEFAULT_VIEW_BUTTONS,
    GuildProfileMembers: DEFAULT_VIEW_BUTTONS,
    GuildProfileAnchorDailyLive: [BTN.view, BTN.search, BTN.export],
    AnchorLiveRecordDetail: [BTN.view, BTN.search],
    AnchorCallScreenshot: [BTN.view],
    PreloadCfgManagement: DEFAULT_CONFIG_BUTTONS,
    GiftManagement: [
        BTN.view,
        BTN.create,
        BTN.edit,
        BTN.delete,
        {key: 'sort', label: '排序'},
        {key: 'sync', label: '同步数据'},
        {key: 'syncAssets', label: '同步图标&动画'},
    ],
    LuckyGiftMultiplierCfgManagement: DEFAULT_CONFIG_BUTTONS,
    LuckyGiftPoolCfgManagement: DEFAULT_CONFIG_BUTTONS,
    LuckyGiftPoolPendingBalanceList: [BTN.view, BTN.search],
    GuildManagement: [
        BTN.view,
        BTN.search,
        BTN.create,
        BTN.edit,
        {key: 'offShelf', label: '下架'},
        {key: 'viewMembers', label: '查看成员'},
        {key: 'viewDetail', label: '查看详情'},
        {key: 'viewUserDetail', label: '查看用户详情'},
        {key: 'viewAnchorSettlementLogs', label: '查看名下主播结算流水'},
        {key: 'ban', label: '封禁主播'},
        {key: 'unban', label: '解封主播'},
        {key: 'exitGuild', label: '退出工会'},
        {key: 'setAnchorType', label: '设置主播类型'},
        {key: 'batchOffShelf', label: '批量下架'},
        {key: 'batchOnShelf', label: '批量上架'},
        {key: 'joinGuildAnchor', label: '加入工会'},
        {key: 'batchSetAnchor', label: '导入普通主播'},
        {key: 'batchSetSeniorAnchor', label: '导入高级主播'},
        {key: 'batchImportSalaryAnchor', label: '批量导入有底薪主播'},
        {key: 'batchImmediateSettlement', label: '批量立即结算'},
        {key: 'batchResetUnsettledIncome', label: '批量重置未结算'},
        {key: 'transferInfo', label: '转账信息'},
    ],
    GuildTransferManagement: [
        BTN.view,
        BTN.search,
        {key: 'viewDetail', label: '查看结算详情'},
        {key: 'batchApprove', label: '批量审核'},
        {key: 'reopenApproval', label: '退回审核中'},
        {key: 'copyPayout', label: '复制代付订单'},
        {key: 'editReceivable', label: '修改可收金额'},
        {key: 'batchTransfer', label: '批量转账'},
        {key: 'viewGuildDetail', label: '查看工会详情'},
        {key: 'transferInfo', label: '编辑转账信息'},
    ],
    CoinMerchantGuildTransferManagement: [
        BTN.view,
        BTN.search,
        {key: 'viewDetail', label: '查看结算详情'},
        {key: 'batchApprove', label: '批量审核'},
        {key: 'reopenApproval', label: '退回审核中'},
        {key: 'copyPayout', label: '复制代付订单'},
        {key: 'editReceivable', label: '修改可收金额'},
        {key: 'batchTransfer', label: '批量转账'},
        {key: 'viewGuildDetail', label: '查看工会详情'},
        {key: 'transferInfo', label: '编辑转账信息'},
    ],
    AnchorDetail: [
        BTN.view,
        {key: 'viewGuildDetail', label: '查看工会详情'},
        {key: 'dailyEffectiveLive', label: '查看每日流水'},
        {key: 'exportDailyEffectiveLive', label: '导出每日流水'},
        {key: 'liveRecord', label: '查看直播记录'},
        {key: 'exportLiveRecord', label: '导出直播记录'},
        {key: 'oneToOneVideoCall', label: '查看1v1视频通话'},
        {key: 'exportOneToOneVideoCall', label: '导出1v1视频通话'},
        {key: 'viewCallScreenshot', label: '查看通话截屏'},
        {key: 'liveRecordRevenue', label: '查看直播记录收益流水'},
        {key: 'settlementLog', label: '查看结算流水'},
        {key: 'exportSettlementLog', label: '导出结算流水'},
        {key: 'shortVideo', label: '查看短视频'},
    ],
    GuildDetail: [
        BTN.view,
        {key: 'viewUserDetail', label: '查看用户详情'},
        {key: 'dailyEffectiveLive', label: '查看工会每日流水'},
        {key: 'exportDailyEffectiveLive', label: '导出工会每日流水'},
        {key: 'incomeArchive', label: '查看下架归档'},
        {key: 'settlementLog', label: '查看结算流水'},
        {key: 'exportSettlementLog', label: '导出结算流水'},
        {key: 'anchorSettlementLog', label: '查看名下主播结算流水'},
        {key: 'exportAnchorSettlementLog', label: '导出名下主播结算流水'},
        {key: 'anchorDailyEffectiveLive', label: '查看名下主播每日流水'},
        {key: 'exportAnchorDailyEffectiveLive', label: '导出名下主播每日流水'},
    ],
    GuildRecycleBinManagement: [BTN.view, BTN.search, {key: 'onShelf', label: '上架'}],
    GuildCMSUserManagement: [BTN.view, BTN.search, BTN.create, {key: 'resetPassword', label: '重设密码'}],
    GuildVisibilityManagement: [BTN.view, BTN.search, {key: 'listGuilds', label: '全部上架工会'}, {key: 'grant', label: '批量授权'}, {key: 'revoke', label: '批量撤销'}],
    PlatformAnchorVisibilityManagement: [BTN.view, BTN.search, {key: 'listAnchors', label: '全部平台主播'}, {key: 'grant', label: '批量授权'}, {key: 'revoke', label: '批量撤销'}],
    GuildAnchorDailyLiveManagement: [BTN.view, BTN.search, BTN.export],
    GuildProfileManagement: [
        ...DEFAULT_VIEW_BUTTONS,
        {key: 'viewUserDetail', label: '查看用户详情'},
        {key: 'viewAnchors', label: '查询名下主播'},
        {key: 'dailyEffectiveLive', label: '查看每日流水'},
        {key: 'viewDetail', label: '查看详情'},
    ],
    BannerManagement: [
        ...DEFAULT_CRUD_BUTTONS,
        {key: 'sort', label: '排序'},
        {key: 'toggle', label: '上下架'},
        {key: 'sync', label: '同步数据'},
    ],
    ActivityMessageManagement: [
        ...DEFAULT_CRUD_BUTTONS,
        {key: 'publish', label: '发布'},
        {key: 'sync', label: '同步数据'},
    ],
    GameVendorGameListManagement: [
        BTN.view,
        BTN.search,
        BTN.edit,
        {key: 'shelf', label: '上下架'},
        {key: 'sync', label: '同步厂商'},
    ],
    GameShelfListManagement: [
        BTN.view,
        BTN.search,
        BTN.edit,
        {key: 'shelf', label: '下架'},
        {key: 'vendorConfig', label: '第三方配置'},
        {key: 'startGame', label: '打开游戏'},
    ],
    GameWinPushMockManagement: [BTN.view, {key: 'push', label: '推送'}],
    VipCfgManagement: [
        ...DEFAULT_CRUD_BUTTONS,
        {key: 'sync', label: '同步数据'},
        {key: 'syncAssets', label: '同步图标&动画'},
    ],
    RechargeCfgManagement: [
        ...DEFAULT_CRUD_BUTTONS,
        {key: 'onShelf', label: '上架'},
        {key: 'offShelf', label: '下架'},
        {key: 'sync', label: '同步数据'},
    ],
    CoinMerchantRechargeCfgManagement: [...DEFAULT_CRUD_BUTTONS],
    UserWithdrawTierListManagement: [...DEFAULT_CRUD_BUTTONS],
    VoiceChatMicSeatTierManagement: [...DEFAULT_CRUD_BUTTONS, {key: 'sync', label: '同步数据'}],
    AnchorVideoPriceTierManagement: [
        ...DEFAULT_CRUD_BUTTONS,
        {key: 'onShelf', label: '上架'},
        {key: 'offShelf', label: '下架'},
    ],
    UserWithdrawPayoutCountryCfgManagement: [
        BTN.view,
        BTN.edit,
    ],
    RechargeOrderList: [
        BTN.view,
        BTN.search,
        BTN.export,
        {key: 'viewUserDetail', label: '查看用户详情'},
        {key: 'manualCreateOrder', label: '人工创建订单'},
        {key: 'manualRecharge', label: '人工补单'},
        {key: 'createOrderByRechargeCfg', label: '按档位创建订单'},
    ],
    LiveRecordList: [
        BTN.view,
        BTN.search,
        BTN.export,
        {key: 'viewUserDetail', label: '查看用户详情'},
    ],
    LiveDailyEffectiveLiveList: [
        BTN.view,
        BTN.search,
        BTN.export,
        {key: 'exportByGuild', label: '按工会导出'},
    ],
    LiveRevenueLogList: [
        BTN.view,
        BTN.search,
        BTN.export,
        {key: 'viewUserDetail', label: '查看用户详情'},
    ],
    VideoCallLogList: [
        BTN.view,
        BTN.search,
        BTN.export,
        {key: 'viewUserDetail', label: '查看用户详情'},
        {key: 'viewAnchorDetail', label: '查看主播详情'},
    ],
    GoldCurrencyLogList: [
        BTN.view,
        BTN.search,
        BTN.export,
        {key: 'viewUserDetail', label: '查看用户详情'},
    ],
    DiamondCurrencyLogList: [
        BTN.view,
        BTN.search,
        BTN.export,
        {key: 'viewUserDetail', label: '查看用户详情'},
    ],
    CoinMerchantTransferLogList: [
        BTN.view,
        BTN.search,
        {key: 'viewUserDetail', label: '查看用户详情'},
    ],
    UserWithdrawLogList: [
        BTN.view,
        BTN.search,
        {key: 'viewUserDetail', label: '查看用户详情'},
        {key: 'batchApprove', label: '批量通过'},
        {key: 'batchReject', label: '批量拒绝'},
        {key: 'batchRevokeApprove', label: '驳回到待审'},
        {key: 'batchSubmitPayout', label: '提交代付'},
    ],
    GameBetLogListManagement: [
        BTN.view,
        BTN.search,
        BTN.export,
        {key: 'viewUserDetail', label: '查看用户详情'},
    ],
    GameWinLogListManagement: [
        BTN.view,
        BTN.search,
        BTN.export,
        {key: 'viewUserDetail', label: '查看用户详情'},
    ],
    FirstRechargeActivityManagement: [
        BTN.view,
        BTN.save,
        {key: 'sync', label: '同步数据'},
    ],
    InviteRechargeRewardManagement: [
        BTN.view,
        BTN.save,
    ],
    H5LiveDeployManagement: [
        BTN.view,
        BTN.save,
        {key: 'deploy', label: '上传部署'},
    ],
    ChannelDownloadLandingDeployManagement: [
        BTN.view,
        BTN.save,
        {key: 'deploy', label: '上传部署'},
    ],
    ShareActivityDeployManagement: [
        BTN.view,
        BTN.save,
        {key: 'deploy', label: '上传部署'},
    ],
    CoinMerchantDeployManagement: [
        BTN.view,
        BTN.save,
        {key: 'deploy', label: '上传部署'},
    ],
    CountryFlagDeployManagement: [
        BTN.view,
        {key: 'deploy', label: '上传发布'},
    ],
    ThirdPayDeployManagement: [
        BTN.view,
        BTN.save,
        {key: 'deploy', label: '上传部署'},
    ],
    UserWithdrawDeployManagement: [
        BTN.view,
        BTN.save,
        {key: 'deploy', label: '上传部署'},
    ],
    GuildLeaderDeployManagement: [
        BTN.view,
        BTN.save,
        {key: 'deploy', label: '上传部署'},
    ],
    OfficialSiteDeployManagement: [
        BTN.view,
        BTN.save,
        {key: 'deploy', label: '上传部署'},
    ],
    ThirdPayOfficialSiteDeployManagement: [
        BTN.view,
        BTN.save,
        {key: 'deploy', label: '上传部署'},
    ],
    SofieOfficialSiteDeployManagement: [
        BTN.view,
        BTN.save,
        {key: 'deploy', label: '上传部署'},
    ],
    ThirdPartyPageRedirectDeployManagement: [
        BTN.view,
        BTN.save,
        {key: 'deploy', label: '上传部署'},
    ],
    ApkPromotionChannelListManagement: [
        BTN.view,
        BTN.search,
        BTN.create,
        BTN.edit,
        BTN.delete,
        {key: 'uploadApk', label: '上传APK'},
    ],
    PromotionChannelUrlListManagement: [
        BTN.view,
        BTN.search,
        BTN.create,
        BTN.edit,
        BTN.delete,
        {key: 'uploadApk', label: '上传APK'},
    ],
    AuditCodeCfgManagement: [
        BTN.view,
        {key: 'generate', label: '生成'},
    ],
    PaymentCountryCfgManagement: [
        BTN.view,
        BTN.edit,
    ],
    CoinMerchantPaymentCountryCfgManagement: [
        BTN.view,
        BTN.edit,
    ],
}

/** 页面是否配置了多个按钮（需按按钮粒度授权，页面级 module 不再代表全部按钮） */
export function pageHasGranularButtons(pageName: string, metaButtons?: PageButtonDef[]): boolean {
    return getPageButtons(pageName, metaButtons).length > 1
}

export function getPageButtons(pageName: string, metaButtons?: PageButtonDef[]): PageButtonDef[] {
    if (metaButtons?.length) {
        return metaButtons
    }
    if (PAGE_BUTTON_OVERRIDES[pageName]) {
        return PAGE_BUTTON_OVERRIDES[pageName]
    }
    if (READONLY_PAGES.has(pageName)) {
        if (READONLY_NO_EXPORT_PAGES.has(pageName)) {
            return [BTN.view, BTN.search]
        }
        return DEFAULT_READONLY_BUTTONS
    }
    if (CONFIG_PAGES.has(pageName)) {
        return DEFAULT_CONFIG_BUTTONS
    }
    return DEFAULT_CRUD_BUTTONS
}
