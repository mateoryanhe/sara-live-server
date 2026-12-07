package apppkgdto

import (
	"github.com/gogf/gf/v2/frame/g"
	"xr-game-server/core/httpserver"
)

// AppPkgListReq CMS分页查询App包配置(内存)
type AppPkgListReq struct {
	g.Meta `path:"/appPkgList" method:"post" summary:"获取App包配置列表" tags:"App包管理"`
	httpserver.CMSQueryReq
	PackageName string `json:"packageName" dc:"包名(模糊匹配)"`
}

// AppPkgListRes 列表项
type AppPkgListRes struct {
	ID                  string `json:"id"`
	PackageName         string `json:"packageName"`
	Remark              string `json:"remark"`
	AttributionEnabled  bool   `json:"attributionEnabled"`
	AttributionProvider string `json:"attributionProvider"`
	AppsFlyerDevKey     string `json:"appsFlyerDevKey"`
	AppsFlyerAppId      string `json:"appsFlyerAppId"`
	RiskCheckEnabled    bool   `json:"riskCheckEnabled"`
	CreatedAt           string `json:"createdAt"`
	UpdatedAt           string `json:"updatedAt"`
}

// CreateAppPkgReq 创建App包配置
type CreateAppPkgReq struct {
	g.Meta              `path:"/createAppPkg" method:"post" summary:"创建App包配置" tags:"App包管理"`
	PackageName         string `json:"packageName" v:"required#包名不能为空"`
	Remark              string `json:"remark"`
	AttributionEnabled  bool   `json:"attributionEnabled"`
	AttributionProvider string `json:"attributionProvider"`
	AppsFlyerDevKey     string `json:"appsFlyerDevKey"`
	AppsFlyerAppId      string `json:"appsFlyerAppId"`
	RiskCheckEnabled    bool   `json:"riskCheckEnabled"`
}

type CreateAppPkgRes struct {
	ID string `json:"id"`
}

// UpdateAppPkgReq 更新App包配置
type UpdateAppPkgReq struct {
	g.Meta              `path:"/updateAppPkg" method:"post" summary:"修改App包配置" tags:"App包管理"`
	ID                  uint64 `json:"id,string" v:"required#ID不能为空"`
	PackageName         string `json:"packageName" v:"required#包名不能为空"`
	Remark              string `json:"remark"`
	AttributionEnabled  bool   `json:"attributionEnabled"`
	AttributionProvider string `json:"attributionProvider"`
	AppsFlyerDevKey     string `json:"appsFlyerDevKey"`
	AppsFlyerAppId      string `json:"appsFlyerAppId"`
	RiskCheckEnabled    bool   `json:"riskCheckEnabled"`
}

type UpdateAppPkgRes struct {
	Success bool `json:"success"`
}

// DeleteAppPkgReq 删除App包配置
type DeleteAppPkgReq struct {
	g.Meta `path:"/deleteAppPkg" method:"post" summary:"删除App包配置" tags:"App包管理"`
	ID     uint64 `json:"id,string" v:"required#ID不能为空"`
}

type DeleteAppPkgRes struct {
	Success bool `json:"success"`
}

type GetAppPkgAttributionReq struct {
	g.Meta      `path:"/getAppPkgAttribution" method:"post" summary:"查询App包归因配置" tags:"App包管理"`
	PackageName string `json:"packageName" v:"required|max-length:128#包名不能为空|包名最长128字符"`
}

type GetAppPkgAttributionRes struct {
	Pkg *AppPkgListRes `json:"pkg"`
}

type SaveAppPkgAttributionReq struct {
	g.Meta              `path:"/saveAppPkgAttribution" method:"post" summary:"保存App包归因配置" tags:"App包管理"`
	PackageName         string `json:"packageName" v:"required|max-length:128#包名不能为空|包名最长128字符"`
	AttributionEnabled  bool   `json:"attributionEnabled"`
	AttributionProvider string `json:"attributionProvider" v:"max-length:64"`
	AppsFlyerDevKey     string `json:"appsFlyerDevKey" v:"max-length:128"`
	AppsFlyerAppId      string `json:"appsFlyerAppId" v:"max-length:128"`
}

type SaveAppPkgAttributionRes struct {
	Success bool `json:"success"`
}
