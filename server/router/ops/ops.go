package ops

import (
	"github.com/flipped-aurora/gin-vue-admin/server/middleware"
	"github.com/gin-gonic/gin"
)

type OpsRouter struct{}

// InitOpsRouter 注册运维平台路由
func (r *OpsRouter) InitOpsRouter(router *gin.RouterGroup) {
	opsRouter := router.Group("ops")
	write := router.Group("ops").Use(middleware.OperationRecord())

	// Dashboard
	opsRouter.GET("dashboard/overview", dashboardApi.Overview)

	// 资源管理
	opsRouter.POST("resource/list", resourceApi.List)
	opsRouter.GET("resource/detail", resourceApi.Detail)
	opsRouter.GET("resource/summary", resourceApi.Summary)
	opsRouter.GET("resource/accounts", resourceApi.Accounts)
	write.POST("resource/create", resourceApi.Create)
	write.PUT("resource/update", resourceApi.Update)
	write.DELETE("resource/delete", resourceApi.Delete)
	write.POST("resource/sync", resourceApi.Sync)
	write.POST("resource/account/create", resourceApi.CreateAccount)
	write.PUT("resource/account/update", resourceApi.UpdateAccount)
	write.DELETE("resource/account/delete", resourceApi.DeleteAccount)
	write.POST("resource/account/test", resourceApi.TestAccount)

	// DNS 记录
	opsRouter.POST("dns/list", resourceApi.DNSList)
	opsRouter.GET("dns/zones", resourceApi.DNSZones)
	opsRouter.POST("dns/trace", resourceApi.DNSTrace)
	write.POST("dns/create", resourceApi.DNSCreate)
	write.PUT("dns/update", resourceApi.DNSUpdate)
	write.DELETE("dns/delete", resourceApi.DNSDelete)
	write.POST("dns/sync", resourceApi.DNSSync)

	// 资源监控
	opsRouter.GET("monitor/overview", monitorApi.Overview)
	opsRouter.GET("monitor/series", monitorApi.Series)
	opsRouter.GET("monitor/alerts", monitorApi.Alerts)
	opsRouter.POST("monitor/target/list", monitorApi.Targets)
	write.POST("monitor/target/create", monitorApi.CreateTarget)
	write.PUT("monitor/target/update", monitorApi.UpdateTarget)
	write.DELETE("monitor/target/delete", monitorApi.DeleteTarget)
	write.POST("monitor/target/check", monitorApi.CheckTarget)
	write.POST("monitor/checkAll", monitorApi.CheckAll)
	write.POST("monitor/alert/ack", monitorApi.AckAlert)

	// 成本管理
	opsRouter.GET("cost/overview", costApi.Overview)
	opsRouter.POST("cost/list", costApi.List)
	opsRouter.GET("departments", costApi.Departments)
	write.POST("cost/calculate", costApi.Calculate)
	write.POST("departments", costApi.CreateDepartment)
	write.PUT("departments", costApi.UpdateDepartment)

	// 工具箱
	write.POST("tools/cdn/purge", toolboxApi.PurgeCache)
	write.POST("tools/log/analyze", toolboxApi.AnalyzeLog)
	write.POST("tools/diagnose/request", toolboxApi.DiagnoseRequest)
	write.POST("tools/diagnose/dns", toolboxApi.LookupDNS)
	write.POST("tools/diagnose/port", toolboxApi.CheckPort)
	write.POST("tools/benchmark", toolboxApi.Benchmark)
	write.POST("tools/troubleshoot", toolboxApi.Troubleshoot)

	// 数据管理
	opsRouter.GET("data/datasets", dataApi.Datasets)
	opsRouter.GET("data/export", dataApi.Export)
	opsRouter.GET("data/tasks", dataApi.Tasks)
}
