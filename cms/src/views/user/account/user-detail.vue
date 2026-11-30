<template>
  <div class="page-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>{{ pageTitle }}</span>
          <el-button @click="goBack">{{ t('pages.userList.back') }}</el-button>
        </div>
      </template>

      <div v-loading="loading">
        <el-empty v-if="!loading && !detail?.account" :description="t('pages.userList.detailNotFound')"/>
        <el-tabs v-else-if="detail" v-model="activeTab">
          <el-tab-pane :label="t('pages.userList.tabBasic')" name="basic">
            <el-tabs v-model="basicSubTab" class="basic-sub-tabs">
              <el-tab-pane :label="t('pages.userList.basicSubTabProfile')" name="profile">
                <el-descriptions :column="1" border>
                  <el-descriptions-item :label="t('common.userId')">{{ detail.account?.id || '-' }}</el-descriptions-item>
                  <el-descriptions-item :label="t('pages.userList.openId')">{{ detail.account?.openId || '-' }}</el-descriptions-item>
                  <el-descriptions-item :label="t('pages.userList.phoneAreaCode')">{{ detail.account?.phoneAreaCode || '-' }}</el-descriptions-item>
                  <el-descriptions-item :label="t('pages.userList.phone')">{{ detail.profile?.phone || '-' }}</el-descriptions-item>
                  <el-descriptions-item :label="t('pages.userList.avatar')">
                    <el-image
                        v-if="detail.profile?.avatar"
                        :preview-src-list="[detail.profile.avatar]"
                        :src="detail.profile.avatar"
                        fit="cover"
                        hide-on-click-modal
                        preview-teleported
                        style="width:48px;height:48px;border-radius:50%"
                    />
                    <span v-else>-</span>
                  </el-descriptions-item>
                  <el-descriptions-item :label="t('common.nickname')">{{ detail.profile?.nickname || '-' }}</el-descriptions-item>
                  <el-descriptions-item :label="t('common.remark')">{{ detail.profile?.remark || '-' }}</el-descriptions-item>
                  <el-descriptions-item :label="t('pages.userList.shareCode')">{{ detail.profile?.shareCode || '-' }}</el-descriptions-item>
                  <el-descriptions-item :label="t('pages.userList.gender')">{{ genderLabel(detail.profile?.gender) }}</el-descriptions-item>
                  <el-descriptions-item :label="t('pages.userList.birthday')">{{ formatDate(detail.profile?.birthday) }}</el-descriptions-item>
                </el-descriptions>
              </el-tab-pane>

              <el-tab-pane :label="t('pages.userList.basicSubTabIdentity')" name="identity">
                <el-descriptions :column="1" border>
                  <el-descriptions-item :label="t('pages.userList.userType')">
                    <el-tag>{{ userTypeLabel(detail.profile?.userType) }}</el-tag>
                  </el-descriptions-item>
                  <el-descriptions-item :label="t('pages.userList.isAnchor')">
                    <el-tag :type="detail.profile?.isAnchor ? 'success' : 'info'">
                      {{ detail.profile?.isAnchor ? t('common.yes') : t('common.no') }}
                    </el-tag>
                  </el-descriptions-item>
                  <el-descriptions-item :label="t('pages.userList.inviterId')">
                    <el-button
                        v-if="hasInviter"
                        link
                        type="primary"
                        @click="openInviterDetail"
                    >
                      {{ detail.profile?.inviterId }}
                    </el-button>
                    <span v-else>-</span>
                  </el-descriptions-item>
                  <el-descriptions-item :label="t('pages.userList.vipLevel')">{{ detail.profile?.vipLevel ?? '-' }}</el-descriptions-item>
                  <el-descriptions-item :label="t('pages.userList.guildId')">
                    <el-button
                        v-if="hasGuild"
                        link
                        type="primary"
                        @click="openGuildDetail"
                    >
                      {{ detail.profile?.guildId }}
                    </el-button>
                    <span v-else>-</span>
                  </el-descriptions-item>
                  <el-descriptions-item :label="t('pages.userList.guildName')">
                    <el-button
                        v-if="hasGuild"
                        link
                        type="primary"
                        @click="openGuildDetail"
                    >
                      {{ detail.profile?.guildName || '-' }}
                    </el-button>
                    <span v-else>-</span>
                  </el-descriptions-item>
                  <el-descriptions-item v-if="showBotAnchorStatus" :label="t('pages.userList.botAnchorStatus')">
                    {{ botAnchorStatusLabel(detail.profile?.botAnchorStatus) }}
                  </el-descriptions-item>
                  <el-descriptions-item :label="t('pages.userList.liveRoomId')">{{ detail.profile?.liveRoomId || '-' }}</el-descriptions-item>
                  <el-descriptions-item :label="t('pages.userList.liveRoomVer')">{{ detail.profile?.liveRoomVer || '-' }}</el-descriptions-item>
                </el-descriptions>
              </el-tab-pane>

              <el-tab-pane :label="t('pages.userList.basicSubTabLogin')" name="login">
                <el-descriptions :column="1" border>
                  <el-descriptions-item :label="t('pages.userList.boundEmail')">
                    {{ detail.userExt?.email || '-' }}
                  </el-descriptions-item>
                  <el-descriptions-item :label="t('pages.userList.clientType')">
                    {{ clientTypeLabel }}
                  </el-descriptions-item>
                  <el-descriptions-item :label="t('pages.userList.h5DownloadChannelName')">
                    {{ h5DownloadChannelNameLabel }}
                  </el-descriptions-item>
                  <el-descriptions-item :label="t('pages.userList.landingPageDownloadChannelName')">
                    {{ landingPageDownloadChannelNameLabel }}
                  </el-descriptions-item>
                  <el-descriptions-item :label="t('pages.userList.lastLoginTime')">{{ formatDate(detail.profile?.lastLoginTime) }}</el-descriptions-item>
                  <el-descriptions-item :label="t('pages.userList.ip')">{{ detail.account?.ip || '-' }}</el-descriptions-item>
                  <el-descriptions-item :label="t('pages.userList.loginCountry')">{{ detail.account?.loginCountry || '-' }}</el-descriptions-item>
                  <el-descriptions-item :label="t('pages.userList.registerIp')">{{ detail.account?.registerIp || '-' }}</el-descriptions-item>
                  <el-descriptions-item :label="t('pages.userList.registerCountry')">{{ detail.account?.registerCountry || '-' }}</el-descriptions-item>
                  <el-descriptions-item :label="t('pages.userList.registeredAt')">{{ formatDate(detail.account?.createdAt) }}</el-descriptions-item>
                  <el-descriptions-item :label="t('pages.userList.profileUpdatedAt')">{{ formatDate(detail.profile?.updatedAt) }}</el-descriptions-item>
                </el-descriptions>
              </el-tab-pane>

              <el-tab-pane :label="t('pages.userList.basicSubTabStatus')" name="status">
                <el-descriptions :column="1" border>
                  <el-descriptions-item :label="t('pages.userList.banStatus')">
                    <el-tag v-if="detail.account?.ban" type="danger">{{ t('pages.userList.banned') }}</el-tag>
                    <el-tag v-else type="success">{{ t('common.normal') }}</el-tag>
                  </el-descriptions-item>
                  <el-descriptions-item :label="t('pages.userList.banTime')">{{ formatDate(detail.account?.banApplyTime) }}</el-descriptions-item>
                  <el-descriptions-item :label="t('pages.userList.banAppliedAt')">{{ formatDate(detail.account?.banTime) }}</el-descriptions-item>
                  <el-descriptions-item :label="t('pages.userList.cancelStatus')">
                    <el-tag v-if="detail.account?.cancel" type="warning">{{ t('pages.userList.canceled') }}</el-tag>
                    <el-tag v-else type="success">{{ t('common.normal') }}</el-tag>
                  </el-descriptions-item>
                </el-descriptions>
              </el-tab-pane>

              <el-tab-pane :label="t('pages.userList.basicSubTabRechargeInfo')" name="rechargeInfo">
                <el-descriptions :column="1" border>
                  <el-descriptions-item :label="t('pages.rechargeOrderList.payName')">
                    {{ detail.channelPayProfile?.name || '-' }}
                  </el-descriptions-item>
                  <el-descriptions-item :label="t('pages.rechargeOrderList.payEmail')">
                    {{ detail.channelPayProfile?.email || '-' }}
                  </el-descriptions-item>
                </el-descriptions>
              </el-tab-pane>

              <el-tab-pane :label="t('pages.userList.basicSubTabWithdrawPayout')" name="withdrawPayout">
                <el-empty v-if="!detail.withdrawPayout" :description="t('pages.userList.noData')"/>
                <el-descriptions v-else :column="1" border>
                  <el-descriptions-item :label="t('pages.guildList.transferCountry')">
                    {{ detail.withdrawPayout.countryCode || '-' }}
                  </el-descriptions-item>
                  <el-descriptions-item :label="t('pages.guildList.transferCurrency')">
                    {{ detail.withdrawPayout.currency || '-' }}
                  </el-descriptions-item>
                  <el-descriptions-item :label="t('pages.guildList.transferAccountType')">
                    {{ detail.withdrawPayout.accountType || '-' }}
                  </el-descriptions-item>
                  <el-descriptions-item :label="t('pages.guildList.transferBankCode')">
                    {{ detail.withdrawPayout.bankCode || '-' }}
                  </el-descriptions-item>
                  <el-descriptions-item :label="t('pages.guildList.transferBankName')">
                    {{ detail.withdrawPayout.bankName || '-' }}
                  </el-descriptions-item>
                  <el-descriptions-item :label="t('pages.guildList.transferPayeeName')">
                    {{ detail.withdrawPayout.payeeName || '-' }}
                  </el-descriptions-item>
                  <el-descriptions-item :label="t('pages.guildList.transferPhone')">
                    {{ detail.withdrawPayout.phone || '-' }}
                  </el-descriptions-item>
                  <el-descriptions-item :label="t('pages.guildList.transferEmail')">
                    {{ detail.withdrawPayout.email || '-' }}
                  </el-descriptions-item>
                  <el-descriptions-item :label="t('pages.guildList.transferAccountNo')">
                    {{ detail.withdrawPayout.accountNo || '-' }}
                  </el-descriptions-item>
                  <el-descriptions-item
                      v-if="detail.withdrawPayout.identifyType"
                      :label="t('pages.guildList.transferIdentifyType')"
                  >
                    {{ detail.withdrawPayout.identifyType }}
                  </el-descriptions-item>
                  <el-descriptions-item
                      v-if="detail.withdrawPayout.address1"
                      :label="t('pages.guildList.transferAddress1')"
                  >
                    {{ detail.withdrawPayout.address1 }}
                  </el-descriptions-item>
                  <el-descriptions-item
                      v-if="detail.withdrawPayout.address2"
                      :label="t('pages.guildList.transferAddress2')"
                  >
                    {{ detail.withdrawPayout.address2 }}
                  </el-descriptions-item>
                  <el-descriptions-item
                      v-if="detail.withdrawPayout.address3"
                      :label="t('pages.guildList.transferAddress3')"
                  >
                    {{ detail.withdrawPayout.address3 }}
                  </el-descriptions-item>
                  <el-descriptions-item
                      v-if="detail.withdrawPayout.postalCode"
                      :label="t('pages.guildList.transferPostalCode')"
                  >
                    {{ detail.withdrawPayout.postalCode }}
                  </el-descriptions-item>
                  <el-descriptions-item :label="t('common.remark')">
                    {{ detail.withdrawPayout.remark || '-' }}
                  </el-descriptions-item>
                  <el-descriptions-item :label="t('common.updatedAt')">
                    {{ detail.withdrawPayout.updatedAt || '-' }}
                  </el-descriptions-item>
                </el-descriptions>
              </el-tab-pane>

              <el-tab-pane :label="t('pages.userList.basicSubTabAttribution')" name="attribution">
                <el-empty
                    v-if="!hasRegisterUrlAttr && !hasPromotionAttribution"
                    :description="t('pages.userList.attributionEmpty')"
                />
                <div v-else class="attribution-panel">
                  <div class="attribution-section">
                    <div class="attribution-section-title">{{ t('pages.userList.registerUrlAttrSection') }}</div>
                    <el-empty
                        v-if="!hasRegisterUrlAttr"
                        :description="t('pages.userList.registerUrlAttrEmpty')"
                    />
                    <el-descriptions v-else :column="1" border>
                      <el-descriptions-item :label="t('pages.userList.registerUrlAttrType')">
                        {{ detail.registerUrlAttr?.type || '-' }}
                      </el-descriptions-item>
                      <el-descriptions-item :label="t('pages.userList.registerUrlAttrCh')">
                        {{ detail.registerUrlAttr?.ch || '-' }}
                      </el-descriptions-item>
                      <el-descriptions-item :label="t('pages.userList.registerUrlAttrTjUserId')">
                        {{ detail.registerUrlAttr?.tjuserid || '-' }}
                      </el-descriptions-item>
                      <el-descriptions-item :label="t('pages.userList.registerUrlAttrAcceptReported')">
                        <el-tag :type="detail.registerUrlAttr?.acceptReported ? 'success' : 'info'" size="small">
                          {{
                            detail.registerUrlAttr?.acceptReported
                                ? t('pages.userList.registerUrlAttrAcceptReportedYes')
                                : t('pages.userList.registerUrlAttrAcceptReportedNo')
                          }}
                        </el-tag>
                      </el-descriptions-item>
                      <el-descriptions-item :label="t('common.createdAt')">
                        {{ formatDate(detail.registerUrlAttr?.createdAt) }}
                      </el-descriptions-item>
                      <el-descriptions-item :label="t('common.updatedAt')">
                        {{ formatDate(detail.registerUrlAttr?.updatedAt) }}
                      </el-descriptions-item>
                    </el-descriptions>
                  </div>
                  <div class="attribution-section">
                    <div class="attribution-section-title">{{ t('pages.userList.promotionAttributionSection') }}</div>
                    <el-empty
                        v-if="!hasPromotionAttribution"
                        :description="t('pages.userList.promotionAttributionEmpty')"
                    />
                    <el-descriptions v-else :column="1" border>
                      <el-descriptions-item :label="t('pages.userList.promotionUrlChannelCode')">
                        {{ detail.promotionAttribution?.promotionChannelCode || '-' }}
                      </el-descriptions-item>
                      <el-descriptions-item :label="t('pages.userList.promotionUrlChannelName')">
                        {{ detail.promotionAttribution?.promotionUrlChannelName || '-' }}
                      </el-descriptions-item>
                      <el-descriptions-item :label="t('pages.userList.h5AppChannelCode')">
                        {{ detail.promotionAttribution?.h5AppChannelCode || '-' }}
                      </el-descriptions-item>
                      <el-descriptions-item :label="t('pages.userList.promotionLandingUrl')">
                        {{ detail.promotionAttribution?.promotionLandingUrl || '-' }}
                      </el-descriptions-item>
                      <el-descriptions-item :label="t('pages.userList.promotionUrlApkDownload')">
                        {{ detail.promotionAttribution?.promotionUrlApkDownloadUrl || '-' }}
                      </el-descriptions-item>
                      <el-descriptions-item :label="t('pages.userList.apkChannelCode')">
                        {{ detail.promotionAttribution?.apkChannelCode || '-' }}
                      </el-descriptions-item>
                      <el-descriptions-item :label="t('pages.userList.apkChannelName')">
                        {{ detail.promotionAttribution?.apkChannelName || '-' }}
                      </el-descriptions-item>
                      <el-descriptions-item :label="t('pages.userList.apkChannelApkDownload')">
                        {{ detail.promotionAttribution?.apkChannelApkDownloadUrl || '-' }}
                      </el-descriptions-item>
                    </el-descriptions>
                  </div>
                </div>
              </el-tab-pane>

              <el-tab-pane :label="t('pages.userList.basicSubTabAppsFlyerAttribution')" name="appsFlyerAttribution">
                <el-empty
                    v-if="!hasAppsFlyerAttributionReports"
                    :description="t('pages.userList.appsFlyerAttributionEmpty')"
                />
                <el-table
                    v-else
                    :data="detail.appsFlyerAttributionReports"
                    border
                    stripe
                    style="width: 100%"
                >
                  <el-table-column :label="t('common.createdAt')" min-width="168">
                    <template #default="{ row }">{{ formatDate(row.createdAt) }}</template>
                  </el-table-column>
                  <el-table-column
                      :label="t('pages.userList.packageName')"
                      min-width="140"
                      prop="packageName"
                      show-overflow-tooltip
                  />
                  <el-table-column :label="t('pages.userList.appsFlyerAttributionEnabled')" width="100">
                    <template #default="{ row }">
                      <el-tag :type="row.attributionEnabled ? 'success' : 'info'" size="small">
                        {{ row.attributionEnabled ? t('common.yes') : t('common.no') }}
                      </el-tag>
                    </template>
                  </el-table-column>
                  <el-table-column
                      :label="t('pages.userList.appsFlyerAttributionSource')"
                      min-width="88"
                      prop="source"
                      show-overflow-tooltip
                  />
                  <el-table-column
                      :label="t('pages.userList.appsFlyerAttributionMediaSource')"
                      min-width="140"
                      prop="mediaSource"
                      show-overflow-tooltip
                  />
                  <el-table-column
                      :label="t('pages.userList.appsFlyerAttributionCampaign')"
                      min-width="140"
                      prop="campaign"
                      show-overflow-tooltip
                  />
                  <el-table-column
                      :label="t('pages.userList.appsFlyerAttributionCreativeId')"
                      min-width="120"
                      prop="creativeId"
                      show-overflow-tooltip
                  />
                  <el-table-column
                      :label="t('pages.userList.appsFlyerAttributionDevKey')"
                      min-width="160"
                      prop="appsFlyerDevKey"
                      show-overflow-tooltip
                  />
                  <el-table-column
                      :label="t('pages.userList.appsFlyerAttributionWebViewUserAgent')"
                      min-width="200"
                      prop="webViewUserAgent"
                      show-overflow-tooltip
                  />
                  <el-table-column
                      :label="t('pages.userList.appsFlyerAttributionAdvertisingId')"
                      min-width="160"
                      prop="advertisingId"
                      show-overflow-tooltip
                  />
                </el-table>
              </el-tab-pane>
            </el-tabs>
          </el-tab-pane>

          <el-tab-pane :label="t('pages.userList.tabWallet')" name="wallet">
            <div class="wallet-panel">
              <div class="wallet-balance-card wallet-balance-gold">
                <div class="wallet-balance-label">{{ t('pages.userList.goldBalance') }}</div>
                <div class="wallet-balance-value">{{ formatWalletBalance(detail.wallet?.gold) }}</div>
              </div>
              <div class="wallet-balance-card wallet-balance-diamond">
                <div class="wallet-balance-label">{{ t('pages.userList.diamondBalance') }}</div>
                <div class="wallet-balance-value">{{ formatWalletBalance(detail.wallet?.diamond) }}</div>
              </div>
            </div>
          </el-tab-pane>

          <el-tab-pane :label="t('pages.userList.tabUserExt')" name="userExt">
            <el-empty v-if="!detail.userExt" :description="t('pages.userList.noData')"/>
            <el-descriptions v-else :column="1" border>
              <el-descriptions-item :label="t('pages.userList.canRank')">
                <el-tag :type="detail.userExt.canRank !== false ? 'success' : 'info'">
                  {{ detail.userExt.canRank !== false ? t('common.yes') : t('common.no') }}
                </el-tag>
              </el-descriptions-item>
              <el-descriptions-item :label="t('pages.userList.prettyId')">{{ detail.userExt.prettyId || '-' }}</el-descriptions-item>
              <el-descriptions-item :label="t('pages.userList.packageName')">{{ detail.userExt.packageName || '-' }}</el-descriptions-item>
              <el-descriptions-item :label="t('pages.userList.appVersion')">{{ detail.userExt.appVersion || '-' }}</el-descriptions-item>
              <el-descriptions-item :label="t('pages.userList.followCount')">{{ detail.userExt.followCount ?? '-' }}</el-descriptions-item>
              <el-descriptions-item :label="t('pages.userList.followerCount')">{{ detail.userExt.followerCount ?? '-' }}</el-descriptions-item>
              <el-descriptions-item :label="t('pages.userList.rechargeWhitelist')">
                <el-tag :type="detail.userExt.rechargeWhitelist ? 'success' : 'info'">
                  {{ detail.userExt.rechargeWhitelist ? t('common.yes') : t('common.no') }}
                </el-tag>
              </el-descriptions-item>
              <el-descriptions-item :label="t('pages.userList.shortVideoUnsettledIncome')">
                <span class="money-amount">{{ formatWalletBalance(detail.userExt.shortVideoUnsettledIncome) }}</span>
              </el-descriptions-item>
              <el-descriptions-item :label="t('pages.userList.cancelCode')">{{ detail.userExt.cancelCode || '-' }}</el-descriptions-item>
              <el-descriptions-item :label="t('pages.userList.cancelCodeExpireAt')">{{ formatDate(detail.userExt.cancelCodeExpireAt) }}</el-descriptions-item>
              <el-descriptions-item :label="t('pages.userList.extUpdatedAt')">{{ formatDate(detail.userExt.updatedAt) }}</el-descriptions-item>
            </el-descriptions>
          </el-tab-pane>

          <el-tab-pane :label="t('pages.userList.tabCumulativeStat')" name="cumulativeStat">
            <div>
              <div class="wallet-panel">
                <div class="wallet-balance-card stat-recharge">
                  <div class="wallet-balance-label">{{ t('pages.userList.totalRecharge') }}</div>
                  <div class="wallet-balance-value">{{ formatWalletBalance(cumulativeStat.totalRecharge) }}</div>
                </div>
                <div class="wallet-balance-card stat-withdraw">
                  <div class="wallet-balance-label">{{ t('pages.userList.totalWithdraw') }}</div>
                  <div class="wallet-balance-value">{{ formatWalletBalance(cumulativeStat.totalWithdraw) }}</div>
                </div>
                <div class="wallet-balance-card stat-pay-count">
                  <div class="wallet-balance-label">{{ t('pages.userList.totalPayCount') }}</div>
                  <div class="wallet-balance-value">{{ formatStatCount(cumulativeStat.totalPayCount) }}</div>
                </div>
                <div class="wallet-balance-card stat-diamond-consume">
                  <div class="wallet-balance-label">{{ t('pages.userList.totalDiamondConsume') }}</div>
                  <div class="wallet-balance-value">{{ formatWalletBalance(cumulativeStat.totalDiamondConsume) }}</div>
                </div>
                <div class="wallet-balance-card stat-gold-consume">
                  <div class="wallet-balance-label">{{ t('pages.userList.totalGoldConsume') }}</div>
                  <div class="wallet-balance-value">{{ formatWalletBalance(cumulativeStat.totalGoldConsume) }}</div>
                </div>
              </div>
              <div class="stat-updated-at">
                {{ t('pages.userList.statUpdatedAt') }}：{{ formatDate(cumulativeStat.updatedAt) }}
              </div>
            </div>
          </el-tab-pane>

          <el-tab-pane :label="t('pages.userList.tabLoginDevice')" name="loginDevice">
            <el-empty v-if="!detail.loginDevice" :description="t('pages.userList.noData')"/>
            <el-descriptions v-else :column="1" border>
              <el-descriptions-item :label="t('pages.userList.deviceType')">{{ detail.loginDevice.deviceType || '-' }}</el-descriptions-item>
              <el-descriptions-item :label="t('pages.userList.deviceModel')">{{ detail.loginDevice.deviceModel || '-' }}</el-descriptions-item>
              <el-descriptions-item :label="t('pages.userList.cpuModel')">{{ detail.loginDevice.cpuModel || '-' }}</el-descriptions-item>
              <el-descriptions-item :label="t('pages.userList.osVersion')">{{ detail.loginDevice.osVersion || '-' }}</el-descriptions-item>
              <el-descriptions-item :label="t('pages.userList.appVersion')">{{ detail.loginDevice.appVersion || '-' }}</el-descriptions-item>
              <el-descriptions-item :label="t('pages.userList.deviceId')">{{ detail.loginDevice.deviceId || '-' }}</el-descriptions-item>
              <el-descriptions-item :label="t('pages.userList.deviceUpdatedAt')">{{ formatDate(detail.loginDevice.updatedAt) }}</el-descriptions-item>
            </el-descriptions>
          </el-tab-pane>

          <el-tab-pane v-if="canViewRechargeOrderList" :label="t('pages.userList.tabRechargeOrder')" name="rechargeOrder">
            <RechargeOrderPanel :active="activeTab === 'rechargeOrder'" :user-id="userId"/>
          </el-tab-pane>

          <el-tab-pane v-if="canViewInviteeList" :label="t('pages.userList.tabInvitee')" name="invitee">
            <InviteePanel :active="activeTab === 'invitee'" :user-id="userId"/>
          </el-tab-pane>

          <el-tab-pane v-if="canViewCurrencyLog" :label="t('pages.userList.tabCurrencyLog')" name="currencyLog">
            <CurrencyLogPanel
                :active="activeTab === 'currencyLog'"
                :user-id="userId"
            />
          </el-tab-pane>

          <el-tab-pane v-if="canViewGameLogGroup" :label="t('pages.userList.tabGameLogGroup')" name="gameLogGroup">
            <el-tabs v-model="gameLogSubTab" class="basic-sub-tabs">
              <el-tab-pane
                  v-if="canViewGameBetLog"
                  :label="t('pages.userList.tabGameBetLog')"
                  name="gameBetLog"
              >
                <GameLogPanel
                    :active="activeTab === 'gameLogGroup' && gameLogSubTab === 'gameBetLog'"
                    export-permission="exportGameBetLog"
                    log-type="bet"
                    :user-id="userId"
                />
              </el-tab-pane>
              <el-tab-pane
                  v-if="canViewGameWinLog"
                  :label="t('pages.userList.tabGameWinLog')"
                  name="gameWinLog"
              >
                <GameLogPanel
                    :active="activeTab === 'gameLogGroup' && gameLogSubTab === 'gameWinLog'"
                    export-permission="exportGameWinLog"
                    log-type="win"
                    :user-id="userId"
                />
              </el-tab-pane>
            </el-tabs>
          </el-tab-pane>

          <el-tab-pane v-if="canViewShortVideoGroup" :label="t('pages.userList.tabShortVideoGroup')" name="shortVideoGroup">
            <el-tabs v-model="shortVideoSubTab" class="basic-sub-tabs">
              <el-tab-pane
                  v-if="canViewShortVideo"
                  :label="t('pages.userList.tabShortVideo')"
                  name="shortVideo"
              >
                <ShortVideoPanel
                    :active="activeTab === 'shortVideoGroup' && shortVideoSubTab === 'shortVideo'"
                    :user-id="userId"
                />
              </el-tab-pane>
              <el-tab-pane
                  v-if="canViewShortVideoWatch"
                  :label="t('pages.userList.tabShortVideoWatch')"
                  name="shortVideoWatch"
              >
                <ShortVideoWatchPanel
                    :active="activeTab === 'shortVideoGroup' && shortVideoSubTab === 'shortVideoWatch'"
                    :user-id="userId"
                />
              </el-tab-pane>
              <el-tab-pane
                  v-if="canViewShortVideoPurchase"
                  :label="t('pages.userList.tabShortVideoPurchase')"
                  name="shortVideoPurchase"
              >
                <ShortVideoWatchPanel
                    :active="activeTab === 'shortVideoGroup' && shortVideoSubTab === 'shortVideoPurchase'"
                    only-paid
                    :user-id="userId"
                />
              </el-tab-pane>
              <el-tab-pane
                  v-if="canViewShortVideoAuthorSettlementLog"
                  :label="t('pages.userList.tabShortVideoAuthorSettlementLog')"
                  name="shortVideoAuthorSettlementLog"
              >
                <ShortVideoAuthorSettlementLogPanel
                    :active="activeTab === 'shortVideoGroup' && shortVideoSubTab === 'shortVideoAuthorSettlementLog'"
                    :user-id="userId"
                />
              </el-tab-pane>
            </el-tabs>
          </el-tab-pane>

        </el-tabs>
      </div>
    </el-card>
  </div>
