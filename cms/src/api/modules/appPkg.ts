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

    getAppPkgRiskCountries: (packageName: string) => {
        return request.post<AppPkgRiskCountriesRes>('/appPkg/getAppPkgRiskCountries', {packageName})
    },

    saveAppPkgRiskCountries: (data: { packageName: string; countryCodes: string[] }) => {
        return request.post<{ success: boolean; countryCodes: string[] }>('/appPkg/saveAppPkgRiskCountries', data)
    },
}

export interface AppPkgRiskCountryItem {
    countryCode: string
    countryNameZh: string
    countryNameEn: string
    selected: boolean
}

export interface AppPkgRiskCountryGroup {
    continent: string
    selectedCount: number
    countries: AppPkgRiskCountryItem[]
}

export interface AppPkgRiskCountriesRes {
    packageName: string
    countryCodes: string[]
    continents: AppPkgRiskCountryGroup[]
}

export default appPkgApi
