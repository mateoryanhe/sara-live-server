package entity

import (
	"xr-game-server/constants/db"
	"xr-game-server/core/migrate"
)

const (
	TbLiveCfg db.TbName = "live_cfgs"
)

// LiveCfg 直播配置(CMS管理,通常仅一条记录)
type LiveCfg struct {
	migrate.OneModel
	PaidDanmakuPrice                float64 `gorm:"type:decimal(10,4);default:0;comment:付费弹幕价格(钻石)" json:"paidDanmakuPrice"`
	VideoCallTicketEnabled          bool    `gorm:"default:1;comment:直播间视频通话接通是否扣门票" json:"videoCallTicketEnabled"`
	AudienceListRefreshSeconds      uint32  `gorm:"default:300;comment:在线观众列表刷新间隔(秒)" json:"audienceListRefreshSeconds"`
	CallScreenshotIntervalSeconds   uint32  `gorm:"default:40;comment:1v1通话截屏间隔(秒)" json:"callScreenshotIntervalSeconds"`
	OneToOneDailyFreeSeconds        uint32  `gorm:"default:30;comment:1v1观众对单主播每日免费通话秒数(0=关闭)" json:"oneToOneDailyFreeSeconds"`
	LiveRoomCallMinTotalRechargeUsd float64 `gorm:"type:decimal(16,2);default:10;comment:直播间视频通话按钮显示最低累计充值(USD)" json:"liveRoomCallMinTotalRechargeUsd"`
	LuckyGiftRtp                    float64 `gorm:"type:decimal(10,4);default:0;comment:幸运礼物中奖概率RTP(%,0-100,历史字段)" json:"luckyGiftRtp"`
	ShowcaseLiveRoomEnabled         bool    `gorm:"default:0;comment:App是否展示秀场直播间入口(category=1)" json:"showcaseLiveRoomEnabled"`
	AudienceGameListHidden          bool    `gorm:"default:0;comment:开启后非主播用户查询游戏列表为空" json:"audienceGameListHidden"`
	AnchorGameListHidden            bool    `gorm:"default:0;comment:开启后主播用户查询游戏列表为空" json:"anchorGameListHidden"`
	GameLiveRoomEnabled             bool    `gorm:"default:0;comment:App是否展示游戏直播间入口(category=2)" json:"gameLiveRoomEnabled"`
	VoiceChatLiveRoomEnabled        bool    `gorm:"default:0;comment:App是否展示语聊房入口(category=5)" json:"voiceChatLiveRoomEnabled"`
	OneToOneLiveRoomEnabled         bool    `gorm:"default:0;comment:App是否展示1v1房间页面/入口" json:"oneToOneLiveRoomEnabled"`
	PersonalAnchorAlbumEnabled      bool    `gorm:"default:0;comment:App是否展示个人主播相册入口" json:"personalAnchorAlbumEnabled"`
	MaxAnchorPhotos                 uint32  `gorm:"default:100;comment:主播相册照片上限" json:"maxAnchorPhotos"`
	MaxAnchorVideos                 uint32  `gorm:"default:100;comment:主播相册视频上限" json:"maxAnchorVideos"`
	MaxAnchorVideoFileSizeMB        uint32  `gorm:"default:100;comment:主播相册单个视频大小上限(MB)" json:"maxAnchorVideoFileSizeMB"`
}

func initLiveCfg() {
	migrate.AutoMigrate(&LiveCfg{})
}
