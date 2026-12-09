<template>
  <div class="page-container">
    <el-card v-loading="loading">
      <template #header>
        <div class="card-header">
          <span>{{ t('menu.LiveCfgManagement') }}</span>
        </div>
      </template>

      <el-form ref="formRef" :model="formData" :rules="formRules" class="cfg-form" label-width="180px">
        <el-tabs v-model="activeTab">
          <el-tab-pane :label="t('pages.liveConfig.tabBasic')" name="basic">
            <el-form-item :label="t('pages.liveConfig.paidDanmakuPrice')" prop="paidDanmakuPrice">
              <el-input-number
                  v-model="formData.paidDanmakuPrice"
                  :min="0"
                  :precision="NUMBER_INPUT_DECIMALS"
                  :step="0.0001"
                  controls-position="right"
                  style="width: 220px"
              />
              <span class="form-tip">{{ t('pages.liveConfig.paidDanmakuTip') }}</span>
            </el-form-item>

            <el-form-item :label="t('pages.liveConfig.videoCallTicketEnabled')">
              <el-switch v-model="formData.videoCallTicketEnabled"/>
              <span class="form-tip">{{ t('pages.liveConfig.videoCallTicketEnabledTip') }}</span>
            </el-form-item>

            <el-form-item :label="t('pages.liveConfig.liveRoomCallMinTotalRechargeUsd')" prop="liveRoomCallMinTotalRechargeUsd">
              <el-input-number
                  v-model="formData.liveRoomCallMinTotalRechargeUsd"
                  :min="0"
                  :precision="2"
                  :step="1"
                  controls-position="right"
                  style="width: 220px"
              />
              <span class="form-tip">{{ t('pages.liveConfig.liveRoomCallMinTotalRechargeUsdTip') }}</span>
            </el-form-item>

            <el-form-item :label="t('pages.liveConfig.audienceListRefreshSeconds')" prop="audienceListRefreshSeconds">
              <el-input-number
                  v-model="formData.audienceListRefreshSeconds"
                  :min="1"
                  :precision="0"
                  :step="1"
                  controls-position="right"
                  style="width: 220px"
              />
              <span class="form-tip">{{ t('pages.liveConfig.audienceListRefreshTip') }}</span>
            </el-form-item>

            <el-form-item :label="t('pages.liveConfig.callScreenshotIntervalSeconds')" prop="callScreenshotIntervalSeconds">
              <el-input-number
                  v-model="formData.callScreenshotIntervalSeconds"
                  :min="1"
                  :precision="0"
                  :step="1"
                  controls-position="right"
                  style="width: 220px"
              />
              <span class="form-tip">{{ t('pages.liveConfig.callScreenshotIntervalTip') }}</span>
            </el-form-item>

            <el-form-item :label="t('pages.liveConfig.oneToOneDailyFreeSeconds')">
              <el-input-number
                  v-model="formData.oneToOneDailyFreeSeconds"
                  :min="0"
                  :precision="0"
                  :step="1"
                  controls-position="right"
                  style="width: 220px"
              />
              <span class="form-tip">{{ t('pages.liveConfig.oneToOneDailyFreeSecondsTip') }}</span>
            </el-form-item>

            <el-form-item :label="t('pages.liveConfig.maxAnchorPhotos')" prop="maxAnchorPhotos">
              <el-input-number
                  v-model="formData.maxAnchorPhotos"
                  :min="1"
                  :precision="0"
                  :step="1"
                  controls-position="right"
                  style="width: 220px"
              />
              <span class="form-tip">{{ t('pages.liveConfig.maxAnchorPhotosTip') }}</span>
            </el-form-item>

            <el-form-item :label="t('pages.liveConfig.maxAnchorVideos')" prop="maxAnchorVideos">
              <el-input-number
                  v-model="formData.maxAnchorVideos"
                  :min="1"
                  :precision="0"
                  :step="1"
                  controls-position="right"
                  style="width: 220px"
              />
              <span class="form-tip">{{ t('pages.liveConfig.maxAnchorVideosTip') }}</span>
            </el-form-item>

            <el-form-item :label="t('pages.liveConfig.maxAnchorVideoFileSizeMB')" prop="maxAnchorVideoFileSizeMB">
              <el-input-number
                  v-model="formData.maxAnchorVideoFileSizeMB"
                  :min="1"
                  :precision="0"
                  :step="1"
                  controls-position="right"
                  style="width: 220px"
              />
              <span class="form-tip">{{ t('pages.liveConfig.maxAnchorVideoFileSizeMBTip') }}</span>
            </el-form-item>
          </el-tab-pane>

          <el-tab-pane :label="t('pages.liveConfig.tabStartLive')" name="startLive">
            <el-form-item :label="t('pages.liveConfig.showcaseLiveRoomEnabled')">
              <el-switch v-model="formData.showcaseLiveRoomEnabled"/>
              <span class="form-tip">{{ t('pages.liveConfig.showcaseLiveRoomEnabledTip') }}</span>
            </el-form-item>

            <el-form-item :label="t('pages.liveConfig.gameLiveRoomEnabled')">
              <el-switch v-model="formData.gameLiveRoomEnabled"/>
              <span class="form-tip">{{ t('pages.liveConfig.gameLiveRoomEnabledTip') }}</span>
            </el-form-item>

            <el-form-item :label="t('pages.liveConfig.audienceGameListHidden')">
              <el-switch v-model="formData.audienceGameListHidden"/>
              <span class="form-tip">{{ t('pages.liveConfig.audienceGameListHiddenTip') }}</span>
            </el-form-item>

            <el-form-item :label="t('pages.liveConfig.anchorGameListHidden')">
              <el-switch v-model="formData.anchorGameListHidden"/>
              <span class="form-tip">{{ t('pages.liveConfig.anchorGameListHiddenTip') }}</span>
            </el-form-item>

            <el-form-item :label="t('pages.liveConfig.oneToOneLiveRoomEnabled')">
              <el-switch v-model="formData.oneToOneLiveRoomEnabled"/>
              <span class="form-tip">{{ t('pages.liveConfig.oneToOneLiveRoomEnabledTip') }}</span>
            </el-form-item>

            <el-form-item :label="t('pages.liveConfig.voiceChatLiveRoomEnabled')">
              <el-switch v-model="formData.voiceChatLiveRoomEnabled"/>
              <span class="form-tip">{{ t('pages.liveConfig.voiceChatLiveRoomEnabledTip') }}</span>
            </el-form-item>

            <el-form-item :label="t('pages.liveConfig.personalAnchorAlbumEnabled')">
              <el-switch v-model="formData.personalAnchorAlbumEnabled"/>
              <span class="form-tip">{{ t('pages.liveConfig.personalAnchorAlbumEnabledTip') }}</span>
            </el-form-item>
          </el-tab-pane>
        </el-tabs>

        <el-form-item v-if="metaInfo.updatedAt" :label="t('pages.liveConfig.lastUpdated')">
          <span>{{ metaInfo.updatedAt }}</span>
        </el-form-item>

        <el-form-item>
          <el-button type="primary" @click="handleSave">{{ t('common.saveConfig') }}</el-button>
          <el-button @click="fetchCfg">{{ t('common.refresh') }}</el-button>
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>

