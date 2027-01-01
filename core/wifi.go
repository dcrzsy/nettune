package core

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func nmcliAvailable() bool {
	_, err := os.Stat("/usr/bin/nmcli")
	return err == nil
}

func PrintWiFiList() {
	printSection("已保存的 WiFi 连接")
	if !nmcliAvailable() {
		fmt.Println("[错误] 未找到 nmcli，无法列出 WiFi 连接")
		return
	}
	code, stdout, stderr := runCmd("nmcli", "-t", "-f", "NAME,TYPE,DEVICE", "connection", "show")
	if code != 0 {
		fmt.Fprintln(os.Stderr, stderr)
		return
	}
	for _, line := range strings.Split(strings.TrimSpace(stdout), "\n") {
		parts := splitNmcliTerse(line)
		if len(parts) >= 2 && strings.Contains(parts[1], "wireless") {
			device := ""
			if len(parts) >= 3 {
				device = parts[2]
			}
			status := ""
			if device != "" && device != "--" {
				status = fmt.Sprintf(" [已连接: %s]", device)
			}
			fmt.Printf("  %s%s\n", parts[0], status)
		}
	}
}

func PrintWiFiPassword(ssid string) {
	printSection(fmt.Sprintf("WiFi 密码: %s", ssid))
	if !nmcliAvailable() {
		fmt.Println("[错误] 未找到 nmcli，尝试读取 NetworkManager 配置文件")
		printWiFiPasswordFromFile(ssid)
		return
	}
	// 尝试直接获取密码
	code, stdout, stderr := runCmd("nmcli", "-s", "-g", "802-11-wireless-security.psk", "connection", "show", ssid)
	if code == 0 && strings.TrimSpace(stdout) != "" {
		fmt.Printf("  密码: %s\n", strings.TrimSpace(stdout))
		return
	}
	// 失败则回退到完整输出并解析
	code, stdout, stderr = runCmd("nmcli", "-s", "connection", "show", ssid)
	if code != 0 {
		fmt.Fprintln(os.Stderr, stderr)
		return
	}
	found := false
	for _, line := range strings.Split(stdout, "\n") {
		if strings.Contains(line, "psk") || strings.Contains(line, "802-11-wireless-security.password") {
			fmt.Printf("  %s\n", strings.TrimSpace(line))
			found = true
		}
	}
	if !found {
		fmt.Println("  未找到密码，可能是未保存密码或使用企业级认证")
	}
}

func printWiFiPasswordFromFile(ssid string) {
	paths := []string{
		"/etc/NetworkManager/system-connections/" + ssid + ".nmconnection",
		"/etc/NetworkManager/system-connections/" + ssid,
	}
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(data), "\n") {
			if strings.HasPrefix(line, "psk=") {
				fmt.Printf("  密码: %s\n", strings.TrimPrefix(line, "psk="))
				return
			}
		}
	}
	fmt.Println("  未找到配置文件或密码")
}

func PrintWiFiScan() {
	printSection("附近 WiFi 扫描")
	if !nmcliAvailable() {
		fmt.Println("[错误] 未找到 nmcli，无法扫描 WiFi")
		return
	}
	code, stdout, stderr := runCmd("nmcli", "device", "wifi", "list")
	if code != 0 {
		fmt.Fprintln(os.Stderr, stderr)
		return
	}
	fmt.Println(stdout)
}

// nmcliErrLine 提炼 nmcli 的错误信息（去掉进度前缀、D-Bus 细节，只留最关键的一行）
func nmcliErrLine(stdout, stderr string) string {
	combined := strings.TrimSpace(stderr)
	if combined == "" {
		combined = strings.TrimSpace(stdout)
	}
	if combined == "" {
		return "nmcli 执行失败"
	}
	for _, line := range strings.Split(combined, "\n") {
		l := strings.TrimSpace(line)
		if l == "" {
			continue
		}
		// 去掉 "Error: " 前缀
		l = strings.TrimPrefix(l, "Error: ")
		// 常见中文错误信息友好化
		switch {
		case strings.Contains(l, "Secrets were required") || strings.Contains(l, "密码") && strings.Contains(l, "无效"):
			return "密码错误或该网络需要重新认证"
		case strings.Contains(l, "No network with SSID"):
			return "未找到该 WiFi（可能信号消失或名称有误）"
		case strings.Contains(l, "No connection with the name"):
			return "没有已保存的该 WiFi 配置"
		case strings.Contains(l, "not authorized"):
			return "权限不足，无法修改网络连接"
		case strings.Contains(l, "Connection activation failed"):
			return "连接激活失败（" + strings.TrimPrefix(l, "Connection activation failed: ") + "）"
		}
		return l
	}
	return "nmcli 执行失败"
}

