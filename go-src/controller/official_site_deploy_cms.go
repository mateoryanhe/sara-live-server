package controller

import (
	"context"

	"github.com/gogf/gf/v2/net/ghttp"
	"xr-game-server/core/httpserver"
	"xr-game-server/dto/officialsitedeploydto"
	"xr-game-server/module/officialsitedeploy"
)

const (
	OfficialSiteDeployCMSUrl             = "/officialSiteDeploy"
	ThirdPayOfficialSiteDeployCMSUrl     = "/thirdPayOfficialSiteDeploy"
	SofieOfficialSiteDeployCMSUrl        = "/sofieOfficialSiteDeploy"
	ThirdPartyPageRedirectDeployCMSUrl   = "/thirdPartyPageRedirectDeploy"
)

type OfficialSiteDeployCMSController struct{}
type ThirdPayOfficialSiteDeployCMSController struct{}
type SofieOfficialSiteDeployCMSController struct{}
type ThirdPartyPageRedirectDeployCMSController struct{}

func initOfficialSiteDeployCMSController() {
	httpserver.RegCMSHandler(OfficialSiteDeployCMSUrl, "/deployZip", handleOfficialSiteDeployZip)
	httpserver.RegCMSHandler(OfficialSiteDeployCMSUrl, "/uploadFileChunk", handleOfficialSiteUploadFileChunk)
	httpserver.RegCMS(OfficialSiteDeployCMSUrl, &OfficialSiteDeployCMSController{})
	httpserver.RegCMSHandler(ThirdPayOfficialSiteDeployCMSUrl, "/deployZip", handleThirdPayOfficialSiteDeployZip)
	httpserver.RegCMSHandler(ThirdPayOfficialSiteDeployCMSUrl, "/uploadFileChunk", handleThirdPayOfficialSiteUploadFileChunk)
	httpserver.RegCMS(ThirdPayOfficialSiteDeployCMSUrl, &ThirdPayOfficialSiteDeployCMSController{})
	httpserver.RegCMSHandler(SofieOfficialSiteDeployCMSUrl, "/deployZip", handleSofieOfficialSiteDeployZip)
	httpserver.RegCMSHandler(SofieOfficialSiteDeployCMSUrl, "/uploadFileChunk", handleSofieOfficialSiteUploadFileChunk)
	httpserver.RegCMSHandler(SofieOfficialSiteDeployCMSUrl, "/saveOfficialSiteDeployCfgUpload", handleSofieOfficialSiteSaveCfgUpload)
	httpserver.RegCMS(SofieOfficialSiteDeployCMSUrl, &SofieOfficialSiteDeployCMSController{})
	httpserver.RegCMSHandler(ThirdPartyPageRedirectDeployCMSUrl, "/deployZip", handleThirdPartyPageRedirectDeployZip)
	httpserver.RegCMSHandler(ThirdPartyPageRedirectDeployCMSUrl, "/uploadFileChunk", handleThirdPartyPageRedirectUploadFileChunk)
	httpserver.RegCMS(ThirdPartyPageRedirectDeployCMSUrl, &ThirdPartyPageRedirectDeployCMSController{})
}

func handleOfficialSiteUploadFileChunk(r *ghttp.Request) {
	res, err := officialsitedeploy.UploadOfficialSiteFileChunkFromRequest(r)
	if err != nil {
		r.SetError(err)
		return
	}
	httpserver.SetHandlerResponseData(r, res)
}

func handleOfficialSiteDeployZip(r *ghttp.Request) {
	res, err := officialsitedeploy.DeployOfficialSiteZipFromRequest(r)
	if err != nil {
		r.SetError(err)
		return
	}
	httpserver.SetHandlerResponseData(r, res)
}

func handleThirdPayOfficialSiteDeployZip(r *ghttp.Request) {
	res, err := officialsitedeploy.DeployThirdPayOfficialSiteZipFromRequest(r)
	if err != nil {
		r.SetError(err)
		return
	}
	httpserver.SetHandlerResponseData(r, res)
}

func handleThirdPayOfficialSiteUploadFileChunk(r *ghttp.Request) {
	res, err := officialsitedeploy.UploadThirdPayOfficialSiteFileChunkFromRequest(r)
	if err != nil {
		r.SetError(err)
		return
	}
	httpserver.SetHandlerResponseData(r, res)
}

func handleSofieOfficialSiteDeployZip(r *ghttp.Request) {
	res, err := officialsitedeploy.DeploySofieOfficialSiteZipFromRequest(r)
	if err != nil {
		r.SetError(err)
		return
	}
	httpserver.SetHandlerResponseData(r, res)
}

