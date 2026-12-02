<template>
  <div class="page-container">
    <el-card v-loading="loading">
      <template #header>
        <div class="card-header">
          <span>{{ t('pages.appPkgList.privacyPolicyTitle') }}</span>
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
        <p>{{ t('pages.appPkgList.privacyPolicyHint') }}</p>
      </el-alert>

      <el-form ref="formRef" :model="formData" :rules="formRules" class="cfg-form" label-width="160px">
        <el-form-item :label="t('pages.appPkgList.packageName')">
          <span>{{ packageName }}</span>
        </el-form-item>
        <el-form-item :label="t('pages.privacyPolicy.apiBase')" prop="apiBase">
          <el-input v-model="formData.apiBase" clearable :placeholder="placeholderOf('apiBase', t('pages.privacyPolicy.apiBasePlaceholder'))"/>
        </el-form-item>
        <el-form-item :label="t('pages.privacyPolicy.privacyPolicyUrl')" prop="privacyPolicyUrl">
          <el-input v-model="formData.privacyPolicyUrl" clearable :placeholder="placeholderOf('privacyPolicyUrl', t('pages.privacyPolicy.privacyPolicyPlaceholder'))"/>
          <span v-if="defaultText('privacyPolicyUrl')" class="form-tip">{{ t('pages.appPkgList.defaultValue', {value: defaultText('privacyPolicyUrl')}) }}</span>
        </el-form-item>
        <el-form-item :label="t('pages.privacyPolicy.termsOfServiceUrl')" prop="termsOfServiceUrl">
          <el-input v-model="formData.termsOfServiceUrl" clearable :placeholder="placeholderOf('termsOfServiceUrl', t('pages.privacyPolicy.termsPlaceholder'))"/>
          <span v-if="defaultText('termsOfServiceUrl')" class="form-tip">{{ t('pages.appPkgList.defaultValue', {value: defaultText('termsOfServiceUrl')}) }}</span>
        </el-form-item>
        <el-form-item :label="t('pages.privacyPolicy.creatorTermsUrl')" prop="creatorTermsUrl">
          <el-input v-model="formData.creatorTermsUrl" clearable :placeholder="placeholderOf('creatorTermsUrl', t('pages.privacyPolicy.creatorTermsPlaceholder'))"/>
          <span v-if="defaultText('creatorTermsUrl')" class="form-tip">{{ t('pages.appPkgList.defaultValue', {value: defaultText('creatorTermsUrl')}) }}</span>
        </el-form-item>
        <el-form-item :label="t('pages.privacyPolicy.roomOwnerTermsUrl')" prop="roomOwnerTermsUrl">
          <el-input v-model="formData.roomOwnerTermsUrl" clearable :placeholder="placeholderOf('roomOwnerTermsUrl', t('pages.privacyPolicy.roomOwnerTermsPlaceholder'))"/>
          <span v-if="defaultText('roomOwnerTermsUrl')" class="form-tip">{{ t('pages.appPkgList.defaultValue', {value: defaultText('roomOwnerTermsUrl')}) }}</span>
        </el-form-item>
        <el-form-item :label="t('pages.privacyPolicy.vipDescUrl')" prop="vipDescUrl">
          <el-input v-model="formData.vipDescUrl" clearable :placeholder="placeholderOf('vipDescUrl', t('pages.privacyPolicy.vipDescPlaceholder'))"/>
          <span v-if="defaultText('vipDescUrl')" class="form-tip">{{ t('pages.appPkgList.defaultValue', {value: defaultText('vipDescUrl')}) }}</span>
        </el-form-item>
        <el-form-item :label="t('pages.privacyPolicy.aboutSiteUrl')" prop="aboutSiteUrl">
          <el-input v-model="formData.aboutSiteUrl" clearable :placeholder="placeholderOf('aboutSiteUrl', t('pages.privacyPolicy.aboutSitePlaceholder'))"/>
          <span v-if="defaultText('aboutSiteUrl')" class="form-tip">{{ t('pages.appPkgList.defaultValue', {value: defaultText('aboutSiteUrl')}) }}</span>
        </el-form-item>
        <el-form-item :label="t('pages.privacyPolicy.safetyCenterUrl')" prop="safetyCenterUrl">
          <el-input v-model="formData.safetyCenterUrl" clearable :placeholder="placeholderOf('safetyCenterUrl', t('pages.privacyPolicy.safetyCenterPlaceholder'))"/>
          <span v-if="defaultText('safetyCenterUrl')" class="form-tip">{{ t('pages.appPkgList.defaultValue', {value: defaultText('safetyCenterUrl')}) }}</span>
        </el-form-item>
        <el-form-item v-if="metaInfo.updatedAt" :label="t('pages.privacyPolicy.lastUpdated')">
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
import {useRoute, useRouter} from 'vue-router'
import {useI18n} from 'vue-i18n'
import {ElMessage} from 'element-plus'
import {appPkgApi} from '@/api'
import type {AppPkgPrivacyPolicyItem} from '@/types/api'

type UrlField = Exclude<keyof AppPkgPrivacyPolicyItem, 'id' | 'packageName' | 'createdAt' | 'updatedAt'>