<script lang="ts" setup>
import {computed, onMounted, reactive, ref} from 'vue'
import {useI18n} from 'vue-i18n'
import {ElMessage} from 'element-plus'
import {liveCfgApi} from '@/api/modules/liveCfg'
import type {LiveCfg} from '@/types/api'
import {NUMBER_INPUT_DECIMALS, truncateNumber} from '@/utils/number-format'

const {t} = useI18n()
const loading = ref(false)
const formRef = ref()
const activeTab = ref('basic')

const formData = reactive({
  id: '0',
  paidDanmakuPrice: 0,
	videoCallTicketEnabled: true,
	showcaseLiveRoomEnabled: false,
	gameLiveRoomEnabled: false,
	voiceChatLiveRoomEnabled: false,
	oneToOneLiveRoomEnabled: false,
	personalAnchorAlbumEnabled: false,
	audienceListRefreshSeconds: 300,
	callScreenshotIntervalSeconds: 40,
	oneToOneDailyFreeSeconds: 30,
  liveRoomCallMinTotalRechargeUsd: 10,
  maxAnchorPhotos: 100,
  maxAnchorVideos: 100,
  maxAnchorVideoFileSizeMB: 100,
  audienceGameListHidden: false,
  anchorGameListHidden: false,
})

const metaInfo = reactive({
  createdAt: '',
  updatedAt: '',
})

