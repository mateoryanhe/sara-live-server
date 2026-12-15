package entity

import (
	"time"

	"xr-game-server/constants/db"
	"xr-game-server/core/migrate"
)

const (
	TbAppPkgOfficialSiteDeployCfg db.TbName = "app_pkg_official_site_deploy_cfgs"
)

// AppPkgOfficialSiteDeployCfg 按 App 包独立的官网静态站部署配置(与全局 official-site 不共用).
type AppPkgOfficialSiteDeployCfg struct {
	PackageName string    `gorm:"primaryKey;size:128;comment:App包名" json:"packageName"`
	CreatedAt   time.Time `json:"-"`
	UpdatedAt   time.Time `json:"-"`
	Domain      string    `gorm:"size:512;default:'';comment:官网站点域名" json:"domain"`
	DeployPath  string    `gorm:"size:1024;default:'';comment:静态文件物理目录" json:"deployPath"`
}

func (AppPkgOfficialSiteDeployCfg) TableName() string {
	return string(TbAppPkgOfficialSiteDeployCfg)
}

func initAppPkgOfficialSiteDeployCfg() {
	migrate.AutoMigrate(&AppPkgOfficialSiteDeployCfg{})
}