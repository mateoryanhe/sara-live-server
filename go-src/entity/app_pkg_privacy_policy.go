package entity

import (
	"time"

	"xr-game-server/constants/db"
	"xr-game-server/core/migrate"
)

const (
	TbAppPkgPrivacyPolicy db.TbName = "app_pkg_privacy_policy_cfgs"
)

// AppPkgPrivacyPolicyCfg 按 App 包名覆盖隐私/条款 URL; 空字段回落全局 privacy_policy_cfgs.
// 主键是包名,与 privacy_policy_cfgs 无关.
type AppPkgPrivacyPolicyCfg struct {
	PackageName       string    `gorm:"primaryKey;size:128;comment:App包名" json:"packageName"`
	CreatedAt         time.Time `json:"-"`
	UpdatedAt         time.Time `json:"-"`
	ApiBase           string    `gorm:"size:512;default:'';comment:页面URL前缀" json:"apiBase"`
	PrivacyPolicyUrl  string    `gorm:"size:512;default:'';comment:隐私政策页面URL" json:"privacyPolicyUrl"`
	TermsOfServiceUrl string    `gorm:"size:512;default:'';comment:用户服务协议页面URL" json:"termsOfServiceUrl"`
	CreatorTermsUrl   string    `gorm:"size:512;default:'';comment:短视频创作者上传合规条款URL" json:"creatorTermsUrl"`
	RoomOwnerTermsUrl string    `gorm:"size:512;default:'';comment:房间房主责任条款URL" json:"roomOwnerTermsUrl"`
	VipDescUrl        string    `gorm:"size:512;default:'';comment:VIP描述文档URL" json:"vipDescUrl"`
	AboutSiteUrl      string    `gorm:"size:512;default:'';comment:About页面URL" json:"aboutSiteUrl"`
	SafetyCenterUrl   string    `gorm:"size:512;default:'';comment:安全中心页面URL" json:"safetyCenterUrl"`
}

func (AppPkgPrivacyPolicyCfg) TableName() string {
	return string(TbAppPkgPrivacyPolicy)
}

func initAppPkgPrivacyPolicy() {
	migrate.AutoMigrate(&AppPkgPrivacyPolicyCfg{})
}
