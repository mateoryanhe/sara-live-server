import type {AxiosProgressEvent} from 'axios'
import {request} from '../request'

export interface ThirdPayDeployInfo {
    domain: string
    urlPrefix: string
    deployPath: string
    acceptExt: string
    lastUploadAt: string
    androidVisible: boolean
    h5Visible: boolean
}

export interface DeployThirdPayZipRes {
    fileCount: number
    dirCount: number
    deployPath: string
    urlPrefix: string
    cdnPurgeStatus?: 'ok' | 'skipped' | 'failed'
    cdnPurgeMessage?: string
}

export interface GetThirdPayDeployInfoRes {
    info: ThirdPayDeployInfo | null
}

export interface SaveThirdPayDeployCfgReq {
    domain: string
    deployPath: string
    androidVisible: boolean
    h5Visible: boolean
}

export interface SaveThirdPayDeployCfgRes {
    success: boolean
}

export const thirdPayDeployApi = {
    getThirdPayDeployInfo: () => {
        return request.post<GetThirdPayDeployInfoRes>('/thirdPayDeploy/getThirdPayDeployInfo', {})
    },

    saveThirdPayDeployCfg: (data: SaveThirdPayDeployCfgReq) => {
        return request.post<SaveThirdPayDeployCfgRes>('/thirdPayDeploy/saveThirdPayDeployCfg', data)
    },

    deployZip: (file: File, onUploadProgress?: (percent: number) => void) => {
        const formData = new FormData()
        formData.append('file', file)
        return request.post<DeployThirdPayZipRes>('/thirdPayDeploy/deployZip', formData, {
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

export default thirdPayDeployApi
