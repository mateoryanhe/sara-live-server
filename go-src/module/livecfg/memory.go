package livecfg

import (
	"sync/atomic"
	"time"

	"xr-game-server/dao/cfgdao"
	"xr-game-server/entity/live"
)

const DefaultAudienceListRefreshSeconds uint32 = 300

const DefaultCallScreenshotIntervalSeconds uint32 = 40

const DefaultOneToOneDailyFreeSeconds uint32 = 30

const DefaultMaxAnchorPhotos uint32 = 100

const DefaultMaxAnchorVideos uint32 = 100

const DefaultMaxAnchorVideoFileSizeMB uint32 = 100

type liveCfgSnapshot struct {
	PaidDanmakuPrice                float64
	AudienceListRefreshSeconds      uint32
	CallScreenshotIntervalSeconds   uint32
	OneToOneDailyFreeSeconds        uint32
	ShowcaseLiveRoomEnabled         bool
	AudienceGameListHidden          bool
	AnchorGameListHidden            bool
	GameLiveRoomEnabled             bool
	VoiceChatLiveRoomEnabled        bool
	OneToOneLiveRoomEnabled         bool
	PersonalAnchorAlbumEnabled      bool
	MaxAnchorPhotos                 uint32
	MaxAnchorVideos                 uint32
	MaxAnchorVideoFileSizeMB        uint32
}

var (
	liveCfgCache         atomic.Value // *liveCfgSnapshot
	emptyLiveCfgSnapshot = &liveCfgSnapshot{
		AudienceListRefreshSeconds:    DefaultAudienceListRefreshSeconds,
		CallScreenshotIntervalSeconds: DefaultCallScreenshotIntervalSeconds,
		OneToOneDailyFreeSeconds:      DefaultOneToOneDailyFreeSeconds,
		MaxAnchorPhotos:               DefaultMaxAnchorPhotos,
		MaxAnchorVideos:                 DefaultMaxAnchorVideos,
		MaxAnchorVideoFileSizeMB:        DefaultMaxAnchorVideoFileSizeMB,
	}
)

func reloadLiveCfgMemory() {
	// 启动与 CMS saveLiveCfg 后：从 live_cfgs 表加载并写入进程内快照
	liveCfgCache.Store(toLiveCfgSnapshot(cfgdao.LoadLiveCfg()))
}

func getLiveCfgCache() *liveCfgSnapshot {
	v := liveCfgCache.Load()
	if v == nil {
		return emptyLiveCfgSnapshot
	}
	cfg, ok := v.(*liveCfgSnapshot)
	if !ok || cfg == nil {
		return emptyLiveCfgSnapshot
	}
	return cfg
}

func NormalizeAudienceListRefreshSeconds(v uint32) uint32 {
	if v == 0 {
		return DefaultAudienceListRefreshSeconds
	}
	return v
}

func NormalizeCallScreenshotIntervalSeconds(v uint32) uint32 {
	if v == 0 {
		return DefaultCallScreenshotIntervalSeconds
	}
	return v
}

func toLiveCfgSnapshot(row *entity.LiveCfg) *liveCfgSnapshot {
	if row == nil {
		return emptyLiveCfgSnapshot
	}
	return &liveCfgSnapshot{
		PaidDanmakuPrice:                row.PaidDanmakuPrice,
		AudienceListRefreshSeconds:      NormalizeAudienceListRefreshSeconds(row.AudienceListRefreshSeconds),
		CallScreenshotIntervalSeconds:   NormalizeCallScreenshotIntervalSeconds(row.CallScreenshotIntervalSeconds),
		OneToOneDailyFreeSeconds:  NormalizeOneToOneDailyFreeSeconds(row.OneToOneDailyFreeSeconds),
		ShowcaseLiveRoomEnabled:   row.ShowcaseLiveRoomEnabled,
		AudienceGameListHidden:          row.AudienceGameListHidden,
		AnchorGameListHidden:            row.AnchorGameListHidden,
		GameLiveRoomEnabled:             row.GameLiveRoomEnabled,
		VoiceChatLiveRoomEnabled:        row.VoiceChatLiveRoomEnabled,
		OneToOneLiveRoomEnabled:         row.OneToOneLiveRoomEnabled,
		PersonalAnchorAlbumEnabled:      row.PersonalAnchorAlbumEnabled,
		MaxAnchorPhotos:                 NormalizeMaxAnchorPhotos(row.MaxAnchorPhotos),
		MaxAnchorVideos:                 NormalizeMaxAnchorVideos(row.MaxAnchorVideos),
		MaxAnchorVideoFileSizeMB:        NormalizeMaxAnchorVideoFileSizeMB(row.MaxAnchorVideoFileSizeMB),
	}
}

