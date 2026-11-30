package controller

import (
	"context"

	"xr-game-server/core/httpserver"
	"xr-game-server/dto/appsflyercfgdto"
	"xr-game-server/module/appsflyercfg"
)

type AppsFlyerAppController struct{}

func initAppsFlyerAppController() {
	httpserver.RegNonAuthAPI(AppsFlyerCMSUrl, &AppsFlyerAppController{})
}

func (c *AppsFlyerAppController) GetCfgForApp(ctx context.Context, req *appsflyercfgdto.GetAppsFlyerCfgForAppReq) (*appsflyercfgdto.GetAppsFlyerCfgForAppRes, error) {
	return appsflyercfg.GetAppsFlyerCfgForApp(ctx, req)
}

// ReportAppsFlyerPurchaseStage Sofie 专用占位接口(暂无业务逻辑).
func (c *AppsFlyerAppController) ReportAppsFlyerPurchaseStage(_ context.Context, _ *appsflyercfgdto.ReportAppsFlyerPurchaseStageReq) (*appsflyercfgdto.ReportAppsFlyerPurchaseStageRes, error) {
	return &appsflyercfgdto.ReportAppsFlyerPurchaseStageRes{Success: true}, nil
}