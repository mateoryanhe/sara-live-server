package controller

import (
	"context"

	"xr-game-server/core/httpserver"
	"xr-game-server/dto/datasyncdto"
	"xr-game-server/module/datasync"
)

const DataSyncCMSUrl = "/dataSync"

type DataSyncCMSController struct{}

func initDataSyncCMSController() {
	httpserver.RegCMS(DataSyncCMSUrl, &DataSyncCMSController{})
}

func (c *DataSyncCMSController) GetDataSyncCfg(ctx context.Context, req *datasyncdto.GetDataSyncCfgReq) (*datasyncdto.GetDataSyncCfgRes, error) {
	return datasync.GetDataSyncCfg(ctx, req)
}

func (c *DataSyncCMSController) SaveDataSyncCfg(ctx context.Context, req *datasyncdto.SaveDataSyncCfgReq) (*datasyncdto.SaveDataSyncCfgRes, error) {
	return datasync.SaveDataSyncCfg(ctx, req)
}

func (c *DataSyncCMSController) SyncVipCfg(ctx context.Context, req *datasyncdto.SyncVipCfgReq) (*datasyncdto.SyncVipCfgRes, error) {
	return datasync.SyncVipCfg(ctx, req)
}

func (c *DataSyncCMSController) SyncVipCfgAssets(ctx context.Context, req *datasyncdto.SyncVipCfgAssetsReq) (*datasyncdto.SyncVipCfgRes, error) {
	return datasync.SyncVipCfgAssets(ctx, req)
}

func (c *DataSyncCMSController) SyncActivityMessage(ctx context.Context, req *datasyncdto.SyncActivityMessageReq) (*datasyncdto.SyncActivityMessageRes, error) {
	return datasync.SyncActivityMessage(ctx, req)
}

func (c *DataSyncCMSController) SyncBanner(ctx context.Context, req *datasyncdto.SyncBannerReq) (*datasyncdto.SyncBatchRes, error) {
	return datasync.SyncBanner(ctx, req)
}

func (c *DataSyncCMSController) SyncGift(ctx context.Context, req *datasyncdto.SyncGiftReq) (*datasyncdto.SyncBatchRes, error) {
	return datasync.SyncGift(ctx, req)
}

func (c *DataSyncCMSController) SyncGiftAssets(ctx context.Context, req *datasyncdto.SyncGiftAssetsReq) (*datasyncdto.SyncBatchRes, error) {
	return datasync.SyncGiftAssets(ctx, req)
}

func (c *DataSyncCMSController) SyncRechargeCfg(ctx context.Context, req *datasyncdto.SyncRechargeCfgReq) (*datasyncdto.SyncBatchRes, error) {
	return datasync.SyncRechargeCfg(ctx, req)
}

func (c *DataSyncCMSController) SyncAnchorSalarySocialShareCfg(ctx context.Context, req *datasyncdto.SyncAnchorSalarySocialShareCfgReq) (*datasyncdto.SyncBatchRes, error) {
	return datasync.SyncAnchorSalarySocialShareCfg(ctx, req)
}

func (c *DataSyncCMSController) SyncAnchorNoSalaryShareCfg(ctx context.Context, req *datasyncdto.SyncAnchorNoSalaryShareCfgReq) (*datasyncdto.SyncBatchRes, error) {
	return datasync.SyncAnchorNoSalaryShareCfg(ctx, req)
}

func (c *DataSyncCMSController) SyncAnchorGameShareCfg(ctx context.Context, req *datasyncdto.SyncAnchorGameShareCfgReq) (*datasyncdto.SyncBatchRes, error) {
	return datasync.SyncAnchorGameShareCfg(ctx, req)
}

func (c *DataSyncCMSController) SyncFiatCurrency(ctx context.Context, req *datasyncdto.SyncFiatCurrencyReq) (*datasyncdto.SyncBatchRes, error) {
	return datasync.SyncFiatCurrency(ctx, req)
}

func (c *DataSyncCMSController) SyncAppPkg(ctx context.Context, req *datasyncdto.SyncAppPkgReq) (*datasyncdto.SyncBatchRes, error) {
	return datasync.SyncAppPkg(ctx, req)
}

func (c *DataSyncCMSController) SyncFirstRechargeActivityCfg(ctx context.Context, req *datasyncdto.SyncFirstRechargeActivityCfgReq) (*datasyncdto.SyncFirstRechargeActivityCfgRes, error) {
	return datasync.SyncFirstRechargeActivityCfg(ctx, req)
}

func (c *DataSyncCMSController) SyncCfEmailCfg(ctx context.Context, req *datasyncdto.SyncCfEmailCfgReq) (*datasyncdto.SyncBatchRes, error) {
	return datasync.SyncCfEmailCfg(ctx, req)
}

func (c *DataSyncCMSController) SyncSofiePrivacyPolicyCfg(ctx context.Context, req *datasyncdto.SyncSofiePrivacyPolicyCfgReq) (*datasyncdto.SyncBatchRes, error) {
	return datasync.SyncSofiePrivacyPolicyCfg(ctx, req)
}

func (c *DataSyncCMSController) SyncGooglePlayCfg(ctx context.Context, req *datasyncdto.SyncGooglePlayCfgReq) (*datasyncdto.SyncBatchRes, error) {
	return datasync.SyncGooglePlayCfg(ctx, req)
}

func (c *DataSyncCMSController) SyncVoiceChatMicSeatTier(ctx context.Context, req *datasyncdto.SyncVoiceChatMicSeatTierReq) (*datasyncdto.SyncBatchRes, error) {
	return datasync.SyncVoiceChatMicSeatTier(ctx, req)
}
