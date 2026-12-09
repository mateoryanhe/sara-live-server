import request from '../request'
import type {CallScreenshotItem, PageResponse, VideoCallLogItem, VideoCallLogQuery} from '@/types/api'

export const videoCallLogApi = {
    getVideoCallLogList: (params: VideoCallLogQuery) => {
        return request.post<PageResponse<VideoCallLogItem>>('/call/cmsVideoCallLogList', params)
    },
    getCallScreenshots: (params: {orderId: string; pageIndex: number; pageSize: number}) => {
        return request.post<PageResponse<CallScreenshotItem>>('/call/cmsCallScreenshotList', params)
    },
}
