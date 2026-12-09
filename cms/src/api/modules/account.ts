import {request} from '../request'
import type {
    AnchorDetail,
    AnchorDailyEffectiveLiveItem,
    AnchorDailyEffectiveLiveQuery,
    AnchorListItem,
    GetAnchorTransferInfoRes,
    BanReq,
    BanAnchorReq,
    BatchSetAnchorReq,
    BatchSetAnchorRes,
    BatchSetSeniorAnchorReq,
    BatchImmediateSettlePlatformAnchorsReq,
    BatchImmediateSettlePlatformAnchorsRes,
    BatchResetPlatformAnchorUnsettledIncomeReq,
    BatchResetPlatformAnchorUnsettledIncomeRes,
    CancelReq,
    ExitGuildReq,
    ExitGuildRes,
    PageResponse,
    PlatformAnchorVisibilityItem,
    QueryAnchorListReq,
    QueryOffShelfLiveRoomListReq,
    OffShelfLiveRoomItem,
    QueryUserInfoReq,
    SetAnchorReq,
    SaveAnchorTransferInfoReq,
    SetCanRankReq,
    BatchOffShelfShowcaseLiveRoomsRes,
    BatchOnShelfShowcaseLiveRoomsRes,
    SetLiveRoomStatusReq,
    OffShelfLiveRoomWithAutoOnShelfReq,
    OffShelfLiveRoomWithAutoOnShelfRes,
    SetLiveRoomStatusRes,
    SetRechargeWhitelistReq,
    SetAppWhitelistReq,
    SetSeniorAnchorReq,
    SetPlatformAnchorTypeReq,
    SetPlatformAnchorTypeRes,
    SetUserAvatarReq,
    SetUserAvatarRes,
    SetLiveRoomCoverReq,
    SetLiveRoomCoverRes,
    SetUserTypeReq,
    UnBanAnchorReq,
    UnBanReq,
    UnCancelReq,
    UserDetail,
    UserInfo,
    CMSInviteeItem,
    CMSInviteeListQuery,
    CMSInviteLogItem,
    CMSInviteLogListQuery,
} from '@/types/api'

