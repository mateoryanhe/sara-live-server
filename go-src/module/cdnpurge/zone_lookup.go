package cdnpurge

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

type zoneLookupCache struct {
	sync.RWMutex
	entries map[string]zoneLookupEntry
}

type zoneLookupEntry struct {
	zoneID string
	at     time.Time
}

var zoneByHostCache zoneLookupCache

const zoneLookupTTL = 10 * time.Minute

type cloudflareZonesListResponse struct {
	Success  bool                   `json:"success"`
	Errors   []cloudflareAPIMessage `json:"errors"`
	Messages []cloudflareAPIMessage `json:"messages"`
	Result   []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"result"`
}

// resolveZoneIDForHost 用 Token 按域名查询 Cloudflare Zone ID；fixedZoneID 非空时直接返回(兼容旧配置).
func resolveZoneIDForHost(ctx context.Context, apiToken, host, fixedZoneID string) (string, error) {
	fixedZoneID = strings.TrimSpace(fixedZoneID)
	if fixedZoneID != "" {
		return fixedZoneID, nil
	}
	host = normalizeLookupHost(host)
	if host == "" {
		return "", fmt.Errorf("empty host for zone lookup")
	}
	if zoneID := zoneByHostCache.get(host); zoneID != "" {
		return zoneID, nil
	}
	zoneID, err := fetchZoneIDByHost(ctx, apiToken, host)
	if err != nil {
		return "", err
	}
	zoneByHostCache.set(host, zoneID)
	return zoneID, nil
}

func normalizeLookupHost(host string) string {
	host = strings.TrimSpace(strings.ToLower(host))
	host = strings.TrimPrefix(host, "https://")
	host = strings.TrimPrefix(host, "http://")
	if idx := strings.Index(host, "/"); idx >= 0 {
		host = host[:idx]
	}
	if idx := strings.Index(host, ":"); idx >= 0 {
		host = host[:idx]
	}
	return host
}

func hostFromPurgePrefix(prefix string) string {
	prefix = strings.TrimSpace(prefix)
	if prefix == "" {
		return ""
	}
	if idx := strings.Index(prefix, "/"); idx >= 0 {
		return prefix[:idx]
	}
	return prefix
}

func fetchZoneIDByHost(ctx context.Context, apiToken, host string) (string, error) {
	apiToken = strings.TrimSpace(apiToken)
	if apiToken == "" {
		return "", fmt.Errorf("api token not configured")
	}
	q := url.Values{}
	q.Set("name", host)
	q.Set("status", "active")
	reqURL := cloudflareAPIBase + "/zones?" + q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+apiToken)
	client := &http.Client{Timeout: 25 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var parsed cloudflareZonesListResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return "", fmt.Errorf("invalid cloudflare response: %w", err)
	}
	if !parsed.Success {
		return "", formatZoneListErrors(parsed, "list zones failed")
	}
	for _, z := range parsed.Result {
		if strings.EqualFold(strings.TrimSpace(z.Name), host) && strings.TrimSpace(z.ID) != "" {
			return strings.TrimSpace(z.ID), nil
		}
	}
	if len(parsed.Result) == 1 && strings.TrimSpace(parsed.Result[0].ID) != "" {
		return strings.TrimSpace(parsed.Result[0].ID), nil
	}
	return "", fmt.Errorf("no cloudflare zone found for host %s", host)
}

func formatZoneListErrors(res cloudflareZonesListResponse, fallback string) error {
	if len(res.Errors) > 0 {
		parts := make([]string, 0, len(res.Errors))
		for _, e := range res.Errors {
			if e.Message != "" {
				parts = append(parts, e.Message)
			}
		}
		if len(parts) > 0 {
			return fmt.Errorf("%s: %s", fallback, strings.Join(parts, "; "))
		}
	}
	return fmt.Errorf(fallback)
}

func (c *zoneLookupCache) get(host string) string {
	c.RLock()
	defer c.RUnlock()
	if c.entries == nil {
		return ""
	}
	e, ok := c.entries[host]
	if !ok || time.Since(e.at) > zoneLookupTTL {
		return ""
	}
	return e.zoneID
}

func (c *zoneLookupCache) set(host, zoneID string) {
	c.Lock()
	defer c.Unlock()
	if c.entries == nil {
		c.entries = make(map[string]zoneLookupEntry)
	}
	c.entries[host] = zoneLookupEntry{zoneID: zoneID, at: time.Now()}
}

func invalidateZoneLookupCache() {
	zoneByHostCache.Lock()
	defer zoneByHostCache.Unlock()
	zoneByHostCache.entries = nil
}