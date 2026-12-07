package guildleaderdeploy

import (
	"context"
	"strings"

	"xr-game-server/core/cfg"
	"xr-game-server/dto/guildleaderdeploydto"
	"xr-game-server/errercode"
	"xr-game-server/module/domainsite"
)

func GetGuildLeaderDeployInfo(ctx context.Context, _ *guildleaderdeploydto.GetGuildLeaderDeployInfoReq) (*guildleaderdeploydto.GetGuildLeaderDeployInfoRes, error) {
	deployPath, err := getDeployDir()
	if err != nil {
		return nil, err
	}
	return &guildleaderdeploydto.GetGuildLeaderDeployInfoRes{
		Info: &guildleaderdeploydto.GuildLeaderDeployInfoItem{
			Domain:       cfg.GetStaticSiteDomains(guildleaderdeploydto.GuildLeaderStaticPrefix),
			UrlPrefix:    guildleaderdeploydto.GuildLeaderStaticPrefix,
			DeployPath:   deployPath,
			AcceptExt:    ".zip",
			LastUploadAt: domainsite.GetLastUploadAt(ctx, guildleaderdeploydto.GuildLeaderSiteKey),
		},
	}, nil
}

func SaveGuildLeaderDeployCfg(ctx context.Context, req *guildleaderdeploydto.SaveGuildLeaderDeployCfgReq) (*guildleaderdeploydto.SaveGuildLeaderDeployCfgRes, error) {
	domain := strings.TrimSpace(req.Domain)
	deployPath := strings.TrimSpace(req.DeployPath)
	if domain == "" || deployPath == "" {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	if _, err := domainsite.SaveStaticSiteMapping(
		ctx,
		guildleaderdeploydto.GuildLeaderSiteKey,
		guildleaderdeploydto.GuildLeaderStaticPrefix,
		domain,
		deployPath,
	); err != nil {
		return nil, err
	}
	return &guildleaderdeploydto.SaveGuildLeaderDeployCfgRes{Success: true}, nil
}
