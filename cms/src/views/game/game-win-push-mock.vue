<template>
  <div class="page-container">
    <el-card>
      <template #header>
        <span>{{ t('menu.GameWinPushMockManagement') }}</span>
      </template>
      <p class="page-desc">{{ t('pages.gameWinPushMock.pageDesc') }}</p>
      <el-form
          ref="formRef"
          :model="form"
          :rules="rules"
          class="mock-form"
          label-width="120px"
          @submit.prevent
      >
        <el-form-item :label="t('pages.gameWinPushMock.userId')" prop="userId">
          <el-input
              v-model="form.userId"
              clearable
              :placeholder="t('pages.gameWinPushMock.userIdPlaceholder')"
              style="max-width: 320px"
          />
        </el-form-item>
        <el-form-item :label="t('pages.gameWinPushMock.winAmount')" prop="winAmount">
          <el-input-number
              v-model="form.winAmount"
              :min="0.01"
              :precision="2"
              :step="10"
              style="width: 200px"
          />
        </el-form-item>
        <el-form-item :label="t('pages.gameWinPushMock.gameCode')" prop="gameCode">
          <el-select
              v-model="form.gameCode"
              v-loading="gamesLoading"
              filterable
              :placeholder="t('pages.gameWinPushMock.gameCodePlaceholder')"
              style="width: 100%; max-width: 480px"
          >
            <el-option
                v-for="g in shelfGames"
                :key="g.gameCode"
                :label="gameOptionLabel(g)"
                :value="g.gameCode"
            />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button
              v-if="canPush"
              :loading="pushing"
              type="primary"
              @click="handlePush"
          >
            {{ t('pages.gameWinPushMock.push') }}
          </el-button>
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import {computed, onMounted, reactive, ref} from 'vue'
import type {FormInstance, FormRules} from 'element-plus'
import {ElMessage} from 'element-plus'
import {useI18n} from 'vue-i18n'
import {gamePlatformApi} from '@/api/modules/gamePlatform'
import type {GameShelfItem} from '@/types/api'
import {hasButtonPermission} from '@/utils/permission'

const {t} = useI18n()
const formRef = ref<FormInstance>()
const pushing = ref(false)
const gamesLoading = ref(false)
const shelfGames = ref<GameShelfItem[]>([])

const form = reactive({
  userId: '',
  winAmount: 100,
  gameCode: '',
})

const rules: FormRules = {
  userId: [{required: true, message: () => t('pages.gameWinPushMock.userIdPlaceholder'), trigger: 'blur'}],
  winAmount: [{required: true, type: 'number', min: 0.01, trigger: 'change'}],
  gameCode: [{required: true, message: () => t('pages.gameWinPushMock.gameCodePlaceholder'), trigger: 'change'}],
}

const canPush = computed(() => hasButtonPermission('GameWinPushMockManagement', 'push'))

function gameOptionLabel(g: GameShelfItem) {
  const name = g.liveGameName || g.nameEn || g.name || ''
  return name ? `${g.gameCode} — ${name}` : g.gameCode
}

async function loadShelfGames() {
  gamesLoading.value = true
  try {
    const res = await gamePlatformApi.getGameShelfList({pageIndex: 1, pageSize: 500})
    shelfGames.value = res.data ?? []
  } catch (e) {
    console.error(e)
    ElMessage.error(t('pages.gameWinPushMock.loadGamesFailed'))
  } finally {
    gamesLoading.value = false
  }
}

async function handlePush() {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) {
    return
  }
  pushing.value = true
  try {
    const res = await gamePlatformApi.mockGameWinPush({
      userId: form.userId.trim(),
      gameCode: form.gameCode,
      winAmount: form.winAmount,
    })
    if (res?.success) {
      const roomId = res.liveRoomId ?? '0'
      ElMessage.success(`${t('pages.gameWinPushMock.pushSuccess')} (${t('pages.gameWinPushMock.liveRoomIdHint', {id: roomId})})`)
    } else {
      ElMessage.error(t('pages.gameWinPushMock.pushFailed'))
    }
  } catch (e) {
    console.error(e)
    ElMessage.error(t('pages.gameWinPushMock.pushFailed'))
  } finally {
    pushing.value = false
  }
}

onMounted(() => {
  loadShelfGames()
})
</script>

<style scoped>
.page-desc {
  color: var(--el-text-color-secondary);
  margin: 0 0 20px;
  line-height: 1.5;
}

.mock-form {
  max-width: 640px;
}
</style>