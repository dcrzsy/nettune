package core

import (
	"encoding/json"
	"sync"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

func ToJSON(v interface{}) string {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Sprintf(`{"error": "%s"}`, err.Error())
	}
	return string(b)
}

// splitNmcliTerse 解析 nmcli -t 的「:」分隔行，尊重「\:」转义，
// 否则 BSSID（E0:B6:...）这类含冒号的字段会把列全部错位。
func splitNmcliTerse(line string) []string {
	var parts []string
	var cur strings.Builder
	escaped := false
	for _, r := range line {
		if escaped {
			cur.WriteRune(r)
			escaped = false
			continue
		}
		if r == '\\' {
			escaped = true
			continue
		}
		if r == ':' {
			parts = append(parts, cur.String())
			cur.Reset()
			continue
		}
		cur.WriteRune(r)
	}
	parts = append(parts, cur.String())
	return parts
}

// NetworkInfoJSON 返回结构化网络信息
func NetworkInfoJSON() string {
	type ifaceView struct {
		Name  string   `json:"name"`
		State string   `json:"state"`
		MAC   string   `json:"mac"`
		IPs   []string `json:"ips"`
	}

	interfaces := []ifaceView{}
	for _, i := range GetInterfaces() {
		interfaces = append(interfaces, ifaceView{
			Name:  i.Name,
			State: i.State,
			MAC:   i.MAC,
			IPs:   i.IPs,
		})
	}

	data := map[string]interface{}{
		"interfaces": interfaces,
		"gateway":    GetDefaultGateway(),
		"dns":        GetDNSServers(),
		"publicIP":   GetPublicIP(),
		"routes":     strings.Split(strings.TrimSpace(GetRoutingTable()), "\n"),
		"arp":        strings.Split(strings.TrimSpace(GetARPTable()), "\n"),
	}
	return ToJSON(data)
}

// ssidFromConnFile 从 NetworkManager 连接配置文件快速读取 SSID（免去逐个 nmcli 调用）
func ssidFromConnFile(name string) string {
	dir := "/etc/NetworkManager/system-connections"
	for _, fn := range []string{name + ".nmconnection", name} {
		data, err := os.ReadFile(filepath.Join(dir, fn))
		if err != nil {
			continue
		}
		sec := ""
		for _, line := range strings.Split(string(data), "\n") {
			t := strings.TrimSpace(line)
			if strings.HasPrefix(t, "[") {
				sec = strings.Trim(t, "[]")
				continue
			}
			if sec == "wifi" && strings.HasPrefix(t, "ssid=") {
				return strings.TrimSpace(strings.TrimPrefix(t, "ssid="))
			}
		}
	}
	return ""
}

// WiFiConnection 表示一个已保存的 WiFi
type WiFiConnection struct {
	Name   string `json:"name"`
	SSID   string `json:"ssid"`
	Active bool   `json:"active"`
	Device string `json:"device"`
}

// WiFiListJSON 返回已保存 WiFi 列表（SSID 用于和扫描结果匹配）
func WiFiListJSON() string {
	if !nmcliAvailable() {
		return ToJSON(map[string]string{"error": "未找到 nmcli"})
	}
	if cached, ok := wifiListCache.get("list"); ok {
		return cached
	}
	code, stdout, _ := runCmd("nmcli", "-t", "-f", "NAME,TYPE,DEVICE", "connection", "show")
	if code != 0 {
		return ToJSON(map[string]string{"error": "无法获取 WiFi 列表"})
	}
	var list []WiFiConnection
	for _, line := range strings.Split(strings.TrimSpace(stdout), "\n") {
		parts := splitNmcliTerse(line)
		if len(parts) >= 2 && strings.Contains(parts[1], "wireless") {
			device := ""
			if len(parts) >= 3 {
				device = parts[2]
			}
			// SSID 快速推导：优先读配置文件（root 下可用），否则从连接名推导
			// （自动生成的连接名为「自动 <SSID>」）。逐个调用 nmcli 会非常慢。
			ssid := ssidFromConnFile(parts[0])
			if ssid == "" {
				ssid = strings.TrimPrefix(parts[0], "自动 ")
			}
			// 若扫描结果里有同名 SSID，以扫描结果为准（连接名可能被人为改过）
			if ssid == "" {
				ssid = parts[0]
			}
			list = append(list, WiFiConnection{
				Name:   parts[0],
				SSID:   ssid,
				Active: device != "" && device != "--",
				Device: device,
			})
		}
	}
	out := ToJSON(list)
	wifiListCache.set("list", out)
	return out
}

