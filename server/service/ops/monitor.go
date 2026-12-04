package ops

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	opsmodel "github.com/flipped-aurora/gin-vue-admin/server/model/ops"
)

type MonitorService struct{}

// Overview 监控总览
func (s *MonitorService) Overview() (map[string]any, error) {
	db := global.GVA_DB
	metrics := CollectHostMetrics()
	var targets []opsmodel.MonitorTarget
	_ = db.Order("created_at asc").Find(&targets).Error
	var total, up, down int64
	_ = db.Model(&opsmodel.MonitorTarget{}).Count(&total).Error
	_ = db.Model(&opsmodel.MonitorTarget{}).Where("status = ?", "up").Count(&up).Error
	_ = db.Model(&opsmodel.MonitorTarget{}).Where("status = ?", "down").Count(&down).Error
	var openAlerts []opsmodel.Alert
	_ = db.Where("status = ?", "open").Order("created_at desc").Limit(10).Find(&openAlerts).Error

	host := HostInfo()
	host["cpuCores"] = cpuCores()
	return map[string]any{
		"metrics":  metrics,
		"host":     host,
		"targets":  targets,
		"summary":  map[string]any{"total": total, "up": up, "down": down},
		"alerts":   openAlerts,
		"trend":    s.Series("cpu", 60),
		"collectedAt": time.Now(),
	}, nil
}

// Series 获取指标时序数据
func (s *MonitorService) Series(metric string, minutes int) []map[string]any {
	if minutes <= 0 || minutes > 1440 {
		minutes = 60
	}
	since := time.Now().Add(-time.Duration(minutes) * time.Minute)
	var points []opsmodel.MetricPoint
	_ = global.GVA_DB.Where("metric = ? AND timestamp >= ?", metric, since).
		Order("timestamp asc").Limit(2000).Find(&points).Error
	result := make([]map[string]any, 0, len(points))
	for _, p := range points {
		result = append(result, map[string]any{
			"timestamp": p.Timestamp.Format("2006-01-02 15:04:05"),
			"value":     p.Value,
		})
	}
	return result
}

// RecordLocalMetrics 采集并写入本机监控指标（后台定时调用）
func (s *MonitorService) RecordLocalMetrics() {
	m := CollectHostMetrics()
	now := time.Now()
	points := []opsmodel.MetricPoint{
		{TargetID: 0, Metric: "cpu", Value: m.CPUPercent, Timestamp: now},
		{TargetID: 0, Metric: "memory", Value: m.MemoryPercent, Timestamp: now},
		{TargetID: 0, Metric: "disk", Value: m.DiskPercent, Timestamp: now},
		{TargetID: 0, Metric: "netIn", Value: float64(m.NetInBytes), Timestamp: now},
		{TargetID: 0, Metric: "netOut", Value: float64(m.NetOutBytes), Timestamp: now},
	}
	_ = global.GVA_DB.Create(&points).Error
	// 仅保留最近 24 小时的数据
	_ = global.GVA_DB.Where("timestamp < ?", now.Add(-24*time.Hour)).Delete(&opsmodel.MetricPoint{}).Error
}

