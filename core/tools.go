package core

import (
	"context"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

/* ============================================================
   目标诊断（综合：DNS / Ping / TCP / HTTP / HTTPS 证书）
   ============================================================ */

type TargetDNS struct {
	Host  string   `json:"host"`
	IPv4  []string `json:"ipv4"`
	IPv6  []string `json:"ipv6"`
	Ms    int64    `json:"ms"`
	OK    bool     `json:"ok"`
	Error string   `json:"error,omitempty"`
}

type PingInfo struct {
	Target    string  `json:"target"`
	Reachable bool    `json:"reachable"`
	Loss      string  `json:"loss"`
	AvgMs     float64 `json:"avgMs"`
	MinMs     float64 `json:"minMs"`
	MaxMs     float64 `json:"maxMs"`
	Detail    string  `json:"detail,omitempty"`
}

type TCPCheck struct {
	Port int    `json:"port"`
	Open bool   `json:"open"`
	Ms   int64  `json:"ms"`
	Err  string `json:"error,omitempty"`
}

type HTTPSummary struct {
	RequestedURL  string   `json:"requestedUrl"`
	FinalURL      string   `json:"finalUrl"`
	OK            bool     `json:"ok"`
	Status        int      `json:"status"`
	StatusText    string   `json:"statusText,omitempty"`
	LatencyMs     int64    `json:"latencyMs"`
	Redirects     []string `json:"redirects"`
	Server        string   `json:"server,omitempty"`
	ContentType   string   `json:"contentType,omitempty"`
	TLSVersion    string   `json:"tlsVersion,omitempty"`
	CertSubject   string   `json:"certSubject,omitempty"`
	CertIssuer    string   `json:"certIssuer,omitempty"`
	CertNotBefore string   `json:"certNotBefore,omitempty"`
	CertNotAfter  string   `json:"certNotAfter,omitempty"`
	CertDaysLeft  int      `json:"certDaysLeft,omitempty"`
	CertErr       string   `json:"certErr,omitempty"`
	Error         string   `json:"error,omitempty"`
}

type TargetDiag struct {
	Target  string       `json:"target"`
	Host    string       `json:"host"`
	URL     string       `json:"url"`
	DNS     TargetDNS    `json:"dns"`
	Ping    PingInfo     `json:"ping"`
	TCP     []TCPCheck   `json:"tcp"`
	HTTPS   *HTTPSummary `json:"https,omitempty"`
	HTTP    *HTTPSummary `json:"http,omitempty"`
	Verdict string       `json:"verdict"`
	Summary string       `json:"summary"`
}

func tlsVersionName(v uint16) string {
	switch v {
	case 0x0304:
		return "TLS 1.3"
	case 0x0303:
		return "TLS 1.2"
	case 0x0302:
		return "TLS 1.1"
	case 0x0301:
		return "TLS 1.0"
	}
	return ""
}

// httpDetail 执行一次 HTTP(S) 请求并收集状态、耗时、重定向链、TLS 证书信息
func httpDetail(rawURL string, timeout time.Duration) HTTPSummary {
	res := HTTPSummary{RequestedURL: rawURL}
	start := time.Now()
	client := &http.Client{
		Timeout: timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) > 5 {
				return fmt.Errorf("重定向次数过多")
			}
			res.Redirects = append(res.Redirects, req.URL.String())
			return nil
		},
	}
	resp, err := client.Get(rawURL)
	if err != nil {
		res.Error = err.Error()
		low := strings.ToLower(res.Error)
		if strings.Contains(low, "x509") || strings.Contains(low, "certificate") {
			res.CertErr = res.Error
		}
		return res
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64*1024))
	res.LatencyMs = time.Since(start).Milliseconds()
	res.Status = resp.StatusCode
	res.FinalURL = resp.Request.URL.String()
	res.StatusText = resp.Status
	res.Server = resp.Header.Get("Server")
	res.ContentType = resp.Header.Get("Content-Type")
	if resp.TLS != nil {
		res.TLSVersion = tlsVersionName(resp.TLS.Version)
		if len(resp.TLS.PeerCertificates) > 0 {
			c := resp.TLS.PeerCertificates[0]
			res.CertSubject = certLabel(c)
			res.CertIssuer = certIssuer(c)
			res.CertNotBefore = c.NotBefore.Format("2006-01-02")
			res.CertNotAfter = c.NotAfter.Format("2006-01-02")
			res.CertDaysLeft = int(time.Until(c.NotAfter).Hours() / 24)
		}
	}
	res.OK = true
	return res
}