// WiFiScanResult 表示扫描到的 WiFi
type WiFiScanResult struct {
	InUse    bool   `json:"inUse"`
	BSSID    string `json:"bssid"`
	SSID     string `json:"ssid"`
	Mode     string `json:"mode"`
	Channel  string `json:"channel"`
	Rate     string `json:"rate"`
	Signal   int    `json:"signal"`
	Bars     string `json:"bars"`
	Security string `json:"security"`
}

// nmcliScanList 读取附近 WiFi 扫描结果（带短 TTL 缓存，供多个接口共享）
func nmcliScanList() ([]WiFiScanResult, bool) {
	if !nmcliAvailable() {
		return nil, false
	}
	if cached, ok := wifiScanCache.get("scan"); ok {
		var list []WiFiScanResult
		if err := json.Unmarshal([]byte(cached), &list); err == nil {
			return list, true
		}
	}
	code, stdout, _ := runCmd("nmcli", "-t", "-f", "ACTIVE,BSSID,SSID,MODE,CHAN,RATE,SIGNAL,BARS,SECURITY", "device", "wifi", "list")
	if code != 0 {
		return nil, false
	}
	list := []WiFiScanResult{}
	for _, line := range strings.Split(strings.TrimSpace(stdout), "\n") {
		parts := splitNmcliTerse(line)
		if len(parts) < 9 {
			continue
		}
		signal, _ := strconv.Atoi(parts[6])
		list = append(list, WiFiScanResult{
			InUse:    parts[0] == "*" || parts[0] == "yes" || parts[0] == "是",
			BSSID:    parts[1],
			SSID:     parts[2],
			Mode:     parts[3],
			Channel:  parts[4],
			Rate:     parts[5],
			Signal:   signal,
			Bars:     parts[7],
			Security: parts[8],
		})
	}
	if b, err := json.Marshal(list); err == nil {
		wifiScanCache.set("scan", string(b))
	}
	return list, true
}

// WiFiScanJSON 返回附近 WiFi 扫描结果
func WiFiScanJSON() string {
	if !nmcliAvailable() {
		return ToJSON(map[string]string{"error": "未找到 nmcli"})
	}
	list, ok := nmcliScanList()
	if !ok {
		return ToJSON(map[string]string{"error": "无法扫描 WiFi"})
	}
	return ToJSON(list)
}

// activeWiFiInfo 取当前已连接的 WiFi 设备、SSID 与信号强度。
// 注意：连接名（NAME）可能和 SSID 不同（例如「自动 501-5G」），SSID 从扫描结果里取。
func activeWiFiInfo() (ssid, device, signal, connName string) {
	if !nmcliAvailable() {
		return "", "", "", ""
	}
	code, out, _ := runCmd("nmcli", "-t", "-f", "DEVICE,TYPE,STATE,CONNECTION", "device", "status")
	if code == 0 {
		for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
			p := splitNmcliTerse(line)
			if len(p) < 4 || p[1] != "wifi" {
				continue
			}
			if strings.HasPrefix(p[2], "connected") || strings.HasPrefix(p[2], "已连接") {
				device = p[0]
				connName = p[3]
				break
			}
		}
	}
	// 活动 SSID 与信号：ACTIVE,SSID,SIGNAL 顺序解析，SSID 里可能含冒号，只按前两列切
	code, out, _ = runCmd("nmcli", "-t", "-f", "ACTIVE,SSID,SIGNAL", "device", "wifi", "list")
	if code == 0 {
		for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
			p := splitNmcliTerse(line)
			if len(p) < 3 {
				continue
			}
			if p[0] == "yes" || p[0] == "是" {
				ssid = p[1]
				signal = p[2]
				break
			}
		}
	}
	if device != "" && ssid == "" {
		// 设备在线但扫描结果没标活动（例如刚从睡眠恢复），用连接名兜底
		if connName != "" {
			ssid = connName
		} else if code, out, _ := runCmd("nmcli", "-t", "-f", "GENERAL.CONNECTION", "device", "show", device); code == 0 {
			ssid = strings.TrimSpace(out)
		}
	}
	return
}

