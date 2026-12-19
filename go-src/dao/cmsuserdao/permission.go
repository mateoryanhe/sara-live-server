package cmsuserdao

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"xr-game-server/core/cache"
	"xr-game-server/entity/cms"
)

var rolePermissionCacheMgr *cache.ListCache[*entity.Permission]

func initRolePermissionCache() {
	rolePermissionCacheMgr = cache.NewListCache[*entity.Permission]()
}

func loadRolePermissionsFromDB(roleId uint64) []*entity.Permission {
	list := make([]*entity.Permission, 0)
	_ = g.DB().Model(string(entity.TbPermission)).Where("role_id = ?", roleId).Scan(&list)
	return list
}

// GetGetPermissionList 按角色获取权限列表(走缓存)
func GetGetPermissionList(roleId uint64) []*entity.Permission {
	if roleId == 0 || rolePermissionCacheMgr == nil {
		return []*entity.Permission{}
	}
	v := rolePermissionCacheMgr.MustGetList(gctx.New(), roleId, func(ctx context.Context) ([]*entity.Permission, error) {
		return loadRolePermissionsFromDB(roleId), nil
	})
	return v
}

// CheckCmsApiPermission CMS 中间件按 URL 校验用户接口权限
func CheckCmsApiPermission(userId uint64, apiPath string) bool {
	user := GetCMSUserById(userId)
	if user == nil {
		return false
	}
	if entity.CMSUserIsAdmin(user) {
		if !entity.CMSUserIsSuperAdmin(user) && isDataSyncApiPath(apiPath) {
			return false
		}
		return true
	}
	return RoleHasApiPath(user.RoleId, apiPath)
}

// RoleHasApiPath 角色是否拥有该接口路径权限
func RoleHasApiPath(roleId uint64, apiPath string) bool {
	if roleId == 0 || apiPath == "" {
		return false
	}
	if roleHasApiPathExact(roleId, apiPath) {
		return true
	}
	// 有任意数据同步按钮权限时,允许只读目标 API 配置(同步前确认弹窗)
	if apiPath == "/dataSync/getDataSyncCfg" && roleHasDataSyncSyncPermission(roleId) {
		return true
	}
	for _, alias := range cmsApiPermissionAliasPaths(apiPath) {
		if roleHasApiPathExact(roleId, alias) {
			return true
		}
	}
	return false
}

func roleHasDataSyncSyncPermission(roleId uint64) bool {
	for _, p := range GetGetPermissionList(roleId) {
		if p != nil && strings.HasPrefix(p.ApiPath, "/dataSync/sync") {
			return true
		}
	}
	return false
}

func roleHasApiPathExact(roleId uint64, apiPath string) bool {
	for _, p := range GetGetPermissionList(roleId) {
		if p != nil && p.ApiPath == apiPath {
			return true
		}
	}
	return false
}

