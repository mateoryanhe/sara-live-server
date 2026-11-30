package attrreport

import (
	"net"
	"strings"

	userentity "xr-game-server/entity/user"
	"xr-game-server/dao/userloginlocationdao"
)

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

// resolveAcceptClientIPs 优先 user_register_url_attrs 中前端上报的 ipv4/ipv6; client_ip_address 同步优先.
func resolveAcceptClientIPs(attr *userentity.UserRegisterUrlAttr, fallbackClientIP string) (clientIP, ipv4, ipv6 string) {
	if attr != nil && attr.ClientIPsReported {
		ipv4 = strings.TrimSpace(attr.ClientIPv4)
		ipv6 = strings.TrimSpace(attr.ClientIPv6)
		switch {
		case ipv4 != "":
			clientIP = ipv4
		case ipv6 != "":
			clientIP = ipv6
		}
		if clientIP != "" {
			return clientIP, ipv4, ipv6
		}
	}
	clientIP = strings.TrimSpace(fallbackClientIP)
	ipv4, ipv6 = SplitClientIPs(clientIP)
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