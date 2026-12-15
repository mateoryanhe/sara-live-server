package cdnpurge

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	corecfg "xr-game-server/core/cfg"
	"xr-game-server/dao/cfgdao"
)

const (
	PurgeStatusOK      = "ok"
	PurgeStatusSkipped = "skipped"
	PurgeStatusFailed  = "failed"
)

// Result 官网部署后 CDN 清除结果(不影响部署成功与否).
type Result struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

var purgeCfgCache struct {
	sync.RWMutex
	at  time.Time
	row *purgeCfgSnapshot
}

type purgeCfgSnapshot struct {
	enabled  bool
	zoneID   string
	apiToken string
}

func loadPurgeCfgSnapshot() *purgeCfgSnapshot {
	purgeCfgCache.RLock()
	if purgeCfgCache.row != nil && time.Since(purgeCfgCache.at) < 30*time.Second {
		snap := purgeCfgCache.row
		purgeCfgCache.RUnlock()
		return snap
	}
	purgeCfgCache.RUnlock()

	purgeCfgCache.Lock()
	defer purgeCfgCache.Unlock()
	if purgeCfgCache.row != nil && time.Since(purgeCfgCache.at) < 30*time.Second {
		return purgeCfgCache.row
	}
	row := cfgdao.LoadCloudflareCachePurgeCfg()
	snap := &purgeCfgSnapshot{}
	if row != nil {
		snap.enabled = row.Enabled == 1
		snap.zoneID = strings.TrimSpace(row.ZoneID)
		snap.apiToken = strings.TrimSpace(row.ApiToken)
	}
	purgeCfgCache.row = snap
	purgeCfgCache.at = time.Now()
	return snap
}

func InvalidatePurgeCfgCache() {
	purgeCfgCache.Lock()
	defer purgeCfgCache.Unlock()
	purgeCfgCache.row = nil
	purgeCfgCache.at = time.Time{}
	invalidateZoneLookupCache()
}

// TryPurgeStaticURLPrefix 按静态站点 urlPrefix 清除 Cloudflare 缓存前缀.
func TryPurgeStaticURLPrefix(ctx context.Context, urlPrefix string) Result {
	snap := loadPurgeCfgSnapshot()
	if snap == nil || !snap.enabled {
		return Result{Status: PurgeStatusSkipped, Message: "cdn purge disabled"}
	}
	if snap.apiToken == "" {
		return Result{Status: PurgeStatusSkipped, Message: "api token not configured"}
	}
	hosts := corecfg.SplitDomains(corecfg.GetStaticSiteDomains(urlPrefix))
	if len(hosts) == 0 {
		return Result{Status: PurgeStatusSkipped, Message: "static site domain not configured"}
	}
	prefixes := make([]string, 0, len(hosts))
	for _, host := range hosts {
		host = strings.TrimSpace(host)
		if host == "" {
			continue
		}
		prefixes = append(prefixes, buildCloudflarePrefix(host, urlPrefix))
	}
	if len(prefixes) == 0 {
		return Result{Status: PurgeStatusSkipped, Message: "no purge prefix"}
	}
	if ctx == nil {
		ctx = context.Background()
	}
	zonePrefixes := make(map[string][]string)
	for _, prefix := range prefixes {
		host := hostFromPurgePrefix(prefix)
		zoneID, err := resolveZoneIDForHost(ctx, snap.apiToken, host, snap.zoneID)
		if err != nil {
			g.Log().Warningf(ctx, "cdn purge zone lookup host=%s err=%v", host, err)
			return Result{Status: PurgeStatusFailed, Message: err.Error()}
		}
		zonePrefixes[zoneID] = append(zonePrefixes[zoneID], prefix)
	}
	for zoneID, pfx := range zonePrefixes {
		if err := purgePrefixes(ctx, zoneID, snap.apiToken, pfx); err != nil {
			g.Log().Warningf(ctx, "cdn purge failed zone=%s prefixes=%v err=%v", zoneID, pfx, err)
			return Result{Status: PurgeStatusFailed, Message: err.Error()}
		}
	}
	return Result{Status: PurgeStatusOK, Message: strings.Join(prefixes, ", ")}
}

func buildCloudflarePrefix(host, urlPrefix string) string {
	host = strings.TrimSpace(host)
	path := strings.Trim(strings.TrimSpace(urlPrefix), "/")
	if path == "" {
		return host
	}
	return host + "/" + path
}

// VerifyConfiguredToken 使用库中 Token 调用 Cloudflare verify API.
func VerifyConfiguredToken(ctx context.Context) error {
	snap := loadPurgeCfgSnapshot()
	if snap == nil || snap.apiToken == "" {
		return fmt.Errorf("api token not configured")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	return verifyToken(ctx, snap.apiToken)
}