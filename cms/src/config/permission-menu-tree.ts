import type {RouteRecordRaw} from 'vue-router'
import {layoutRouteGroups} from '@/router/routes'
import {
    buttonPermissionKey,
    getPageButtons,
    type PageButtonDef,
} from './page-buttons'

/** 权限树节点 */
export type PermissionMenuNode =
    | PermissionMenuGroup
    | PermissionPageNode

export interface PermissionMenuGroup {
    kind: 'group'
    id: string
    /** i18n key，如 menu.UserManagement */
    titleKey: string
    children: PermissionMenuNode[]
}

/** 页面权限（按钮可分组；子页挂在 children） */
export interface PermissionPageNode {
    kind: 'page'
    pageName: string
    titleKey?: string
    buttonGroups?: readonly PermissionButtonGroupDef[]
    subPages?: readonly PermissionSubPageDef[]
}

export interface PermissionButtonGroupDef {
    id?: string
    titleKey: string
    buttonKeys: readonly string[]
}

export interface PermissionSubPageDef {
    pageName: string
    titleKey?: string
}

export interface PermissionModuleNode {
    id: string
    name: string
    children?: PermissionModuleNode[]
}

const DASHBOARD_BUTTON_GROUPS: readonly PermissionButtonGroupDef[] = [
    {id: 'access', titleKey: 'pages.moduleList.groupAccess', buttonKeys: ['view']},
    {id: 'dashboardStats', titleKey: 'pages.moduleList.groupDashboardStats', buttonKeys: ['basicDataReset', 'export']},
]

const USER_LIST_BUTTON_GROUPS: readonly PermissionButtonGroupDef[] = [
    {id: 'access', titleKey: 'pages.moduleList.groupAccess', buttonKeys: ['view', 'search']},
    {id: 'navigate', titleKey: 'pages.moduleList.groupNavigate', buttonKeys: ['viewDetail', 'viewAnchorDetail']},
    {id: 'anchor', titleKey: 'pages.moduleList.groupAnchor', buttonKeys: ['setAnchor', 'setSeniorAnchor', 'setAnchorType']},
    {id: 'currency', titleKey: 'pages.moduleList.groupCurrency', buttonKeys: ['goldAdd', 'goldSub', 'goldReset', 'diamondAdd', 'diamondSub', 'diamondReset']},
    {
        id: 'account',
        titleKey: 'pages.moduleList.groupAccount',
        buttonKeys: ['ban', 'rankOff', 'rankOn', 'rechargeWhitelistOn', 'rechargeWhitelistOff', 'appWhitelistOn', 'cancel', 'setUserType', 'setCoinMerchantUserType', 'uploadAvatar'],
    },
]

const GUILD_BUTTON_GROUPS: readonly PermissionButtonGroupDef[] = [
    {
        id: 'list',
        titleKey: 'pages.moduleList.groupGuildList',
        buttonKeys: [
            'view',
            'search',
            'create',
            'edit',
            'offShelf',
            'viewMembers',
            'viewDetail',
            'viewUserDetail',
            'viewAnchorSettlementLogs',
            'joinGuildAnchor',
            'batchSetAnchor',
            'batchSetSeniorAnchor',
            'batchImportSalaryAnchor',
            'batchImmediateSettlement',
            'transferInfo',
        ],
    },
    {
        id: 'members',
        titleKey: 'pages.moduleList.groupGuildMembers',
        buttonKeys: ['viewDetail', 'viewUserDetail', 'ban', 'unban', 'exitGuild', 'setAnchorType', 'batchOffShelf', 'batchOnShelf'],
    },
]

const GUILD_PROFILE_BUTTON_GROUPS: readonly PermissionButtonGroupDef[] = [
    {id: 'access', titleKey: 'pages.moduleList.groupAccess', buttonKeys: ['view']},
    {
        id: 'navigate',
        titleKey: 'pages.moduleList.groupNavigate',
        buttonKeys: ['viewAnchors', 'dailyEffectiveLive', 'viewDetail', 'viewUserDetail'],
    },
]

const GUILD_ANCHOR_DAILY_LIVE_BUTTON_GROUPS: readonly PermissionButtonGroupDef[] = [
    {id: 'access', titleKey: 'pages.moduleList.groupAccess', buttonKeys: ['view', 'search', 'export']},
]

