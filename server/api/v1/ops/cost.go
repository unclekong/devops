package ops

import (
	"github.com/flipped-aurora/gin-vue-admin/server/model/common/response"
	opsmodel "github.com/flipped-aurora/gin-vue-admin/server/model/ops"
	"github.com/gin-gonic/gin"
)

type CostApi struct{}

// Overview 成本总览
// @Tags     OpsCost
// @Summary  成本总览
// @Security ApiKeyAuth
// @Router   /ops/cost/overview [get]
func (a *CostApi) Overview(c *gin.Context) {
	data, err := costService.Overview(c.Query("month"))
	if err != nil {
		response.FailWithMessage("获取成本数据失败: "+err.Error(), c)
		return
	}
	response.OkWithData(data, c)
}

// List 成本明细
// @Tags     OpsCost
// @Summary  成本明细
// @Security ApiKeyAuth
// @Router   /ops/cost/list [post]
func (a *CostApi) List(c *gin.Context) {
	var req opsmodel.CostListReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}
	list, total, err := costService.List(req)
	if err != nil {
		response.FailWithMessage("查询成本明细失败: "+err.Error(), c)
		return
	}
	response.OkWithDetailed(gin.H{"list": list, "total": total}, "获取成功", c)
}

// Calculate 重新计算成本
// @Tags     OpsCost
// @Summary  按资源重新计算账期成本
// @Security ApiKeyAuth
// @Router   /ops/cost/calculate [post]
func (a *CostApi) Calculate(c *gin.Context) {
	var body struct {
		Month string `json:"month"`
	}
	_ = c.ShouldBindJSON(&body)
	data, err := costService.Calculate(body.Month)
	if err != nil {
		response.FailWithMessage("计算成本失败: "+err.Error(), c)
		return
	}
	response.OkWithDetailed(data, "计算完成", c)
}

// Departments 事业部列表
// @Tags     OpsCost
// @Summary  事业部列表
// @Security ApiKeyAuth
// @Router   /ops/departments [get]
func (a *CostApi) Departments(c *gin.Context) {
	list, err := costService.Departments()
	if err != nil {
		response.FailWithMessage("获取事业部失败: "+err.Error(), c)
		return
	}
	response.OkWithData(list, c)
}

// CreateDepartment 新增事业部
// @Tags     OpsCost
// @Summary  新增事业部
// @Security ApiKeyAuth
// @Router   /ops/departments [post]
func (a *CostApi) CreateDepartment(c *gin.Context) {
	var req opsmodel.Department
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}
	if err := costService.CreateDepartment(&req); err != nil {
		response.FailWithMessage("创建事业部失败: "+err.Error(), c)
		return
	}
	response.OkWithData(req, c)
}

// UpdateDepartment 更新事业部
// @Tags     OpsCost
// @Summary  更新事业部
// @Security ApiKeyAuth
// @Router   /ops/departments [put]
func (a *CostApi) UpdateDepartment(c *gin.Context) {
	var req opsmodel.Department
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}
	if err := costService.UpdateDepartment(&req); err != nil {
		response.FailWithMessage("更新事业部失败: "+err.Error(), c)
		return
	}
	response.OkWithMessage("更新成功", c)
}
