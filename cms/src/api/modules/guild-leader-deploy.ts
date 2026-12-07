import type {AxiosProgressEvent} from 'axios'
import {request} from '../request'

export interface GuildLeaderDeployInfo {
    domain: string
    urlPrefix: string
    deployPath: string
    acceptExt: string
    lastUploadAt: string
}

export interface DeployGuildLeaderZipRes {
    fileCount: number
    dirCount: number
    deployPath: string
    urlPrefix: string
}

export interface GetGuildLeaderDeployInfoRes {
    info: GuildLeaderDeployInfo | null
}

export interface SaveGuildLeaderDeployCfgReq {
    domain: string
    deployPath: string
}

export interface SaveGuildLeaderDeployCfgRes {
    success: boolean
}

export const guildLeaderDeployApi = {
    getGuildLeaderDeployInfo: () => {
        return request.post<GetGuildLeaderDeployInfoRes>('/guildLeaderDeploy/getGuildLeaderDeployInfo', {})
    },

    saveGuildLeaderDeployCfg: (data: SaveGuildLeaderDeployCfgReq) => {
        return request.post<SaveGuildLeaderDeployCfgRes>('/guildLeaderDeploy/saveGuildLeaderDeployCfg', data)
    },

    deployZip: (file: File, onUploadProgress?: (percent: number) => void) => {
        const formData = new FormData()
        formData.append('file', file)
        return request.post<DeployGuildLeaderZipRes>('/guildLeaderDeploy/deployZip', formData, {
            timeout: 0,
            onUploadProgress: (event: AxiosProgressEvent) => {
                if (!onUploadProgress || !event.total) {
                    return
                }
                onUploadProgress(Math.min(100, Math.round((event.loaded * 100) / event.total)))
            },
        })
    },
}

export default guildLeaderDeployApi
