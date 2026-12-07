package attrreport

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/os/gctx"
	"xr-game-server/core/xrpool"
	"xr-game-server/dao/accountdao"
	"xr-game-server/dao/userattributionreportdao"
	"xr-game-server/dao/userinfodao"
	"xr-game-server/dao/userlogindevicedao"
	userentity "xr-game-server/entity/user"
)

// AfAttributionSnap 当次请求的 header/body 回落(内存与库均无 AF 时使用).
type AfAttributionSnap struct {
	WebViewUserAgent string
	AdvertisingId    string
	MediaSource      string
	Campaign         string
	// HeaderClientIP 当次请求头看到的客户端 IP(CF/X-Forwarded-For); 前端未报的 v4/v6 用它补.
	HeaderClientIP string
}

func snapToHeaderFallback(snap *AfAttributionSnap) *userattributionreportdao.AttributionHeaderFallback {
	if snap == nil {
		return nil
	}
	return &userattributionreportdao.AttributionHeaderFallback{
		WebViewUserAgent: snap.WebViewUserAgent,
		AdvertisingId:    snap.AdvertisingId,
		MediaSource:      snap.MediaSource,
		Campaign:         snap.Campaign,
	}
}

// resolveWebUAMadidForAccept 优先当次请求 header(snap), 再 AF 内存/库.
func resolveWebUAMadidForAccept(snap *AfAttributionSnap, af *userentity.UserAttributionReport) (webUA, madid string) {
	if snap != nil {
		webUA = strings.TrimSpace(snap.WebViewUserAgent)
		madid = strings.TrimSpace(snap.AdvertisingId)
	}
	if af != nil {
		if webUA == "" {
			webUA = strings.TrimSpace(af.WebViewUserAgent)
		}
		if madid == "" {
			madid = strings.TrimSpace(af.AdvertisingId)
		}
	}
	return webUA, madid
}

// TryPostCompleteRegistrationAsync 未上报过且 type 非空时打 TJ.
// submitRegisterClientIps 调用; 首充/充值/充值超时在各自上报前也会同步再试一次.
// ipv4/ipv6 优先用已落库的前端值,空的一侧用 snap.HeaderClientIP(再没有则注册/登录 IP).
func TryPostCompleteRegistrationAsync(userId uint64, snap *AfAttributionSnap) {
	if userId == 0 {
		return
	}
	copied := snap
	xrpool.AddWithRecover(gctx.New(), func(ctx context.Context) {
		tryPostCompleteRegistration(ctx, userId, copied)
	})
}

// TryPostCompleteRegistrationOnAttributionAsync submitAttribution 等场景别名.
func TryPostCompleteRegistrationOnAttributionAsync(userId uint64, snap *AfAttributionSnap) {
	TryPostCompleteRegistrationAsync(userId, snap)
}

func tryPostCompleteRegistration(ctx context.Context, userId uint64, snap *AfAttributionSnap) {
	attr := userinfodao.GetUserRegisterUrlAttrRow(userId)
	if attr == nil || attr.AcceptReported {
		return
	}
	typ := strings.TrimSpace(attr.Type)
	if typ == "" {
		return
	}

	af := userattributionreportdao.ResolveLatestAttribution(userId, snapToHeaderFallback(snap))
	webUA, madid := resolveWebUAMadidForAccept(snap, af)

	ch := resolveAcceptCh(attr, af)
	if strings.TrimSpace(attr.Ch) == "" && ch != "" {
		attr.SetCh(ch)
		userinfodao.PublishUserRegisterUrlAttr(attr)
	}

	account := accountdao.GetAccountById(userId)
	registeredAt := attr.CreatedAt
	if registeredAt.IsZero() && account != nil {
		registeredAt = account.CreatedAt
	}
	clientIP := ""
	if snap != nil {
		clientIP = strings.TrimSpace(snap.HeaderClientIP)
	}
	if clientIP == "" {
		clientIP = FallbackClientIPFromUserLocation(userId, false)
	}
	deviceModel, deviceType, osVersion := "", "", ""
	if dev := userlogindevicedao.GetUserLoginDeviceFromDB(userId); dev != nil {
		deviceModel = strings.TrimSpace(dev.DeviceModel)
		deviceType = strings.TrimSpace(dev.DeviceType)
		osVersion = strings.TrimSpace(dev.OsVersion)
	}
	clientIP, ipv4, ipv6 := resolveAcceptClientIPs(attr, clientIP)
	acceptLanguage := strings.TrimSpace(attr.AcceptLanguage)

	ok := PostAccept(ctx, &AcceptPayload{
		Type:            typ,
		Ch:              ch,
		TjUserId:        strings.TrimSpace(attr.TjUserId),
		UserId:          strconv.FormatUint(userId, 10),
		ClientIPAddress: clientIP,
		ClientIPv4:      ipv4,
		ClientIPv6:      ipv6,
		EventID:         fmt.Sprintf("%d-%d", userId, registeredAt.Unix()),
		EventName:       EventNameCompleteRegistration,
		EventTime:       registeredAt.Unix(),
		Em:              ResolveHashedEmail(userId),
		Ph:              ResolveHashedPhone(userId),
		ActionSource:    DefaultActionSource,
		ClientUserAgent: webUA,
		Ua:              webUA,
		Madid:           madid,
		PhoneModel:      deviceModel,
		SystemVersion:   FormatTJSystemVersion(deviceType, osVersion),
		Country:         ResolveCountryForUser(userId, clientIP),
		AcceptLanguage:  acceptLanguage,
		AdInfo:          strings.TrimSpace(attr.AdInfo),
	})
	if ok {
		attr.SetAcceptReported(true)
		userinfodao.PublishUserRegisterUrlAttr(attr)
	}
}

func resolveAcceptCh(attr *userentity.UserRegisterUrlAttr, af *userentity.UserAttributionReport) string {
	if attr != nil {
		if ch := strings.TrimSpace(attr.Ch); ch != "" {
			return ch
		}
	}
	if af == nil {
		return ""
	}
	media := strings.TrimSpace(af.MediaSource)
	campaign := strings.TrimSpace(af.Campaign)
	if media == "" && campaign == "" {
		return ""
	}
	return media + campaign
}