func cmsApiPermissionAliasPaths(apiPath string) []string {
	switch apiPath {
	case "/appPkg/getAppPkgPrivacyPolicy", "/appPkg/getAppPkgAttribution", "/appPkg/getAppPkgEntry", "/appPkg/getAppPkgThirdPayVisibility", "/appPkg/getAppPkgGooglePlayOrderVerify":
		return []string{"/appPkg/appPkgList"}
	case "/shareAppDownload/getShareAppDownloadCfg":
		return []string{"/appPkg/appPkgList", "/shareAppDownload/getShareAppDownloadCfg"}
	case "/appPkg/saveAppPkgPrivacyPolicy", "/appPkg/saveAppPkgAttribution", "/appPkg/saveAppPkgEntry", "/appPkg/saveAppPkgThirdPayVisibility", "/appPkg/saveAppPkgGooglePlayOrderVerify":
		return []string{"/appPkg/updateAppPkg"}
	case "/shareAppDownload/saveShareAppDownloadCfg":
		return []string{"/appPkg/updateAppPkg", "/shareAppDownload/saveShareAppDownloadCfg"}
	case "/gamePlatform/cmsGameStartLink":
		return []string{"/gamePlatform/gameShelfList"}
	case "/account/getUserDetail":
		return []string{"/account/getUserInfo", "/liveRecord/cmsLiveRecordList", "/liveRevenueLog/cmsLiveRevenueLogList", "/gold/sub", "/diamond/sub"}
	case "/account/getUserInfo":
		return []string{"/gold/sub", "/diamond/sub"}
	case "/account/getAnchorDailyEffectiveLiveList":
		return []string{"/account/getAnchorDetail"}
	case "/guild/getGuildDailyEffectiveLiveList":
		return []string{"/guild/getGuildDetail"}
	case "/guild/guildVisibilityList":
		return []string{"/guild/guildVisibilityByUserList", "/guild/grantGuildVisibility", "/guild/batchGrantGuildVisibility", "/guild/revokeGuildVisibility", "/guild/batchRevokeGuildVisibility", "/guild/guildListForVisibility", "/cmsuser/cmsUserList"}
	case "/guild/guildVisibilityByUserList":
		return []string{"/guild/guildVisibilityList", "/guild/batchGrantGuildVisibility", "/guild/batchRevokeGuildVisibility", "/guild/guildListForVisibility", "/cmsuser/cmsUserList"}
	case "/guild/grantGuildVisibility":
		return []string{"/guild/guildVisibilityList", "/guild/guildVisibilityByUserList", "/guild/batchGrantGuildVisibility", "/guild/revokeGuildVisibility", "/guild/guildListForVisibility", "/cmsuser/cmsUserList"}
	case "/guild/batchGrantGuildVisibility":
		return []string{"/guild/guildVisibilityList", "/guild/guildVisibilityByUserList", "/guild/grantGuildVisibility", "/guild/batchRevokeGuildVisibility", "/guild/guildListForVisibility", "/cmsuser/cmsUserList"}
	case "/guild/revokeGuildVisibility":
		return []string{"/guild/guildVisibilityList", "/guild/guildVisibilityByUserList", "/guild/grantGuildVisibility", "/guild/batchRevokeGuildVisibility"}
	case "/guild/batchRevokeGuildVisibility":
		return []string{"/guild/guildVisibilityList", "/guild/guildVisibilityByUserList", "/guild/batchGrantGuildVisibility", "/guild/revokeGuildVisibility"}
	case "/guild/guildListForVisibility":
		return []string{"/guild/guildVisibilityByUserList", "/guild/batchGrantGuildVisibility", "/guild/batchRevokeGuildVisibility", "/cmsuser/cmsUserList"}
	case "/account/platformAnchorVisibilityList":
		return []string{"/account/platformAnchorVisibilityByUserList", "/account/grantPlatformAnchorVisibility", "/account/batchGrantPlatformAnchorVisibility", "/account/revokePlatformAnchorVisibility", "/account/batchRevokePlatformAnchorVisibility", "/account/platformAnchorListForVisibility", "/cmsuser/cmsUserList"}
	case "/account/platformAnchorVisibilityByUserList":
		return []string{"/account/platformAnchorVisibilityList", "/account/batchGrantPlatformAnchorVisibility", "/account/batchRevokePlatformAnchorVisibility", "/account/platformAnchorListForVisibility", "/cmsuser/cmsUserList"}
	case "/account/grantPlatformAnchorVisibility":
		return []string{"/account/platformAnchorVisibilityList", "/account/platformAnchorVisibilityByUserList", "/account/batchGrantPlatformAnchorVisibility", "/account/revokePlatformAnchorVisibility", "/account/platformAnchorListForVisibility", "/cmsuser/cmsUserList"}
	case "/account/batchGrantPlatformAnchorVisibility":
		return []string{"/account/platformAnchorVisibilityList", "/account/platformAnchorVisibilityByUserList", "/account/grantPlatformAnchorVisibility", "/account/batchRevokePlatformAnchorVisibility", "/account/platformAnchorListForVisibility", "/cmsuser/cmsUserList"}
	case "/account/revokePlatformAnchorVisibility":
		return []string{"/account/platformAnchorVisibilityList", "/account/platformAnchorVisibilityByUserList", "/account/grantPlatformAnchorVisibility", "/account/batchRevokePlatformAnchorVisibility"}
	case "/account/batchRevokePlatformAnchorVisibility":
		return []string{"/account/platformAnchorVisibilityList", "/account/platformAnchorVisibilityByUserList", "/account/batchGrantPlatformAnchorVisibility", "/account/revokePlatformAnchorVisibility"}
	case "/account/platformAnchorListForVisibility":
		return []string{"/account/platformAnchorVisibilityByUserList", "/account/batchGrantPlatformAnchorVisibility", "/account/batchRevokePlatformAnchorVisibility", "/cmsuser/cmsUserList"}
	case "/coinMerchant/coinMerchantList":
		return []string{"/coinMerchant/createCoinMerchant", "/coinMerchant/resetCoinMerchantPassword", "/coinMerchant/cancelCoinMerchant"}
	case "/coinMerchant/createCoinMerchant":
		return []string{"/coinMerchant/coinMerchantList", "/coinMerchant/resetCoinMerchantPassword", "/coinMerchant/cancelCoinMerchant"}
	case "/coinMerchant/resetCoinMerchantPassword":
		return []string{"/coinMerchant/coinMerchantList", "/coinMerchant/createCoinMerchant", "/coinMerchant/cancelCoinMerchant"}
	case "/coinMerchant/cancelCoinMerchant":
		return []string{"/coinMerchant/coinMerchantList", "/coinMerchant/createCoinMerchant", "/coinMerchant/resetCoinMerchantPassword"}
	case "/coinMerchantRechargeCfg/coinMerchantRechargeCfgList":
		return []string{"/coinMerchantRechargeCfg/createCoinMerchantRechargeCfg", "/coinMerchantRechargeCfg/updateCoinMerchantRechargeCfg", "/coinMerchantRechargeCfg/deleteCoinMerchantRechargeCfg", "/coinMerchantRechargeCfg/onShelfCoinMerchantRechargeCfg", "/coinMerchantRechargeCfg/offShelfCoinMerchantRechargeCfg"}
	case "/coinMerchantRechargeCfg/createCoinMerchantRechargeCfg":
		return []string{"/coinMerchantRechargeCfg/coinMerchantRechargeCfgList", "/coinMerchantRechargeCfg/updateCoinMerchantRechargeCfg"}
	case "/coinMerchantRechargeCfg/updateCoinMerchantRechargeCfg":
		return []string{"/coinMerchantRechargeCfg/coinMerchantRechargeCfgList", "/coinMerchantRechargeCfg/createCoinMerchantRechargeCfg", "/coinMerchantRechargeCfg/onShelfCoinMerchantRechargeCfg", "/coinMerchantRechargeCfg/offShelfCoinMerchantRechargeCfg"}
	case "/coinMerchantRechargeCfg/deleteCoinMerchantRechargeCfg":
		return []string{"/coinMerchantRechargeCfg/coinMerchantRechargeCfgList"}
	case "/coinMerchantRechargeCfg/onShelfCoinMerchantRechargeCfg":
		return []string{"/coinMerchantRechargeCfg/coinMerchantRechargeCfgList", "/coinMerchantRechargeCfg/offShelfCoinMerchantRechargeCfg", "/coinMerchantRechargeCfg/updateCoinMerchantRechargeCfg"}
	case "/coinMerchantRechargeCfg/offShelfCoinMerchantRechargeCfg":
		return []string{"/coinMerchantRechargeCfg/coinMerchantRechargeCfgList", "/coinMerchantRechargeCfg/onShelfCoinMerchantRechargeCfg", "/coinMerchantRechargeCfg/updateCoinMerchantRechargeCfg"}
	case "/guild/guildList":
		return []string{"/guild/cmsGuildAnchorDailyEffectiveLiveList", "/guild/cmsMyGuildAnchorDailyEffectiveLiveList", "/liveRecord/cmsLiveRecordList", "/liveRecord/cmsDailyEffectiveLiveList", "/liveRevenueLog/cmsLiveRevenueLogList"}
	case "/guild/cmsGuildAnchorDailyEffectiveLiveList":
		return []string{"/guild/cmsGuildAnchorIncomeSettlementLogList", "/guild/getGuildDetail", "/guild/guildList", "/account/getAnchorList"}
	case "/guild/setGuildAnchorType":
		return []string{"/account/setPlatformAnchorType"}
	case "/guild/getGuildTransferInfo":
		return []string{"/guild/saveGuildTransferInfo"}
	case "/guild/saveGuildTransferInfo":
		return []string{"/guild/getGuildTransferInfo"}
	case "/account/getAnchorTransferInfo":
		return []string{"/account/saveAnchorTransferInfo"}
	case "/account/saveAnchorTransferInfo":
		return []string{"/account/getAnchorTransferInfo"}
	case "/cmsExport/getJob":
		return []string{"/cmsExport/submitJob"}
	case "/cmsExport/deleteExport":
		return []string{"/cmsExport/submitJob"}
	case "/logQuery/getJob":
		// 与 cmsExport 一致: 有 submitJob 即可轮询任务 / 删导出临时文件
		return []string{"/logQuery/submitJob"}
	case "/logQuery/deleteExport":
		return []string{"/logQuery/submitJob"}
	case "/cmsuser/createGuildCMSUser":
		return []string{"/role/roleList"}
	case "/role/roleList":
		return []string{"/cmsuser/createGuildCMSUser"}
	case "/guild/cmsMyGuildAnchorDailyEffectiveLiveList":
		return []string{"/guild/getMyGuildProfile", "/guild/getMyOwnedGuildAnchorList"}
	case "/guild/getMyOwnedGuildAnchorList":
		return []string{"/guild/getMyGuildProfile"}
	case "/guild/getMyGuildAnchorList":
		return []string{"/guild/getMyGuildProfile", "/account/getAnchorList"}
	case "/guild/getMyGuildAnchorDailyEffectiveLiveList":
		return []string{"/guild/getMyGuildProfile", "/account/getAnchorDailyEffectiveLiveList"}
	case "/guild/cmsMyGuildAnchorVideoCallRevenueLogList":
		return []string{"/guild/getMyGuildProfile"}
	case "/guild/cmsMyGuildAnchorDailyEffectiveLiveLogList":
		return []string{"/guild/getMyGuildProfile"}
	case "/guild/cmsMyGuildAnchorVideoCallTotalList":
		return []string{"/guild/getMyGuildProfile"}
	case "/account/getAnchorList":
		return []string{"/liveRecord/cmsLiveRecordList", "/liveRecord/cmsDailyEffectiveLiveList", "/liveRevenueLog/cmsLiveRevenueLogList", "/account/getAnchorList", "/guild/cmsGuildAnchorDailyEffectiveLiveList", "/guild/cmsMyGuildAnchorDailyEffectiveLiveList", "/guild/getMyOwnedGuildAnchorList"}
	case "/liveRecord/cmsDailyEffectiveLiveList":
		return []string{"/liveRecord/cmsLiveRecordList", "/account/getAnchorList", "/guild/guildList"}
	case "/liveRecord/cmsWeeklyUnsettledLiveList":
		return []string{"/liveRecord/cmsLiveRecordList", "/account/getAnchorList", "/guild/guildList"}
	case "/liveRevenueLog/cmsLiveRevenueLogList":
		return []string{"/liveRecord/cmsLiveRecordList", "/account/getAnchorList", "/guild/guildList"}
	case "/liveRecord/cmsLiveRecordList":
		return []string{"/liveRevenueLog/cmsLiveRevenueLogList"}
	case "/account/getAnchorDetail":
		return []string{"/liveRecord/cmsLiveRecordList", "/liveRevenueLog/cmsLiveRevenueLogList"}
	case "/shortVideo/shortVideoStorageStat":
		return []string{"/shortVideo/shortVideoList"}
	case "/shortVideo/onShelfShortVideo", "/shortVideo/offShelfShortVideo":
		return []string{"/shortVideo/updateShortVideo"}
	case "/rechargeCfg/rechargeCfgList":
		return []string{"/rechargeOrder/manualCreateOrder"}
	case "/rechargeOrder/getChannelPayUserProfileForTest":
		return []string{"/rechargeOrder/createChannelRechargeOrderTest"}
	case "/fiatCurrency/haiPayRegionList":
		return []string{"/rechargeOrder/createChannelRechargeOrderTest"}
	case "/officialSiteDeploy/initFileUpload", "/officialSiteDeploy/uploadFileChunk", "/officialSiteDeploy/completeFileUpload", "/officialSiteDeploy/abortFileUpload":
		return []string{"/officialSiteDeploy/deployZip"}
	case "/appPkg/getAppPkgOfficialSiteDeployInfo":
		return []string{"/officialSiteDeploy/getOfficialSiteDeployInfo", "/appPkg/appPkgList"}
	case "/appPkg/saveAppPkgOfficialSiteDeployCfg":
		return []string{"/officialSiteDeploy/saveOfficialSiteDeployCfg"}
	case "/appPkg/deployAppPkgOfficialSiteZip":
		return []string{"/officialSiteDeploy/deployZip"}
	case "/appPkg/initAppPkgOfficialSiteFileUpload", "/appPkg/uploadAppPkgOfficialSiteFileChunk", "/appPkg/completeAppPkgOfficialSiteFileUpload", "/appPkg/abortAppPkgOfficialSiteFileUpload":
		return []string{"/appPkg/deployAppPkgOfficialSiteZip", "/officialSiteDeploy/deployZip"}
	case "/thirdPayOfficialSiteDeploy/initFileUpload", "/thirdPayOfficialSiteDeploy/uploadFileChunk", "/thirdPayOfficialSiteDeploy/completeFileUpload", "/thirdPayOfficialSiteDeploy/abortFileUpload":
		return []string{"/thirdPayOfficialSiteDeploy/deployZip"}
	case "/sofieOfficialSiteDeploy/initFileUpload", "/sofieOfficialSiteDeploy/uploadFileChunk", "/sofieOfficialSiteDeploy/completeFileUpload", "/sofieOfficialSiteDeploy/abortFileUpload":
		return []string{"/sofieOfficialSiteDeploy/deployZip"}
	case "/sofieOfficialSiteDeploy/saveOfficialSiteDeployCfgUpload":
		return []string{"/sofieOfficialSiteDeploy/saveSofieOfficialSiteDeployCfg"}
	case "/thirdPartyPageRedirectDeploy/initFileUpload", "/thirdPartyPageRedirectDeploy/uploadFileChunk", "/thirdPartyPageRedirectDeploy/completeFileUpload", "/thirdPartyPageRedirectDeploy/abortFileUpload":
		return []string{"/thirdPartyPageRedirectDeploy/deployZip"}
	case "/apkPromotionChannel/uploadApkFileChunk",
		"/apkPromotionChannel/completeApkPromotionChannelApkUpload",
		"/apkPromotionChannel/abortApkPromotionChannelApkUpload":
		return []string{"/apkPromotionChannel/initApkPromotionChannelApkUpload"}
	case "/sysStat/getSysStat",
		"/sysStat/getUserStatTrend",
		"/sysStat/getGameBetUserTrend",
		"/resourceMetric/getResourceMetricOnlineTrend",
		"/resourceMetric/getResourceMetricGameStatTrend",
		"/trackingEvent/getMinuteLiveActivityTrend":
		return dashboardSysStatTrendAliasPaths()
	case "/trackingEvent/getHotLiveRoomJoinTrend",
		"/trackingEvent/getLiveFirstFrameRenderTrend",
		"/trackingEvent/getHotLiveRoomLeaveTrend",
		"/trackingEvent/getHotLiveRoomGiftClickTrend":
		return hotLiveRoomTrackingTrendAliasPaths()
	case "/trackingEvent/getCall1v1InitiateTrend":
		return call1v1TrackingTrendAliasPaths()
	case "/trackingEvent/getCall1v1RoomCallTrend":
		return call1v1TrackingTrendAliasPaths()
	case "/trackingEvent/getCall1v1ConnectSuccessTrend":
		return call1v1TrackingTrendAliasPaths()
	case "/trackingEvent/getOneToOneRoomListTrend":
		return call1v1TrackingTrendAliasPaths()
	case "/trackingEvent/getMiniGameRoundStartTrend",
		"/trackingEvent/getMiniGameRoundResultTrend",
		"/trackingEvent/getMiniGameExposureTrend",
		"/trackingEvent/getMiniGameWebViewLoadTrend",
		"/trackingEvent/getMiniGameControllerClickTrend",
		"/trackingEvent/getMiniGameSpinClickTrend",
		"/trackingEvent/getMiniGamePlusClickTrend",
		"/trackingEvent/getGameLiveRoomJoinTrend",
		"/trackingEvent/getGameLiveWatchStreamTrend",
		"/trackingEvent/getOfflineGameRoomPlayTrend":
		return miniGameTrackingTrendAliasPaths()
	case "/trackingEvent/getShortVideoPlayStartTrend":
		return shortVideoTrackingTrendAliasPaths()
	case "/trackingEvent/getShortVideoPaywallClickTrend":
		return shortVideoTrackingTrendAliasPaths()
	case "/trackingEvent/getShortVideoPaySuccessTrend":
		return shortVideoTrackingTrendAliasPaths()
	case "/trackingEvent/getShortVideoWatchEndTrend":
		return shortVideoTrackingTrendAliasPaths()
	case "/trackingEvent/getVoiceRoomEnterTrend":
		return voiceChatRoomTrackingTrendAliasPaths()
	case "/trackingEvent/getVoiceRoomMicRequestTrend":
		return voiceChatRoomTrackingTrendAliasPaths()
	case "/trackingEvent/getVoiceRoomGiftClickTrend":
		return voiceChatRoomTrackingTrendAliasPaths()
	case "/trackingEvent/getChargePanelEnterTrend",
		"/trackingEvent/getChargeClickTrend",
		"/trackingEvent/getChargeResultServerTrend":
		return rechargeTrackingTrendAliasPaths()
	case "/trackingEvent/getH5DownloadTrend",
		"/trackingEvent/getOfficialSiteDownloadTrend",
		"/trackingEvent/getShareShortLinkClickTrend":
		return downloadTrackingTrendAliasPaths()
	case "/trackingEvent/getEmailAccountTrend":
		return emailAccountTrackingTrendAliasPaths()
	case "/trackingEvent/getGoogleRechargeListTrend",
		"/trackingEvent/getGoogleRechargeOrderTrend",
		"/trackingEvent/getGoogleRechargeResultTrend":
		return googleRechargeTrackingTrendAliasPaths()
	default:
		return nil
	}
}