</template>

<script lang="ts" setup>
import {computed, onActivated, ref, watch} from 'vue'
import {useI18n} from 'vue-i18n'
import {useRoute, useRouter} from 'vue-router'
import {ElMessage} from 'element-plus'
import {accountApi} from '@/api'
import CurrencyLogPanel from './user-detail-currency-log-panel.vue'
import InviteePanel from './user-detail-invitee-panel.vue'
import RechargeOrderPanel from './user-detail-recharge-order-panel.vue'
import GameLogPanel from './user-detail-game-log-panel.vue'
import ShortVideoAuthorSettlementLogPanel from './user-detail-short-video-author-settlement-log-panel.vue'
import ShortVideoWatchPanel from './user-detail-short-video-watch-panel.vue'
import ShortVideoPanel from '../anchor/anchor-detail-short-video-panel.vue'
import type {UserCumulativeStatDetailItem, UserDetail} from '@/types/api.ts'
import {formatStatCount, formatWalletBalance} from '@/utils/number-format'
import {usePagePermission} from '@/composables/usePagePermission'
import {formatServerDateTime as formatDate} from '@/utils/server-datetime'

const {t} = useI18n()
const {can} = usePagePermission('UserDetail')
const canViewRechargeOrderList = computed(() => can('rechargeOrderList'))
const canViewInviteeList = computed(() => can('inviteeList'))
const canViewCurrencyLog = computed(() => can('goldLog') || can('diamondLog'))
const canViewGameBetLog = computed(() => can('gameBetLog'))
const canViewGameWinLog = computed(() => can('gameWinLog'))
const canViewGameLogGroup = computed(() => canViewGameBetLog.value || canViewGameWinLog.value)
const canViewShortVideo = computed(() => can('shortVideo'))
const canViewShortVideoWatch = computed(() => can('shortVideoWatch'))
const canViewShortVideoPurchase = computed(() => can('shortVideoPurchase'))
const canViewShortVideoAuthorSettlementLog = computed(() => can('shortVideoAuthorSettlementLog'))
const canViewShortVideoGroup = computed(() =>
    canViewShortVideo.value
    || canViewShortVideoWatch.value
    || canViewShortVideoPurchase.value
    || canViewShortVideoAuthorSettlementLog.value)
