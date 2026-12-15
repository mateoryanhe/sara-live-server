<template>
  <div class="page-container">
    <el-card v-loading="loading">
      <template #header>
        <div class="card-header">
          <span>{{ t('menu.LiveOneToOneCfgManagement') }}</span>
        </div>
      </template>

      <el-form ref="formRef" :model="formData" :rules="formRules" class="cfg-form" label-width="200px">
        <el-form-item :label="t('pages.liveConfig.oneToOneLiveRoomEnabled')">
          <el-switch v-model="formData.oneToOneLiveRoomEnabled"/>
          <span class="form-tip">{{ t('pages.liveConfig.oneToOneLiveRoomEnabledTip') }}</span>
        </el-form-item>

        <el-form-item :label="t('pages.liveConfig.personalAnchorAlbumEnabled')">
          <el-switch v-model="formData.personalAnchorAlbumEnabled"/>
          <span class="form-tip">{{ t('pages.liveConfig.personalAnchorAlbumEnabledTip') }}</span>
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
import {buildSaveLiveCfgReq, defaultLiveCfgValues} from '@/views/live/live-config/live-cfg-save'

const {t} = useI18n()
const loading = ref(false)
const formRef = ref()
const baseCfg = ref<LiveCfg | null>(null)

const formData = reactive({
  oneToOneLiveRoomEnabled: false,
  personalAnchorAlbumEnabled: false,
  callScreenshotIntervalSeconds: 40,
  oneToOneDailyFreeSeconds: 30,
  maxAnchorPhotos: 100,
  maxAnchorVideos: 100,
  maxAnchorVideoFileSizeMB: 100,
})

const metaInfo = reactive({
  updatedAt: '',
})

const formRules = computed(() => ({
  callScreenshotIntervalSeconds: [
    {required: true, message: t('pages.liveConfig.callScreenshotIntervalRequired'), trigger: 'blur'},
    {type: 'number', min: 1, message: t('pages.liveConfig.callScreenshotIntervalMin'), trigger: 'blur'},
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

const applyFormFromCfg = (cfg: LiveCfg | null | undefined) => {
  const d = defaultLiveCfgValues()
  if (!cfg) {
    baseCfg.value = null
    formData.oneToOneLiveRoomEnabled = d.oneToOneLiveRoomEnabled
    formData.personalAnchorAlbumEnabled = d.personalAnchorAlbumEnabled
    formData.callScreenshotIntervalSeconds = d.callScreenshotIntervalSeconds
    formData.oneToOneDailyFreeSeconds = d.oneToOneDailyFreeSeconds
    formData.maxAnchorPhotos = d.maxAnchorPhotos
    formData.maxAnchorVideos = d.maxAnchorVideos
    formData.maxAnchorVideoFileSizeMB = d.maxAnchorVideoFileSizeMB
    metaInfo.updatedAt = ''
    return
  }
  baseCfg.value = cfg
  formData.oneToOneLiveRoomEnabled = cfg.oneToOneLiveRoomEnabled ?? false
  formData.personalAnchorAlbumEnabled = cfg.personalAnchorAlbumEnabled ?? false
  formData.callScreenshotIntervalSeconds = cfg.callScreenshotIntervalSeconds || 40
  formData.oneToOneDailyFreeSeconds = cfg.oneToOneDailyFreeSeconds ?? 30
  formData.maxAnchorPhotos = cfg.maxAnchorPhotos || 100
  formData.maxAnchorVideos = cfg.maxAnchorVideos || 100
  formData.maxAnchorVideoFileSizeMB = cfg.maxAnchorVideoFileSizeMB || 100
  metaInfo.updatedAt = cfg.updatedAt || ''
}

const fetchCfg = async () => {
  loading.value = true
  try {
    const response = await liveCfgApi.getLiveCfg()
    applyFormFromCfg(response.cfg)
  } catch (error) {
    console.error('fetch live 1v1 config failed:', error)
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
      oneToOneLiveRoomEnabled: formData.oneToOneLiveRoomEnabled,
      personalAnchorAlbumEnabled: formData.personalAnchorAlbumEnabled,
      callScreenshotIntervalSeconds: formData.callScreenshotIntervalSeconds,
      oneToOneDailyFreeSeconds: formData.oneToOneDailyFreeSeconds,
      maxAnchorPhotos: formData.maxAnchorPhotos,
      maxAnchorVideos: formData.maxAnchorVideos,
      maxAnchorVideoFileSizeMB: formData.maxAnchorVideoFileSizeMB,
    })
    const response = await liveCfgApi.saveLiveCfg(payload)
    if (response?.success) {
      ElMessage.success(t('common.saveConfig'))
      await fetchCfg()
    } else {
      ElMessage.error(t('pages.liveConfig.saveFailed'))
    }
  } catch (error) {
    console.error('save live 1v1 config failed:', error)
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
  max-width: 760px;
}

.form-tip {
  margin-left: 12px;
  color: #909399;
  font-size: 13px;
}
</style>