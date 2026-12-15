/**
 * Cloudflare CDN 缓存清除配置（CMS）
 */
import request from '../request'

export interface CdnCachePurgeCfgItem {
  id: string
  enabled: boolean
  zoneId: string
  apiToken: string
  apiTokenConfigured: boolean
  createdAt?: string
  updatedAt?: string
}

export interface GetCdnCachePurgeCfgRes {
  cfg: CdnCachePurgeCfgItem | null
}

export interface SaveCdnCachePurgeCfgReq {
  id: number
  enabled: boolean
  zoneId: string
  apiToken?: string
}

export interface VerifyCdnCachePurgeTokenRes {
  success: boolean
  message: string
}

export const cdnCachePurgeApi = {
  getCdnCachePurgeCfg: () => {
    return request.post<GetCdnCachePurgeCfgRes>('/cdnCachePurge/getCdnCachePurgeCfg', {})
  },

  saveCdnCachePurgeCfg: (data: SaveCdnCachePurgeCfgReq) => {
    return request.post<{success: boolean; id: string}>('/cdnCachePurge/saveCdnCachePurgeCfg', data)
  },

  verifyCdnCachePurgeToken: () => {
    return request.post<VerifyCdnCachePurgeTokenRes>('/cdnCachePurge/verifyCdnCachePurgeToken', {})
  },
}

export default cdnCachePurgeApi