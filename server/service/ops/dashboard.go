package ops

import (
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/ops"
)

type DashboardService struct{}

type nameValue struct {
	Name  string `json:"name"`
	Value int64  `json:"value"`
}

type costValue struct {
	Name  string  `json:"name"`
	Value float64 `json:"value"`
}

// Overview 仪表盘总览数据
func (s *DashboardService) Overview() (map[string]any, error) {
	db := global.GVA_DB
	metrics := CollectHostMetrics()
	info := HostInfo()

	var totalResources int64
	_ = db.Model(&ops.Resource{}).Count(&totalResources).Error

	var byProvider []nameValue
	_ = db.Model(&ops.Resource{}).Select("provider as name, count(*) as value").Group("provider").Scan(&byProvider).Error

	var byType []nameValue
	_ = db.Model(&ops.Resource{}).Select("type as name, count(*) as value").Group("type").Scan(&byType).Error

	var byStatus []nameValue
	_ = db.Model(&ops.Resource{}).Select("status as name, count(*) as value").Group("status").Scan(&byStatus).Error

	now := time.Now()
	expireLimit := now.AddDate(0, 0, 30)
	var expiring []ops.Resource
	_ = db.Where("expire_at IS NOT NULL AND expire_at <= ? AND expire_at >= ?", expireLimit, now).
		Order("expire_at").Limit(10).Find(&expiring).Error
	var expiringCount int64
	_ = db.Model(&ops.Resource{}).Where("expire_at IS NOT NULL AND expire_at <= ? AND expire_at >= ?", expireLimit, now).Count(&expiringCount).Error

	month := currentMonth()
	var monthCost float64
	_ = db.Model(&ops.CostRecord{}).Where("month = ?", month).Select("COALESCE(SUM(amount),0)").Scan(&monthCost).Error

	var costByDept []costValue
	_ = db.Model(&ops.CostRecord{}).Select("department as name, COALESCE(SUM(amount),0) as value").
		Where("month = ?", month).Group("department").Order("value desc").Scan(&costByDept).Error

	months := recentMonths(6)
	var trend []map[string]any
	for _, m := range months {
		var amount float64
		_ = db.Model(&ops.CostRecord{}).Where("month = ?", m).Select("COALESCE(SUM(amount),0)").Scan(&amount).Error
		trend = append(trend, map[string]any{"month": m, "amount": amount})
	}

	var openAlerts int64
	_ = db.Model(&ops.Alert{}).Where("status = ?", "open").Count(&openAlerts).Error
	var criticalAlerts int64
	_ = db.Model(&ops.Alert{}).Where("status = ? AND level = ?", "open", "critical").Count(&criticalAlerts).Error
	var alertList []ops.Alert
	_ = db.Where("status = ?", "open").Order("created_at desc").Limit(8).Find(&alertList).Error

	var targetCount, targetDown int64
	_ = db.Model(&ops.MonitorTarget{}).Count(&targetCount).Error
	_ = db.Model(&ops.MonitorTarget{}).Where("status = ?", "down").Count(&targetDown).Error

	// 最近一小时 CPU/内存均值
	var cpuAvg, memAvg float64
	since := time.Now().Add(-time.Hour)
	db.Model(&ops.MetricPoint{}).Where("metric = ? AND timestamp >= ?", "cpu", since).Select("COALESCE(AVG(value),0)").Scan(&cpuAvg)
	db.Model(&ops.MetricPoint{}).Where("metric = ? AND timestamp >= ?", "memory", since).Select("COALESCE(AVG(value),0)").Scan(&memAvg)

	return map[string]any{
		"system": map[string]any{
			"info":    info,
			"metrics": metrics,
		},
		"resource": map[string]any{
			"total":    totalResources,
			"byProvider": byProvider,
			"byType":   byType,
			"byStatus": byStatus,
			"expiringCount": expiringCount,
			"expiring": expiring,
		},
		"cost": map[string]any{
			"month":      month,
			"monthTotal": monthCost,
			"byDepartment": costByDept,
			"trend":      trend,
		},
		"alert": map[string]any{
			"open":     openAlerts,
			"critical": criticalAlerts,
			"list":     alertList,
		},
		"monitor": map[string]any{
			"targetCount": targetCount,
			"targetDown":  targetDown,
			"cpuAvg":      round2(cpuAvg),
			"memoryAvg":   round2(memAvg),
		},
	}, nil
}
