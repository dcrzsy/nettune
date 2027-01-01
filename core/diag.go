package core

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// DiagItem 单条诊断结果
type DiagItem struct {
	Group   string            `json:"group"`
	Name    string            `json:"name"`
	Status  string            `json:"status"` // pass | warn | fail | skip
	Summary string            `json:"summary"`
	Detail  string            `json:"detail,omitempty"`
	Extra   map[string]string `json:"extra,omitempty"`
}

// DiagGroup 分组
type DiagGroup struct {
	Title string     `json:"title"`
	Items []DiagItem `json:"items"`
}

// DiagRemedy 修复建议
type DiagRemedy struct {
	Severity string   `json:"severity"` // fail | warn | info
	Problem  string   `json:"problem"`
	Reason   string   `json:"reason"`
	Steps    []string `json:"steps"` // flushdns | renewdhcp | restartnm | resetiface
	Skip     string   `json:"skip,omitempty"`
}

// Diagnosis 完整诊断结果
type Diagnosis struct {
	Verdict  string       `json:"verdict"` // ok | warn | fail
	Headline string       `json:"headline"`
	Subline  string       `json:"subline"`
	Passed   int          `json:"passed"`
	Warned   int          `json:"warned"`
	Failed   int          `json:"failed"`
	Skipped  int          `json:"skipped"`
	Groups   []DiagGroup  `json:"groups"`
	Remedies []DiagRemedy `json:"remedies"`
}

const (
	diagGroupLink = "基础链路"
	diagGroupDNS  = "域名解析"
	diagGroupWAN  = "外网连通"
	diagGroupApp  = "应用层"
	diagGroupEnv  = "代理与安全"
)

var pingRttRegex = regexp.MustCompile(`=\s*([\d.]+)/([\d.]+)/([\d.]+)/([\d.]+)`)

type pingResult struct {
	OK     bool
	Loss   string
	MinMs  float64
	AvgMs  float64
	MaxMs  float64
	MdevMs float64
	Detail string
}

func pingProbe(host string, count, waitSec int, extra ...string) pingResult {
	args := []string{"-c", strconv.Itoa(count), "-W", strconv.Itoa(waitSec)}
	args = append(args, extra...)
	args = append(args, host)
	code, stdout, stderr := runCmdTimeout(time.Duration(count*waitSec+5)*time.Second, "ping", args...)
	res := pingResult{Detail: strings.TrimSpace(stdout + stderr)}
	if code == 0 {
		res.OK = true
	}
	if m := lossRegex.FindStringSubmatch(res.Detail); len(m) > 1 {
		res.Loss = m[1] + "%"
	}
	if m := pingRttRegex.FindStringSubmatch(res.Detail); len(m) > 4 {
		res.MinMs, _ = strconv.ParseFloat(m[1], 64)
		res.AvgMs, _ = strconv.ParseFloat(m[2], 64)
		res.MaxMs, _ = strconv.ParseFloat(m[3], 64)
		res.MdevMs, _ = strconv.ParseFloat(m[4], 64)
	}
	return res
}

// queryDNSDirect 直接向指定 DNS 服务器查询，返回地址与耗时
func queryDNSDirect(server, host string, timeout time.Duration) ([]string, time.Duration, error) {
	if !strings.Contains(server, ":") {
		server = net.JoinHostPort(server, "53")
	}
	r := &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			d := net.Dialer{Timeout: timeout}
			return d.DialContext(ctx, "udp", server)
		},
	}
	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	addrs, err := r.LookupHost(ctx, host)
	return addrs, time.Since(start), err
}

// effectiveDNSServers 返回实际用于查询的 DNS 服务器（处理 systemd-resolved 的 127.0.0.53 占位）
func effectiveDNSServers() (config []string, effective []string) {
	config = GetDNSServers()
	config = dedupeStrings(config)
	allLoop := len(config) > 0
	effective = config
	for _, s := range config {
		if !isLoopbackIP(s) {
			allLoop = false
			break
		}
	}
	// 127.0.0.53 是 systemd-resolved 的存根，真正上游要问 resolvectl
	if len(config) == 0 || allLoop {
		var upstream []string
		if _, out, _ := runCmd("resolvectl", "status"); out != "" {
			for _, line := range strings.Split(out, "\n") {
				t := strings.TrimSpace(line)
				if strings.HasPrefix(t, "DNS Servers:") || strings.HasPrefix(t, "Current DNS Server:") {
					t = t[strings.Index(t, ":")+1:]
					for _, f := range strings.Fields(t) {
						f = strings.TrimSpace(f)
						if ip := net.ParseIP(f); ip != nil && !isLoopbackIP(f) {
							upstream = append(upstream, f)
						}
					}
				}
			}
		}
		upstream = dedupeStrings(upstream)
		if len(upstream) > 0 {
			effective = upstream
		}
	}
	return
}

func isLoopbackIP(s string) bool {
	ip := net.ParseIP(s)
	return ip != nil && ip.IsLoopback()
}

func dedupeStrings(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}

type defaultRoute struct {
	Gateway string
	Iface   string
	Metric  string
	Raw     string
}

func listDefaultRoutes() []defaultRoute {
	_, out, _ := runCmd("ip", "route", "show", "default")
	var routes []defaultRoute
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Fields(line)
		r := defaultRoute{Raw: line}
		for i, p := range parts {
			switch p {
			case "via":
				if i+1 < len(parts) {
					r.Gateway = parts[i+1]
				}
			case "dev":
				if i+1 < len(parts) {
					r.Iface = parts[i+1]
				}
			case "metric":
				if i+1 < len(parts) {
					r.Metric = parts[i+1]
				}
			}
		}
		routes = append(routes, r)
	}
	return routes
}

// detectTunnels 检测常见 VPN/隧道接口
func detectTunnels() []string {
	nifs, err := net.Interfaces()
	if err != nil {
		return nil
	}
	var found []string
	for _, nif := range nifs {
		name := strings.ToLower(nif.Name)
		if strings.HasPrefix(name, "tun") || strings.HasPrefix(name, "tap") ||
			strings.HasPrefix(name, "wg") || strings.HasPrefix(name, "tailscale") ||
			strings.HasPrefix(name, "utun") || strings.HasPrefix(name, "ppp") ||
			strings.HasPrefix(name, "zt") {
			if nif.Flags&net.FlagUp != 0 {
				found = append(found, nif.Name)
			}
		}
	}
	return found
}

