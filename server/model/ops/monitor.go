package ops

import (
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
)

// MonitorTarget 监控目标（主机 / HTTP / TCP）
type MonitorTarget struct {
	global.GVA_MODEL
	Name         string     `json:"name" gorm:"size:128;comment:目标名称"`
	Type         string     `json:"type" gorm:"size:16;index;comment:类型 host/http/tcp"`
	Address      string     `json:"address" gorm:"size:256;comment:地址"`
	Port         int        `json:"port" gorm:"comment:端口"`
	DepartmentID uint       `json:"departmentId" gorm:"index;comment:所属事业部ID"`
	Enabled      bool       `json:"enabled" gorm:"default:true;comment:是否启用"`
	Status       string     `json:"status" gorm:"size:16;default:unknown;comment:状态 up/down/unknown"`
	LastCheckAt  *time.Time `json:"lastCheckAt" gorm:"comment:最后检测时间"`
	ResponseMs   int64      `json:"responseMs" gorm:"comment:响应耗时(ms)"`
	Remark       string     `json:"remark" gorm:"size:512;comment:备注"`
}

func (MonitorTarget) TableName() string { return "ops_monitor_targets" }

// MetricPoint 监控指标时序点
type MetricPoint struct {
	ID        uint      `json:"ID" gorm:"primarykey"`
	TargetID  uint      `json:"targetId" gorm:"index:idx_ops_metric;comment:目标ID"`
	Metric    string    `json:"metric" gorm:"size:32;index:idx_ops_metric;comment:指标名"`
	Value     float64   `json:"value" gorm:"comment:指标值"`
	Timestamp time.Time `json:"timestamp" gorm:"index:idx_ops_metric;comment:时间"`
}

func (MetricPoint) TableName() string { return "ops_metric_points" }

// Alert 告警
type Alert struct {
	global.GVA_MODEL
	Level      string `json:"level" gorm:"size:16;index;comment:级别 info/warning/critical"`
	Source     string `json:"source" gorm:"size:64;comment:来源"`
	Title      string `json:"title" gorm:"size:256;comment:标题"`
	Message    string `json:"message" gorm:"size:1024;comment:内容"`
	ResourceID uint   `json:"resourceId" gorm:"index;comment:关联资源ID"`
	Status     string `json:"status" gorm:"size:16;index;default:open;comment:状态 open/acked/resolved"`
}

func (Alert) TableName() string { return "ops_alerts" }
