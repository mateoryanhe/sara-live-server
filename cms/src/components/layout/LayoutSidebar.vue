<script lang="ts" setup>
import {useI18n} from 'vue-i18n'
import {useRoute, useRouter} from 'vue-router'
import {nextTick, ref} from 'vue'
import {ArrowDown, Bell, Box, Calendar, ChatDotRound, Coin, Collection, CollectionTag, Cpu, CreditCard, DataLine, Delete, Document, EditPen, Expand, Fold, FolderOpened, Iphone, Key, Link, List, Lock, Medal, Microphone, Money, Monitor, Odometer, Picture, Present, Promotion, Refresh, Search, Service, Setting, UploadFilled, User, UserFilled, VideoCamera, VideoPlay, View, Wallet, Warning} from '@element-plus/icons-vue'
import {getIsAdmin, hasPermission} from '@/utils/permission'
import {prefetchRouteChunk} from '@/utils/route-prefetch'
import {isSidebarRoutableIndex, resolveSidebarSubmenusToOpen} from '@/utils/sidebar-menu-nav'
import {startSidebarRouteLoading} from '@/utils/route-loading'

defineProps<{ isCollapse: boolean; activeMenu: string }>()

const route = useRoute()
const router = useRouter()
const {t} = useI18n()

type SidebarMenuInstance = { open: (index: string) => void }
const sidebarMenuRef = ref<SidebarMenuInstance | null>(null)

const openSubmenusForPath = async (path: string) => {
  const indices = resolveSidebarSubmenusToOpen(path)
  if (route.name === 'PlatformAnchorSettlementDetail') {
    indices.push('/log/settlement')
  }
  if (indices.length === 0) {
    return
  }
  await nextTick()
  for (const index of indices) {
    sidebarMenuRef.value?.open(index)
  }
}

defineExpose({ openSubmenusForPath })

const handleSidebarSelect = (index: string) => {
  if (!isSidebarRoutableIndex(index, router.resolve as (to: string) => ReturnType<typeof router.resolve>)) {
    return
  }
  if (index === route.path) {
    return
  }
  void openSubmenusForPath(index)
  startSidebarRouteLoading()
  void router.push(index)
}

const hasMenuPermission = (moduleName: string) => {
  if (getIsAdmin()) {
    return true
  }
  return hasPermission(moduleName)
}
</script>

