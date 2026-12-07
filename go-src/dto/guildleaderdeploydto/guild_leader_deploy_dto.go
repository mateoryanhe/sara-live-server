package guildleaderdeploydto

import (
	"github.com/gogf/gf/v2/frame/g"
)

const (
	GuildLeaderSiteKey           = "guild-leader"
	GuildLeaderStaticPrefix      = "/guild-leader"
	DefaultGuildLeaderDeployPath = "/home/ec2-user/cdn/guild-leader"
)

// GetGuildLeaderDeployInfoReq 获取工会长端静态部署信息
type GetGuildLeaderDeployInfoReq struct {
	g.Meta `path:"/getGuildLeaderDeployInfo" method:"post" summary:"获取工会长端部署信息" tags:"工会长端部署"`
}

type GuildLeaderDeployInfoItem struct {
	Domain       string `json:"domain" dc:"工会长端站点域名,不含协议与路径"`
	UrlPrefix    string `json:"urlPrefix" dc:"静态访问前缀,如 /guild-leader"`
	DeployPath   string `json:"deployPath" dc:"解压目标物理目录"`
	AcceptExt    string `json:"acceptExt" dc:"允许上传的扩展名"`
	LastUploadAt string `json:"lastUploadAt" dc:"最后一次成功上传并解压时间"`
}

type GetGuildLeaderDeployInfoRes struct {
	Info *GuildLeaderDeployInfoItem `json:"info"`
}

type SaveGuildLeaderDeployCfgReq struct {
	g.Meta     `path:"/saveGuildLeaderDeployCfg" method:"post" summary:"保存工会长端部署配置" tags:"工会长端部署"`
	Domain     string `json:"domain" v:"required#域名不能为空" dc:"工会长端站点域名,不含协议与路径"`
	DeployPath string `json:"deployPath" v:"required#部署目录不能为空" dc:"工会长端静态文件绝对目录"`
}

type SaveGuildLeaderDeployCfgRes struct {
	Success bool `json:"success"`
}

// DeployGuildLeaderZipReq CMS 上传 zip 并解压; 路由由 RegCMSHandler 注册
type DeployGuildLeaderZipReq struct {
	g.Meta `path:"/deployZip" method:"post" mime:"multipart/form-data" summary:"上传zip并部署工会长端静态资源" tags:"工会长端部署"`
}

type DeployGuildLeaderZipRes struct {
	FileCount  int    `json:"fileCount" dc:"解压写入的文件数"`
	DirCount   int    `json:"dirCount" dc:"创建的目录数"`
	DeployPath string `json:"deployPath" dc:"解压目标物理目录"`
	UrlPrefix  string `json:"urlPrefix" dc:"静态访问前缀"`
}
