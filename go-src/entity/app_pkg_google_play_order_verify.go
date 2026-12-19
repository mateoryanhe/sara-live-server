package entity

import (
	"time"

	"xr-game-server/constants/db"
	"xr-game-server/core/migrate"
)

const (
	TbAppPkgGooglePlayOrderVerify db.TbName = "app_pkg_google_play_order_verify_cfgs"
)

// AppPkgGooglePlayOrderVerifyCfg 按包名覆盖 Google Play 订单是否走 Google API 验单; 无记录时默认校验.
type AppPkgGooglePlayOrderVerifyCfg struct {
	PackageName   string    `gorm:"primaryKey;size:128;comment:App包名" json:"packageName"`
	CreatedAt     time.Time `json:"-"`
	UpdatedAt     time.Time `json:"-"`
	VerifyEnabled bool      `gorm:"default:1;comment:是否校验Google Play订单(0=跳过验单直接到账)" json:"verifyEnabled"`
}

func (AppPkgGooglePlayOrderVerifyCfg) TableName() string {
	return string(TbAppPkgGooglePlayOrderVerify)
}

func initAppPkgGooglePlayOrderVerify() {
	migrate.AutoMigrate(&AppPkgGooglePlayOrderVerifyCfg{})
}