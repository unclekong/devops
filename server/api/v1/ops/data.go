package ops

import (
	"net/url"

	"github.com/flipped-aurora/gin-vue-admin/server/model/common/response"
	opsmodel "github.com/flipped-aurora/gin-vue-admin/server/model/ops"
	"github.com/gin-gonic/gin"
)

type DataApi struct{}

// Datasets 可导出数据集
// @Tags     OpsData
// @Summary  可导出数据集
// @Security ApiKeyAuth
// @Router   /ops/data/datasets [get]
func (a *DataApi) Datasets(c *gin.Context) {
	response.OkWithData(exportService.Datasets(), c)
}

// Export 导出数据文件
// @Tags     OpsData
// @Summary  导出数据（csv/xlsx）
// @Security ApiKeyAuth
// @Router   /ops/data/export [get]
func (a *DataApi) Export(c *gin.Context) {
	var req opsmodel.ExportReq
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}
	filename, content, err := exportService.Export(req)
	if err != nil {
		response.FailWithMessage("导出失败: "+err.Error(), c)
		return
	}
	contentType := "text/csv; charset=utf-8"
	if req.Format == "xlsx" {
		contentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	}
	c.Header("Content-Disposition", "attachment; filename*=UTF-8''"+url.QueryEscape(filename))
	c.Header("Content-Type", contentType)
	c.Data(200, contentType, content)
}

// Tasks 导出记录
// @Tags     OpsData
// @Summary  导出记录
// @Security ApiKeyAuth
// @Router   /ops/data/tasks [get]
func (a *DataApi) Tasks(c *gin.Context) {
	list, err := exportService.Tasks()
	if err != nil {
		response.FailWithMessage("获取导出记录失败: "+err.Error(), c)
		return
	}
	response.OkWithData(list, c)
}
