package ops

import (
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
)

// Department 事业部（成本归属）
type Department struct {
	global.GVA_MODEL
	Name          string  `json:"name" gorm:"size:128;comment:事业部名称"`
	Code          string  `json:"code" gorm:"size:64;uniqueIndex;comment:事业部编码"`
	Manager       string  `json:"manager" gorm:"size:64;comment:负责人"`
	MonthlyBudget float64 `json:"monthlyBudget" gorm:"comment:月度预算"`
	Description   string  `json:"description" gorm:"size:512;comment:描述"`
}

func (Department) TableName() string { return "ops_departments" }

// CloudAccount 云平台账号（阿里云/AWS/Cloudflare 等）
type CloudAccount struct {
	global.GVA_MODEL
	Provider    string     `json:"provider" gorm:"size:32;index;comment:云厂商"`
	Name        string     `json:"name" gorm:"size:128;comment:账号名称"`
	AccountID   string     `json:"accountId" gorm:"size:128;comment:账号ID"`
	AccessKey   string     `json:"accessKey" gorm:"size:256;comment:AccessKey/API Token"`
	SecretKey   string     `json:"-" gorm:"size:256;comment:SecretKey"`
	Region      string     `json:"region" gorm:"size:64;comment:默认地域"`
	Endpoint    string     `json:"endpoint" gorm:"size:256;comment:接口地址"`
	Enabled     bool       `json:"enabled" gorm:"default:true;comment:是否启用"`
	Status      string     `json:"status" gorm:"size:32;default:unknown;comment:连接状态"`
	LastSyncAt  *time.Time `json:"lastSyncAt" gorm:"comment:最后同步时间"`
	Description string     `json:"description" gorm:"size:512;comment:备注"`
}

func (CloudAccount) TableName() string { return "ops_cloud_accounts" }

// Resource 统一资源模型，覆盖云服务器、域名、证书、DNS、数据库、存储等
type Resource struct {
	global.GVA_MODEL
	Name           string     `json:"name" gorm:"size:128;index;comment:资源名称"`
	Provider       string     `json:"provider" gorm:"size:32;index;comment:云厂商"`
	Type           string     `json:"type" gorm:"size:32;index;comment:资源类型"`
	Region         string     `json:"region" gorm:"size:64;comment:地域"`
	RegionType     string     `json:"regionType" gorm:"size:32;index;comment:区域类型(国内/海外)"`
	Status         string     `json:"status" gorm:"size:32;index;comment:状态"`
	DepartmentID   uint       `json:"departmentId" gorm:"index;comment:所属事业部ID"`
	Department     string     `json:"department" gorm:"size:128;comment:所属事业部"`
	Owner          string     `json:"owner" gorm:"size:64;comment:负责人"`
	InstanceID     string     `json:"instanceId" gorm:"size:128;comment:实例ID"`
	CertID         string     `json:"certId" gorm:"size:128;index;comment:证书ID"`
	Hostname       string     `json:"hostname" gorm:"size:128;index;comment:主机名"`
	PublicIP       string     `json:"publicIp" gorm:"size:64;index;comment:公网IP"`
	PrivateIP      string     `json:"privateIp" gorm:"size:64;index;comment:私网IP"`
	Address        string     `json:"address" gorm:"size:256;comment:地址/域名/IP"`
	AccountSubject string     `json:"accountSubject" gorm:"size:128;index;comment:账号主体"`
	AccountName    string     `json:"accountName" gorm:"size:128;index;comment:平台账号"`
	Spec           string     `json:"spec" gorm:"size:256;comment:规格"`
	Tags           string     `json:"tags" gorm:"type:text;comment:标签(JSON)"`
	MonthlyCost    float64    `json:"monthlyCost" gorm:"comment:月度成本"`
	Currency       string     `json:"currency" gorm:"size:8;default:CNY;comment:币种"`
	ExpireAt       *time.Time `json:"expireAt" gorm:"comment:到期时间"`
	AutoRenew      bool       `json:"autoRenew" gorm:"comment:是否自动续费"`
	Extra          string     `json:"extra" gorm:"type:text;comment:扩展信息(JSON)"`
	Remark         string     `json:"remark" gorm:"size:512;comment:备注"`
}

func (Resource) TableName() string { return "ops_resources" }

// DNSRecord 域名解析记录
type DNSRecord struct {
	global.GVA_MODEL
	ResourceID     uint   `json:"resourceId" gorm:"index;comment:所属域名资源ID"`
	Provider       string `json:"provider" gorm:"size:32;index;comment:云厂商"`
	AccountName    string `json:"accountName" gorm:"size:128;index;comment:平台账号"`
	AccountSubject string `json:"accountSubject" gorm:"size:128;comment:账号主体"`
	ZoneName       string `json:"zoneName" gorm:"size:255;index;comment:主域名"`
	Name           string `json:"name" gorm:"size:255;comment:主机记录"`
	Type           string `json:"type" gorm:"size:16;comment:记录类型"`
	Content        string `json:"content" gorm:"size:1024;comment:记录值"`
	TTL            int    `json:"ttl" gorm:"comment:TTL"`
	Proxied        bool   `json:"proxied" gorm:"comment:是否开启代理"`
	Status         string `json:"status" gorm:"size:32;comment:状态"`
	Remark         string `json:"remark" gorm:"size:512;comment:备注"`
}

func (DNSRecord) TableName() string { return "ops_dns_records" }