// Targets 目标列表
func (s *MonitorService) Targets(req opsmodel.TargetListReq) ([]opsmodel.MonitorTarget, int64, error) {
	req.Normalize()
	db := global.GVA_DB.Model(&opsmodel.MonitorTarget{})
	if req.Keyword != "" {
		kw := "%" + req.Keyword + "%"
		db = db.Where("name LIKE ? OR address LIKE ?", kw, kw)
	}
	if req.Type != "" {
		db = db.Where("type = ?", req.Type)
	}
	if req.Status != "" {
		db = db.Where("status = ?", req.Status)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []opsmodel.MonitorTarget
	err := db.Order("created_at asc").Offset((req.Page - 1) * req.PageSize).Limit(req.PageSize).Find(&list).Error
	return list, total, err
}

func (s *MonitorService) CreateTarget(t *opsmodel.MonitorTarget) error {
	if t.Name == "" || t.Address == "" {
		return errors.New("名称与地址不能为空")
	}
	if t.Type == "" {
		t.Type = "http"
	}
	if t.Status == "" {
		t.Status = "unknown"
	}
	return global.GVA_DB.Create(t).Error
}

func (s *MonitorService) UpdateTarget(t *opsmodel.MonitorTarget) error {
	return global.GVA_DB.Save(t).Error
}

func (s *MonitorService) DeleteTarget(id uint) error {
	return global.GVA_DB.Delete(&opsmodel.MonitorTarget{}, id).Error
}

// CheckTarget 检测单个目标
func (s *MonitorService) CheckTarget(id uint) (map[string]any, error) {
	var target opsmodel.MonitorTarget
	if err := global.GVA_DB.First(&target, id).Error; err != nil {
		return nil, err
	}
	ok, cost, errMsg := probeTarget(target)
	now := time.Now()
	target.LastCheckAt = &now
	target.ResponseMs = cost
	if ok {
		target.Status = "up"
	} else {
		target.Status = "down"
	}
	_ = global.GVA_DB.Save(&target).Error
	if !ok {
		_ = global.GVA_DB.Create(&opsmodel.Alert{
			Level: "critical", Source: "monitor", Title: "监控目标不可用",
			Message: fmt.Sprintf("%s(%s) 检测失败: %s", target.Name, target.Address, errMsg),
			Status:  "open",
		}).Error
	}
	return map[string]any{
		"id": target.ID, "status": target.Status, "responseMs": cost, "error": errMsg,
	}, nil
}

// CheckAll 检测全部启用目标
func (s *MonitorService) CheckAll() ([]map[string]any, error) {
	var targets []opsmodel.MonitorTarget
	if err := global.GVA_DB.Where("enabled = ?", true).Find(&targets).Error; err != nil {
		return nil, err
	}
	result := make([]map[string]any, 0, len(targets))
	for _, t := range targets {
		item, err := s.CheckTarget(t.ID)
		if err != nil {
			continue
		}
		item["name"] = t.Name
		result = append(result, item)
	}
	return result, nil
}

func probeTarget(target opsmodel.MonitorTarget) (bool, int64, string) {
	start := time.Now()
	switch strings.ToLower(target.Type) {
	case "tcp", "host":
		port := target.Port
		if port == 0 {
			port = 22
		}
		conn, err := net.DialTimeout("tcp", net.JoinHostPort(target.Address, fmt.Sprintf("%d", port)), 5*time.Second)
		if err != nil {
			return false, time.Since(start).Milliseconds(), err.Error()
		}
		_ = conn.Close()
		return true, time.Since(start).Milliseconds(), ""
	default:
		url := target.Address
		if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
			url = "http://" + url
		}
		client := &http.Client{Timeout: 8 * time.Second}
		resp, err := client.Get(url)
		if err != nil {
			return false, time.Since(start).Milliseconds(), err.Error()
		}
		defer resp.Body.Close()
		ok := resp.StatusCode >= 200 && resp.StatusCode < 500
		return ok, time.Since(start).Milliseconds(), fmt.Sprintf("HTTP %d", resp.StatusCode)
	}
}

// Alerts 告警列表
func (s *MonitorService) Alerts(status string) ([]opsmodel.Alert, error) {
	var list []opsmodel.Alert
	db := global.GVA_DB.Model(&opsmodel.Alert{})
	if status != "" {
		db = db.Where("status = ?", status)
	}
	err := db.Order("created_at desc").Limit(100).Find(&list).Error
	return list, err
}

// AckAlert 处理告警
func (s *MonitorService) AckAlert(id uint) error {
	return global.GVA_DB.Model(&opsmodel.Alert{}).Where("id = ?", id).Update("status", "acked").Error
}