func certLabel(c *x509.Certificate) string {
	if c.Subject.CommonName != "" {
		return c.Subject.CommonName
	}
	if len(c.DNSNames) > 0 {
		return c.DNSNames[0]
	}
	return c.Subject.String()
}

func certIssuer(c *x509.Certificate) string {
	if len(c.Issuer.Organization) > 0 {
		return c.Issuer.Organization[0]
	}
	if c.Issuer.CommonName != "" {
		return c.Issuer.CommonName
	}
	return c.Issuer.String()
}

// DiagnoseTarget 对主机或 URL 做一次综合诊断
func DiagnoseTarget(input string) TargetDiag {
	input = strings.TrimSpace(input)
	out := TargetDiag{Target: input}
	if input == "" {
		out.Verdict = "fail"
		out.Summary = "请输入主机名或 URL"
		return out
	}
	host := input
	scheme := ""
	explicitPort := 0
	if strings.Contains(input, "://") {
		if u, err := url.Parse(input); err == nil {
			host = u.Hostname()
			scheme = u.Scheme
			if p := u.Port(); p != "" {
				explicitPort, _ = strconv.Atoi(p)
			}
		}
	} else if strings.Contains(input, ":") && !strings.Contains(input, "]") {
		if h, p, err := net.SplitHostPort(input); err == nil {
			host = h
			explicitPort, _ = strconv.Atoi(p)
		}
	}
	if host == "" {
		host = input
	}
	out.Host = host
	if scheme == "" {
		scheme = "https"
	}
	out.URL = scheme + "://" + host
	if explicitPort > 0 {
		out.URL = fmt.Sprintf("%s://%s:%d", scheme, host, explicitPort)
	}

	ports := []int{80, 443}
	if explicitPort > 0 && explicitPort != 80 && explicitPort != 443 {
		ports = append([]int{explicitPort}, ports...)
	}

	var wg sync.WaitGroup
	wg.Add(4)
	// DNS
	go func() {
		defer wg.Done()
		addrs, elapsed := resolveViaSystem(host, 5*time.Second)
		d := TargetDNS{Host: host, Ms: elapsed.Milliseconds()}
		if len(addrs) == 0 {
			d.Error = "解析失败或超时"
		} else {
			d.OK = true
			for _, a := range addrs {
				if ip := net.ParseIP(a); ip != nil && ip.To4() == nil {
					d.IPv6 = append(d.IPv6, a)
				} else {
					d.IPv4 = append(d.IPv4, a)
				}
			}
		}
		out.DNS = d
	}()
	// Ping
	go func() {
		defer wg.Done()
		r := pingProbe(host, 3, 2)
		out.Ping = PingInfo{
			Target: host, Reachable: r.OK, Loss: r.Loss,
			AvgMs: r.AvgMs, MinMs: r.MinMs, MaxMs: r.MaxMs,
			Detail: r.Detail,
		}
	}()
	// TCP
	go func() {
		defer wg.Done()
		var checks []TCPCheck
		for _, port := range ports {
			start := time.Now()
			conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, strconv.Itoa(port)), 3*time.Second)
			c := TCPCheck{Port: port, Ms: time.Since(start).Milliseconds()}
			if err == nil {
				conn.Close()
				c.Open = true
			} else {
				c.Err = err.Error()
			}
			checks = append(checks, c)
		}
		out.TCP = checks
	}()
	// HTTPS / HTTP
	go func() {
		defer wg.Done()
		httpsURL := "https://" + host
		if explicitPort > 0 {
			httpsURL = fmt.Sprintf("https://%s:%d", host, explicitPort)
		}
		h := httpDetail(httpsURL, 8*time.Second)
		out.HTTPS = &h
		if explicitPort == 0 || explicitPort == 80 {
			httpURL := "http://" + host
			if explicitPort == 80 {
				httpURL = fmt.Sprintf("http://%s:%d", host, 80)
			}
			hh := httpDetail(httpURL, 6*time.Second)
			out.HTTP = &hh
		}
	}()
	wg.Wait()

	// 结论
	switch {
	case out.HTTPS != nil && out.HTTPS.OK && out.HTTPS.Status > 0 && out.HTTPS.Status < 500:
		out.Verdict = "ok"
		out.Summary = fmt.Sprintf("目标可访问（HTTPS %d，%d ms）", out.HTTPS.Status, out.HTTPS.LatencyMs)
	case out.HTTP != nil && out.HTTP.OK && out.HTTPS != nil && !out.HTTPS.OK && (out.HTTPS.CertErr != "" || out.HTTPS.Error != ""):
		out.Verdict = "warn"
		out.Summary = "HTTPS 访问异常，HTTP 可访问"
	case out.HTTPS != nil && out.HTTPS.OK && out.HTTPS.Status >= 500:
		out.Verdict = "warn"
		out.Summary = fmt.Sprintf("链路可达，但服务端返回 HTTP %d", out.HTTPS.Status)
	case !out.DNS.OK:
		out.Verdict = "fail"
		out.Summary = "域名无法解析"
	case out.Ping.Reachable || anyPortOpen(out.TCP):
		out.Verdict = "fail"
		out.Summary = "主机可达，但 Web 服务无法访问"
	default:
		out.Verdict = "fail"
		out.Summary = "目标不可达"
	}
	return out
}

