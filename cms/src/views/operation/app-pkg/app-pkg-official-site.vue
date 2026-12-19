<template>
  <div>
    <div class="page-toolbar">
      <span>{{ packageName }}</span>
      <el-button @click="goBack">{{ t('pages.appPkgList.backToList') }}</el-button>
    </div>
    <StaticSiteDeployPage
        v-if="packageName"
        :deploy-api="deployApi"
        :default-deploy-path="defaultDeployPath"
        lock-deploy-path
        domain-example="web.mivya.live"
        enable-chunked-zip-upload
        page-name="OfficialSiteDeployManagement"
        title-key="menu.OfficialSiteDeployManagement"
    />
    <el-empty v-else :description="t('pages.appPkgList.packageNameMissing')" />
  </div>
</template>

<script lang="ts" setup>
import {computed} from 'vue'
import {useRoute, useRouter} from 'vue-router'
import {useI18n} from 'vue-i18n'
import StaticSiteDeployPage from '@/components/config/static-site-deploy-page.vue'
import {createAppPkgOfficialSiteDeployApi} from '@/api/modules/app-pkg-official-site-deploy'

const {t} = useI18n()
const route = useRoute()
const router = useRouter()
const packageName = computed(() => String(route.query.packageName || '').trim())

const defaultDeployPath = computed(() =>
    packageName.value
        ? `/home/ec2-user/cdn/app-pkg-official-site/${packageName.value}`
        : '/home/ec2-user/cdn/app-pkg-official-site',
)

const deployApi = computed(() => createAppPkgOfficialSiteDeployApi(packageName.value))

const goBack = () => {
  void router.push('/config/app-pkg-list')
}
</script>

<style scoped>
.page-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 20px 20px 0;
}
</style>