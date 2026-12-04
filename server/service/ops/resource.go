package ops

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	opsmodel "github.com/flipped-aurora/gin-vue-admin/server/model/ops"
	"github.com/flipped-aurora/gin-vue-admin/server/service/ops/provider"
	"gorm.io/gorm"
)

type ResourceService struct{}

// List 分页查询资源
func (s *ResourceService) List(req opsmodel.ResourceListReq) ([]opsmodel.Resource, int64, error) {
	req.Normalize()
	db := global.GVA_DB.Model(&opsmodel.Resource{})
	if req.Keyword != "" {
		kw := "%" + req.Keyword + "%"
		db = db.Where("name LIKE ? OR address LIKE ? OR instance_id LIKE ?", kw, kw, kw)
	}
	if req.Provider != "" {
		db = db.Where("provider = ?", req.Provider)
	}
	if req.Type != "" {
		db = db.Where("type = ?", req.Type)
	}
	if req.Status != "" {
		db = db.Where("status = ?", req.Status)
	}
	if req.DepartmentID > 0 {
		db = db.Where("department_id = ?", req.DepartmentID)
	}
	if req.ExpiringDays > 0 {
		now := time.Now()
		db = db.Where("expire_at IS NOT NULL AND expire_at >= ? AND expire_at <= ?", now, now.AddDate(0, 0, req.ExpiringDays))
	}
	if req.Hostname != "" {
		db = db.Where("hostname LIKE ?", "%"+req.Hostname+"%")
	}
	if req.PublicIP != "" {
		db = db.Where("public_ip LIKE ?", "%"+req.PublicIP+"%")
	}
	if req.PrivateIP != "" {
		db = db.Where("private_ip LIKE ?", "%"+req.PrivateIP+"%")
	}
	if req.AccountSubject != "" {
		db = db.Where("account_subject LIKE ?", "%"+req.AccountSubject+"%")
	}
	if req.AccountName != "" {
		db = db.Where("account_name LIKE ?", "%"+req.AccountName+"%")
	}
	if req.Region != "" {
		db = db.Where("region LIKE ?", "%"+req.Region+"%")
	}
	if req.RegionType != "" {
		db = db.Where("region_type = ?", req.RegionType)
	}
	if req.Domain != "" {
		kw := "%" + req.Domain + "%"
		db = db.Where("address LIKE ? OR name LIKE ?", kw, kw)
	}
	if req.CertID != "" {
		db = db.Where("cert_id LIKE ?", "%"+req.CertID+"%")
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []opsmodel.Resource
	err := db.Order("created_at desc").Offset((req.Page - 1) * req.PageSize).Limit(req.PageSize).Find(&list).Error
	return list, total, err
}

func (s *ResourceService) Detail(id uint) (opsmodel.Resource, error) {
	var r opsmodel.Resource
	err := global.GVA_DB.First(&r, id).Error
	return r, err
}

func (s *ResourceService) Create(r *opsmodel.Resource) error {
	if r.Name == "" {
		return errors.New("资源名称不能为空")
	}
	if r.Currency == "" {
		r.Currency = "CNY"
	}
	if r.Status == "" {
		r.Status = "running"
	}
	return global.GVA_DB.Create(r).Error
}

func (s *ResourceService) Update(r *opsmodel.Resource) error {
	if r.ID == 0 {
		return errors.New("资源ID不能为空")
	}
	return global.GVA_DB.Save(r).Error
}

func (s *ResourceService) Delete(id uint) error {
	return global.GVA_DB.Delete(&opsmodel.Resource{}, id).Error
}

// Summary 资源统计
func (s *ResourceService) Summary() (map[string]any, error) {
	db := global.GVA_DB
	var byProvider, byType, byStatus []nameValue
	_ = db.Model(&opsmodel.Resource{}).Select("provider as name, count(*) as value").Group("provider").Scan(&byProvider).Error
	_ = db.Model(&opsmodel.Resource{}).Select("type as name, count(*) as value").Group("type").Scan(&byType).Error
	_ = db.Model(&opsmodel.Resource{}).Select("status as name, count(*) as value").Group("status").Scan(&byStatus).Error
	var total int64
	_ = db.Model(&opsmodel.Resource{}).Count(&total).Error
	var monthlyCost float64
	_ = db.Model(&opsmodel.Resource{}).Select("COALESCE(SUM(monthly_cost),0)").Scan(&monthlyCost).Error
	var deptCost []costValue
	_ = db.Model(&opsmodel.Resource{}).Select("department as name, COALESCE(SUM(monthly_cost),0) as value").
		Group("department").Order("value desc").Scan(&deptCost).Error
	return map[string]any{
		"total":       total,
		"byProvider":  byProvider,
		"byType":      byType,
		"byStatus":    byStatus,
		"monthlyCost": monthlyCost,
		"deptCost":    deptCost,
	}, nil
}

// Sync 同步云平台资源
func (s *ResourceService) Sync(providerName string) (map[string]any, error) {
	db := global.GVA_DB
	query := db.Where("enabled = ?", true)
	if providerName != "" {
		query = query.Where("provider = ?", providerName)
	}
	var accounts []opsmodel.CloudAccount
	if err := query.Find(&accounts).Error; err != nil {
		return nil, err
	}
	synced, created, failed := 0, 0, 0
	messages := make([]string, 0)
	for i := range accounts {
		account := &accounts[i]
		adapter := provider.Get(account.Provider)
		now := time.Now()
		resources, err := adapter.SyncResources(*account)
		account.LastSyncAt = &now
		if errors.Is(err, provider.ErrNotConfigured) {
			// 未配置真实凭据时保留演示数据，账号标记为未配置但不产生告警
			account.Status = "unconfigured"
			_ = db.Save(account).Error
			messages = append(messages, fmt.Sprintf("%s/%s: 未配置访问凭据，已跳过真实同步", account.Provider, account.Name))
			continue
		}
		if err != nil {
			account.Status = "error"
			failed++
			messages = append(messages, fmt.Sprintf("%s/%s: %s", account.Provider, account.Name, err.Error()))
			_ = db.Save(account).Error
			_ = db.Create(&opsmodel.Alert{
				Level: "warning", Source: "resource-sync", Title: "云账号同步失败",
				Message: fmt.Sprintf("%s/%s 同步失败: %s", account.Provider, account.Name, err.Error()),
				Status:  "open",
			}).Error
			continue
		}
		account.Status = "connected"
		_ = db.Save(account).Error
		synced++
		for _, item := range resources {
			var existed opsmodel.Resource
			e := db.Where("provider = ? AND instance_id = ? AND instance_id <> ''", account.Provider, item.InstanceID).First(&existed).Error
			if errors.Is(e, gorm.ErrRecordNotFound) {
				_ = db.Create(&opsmodel.Resource{
					Name: item.Name, Provider: account.Provider, Type: item.Type, Region: item.Region,
					Status: item.Status, InstanceID: item.InstanceID, Address: item.Address, Spec: item.Spec,
					MonthlyCost: item.MonthlyCost, Currency: "CNY",
				}).Error
				created++
			} else if e == nil {
				existed.Status = item.Status
				existed.Address = item.Address
				existed.Spec = item.Spec
				_ = db.Save(&existed).Error
			}
		}
	}
	return map[string]any{
		"accounts": len(accounts),
		"synced":   synced,
		"created":  created,
		"failed":   failed,
		"messages": messages,
	}, nil
}

// Accounts 云账号列表
func (s *ResourceService) Accounts() ([]opsmodel.CloudAccount, error) {
	var list []opsmodel.CloudAccount
	err := global.GVA_DB.Order("created_at asc").Find(&list).Error
	return list, err
}

// CreateAccount 新增云账号
func (s *ResourceService) CreateAccount(req *opsmodel.CloudAccountReq) (*opsmodel.CloudAccount, error) {
	if req.Provider == "" || req.Name == "" {
		return nil, errors.New("云厂商与账号名称不能为空")
	}
	account := opsmodel.CloudAccount{
		Provider: req.Provider, Name: req.Name, AccountID: req.AccountID,
		AccessKey: req.AccessKey, SecretKey: req.SecretKey, Region: req.Region,
		Endpoint: req.Endpoint, Enabled: req.Enabled, Status: "unknown",
		Description: req.Description,
	}
	if err := global.GVA_DB.Create(&account).Error; err != nil {
		return nil, err
	}
	return &account, nil
}

// UpdateAccount 更新云账号，SecretKey 留空时保留原凭据
func (s *ResourceService) UpdateAccount(req *opsmodel.CloudAccountReq) error {
	var account opsmodel.CloudAccount
	if err := global.GVA_DB.First(&account, req.ID).Error; err != nil {
		return err
	}
	account.Provider = req.Provider
	account.Name = req.Name
	account.AccountID = req.AccountID
	account.AccessKey = req.AccessKey
	account.Region = req.Region
	account.Endpoint = req.Endpoint
	account.Enabled = req.Enabled
	account.Description = req.Description
	if req.SecretKey != "" {
		account.SecretKey = req.SecretKey
	}
	return global.GVA_DB.Save(&account).Error
}

// DeleteAccount 删除云账号
func (s *ResourceService) DeleteAccount(id uint) error {
	return global.GVA_DB.Delete(&opsmodel.CloudAccount{}, id).Error
}

// TestAccount 测试云账号连通性
func (s *ResourceService) TestAccount(id uint) (string, error) {
	var account opsmodel.CloudAccount
	if err := global.GVA_DB.First(&account, id).Error; err != nil {
		return "", err
	}
	adapter := provider.Get(account.Provider)
	err := adapter.TestConnection(account)
	now := time.Now()
	account.LastSyncAt = &now
	if err != nil {
		account.Status = "error"
		_ = global.GVA_DB.Save(&account).Error
		return "", err
	}
	account.Status = "connected"
	_ = global.GVA_DB.Save(&account).Error
	return "连接正常", nil
}

// ---------------- DNS ----------------

func (s *ResourceService) DNSList(req opsmodel.DNSListReq) ([]opsmodel.DNSRecord, int64, error) {
	req.Normalize()
	db := global.GVA_DB.Model(&opsmodel.DNSRecord{})
	if req.ResourceID > 0 {
		db = db.Where("resource_id = ?", req.ResourceID)
	}
	if req.Provider != "" {
		db = db.Where("provider = ?", req.Provider)
	}
	if req.AccountName != "" {
		db = db.Where("account_name LIKE ?", "%"+req.AccountName+"%")
	}
	if req.ZoneName != "" {
		db = db.Where("zone_name = ?", req.ZoneName)
	}
	if req.Type != "" {
		db = db.Where("type = ?", req.Type)
	}
	if req.Keyword != "" {
		kw := "%" + req.Keyword + "%"
		db = db.Where("name LIKE ? OR content LIKE ?", kw, kw)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []opsmodel.DNSRecord
	err := db.Order("zone_name asc, name asc").Offset((req.Page - 1) * req.PageSize).Limit(req.PageSize).Find(&list).Error
	return list, total, err
}

func (s *ResourceService) DNSCreate(r *opsmodel.DNSRecord) error {
	if r.ZoneName == "" || r.Name == "" || r.Type == "" {
		return errors.New("域名、主机记录与记录类型不能为空")
	}
	if r.TTL == 0 {
		r.TTL = 300
	}
	if r.Status == "" {
		r.Status = "active"
	}
	return global.GVA_DB.Create(r).Error
}

func (s *ResourceService) DNSUpdate(r *opsmodel.DNSRecord) error {
	return global.GVA_DB.Save(r).Error
}

func (s *ResourceService) DNSDelete(id uint) error {
	return global.GVA_DB.Delete(&opsmodel.DNSRecord{}, id).Error
}

// DNSZones 可管理的解析域名列表
func (s *ResourceService) DNSZones() ([]map[string]any, error) {
	var domains []opsmodel.Resource
	_ = global.GVA_DB.Where("type IN ?", []string{"domain", "dns"}).Order("name asc").Find(&domains).Error
	zones := make([]map[string]any, 0, len(domains))
	seen := map[string]bool{}
	for _, d := range domains {
		zone := d.Address
		if zone == "" {
			zone = d.Name
		}
		if seen[zone] {
			continue
		}
		seen[zone] = true
		zones = append(zones, map[string]any{
			"id": d.ID, "name": zone, "provider": d.Provider, "department": d.Department,
		})
	}
	return zones, nil
}

// DNSSync 从云平台同步解析记录
func (s *ResourceService) DNSSync(resourceID uint) (map[string]any, error) {
	db := global.GVA_DB
	var resource opsmodel.Resource
	if err := db.First(&resource, resourceID).Error; err != nil {
		return nil, err
	}
	zone := resource.Address
	if zone == "" {
		zone = resource.Name
	}
	var account opsmodel.CloudAccount
	accountErr := db.Where("provider = ? AND enabled = ?", resource.Provider, true).First(&account).Error
	if accountErr != nil {
		account = opsmodel.CloudAccount{Provider: resource.Provider, Name: zone}
	}
	adapter := provider.Get(resource.Provider)
	records, err := adapter.ListDNSRecords(account, zone)
	fallback := false
	if err != nil {
		if errors.Is(err, provider.ErrNotConfigured) || accountErr != nil {
			fallback = true
			records, err = provider.Get("mock").ListDNSRecords(account, zone)
		}
		if err != nil {
			return nil, err
		}
	}
	err = db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("resource_id = ?", resource.ID).Delete(&opsmodel.DNSRecord{}).Error; err != nil {
			return err
		}
		for _, rec := range records {
			name := rec.Name
			if strings.EqualFold(name, zone) {
				name = "@"
			} else {
				name = strings.TrimSuffix(name, "."+zone)
			}
			item := opsmodel.DNSRecord{
				ResourceID: resource.ID, Provider: resource.Provider, ZoneName: zone,
				Name: name, Type: rec.Type, Content: rec.Content, TTL: rec.TTL,
				Proxied: rec.Proxied, Status: "active",
			}
			if err := tx.Create(&item).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"resourceId": resource.ID,
		"zone":       zone,
		"count":      len(records),
		"mock":       fallback,
	}, nil
}