<template>
    <el-aside class="aside" :width="isCollapse ? '64px' : '320px'">
      <div class="logo">{{ isCollapse ? 'XR' : t('common.logo') }}</div>
      <el-menu
          ref="sidebarMenuRef"
          :collapse="isCollapse"
          :default-active="activeMenu"
          class="sidebar-menu"
          @select="handleSidebarSelect"
      >
        <!-- ??? -->
        <el-menu-item v-if="hasMenuPermission('Dashboard')" index="/dashboard">
          <el-icon>
            <Odometer/>
          </el-icon>
          <span>{{ t('menu.Dashboard') }}</span>
        </el-menu-item>
        <el-sub-menu
            v-if="hasMenuPermission('TrackingHotLiveRoomJoinManagement') || hasMenuPermission('TrackingCall1v1InitiateManagement') || hasMenuPermission('TrackingMiniGameRoundStartManagement') || hasMenuPermission('TrackingShortVideoManagement') || hasMenuPermission('TrackingVoiceChatRoomManagement') || hasMenuPermission('TrackingRechargeManagement') || hasMenuPermission('TrackingGoogleRechargeManagement') || hasMenuPermission('TrackingDownloadManagement') || hasMenuPermission('TrackingEmailAccountManagement')"
            index="/tracking">
          <template #title>
            <el-icon>
              <DataLine/>
            </el-icon>
            <span>{{ t('menu.TrackingManagement') }}</span>
          </template>
          <el-menu-item v-if="hasMenuPermission('TrackingHotLiveRoomJoinManagement')" index="/tracking/hot-live-room-join">
            <el-icon>
              <DataLine/>
            </el-icon>
            <span>{{ t('menu.TrackingHotLiveRoomJoinManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('TrackingCall1v1InitiateManagement')" index="/tracking/call-1v1-initiate">
            <el-icon>
              <DataLine/>
            </el-icon>
            <span>{{ t('menu.TrackingCall1v1InitiateManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('TrackingMiniGameRoundStartManagement')" index="/tracking/mini-game-round-start">
            <el-icon>
              <DataLine/>
            </el-icon>
            <span>{{ t('menu.TrackingMiniGameRoundStartManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('TrackingShortVideoManagement')" index="/tracking/short-video">
            <el-icon>
              <DataLine/>
            </el-icon>
            <span>{{ t('menu.TrackingShortVideoManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('TrackingVoiceChatRoomManagement')" index="/tracking/voice-chat-room">
            <el-icon>
              <DataLine/>
            </el-icon>
            <span>{{ t('menu.TrackingVoiceChatRoomManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('TrackingRechargeManagement')" index="/tracking/recharge">
            <el-icon>
              <DataLine/>
            </el-icon>
            <span>{{ t('menu.TrackingRechargeManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('TrackingGoogleRechargeManagement')" index="/tracking/google-recharge">
            <el-icon>
              <DataLine/>
            </el-icon>
            <span>{{ t('menu.TrackingGoogleRechargeManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('TrackingDownloadManagement')" index="/tracking/download">
            <el-icon>
              <DataLine/>
            </el-icon>
            <span>{{ t('menu.TrackingDownloadManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('TrackingEmailAccountManagement')" index="/tracking/email-account">
            <el-icon>
              <DataLine/>
            </el-icon>
            <span>{{ t('menu.TrackingEmailAccountManagement') }}</span>
          </el-menu-item>
        </el-sub-menu>
        <el-sub-menu
            v-if="hasMenuPermission('UserList') || hasMenuPermission('RechargeOrderList') || hasMenuPermission('RechargeCfgManagement') || hasMenuPermission('VipCfgManagement') || hasMenuPermission('SimulatorDeviceWhitelistManagement') || hasMenuPermission('SimulatorBlacklistLogListManagement') || hasMenuPermission('GoldCurrencyLogList') || hasMenuPermission('DiamondCurrencyLogList')"
            index="/user/account">
          <template #title>
            <el-icon>
              <User/>
            </el-icon>
            <span>{{ t('menu.UserManagement') }}</span>
          </template>
          <el-menu-item v-if="hasMenuPermission('UserList')" index="/user/account/user-list">
            <el-icon>
              <User/>
            </el-icon>
            <span>{{ t('menu.UserList') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('RechargeOrderList')" index="/user/recharge-order/recharge-order-list">
            <el-icon>
              <Wallet/>
            </el-icon>
            <span>{{ t('menu.RechargeOrderList') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('RechargeCfgManagement')" index="/operation/recharge/recharge-cfg-list">
            <el-icon>
              <Wallet/>
            </el-icon>
            <span>{{ t('menu.RechargeCfgManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('VipCfgManagement')" index="/operation/vip/vip-cfg-list">
            <el-icon>
              <Medal/>
            </el-icon>
            <span>{{ t('menu.VipCfgManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('SimulatorDeviceWhitelistManagement')" index="/user/simulator-device-whitelist">
            <el-icon>
              <Monitor/>
            </el-icon>
            <span>{{ t('menu.SimulatorDeviceWhitelistManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('SimulatorBlacklistLogListManagement')" index="/user/simulator-blacklist-log">
            <el-icon>
              <Monitor/>
            </el-icon>
            <span>{{ t('menu.SimulatorBlacklistLogListManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('GoldCurrencyLogList')" index="/user/currency-log/gold-log-list">
            <el-icon>
              <Coin/>
            </el-icon>
            <span>{{ t('menu.GoldCurrencyLogList') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('DiamondCurrencyLogList')" index="/user/currency-log/diamond-log-list">
            <el-icon>
              <Money/>
            </el-icon>
            <span>{{ t('menu.DiamondCurrencyLogList') }}</span>
          </el-menu-item>
        </el-sub-menu>
        <el-sub-menu
            v-if="hasMenuPermission('UserWithdrawLogList') || hasMenuPermission('UserWithdrawCfgManagement') || hasMenuPermission('UserWithdrawTierListManagement') || hasMenuPermission('UserWithdrawPayoutCountryCfgManagement')"
            index="/withdraw">
          <template #title>
            <el-icon>
              <Wallet/>
            </el-icon>
            <span>{{ t('menu.WithdrawManagement') }}</span>
          </template>
          <el-menu-item v-if="hasMenuPermission('UserWithdrawLogList')" index="/withdraw/user-withdraw-log-list">
            <el-icon>
              <Document/>
            </el-icon>
            <span>{{ t('menu.UserWithdrawLogList') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('UserWithdrawCfgManagement')" index="/withdraw/user-withdraw-cfg">
            <el-icon>
              <Setting/>
            </el-icon>
            <span>{{ t('menu.UserWithdrawCfgManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('UserWithdrawTierListManagement')" index="/withdraw/user-withdraw-tier-list">
            <el-icon>
              <List/>
            </el-icon>
            <span>{{ t('menu.UserWithdrawTierListManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('UserWithdrawPayoutCountryCfgManagement')" index="/withdraw/user-withdraw-payout-country-cfg">
            <el-icon>
              <Setting/>
            </el-icon>
            <span>{{ t('menu.UserWithdrawPayoutCountryCfgManagement') }}</span>
          </el-menu-item>
        </el-sub-menu>
        <el-sub-menu
            v-if="hasMenuPermission('LiveRoomRecycleBinManagement') || hasMenuPermission('OneToOneRoomManagement') || hasMenuPermission('GuildManagement') || hasMenuPermission('GuildAnchorListManagement') || hasMenuPermission('PlatformAnchorList') || hasMenuPermission('GuildRecycleBinManagement') || hasMenuPermission('GuildCMSUserManagement') || hasMenuPermission('CustomerServiceCfgManagement') || hasMenuPermission('AudienceOnlineAnchorGreetManagement')"
            index="/anchor-guild">
          <template #title>
            <el-icon>
              <Collection/>
            </el-icon>
            <span>{{ t('menu.AnchorGuildManagement') }}</span>
          </template>
          <el-menu-item v-if="hasMenuPermission('GuildManagement')" index="/operation/guild/guild-list">
            <el-icon>
              <User/>
            </el-icon>
            <span>{{ t('menu.GuildManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('GuildAnchorListManagement')" index="/operation/guild/guild-anchor-list">
            <el-icon>
              <UserFilled/>
            </el-icon>
            <span>{{ t('menu.GuildAnchorListManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('PlatformAnchorList')" index="/operation/guild/platform-anchor-list">
            <el-icon>
              <VideoPlay/>
            </el-icon>
            <span>{{ t('menu.PlatformAnchorList') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('OneToOneRoomManagement')" index="/user/anchor/one-to-one-room-list">
            <el-icon>
              <VideoCamera/>
            </el-icon>
            <span>{{ t('menu.OneToOneRoomManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('GuildCMSUserManagement')" index="/operation/guild/guild-cms-user-list">
            <el-icon>
              <UserFilled/>
            </el-icon>
            <span>{{ t('menu.GuildCMSUserManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('CustomerServiceCfgManagement')" index="/operation/customer-service/customer-service-cfg">
            <el-icon>
              <Service/>
            </el-icon>
            <span>{{ t('menu.CustomerServiceCfgManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('AudienceOnlineAnchorGreetManagement')" index="/operation/customer-service/audience-online-anchor-greet-cfg">
            <el-icon>
              <ChatDotRound/>
            </el-icon>
            <span>{{ t('menu.AudienceOnlineAnchorGreetManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('LiveRoomRecycleBinManagement')" index="/user/anchor/live-room-recycle-bin">
            <el-icon>
              <Delete/>
            </el-icon>
            <span>{{ t('menu.LiveRoomRecycleBinManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('GuildRecycleBinManagement')" index="/operation/guild/guild-recycle-bin">
            <el-icon>
              <Delete/>
            </el-icon>
            <span>{{ t('menu.GuildRecycleBinManagement') }}</span>
          </el-menu-item>
        </el-sub-menu>
        <el-sub-menu
            v-if="hasMenuPermission('LiveRevenueLogList') || hasMenuPermission('LiveRecordList') || hasMenuPermission('LiveDailyEffectiveLiveList') || hasMenuPermission('LiveWeeklyUnsettledLiveList') || hasMenuPermission('VideoCallLogList')"
            index="/log/live">
          <template #title>
            <el-icon>
              <VideoPlay/>
            </el-icon>
            <span>{{ t('menu.LiveLogGroup') }}</span>
          </template>
          <el-menu-item
              v-if="hasMenuPermission('LiveRecordList')"
              index="/log/live/live-record-list"
              @mouseenter="prefetchRouteChunk('/log/live/live-record-list')"
          >
            <el-icon>
              <Monitor/>
            </el-icon>
            <span>{{ t('menu.LiveRecordList') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('LiveRevenueLogList')" index="/log/live/revenue-log-list">
            <el-icon>
              <Present/>
            </el-icon>
            <span>{{ t('menu.LiveRevenueLogList') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('LiveDailyEffectiveLiveList')" index="/log/live/daily-effective-live-list">
            <el-icon>
              <Calendar/>
            </el-icon>
            <span>{{ t('menu.LiveDailyEffectiveLiveList') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('LiveWeeklyUnsettledLiveList')" index="/log/live/weekly-unsettled-live-list">
            <el-icon>
              <Calendar/>
            </el-icon>
            <span>{{ t('menu.LiveWeeklyUnsettledLiveList') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('VideoCallLogList')" index="/log/live/video-call-log-list">
            <el-icon>
              <VideoCamera/>
            </el-icon>
            <span>{{ t('menu.VideoCallLogList') }}</span>
          </el-menu-item>
        </el-sub-menu>
        <el-sub-menu
              v-if="hasMenuPermission('AnchorIncomeSettlementLogList') || hasMenuPermission('PlatformAnchorPayoutList') || hasMenuPermission('GuildIncomeSettlementLogList') || hasMenuPermission('GuildPayoutDetailList') || hasMenuPermission('PlatformAnchorPayoutDetailList') || hasMenuPermission('GuildTransferManagement')"
              index="/log/settlement">
            <template #title>
              <el-icon>
                <CreditCard/>
              </el-icon>
              <span>{{ t('menu.SettlementLogGroup') }}</span>
            </template>
            <el-menu-item v-if="hasMenuPermission('GuildTransferManagement')" index="/operation/guild/guild-transfer-list">
              <el-icon>
                <Wallet/>
              </el-icon>
              <span>{{ t('menu.GuildTransferManagement') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('PlatformAnchorPayoutList')" index="/operation/salary/platform-anchor-payout-list">
              <el-icon>
                <Wallet/>
              </el-icon>
              <span>{{ t('menu.PlatformAnchorPayoutList') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('GuildIncomeSettlementLogList')" index="/operation/salary/guild-income-settlement-log-list">
              <el-icon>
                <Document/>
              </el-icon>
              <span>{{ t('menu.GuildIncomeSettlementLogList') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('AnchorIncomeSettlementLogList')" index="/operation/salary/anchor-income-settlement-log-list">
              <el-icon>
                <Document/>
              </el-icon>
              <span>{{ t('menu.AnchorIncomeSettlementLogList') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('GuildPayoutDetailList')" index="/operation/salary/guild-payout-detail-list">
              <el-icon>
                <Document/>
              </el-icon>
              <span>{{ t('menu.GuildPayoutDetailList') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('PlatformAnchorPayoutDetailList')" index="/operation/salary/platform-anchor-payout-detail-list">
              <el-icon>
                <Document/>
              </el-icon>
              <span>{{ t('menu.PlatformAnchorPayoutDetailList') }}</span>
            </el-menu-item>
        </el-sub-menu>
        <el-sub-menu
            v-if="hasMenuPermission('GiftManagement') || hasMenuPermission('LuckyGiftPoolCfgManagement') || hasMenuPermission('LuckyGiftPoolPendingBalanceList') || hasMenuPermission('AgoraCfgManagement') || hasMenuPermission('PrivateRoomBillingManagement') || hasMenuPermission('LiveCfgManagement') || hasMenuPermission('LiveOneToOneCfgManagement') || hasMenuPermission('LiveRoomTagManagement') || hasMenuPermission('VoiceChatMicSeatTierManagement') || hasMenuPermission('AnchorVideoPriceTierManagement')"
            index="/live">
          <template #title>
            <el-icon>
              <VideoPlay/>
            </el-icon>
            <span>{{ t('menu.LiveManagement') }}</span>
          </template>
          <el-menu-item v-if="hasMenuPermission('GiftManagement')" index="/live/gift/gift-list">
            <el-icon>
              <Present/>
            </el-icon>
            <span>{{ t('menu.GiftManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('LuckyGiftPoolCfgManagement')" index="/live/gift/lucky-gift-pool-cfg">
            <el-icon>
              <Present/>
            </el-icon>
            <span>{{ t('menu.LuckyGiftPoolCfgManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('LuckyGiftPoolPendingBalanceList')" index="/live/gift/lucky-gift-pool-pending-balance">
            <el-icon>
              <Present/>
            </el-icon>
            <span>{{ t('menu.LuckyGiftPoolPendingBalanceList') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('AgoraCfgManagement')" index="/live/agora-cfg">
            <el-icon>
              <Setting/>
            </el-icon>
            <span>{{ t('menu.AgoraCfgManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('PrivateRoomBillingManagement')" index="/live/private-room-billing/billing-list">
            <el-icon>
              <Lock/>
            </el-icon>
            <span>{{ t('menu.PrivateRoomBillingManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('LiveCfgManagement')" index="/live/live-config/live-config">
            <el-icon>
              <VideoCamera/>
            </el-icon>
            <span>{{ t('menu.LiveCfgManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('LiveOneToOneCfgManagement')" index="/live/live-config/one-to-one-config">
            <el-icon>
              <VideoCamera/>
            </el-icon>
            <span>{{ t('menu.LiveOneToOneCfgManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('LiveRoomTagManagement')" index="/live/live-room-tag/live-room-tag-list">
            <el-icon>
              <CollectionTag/>
            </el-icon>
            <span>{{ t('menu.LiveRoomTagManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('VoiceChatMicSeatTierManagement')" index="/live/voice-chat-mic-seat-tier/tier-list">
            <el-icon>
              <Microphone/>
            </el-icon>
            <span>{{ t('menu.VoiceChatMicSeatTierManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('AnchorVideoPriceTierManagement')" index="/live/anchor-video-price-tier/tier-list">
            <el-icon>
              <VideoCamera/>
            </el-icon>
            <span>{{ t('menu.AnchorVideoPriceTierManagement') }}</span>
          </el-menu-item>
        </el-sub-menu>
        <el-sub-menu
            v-if="hasMenuPermission('GamePlatformCfgManagement') || hasMenuPermission('GameVendorGameListManagement') || hasMenuPermission('GameShelfListManagement') || hasMenuPermission('GameWinPushMockManagement') || hasMenuPermission('GameBetLogListManagement') || hasMenuPermission('GameWinLogListManagement')"
            index="/game">
          <template #title>
            <el-icon>
              <Cpu/>
            </el-icon>
            <span>{{ t('menu.GameManagement') }}</span>
          </template>
          <el-menu-item v-if="hasMenuPermission('GameShelfListManagement')" index="/game/game-shelf-list">
            <el-icon>
              <Collection/>
            </el-icon>
            <span>{{ t('menu.GameShelfListManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('GameWinPushMockManagement')" index="/game/game-win-push-mock">
            <el-icon>
              <Promotion/>
            </el-icon>
            <span>{{ t('menu.GameWinPushMockManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('GamePlatformCfgManagement')" index="/game/game-platform-cfg">
            <el-icon>
              <Setting/>
            </el-icon>
            <span>{{ t('menu.GamePlatformCfgManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('GameVendorGameListManagement')" index="/game/game-list">
            <el-icon>
              <List/>
            </el-icon>
            <span>{{ t('menu.GameVendorGameListManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('GameBetLogListManagement')" index="/log/game/game-bet-log-list">
            <el-icon>
              <Money/>
            </el-icon>
            <span>{{ t('menu.GameBetLogListManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('GameWinLogListManagement')" index="/log/game/game-win-log-list">
            <el-icon>
              <Coin/>
            </el-icon>
            <span>{{ t('menu.GameWinLogListManagement') }}</span>
          </el-menu-item>
        </el-sub-menu>
        <el-sub-menu
            v-if="hasMenuPermission('CoinMerchantManagement') || hasMenuPermission('CoinMerchantGuildListManagement') || hasMenuPermission('CoinMerchantRechargeCfgManagement') || hasMenuPermission('CoinMerchantTransferLogList') || hasMenuPermission('CoinMerchantGuildTransferManagement') || hasMenuPermission('CoinMerchantGuildIncomeSettlementLogList') || hasMenuPermission('CoinMerchantPayoutDetailList')"
            index="/coin-merchant-module">
          <template #title>
            <el-icon>
              <Coin/>
            </el-icon>
            <span>{{ t('menu.CoinMerchantModule') }}</span>
          </template>
          <el-menu-item v-if="hasMenuPermission('CoinMerchantManagement')" index="/user/coin-merchant/coin-merchant-list">
            <el-icon>
              <Coin/>
            </el-icon>
            <span>{{ t('menu.CoinMerchantManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('CoinMerchantGuildListManagement')" index="/operation/guild/coin-merchant-guild-list">
            <el-icon>
              <Collection/>
            </el-icon>
            <span>{{ t('menu.CoinMerchantGuildListManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('CoinMerchantRechargeCfgManagement')" index="/operation/recharge/coin-merchant-recharge-cfg-list">
            <el-icon>
              <Money/>
            </el-icon>
            <span>{{ t('menu.CoinMerchantRechargeCfgManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('CoinMerchantTransferLogList')" index="/log/user/coin-merchant-transfer-log-list">
            <el-icon>
              <Document/>
            </el-icon>
            <span>{{ t('menu.CoinMerchantTransferLogList') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('CoinMerchantGuildTransferManagement')" index="/operation/guild/coin-merchant-guild-transfer-list">
            <el-icon>
              <Wallet/>
            </el-icon>
            <span>{{ t('menu.CoinMerchantGuildTransferManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('CoinMerchantGuildIncomeSettlementLogList')" index="/operation/salary/coin-merchant-guild-income-settlement-log-list">
            <el-icon>
              <Document/>
            </el-icon>
            <span>{{ t('menu.CoinMerchantGuildIncomeSettlementLogList') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('CoinMerchantPayoutDetailList')" index="/operation/guild/coin-merchant-payout-detail-list">
            <el-icon>
              <Document/>
            </el-icon>
            <span>{{ t('menu.CoinMerchantPayoutDetailList') }}</span>
          </el-menu-item>
        </el-sub-menu>
        <el-sub-menu
            v-if="hasMenuPermission('ShortVideoManagement') || hasMenuPermission('ShortVideoCategoryManagement') || hasMenuPermission('ShortVideoPriceTierManagement') || hasMenuPermission('ShortVideoCfgManagement') || hasMenuPermission('ShortVideoWatchManagement')"
            index="/shortvideo">
          <template #title>
            <el-icon>
              <VideoCamera/>
            </el-icon>
            <span>{{ t('menu.ShortVideoGroup') }}</span>
          </template>
          <el-menu-item v-if="hasMenuPermission('ShortVideoManagement')" index="/shortvideo/short-video-list">
            <el-icon>
              <VideoCamera/>
            </el-icon>
            <span>{{ t('menu.ShortVideoManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('ShortVideoCategoryManagement')" index="/shortvideo/short-video-category-list">
            <el-icon>
              <Collection/>
            </el-icon>
            <span>{{ t('menu.ShortVideoCategoryManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('ShortVideoPriceTierManagement')" index="/shortvideo/short-video-price-tier-list">
            <el-icon>
              <Money/>
            </el-icon>
            <span>{{ t('menu.ShortVideoPriceTierManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('ShortVideoCfgManagement')" index="/shortvideo/short-video-cfg">
            <el-icon>
              <Setting/>
            </el-icon>
            <span>{{ t('menu.ShortVideoCfgManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('ShortVideoWatchManagement')" index="/log/live/short-video-watch-list">
            <el-icon>
              <View/>
            </el-icon>
            <span>{{ t('menu.ShortVideoWatchManagement') }}</span>
          </el-menu-item>
        </el-sub-menu>
        <el-sub-menu
            v-if="hasMenuPermission('BannerManagement') || hasMenuPermission('ActivityMessageManagement') || hasMenuPermission('FirstRechargeActivityManagement') || hasMenuPermission('InviteRechargeRewardManagement')"
            index="/activity">
          <template #title>
            <el-icon>
              <Present/>
            </el-icon>
            <span>{{ t('menu.ActivityManagement') }}</span>
          </template>
          <el-menu-item v-if="hasMenuPermission('BannerManagement')" index="/activity/banner/banner-list">
            <el-icon>
              <Picture/>
            </el-icon>
            <span>{{ t('menu.BannerManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('ActivityMessageManagement')" index="/operation/activity-message/activity-message-list">
            <el-icon>
              <Bell/>
            </el-icon>
            <span>{{ t('menu.ActivityMessageManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('FirstRechargeActivityManagement')" index="/activity/first-recharge-activity-cfg">
            <el-icon>
              <Present/>
            </el-icon>
            <span>{{ t('menu.FirstRechargeActivityManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('InviteRechargeRewardManagement')" index="/activity/invite-recharge-reward-cfg">
            <el-icon>
              <Present/>
            </el-icon>
            <span>{{ t('menu.InviteRechargeRewardManagement') }}</span>
          </el-menu-item>
        </el-sub-menu>
        <el-sub-menu
            v-if="hasMenuPermission('PromotionChannelUrlListManagement') || hasMenuPermission('PromotionChannelDailyStatManagement') || hasMenuPermission('ApkPromotionChannelListManagement') || hasMenuPermission('ApkPromotionChannelDailyStatManagement') || hasMenuPermission('H5AppPromotionDailyStatManagement') || hasMenuPermission('PromotionInviteLogListManagement') || hasMenuPermission('PromotionShareAppDownloadCfgManagement') || hasMenuPermission('PromotionSofieShareAppDownloadCfgManagement') || hasMenuPermission('PromotionLiveRoomShareCfgManagement')"
            index="/promotion">
          <template #title>
            <el-icon>
              <Promotion/>
            </el-icon>
            <span>{{ t('menu.PromotionManagement') }}</span>
          </template>
          <el-menu-item v-if="hasMenuPermission('PromotionChannelUrlListManagement')" index="/promotion/channel-url-list">
            <el-icon>
              <Link/>
            </el-icon>
            <span>{{ t('menu.PromotionChannelUrlListManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('PromotionChannelDailyStatManagement')" index="/promotion/channel-daily-stat">
            <el-icon>
              <DataLine/>
            </el-icon>
            <span>{{ t('menu.PromotionChannelDailyStatManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('ApkPromotionChannelListManagement')" index="/promotion/apk-channel-list">
            <el-icon>
              <UploadFilled/>
            </el-icon>
            <span>{{ t('menu.ApkPromotionChannelListManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('ApkPromotionChannelDailyStatManagement')" index="/promotion/apk-channel-daily-stat">
            <el-icon>
              <DataLine/>
            </el-icon>
            <span>{{ t('menu.ApkPromotionChannelDailyStatManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('H5AppPromotionDailyStatManagement')" index="/promotion/h5-app-promotion-daily-stat">
            <el-icon>
              <DataLine/>
            </el-icon>
            <span>{{ t('menu.H5AppPromotionDailyStatManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('PromotionInviteLogListManagement')" index="/promotion/invite-log-list">
            <el-icon>
              <List/>
            </el-icon>
            <span>{{ t('menu.PromotionInviteLogListManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('PromotionShareAppDownloadCfgManagement')" index="/promotion/share-app-download-cfg">
            <el-icon>
              <Link/>
            </el-icon>
            <span>{{ t('menu.PromotionShareAppDownloadCfgManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('PromotionSofieShareAppDownloadCfgManagement')" index="/promotion/sofie-share-app-download-cfg">
            <el-icon>
              <Link/>
            </el-icon>
            <span>{{ t('menu.PromotionSofieShareAppDownloadCfgManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('PromotionLiveRoomShareCfgManagement')" index="/promotion/live-room-share-cfg">
            <el-icon>
              <Link/>
            </el-icon>
            <span>{{ t('menu.PromotionLiveRoomShareCfgManagement') }}</span>
          </el-menu-item>
        </el-sub-menu>
        <el-sub-menu
            v-if="hasMenuPermission('WalletExchangeCfgManagement') || hasMenuPermission('PaymentCountryCfgManagement') || hasMenuPermission('CoinMerchantPaymentCountryCfgManagement') || hasMenuPermission('AnchorSalarySocialShareCfgManagement') || hasMenuPermission('AnchorNoSalaryShareCfgManagement') || hasMenuPermission('AnchorSalaryGameShareCfgManagement') || hasMenuPermission('AnchorNoSalaryGameShareCfgManagement')"
            index="/settlement">
          <template #title>
            <el-icon>
              <CreditCard/>
            </el-icon>
            <span>{{ t('menu.OperationSettlementGroup') }}</span>
          </template>
          <el-menu-item v-if="hasMenuPermission('WalletExchangeCfgManagement')" index="/operation/wallet/wallet-exchange-cfg">
            <el-icon>
              <Coin/>
            </el-icon>
            <span>{{ t('menu.WalletExchangeCfgManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('PaymentCountryCfgManagement')" index="/operation/recharge/payment-country-cfg">
            <el-icon>
              <CreditCard/>
            </el-icon>
            <span>{{ t('menu.PaymentCountryCfgManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('CoinMerchantPaymentCountryCfgManagement')" index="/operation/recharge/coin-merchant-payment-country-cfg">
            <el-icon>
              <CreditCard/>
            </el-icon>
            <span>{{ t('menu.CoinMerchantPaymentCountryCfgManagement') }}</span>
          </el-menu-item>
          <el-menu-item
              v-if="hasMenuPermission('AnchorSalarySocialShareCfgManagement')"
              index="/operation/salary/anchor-salary-social-share-cfg-list"
          >
            <el-icon>
              <CreditCard/>
            </el-icon>
            <span>{{ t('menu.AnchorSalarySocialShareCfgManagement') }}</span>
          </el-menu-item>
          <el-menu-item
              v-if="hasMenuPermission('AnchorNoSalaryShareCfgManagement')"
              index="/operation/salary/anchor-no-salary-share-cfg"
          >
            <el-icon>
              <CreditCard/>
            </el-icon>
            <span>{{ t('menu.AnchorNoSalaryShareCfgManagement') }}</span>
          </el-menu-item>
          <el-menu-item
              v-if="hasMenuPermission('AnchorSalaryGameShareCfgManagement')"
              index="/operation/salary/anchor-salary-game-share-cfg-list"
          >
            <el-icon><CreditCard/></el-icon>
            <span>{{ t('menu.AnchorSalaryGameShareCfgManagement') }}</span>
          </el-menu-item>
          <el-menu-item
              v-if="hasMenuPermission('AnchorNoSalaryGameShareCfgManagement')"
              index="/operation/salary/anchor-no-salary-game-share-cfg-list"
          >
            <el-icon><CreditCard/></el-icon>
            <span>{{ t('menu.AnchorNoSalaryGameShareCfgManagement') }}</span>
          </el-menu-item>
        </el-sub-menu>
        <el-sub-menu
            v-if="hasMenuPermission('AnchorListManagement') || hasMenuPermission('BotAnchorManagement') || hasMenuPermission('StaticCacheCfgManagement') || hasMenuPermission('AppVersionCfgManagement') || hasMenuPermission('FirebaseCfgManagement') || hasMenuPermission('AppsFlyerCfgManagement') || hasMenuPermission('FirebasePushCfgManagement') || hasMenuPermission('GameActivityCfgManagement') || hasMenuPermission('H5LiveDeployManagement') || hasMenuPermission('ChannelDownloadLandingDeployManagement') || hasMenuPermission('ShareActivityDeployManagement') || hasMenuPermission('CoinMerchantDeployManagement') || hasMenuPermission('ThirdPayDeployManagement') || hasMenuPermission('UserWithdrawDeployManagement') || hasMenuPermission('GuildLeaderDeployManagement') || hasMenuPermission('OfficialSiteDeployManagement') || hasMenuPermission('ThirdPayOfficialSiteDeployManagement') || hasMenuPermission('SofieOfficialSiteDeployManagement') || hasMenuPermission('ThirdPartyPageRedirectDeployManagement') || hasMenuPermission('AppPkgManagement') || hasMenuPermission('PrivacyPolicyCfgManagement') || hasMenuPermission('SofiePrivacyPolicyCfgManagement') || hasMenuPermission('AuditCodeCfgManagement') || hasMenuPermission('UserFeedbackRecordManagement') || hasMenuPermission('UserReportRecordManagement')"
            index="/frontend-module">
          <template #title>
            <el-icon>
              <UploadFilled/>
            </el-icon>
            <span>{{ t('menu.ConfigDeployGroup') }}</span>
          </template>
          <el-sub-menu
              v-if="hasMenuPermission('AnchorListManagement') || hasMenuPermission('BotAnchorManagement') || hasMenuPermission('StaticCacheCfgManagement') || hasMenuPermission('AppPkgManagement') || hasMenuPermission('AppVersionCfgManagement') || hasMenuPermission('FirebaseCfgManagement') || hasMenuPermission('AppsFlyerCfgManagement') || hasMenuPermission('FirebasePushCfgManagement') || hasMenuPermission('GameActivityCfgManagement') || hasMenuPermission('PrivacyPolicyCfgManagement') || hasMenuPermission('SofiePrivacyPolicyCfgManagement') || hasMenuPermission('AuditCodeCfgManagement') || hasMenuPermission('UserFeedbackRecordManagement') || hasMenuPermission('UserReportRecordManagement')"
              index="/frontend-module/config">
            <template #title>
              <el-icon>
                <Setting/>
              </el-icon>
              <span>{{ t('menu.FrontendConfigGroup') }}</span>
            </template>
            <el-menu-item v-if="hasMenuPermission('AnchorListManagement')" index="/user/anchor/anchor-list">
              <el-icon>
                <VideoPlay/>
              </el-icon>
              <span>{{ t('menu.AnchorListManagement') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('BotAnchorManagement')" index="/user/bot-anchor/bot-anchor-list">
              <el-icon>
                <Cpu/>
              </el-icon>
              <span>{{ t('menu.BotAnchorManagement') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('StaticCacheCfgManagement')" index="/config/static-cache-cfg">
              <el-icon>
                <Document/>
              </el-icon>
              <span>{{ t('menu.StaticCacheCfgManagement') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('AppPkgManagement')" index="/config/app-pkg-list">
              <el-icon>
                <Box/>
              </el-icon>
              <span>{{ t('menu.AppPkgManagement') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('AppVersionCfgManagement')" index="/config/app-version-cfg">
              <el-icon>
                <Iphone/>
              </el-icon>
              <span>{{ t('menu.AppVersionCfgManagement') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('FirebaseCfgManagement')" index="/config/firebase">
              <el-icon>
                <Key/>
              </el-icon>
              <span>{{ t('menu.FirebaseCfgManagement') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('AppsFlyerCfgManagement')" index="/config/apps-flyer-cfg">
              <el-icon>
                <Promotion/>
              </el-icon>
              <span>{{ t('menu.AppsFlyerCfgManagement') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('FirebasePushCfgManagement')" index="/config/firebase-push">
              <el-icon>
                <Bell/>
              </el-icon>
              <span>{{ t('menu.FirebasePushCfgManagement') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('GameActivityCfgManagement')" index="/config/game-activity">
              <el-icon>
                <Present/>
              </el-icon>
              <span>{{ t('menu.GameActivityCfgManagement') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('PrivacyPolicyCfgManagement')" index="/config/privacy-policy">
              <el-icon>
                <Document/>
              </el-icon>
              <span>{{ t('menu.PrivacyPolicyCfgManagement') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('SofiePrivacyPolicyCfgManagement')" index="/config/sofie-privacy-policy">
              <el-icon>
                <Document/>
              </el-icon>
              <span>{{ t('menu.SofiePrivacyPolicyCfgManagement') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('AuditCodeCfgManagement')" index="/config/audit-code">
              <el-icon>
                <Key/>
              </el-icon>
              <span>{{ t('menu.AuditCodeCfgManagement') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('UserFeedbackRecordManagement')" index="/config/user-feedback-record">
              <el-icon>
                <Document/>
              </el-icon>
              <span>{{ t('menu.UserFeedbackRecordManagement') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('UserReportRecordManagement')" index="/config/user-report-record">
              <el-icon>
                <Document/>
              </el-icon>
              <span>{{ t('menu.UserReportRecordManagement') }}</span>
            </el-menu-item>
          </el-sub-menu>
          <el-sub-menu
              v-if="hasMenuPermission('H5LiveDeployManagement') || hasMenuPermission('ChannelDownloadLandingDeployManagement') || hasMenuPermission('ShareActivityDeployManagement') || hasMenuPermission('CoinMerchantDeployManagement') || hasMenuPermission('ThirdPayDeployManagement') || hasMenuPermission('UserWithdrawDeployManagement') || hasMenuPermission('GuildLeaderDeployManagement') || hasMenuPermission('OfficialSiteDeployManagement') || hasMenuPermission('ThirdPayOfficialSiteDeployManagement') || hasMenuPermission('SofieOfficialSiteDeployManagement') || hasMenuPermission('ThirdPartyPageRedirectDeployManagement')"
              index="/frontend-module/deploy">
            <template #title>
              <el-icon>
                <UploadFilled/>
              </el-icon>
              <span>{{ t('menu.FrontendDeployGroup') }}</span>
            </template>
            <el-menu-item v-if="hasMenuPermission('H5LiveDeployManagement')" index="/config/h5-live-deploy">
              <el-icon>
                <UploadFilled/>
              </el-icon>
              <span>{{ t('menu.H5LiveDeployManagement') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('ChannelDownloadLandingDeployManagement')" index="/config/channel-download-landing-deploy">
              <el-icon>
                <UploadFilled/>
              </el-icon>
              <span>{{ t('menu.ChannelDownloadLandingDeployManagement') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('ShareActivityDeployManagement')" index="/config/share-activity-deploy">
              <el-icon>
                <UploadFilled/>
              </el-icon>
              <span>{{ t('menu.ShareActivityDeployManagement') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('CoinMerchantDeployManagement')" index="/config/coin-merchant-deploy">
              <el-icon>
                <UploadFilled/>
              </el-icon>
              <span>{{ t('menu.CoinMerchantDeployManagement') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('ThirdPayDeployManagement')" index="/config/third-pay-deploy">
              <el-icon>
                <UploadFilled/>
              </el-icon>
              <span>{{ t('menu.ThirdPayDeployManagement') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('UserWithdrawDeployManagement')" index="/config/user-withdraw-deploy">
              <el-icon>
                <UploadFilled/>
              </el-icon>
              <span>{{ t('menu.UserWithdrawDeployManagement') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('GuildLeaderDeployManagement')" index="/config/guild-leader-deploy">
              <el-icon>
                <UploadFilled/>
              </el-icon>
              <span>{{ t('menu.GuildLeaderDeployManagement') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('OfficialSiteDeployManagement')" index="/config/official-site-deploy">
              <el-icon>
                <UploadFilled/>
              </el-icon>
              <span>{{ t('menu.OfficialSiteDeployManagement') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('ThirdPayOfficialSiteDeployManagement')" index="/config/third-pay-official-site-deploy">
              <el-icon>
                <UploadFilled/>
              </el-icon>
              <span>{{ t('menu.ThirdPayOfficialSiteDeployManagement') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('SofieOfficialSiteDeployManagement')" index="/config/sofie-official-site-deploy">
              <el-icon>
                <UploadFilled/>
              </el-icon>
              <span>{{ t('menu.SofieOfficialSiteDeployManagement') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('ThirdPartyPageRedirectDeployManagement')" index="/config/third-party-page-redirect-deploy">
              <el-icon>
                <UploadFilled/>
              </el-icon>
              <span>{{ t('menu.ThirdPartyPageRedirectDeployManagement') }}</span>
            </el-menu-item>
          </el-sub-menu>
        </el-sub-menu>
        <!-- ?????? -->
        <el-sub-menu
            v-if="hasMenuPermission('RoleManagement') || hasMenuPermission('ModuleList') || hasMenuPermission('CMSUserManagement') || hasMenuPermission('GuildVisibilityManagement') || hasMenuPermission('PlatformAnchorVisibilityManagement')"
            index="/role">
          <template #title>
            <el-icon>
              <Lock/>
            </el-icon>
            <span>{{ t('menu.RoleManagementGroup') }}</span>
          </template>
          <el-menu-item v-if="hasMenuPermission('RoleManagement')" index="/role/role-list">
            <el-icon>
              <User/>
            </el-icon>
            <span>{{ t('menu.RoleManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('CMSUserManagement')" index="/role/cmsuser-list">
            <el-icon>
              <User/>
            </el-icon>
            <span>{{ t('menu.CMSUserManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('GuildVisibilityManagement')" index="/operation/guild/guild-visibility-list">
            <el-icon>
              <View/>
            </el-icon>
            <span>{{ t('menu.GuildVisibilityManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('PlatformAnchorVisibilityManagement')" index="/operation/guild/platform-anchor-visibility-list">
            <el-icon>
              <View/>
            </el-icon>
            <span>{{ t('menu.PlatformAnchorVisibilityManagement') }}</span>
          </el-menu-item>
        </el-sub-menu>
        <el-sub-menu
            v-if="hasMenuPermission('RandomNicknameManagement') || hasMenuPermission('AppTokenConfig') || hasMenuPermission('AccountCfgManagement') || hasMenuPermission('AttributionReportCfgManagement') || hasMenuPermission('SimulatorCpuKeywordManagement') || hasMenuPermission('DeviceRegisterRiskCfgManagement') || hasMenuPermission('ServerRuntimeCfgManagement') || hasMenuPermission('PreloadCfgManagement') || hasMenuPermission('TextModerationCfgManagement') || hasMenuPermission('GooglePlayCfgManagement') || hasMenuPermission('MetaPixelCfgManagement') || hasMenuPermission('HaiPayCfgManagement') || hasMenuPermission('UploadResourceCfgManagement') || hasMenuPermission('CMSDomainMappingManagement') || hasMenuPermission('ExtraDomainMappingManagement') || hasMenuPermission('HostTlsMappingManagement') || hasMenuPermission('CountryFlagDeployManagement') || hasMenuPermission('DataSyncCfgManagement') || hasMenuPermission('DbBackupCfgManagement') || hasMenuPermission('ResourceMonitor') || hasMenuPermission('ProcessDownLogListManagement') || hasMenuPermission('ServerLogExplorer') || hasMenuPermission('CfEmailCfgManagement') || hasMenuPermission('CdnCachePurgeCfgManagement')"
            index="/config">
          <template #title>
            <el-icon>
              <Setting/>
            </el-icon>
            <span>{{ t('menu.ConfigManagement') }}</span>
          </template>
          <el-sub-menu
              v-if="hasMenuPermission('RandomNicknameManagement') || hasMenuPermission('AppTokenConfig') || hasMenuPermission('AccountCfgManagement') || hasMenuPermission('AttributionReportCfgManagement') || hasMenuPermission('ServerRuntimeCfgManagement') || hasMenuPermission('PreloadCfgManagement')"
              index="/config/group/basic">
            <template #title>
              <el-icon>
                <Key/>
              </el-icon>
              <span>{{ t('menu.ConfigBasicGroup') }}</span>
            </template>
            <el-menu-item v-if="hasMenuPermission('RandomNicknameManagement')" index="/operation/random-nickname/random-nickname-cfg">
              <el-icon>
                <EditPen/>
              </el-icon>
              <span>{{ t('menu.RandomNicknameManagement') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('AppTokenConfig')" index="/config/app-token">
              <el-icon>
                <Key/>
              </el-icon>
              <span>{{ t('menu.AppTokenConfig') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('AccountCfgManagement')" index="/config/account-cfg">
              <el-icon>
                <User/>
              </el-icon>
              <span>{{ t('menu.AccountCfgManagement') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('AttributionReportCfgManagement')" index="/config/attribution-report-cfg">
              <el-icon>
                <Promotion/>
              </el-icon>
              <span>{{ t('menu.AttributionReportCfgManagement') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('ServerRuntimeCfgManagement') || hasMenuPermission('PreloadCfgManagement')" index="/config/server-runtime-cfg">
              <el-icon>
                <Cpu/>
              </el-icon>
              <span>{{ t('menu.ServerRuntimeCfgManagement') }}</span>
            </el-menu-item>
          </el-sub-menu>
          <el-sub-menu
              v-if="hasMenuPermission('SimulatorCpuKeywordManagement') || hasMenuPermission('DeviceRegisterRiskCfgManagement') || hasMenuPermission('TextModerationCfgManagement')"
              index="/config/group/security">
            <template #title>
              <el-icon>
                <Lock/>
              </el-icon>
              <span>{{ t('menu.ConfigSecurityGroup') }}</span>
            </template>
            <el-menu-item v-if="hasMenuPermission('SimulatorCpuKeywordManagement')" index="/config/simulator-cpu-keyword">
              <el-icon>
                <Cpu/>
              </el-icon>
              <span>{{ t('menu.SimulatorCpuKeywordManagement') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('DeviceRegisterRiskCfgManagement')" index="/config/device-register-risk-cfg">
              <el-icon>
                <Iphone/>
              </el-icon>
              <span>{{ t('menu.DeviceRegisterRiskCfgManagement') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('TextModerationCfgManagement')" index="/config/text-moderation">
              <el-icon>
                <Document/>
              </el-icon>
              <span>{{ t('menu.TextModerationCfgManagement') }}</span>
            </el-menu-item>
          </el-sub-menu>
          <el-sub-menu
              v-if="hasMenuPermission('GooglePlayCfgManagement') || hasMenuPermission('MetaPixelCfgManagement') || hasMenuPermission('HaiPayCfgManagement') || hasMenuPermission('UploadResourceCfgManagement') || hasMenuPermission('CMSDomainMappingManagement') || hasMenuPermission('ExtraDomainMappingManagement') || hasMenuPermission('HostTlsMappingManagement') || hasMenuPermission('CountryFlagDeployManagement') || hasMenuPermission('DataSyncCfgManagement') || hasMenuPermission('DbBackupCfgManagement') || hasMenuPermission('CfEmailCfgManagement') || hasMenuPermission('CdnCachePurgeCfgManagement')"
              index="/config/group/platform">
            <template #title>
              <el-icon>
                <CreditCard/>
              </el-icon>
              <span>{{ t('menu.ConfigPlatformGroup') }}</span>
            </template>
            <el-menu-item v-if="hasMenuPermission('GooglePlayCfgManagement')" index="/config/google-play">
              <el-icon>
                <CreditCard/>
              </el-icon>
              <span>{{ t('menu.GooglePlayCfgManagement') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('MetaPixelCfgManagement')" index="/config/meta-pixel">
              <el-icon>
                <Promotion/>
              </el-icon>
              <span>{{ t('menu.MetaPixelCfgManagement') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('HaiPayCfgManagement')" index="/config/haipay">
              <el-icon>
                <Wallet/>
              </el-icon>
              <span>{{ t('menu.HaiPayCfgManagement') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('CfEmailCfgManagement')" index="/config/cf-email">
              <el-icon>
                <Document/>
              </el-icon>
              <span>{{ t('menu.CfEmailCfgManagement') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('CdnCachePurgeCfgManagement')" index="/config/cdn-cache-purge">
              <el-icon>
                <Refresh/>
              </el-icon>
              <span>{{ t('menu.CdnCachePurgeCfgManagement') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('UploadResourceCfgManagement')" index="/config/upload-resource">
              <el-icon>
                <Picture/>
              </el-icon>
              <span>{{ t('menu.UploadResourceCfgManagement') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('CMSDomainMappingManagement')" index="/config/cms-domain-mapping">
              <el-icon>
                <Link/>
              </el-icon>
              <span>{{ t('menu.CMSDomainMappingManagement') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('ExtraDomainMappingManagement')" index="/config/extra-domain-mapping">
              <el-icon>
                <Link/>
              </el-icon>
              <span>{{ t('menu.ExtraDomainMappingManagement') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('HostTlsMappingManagement')" index="/config/host-tls-mapping">
              <el-icon>
                <Link/>
              </el-icon>
              <span>{{ t('menu.HostTlsMappingManagement') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('CountryFlagDeployManagement')" index="/config/country-flag-deploy">
              <el-icon>
                <Picture/>
              </el-icon>
              <span>{{ t('menu.CountryFlagDeployManagement') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('DbBackupCfgManagement')" index="/config/db-backup">
              <el-icon>
                <FolderOpened/>
              </el-icon>
              <span>{{ t('menu.DbBackupCfgManagement') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('DataSyncCfgManagement')" index="/config/data-sync">
              <el-icon>
                <Refresh/>
              </el-icon>
              <span>{{ t('menu.DataSyncCfgManagement') }}</span>
            </el-menu-item>
          </el-sub-menu>
          <el-sub-menu
              v-if="hasMenuPermission('ResourceMonitor') || hasMenuPermission('ProcessDownLogListManagement') || hasMenuPermission('ServerLogExplorer')"
              index="/config/group/ops">
            <template #title>
              <el-icon>
                <Monitor/>
              </el-icon>
              <span>{{ t('menu.ConfigOpsGroup') }}</span>
            </template>
            <el-menu-item v-if="hasMenuPermission('ResourceMonitor')" index="/config/resource-monitor">
              <el-icon>
                <Monitor/>
              </el-icon>
              <span>{{ t('menu.ResourceMonitor') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('ProcessDownLogListManagement')" index="/config/process-down-log">
              <el-icon>
                <Warning/>
              </el-icon>
              <span>{{ t('menu.ProcessDownLogListManagement') }}</span>
            </el-menu-item>
            <el-menu-item v-if="hasMenuPermission('ServerLogExplorer')" index="/config/server-log">
              <el-icon>
                <Search/>
              </el-icon>
              <span>{{ t('menu.ServerLogExplorer') }}</span>
            </el-menu-item>
          </el-sub-menu>
        </el-sub-menu>
        <el-sub-menu
            v-if="hasMenuPermission('GuildProfileManagement') || hasMenuPermission('GuildAnchorDailyLiveManagement')"
            index="/guild-data">
          <template #title>
            <el-icon>
              <Document/>
            </el-icon>
            <span>{{ t('menu.OperationGuildDataGroup') }}</span>
          </template>
          <el-menu-item v-if="hasMenuPermission('GuildProfileManagement')" index="/operation/guild/guild-profile">
            <el-icon>
              <EditPen/>
            </el-icon>
            <span>{{ t('menu.GuildProfileManagement') }}</span>
          </el-menu-item>
          <el-menu-item v-if="hasMenuPermission('GuildAnchorDailyLiveManagement')" index="/operation/guild/guild-anchor-daily-live-list">
            <el-icon>
              <Document/>
            </el-icon>
            <span>{{ t('menu.GuildAnchorDailyLiveManagement') }}</span>
          </el-menu-item>
        </el-sub-menu>
      </el-menu>
    </el-aside>
</template>

<style scoped>
.aside {
  background-color: #ffffff;
  color: #333;
  height: 100vh;
  overflow: hidden;
  box-shadow: 1px 0 6px rgba(0, 0, 0, 0.1);
  transition: all 0.3s ease;
}

.logo {
  height: 60px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #333;
  font-size: 18px;
  font-weight: 600;
  border-bottom: 1px solid #f0f0f0;
  background: #fff;
  transition: all 0.3s ease;
}

.sidebar-menu {
  border: none;
  height: calc(100% - 60px);
  background-color: #ffffff;
  overflow-y: auto;
}

.el-menu {
  border-right: none;
  background-color: #ffffff;
}

.el-sub-menu__title {
  color: #333;
  font-size: 14px;
  height: 48px;
  line-height: 48px;
  display: flex;
  align-items: center;
  padding-left: 20px !important;
  background-color: #fff;
}

.el-sub-menu__title:hover {
  background-color: #f5f7fa !important;
  color: #409eff !important;
}

.el-menu-item {
  color: #666;
  font-size: 14px;
  height: 42px;
  line-height: 42px;
  display: flex;
  align-items: center;
  padding-left: 50px !important;
  background-color: #fff;
}

.el-menu-item:hover {
  background-color: #f5f7fa !important;
  color: #409eff !important;
}

.el-menu-item.is-active {
  background-color: #ecf5ff !important;
  color: #409eff !important;
  border-left: 3px solid #409eff;
  font-weight: 500;
}

.el-sub-menu .el-menu-item {
  color: #666;
  padding-left: 65px !important;
  height: 40px;
  line-height: 40px;
}

.el-sub-menu .el-menu-item:hover {
  color: #409eff !important;
}

.el-sub-menu .el-menu-item.is-active {
  color: #409eff !important;
}

.sidebar-menu::-webkit-scrollbar {
  width: 4px;
}

.sidebar-menu::-webkit-scrollbar-thumb {
  background-color: #e0e0e0;
  border-radius: 2px;
}

.sidebar-menu::-webkit-scrollbar-track {
  background-color: #fff;
}
</style>
