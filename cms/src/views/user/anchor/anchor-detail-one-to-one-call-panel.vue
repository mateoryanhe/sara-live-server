<template>
  <div>
    <el-form :model="searchForm" class="search-form" inline label-width="100px">
      <el-form-item :label="t('pages.liveRecordList.startDate')">
        <el-date-picker
            v-model="searchForm.startDate"
            clearable
            format="YYYY-MM-DD"
            :placeholder="t('pages.liveRecordList.startDate')"
            style="width: 160px"
            type="date"
            value-format="YYYY-MM-DD"
        />
      </el-form-item>
      <el-form-item :label="t('pages.liveRecordList.endDate')">
        <el-date-picker
            v-model="searchForm.endDate"
            clearable
            format="YYYY-MM-DD"
            :placeholder="t('pages.liveRecordList.endDate')"
            style="width: 160px"
            type="date"
            value-format="YYYY-MM-DD"
        />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" @click="handleSearch">{{ t('common.query') }}</el-button>
        <el-button @click="handleReset">{{ t('common.reset') }}</el-button>
        <el-button v-if="canExport" :loading="exporting" @click="handleExport">{{ t('common.export') }}</el-button>
      </el-form-item>
    </el-form>

    <el-table v-loading="loading || exporting" :data="tableData" :element-loading-text="exportStatusTip || undefined" style="width: 100%">
      <el-table-column :label="t('pages.videoCallLogList.callOrderId')" min-width="180" prop="id"/>
      <el-table-column :label="t('pages.videoCallLogList.callerId')" min-width="140" prop="callerId"/>
      <el-table-column :label="t('pages.videoCallLogList.callerNickname')" min-width="120" prop="callerNickname"/>
      <el-table-column :label="t('pages.videoCallLogList.receiverId')" min-width="140" prop="receiverId"/>
      <el-table-column :label="t('pages.videoCallLogList.receiverNickname')" min-width="120" prop="receiverNickname"/>
      <el-table-column :label="t('common.status')" min-width="100" prop="statusText"/>
      <el-table-column :label="t('pages.videoCallLogList.callTime')" width="170">
        <template #default="{ row }">{{ formatDate(row.callStartTime) }}</template>
      </el-table-column>
      <el-table-column :label="t('pages.videoCallLogList.answerTime')" width="170">
        <template #default="{ row }">{{ formatDate(row.answerTime) }}</template>
      </el-table-column>
      <el-table-column :label="t('pages.videoCallLogList.endTime')" width="170">
        <template #default="{ row }">{{ formatDate(row.orderEndTime) }}</template>
      </el-table-column>
      <el-table-column :label="t('pages.videoCallLogList.callDuration')" width="110" prop="callDuration"/>
      <el-table-column :label="t('pages.videoCallLogList.totalCostDiamond')" width="120" prop="totalCost"/>
      <el-table-column :label="t('common.actions')" fixed="right" width="120">
        <template #default="{ row }">
          <el-button v-if="canViewScreenshot" link type="primary" @click="openScreenshots(row.id)">
            {{ t('pages.anchorList.viewCallScreenshots') }}
          </el-button>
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
          @current-change="handlePageChange"
          @size-change="handleSizeChange"
      />
    </div>
  </div>
</template>

<script lang="ts" setup>
import {computed, reactive, ref, watch} from 'vue'
import {useI18n} from 'vue-i18n'
import {useRouter} from 'vue-router'
import {ElMessage} from 'element-plus'
import {videoCallLogApi} from '@/api'
import type {VideoCallLogItem} from '@/types/api'
import {usePagePermission} from '@/composables/usePagePermission'
import {buildCsvHeaders, useCmsAsyncExport} from '@/composables/useCmsAsyncExport'
import {CMS_EXPORT_TYPE_VIDEO_CALL_LOG} from '@/utils/cms-async-export'
import {buildVideoCallLogCsvColumns} from '@/utils/video-call-log-csv'
import {formatServerDateOnly, formatServerDateTime as formatDate, toServerDayEndUnix, toServerDayStartUnix} from '@/utils/server-datetime'

