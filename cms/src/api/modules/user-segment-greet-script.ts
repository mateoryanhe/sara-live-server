import request from '../request'
import type {
    GetUserSegmentGreetScriptsRes,
    SaveUserSegmentGreetScriptsReq,
    SaveUserSegmentGreetScriptsRes,
} from '@/types/api'

export const userSegmentGreetScriptApi = {
    getScripts: () => {
        return request.post<GetUserSegmentGreetScriptsRes>('/userSegmentGreetScript/getUserSegmentGreetScripts', {})
    },

    saveScripts: (data: SaveUserSegmentGreetScriptsReq) => {
        return request.post<SaveUserSegmentGreetScriptsRes>('/userSegmentGreetScript/saveUserSegmentGreetScripts', data)
    },
}

export default userSegmentGreetScriptApi