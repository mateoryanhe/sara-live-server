package controller

import (
	"context"

	"github.com/gogf/gf/v2/net/ghttp"
	"xr-game-server/core/httpserver"
	"xr-game-server/dto/apppkgdto"
	"xr-game-server/module/apppkg"
	"xr-game-server/module/officialsitedeploy"
)

const AppPkgUrl = "/appPkg"

type AppPkgController struct{}

func initAppPkgController() {
	httpserver.RegCMSHandler(AppPkgUrl, "/deployAppPkgOfficialSiteZip", handleAppPkgOfficialSiteDeployZip)
	httpserver.RegCMSHandler(AppPkgUrl, "/uploadAppPkgOfficialSiteFileChunk", handleAppPkgOfficialSiteUploadFileChunk)
	httpserver.RegCMS(AppPkgUrl, &AppPkgController{})
}

func handleAppPkgOfficialSiteDeployZip(r *ghttp.Request) {
	res, err := officialsitedeploy.DeployAppPkgOfficialSiteZipFromRequest(r)
	if err != nil {
		r.SetError(err)
		return
	}
	httpserver.SetHandlerResponseData(r, res)
}

func handleAppPkgOfficialSiteUploadFileChunk(r *ghttp.Request) {
	res, err := officialsitedeploy.UploadAppPkgOfficialSiteFileChunkFromRequest(r)
	if err != nil {
		r.SetError(err)
		return
	}
	httpserver.SetHandlerResponseData(r, res)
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

func (c *AppPkgController) GetAppPkgThirdPayVisibility(ctx context.Context, req *apppkgdto.GetAppPkgThirdPayVisibilityReq) (*apppkgdto.GetAppPkgThirdPayVisibilityRes, error) {
	return apppkg.GetAppPkgThirdPayVisibility(ctx, req)
}

func (c *AppPkgController) SaveAppPkgThirdPayVisibility(ctx context.Context, req *apppkgdto.SaveAppPkgThirdPayVisibilityReq) (*apppkgdto.SaveAppPkgThirdPayVisibilityRes, error) {
	return apppkg.SaveAppPkgThirdPayVisibility(ctx, req)
}

func (c *AppPkgController) GetAppPkgGooglePlayOrderVerify(ctx context.Context, req *apppkgdto.GetAppPkgGooglePlayOrderVerifyReq) (*apppkgdto.GetAppPkgGooglePlayOrderVerifyRes, error) {
	return apppkg.GetAppPkgGooglePlayOrderVerify(ctx, req)
}

func (c *AppPkgController) SaveAppPkgGooglePlayOrderVerify(ctx context.Context, req *apppkgdto.SaveAppPkgGooglePlayOrderVerifyReq) (*apppkgdto.SaveAppPkgGooglePlayOrderVerifyRes, error) {
	return apppkg.SaveAppPkgGooglePlayOrderVerify(ctx, req)
}

func (c *AppPkgController) GetAppPkgPrivacyPolicy(ctx context.Context, req *apppkgdto.GetAppPkgPrivacyPolicyReq) (*apppkgdto.GetAppPkgPrivacyPolicyRes, error) {
	return apppkg.GetAppPkgPrivacyPolicy(ctx, req)
}

func (c *AppPkgController) SaveAppPkgPrivacyPolicy(ctx context.Context, req *apppkgdto.SaveAppPkgPrivacyPolicyReq) (*apppkgdto.SaveAppPkgPrivacyPolicyRes, error) {
	return apppkg.SaveAppPkgPrivacyPolicy(ctx, req)
}

func (c *AppPkgController) GetAppPkgOfficialSiteDeployInfo(ctx context.Context, req *apppkgdto.GetAppPkgOfficialSiteDeployInfoReq) (*apppkgdto.GetAppPkgOfficialSiteDeployInfoRes, error) {
	info, err := officialsitedeploy.GetAppPkgOfficialSiteDeployInfo(ctx, req.PackageName)
	if err != nil {
		return nil, err
	}
	return &apppkgdto.GetAppPkgOfficialSiteDeployInfoRes{Info: info}, nil
}

func (c *AppPkgController) SaveAppPkgOfficialSiteDeployCfg(ctx context.Context, req *apppkgdto.SaveAppPkgOfficialSiteDeployCfgReq) (*apppkgdto.SaveAppPkgOfficialSiteDeployCfgRes, error) {
	if err := officialsitedeploy.SaveAppPkgOfficialSiteDeployCfg(ctx, req.PackageName, req.Domain, req.DeployPath); err != nil {
		return nil, err
	}
	return &apppkgdto.SaveAppPkgOfficialSiteDeployCfgRes{Success: true}, nil
}

func (c *AppPkgController) InitAppPkgOfficialSiteFileUpload(ctx context.Context, req *apppkgdto.InitAppPkgOfficialSiteFileUploadReq) (*apppkgdto.InitAppPkgOfficialSiteFileUploadRes, error) {
	return officialsitedeploy.InitAppPkgOfficialSiteFileUpload(ctx, req)
}

func (c *AppPkgController) CompleteAppPkgOfficialSiteFileUpload(ctx context.Context, req *apppkgdto.CompleteAppPkgOfficialSiteFileUploadReq) (*apppkgdto.CompleteAppPkgOfficialSiteFileUploadRes, error) {
	return officialsitedeploy.CompleteAppPkgOfficialSiteFileUpload(ctx, req)
}

func (c *AppPkgController) AbortAppPkgOfficialSiteFileUpload(ctx context.Context, req *apppkgdto.AbortAppPkgOfficialSiteFileUploadReq) (*apppkgdto.AbortAppPkgOfficialSiteFileUploadRes, error) {
	return officialsitedeploy.AbortAppPkgOfficialSiteFileUpload(ctx, req)
}
