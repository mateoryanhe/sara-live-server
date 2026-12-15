<template>
  <div class="page-container">
    <el-card v-loading="loading">
      <template #header>
        <span>{{ t('menu.CdnCachePurgeCfgManagement') }}</span>
      </template>

      <el-alert
          :closable="false"
          class="tip-alert"
          show-icon
          :title="t('pages.cdnCachePurge.noticeTitle')"
          type="info"
      >
        <p>{{ t('pages.cdnCachePurge.noticeLine1') }}</p>
        <p>{{ t('pages.cdnCachePurge.noticeLine2') }}</p>
        <p>{{ t('pages.cdnCachePurge.noticeLine3') }}</p>
      </el-alert>

      <el-form ref="formRef" :model="formData" :rules="formRules" class="cfg-form" label-width="200px">
        <el-form-item :label="t('pages.cdnCachePurge.enabled')">
          <el-switch
              v-model="formData.enabled"
              :active-text="t('common.open')"
              :inactive-text="t('common.close')"
          />
        </el-form-item>
        <el-form-item :label="t('pages.cdnCachePurge.apiToken')" prop="apiToken">
          <el-input
              v-model="formData.apiToken"
              clearable
              show-password
              type="password"
              :placeholder="t('pages.cdnCachePurge.apiTokenPlaceholder')"
              @input="onApiTokenInput"
          />
          <span v-if="apiTokenConfigured" class="form-tip">{{ t('pages.cdnCachePurge.apiTokenKeepHint') }}</span>
        </el-form-item>

        <el-form-item v-if="metaInfo.updatedAt" :label="t('pages.cdnCachePurge.lastUpdated')">
          <span>{{ metaInfo.updatedAt }}</span>
        </el-form-item>

        <el-form-item>
          <el-button v-if="can('save')" type="primary" @click="handleSave">{{ t('common.saveConfig') }}</el-button>
          <el-button v-if="can('verifyToken')" :loading="verifying" @click="handleVerify">
            {{ t('pages.cdnCachePurge.verifyToken') }}
          </el-button>
          <el-button @click="fetchCfg">{{ t('common.refresh') }}</el-button>
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>

<script lang="ts" setup>
import {useI18n} from 'vue-i18n'
import {computed, nextTick, onMounted, reactive, ref} from 'vue'
import {ElMessage} from 'element-plus'
import {cdnCachePurgeApi} from '@/api/modules/cdn-cache-purge'
import type {CdnCachePurgeCfgItem} from '@/api/modules/cdn-cache-purge'
import {usePagePermission} from '@/composables/usePagePermission'

const {t} = useI18n()
const {can} = usePagePermission('CdnCachePurgeCfgManagement')
const loading = ref(false)
const verifying = ref(false)
const formRef = ref()
const apiTokenConfigured = ref(false)
const apiTokenTouched = ref(false)

const formData = reactive({
  id: '0',
  enabled: false,
  apiToken: '',
})

const metaInfo = reactive({
  updatedAt: '',
})

const formRules = computed(() => ({
  apiToken: apiTokenConfigured.value && !apiTokenTouched.value
      ? []
      : [{required: true, message: t('pages.cdnCachePurge.apiTokenRequired'), trigger: 'blur'}],
}))

const onApiTokenInput = () => {
  apiTokenTouched.value = true
}

const applyCfg = (cfg: CdnCachePurgeCfgItem | null | undefined) => {
  if (!cfg || cfg.id === '0') {
    formData.id = '0'
    formData.enabled = false
    formData.apiToken = ''
    apiTokenConfigured.value = false
    apiTokenTouched.value = false
    metaInfo.updatedAt = ''
    return
  }
  formData.id = cfg.id || '0'
  formData.enabled = !!cfg.enabled
  formData.apiToken = ''
  apiTokenConfigured.value = !!cfg.apiTokenConfigured
  apiTokenTouched.value = false
  metaInfo.updatedAt = cfg.updatedAt || ''
}

const fetchCfg = async () => {
  loading.value = true
  try {
    const response = await cdnCachePurgeApi.getCdnCachePurgeCfg()
    applyCfg(response?.cfg)
    await nextTick()
    formRef.value?.clearValidate('apiToken')
  } catch {
    ElMessage.error(t('pages.cdnCachePurge.fetchCfgFailed'))
  } finally {
    loading.value = false
  }
}

const handleSave = async () => {
  try {
    await formRef.value?.validate()
  } catch {
    return
  }
  loading.value = true
  try {
    const idNum = Number(formData.id) || 0
    await cdnCachePurgeApi.saveCdnCachePurgeCfg({
      id: idNum,
      enabled: formData.enabled,
      zoneId: '',
      apiToken: apiTokenTouched.value ? formData.apiToken.trim() : '',
    })
    ElMessage.success(t('pages.cdnCachePurge.saveSuccess'))
    await fetchCfg()
  } catch {
    ElMessage.error(t('pages.cdnCachePurge.saveFailed'))
  } finally {
    loading.value = false
  }
}

const handleVerify = async () => {
  if (!apiTokenConfigured.value && !formData.apiToken.trim()) {
    ElMessage.warning(t('pages.cdnCachePurge.apiTokenPlaceholder'))
    return
  }
  verifying.value = true
  try {
    const response = await cdnCachePurgeApi.verifyCdnCachePurgeToken()
    if (response?.success) {
      ElMessage.success(response.message || t('pages.cdnCachePurge.verifySuccess'))
    } else {
      ElMessage.error(response?.message || t('pages.cdnCachePurge.verifyFailed'))
    }
  } catch {
    ElMessage.error(t('pages.cdnCachePurge.verifyFailed'))
  } finally {
    verifying.value = false
  }
}

onMounted(() => {
  fetchCfg()
})
</script>

<style scoped>
.tip-alert {
  margin-bottom: 20px;
}

.tip-alert p {
  margin: 4px 0;
  line-height: 1.5;
}

.cfg-form {
  max-width: 720px;
}

.form-tip {
  display: block;
  margin-top: 4px;
  color: var(--el-text-color-secondary);
  font-size: 12px;
  line-height: 1.4;
}
</style>