// detectLocalProxyPorts 探测本机常见代理端口是否在监听
func detectLocalProxyPorts() []string {
	candidates := []int{7890, 7891, 1080, 10808, 10809, 8889, 8080, 8118}
	var listening []string
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, port := range candidates {
		port := port
		wg.Add(1)
		go func() {
			defer wg.Done()
			conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 250*time.Millisecond)
			if err == nil {
				conn.Close()
				mu.Lock()
				listening = append(listening, strconv.Itoa(port))
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	return listening
}

func detectProxyConfig() []string {
	var found []string
	for _, k := range []string{"http_proxy", "https_proxy", "all_proxy", "HTTP_PROXY", "HTTPS_PROXY", "ALL_PROXY"} {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			found = append(found, fmt.Sprintf("环境变量 %s=%s", k, v))
		}
	}
	if data, err := os.ReadFile("/etc/environment"); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			t := strings.TrimSpace(line)
			lower := strings.ToLower(t)
			if strings.HasPrefix(lower, "http_proxy=") || strings.HasPrefix(lower, "https_proxy=") || strings.HasPrefix(lower, "all_proxy=") {
				found = append(found, "/etc/environment: "+t)
			}
		}
	}
	if data, err := os.ReadFile("/etc/profile.d/proxy.sh"); err == nil && strings.TrimSpace(string(data)) != "" {
		found = append(found, "/etc/profile.d/proxy.sh 存在代理配置")
	}
	return dedupeStrings(found)
}

func checkHostsHijack(domains []string) []string {
	data, err := os.ReadFile("/etc/hosts")
	if err != nil {
		return nil
	}
	var hits []string
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		for _, d := range domains {
			for _, f := range fields[1:] {
				if strings.EqualFold(f, d) || strings.EqualFold(f, "www."+d) {
					hits = append(hits, line)
				}
			}
		}
	}
	return hits
}

// resolveViaSystem 用系统解析器解析并测耗时
func resolveViaSystem(host string, timeout time.Duration) ([]string, time.Duration) {
	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	addrs, err := net.DefaultResolver.LookupHost(ctx, host)
	elapsed := time.Since(start)
	if err != nil {
		return nil, elapsed
	}
	return addrs, elapsed
}

type httpProbeResult struct {
	OK         bool
	Status     int
	LatencyMs  int64
	FinalURL   string
	Err        string
	TLSExpiry  time.Time
	TLSErr     string
	CertIssuer string
	ServerDate time.Time
}

func httpProbe(rawURL string, timeout time.Duration) httpProbeResult {
	start := time.Now()
	client := &http.Client{Timeout: timeout}
	resp, err := client.Get(rawURL)
	res := httpProbeResult{}
	if err != nil {
		res.Err = err.Error()
		// 区分证书类错误
		if strings.Contains(res.Err, "x509") || strings.Contains(res.Err, "certificate") {
			res.TLSErr = "证书校验失败: " + res.Err
		}
		return res
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, io.LimitReader(resp.Body, 64*1024))
	res.Status = resp.StatusCode
	res.LatencyMs = time.Since(start).Milliseconds()
	res.FinalURL = resp.Request.URL.String()
	if resp.TLS != nil && len(resp.TLS.PeerCertificates) > 0 {
		cert := resp.TLS.PeerCertificates[0]
		res.TLSExpiry = cert.NotAfter
		res.CertIssuer = cert.Issuer.CommonName
		if len(cert.Issuer.Organization) > 0 {
			res.CertIssuer = cert.Issuer.Organization[0]
		}
	}
	if d := resp.Header.Get("Date"); d != "" {
		if t, err := http.ParseTime(d); err == nil {
			res.ServerDate = t
		}
	}
	// 只要能收到 HTTP 响应就说明链路是通的；5xx 属于远端服务异常
	res.OK = resp.StatusCode > 0
	return res
}

// checkMTU 通过带 DF 标志的大包 ping 网关探测路径 MTU
func checkMTU(host string) (ok bool, mtu int, tested int) {
	if host == "" {
		return false, 0, 0
	}
	// 依次尝试 payload 1472(1500 MTU) / 1452(1480) / 1400(1428) / 1300(1328)
	payloads := []int{1472, 1452, 1400, 1300}
	first := true
	for _, p := range payloads {
		r := pingProbe(host, 2, 2, "-M", "do", "-s", strconv.Itoa(p))
		if first {
			tested = p + 28
			first = false
		}
		if r.OK {
			return true, p + 28, tested
		}
		if strings.Contains(strings.ToLower(r.Detail), "packet too big") || strings.Contains(strings.ToLower(r.Detail), "mtu") {
			// 尝试解析建议 MTU
			if m := regexp.MustCompile(`MTU of (\d+)`).FindStringSubmatch(r.Detail); len(m) > 1 {
				if v, err := strconv.Atoi(m[1]); err == nil {
					return true, v, tested
				}
			}
		}
	}
	return false, 0, tested
}

