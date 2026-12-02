<template>
  <div class="page-container">
    <el-card v-loading="loading">
      <template #header>
        <div class="card-header">
          <span>{{ t('pages.appPkgList.appEntryTitle') }}</span>
          <el-button @click="goBack">{{ t('pages.appPkgList.backToList') }}</el-button>
        </div>
      </template>

      <el-alert
          :closable="false"
          class="tip-alert"
          show-icon
          :title="packageName || t('pages.appPkgList.packageNameMissing')"
          type="info"
      >
        <p>{{ t('pages.appPkgList.appEntryHint') }}</p>
      </el-alert>

      <el-form class="cfg-form" label-width="200px">
        <el-form-item :label="t('pages.appPkgList.packageName')">
          <span>{{ packageName }}</span>
        </el-form-item>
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
        <el-form-item>
          <el-button type="primary" @click="handleSave">{{ t('common.saveConfig') }}</el-button>
          <el-button @click="fetchCfg">{{ t('common.refresh') }}</el-button>
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>

<script lang="ts" setup>
import {onMounted, reactive, ref} from 'vue'
import {useRoute, useRouter} from 'vue-router'
import {useI18n} from 'vue-i18n'
import {ElMessage} from 'element-plus'
import {appPkgApi} from '@/api'
import type {AppPkgEntryItem} from '@/types/api'

const {t} = useI18n()
const route = useRoute()
const router = useRouter()

const loading = ref(false)
const packageName = ref('')
const formData = reactive<AppPkgEntryItem>({
  packageName: '',
  showcaseLiveRoomEnabled: false,
  gameLiveRoomEnabled: false,
  audienceGameListHidden: false,
  anchorGameListHidden: false,
  oneToOneLiveRoomEnabled: false,
  voiceChatLiveRoomEnabled: false,
  personalAnchorAlbumEnabled: false,
  configured: false,
})

const applyItem = (item: AppPkgEntryItem | null | undefined) => {
  formData.showcaseLiveRoomEnabled = !!item?.showcaseLiveRoomEnabled
  formData.gameLiveRoomEnabled = !!item?.gameLiveRoomEnabled
  formData.audienceGameListHidden = !!item?.audienceGameListHidden
  formData.anchorGameListHidden = !!item?.anchorGameListHidden
  formData.oneToOneLiveRoomEnabled = !!item?.oneToOneLiveRoomEnabled
  formData.voiceChatLiveRoomEnabled = !!item?.voiceChatLiveRoomEnabled
  formData.personalAnchorAlbumEnabled = !!item?.personalAnchorAlbumEnabled
  formData.configured = !!item?.configured
}

const fetchCfg = async () => {
  const name = String(route.query.packageName || '').trim()
  packageName.value = name
  if (!name) {
    return
  }
  loading.value = true
  try {
    const res = await appPkgApi.getAppPkgEntry(name)
    applyItem(res.cfg || res.defaultCfg)
  } catch (error) {
    console.error('fetch app pkg entry failed:', error)
    ElMessage.error(t('pages.appPkgList.fetchFailed'))
  } finally {
    loading.value = false
  }
}

const handleSave = async () => {
  if (!packageName.value) {
    ElMessage.error(t('pages.appPkgList.packageNameMissing'))
    return
  }
  loading.value = true
  try {
    await appPkgApi.saveAppPkgEntry({
      packageName: packageName.value,
      showcaseLiveRoomEnabled: formData.showcaseLiveRoomEnabled,
      gameLiveRoomEnabled: formData.gameLiveRoomEnabled,
      audienceGameListHidden: formData.audienceGameListHidden,
      anchorGameListHidden: formData.anchorGameListHidden,
      oneToOneLiveRoomEnabled: formData.oneToOneLiveRoomEnabled,
      voiceChatLiveRoomEnabled: formData.voiceChatLiveRoomEnabled,
      personalAnchorAlbumEnabled: formData.personalAnchorAlbumEnabled,
    })
    ElMessage.success(t('common.saveConfig'))
    await fetchCfg()
  } catch (error) {
    console.error('save app pkg entry failed:', error)
  } finally {
    loading.value = false
  }
}

const goBack = () => {
  void router.push('/config/app-pkg-list')
}

onMounted(() => {
  void fetchCfg()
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

.tip-alert {
  margin-bottom: 20px;
}

.cfg-form {
  max-width: 760px;
}

.form-tip {
  display: block;
  margin-top: 8px;
  color: #909399;
  font-size: 13px;
}
</style>
