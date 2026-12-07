package controller

import (
	"context"

	"github.com/gogf/gf/v2/net/ghttp"
	"xr-game-server/core/httpserver"
	"xr-game-server/dto/guildleaderdeploydto"
	"xr-game-server/module/guildleaderdeploy"
)

const GuildLeaderDeployCMSUrl = "/guildLeaderDeploy"

type GuildLeaderDeployCMSController struct{}

func initGuildLeaderDeployCMSController() {
	httpserver.RegCMSHandler(GuildLeaderDeployCMSUrl, "/deployZip", handleGuildLeaderDeployZip)
	httpserver.RegCMS(GuildLeaderDeployCMSUrl, &GuildLeaderDeployCMSController{})
}

func handleGuildLeaderDeployZip(r *ghttp.Request) {
	res, err := guildleaderdeploy.DeployZipFromRequest(r)
	if err != nil {
		r.SetError(err)
		return
	}
	httpserver.SetHandlerResponseData(r, res)
}

func (c *GuildLeaderDeployCMSController) GetGuildLeaderDeployInfo(ctx context.Context, req *guildleaderdeploydto.GetGuildLeaderDeployInfoReq) (*guildleaderdeploydto.GetGuildLeaderDeployInfoRes, error) {
	return guildleaderdeploy.GetGuildLeaderDeployInfo(ctx, req)
}

func (c *GuildLeaderDeployCMSController) SaveGuildLeaderDeployCfg(ctx context.Context, req *guildleaderdeploydto.SaveGuildLeaderDeployCfgReq) (*guildleaderdeploydto.SaveGuildLeaderDeployCfgRes, error) {
	return guildleaderdeploy.SaveGuildLeaderDeployCfg(ctx, req)
}