const route = useRoute()
const router = useRouter()

const loading = ref(false)
const detail = ref<UserDetail | null>(null)
const activeTab = ref('basic')
const basicSubTab = ref('profile')

type GameLogSubTab = 'gameBetLog' | 'gameWinLog'

const defaultGameLogSubTab = (): GameLogSubTab => {
  if (canViewGameBetLog.value) return 'gameBetLog'
  return 'gameWinLog'
}

const gameLogSubTab = ref<GameLogSubTab>(defaultGameLogSubTab())

type ShortVideoSubTab = 'shortVideo' | 'shortVideoWatch' | 'shortVideoPurchase' | 'shortVideoAuthorSettlementLog'

const defaultShortVideoSubTab = (): ShortVideoSubTab => {
  if (canViewShortVideo.value) return 'shortVideo'
  if (canViewShortVideoWatch.value) return 'shortVideoWatch'
  if (canViewShortVideoPurchase.value) return 'shortVideoPurchase'
  return 'shortVideoAuthorSettlementLog'
}

const shortVideoSubTab = ref<ShortVideoSubTab>(defaultShortVideoSubTab())

const USER_TYPE_BOT_ANCHOR = 2

const userId = computed(() => String(route.query.id || '').trim())

const h5DownloadChannelNameRaw = computed(() =>
  (detail.value?.promotionAttribution?.promotionUrlChannelName ?? '').trim(),
)

