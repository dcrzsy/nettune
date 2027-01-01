package core

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

func execOrPreview(cmd []string, apply bool) {
	cmdStr := strings.Join(cmd, " ")
	if apply {
		fmt.Printf("[执行] %s\n", cmdStr)
		code, stdout, stderr := runCmd(cmd[0], cmd[1:]...)
		if stdout != "" {
			fmt.Print(stdout)
		}
		if stderr != "" {
			fmt.Fprint(os.Stderr, stderr)
		}
		if code != 0 {
			msg := strings.TrimSpace(stderr)
			if msg == "" {
				msg = strings.TrimSpace(stdout)
			}
			if msg == "" {
				msg = fmt.Sprintf("退出码 %d", code)
			}
			// 只取第一行，避免把整段 stderr 塞进一行
			if i := strings.IndexByte(msg, '\n'); i >= 0 {
				msg = msg[:i]
			}
			fmt.Printf("[错误] %s 失败: %s\n", cmd[0], msg)
		}
	} else {
		fmt.Printf("[预览] %s\n", cmdStr)
	}
}

func FlushDNS(apply bool) {
	printSection("刷新 DNS 缓存")
	commands := [][]string{
		{"resolvectl", "flush-caches"},
		{"systemd-resolve", "--flush-caches"},
	}
	// 只执行系统中实际存在的命令，避免对不存在的命令报一个误导性的失败
	ran := 0
	failed := 0
	for _, cmd := range commands {
		if _, err := exec.LookPath(cmd[0]); err != nil {
			continue
		}
		ran++
		if apply {
			out := captureCmd(cmd)
			fmt.Printf("[执行] %s\n", strings.Join(cmd, " "))
			if out != "" {
				fmt.Print(out)
			}
			if strings.Contains(out, "[错误]") {
				failed++
			}
		} else {
			execOrPreview(cmd, apply)
		}
	}
	if ran == 0 {
		fmt.Println("[警告] 未找到 resolvectl 或 systemd-resolve，无法刷新 DNS 缓存")
	} else if apply && failed < ran {
		fmt.Println("[成功] DNS 缓存已刷新")
	}
}

// captureCmd 执行命令并捕获 stdout/stderr，返回与 execOrPreview 相同的输出格式
func captureCmd(cmd []string) string {
	code, stdout, stderr := runCmd(cmd[0], cmd[1:]...)
	if code == 0 {
		return stdout
	}
	msg := strings.TrimSpace(stderr)
	if msg == "" {
		msg = strings.TrimSpace(stdout)
	}
	if msg == "" {
		msg = fmt.Sprintf("退出码 %d", code)
	}
	if i := strings.IndexByte(msg, '\n'); i >= 0 {
		msg = msg[:i]
	}
	return fmt.Sprintf("[错误] %s 失败: %s\n", cmd[0], msg)
}

func RenewDHCP(iface string, apply bool) {
	printSection("续期 DHCP")
	if _, err := exec.LookPath("nmcli"); err == nil {
		if iface != "" {
			execOrPreview([]string{"nmcli", "device", "reapply", iface}, apply)
		} else {
			execOrPreview([]string{"nmcli", "networking", "off"}, apply)
			execOrPreview([]string{"nmcli", "networking", "on"}, apply)
		}
	} else if _, err := exec.LookPath("dhclient"); err == nil {
		if iface != "" {
			execOrPreview([]string{"dhclient", "-r", iface}, apply)
			execOrPreview([]string{"dhclient", iface}, apply)
		} else {
			execOrPreview([]string{"dhclient", "-r"}, apply)
			execOrPreview([]string{"dhclient"}, apply)
		}
	} else {
		fmt.Println("[警告] 未找到 nmcli 或 dhclient，无法续期 DHCP")
	}
}

func RestartNetworkManager(apply bool) {
	printSection("重启网络管理服务")
	services := []string{"NetworkManager", "systemd-networkd"}
	for _, svc := range services {
		if _, err := os.Stat("/lib/systemd/system/" + svc + ".service"); err == nil {
			execOrPreview([]string{"systemctl", "restart", svc}, apply)
		}
	}
}

func ResetInterface(iface string, apply bool) {
	printSection(fmt.Sprintf("重启网卡 %s", iface))
	execOrPreview([]string{"ip", "link", "set", "dev", iface, "down"}, apply)
	execOrPreview([]string{"ip", "link", "set", "dev", iface, "up"}, apply)
}

func ResetRoutes(apply bool) {
	printSection("重置路由表")
	fmt.Println("[警告] 此操作将清空路由表并尝试从当前默认网关恢复，可能导致断网。")
	if apply && !confirm("确认清空并重建路由表？") {
		fmt.Println("已取消")
		return
	}
	_, stdout, _ := runCmd("ip", "route", "show", "default")
	defaultRoute := strings.TrimSpace(stdout)
	if defaultRoute != "" {
		fmt.Printf("[备份] 当前默认路由: %s\n", defaultRoute)
	}
	execOrPreview([]string{"ip", "route", "flush", "table", "main"}, apply)
	if defaultRoute != "" {
		parts := strings.Fields(defaultRoute)
		var via, dev string
		for i, p := range parts {
			if p == "via" && i+1 < len(parts) {
				via = parts[i+1]
			}
			if p == "dev" && i+1 < len(parts) {
				dev = parts[i+1]
			}
		}
		if via != "" && dev != "" {
			execOrPreview([]string{"ip", "route", "add", "default", "via", via, "dev", dev}, apply)
		} else {
			fmt.Println("[错误] 无法解析默认路由信息")
		}
	}
}

func RunAllReset(apply bool, iface string, backup bool, skipRoutes bool) {
	printSection("网络重置")
	if apply && !isRoot() {
		fmt.Println("[错误] 网络重置需要 root 权限，请使用 sudo 运行。")
		return
	}
	if apply && !confirm("即将执行网络重置操作，是否继续？") {
		fmt.Println("已取消")
		return
	}

	if backup && apply {
		bak := backupFile("/etc/resolv.conf")
		if bak != "" {
			fmt.Printf("[备份] /etc/resolv.conf -> %s\n", bak)
		}
	}

	FlushDNS(apply)
	if iface != "" {
		ResetInterface(iface, apply)
	}
	RenewDHCP(iface, apply)
	RestartNetworkManager(apply)
	if !skipRoutes {
		ResetRoutes(apply)
	}

	if !apply {
		fmt.Println("\n[提示] 以上为预览内容，加 --apply 后才会真正执行。")
	}
}

func backupFile(path string) string {
	info, err := os.Stat(path)
	if err != nil {
		return ""
	}
	if info.IsDir() {
		return ""
	}
	timestamp := time.Now().Format("20060102_150405")
	backupPath := fmt.Sprintf("%s.bak.%s", path, timestamp)
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	if err := os.WriteFile(backupPath, data, info.Mode()); err != nil {
		return ""
	}
	return backupPath
}
