package userattributionreportdao

import (
	"strings"

	userentity "xr-game-server/entity/user"
)

// AttributionHeaderFallback submitAttribution 请求头/body 回落(内存、库均无时可拼装虚拟行).
type AttributionHeaderFallback struct {
	WebViewUserAgent string
	AdvertisingId    string
	MediaSource      string
	Campaign         string
}

// ResolveLatestAttribution 解析用户最新 AF 数据: 内存 -> 库 -> header 回落.
func ResolveLatestAttribution(userId uint64, header *AttributionHeaderFallback) *userentity.UserAttributionReport {
	if userId == 0 {
		return nil
	}
	if row := GetLatestUserAttributionFromMemory(userId); row != nil {
		return row
	}
	if row := LatestByUserId(userId); row != nil {
		PublishLatestUserAttribution(row)
		return row
	}
	if header == nil {
		return nil
	}
	webUA := strings.TrimSpace(header.WebViewUserAgent)
	madid := strings.TrimSpace(header.AdvertisingId)
	media := strings.TrimSpace(header.MediaSource)
	campaign := strings.TrimSpace(header.Campaign)
	if webUA == "" && madid == "" && media == "" && campaign == "" {
		return nil
	}
	return &userentity.UserAttributionReport{
		UserId:             userId,
		WebViewUserAgent:   webUA,
		AdvertisingId:      madid,
		MediaSource:        media,
		Campaign:           campaign,
	}
}

// ResolveLatestAttributionReadyForAccept 同上,且 WebView UA 与 MADID 均非空(注册事件补上报用).
func ResolveLatestAttributionReadyForAccept(userId uint64) *userentity.UserAttributionReport {
	row := ResolveLatestAttribution(userId, nil)
	if row == nil {
		return nil
	}
	if strings.TrimSpace(row.WebViewUserAgent) == "" || strings.TrimSpace(row.AdvertisingId) == "" {
		return nil
	}
	return row
}