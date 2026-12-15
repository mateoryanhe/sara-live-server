import {definePageMessagesFromEn} from './_define'

const zh = {
  noticeTitle: '说明',
  noticeLine1: '填写具备 Cache Purge 的 Cloudflare API Token（账户级或全部站点均可）。无需填写 Zone ID，部署时会按官网域名自动解析对应 Zone。',
  noticeLine2: 'Token 还需能查询 Zone 列表（通常含 Zone Read）。开启后，ZIP 解压成功会按「域名 + urlPrefix」清除缓存。',
  noticeLine3: '清除失败不会导致部署失败，仅记录日志并在部署结果中提示。',
  enabled: '部署后自动清除 CDN 缓存',
  apiToken: 'API Token',
  apiTokenPlaceholder: '创建令牌时勾选 Cache Purge 权限',
  apiTokenRequired: '请填写 API Token',
  apiTokenKeepHint: '已配置 Token；不修改请留空',
  lastUpdated: '最近更新',
  fetchCfgFailed: '获取配置失败',
  saveSuccess: '保存成功',
  saveFailed: '保存失败',
  verifyToken: '校验 Token',
  verifySuccess: 'Token 有效',
  verifyFailed: 'Token 校验失败',
}

const en = {
  noticeTitle: 'Notes',
  noticeLine1: 'Set a Cloudflare API token with Cache Purge (account-wide or all zones). Zone ID is not required; the server resolves the zone from the official-site domain.',
  noticeLine2: 'The token also needs permission to list zones (typically Zone Read). After a successful ZIP deploy, cache is purged by domain + urlPrefix.',
  noticeLine3: 'Purge errors do not fail the deploy; they are logged and returned in the deploy result.',
  enabled: 'Purge CDN cache after deploy',
  apiToken: 'API Token',
  apiTokenPlaceholder: 'Token with Cache Purge permission',
  apiTokenRequired: 'API Token is required',
  apiTokenKeepHint: 'Token is saved; leave blank to keep unchanged',
  lastUpdated: 'Last updated',
  fetchCfgFailed: 'Failed to load config',
  saveSuccess: 'Saved',
  saveFailed: 'Save failed',
  verifyToken: 'Verify token',
  verifySuccess: 'Token is active',
  verifyFailed: 'Token verification failed',
}

export const cdnCachePurgeMessages = definePageMessagesFromEn(zh, en)