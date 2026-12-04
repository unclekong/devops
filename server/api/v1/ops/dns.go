package ops

import (
	"strconv"

	"github.com/flipped-aurora/gin-vue-admin/server/model/common/response"
	opsmodel "github.com/flipped-aurora/gin-vue-admin/server/model/ops"
	"github.com/gin-gonic/gin"
)

// List DNS 记录列表
// @Tags     OpsDNS
// @Summary  DNS 记录列表
// @Security ApiKeyAuth
// @Router   /ops/dns/list [post]
func (a *ResourceApi) DNSList(c *gin.Context) {
	var req opsmodel.DNSListReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}
	list, total, err := resourceService.DNSList(req)
	if err != nil {
		response.FailWithMessage("查询 DNS 记录失败: "+err.Error(), c)
		return
	}
	response.OkWithDetailed(gin.H{"list": list, "total": total, "page": req.Page, "pageSize": req.PageSize}, "获取成功", c)
}

// Create 新增 DNS 记录
// @Tags     OpsDNS
// @Summary  新增 DNS 记录
// @Security ApiKeyAuth
// @Router   /ops/dns/create [post]
func (a *ResourceApi) DNSCreate(c *gin.Context) {
	var req opsmodel.DNSRecord
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}
	if err := resourceService.DNSCreate(&req); err != nil {
		response.FailWithMessage("创建 DNS 记录失败: "+err.Error(), c)
		return
	}
	response.OkWithData(req, c)
}

// Update 更新 DNS 记录
// @Tags     OpsDNS
// @Summary  更新 DNS 记录
// @Security ApiKeyAuth
// @Router   /ops/dns/update [put]
func (a *ResourceApi) DNSUpdate(c *gin.Context) {
	var req opsmodel.DNSRecord
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}
	if err := resourceService.DNSUpdate(&req); err != nil {
		response.FailWithMessage("更新 DNS 记录失败: "+err.Error(), c)
		return
	}
	response.OkWithMessage("更新成功", c)
}

// Delete 删除 DNS 记录
// @Tags     OpsDNS
// @Summary  删除 DNS 记录
// @Security ApiKeyAuth
// @Router   /ops/dns/delete [delete]
func (a *ResourceApi) DNSDelete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Query("id"))
	if err := resourceService.DNSDelete(uint(id)); err != nil {
		response.FailWithMessage("删除 DNS 记录失败: "+err.Error(), c)
		return
	}
	response.OkWithMessage("删除成功", c)
}

// Zones 可管理域名
// @Tags     OpsDNS
// @Summary  可管理域名列表
// @Security ApiKeyAuth
// @Router   /ops/dns/zones [get]
func (a *ResourceApi) DNSZones(c *gin.Context) {
	zones, err := resourceService.DNSZones()
	if err != nil {
		response.FailWithMessage("获取域名列表失败: "+err.Error(), c)
		return
	}
	response.OkWithData(zones, c)
}

// Trace 查询解析链路
// @Tags     OpsDNS
// @Summary  查询域名解析链路
// @Security ApiKeyAuth
// @Router   /ops/dns/trace [post]
func (a *ResourceApi) DNSTrace(c *gin.Context) {
	var req opsmodel.DNSLookupReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}
	data, err := resourceService.DNSTrace(req.Domain)
	if err != nil {
		response.FailWithMessage("解析链路查询失败: "+err.Error(), c)
		return
	}
	response.OkWithData(data, c)
}

// Sync 同步 DNS 记录
// @Tags     OpsDNS
// @Summary  从云平台同步 DNS 记录
// @Security ApiKeyAuth
// @Router   /ops/dns/sync [post]
func (a *ResourceApi) DNSSync(c *gin.Context) {
	id, _ := strconv.Atoi(c.Query("resourceId"))
	if id == 0 {
		var body struct {
			ResourceID uint `json:"resourceId"`
		}
		_ = c.ShouldBindJSON(&body)
		id = int(body.ResourceID)
	}
	data, err := resourceService.DNSSync(uint(id))
	if err != nil {
		response.FailWithMessage("同步 DNS 记录失败: "+err.Error(), c)
		return
	}
	response.OkWithDetailed(data, "同步完成", c)
}
