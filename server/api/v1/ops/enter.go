package ops

import opsService "github.com/flipped-aurora/gin-vue-admin/server/service/ops"

type ApiGroup struct {
	DashboardApi
	ResourceApi
	MonitorApi
	CostApi
	ToolboxApi
	DataApi
}

var (
	dashboardService = opsService.ServiceGroupApp.DashboardService
	resourceService  = opsService.ServiceGroupApp.ResourceService
	monitorService   = opsService.ServiceGroupApp.MonitorService
	costService      = opsService.ServiceGroupApp.CostService
	toolboxService   = opsService.ServiceGroupApp.ToolboxService
	exportService    = opsService.ServiceGroupApp.ExportService
)
