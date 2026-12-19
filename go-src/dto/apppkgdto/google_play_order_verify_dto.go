package apppkgdto

import "github.com/gogf/gf/v2/frame/g"

type AppPkgGooglePlayOrderVerifyItem struct {
	PackageName   string `json:"packageName,omitempty"`
	VerifyEnabled bool   `json:"verifyEnabled" dc:"是否校验Google Play订单"`
	Configured    bool   `json:"configured" dc:"是否已配置包名覆盖(false=全局默认校验)"`
}

type GetAppPkgGooglePlayOrderVerifyReq struct {
	g.Meta      `path:"/getAppPkgGooglePlayOrderVerify" method:"post" summary:"查询App包Google Play订单校验" tags:"App包管理"`
	PackageName string `json:"packageName" v:"required#包名不能为空"`
}

type GetAppPkgGooglePlayOrderVerifyRes struct {
	PackageName string                           `json:"packageName"`
	Cfg         *AppPkgGooglePlayOrderVerifyItem `json:"cfg"`
	DefaultCfg  *AppPkgGooglePlayOrderVerifyItem `json:"defaultCfg"`
}

type SaveAppPkgGooglePlayOrderVerifyReq struct {
	g.Meta        `path:"/saveAppPkgGooglePlayOrderVerify" method:"post" summary:"保存App包Google Play订单校验" tags:"App包管理"`
	PackageName   string `json:"packageName" v:"required#包名不能为空"`
	UseGlobal     bool   `json:"useGlobal" dc:"true=删除包名覆盖,沿用全局默认校验"`
	VerifyEnabled bool   `json:"verifyEnabled" dc:"包名覆盖时是否校验(false=跳过Google验单)"`
}

type SaveAppPkgGooglePlayOrderVerifyRes struct {
	Success bool `json:"success"`
}