func anyPortOpen(tcp []TCPCheck) bool {
	for _, t := range tcp {
		if t.Open {
			return true
		}
	}
	return false
}

func TargetDiagJSON(target string) string {
	return ToJSON(DiagnoseTarget(target))
}

/* ============================================================
   路由追踪（结构化 hops）
   ============================================================ */

type Hop struct {
	Hop     int       `json:"hop"`
	IP      string    `json:"ip,omitempty"`
	RTTs    []float64 `json:"rtts"`
	Timeout bool      `json:"timeout"`
}

type TraceResult struct {
	Host    string `json:"host"`
	Tool    string `json:"tool"`
	Hops    []Hop  `json:"hops"`
	Reached bool   `json:"reached"`
	Ms      int64  `json:"ms"`
	Error   string `json:"error,omitempty"`
}

func TracerouteJSON(host string) string {
	host = strings.TrimSpace(host)
	res := TraceResult{Host: host}
	if host == "" {
		res.Error = "请输入目标主机"
		return ToJSON(res)
	}
	start := time.Now()
	var cmd []string
	if _, err := exec.LookPath("traceroute"); err == nil {
		res.Tool = "traceroute"
		cmd = []string{"traceroute", "-n", "-q", "3", "-w", "1", "-m", "15", host}
	} else if _, err := exec.LookPath("tracepath"); err == nil {
		res.Tool = "tracepath"
		cmd = []string{"tracepath", "-n", "-m", "15", host}
	} else {
		res.Error = "未找到 traceroute 或 tracepath"
		return ToJSON(res)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, cmd[0], cmd[1:]...).CombinedOutput()
	res.Ms = time.Since(start).Milliseconds()
	text := string(out)
	if err != nil && strings.TrimSpace(text) == "" {
		res.Error = err.Error()
		return ToJSON(res)
	}
	if res.Tool == "traceroute" {
		res.Hops = parseTraceroute(text)
	} else {
		res.Hops = parseTracepath(text)
	}
	if len(res.Hops) > 0 {
		last := res.Hops[len(res.Hops)-1]
		res.Reached = last.IP != "" && !last.Timeout
	}
	return ToJSON(res)
}

func parseTraceroute(text string) []Hop {
	var hops []Hop
	for _, line := range strings.Split(text, "\n") {
		t := strings.TrimSpace(line)
		if t == "" {
			continue
		}
		fields := strings.Fields(t)
		if len(fields) < 2 {
			continue
		}
		num, err := strconv.Atoi(fields[0])
		if err != nil {
			continue
		}
		hop := Hop{Hop: num}
		for i := 1; i < len(fields); i++ {
			f := fields[i]
			if net.ParseIP(f) != nil {
				if hop.IP == "" {
					hop.IP = f
				}
				continue
			}
			if f == "ms" && i > 1 {
				if v, err := strconv.ParseFloat(fields[i-1], 64); err == nil {
					hop.RTTs = append(hop.RTTs, v)
				}
				continue
			}
			// tracepath 的 "0.512ms" 形式
			if strings.HasSuffix(f, "ms") {
				if v, err := strconv.ParseFloat(strings.TrimSuffix(f, "ms"), 64); err == nil {
					hop.RTTs = append(hop.RTTs, v)
				}
			}
		}
		if len(hop.RTTs) == 0 && hop.IP == "" {
			hop.Timeout = true
		} else if hop.IP == "" {
			hop.Timeout = true
		}
		hops = append(hops, hop)
	}
	return hops
}

