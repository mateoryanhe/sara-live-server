package entity

import (
	"time"

	"xr-game-server/constants/db"
	"xr-game-server/core/migrate"
)

const (
	TbAppPkgThirdPayVisibility db.TbName = "app_pkg_third_pay_visibility_cfgs"
)

// AppPkgThirdPayVisibilityCfg 按包名覆盖第三方支付入口可见性; 无记录时回落 haipay_cfgs 全局.
type AppPkgThirdPayVisibilityCfg struct {
	PackageName string    `gorm:"primaryKey;size:128;comment:App包名" json:"packageName"`
	CreatedAt   time.Time `json:"-"`
	UpdatedAt   time.Time `json:"-"`
	TVisable    bool      `gorm:"column:t_visable;default:1;comment:安卓端是否显示第三方支付" json:"tVisable"`
	TH5Visable  bool      `gorm:"column:t_h5_visable;default:1;comment:H5端是否显示第三方支付" json:"tH5Visable"`
}

func (AppPkgThirdPayVisibilityCfg) TableName() string {
	return string(TbAppPkgThirdPayVisibility)
}

func initAppPkgThirdPayVisibility() {
	migrate.AutoMigrate(&AppPkgThirdPayVisibilityCfg{})
}