const GUILD_CMS_USER_BUTTON_GROUPS: readonly PermissionButtonGroupDef[] = [
    {id: 'access', titleKey: 'pages.moduleList.groupAccess', buttonKeys: ['view', 'search', 'create', 'resetPassword']},
]

const GUILD_VISIBILITY_BUTTON_GROUPS: readonly PermissionButtonGroupDef[] = [
    {id: 'access', titleKey: 'pages.moduleList.groupAccess', buttonKeys: ['view', 'search', 'grant', 'revoke']},
]

const PLATFORM_ANCHOR_VISIBILITY_BUTTON_GROUPS: readonly PermissionButtonGroupDef[] = [
    {id: 'access', titleKey: 'pages.moduleList.groupAccess', buttonKeys: ['view', 'search', 'grant', 'revoke']},
]

function group(
    id: string,
    titleKey: string,
    children: PermissionMenuNode[],
): PermissionMenuGroup {
    return {kind: 'group', id, titleKey, children}
}

function page(
    pageName: string,
    options?: {
        titleKey?: string
        buttonGroups?: readonly PermissionButtonGroupDef[]
        subPages?: readonly PermissionSubPageDef[]
    },
): PermissionPageNode {
    return {
        kind: 'page',
        pageName,
        titleKey: options?.titleKey,
        buttonGroups: options?.buttonGroups,
        subPages: options?.subPages,
    }
}

/**
 * CMS 权限树（分组对齐侧边栏子菜单 + 子页挂靠父页 + 按钮分组）
 * module 存库格式不变。
 */