func readSysFileTrim(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func parseCARrier(iface string) string {
	v := readSysFileTrim(filepath.Join("/sys/class/net", iface, "carrier"))
	if v == "" {
		return "unknown"
	}
	return v
}

// RunDiagnosis 执行完整网络诊断
func RunDiagnosis() Diagnosis {
	var items []DiagItem
	var mu sync.Mutex
	add := func(it DiagItem) {
		mu.Lock()
		items = append(items, it)
		mu.Unlock()
	}

	gw := GetDefaultGateway()
	routes := listDefaultRoutes()
	dnsConfig, dnsEffective := effectiveDNSServers()

	// ---------- 基础链路 ----------
	// 1. 默认路由
	if gw.Gateway == "" && gw.Iface == "" {
		add(DiagItem{
			Group: diagGroupLink, Name: "默认路由", Status: "fail",
			Summary: "未配置默认路由，无法访问外网",
			Detail:  "路由表里没有 default 条目，通常是未连接网络、DHCP 未拿到地址，或 VPN/代理软件改坏了路由。",
		})
	} else if len(routes) > 1 {
		add(DiagItem{
			Group: diagGroupLink, Name: "默认路由", Status: "warn",
			Summary: fmt.Sprintf("存在 %d 条默认路由（多出口）", len(routes)),
			Detail:  strings.Join(func() []string { var s []string; for _, r := range routes { s = append(s, r.Raw) }; return s }(), "\n"),
			Extra:   map[string]string{"出口网卡": gw.Iface, "网关": gw.Gateway, "Metric": gw.Metric},
		})
	} else {
		add(DiagItem{
			Group: diagGroupLink, Name: "默认路由", Status: "pass",
			Summary: fmt.Sprintf("经 %s 指向网关 %s", orNA(gw.Iface), orNA(gw.Gateway)),
			Extra:   map[string]string{"出口网卡": gw.Iface, "网关": gw.Gateway, "Metric": gw.Metric},
		})
	}

	// 2. 出口网卡状态 / IP 配置
	if gw.Iface != "" {
		oper := getOperstate(gw.Iface)
		carrier := parseCARrier(gw.Iface)
		if oper != "UP" && oper != "UNKNOWN" {
			add(DiagItem{
				Group: diagGroupLink, Name: "出口网卡", Status: "fail",
				Summary: fmt.Sprintf("%s 链路状态 %s", gw.Iface, oper),
				Detail:  "网卡没有处于 UP 状态，可能是网线未插好、WiFi 未连接或网卡被禁用。",
			})
		} else if carrier == "0" {
			add(DiagItem{
				Group: diagGroupLink, Name: "出口网卡", Status: "fail",
				Summary: fmt.Sprintf("%s 无物理链路（carrier=0）", gw.Iface),
				Detail:  "系统认为网卡已启用，但没有检测到物理连接（网线/WiFi 链路断开）。",
			})
		} else {
			add(DiagItem{
				Group: diagGroupLink, Name: "出口网卡", Status: "pass",
				Summary: fmt.Sprintf("%s 状态 %s", gw.Iface, oper),
			})
		}
	}

	// 3. IP 配置（APIPA / 无地址）
	var ips []string
	if gw.Iface != "" {
		if iface, err := net.InterfaceByName(gw.Iface); err == nil {
			if addrs, err := iface.Addrs(); err == nil {
				for _, a := range addrs {
					ips = append(ips, a.String())
				}
			}
		}
	}
	var apipa bool
	for _, a := range ips {
		if strings.HasPrefix(a, "169.254.") {
			apipa = true
		}
	}
	if len(ips) == 0 && gw.Iface != "" {
		add(DiagItem{
			Group: diagGroupLink, Name: "IP 配置", Status: "fail",
			Summary: "出口网卡没有 IP 地址",
			Detail:  "DHCP 未获取到地址，或网卡被手动配置为无地址。",
		})
	} else if apipa {
		add(DiagItem{
			Group: diagGroupLink, Name: "IP 配置", Status: "fail",
			Summary: "拿到 169.254.x.x 自动私有地址（DHCP 失败）",
			Detail:  "说明 DHCP 服务器没有响应，需要续期租约或重启 NetworkManager。",
			Extra:   map[string]string{"IP": strings.Join(ips, " ")},
		})
	} else if len(ips) > 0 {
		add(DiagItem{
			Group: diagGroupLink, Name: "IP 配置", Status: "pass",
			Summary: fmt.Sprintf("%s 已分配 %d 个地址", gw.Iface, len(ips)),
			Extra:   map[string]string{"IP": strings.Join(ips, " ")},
		})
	}

	// 4. 隧道 / VPN 接口
	tunnels := detectTunnels()
	if len(tunnels) > 0 {
		add(DiagItem{
			Group: diagGroupLink, Name: "隧道接口", Status: "pass",
			Summary: "检测到已启用的隧道：" + strings.Join(tunnels, ", "),
			Detail:  "存在 VPN/代理隧道接口，部分流量可能经隧道转发；若诊断异常可尝试先关闭 VPN 对比。",
		})
	} else {
		add(DiagItem{
			Group: diagGroupLink, Name: "隧道接口", Status: "skip",
			Summary: "未检测到 VPN 隧道接口",
		})
	}

	// 并发执行网络探测任务
	var wg sync.WaitGroup

	// 5. 网关可达性
	wg.Add(1)
	go func() {
		defer wg.Done()
		if gw.Gateway == "" {
			add(DiagItem{Group: diagGroupLink, Name: "网关可达性", Status: "skip", Summary: "无默认网关，跳过"})
			return
		}
		r := pingProbe(gw.Gateway, 3, 3)
		if r.OK && r.Loss != "100%" {
			summary := fmt.Sprintf("%s 可达", gw.Gateway)
			if r.AvgMs > 0 {
				summary += fmt.Sprintf(" · 平均 %.1f ms", r.AvgMs)
			}
			if r.Loss != "" {
				summary += " · 丢包 " + r.Loss
			}
			status := "pass"
			if r.Loss != "" && r.Loss != "0%" {
				status = "warn"
			}
			add(DiagItem{Group: diagGroupLink, Name: "网关可达性", Status: status, Summary: summary})
		} else {
			add(DiagItem{
				Group: diagGroupLink, Name: "网关可达性", Status: "fail",
				Summary: fmt.Sprintf("%s 不可达", gw.Gateway),
				Detail:  "网关 ping 不通，问题在局域网侧（网线/WiFi/路由器/DHCP）。",
				Extra:   map[string]string{"丢包": r.Loss},
			})
		}
	}()

	// 6. MTU 探测
	wg.Add(1)
	go func() {
		defer wg.Done()
		if gw.Gateway == "" {
			add(DiagItem{Group: diagGroupLink, Name: "路径 MTU", Status: "skip", Summary: "无默认网关，跳过"})
			return
		}
		ok, mtu, tested := checkMTU(gw.Gateway)
		if ok && mtu >= 1500 {
			add(DiagItem{Group: diagGroupLink, Name: "路径 MTU", Status: "pass", Summary: "支持 1500 字节标准包（未发现分片问题）"})
		} else if ok {
			add(DiagItem{
				Group: diagGroupLink, Name: "路径 MTU", Status: "warn",
				Summary: fmt.Sprintf("最大可通包约 %d 字节（小于 1500）", mtu),
				Detail:  "可能是 PPPoE 拨号或隧道封装的 MTU 限制，访问部分网站会卡住/打不开，可把网卡 MTU 调到该值。",
				Extra:   map[string]string{"探测起点": strconv.Itoa(tested)},
			})
		} else {
			add(DiagItem{
				Group: diagGroupLink, Name: "路径 MTU", Status: "warn",
				Summary: "大包（带 DF）全部不通",
				Detail:  "小包正常但大包不通，可能是 MTU 限制或 ICMP 被中间设备拦截。",
			})
		}
	}()

	// ---------- DNS 层 ----------
	// 7. DNS 配置
	if len(dnsConfig) == 0 {
		add(DiagItem{
			Group: diagGroupDNS, Name: "DNS 配置", Status: "fail",
			Summary: "/etc/resolv.conf 中没有 DNS 服务器",
			Detail:  "系统不知道向谁查询域名；可能是 NetworkManager/systemd-resolved 异常或 VPN 客户端清空了配置。",
		})
	} else if len(dnsEffective) == 0 || (len(dnsConfig) == 1 && isLoopbackIP(dnsConfig[0]) && len(dnsEffective) == 1 && isLoopbackIP(dnsEffective[0])) {
		add(DiagItem{
			Group: diagGroupDNS, Name: "DNS 配置", Status: "warn",
			Summary: "仅配置了本机存根 DNS（" + strings.Join(dnsConfig, ", ") + "），未发现上游",
			Detail:  "resolv.conf 指向 systemd-resolved 存根，但没有解析到上游 DNS 服务器。",
			Extra:   map[string]string{"系统 DNS": strings.Join(dnsConfig, " ")},
		})
	} else {
		add(DiagItem{
			Group: diagGroupDNS, Name: "DNS 配置", Status: "pass",
			Summary: fmt.Sprintf("使用 %s", strings.Join(dnsEffective, ", ")),
			Extra:   map[string]string{"resolv.conf": strings.Join(dnsConfig, " "), "实际查询": strings.Join(dnsEffective, " ")},
		})
	}

	// 8. 域名解析（多域名）
	domains := []string{"www.baidu.com", "www.qq.com", "www.bing.com"}
	type domRes struct {
		domain string
		ips    []string
		ms     int64
		ok     bool
	}
	domResults := make([]domRes, len(domains))
	for i, d := range domains {
		i, d := i, d
		wg.Add(1)
		go func() {
			defer wg.Done()
			addrs, elapsed := resolveViaSystem(d, 5*time.Second)
			domResults[i] = domRes{domain: d, ips: addrs, ms: elapsed.Milliseconds(), ok: len(addrs) > 0}
		}()
	}

	// 9. 各 DNS 服务器直连测试
	type dnsSrvRes struct {
		server string
		ips    []string
		ms     int64
		err    error
	}
	srvResults := make([]dnsSrvRes, len(dnsEffective))
	for i, srv := range dnsEffective {
		i, srv := i, srv
		wg.Add(1)
		go func() {
			defer wg.Done()
			ips, elapsed, err := queryDNSDirect(srv, "www.baidu.com", 4*time.Second)
			srvResults[i] = dnsSrvRes{server: srv, ips: ips, ms: elapsed.Milliseconds(), err: err}
		}()
	}

	// 10. 外网 ICMP
	wanTargets := []string{"223.5.5.5", "223.6.6.6", "1.1.1.1", "8.8.8.8"}
	wanPing := make([]pingResult, len(wanTargets))
	for i, t := range wanTargets {
		i, t := i, t
		wg.Add(1)
		go func() {
			defer wg.Done()
			wanPing[i] = pingProbe(t, 3, 3)
		}()
	}

	// 11. 外网 TCP 443
	tcpTargets := []string{"1.1.1.1:443", "8.8.8.8:443", "223.5.5.5:443"}
	tcpOK := make([]bool, len(tcpTargets))
	for i, t := range tcpTargets {
		i, t := i, t
		wg.Add(1)
		go func() {
			defer wg.Done()
			conn, err := net.DialTimeout("tcp", t, 3*time.Second)
			if err == nil {
				conn.Close()
				tcpOK[i] = true
			}
		}()
	}

	// 12. HTTPS / HTTP 探测
	type httpTarget struct {
		url  string
		name string
	}
	httpTargets := []httpTarget{
		{"https://www.baidu.com", "百度 HTTPS"},
		{"https://www.qq.com", "腾讯 HTTPS"},
		{"https://www.bing.com", "Bing HTTPS（国外）"},
		{"http://www.baidu.com", "百度 HTTP"},
	}
	httpResults := make([]httpProbeResult, len(httpTargets))
	for i, t := range httpTargets {
		i, t := i, t
		wg.Add(1)
		go func() {
			defer wg.Done()
			httpResults[i] = httpProbe(t.url, 8*time.Second)
		}()
	}

	// 13. IPv6 检测
	hasV6 := false
	if nifs, err := net.Interfaces(); err == nil {
		for _, nif := range nifs {
			if nif.Flags&net.FlagUp == 0 {
				continue
			}
			addrs, _ := nif.Addrs()
			for _, a := range addrs {
				ipn, ok := a.(*net.IPNet)
				if !ok {
					continue
				}
				if ipn.IP.To4() == nil && ipn.IP.IsGlobalUnicast() && !ipn.IP.IsPrivate() {
					hasV6 = true
				}
			}
		}
	}
	var v6OK bool
	if hasV6 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			conn, err := net.DialTimeout("tcp", "[2400:3200:baba::1]:53", 3*time.Second)
			if err == nil {
				conn.Close()
				v6OK = true
			}
		}()
	}

	// 14. 本机代理端口
	var proxyPorts []string
	wg.Add(1)
	go func() {
		defer wg.Done()
		proxyPorts = detectLocalProxyPorts()
	}()

	wg.Wait()

	// 汇总 DNS 解析结果
	var domOK, domFail int
	var domDetail []string
	var resolvedBaidu []string
	for _, dr := range domResults {
		if dr.ok {
			domOK++
			domDetail = append(domDetail, fmt.Sprintf("%s → %s (%d ms)", dr.domain, strings.Join(dr.ips, ", "), dr.ms))
			if dr.domain == "www.baidu.com" {
				resolvedBaidu = dr.ips
			}
		} else {
			domFail++
			domDetail = append(domDetail, fmt.Sprintf("%s → 解析失败 (%d ms)", dr.domain, dr.ms))
		}
	}
	if domOK == len(domains) {
		add(DiagItem{
			Group: diagGroupDNS, Name: "域名解析", Status: "pass",
			Summary: fmt.Sprintf("%d 个测试域名全部解析成功", domOK),
			Detail:  strings.Join(domDetail, "\n"),
		})
	} else if domOK > 0 {
		add(DiagItem{
			Group: diagGroupDNS, Name: "域名解析", Status: "warn",
			Summary: fmt.Sprintf("%d 个域名解析失败", domFail),
			Detail:  strings.Join(domDetail, "\n"),
		})
	} else {
		add(DiagItem{
			Group: diagGroupDNS, Name: "域名解析", Status: "fail",
			Summary: "所有测试域名都无法解析",
			Detail:  strings.Join(domDetail, "\n") + "\n域名解析失败会导致「能上 QQ 但打不开网页」或全部网站打不开。",
		})
	}

	// DNS 服务器逐个可达性
	if len(dnsEffective) > 0 {
		var okSrvs []string
		var badSrvs []string
		var badDetails []string
		for _, r := range srvResults {
			if r.err == nil && len(r.ips) > 0 {
				okSrvs = append(okSrvs, fmt.Sprintf("%s (%d ms)", r.server, r.ms))
			} else {
				badSrvs = append(badSrvs, r.server)
				errTxt := "超时/无响应"
				if r.err != nil {
					errTxt = r.err.Error()
				}
				badDetails = append(badDetails, fmt.Sprintf("%s: %s", r.server, errTxt))
			}
		}
		if len(badSrvs) == 0 {
			add(DiagItem{
				Group: diagGroupDNS, Name: "DNS 服务器可达", Status: "pass",
				Summary: fmt.Sprintf("%d 个 DNS 服务器均正常响应", len(okSrvs)),
				Detail:  strings.Join(okSrvs, "\n"),
			})
		} else if len(okSrvs) > 0 {
			add(DiagItem{
				Group: diagGroupDNS, Name: "DNS 服务器可达", Status: "warn",
				Summary: fmt.Sprintf("%d 个 DNS 正常，%d 个无响应", len(okSrvs), len(badSrvs)),
				Detail:  "正常:\n" + strings.Join(okSrvs, "\n") + "\n异常:\n" + strings.Join(badDetails, "\n"),
			})
		} else {
			add(DiagItem{
				Group: diagGroupDNS, Name: "DNS 服务器可达", Status: "fail",
				Summary: "所有 DNS 服务器都不响应",
				Detail:  strings.Join(badDetails, "\n"),
			})
		}
	}

	// 15. hosts 劫持
	if hits := checkHostsHijack([]string{"baidu.com", "qq.com", "bing.com"}); len(hits) > 0 {
		add(DiagItem{
			Group: diagGroupDNS, Name: "hosts 文件", Status: "warn",
			Summary: "hosts 中存在测试域名的静态映射",
			Detail:  strings.Join(hits, "\n"),
		})
	} else {
		add(DiagItem{Group: diagGroupDNS, Name: "hosts 文件", Status: "pass", Summary: "未发现测试域名被 hosts 劫持"})
	}

	// 16. DNS 异常地址检测（0.0.0.0 / 内网 / 环回）
	var suspicious []string
	for _, ip := range resolvedBaidu {
		parsed := net.ParseIP(ip)
		if parsed == nil || parsed.IsLoopback() || parsed.IsPrivate() || parsed.Equal(net.IPv4zero) {
			suspicious = append(suspicious, ip)
		}
	}
	if len(suspicious) > 0 {
		add(DiagItem{
			Group: diagGroupDNS, Name: "解析结果检查", Status: "warn",
			Summary: "www.baidu.com 被解析到异常地址",
			Detail:  "解析结果包含内网/环回/0.0.0.0 地址：" + strings.Join(suspicious, ", ") + "，可能是 DNS 劫持或广告过滤。",
		})
	} else if len(resolvedBaidu) > 0 {
		add(DiagItem{Group: diagGroupDNS, Name: "解析结果检查", Status: "pass", Summary: "域名解析结果正常（公网地址）"})
	}

	// ---------- 外网连通 ----------
	var wanReach int
	var wanDetail []string
	for i, t := range wanTargets {
		r := wanPing[i]
		if r.OK {
			wanReach++
		}
		state := "可达"
		if !r.OK {
			state = "不可达"
		}
		line := fmt.Sprintf("%s: %s", t, state)
		if r.AvgMs > 0 {
			line += fmt.Sprintf(" (%0.1f ms)", r.AvgMs)
		}
		if r.Loss != "" && r.Loss != "0%" {
			line += " 丢包 " + r.Loss
		}
		wanDetail = append(wanDetail, line)
	}
	if wanReach == len(wanTargets) {
		add(DiagItem{Group: diagGroupWAN, Name: "外网 Ping", Status: "pass", Summary: fmt.Sprintf("%d/%d 个公网目标可达", wanReach, len(wanTargets)), Detail: strings.Join(wanDetail, "\n")})
	} else if wanReach > 0 {
		add(DiagItem{Group: diagGroupWAN, Name: "外网 Ping", Status: "warn", Summary: fmt.Sprintf("%d/%d 个公网目标可达（部分目标可能被策略屏蔽）", wanReach, len(wanTargets)), Detail: strings.Join(wanDetail, "\n")})
	} else {
		add(DiagItem{Group: diagGroupWAN, Name: "外网 Ping", Status: "fail", Summary: "所有公网目标均 ping 不通", Detail: strings.Join(wanDetail, "\n")})
	}

	// TCP 443
	var tcpCount int
	var tcpDetail []string
	for i, t := range tcpTargets {
		state := "不通"
		if tcpOK[i] {
			tcpCount++
			state = "连通"
		}
		tcpDetail = append(tcpDetail, t+" "+state)
	}
	if tcpCount == len(tcpTargets) {
		add(DiagItem{Group: diagGroupWAN, Name: "外网 TCP", Status: "pass", Summary: fmt.Sprintf("%d/%d 个公网 TCP 端口连通", tcpCount, len(tcpTargets)), Detail: strings.Join(tcpDetail, "\n")})
	} else if tcpCount > 0 {
		add(DiagItem{Group: diagGroupWAN, Name: "外网 TCP", Status: "warn", Summary: fmt.Sprintf("%d/%d 个公网 TCP 端口连通", tcpCount, len(tcpTargets)), Detail: strings.Join(tcpDetail, "\n")})
	} else {
		status := "fail"
		reply := ""
		if wanReach > 0 {
			// ICMP 通但所有 TCP 不通，可能是出口防火墙拦截
			reply = "ICMP 可达但 TCP 全部不通，可能是出口防火墙或代理软件拦截。"
		} else {
			reply = "DNS/网关若正常，问题多在上游运营商或出口防火墙。"
		}
		add(DiagItem{Group: diagGroupWAN, Name: "外网 TCP", Status: status, Summary: "所有公网 TCP 端口均不通", Detail: reply + "\n" + strings.Join(tcpDetail, "\n")})
	}

	// IPv6
	if !hasV6 {
		add(DiagItem{Group: diagGroupWAN, Name: "IPv6", Status: "skip", Summary: "未分配公网 IPv6 地址"})
	} else if v6OK {
		add(DiagItem{Group: diagGroupWAN, Name: "IPv6", Status: "pass", Summary: "IPv6 地址已分配且外网可达"})
	} else {
		add(DiagItem{
			Group: diagGroupWAN, Name: "IPv6", Status: "warn",
			Summary: "有 IPv6 地址但外网不可达",
			Detail:  "IPv6 黑洞会让部分支持 IPv6 的网站加载变慢甚至超时，可尝试关闭 IPv6 或在路由器修复。",
		})
	}

	// ---------- 应用层 ----------
	// HTTPS/HTTP
	var tlsIssue bool
	var timeSkew *time.Duration
	var httpsOK, httpsTotal int
	for i, t := range httpTargets {
		r := httpResults[i]
		isHTTPS := strings.HasPrefix(t.url, "https://")
		if isHTTPS {
			httpsTotal++
		}
		if r.OK && r.Status > 0 {
			if isHTTPS {
				httpsOK++
			}
			summary := fmt.Sprintf("HTTP %d · %d ms", r.Status, r.LatencyMs)
			extra := map[string]string{}
			if isHTTPS && !r.TLSExpiry.IsZero() {
				days := int(time.Until(r.TLSExpiry).Hours() / 24)
				extra["证书有效期至"] = r.TLSExpiry.Format("2006-01-02")
				if days < 0 {
					tlsIssue = true
					add(DiagItem{
						Group: diagGroupApp, Name: t.name, Status: "warn",
						Summary: "HTTPS 可达但证书已过期",
						Detail:  "服务器证书已过期 " + strconv.Itoa(-days) + " 天，浏览器会报证书错误。",
						Extra:   extra,
					})
					continue
				} else if days < 7 {
					extra["证书剩余天数"] = strconv.Itoa(days)
				}
			}
			if !r.ServerDate.IsZero() && t.url == "https://www.baidu.com" {
				diff := time.Since(r.ServerDate)
				if diff < 0 {
					diff = -diff
				}
				timeSkew = &diff
			}
			status := "pass"
			if r.Status >= 500 {
				status = "warn"
				detailTxt := fmt.Sprintf("服务端返回 HTTP %d，链路本身可达，属于远端服务异常，不是本机网络问题。", r.Status)
				add(DiagItem{Group: diagGroupApp, Name: t.name, Status: status, Summary: fmt.Sprintf("HTTP %d（链路可达）", r.Status), Detail: detailTxt, Extra: extra})
				continue
			}
			add(DiagItem{Group: diagGroupApp, Name: t.name, Status: status, Summary: summary, Extra: extra})
		} else {
			detail := r.Err
			if r.TLSErr != "" {
				tlsIssue = true
			}
			errLower := strings.ToLower(r.Err)
			hint := ""
			switch {
			case strings.Contains(errLower, "certificate") || strings.Contains(errLower, "x509"):
				hint = "证书校验失败：可能是系统时间不对、代理中间人证书、或服务器证书过期。"
			case strings.Contains(errLower, "timeout") || strings.Contains(errLower, "deadline"):
				hint = "请求超时：DNS 能解析但连接建立失败，可能是目标被屏蔽、IPv6 坑或 MTU 问题。"
			case strings.Contains(errLower, "connection refused"):
				hint = "连接被拒绝：端口未开放或被防火墙拦截。"
			case strings.Contains(errLower, "no route to host"):
				hint = "无路由：出口路由缺失。"
			}
			if r.Status >= 500 {
				hint = "服务器返回 5xx，属于远端故障，不是本机网络问题。"
			}
			add(DiagItem{Group: diagGroupApp, Name: t.name, Status: "fail", Summary: "无法访问" + statusSuffix(r.Status), Detail: strings.TrimSpace(hint + "\n" + detail)})
		}
	}

	// 系统时间偏差
	if timeSkew != nil {
		if *timeSkew > 5*time.Minute {
			add(DiagItem{
				Group: diagGroupApp, Name: "系统时间", Status: "fail",
				Summary: fmt.Sprintf("系统时间与网络时间相差约 %.0f 分钟", timeSkew.Minutes()),
				Detail:  "时间偏差超过 5 分钟会导致 HTTPS 证书校验失败、无法登录网站等。",
			})
		} else {
			add(DiagItem{Group: diagGroupApp, Name: "系统时间", Status: "pass", Summary: "系统时间与网络时间一致"})
		}
	} else {
		add(DiagItem{Group: diagGroupApp, Name: "系统时间", Status: "skip", Summary: "无法获取网络时间基准"})
	}

	// ---------- 代理与安全 ----------
	// 代理配置
	proxyCfg := detectProxyConfig()
	if len(proxyCfg) > 0 {
		// 尽量测试代理地址是否可达
		var unreachable []string
		for _, line := range proxyCfg {
			if strings.Contains(line, "://") {
				if u, err := url.Parse(strings.Fields(line)[len(strings.Fields(line))-1]); err == nil && u.Host != "" {
					host := u.Host
					if !strings.Contains(host, ":") {
						if u.Scheme == "https" {
							host += ":443"
						} else {
							host += ":80"
						}
					}
					conn, err := net.DialTimeout("tcp", host, 2*time.Second)
					if err == nil {
						conn.Close()
					} else {
						unreachable = append(unreachable, line)
					}
				}
			}
		}
		if len(unreachable) > 0 {
			add(DiagItem{
				Group: diagGroupEnv, Name: "代理配置", Status: "fail",
				Summary: "检测到代理配置但代理服务器不可达",
				Detail:  strings.Join(unreachable, "\n") + "\n代理软件没开或地址写错，会导致所有联网程序超时。",
			})
		} else {
			add(DiagItem{Group: diagGroupEnv, Name: "代理配置", Status: "warn", Summary: "检测到系统代理配置", Detail: strings.Join(proxyCfg, "\n")})
		}
	} else {
		add(DiagItem{Group: diagGroupEnv, Name: "代理配置", Status: "pass", Summary: "未设置系统代理环境变量"})
	}

	// 本机代理端口
	if len(proxyPorts) > 0 {
		add(DiagItem{
			Group: diagGroupEnv, Name: "本机代理端口", Status: "pass",
			Summary: "检测到本地代理端口监听：" + strings.Join(proxyPorts, ", "),
			Detail:  "本机有代理软件在运行（Clash/v2ray 等）；若浏览器无法上网，请检查代理软件是否正常工作或关闭系统代理。",
		})
	} else {
		add(DiagItem{Group: diagGroupEnv, Name: "本机代理端口", Status: "skip", Summary: "未检测到常见本地代理端口"})
	}

	// 防火墙（信息项）
	fw := ""
	if _, err := exec.LookPath("ufw"); err == nil {
		if _, out, _ := runCmdTimeout(2*time.Second, "ufw", "status"); out != "" {
			first := ""
			for _, l := range strings.Split(out, "\n") {
				if strings.TrimSpace(l) != "" {
					first = strings.TrimSpace(l)
					break
				}
			}
			if strings.Contains(strings.ToLower(first), "active") && !strings.Contains(strings.ToLower(first), "inactive") {
				fw = "ufw 已启用"
			}
		}
	}
	if fw == "" {
		add(DiagItem{Group: diagGroupEnv, Name: "防火墙", Status: "pass", Summary: "未检测到启用中的 ufw 防火墙"})
	} else {
		add(DiagItem{Group: diagGroupEnv, Name: "防火墙", Status: "skip", Summary: fw, Detail: "如果只是个别端口不通，请检查防火墙规则。"})
	}

	// 分组
	order := []string{diagGroupLink, diagGroupDNS, diagGroupWAN, diagGroupApp, diagGroupEnv}
	groupMap := map[string][]DiagItem{}
	for _, it := range items {
		groupMap[it.Group] = append(groupMap[it.Group], it)
	}
	var groups []DiagGroup
	for _, g := range order {
		if len(groupMap[g]) > 0 {
			groups = append(groups, DiagGroup{Title: g, Items: groupMap[g]})
		}
	}

	diag := Diagnosis{Groups: groups}
	for _, it := range items {
		switch it.Status {
		case "pass":
			diag.Passed++
		case "warn":
			diag.Warned++
		case "fail":
			diag.Failed++
		case "skip":
			diag.Skipped++
		}
	}

	// 结论
	switch {
	case diag.Failed == 0 && diag.Warned == 0:
		diag.Verdict = "ok"
		diag.Headline = "网络连接正常"
		diag.Subline = "基础链路、DNS、外网与应用层检测全部通过"
	case diag.Failed == 0:
		diag.Verdict = "warn"
		diag.Headline = fmt.Sprintf("网络基本可用，%d 项需要注意", diag.Warned)
		diag.Subline = "存在告警项，通常不影响上网，但可能有隐患"
	default:
		diag.Verdict = "fail"
		diag.Headline = fmt.Sprintf("%d 项检测未通过", diag.Failed)
		diag.Subline = "请查看下方失败项与修复建议"
	}

	diag.Remedies = buildDiagRemedies(&diag, gw, gwReach(items), domOK < len(domains), wanReach > 0, tcpCount > 0, httpsOK, httpsTotal, tlsIssue, timeSkew)
	return diag
}

