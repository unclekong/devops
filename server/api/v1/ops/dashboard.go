package ops

import (
	"github.com/flipped-aurora/gin-vue-admin/server/model/common/response"
	"github.com/gin-gonic/gin"
)

type DashboardApi struct{}

// Overview 仪表盘总览
// @Tags     OpsDashboard
// @Summary  运维平台仪表盘数据
// @Security ApiKeyAuth
// @Produce  application/json
// @Success  200 {object} response.Response
// @Router   /ops/dashboard/overview [get]
func (a *DashboardApi) Overview(c *gin.Context) {
	data, err := dashboardService.Overview()
	if err != nil {
		response.FailWithMessage("获取仪表盘数据失败: "+err.Error(), c)
		return
	}
	response.OkWithData(data, c)
}
