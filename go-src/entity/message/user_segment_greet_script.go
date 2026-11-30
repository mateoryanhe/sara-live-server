package entity

import (
	"xr-game-server/constants/db"
	"xr-game-server/core/migrate"
)

const (
	TbUserSegmentGreetScript db.TbName = "user_segment_greet_scripts"

	UserSegmentGreetScriptSegmentKeyMaxLen = 32
	UserSegmentGreetScriptStyleKeyMaxLen   = 32
	UserSegmentGreetScriptMaxItems         = 50
	UserSegmentGreetScriptItemMaxLen       = 1024
)

// UserSegmentGreetScript 分人群搭讪话术(与观众上线招呼开关无关).
type UserSegmentGreetScript struct {
	migrate.OneModel
	SegmentKey string `gorm:"uniqueIndex:uk_user_segment_greet_script_segment;size:32;comment:人群分层key" json:"segmentKey"`
	StyleKey   string `gorm:"size:32;default:'';comment:绑定的风格tag" json:"styleKey"`
	ContentsEn string `gorm:"type:text;default:'';comment:英文话术JSON数组" json:"contentsEn"`
	ContentsId string `gorm:"type:text;default:'';comment:印尼语话术JSON数组" json:"contentsId"`
}

func initUserSegmentGreetScript() {
	migrate.AutoMigrate(&UserSegmentGreetScript{})
}