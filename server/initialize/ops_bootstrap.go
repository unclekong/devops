package initialize

import (
	"errors"
	"fmt"
	"math"
	"net"
	"strings"
	"sync"
	"time"

	adapter "github.com/casbin/gorm-adapter/v3"
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	opsmodel "github.com/flipped-aurora/gin-vue-admin/server/model/ops"
	sysmodel "github.com/flipped-aurora/gin-vue-admin/server/model/system"
	opsservice "github.com/flipped-aurora/gin-vue-admin/server/service/ops"
	"github.com/flipped-aurora/gin-vue-admin/server/utils"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

var opsBootstrapOnce sync.Once

// BootstrapOps 运维平台初始化：角色、菜单、权限与演示数据
func BootstrapOps() {
	opsBootstrapOnce.Do(func() {
		db := global.GVA_DB
		if db == nil {
			return
		}
		if err := seedAuthorities(db); err != nil {
			global.GVA_LOG.Error("初始化运维角色失败: " + err.Error())
			return
		}
		if err := seedMenus(db); err != nil {
			global.GVA_LOG.Error("初始化运维菜单失败: " + err.Error())
			return
		}
		if err := seedPolicies(db); err != nil {
			global.GVA_LOG.Error("初始化运维权限策略失败: " + err.Error())
			return
		}
		if global.GVA_CONFIG.Ops.SeedDemo {
			if err := seedDemoData(db); err != nil {
				global.GVA_LOG.Error("初始化运维演示数据失败: " + err.Error())
			}
			if err := backfillResourceFields(db); err != nil {
				global.GVA_LOG.Error("回填资源扩展字段失败: " + err.Error())
			}
		}
		go startMetricCollector()
	})
}

func seedAuthorities(db *gorm.DB) error {
	roles := []sysmodel.SysAuthority{
		{AuthorityId: 888, AuthorityName: "超级管理员", ParentId: utils.Pointer[uint](0), DefaultRouter: "opsDashboard"},
		{AuthorityId: 2001, AuthorityName: "运维管理员", ParentId: utils.Pointer[uint](0), DefaultRouter: "opsDashboard"},
		{AuthorityId: 2002, AuthorityName: "研发工程师", ParentId: utils.Pointer[uint](0), DefaultRouter: "opsDashboard"},
		{AuthorityId: 2003, AuthorityName: "财务管理员", ParentId: utils.Pointer[uint](0), DefaultRouter: "opsCost"},
		{AuthorityId: 2004, AuthorityName: "只读观察者", ParentId: utils.Pointer[uint](0), DefaultRouter: "opsDashboard"},
	}
	for i := range roles {
		var existed sysmodel.SysAuthority
		err := db.Where("authority_id = ?", roles[i].AuthorityId).First(&existed).Error
		if err == nil {
			continue
		}
		if err := db.Create(&roles[i]).Error; err != nil {
			return err
		}
	}

	adminUsername := strings.TrimSpace(global.GVA_CONFIG.Ops.AdminUsername)
	if adminUsername == "" {
		adminUsername = "admin"
	}
	adminPassword := global.GVA_CONFIG.Ops.AdminPassword
	if adminPassword == "" {
		if !global.GVA_CONFIG.Ops.SeedDemo {
			global.GVA_LOG.Warn("未配置 ops.admin-password，跳过默认管理员创建")
			return nil
		}
		adminPassword = "123456"
	}
	var admin sysmodel.SysUser
	err := db.Where("username = ?", adminUsername).First(&admin).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		admin = sysmodel.SysUser{
			UUID: uuid.New(), Username: adminUsername, Password: utils.BcryptHash(adminPassword),
			NickName: "平台管理员", AuthorityId: 888, Enable: 1,
			Email: "admin@ops.local", Phone: "13800000000",
		}
		if err := db.Create(&admin).Error; err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	return nil
}

type menuSeed struct {
	Name      string
	Parent    string
	Path      string
	Title     string
	Icon      string
	Component string
	Sort      int
}

var opsMenus = []menuSeed{
	{Name: "opsDashboard", Path: "opsDashboard", Title: "Dashboard", Icon: "odometer", Component: "view/ops/dashboard/index.vue", Sort: 1},
	{Name: "opsResource", Path: "opsResource", Title: "资源管理", Icon: "cloudy", Component: "view/routerHolder.vue", Sort: 2},
	{Name: "opsCloudServer", Parent: "opsResource", Path: "cloudServer", Title: "云服务器", Icon: "cpu", Component: "view/ops/resource/server.vue", Sort: 21},
	{Name: "opsDomain", Parent: "opsResource", Path: "domain", Title: "域名", Icon: "link", Component: "view/ops/resource/domain.vue", Sort: 22},
	{Name: "opsCertificate", Parent: "opsResource", Path: "certificate", Title: "证书", Icon: "postcard", Component: "view/ops/resource/certificate.vue", Sort: 23},
	{Name: "opsDNS", Parent: "opsResource", Path: "dns", Title: "DNS记录", Icon: "guide", Component: "view/ops/resource/dns.vue", Sort: 24},
	{Name: "opsMonitor", Path: "opsMonitor", Title: "资源监控", Icon: "monitor", Component: "view/ops/monitor/index.vue", Sort: 3},
	{Name: "opsCost", Path: "opsCost", Title: "成本管理", Icon: "money", Component: "view/ops/cost/index.vue", Sort: 4},
	{Name: "opsToolbox", Path: "opsToolbox", Title: "工具箱", Icon: "tools", Component: "view/ops/toolbox/index.vue", Sort: 5},
	{Name: "opsData", Path: "opsData", Title: "数据管理", Icon: "document", Component: "view/ops/data/index.vue", Sort: 6},
}

var adminMenus = []menuSeed{
	{Name: "authority", Path: "authority", Title: "角色管理", Icon: "avatar", Component: "view/superAdmin/authority/authority.vue", Sort: 91},
	{Name: "menu", Path: "menu", Title: "菜单管理", Icon: "tickets", Component: "view/superAdmin/menu/menu.vue", Sort: 92},
	{Name: "user", Path: "user", Title: "用户管理", Icon: "coordinate", Component: "view/superAdmin/user/user.vue", Sort: 93},
}

func seedMenus(db *gorm.DB) error {
	all := append(append([]menuSeed{}, opsMenus...), adminMenus...)
	idMap := map[string]uint{}
	for _, m := range all {
		parentID := uint(0)
		menuLevel := uint(0)
		if m.Parent != "" {
			parentID = idMap[m.Parent]
			menuLevel = 1
		}
		var existed sysmodel.SysBaseMenu
		err := db.Where("name = ?", m.Name).First(&existed).Error
		if err == nil {
			updates := map[string]any{
				"parent_id":  parentID,
				"menu_level": menuLevel,
				"path":       m.Path,
				"component":  m.Component,
				"sort":       m.Sort,
				"title":      m.Title,
				"icon":       m.Icon,
				"hidden":     false,
			}
			if err := db.Model(&existed).Updates(updates).Error; err != nil {
				return err
			}
			idMap[m.Name] = existed.ID
			continue
		}
		menu := sysmodel.SysBaseMenu{
			MenuLevel: menuLevel, ParentId: parentID, Path: m.Path, Name: m.Name, Hidden: false,
			Component: m.Component, Sort: m.Sort,
			Meta: sysmodel.Meta{Title: m.Title, Icon: m.Icon, KeepAlive: false},
		}
		if err := db.Create(&menu).Error; err != nil {
			return err
		}
		idMap[m.Name] = menu.ID
	}

	assign := map[uint][]string{
		888:  {"opsDashboard", "opsResource", "opsCloudServer", "opsDomain", "opsCertificate", "opsDNS", "opsMonitor", "opsCost", "opsToolbox", "opsData", "authority", "menu", "user"},
		2001: {"opsDashboard", "opsResource", "opsCloudServer", "opsDomain", "opsCertificate", "opsDNS", "opsMonitor", "opsCost", "opsToolbox", "opsData"},
		2002: {"opsDashboard", "opsResource", "opsCloudServer", "opsDomain", "opsCertificate", "opsDNS", "opsMonitor", "opsToolbox"},
		2003: {"opsDashboard", "opsCost", "opsData"},
		2004: {"opsDashboard", "opsResource", "opsCloudServer", "opsDomain", "opsCertificate", "opsDNS", "opsMonitor"},
	}
	for authorityID, names := range assign {
		for _, name := range names {
			menuID, ok := idMap[name]
			if !ok {
				continue
			}
			var count int64
			db.Table("sys_authority_menus").
				Where("sys_base_menu_id = ? AND sys_authority_authority_id = ?", fmt.Sprintf("%d", menuID), fmt.Sprintf("%d", authorityID)).
				Count(&count)
			if count == 0 {
				if err := db.Table("sys_authority_menus").Create(map[string]any{
					"sys_base_menu_id":           fmt.Sprintf("%d", menuID),
					"sys_authority_authority_id": fmt.Sprintf("%d", authorityID),
				}).Error; err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type policySeed struct {
	Authority string
	Path      string
	Methods   []string
}

func seedPolicies(db *gorm.DB) error {
	if err := db.AutoMigrate(&adapter.CasbinRule{}); err != nil {
		return err
	}
	seeds := []policySeed{
		{"888", "/ops/*", []string{"GET", "POST", "PUT", "DELETE"}},
		{"888", "/user/*", []string{"GET", "POST", "PUT", "DELETE"}},
		{"888", "/menu/*", []string{"GET", "POST", "PUT", "DELETE"}},
		{"888", "/authority/*", []string{"GET", "POST", "PUT", "DELETE"}},
		{"888", "/api/*", []string{"GET", "POST", "PUT", "DELETE"}},
		{"888", "/casbin/*", []string{"GET", "POST", "PUT", "DELETE"}},
		{"888", "/system/*", []string{"GET", "POST", "PUT", "DELETE"}},
		{"888", "/jwt/*", []string{"GET", "POST", "PUT", "DELETE"}},
		{"888", "/sysParams/*", []string{"GET", "POST", "PUT", "DELETE"}},

		// 运维管理员：全部运维功能
		{"2001", "/ops/*", []string{"GET", "POST", "PUT", "DELETE"}},
		// 研发工程师：Dashboard / 资源查看 / 监控 / 工具箱
		{"2002", "/ops/dashboard/*", []string{"GET"}},
		{"2002", "/ops/resource/list", []string{"POST"}},
		{"2002", "/ops/resource/detail", []string{"GET"}},
		{"2002", "/ops/resource/summary", []string{"GET"}},
		{"2002", "/ops/dns/list", []string{"POST"}},
		{"2002", "/ops/dns/zones", []string{"GET"}},
		{"2002", "/ops/dns/trace", []string{"POST"}},
		{"2002", "/ops/departments", []string{"GET"}},
		{"2002", "/ops/monitor/*", []string{"GET"}},
		{"2002", "/ops/monitor/target/check", []string{"POST"}},
		{"2002", "/ops/monitor/checkAll", []string{"POST"}},
		{"2002", "/ops/tools/*", []string{"POST"}},
		// 财务管理员：Dashboard / 成本 / 数据导出
		{"2003", "/ops/dashboard/*", []string{"GET"}},
		{"2003", "/ops/cost/*", []string{"GET", "POST"}},
		{"2003", "/ops/departments", []string{"GET"}},
		{"2003", "/ops/data/*", []string{"GET"}},
		// 只读观察者：Dashboard 与监控只读
		{"2004", "/ops/dashboard/*", []string{"GET"}},
		{"2004", "/ops/resource/list", []string{"POST"}},
		{"2004", "/ops/resource/detail", []string{"GET"}},
		{"2004", "/ops/resource/summary", []string{"GET"}},
		{"2004", "/ops/dns/list", []string{"POST"}},
		{"2004", "/ops/dns/zones", []string{"GET"}},
		{"2004", "/ops/dns/trace", []string{"POST"}},
		{"2004", "/ops/monitor/*", []string{"GET"}},
		{"2004", "/ops/cost/*", []string{"GET"}},
		{"2004", "/ops/data/*", []string{"GET"}},
		{"2004", "/ops/departments", []string{"GET"}},
	}
	common := []policySeed{
		{"888", "/menu/getMenu", []string{"POST"}},
		{"888", "/user/getUserInfo", []string{"GET"}},
		{"888", "/jwt/jsonInBlacklist", []string{"POST"}},
		{"2001", "/menu/getMenu", []string{"POST"}},
		{"2001", "/user/getUserInfo", []string{"GET"}},
		{"2001", "/user/setSelfInfo", []string{"PUT"}},
		{"2001", "/user/setSelfSetting", []string{"PUT"}},
		{"2001", "/jwt/jsonInBlacklist", []string{"POST"}},
		{"2002", "/menu/getMenu", []string{"POST"}},
		{"2002", "/user/getUserInfo", []string{"GET"}},
		{"2002", "/user/setSelfInfo", []string{"PUT"}},
		{"2002", "/user/setSelfSetting", []string{"PUT"}},
		{"2002", "/jwt/jsonInBlacklist", []string{"POST"}},
		{"2003", "/menu/getMenu", []string{"POST"}},
		{"2003", "/user/getUserInfo", []string{"GET"}},
		{"2003", "/user/setSelfInfo", []string{"PUT"}},
		{"2003", "/user/setSelfSetting", []string{"PUT"}},
		{"2003", "/jwt/jsonInBlacklist", []string{"POST"}},
		{"2004", "/menu/getMenu", []string{"POST"}},
		{"2004", "/user/getUserInfo", []string{"GET"}},
		{"2004", "/user/setSelfInfo", []string{"PUT"}},
		{"2004", "/user/setSelfSetting", []string{"PUT"}},
		{"2004", "/jwt/jsonInBlacklist", []string{"POST"}},
	}
	seeds = append(seeds, common...)
	for _, s := range seeds {
		for _, method := range s.Methods {
			var count int64
			db.Model(&adapter.CasbinRule{}).
				Where("ptype = ? AND v0 = ? AND v1 = ? AND v2 = ?", "p", s.Authority, s.Path, method).
				Count(&count)
			if count > 0 {
				continue
			}
			rule := adapter.CasbinRule{Ptype: "p", V0: s.Authority, V1: s.Path, V2: method}
			if err := db.Create(&rule).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

func seedDemoData(db *gorm.DB) error {
	var resourceCount int64
	db.Model(&opsmodel.Resource{}).Count(&resourceCount)
	if resourceCount > 0 {
		return nil
	}

	departments := []opsmodel.Department{
		{Name: "电商事业部", Code: "ECC", Manager: "张伟", MonthlyBudget: 80000, Description: "电商交易与营销系统"},
		{Name: "云计算事业部", Code: "CLOUD", Manager: "李娜", MonthlyBudget: 120000, Description: "云产品与基础设施"},
		{Name: "内容事业部", Code: "MEDIA", Manager: "王强", MonthlyBudget: 60000, Description: "内容平台与媒体服务"},
		{Name: "职能中心", Code: "HQ", Manager: "赵敏", MonthlyBudget: 30000, Description: "财务、人事与行政"},
	}
	if err := db.Create(&departments).Error; err != nil {
		return err
	}

	accounts := []opsmodel.CloudAccount{
		{Provider: "aliyun", Name: "阿里云-生产账号", AccountID: "1234567890", Region: "cn-hangzhou", Enabled: true, Status: "connected", Description: "核心生产环境"},
		{Provider: "aws", Name: "AWS-海外账号", AccountID: "9876543210", Region: "us-east-1", Enabled: true, Status: "connected", Description: "海外业务"},
		{Provider: "cloudflare", Name: "Cloudflare-主账号", AccountID: "", Region: "global", Enabled: true, Status: "unknown", Description: "CDN 与 DNS（配置 API Token 后可同步真实数据）"},
	}
	if err := db.Create(&accounts).Error; err != nil {
		return err
	}

	now := time.Now()
	expireSoon := now.AddDate(0, 0, 18)
	expireLater := now.AddDate(1, 0, 0)
	resources := []opsmodel.Resource{
		{Name: "电商-Web-01", Provider: "aliyun", Type: "ecs", Region: "cn-hangzhou", Status: "running", DepartmentID: 1, Department: "电商事业部", Owner: "张伟", InstanceID: "i-bp1web01", Address: "47.96.10.21", Spec: "4C8G / 100G SSD", MonthlyCost: 680, Currency: "CNY", ExpireAt: &expireLater, AutoRenew: true},
		{Name: "电商-Web-02", Provider: "aliyun", Type: "ecs", Region: "cn-hangzhou", Status: "running", DepartmentID: 1, Department: "电商事业部", Owner: "张伟", InstanceID: "i-bp1web02", Address: "47.96.10.22", Spec: "4C8G / 100G SSD", MonthlyCost: 680, Currency: "CNY", ExpireAt: &expireLater, AutoRenew: true},
		{Name: "订单数据库", Provider: "aliyun", Type: "database", Region: "cn-hangzhou", Status: "running", DepartmentID: 1, Department: "电商事业部", Owner: "李娜", InstanceID: "rm-bp1order", Address: "rm-bp1order.mysql.rds.aliyuncs.com", Spec: "RDS MySQL 8C16G", MonthlyCost: 2400, Currency: "CNY", ExpireAt: &expireLater, AutoRenew: true},
		{Name: "电商静态资源", Provider: "aliyun", Type: "storage", Region: "cn-hangzhou", Status: "running", DepartmentID: 1, Department: "电商事业部", Owner: "张伟", InstanceID: "oss-ecc-static", Address: "ecc-static.oss-cn-hangzhou.aliyuncs.com", Spec: "OSS 标准存储 2TB", MonthlyCost: 320, Currency: "CNY"},
		{Name: "shop.example.com", Provider: "aliyun", Type: "domain", Region: "cn-hangzhou", Status: "running", DepartmentID: 1, Department: "电商事业部", Owner: "张伟", InstanceID: "domain-shop", Address: "shop.example.com", Spec: "阿里云域名", MonthlyCost: 60, Currency: "CNY", ExpireAt: &expireSoon, AutoRenew: false},
		{Name: "*.shop.example.com 证书", Provider: "aliyun", Type: "certificate", Region: "cn-hangzhou", Status: "warning", DepartmentID: 1, Department: "电商事业部", Owner: "张伟", InstanceID: "cert-shop", Address: "shop.example.com", Spec: "DV 单域名证书", MonthlyCost: 0, Currency: "CNY", ExpireAt: &expireSoon},
		{Name: "海外 API 集群", Provider: "aws", Type: "ecs", Region: "us-east-1", Status: "running", DepartmentID: 2, Department: "云计算事业部", Owner: "李娜", InstanceID: "i-0awsapi01", Address: "54.210.11.8", Spec: "t3.large / 2C8G", MonthlyCost: 920, Currency: "CNY", ExpireAt: &expireLater, AutoRenew: true},
		{Name: "数据仓库", Provider: "aws", Type: "database", Region: "us-east-1", Status: "running", DepartmentID: 2, Department: "云计算事业部", Owner: "李娜", InstanceID: "redshift-dw", Address: "dw.cluster.us-east-1.redshift.amazonaws.com", Spec: "Redshift dc2.large ×2", MonthlyCost: 3600, Currency: "CNY"},
		{Name: "海外对象存储", Provider: "aws", Type: "storage", Region: "us-east-1", Status: "running", DepartmentID: 2, Department: "云计算事业部", Owner: "王强", InstanceID: "s3-media-global", Address: "media-global.s3.amazonaws.com", Spec: "S3 标准存储 5TB", MonthlyCost: 760, Currency: "CNY"},
		{Name: "Global CDN", Provider: "aws", Type: "cdn", Region: "global", Status: "running", DepartmentID: 2, Department: "云计算事业部", Owner: "王强", InstanceID: "cloudfront-global", Address: "d111111abcdef8.cloudfront.net", Spec: "CloudFront 流量套餐", MonthlyCost: 1500, Currency: "CNY"},
		{Name: "example.com", Provider: "cloudflare", Type: "domain", Region: "global", Status: "running", DepartmentID: 2, Department: "云计算事业部", Owner: "王强", InstanceID: "zone-example", Address: "example.com", Spec: "Cloudflare Zone", MonthlyCost: 140, Currency: "CNY", ExpireAt: &expireLater, AutoRenew: true},
		{Name: "api.example.com 证书", Provider: "cloudflare", Type: "certificate", Region: "global", Status: "running", DepartmentID: 2, Department: "云计算事业部", Owner: "王强", InstanceID: "cert-api", Address: "api.example.com", Spec: "Universal SSL", MonthlyCost: 0, Currency: "CNY", ExpireAt: &expireLater},
		{Name: "内容分发 CDN", Provider: "cloudflare", Type: "cdn", Region: "global", Status: "running", DepartmentID: 3, Department: "内容事业部", Owner: "王强", InstanceID: "cf-cdn-media", Address: "cdn.example.com", Spec: "Cloudflare Pro", MonthlyCost: 1400, Currency: "CNY"},
		{Name: "内容数据库", Provider: "tencent", Type: "database", Region: "ap-guangzhou", Status: "running", DepartmentID: 3, Department: "内容事业部", Owner: "陈晨", InstanceID: "cdb-media", Address: "cdb-media.tencentcdb.com", Spec: "MySQL 4C8G", MonthlyCost: 1200, Currency: "CNY"},
		{Name: "内容对象存储", Provider: "tencent", Type: "storage", Region: "ap-guangzhou", Status: "running", DepartmentID: 3, Department: "内容事业部", Owner: "陈晨", InstanceID: "cos-media", Address: "media-1250000000.cos.ap-guangzhou.myqcloud.com", Spec: "COS 标准存储 1TB", MonthlyCost: 180, Currency: "CNY"},
		{Name: "内部运维平台", Provider: "aliyun", Type: "ecs", Region: "cn-shanghai", Status: "running", DepartmentID: 4, Department: "职能中心", Owner: "赵敏", InstanceID: "i-bp1ops", Address: "47.100.20.10", Spec: "2C4G / 40G SSD", MonthlyCost: 340, Currency: "CNY", ExpireAt: &expireLater, AutoRenew: true},
		{Name: "财务系统数据库", Provider: "aliyun", Type: "database", Region: "cn-shanghai", Status: "stopped", DepartmentID: 4, Department: "职能中心", Owner: "赵敏", InstanceID: "rm-finance", Address: "rm-finance.mysql.rds.aliyuncs.com", Spec: "RDS MySQL 2C4G", MonthlyCost: 560, Currency: "CNY"},
		{Name: "旧版测试服务器", Provider: "tencent", Type: "ecs", Region: "ap-shanghai", Status: "expired", DepartmentID: 3, Department: "内容事业部", Owner: "陈晨", InstanceID: "ins-old-test", Address: "129.204.1.1", Spec: "2C4G / 50G", MonthlyCost: 260, Currency: "CNY", ExpireAt: &expireSoon},
	}
	if err := db.Create(&resources).Error; err != nil {
		return err
	}

	dnsRecords := []opsmodel.DNSRecord{
		{ResourceID: 11, Provider: "cloudflare", ZoneName: "example.com", Name: "@", Type: "A", Content: "192.0.2.10", TTL: 300, Proxied: true, Status: "active"},
		{ResourceID: 11, Provider: "cloudflare", ZoneName: "example.com", Name: "www", Type: "CNAME", Content: "example.com", TTL: 300, Proxied: true, Status: "active"},
		{ResourceID: 11, Provider: "cloudflare", ZoneName: "example.com", Name: "api", Type: "A", Content: "192.0.2.11", TTL: 120, Proxied: false, Status: "active"},
		{ResourceID: 11, Provider: "cloudflare", ZoneName: "example.com", Name: "cdn", Type: "CNAME", Content: "cdn.example.com.cdn.cloudflare.net", TTL: 600, Proxied: true, Status: "active"},
		{ResourceID: 5, Provider: "aliyun", ZoneName: "shop.example.com", Name: "@", Type: "A", Content: "47.96.10.21", TTL: 600, Proxied: false, Status: "active"},
		{ResourceID: 5, Provider: "aliyun", ZoneName: "shop.example.com", Name: "www", Type: "CNAME", Content: "shop.example.com", TTL: 600, Proxied: false, Status: "active"},
	}
	if err := db.Create(&dnsRecords).Error; err != nil {
		return err
	}

	targets := []opsmodel.MonitorTarget{
		{Name: "主站首页", Type: "http", Address: "https://example.com", Enabled: true, Status: "up", ResponseMs: 128},
		{Name: "API 网关", Type: "http", Address: "https://api.example.com/health", Enabled: true, Status: "up", ResponseMs: 86},
		{Name: "订单数据库", Type: "tcp", Address: "127.0.0.1", Port: 3306, Enabled: true, Status: "up", ResponseMs: 12},
		{Name: "缓存服务", Type: "tcp", Address: "127.0.0.1", Port: 6379, Enabled: true, Status: "down", ResponseMs: 0},
		{Name: "对象存储", Type: "http", Address: "https://example.com/health", Enabled: true, Status: "up", ResponseMs: 210},
	}
	if err := db.Create(&targets).Error; err != nil {
		return err
	}

	alerts := []opsmodel.Alert{
		{Level: "critical", Source: "monitor", Title: "缓存服务不可用", Message: "缓存服务(127.0.0.1:6379) 连续检测失败", Status: "open"},
		{Level: "warning", Source: "certificate", Title: "证书即将到期", Message: "*.shop.example.com 证书将在 18 天后到期，请及时续签", Status: "open"},
		{Level: "warning", Source: "cost", Title: "事业部成本超预算", Message: "电商事业部本月成本已达到预算的 106%", Status: "open"},
		{Level: "info", Source: "resource", Title: "资源到期提醒", Message: "旧版测试服务器即将到期，请确认是否续费", Status: "acked"},
	}
	if err := db.Create(&alerts).Error; err != nil {
		return err
	}

	// 最近 6 个月成本记录
	months := make([]string, 0, 6)
	for i := 5; i >= 0; i-- {
		months = append(months, now.AddDate(0, -i, 0).Format("2006-01"))
	}
	factors := []float64{0.88, 0.92, 0.95, 0.97, 1.0, 1.04}
	var costRecords []opsmodel.CostRecord
	for mi, month := range months {
		for _, r := range resources {
			if r.MonthlyCost <= 0 {
				continue
			}
			costRecords = append(costRecords, opsmodel.CostRecord{
				Month: month, DepartmentID: r.DepartmentID, Department: r.Department,
				Provider: r.Provider, ResourceID: r.ID, ResourceName: r.Name,
				ResourceType: r.Type, Amount: math.Round(r.MonthlyCost*factors[mi]*100) / 100,
				Currency: "CNY", Basis: "monthly",
			})
		}
	}
	if err := db.CreateInBatches(&costRecords, 100).Error; err != nil {
		return err
	}

	// 最近 6 小时本机指标
	var points []opsmodel.MetricPoint
	base := now.Add(-6 * time.Hour)
	for i := 0; i < 72; i++ {
		ts := base.Add(time.Duration(i*5) * time.Minute)
		wave := math.Sin(float64(i)/6.0)*12 + 30
		points = append(points,
			opsmodel.MetricPoint{Metric: "cpu", Value: math.Round((wave+float64(i%5))*100) / 100, Timestamp: ts},
			opsmodel.MetricPoint{Metric: "memory", Value: math.Round((55+math.Cos(float64(i)/8.0)*8)*100) / 100, Timestamp: ts},
			opsmodel.MetricPoint{Metric: "disk", Value: math.Round((42+float64(i%3))*100) / 100, Timestamp: ts},
			opsmodel.MetricPoint{Metric: "netIn", Value: math.Round((wave*180000+500000)*100) / 100, Timestamp: ts},
			opsmodel.MetricPoint{Metric: "netOut", Value: math.Round((wave*120000+300000)*100) / 100, Timestamp: ts},
		)
	}
	return db.CreateInBatches(&points, 200).Error
}

// backfillResourceFields 为存量资源补齐新增字段（主机名、IP、账号主体、平台账号、区域类型、证书ID等）
func backfillResourceFields(db *gorm.DB) error {
	subjects := map[uint]string{
		1: "杭州云帆电子商务有限公司",
		2: "北京云帆云计算科技有限公司",
		3: "上海繁星内容科技有限公司",
		4: "北京云帆科技有限公司",
	}
	accounts := map[string]string{
		"aliyun":     "阿里云-生产账号",
		"aws":        "AWS-海外账号",
		"cloudflare": "Cloudflare-主账号",
		"tencent":    "腾讯云-内容账号",
		"huawei":     "华为云-备份账号",
	}
	var resources []opsmodel.Resource
	if err := db.Find(&resources).Error; err != nil {
		return err
	}
	for _, r := range resources {
		updates := map[string]any{}
		if r.AccountSubject == "" {
			if name, ok := subjects[r.DepartmentID]; ok {
				updates["account_subject"] = name
			} else {
				updates["account_subject"] = "北京云帆科技有限公司"
			}
		}
		if r.AccountName == "" {
			if name, ok := accounts[r.Provider]; ok {
				updates["account_name"] = name
			} else {
				updates["account_name"] = r.Provider
			}
		}
		if r.RegionType == "" {
			updates["region_type"] = regionTypeOf(r.Region)
		}
		if r.Type == "ecs" {
			if r.Hostname == "" {
				updates["hostname"] = fmt.Sprintf("ecs-node-%02d", r.ID)
			}
			if r.PublicIP == "" {
				if net.ParseIP(r.Address) != nil {
					updates["public_ip"] = r.Address
				} else {
					updates["public_ip"] = fmt.Sprintf("47.96.10.%d", 20+r.ID%200)
				}
			}
			if r.PrivateIP == "" {
				updates["private_ip"] = fmt.Sprintf("10.0.%d.%d", r.ID/200+1, r.ID%200+10)
			}
		}
		if r.Type == "certificate" && r.CertID == "" {
			updates["cert_id"] = fmt.Sprintf("cert-%04d", r.ID)
		}
		if len(updates) > 0 {
			if err := db.Model(&opsmodel.Resource{}).Where("id = ?", r.ID).Updates(updates).Error; err != nil {
				return err
			}
		}
	}

	var dnsList []opsmodel.DNSRecord
	if err := db.Find(&dnsList).Error; err != nil {
		return err
	}
	for _, d := range dnsList {
		updates := map[string]any{}
		if d.AccountName == "" {
			if name, ok := accounts[d.Provider]; ok {
				updates["account_name"] = name
			} else {
				updates["account_name"] = d.Provider
			}
		}
		if d.AccountSubject == "" {
			var res opsmodel.Resource
			if err := db.First(&res, d.ResourceID).Error; err == nil && res.AccountSubject != "" {
				updates["account_subject"] = res.AccountSubject
			} else {
				updates["account_subject"] = "北京云帆科技有限公司"
			}
		}
		if len(updates) > 0 {
			if err := db.Model(&opsmodel.DNSRecord{}).Where("id = ?", d.ID).Updates(updates).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

func regionTypeOf(region string) string {
	value := strings.ToLower(strings.TrimSpace(region))
	if strings.HasPrefix(value, "cn-") || strings.HasPrefix(value, "ap-guangzhou") ||
		strings.HasPrefix(value, "ap-shanghai") || strings.HasPrefix(value, "ap-beijing") {
		return "国内"
	}
	return "海外"
}

func startMetricCollector() {
	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		if global.GVA_DB == nil {
			continue
		}
		func() {
			defer func() { _ = recover() }()
			opsservice.ServiceGroupApp.MonitorService.RecordLocalMetrics()
		}()
	}
}
