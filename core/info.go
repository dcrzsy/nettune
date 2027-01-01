package core

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"
)

type Interface struct {
	Name  string
	State string
	MAC   string
	IPs   []string
}

type Gateway struct {
	Gateway string
	Iface   string
	Metric  string
}

func getOperstate(name string) string {
	data, err := os.ReadFile("/sys/class/net/" + name + "/operstate")
	if err != nil {
		return "UNKNOWN"
	}
	return strings.ToUpper(strings.TrimSpace(string(data)))
}

func GetInterfaces() []Interface {
	var result []Interface
	nifs, err := net.Interfaces()
	if err != nil {
		return result
	}
	for _, nif := range nifs {
		addrs, err := nif.Addrs()
		var ips []string
		if err == nil {
			for _, addr := range addrs {
				ips = append(ips, addr.String())
			}
		}
		state := getOperstate(nif.Name)
		if state == "UNKNOWN" {
			if nif.Flags&net.FlagUp != 0 {
				state = "UP"
			} else {
				state = "DOWN"
			}
		}
		mac := nif.HardwareAddr.String()
		if mac == "" {
			mac = "N/A"
		}
		result = append(result, Interface{
			Name:  nif.Name,
			State: state,
			MAC:   mac,
			IPs:   ips,
		})
	}
	return result
}

func GetDefaultGateway() Gateway {
	code, stdout, _ := runCmd("ip", "route", "show", "default")
	if code != 0 || stdout == "" {
		return Gateway{}
	}
	lines := strings.Split(strings.TrimSpace(stdout), "\n")
	if len(lines) == 0 {
		return Gateway{}
	}
	parts := strings.Fields(lines[0])
	gw := Gateway{}
	for i, p := range parts {
		switch p {
		case "via":
			if i+1 < len(parts) {
				gw.Gateway = parts[i+1]
			}
		case "dev":
			if i+1 < len(parts) {
				gw.Iface = parts[i+1]
			}
		case "metric":
			if i+1 < len(parts) {
				gw.Metric = parts[i+1]
			}
		}
	}
	return gw
}

func GetDNSServers() []string {
	data, err := os.ReadFile("/etc/resolv.conf")
	if err != nil {
		return nil
	}
	var servers []string
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "nameserver") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				servers = append(servers, parts[1])
			}
		}
	}
	return servers
}

func GetPublicIP() string {
	if ip, ok := publicIPCache.get("ip"); ok {
		return ip
	}
	// 纯 HTTP：不依赖 curl，且环境里有代理时自动走代理（GUI 以 root 运行时会丢掉用户代理环境变量，
	// 所以这里再探测本机常见代理端口作为兜底）
	urls := []string{
		"https://ipinfo.io/ip",
		"https://ipapi.co/ip/",
		"https://checkip.amazonaws.com",
		"https://ipv4.icanhazip.com",
		"https://api.ipify.org",
	}
	fetch := func(c *http.Client, u string) string {
		resp, err := c.Get(u)
		if err != nil {
			return ""
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			return ""
		}
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 256))
		ip := strings.TrimSpace(string(b))
		if net.ParseIP(ip) != nil {
			return ip
		}
		return ""
	}
	// 并发竞速：先返回成功的地址，比串行逐个超时快很多
	race := func(c *http.Client, list []string) string {
		ch := make(chan string, len(list))
		for _, u := range list {
			u := u
			go func() { ch <- fetch(c, u) }()
		}
		for range list {
			select {
			case ip := <-ch:
				if ip != "" {
					return ip
				}
			case <-time.After(6 * time.Second):
				return ""
			}
		}
		return ""
	}
	client := &http.Client{Timeout: 5 * time.Second}
	if ip := race(client, urls); ip != "" {
		publicIPCache.set("ip", ip)
		return ip
	}
	// 兜底：探测本机代理端口
	for _, port := range []int{7897, 7890, 7891, 10809, 10808, 8080, 2080} {
		proxyURL := fmt.Sprintf("http://127.0.0.1:%d", port)
		if pu, err := url.Parse(proxyURL); err == nil {
			pc := &http.Client{Timeout: 4 * time.Second, Transport: &http.Transport{Proxy: http.ProxyURL(pu)}}
			if ip := race(pc, urls[:3]); ip != "" {
				publicIPCache.set("ip", ip)
				return ip
			}
		}
	}
	// 失败时回退到上一次结果，避免界面闪成「无法获取」
	if ip, ok := publicIPCache.getStale("ip"); ok {
		return ip
	}
	return "无法获取"
}

func GetRoutingTable() string {
	code, stdout, _ := runCmd("ip", "route", "show")
	if code == 0 {
		return stdout
	}
	return "无法获取路由表"
}

func GetARPTable() string {
	code, stdout, _ := runCmd("ip", "neigh", "show")
	if code == 0 {
		return stdout
	}
	return "无法获取 ARP 表"
}

func PrintNetworkInfo() {
	printSection("网卡信息")
	for _, iface := range GetInterfaces() {
		printKV("名称", iface.Name, 0)
		printKV("状态", iface.State, 1)
		printKV("MAC", iface.MAC, 1)
		if len(iface.IPs) > 0 {
			printKV("IP", strings.Join(iface.IPs, ", "), 1)
		} else {
			printKV("IP", "N/A", 1)
		}
		fmt.Println()
	}

	printSection("默认网关")
	gw := GetDefaultGateway()
	printKV("网关", orNA(gw.Gateway), 0)
	printKV("出口网卡", orNA(gw.Iface), 0)
	printKV("Metric", orNA(gw.Metric), 0)

	printSection("DNS 服务器")
	dns := GetDNSServers()
	printKV("DNS", orNA(strings.Join(dns, ", ")), 0)

	printSection("公网 IP")
	printKV("公网 IP", GetPublicIP(), 0)

	printSection("路由表")
	fmt.Println(GetRoutingTable())

	printSection("ARP 表")
	fmt.Println(GetARPTable())
}

func orNA(s string) string {
	if s == "" {
		return "N/A"
	}
	return s
}

var lossRegex = regexp.MustCompile(`([\d\.]+)% packet loss`)
