package controller

import (
	"context"

	"xr-game-server/core/httpserver"
	"xr-game-server/dto/cdnpurgecfgdto"
	"xr-game-server/module/cdnpurge"
)

const CdnCachePurgeCMSUrl = "/cdnCachePurge"

type CdnCachePurgeCMSController struct{}

func initCdnCachePurgeCMSController() {
	httpserver.RegCMS(CdnCachePurgeCMSUrl, &CdnCachePurgeCMSController{})
}

func (c *CdnCachePurgeCMSController) GetCdnCachePurgeCfg(ctx context.Context, req *cdnpurgecfgdto.GetCdnCachePurgeCfgReq) (*cdnpurgecfgdto.GetCdnCachePurgeCfgRes, error) {
	return cdnpurge.GetCdnCachePurgeCfg(ctx, req)
}

func (c *CdnCachePurgeCMSController) SaveCdnCachePurgeCfg(ctx context.Context, req *cdnpurgecfgdto.SaveCdnCachePurgeCfgReq) (*cdnpurgecfgdto.SaveCdnCachePurgeCfgRes, error) {
	return cdnpurge.SaveCdnCachePurgeCfg(ctx, req)
}

func (c *CdnCachePurgeCMSController) VerifyCdnCachePurgeToken(ctx context.Context, req *cdnpurgecfgdto.VerifyCdnCachePurgeTokenReq) (*cdnpurgecfgdto.VerifyCdnCachePurgeTokenRes, error) {
	return cdnpurge.VerifyCdnCachePurgeToken(ctx, req)
}