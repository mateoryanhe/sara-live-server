package cdnpurgecfgdto

import "github.com/gogf/gf/v2/frame/g"

type GetCdnCachePurgeCfgReq struct {
	g.Meta `path:"/getCdnCachePurgeCfg" method:"post" summary:"查询CDN缓存清除配置" tags:"CDN缓存清除"`
}

type CdnCachePurgeCfgItem struct {
	ID                    string `json:"id"`
	Enabled               bool   `json:"enabled"`
	ZoneID                string `json:"zoneId"`
	ApiToken              string `json:"apiToken"`
	ApiTokenConfigured    bool   `json:"apiTokenConfigured"`
	CreatedAt             string `json:"createdAt"`
	UpdatedAt             string `json:"updatedAt"`
}

type GetCdnCachePurgeCfgRes struct {
	Cfg *CdnCachePurgeCfgItem `json:"cfg"`
}

type SaveCdnCachePurgeCfgReq struct {
	g.Meta    `path:"/saveCdnCachePurgeCfg" method:"post" summary:"保存CDN缓存清除配置" tags:"CDN缓存清除"`
	ID        uint64 `json:"id"`
	Enabled   bool   `json:"enabled"`
	ZoneID    string `json:"zoneId" dc:"Cloudflare Zone ID(可选,留空则按官网域名自动解析)"`
	ApiToken  string `json:"apiToken" dc:"API Token(空表示不修改已保存的 Token)"`
}

type SaveCdnCachePurgeCfgRes struct {
	Success bool   `json:"success"`
	ID      string `json:"id"`
}

type VerifyCdnCachePurgeTokenReq struct {
	g.Meta `path:"/verifyCdnCachePurgeToken" method:"post" summary:"校验Cloudflare API Token" tags:"CDN缓存清除"`
}

type VerifyCdnCachePurgeTokenRes struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}