// WiFiCurrentJSON 返回当前 WiFi 连接
func WiFiCurrentJSON() string {
	if !nmcliAvailable() {
		return ToJSON(map[string]string{"error": "未找到 nmcli"})
	}
	ssid, device, sig, name := activeWiFiInfo()
	ip, gw := "", ""
	if device != "" {
		if iface, err := net.InterfaceByName(device); err == nil {
			if addrs, err := iface.Addrs(); err == nil {
				for _, a := range addrs {
					ipnet, ok := a.(*net.IPNet)
					if !ok || ipnet.IP.To4() == nil {
						continue
					}
					ip = ipnet.String()
					break
				}
			}
		}
	}
	if g := GetDefaultGateway(); g.Iface == device {
		gw = g.Gateway
	}
	return ToJSON(map[string]string{
		"ssid":    ssid,
		"device":  device,
		"signal":  sig,
		"name":    name,
		"ip":      ip,
		"gateway": gw,
	})
}

// PortEntry 表示一个监听端口
type PortEntry struct {
	Proto   string `json:"proto"`
	Local   string `json:"local"`
	State   string `json:"state"`
	Program string `json:"program"`
}

// LocalPortsJSON 返回本机监听端口
func LocalPortsJSON() string {
	var cmd []string
	if _, err := os.Stat("/usr/sbin/ss"); err == nil {
		cmd = []string{"ss", "-tlnp"}
	} else if _, err := os.Stat("/bin/netstat"); err == nil {
		cmd = []string{"netstat", "-tlnp"}
	} else {
		return ToJSON(map[string]string{"error": "未找到 ss 或 netstat"})
	}
	code, stdout, _ := runCmd(cmd[0], cmd[1:]...)
	if code != 0 {
		return ToJSON(map[string]string{"error": "无法获取端口信息"})
	}
	var entries []PortEntry
	re := regexp.MustCompile(`^(tcp6?)\s+\d+\s+\d+\s+(\S+)\s+(\S+)\s+(\w+)\s+(.*)$`)
	for _, line := range strings.Split(stdout, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "Netid") || strings.HasPrefix(line, "Proto") || strings.HasPrefix(line, "Active") {
			continue
		}
		if m := re.FindStringSubmatch(line); m != nil {
			entries = append(entries, PortEntry{
				Proto:   m[1],
				Local:   m[2],
				State:   m[4],
				Program: strings.TrimSpace(m[5]),
			})
		}
	}
	return ToJSON(entries)
}

// PublicIPDetail 公网 IP 结构化详情
type PublicIPDetail struct {
	IP          string `json:"ip"`
	City        string `json:"city"`
	Region      string `json:"region"`
	Country     string `json:"country"`
	CountryName string `json:"countryName"`
	Org         string `json:"org"`
	ASN         string `json:"asn"`
	Timezone    string `json:"timezone"`
	Source      string `json:"source"`
	Error       string `json:"error,omitempty"`
}

// FetchPublicIPDetail 从公共接口获取公网 IP 详情（ipapi.co / ipinfo.io）
func FetchPublicIPDetail() PublicIPDetail {
	urls := []string{
		"https://ipapi.co/json/",
		"https://ipinfo.io/json",
	}
	client := &http.Client{Timeout: 8 * time.Second}
	for _, u := range urls {
		resp, err := client.Get(u)
		if err != nil {
			continue
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			continue
		}
		var data map[string]interface{}
		if err := json.Unmarshal(body, &data); err != nil || len(data) == 0 {
			continue
		}
		str := func(k string) string {
			if v, ok := data[k]; ok && v != nil {
				return strings.TrimSpace(fmt.Sprintf("%v", v))
			}
			return ""
		}
		d := PublicIPDetail{
			IP:          str("ip"),
			City:        str("city"),
			Region:      str("region"),
			Country:     str("country"),
			CountryName: str("country_name"),
			Org:         str("org"),
			ASN:         str("asn"),
			Timezone:    str("timezone"),
			Source:      strings.TrimPrefix(strings.TrimPrefix(u, "https://"), "http://"),
		}
		if d.IP == "" {
			continue
		}
		// ipinfo 的 org 形如 "AS24400 China Mobile"，拆出 ASN 并把机构名单独保留
		if d.ASN == "" && strings.HasPrefix(strings.ToUpper(d.Org), "AS") {
			parts := strings.SplitN(d.Org, " ", 2)
			if len(parts) == 2 {
				d.ASN = parts[0]
				d.Org = strings.TrimSpace(parts[1])
			}
		}
		if d.CountryName == "" {
			d.CountryName = d.Country
		}
		return d
	}
	return PublicIPDetail{Error: "无法获取公网 IP 详细信息"}
}

