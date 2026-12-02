<template>
  <div class="page-container">
    <el-card v-loading="loading">
      <template #header>
        <div class="card-header">
          <span>{{ t('pages.appPkgList.appsFlyerTitle') }}</span>
          <el-button @click="goBack">{{ t('pages.appPkgList.backToList') }}</el-button>
        </div>
      </template>

      <el-form :model="formData" class="cfg-form" label-width="160px">
        <el-form-item :label="t('pages.appPkgList.packageName')">
          <span>{{ packageName }}</span>
        </el-form-item>
        <el-form-item :label="t('pages.appPkgList.attributionEnabled')">
          <el-switch v-model="formData.attributionEnabled"/>
        </el-form-item>
        <el-form-item :label="t('pages.appPkgList.attributionProvider')">
          <el-select
              v-model="formData.attributionProvider"
              allow-create
              clearable
              filterable
              :placeholder="t('pages.appPkgList.attributionProviderPlaceholder')"
              style="width: 100%"
          >
            <el-option label="appsFlyer" value="appsFlyer"/>
          </el-select>
        </el-form-item>
        <el-form-item :label="t('pages.appPkgList.appsFlyerDevKey')">
          <el-input v-model="formData.appsFlyerDevKey" clearable :placeholder="t('pages.appPkgList.appsFlyerDevKeyPlaceholder')"/>
        </el-form-item>
        <el-form-item :label="t('pages.appPkgList.appsFlyerAppId')">
          <el-input v-model="formData.appsFlyerAppId" clearable :placeholder="t('pages.appPkgList.appsFlyerAppIdPlaceholder')"/>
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
import {useRoute, useRouter} from 'vue-router'
import {useI18n} from 'vue-i18n'
import {ElMessage} from 'element-plus'
import {appPkgApi} from '@/api'

const {t} = useI18n()
const route = useRoute()
const router = useRouter()
const loading = ref(false)
const packageName = computed(() => String(route.query.packageName || '').trim())

const formData = reactive({
  attributionEnabled: false,
  attributionProvider: '',
  appsFlyerDevKey: '',
  appsFlyerAppId: '',
})

const fetchCfg = async () => {
  if (!packageName.value) {
    ElMessage.error(t('pages.appPkgList.packageNameMissing'))
    return
  }
  loading.value = true
  try {
    const res = await appPkgApi.getAppPkgAttribution(packageName.value)
    const pkg = res.pkg
    formData.attributionEnabled = pkg?.attributionEnabled === true
    formData.attributionProvider = pkg?.attributionProvider || ''
    formData.appsFlyerDevKey = pkg?.appsFlyerDevKey || ''
    formData.appsFlyerAppId = pkg?.appsFlyerAppId || ''
  } catch (error) {
    console.error('fetch app pkg attribution failed:', error)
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
    const res = await appPkgApi.saveAppPkgAttribution({
      packageName: packageName.value,
      attributionEnabled: formData.attributionEnabled,
      attributionProvider: formData.attributionProvider.trim(),
      appsFlyerDevKey: formData.appsFlyerDevKey.trim(),
      appsFlyerAppId: formData.appsFlyerAppId.trim(),
    })
    if (res?.success) {
      ElMessage.success(t('common.updateSuccess'))
      await fetchCfg()
    } else {
      ElMessage.error(t('pages.appPkgList.saveFailed'))
    }
  } catch (error) {
    console.error('save app pkg attribution failed:', error)
    ElMessage.error(t('pages.appPkgList.saveFailed'))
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

.cfg-form {
  max-width: 720px;
}
</style>