func dashboardSysStatTrendAliasPaths() []string {
	return []string{
		"/sysStat/getSysStat",
		"/sysStat/getUserStatTrend",
		"/sysStat/getGameBetUserTrend",
		"/resourceMetric/getResourceMetricOnlineTrend",
		"/resourceMetric/getResourceMetricGameStatTrend",
		"/trackingEvent/getMinuteLiveActivityTrend",
	}
}

func hotLiveRoomTrackingTrendAliasPaths() []string {
	return []string{
		"/trackingEvent/getHotLiveRoomJoinTrend",
		"/trackingEvent/getLiveFirstFrameRenderTrend",
		"/trackingEvent/getHotLiveRoomLeaveTrend",
		"/trackingEvent/getHotLiveRoomGiftClickTrend",
	}
}

func call1v1TrackingTrendAliasPaths() []string {
	return []string{
		"/trackingEvent/getCall1v1InitiateTrend",
		"/trackingEvent/getCall1v1RoomCallTrend",
		"/trackingEvent/getCall1v1ConnectSuccessTrend",
		"/trackingEvent/getOneToOneRoomListTrend",
	}
}

func miniGameTrackingTrendAliasPaths() []string {
	return []string{
		"/trackingEvent/getMiniGameRoundStartTrend",
		"/trackingEvent/getMiniGameRoundResultTrend",
		"/trackingEvent/getMiniGameExposureTrend",
		"/trackingEvent/getMiniGameWebViewLoadTrend",
		"/trackingEvent/getMiniGameControllerClickTrend",
		"/trackingEvent/getMiniGameSpinClickTrend",
		"/trackingEvent/getMiniGamePlusClickTrend",
		"/trackingEvent/getGameLiveRoomJoinTrend",
		"/trackingEvent/getGameLiveWatchStreamTrend",
		"/trackingEvent/getOfflineGameRoomPlayTrend",
	}
}

