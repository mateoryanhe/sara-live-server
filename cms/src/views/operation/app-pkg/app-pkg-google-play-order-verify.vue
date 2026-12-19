<template>
  <div class="page-container">
    <el-card v-loading="loading">
      <template #header>
        <div class="card-header">
          <span>{{ t('pages.appPkgList.googlePlayOrderVerifyTitle') }}</span>
          <el-button @click="goBack">{{ t('pages.appPkgList.backToList') }}</el-button>
        </div>
      </template>

      <el-alert
          :closable="false"
          class="tip-alert"
          show-icon
          :title="packageName || t('pages.appPkgList.packageNameMissing')"
          type="warning"
      >
        <p>{{ t('pages.appPkgList.googlePlayOrderVerifyHint') }}</p>
      </el-alert>

      <el-form class="cfg-form" label-width="220px">
        <el-form-item :label="t('pages.appPkgList.packageName')">
          <span>{{ packageName }}</span>
        </el-form-item>
        <el-form-item :label="t('pages.appPkgList.googlePlayUseGlobalVerify')">
          <el-switch v-model="useGlobal"/>
          <span class="form-tip">{{ t('pages.appPkgList.googlePlayUseGlobalVerifyTip') }}</span>
        </el-form-item>
        <el-form-item :label="t('pages.appPkgList.googlePlayOrderVerifyEnabled')">
          <el-switch v-model="formData.verifyEnabled" :disabled="useGlobal"/>
          <span v-if="useGlobal" class="form-tip">
            {{ t('pages.appPkgList.defaultValue', {value: formatBool(defaultCfg.verifyEnabled)}) }}
          </span>
          <span v-else class="form-tip">{{ t('pages.appPkgList.googlePlayOrderVerifyEnabledTip') }}</span>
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
import type {AppPkgGooglePlayOrderVerifyItem} from '@/types/api'

const {t} = useI18n()
const route = useRoute()
const router = useRouter()

const loading = ref(false)
const packageName = ref('')
const useGlobal = ref(true)
const defaultCfg = reactive<AppPkgGooglePlayOrderVerifyItem>({
  verifyEnabled: true,
  configured: false,
})
const formData = reactive<AppPkgGooglePlayOrderVerifyItem>({
  verifyEnabled: true,
  configured: false,
})

const formatBool = (v: boolean) => (v ? t('pages.appPkgList.verifyOn') : t('pages.appPkgList.verifyOff'))

const fetchCfg = async () => {
  const name = String(route.query.packageName || '').trim()
  packageName.value = name
  if (!name) {
    return
  }
  loading.value = true
  try {
    const res = await appPkgApi.getAppPkgGooglePlayOrderVerify(name)
    const global = res.defaultCfg || {verifyEnabled: true}
    defaultCfg.verifyEnabled = global.verifyEnabled !== false
    const configured = !!res.cfg?.configured
    useGlobal.value = !configured
    const effective = res.cfg || global
    formData.verifyEnabled = effective.verifyEnabled !== false
    formData.configured = configured
  } catch (error) {
    console.error('fetch google play order verify cfg failed:', error)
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
    await appPkgApi.saveAppPkgGooglePlayOrderVerify({
      packageName: packageName.value,
      useGlobal: useGlobal.value,
      verifyEnabled: formData.verifyEnabled,
    })
    ElMessage.success(t('common.saveConfig'))
    await fetchCfg()
  } catch (error) {
    console.error('save google play order verify cfg failed:', error)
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