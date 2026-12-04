package ops

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strings"
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	opsmodel "github.com/flipped-aurora/gin-vue-admin/server/model/ops"
	"github.com/xuri/excelize/v2"
)

type ExportService struct{}

type exportSheet struct {
	Name    string
	Headers []string
	Rows    [][]string
}

// Datasets 可导出的数据集
func (s *ExportService) Datasets() []map[string]string {
	return []map[string]string{
		{"key": "resources", "name": "资源清单"},
		{"key": "dns", "name": "DNS 解析记录"},
		{"key": "cost", "name": "成本明细"},
		{"key": "alerts", "name": "告警记录"},
		{"key": "targets", "name": "监控目标"},
	}
}

func (s *ExportService) build(req opsmodel.ExportReq) (exportSheet, error) {
	db := global.GVA_DB
	sheet := exportSheet{}
	switch req.Dataset {
	case "resources":
		var list []opsmodel.Resource
		q := db.Model(&opsmodel.Resource{})
		if req.Provider != "" {
			q = q.Where("provider = ?", req.Provider)
		}
		if req.Type != "" {
			q = q.Where("type = ?", req.Type)
		}
		if err := q.Order("provider asc, type asc").Find(&list).Error; err != nil {
			return sheet, err
		}
		sheet.Name = "资源清单"
		sheet.Headers = []string{"资源名称", "云厂商", "资源类型", "地域", "状态", "事业部", "负责人", "实例ID", "地址", "规格", "月成本", "币种", "到期时间", "创建时间"}
		for _, r := range list {
			expire := ""
			if r.ExpireAt != nil {
				expire = r.ExpireAt.Format("2006-01-02")
			}
			sheet.Rows = append(sheet.Rows, []string{
				r.Name, r.Provider, r.Type, r.Region, r.Status, r.Department, r.Owner,
				r.InstanceID, r.Address, r.Spec, fmt.Sprintf("%.2f", r.MonthlyCost), r.Currency,
				expire, r.CreatedAt.Format("2006-01-02 15:04:05"),
			})
		}
	case "dns":
		var list []opsmodel.DNSRecord
		q := db.Model(&opsmodel.DNSRecord{})
		if req.Provider != "" {
			q = q.Where("provider = ?", req.Provider)
		}
		if err := q.Order("zone_name asc, name asc").Find(&list).Error; err != nil {
			return sheet, err
		}
		sheet.Name = "DNS解析记录"
		sheet.Headers = []string{"主域名", "主机记录", "记录类型", "记录值", "TTL", "代理", "云厂商", "状态", "创建时间"}
		for _, r := range list {
			proxied := "否"
			if r.Proxied {
				proxied = "是"
			}
			sheet.Rows = append(sheet.Rows, []string{
				r.ZoneName, r.Name, r.Type, r.Content, fmt.Sprintf("%d", r.TTL), proxied, r.Provider, r.Status,
				r.CreatedAt.Format("2006-01-02 15:04:05"),
			})
		}
	case "cost":
		var list []opsmodel.CostRecord
		q := db.Model(&opsmodel.CostRecord{})
		if req.Month != "" {
			q = q.Where("month = ?", req.Month)
		}
		if req.Provider != "" {
			q = q.Where("provider = ?", req.Provider)
		}
		if err := q.Order("month desc, amount desc").Find(&list).Error; err != nil {
			return sheet, err
		}
		sheet.Name = "成本明细"
		sheet.Headers = []string{"账期", "事业部", "云厂商", "资源名称", "资源类型", "金额", "币种", "计费方式"}
		for _, r := range list {
			sheet.Rows = append(sheet.Rows, []string{
				r.Month, r.Department, r.Provider, r.ResourceName, r.ResourceType,
				fmt.Sprintf("%.2f", r.Amount), r.Currency, r.Basis,
			})
		}
	case "alerts":
		var list []opsmodel.Alert
		if err := db.Order("created_at desc").Find(&list).Error; err != nil {
			return sheet, err
		}
		sheet.Name = "告警记录"
		sheet.Headers = []string{"级别", "来源", "标题", "内容", "状态", "时间"}
		for _, r := range list {
			sheet.Rows = append(sheet.Rows, []string{
				r.Level, r.Source, r.Title, r.Message, r.Status, r.CreatedAt.Format("2006-01-02 15:04:05"),
			})
		}
	case "targets":
		var list []opsmodel.MonitorTarget
		if err := db.Order("created_at asc").Find(&list).Error; err != nil {
			return sheet, err
		}
		sheet.Name = "监控目标"
		sheet.Headers = []string{"名称", "类型", "地址", "端口", "状态", "响应耗时(ms)", "最后检测时间"}
		for _, r := range list {
			last := ""
			if r.LastCheckAt != nil {
				last = r.LastCheckAt.Format("2006-01-02 15:04:05")
			}
			sheet.Rows = append(sheet.Rows, []string{
				r.Name, r.Type, r.Address, fmt.Sprintf("%d", r.Port), r.Status, fmt.Sprintf("%d", r.ResponseMs), last,
			})
		}
	default:
		return sheet, fmt.Errorf("不支持的数据集: %s", req.Dataset)
	}
	return sheet, nil
}