func statusSuffix(code int) string {
	if code > 0 {
		return fmt.Sprintf("（HTTP %d）", code)
	}
	return ""
}

func gwReach(items []DiagItem) bool {
	for _, it := range items {
		if it.Name == "网关可达性" && it.Group == diagGroupLink {
			return it.Status == "pass" || it.Status == "warn"
		}
	}
	return false
}

func itemStatus(items []DiagItem, name string) string {
	for _, it := range items {
		if it.Name == name {
			return it.Status
		}
	}
	return ""
}

func buildDiagRemedies(d *Diagnosis, gw Gateway, gwOK bool, dnsFail bool, wanAny, tcpAny bool, httpsOK, httpsTotal int, tlsIssue bool, skew *time.Duration) []DiagRemedy {
	var all []DiagItem
	for _, g := range d.Groups {
		all = append(all, g.Items...)
	}
	var out []DiagRemedy
	st := itemStatus(all, "默认路由")

	// 1. 无默认路由 / IP / DHCP
	if st == "fail" {
		out = append(out, DiagRemedy{
			Severity: "fail", Problem: "没有默认路由",
			Reason: "设备没有可用的默认路由，通常是网络未连接或 DHCP 失败。先确认网线/WiFi 是否连接，再续期 DHCP。",
			Steps:  []string{"renewdhcp", "restartnm"},
		})
	}
	if itemStatus(all, "IP 配置") == "fail" {
		out = append(out, DiagRemedy{
			Severity: "fail", Problem: "IP 地址异常",
			Reason:   "未拿到有效 IP 或拿到 169.254.x.x 自动地址，说明 DHCP 未响应。续期 DHCP 租约或重启网络服务。",
			Steps:    []string{"renewdhcp", "restartnm"},
		})
	}
	if itemStatus(all, "出口网卡") == "fail" {
		out = append(out, DiagRemedy{
			Severity: "fail", Problem: "出口网卡链路异常",
			Reason:   "网卡未 UP 或无物理链路。检查网线/WiFi 连接，必要时重启网卡。",
			Steps:    []string{"resetiface"},
		})
	}
	if itemStatus(all, "网关可达性") == "fail" {
		out = append(out, DiagRemedy{
			Severity: "fail", Problem: "默认网关不可达",
			Reason:   "网络层到不了路由器。核对接线/WiFi 信号，然后续期 DHCP 并重启网卡。",
			Steps:    []string{"renewdhcp", "resetiface"},
		})
	}
	if itemStatus(all, "路径 MTU") == "warn" {
		out = append(out, DiagRemedy{
			Severity: "warn", Problem: "路径 MTU 小于 1500",
			Reason:   "大包会被丢弃或分片，表现为部分网站能打开但加载慢/卡住。可临时调低网卡 MTU。",
			Skip:     "普通上网若未遇到卡顿可忽略；如需处理：sudo ip link set dev " + orNA(gw.Iface) + " mtu 1400",
		})
	}
	if itemStatus(all, "默认路由") == "warn" {
		out = append(out, DiagRemedy{
			Severity: "warn", Problem: "存在多条默认路由",
			Reason:   "多出口（例如同时插网线 + WiFi 或 VPN）可能导致流量走错线路。可断开多余的连接再诊断。",
			Skip:     "如果你确实需要多链路，可忽略。",
		})
	}

	// 2. DNS
	if itemStatus(all, "DNS 配置") == "fail" || dnsFail || itemStatus(all, "DNS 服务器可达") == "fail" {
		out = append(out, DiagRemedy{
			Severity: "fail", Problem: "DNS 解析异常",
			Reason:   "DNS 服务器不可用或没有配置。先刷新 DNS 缓存，再重启网络服务；仍不行请手动指定公共 DNS（223.5.5.5）。",
			Steps:    []string{"flushdns", "restartnm"},
		})
	} else if itemStatus(all, "DNS 服务器可达") == "warn" {
		out = append(out, DiagRemedy{
			Severity: "warn", Problem: "部分 DNS 服务器无响应",
			Reason:   "列表里有 DNS 服务器超时，可能导致部分域名解析慢或失败。可刷新 DNS 缓存或移除失效 DNS。",
			Steps:    []string{"flushdns"},
		})
	}
	if itemStatus(all, "hosts 文件") == "warn" || itemStatus(all, "解析结果检查") == "warn" {
		out = append(out, DiagRemedy{
			Severity: "warn", Problem: "域名解析结果异常",
			Reason:   "hosts 或 DNS 返回了异常地址（内网/环回/0.0.0.0）。检查 /etc/hosts 或关闭广告过滤/DNS 劫持软件。",
			Skip:     "可忽略观察，不自动修改 hosts。",
		})
	}

	// 3. 外网
	if !wanAny && !tcpAny {
		out = append(out, DiagRemedy{
			Severity: "fail", Problem: "外网完全不可达",
			Reason:   "网关若正常，说明上游路由/运营商或出口防火墙有问题。尝试重启网络服务或重新拨号。",
			Steps:    []string{"restartnm", "renewdhcp"},
		})
	} else if wanAny && !tcpAny {
		out = append(out, DiagRemedy{
			Severity: "warn", Problem: "外网 TCP 全部不通",
			Reason:   "ICMP 可达但 TCP 不通，可能是出口防火墙或代理软件拦截。检查安全软件/代理设置。",
			Skip:     "如仅 ICMP 被屏蔽不影响上网，可忽略。",
		})
	} else if !wanAny && tcpAny {
		out = append(out, DiagRemedy{
			Severity: "warn", Problem: "ICMP 全部被屏蔽",
			Reason:   "ping 不通但 TCP 正常，绝大多数是目标/运营商屏蔽 ICMP，不是本机故障。",
			Skip:     "无需修复，以 HTTP/HTTPS 检测结果为准。",
		})
	}

	// 4. 应用层
	if httpsTotal > 0 && httpsOK == 0 && tlsIssue {
		out = append(out, DiagRemedy{
			Severity: "fail", Problem: "HTTPS 证书校验失败",
			Reason:   "所有 HTTPS 都因证书失败：最常见是系统时间偏差过大，其次是代理/安全软件做了 SSL 劫持。",
			Skip:     "先核对系统时间（设置 → 日期与时间），再检查代理软件。",
		})
	}
	if skew != nil && *skew > 5*time.Minute {
		out = append(out, DiagRemedy{
			Severity: "fail", Problem: "系统时间偏差过大",
			Reason:   "时间偏差 " + fmt.Sprintf("%.0f 分钟", skew.Minutes()) + "，会导致证书校验失败、登录失败。请校准系统时间（timedatectl set-ntp true）。",
			Skip:     "此操作不自动执行，请在系统设置里同步时间。",
		})
	}
	if httpsTotal > 0 && httpsOK > 0 && httpsOK < httpsTotal {
		out = append(out, DiagRemedy{
			Severity: "warn", Problem: "部分 HTTPS 目标不可达",
			Reason:   "部分网站访问失败而其他正常，通常是目标侧被屏蔽（企业内网常见）或 IPv6 异常，不一定是本机故障。",
			Skip:     "可忽略；若某个特定网站需要访问，检查该站点网络策略。",
		})
	}

	// 5. 代理
	if itemStatus(all, "代理配置") == "fail" {
		out = append(out, DiagRemedy{
			Severity: "fail", Problem: "系统代理不可达",
			Reason:   "系统配置了代理环境变量指向的地址连不上，会导致所有联网程序超时。打开代理软件或删除代理配置（/etc/environment、~/.bashrc 里的 http_proxy）。",
			Skip:     "代理配置不自动清除，请手动确认。",
		})
	}
	if itemStatus(all, "IPv6") == "warn" {
		out = append(out, DiagRemedy{
			Severity: "warn", Problem: "IPv6 地址存在但不可达",
			Reason:   "IPv6 黑洞会让支持 IPv6 的网站超时或加载慢。可在路由器修复 IPv6，或临时在系统设置中关闭 IPv6。",
			Skip:     "可手动禁用该网卡 IPv6：sudo sysctl -w net.ipv6.conf.all.disable_ipv6=1",
		})
	}

	return out
}