const {t} = useI18n()
const route = useRoute()
const router = useRouter()
const loading = ref(false)
const formRef = ref()
const packageName = computed(() => String(route.query.packageName || '').trim())
const defaultCfg = ref<AppPkgPrivacyPolicyItem | null>(null)

const formData = reactive({
  id: '0',
  apiBase: '',
  privacyPolicyUrl: '',
  termsOfServiceUrl: '',
  creatorTermsUrl: '',
  roomOwnerTermsUrl: '',
  vipDescUrl: '',
  aboutSiteUrl: '',
  safetyCenterUrl: '',
})

const metaInfo = reactive({
  updatedAt: '',
})

const defaultText = (field: UrlField) => (defaultCfg.value?.[field] || '').trim()

const placeholderOf = (field: UrlField, fallback: string) => defaultText(field) || fallback

const validateApiBase = (_: unknown, value: string, callback: (e?: Error) => void) => {
  const base = value?.trim()
  if (!base) {
    callback()
    return
  }
  if (!/^https?:\/\//i.test(base)) {
    callback(new Error(t('pages.privacyPolicy.apiBasePrefixInvalid')))
    return
  }
  callback()
}

const validateOptionalUrl = (_: unknown, value: string, callback: (e?: Error) => void) => {
  const url = value?.trim()
  if (!url) {
    callback()
    return
  }
  if (/^https?:\/\//i.test(url)) {
    callback()
    return
  }
  if (formData.apiBase?.trim() || defaultText('apiBase')) {
    callback()
    return
  }
  callback(new Error(t('pages.privacyPolicy.urlPrefixOrFullRequired')))
}

const urlFieldRules = () => [
  {max: 512, message: t('pages.privacyPolicy.urlMaxLength'), trigger: 'blur'},
  {validator: validateOptionalUrl, trigger: 'blur'},
]

const formRules = computed(() => ({
  apiBase: [
    {max: 512, message: t('pages.privacyPolicy.apiBaseMaxLength'), trigger: 'blur'},
    {validator: validateApiBase, trigger: 'blur'},
  ],
  privacyPolicyUrl: urlFieldRules(),
  termsOfServiceUrl: urlFieldRules(),
  creatorTermsUrl: urlFieldRules(),
  roomOwnerTermsUrl: urlFieldRules(),
  vipDescUrl: urlFieldRules(),
  aboutSiteUrl: urlFieldRules(),
  safetyCenterUrl: urlFieldRules(),
}))

const applyCfg = (cfg: AppPkgPrivacyPolicyItem | null | undefined) => {
  formData.id = cfg?.id || '0'
  formData.apiBase = cfg?.apiBase || ''
  formData.privacyPolicyUrl = cfg?.privacyPolicyUrl || ''
  formData.termsOfServiceUrl = cfg?.termsOfServiceUrl || ''
  formData.creatorTermsUrl = cfg?.creatorTermsUrl || ''
  formData.roomOwnerTermsUrl = cfg?.roomOwnerTermsUrl || ''
  formData.vipDescUrl = cfg?.vipDescUrl || ''
  formData.aboutSiteUrl = cfg?.aboutSiteUrl || ''
  formData.safetyCenterUrl = cfg?.safetyCenterUrl || ''
  metaInfo.updatedAt = cfg?.updatedAt || ''
}

const fetchCfg = async () => {
  if (!packageName.value) {
    ElMessage.error(t('pages.appPkgList.packageNameMissing'))
    return
  }
  loading.value = true
  try {
    const res = await appPkgApi.getAppPkgPrivacyPolicy(packageName.value)
    defaultCfg.value = res.defaultCfg
    applyCfg(res.cfg)
  } catch (error) {
    console.error('fetch app pkg privacy policy failed:', error)
    ElMessage.error(t('pages.privacyPolicy.fetchCfgFailed'))
  } finally {
    loading.value = false
  }
}

const handleSave = async () => {
  if (!packageName.value) {
    ElMessage.error(t('pages.appPkgList.packageNameMissing'))
    return
  }
  try {
    await formRef.value.validate()
    loading.value = true
    const res = await appPkgApi.saveAppPkgPrivacyPolicy({
      packageName: packageName.value,
      apiBase: formData.apiBase.trim(),
      privacyPolicyUrl: formData.privacyPolicyUrl.trim(),
      termsOfServiceUrl: formData.termsOfServiceUrl.trim(),
      creatorTermsUrl: formData.creatorTermsUrl.trim(),
      roomOwnerTermsUrl: formData.roomOwnerTermsUrl.trim(),
      vipDescUrl: formData.vipDescUrl.trim(),
      aboutSiteUrl: formData.aboutSiteUrl.trim(),
      safetyCenterUrl: formData.safetyCenterUrl.trim(),
    })
    if (res?.success) {
      ElMessage.success(t('pages.privacyPolicy.saveSuccess'))
      await fetchCfg()
    } else {
      ElMessage.error(t('pages.privacyPolicy.saveFailed'))
    }
  } catch (error) {
    console.error('save app pkg privacy policy failed:', error)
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
