<template>
  <div class="page-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>{{ t('menu.RechargeOrderList') }}</span>
          <div class="header-actions">
            <el-button v-if="canCreateOrderByRechargeCfg" type="primary" @click="openCreateOrderByCfgDialog">
              {{ t('pages.rechargeOrderList.createOrderByRechargeCfg') }}
            </el-button>
            <el-button v-if="canManualCreateOrder" @click="openCreateOrderDialog">
              {{ t('pages.rechargeOrderList.manualCreateOrder') }}
            </el-button>
          </div>
        </div>
      </template>

      <el-form :model="searchForm" class="search-form" inline label-width="90px">
        <el-form-item :label="t('pages.rechargeOrderList.orderId')">
          <el-input v-model="searchForm.orderId" clearable :placeholder="t('pages.rechargeOrderList.enterOrderId')"/>
        </el-form-item>
        <el-form-item :label="t('common.userId')">
          <el-input v-model="searchForm.userId" clearable :placeholder="t('pages.rechargeOrderList.enterUserId')"/>
        </el-form-item>
        <el-form-item :label="t('common.createdAt')">
          <el-date-picker
              v-model="searchForm.dateRange"
              clearable
              :end-placeholder="t('pages.rechargeOrderList.endDate')"
              format="YYYY-MM-DD"
              :range-separator="t('pages.rechargeOrderList.dateRangeSeparator')"
              :start-placeholder="t('pages.rechargeOrderList.startDate')"
              style="width: 260px"
              type="daterange"
              value-format="YYYY-MM-DD"
          />
        </el-form-item>
        <el-form-item :label="t('common.timezone')">
          <el-select v-model="searchForm.timezoneOffsetHours" style="width: 120px" @change="handleTimezoneChange">
            <el-option
                v-for="offset in timezoneOffsetHours"
                :key="offset"
                :label="formatTimezoneLabel(offset)"
                :value="offset"
            />
          </el-select>
        </el-form-item>
        <el-form-item :label="t('pages.rechargeOrderList.orderStatus')">
          <el-select v-model="searchForm.statusFilter" :placeholder="t('common.all')" style="width: 140px">
            <el-option :value="0" :label="t('common.all')"/>
            <el-option :value="1" :label="t('pages.rechargeOrderList.statusPending')"/>
            <el-option :value="2" :label="t('pages.rechargeOrderList.statusCompleted')"/>
            <el-option :value="3" :label="t('pages.rechargeOrderList.statusCancelled')"/>
            <el-option :value="4" :label="t('pages.rechargeOrderList.statusFailed')"/>
          </el-select>
        </el-form-item>
        <el-form-item :label="t('pages.rechargeOrderList.source')">
          <el-select v-model="searchForm.sourceFilter" :placeholder="t('common.all')" style="width: 140px">
            <el-option :value="0" :label="t('common.all')"/>
            <el-option :value="1" :label="t('pages.rechargeOrderList.sourceAndroid')"/>
            <el-option :value="3" :label="t('pages.rechargeOrderList.sourceH5')"/>
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleSearch">{{ t('common.query') }}</el-button>
          <el-button @click="handleReset">{{ t('common.reset') }}</el-button>
          <el-button v-if="can('export')" :loading="exporting" @click="handleExport">{{ t('common.export') }}</el-button>
        </el-form-item>
      </el-form>

      <div class="list-summary">{{ t('pages.rechargeOrderList.totalOrders', {count: total}) }}</div>

      <el-table v-loading="loading || exporting" :data="tableData" :element-loading-text="exportStatusTip || undefined" style="width: 100%">
        <el-table-column fixed label="#" type="index" width="55" :index="formatRowIndex"/>
        <el-table-column :label="t('pages.rechargeOrderList.orderId')" min-width="180" prop="id"/>
        <el-table-column :label="t('pages.rechargeOrderList.userCountry')" min-width="140" prop="userCountry" show-overflow-tooltip>
          <template #default="{ row }">{{ row.userCountry || '-' }}</template>
        </el-table-column>
        <el-table-column :label="t('common.userId')" min-width="180" prop="userId">
          <template #default="{ row }">
            <el-button v-if="canViewUserDetail && row.userId" link type="primary" @click="openUserDetail(row.userId)">
              {{ row.userId }}
            </el-button>
            <span v-else>{{ row.userId || '-' }}</span>
          </template>
        </el-table-column>
        <el-table-column :label="t('pages.rechargeOrderList.userNickname')" min-width="140" prop="nickname">
          <template #default="{ row }">{{ row.nickname || '-' }}</template>
        </el-table-column>
        <el-table-column :label="t('pages.rechargeOrderList.cfgId')" min-width="120" prop="cfgId">
          <template #default="{ row }">{{ row.cfgId || '-' }}</template>
        </el-table-column>
        <el-table-column :label="t('pages.rechargeOrderList.price')" prop="price" width="120">
          <template #default="{ row }">{{ formatAmount(row.price) }}</template>
        </el-table-column>
        <el-table-column :label="t('pages.rechargeOrderList.payAmount')" prop="payAmount" width="130">
          <template #default="{ row }">{{ row.payAmount ? formatAmount(row.payAmount) : '-' }}</template>
        </el-table-column>
        <el-table-column :label="t('pages.rechargeOrderList.payCurrency')" prop="currency" width="110" align="center">
          <template #default="{ row }">
            <el-tag v-if="row.currency" effect="plain" size="small">{{ row.currency }}</el-tag>
            <span v-else>-</span>
          </template>
        </el-table-column>
        <el-table-column :label="t('pages.rechargeOrderList.gold')" prop="gold" width="120">
          <template #default="{ row }">{{ formatAmount(row.gold) }}</template>
        </el-table-column>
        <el-table-column :label="t('common.status')" width="100">
          <template #default="{ row }">
            <el-tag :type="statusTagType(row.status)">{{ statusLabel(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column :label="t('pages.rechargeOrderList.source')" width="100">
          <template #default="{ row }">{{ sourceLabel(row.source) }}</template>
        </el-table-column>
        <el-table-column :label="t('pages.rechargeOrderList.thirdOrderId')" min-width="160" prop="thirdOrderId" show-overflow-tooltip>
          <template #default="{ row }">{{ row.thirdOrderId || '-' }}</template>
        </el-table-column>
        <el-table-column :label="t('common.createdAt')" width="170">
          <template #default="{ row }">{{ formatUnixTime(row.createdAt) }}</template>
        </el-table-column>
        <el-table-column :label="t('pages.rechargeOrderList.paidAt')" width="170">
          <template #default="{ row }">{{ formatUnixTime(row.paidAt) }}</template>
        </el-table-column>
        <el-table-column v-if="canManualRecharge" fixed="right" :label="t('common.actions')" width="120">
          <template #default="{ row }">
            <el-button
                v-if="row.status === 0 || row.status === 3"
                :loading="manualRechargingId === row.id"
                size="small"
                type="primary"
                @click="handleManualRecharge(row)"
            >
              {{ t('pages.rechargeOrderList.manualRecharge') }}
            </el-button>
            <span v-else>-</span>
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
    </el-card>

    <el-dialog v-model="createOrderDialogVisible" :title="t('pages.rechargeOrderList.createOrderDialogTitle')" width="420px" @closed="resetCreateOrderForm">
      <el-form ref="createOrderFormRef" :model="createOrderForm" :rules="createOrderRules" label-width="90px">
        <el-form-item :label="t('pages.rechargeOrderList.playerId')" prop="userId">
          <el-input v-model="createOrderForm.userId" clearable :placeholder="t('pages.rechargeOrderList.enterPlayerId')"/>
        </el-form-item>
        <el-form-item :label="t('pages.rechargeOrderList.orderAmount')" prop="amount">
          <el-input-number
              v-model="createOrderForm.amount"
              :min="0.01"
              :precision="NUMBER_INPUT_DECIMALS"
              :step="1"
              controls-position="right"
              :placeholder="t('pages.rechargeOrderList.enterOrderAmount')"
              style="width: 100%"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="createOrderDialogVisible = false">{{ t('common.cancel') }}</el-button>
        <el-button :loading="creatingOrder" type="primary" @click="handleCreateOrder">{{ t('common.confirm') }}</el-button>
      </template>
    </el-dialog>

    <el-dialog
        v-model="createOrderByCfgDialogVisible"
        :title="t('pages.rechargeOrderList.createOrderByCfgDialogTitle')"
        width="760px"
        @closed="resetCreateOrderByCfgForm"
    >
      <el-form ref="createOrderByCfgFormRef" :model="createOrderByCfgForm" :rules="createOrderByCfgRules" label-width="90px">
        <el-form-item :label="t('pages.rechargeOrderList.playerId')" prop="userId">
          <el-input v-model="createOrderByCfgForm.userId" clearable :placeholder="t('pages.rechargeOrderList.enterPlayerId')"/>
        </el-form-item>
        <el-form-item :label="t('pages.rechargeOrderList.selectRechargeCfg')" prop="cfgId">
          <el-table
              v-loading="rechargeCfgLoading"
              :data="rechargeCfgOptions"
              highlight-current-row
              max-height="360"
              style="width: 100%"
              @current-change="handleRechargeCfgSelect"
          >
            <el-table-column width="48">
              <template #default="{ row }">
                <el-radio v-model="createOrderByCfgForm.cfgId" :label="row.id">&nbsp;</el-radio>
              </template>
            </el-table-column>
            <el-table-column :label="t('pages.rechargeOrderList.cfgId')" prop="id" width="100"/>
            <el-table-column :label="t('pages.rechargeOrderList.rechargeCfgName')" min-width="120" prop="name"/>
            <el-table-column :label="t('pages.rechargeOrderList.price')" width="100">
              <template #default="{ row }">{{ formatAmount(row.price) }}</template>
            </el-table-column>
            <el-table-column :label="t('pages.rechargeOrderList.gold')" width="120">
              <template #default="{ row }">{{ formatAmount(row.gold || 0) }}</template>
            </el-table-column>
            <el-table-column :label="t('pages.rechargeOrderList.rechargeCfgStatus')" width="100">
              <template #default="{ row }">
                <el-tag :type="row.status === 1 ? 'success' : 'info'">
                  {{ row.status === 1 ? t('pages.rechargeOrderList.cfgStatusOnShelf') : t('pages.rechargeOrderList.cfgStatusOffShelf') }}
                </el-tag>
              </template>
            </el-table-column>
          </el-table>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="createOrderByCfgDialogVisible = false">{{ t('common.cancel') }}</el-button>
        <el-button :loading="creatingOrderByCfg" type="primary" @click="handleCreateOrderByCfg">{{ t('common.confirm') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script lang="ts" setup>
import {useI18n} from 'vue-i18n'
import {computed, onMounted, reactive, ref} from 'vue'
import {ElMessage, ElMessageBox, type FormInstance, type FormRules} from 'element-plus'
import {rechargeCfgApi, rechargeOrderApi} from '@/api'
import type {RechargeCfg, RechargeOrder} from '@/types/api.ts'
import {usePagePermission} from '@/composables/usePagePermission'
import {useUserDetailNav} from '@/composables/useUserDetailNav'
import {buildCsvHeaders, useCmsAsyncExport} from '@/composables/useCmsAsyncExport'
import {CMS_EXPORT_TYPE_RECHARGE_ORDER} from '@/utils/cms-async-export'
import {
  buildRechargeOrderCsvColumns,
  buildRechargeOrderSourceLabels,
  buildRechargeOrderStatusLabels,
} from '@/utils/recharge-order-csv'
import {formatAmount, NUMBER_INPUT_DECIMALS} from '@/utils/number-format'
import {
  formatServerDateTimeInOffset,
  localDateEndInclusiveToUtcUnix,
  localDateStartToUtcUnix,
} from '@/utils/server-datetime'

interface SearchForm {
  orderId: string
  userId: string
  dateRange: string[]
  timezoneOffsetHours: number
  statusFilter: number
  sourceFilter: number
}

const timezoneOffsetHours = Array.from({length: 27}, (_, index) => index - 12)

const formatTimezoneLabel = (offsetHours: number) => {
  if (offsetHours === 0) {
    return 'UTC+0'
  }
  return offsetHours > 0 ? `UTC+${offsetHours}` : `UTC${offsetHours}`
}

const {t} = useI18n()
const {can} = usePagePermission('RechargeOrderList')
const {canViewUserDetail, openUserDetail} = useUserDetailNav('RechargeOrderList')
const {exporting, exportStatusTip, runExport} = useCmsAsyncExport()
const canManualCreateOrder = computed(() => can('manualCreateOrder'))
const canCreateOrderByRechargeCfg = computed(() => can('createOrderByRechargeCfg'))
const canManualRecharge = computed(() => can('manualRecharge'))
const loading = ref(false)
const manualRechargingId = ref('')
const createOrderDialogVisible = ref(false)
const createOrderByCfgDialogVisible = ref(false)
const creatingOrder = ref(false)
const creatingOrderByCfg = ref(false)
const rechargeCfgLoading = ref(false)
const rechargeCfgOptions = ref<RechargeCfg[]>([])
const createOrderFormRef = ref<FormInstance>()
const createOrderByCfgFormRef = ref<FormInstance>()
const tableData = ref<RechargeOrder[]>([])
const total = ref(0)
const currentPage = ref(1)
const pageSize = ref(10)

const searchForm = reactive<SearchForm>({
  orderId: '',
  userId: '',
  dateRange: [],
  timezoneOffsetHours: 7,
  statusFilter: 0,
  sourceFilter: 0,
})

const createOrderForm = reactive({
  userId: '',
  amount: undefined as number | undefined,
})

const createOrderByCfgForm = reactive({
  userId: '',
  cfgId: '',
})

const createOrderRules = computed<FormRules>(() => ({
  userId: [{required: true, message: t('pages.rechargeOrderList.playerIdRequired'), trigger: 'blur'}],
  amount: [{required: true, message: t('pages.rechargeOrderList.orderAmountRequired'), trigger: 'change'}],
}))

const createOrderByCfgRules = computed<FormRules>(() => ({
  userId: [{required: true, message: t('pages.rechargeOrderList.playerIdRequired'), trigger: 'blur'}],
  cfgId: [{required: true, message: t('pages.rechargeOrderList.rechargeCfgRequired'), trigger: 'change'}],
}))

const buildFilterParams = () => {
  const [startDate, endDate] = searchForm.dateRange || []
  const offsetMinutes = searchForm.timezoneOffsetHours * 60
  return {
    orderId: searchForm.orderId.trim(),
    userId: searchForm.userId.trim(),
    statusFilter: searchForm.statusFilter,
    source: searchForm.sourceFilter,
    startTime: startDate ? localDateStartToUtcUnix(startDate, offsetMinutes) : 0,
    endTime: endDate ? localDateEndInclusiveToUtcUnix(endDate, offsetMinutes) : 0,
  }
}

const buildQueryParams = () => ({
  pageIndex: currentPage.value,
  pageSize: pageSize.value,
  ...buildFilterParams(),
})

const handleExport = async () => {
  await runExport(
    CMS_EXPORT_TYPE_RECHARGE_ORDER,
    {
      headers: buildCsvHeaders(buildRechargeOrderCsvColumns(t)),
      statusLabels: buildRechargeOrderStatusLabels(t),
      sourceLabels: buildRechargeOrderSourceLabels(t),
      ...buildFilterParams(),
    },
    `recharge-order-${Date.now()}.csv`,
  )
}

const fetchOrderList = async () => {
  loading.value = true
  try {
    const response = await rechargeOrderApi.getRechargeOrderList(buildQueryParams())
    tableData.value = response.data || []
    total.value = response.total || 0
  } catch (error) {
    console.error('Failed to load recharge orders:', error)
    ElMessage.error(t('pages.rechargeOrderList.fetchFailed'))
  } finally {
    loading.value = false
  }
}

const handleSearch = () => {
  currentPage.value = 1
  fetchOrderList()
}

const handleTimezoneChange = () => {
  if (!searchForm.dateRange?.length) {
    return
  }
  currentPage.value = 1
  fetchOrderList()
}

const handleReset = () => {
  searchForm.orderId = ''
  searchForm.userId = ''
  searchForm.dateRange = []
  searchForm.statusFilter = 0
  searchForm.sourceFilter = 0
  currentPage.value = 1
  fetchOrderList()
}

const handleSizeChange = (size: number) => {
  pageSize.value = size
  fetchOrderList()
}

const handleCurrentChange = (page: number) => {
  currentPage.value = page
  fetchOrderList()
}

const formatRowIndex = (index: number) =>
    (currentPage.value - 1) * pageSize.value + index + 1

const afterManualRechargeSuccess = async (after: number) => {
  ElMessage.success(t('pages.rechargeOrderList.manualRechargeSuccess', {balance: formatAmount(after)}))
  await fetchOrderList()
}

const handleManualRecharge = async (row: RechargeOrder) => {
  try {
    await ElMessageBox.confirm(
        t('pages.rechargeOrderList.manualRechargeConfirm', {
          orderId: row.id,
          gold: formatAmount(row.gold),
          player: row.nickname || row.userId,
        }),
        t('pages.rechargeOrderList.manualRechargeTitle'),
        {
          confirmButtonText: t('common.confirm'),
          cancelButtonText: t('common.cancel'),
          type: 'warning',
        },
    )
    manualRechargingId.value = row.id
    const res = await rechargeOrderApi.manualRecharge(row.id)
    await afterManualRechargeSuccess(res.after)
  } catch (error) {
    if (error !== 'cancel') {
      console.error('Manual recharge failed:', error)
    }
  } finally {
    manualRechargingId.value = ''
  }
}

const openCreateOrderDialog = () => {
  createOrderDialogVisible.value = true
}

const fetchRechargeCfgOptions = async () => {
  rechargeCfgLoading.value = true
  try {
    const response = await rechargeCfgApi.getRechargeCfgList({
      pageIndex: 1,
      pageSize: 200,
      statusFilter: 0,
    })
    rechargeCfgOptions.value = (response.data || []).slice().sort((a, b) => (a.price || 0) - (b.price || 0))
  } catch (error) {
    console.error('Failed to load recharge cfg list:', error)
    ElMessage.error(t('pages.rechargeOrderList.loadRechargeCfgFailed'))
    rechargeCfgOptions.value = []
  } finally {
    rechargeCfgLoading.value = false
  }
}

const openCreateOrderByCfgDialog = async () => {
  createOrderByCfgDialogVisible.value = true
  if (rechargeCfgOptions.value.length === 0) {
    await fetchRechargeCfgOptions()
  }
}

const resetCreateOrderByCfgForm = () => {
  createOrderByCfgForm.userId = ''
  createOrderByCfgForm.cfgId = ''
  createOrderByCfgFormRef.value?.clearValidate()
}

const handleRechargeCfgSelect = (row: RechargeCfg | undefined) => {
  createOrderByCfgForm.cfgId = row?.id || ''
  createOrderByCfgFormRef.value?.validateField('cfgId').catch(() => undefined)
}

const handleCreateOrderByCfg = async () => {
  if (!createOrderByCfgFormRef.value) return
  try {
    await createOrderByCfgFormRef.value.validate()
  } catch {
    return
  }

  creatingOrderByCfg.value = true
  try {
    const res = await rechargeOrderApi.manualCreateOrder({
      userId: createOrderByCfgForm.userId.trim(),
      cfgId: createOrderByCfgForm.cfgId,
    })
    createOrderByCfgDialogVisible.value = false
    ElMessage.success(t('pages.rechargeOrderList.createOrderSuccess', {
      orderId: res.orderId,
      price: formatAmount(res.price),
      gold: formatAmount(res.gold),
    }))
    currentPage.value = 1
    await fetchOrderList()
  } catch (error) {
    console.error('Manual create order by cfg failed:', error)
  } finally {
    creatingOrderByCfg.value = false
  }
}

const resetCreateOrderForm = () => {
  createOrderForm.userId = ''
  createOrderForm.amount = undefined
  createOrderFormRef.value?.clearValidate()
}

const handleCreateOrder = async () => {
  if (!createOrderFormRef.value) return
  try {
    await createOrderFormRef.value.validate()
  } catch {
    return
  }

  creatingOrder.value = true
  try {
    const res = await rechargeOrderApi.manualCreateOrder({
      userId: createOrderForm.userId.trim(),
      amount: Number(createOrderForm.amount),
    })
    createOrderDialogVisible.value = false
    ElMessage.success(t('pages.rechargeOrderList.createOrderSuccess', {
      orderId: res.orderId,
      price: formatAmount(res.price),
      gold: formatAmount(res.gold),
    }))
    currentPage.value = 1
    await fetchOrderList()
  } catch (error) {
    console.error('Manual create order failed:', error)
  } finally {
    creatingOrder.value = false
  }
}

const formatUnixTime = (ts: number | null | undefined) => {
  if (!ts) return '-'
  return formatServerDateTimeInOffset(ts, searchForm.timezoneOffsetHours * 60)
}

const statusLabel = (status: number) => {
  switch (status) {
    case 1:
      return t('pages.rechargeOrderList.statusCompleted')
    case 2:
      return t('pages.rechargeOrderList.statusCancelled')
    case 3:
      return t('pages.rechargeOrderList.statusFailed')
    default:
      return t('pages.rechargeOrderList.statusPending')
  }
}

const statusTagType = (status: number) => {
  switch (status) {
    case 1:
      return 'success'
    case 2:
      return 'info'
    case 3:
      return 'danger'
    default:
      return 'warning'
  }
}

const sourceLabel = (source: number) => {
  switch (source) {
    case 1:
      return t('pages.rechargeOrderList.sourceAndroid')
    case 2:
      return t('pages.rechargeOrderList.sourceManual')
    case 3:
      return t('pages.rechargeOrderList.sourceH5')
    case 5:
      return t('pages.rechargeOrderList.sourceIOS')
    case 6:
      return t('pages.rechargeOrderList.sourceCoinMerchant')
    default:
      return String(source || '-')
  }
}

onMounted(() => {
  fetchOrderList()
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
  font-size: 16px;
  font-weight: bold;
}

.header-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.header-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.search-form {
  margin-bottom: 12px;
}

.list-summary {
  margin-bottom: 12px;
  color: var(--el-text-color-secondary);
  font-size: 14px;
}

.search-form .el-form-item {
  margin-bottom: 12px;
}

.pagination-container {
  margin-top: 20px;
  text-align: right;
}
</style>
