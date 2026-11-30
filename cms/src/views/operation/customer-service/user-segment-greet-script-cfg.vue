<template>
  <div class="page-container">
    <el-card v-loading="loading">
      <template #header>
        <div class="card-header">
          <span>{{ t('menu.UserSegmentGreetScriptManagement') }}</span>
          <el-tag v-if="meta.editLangSupported" size="small" type="success">
            {{ t('pages.userSegmentGreetScript.editLangTag') }}: {{ meta.editLang.toUpperCase() }}
          </el-tag>
          <el-tag v-else size="small" type="warning">
            {{ t('pages.userSegmentGreetScript.editLangUnsupported') }}
          </el-tag>
        </div>
      </template>

      <el-alert
          :closable="false"
          class="tip-alert"
          show-icon
          :title="t('pages.userSegmentGreetScript.tipTitle')"
          type="info"
      >
        <p>{{ t('pages.userSegmentGreetScript.tipLine1') }}</p>
        <p>{{ t('pages.userSegmentGreetScript.tipLine2') }}</p>
        <p>{{ t('pages.userSegmentGreetScript.tipLine3') }}</p>
      </el-alert>

      <p v-if="meta.updatedAt" class="meta-updated">{{ t('pages.customerServiceCfg.lastUpdated') }}: {{ meta.updatedAt }}</p>

      <el-collapse v-model="activeSegments" class="segment-collapse">
        <el-collapse-item
            v-for="seg in segments"
            :key="seg.segmentKey"
            :name="seg.segmentKey"
        >
          <template #title>
            <span class="segment-title">{{ seg.segmentName }}</span>
            <el-tag class="segment-count" size="small" type="info">
              {{ t('pages.userSegmentGreetScript.lineCount', {count: seg.lines.length}) }}
            </el-tag>
          </template>

          <el-form label-width="120px" class="segment-form">
            <el-form-item :label="t('pages.userSegmentGreetScript.styleLabel')">
              <el-select v-model="seg.styleKey" :disabled="!canEditScripts" style="max-width: 320px">
                <el-option
                    v-for="opt in styleOptions"
                    :key="opt.key"
                    :label="opt.name"
                    :value="opt.key"
                />
              </el-select>
            </el-form-item>

            <el-form-item :label="t('pages.userSegmentGreetScript.linesLabel')">
              <div v-if="!seg.lines.length" class="empty-lines">{{ t('pages.userSegmentGreetScript.emptyLines') }}</div>
              <div v-for="(_, idx) in seg.lines" :key="idx" class="line-row">
                <span class="line-index">{{ idx + 1 }}</span>
                <el-input
                    v-model="seg.lines[idx]"
                    :disabled="!canEditScripts"
                    :placeholder="t('pages.userSegmentGreetScript.linePlaceholder')"
                    type="textarea"
                    :rows="2"
                />
                <el-button
                    v-if="canEditScripts"
                    link
                    type="danger"
                    @click="removeLine(seg, idx)"
                >
                  {{ t('common.delete') }}
                </el-button>
              </div>
              <el-button v-if="canEditScripts" class="mt-8" @click="addLine(seg)">
                {{ t('pages.userSegmentGreetScript.addLine') }}
              </el-button>
            </el-form-item>

            <el-form-item v-if="canEditScripts" :label="t('pages.userSegmentGreetScript.bulkImport')">
              <el-input
                  v-model="bulkText[seg.segmentKey]"
                  :placeholder="t('pages.userSegmentGreetScript.bulkImportPlaceholder')"
                  :rows="5"
                  type="textarea"
              />
              <el-button class="mt-8" type="primary" plain @click="applyBulk(seg)">
                {{ t('pages.userSegmentGreetScript.applyBulk') }}
              </el-button>
            </el-form-item>
          </el-form>
        </el-collapse-item>
      </el-collapse>

      <div class="footer-actions">
        <el-button v-if="canSave" :disabled="!canEditScripts" :loading="saving" type="primary" @click="handleSave">
          {{ t('pages.userSegmentGreetScript.saveAll') }}
        </el-button>
        <el-button @click="fetchScripts">{{ t('common.refresh') }}</el-button>
      </div>
    </el-card>
  </div>
</template>

<script lang="ts" setup>
import {computed, onMounted, reactive, ref, watch} from 'vue'
import {useI18n} from 'vue-i18n'
import {ElMessage} from 'element-plus'
import {userSegmentGreetScriptApi} from '@/api/modules/user-segment-greet-script'
import type {UserSegmentGreetScriptSegmentItem, UserSegmentGreetScriptStyleOption} from '@/types/api'
import {usePagePermission} from '@/composables/usePagePermission'

