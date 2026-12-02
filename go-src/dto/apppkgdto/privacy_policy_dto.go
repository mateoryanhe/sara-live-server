package apppkgdto

import "github.com/gogf/gf/v2/frame/g"

type AppPkgPrivacyPolicyItem struct {
	ID                string `json:"id"`
	PackageName       string `json:"packageName"`
	ApiBase           string `json:"apiBase"`
	PrivacyPolicyUrl  string `json:"privacyPolicyUrl"`
	TermsOfServiceUrl string `json:"termsOfServiceUrl"`
	CreatorTermsUrl   string `json:"creatorTermsUrl"`
	RoomOwnerTermsUrl string `json:"roomOwnerTermsUrl"`
	VipDescUrl        string `json:"vipDescUrl"`
	AboutSiteUrl      string `json:"aboutSiteUrl"`
	SafetyCenterUrl   string `json:"safetyCenterUrl"`
	CreatedAt         string `json:"createdAt"`
	UpdatedAt         string `json:"updatedAt"`
}

type GetAppPkgPrivacyPolicyReq struct {
	g.Meta      `path:"/getAppPkgPrivacyPolicy" method:"post" summary:"查询App包隐私政策" tags:"App包管理"`
	PackageName string `json:"packageName" v:"required|max-length:128#包名不能为空|包名最长128字符"`
}

type GetAppPkgPrivacyPolicyRes struct {
	PackageName string                    `json:"packageName"`
	Cfg         *AppPkgPrivacyPolicyItem `json:"cfg"`
	DefaultCfg  *AppPkgPrivacyPolicyItem `json:"defaultCfg"`
}

type SaveAppPkgPrivacyPolicyReq struct {
	g.Meta            `path:"/saveAppPkgPrivacyPolicy" method:"post" summary:"保存App包隐私政策" tags:"App包管理"`
	ID                uint64 `json:"id"`
	PackageName       string `json:"packageName" v:"required|max-length:128#包名不能为空|包名最长128字符"`
	ApiBase           string `json:"apiBase" v:"max-length:512"`
	PrivacyPolicyUrl  string `json:"privacyPolicyUrl" v:"max-length:512"`
	TermsOfServiceUrl string `json:"termsOfServiceUrl" v:"max-length:512"`
	CreatorTermsUrl   string `json:"creatorTermsUrl" v:"max-length:512"`
	RoomOwnerTermsUrl string `json:"roomOwnerTermsUrl" v:"max-length:512"`
	VipDescUrl        string `json:"vipDescUrl" v:"max-length:512"`
	AboutSiteUrl      string `json:"aboutSiteUrl" v:"max-length:512"`
	SafetyCenterUrl   string `json:"safetyCenterUrl" v:"max-length:512"`
}

type SaveAppPkgPrivacyPolicyRes struct {
	Success bool   `json:"success"`
	ID      string `json:"id"`
}
