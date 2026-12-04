package ops

import api "github.com/flipped-aurora/gin-vue-admin/server/api/v1"

type RouterGroup struct {
	OpsRouter
}

var (
	dashboardApi = api.ApiGroupApp.OpsApiGroup.DashboardApi
	resourceApi  = api.ApiGroupApp.OpsApiGroup.ResourceApi
	monitorApi   = api.ApiGroupApp.OpsApiGroup.MonitorApi
	costApi      = api.ApiGroupApp.OpsApiGroup.CostApi
	toolboxApi   = api.ApiGroupApp.OpsApiGroup.ToolboxApi
	dataApi      = api.ApiGroupApp.OpsApiGroup.DataApi
)
