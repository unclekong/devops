package ops

// CloudAccountReq 云账号新增/更新请求
type CloudAccountReq struct {
	ID          uint   `json:"ID"`
	Provider    string `json:"provider"`
	Name        string `json:"name"`
	AccountID   string `json:"accountId"`
	AccessKey   string `json:"accessKey"`
	SecretKey   string `json:"secretKey"`
	Region      string `json:"region"`
	Endpoint    string `json:"endpoint"`
	Enabled     bool   `json:"enabled"`
	Description string `json:"description"`
}

// ResourceListReq 资源列表查询条件
type ResourceListReq struct {
	Page           int    `json:"page" form:"page"`
	PageSize       int    `json:"pageSize" form:"pageSize"`
	Keyword        string `json:"keyword" form:"keyword"`
	Provider       string `json:"provider" form:"provider"`
	Type           string `json:"type" form:"type"`
	Status         string `json:"status" form:"status"`
	DepartmentID   uint   `json:"departmentId" form:"departmentId"`
	ExpiringDays   int    `json:"expiringDays" form:"expiringDays"`
	Hostname       string `json:"hostname" form:"hostname"`
	PublicIP       string `json:"publicIp" form:"publicIp"`
	PrivateIP      string `json:"privateIp" form:"privateIp"`
	AccountSubject string `json:"accountSubject" form:"accountSubject"`
	AccountName    string `json:"accountName" form:"accountName"`
	Region         string `json:"region" form:"region"`
	RegionType     string `json:"regionType" form:"regionType"`
	Domain         string `json:"domain" form:"domain"`
	CertID         string `json:"certId" form:"certId"`
}

func (r *ResourceListReq) Normalize() {
	if r.Page <= 0 {
		r.Page = 1
	}
	if r.PageSize <= 0 || r.PageSize > 200 {
		r.PageSize = 10
	}
}

// DNSListReq DNS 记录查询条件
type DNSListReq struct {
	Page        int    `json:"page" form:"page"`
	PageSize    int    `json:"pageSize" form:"pageSize"`
	ResourceID  uint   `json:"resourceId" form:"resourceId"`
	Provider    string `json:"provider" form:"provider"`
	AccountName string `json:"accountName" form:"accountName"`
	ZoneName    string `json:"zoneName" form:"zoneName"`
	Keyword     string `json:"keyword" form:"keyword"`
	Type        string `json:"type" form:"type"`
}

func (r *DNSListReq) Normalize() {
	if r.Page <= 0 {
		r.Page = 1
	}
	if r.PageSize <= 0 || r.PageSize > 200 {
		r.PageSize = 10
	}
}

// CostListReq 成本记录查询条件
type CostListReq struct {
	Page         int    `json:"page" form:"page"`
	PageSize     int    `json:"pageSize" form:"pageSize"`
	Month        string `json:"month" form:"month"`
	DepartmentID uint   `json:"departmentId" form:"departmentId"`
	Provider     string `json:"provider" form:"provider"`
}

func (r *CostListReq) Normalize() {
	if r.Page <= 0 {
		r.Page = 1
	}
	if r.PageSize <= 0 || r.PageSize > 200 {
		r.PageSize = 10
	}
}

// TargetListReq 监控目标查询条件
type TargetListReq struct {
	Page     int    `json:"page" form:"page"`
	PageSize int    `json:"pageSize" form:"pageSize"`
	Keyword  string `json:"keyword" form:"keyword"`
	Type     string `json:"type" form:"type"`
	Status   string `json:"status" form:"status"`
}

func (r *TargetListReq) Normalize() {
	if r.Page <= 0 {
		r.Page = 1
	}
	if r.PageSize <= 0 || r.PageSize > 200 {
		r.PageSize = 10
	}
}

// PurgeCacheReq CDN 刷新请求
type PurgeCacheReq struct {
	Provider   string   `json:"provider" binding:"required"`
	Zone       string   `json:"zone" binding:"required"`
	URLs       []string `json:"urls"`
	Everything bool     `json:"everything"`
}

// LogAnalyzeReq 日志分析请求
type LogAnalyzeReq struct {
	Content string `json:"content" binding:"required"`
}

// DiagnoseReq 请求诊断
type DiagnoseReq struct {
	Method  string            `json:"method"`
	URL     string            `json:"url" binding:"required"`
	Headers map[string]string `json:"headers"`
	Body    string            `json:"body"`
}

// PortCheckReq 端口连通性检测
type PortCheckReq struct {
	Host    string `json:"host" binding:"required"`
	Port    int    `json:"port" binding:"required"`
	Timeout int    `json:"timeout"`
}

// DNSLookupReq DNS 解析检测
type DNSLookupReq struct {
	Domain string `json:"domain" binding:"required"`
}

// BenchmarkReq 性能测试
type BenchmarkReq struct {
	URL         string `json:"url" binding:"required"`
	Concurrency int    `json:"concurrency"`
	Requests    int    `json:"requests"`
	Timeout     int    `json:"timeout"`
}

// TroubleshootReq 故障排除
type TroubleshootReq struct {
	URL string `json:"url" binding:"required"`
}

// ExportReq 数据导出
type ExportReq struct {
	Dataset  string `json:"dataset" form:"dataset" binding:"required"`
	Format   string `json:"format" form:"format" binding:"required"`
	Month    string `json:"month" form:"month"`
	Provider string `json:"provider" form:"provider"`
	Type     string `json:"type" form:"type"`
	Start    string `json:"start" form:"start"`
	End      string `json:"end" form:"end"`
}
