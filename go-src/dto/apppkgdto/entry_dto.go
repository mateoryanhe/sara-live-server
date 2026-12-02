package apppkgdto

import "github.com/gogf/gf/v2/frame/g"

type AppPkgEntryItem struct {
	PackageName                string `json:"packageName"`
	ShowcaseLiveRoomEnabled    bool   `json:"showcaseLiveRoomEnabled"`
	GameLiveRoomEnabled        bool   `json:"gameLiveRoomEnabled"`
	AudienceGameListHidden     bool   `json:"audienceGameListHidden"`
	AnchorGameListHidden       bool   `json:"anchorGameListHidden"`
	OneToOneLiveRoomEnabled    bool   `json:"oneToOneLiveRoomEnabled"`
	VoiceChatLiveRoomEnabled   bool   `json:"voiceChatLiveRoomEnabled"`
	PersonalAnchorAlbumEnabled bool   `json:"personalAnchorAlbumEnabled"`
	Configured                 bool   `json:"configured"`
}

type GetAppPkgEntryReq struct {
	g.Meta      `path:"/getAppPkgEntry" method:"post" summary:"查询App包入口展示" tags:"App包管理"`
	PackageName string `json:"packageName" v:"required|max-length:128#包名不能为空|包名最长128字符"`
}

type GetAppPkgEntryRes struct {
	PackageName string           `json:"packageName"`
	Cfg         *AppPkgEntryItem `json:"cfg"`
	DefaultCfg  *AppPkgEntryItem `json:"defaultCfg"`
}

type SaveAppPkgEntryReq struct {
	g.Meta                     `path:"/saveAppPkgEntry" method:"post" summary:"保存App包入口展示" tags:"App包管理"`
	PackageName                string `json:"packageName" v:"required|max-length:128#包名不能为空|包名最长128字符"`
	ShowcaseLiveRoomEnabled    bool   `json:"showcaseLiveRoomEnabled"`
	GameLiveRoomEnabled        bool   `json:"gameLiveRoomEnabled"`
	AudienceGameListHidden     bool   `json:"audienceGameListHidden"`
	AnchorGameListHidden       bool   `json:"anchorGameListHidden"`
	OneToOneLiveRoomEnabled    bool   `json:"oneToOneLiveRoomEnabled"`
	VoiceChatLiveRoomEnabled   bool   `json:"voiceChatLiveRoomEnabled"`
	PersonalAnchorAlbumEnabled bool   `json:"personalAnchorAlbumEnabled"`
}

type SaveAppPkgEntryRes struct {
	Success bool `json:"success"`
}
