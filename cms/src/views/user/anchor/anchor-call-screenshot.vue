<template>
  <div class="page-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>{{ t('pages.anchorList.callScreenshotTitle') }}</span>
          <el-button @click="goBack">{{ t('pages.anchorList.back') }}</el-button>
        </div>
      </template>

      <div v-loading="loading">
        <el-empty v-if="!loading && screenshots.length === 0" :description="t('pages.anchorList.callScreenshotEmpty')"/>
        <div v-else class="screenshot-grid">
          <el-card v-for="item in screenshots" :key="item.id" :body-style="{ padding: '8px' }" shadow="hover">
            <el-image
                :preview-src-list="previewUrls"
                :src="item.imageUrl"
                class="screenshot-image"
                fit="cover"
                hide-on-click-modal
                preview-teleported
            />
            <div class="screenshot-meta">{{ formatDate(item.createdAt) }}</div>
          </el-card>
        </div>
      </div>

      <div class="pagination">
        <el-pagination
            v-model:current-page="pagination.pageIndex"
            v-model:page-size="pagination.pageSize"
            :page-sizes="[12, 20, 40, 60]"
            :total="pagination.total"
            layout="total, sizes, prev, pager, next, jumper"
            @current-change="handlePageChange"
            @size-change="handleSizeChange"
        />
      </div>
    </el-card>
  </div>
</template>

<script lang="ts" setup>
import {computed, reactive, ref, watch} from 'vue'
import {useRoute, useRouter} from 'vue-router'
import {useI18n} from 'vue-i18n'
import {ElMessage} from 'element-plus'
import {videoCallLogApi} from '@/api'
import type {CallScreenshotItem} from '@/types/api'
import {formatServerDateTime as formatDate} from '@/utils/server-datetime'

const route = useRoute()
const router = useRouter()
const {t} = useI18n()

const loading = ref(false)
const screenshots = ref<CallScreenshotItem[]>([])
const pagination = reactive({
  pageIndex: 1,
  pageSize: 20,
  total: 0,
})

const queryText = (key: string) => {
  const value = route.query[key]
  if (Array.isArray(value)) {
    return String(value[0] ?? '')
  }
  return value == null ? '' : String(value)
}

const orderId = computed(() => queryText('orderId'))
const anchorId = computed(() => queryText('anchorId'))
const previewUrls = computed(() => screenshots.value.map(item => item.imageUrl).filter(Boolean))

const fetchList = async () => {
  if (!orderId.value) {
    screenshots.value = []
    pagination.total = 0
    return
  }
  loading.value = true
  try {
    const response = await videoCallLogApi.getCallScreenshots({
      orderId: orderId.value,
      pageIndex: pagination.pageIndex,
      pageSize: pagination.pageSize,
    })
    screenshots.value = response.data || []
    pagination.total = response.total || 0
  } catch (error) {
    console.error('Failed to load call screenshots:', error)
    ElMessage.error(t('pages.anchorList.callScreenshotFetchFailed'))
  } finally {
    loading.value = false
  }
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

const goBack = () => {
  if (!anchorId.value) {
    router.back()
    return
  }
  router.push({
    path: '/user/anchor/anchor-detail',
    query: {
      id: anchorId.value,
      tab: 'oneToOneVideoCall',
    },
  })
}

watch(orderId, () => {
  pagination.pageIndex = 1
  fetchList()
}, {immediate: true})
</script>

<style scoped>
.card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.screenshot-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(180px, 1fr));
  gap: 16px;
}

.screenshot-image {
  width: 100%;
  aspect-ratio: 1;
  border-radius: 8px;
}

.screenshot-meta {
  margin-top: 8px;
  color: var(--el-text-color-secondary);
  font-size: 12px;
}

.pagination {
  margin-top: 16px;
  display: flex;
  justify-content: flex-end;
}
</style>
