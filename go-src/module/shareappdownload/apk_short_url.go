package shareappdownload

import (
	"net/url"
	"strings"

	"xr-game-server/core/cfg"
	"xr-game-server/dao/cfgdao"
	"xr-game-server/dto/officialsitedeploydto"
)

// ApkShortPath 分享短链路径: GET 后 302 到官网 assets 下当前最大 APK.
const ApkShortPath = "/dl"

// InviteCodeLinePrefix 分享内容中邀请码行的标题前缀.
const InviteCodeLinePrefix = "Invite Code: "

// PreviewInviteCodePlaceholder CMS 预览用的示例邀请码.
const PreviewInviteCodePlaceholder = "YOUR_INVITE_CODE"

// GetApkShortUrl 默认官网短链(有 APK 时才返回).
func GetApkShortUrl() string {
	return GetApkShortUrlForPackage("")
}

// GetApkShortUrlForPackage 按包名官网域名 /dl; 无包名 APK 时回落默认官网.
func GetApkShortUrlForPackage(packageName string) string {
	if GetDownloadUrlForPackage(packageName) == "" {
		return ""
	}
	domain := resolveApkShortLinkDomain(packageName)
	if domain == "" {
		return ""
	}
	return (&url.URL{
		Scheme: "https",
		Host:   domain,
		Path:   ApkShortPath,
	}).String()
}

func resolveApkShortLinkDomain(packageName string) string {
	pkg := strings.TrimSpace(packageName)
	if pkg != "" {
		if row := cfgdao.GetAppPkgOfficialSiteDeployCfg(pkg); row != nil {
			if d := strings.TrimSpace(row.Domain); d != "" {
				return d
			}
		}
		if d := strings.TrimSpace(cfg.GetStaticSiteDomain(appPkgOfficialURLPrefix(pkg))); d != "" {
			return d
		}
	}
	return strings.TrimSpace(cfg.GetStaticSiteDomain(officialsitedeploydto.OfficialSiteStaticPrefix))
}

// FormatInviteCodeLine 邀请码行(带标题,方便识别).
func FormatInviteCodeLine(inviteCode string) string {
	inviteCode = strings.TrimSpace(inviteCode)
	if inviteCode == "" {
		return ""
	}
	return InviteCodeLinePrefix + inviteCode
}

// BuildAppShareCode 回落默认包名配置.
func BuildAppShareCode(inviteCode string) string {
	return BuildAppShareCodeForPackage("", inviteCode)
}

// BuildAppShareCodeForPackage App getUserInfo.shareCode(按包名文案与短链).
func BuildAppShareCodeForPackage(packageName, inviteCode string) string {
	inviteCode = strings.TrimSpace(inviteCode)
	text := strings.TrimSpace(GetShareTextForPackage(packageName))
	text = strings.ReplaceAll(text, "{inviteCode}", "")
	text = strings.ReplaceAll(text, "{downloadUrl}", "")
	text = strings.TrimSpace(text)

	parts := make([]string, 0, 3)
	if text != "" {
		parts = append(parts, strings.TrimRight(text, "\r\n"))
	}
	if line := FormatInviteCodeLine(inviteCode); line != "" {
		parts = append(parts, line)
	}
	if shortURL := GetApkShortUrlForPackage(packageName); shortURL != "" {
		parts = append(parts, shortURL)
	}
	return strings.Join(parts, "\n")
}

// BuildPreviewShareCode CMS 默认行预览.
func BuildPreviewShareCode() string {
	return BuildPreviewShareCodeForPackage("")
}

// BuildPreviewShareCodeForPackage CMS 按包名预览.
func BuildPreviewShareCodeForPackage(packageName string) string {
	return BuildAppShareCodeForPackage(packageName, PreviewInviteCodePlaceholder)
}