const landingPageDownloadChannelNameRaw = computed(() =>
  (
    detail.value?.promotionAttribution?.apkChannelName
    ?? detail.value?.userExt?.apkPromotionChannelName
    ?? ''
  ).trim(),
)

const bothPromotionDownloadChannelsEmpty = computed(
  () => !h5DownloadChannelNameRaw.value && !landingPageDownloadChannelNameRaw.value,
)

const hasRegisterUrlAttr = computed(() => {
  const row = detail.value?.registerUrlAttr
  if (!row) return false
  return Boolean(
    (row.type ?? '').trim()
    || (row.ch ?? '').trim()
    || (row.tjuserid ?? '').trim(),
  )
})

const hasAppsFlyerAttributionReports = computed(
  () => (detail.value?.appsFlyerAttributionReports?.length ?? 0) > 0,
)

const hasPromotionAttribution = computed(() => {
  const row = detail.value?.promotionAttribution
  if (!row) return false
  return Boolean(
    (row.promotionChannelCode ?? 0) > 0
    || (row.promotionUrlChannelName ?? '').trim()
    || (row.h5AppChannelCode ?? '').trim()
    || (row.promotionLandingUrl ?? '').trim()
    || (row.promotionUrlApkDownloadUrl ?? '').trim()
    || (row.apkChannelCode ?? '').trim()
    || (row.apkChannelName ?? '').trim()
    || (row.apkChannelApkDownloadUrl ?? '').trim(),
  )
})