func parseTracepath(text string) []Hop {
	var hops []Hop
	for _, line := range strings.Split(text, "\n") {
		t := strings.TrimSpace(line)
		if t == "" {
			continue
		}
		fields := strings.Fields(t)
		if len(fields) < 2 {
			continue
		}
		num, err := strconv.Atoi(fields[0])
		if err != nil {
			continue
		}
		hop := Hop{Hop: num}
		for i := 1; i < len(fields); i++ {
			f := fields[i]
			if ip := net.ParseIP(strings.TrimPrefix(f, "pmtu")); ip != nil {
				// tracepath 行格式: hop host [pmtu] rtt
				if hop.IP == "" {
					hop.IP = ip.String()
				}
				continue
			}
			if net.ParseIP(strings.TrimSuffix(f, ":")) != nil {
				hop.IP = strings.TrimSuffix(f, ":")
				continue
			}
			if strings.HasSuffix(f, "ms") {
				if v, err := strconv.ParseFloat(strings.TrimSuffix(f, "ms"), 64); err == nil {
					hop.RTTs = append(hop.RTTs, v)
				}
			}
		}
		if hop.IP == "" {
			hop.Timeout = true
		}
		hops = append(hops, hop)
	}
	return hops
}

/* ============================================================
   DNS 查询
   ============================================================ */

type DNSQueryResult struct {
	Domain  string   `json:"domain"`
	Type    string   `json:"type"`
	Server  string   `json:"server"`
	Records []string `json:"records"`
	Ms      int64    `json:"ms"`
	Error   string   `json:"error,omitempty"`
}

func DNSQueryJSON(domain, qtype, server string) string {
	domain = strings.TrimSpace(domain)
	qtype = strings.ToUpper(strings.TrimSpace(qtype))
	server = strings.TrimSpace(server)
	if qtype == "" {
		qtype = "A"
	}
	res := DNSQueryResult{Domain: domain, Type: qtype, Server: server}
	if domain == "" {
		res.Error = "请输入域名"
		return ToJSON(res)
	}
	if server == "" {
		// 从 resolv.conf 展示上取配置
		if s := GetDNSServers(); len(s) > 0 {
			res.Server = strings.Join(dedupeStrings(s), ", ")
		} else {
			res.Server = "系统默认"
		}
	}
	resolver := &net.Resolver{PreferGo: true}
	if server != "" && net.ParseIP(server) != nil {
		addr := net.JoinHostPort(server, "53")
		resolver = &net.Resolver{
			PreferGo: true,
			Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
				d := net.Dialer{Timeout: 4 * time.Second}
				return d.DialContext(ctx, "udp", addr)
			},
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	start := time.Now()
	var records []string
	var err error
	switch qtype {
	case "A":
		var ips []net.IP
		ips, err = resolver.LookupIP(ctx, "ip4", domain)
		for _, ip := range ips {
			records = append(records, ip.String())
		}
	case "AAAA":
		var ips []net.IP
		ips, err = resolver.LookupIP(ctx, "ip6", domain)
		for _, ip := range ips {
			records = append(records, ip.String())
		}
	case "CNAME":
		var c string
		c, err = resolver.LookupCNAME(ctx, domain)
		if c != "" {
			records = append(records, c)
		}
	case "MX":
		var mxs []*net.MX
		mxs, err = resolver.LookupMX(ctx, domain)
		for _, m := range mxs {
			records = append(records, fmt.Sprintf("%d %s", m.Pref, m.Host))
		}
	case "TXT":
		var txts []string
		txts, err = resolver.LookupTXT(ctx, domain)
		records = append(records, txts...)
	case "NS":
		var nss []*net.NS
		nss, err = resolver.LookupNS(ctx, domain)
		for _, n := range nss {
			records = append(records, n.Host)
		}
	default:
		res.Error = "不支持的记录类型: " + qtype
		return ToJSON(res)
	}
	res.Ms = time.Since(start).Milliseconds()
	if err != nil {
		res.Error = err.Error()
	}
	if records == nil {
		res.Records = []string{}
	} else {
		res.Records = records
	}
	return ToJSON(res)
}

/* ============================================================
   Whois（结构化）
   ============================================================ */

type WhoisPair struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type WhoisResult struct {
	Domain string      `json:"domain"`
	Pairs  []WhoisPair `json:"pairs"`
	Raw    string      `json:"raw"`
	Error  string      `json:"error,omitempty"`
}

var whoisWantedKeys = []string{
	"domain name", "domain", "registrar", "registrar whois server", "creation date",
	"created", "created on", "updated date", "updated", "registry expiry date",
	"expiration date", "expiration time", "expiry date", "registrant organization",
	"registrant country", "registrant", "name server", "nserver", "dns",
	"domain status", "status", "dnssec",
}

// whoisQueryTCP 直接通过 TCP 43 端口查询，不依赖系统 whois 命令
func whoisQueryTCP(server, query string, timeout time.Duration) (string, error) {
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(server, "43"), timeout)
	if err != nil {
		return "", err
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(timeout)); err != nil {
		return "", err
	}
	if _, err := conn.Write([]byte(query + "\r\n")); err != nil {
		return "", err
	}
	data, err := io.ReadAll(io.LimitReader(conn, 256*1024))
	if err != nil && len(data) == 0 {
		return "", err
	}
	return string(data), nil
}

