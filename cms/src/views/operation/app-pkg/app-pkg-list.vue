<template>
  <div class="page-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>{{ t('menu.AppPkgManagement') }}</span>
        </div>
      </template>
      <div class="content">
        <div class="table-header">
          <el-button type="primary" @click="handleAdd">{{ t('pages.appPkgList.addAppPkg') }}</el-button>
          <el-button
              v-if="hasButtonPermission('AppPkgManagement', 'sync')"
              :disabled="selectedRows.length === 0"
              :loading="syncing"
              type="warning"
              @click="handleSyncData"
          >
            {{ t('common.syncData') }}
          </el-button>
        </div>

        <div v-if="selectedRows.length" class="selection-tip">
          {{ t('common.selectedCount', {count: selectedRows.length}) }}
        </div>

        <el-form :model="searchForm" class="search-form" inline>
          <el-form-item :label="t('pages.appPkgList.packageName')">
            <el-input v-model="searchForm.packageName" clearable :placeholder="t('pages.appPkgList.packageNameFuzzy')"/>
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="handleSearch">{{ t('common.search') }}</el-button>
            <el-button @click="resetSearch">{{ t('common.reset') }}</el-button>
          </el-form-item>
        </el-form>

        <el-table
            v-loading="loading"
            :data="tableData"
            row-key="id"
            style="width: 100%"
            @selection-change="handleSelectionChange"
        >
          <el-table-column type="selection" width="48"/>
          <el-table-column label="ID" prop="id" width="100"/>
          <el-table-column :label="t('pages.appPkgList.packageName')" min-width="220" prop="packageName" show-overflow-tooltip/>
          <el-table-column :label="t('pages.appPkgList.riskCheckStatus')" prop="riskCheckEnabled" width="110">
            <template #default="{ row }">
              <el-tag :type="row.riskCheckEnabled ? 'success' : 'info'" size="small">
                {{ row.riskCheckEnabled ? t('common.enabled') : t('common.disabled') }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column :label="t('pages.appPkgList.attributionEnabled')" prop="attributionEnabled" width="110">
            <template #default="{ row }">
              <el-tag :type="row.attributionEnabled ? 'success' : 'info'" size="small">
                {{ row.attributionEnabled ? t('common.enabled') : t('common.disabled') }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column :label="t('pages.appPkgList.attributionProvider')" min-width="120" prop="attributionProvider" show-overflow-tooltip/>
          <el-table-column :label="t('common.remark')" min-width="160" prop="remark" show-overflow-tooltip/>
          <el-table-column :label="t('common.createdAt')" prop="createdAt" width="160"/>
          <el-table-column :label="t('common.updatedAt')" prop="updatedAt" width="160"/>
          <el-table-column fixed="right" :label="t('common.actions')" width="100">
            <template #default="{ row }">
              <el-dropdown trigger="click" @command="(cmd: string) => handleRowCommand(row, cmd)">
                <el-button size="small" type="primary">
                  {{ t('common.actions') }}
                  <el-icon class="el-icon--right">
                    <ArrowDown/>
                  </el-icon>
                </el-button>
                <template #dropdown>
                  <el-dropdown-menu>
                    <el-dropdown-item command="edit">{{ t('common.edit') }}</el-dropdown-item>
                    <el-dropdown-item command="appsFlyer">{{ t('pages.appPkgList.appsFlyerTitle') }}</el-dropdown-item>
                    <el-dropdown-item command="privacy">{{ t('pages.appPkgList.privacyPolicy') }}</el-dropdown-item>
                    <el-dropdown-item command="shareDownload">{{ t('pages.appPkgList.shareDownload') }}</el-dropdown-item>
                    <el-dropdown-item command="appEntry">{{ t('pages.liveConfig.tabStartLive') }}</el-dropdown-item>
                    <el-dropdown-item command="thirdPay">{{ t('pages.appPkgList.thirdPayVisibility') }}</el-dropdown-item>
                    <el-dropdown-item command="googlePlayVerify">{{ t('pages.appPkgList.googlePlayOrderVerify') }}</el-dropdown-item>
                    <el-dropdown-item command="officialSite">{{ t('menu.OfficialSiteDeployManagement') }}</el-dropdown-item>
                    <el-dropdown-item command="delete">{{ t('common.delete') }}</el-dropdown-item>
                  </el-dropdown-menu>
                </template>
              </el-dropdown>
            </template>
          </el-table-column>
        </el-table>

        <div class="pagination-container">
          <el-pagination
              v-model:current-page="currentPage"
              v-model:page-size="pageSize"
              :page-sizes="[10, 20, 50, 100]"
              :total="total"
              layout="total, sizes, prev, pager, next, jumper"
              @size-change="handleSizeChange"
              @current-change="handleCurrentChange"
          />
        </div>
      </div>
    </el-card>

    <el-dialog v-model="dialogVisible" :title="dialogTitle" width="560px">
      <el-form ref="formRef" :model="currentRow" :rules="formRules" label-width="100px">
        <el-form-item :label="t('pages.appPkgList.packageName')" prop="packageName">
          <el-input v-model="currentRow.packageName" :placeholder="t('pages.appPkgList.packageNamePlaceholder')"/>
        </el-form-item>
        <el-form-item :label="t('pages.appPkgList.riskCheckEnabled')">
          <el-switch v-model="currentRow.riskCheckEnabled" :before-change="confirmEnableRiskCheck"/>
        </el-form-item>
        <el-form-item :label="t('common.remark')" prop="remark">
          <el-input v-model="currentRow.remark" :rows="3" :placeholder="t('pages.appPkgList.remarkOptional')" type="textarea"/>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" @click="handleSave">{{ t('common.save') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script lang="ts" setup>
import {computed, onMounted, reactive, ref} from 'vue'
import {useRouter} from 'vue-router'
import {useI18n} from 'vue-i18n'
import {ElMessage, ElMessageBox, type FormInstance, type FormRules} from 'element-plus'
import {ArrowDown} from '@element-plus/icons-vue'
import {appPkgApi, dataSyncApi} from '@/api'
import type {AppPkg} from '@/types/api.ts'
import {hasButtonPermission} from '@/utils/permission'
import {confirmDataSync} from '@/utils/confirm-data-sync'

interface SearchForm {
  packageName: string
}

interface AppPkgForm {
  id: string
  packageName: string
  remark: string
  riskCheckEnabled: boolean
}

const {t} = useI18n()
const router = useRouter()
const loading = ref(false)
const syncing = ref(false)
const selectedRows = ref<AppPkg[]>([])
const tableData = ref<AppPkg[]>([])
const total = ref(0)
const currentPage = ref(1)
const pageSize = ref(10)

const searchForm = reactive<SearchForm>({
  packageName: ''
})

const dialogVisible = ref(false)
const dialogTitle = ref('')
const defaultForm = (): AppPkgForm => ({
  id: '',
  packageName: '',
  remark: '',
  riskCheckEnabled: false,
})
const currentRow = ref<AppPkgForm>(defaultForm())
const formRef = ref<FormInstance>()

const formRules = computed<FormRules>(() => ({
  packageName: [
    {required: true, message: t('pages.appPkgList.packageNameRequired'), trigger: 'blur'},
    {min: 1, max: 128, message: t('pages.appPkgList.packageNameLength'), trigger: 'blur'}
  ]
}))

const fetchList = async () => {
  loading.value = true
  try {
    const response = await appPkgApi.getAppPkgList({
      packageName: searchForm.packageName.trim(),
      pageIndex: currentPage.value,
      pageSize: pageSize.value
    })
    tableData.value = response.data
    total.value = response.total
  } catch (error) {
    console.error('fetch app pkg list failed:', error)
    ElMessage.error(t('pages.appPkgList.fetchFailed'))
  } finally {
    loading.value = false
  }
}

const handleSearch = () => {
  currentPage.value = 1
  fetchList()
}

const handleSelectionChange = (rows: AppPkg[]) => {
  selectedRows.value = rows
}

const handleSyncData = async () => {
  if (selectedRows.value.length === 0) {
    ElMessage.warning(t('pages.appPkgList.selectSyncFirst'))
    return
  }
  const ids = selectedRows.value.map((row) => Number(row.id)).filter((id) => id > 0)
  if (ids.length === 0) {
    ElMessage.warning(t('pages.appPkgList.invalidSelection'))
    return
  }
  try {
    await confirmDataSync({
      detail: t('pages.appPkgList.syncConfirm', {count: ids.length}),
      title: t('common.syncData'),
    })
    syncing.value = true
    const response = await dataSyncApi.syncAppPkg({ids})
    if (response?.success) {
      ElMessage.success(
          response.message || t('pages.appPkgList.syncSuccessDetail', {rows: response.rowCount}),
      )
    } else {
      ElMessage.error(t('pages.appPkgList.syncFailed'))
    }
  } catch (error) {
    if (error !== 'cancel') {
      console.error('sync app pkg failed:', error)
      ElMessage.error(t('pages.appPkgList.syncFailedCheckConfig'))
    }
  } finally {
    syncing.value = false
  }
}

const handleSizeChange = (size: number) => {
  pageSize.value = size
  fetchList()
}

const handleCurrentChange = (page: number) => {
  currentPage.value = page
  fetchList()
}

const resetSearch = () => {
  searchForm.packageName = ''
  handleSearch()
}

const confirmEnableRiskCheck = async () => {
  if (currentRow.value.riskCheckEnabled) {
    return true
  }
  const name = currentRow.value.packageName.trim()
  try {
    await ElMessageBox.confirm(
      name
        ? t('pages.appPkgList.riskCheckEnableConfirm', {name})
        : t('pages.appPkgList.riskCheckEnableConfirmPlain'),
      t('pages.appPkgList.promptTitle'),
      {
        confirmButtonText: t('common.confirm'),
        cancelButtonText: t('common.cancel'),
        type: 'warning',
      },
    )
    return true
  } catch {
    return false
  }
}

const handleAdd = () => {
  dialogTitle.value = t('pages.appPkgList.addAppPkg')
  currentRow.value = defaultForm()
  dialogVisible.value = true
}

const handleRowCommand = (row: AppPkg, command: string) => {
  if (command === 'edit') {
    handleEdit(row)
    return
  }
  if (command === 'appsFlyer') {
    void router.push({
      path: '/config/app-pkg-apps-flyer',
      query: {packageName: row.packageName},
    })
    return
  }
  if (command === 'privacy') {
    void router.push({
      path: '/config/app-pkg-privacy-policy',
      query: {packageName: row.packageName},
    })
    return
  }
  if (command === 'shareDownload') {
    void router.push({
      path: '/config/app-pkg-share-download',
      query: {packageName: row.packageName},
    })
    return
  }
  if (command === 'appEntry') {
    void router.push({
      path: '/config/app-pkg-app-entry',
      query: {packageName: row.packageName},
    })
    return
  }
  if (command === 'thirdPay') {
    void router.push({
      path: '/config/app-pkg-third-pay-visibility',
      query: {packageName: row.packageName},
    })
    return
  }
  if (command === 'googlePlayVerify') {
    void router.push({
      path: '/config/app-pkg-google-play-order-verify',
      query: {packageName: row.packageName},
    })
    return
  }
  if (command === 'officialSite') {
    void router.push({
      path: '/config/app-pkg-official-site',
      query: {packageName: row.packageName},
    })
    return
  }
  if (command === 'delete') {
    void handleDelete(row)
  }
}

const handleEdit = (row: AppPkg) => {
  dialogTitle.value = t('pages.appPkgList.editAppPkg')
  currentRow.value = {
    id: row.id,
    packageName: row.packageName,
    remark: row.remark || '',
    riskCheckEnabled: !!row.riskCheckEnabled,
  }
  dialogVisible.value = true
}

const handleSave = async () => {
  if (!formRef.value) {
    return
  }
  await formRef.value.validate(async (valid) => {
    if (!valid) {
      return
    }
    try {
      const payload = {
        packageName: currentRow.value.packageName.trim(),
        remark: currentRow.value.remark.trim(),
        riskCheckEnabled: currentRow.value.riskCheckEnabled,
      }
      if (currentRow.value.id) {
        await appPkgApi.updateAppPkg({
          id: currentRow.value.id,
          ...payload
        })
        ElMessage.success(t('common.updateSuccess'))
      } else {
        await appPkgApi.createAppPkg(payload)
        ElMessage.success(t('common.createSuccess'))
      }
      dialogVisible.value = false
      fetchList()
    } catch (error) {
      console.error('save app pkg failed:', error)
      ElMessage.error(t('pages.appPkgList.saveFailed'))
    }
  })
}

const handleDelete = async (row: AppPkg) => {
  try {
    await ElMessageBox.confirm(t('pages.appPkgList.deleteConfirm', {name: row.packageName}), t('pages.appPkgList.promptTitle'), {
      confirmButtonText: t('common.confirm'),
      cancelButtonText: t('common.cancel'),
      type: 'warning'
    })
    await appPkgApi.deleteAppPkg(row.id)
    ElMessage.success(t('common.deleteSuccess'))
    fetchList()
  } catch (error) {
    if (error !== 'cancel') {
      console.error('delete app pkg failed:', error)
    }
  }
}

onMounted(() => {
  fetchList()
})
</script>

<style scoped>
.table-header {
  margin-bottom: 16px;
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.selection-tip {
  margin-bottom: 12px;
  color: var(--el-text-color-secondary);
  font-size: 13px;
}

.search-form {
  margin-bottom: 16px;
}

.pagination-container {
  margin-top: 16px;
  display: flex;
  justify-content: flex-end;
}
</style>