const officialSiteChannelLabel = computed(() => t('pages.userList.officialSiteChannelName'))

const h5DownloadChannelNameLabel = computed(() => {
  if (bothPromotionDownloadChannelsEmpty.value) {
    return officialSiteChannelLabel.value
  }
  return h5DownloadChannelNameRaw.value || '-'
})

const landingPageDownloadChannelNameLabel = computed(() => {
  if (bothPromotionDownloadChannelsEmpty.value) {
    return officialSiteChannelLabel.value
  }
  return landingPageDownloadChannelNameRaw.value || '-'
})

// 客户端类型：仅注册时请求头 X-Platform（android/ios/web）
const clientTypeLabel = computed(() => {
  const platform = (detail.value?.userExt?.registerClientPlatform ?? '').trim().toLowerCase()
  if (platform === 'android') {
    return t('pages.userList.registerClientPlatformAndroid')
  }
  if (platform === 'ios') {
    return t('pages.userList.registerClientPlatformIos')
  }
  if (platform === 'web') {
    return t('pages.userList.registerClientPlatformWeb')
  }
  return platform || '-'
})

const showBotAnchorStatus = computed(() => detail.value?.profile?.userType === USER_TYPE_BOT_ANCHOR)

const hasGuild = computed(() => {
  const guildId = detail.value?.profile?.guildId
  if (guildId == null || guildId === '') {
    return false
  }
  return Number(guildId) !== 0
})

