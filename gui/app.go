package main

import (
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"nettune/core"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx context.Context
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// captureStdout 捕获函数执行期间的标准输出
func captureStdout(fn func()) string {
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w
	fn()
	w.Close()
	os.Stdout = old
	var buf bytes.Buffer
	_, _ = io.Copy(&buf, r)
	return buf.String()
}

// RelaunchAsRoot 以管理员身份重新启动本程序（用于普通用户启动时一键提权）
func (a *App) RelaunchAsRoot() string {
	exe, err := os.Executable()
	if err != nil {
		return "无法获取程序路径: " + err.Error()
	}
	// 程序可能以 nettune-gui（包装器）启动，真实二进制是同目录的 nettune-gui.real
	real := exe
	if strings.HasSuffix(real, "nettune-gui") {
		if _, err := os.Stat(real + ".real"); err == nil {
			real = real + ".real"
		}
	}
	cmd := exec.Command("pkexec", "env",
		"DISPLAY="+os.Getenv("DISPLAY"),
		"XAUTHORITY="+os.Getenv("XAUTHORITY"),
		real)
	if err := cmd.Start(); err != nil {
		return "启动失败: " + err.Error()
	}
	return ""
}

// IsRoot 返回当前是否 root
func (a *App) IsRoot() bool {
	return os.Geteuid() == 0
}

// GetNetworkInfo 返回本机网络信息
func (a *App) GetNetworkInfo() string {
	return captureStdout(core.PrintNetworkInfo)
}

// RunCheck 返回连通性诊断结果
func (a *App) RunCheck() string {
	return captureStdout(core.RunConnectivityCheck)
}

// GetPublicIPDetail 返回公网 IP 详细信息
func (a *App) GetPublicIPDetail() string {
	return captureStdout(core.RunPublicIPDetail)
}

// GetWiFiList 返回已保存 WiFi 列表
func (a *App) GetWiFiList() string {
	return captureStdout(core.PrintWiFiList)
}

// GetWiFiCurrent 返回当前 WiFi 连接
func (a *App) GetWiFiCurrent() string {
	return captureStdout(core.GetWiFiCurrent)
}

// GetWiFiScan 返回附近 WiFi 扫描结果
func (a *App) GetWiFiScan() string {
	return captureStdout(core.PrintWiFiScan)
}

// GetWiFiPassword 返回指定 WiFi 密码
func (a *App) GetWiFiPassword(ssid string) string {
	return captureStdout(func() { core.PrintWiFiPassword(ssid) })
}

// GetAllWiFiPasswords 返回本地保存的所有 WiFi 密码
func (a *App) GetAllWiFiPasswords() string {
	return captureStdout(core.ScanOpenWiFiPasswordFiles)
}

// ConnectWiFi 连接 WiFi
func (a *App) ConnectWiFi(ssid, password string) string {
	return captureStdout(func() { core.ConnectWiFi(ssid, password, true) })
}

// DisconnectWiFi 断开 WiFi
func (a *App) DisconnectWiFi(ssid string) string {
	return captureStdout(func() { core.DisconnectWiFi(ssid, true) })
}

// RunSpeedTest 执行下载速度测试
func (a *App) RunSpeedTest() string {
	return captureStdout(core.RunSpeedTest)
}

// RunLocalPorts 返回本机监听端口
func (a *App) RunLocalPorts() string {
	return captureStdout(core.RunLocalPorts)
}

// RunPortScan 执行端口扫描
func (a *App) RunPortScan(host, ports string) string {
	var portList []int
	if ports != "" {
		for _, p := range strings.Split(ports, ",") {
			p = strings.TrimSpace(p)
			if p == "" {
				continue
			}
			port, err := strconv.Atoi(p)
			if err != nil {
				return "[错误] 无效端口: " + p
			}
			portList = append(portList, port)
		}
	}
	return captureStdout(func() { core.RunPortScan(host, portList) })
}

// RunTraceroute 执行路由追踪
func (a *App) RunTraceroute(host string) string {
	return captureStdout(func() { core.RunTraceroute(host) })
}

// RunWhois 执行 Whois 查询
func (a *App) RunWhois(domain string) string {
	return captureStdout(func() { core.RunWhois(domain) })
}

// RunReset 执行网络重置
func (a *App) RunReset(iface string, backup, resetRoutes bool) string {
	return captureStdout(func() { core.RunAllReset(true, iface, backup, !resetRoutes) })
}

// FlushDNS 刷新 DNS 缓存
func (a *App) FlushDNS() string {
	return captureStdout(func() { core.FlushDNS(true) })
}

// RenewDHCP 续期 DHCP
func (a *App) RenewDHCP(iface string) string {
	return captureStdout(func() { core.RenewDHCP(iface, true) })
}

// RestartNetworkManager 重启网络管理服务
func (a *App) RestartNetworkManager() string {
	return captureStdout(func() { core.RestartNetworkManager(true) })
}

// ResetInterface 重启指定网卡
func (a *App) ResetInterface(iface string) string {
	return captureStdout(func() { core.ResetInterface(iface, true) })
}

// GetNetworkInfoJSON 返回结构化网络信息 JSON
func (a *App) GetNetworkInfoJSON() string {
	return core.NetworkInfoJSON()
}

// RunCheckJSON 返回结构化连通性诊断 JSON
func (a *App) RunCheckJSON() string {
	return core.ToJSON(core.GetCheckResult())
}

// GetWiFiListJSON 返回已保存 WiFi 列表 JSON
func (a *App) GetWiFiListJSON() string {
	return core.WiFiListJSON()
}

// GetWiFiScanJSON 返回附近 WiFi 扫描 JSON
func (a *App) GetWiFiScanJSON() string {
	return core.WiFiScanJSON()
}

// GetWiFiCurrentJSON 返回当前 WiFi 连接 JSON
func (a *App) GetWiFiCurrentJSON() string {
	return core.WiFiCurrentJSON()
}

// RunLocalPortsJSON 返回本机监听端口 JSON
func (a *App) RunLocalPortsJSON() string {
	return core.LocalPortsJSON()
}

// GetSystemLang 返回系统界面语言（用于「跟随系统」语言的判断）
func (a *App) GetSystemLang() string {
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		v := strings.TrimSpace(os.Getenv(k))
		if v == "" {
			continue
		}
		v = strings.ToLower(v)
		if v == "c" || v == "posix" {
			return "en"
		}
		if v == "c.utf-8" || v == "c.utf8" {
			return "en"
		}
		if strings.HasPrefix(v, "zh") {
			return "zh"
		}
		if strings.HasPrefix(v, "en") {
			return "en"
		}
		return strings.SplitN(v, ".", 2)[0]
	}
	// 兜底：读 /etc/default/locale
	if b, err := os.ReadFile("/etc/default/locale"); err == nil {
		for _, line := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(line, "LANG=") {
				v := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(line, "LANG=")))
				if strings.HasPrefix(v, "zh") {
					return "zh"
				}
			}
		}
	}
	return "en"
}

