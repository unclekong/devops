package ops

import (
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	opsmodel "github.com/flipped-aurora/gin-vue-admin/server/model/ops"
	"github.com/flipped-aurora/gin-vue-admin/server/service/ops/provider"
)

type ToolboxService struct{}

// PurgeCDN 刷新 CDN 缓存
func (s *ToolboxService) PurgeCDN(req opsmodel.PurgeCacheReq) (map[string]any, error) {
	var account opsmodel.CloudAccount
	err := global.GVA_DB.Where("provider = ? AND enabled = ?", req.Provider, true).First(&account).Error
	if err != nil {
		account = opsmodel.CloudAccount{Provider: req.Provider, Name: req.Zone}
	}
	adapter := provider.Get(req.Provider)
	message, purgeErr := adapter.PurgeCache(account, req.Zone, req.URLs, req.Everything)
	mock := false
	if purgeErr != nil {
		if errors.Is(purgeErr, provider.ErrNotConfigured) || err != nil {
			mock = true
			message, purgeErr = provider.Get("mock").PurgeCache(account, req.Zone, req.URLs, req.Everything)
		}
		if purgeErr != nil {
			return nil, purgeErr
		}
	}
	return map[string]any{"message": message, "mock": mock, "provider": req.Provider, "zone": req.Zone}, nil
}

var numberPattern = regexp.MustCompile(`\d+`)

// AnalyzeLog 日志分析
func (s *ToolboxService) AnalyzeLog(content string) (map[string]any, error) {
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	levelCount := map[string]int{"ERROR": 0, "WARN": 0, "INFO": 0, "DEBUG": 0}
	topMessages := map[string]int{}
	samples := make([]string, 0)
	timeline := map[string]int{}
	nonEmpty := 0
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		nonEmpty++
		upper := strings.ToUpper(trimmed)
		level := ""
		switch {
		case strings.Contains(upper, "ERROR") || strings.Contains(upper, "FATAL") || strings.Contains(upper, "PANIC"):
			level = "ERROR"
		case strings.Contains(upper, "WARN"):
			level = "WARN"
		case strings.Contains(upper, "DEBUG") || strings.Contains(upper, "TRACE"):
			level = "DEBUG"
		default:
			level = "INFO"
		}
		levelCount[level]++
		if level == "ERROR" {
			normalized := numberPattern.ReplaceAllString(trimmed, "#")
			if len(normalized) > 160 {
				normalized = normalized[:160]
			}
			topMessages[normalized]++
			if len(samples) < 20 {
				samples = append(samples, trimmed)
			}
		}
		if len(trimmed) >= 16 && (trimmed[4] == '-' || strings.HasPrefix(trimmed, "[")) {
			key := trimmed[:16]
			timeline[key]++
		}
	}
	type messageCount struct {
		Message string `json:"message"`
		Count   int    `json:"count"`
	}
	top := make([]messageCount, 0, len(topMessages))
	for k, v := range topMessages {
		top = append(top, messageCount{Message: k, Count: v})
	}
	sort.Slice(top, func(i, j int) bool { return top[i].Count > top[j].Count })
	if len(top) > 10 {
		top = top[:10]
	}
	timelineList := make([]map[string]any, 0, len(timeline))
	for k, v := range timeline {
		timelineList = append(timelineList, map[string]any{"time": k, "count": v})
	}
	sort.Slice(timelineList, func(i, j int) bool { return timelineList[i]["time"].(string) < timelineList[j]["time"].(string) })
	return map[string]any{
		"totalLines": nonEmpty,
		"levels":     levelCount,
		"topErrors":  top,
		"samples":    samples,
		"timeline":   timelineList,
	}, nil
}

// DiagnoseRequest 请求诊断
func (s *ToolboxService) DiagnoseRequest(req opsmodel.DiagnoseReq) (map[string]any, error) {
	method := strings.ToUpper(req.Method)
	if method == "" {
		method = http.MethodGet
	}
	parsed, err := url.Parse(req.URL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return nil, errors.New("请输入合法的 http/https 地址")
	}
	return s.diagnoseWithTrace(method, req, time.Now())
}