// PublicIPDetailJSON 返回公网 IP 详情 JSON
func PublicIPDetailJSON() string {
	return ToJSON(FetchPublicIPDetail())
}

// SpeedTestResult 下载测速结果（含延迟与抖动）
type SpeedTestResult struct {
	OK         bool    `json:"ok"`
	URL        string  `json:"url"`
	SizeMB     float64 `json:"sizeMB"`
	Seconds    float64 `json:"seconds"`
	Mbps       float64 `json:"mbps"`
	LatencyMs  float64 `json:"latencyMs"`
	JitterMs   float64 `json:"jitterMs"`
	Loss       string  `json:"loss"`
	LatencyTo  string  `json:"latencyTo"`
	Error      string  `json:"error,omitempty"`
}

// RunSpeedTestResult 执行下载测速并返回结构化结果
func RunSpeedTestResult() SpeedTestResult {
	urls := []string{
		"https://mirrors.aliyun.com/ubuntu/ls-lR.gz",
		"https://mirror.nju.edu.cn/ubuntu/ls-lR.gz",
		"https://speed.cloudflare.com/__down?bytes=10000000",
	}
	client := &http.Client{Timeout: 30 * time.Second}
	lastErr := "所有测速地址均不可用"
	const maxBytes = 10 * 1024 * 1024
	for _, u := range urls {
		start := time.Now()
		req, _ := http.NewRequest("GET", u, nil)
		// 只下载前 10MB，测速不需要整个文件
		req.Header.Set("Range", fmt.Sprintf("bytes=0-%d", maxBytes-1))
		resp, err := client.Do(req)
		if err != nil {
			lastErr = err.Error()
			continue
		}
		if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent {
			resp.Body.Close()
			lastErr = fmt.Sprintf("测速地址返回 HTTP %d", resp.StatusCode)
			continue
		}
		n, copyErr := io.Copy(io.Discard, io.LimitReader(resp.Body, maxBytes))
		resp.Body.Close()
		if copyErr != nil || n == 0 {
			lastErr = "下载测速数据失败"
			continue
		}
		elapsed := time.Since(start).Seconds()
		if elapsed == 0 {
			elapsed = 0.001
		}
		return SpeedTestResult{
			OK:      true,
			URL:     u,
			SizeMB:  float64(n) / 1024 / 1024,
			Seconds: elapsed,
			Mbps:    float64(n) * 8 / elapsed / 1024 / 1024,
		}
	}
	return SpeedTestResult{OK: false, Error: lastErr}
}

// SpeedTestJSON 返回测速结果 JSON（下载速度 + 延迟/抖动）
func SpeedTestJSON() string {
	res := RunSpeedTestResult()
	// 延迟与抖动：ping 公共 DNS，稳定且普遍可达
	if r := pingProbe("223.5.5.5", 4, 2); r.AvgMs > 0 || r.OK {
		res.LatencyTo = "223.5.5.5"
		res.LatencyMs = r.AvgMs
		res.JitterMs = r.MdevMs
		res.Loss = r.Loss
	}
	return ToJSON(res)
}

// PortScanItem 单个端口的扫描结果
type PortScanItem struct {
	Port int  `json:"port"`
	Open bool `json:"open"`
}

// PortScanResult 端口扫描结果
type PortScanResult struct {
	Host  string         `json:"host"`
	Ports []PortScanItem `json:"ports"`
	Open  []int          `json:"open"`
	Error string         `json:"error,omitempty"`
}

// DefaultScanPorts 默认扫描的常用端口
func DefaultScanPorts() []int {
	return []int{21, 22, 23, 25, 53, 80, 110, 143, 443, 445, 3306, 3389, 5432, 8080, 8443}
}

