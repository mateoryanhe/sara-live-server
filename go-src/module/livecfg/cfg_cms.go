package livecfg

import (
	"context"
	"strconv"
	"time"
	"xr-game-server/dao/cfgdao"
	"xr-game-server/dto/livecfgdto"
	"xr-game-server/entity/live"
	"xr-game-server/errercode"
)

func GetLiveCfg(_ context.Context, _ *livecfgdto.GetLiveCfgReq) (*livecfgdto.GetLiveCfgRes, error) {
	meta := cfgdao.LoadLiveCfg()
	if meta == nil {
		return &livecfgdto.GetLiveCfgRes{Cfg: nil}, nil
	}
	return &livecfgdto.GetLiveCfgRes{Cfg: liveCfgItemFromMemory(meta)}, nil
}

func SaveLiveCfg(_ context.Context, req *livecfgdto.SaveLiveCfgReq) (*livecfgdto.SaveLiveCfgRes, error) {
	existing := cfgdao.LoadLiveCfg()
	videoCallTicketEnabled := true
	showcaseLiveRoomEnabled := false
	audienceGameListHidden := false
	anchorGameListHidden := false
	gameLiveRoomEnabled := false
	voiceChatLiveRoomEnabled := false
	oneToOneLiveRoomEnabled := false
	personalAnchorAlbumEnabled := false
	if existing != nil {
		videoCallTicketEnabled = existing.VideoCallTicketEnabled
		showcaseLiveRoomEnabled = existing.ShowcaseLiveRoomEnabled
		audienceGameListHidden = existing.AudienceGameListHidden
		anchorGameListHidden = existing.AnchorGameListHidden
		gameLiveRoomEnabled = existing.GameLiveRoomEnabled
		voiceChatLiveRoomEnabled = existing.VoiceChatLiveRoomEnabled
		oneToOneLiveRoomEnabled = existing.OneToOneLiveRoomEnabled
		personalAnchorAlbumEnabled = existing.PersonalAnchorAlbumEnabled
	}
	if req.VideoCallTicketEnabled != nil {
		videoCallTicketEnabled = *req.VideoCallTicketEnabled
	}
	if req.ShowcaseLiveRoomEnabled != nil {
		showcaseLiveRoomEnabled = *req.ShowcaseLiveRoomEnabled
	}
	if req.AudienceGameListHidden != nil {
		audienceGameListHidden = *req.AudienceGameListHidden
	}
	if req.AnchorGameListHidden != nil {
		anchorGameListHidden = *req.AnchorGameListHidden
	}
	if req.GameLiveRoomEnabled != nil {
		gameLiveRoomEnabled = *req.GameLiveRoomEnabled
	}
	if req.VoiceChatLiveRoomEnabled != nil {
		voiceChatLiveRoomEnabled = *req.VoiceChatLiveRoomEnabled
	}
	if req.OneToOneLiveRoomEnabled != nil {
		oneToOneLiveRoomEnabled = *req.OneToOneLiveRoomEnabled
	}
	if req.PersonalAnchorAlbumEnabled != nil {
		personalAnchorAlbumEnabled = *req.PersonalAnchorAlbumEnabled
	}
	row := &entity.LiveCfg{
		PaidDanmakuPrice:                req.PaidDanmakuPrice,
		VideoCallTicketEnabled:          videoCallTicketEnabled,
		ShowcaseLiveRoomEnabled:         showcaseLiveRoomEnabled,
		AudienceGameListHidden:          audienceGameListHidden,
		AnchorGameListHidden:            anchorGameListHidden,
		GameLiveRoomEnabled:             gameLiveRoomEnabled,
		VoiceChatLiveRoomEnabled:        voiceChatLiveRoomEnabled,
		OneToOneLiveRoomEnabled:         oneToOneLiveRoomEnabled,
		PersonalAnchorAlbumEnabled:      personalAnchorAlbumEnabled,
		AudienceListRefreshSeconds:      NormalizeAudienceListRefreshSeconds(req.AudienceListRefreshSeconds),
		CallScreenshotIntervalSeconds:   callScreenshotIntervalForSave(existing, req.CallScreenshotIntervalSeconds),
		OneToOneDailyFreeSeconds:        NormalizeOneToOneDailyFreeSeconds(req.OneToOneDailyFreeSeconds),
		LiveRoomCallMinTotalRechargeUsd: NormalizeLiveRoomCallMinTotalRechargeUsd(req.LiveRoomCallMinTotalRechargeUsd),
		MaxAnchorPhotos:                 NormalizeMaxAnchorPhotos(req.MaxAnchorPhotos),
		MaxAnchorVideos:                 NormalizeMaxAnchorVideos(req.MaxAnchorVideos),
		MaxAnchorVideoFileSizeMB:        NormalizeMaxAnchorVideoFileSizeMB(req.MaxAnchorVideoFileSizeMB),
	}
	if existing != nil {
		row.LuckyGiftRtp = existing.LuckyGiftRtp
	}
	if req.ID > 0 {
		if existing == nil || existing.ID != req.ID {
			return nil, errercode.CreateCode(errercode.InvalidParam)
		}
		row.ID = req.ID
		row.CreatedAt = existing.CreatedAt
	} else if existing != nil {
		row.ID = existing.ID
		row.CreatedAt = existing.CreatedAt
	}
	row.UpdatedAt = time.Now()
	if row.CreatedAt.IsZero() {
		row.CreatedAt = row.UpdatedAt
	}
	if err := cfgdao.SaveLiveCfg(row); err != nil {
		return nil, err
	}
	// 入库后刷 live_cfgs 内存快照，App /cfg 与业务侧只读内存
	reloadLiveCfgMemory()
	return &livecfgdto.SaveLiveCfgRes{
		Success: true,
		ID:      strconv.FormatUint(row.ID, 10),
	}, nil
}