// diagnoseWithTrace 使用 httptrace 采集各阶段耗时
func (s *ToolboxService) diagnoseWithTrace(method string, req opsmodel.DiagnoseReq, start time.Time) (map[string]any, error) {
	var dnsStart, connStart, tlsStart time.Time
	var dnsCost, connCost, tlsCost time.Duration
	httpReq, err := http.NewRequest(method, req.URL, strings.NewReader(req.Body))
	if err != nil {
		return nil, err
	}
	var gotFirst time.Time
	trace := &httptrace.ClientTrace{
		DNSStart:             func(httptrace.DNSStartInfo) { dnsStart = time.Now() },
		DNSDone:              func(httptrace.DNSDoneInfo) { if !dnsStart.IsZero() { dnsCost = time.Since(dnsStart) } },
		ConnectStart:         func(string, string) { connStart = time.Now() },
		ConnectDone:          func(string, string, error) { if !connStart.IsZero() { connCost = time.Since(connStart) } },
		TLSHandshakeStart:    func() { tlsStart = time.Now() },
		TLSHandshakeDone:     func(_ tls.ConnectionState, _ error) { if !tlsStart.IsZero() { tlsCost = time.Since(tlsStart) } },
		GotFirstResponseByte: func() { gotFirst = time.Now() },
	}
	httpReq = httpReq.WithContext(httptrace.WithClientTrace(httpReq.Context(), trace))
	for k, v := range req.Headers {
		httpReq.Header.Set(k, v)
	}
	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		return map[string]any{"ok": false, "error": err.Error(), "totalMs": time.Since(start).Milliseconds()}, nil
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	ttfb := int64(-1)
	if !gotFirst.IsZero() {
		ttfb = gotFirst.Sub(start).Milliseconds()
	}
	headers := map[string]string{}
	for k := range resp.Header {
		headers[k] = resp.Header.Get(k)
	}
	return map[string]any{
		"ok":          true,
		"status":      resp.StatusCode,
		"statusText":  resp.Status,
		"protocol":    resp.Proto,
		"remoteAddr":  resp.Request.URL.Host,
		"timings": map[string]any{
			"dnsMs":     dnsCost.Milliseconds(),
			"connectMs": connCost.Milliseconds(),
			"tlsMs":     tlsCost.Milliseconds(),
			"ttfbMs":    ttfb,
			"totalMs":   time.Since(start).Milliseconds(),
		},
		"headers":     headers,
		"bodySnippet": string(body),
		"contentType": resp.Header.Get("Content-Type"),
	}, nil
}

// LookupDNS DNS 解析诊断
func (s *ToolboxService) LookupDNS(domain string) (map[string]any, error) {
	domain = strings.TrimSpace(domain)
	if domain == "" {
		return nil, errors.New("域名不能为空")
	}
	start := time.Now()
	addrs, err := net.LookupHost(domain)
	hostCost := time.Since(start)
	if err != nil {
		return map[string]any{"ok": false, "error": err.Error(), "costMs": hostCost.Milliseconds()}, nil
	}
	cname, _ := net.LookupCNAME(domain)
	mx, _ := net.LookupMX(domain)
	ns, _ := net.LookupNS(domain)
	txt, _ := net.LookupTXT(domain)
	records := make([]map[string]string, 0)
	for _, a := range addrs {
		records = append(records, map[string]string{"type": "A/AAAA", "value": a})
	}
	if cname != "" {
		records = append(records, map[string]string{"type": "CNAME", "value": cname})
	}
	for _, m := range mx {
		records = append(records, map[string]string{"type": "MX", "value": fmt.Sprintf("%s (priority %d)", m.Host, m.Pref)})
	}
	for _, n := range ns {
		records = append(records, map[string]string{"type": "NS", "value": n.Host})
	}
	for _, t := range txt {
		records = append(records, map[string]string{"type": "TXT", "value": t})
	}
	return map[string]any{"ok": true, "domain": domain, "records": records, "costMs": hostCost.Milliseconds()}, nil
}

// CheckPort 端口连通性检测
func (s *ToolboxService) CheckPort(req opsmodel.PortCheckReq) (map[string]any, error) {
	timeout := req.Timeout
	if timeout <= 0 || timeout > 30 {
		timeout = 5
	}
	start := time.Now()
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(req.Host, fmt.Sprintf("%d", req.Port)), time.Duration(timeout)*time.Second)
	cost := time.Since(start).Milliseconds()
	if err != nil {
		return map[string]any{"ok": false, "host": req.Host, "port": req.Port, "costMs": cost, "error": err.Error()}, nil
	}
	_ = conn.Close()
	return map[string]any{"ok": true, "host": req.Host, "port": req.Port, "costMs": cost}, nil
}

