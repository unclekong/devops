package ops

import (
	"github.com/flipped-aurora/gin-vue-admin/server/model/common/response"
	opsmodel "github.com/flipped-aurora/gin-vue-admin/server/model/ops"
	"github.com/gin-gonic/gin"
)

type ToolboxApi struct{}

// PurgeCache CDN 缓存刷新
// @Tags     OpsToolbox
// @Summary  CDN 缓存刷新
// @Security ApiKeyAuth
// @Router   /ops/tools/cdn/purge [post]
func (a *ToolboxApi) PurgeCache(c *gin.Context) {
	var req opsmodel.PurgeCacheReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}
	data, err := toolboxService.PurgeCDN(req)
	if err != nil {
		response.FailWithMessage("缓存刷新失败: "+err.Error(), c)
		return
	}
	response.OkWithDetailed(data, "操作成功", c)
}

// AnalyzeLog 日志分析
// @Tags     OpsToolbox
// @Summary  日志分析
// @Security ApiKeyAuth
// @Router   /ops/tools/log/analyze [post]
func (a *ToolboxApi) AnalyzeLog(c *gin.Context) {
	var req opsmodel.LogAnalyzeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}
	data, err := toolboxService.AnalyzeLog(req.Content)
	if err != nil {
		response.FailWithMessage("日志分析失败: "+err.Error(), c)
		return
	}
	response.OkWithData(data, c)
}

// DiagnoseRequest 请求诊断
// @Tags     OpsToolbox
// @Summary  请求诊断
// @Security ApiKeyAuth
// @Router   /ops/tools/diagnose/request [post]
func (a *ToolboxApi) DiagnoseRequest(c *gin.Context) {
	var req opsmodel.DiagnoseReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}
	data, err := toolboxService.DiagnoseRequest(req)
	if err != nil {
		response.FailWithMessage("请求诊断失败: "+err.Error(), c)
		return
	}
	response.OkWithData(data, c)
}

// LookupDNS DNS 解析诊断
// @Tags     OpsToolbox
// @Summary  DNS 解析诊断
// @Security ApiKeyAuth
// @Router   /ops/tools/diagnose/dns [post]
func (a *ToolboxApi) LookupDNS(c *gin.Context) {
	var req opsmodel.DNSLookupReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}
	data, err := toolboxService.LookupDNS(req.Domain)
	if err != nil {
		response.FailWithMessage("DNS 解析失败: "+err.Error(), c)
		return
	}
	response.OkWithData(data, c)
}

// CheckPort 端口检测
// @Tags     OpsToolbox
// @Summary  端口连通性检测
// @Security ApiKeyAuth
// @Router   /ops/tools/diagnose/port [post]
func (a *ToolboxApi) CheckPort(c *gin.Context) {
	var req opsmodel.PortCheckReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}
	data, err := toolboxService.CheckPort(req)
	if err != nil {
		response.FailWithMessage("端口检测失败: "+err.Error(), c)
		return
	}
	response.OkWithData(data, c)
}

// Benchmark 性能测试
// @Tags     OpsToolbox
// @Summary  简单 HTTP 性能测试
// @Security ApiKeyAuth
// @Router   /ops/tools/benchmark [post]
func (a *ToolboxApi) Benchmark(c *gin.Context) {
	var req opsmodel.BenchmarkReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}
	data, err := toolboxService.Benchmark(req)
	if err != nil {
		response.FailWithMessage("性能测试失败: "+err.Error(), c)
		return
	}
	response.OkWithData(data, c)
}

// Troubleshoot 故障排除
// @Tags     OpsToolbox
// @Summary  DNS/TCP/HTTP 组合诊断
// @Security ApiKeyAuth
// @Router   /ops/tools/troubleshoot [post]
func (a *ToolboxApi) Troubleshoot(c *gin.Context) {
	var req opsmodel.TroubleshootReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}
	data, err := toolboxService.Troubleshoot(req)
	if err != nil {
		response.FailWithMessage("故障排除失败: "+err.Error(), c)
		return
	}
	response.OkWithData(data, c)
}