func NormalizeMaxAnchorPhotos(v uint32) uint32 {
	if v == 0 {
		return DefaultMaxAnchorPhotos
	}
	return v
}

func NormalizeMaxAnchorVideos(v uint32) uint32 {
	if v == 0 {
		return DefaultMaxAnchorVideos
	}
	return v
}

func NormalizeMaxAnchorVideoFileSizeMB(v uint32) uint32 {
	if v == 0 {
		return DefaultMaxAnchorVideoFileSizeMB
	}
	return v
}

func NormalizeOneToOneDailyFreeSeconds(v uint32) uint32 {
	return v
}

// GetPaidDanmakuPrice 获取付费弹幕价格(钻石)
func GetPaidDanmakuPrice() float64 {
	return getLiveCfgCache().PaidDanmakuPrice
}

// GetAudienceListRefreshSeconds 在线观众列表刷新间隔(秒)，未配置时默认 300。
func GetAudienceListRefreshSeconds() uint32 {
	return getLiveCfgCache().AudienceListRefreshSeconds
}

// GetCallScreenshotIntervalSeconds 1v1 通话截屏间隔(秒)，未配置时默认 40。只读内存快照。
func GetCallScreenshotIntervalSeconds() uint32 {
	return getLiveCfgCache().CallScreenshotIntervalSeconds
}

// GetAudienceListRefreshDuration 在线观众列表刷新间隔。
func GetAudienceListRefreshDuration() time.Duration {
	return time.Duration(GetAudienceListRefreshSeconds()) * time.Second
}

// GetOneToOneDailyFreeSeconds 1v1 观众对单主播每日免费通话秒数，0 表示关闭。
func GetOneToOneDailyFreeSeconds() uint32 {
	return getLiveCfgCache().OneToOneDailyFreeSeconds
}

// IsShowcaseLiveRoomEnabled App 是否展示秀场直播间入口；未配置时默认关闭。
func IsShowcaseLiveRoomEnabled() bool {
	return getLiveCfgCache().ShowcaseLiveRoomEnabled
}

// IsAudienceGameListHidden 开启后非主播用户查询 App 游戏列表与直播间推荐游戏为空。
func IsAudienceGameListHidden() bool {
	return getLiveCfgCache().AudienceGameListHidden
}

// IsAnchorGameListHidden 开启后主播用户查询 App 游戏列表与直播间推荐游戏为空。
func IsAnchorGameListHidden() bool {
	return getLiveCfgCache().AnchorGameListHidden
}

// IsGameLiveRoomEnabled App 是否展示游戏直播间入口；未配置时默认关闭。
func IsGameLiveRoomEnabled() bool {
	return getLiveCfgCache().GameLiveRoomEnabled
}

// IsVoiceChatLiveRoomEnabled App 是否展示语聊房入口；未配置时默认关闭。
func IsVoiceChatLiveRoomEnabled() bool {
	return getLiveCfgCache().VoiceChatLiveRoomEnabled
}

// IsOneToOneLiveRoomEnabled App 1v1 总开关：1v1 房间页/入口及直播间 allowCallIcon；未配置时默认关闭。
func IsOneToOneLiveRoomEnabled() bool {
	return getLiveCfgCache().OneToOneLiveRoomEnabled
}

// IsPersonalAnchorAlbumEnabled App 是否展示个人主播相册入口；未配置时默认关闭。
func IsPersonalAnchorAlbumEnabled() bool {
	return getLiveCfgCache().PersonalAnchorAlbumEnabled
}

// GetMaxAnchorPhotos 主播相册照片上限；未配置或为 0 时默认 100。
func GetMaxAnchorPhotos() uint32 {
	return getLiveCfgCache().MaxAnchorPhotos
}

// GetMaxAnchorVideos 主播相册视频上限；未配置或为 0 时默认 100。
func GetMaxAnchorVideos() uint32 {
	return getLiveCfgCache().MaxAnchorVideos
}

// GetMaxAnchorVideoFileSizeMB 主播相册单个视频大小上限(MB)；未配置或为 0 时默认 100。
func GetMaxAnchorVideoFileSizeMB() uint32 {
	return getLiveCfgCache().MaxAnchorVideoFileSizeMB
}

// GetMaxAnchorVideoFileSizeBytes 主播相册单个视频大小上限(字节)。
func GetMaxAnchorVideoFileSizeBytes() int64 {
	return int64(GetMaxAnchorVideoFileSizeMB()) * 1024 * 1024
}