func handleSofieOfficialSiteUploadFileChunk(r *ghttp.Request) {
	res, err := officialsitedeploy.UploadSofieOfficialSiteFileChunkFromRequest(r)
	if err != nil {
		r.SetError(err)
		return
	}
	httpserver.SetHandlerResponseData(r, res)
}

func handleSofieOfficialSiteSaveCfgUpload(r *ghttp.Request) {
	res, err := officialsitedeploy.SaveSofieOfficialSiteDeployCfgFromRequest(r)
	if err != nil {
		r.SetError(err)
		return
	}
	httpserver.SetHandlerResponseData(r, res)
}

func (c *OfficialSiteDeployCMSController) GetOfficialSiteDeployInfo(ctx context.Context, req *officialsitedeploydto.GetOfficialSiteDeployInfoReq) (*officialsitedeploydto.GetOfficialSiteDeployInfoRes, error) {
	return officialsitedeploy.GetOfficialSiteDeployInfo(ctx, req)
}

func (c *OfficialSiteDeployCMSController) SaveOfficialSiteDeployCfg(ctx context.Context, req *officialsitedeploydto.SaveOfficialSiteDeployCfgReq) (*officialsitedeploydto.SaveOfficialSiteDeployCfgRes, error) {
	return officialsitedeploy.SaveOfficialSiteDeployCfg(ctx, req)
}

func (c *OfficialSiteDeployCMSController) InitOfficialSiteFileUpload(ctx context.Context, req *officialsitedeploydto.InitOfficialSiteFileUploadReq) (*officialsitedeploydto.InitOfficialSiteFileUploadRes, error) {
	return officialsitedeploy.InitOfficialSiteFileUpload(ctx, req)
}

func (c *OfficialSiteDeployCMSController) CompleteOfficialSiteFileUpload(ctx context.Context, req *officialsitedeploydto.CompleteOfficialSiteFileUploadReq) (*officialsitedeploydto.CompleteOfficialSiteFileUploadRes, error) {
	return officialsitedeploy.CompleteOfficialSiteFileUpload(ctx, req)
}

func (c *OfficialSiteDeployCMSController) AbortOfficialSiteFileUpload(ctx context.Context, req *officialsitedeploydto.AbortOfficialSiteFileUploadReq) (*officialsitedeploydto.AbortOfficialSiteFileUploadRes, error) {
	return officialsitedeploy.AbortOfficialSiteFileUpload(ctx, req)
}

func (c *ThirdPayOfficialSiteDeployCMSController) GetThirdPayOfficialSiteDeployInfo(ctx context.Context, req *officialsitedeploydto.GetThirdPayOfficialSiteDeployInfoReq) (*officialsitedeploydto.GetThirdPayOfficialSiteDeployInfoRes, error) {
	return officialsitedeploy.GetThirdPayOfficialSiteDeployInfo(ctx, req)
}

func (c *ThirdPayOfficialSiteDeployCMSController) SaveThirdPayOfficialSiteDeployCfg(ctx context.Context, req *officialsitedeploydto.SaveThirdPayOfficialSiteDeployCfgReq) (*officialsitedeploydto.SaveThirdPayOfficialSiteDeployCfgRes, error) {
	return officialsitedeploy.SaveThirdPayOfficialSiteDeployCfg(ctx, req)
}

func (c *ThirdPayOfficialSiteDeployCMSController) InitThirdPayOfficialSiteFileUpload(ctx context.Context, req *officialsitedeploydto.InitThirdPayOfficialSiteFileUploadReq) (*officialsitedeploydto.InitThirdPayOfficialSiteFileUploadRes, error) {
	return officialsitedeploy.InitThirdPayOfficialSiteFileUpload(ctx, req)
}

func (c *ThirdPayOfficialSiteDeployCMSController) CompleteThirdPayOfficialSiteFileUpload(ctx context.Context, req *officialsitedeploydto.CompleteThirdPayOfficialSiteFileUploadReq) (*officialsitedeploydto.CompleteThirdPayOfficialSiteFileUploadRes, error) {
	return officialsitedeploy.CompleteThirdPayOfficialSiteFileUpload(ctx, req)
}

func (c *ThirdPayOfficialSiteDeployCMSController) AbortThirdPayOfficialSiteFileUpload(ctx context.Context, req *officialsitedeploydto.AbortThirdPayOfficialSiteFileUploadReq) (*officialsitedeploydto.AbortThirdPayOfficialSiteFileUploadRes, error) {
	return officialsitedeploy.AbortThirdPayOfficialSiteFileUpload(ctx, req)
}

