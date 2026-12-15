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

            <el-form-item :label="t('pages.liveConfig.voiceChatLiveRoomEnabled')">
              <el-switch v-model="formData.voiceChatLiveRoomEnabled"/>
              <span class="form-tip">{{ t('pages.liveConfig.voiceChatLiveRoomEnabledTip') }}</span>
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
import {buildSaveLiveCfgReq, defaultLiveCfgValues} from '@/views/live/live-config/live-cfg-save'

const {t} = useI18n()
const loading = ref(false)
const formRef = ref()
const activeTab = ref('basic')
const baseCfg = ref<LiveCfg | null>(null)

const formData = reactive({
  paidDanmakuPrice: 0,
  showcaseLiveRoomEnabled: false,
  gameLiveRoomEnabled: false,
  voiceChatLiveRoomEnabled: false,
  audienceListRefreshSeconds: 300,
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
}))

const applyFormFromCfg = (cfg: LiveCfg | null | undefined) => {
  const d = defaultLiveCfgValues()
  if (!cfg) {
    baseCfg.value = null
    formData.paidDanmakuPrice = d.paidDanmakuPrice
    formData.showcaseLiveRoomEnabled = d.showcaseLiveRoomEnabled
    formData.gameLiveRoomEnabled = d.gameLiveRoomEnabled
    formData.voiceChatLiveRoomEnabled = d.voiceChatLiveRoomEnabled
    formData.audienceGameListHidden = d.audienceGameListHidden
    formData.anchorGameListHidden = d.anchorGameListHidden
    formData.audienceListRefreshSeconds = d.audienceListRefreshSeconds
    metaInfo.createdAt = ''
    metaInfo.updatedAt = ''
    return
  }
  baseCfg.value = cfg
  formData.paidDanmakuPrice = truncateNumber(cfg.paidDanmakuPrice ?? 0)
  formData.showcaseLiveRoomEnabled = cfg.showcaseLiveRoomEnabled ?? false
  formData.gameLiveRoomEnabled = cfg.gameLiveRoomEnabled ?? false
  formData.voiceChatLiveRoomEnabled = cfg.voiceChatLiveRoomEnabled ?? false
  formData.audienceGameListHidden = cfg.audienceGameListHidden ?? false
  formData.anchorGameListHidden = cfg.anchorGameListHidden ?? false
  formData.audienceListRefreshSeconds = cfg.audienceListRefreshSeconds || 300
  metaInfo.createdAt = cfg.createdAt || ''
  metaInfo.updatedAt = cfg.updatedAt || ''
}

const fetchCfg = async () => {
  loading.value = true
  try {
    const response = await liveCfgApi.getLiveCfg()
    applyFormFromCfg(response.cfg)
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
    const payload = buildSaveLiveCfgReq(baseCfg.value, {
      paidDanmakuPrice: formData.paidDanmakuPrice,
      showcaseLiveRoomEnabled: formData.showcaseLiveRoomEnabled,
      gameLiveRoomEnabled: formData.gameLiveRoomEnabled,
      voiceChatLiveRoomEnabled: formData.voiceChatLiveRoomEnabled,
      audienceGameListHidden: formData.audienceGameListHidden,
      anchorGameListHidden: formData.anchorGameListHidden,
      audienceListRefreshSeconds: formData.audienceListRefreshSeconds,
    })
    const response = await liveCfgApi.saveLiveCfg(payload)
    if (response?.success) {
      ElMessage.success(t('common.saveConfig'))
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