// Benchmark 简单 HTTP 压测
func (s *ToolboxService) Benchmark(req opsmodel.BenchmarkReq) (map[string]any, error) {
	parsed, err := url.Parse(req.URL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return nil, errors.New("请输入合法的 http/https 地址")
	}
	concurrency := req.Concurrency
	if concurrency <= 0 {
		concurrency = 10
	}
	if concurrency > 50 {
		concurrency = 50
	}
	requests := req.Requests
	if requests <= 0 {
		requests = 100
	}
	if requests > 1000 {
		requests = 1000
	}
	timeout := req.Timeout
	if timeout <= 0 || timeout > 60 {
		timeout = 15
	}
	client := &http.Client{Timeout: time.Duration(timeout) * time.Second}
	latencies := make([]int64, 0, requests)
	var errCount int64
	var statusOK int64
	var mu sync.Mutex
	jobs := make(chan struct{}, requests)
	start := time.Now()
	var wg sync.WaitGroup
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range jobs {
				reqStart := time.Now()
				resp, err := client.Get(req.URL)
				cost := time.Since(reqStart).Milliseconds()
				mu.Lock()
				latencies = append(latencies, cost)
				mu.Unlock()
				if err != nil {
					atomic.AddInt64(&errCount, 1)
					continue
				}
				_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
				_ = resp.Body.Close()
				if resp.StatusCode >= 200 && resp.StatusCode < 400 {
					atomic.AddInt64(&statusOK, 1)
				}
			}
		}()
	}
	for i := 0; i < requests; i++ {
		jobs <- struct{}{}
	}
	close(jobs)
	wg.Wait()
	totalCost := time.Since(start)
	sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })
	percentile := func(p float64) int64 {
		if len(latencies) == 0 {
			return 0
		}
		idx := int(float64(len(latencies)) * p)
		if idx >= len(latencies) {
			idx = len(latencies) - 1
		}
		return latencies[idx]
	}
	var avg int64
	for _, v := range latencies {
		avg += v
	}
	if len(latencies) > 0 {
		avg /= int64(len(latencies))
	}
	rps := 0.0
	if totalCost.Seconds() > 0 {
		rps = float64(requests) / totalCost.Seconds()
	}
	return map[string]any{
		"requests":    requests,
		"concurrency": concurrency,
		"success":     atomic.LoadInt64(&statusOK),
		"errors":      atomic.LoadInt64(&errCount),
		"durationMs":  totalCost.Milliseconds(),
		"rps":         round2(rps),
		"latency": map[string]any{
			"min": latencies[0], "avg": avg, "p50": percentile(0.50),
			"p90": percentile(0.90), "p99": percentile(0.99), "max": latencies[len(latencies)-1],
		},
	}, nil
}

// Troubleshoot 故障排除（DNS/TCP/TLS/HTTP 组合诊断）
func (s *ToolboxService) Troubleshoot(req opsmodel.TroubleshootReq) (map[string]any, error) {
	parsed, err := url.Parse(req.URL)
	if err != nil || parsed.Host == "" {
		return nil, errors.New("请输入合法的 URL")
	}
	host := parsed.Hostname()
	port := 80
	if parsed.Scheme == "https" {
		port = 443
	}
	if parsed.Port() != "" {
		_, _ = fmt.Sscanf(parsed.Port(), "%d", &port)
	}
	steps := make([]map[string]any, 0, 4)
	dns, dnsErr := s.LookupDNS(host)
	steps = append(steps, map[string]any{"step": "DNS 解析", "ok": dnsErr == nil && dns["ok"] == true, "detail": dns})
	portRes, _ := s.CheckPort(opsmodel.PortCheckReq{Host: host, Port: port, Timeout: 5})
	steps = append(steps, map[string]any{"step": fmt.Sprintf("TCP %d 端口", port), "ok": portRes["ok"], "detail": portRes})
	httpRes, httpErr := s.DiagnoseRequest(opsmodel.DiagnoseReq{Method: "GET", URL: req.URL})
	steps = append(steps, map[string]any{"step": "HTTP 请求", "ok": httpErr == nil && httpRes["ok"] == true, "detail": httpRes})
	suggestions := make([]string, 0)
	if dnsErr != nil || dns["ok"] != true {
		suggestions = append(suggestions, "DNS 解析失败：请检查域名拼写、DNS 服务商解析记录与本地 DNS 配置")
	}
	if portRes["ok"] != true {
		suggestions = append(suggestions, "端口不可达：请检查安全组/防火墙、服务监听状态与网络链路")
	}
	if httpErr != nil || httpRes["ok"] != true {
		suggestions = append(suggestions, "HTTP 请求异常：请检查 Web 服务状态、证书有效期与后端上游健康状态")
	}
	if len(suggestions) == 0 {
		suggestions = append(suggestions, "各链路检测正常，如仍有问题请检查应用日志与后端依赖")
	}
	return map[string]any{"target": req.URL, "steps": steps, "suggestions": suggestions}, nil
}