// Export 导出数据，返回文件名与文件内容
func (s *ExportService) Export(req opsmodel.ExportReq) (string, []byte, error) {
	sheet, err := s.build(req)
	if err != nil {
		return "", nil, err
	}
	format := strings.ToLower(req.Format)
	timestamp := time.Now().Format("20060102_150405")
	var (
		filename string
		content  []byte
	)
	switch format {
	case "csv":
		var buf bytes.Buffer
		buf.WriteString("\xEF\xBB\xBF")
		w := csv.NewWriter(&buf)
		_ = w.Write(sheet.Headers)
		for _, row := range sheet.Rows {
			_ = w.Write(row)
		}
		w.Flush()
		if err := w.Error(); err != nil {
			return "", nil, err
		}
		filename = fmt.Sprintf("%s_%s.csv", req.Dataset, timestamp)
		content = buf.Bytes()
	case "xlsx":
		f := excelize.NewFile()
		defer f.Close()
		index, err := f.NewSheet(sheet.Name)
		if err != nil {
			return "", nil, err
		}
		f.SetActiveSheet(index)
		_ = f.DeleteSheet("Sheet1")
		for i, h := range sheet.Headers {
			cell, _ := excelize.CoordinatesToCellName(i+1, 1)
			_ = f.SetCellValue(sheet.Name, cell, h)
		}
		for r, row := range sheet.Rows {
			for c, v := range row {
				cell, _ := excelize.CoordinatesToCellName(c+1, r+2)
				_ = f.SetCellValue(sheet.Name, cell, v)
			}
		}
		_ = f.SetColWidth(sheet.Name, "A", fmt.Sprintf("%c", 'A'+len(sheet.Headers)-1), 18)
		buf, err := f.WriteToBuffer()
		if err != nil {
			return "", nil, err
		}
		filename = fmt.Sprintf("%s_%s.xlsx", req.Dataset, timestamp)
		content = buf.Bytes()
	default:
		return "", nil, fmt.Errorf("不支持的导出格式: %s", req.Format)
	}
	_ = global.GVA_DB.Create(&opsmodel.ExportTask{
		Dataset: req.Dataset, Format: format, Filename: filename, Size: int64(len(content)),
		Status: "success", Filters: fmt.Sprintf("month=%s,provider=%s,type=%s", req.Month, req.Provider, req.Type),
	}).Error
	return filename, content, nil
}

// Tasks 导出记录
func (s *ExportService) Tasks() ([]opsmodel.ExportTask, error) {
	var list []opsmodel.ExportTask
	err := global.GVA_DB.Order("created_at desc").Limit(50).Find(&list).Error
	return list, err
}
