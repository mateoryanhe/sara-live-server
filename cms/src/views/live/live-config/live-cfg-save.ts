import type {LiveCfg, SaveLiveCfgReq} from '@/types/api'
import {truncateNumber} from '@/utils/number-format'

export function defaultLiveCfgValues(): Omit<LiveCfg, 'id' | 'createdAt' | 'updatedAt'> {
    return {
        paidDanmakuPrice: 0,
        audienceListRefreshSeconds: 300,
        callScreenshotIntervalSeconds: 40,
        oneToOneDailyFreeSeconds: 30,
        showcaseLiveRoomEnabled: false,
        audienceGameListHidden: false,
        anchorGameListHidden: false,
        gameLiveRoomEnabled: false,
        voiceChatLiveRoomEnabled: false,
        oneToOneLiveRoomEnabled: false,
        personalAnchorAlbumEnabled: false,
        maxAnchorPhotos: 100,
        maxAnchorVideos: 100,
        maxAnchorVideoFileSizeMB: 100,
    }
}

/** 将库表配置与本次表单改动合并为 saveLiveCfg 请求体（避免分页面保存互相覆盖）。 */
export function buildSaveLiveCfgReq(
    cfg: LiveCfg | null | undefined,
    patch: Partial<SaveLiveCfgReq>,
): SaveLiveCfgReq {
    const base = cfg ? {...defaultLiveCfgValues(), ...cfg} : defaultLiveCfgValues()
    const merged = {...base, ...patch}
    const idRaw = cfg?.id ?? '0'
    return {
        id: idRaw === '0' ? 0 : Number(idRaw),
        paidDanmakuPrice: truncateNumber(merged.paidDanmakuPrice ?? 0),
        audienceListRefreshSeconds: merged.audienceListRefreshSeconds || 300,
        callScreenshotIntervalSeconds: merged.callScreenshotIntervalSeconds || 40,
        oneToOneDailyFreeSeconds: merged.oneToOneDailyFreeSeconds ?? 30,
        showcaseLiveRoomEnabled: merged.showcaseLiveRoomEnabled ?? false,
        audienceGameListHidden: merged.audienceGameListHidden ?? false,
        anchorGameListHidden: merged.anchorGameListHidden ?? false,
        gameLiveRoomEnabled: merged.gameLiveRoomEnabled ?? false,
        voiceChatLiveRoomEnabled: merged.voiceChatLiveRoomEnabled ?? false,
        oneToOneLiveRoomEnabled: merged.oneToOneLiveRoomEnabled ?? false,
        personalAnchorAlbumEnabled: merged.personalAnchorAlbumEnabled ?? false,
        maxAnchorPhotos: merged.maxAnchorPhotos || 100,
        maxAnchorVideos: merged.maxAnchorVideos || 100,
        maxAnchorVideoFileSizeMB: merged.maxAnchorVideoFileSizeMB || 100,
    }
}