import request from '../request'
import type {
    GetShareAppDownloadCfgRes,
    SaveShareAppDownloadCfgReq,
    SaveShareAppDownloadCfgRes,
} from '@/types/api'

export const shareAppDownloadApi = {
    getShareAppDownloadCfg: (packageName?: string) => {
        return request.post<GetShareAppDownloadCfgRes>('/shareAppDownload/getShareAppDownloadCfg', {
            packageName: packageName?.trim() || '',
        })
    },

    saveShareAppDownloadCfg: (data: SaveShareAppDownloadCfgReq) => {
        return request.post<SaveShareAppDownloadCfgRes>('/shareAppDownload/saveShareAppDownloadCfg', {
            id: data.id,
            packageName: data.packageName?.trim() || '',
            shareText: data.shareText,
        })
    },
}

export default shareAppDownloadApi