// ScanPorts 扫描指定主机的端口（并发探测，最多 128 并发）
func ScanPorts(host string, ports []int) PortScanResult {
	if len(ports) == 0 {
		ports = DefaultScanPorts()
	}
	res := PortScanResult{Host: host, Ports: []PortScanItem{}, Open: []int{}}
	type outcome struct {
		idx  int
		port int
		open bool
	}
	outcomes := make([]outcome, len(ports))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 128)
	for i, port := range ports {
		i, port := i, port
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			addr := net.JoinHostPort(host, strconv.Itoa(port))
			conn, err := net.DialTimeout("tcp", addr, 800*time.Millisecond)
			open := err == nil
			if open {
				conn.Close()
			}
			outcomes[i] = outcome{idx: i, port: port, open: open}
		}()
	}
	wg.Wait()
	for _, o := range outcomes {
		res.Ports = append(res.Ports, PortScanItem{Port: o.port, Open: o.open})
		if o.open {
			res.Open = append(res.Open, o.port)
		}
	}
	return res
}

// PortScanJSON 扫描端口并返回 JSON
func PortScanJSON(host string, ports []int) string {
	return ToJSON(ScanPorts(host, ports))
}

// WiFiPasswordEntry 保存的 WiFi 凭据
type WiFiPasswordEntry struct {
	SSID     string `json:"ssid"`
	Password string `json:"password"`
}

// resolveWiFiConnName 把 SSID 或连接名解析成 NetworkManager 连接名
func resolveWiFiConnName(arg string) string {
	if arg == "" || !nmcliAvailable() {
		return arg
	}
	if c, out, _ := runCmd("nmcli", "-t", "-f", "NAME,TYPE", "connection", "show"); c == 0 {
		for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
			p := splitNmcliTerse(line)
			if len(p) < 2 || !strings.Contains(p[1], "wireless") {
				continue
			}
			if p[0] == arg {
				return arg
			}
			// 连接名可能和 SSID 不同（如「自动 501-5G」）
			if c2, o2, _ := runCmd("nmcli", "-t", "-f", "802-11-wireless.ssid", "connection", "show", p[0]); c2 == 0 {
				if sp := splitNmcliTerse(strings.TrimSpace(o2)); len(sp) >= 2 && sp[1] == arg {
					return p[0]
				}
			}
		}
	}
	return arg
}

// WiFiPasswordJSON 返回指定 WiFi（SSID 或连接名）的密码 JSON
func WiFiPasswordJSON(arg string) string {
	entry := WiFiPasswordEntry{SSID: arg}
	name := resolveWiFiConnName(arg)
	if nmcliAvailable() {
		for _, n := range []string{arg, name} {
			if n == "" {
				continue
			}
			code, stdout, _ := runCmd("nmcli", "-s", "-g", "802-11-wireless-security.psk", "connection", "show", n)
			if code == 0 && strings.TrimSpace(stdout) != "" {
				// 展示时优先用 SSID（连接名可能是「自动 xxx」）
				shown := arg
				entry.SSID = shown
				entry.Password = strings.TrimSpace(stdout)
				return ToJSON(entry)
			}
		}
	}
	// 回退：读取 NetworkManager 配置文件
	for _, p := range []string{
		"/etc/NetworkManager/system-connections/" + arg + ".nmconnection",
		"/etc/NetworkManager/system-connections/" + arg,
		"/etc/NetworkManager/system-connections/" + name + ".nmconnection",
		"/etc/NetworkManager/system-connections/" + name,
	} {
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(data), "\n") {
			if strings.HasPrefix(line, "psk=") {
				entry.Password = strings.TrimPrefix(line, "psk=")
				return ToJSON(entry)
			}
		}
	}
	return ToJSON(map[string]string{"ssid": arg, "error": "未找到该 WiFi 的密码，可能未保存或使用企业级认证"})
}

// AllWiFiPasswordsJSON 返回本地保存的所有 WiFi 密码 JSON
func AllWiFiPasswordsJSON() string {
	type listResult struct {
		Items []WiFiPasswordEntry `json:"items"`
		Error string              `json:"error,omitempty"`
	}
	res := listResult{Items: []WiFiPasswordEntry{}}
	dir := "/etc/NetworkManager/system-connections"
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsPermission(err) {
			res.Error = "读取 NetworkManager 配置需要管理员权限"
		} else {
			res.Error = "无法读取 " + dir
		}
		return ToJSON(res)
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		name := strings.TrimSuffix(e.Name(), ".nmconnection")
		for _, line := range strings.Split(string(data), "\n") {
			if strings.HasPrefix(line, "psk=") {
				res.Items = append(res.Items, WiFiPasswordEntry{
					SSID:     name,
					Password: strings.TrimPrefix(line, "psk="),
				})
				break
			}
		}
	}
	return ToJSON(res)
}