func toLiveCfgItem(cfg *entity.LiveCfg) *livecfgdto.LiveCfgItem {
	if cfg == nil {
		return nil
	}
	return liveCfgItemFromMemory(cfg)
}

// liveCfgItemFromMemory CMS 展示与 App /cfg 一致：业务字段读内存，id/时间戳用库表元数据。
func liveCfgItemFromMemory(meta *entity.LiveCfg) *livecfgdto.LiveCfgItem {
	if meta == nil {
		return nil
	}
	return &livecfgdto.LiveCfgItem{
		ID:                              strconv.FormatUint(meta.ID, 10),
		PaidDanmakuPrice:                GetPaidDanmakuPrice(),
		VideoCallTicketEnabled:          IsVideoCallTicketEnabled(),
		AudienceListRefreshSeconds:      GetAudienceListRefreshSeconds(),
		CallScreenshotIntervalSeconds:   GetCallScreenshotIntervalSeconds(),
		OneToOneDailyFreeSeconds:        GetOneToOneDailyFreeSeconds(),
		LiveRoomCallMinTotalRechargeUsd: GetLiveRoomCallMinTotalRechargeUSD(),
		ShowcaseLiveRoomEnabled:         IsShowcaseLiveRoomEnabled(),
		AudienceGameListHidden:          IsAudienceGameListHidden(),
		AnchorGameListHidden:            IsAnchorGameListHidden(),
		GameLiveRoomEnabled:             IsGameLiveRoomEnabled(),
		VoiceChatLiveRoomEnabled:        IsVoiceChatLiveRoomEnabled(),
		OneToOneLiveRoomEnabled:         IsOneToOneLiveRoomEnabled(),
		PersonalAnchorAlbumEnabled:      IsPersonalAnchorAlbumEnabled(),
		MaxAnchorPhotos:                 GetMaxAnchorPhotos(),
		MaxAnchorVideos:                 GetMaxAnchorVideos(),
		MaxAnchorVideoFileSizeMB:        GetMaxAnchorVideoFileSizeMB(),
		CreatedAt:                       formatLiveCfgTime(meta.CreatedAt),
		UpdatedAt:                       formatLiveCfgTime(meta.UpdatedAt),
	}
}

func callScreenshotIntervalForSave(existing *entity.LiveCfg, requested uint32) uint32 {
	if requested > 0 {
		return requested
	}
	if existing != nil {
		return NormalizeCallScreenshotIntervalSeconds(existing.CallScreenshotIntervalSeconds)
	}
	return DefaultCallScreenshotIntervalSeconds
}

func formatLiveCfgTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02 15:04:05")
}
