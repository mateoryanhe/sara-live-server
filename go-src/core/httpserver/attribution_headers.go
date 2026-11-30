package httpserver

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
)

const (
	WebViewUserAgentHeader = "X-WebView-User-Agent"
	AdvertisingIdHeader    = "X-Madid"
)

// GetWebViewUserAgentFromContext 读取 App 上报的 WebView User-Agent 请求头。
func GetWebViewUserAgentFromContext(ctx context.Context) string {
	r := g.RequestFromCtx(ctx)
	if r == nil {
		return ""
	}
	if v := strings.TrimSpace(r.GetHeader(WebViewUserAgentHeader, "")); v != "" {
		return v
	}
	// 兼容客户端 X-Webview-User-Agent 拼写
	return strings.TrimSpace(r.GetHeader("X-Webview-User-Agent", ""))
}

// GetAdvertisingIdFromContext 读取广告 ID（GAID/IDFA 等）请求头 X-Madid。
func GetAdvertisingIdFromContext(ctx context.Context) string {
	r := g.RequestFromCtx(ctx)
	if r == nil {
		return ""
	}
	return strings.TrimSpace(r.GetHeader(AdvertisingIdHeader, ""))
}