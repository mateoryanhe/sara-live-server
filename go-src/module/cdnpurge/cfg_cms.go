package cdnpurge

import (
	"context"
	"strconv"
	"strings"
	"time"

	"xr-game-server/dao/cfgdao"
	"xr-game-server/dto/cdnpurgecfgdto"
	sysentity "xr-game-server/entity/sys"
	"xr-game-server/errercode"
)

const cfgTimeLayout = "2006-01-02 15:04:05"

func GetCdnCachePurgeCfg(_ context.Context, _ *cdnpurgecfgdto.GetCdnCachePurgeCfgReq) (*cdnpurgecfgdto.GetCdnCachePurgeCfgRes, error) {
	row := cfgdao.LoadCloudflareCachePurgeCfg()
	return &cdnpurgecfgdto.GetCdnCachePurgeCfgRes{Cfg: toCdnCachePurgeCfgItem(row)}, nil
}

func SaveCdnCachePurgeCfg(_ context.Context, req *cdnpurgecfgdto.SaveCdnCachePurgeCfgReq) (*cdnpurgecfgdto.SaveCdnCachePurgeCfgRes, error) {
	if req == nil {
		return nil, errercode.CreateCode(errercode.InvalidParam)
	}
	apiToken := strings.TrimSpace(req.ApiToken)
	existing := cfgdao.LoadCloudflareCachePurgeCfg()
	if apiToken == "" && existing != nil {
		apiToken = strings.TrimSpace(existing.ApiToken)
	}
	enabled := uint8(0)
	if req.Enabled {
		enabled = 1
	}
	row := &sysentity.CloudflareCachePurgeCfg{
		ZoneID:   strings.TrimSpace(req.ZoneID),
		ApiToken: apiToken,
		Enabled:  enabled,
	}
	if existing != nil && existing.ID > 0 {
		row.ID = existing.ID
		row.CreatedAt = existing.CreatedAt
	} else if req.ID > 0 {
		row.ID = req.ID
	}
	now := time.Now()
	if row.CreatedAt.IsZero() {
		row.CreatedAt = now
	}
	row.UpdatedAt = now
	if err := cfgdao.SaveCloudflareCachePurgeCfg(row); err != nil {
		return nil, err
	}
	InvalidatePurgeCfgCache()
	return &cdnpurgecfgdto.SaveCdnCachePurgeCfgRes{
		Success: true,
		ID:      strconv.FormatUint(row.ID, 10),
	}, nil
}

func VerifyCdnCachePurgeToken(ctx context.Context, _ *cdnpurgecfgdto.VerifyCdnCachePurgeTokenReq) (*cdnpurgecfgdto.VerifyCdnCachePurgeTokenRes, error) {
	if err := VerifyConfiguredToken(ctx); err != nil {
		return &cdnpurgecfgdto.VerifyCdnCachePurgeTokenRes{
			Success: false,
			Message: err.Error(),
		}, nil
	}
	return &cdnpurgecfgdto.VerifyCdnCachePurgeTokenRes{
		Success: true,
		Message: "token active",
	}, nil
}

func toCdnCachePurgeCfgItem(row *sysentity.CloudflareCachePurgeCfg) *cdnpurgecfgdto.CdnCachePurgeCfgItem {
	if row == nil || row.ID == 0 {
		return &cdnpurgecfgdto.CdnCachePurgeCfgItem{
			ID:                 "0",
			Enabled:            false,
			ZoneID:             "",
			ApiToken:           "",
			ApiTokenConfigured: false,
		}
	}
	return &cdnpurgecfgdto.CdnCachePurgeCfgItem{
		ID:                 strconv.FormatUint(row.ID, 10),
		Enabled:            row.Enabled == 1,
		ZoneID:             strings.TrimSpace(row.ZoneID),
		ApiToken:           "",
		ApiTokenConfigured: strings.TrimSpace(row.ApiToken) != "",
		CreatedAt:          formatCfgTime(row.CreatedAt),
		UpdatedAt:          formatCfgTime(row.UpdatedAt),
	}
}

func formatCfgTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(cfgTimeLayout)
}