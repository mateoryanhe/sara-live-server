<template>
  <div class="page-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>{{ t('menu.OneToOneRoomManagement') }}</span>
          <el-button v-if="can('create')" type="primary" @click="openCreate">
            {{ t('pages.oneToOneRoomList.addRoom') }}
          </el-button>
        </div>
      </template>

      <el-form :model="searchForm" class="search-form" inline label-width="80px">
        <el-form-item :label="t('common.keyword')">
          <el-input
              v-model="searchForm.key"
              clearable
              :placeholder="t('pages.oneToOneRoomList.keywordPlaceholder')"
          />
        </el-form-item>
        <el-form-item :label="t('pages.oneToOneRoomList.oneToOneStatus')">
          <el-select v-model="searchForm.status" clearable style="width: 140px">
            <el-option :label="t('common.onShelf')" :value="1"/>
            <el-option :label="t('common.offShelf')" :value="0"/>
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleSearch">{{ t('common.query') }}</el-button>
          <el-button @click="handleReset">{{ t('common.reset') }}</el-button>
        </el-form-item>
      </el-form>

      <el-table v-loading="loading" :data="tableData" style="width: 100%">
        <el-table-column :label="t('pages.oneToOneRoomList.userId')" prop="userId" width="180"/>
        <el-table-column :label="t('common.nickname')" min-width="120" prop="nickname">
          <template #default="{ row }">{{ row.nickname || '-' }}</template>
        </el-table-column>
        <el-table-column :label="t('common.avatar')" width="80">
          <template #default="{ row }">
            <el-image
                v-if="row.avatar"
                :preview-src-list="[row.avatar]"
                :src="row.avatar"
                fit="cover"
                hide-on-click-modal
                preview-teleported
                style="width:40px;height:40px;border-radius:50%"
            />
            <span v-else>-</span>
          </template>
        </el-table-column>
        <el-table-column :label="t('common.phone')" min-width="130" prop="phone">
          <template #default="{ row }">{{ row.phone || '-' }}</template>
        </el-table-column>
        <el-table-column :label="t('pages.liveRoomRecycleBin.guildId')" prop="guildId" width="120">
          <template #default="{ row }">{{ row.guildId || '-' }}</template>
        </el-table-column>
        <el-table-column :label="t('pages.oneToOneRoomList.oneToOneTitle')" min-width="140" prop="title">
          <template #default="{ row }">{{ row.title || '-' }}</template>
        </el-table-column>
        <el-table-column :label="t('pages.oneToOneRoomList.liveRoomStatus')" width="100">
          <template #default="{ row }">
            <el-tag :type="row.liveRoomStatus === 1 ? 'success' : 'info'">
              {{ row.liveRoomStatus === 1 ? t('common.onShelf') : t('common.offShelf') }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column :label="t('pages.oneToOneRoomList.oneToOneStatus')" width="100">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'info'">
              {{ row.status === 1 ? t('common.onShelf') : t('common.offShelf') }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column :label="t('pages.oneToOneRoomList.billing')" prop="billing" width="120"/>
        <el-table-column :label="t('pages.oneToOneRoomList.callCount')" prop="callCount" width="120">
          <template #default="{ row }">{{ row.callCount ?? 0 }}</template>
        </el-table-column>
        <el-table-column :label="t('common.updatedAt')" prop="updatedAt" width="170">
          <template #default="{ row }">{{ formatDate(row.updatedAt) }}</template>
        </el-table-column>
        <el-table-column fixed="right" :label="t('common.actions')" width="100">
          <template #default="{ row }">
            <el-dropdown v-if="hasRowActions" trigger="click" @command="(cmd: string) => handleRowCommand(row, cmd)">
              <el-button size="small" type="primary">
                {{ t('common.actions') }}
                <el-icon class="el-icon--right">
                  <ArrowDown/>
                </el-icon>
              </el-button>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item v-if="can('edit')" command="edit">{{ t('common.edit') }}</el-dropdown-item>
                  <el-dropdown-item v-if="row.status !== 1 && can('onShelf')" command="onShelf">{{ t('common.onShelf') }}</el-dropdown-item>
                  <el-dropdown-item v-if="row.status === 1 && can('offShelf')" command="offShelf">{{ t('common.offShelf') }}</el-dropdown-item>
                  <el-dropdown-item
                      v-if="row.liveRoomStatus === 1 && can('offShelfAutoRestore')"
                      command="offShelfAutoRestore"
                  >
                    {{ t('pages.oneToOneRoomList.offShelfAutoRestore') }}
                  </el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination">
        <el-pagination
            v-model:current-page="pagination.pageIndex"
            v-model:page-size="pagination.pageSize"
            :page-sizes="[10, 20, 50, 100]"
            :total="pagination.total"
            layout="total, sizes, prev, pager, next, jumper"
            @size-change="handleSizeChange"
            @current-change="handleCurrentChange"
        />
      </div>
    </el-card>

    <el-dialog
        v-model="liveRoomTimedOffShelfVisible"
        :close-on-click-modal="false"
        destroy-on-close
        :title="t('pages.oneToOneRoomList.offShelfAutoRestoreDialogTitle')"
        width="480px"
        @closed="resetLiveRoomTimedOffShelfForm"
    >
      <el-form
          ref="liveRoomTimedOffShelfFormRef"
          :model="liveRoomTimedOffShelfForm"
          :rules="liveRoomTimedOffShelfRules"
          label-width="120px"
      >
        <el-form-item :label="t('pages.oneToOneRoomList.userId')">
          <el-input v-model="liveRoomTimedOffShelfForm.anchorId" disabled/>
        </el-form-item>
        <el-form-item :label="t('common.nickname')">
          <el-input v-model="liveRoomTimedOffShelfForm.nickname" disabled/>
        </el-form-item>
        <el-form-item :label="t('pages.oneToOneRoomList.offShelfAutoRestoreMinutesLabel')" prop="autoOnShelfMinutes">
          <el-input-number
              v-model="liveRoomTimedOffShelfForm.autoOnShelfMinutes"
              :max="43200"
              :min="1"
              :step="1"
              style="width: 160px"
          />
        </el-form-item>
        <el-alert
            :closable="false"
            show-icon
            :title="t('pages.oneToOneRoomList.offShelfAutoRestoreMinutesHint')"
            type="info"
        />
      </el-form>
      <template #footer>
        <el-button @click="liveRoomTimedOffShelfVisible = false">{{ t('common.cancel') }}</el-button>
        <el-button :loading="liveRoomTimedOffShelfSubmitting" type="warning" @click="submitLiveRoomTimedOffShelf">
          {{ t('common.confirm') }}
        </el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="formVisible" :title="dialogTitle" width="480px">
      <el-form ref="formRef" :model="form" :rules="formRules" label-width="100px">
        <el-form-item :label="t('pages.oneToOneRoomList.userId')" prop="userId">
          <el-input v-model="form.userId" :disabled="isEdit" :placeholder="t('pages.oneToOneRoomList.userIdPlaceholder')"/>
        </el-form-item>
        <el-form-item :label="t('pages.oneToOneRoomList.oneToOneTitle')">
          <el-input v-model="form.title" clearable/>
        </el-form-item>
        <el-form-item :label="t('pages.oneToOneRoomList.tagId')">
          <el-input v-model="form.tagId" clearable placeholder="0"/>
        </el-form-item>
        <el-form-item :label="t('pages.oneToOneRoomList.coverObject')">
          <el-input v-model="form.cover" clearable :placeholder="t('pages.oneToOneRoomList.coverObjectTip')"/>
        </el-form-item>
        <el-form-item :label="t('pages.oneToOneRoomList.billing')" prop="billing">
          <el-input-number v-model="form.billing" :min="0" :precision="4" :step="1" style="width: 100%"/>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="formVisible = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="saving" @click="submitForm">{{ t('common.confirm') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script lang="ts" setup>
import {computed, onMounted, reactive, ref} from 'vue'
import {useI18n} from 'vue-i18n'
import {ElMessage, ElMessageBox, type FormInstance, type FormRules} from 'element-plus'
import {ArrowDown} from '@element-plus/icons-vue'
import {accountApi, oneToOneRoomApi} from '@/api'
import type {OneToOneRoomItem} from '@/types/api'
import {usePagePermission} from '@/composables/usePagePermission'
import {formatServerDateTime as formatDate} from '@/utils/server-datetime'

const {t} = useI18n()
const {can} = usePagePermission('OneToOneRoomManagement')
const hasRowActions = computed(() => ['edit', 'onShelf', 'offShelf', 'offShelfAutoRestore'].some(key => can(key)))

const loading = ref(false)
const saving = ref(false)
const formVisible = ref(false)
const isEdit = ref(false)
const formRef = ref<FormInstance>()
const tableData = ref<OneToOneRoomItem[]>([])
const searchForm = reactive({key: '', status: undefined as number | undefined})
const form = reactive({
  userId: '',
  title: '',
  cover: '',
  tagId: '',
  billing: 0,
})
const pagination = reactive({
  pageIndex: 1,
  pageSize: 10,
  total: 0,
})

const dialogTitle = computed(() => isEdit.value ? t('pages.oneToOneRoomList.editRoom') : t('pages.oneToOneRoomList.addRoom'))

const formRules: FormRules = {
  userId: [{required: true, message: t('pages.oneToOneRoomList.userIdRequired'), trigger: 'blur'}],
  billing: [
    {required: true, message: t('pages.oneToOneRoomList.billingRequired'), trigger: 'change'},
    {type: 'number', min: 0, message: t('pages.oneToOneRoomList.billingMin'), trigger: 'change'},
  ],
}

const fetchList = async () => {
  loading.value = true
  try {
    const response = await oneToOneRoomApi.list({
      pageIndex: pagination.pageIndex,
      pageSize: pagination.pageSize,
      key: searchForm.key,
      status: searchForm.status,
    })
    tableData.value = response.data || []
    pagination.total = response.total || 0
  } catch {
    ElMessage.error(t('pages.oneToOneRoomList.fetchFailed'))
  } finally {
    loading.value = false
  }
}

const handleSearch = () => {
  pagination.pageIndex = 1
  fetchList()
}

const handleReset = () => {
  searchForm.key = ''
  searchForm.status = undefined
  handleSearch()
}

const handleSizeChange = (size: number) => {
  pagination.pageSize = size
  pagination.pageIndex = 1
  fetchList()
}

const handleCurrentChange = (page: number) => {
  pagination.pageIndex = page
  fetchList()
}

const openCreate = () => {
  isEdit.value = false
  form.userId = ''
  form.title = ''
  form.cover = ''
  form.tagId = ''
  form.billing = 0
  formVisible.value = true
}

const openEdit = (row: OneToOneRoomItem) => {
  isEdit.value = true
  form.userId = row.userId
  form.title = row.title || ''
  form.cover = ''
  form.tagId = row.tagId || ''
  form.billing = Number(row.billing || 0)
  formVisible.value = true
}

const submitForm = async () => {
  if (!formRef.value) {
    return
  }
  await formRef.value.validate()
  saving.value = true
  try {
    const payload = {
      userId: form.userId.trim(),
      billing: form.billing,
      title: form.title.trim(),
      cover: form.cover.trim(),
      tagId: form.tagId.trim() || '0',
    }
    if (isEdit.value) {
      await oneToOneRoomApi.update(payload)
    } else {
      await oneToOneRoomApi.create(payload)
    }
    ElMessage.success(t('pages.oneToOneRoomList.saveSuccess'))
    formVisible.value = false
    fetchList()
  } catch {
    ElMessage.error(t('pages.oneToOneRoomList.saveFailed'))
  } finally {
    saving.value = false
  }
}

const liveRoomTimedOffShelfVisible = ref(false)
const liveRoomTimedOffShelfSubmitting = ref(false)
const liveRoomTimedOffShelfFormRef = ref<FormInstance>()
const liveRoomTimedOffShelfForm = reactive({
  anchorId: '',
  nickname: '',
  autoOnShelfMinutes: 60,
})
const liveRoomTimedOffShelfRules: FormRules = {
  autoOnShelfMinutes: [
    {required: true, message: () => t('pages.oneToOneRoomList.offShelfAutoRestoreMinutesRule'), trigger: 'blur'},
    {
      validator: (_rule, value, callback) => {
        const n = Number(value)
        if (!Number.isFinite(n) || n < 1 || n > 43200) {
          callback(new Error(t('pages.oneToOneRoomList.offShelfAutoRestoreMinutesRule')))
          return
        }
        callback()
      },
      trigger: 'change',
    },
  ],
}

const resetLiveRoomTimedOffShelfForm = () => {
  liveRoomTimedOffShelfForm.anchorId = ''
  liveRoomTimedOffShelfForm.nickname = ''
  liveRoomTimedOffShelfForm.autoOnShelfMinutes = 60
}

const openLiveRoomTimedOffShelf = (row: OneToOneRoomItem) => {
  if (row.liveRoomStatus !== 1) {
    ElMessage.warning(t('pages.oneToOneRoomList.liveRoomNotOnShelf'))
    return
  }
  liveRoomTimedOffShelfForm.anchorId = row.userId
  liveRoomTimedOffShelfForm.nickname = row.nickname || ''
  liveRoomTimedOffShelfForm.autoOnShelfMinutes = 60
  liveRoomTimedOffShelfVisible.value = true
}

const submitLiveRoomTimedOffShelf = async () => {
  if (!liveRoomTimedOffShelfFormRef.value) {
    return
  }
  try {
    await liveRoomTimedOffShelfFormRef.value.validate()
  } catch {
    return
  }
  const minutes = Number(liveRoomTimedOffShelfForm.autoOnShelfMinutes)
  try {
    await ElMessageBox.confirm(
        t('pages.oneToOneRoomList.offShelfAutoRestoreConfirm', {
          id: liveRoomTimedOffShelfForm.anchorId,
          minutes,
        }),
        t('pages.oneToOneRoomList.offShelfAutoRestoreDialogTitle'),
        {confirmButtonText: t('common.confirm'), cancelButtonText: t('common.cancel'), type: 'warning'},
    )
  } catch {
    return
  }
  liveRoomTimedOffShelfSubmitting.value = true
  try {
    const res = await accountApi.offShelfLiveRoomWithAutoOnShelf({
      anchorId: liveRoomTimedOffShelfForm.anchorId,
      autoOnShelfMinutes: minutes,
    })
    const restoreLabel = res?.restoreAt ? formatDate(res.restoreAt) : ''
    ElMessage.success(t('pages.oneToOneRoomList.offShelfAutoRestoreSuccess', {time: restoreLabel}))
    liveRoomTimedOffShelfVisible.value = false
    await fetchList()
  } catch (error) {
    console.error('live room timed off shelf failed:', error)
    ElMessage.error(t('pages.oneToOneRoomList.offShelfAutoRestoreFailed'))
  } finally {
    liveRoomTimedOffShelfSubmitting.value = false
  }
}

const handleRowCommand = (row: OneToOneRoomItem, command: string) => {
  if (command === 'edit') {
    openEdit(row)
    return
  }
  if (command === 'onShelf') {
    handleSetStatus(row, 1)
    return
  }
  if (command === 'offShelf') {
    handleSetStatus(row, 0)
    return
  }
  if (command === 'offShelfAutoRestore') {
    openLiveRoomTimedOffShelf(row)
  }
}

const handleSetStatus = async (row: OneToOneRoomItem, status: number) => {
  const confirmKey = status === 1 ? 'onShelfConfirm' : 'offShelfConfirm'
  const successKey = status === 1 ? 'onShelfSuccess' : 'offShelfSuccess'
  try {
    await ElMessageBox.confirm(t(`pages.oneToOneRoomList.${confirmKey}`), t('common.confirm'), {type: 'warning'})
    await oneToOneRoomApi.setStatus(row.userId, status)
    ElMessage.success(t(`pages.oneToOneRoomList.${successKey}`))
    fetchList()
  } catch (e) {
    if (e === 'cancel' || e === 'close') {
      return
    }
    ElMessage.error(t('pages.oneToOneRoomList.statusFailed'))
  }
}

onMounted(fetchList)
</script>

<style scoped>
.card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.search-form {
  margin-bottom: 12px;
}

.pagination {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}
</style>
