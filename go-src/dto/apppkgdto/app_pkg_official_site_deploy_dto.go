package apppkgdto

import (
	"github.com/gogf/gf/v2/frame/g"
	"xr-game-server/dto/officialsitedeploydto"
)

type GetAppPkgOfficialSiteDeployInfoReq struct {
	g.Meta      `path:"/getAppPkgOfficialSiteDeployInfo" method:"post" summary:"获取App包官网部署信息" tags:"App包管理"`
	PackageName string `json:"packageName" v:"required#包名不能为空"`
}

type GetAppPkgOfficialSiteDeployInfoRes struct {
	Info *officialsitedeploydto.SiteDeployInfoItem `json:"info"`
}

type SaveAppPkgOfficialSiteDeployCfgReq struct {
	g.Meta      `path:"/saveAppPkgOfficialSiteDeployCfg" method:"post" summary:"保存App包官网部署配置" tags:"App包管理"`
	PackageName string `json:"packageName" v:"required#包名不能为空"`
	Domain      string `json:"domain" v:"required#域名不能为空"`
	DeployPath  string `json:"deployPath" v:"required#部署目录不能为空"`
}

type SaveAppPkgOfficialSiteDeployCfgRes struct {
	Success bool `json:"success"`
}

type DeployAppPkgOfficialSiteZipReq struct {
	g.Meta `path:"/deployAppPkgOfficialSiteZip" method:"post" mime:"multipart/form-data" summary:"上传zip并部署App包官网" tags:"App包管理"`
}

type InitAppPkgOfficialSiteFileUploadReq struct {
	g.Meta      `path:"/initAppPkgOfficialSiteFileUpload" method:"post" summary:"初始化App包官网文件分片上传" tags:"App包管理"`
	PackageName string `json:"packageName" v:"required#包名不能为空"`
	FileName    string `json:"fileName"`
	FileSize    int64  `json:"fileSize"`
}

type InitAppPkgOfficialSiteFileUploadRes = officialsitedeploydto.InitOfficialSiteFileUploadRes

type CompleteAppPkgOfficialSiteFileUploadReq struct {
	g.Meta      `path:"/completeAppPkgOfficialSiteFileUpload" method:"post" summary:"合并App包官网文件分片并完成部署" tags:"App包管理"`
	PackageName string `json:"packageName" v:"required#包名不能为空"`
	UploadId    string `json:"uploadId" v:"required#上传会话不能为空"`
}

type CompleteAppPkgOfficialSiteFileUploadRes = officialsitedeploydto.CompleteOfficialSiteFileUploadRes

type AbortAppPkgOfficialSiteFileUploadReq struct {
	g.Meta      `path:"/abortAppPkgOfficialSiteFileUpload" method:"post" summary:"取消App包官网文件分片上传" tags:"App包管理"`
	PackageName string `json:"packageName" v:"required#包名不能为空"`
	UploadId    string `json:"uploadId" v:"required#上传会话不能为空"`
}

type AbortAppPkgOfficialSiteFileUploadRes = officialsitedeploydto.AbortOfficialSiteFileUploadRes