// RunConnectivityCheck CLI 输出
func RunConnectivityCheck() {
	printSection("连通性诊断")
	d := RunDiagnosis()
	fmt.Printf("  结论: %s (%s)\n", d.Headline, d.Subline)
	fmt.Printf("  通过 %d · 警告 %d · 失败 %d · 跳过 %d\n", d.Passed, d.Warned, d.Failed, d.Skipped)
	for _, g := range d.Groups {
		fmt.Println()
		fmt.Printf("  [%s]\n", g.Title)
		for _, it := range g.Items {
			tag := map[string]string{"pass": "PASS", "warn": "WARN", "fail": "FAIL", "skip": "SKIP"}[it.Status]
			fmt.Printf("    %-4s  %s: %s\n", tag, it.Name, it.Summary)
			if it.Detail != "" {
				for _, line := range strings.Split(it.Detail, "\n") {
					if strings.TrimSpace(line) != "" {
						fmt.Printf("          %s\n", strings.TrimSpace(line))
					}
				}
			}
		}
	}
	if len(d.Remedies) > 0 {
		fmt.Println()
		fmt.Println("  修复建议:")
		for _, r := range d.Remedies {
			fmt.Printf("    - %s\n      %s\n", r.Problem, r.Reason)
			if r.Skip != "" {
				fmt.Printf("      说明: %s\n", r.Skip)
			}
		}
	}
}
