package apppkgdto

import "github.com/gogf/gf/v2/frame/g"

type AppPkgThirdPayVisibilityItem struct {
	PackageName string `json:"packageName,omitempty" dc:"App包名"`
	TVisable    bool   `json:"tVisable" dc:"安卓端是否显示第三方支付(/sysInfo/cfg)"`
	TH5Visable  bool   `json:"tH5Visable" dc:"H5端是否显示第三方支付"`
	Configured  bool   `json:"configured" dc:"是否已配置包名覆盖(false=沿用全局 haipay/第三方支付部署)"`
}

type GetAppPkgThirdPayVisibilityReq struct {
	g.Meta      `path:"/getAppPkgThirdPayVisibility" method:"post" summary:"查询App包第三方支付可见性" tags:"App包管理"`
	PackageName string `json:"packageName" v:"required#包名不能为空"`
}

type GetAppPkgThirdPayVisibilityRes struct {
	PackageName string                        `json:"packageName"`
	Cfg         *AppPkgThirdPayVisibilityItem `json:"cfg" dc:"包名独立配置;未配置为 null"`
	DefaultCfg  *AppPkgThirdPayVisibilityItem `json:"defaultCfg" dc:"全局默认(haipay_cfgs/第三方支付部署)"`
}

type SaveAppPkgThirdPayVisibilityReq struct {
	g.Meta      `path:"/saveAppPkgThirdPayVisibility" method:"post" summary:"保存App包第三方支付可见性" tags:"App包管理"`
	PackageName string `json:"packageName" v:"required#包名不能为空"`
	UseGlobal   bool   `json:"useGlobal" dc:"true=删除包名覆盖,沿用全局"`
	TVisable    bool   `json:"tVisable"`
	TH5Visable  bool   `json:"tH5Visable"`
}

type SaveAppPkgThirdPayVisibilityRes struct {
	Success bool `json:"success"`
}