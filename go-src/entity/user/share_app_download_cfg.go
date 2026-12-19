package entity

import (
	"xr-game-server/constants/db"
	"xr-game-server/core/migrate"
)

const (
	TbShareAppDownloadCfg db.TbName = "share_app_download_cfgs"
)

// ShareAppDownloadCfg 分享 App 下载文案(按 packageName 一行; 空包名=历史默认回落).
type ShareAppDownloadCfg struct {
	migrate.OneModel
	PackageName string `gorm:"size:128;default:'';uniqueIndex;comment:App包名(空=默认)" json:"packageName"`
	DownloadUrl string `gorm:"size:512;default:'';comment:App下载链接(遗留列,本页只读)" json:"downloadUrl"`
	ShareText   string `gorm:"type:text;comment:分享文案" json:"shareText"`
}

func initShareAppDownloadCfg() {
	migrate.AutoMigrate(&ShareAppDownloadCfg{})
}
