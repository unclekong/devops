package ops

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	opsmodel "github.com/flipped-aurora/gin-vue-admin/server/model/ops"
)

var dohEndpoints = []string{
	"https://dns.alidns.com/resolve",
	"https://cloudflare-dns.com/dns-query",
}

// DNSTrace 查询域名的解析链路：递归解析 -> CNAME -> 权威 DNS -> 本地记录
func (s *ResourceService) DNSTrace(domain string) (map[string]any, error) {
	domain = normalizeDomain(domain)
	if domain == "" {
		return nil, errors.New("请输入需要查询的域名")
	}
	steps := make([]map[string]any, 0, 4)

	// 1. 递归解析（优先 DoH，失败后回退本地 DNS）
	start := time.Now()
	ips, _ := lookupDoHHost(domain)
	detail := "通过 DoH 解析 " + domain
	if len(ips) == 0 {
		lookupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		systemIPs, err := net.DefaultResolver.LookupHost(lookupCtx, domain)
		cancel()
		if err != nil {
			detail = "解析失败: " + err.Error()
		} else {
			ips = systemIPs
			detail = "通过本地 DNS 递归服务器解析 " + domain
		}
	}
	steps = append(steps, map[string]any{
		"step":   "递归解析",
		"ok":     len(ips) > 0,
		"costMs": time.Since(start).Milliseconds(),
		"detail": detail,
		"data":   ips,
	})

	// 2. CNAME 链路
	cnameChain := make([]string, 0)
	start = time.Now()
	if chain, ok := lookupDoHCNAME(domain); ok {
		cnameChain = chain
	} else {
		cnameCtx, cancelCname := context.WithTimeout(context.Background(), 4*time.Second)
		if cname, cnameErr := net.DefaultResolver.LookupCNAME(cnameCtx, domain); cnameErr == nil {
			final := strings.TrimSuffix(cname, ".")
			if !strings.EqualFold(final, domain) {
				cnameChain = append(cnameChain, domain, final)
			}
		}
		cancelCname()
	}
	cnameDetail := "未发现 CNAME 记录，直接解析到 A/AAAA 记录"
	if len(cnameChain) > 0 {
		cnameDetail = "CNAME 指向: " + strings.Join(cnameChain, " → ")
	}
	steps = append(steps, map[string]any{
		"step":   "CNAME 链路",
		"ok":     true,
		"costMs": time.Since(start).Milliseconds(),
		"detail": cnameDetail,
		"data":   cnameChain,
	})

	// 3. 权威 DNS
	start = time.Now()
	var zone string
	var nameservers []string
	if dohZone, dohNS, ok := lookupDoHNS(domain); ok {
		zone, nameservers = dohZone, dohNS
	} else {
		nsCtx, cancelNS := context.WithTimeout(context.Background(), 5*time.Second)
		zone, nameservers = lookupAuthoritativeNS(nsCtx, net.DefaultResolver, domain)
		cancelNS()
	}
	nsDetail := "未查询到权威 NS 记录"
	if len(nameservers) > 0 {
		nsDetail = "权威 DNS: " + strings.Join(nameservers, ", ")
	}
	steps = append(steps, map[string]any{
		"step":   "权威 DNS",
		"ok":     len(nameservers) > 0,
		"costMs": time.Since(start).Milliseconds(),
		"detail": nsDetail,
		"data":   nameservers,
	})

	// 4. 平台内解析记录比对
	localRecords := make([]opsmodel.DNSRecord, 0)
	query := global.GVA_DB.Model(&opsmodel.DNSRecord{})
	if zone != "" && zone != domain {
		query = query.Where("zone_name = ? OR zone_name = ?", domain, zone)
	} else {
		query = query.Where("zone_name = ?", domain)
	}
	_ = query.Order("zone_name asc, name asc").Limit(50).Find(&localRecords).Error
	steps = append(steps, map[string]any{
		"step":   "平台解析记录",
		"ok":     true,
		"costMs": 0,
		"detail": "平台内匹配到 " + strconv.Itoa(len(localRecords)) + " 条解析记录",
		"data":   localRecords,
	})

	suggestions := make([]string, 0)
	if len(ips) == 0 {
		suggestions = append(suggestions, "递归解析失败：请检查域名是否拼写正确、域名是否已注册并配置解析")
	}
	if len(nameservers) == 0 {
		suggestions = append(suggestions, "未查询到权威 NS：请确认域名 NS 记录已正确指向云解析服务商")
	}
	if len(localRecords) == 0 {
		suggestions = append(suggestions, "平台内未找到该域名的解析记录，可先在 DNS 记录中同步或新增")
	}
	if len(suggestions) == 0 {
		suggestions = append(suggestions, "解析链路查询正常")
	}

	return map[string]any{
		"domain":       domain,
		"zone":         zone,
		"resolvedIPs":  ips,
		"cnameChain":   cnameChain,
		"nameservers":  nameservers,
		"localRecords": localRecords,
		"steps":        steps,
		"suggestions":  suggestions,
		"traceAt":      time.Now().Format("2006-01-02 15:04:05"),
	}, nil
}

