package core

import (
	"fmt"
	"os"
	"strings"
)

func RunSpeedTest() {
	printSection("网速测试（下载）")
	res := RunSpeedTestResult()
	if !res.OK {
		fmt.Printf("  [错误] 测速失败: %s\n", res.Error)
		return
	}
	fmt.Printf("  测试地址: %s\n", res.URL)
	fmt.Printf("  下载大小: %.2f MB, 耗时: %.2f s, 速度: %.2f Mbps\n", res.SizeMB, res.Seconds, res.Mbps)
}

func RunPortScan(host string, ports []int) {
	printSection(fmt.Sprintf("端口扫描: %s", host))
	if len(ports) == 0 {
		ports = DefaultScanPorts()
	}
	fmt.Printf("  扫描端口: %v\n", ports)
	res := ScanPorts(host, ports)
	for _, p := range res.Ports {
		if p.Open {
			fmt.Printf("  [开放] %d\n", p.Port)
		}
	}
	fmt.Printf("  开放端口总数: %d\n", len(res.Open))
}

func RunTraceroute(host string) {
	printSection(fmt.Sprintf("路由追踪: %s", host))
	var cmd []string
	if _, err := os.Stat("/usr/sbin/traceroute"); err == nil {
		cmd = []string{"traceroute", "-n", host}
	} else if _, err := os.Stat("/usr/bin/tracepath"); err == nil {
		cmd = []string{"tracepath", host}
	} else {
		fmt.Println("[错误] 未找到 traceroute 或 tracepath")
		return
	}
	execOrPreview(cmd, true)
}

func RunLocalPorts() {
	printSection("本机监听端口")
	var cmd []string
	if _, err := os.Stat("/usr/sbin/ss"); err == nil {
		cmd = []string{"ss", "-tlnp"}
	} else if _, err := os.Stat("/bin/netstat"); err == nil {
		cmd = []string{"netstat", "-tlnp"}
	} else {
		fmt.Println("[错误] 未找到 ss 或 netstat")
		return
	}
	code, stdout, stderr := runCmd(cmd[0], cmd[1:]...)
	if code != 0 {
		fmt.Fprintln(os.Stderr, stderr)
		return
	}
	fmt.Println(stdout)
}

func RunPublicIPDetail() {
	printSection("公网 IP 详细信息")
	d := FetchPublicIPDetail()
	if d.Error != "" {
		fmt.Printf("  [错误] %s\n", d.Error)
		return
	}
	rows := []struct{ k, v string }{
		{"IP 地址", d.IP},
		{"城市", d.City},
		{"地区", d.Region},
		{"国家/地区", strings.TrimSpace(d.CountryName + " (" + d.Country + ")")},
		{"运营商", d.Org},
		{"ASN", d.ASN},
		{"时区", d.Timezone},
	}
	for _, r := range rows {
		if strings.TrimSpace(r.v) != "" {
			printKV(r.k, r.v, 1)
		}
	}
}

func RunWhois(domain string) {
	printSection(fmt.Sprintf("Whois: %s", domain))
	if _, err := os.Stat("/usr/bin/whois"); err != nil {
		fmt.Println("[错误] 未找到 whois 命令")
		return
	}
	code, stdout, stderr := runCmd("whois", domain)
	if code != 0 {
		fmt.Fprintln(os.Stderr, stderr)
		return
	}
	lines := strings.Split(stdout, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" && !strings.HasPrefix(trimmed, "%") && !strings.HasPrefix(trimmed, "#") {
			fmt.Println("  " + trimmed)
		}
	}
}