// whoisNative 无 whois 命令时的内置实现：先问 IANA 找权威 whois 服务器，再查明细
func whoisNative(domain string) (string, error) {
	iana, err := whoisQueryTCP("whois.iana.org", domain, 6*time.Second)
	if err != nil {
		return "", err
	}
	server := ""
	for _, line := range strings.Split(iana, "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(strings.ToLower(t), "refer:") {
			server = strings.TrimSpace(t[len("refer:"):])
			break
		}
	}
	if server == "" {
		// IANA 没给出 referral，直接返回 IANA 的结果
		return iana, nil
	}
	out, err := whoisQueryTCP(server, domain, 8*time.Second)
	if err != nil || strings.TrimSpace(out) == "" {
		return iana, nil
	}
	return out, nil
}

func WhoisJSON(domain string) string {
	domain = strings.TrimSpace(domain)
	res := WhoisResult{Domain: domain}
	if domain == "" {
		res.Error = "请输入域名"
		return ToJSON(res)
	}
	// 优先用系统 whois 命令（功能更全），没有就用内置 TCP 43 实现
	if path, err := exec.LookPath("whois"); err == nil {
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()
		out, err := exec.CommandContext(ctx, path, domain).CombinedOutput()
		res.Raw = string(out)
		if err != nil && strings.TrimSpace(res.Raw) == "" {
			res.Error = err.Error()
			return ToJSON(res)
		}
	} else {
		out, err := whoisNative(domain)
		if err != nil {
			res.Error = "Whois 查询失败: " + err.Error()
			return ToJSON(res)
		}
		res.Raw = out
	}
	seen := map[string]bool{}
	for _, line := range strings.Split(res.Raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "%") || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ">>>") {
			continue
		}
		idx := strings.Index(line, ":")
		if idx <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:idx])
		val := strings.TrimSpace(line[idx+1:])
		if val == "" {
			continue
		}
		lk := strings.ToLower(key)
		wanted := false
		for _, w := range whoisWantedKeys {
			if lk == w {
				wanted = true
				break
			}
		}
		if !wanted {
			continue
		}
		k := key + "|" + val
		if seen[k] {
			continue
		}
		seen[k] = true
		res.Pairs = append(res.Pairs, WhoisPair{Key: key, Value: val})
		if len(res.Pairs) >= 40 {
			break
		}
	}
	if len(res.Pairs) == 0 {
		res.Pairs = []WhoisPair{}
	}
	return ToJSON(res)
}

/* ============================================================
   局域网扫描（/24 探测 + ARP 表）
   ============================================================ */

type LanDevice struct {
	IP       string `json:"ip"`
	MAC      string `json:"mac,omitempty"`
	Hostname string `json:"hostname,omitempty"`
	Role     string `json:"role,omitempty"` // gateway | self | device
	Online   bool   `json:"online"`
}

