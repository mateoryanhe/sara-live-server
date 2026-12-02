<template>
  <div>
    <div class="page-toolbar">
      <span>{{ packageName }}</span>
      <el-button @click="goBack">{{ t('pages.appPkgList.backToList') }}</el-button>
    </div>
    <StaticSiteDeployPage
        :deploy-api="officialSiteDeployApi"
        default-deploy-path="/home/ec2-user/cdn/official-site"
        domain-example="web.saralive.net"
        enable-chunked-zip-upload
        page-name="OfficialSiteDeployManagement"
        title-key="menu.OfficialSiteDeployManagement"
    />
  </div>
</template>

<script lang="ts" setup>
import {computed} from 'vue'
import {useRoute, useRouter} from 'vue-router'
import {useI18n} from 'vue-i18n'
import StaticSiteDeployPage from '@/components/config/static-site-deploy-page.vue'
import {officialSiteDeployApi} from '@/api/modules/official-site-deploy'

const {t} = useI18n()
const route = useRoute()
const router = useRouter()
const packageName = computed(() => String(route.query.packageName || '').trim())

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
