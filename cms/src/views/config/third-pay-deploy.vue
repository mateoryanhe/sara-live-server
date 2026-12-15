<template>
  <div class="page-container">
    <el-card v-loading="loading">
      <template #header>
        <span>{{ t('menu.ThirdPayDeployManagement') }}</span>
      </template>

      <el-descriptions v-if="deployInfo" :column="1" border class="deploy-info">
        <el-descriptions-item :label="t('pages.thirdPayDeploy.urlPrefix')">
          {{ deployInfo.urlPrefix }}
        </el-descriptions-item>
        <el-descriptions-item :label="t('pages.thirdPayDeploy.deployPath')">
          {{ deployInfo.deployPath }}
        </el-descriptions-item>
        <el-descriptions-item :label="t('pages.thirdPayDeploy.lastUploadAt')">
          {{ deployInfo.lastUploadAt || '-' }}
        </el-descriptions-item>
      </el-descriptions>

      <el-form ref="formRef" :model="formData" :rules="formRules" class="cfg-form" label-width="120px">
        <div class="section-title">{{ t('pages.thirdPayDeploy.siteMappingTitle') }}</div>
        <div class="form-tip">{{ t('pages.thirdPayDeploy.siteMappingTip') }}</div>

        <el-form-item :label="t('pages.thirdPayDeploy.domain')" prop="domain">
          <el-input
              v-model="formData.domain"
              clearable
              :disabled="!can('save')"
              :placeholder="t('pages.thirdPayDeploy.domainPlaceholder')"
          />
        </el-form-item>

        <el-form-item :label="t('pages.thirdPayDeploy.deployPath')" prop="deployPath">
          <el-input
              v-model="formData.deployPath"
              clearable
              :disabled="!can('save')"
              :placeholder="t('pages.thirdPayDeploy.deployPathPlaceholder')"
          />
        </el-form-item>

        <div class="section-title">{{ t('pages.thirdPayDeploy.visibilityTitle') }}</div>
        <div class="form-tip">{{ t('pages.thirdPayDeploy.visibilityTip') }}</div>

        <el-form-item :label="t('pages.thirdPayDeploy.androidVisible')">
          <el-switch v-model="formData.androidVisible" :disabled="!can('save')"/>
          <span class="form-tip inline-tip">{{ t('pages.thirdPayDeploy.androidVisibleTip') }}</span>
        </el-form-item>

        <el-form-item :label="t('pages.thirdPayDeploy.h5Visible')">
          <el-switch v-model="formData.h5Visible" :disabled="!can('save')"/>
          <span class="form-tip inline-tip">{{ t('pages.thirdPayDeploy.h5VisibleTip') }}</span>
        </el-form-item>

        <el-form-item v-if="can('save')">
          <el-button :loading="saving" type="primary" @click="handleSaveMapping">
            {{ t('pages.thirdPayDeploy.saveAndRefresh') }}
          </el-button>
        </el-form-item>
      </el-form>

      <div class="upload-section">
        <div class="section-title">{{ t('pages.thirdPayDeploy.uploadTitle') }}</div>
        <div class="form-tip">{{ t('pages.thirdPayDeploy.uploadTip') }}</div>

        <el-upload
            v-if="can('deploy')"
            :auto-upload="false"
            :disabled="uploading"
            :limit="1"
            :on-change="handleFileChange"
            :on-exceed="handleExceed"
            :on-remove="handleRemove"
            accept=".zip,application/zip"
            action="#"
            class="zip-uploader"
            drag
        >
          <el-icon class="upload-icon">
            <UploadFilled/>
          </el-icon>
          <div class="el-upload__text">
            {{ t('pages.thirdPayDeploy.dragTip') }}
          </div>
          <template #tip>
            <div class="form-tip">{{ t('pages.thirdPayDeploy.fileTip') }}</div>
          </template>
        </el-upload>

        <el-progress
            v-if="uploading || uploadPercent > 0"
            :percentage="uploadPercent"
            :status="uploadStatus"
            class="upload-progress"
        />

        <div v-if="can('deploy')" class="action-row">
          <el-button
              :disabled="!selectedFile"
              :loading="uploading"
              type="primary"
              @click="handleDeploy"
          >
            {{ t('pages.thirdPayDeploy.deployBtn') }}
          </el-button>
        </div>

        <el-alert
            v-if="deployResult"
            :closable="false"
            :title="deployResultTitle"
            class="deploy-result"
            show-icon
            type="success"
        >
          <template #default>
            <div>{{ t('pages.thirdPayDeploy.resultPath', {path: deployResult.deployPath}) }}</div>
            <div>{{ t('pages.thirdPayDeploy.resultFiles', {count: deployResult.fileCount}) }}</div>
            <div>{{ t('pages.thirdPayDeploy.resultDirs', {count: deployResult.dirCount}) }}</div>
            <div v-if="deployResult.cdnPurgeStatus === 'ok'">
              {{ t('pages.thirdPayDeploy.cdnPurgeOk', {prefix: deployResult.cdnPurgeMessage || ''}) }}
            </div>
            <div v-else-if="deployResult.cdnPurgeStatus === 'failed'">
              {{ t('pages.thirdPayDeploy.cdnPurgeFailed', {reason: deployResult.cdnPurgeMessage || ''}) }}
            </div>
          </template>
        </el-alert>
      </div>
    </el-card>
  </div>
