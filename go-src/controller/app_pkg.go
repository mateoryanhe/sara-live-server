package controller

import (
	"context"

	"xr-game-server/core/httpserver"
	"xr-game-server/dto/apppkgdto"
	"xr-game-server/module/apppkg"
)

const AppPkgUrl = "/appPkg"

type AppPkgController struct{}

func initAppPkgController() {
	httpserver.RegCMS(AppPkgUrl, &AppPkgController{})
}

func (c *AppPkgController) AppPkgList(ctx context.Context, req *apppkgdto.AppPkgListReq) (*httpserver.CMSQueryResp, error) {
	return apppkg.GetList(ctx, req)
}

func (c *AppPkgController) CreateAppPkg(ctx context.Context, req *apppkgdto.CreateAppPkgReq) (*apppkgdto.CreateAppPkgRes, error) {
	return apppkg.Create(ctx, req)
}

func (c *AppPkgController) UpdateAppPkg(ctx context.Context, req *apppkgdto.UpdateAppPkgReq) (*apppkgdto.UpdateAppPkgRes, error) {
	return apppkg.Update(ctx, req)
}

func (c *AppPkgController) DeleteAppPkg(ctx context.Context, req *apppkgdto.DeleteAppPkgReq) (*apppkgdto.DeleteAppPkgRes, error) {
	return apppkg.Delete(ctx, req)
}

func (c *AppPkgController) GetAppPkgAttribution(ctx context.Context, req *apppkgdto.GetAppPkgAttributionReq) (*apppkgdto.GetAppPkgAttributionRes, error) {
	return apppkg.GetAttribution(ctx, req)
}

func (c *AppPkgController) SaveAppPkgAttribution(ctx context.Context, req *apppkgdto.SaveAppPkgAttributionReq) (*apppkgdto.SaveAppPkgAttributionRes, error) {
	return apppkg.SaveAttribution(ctx, req)
}

func (c *AppPkgController) GetAppPkgEntry(ctx context.Context, req *apppkgdto.GetAppPkgEntryReq) (*apppkgdto.GetAppPkgEntryRes, error) {
	return apppkg.GetAppPkgEntry(ctx, req)
}

func (c *AppPkgController) SaveAppPkgEntry(ctx context.Context, req *apppkgdto.SaveAppPkgEntryReq) (*apppkgdto.SaveAppPkgEntryRes, error) {
	return apppkg.SaveAppPkgEntry(ctx, req)
}

func (c *AppPkgController) GetAppPkgPrivacyPolicy(ctx context.Context, req *apppkgdto.GetAppPkgPrivacyPolicyReq) (*apppkgdto.GetAppPkgPrivacyPolicyRes, error) {
	return apppkg.GetAppPkgPrivacyPolicy(ctx, req)
}

func (c *AppPkgController) SaveAppPkgPrivacyPolicy(ctx context.Context, req *apppkgdto.SaveAppPkgPrivacyPolicyReq) (*apppkgdto.SaveAppPkgPrivacyPolicyRes, error) {
	return apppkg.SaveAppPkgPrivacyPolicy(ctx, req)
}

func (c *AppPkgController) GetAppPkgRiskCountries(ctx context.Context, req *apppkgdto.GetAppPkgRiskCountriesReq) (*apppkgdto.GetAppPkgRiskCountriesRes, error) {
	return apppkg.GetRiskCountries(ctx, req)
}

func (c *AppPkgController) SaveAppPkgRiskCountries(ctx context.Context, req *apppkgdto.SaveAppPkgRiskCountriesReq) (*apppkgdto.SaveAppPkgRiskCountriesRes, error) {
	return apppkg.SaveRiskCountries(ctx, req)
}