const hasInviter = computed(() => {
  const inviterId = detail.value?.profile?.inviterId
  if (inviterId == null || inviterId === '') {
    return false
  }
  return String(inviterId) !== '0'
})

const openInviterDetail = () => {
  const inviterId = detail.value?.profile?.inviterId
  if (!inviterId || String(inviterId) === '0') {
    return
  }
  router.push({
    name: 'UserDetail',
    query: {id: String(inviterId)},
  })
}

const openGuildDetail = () => {
  const guildId = detail.value?.profile?.guildId
  if (!guildId || Number(guildId) === 0) {
    return
  }
  router.push({
    name: 'GuildDetail',
    query: {id: String(guildId)},
  })
}

const cumulativeStat = computed<UserCumulativeStatDetailItem>(() => detail.value?.cumulativeStat ?? {})

const pageTitle = computed(() => {
  if (detail.value?.profile?.nickname) {
    return t('pages.userList.detailTitleWithName', {name: detail.value.profile.nickname})
  }
  if (userId.value) {
    return t('pages.userList.detailTitleWithId', {id: userId.value})
  }
  return t('pages.userList.detailTitle')
})

const userTypeLabelMap = computed<Record<number, string>>(() => ({
  0: t('pages.userList.userTypeNormal'),
  1: t('pages.userList.userTypeAnchor'),
  2: t('pages.userList.userTypeBotAnchor'),
  3: t('pages.userList.userTypeBotViewer'),
  4: t('pages.userList.userTypeTester'),
  5: t('pages.userList.userTypeCmsAuthor'),
  7: t('pages.userList.userTypeSeniorAnchor'),
}))