func shortVideoTrackingTrendAliasPaths() []string {
	return []string{
		"/trackingEvent/getShortVideoPlayStartTrend",
		"/trackingEvent/getShortVideoPaywallClickTrend",
		"/trackingEvent/getShortVideoPaySuccessTrend",
		"/trackingEvent/getShortVideoWatchEndTrend",
	}
}

func voiceChatRoomTrackingTrendAliasPaths() []string {
	return []string{
		"/trackingEvent/getVoiceRoomEnterTrend",
		"/trackingEvent/getVoiceRoomMicRequestTrend",
		"/trackingEvent/getVoiceRoomGiftClickTrend",
	}
}

func rechargeTrackingTrendAliasPaths() []string {
	return []string{
		"/trackingEvent/getChargePanelEnterTrend",
		"/trackingEvent/getChargeClickTrend",
		"/trackingEvent/getChargeResultServerTrend",
	}
}

func downloadTrackingTrendAliasPaths() []string {
	return []string{
		"/trackingEvent/getH5DownloadTrend",
		"/trackingEvent/getOfficialSiteDownloadTrend",
		"/trackingEvent/getShareShortLinkClickTrend",
	}
}

func emailAccountTrackingTrendAliasPaths() []string {
	return []string{"/trackingEvent/getEmailAccountTrend"}
}