const formRules = computed(() => ({
  paidDanmakuPrice: [
    {required: true, message: t('pages.liveConfig.paidDanmakuRequired'), trigger: 'blur'},
    {type: 'number', min: 0, message: t('pages.liveConfig.priceMinZero'), trigger: 'blur'},
  ],
  audienceListRefreshSeconds: [
    {required: true, message: t('pages.liveConfig.audienceListRefreshRequired'), trigger: 'blur'},
    {type: 'number', min: 1, message: t('pages.liveConfig.audienceListRefreshMin'), trigger: 'blur'},
  ],
  callScreenshotIntervalSeconds: [
    {required: true, message: t('pages.liveConfig.callScreenshotIntervalRequired'), trigger: 'blur'},
    {type: 'number', min: 1, message: t('pages.liveConfig.callScreenshotIntervalMin'), trigger: 'blur'},
  ],
  liveRoomCallMinTotalRechargeUsd: [
    {required: true, message: t('pages.liveConfig.liveRoomCallMinTotalRechargeUsdRequired'), trigger: 'blur'},
    {type: 'number', min: 0, message: t('pages.liveConfig.liveRoomCallMinTotalRechargeUsdMin'), trigger: 'blur'},
  ],
  maxAnchorPhotos: [
    {required: true, message: t('pages.liveConfig.maxAnchorPhotosRequired'), trigger: 'blur'},
    {type: 'number', min: 1, message: t('pages.liveConfig.maxAnchorPhotosMin'), trigger: 'blur'},
  ],
  maxAnchorVideos: [
    {required: true, message: t('pages.liveConfig.maxAnchorVideosRequired'), trigger: 'blur'},
    {type: 'number', min: 1, message: t('pages.liveConfig.maxAnchorVideosMin'), trigger: 'blur'},
  ],
  maxAnchorVideoFileSizeMB: [
    {required: true, message: t('pages.liveConfig.maxAnchorVideoFileSizeMBRequired'), trigger: 'blur'},
    {type: 'number', min: 1, message: t('pages.liveConfig.maxAnchorVideoFileSizeMBMin'), trigger: 'blur'},
  ],
}))

