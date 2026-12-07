<template>
  <div class="page-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>{{ t('pages.appPkgList.riskCountriesTitle') }}</span>
          <el-button @click="goBack">{{ t('pages.appPkgList.backToList') }}</el-button>
        </div>
      </template>

      <el-alert :closable="false" class="notice" show-icon type="info" :title="packageName || t('pages.appPkgList.packageNameMissing')">
        <p>{{ t('pages.appPkgList.riskCountriesHint') }}</p>
      </el-alert>

      <el-skeleton v-if="loading" :rows="6" animated/>
      <el-empty v-else-if="groups.length === 0" :description="t('pages.appPkgList.noRiskCountries')"/>
      <div v-else class="continent-grid">
        <el-card
            v-for="group in groups"
            :key="group.continent"
            class="continent-card"
            shadow="hover"
            tabindex="0"
            @click="openContinent(group.continent)"
            @keyup.enter="openContinent(group.continent)"
        >
          <div class="continent-card__body">
            <div>
              <div class="continent-name">{{ continentLabel(group.continent) }}</div>
              <div class="country-count">{{ t('pages.appPkgList.riskCountryCount', {total: group.countries.length}) }}</div>
            </div>
            <div class="continent-card__action">
              <el-tag round :type="group.selectedCount > 0 ? 'success' : 'info'">
                {{ t('pages.appPkgList.riskCountrySelected', {selected: group.selectedCount, total: group.countries.length}) }}
              </el-tag>
              <span>{{ t('pages.appPkgList.openContinent') }}</span>
              <el-icon><ArrowRight/></el-icon>
            </div>
          </div>
        </el-card>
      </div>
    </el-card>
  </div>
</template>

<script lang="ts" setup>
import {computed, onMounted, ref} from 'vue'
import {useRoute, useRouter} from 'vue-router'
import {useI18n} from 'vue-i18n'
import {ArrowRight} from '@element-plus/icons-vue'
import {ElMessage} from 'element-plus'
import {appPkgApi, type AppPkgRiskCountryGroup} from '@/api/modules/appPkg'

const {t} = useI18n()
const route = useRoute()
const router = useRouter()
const loading = ref(false)
const groups = ref<AppPkgRiskCountryGroup[]>([])
const packageName = computed(() => String(route.query.packageName || '').trim())

const continentNames: Record<string, { zh: string; en: string }> = {
  NORTH_AMERICA: {zh: '北美洲', en: 'North America'},
  EUROPE: {zh: '欧洲', en: 'Europe'},
  SOUTH_AMERICA: {zh: '南美洲', en: 'South America'},
  ASIA: {zh: '亚洲', en: 'Asia'},
  MIDDLE_EAST: {zh: '中东', en: 'Middle East'},
  AFRICA: {zh: '非洲', en: 'Africa'},
}

const continentLabel = (continent: string) => {
  const item = continentNames[continent]
  return item ? `${item.zh} / ${item.en}` : continent
}

const fetchConfig = async () => {
  if (!packageName.value) {
    groups.value = []
    return
  }
  loading.value = true
  try {
    const response = await appPkgApi.getAppPkgRiskCountries(packageName.value)
    groups.value = response.continents || []
  } catch (error) {
    console.error('fetch risk countries failed:', error)
    ElMessage.error(t('pages.appPkgList.fetchFailed'))
  } finally {
    loading.value = false
  }
}

const openContinent = (continent: string) => {
  void router.push({
    name: 'AppPkgRiskCountryContinent',
    params: {continent},
    query: {packageName: packageName.value},
  })
}

const goBack = () => {
  void router.push('/config/app-pkg-list')
}

onMounted(fetchConfig)
</script>

<style scoped>
.card-header,
.continent-card__body,
.continent-card__action {
  display: flex;
  align-items: center;
}

.card-header,
.continent-card__body {
  justify-content: space-between;
}

.notice {
  margin-bottom: 20px;
}

.continent-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: 16px;
}

.continent-card {
  cursor: pointer;
}

.continent-name {
  font-size: 17px;
  font-weight: 600;
}

.country-count {
  margin-top: 8px;
  color: var(--el-text-color-secondary);
  font-size: 13px;
}

.continent-card__action {
  gap: 8px;
  color: var(--el-color-primary);
  font-size: 13px;
}
</style>
