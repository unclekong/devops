package ops

import (
	"github.com/flipped-aurora/gin-vue-admin/server/global"
)

// CostRecord 成本记录（按月份、事业部、资源维度）
type CostRecord struct {
	global.GVA_MODEL
	Month        string  `json:"month" gorm:"size:7;index;comment:账期 YYYY-MM"`
	DepartmentID uint    `json:"departmentId" gorm:"index;comment:事业部ID"`
	Department   string  `json:"department" gorm:"size:128;comment:事业部名称"`
	Provider     string  `json:"provider" gorm:"size:32;index;comment:云厂商"`
	ResourceID   uint    `json:"resourceId" gorm:"index;comment:资源ID"`
	ResourceName string  `json:"resourceName" gorm:"size:128;comment:资源名称"`
	ResourceType string  `json:"resourceType" gorm:"size:32;comment:资源类型"`
	Amount       float64 `json:"amount" gorm:"comment:金额"`
	Currency     string  `json:"currency" gorm:"size:8;default:CNY;comment:币种"`
	Basis        string  `json:"basis" gorm:"size:16;comment:计费方式"`
}

func (CostRecord) TableName() string { return "ops_cost_records" }

// ExportTask 数据导出任务记录
type ExportTask struct {
	global.GVA_MODEL
	Dataset  string `json:"dataset" gorm:"size:64;comment:数据集"`
	Format   string `json:"format" gorm:"size:16;comment:格式 csv/xlsx"`
	Filename string `json:"filename" gorm:"size:255;comment:文件名"`
	Size     int64  `json:"size" gorm:"comment:文件大小"`
	Status   string `json:"status" gorm:"size:16;comment:状态"`
	Filters  string `json:"filters" gorm:"type:text;comment:筛选条件"`
}

func (ExportTask) TableName() string { return "ops_export_tasks" }
