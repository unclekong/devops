package ops

// ServiceGroup 运维平台业务服务集合
type ServiceGroup struct {
	DashboardService
	ResourceService
	MonitorService
	CostService
	ToolboxService
	ExportService
}

var ServiceGroupApp = new(ServiceGroup)
