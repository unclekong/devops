package provider

import (
	"fmt"
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/model/ops"
)

// MockAdapter 演示数据适配器：在未接入真实云凭据时返回可用的模拟数据
type MockAdapter struct {
	provider string
}

func (m *MockAdapter) Name() string { return m.provider }

func (m *MockAdapter) TestConnection(account ops.CloudAccount) error { return nil }

func (m *MockAdapter) SyncResources(account ops.CloudAccount) ([]SyncedResource, error) {
	return nil, nil
}

func (m *MockAdapter) ListZones(account ops.CloudAccount) ([]DNSZone, error) {
	zone := account.Name
	if zone == "" {
		zone = "example.com"
	}
	return []DNSZone{{ID: "mock-zone-1", Name: zone, Status: "active"}}, nil
}

func (m *MockAdapter) ListDNSRecords(account ops.CloudAccount, zone string) ([]DNSRecord, error) {
	if zone == "" {
		zone = "example.com"
	}
	return []DNSRecord{
		{ID: fmt.Sprintf("mock-%d-1", time.Now().UnixNano()), Name: zone, Type: "A", Content: "192.0.2.10", TTL: 300, Proxied: true},
		{ID: fmt.Sprintf("mock-%d-2", time.Now().UnixNano()), Name: "www." + zone, Type: "CNAME", Content: zone, TTL: 600, Proxied: true},
		{ID: fmt.Sprintf("mock-%d-3", time.Now().UnixNano()), Name: "api." + zone, Type: "A", Content: "192.0.2.11", TTL: 120, Proxied: false},
	}, nil
}

func (m *MockAdapter) PurgeCache(account ops.CloudAccount, zone string, urls []string, everything bool) (string, error) {
	if everything {
		return fmt.Sprintf("%s(%s) 已提交全站缓存刷新（模拟）", m.provider, zone), nil
	}
	return fmt.Sprintf("%s(%s) 已提交 %d 个 URL 的缓存刷新（模拟）", m.provider, zone, len(urls)), nil
}