const userTypeLabel = (userType?: number) => {
  if (userType === undefined || userType === null) return '-'
  return userTypeLabelMap.value[userType] || t('pages.userList.userTypeNormal')
}

const genderLabel = (gender?: number) => {
  if (gender === 1) return t('pages.userList.genderMale')
  if (gender === 2) return t('pages.userList.genderFemale')
  if (gender === 0) return t('pages.userList.genderUnknown')
  return '-'
}

const botAnchorStatusLabel = (status?: number) => {
  if (status === 1) return t('pages.userList.botAnchorEnabled')
  if (status === 0) return t('pages.userList.botAnchorDisabled')
  return '-'
}

const isUserDetailRoute = () => route.name === 'UserDetail'

const fetchDetail = async () => {
  if (!isUserDetailRoute()) {
    return
  }
  if (!userId.value) {
    detail.value = null
    return
  }
  loading.value = true
  try {
    detail.value = await accountApi.getUserDetail(userId.value)
    if (!detail.value?.account) {
      ElMessage.warning(t('pages.userList.detailNotFound'))
    }
  } catch (error) {
    console.error('Failed to load user detail:', error)
    detail.value = null
    ElMessage.error(t('pages.userList.detailFetchFailed'))
  } finally {
    loading.value = false
  }
}

