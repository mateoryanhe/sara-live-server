package apppkgdto

import "github.com/gogf/gf/v2/frame/g"

type GetAppPkgRiskCountriesReq struct {
	g.Meta      `path:"/getAppPkgRiskCountries" method:"post" summary:"查询App包解封国家(内存)" tags:"App包管理"`
	PackageName string `json:"packageName" v:"required|max-length:128#包名不能为空|包名最长128字符"`
}

type AppPkgRiskCountryItem struct {
	CountryCode   string `json:"countryCode"`
	CountryNameZh string `json:"countryNameZh"`
	CountryNameEn string `json:"countryNameEn"`
	Selected      bool   `json:"selected"`
}

type AppPkgRiskCountryGroup struct {
	Continent     string                   `json:"continent"`
	SelectedCount int                      `json:"selectedCount"`
	Countries     []*AppPkgRiskCountryItem `json:"countries"`
}

type GetAppPkgRiskCountriesRes struct {
	PackageName  string                    `json:"packageName"`
	CountryCodes []string                  `json:"countryCodes"`
	Continents   []*AppPkgRiskCountryGroup `json:"continents"`
}

type SaveAppPkgRiskCountriesReq struct {
	g.Meta       `path:"/saveAppPkgRiskCountries" method:"post" summary:"用全部已选国家覆盖App包解封国家(写入后刷新内存)" tags:"App包管理"`
	PackageName  string   `json:"packageName" v:"required|max-length:128#包名不能为空|包名最长128字符"`
	CountryCodes []string `json:"countryCodes"`
}

type SaveAppPkgRiskCountriesRes struct {
	Success      bool     `json:"success"`
	CountryCodes []string `json:"countryCodes"`
}