const applyCfg = (cfg: LiveCfg | null | undefined) => {
  if (!cfg) {
    formData.id = '0'
    formData.paidDanmakuPrice = 0
	formData.videoCallTicketEnabled = true
	formData.showcaseLiveRoomEnabled = false
	formData.gameLiveRoomEnabled = false
	formData.voiceChatLiveRoomEnabled = false
	formData.oneToOneLiveRoomEnabled = false
	formData.personalAnchorAlbumEnabled = false
	formData.audienceGameListHidden = false
	formData.anchorGameListHidden = false
	formData.audienceListRefreshSeconds = 300
	formData.callScreenshotIntervalSeconds = 40
	formData.oneToOneDailyFreeSeconds = 30
  formData.liveRoomCallMinTotalRechargeUsd = 10
  formData.maxAnchorPhotos = 100
  formData.maxAnchorVideos = 100
  formData.maxAnchorVideoFileSizeMB = 100
    metaInfo.createdAt = ''
    metaInfo.updatedAt = ''
    return
  }
  formData.id = cfg.id || '0'
  formData.paidDanmakuPrice = truncateNumber(cfg.paidDanmakuPrice ?? 0)
	formData.videoCallTicketEnabled = cfg.videoCallTicketEnabled ?? true
	formData.showcaseLiveRoomEnabled = cfg.showcaseLiveRoomEnabled ?? false
	formData.gameLiveRoomEnabled = cfg.gameLiveRoomEnabled ?? false
	formData.voiceChatLiveRoomEnabled = cfg.voiceChatLiveRoomEnabled ?? false
	formData.oneToOneLiveRoomEnabled = cfg.oneToOneLiveRoomEnabled ?? false
	formData.personalAnchorAlbumEnabled = cfg.personalAnchorAlbumEnabled ?? false
	formData.audienceGameListHidden = cfg.audienceGameListHidden ?? false
	formData.anchorGameListHidden = cfg.anchorGameListHidden ?? false
	formData.audienceListRefreshSeconds = cfg.audienceListRefreshSeconds || 300
	formData.callScreenshotIntervalSeconds = cfg.callScreenshotIntervalSeconds || 40
	formData.oneToOneDailyFreeSeconds = cfg.oneToOneDailyFreeSeconds ?? 30
  formData.liveRoomCallMinTotalRechargeUsd = truncateNumber(cfg.liveRoomCallMinTotalRechargeUsd ?? 10)
  formData.maxAnchorPhotos = cfg.maxAnchorPhotos || 100
  formData.maxAnchorVideos = cfg.maxAnchorVideos || 100
  formData.maxAnchorVideoFileSizeMB = cfg.maxAnchorVideoFileSizeMB || 100
  metaInfo.createdAt = cfg.createdAt || ''
  metaInfo.updatedAt = cfg.updatedAt || ''
}

const fetchCfg = async () => {
  loading.value = true
  try {
    const response = await liveCfgApi.getLiveCfg()
    applyCfg(response.cfg)
  } catch (error) {
    console.error('fetch live config failed:', error)
    ElMessage.error(t('pages.liveConfig.fetchFailed'))
  } finally {
    loading.value = false
  }
}

const handleSave = async () => {
  try {
    await formRef.value.validate()
    loading.value = true
    const response = await liveCfgApi.saveLiveCfg({
      id: formData.id === '0' ? 0 : Number(formData.id),
      paidDanmakuPrice: formData.paidDanmakuPrice,
	  videoCallTicketEnabled: formData.videoCallTicketEnabled,
	  showcaseLiveRoomEnabled: formData.showcaseLiveRoomEnabled,
	  gameLiveRoomEnabled: formData.gameLiveRoomEnabled,
	  voiceChatLiveRoomEnabled: formData.voiceChatLiveRoomEnabled,
	  oneToOneLiveRoomEnabled: formData.oneToOneLiveRoomEnabled,
	  personalAnchorAlbumEnabled: formData.personalAnchorAlbumEnabled,
	  audienceGameListHidden: formData.audienceGameListHidden,
	  anchorGameListHidden: formData.anchorGameListHidden,
	  audienceListRefreshSeconds: formData.audienceListRefreshSeconds,
	  callScreenshotIntervalSeconds: formData.callScreenshotIntervalSeconds,
	  oneToOneDailyFreeSeconds: formData.oneToOneDailyFreeSeconds,
      liveRoomCallMinTotalRechargeUsd: formData.liveRoomCallMinTotalRechargeUsd,
      maxAnchorPhotos: formData.maxAnchorPhotos,
      maxAnchorVideos: formData.maxAnchorVideos,
      maxAnchorVideoFileSizeMB: formData.maxAnchorVideoFileSizeMB,
    })
    if (response?.success) {
      ElMessage.success(t('common.saveConfig'))
      if (response.id) {
        formData.id = response.id
      }
      await fetchCfg()
    } else {
      ElMessage.error(t('pages.liveConfig.saveFailed'))
    }
  } catch (error) {
    console.error('save live config failed:', error)
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  fetchCfg()
})
</script>

<style scoped>
.page-container {
  padding: 20px;
}

.card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.cfg-form {
  max-width: 720px;
}

.form-tip {
  margin-left: 12px;
  color: #909399;
  font-size: 13px;
}
</style>
