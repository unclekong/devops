package provider

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/model/ops"
)

// CloudflareAdapter Cloudflare 真实接口适配器（使用 API Token）
type CloudflareAdapter struct{}

const defaultCloudflareAPI = "https://api.cloudflare.com/client/v4"

func (c *CloudflareAdapter) Name() string { return "cloudflare" }

func (c *CloudflareAdapter) baseURL(account ops.CloudAccount) string {
	if strings.TrimSpace(account.Endpoint) != "" {
		return strings.TrimRight(account.Endpoint, "/")
	}
	return defaultCloudflareAPI
}

type cfError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type cfEnvelope struct {
	Success bool            `json:"success"`
	Errors  []cfError       `json:"errors"`
	Result  json.RawMessage `json:"result"`
}

func (c *CloudflareAdapter) do(account ops.CloudAccount, method, path string, payload any) (json.RawMessage, error) {
	token := strings.TrimSpace(account.AccessKey)
	if token == "" {
		return nil, ErrNotConfigured
	}
	var body io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			return nil, err
		}
		body = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, c.baseURL(account)+path, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	var env cfEnvelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, fmt.Errorf("Cloudflare 返回内容解析失败: %s", string(raw))
	}
	if !env.Success {
		msgs := make([]string, 0, len(env.Errors))
		for _, e := range env.Errors {
			msgs = append(msgs, fmt.Sprintf("[%d] %s", e.Code, e.Message))
		}
		if len(msgs) == 0 {
			msgs = append(msgs, fmt.Sprintf("HTTP %d", resp.StatusCode))
		}
		return nil, fmt.Errorf("Cloudflare API 调用失败: %s", strings.Join(msgs, "; "))
	}
	return env.Result, nil
}

func (c *CloudflareAdapter) TestConnection(account ops.CloudAccount) error {
	_, err := c.do(account, http.MethodGet, "/zones?per_page=1", nil)
	return err
}

func (c *CloudflareAdapter) SyncResources(account ops.CloudAccount) ([]SyncedResource, error) {
	zones, err := c.ListZones(account)
	if err != nil {
		return nil, err
	}
	result := make([]SyncedResource, 0, len(zones))
	for _, z := range zones {
		result = append(result, SyncedResource{
			Name:       z.Name,
			Type:       "domain",
			Region:     account.Region,
			Status:     z.Status,
			InstanceID: z.ID,
			Address:    z.Name,
			Spec:       "Cloudflare Zone",
		})
	}
	return result, nil
}

func (c *CloudflareAdapter) ListZones(account ops.CloudAccount) ([]DNSZone, error) {
	raw, err := c.do(account, http.MethodGet, "/zones?per_page=50", nil)
	if err != nil {
		return nil, err
	}
	var zones []DNSZone
	if err := json.Unmarshal(raw, &zones); err != nil {
		return nil, err
	}
	return zones, nil
}

func (c *CloudflareAdapter) zoneID(account ops.CloudAccount, zone string) (string, error) {
	zones, err := c.ListZones(account)
	if err != nil {
		return "", err
	}
	for _, z := range zones {
		if strings.EqualFold(z.Name, zone) || z.ID == zone {
			return z.ID, nil
		}
	}
	return "", fmt.Errorf("未找到域名 %s 对应的 Cloudflare Zone", zone)
}

func (c *CloudflareAdapter) ListDNSRecords(account ops.CloudAccount, zone string) ([]DNSRecord, error) {
	id, err := c.zoneID(account, zone)
	if err != nil {
		return nil, err
	}
	raw, err := c.do(account, http.MethodGet, fmt.Sprintf("/zones/%s/dns_records?per_page=100", url.PathEscape(id)), nil)
	if err != nil {
		return nil, err
	}
	var records []DNSRecord
	if err := json.Unmarshal(raw, &records); err != nil {
		return nil, err
	}
	return records, nil
}

func (c *CloudflareAdapter) PurgeCache(account ops.CloudAccount, zone string, urls []string, everything bool) (string, error) {
	id, err := c.zoneID(account, zone)
	if err != nil {
		return "", err
	}
	payload := map[string]any{}
	if everything {
		payload["purge_everything"] = true
	} else {
		if len(urls) == 0 {
			return "", fmt.Errorf("请至少提供一个需要刷新的 URL，或选择全站刷新")
		}
		payload["files"] = urls
	}
	if _, err := c.do(account, http.MethodPost, fmt.Sprintf("/zones/%s/purge_cache", url.PathEscape(id)), payload); err != nil {
		return "", err
	}
	if everything {
		return fmt.Sprintf("Cloudflare(%s) 全站缓存刷新已提交", zone), nil
	}
	return fmt.Sprintf("Cloudflare(%s) 已提交 %d 个 URL 的缓存刷新", zone, len(urls)), nil
}