const accountApi = {
    // 封号
    ban: (data: BanReq) => {
        return request.post<boolean>('/account/ban', data)
    },

    // 封禁主播(含App推送)
    banAnchor: (data: BanAnchorReq) => {
        return request.post<boolean>('/account/banAnchor', data)
    },

    // 解封主播直播间
    unBanAnchor: (data: UnBanAnchorReq) => {
        return request.post<boolean>('/account/unBanAnchor', data)
    },

    // 解封
    unBan: (data: UnBanReq) => {
        return request.post<boolean>('/account/unBan', data)
    },

    // 注销
    cancel: (data: CancelReq) => {
        return request.post<boolean>('/account/cancel', data)
    },

    // 取消注销
    unCancel: (data: UnCancelReq) => {
        return request.post<boolean>('/account/unCancel', data)
    },

    // 获取用户信息
    getUserInfo: (data: QueryUserInfoReq) => {
        return request.post<PageResponse<UserInfo>>('/account/getUserInfo', data)
    },

    getAnchorList: (data: QueryAnchorListReq) => {
        return request.post<PageResponse<AnchorListItem>>('/account/getAnchorList', data)
    },

    batchImmediateSettlePlatformAnchors: (data: BatchImmediateSettlePlatformAnchorsReq) => {
        return request.post<BatchImmediateSettlePlatformAnchorsRes>('/account/batchImmediateSettlePlatformAnchors', data, {timeout: 5 * 60 * 1000})
    },
    batchResetPlatformAnchorUnsettledIncome: (data: BatchResetPlatformAnchorUnsettledIncomeReq) => {
        return request.post<BatchResetPlatformAnchorUnsettledIncomeRes>('/account/batchResetPlatformAnchorUnsettledIncome', data)
    },

    getPlatformAnchorListForVisibility: (data: QueryAnchorListReq) => {
        return request.post<PageResponse<AnchorListItem>>('/account/platformAnchorListForVisibility', data)
    },

    getPlatformAnchorVisibilityByUserList: (cmsUserId: string | number) => {
        return request.post<{list: PlatformAnchorVisibilityItem[]}>('/account/platformAnchorVisibilityByUserList', {cmsUserId})
    },

    batchGrantPlatformAnchorVisibility: (data: {cmsUserId: string | number; anchorIds: Array<string | number>}) => {
        return request.post<{success: boolean; grantedCount: number}>('/account/batchGrantPlatformAnchorVisibility', data)
    },

    batchRevokePlatformAnchorVisibility: (data: {cmsUserId: string | number; anchorIds: Array<string | number>}) => {
        return request.post<{success: boolean; revokedCount: number}>('/account/batchRevokePlatformAnchorVisibility', data)
    },

    getAnchorDetail: (anchorId: string | number) => {
        return request.post<AnchorDetail>('/account/getAnchorDetail', {anchorId})
    },

    getAnchorDailyEffectiveLiveList: (data: AnchorDailyEffectiveLiveQuery) => {
        return request.post<PageResponse<AnchorDailyEffectiveLiveItem>>('/account/getAnchorDailyEffectiveLiveList', data)
    },

    getUserDetail: (userId: string | number) => {
        return request.post<UserDetail>('/account/getUserDetail', {userId})
    },

    getInviteeList: (data: CMSInviteeListQuery) => {
        return request.post<PageResponse<CMSInviteeItem>>('/account/cmsInviteeList', data)
    },

    getInviteLogList: (data: CMSInviteLogListQuery) => {
        return request.post<PageResponse<CMSInviteLogItem>>('/account/cmsInviteLogList', data)
    },

    getOffShelfLiveRoomList: (data: QueryOffShelfLiveRoomListReq) => {
        return request.post<PageResponse<OffShelfLiveRoomItem>>('/account/getOffShelfLiveRoomList', data)
    },

    setAnchor: (data: SetAnchorReq) => {
        return request.post<boolean>('/account/setAnchor', data)
    },

    setSeniorAnchor: (data: SetSeniorAnchorReq) => {
        return request.post<boolean>('/account/setSeniorAnchor', data)
    },

    batchSetAnchor: (data: BatchSetAnchorReq) => {
        return request.post<BatchSetAnchorRes>('/account/batchSetAnchor', data)
    },

    batchSetSeniorAnchor: (data: BatchSetSeniorAnchorReq) => {
        return request.post<BatchSetAnchorRes>('/account/batchSetSeniorAnchor', data)
    },

    setUserType: (data: SetUserTypeReq) => {
        return request.post<boolean>('/account/setUserType', data)
    },

    setUserAvatar: (data: SetUserAvatarReq) => {
        return request.post<SetUserAvatarRes>('/account/setUserAvatar', data)
    },

    setCanRank: (data: SetCanRankReq) => {
        return request.post<boolean>('/account/setCanRank', data)
    },

    setRechargeWhitelist: (data: SetRechargeWhitelistReq) => {
        return request.post<boolean>('/account/setRechargeWhitelist', data)
    },

    setAppWhitelist: (data: SetAppWhitelistReq) => {
        return request.post<boolean>('/account/setAppWhitelist', data)
    },

    // 上架/下架主播直播间
    setLiveRoomStatus: (data: SetLiveRoomStatusReq) => {
        return request.post<SetLiveRoomStatusRes>('/account/setLiveRoomStatus', data)
    },

    offShelfLiveRoomWithAutoOnShelf: (data: OffShelfLiveRoomWithAutoOnShelfReq) => {
        return request.post<OffShelfLiveRoomWithAutoOnShelfRes>('/account/offShelfLiveRoomWithAutoOnShelf', data)
    },

    batchOffShelfShowcaseLiveRooms: () => {
        return request.post<BatchOffShelfShowcaseLiveRoomsRes>('/account/batchOffShelfShowcaseLiveRooms', {}, {timeout: 5 * 60 * 1000})
    },

    batchOnShelfShowcaseLiveRooms: () => {
        return request.post<BatchOnShelfShowcaseLiveRoomsRes>('/account/batchOnShelfShowcaseLiveRooms', {}, {timeout: 5 * 60 * 1000})
    },

    setLiveRoomCover: (data: SetLiveRoomCoverReq) => {
        return request.post<SetLiveRoomCoverRes>('/account/setLiveRoomCover', data)
    },

    // 退出工会(将工会ID置为0)
    exitGuild: (data: ExitGuildReq) => {
        return request.post<ExitGuildRes>('/account/exitGuild', data)
    },

    setPlatformAnchorType: (data: SetPlatformAnchorTypeReq) => {
        return request.post<SetPlatformAnchorTypeRes>('/account/setPlatformAnchorType', data)
    },

    getAnchorTransferInfo: (anchorId: string | number) => {
        return request.post<GetAnchorTransferInfoRes>('/account/getAnchorTransferInfo', {anchorId})
    },

    saveAnchorTransferInfo: (data: SaveAnchorTransferInfoReq) => {
        return request.post<{success: boolean}>('/account/saveAnchorTransferInfo', data)
    },
}

export default accountApi
