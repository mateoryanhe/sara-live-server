package entity

import (
	"xr-game-server/constants/db"
	"xr-game-server/core/migrate"
)

const (
	TbCloudflareCachePurgeCfg db.TbName = "cloudflare_cache_purge_cfgs"
)

// CloudflareCachePurgeCfg Cloudflare 区域缓存清除(CMS 配置,通常仅一条).
type CloudflareCachePurgeCfg struct {
	migrate.OneModel
	Enabled  uint8  `gorm:"default:0;comment:是否启用部署后自动清除CDN缓存" json:"enabled"`
	ZoneID   string `gorm:"size:64;default:'';comment:Cloudflare Zone ID" json:"zoneId"`
	ApiToken string `gorm:"type:text;comment:Cache Purge API Token" json:"apiToken"`
}

func (CloudflareCachePurgeCfg) TableName() string {
	return string(TbCloudflareCachePurgeCfg)
}

func initCloudflareCachePurgeCfg() {
	migrate.AutoMigrate(&CloudflareCachePurgeCfg{})
}