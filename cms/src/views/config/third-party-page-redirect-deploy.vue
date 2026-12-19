<template>
  <StaticSiteDeployPage
      :deploy-api="thirdPartyPageRedirectDeployApi"
      default-deploy-path="/home/ec2-user/cdn/third-party-page-redirect"
      domain-example="t.saralive.net"
      enable-chunked-zip-upload
      page-name="ThirdPartyPageRedirectDeployManagement"
      title-key="menu.ThirdPartyPageRedirectDeployManagement"
  />
</template>

<script lang="ts" setup>
import StaticSiteDeployPage from '@/components/config/static-site-deploy-page.vue'
import {thirdPartyPageRedirectDeployApi} from '@/api/modules/official-site-deploy'
</script>