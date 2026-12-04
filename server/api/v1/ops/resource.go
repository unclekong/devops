package ops

import (
	"strconv"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/common/response"
	opsmodel "github.com/flipped-aurora/gin-vue-admin/server/model/ops"
	"github.com/gin-gonic/gin"
)

type ResourceApi struct{}

// List 资源分页列表
// @Tags     OpsResource
// @Summary  资源分页列表
// @Security ApiKeyAuth
// @Router   /ops/resource/list [post]
func (a *ResourceApi) List(c *gin.Context) {
	var req opsmodel.ResourceListReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}
	list, total, err := resourceService.List(req)
	if err != nil {
		response.FailWithMessage("查询资源失败: "+err.Error(), c)
		return
	}
	response.OkWithDetailed(gin.H{"list": list, "total": total, "page": req.Page, "pageSize": req.PageSize}, "获取成功", c)
}

// Detail 资源详情
// @Tags     OpsResource
// @Summary  资源详情
// @Security ApiKeyAuth
// @Router   /ops/resource/detail [get]
func (a *ResourceApi) Detail(c *gin.Context) {
	id, _ := strconv.Atoi(c.Query("id"))
	detail, err := resourceService.Detail(uint(id))
	if err != nil {
		response.FailWithMessage("资源不存在: "+err.Error(), c)
		return
	}
	response.OkWithData(detail, c)
}

// Create 新增资源
// @Tags     OpsResource
// @Summary  新增资源
// @Security ApiKeyAuth
// @Router   /ops/resource/create [post]
func (a *ResourceApi) Create(c *gin.Context) {
	var req opsmodel.Resource
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}
	if err := resourceService.Create(&req); err != nil {
		response.FailWithMessage("创建资源失败: "+err.Error(), c)
		return
	}
	response.OkWithData(req, c)
}

// Update 更新资源
// @Tags     OpsResource
// @Summary  更新资源
// @Security ApiKeyAuth
// @Router   /ops/resource/update [put]
func (a *ResourceApi) Update(c *gin.Context) {
	var req opsmodel.Resource
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}
	if err := resourceService.Update(&req); err != nil {
		response.FailWithMessage("更新资源失败: "+err.Error(), c)
		return
	}
	response.OkWithMessage("更新成功", c)
}

// Delete 删除资源
// @Tags     OpsResource
// @Summary  删除资源
// @Security ApiKeyAuth
// @Router   /ops/resource/delete [delete]
func (a *ResourceApi) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Query("id"))
	if id == 0 {
		var body struct {
			ID uint `json:"id"`
		}
		_ = c.ShouldBindJSON(&body)
		id = int(body.ID)
	}
	if err := resourceService.Delete(uint(id)); err != nil {
		response.FailWithMessage("删除资源失败: "+err.Error(), c)
		return
	}
	response.OkWithMessage("删除成功", c)
}

// Summary 资源统计
// @Tags     OpsResource
// @Summary  资源统计
// @Security ApiKeyAuth
// @Router   /ops/resource/summary [get]
func (a *ResourceApi) Summary(c *gin.Context) {
	data, err := resourceService.Summary()
	if err != nil {
		response.FailWithMessage("获取资源统计失败: "+err.Error(), c)
		return
	}
	response.OkWithData(data, c)
}

// Sync 同步云资源
// @Tags     OpsResource
// @Summary  同步云资源
// @Security ApiKeyAuth
// @Router   /ops/resource/sync [post]
func (a *ResourceApi) Sync(c *gin.Context) {
	var body struct {
		Provider string `json:"provider" form:"provider"`
	}
	_ = c.ShouldBindJSON(&body)
	data, err := resourceService.Sync(body.Provider)
	if err != nil {
		response.FailWithMessage("同步失败: "+err.Error(), c)
		return
	}
	response.OkWithDetailed(data, "同步完成", c)
}

// Accounts 云账号列表
// @Tags     OpsResource
// @Summary  云账号列表
// @Security ApiKeyAuth
// @Router   /ops/resource/accounts [get]
func (a *ResourceApi) Accounts(c *gin.Context) {
	list, err := resourceService.Accounts()
	if err != nil {
		response.FailWithMessage("获取云账号失败: "+err.Error(), c)
		return
	}
	response.OkWithData(list, c)
}

// CreateAccount 新增云账号
// @Tags     OpsResource
// @Summary  新增云账号
// @Security ApiKeyAuth
// @Router   /ops/resource/account/create [post]
func (a *ResourceApi) CreateAccount(c *gin.Context) {
	var req opsmodel.CloudAccountReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}
	account, err := resourceService.CreateAccount(&req)
	if err != nil {
		response.FailWithMessage("创建云账号失败: "+err.Error(), c)
		return
	}
	response.OkWithData(account, c)
}

// UpdateAccount 更新云账号
// @Tags     OpsResource
// @Summary  更新云账号
// @Security ApiKeyAuth
// @Router   /ops/resource/account/update [put]
func (a *ResourceApi) UpdateAccount(c *gin.Context) {
	var req opsmodel.CloudAccountReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}
	if err := resourceService.UpdateAccount(&req); err != nil {
		response.FailWithMessage("更新云账号失败: "+err.Error(), c)
		return
	}
	response.OkWithMessage("更新成功", c)
}

// DeleteAccount 删除云账号
// @Tags     OpsResource
// @Summary  删除云账号
// @Security ApiKeyAuth
// @Router   /ops/resource/account/delete [delete]
func (a *ResourceApi) DeleteAccount(c *gin.Context) {
	id, _ := strconv.Atoi(c.Query("id"))
	if err := resourceService.DeleteAccount(uint(id)); err != nil {
		response.FailWithMessage("删除云账号失败: "+err.Error(), c)
		return
	}
	response.OkWithMessage("删除成功", c)
}

// TestAccount 测试云账号连通性
// @Tags     OpsResource
// @Summary  测试云账号连通性
// @Security ApiKeyAuth
// @Router   /ops/resource/account/test [post]
func (a *ResourceApi) TestAccount(c *gin.Context) {
	id, _ := strconv.Atoi(c.Query("id"))
	msg, err := resourceService.TestAccount(uint(id))
	if err != nil {
		global.GVA_LOG.Warn("云账号连接测试失败: " + err.Error())
		response.FailWithMessage("连接失败: "+err.Error(), c)
		return
	}
	response.OkWithMessage(msg, c)
}