export const PERMISSION_MENU_TREE: PermissionMenuNode[] = [
    page('Dashboard', {buttonGroups: DASHBOARD_BUTTON_GROUPS}),
    {
        kind: 'group',
        id: 'tracking',
        titleKey: 'menu.TrackingManagement',
        children: [
            page('TrackingHotLiveRoomJoinManagement'),
            page('TrackingCall1v1InitiateManagement'),
            page('TrackingMiniGameRoundStartManagement'),
            page('TrackingShortVideoManagement'),
            page('TrackingVoiceChatRoomManagement'),
            page('TrackingRechargeManagement'),
            page('TrackingGoogleRechargeManagement'),
            page('TrackingDownloadManagement'),
            page('TrackingEmailAccountManagement'),
        ],
    },
    {
        kind: 'group',
        id: 'user',
        titleKey: 'menu.UserManagement',
        children: [
            page('UserList', {
                buttonGroups: USER_LIST_BUTTON_GROUPS,
                subPages: [{pageName: 'UserDetail'}, {pageName: 'BanUser'}],
            }),
            page('RechargeOrderList'),
            page('RechargeCfgManagement'),
            page('VipCfgManagement'),
            page('SimulatorDeviceWhitelistManagement'),
            page('SimulatorBlacklistLogListManagement'),
            page('GoldCurrencyLogList'),
            page('DiamondCurrencyLogList'),
        ],
    },
    {
        kind: 'group',
        id: 'anchor-guild',
        titleKey: 'menu.AnchorGuildManagement',
        children: [
            page('GuildManagement', {
                buttonGroups: GUILD_BUTTON_GROUPS,
                subPages: [
                    {pageName: 'GuildDetail'},
                    {pageName: 'GuildMembers'},
                    {pageName: 'GuildAnchorImportResult'},
                ],
            }),
            page('GuildAnchorListManagement', {
                subPages: [{pageName: 'AnchorDetail'}, {pageName: 'AnchorLiveRecordDetail'}, {pageName: 'AnchorCallScreenshot'}],
            }),
            page('PlatformAnchorList'),
            page('OneToOneRoomManagement'),
            page('GuildCMSUserManagement', {buttonGroups: GUILD_CMS_USER_BUTTON_GROUPS}),
            page('CustomerServiceCfgManagement'),
            page('AudienceOnlineAnchorGreetManagement'),
            page('LiveRoomRecycleBinManagement'),
            page('GuildRecycleBinManagement'),
        ],
    },
    {
        kind: 'group',
        id: 'log-live',
        titleKey: 'menu.LiveLogGroup',
        children: [
            page('LiveRecordList'),
            page('LiveRevenueLogList'),
            page('LiveDailyEffectiveLiveList'),
            page('LiveWeeklyUnsettledLiveList'),
            page('VideoCallLogList'),
        ],
    },
    {
        kind: 'group',
        id: 'log-settlement',
        titleKey: 'menu.SettlementLogGroup',
        children: [
            page('GuildTransferManagement'),
            page('PlatformAnchorPayoutList'),
            page('GuildIncomeSettlementLogList'),
            page('AnchorIncomeSettlementLogList'),
            page('GuildPayoutDetailList'),
            page('PlatformAnchorPayoutDetailList'),
        ],
    },
    {
        kind: 'group',
        id: 'live',
        titleKey: 'menu.LiveManagement',
        children: [
            page('GiftManagement'),
            page('LuckyGiftPoolCfgManagement'),
            page('LuckyGiftPoolPendingBalanceList'),
            page('AgoraCfgManagement'),
            page('PrivateRoomBillingManagement'),
            page('LiveCfgManagement'),
            page('LiveOneToOneCfgManagement'),
            page('LiveRoomTagManagement'),
            page('VoiceChatMicSeatTierManagement'),
            page('AnchorVideoPriceTierManagement'),
        ],
    },
    {
        kind: 'group',
        id: 'game',
        titleKey: 'menu.GameManagement',
        children: [
            page('GameShelfListManagement', {subPages: [{pageName: 'GameVendorConfig'}]}),
            page('GameWinPushMockManagement'),
            page('GamePlatformCfgManagement'),
            page('GameVendorGameListManagement'),
            page('GameBetLogListManagement'),
            page('GameWinLogListManagement'),
        ],
    },
    {
        kind: 'group',
        id: 'coin-merchant-module',
        titleKey: 'menu.CoinMerchantModule',
        children: [
            page('CoinMerchantManagement'),
            page('CoinMerchantGuildListManagement'),
            page('CoinMerchantRechargeCfgManagement'),
            page('CoinMerchantTransferLogList'),
            page('CoinMerchantGuildTransferManagement'),
            page('CoinMerchantGuildIncomeSettlementLogList'),
            page('CoinMerchantPayoutDetailList'),
        ],
    },
    {
        kind: 'group',
        id: 'shortvideo',
        titleKey: 'menu.ShortVideoGroup',
        children: [
            page('ShortVideoManagement'),
            page('ShortVideoCategoryManagement'),
            page('ShortVideoPriceTierManagement'),
            page('ShortVideoCfgManagement'),
            page('ShortVideoWatchManagement'),
        ],
    },
    {
        kind: 'group',
        id: 'activity',
        titleKey: 'menu.ActivityManagement',
        children: [
            page('BannerManagement'),
            page('ActivityMessageManagement'),
            page('FirstRechargeActivityManagement'),
            page('InviteRechargeRewardManagement'),
        ],
    },
    {
        kind: 'group',
        id: 'promotion',
        titleKey: 'menu.PromotionManagement',
        children: [
            page('PromotionChannelUrlListManagement'),
            page('PromotionChannelDailyStatManagement'),
            page('ApkPromotionChannelListManagement'),
            page('ApkPromotionChannelDailyStatManagement'),
            page('H5AppPromotionDailyStatManagement'),
            page('PromotionInviteLogListManagement'),
            page('PromotionShareAppDownloadCfgManagement'),
            page('PromotionSofieShareAppDownloadCfgManagement'),
            page('PromotionLiveRoomShareCfgManagement'),
        ],
    },
    {
        kind: 'group',
        id: 'withdraw',
        titleKey: 'menu.WithdrawManagement',
        children: [
            page('UserWithdrawLogList', {
                buttonGroups: [
                    {id: 'list', titleKey: 'pages.moduleList.groupAccess', buttonKeys: ['view', 'search', 'viewUserDetail']},
                    {
                        id: 'audit',
                        titleKey: 'pages.userWithdrawLogList.auditGroup',
                        buttonKeys: ['batchApprove', 'batchReject', 'batchRevokeApprove', 'batchSubmitPayout'],
                    },
                ],
            }),
            page('UserWithdrawCfgManagement'),
            page('UserWithdrawTierListManagement'),
            page('UserWithdrawPayoutCountryCfgManagement'),
        ],
    },
    {
        kind: 'group',
        id: 'settlement',
        titleKey: 'menu.OperationSettlementGroup',
        children: [
            page('WalletExchangeCfgManagement'),
            page('PaymentCountryCfgManagement'),
            page('CoinMerchantPaymentCountryCfgManagement'),
            page('AnchorSalarySocialShareCfgManagement'),
            page('AnchorNoSalaryShareCfgManagement'),
            page('AnchorSalaryGameShareCfgManagement'),
            page('AnchorNoSalaryGameShareCfgManagement'),
        ],
    },
    {
        kind: 'group',
        id: 'frontend-module',
        titleKey: 'menu.ConfigDeployGroup',
        children: [
            group('frontend-config', 'menu.FrontendConfigGroup', [
                page('AnchorListManagement', {
                    subPages: [{pageName: 'AnchorDetail'}, {pageName: 'AnchorLiveRecordDetail'}, {pageName: 'AnchorCallScreenshot'}],
                }),
                page('BotAnchorManagement'),
                page('StaticCacheCfgManagement'),
                page('AppPkgManagement'),
                page('AppVersionCfgManagement'),
                page('FirebaseCfgManagement'),
                page('AppsFlyerCfgManagement'),
                page('FirebasePushCfgManagement'),
                page('GameActivityCfgManagement'),
                page('PrivacyPolicyCfgManagement'),
                page('SofiePrivacyPolicyCfgManagement'),
                page('AuditCodeCfgManagement'),
                page('UserFeedbackRecordManagement'),
                page('UserReportRecordManagement'),
            ]),
            group('frontend-deploy', 'menu.FrontendDeployGroup', [
                page('H5LiveDeployManagement'),
                page('ChannelDownloadLandingDeployManagement'),
                page('ShareActivityDeployManagement'),
                page('CoinMerchantDeployManagement'),
                page('ThirdPayDeployManagement'),
                page('UserWithdrawDeployManagement'),
                page('GuildLeaderDeployManagement'),
                page('OfficialSiteDeployManagement'),
                page('ThirdPayOfficialSiteDeployManagement'),
                page('SofieOfficialSiteDeployManagement'),
                page('ThirdPartyPageRedirectDeployManagement'),
            ]),
        ],
    },
    {
        kind: 'group',
        id: 'role',
        titleKey: 'menu.RoleManagementGroup',
        children: [
            page('RoleManagement', {subPages: [{pageName: 'ModuleList', titleKey: 'menu.ModuleList'}]}),
            page('CMSUserManagement'),
            page('GuildVisibilityManagement', {buttonGroups: GUILD_VISIBILITY_BUTTON_GROUPS}),
            page('PlatformAnchorVisibilityManagement', {buttonGroups: PLATFORM_ANCHOR_VISIBILITY_BUTTON_GROUPS}),
        ],
    },
    {
        kind: 'group',
        id: 'config',
        titleKey: 'menu.ConfigManagement',
        children: [
            group('config-basic', 'menu.ConfigBasicGroup', [
                page('RandomNicknameManagement'),
                page('AppTokenConfig'),
                page('AccountCfgManagement'),
                page('AttributionReportCfgManagement'),
                page('ServerRuntimeCfgManagement', {subPages: [{pageName: 'PreloadCfgManagement', titleKey: 'menu.PreloadCfgManagement'}]}),
            ]),
            group('config-security', 'menu.ConfigSecurityGroup', [
                page('SimulatorCpuKeywordManagement'),
                page('DeviceRegisterRiskCfgManagement'),
                page('TextModerationCfgManagement'),
            ]),
            group('config-platform', 'menu.ConfigPlatformGroup', [
                page('GooglePlayCfgManagement'),
                page('MetaPixelCfgManagement'),
                page('HaiPayCfgManagement'),
                page('CfEmailCfgManagement'),
                page('CdnCachePurgeCfgManagement'),
                page('DbBackupCfgManagement'),
                page('UploadResourceCfgManagement'),
                page('CMSDomainMappingManagement'),
                page('ExtraDomainMappingManagement'),
                page('HostTlsMappingManagement'),
                page('CountryFlagDeployManagement'),
                page('DataSyncCfgManagement'),
            ]),
            group('config-ops', 'menu.ConfigOpsGroup', [
                page('ResourceMonitor'),
                page('ProcessDownLogListManagement'),
                page('ServerLogExplorer'),
            ]),
        ],
    },
    {
        kind: 'group',
        id: 'guild-data',
        titleKey: 'menu.OperationGuildDataGroup',
        children: [
            page('GuildProfileManagement', {
                buttonGroups: GUILD_PROFILE_BUTTON_GROUPS,
                subPages: [
                    {pageName: 'GuildProfileMembers'},
                    {pageName: 'GuildProfileAnchorDailyLive'},
                ],
            }),
            page('GuildAnchorDailyLiveManagement', {buttonGroups: GUILD_ANCHOR_DAILY_LIVE_BUTTON_GROUPS}),
        ],
    },
]