type LanScanResult struct {
	Subnets []string    `json:"subnets"`
	Devices []LanDevice `json:"devices"`
	Ms      int64       `json:"ms"`
	Error   string      `json:"error,omitempty"`
}

func LanScanJSON() string {
	start := time.Now()
	res := LanScanResult{}
	gw := GetDefaultGateway()

	type subnet struct {
		iface string
		ip    net.IP
		mask  net.IPMask
	}
	var subnets []subnet
	var selfIPs = map[string]string{}
	ifaces, err := net.Interfaces()
	if err != nil {
		res.Error = "无法枚举网卡: " + err.Error()
		return ToJSON(res)
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		name := iface.Name
		if strings.HasPrefix(name, "tun") || strings.HasPrefix(name, "wg") || strings.HasPrefix(name, "tailscale") {
			continue
		}
		addrs, _ := iface.Addrs()
		for _, a := range addrs {
			ipnet, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			ip4 := ipnet.IP.To4()
			if ip4 == nil || ipnet.IP.IsLinkLocalUnicast() {
				continue
			}
			// 只处理 /24 或更小的网段；太大的网段按 /24 处理
			ones, _ := ipnet.Mask.Size()
			mask := net.CIDRMask(24, 32)
			if ones >= 24 {
				mask = net.CIDRMask(ones, 32)
			}
			subnets = append(subnets, subnet{iface: name, ip: ip4, mask: mask})
			selfIPs[ip4.String()] = name
		}
	}
	subnetSeen := map[string]bool{}
	for _, s := range subnets {
		network := s.ip.Mask(s.mask)
		key := network.String() + "/" + strconv.Itoa(cidrOnes(s.mask))
		if subnetSeen[key] {
			continue
		}
		subnetSeen[key] = true
		res.Subnets = append(res.Subnets, fmt.Sprintf("%s（%s）", key, s.iface))
	}

	// 收集要探测的 IP（对每个 /24 探测 .1-.254，最多 2 个网段，避免过慢）
	var targets []string
	seenTarget := map[string]bool{}
	subCount := 0
	for _, s := range subnets {
		ones, _ := s.mask.Size()
		if ones < 24 {
			continue
		}
		network := s.ip.Mask(s.mask)
		key := network.String()
		if seenTarget[key] {
			continue
		}
		seenTarget[key] = true
		subCount++
		if subCount > 2 {
			break
		}
		base := network.To4()
		for i := 1; i <= 254; i++ {
			ip := net.IPv4(base[0], base[1], base[2], byte(i))
			targets = append(targets, ip.String())
		}
	}
	if len(targets) == 0 {
		res.Error = "未找到可扫描的局域网网段"
		return ToJSON(res)
	}

	// 并发 ping 探测
	online := sync.Map{}
	var wg sync.WaitGroup
	sem := make(chan struct{}, 254)
	for _, ip := range targets {
		wg.Add(1)
		sem <- struct{}{}
		go func(ip string) {
			defer wg.Done()
			defer func() { <-sem }()
			r := pingProbe(ip, 1, 1)
			if r.OK {
				online.Store(ip, true)
			}
		}(ip)
	}
	wg.Wait()

	// ARP 表补充 MAC
	arp := map[string]string{}
	if _, out, _ := runCmd("ip", "neigh", "show"); out != "" {
		for _, line := range strings.Split(out, "\n") {
			fields := strings.Fields(line)
			if len(fields) < 3 {
				continue
			}
			ip := fields[0]
			if net.ParseIP(ip) == nil {
				continue
			}
			for i, f := range fields {
				if f == "lladdr" && i+1 < len(fields) {
					arp[ip] = fields[i+1]
				}
			}
		}
	}

	var ips []string
	online.Range(func(k, _ interface{}) bool {
		ips = append(ips, k.(string))
		return true
	})
	// 把 ARP 表里出现过的也加入（可能禁 ping 但在 ARP 中）
	for ip := range arp {
		if _, ok := online.Load(ip); !ok {
			online.Store(ip, true)
			ips = append(ips, ip)
		}
	}
	// IPv4 排序
	sort.Slice(ips, func(i, j int) bool {
		a := net.ParseIP(ips[i]).To4()
		b := net.ParseIP(ips[j]).To4()
		if a == nil || b == nil {
			return ips[i] < ips[j]
		}
		for k := 0; k < 4; k++ {
			if a[k] != b[k] {
				return a[k] < b[k]
			}
		}
		return false
	})

	// 反向解析主机名
	hostnames := sync.Map{}
	for _, ip := range ips {
		wg.Add(1)
		go func(ip string) {
			defer wg.Done()
			ctx, cancel := context.WithTimeout(context.Background(), 800*time.Millisecond)
			defer cancel()
			names, err := net.DefaultResolver.LookupAddr(ctx, ip)
			if err == nil && len(names) > 0 {
				hostnames.Store(ip, strings.TrimSuffix(names[0], "."))
			}
		}(ip)
	}
	wg.Wait()

	for _, ip := range ips {
		d := LanDevice{IP: ip, MAC: arp[ip], Online: true}
		if hn, ok := hostnames.Load(ip); ok {
			d.Hostname = hn.(string)
		}
		if ip == gw.Gateway {
			d.Role = "gateway"
		} else if _, ok := selfIPs[ip]; ok {
			d.Role = "self"
		} else {
			d.Role = "device"
		}
		res.Devices = append(res.Devices, d)
	}
	if res.Devices == nil {
		res.Devices = []LanDevice{}
	}
	res.Ms = time.Since(start).Milliseconds()
	return ToJSON(res)
}