func (c *SofieOfficialSiteDeployCMSController) GetSofieOfficialSiteDeployInfo(ctx context.Context, req *officialsitedeploydto.GetSofieOfficialSiteDeployInfoReq) (*officialsitedeploydto.GetSofieOfficialSiteDeployInfoRes, error) {
	return officialsitedeploy.GetSofieOfficialSiteDeployInfo(ctx, req)
}

func (c *SofieOfficialSiteDeployCMSController) SaveSofieOfficialSiteDeployCfg(ctx context.Context, req *officialsitedeploydto.SaveSofieOfficialSiteDeployCfgReq) (*officialsitedeploydto.SaveSofieOfficialSiteDeployCfgRes, error) {
	return officialsitedeploy.SaveSofieOfficialSiteDeployCfg(ctx, req)
}

func (c *SofieOfficialSiteDeployCMSController) InitSofieOfficialSiteFileUpload(ctx context.Context, req *officialsitedeploydto.InitSofieOfficialSiteFileUploadReq) (*officialsitedeploydto.InitSofieOfficialSiteFileUploadRes, error) {
	return officialsitedeploy.InitSofieOfficialSiteFileUpload(ctx, req)
}

func (c *SofieOfficialSiteDeployCMSController) CompleteSofieOfficialSiteFileUpload(ctx context.Context, req *officialsitedeploydto.CompleteSofieOfficialSiteFileUploadReq) (*officialsitedeploydto.CompleteSofieOfficialSiteFileUploadRes, error) {
	return officialsitedeploy.CompleteSofieOfficialSiteFileUpload(ctx, req)
}

func (c *SofieOfficialSiteDeployCMSController) AbortSofieOfficialSiteFileUpload(ctx context.Context, req *officialsitedeploydto.AbortSofieOfficialSiteFileUploadReq) (*officialsitedeploydto.AbortSofieOfficialSiteFileUploadRes, error) {
	return officialsitedeploy.AbortSofieOfficialSiteFileUpload(ctx, req)
}

func handleThirdPartyPageRedirectDeployZip(r *ghttp.Request) {
	res, err := officialsitedeploy.DeployThirdPartyPageRedirectZipFromRequest(r)
	if err != nil {
		r.SetError(err)
		return
	}
	httpserver.SetHandlerResponseData(r, res)
}

func handleThirdPartyPageRedirectUploadFileChunk(r *ghttp.Request) {
	res, err := officialsitedeploy.UploadThirdPartyPageRedirectFileChunkFromRequest(r)
	if err != nil {
		r.SetError(err)
		return
	}
	httpserver.SetHandlerResponseData(r, res)
}

func (c *ThirdPartyPageRedirectDeployCMSController) GetThirdPartyPageRedirectDeployInfo(ctx context.Context, req *officialsitedeploydto.GetThirdPartyPageRedirectDeployInfoReq) (*officialsitedeploydto.GetThirdPartyPageRedirectDeployInfoRes, error) {
	return officialsitedeploy.GetThirdPartyPageRedirectDeployInfo(ctx, req)
}

func (c *ThirdPartyPageRedirectDeployCMSController) SaveThirdPartyPageRedirectDeployCfg(ctx context.Context, req *officialsitedeploydto.SaveThirdPartyPageRedirectDeployCfgReq) (*officialsitedeploydto.SaveThirdPartyPageRedirectDeployCfgRes, error) {
	return officialsitedeploy.SaveThirdPartyPageRedirectDeployCfg(ctx, req)
}

func (c *ThirdPartyPageRedirectDeployCMSController) InitThirdPartyPageRedirectFileUpload(ctx context.Context, req *officialsitedeploydto.InitThirdPartyPageRedirectFileUploadReq) (*officialsitedeploydto.InitThirdPartyPageRedirectFileUploadRes, error) {
	return officialsitedeploy.InitThirdPartyPageRedirectFileUpload(ctx, req)
}

func (c *ThirdPartyPageRedirectDeployCMSController) CompleteThirdPartyPageRedirectFileUpload(ctx context.Context, req *officialsitedeploydto.CompleteThirdPartyPageRedirectFileUploadReq) (*officialsitedeploydto.CompleteThirdPartyPageRedirectFileUploadRes, error) {
	return officialsitedeploy.CompleteThirdPartyPageRedirectFileUpload(ctx, req)
}

func (c *ThirdPartyPageRedirectDeployCMSController) AbortThirdPartyPageRedirectFileUpload(ctx context.Context, req *officialsitedeploydto.AbortThirdPartyPageRedirectFileUploadReq) (*officialsitedeploydto.AbortThirdPartyPageRedirectFileUploadRes, error) {
	return officialsitedeploy.AbortThirdPartyPageRedirectFileUpload(ctx, req)
}