</template>

<script lang="ts" setup>
import {computed, onMounted, reactive, ref} from 'vue'
import {UploadFilled} from '@element-plus/icons-vue'
import type {FormInstance, FormRules, UploadFile, UploadFiles} from 'element-plus'
import {ElMessage} from 'element-plus'
import {confirmZipDeploy} from '@/utils/confirm-zip-deploy'
import {useI18n} from 'vue-i18n'
import {thirdPayDeployApi} from '@/api/modules/third-pay-deploy'
import type {DeployThirdPayZipRes, ThirdPayDeployInfo} from '@/api/modules/third-pay-deploy'
import {usePagePermission} from '@/composables/usePagePermission'

const {t} = useI18n()
const {can} = usePagePermission('ThirdPayDeployManagement')

const loading = ref(false)
const saving = ref(false)
const uploading = ref(false)
const uploadPercent = ref(0)
const uploadStatus = ref<'success' | 'exception' | ''>('')
const deployInfo = ref<ThirdPayDeployInfo | null>(null)
const selectedFile = ref<File | null>(null)
const deployResult = ref<DeployThirdPayZipRes | null>(null)
const formRef = ref<FormInstance>()

const formData = reactive({
  domain: '',
  deployPath: '/home/ec2-user/cdn/third-pay',
  androidVisible: true,
  h5Visible: true,
})

const formRules = computed<FormRules>(() => ({
  domain: [{required: true, message: t('pages.thirdPayDeploy.domainRequired'), trigger: 'blur'}],
  deployPath: [{required: true, message: t('pages.thirdPayDeploy.deployPathRequired'), trigger: 'blur'}],
}))

const deployResultTitle = computed(() => t('pages.thirdPayDeploy.deploySuccess'))

const applyDeployInfo = (info: ThirdPayDeployInfo | null | undefined) => {
  deployInfo.value = info ?? null
  formData.domain = info?.domain ?? ''
  formData.deployPath = info?.deployPath ?? '/home/ec2-user/cdn/third-pay'
  formData.androidVisible = info?.androidVisible !== false
  formData.h5Visible = info?.h5Visible !== false
}

const fetchDeployInfo = async () => {
  loading.value = true
  try {
    const response = await thirdPayDeployApi.getThirdPayDeployInfo()
    applyDeployInfo(response.info)
  } catch {
    ElMessage.error(t('pages.thirdPayDeploy.fetchInfoFailed'))
  } finally {
    loading.value = false
  }
}

