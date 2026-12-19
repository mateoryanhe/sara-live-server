import {request} from '../request'
import type {AppPkg, AppPkgQuery, PageResponse} from '@/types/api'

export type AppPkgSavePayload = {
    packageName: string
    remark?: string
    attributionEnabled?: boolean
    attributionProvider?: string
    appsFlyerDevKey?: string
    appsFlyerAppId?: string
    riskCheckEnabled?: boolean
}

export const appPkgApi = {
    getAppPkgList: (params: AppPkgQuery) => {
        return request.post<PageResponse<AppPkg>>('/appPkg/appPkgList', params)
    },

    createAppPkg: (data: AppPkgSavePayload) => {
        return request.post<{ id: string }>('/appPkg/createAppPkg', data)
    },

    updateAppPkg: (data: AppPkgSavePayload & { id: string | number }) => {
        return request.post<boolean>('/appPkg/updateAppPkg', data)
    },

    deleteAppPkg: (id: string | number) => {
        return request.post<boolean>('/appPkg/deleteAppPkg', {id})
    },

    getAppPkgAttribution: (packageName: string) => {
        return request.post<import('@/types/api').GetAppPkgAttributionRes>('/appPkg/getAppPkgAttribution', {packageName})
    },

    saveAppPkgAttribution: (data: import('@/types/api').SaveAppPkgAttributionReq) => {
        return request.post<import('@/types/api').SaveAppPkgAttributionRes>('/appPkg/saveAppPkgAttribution', data)
    },

    getAppPkgPrivacyPolicy: (packageName: string) => {
        return request.post<import('@/types/api').GetAppPkgPrivacyPolicyRes>('/appPkg/getAppPkgPrivacyPolicy', {packageName})
    },

    saveAppPkgPrivacyPolicy: (data: import('@/types/api').SaveAppPkgPrivacyPolicyReq) => {
        return request.post<import('@/types/api').SaveAppPkgPrivacyPolicyRes>('/appPkg/saveAppPkgPrivacyPolicy', data)
    },

    getAppPkgEntry: (packageName: string) => {
        return request.post<import('@/types/api').GetAppPkgEntryRes>('/appPkg/getAppPkgEntry', {packageName})
    },

    saveAppPkgEntry: (data: import('@/types/api').SaveAppPkgEntryReq) => {
        return request.post<import('@/types/api').SaveAppPkgEntryRes>('/appPkg/saveAppPkgEntry', data)
    },

    getAppPkgThirdPayVisibility: (packageName: string) => {
        return request.post<import('@/types/api').GetAppPkgThirdPayVisibilityRes>('/appPkg/getAppPkgThirdPayVisibility', {packageName})
    },

    saveAppPkgThirdPayVisibility: (data: import('@/types/api').SaveAppPkgThirdPayVisibilityReq) => {
        return request.post<import('@/types/api').SaveAppPkgThirdPayVisibilityRes>('/appPkg/saveAppPkgThirdPayVisibility', data)
    },

    getAppPkgGooglePlayOrderVerify: (packageName: string) => {
        return request.post<import('@/types/api').GetAppPkgGooglePlayOrderVerifyRes>('/appPkg/getAppPkgGooglePlayOrderVerify', {packageName})
    },

    saveAppPkgGooglePlayOrderVerify: (data: import('@/types/api').SaveAppPkgGooglePlayOrderVerifyReq) => {
        return request.post<import('@/types/api').SaveAppPkgGooglePlayOrderVerifyRes>('/appPkg/saveAppPkgGooglePlayOrderVerify', data)
    },
}

export default appPkgApi