const {t, locale} = useI18n()
const loading = ref(false)
const saving = ref(false)
const {can} = usePagePermission('UserSegmentGreetScriptManagement')
const canSave = computed(() => can('save'))

const meta = reactive({
  editLang: 'en',
  editLangSupported: false,
  updatedAt: '',
})

const styleOptions = ref<UserSegmentGreetScriptStyleOption[]>([])
const segments = ref<UserSegmentGreetScriptSegmentItem[]>([])
const activeSegments = ref<string[]>([])
const bulkText = reactive<Record<string, string>>({})

const canEditScripts = computed(() => {
  const loc = String(locale.value || '')
  return loc === 'en' || loc === 'id'
})

function cloneSegments(list: UserSegmentGreetScriptSegmentItem[]): UserSegmentGreetScriptSegmentItem[] {
  return (list || []).map(item => ({
    ...item,
    lines: [...(item.lines || [])],
  }))
}

function addLine(seg: UserSegmentGreetScriptSegmentItem) {
  if (!seg.lines) {
    seg.lines = []
  }
  if (seg.lines.length >= 50) {
    return
  }
  seg.lines.push('')
}

function removeLine(seg: UserSegmentGreetScriptSegmentItem, idx: number) {
  seg.lines.splice(idx, 1)
}

function parseBulkLines(text: string): string[] {
  const seen = new Set<string>()
  const out: string[] = []
  for (const line of text.split('\n')) {
    const s = line.trim()
    if (!s || seen.has(s)) {
      continue
    }
    seen.add(s)
    out.push(s)
    if (out.length >= 50) {
      break
    }
  }
  return out
}

function applyBulk(seg: UserSegmentGreetScriptSegmentItem) {
  const parsed = parseBulkLines(bulkText[seg.segmentKey] || '')
  if (!parsed.length) {
    return
  }
  seg.lines = parsed
  bulkText[seg.segmentKey] = ''
}

async function fetchScripts() {
  loading.value = true
  try {
    const res = await userSegmentGreetScriptApi.getScripts()
    meta.editLang = res.editLang || 'en'
    meta.editLangSupported = !!res.editLangSupported
    meta.updatedAt = res.updatedAt || ''
    styleOptions.value = res.styleOptions || []
    segments.value = cloneSegments(res.segments || [])
    if (!activeSegments.value.length && segments.value.length) {
      activeSegments.value = segments.value.map(s => s.segmentKey)
    }
  } finally {
    loading.value = false
  }
}

async function handleSave() {
  if (!canEditScripts.value) {
    ElMessage.warning(t('pages.userSegmentGreetScript.saveNeedLang'))
    return
  }
  saving.value = true
  try {
    const payload = {
      segments: segments.value.map(seg => ({
        segmentKey: seg.segmentKey,
        styleKey: seg.styleKey,
        lines: seg.lines
            .map(s => s.trim())
            .filter(s => s !== ''),
      })),
    }
    await userSegmentGreetScriptApi.saveScripts(payload)
    ElMessage.success(t('pages.userSegmentGreetScript.saveSuccess'))
    await fetchScripts()
  } finally {
    saving.value = false
  }
}

watch(locale, () => {
  fetchScripts()
})

onMounted(() => {
  fetchScripts()
})
</script>

<style scoped>
.card-header {
  display: flex;
  align-items: center;
  gap: 12px;
}

.tip-alert {
  margin-bottom: 16px;
}

.meta-updated {
  margin: 0 0 12px;
  color: var(--el-text-color-secondary);
  font-size: 13px;
}

.segment-collapse {
  margin-bottom: 20px;
}

.segment-title {
  font-weight: 600;
  margin-right: 8px;
}

.segment-count {
  vertical-align: middle;
}

.segment-form {
  padding: 8px 4px 0;
}

.line-row {
  display: flex;
  gap: 8px;
  align-items: flex-start;
  margin-bottom: 8px;
  width: 100%;
}

.line-row :deep(.el-textarea) {
  flex: 1;
}

.line-index {
  width: 28px;
  flex-shrink: 0;
  text-align: right;
  color: var(--el-text-color-secondary);
  line-height: 32px;
}

.empty-lines {
  color: var(--el-text-color-secondary);
  margin-bottom: 8px;
}

.mt-8 {
  margin-top: 8px;
}

.footer-actions {
  display: flex;
  gap: 12px;
}
</style>