func ConnectWiFi(ssid, password string, apply bool) {
	printSection(fmt.Sprintf("连接 WiFi: %s", ssid))
	if !nmcliAvailable() {
		fmt.Println("[错误] 未找到 nmcli，无法连接 WiFi")
		return
	}
	if apply && !requireRoot(apply) {
		return
	}
	var cmd []string
	if password != "" {
		cmd = []string{"nmcli", "device", "wifi", "connect", ssid, "password", password}
	} else {
		cmd = []string{"nmcli", "connection", "up", ssid}
	}
	if !apply {
		fmt.Printf("[预览] %s\n", strings.Join(cmd, " "))
		fmt.Println("\n[提示] 以上为预览内容，加 --apply 后才会真正执行。")
		return
	}
	fmt.Printf("[执行] %s\n", strings.Join(cmd, " "))
	code, stdout, stderr := runCmd(cmd[0], cmd[1:]...)
	if code == 0 {
		// nmcli 成功时会打印「连接已成功激活（D-Bus 活动路径: ...）」，对用户没有意义
		fmt.Printf("[成功] 已连接到 %s\n", ssid)
		return
	}
	fmt.Printf("[错误] 连接 %s 失败: %s\n", ssid, nmcliErrLine(stdout, stderr))
}

func DisconnectWiFi(ssid string, apply bool) {
	printSection(fmt.Sprintf("断开 WiFi: %s", ssid))
	if !nmcliAvailable() {
		fmt.Println("[错误] 未找到 nmcli，无法断开 WiFi")
		return
	}
	if apply && !requireRoot(apply) {
		return
	}
	cmd := []string{"nmcli", "connection", "down", ssid}
	if !apply {
		fmt.Printf("[预览] %s\n", strings.Join(cmd, " "))
		fmt.Println("\n[提示] 以上为预览内容，加 --apply 后才会真正执行。")
		return
	}
	fmt.Printf("[执行] %s\n", strings.Join(cmd, " "))
	code, stdout, stderr := runCmd(cmd[0], cmd[1:]...)
	if code == 0 {
		fmt.Printf("[成功] 已断开 %s\n", ssid)
		return
	}
	fmt.Printf("[错误] 断开 %s 失败: %s\n", ssid, nmcliErrLine(stdout, stderr))
}

func GetWiFiCurrent() {
	printSection("当前 WiFi 连接")
	if !nmcliAvailable() {
		fmt.Println("[错误] 未找到 nmcli")
		return
	}
	ssid, device, sig, name := activeWiFiInfo()
	if ssid == "" && device == "" {
		fmt.Println("  当前没有连接 WiFi")
		return
	}
	fmt.Printf("  SSID: %s\n", ssid)
	fmt.Printf("  设备: %s\n", device)
	if name != "" {
		fmt.Printf("  连接: %s\n", name)
	}
	if sig != "" {
		fmt.Printf("  信号: %s%%\n", sig)
	}
}

func ScanOpenWiFiPasswordFiles() {
	printSection("扫描本地保存的 WiFi 密码")
	if !isRoot() {
		fmt.Println("[提示] 读取 NetworkManager 配置文件需要 root 权限，以下结果可能不完整。")
	}
	dir := "/etc/NetworkManager/system-connections"
	entries, err := os.ReadDir(dir)
	if err != nil {
		fmt.Printf("[错误] 无法读取 %s: %v\n", dir, err)
		return
	}
	found := false
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		name := strings.TrimSuffix(entry.Name(), ".nmconnection")
		for _, line := range strings.Split(string(data), "\n") {
			if strings.HasPrefix(line, "psk=") {
				fmt.Printf("  %s: %s\n", name, strings.TrimPrefix(line, "psk="))
				found = true
				break
			}
		}
	}
	if !found {
		fmt.Println("  未找到保存的 WiFi 密码")
	}
}

func readLine(prompt string) string {
	fmt.Print(prompt)
	reader := bufio.NewReader(os.Stdin)
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
}