const handleSaveMapping = async () => {
  if (!formRef.value) {
    return
  }
  try {
    await formRef.value.validate()
  } catch {
    return
  }
  saving.value = true
  try {
    await thirdPayDeployApi.saveThirdPayDeployCfg({
      domain: formData.domain.trim(),
      deployPath: formData.deployPath.trim(),
      androidVisible: formData.androidVisible,
      h5Visible: formData.h5Visible,
    })
    ElMessage.success(t('pages.thirdPayDeploy.saveSuccess'))
    await fetchDeployInfo()
  } catch {
    ElMessage.error(t('pages.thirdPayDeploy.saveFailed'))
  } finally {
    saving.value = false
  }
}

const handleFileChange = (uploadFile: UploadFile, _uploadFiles: UploadFiles) => {
  deployResult.value = null
  uploadPercent.value = 0
  uploadStatus.value = ''
  selectedFile.value = uploadFile.raw ?? null
}

const handleRemove = () => {
  selectedFile.value = null
  uploadPercent.value = 0
  uploadStatus.value = ''
}

const handleExceed = () => {
  ElMessage.warning(t('pages.thirdPayDeploy.singleFileOnly'))
}

const handleDeploy = async () => {
  if (!selectedFile.value) {
    return
  }
  const fileName = selectedFile.value.name.toLowerCase()
  if (!fileName.endsWith('.zip')) {
    ElMessage.error(t('pages.thirdPayDeploy.zipOnly'))
    return
  }

  const confirmed = await confirmZipDeploy({
    t,
    siteLabel: t('menu.ThirdPayDeployManagement'),
    file: selectedFile.value,
    domain: formData.domain || deployInfo.value?.domain,
    deployPath: formData.deployPath || deployInfo.value?.deployPath,
    urlPrefix: deployInfo.value?.urlPrefix,
  })
  if (!confirmed) {
    return
  }

  uploading.value = true
  uploadPercent.value = 0
  uploadStatus.value = ''
  deployResult.value = null
  try {
    const response = await thirdPayDeployApi.deployZip(selectedFile.value, (percent) => {
      uploadPercent.value = percent
    })
    deployResult.value = response
    uploadStatus.value = 'success'
    ElMessage.success(t('pages.thirdPayDeploy.deploySuccess'))
    if (response.cdnPurgeStatus === 'ok') {
      ElMessage.success(t('pages.thirdPayDeploy.cdnPurgeOk', {prefix: response.cdnPurgeMessage || ''}))
    } else if (response.cdnPurgeStatus === 'failed') {
      ElMessage.warning(t('pages.thirdPayDeploy.cdnPurgeFailed', {reason: response.cdnPurgeMessage || ''}))
    }
    await fetchDeployInfo()
  } catch {
    uploadStatus.value = 'exception'
    ElMessage.error(t('pages.thirdPayDeploy.deployFailed'))
  } finally {
    uploading.value = false
  }
}

onMounted(() => {
  fetchDeployInfo()
})
</script>

<style scoped>
.deploy-info {
  margin-bottom: 24px;
}

.cfg-form {
  margin-bottom: 24px;
}

.upload-section {
  margin-top: 8px;
}

.section-title {
  font-size: 16px;
  font-weight: 600;
  margin-bottom: 8px;
}

.form-tip {
  color: var(--el-text-color-secondary);
  font-size: 13px;
  line-height: 1.6;
  margin-bottom: 12px;
}

.inline-tip {
  display: inline-block;
  margin: 0 0 0 12px;
  vertical-align: middle;
}

.zip-uploader {
  width: 100%;
}

.upload-icon {
  color: var(--el-color-primary);
  font-size: 48px;
  margin-bottom: 8px;
}

.upload-progress {
  margin-top: 16px;
}

.action-row {
  margin-top: 16px;
}

.deploy-result {
  margin-top: 16px;
}
</style>