const routeMetaByPageName = new Map<string, RouteRecordRaw>()

function collectRoutes(group: RouteRecordRaw) {
    group.children?.forEach(child => {
        if (child.name) {
            routeMetaByPageName.set(String(child.name), child)
        }
    })
}

layoutRouteGroups.forEach(collectRoutes)

function defaultTitleKey(pageName: string): string {
    return `menu.${pageName}`
}

function resolvePageTitle(pageName: string, titleKey: string | undefined, t: (key: string) => string): string {
    const key = titleKey || defaultTitleKey(pageName)
    const translated = t(key)
    if (translated !== key) {
        return translated
    }
    const route = routeMetaByPageName.get(pageName)
    return String(route?.meta?.title || pageName)
}

function buildButtonLeafNodes(
    pageName: string,
    buttons: PageButtonDef[],
): PermissionModuleNode[] {
    return buttons.map(btn => ({
        id: buttonPermissionKey(pageName, btn.key),
        name: btn.label,
    }))
}

function buildButtonGroupNode(
    pageName: string,
    group: PermissionButtonGroupDef,
    index: number,
    allButtons: PageButtonDef[],
    t: (key: string) => string,
): PermissionModuleNode | null {
    const buttons = allButtons.filter(btn => group.buttonKeys.includes(btn.key))
    if (buttons.length === 0) {
        return null
    }
    const groupId = group.id || String(index)
    return {
        id: `module_${pageName}_group_${groupId}`,
        name: t(group.titleKey),
        children: buildButtonLeafNodes(pageName, buttons),
    }
}

