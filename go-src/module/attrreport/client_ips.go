package attrreport

import (
	"encoding/json"
	"net"
	"strings"
	"unicode/utf8"

	"xr-game-server/dao/userloginlocationdao"
	userentity "xr-game-server/entity/user"
)

// playInstallReferrerKeys Play Install Referrer SDK 成功结果必须同时带上的字段。
var playInstallReferrerKeys = []string{
	"installReferrer",
	"referrerClickTimestampSeconds",
	"installBeginTimestampSeconds",
	"referrerClickTimestampServerSeconds",
	"installBeginTimestampServerSeconds",
	"installVersion",
	"googlePlayInstantParam",
}

const maxReportedAdInfoRunes = 8000

// IsGooglePlayInstallAdInfo 判断本次上报的 adInfo 是不是 Play Install Referrer SDK 的成功结果。
// 只看这组字段是否都在，不看 utm_source。旁加载或没调到 SDK 时没有这组字段。
func IsGooglePlayInstallAdInfo(raw string) bool {
	s := strings.TrimSpace(raw)
	if s == "" || s[0] != '{' {
		return false
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal([]byte(s), &fields); err != nil {
		return false
	}
	for _, key := range playInstallReferrerKeys {
		if _, ok := fields[key]; !ok {
			return false
		}
	}
	return true
}

// NormalizeReportedAdInfo 清洗广告信息文本; 超长截断.
func NormalizeReportedAdInfo(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if utf8.RuneCountInString(s) <= maxReportedAdInfoRunes {
		return s
	}
	runes := []rune(s)
	return string(runes[:maxReportedAdInfoRunes])
}

// NormalizeReportedIPv4 校验并规范上报 IPv4; 无效返回空.
func NormalizeReportedIPv4(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if host, _, err := net.SplitHostPort(s); err == nil {
		s = host
	}
	ip := net.ParseIP(strings.Trim(s, "[]"))
	if ip == nil {
		return ""
	}
	v4 := ip.To4()
	if v4 == nil {
		return ""
	}
	return v4.String()
}

// NormalizeReportedIPv6 校验并规范上报 IPv6; 无效返回空.
func NormalizeReportedIPv6(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if host, _, err := net.SplitHostPort(s); err == nil {
		s = host
	}
	ip := net.ParseIP(strings.Trim(s, "[]"))
	if ip == nil || ip.To4() != nil {
		return ""
	}
	return ip.String()
}

// resolveAcceptClientIPs 前端已写入的 ipv4/ipv6 优先; 空的一侧用 fallback(当次请求头或登录/注册 IP)补.
func resolveAcceptClientIPs(attr *userentity.UserRegisterUrlAttr, fallbackClientIP string) (clientIP, ipv4, ipv6 string) {
	if attr != nil {
		ipv4 = strings.TrimSpace(attr.ClientIPv4)
		ipv6 = strings.TrimSpace(attr.ClientIPv6)
	}
	fb4, fb6 := SplitClientIPs(fallbackClientIP)
	if ipv4 == "" {
		ipv4 = fb4
	}
	if ipv6 == "" {
		ipv6 = fb6
	}
	switch {
	case ipv4 != "":
		clientIP = ipv4
	case ipv6 != "":
		clientIP = ipv6
	default:
		clientIP = strings.TrimSpace(fallbackClientIP)
	}
	return clientIP, ipv4, ipv6
}

// FallbackClientIPFromUserLocation 请求头 IP 入库后的回落: preferLoginIP=true 优先最近登录 IP(首充等).
func FallbackClientIPFromUserLocation(userId uint64, preferLoginIP bool) string {
	if userId == 0 {
		return ""
	}
	loc := userloginlocationdao.GetByUserId(userId)
	if loc == nil {
		return ""
	}
	loginIP := strings.TrimSpace(loc.IP)
	regIP := strings.TrimSpace(loc.RegisterIp)
	if preferLoginIP {
		if loginIP != "" {
			return loginIP
		}
		return regIP
	}
	if regIP != "" {
		return regIP
	}
	return loginIP
}
