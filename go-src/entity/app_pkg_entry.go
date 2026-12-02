package entity

import (
	"time"

	"xr-game-server/constants/db"
	"xr-game-server/core/migrate"
)

const (
	TbAppPkgEntry db.TbName = "app_pkg_entry_cfgs"
)

// AppPkgEntryCfg 按包名覆盖 App 入口展示; 无记录时回落 live_cfgs.
type AppPkgEntryCfg struct {
	PackageName                string    `gorm:"primaryKey;size:128;comment:App包名" json:"packageName"`
	CreatedAt                  time.Time `json:"-"`
	UpdatedAt                  time.Time `json:"-"`
	ShowcaseLiveRoomEnabled    bool      `gorm:"default:0;comment:秀场直播间入口" json:"showcaseLiveRoomEnabled"`
	GameLiveRoomEnabled        bool      `gorm:"default:0;comment:游戏直播间入口" json:"gameLiveRoomEnabled"`
	AudienceGameListHidden     bool      `gorm:"default:0;comment:非主播隐藏游戏列表" json:"audienceGameListHidden"`
	AnchorGameListHidden       bool      `gorm:"default:0;comment:主播隐藏游戏列表" json:"anchorGameListHidden"`
	OneToOneLiveRoomEnabled    bool      `gorm:"default:0;comment:1v1入口" json:"oneToOneLiveRoomEnabled"`
	VoiceChatLiveRoomEnabled   bool      `gorm:"default:0;comment:语聊房入口" json:"voiceChatLiveRoomEnabled"`
	PersonalAnchorAlbumEnabled bool      `gorm:"default:0;comment:个人主播相册入口" json:"personalAnchorAlbumEnabled"`
}

func (AppPkgEntryCfg) TableName() string {
	return string(TbAppPkgEntry)
}

func initAppPkgEntry() {
	migrate.AutoMigrate(&AppPkgEntryCfg{})
}