function buildPageModuleNode(
    pageName: string,
    t: (key: string) => string,
    options?: {
        titleKey?: string
        buttonGroups?: readonly PermissionButtonGroupDef[]
        subPages?: readonly PermissionSubPageDef[]
    },
): PermissionModuleNode {
    const route = routeMetaByPageName.get(pageName)
    const metaButtons = route?.meta?.buttons as PageButtonDef[] | undefined
    const allButtons = getPageButtons(pageName, metaButtons)

    const groupedKeys = new Set(
        (options?.buttonGroups || []).flatMap(group => group.buttonKeys),
    )
    const ungroupedButtons = options?.buttonGroups?.length
        ? allButtons.filter(btn => !groupedKeys.has(btn.key))
        : allButtons

    const children: PermissionModuleNode[] = []

    if (options?.buttonGroups?.length) {
        options.buttonGroups.forEach((group, index) => {
            const groupNode = buildButtonGroupNode(pageName, group, index, allButtons, t)
            if (groupNode) {
                children.push(groupNode)
            }
        })
        if (ungroupedButtons.length > 0) {
            children.push({
                id: `module_${pageName}_group_other`,
                name: t('pages.moduleList.groupOther'),
                children: buildButtonLeafNodes(pageName, ungroupedButtons),
            })
        }
    } else if (ungroupedButtons.length > 0) {
        children.push(...buildButtonLeafNodes(pageName, ungroupedButtons))
    }

    options?.subPages?.forEach(subPage => {
        children.push(buildPageModuleNode(subPage.pageName, t, {titleKey: subPage.titleKey}))
    })

    return {
        id: pageName,
        name: resolvePageTitle(pageName, options?.titleKey, t),
        children: children.length > 0 ? children : undefined,
    }
}

function buildPermissionMenuNode(node: PermissionMenuNode, t: (key: string) => string): PermissionModuleNode | null {
    if (node.kind === 'group') {
        const children = node.children
            .map(child => buildPermissionMenuNode(child, t))
            .filter((child): child is PermissionModuleNode => child != null)
        if (children.length === 0) {
            return null
        }
        return {
            id: `module_${node.id}`,
            name: t(node.titleKey),
            children,
        }
    }
    return buildPageModuleNode(node.pageName, t, {
        titleKey: node.titleKey,
        buttonGroups: node.buttonGroups,
        subPages: node.subPages,
    })
}

/** 生成权限配置树 */
export function buildPermissionModuleTree(t: (key: string) => string): PermissionModuleNode[] {
    return PERMISSION_MENU_TREE
        .map(node => buildPermissionMenuNode(node, t))
        .filter((node): node is PermissionModuleNode => node != null)
}