// CheckDepsJSON 检查运行依赖
func (a *App) CheckDepsJSON() string {
	return core.CheckDepsJSON()
}

// InstallDepsJSON 自动安装缺失的依赖（includeOptional 为 true 时连同可选工具一起装）
func (a *App) InstallDepsJSON(includeOptional bool) string {
	return core.InstallDepsJSON(includeOptional)
}

// GetVersion 返回当前版本号
func (a *App) GetVersion() string {
	return core.Version
}

// VersionInfoJSON 返回当前版本、安装方式与更新日志
func (a *App) VersionInfoJSON() string {
	return core.VersionInfoJSON()
}

// CheckUpdateJSON 检查新版本（GitHub Releases）
func (a *App) CheckUpdateJSON() string {
	return core.UpdateCheckJSON()
}

// ApplyUpdateJSON 下载并安装最新版本
func (a *App) ApplyUpdateJSON() string {
	return core.ApplyUpdateJSON()
}

// RestartApp 重新启动本程序（更新后生效）
func (a *App) RestartApp() string {
	exe, err := os.Executable()
	if err != nil {
		return "无法获取程序路径: " + err.Error()
	}
	cmd := exec.Command(exe)
	cmd.Env = os.Environ()
	if err := cmd.Start(); err != nil {
		return "启动失败: " + err.Error()
	}
	if a.ctx != nil {
		runtime.Quit(a.ctx)
	}
	return ""
}

// GetPublicIPDetailJSON 返回公网 IP 详细信息 JSON（结构化字段）
func (a *App) GetPublicIPDetailJSON() string {
	return core.PublicIPDetailJSON()
}

// RunSpeedTestJSON 执行下载测速并返回结构化结果 JSON
func (a *App) RunSpeedTestJSON() string {
	return core.SpeedTestJSON()
}

