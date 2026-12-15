package cdnpurge

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const cloudflareAPIBase = "https://api.cloudflare.com/client/v4"

type cloudflareAPIMessage struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type cloudflareResponse struct {
	Success  bool                   `json:"success"`
	Errors   []cloudflareAPIMessage `json:"errors"`
	Messages []cloudflareAPIMessage `json:"messages"`
}

func verifyToken(ctx context.Context, apiToken string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, cloudflareAPIBase+"/user/tokens/verify", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(apiToken))
	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var parsed cloudflareResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return fmt.Errorf("invalid cloudflare response: %w", err)
	}
	if !parsed.Success {
		return formatCloudflareErrors(parsed, "verify token failed")
	}
	return nil
}

func purgePrefixes(ctx context.Context, zoneID, apiToken string, prefixes []string) error {
	zoneID = strings.TrimSpace(zoneID)
	if zoneID == "" {
		return fmt.Errorf("zone id is empty")
	}
	clean := make([]string, 0, len(prefixes))
	for _, p := range prefixes {
		p = strings.TrimSpace(p)
		if p != "" {
			clean = append(clean, p)
		}
	}
	if len(clean) == 0 {
		return fmt.Errorf("no purge prefixes")
	}
	payload, err := json.Marshal(map[string]any{"prefixes": clean})
	if err != nil {
		return err
	}
	url := fmt.Sprintf("%s/zones/%s/purge_cache", cloudflareAPIBase, zoneID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(apiToken))
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 45 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var parsed cloudflareResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return fmt.Errorf("invalid cloudflare response: %w", err)
	}
	if !parsed.Success {
		return formatCloudflareErrors(parsed, "purge cache failed")
	}
	return nil
}

func formatCloudflareErrors(res cloudflareResponse, fallback string) error {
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