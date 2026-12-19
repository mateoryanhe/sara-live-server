<template>
  <div class="page-container">
    <el-card v-loading="loading">
      <template #header>
        <div class="card-header">
          <span>{{ t('pages.appPkgList.thirdPayVisibilityTitle') }}</span>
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
        <p>{{ t('pages.appPkgList.thirdPayVisibilityHint') }}</p>
      </el-alert>

      <el-form class="cfg-form" label-width="200px">
        <el-form-item :label="t('pages.appPkgList.packageName')">
          <span>{{ packageName }}</span>
        </el-form-item>
        <el-form-item :label="t('pages.appPkgList.thirdPayUseGlobal')">
          <el-switch v-model="useGlobal"/>
          <span class="form-tip">{{ t('pages.appPkgList.thirdPayUseGlobalTip') }}</span>
        </el-form-item>
        <el-form-item :label="t('pages.thirdPayDeploy.androidVisible')">
          <el-switch v-model="formData.tVisable" :disabled="useGlobal"/>
          <span v-if="useGlobal" class="form-tip">
            {{ t('pages.appPkgList.defaultValue', {value: formatBool(defaultCfg.tVisable)}) }}
          </span>
          <span v-else class="form-tip">{{ t('pages.thirdPayDeploy.androidVisibleTip') }}</span>
        </el-form-item>
        <el-form-item :label="t('pages.thirdPayDeploy.h5Visible')">
          <el-switch v-model="formData.tH5Visable" :disabled="useGlobal"/>
          <span v-if="useGlobal" class="form-tip">
            {{ t('pages.appPkgList.defaultValue', {value: formatBool(defaultCfg.tH5Visable)}) }}
          </span>
          <span v-else class="form-tip">{{ t('pages.thirdPayDeploy.h5VisibleTip') }}</span>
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
import type {AppPkgThirdPayVisibilityItem} from '@/types/api'

const {t} = useI18n()
const route = useRoute()
const router = useRouter()

const loading = ref(false)
const packageName = ref('')
const useGlobal = ref(true)
const defaultCfg = reactive<AppPkgThirdPayVisibilityItem>({
  tVisable: true,
  tH5Visable: true,
  configured: false,
})
const formData = reactive<AppPkgThirdPayVisibilityItem>({
  tVisable: true,
  tH5Visable: true,
  configured: false,
})

const formatBool = (v: boolean) => (v ? t('common.enabled') : t('common.disabled'))

const fetchCfg = async () => {
  const name = String(route.query.packageName || '').trim()
  packageName.value = name
  if (!name) {
    return
  }
  loading.value = true
  try {
    const res = await appPkgApi.getAppPkgThirdPayVisibility(name)
    const global = res.defaultCfg || {tVisable: true, tH5Visable: true}
    defaultCfg.tVisable = !!global.tVisable
    defaultCfg.tH5Visable = !!global.tH5Visable
    const configured = !!res.cfg?.configured
    useGlobal.value = !configured
    const effective = res.cfg || global
    formData.tVisable = !!effective.tVisable
    formData.tH5Visable = !!effective.tH5Visable
    formData.configured = configured
  } catch (error) {
    console.error('fetch app pkg third pay visibility failed:', error)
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
    await appPkgApi.saveAppPkgThirdPayVisibility({
      packageName: packageName.value,
      useGlobal: useGlobal.value,
      tVisable: formData.tVisable,
      tH5Visable: formData.tH5Visable,
    })
    ElMessage.success(t('common.saveConfig'))
    await fetchCfg()
  } catch (error) {
    console.error('save app pkg third pay visibility failed:', error)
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