func googleRechargeTrackingTrendAliasPaths() []string {
	return []string{
		"/trackingEvent/getGoogleRechargeListTrend",
		"/trackingEvent/getGoogleRechargeOrderTrend",
		"/trackingEvent/getGoogleRechargeResultTrend",
	}
}

func SavePermissions(data []*entity.Permission) {
	if len(data) == 0 {
		return
	}
	roleId := data[0].RoleId
	DeleteRolePermissions(roleId)
	g.DB().Model(string(entity.TbPermission)).Save(data)
	refreshRolePermissionCacheIfExists(roleId)
}

// DeleteRolePermissions 删除角色关联的权限
func DeleteRolePermissions(roleId uint64) error {
	_, err := g.DB().Model(string(entity.TbPermission)).Delete("role_id = ?", roleId)
	if err != nil {
		return err
	}
	removeRolePermissionCacheIfExists(roleId)
	return nil
}

// refreshRolePermissionCacheIfExists 角色权限变更后,若缓存存在则替换为最新值
func refreshRolePermissionCacheIfExists(roleId uint64) {
	if rolePermissionCacheMgr == nil || roleId == 0 {
		return
	}
	if _, ok := rolePermissionCacheMgr.GetListCached(gctx.New(), roleId); ok {
		rolePermissionCacheMgr.PublishList(gctx.New(), roleId, loadRolePermissionsFromDB(roleId))
	}
}

func removeRolePermissionCacheIfExists(roleId uint64) {
	if rolePermissionCacheMgr == nil || roleId == 0 {
		return
	}
	if _, ok := rolePermissionCacheMgr.GetListCached(gctx.New(), roleId); ok {
		rolePermissionCacheMgr.RemoveList(gctx.New(), roleId)
	}
}
