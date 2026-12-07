<template>
  <div class="page-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <div class="header-title">
            <el-button @click="goBack">{{ t('pages.appPkgList.backToContinents') }}</el-button>
            <span>{{ continentLabel(continent) }}</span>
          </div>
          <div class="header-actions">
            <el-button @click="selectAll">{{ t('pages.appPkgList.selectAll') }}</el-button>
            <el-button @click="clearSelected">{{ t('pages.appPkgList.clearSelected') }}</el-button>
            <el-button type="primary" :loading="saving" @click="handleSave">{{ t('pages.appPkgList.saveRiskCountries') }}</el-button>
          </div>
        </div>
      </template>

      <el-alert :closable="false" class="notice" show-icon type="info" :title="packageName"/>

      <el-skeleton v-if="loading" :rows="8" animated/>
      <el-empty v-else-if="countries.length === 0" :description="t('pages.appPkgList.noRiskCountries')"/>
      <el-checkbox-group v-else v-model="selectedCodes" class="country-list">
        <el-checkbox v-for="row in countries" :key="row.countryCode" :value="row.countryCode" class="country-item">
          <strong>{{ row.countryNameZh || row.countryCode }}</strong>
          <span>{{ row.countryNameEn }} ({{ row.countryCode }})</span>
        </el-checkbox>
      </el-checkbox-group>
    </el-card>
  </div>
</template>

<script lang="ts" setup>
import {computed, onMounted, ref} from 'vue'
import {useRoute, useRouter} from 'vue-router'
import {useI18n} from 'vue-i18n'
import {ElMessage} from 'element-plus'
import {appPkgApi, type AppPkgRiskCountryItem} from '@/api/modules/appPkg'

const {t} = useI18n()
const route = useRoute()
const router = useRouter()
const loading = ref(false)
const saving = ref(false)
const countries = ref<AppPkgRiskCountryItem[]>([])
const selectedCodes = ref<string[]>([])
const otherSelectedCodes = ref<string[]>([])
const packageName = computed(() => String(route.query.packageName || '').trim())
const continent = computed(() => String(route.params.continent || '').trim().toUpperCase())

const continentNames: Record<string, { zh: string; en: string }> = {
  NORTH_AMERICA: {zh: '北美洲', en: 'North America'},
  EUROPE: {zh: '欧洲', en: 'Europe'},
  SOUTH_AMERICA: {zh: '南美洲', en: 'South America'},
  ASIA: {zh: '亚洲', en: 'Asia'},
  MIDDLE_EAST: {zh: '中东', en: 'Middle East'},
  AFRICA: {zh: '非洲', en: 'Africa'},
}

const continentLabel = (value: string) => {
  const item = continentNames[value]
  return item ? `${item.zh} / ${item.en}` : value
}

const fetchConfig = async () => {
  if (!packageName.value) {
    return
  }
  loading.value = true
  try {
    const response = await appPkgApi.getAppPkgRiskCountries(packageName.value)
    const group = (response.continents || []).find((item) => item.continent === continent.value)
    countries.value = group?.countries || []
    const currentCodes = new Set(countries.value.map((item) => item.countryCode))
    selectedCodes.value = countries.value.filter((item) => item.selected).map((item) => item.countryCode)
    otherSelectedCodes.value = (response.countryCodes || []).filter((code) => !currentCodes.has(code))
    if (!group) {
      ElMessage.error(t('pages.appPkgList.noRiskCountries'))
    }
  } catch (error) {
    console.error('fetch risk country continent failed:', error)
    ElMessage.error(t('pages.appPkgList.fetchFailed'))
  } finally {
    loading.value = false
  }
}

const selectAll = () => {
  selectedCodes.value = countries.value.map((item) => item.countryCode)
}

const clearSelected = () => {
  selectedCodes.value = []
}

const handleSave = async () => {
  if (!packageName.value) {
    return
  }
  saving.value = true
  try {
    await appPkgApi.saveAppPkgRiskCountries({
      packageName: packageName.value,
      countryCodes: [...otherSelectedCodes.value, ...selectedCodes.value],
    })
    ElMessage.success(t('common.updateSuccess'))
  } catch (error) {
    console.error('save risk countries failed:', error)
    ElMessage.error(t('pages.appPkgList.saveFailed'))
  } finally {
    saving.value = false
  }
}

const goBack = () => {
  void router.push({
    path: '/config/app-pkg-risk-countries',
    query: {packageName: packageName.value},
  })
}

onMounted(fetchConfig)
</script>

<style scoped>
.card-header,
.header-title,
.header-actions {
  display: flex;
  align-items: center;
  gap: 12px;
}

.card-header {
  justify-content: space-between;
}

.notice {
  margin-bottom: 16px;
}

.country-list {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 12px;
}

.country-item {
  height: auto;
  margin-right: 0;
  align-items: flex-start;
}

.country-item span {
  display: block;
  color: var(--el-text-color-secondary);
  font-size: 12px;
}
</style>
