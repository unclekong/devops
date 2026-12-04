package provider

import (
	"errors"

	"github.com/flipped-aurora/gin-vue-admin/server/model/ops"
)

// DNSZone 云解析 Zone
type DNSZone struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"`
}

// DNSRecord 云解析记录
type DNSRecord struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Type    string `json:"type"`
	Content string `json:"content"`
	TTL     int    `json:"ttl"`
	Proxied bool   `json:"proxied"`
}

// SyncedResource 从云平台同步回来的资源
type SyncedResource struct {
	Name        string  `json:"name"`
	Type        string  `json:"type"`
	Region      string  `json:"region"`
	Status      string  `json:"status"`
	InstanceID  string  `json:"instanceId"`
	Address     string  `json:"address"`
	Spec        string  `json:"spec"`
	MonthlyCost float64 `json:"monthlyCost"`
}

// Adapter 云厂商适配器接口
type Adapter interface {
	Name() string
	TestConnection(account ops.CloudAccount) error
	SyncResources(account ops.CloudAccount) ([]SyncedResource, error)
	ListZones(account ops.CloudAccount) ([]DNSZone, error)
	ListDNSRecords(account ops.CloudAccount, zone string) ([]DNSRecord, error)
	PurgeCache(account ops.CloudAccount, zone string, urls []string, everything bool) (string, error)
}

var (
	adapters = map[string]Adapter{
		"cloudflare": &CloudflareAdapter{},
		"aliyun":     &MockAdapter{provider: "aliyun"},
		"aws":        &MockAdapter{provider: "aws"},
		"tencent":    &MockAdapter{provider: "tencent"},
		"huawei":     &MockAdapter{provider: "huawei"},
	}
)

// Get 获取云厂商适配器，未实现真实对接的厂商会回退到 Mock 实现
func Get(name string) Adapter {
	if a, ok := adapters[name]; ok {
		return a
	}
	return &MockAdapter{provider: name}
}

// ErrNotConfigured 云账号缺少必要凭据
var ErrNotConfigured = errors.New("云账号未配置访问凭据")