func cidrOnes(mask net.IPMask) int {
	ones, _ := mask.Size()
	return ones
}

/* ============================================================
   接口流量统计
   ============================================================ */

type IfaceStat struct {
	Name      string `json:"name"`
	State     string `json:"state"`
	MTU       int    `json:"mtu"`
	SpeedMbps int    `json:"speedMbps"`
	RxBytes   uint64 `json:"rxBytes"`
	TxBytes   uint64 `json:"txBytes"`
	RxPackets uint64 `json:"rxPackets"`
	TxPackets uint64 `json:"txPackets"`
	RxErrors  uint64 `json:"rxErrors"`
	TxErrors  uint64 `json:"txErrors"`
	RxDropped uint64 `json:"rxDropped"`
	TxDropped uint64 `json:"txDropped"`
}

func readUint64File(path string) uint64 {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	v, _ := strconv.ParseUint(strings.TrimSpace(string(b)), 10, 64)
	return v
}

func IfaceStatsJSON() string {
	base := "/sys/class/net"
	entries, err := os.ReadDir(base)
	if err != nil {
		return ToJSON(map[string]string{"error": "无法读取网卡统计信息"})
	}
	var stats []IfaceStat
	for _, e := range entries {
		name := e.Name()
		dir := filepath.Join(base, name)
		st := IfaceStat{
			Name:      name,
			State:     strings.ToLower(readSysFileTrim(filepath.Join(dir, "operstate"))),
			RxBytes:   readUint64File(filepath.Join(dir, "statistics/rx_bytes")),
			TxBytes:   readUint64File(filepath.Join(dir, "statistics/tx_bytes")),
			RxPackets: readUint64File(filepath.Join(dir, "statistics/rx_packets")),
			TxPackets: readUint64File(filepath.Join(dir, "statistics/tx_packets")),
			RxErrors:  readUint64File(filepath.Join(dir, "statistics/rx_errors")),
			TxErrors:  readUint64File(filepath.Join(dir, "statistics/tx_errors")),
			RxDropped: readUint64File(filepath.Join(dir, "statistics/rx_dropped")),
			TxDropped: readUint64File(filepath.Join(dir, "statistics/tx_dropped")),
		}
		if v, err := strconv.Atoi(readSysFileTrim(filepath.Join(dir, "mtu"))); err == nil {
			st.MTU = v
		}
		if v, err := strconv.Atoi(readSysFileTrim(filepath.Join(dir, "speed"))); err == nil && v > 0 {
			st.SpeedMbps = v
		}
		stats = append(stats, st)
	}
	sort.Slice(stats, func(i, j int) bool {
		// 物理网卡在前，lo 靠后
		if stats[i].Name == "lo" {
			return false
		}
		if stats[j].Name == "lo" {
			return true
		}
		return stats[i].Name < stats[j].Name
	})
	return ToJSON(stats)
}

// 兼容：把 json 包用起来（ToJSON 已在 json.go 定义）
var _ = json.Marshal