const props = defineProps<{
  anchorId: string
  active: boolean
}>()

const {t} = useI18n()
const router = useRouter()
const {can} = usePagePermission('AnchorDetail')
const canExport = computed(() => can('exportOneToOneVideoCall'))
const canViewScreenshot = computed(() => can('viewCallScreenshot'))
const {exporting, exportStatusTip, runExport} = useCmsAsyncExport()
const loading = ref(false)
const tableData = ref<VideoCallLogItem[]>([])
const loaded = ref(false)

const pagination = reactive({
  pageIndex: 1,
  pageSize: 20,
  total: 0,
})

const createDefaultDateRange = () => {
  const end = new Date()
  const start = new Date(end.getTime() - 6 * 86400000)
  return {
    startDate: formatServerDateOnly(start),
    endDate: formatServerDateOnly(end),
  }
}

const searchForm = reactive(createDefaultDateRange())

const buildFilterParams = () => ({
  partyId: props.anchorId,
  source: 3,
  startTime: searchForm.startDate ? toServerDayStartUnix(searchForm.startDate) : 0,
  endTime: searchForm.endDate ? toServerDayEndUnix(searchForm.endDate) : 0,
})

const fetchList = async () => {
  if (!props.anchorId) {
    tableData.value = []
    pagination.total = 0
    return
  }
  loading.value = true
  try {
    const response = await videoCallLogApi.getVideoCallLogList({
      ...buildFilterParams(),
      pageIndex: pagination.pageIndex,
      pageSize: pagination.pageSize,
    })
    tableData.value = response.data || []
    pagination.total = response.total || 0
    loaded.value = true
  } catch (error) {
    console.error('Failed to load anchor 1v1 call records:', error)
    ElMessage.error(t('pages.videoCallLogList.fetchFailed'))
  } finally {
    loading.value = false
  }
}

const handleSearch = () => {
  pagination.pageIndex = 1
  fetchList()
}

const handleReset = () => {
  Object.assign(searchForm, createDefaultDateRange())
  pagination.pageIndex = 1
  fetchList()
}

const handlePageChange = (page: number) => {
  pagination.pageIndex = page
  fetchList()
}

const handleSizeChange = (size: number) => {
  pagination.pageSize = size
  pagination.pageIndex = 1
  fetchList()
}

const handleExport = async () => {
  if (!props.anchorId) {
    ElMessage.warning(t('common.exportEmpty'))
    return
  }
  await runExport(
    CMS_EXPORT_TYPE_VIDEO_CALL_LOG,
    {
      headers: buildCsvHeaders(buildVideoCallLogCsvColumns(t)),
      ...buildFilterParams(),
    },
    `anchor-one-to-one-call-${props.anchorId}-${Date.now()}.csv`,
  )
}

const openScreenshots = (orderId: string) => {
  if (!orderId || !props.anchorId) {
    return
  }
  router.push({
    name: 'AnchorCallScreenshot',
    query: {
      anchorId: props.anchorId,
      orderId,
    },
  })
}

const resetState = () => {
  loaded.value = false
  tableData.value = []
  pagination.pageIndex = 1
  pagination.total = 0
  Object.assign(searchForm, createDefaultDateRange())
}

watch(
  () => props.anchorId,
  () => {
    resetState()
    if (props.active) {
      fetchList()
    }
  },
)

watch(
  () => props.active,
  (active) => {
    if (active && !loaded.value && props.anchorId) {
      fetchList()
    }
  },
  {immediate: true},
)
</script>

<style scoped>
.search-form {
  margin-bottom: 16px;
}

.pagination {
  margin-top: 16px;
  display: flex;
  justify-content: flex-end;
}
</style>
