package ops

import (
	"errors"
	"fmt"
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	opsmodel "github.com/flipped-aurora/gin-vue-admin/server/model/ops"
	"gorm.io/gorm"
)

type CostService struct{}

// Overview 成本总览
func (s *CostService) Overview(month string) (map[string]any, error) {
	if month == "" {
		month = currentMonth()
	}
	db := global.GVA_DB
	var total float64
	_ = db.Model(&opsmodel.CostRecord{}).Where("month = ?", month).Select("COALESCE(SUM(amount),0)").Scan(&total).Error

	var byDept []costValue
	_ = db.Model(&opsmodel.CostRecord{}).Select("department as name, COALESCE(SUM(amount),0) as value").
		Where("month = ?", month).Group("department").Order("value desc").Scan(&byDept).Error

	var byProvider []costValue
	_ = db.Model(&opsmodel.CostRecord{}).Select("provider as name, COALESCE(SUM(amount),0) as value").
		Where("month = ?", month).Group("provider").Order("value desc").Scan(&byProvider).Error

	var byType []costValue
	_ = db.Model(&opsmodel.CostRecord{}).Select("resource_type as name, COALESCE(SUM(amount),0) as value").
		Where("month = ?", month).Group("resource_type").Order("value desc").Scan(&byType).Error

	months := recentMonths(6)
	trend := make([]map[string]any, 0, len(months))
	for _, m := range months {
		var amount float64
		_ = db.Model(&opsmodel.CostRecord{}).Where("month = ?", m).Select("COALESCE(SUM(amount),0)").Scan(&amount).Error
		trend = append(trend, map[string]any{"month": m, "amount": round2(amount)})
	}

	var departments []opsmodel.Department
	_ = db.Order("id asc").Find(&departments).Error
	budgets := make([]map[string]any, 0, len(departments))
	for _, d := range departments {
		var amount float64
		_ = db.Model(&opsmodel.CostRecord{}).Where("month = ? AND department_id = ?", month, d.ID).Select("COALESCE(SUM(amount),0)").Scan(&amount).Error
		usage := 0.0
		if d.MonthlyBudget > 0 {
			usage = round2(amount / d.MonthlyBudget * 100)
		}
		budgets = append(budgets, map[string]any{
			"departmentId": d.ID, "department": d.Name, "budget": d.MonthlyBudget,
			"amount": round2(amount), "usagePercent": usage, "overBudget": amount > d.MonthlyBudget && d.MonthlyBudget > 0,
		})
	}

	return map[string]any{
		"month":      month,
		"total":      round2(total),
		"byDepartment": byDept,
		"byProvider": byProvider,
		"byType":     byType,
		"trend":      trend,
		"budgets":    budgets,
	}, nil
}

// List 成本记录分页
func (s *CostService) List(req opsmodel.CostListReq) ([]opsmodel.CostRecord, int64, error) {
	req.Normalize()
	db := global.GVA_DB.Model(&opsmodel.CostRecord{})
	if req.Month != "" {
		db = db.Where("month = ?", req.Month)
	}
	if req.DepartmentID > 0 {
		db = db.Where("department_id = ?", req.DepartmentID)
	}
	if req.Provider != "" {
		db = db.Where("provider = ?", req.Provider)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []opsmodel.CostRecord
	err := db.Order("amount desc").Offset((req.Page - 1) * req.PageSize).Limit(req.PageSize).Find(&list).Error
	return list, total, err
}

// Calculate 按资源月度成本生成指定账期的成本记录
func (s *CostService) Calculate(month string) (map[string]any, error) {
	if month == "" {
		month = currentMonth()
	}
	if _, err := time.Parse("2006-01", month); err != nil {
		return nil, errors.New("账期格式应为 YYYY-MM")
	}
	db := global.GVA_DB
	var resources []opsmodel.Resource
	if err := db.Find(&resources).Error; err != nil {
		return nil, err
	}
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("month = ?", month).Delete(&opsmodel.CostRecord{}).Error; err != nil {
			return err
		}
		records := make([]opsmodel.CostRecord, 0, len(resources))
		for _, r := range resources {
			if r.MonthlyCost <= 0 {
				continue
			}
			records = append(records, opsmodel.CostRecord{
				Month: month, DepartmentID: r.DepartmentID, Department: r.Department,
				Provider: r.Provider, ResourceID: r.ID, ResourceName: r.Name,
				ResourceType: r.Type, Amount: r.MonthlyCost, Currency: r.Currency, Basis: "monthly",
			})
		}
		if len(records) > 0 {
			if err := tx.CreateInBatches(&records, 100).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	var total float64
	_ = db.Model(&opsmodel.CostRecord{}).Where("month = ?", month).Select("COALESCE(SUM(amount),0)").Scan(&total).Error
	return map[string]any{
		"month":   month,
		"records": len(resources),
		"total":   round2(total),
		"message": fmt.Sprintf("%s 账期成本已根据资源重新计算", month),
	}, nil
}

// Departments 事业部列表
func (s *CostService) Departments() ([]opsmodel.Department, error) {
	var list []opsmodel.Department
	err := global.GVA_DB.Order("id asc").Find(&list).Error
	return list, err
}

func (s *CostService) CreateDepartment(d *opsmodel.Department) error {
	if d.Name == "" || d.Code == "" {
		return errors.New("事业部名称与编码不能为空")
	}
	return global.GVA_DB.Create(d).Error
}

func (s *CostService) UpdateDepartment(d *opsmodel.Department) error {
	return global.GVA_DB.Save(d).Error
}