const goBack = () => {
  if (window.history.length > 1) {
    router.back()
    return
  }
  router.push({name: 'UserList'})
}

watch(userId, (_id, prev) => {
  if (!isUserDetailRoute()) {
    return
  }
  if (prev !== undefined) {
    activeTab.value = 'basic'
    basicSubTab.value = 'profile'
    gameLogSubTab.value = defaultGameLogSubTab()
    shortVideoSubTab.value = defaultShortVideoSubTab()
    fetchDetail()
  }
})

onActivated(() => {
  if (!isUserDetailRoute()) {
    return
  }
  fetchDetail()
})
</script>

<style scoped>
.card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.basic-sub-tabs :deep(.el-tabs__header) {
  margin-bottom: 16px;
}

.attribution-panel {
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.attribution-section-title {
  margin-bottom: 12px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.wallet-panel {
  display: flex;
  flex-wrap: wrap;
  gap: 16px;
}

.wallet-balance-card {
  flex: 1 1 240px;
  max-width: 360px;
  padding: 20px 24px;
  border-radius: 8px;
  border: 1px solid var(--el-border-color-light);
  background: var(--el-fill-color-blank);
}

.wallet-balance-label {
  font-size: 14px;
  color: var(--el-text-color-secondary);
  margin-bottom: 12px;
}

.wallet-balance-value {
  font-size: 28px;
  font-weight: 600;
  line-height: 1.2;
  font-variant-numeric: tabular-nums;
  word-break: break-all;
}

.wallet-balance-gold .wallet-balance-value {
  color: #d48806;
}

.wallet-balance-diamond .wallet-balance-value {
  color: #1677ff;
}

.stat-recharge .wallet-balance-value {
  color: #389e0d;
}

.stat-withdraw .wallet-balance-value {
  color: #cf1322;
}

.stat-pay-count .wallet-balance-value {
  color: #531dab;
}

.stat-diamond-consume .wallet-balance-value {
  color: #1677ff;
}

.stat-gold-consume .wallet-balance-value {
  color: #d48806;
}

.stat-updated-at {
  margin-top: 16px;
  font-size: 13px;
  color: var(--el-text-color-secondary);
}
</style>
