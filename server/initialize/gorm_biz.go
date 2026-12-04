package initialize

import (
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/ops"
)

func bizModel() error {
	db := global.GVA_DB
	err := db.AutoMigrate(
		ops.Department{},
		ops.CloudAccount{},
		ops.Resource{},
		ops.DNSRecord{},
		ops.MonitorTarget{},
		ops.MetricPoint{},
		ops.Alert{},
		ops.CostRecord{},
		ops.ExportTask{},
	)
	if err != nil {
		return err
	}
	return nil
}