func normalizeDomain(raw string) string {
	value := strings.TrimSpace(raw)
	if value == "" {
		return ""
	}
	value = strings.TrimPrefix(value, "http://")
	value = strings.TrimPrefix(value, "https://")
	if idx := strings.Index(value, "/"); idx >= 0 {
		value = value[:idx]
	}
	if idx := strings.Index(value, ":"); idx >= 0 {
		value = value[:idx]
	}
	return strings.TrimSuffix(value, ".")
}

func lookupAuthoritativeNS(ctx context.Context, resolver *net.Resolver, domain string) (string, []string) {
	labels := strings.Split(domain, ".")
	for i := 0; i < len(labels)-1; i++ {
		zone := strings.Join(labels[i:], ".")
		nsRecords, err := resolver.LookupNS(ctx, zone)
		if err == nil && len(nsRecords) > 0 {
			servers := make([]string, 0, len(nsRecords))
			for _, item := range nsRecords {
				servers = append(servers, strings.TrimSuffix(item.Host, "."))
			}
			return zone, servers
		}
	}
	return "", nil
}

type dohAnswer struct {
	Name string `json:"name"`
	Type int    `json:"type"`
	TTL  int    `json:"ttl"`
	Data string `json:"data"`
}

type dohResponse struct {
	Status int         `json:"Status"`
	Answer []dohAnswer `json:"Answer"`
}

func dohQuery(name string, qtype int) ([]dohAnswer, error) {
	var lastErr error
	for _, endpoint := range dohEndpoints {
		answers, err := dohQueryAt(endpoint, name, qtype)
		if err == nil {
			return answers, nil
		}
		lastErr = err
	}
	if lastErr == nil {
		lastErr = errors.New("DoH 查询失败")
	}
	return nil, lastErr
}

func dohQueryAt(endpoint, name string, qtype int) ([]dohAnswer, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	target := fmt.Sprintf("%s?name=%s&type=%d", endpoint, url.QueryEscape(name), qtype)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/dns-json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("DoH 响应状态码 %d", resp.StatusCode)
	}
	var result dohResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	if result.Status != 0 {
		return nil, fmt.Errorf("DoH 查询失败，状态码 %d", result.Status)
	}
	return result.Answer, nil
}

// lookupDoHHost 通过 DoH 查询 A/AAAA 记录
func lookupDoHHost(domain string) ([]string, bool) {
	ips := make([]string, 0, 4)
	reached := false
	for _, qtype := range []int{1, 28} {
		answers, err := dohQuery(domain, qtype)
		if err != nil {
			continue
		}
		reached = true
		for _, ans := range answers {
			if ans.Type == 1 || ans.Type == 28 {
				ips = append(ips, ans.Data)
			}
		}
	}
	return ips, reached
}

// lookupDoHCNAME 通过 DoH 追踪 CNAME 链路
func lookupDoHCNAME(domain string) ([]string, bool) {
	chain := make([]string, 0, 3)
	current := domain
	reached := false
	for i := 0; i < 5; i++ {
		answers, err := dohQuery(current, 5)
		if err != nil {
			return chain, reached
		}
		reached = true
		next := ""
		for _, ans := range answers {
			if ans.Type == 5 {
				next = strings.TrimSuffix(ans.Data, ".")
				break
			}
		}
		if next == "" || strings.EqualFold(next, current) {
			break
		}
		if len(chain) == 0 {
			chain = append(chain, current)
		}
		chain = append(chain, next)
		current = next
	}
	return chain, reached
}

// lookupDoHNS 通过 DoH 逐级查询权威 NS
func lookupDoHNS(domain string) (string, []string, bool) {
	reached := false
	labels := strings.Split(domain, ".")
	for i := 0; i < len(labels)-1; i++ {
		zone := strings.Join(labels[i:], ".")
		answers, err := dohQuery(zone, 2)
		if err != nil {
			continue
		}
		reached = true
		servers := make([]string, 0, len(answers))
		for _, ans := range answers {
			if ans.Type == 2 {
				servers = append(servers, strings.TrimSuffix(ans.Data, "."))
			}
		}
		if len(servers) > 0 {
			return zone, servers, true
		}
	}
	return "", nil, reached
}
