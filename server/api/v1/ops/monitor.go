package ops

import (
	"strconv"

	"github.com/flipped-aurora/gin-vue-admin/server/model/common/response"
	opsmodel "github.com/flipped-aurora/gin-vue-admin/server/model/ops"
	"github.com/gin-gonic/gin"
)

type MonitorApi struct{}

// Overview 监控总览
// @Tags     OpsMonitor
// @Summary  监控总览
// @Security ApiKeyAuth
// @Router   /ops/monitor/overview [get]
func (a *MonitorApi) Overview(c *gin.Context) {
	data, err := monitorService.Overview()
	if err != nil {
		response.FailWithMessage("获取监控数据失败: "+err.Error(), c)
		return
	}
	response.OkWithData(data, c)
}

// Series 指标时序
// @Tags     OpsMonitor
// @Summary  指标时序数据
// @Security ApiKeyAuth
// @Router   /ops/monitor/series [get]
func (a *MonitorApi) Series(c *gin.Context) {
	metric := c.DefaultQuery("metric", "cpu")
	minutes, _ := strconv.Atoi(c.DefaultQuery("minutes", "60"))
	response.OkWithData(monitorService.Series(metric, minutes), c)
}

// Targets 监控目标列表
// @Tags     OpsMonitor
// @Summary  监控目标列表
// @Security ApiKeyAuth
// @Router   /ops/monitor/target/list [post]
func (a *MonitorApi) Targets(c *gin.Context) {
	var req opsmodel.TargetListReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}
	list, total, err := monitorService.Targets(req)
	if err != nil {
		response.FailWithMessage("查询监控目标失败: "+err.Error(), c)
		return
	}
	response.OkWithDetailed(gin.H{"list": list, "total": total}, "获取成功", c)
}

// CreateTarget 新增监控目标
// @Tags     OpsMonitor
// @Summary  新增监控目标
// @Security ApiKeyAuth
// @Router   /ops/monitor/target/create [post]
func (a *MonitorApi) CreateTarget(c *gin.Context) {
	var req opsmodel.MonitorTarget
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}
	if err := monitorService.CreateTarget(&req); err != nil {
		response.FailWithMessage("创建监控目标失败: "+err.Error(), c)
		return
	}
	response.OkWithData(req, c)
}

// UpdateTarget 更新监控目标
// @Tags     OpsMonitor
// @Summary  更新监控目标
// @Security ApiKeyAuth
// @Router   /ops/monitor/target/update [put]
func (a *MonitorApi) UpdateTarget(c *gin.Context) {
	var req opsmodel.MonitorTarget
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}
	if err := monitorService.UpdateTarget(&req); err != nil {
		response.FailWithMessage("更新监控目标失败: "+err.Error(), c)
		return
	}
	response.OkWithMessage("更新成功", c)
}

// DeleteTarget 删除监控目标
// @Tags     OpsMonitor
// @Summary  删除监控目标
// @Security ApiKeyAuth
// @Router   /ops/monitor/target/delete [delete]
func (a *MonitorApi) DeleteTarget(c *gin.Context) {
	id, _ := strconv.Atoi(c.Query("id"))
	if err := monitorService.DeleteTarget(uint(id)); err != nil {
		response.FailWithMessage("删除监控目标失败: "+err.Error(), c)
		return
	}
	response.OkWithMessage("删除成功", c)
}

// CheckTarget 检测监控目标
// @Tags     OpsMonitor
// @Summary  检测监控目标
// @Security ApiKeyAuth
// @Router   /ops/monitor/target/check [post]
func (a *MonitorApi) CheckTarget(c *gin.Context) {
	id, _ := strconv.Atoi(c.Query("id"))
	data, err := monitorService.CheckTarget(uint(id))
	if err != nil {
		response.FailWithMessage("检测失败: "+err.Error(), c)
		return
	}
	response.OkWithData(data, c)
}

// CheckAll 检测全部目标
// @Tags     OpsMonitor
// @Summary  检测全部监控目标
// @Security ApiKeyAuth
// @Router   /ops/monitor/checkAll [post]
func (a *MonitorApi) CheckAll(c *gin.Context) {
	data, err := monitorService.CheckAll()
	if err != nil {
		response.FailWithMessage("批量检测失败: "+err.Error(), c)
		return
	}
	response.OkWithData(data, c)
}

// Alerts 告警列表
// @Tags     OpsMonitor
// @Summary  告警列表
// @Security ApiKeyAuth
// @Router   /ops/monitor/alerts [get]
func (a *MonitorApi) Alerts(c *gin.Context) {
	list, err := monitorService.Alerts(c.Query("status"))
	if err != nil {
		response.FailWithMessage("获取告警失败: "+err.Error(), c)
		return
	}
	response.OkWithData(list, c)
}

// AckAlert 处理告警
// @Tags     OpsMonitor
// @Summary  处理告警
// @Security ApiKeyAuth
// @Router   /ops/monitor/alert/ack [post]
func (a *MonitorApi) AckAlert(c *gin.Context) {
	id, _ := strconv.Atoi(c.Query("id"))
	if err := monitorService.AckAlert(uint(id)); err != nil {
		response.FailWithMessage("处理告警失败: "+err.Error(), c)
		return
	}
	response.OkWithMessage("已标记为处理中", c)
}
