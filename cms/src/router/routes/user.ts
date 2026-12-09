import type {RouteRecordRaw} from 'vue-router'

/** views/user */
export const userRoutes: RouteRecordRaw = {
    path: '/user',
    meta: {title: '用户管理', icon: 'User'},
    redirect: '/user/account/user-list',
    children: [
        {
            path: 'account/user-list',
            name: 'UserList',
            component: () => import('@/views/user/account/user-list.vue'),
            meta: {title: '用户列表'},
        },
        {
            path: 'account/user-detail',
            name: 'UserDetail',
            component: () => import('@/views/user/account/user-detail.vue'),
            meta: {
                title: '用户详情',
                hidden: true,
                parentPermission: ['UserList', 'PlatformAnchorList', 'GuildManagement', 'GuildProfileManagement', 'AnchorListManagement', 'LiveRecordList', 'LiveRevenueLogList', 'CoinMerchantTransferLogList'],
            },
        },
        {
            path: 'anchor/anchor-list',
            name: 'AnchorListManagement',
            component: () => import('@/views/user/anchor/anchor-list.vue'),
            meta: {title: '主播列表'},
        },
        {
            path: 'anchor/live-room-recycle-bin',
            name: 'LiveRoomRecycleBinManagement',
            component: () => import('@/views/user/anchor/live-room-recycle-bin.vue'),
            meta: {title: '主播间回收站'},
        },
        {
            path: 'anchor/one-to-one-room-list',
            name: 'OneToOneRoomManagement',
            component: () => import('@/views/user/anchor/one-to-one-room-list.vue'),
            meta: {title: '1v1房间'},
        },
        {
            path: 'anchor/live-record-detail',
            name: 'AnchorLiveRecordDetail',
            component: () => import('@/views/user/anchor/anchor-live-record-detail.vue'),
            meta: {
                title: '直播记录详情',
                hidden: true,
                parentPermission: ['AnchorDetail'],
            },
        },
        {
            path: 'anchor/call-screenshot',
            name: 'AnchorCallScreenshot',
            component: () => import('@/views/user/anchor/anchor-call-screenshot.vue'),
            meta: {
                title: '通话截屏',
                hidden: true,
                parentPermission: ['AnchorDetail'],
            },
        },
        {
            path: 'anchor/anchor-detail',
            name: 'AnchorDetail',
            component: () => import('@/views/user/anchor/anchor-detail.vue'),
            meta: {
                title: '主播详情',
                hidden: true,
                parentPermission: ['AnchorListManagement', 'GuildAnchorListManagement', 'GuildManagement', 'GuildProfileManagement', 'PlatformAnchorList', 'PlatformAnchorPayoutList', 'UserList', 'LiveRecordList', 'LiveRevenueLogList'],
            },
        },
        {
            path: 'bot-anchor/bot-anchor-list',
            name: 'BotAnchorManagement',
            component: () => import('@/views/user/bot-anchor/bot-anchor-list.vue'),
            meta: {title: '机器人主播'},
        },
        {
            path: 'coin-merchant/coin-merchant-list',
            name: 'CoinMerchantManagement',
            component: () => import('@/views/user/coin-merchant/coin-merchant-list.vue'),
            meta: {title: '经销商列表', parentTitle: '经销商管理'},
        },
        {
            path: 'account/ban-user',
            name: 'BanUser',
            component: () => import('@/views/user/account/ban-user.vue'),
            meta: {title: '封禁用户', hidden: true},
        },
        {
            path: 'recharge-order/recharge-order-list',
            name: 'RechargeOrderList',
            component: () => import('@/views/user/recharge-order/recharge-order-list.vue'),
            meta: {title: '充值订单'},
        },
        {
            path: 'simulator-device-whitelist',
            name: 'SimulatorDeviceWhitelistManagement',
            component: () => import('@/views/user/simulator-device-whitelist-list.vue'),
            meta: {title: '模拟器白名单'},
        },
        {
            path: 'simulator-blacklist-log',
            name: 'SimulatorBlacklistLogListManagement',
            component: () => import('@/views/user/simulator-blacklist-log-list.vue'),
            meta: {title: '模拟器黑名单日志'},
        },
        {
            path: 'currency-log/gold-log-list',
            name: 'GoldCurrencyLogList',
            component: () => import('@/views/user/currency-log/gold-log-list.vue'),
            meta: {title: '金币流水', currencyType: 1},
        },
        {
            path: 'currency-log/diamond-log-list',
            name: 'DiamondCurrencyLogList',
            component: () => import('@/views/user/currency-log/diamond-log-list.vue'),
            meta: {title: '钻石流水', currencyType: 2},
        },
    ],
}