// RunPortScanJSON 执行端口扫描并返回结构化结果 JSON
func (a *App) RunPortScanJSON(host, ports string) string {
	var portList []int
	if ports != "" {
		for _, p := range strings.Split(ports, ",") {
			p = strings.TrimSpace(p)
			if p == "" {
				continue
			}
			port, err := strconv.Atoi(p)
			if err != nil {
				return core.ToJSON(map[string]string{"host": host, "error": "无效端口: " + p})
			}
			portList = append(portList, port)
		}
	}
	return core.PortScanJSON(host, portList)
}

// DiagnoseTargetJSON 综合诊断目标主机/URL（DNS/Ping/TCP/HTTP/证书）
func (a *App) DiagnoseTargetJSON(target string) string {
	return core.TargetDiagJSON(target)
}

// TracerouteJSON 路由追踪，返回结构化 hops
func (a *App) TracerouteJSON(host string) string {
	return core.TracerouteJSON(host)
}

// DNSQueryJSON DNS 查询（支持指定记录类型与服务器）
func (a *App) DNSQueryJSON(domain, qtype, server string) string {
	return core.DNSQueryJSON(domain, qtype, server)
}

// WhoisJSON Whois 查询，返回结构化字段
func (a *App) WhoisJSON(domain string) string {
	return core.WhoisJSON(domain)
}

// LanScanJSON 局域网设备扫描
func (a *App) LanScanJSON() string {
	return core.LanScanJSON()
}

// IfaceStatsJSON 网卡流量统计
func (a *App) IfaceStatsJSON() string {
	return core.IfaceStatsJSON()
}

// WiFiChannelAnalysisJSON 分析附近 WiFi 信道占用并给出优化建议
func (a *App) WiFiChannelAnalysisJSON() string {
	return core.WiFiChannelAnalysisJSON()
}

// RouterSetChannelJSON 尝试自动登录路由器并修改指定频段的信道
func (a *App) RouterSetChannelJSON(user, pass, band string, target int) string {
	return core.RouterSetChannelJSON(user, pass, band, target)
}

// WiFiAutoOptimizeJSON 一键优化：在本地自动执行可做的优化（切 5G、锁最佳节点、关省电）
func (a *App) WiFiAutoOptimizeJSON() string {
	return core.WiFiAutoOptimizeJSON()
}

// WiFiAutoOptimizePreviewJSON 一键优化预览：返回有哪些可自动执行的优化（不执行）
func (a *App) WiFiAutoOptimizePreviewJSON() string {
	return core.WiFiAutoOptimizePreviewJSON()
}

// WiFiLockBSSIDJSON 把当前连接锁定到指定 BSSID（空字符串取消锁定）
func (a *App) WiFiLockBSSIDJSON(bssid string) string {
	return core.WiFiLockBSSIDJSON(bssid)
}

// GetWiFiPrioritiesJSON 返回已保存 WiFi 连接的自动连接优先级
func (a *App) GetWiFiPrioritiesJSON() string {
	return core.WiFiPrioritiesJSON()
}

// SetWiFiPriorityJSON 设置已保存 WiFi 连接的自动连接优先级
func (a *App) SetWiFiPriorityJSON(name string, priority int) string {
	return core.SetWiFiPriorityJSON(name, priority)
}

// SetWiFiAutoConnectJSON 打开/关闭某条已保存 WiFi 的自动连接
func (a *App) SetWiFiAutoConnectJSON(name string, on bool) string {
	return core.SetWiFiAutoConnectJSON(name, on)
}

// RouterInfoJSON 返回默认网关路由器管理页信息
func (a *App) RouterInfoJSON() string {
	return core.RouterInfoJSON()
}

// OpenURL 用系统默认浏览器打开 http/https 链接（用于打开路由器管理页）
func (a *App) OpenURL(url string) string {
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		return "只允许打开 http/https 地址"
	}
	if a.ctx != nil {
		runtime.BrowserOpenURL(a.ctx, url)
	}
	return ""
}

// GetWiFiPasswordJSON 返回指定 WiFi 密码 JSON
func (a *App) GetWiFiPasswordJSON(ssid string) string {
	return core.WiFiPasswordJSON(ssid)
}

// GetAllWiFiPasswordsJSON 返回所有已保存 WiFi 密码 JSON
func (a *App) GetAllWiFiPasswordsJSON() string {
	return core.AllWiFiPasswordsJSON()
}
