package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	"nettune/core"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	cmd := os.Args[1]
	switch cmd {
	case "info":
		core.PrintNetworkInfo()
	case "check":
		core.RunConnectivityCheck()
	case "reset":
		fs := flag.NewFlagSet("reset", flag.ExitOnError)
		apply := fs.Bool("apply", false, "真正执行重置命令（需要 root 权限）")
		iface := fs.String("iface", "", "指定操作的网卡名称")
		backup := fs.Bool("backup", false, "在执行前备份 /etc/resolv.conf")
		routes := fs.Bool("routes", false, "同时重置路由表（危险，默认跳过）")
		_ = fs.Parse(os.Args[2:])
		core.RunAllReset(*apply, *iface, *backup, !*routes)
	case "flush-dns":
		fs := flag.NewFlagSet("flush-dns", flag.ExitOnError)
		apply := fs.Bool("apply", false, "真正执行")
		_ = fs.Parse(os.Args[2:])
		core.FlushDNS(*apply)
	case "renew-dhcp":
		fs := flag.NewFlagSet("renew-dhcp", flag.ExitOnError)
		apply := fs.Bool("apply", false, "真正执行")
		iface := fs.String("iface", "", "指定网卡")
		_ = fs.Parse(os.Args[2:])
		core.RenewDHCP(*iface, *apply)
	case "restart-net":
		fs := flag.NewFlagSet("restart-net", flag.ExitOnError)
		apply := fs.Bool("apply", false, "真正执行")
		_ = fs.Parse(os.Args[2:])
		core.RestartNetworkManager(*apply)
	case "reset-iface":
		fs := flag.NewFlagSet("reset-iface", flag.ExitOnError)
		apply := fs.Bool("apply", false, "真正执行")
		_ = fs.Parse(os.Args[2:])
		args := fs.Args()
		if len(args) == 0 {
			fmt.Fprintln(os.Stderr, "[错误] 请指定网卡名称")
			os.Exit(1)
		}
		core.ResetInterface(args[0], *apply)
	case "reset-routes":
		fs := flag.NewFlagSet("reset-routes", flag.ExitOnError)
		apply := fs.Bool("apply", false, "真正执行")
		_ = fs.Parse(os.Args[2:])
		core.ResetRoutes(*apply)
	case "wifi-list":
		core.PrintWiFiList()
	case "wifi-password":
		fs := flag.NewFlagSet("wifi-password", flag.ExitOnError)
		_ = fs.Parse(os.Args[2:])
		args := fs.Args()
		if len(args) == 0 {
			fmt.Fprintln(os.Stderr, "[错误] 请指定 WiFi 名称")
			os.Exit(1)
		}
		core.PrintWiFiPassword(args[0])
	case "wifi-passwords":
		core.ScanOpenWiFiPasswordFiles()
	case "wifi-scan":
		core.PrintWiFiScan()
	case "wifi-current":
		core.GetWiFiCurrent()
	case "wifi-connect":
		fs := flag.NewFlagSet("wifi-connect", flag.ExitOnError)
		apply := fs.Bool("apply", false, "真正执行")
		password := fs.String("password", "", "WiFi 密码（不指定则尝试使用已保存配置）")
		_ = fs.Parse(os.Args[2:])
		args := fs.Args()
		if len(args) == 0 {
			fmt.Fprintln(os.Stderr, "[错误] 请指定 WiFi 名称")
			os.Exit(1)
		}
		core.ConnectWiFi(args[0], *password, *apply)
	case "wifi-disconnect":
		fs := flag.NewFlagSet("wifi-disconnect", flag.ExitOnError)
		apply := fs.Bool("apply", false, "真正执行")
		_ = fs.Parse(os.Args[2:])
		args := fs.Args()
		if len(args) == 0 {
			fmt.Fprintln(os.Stderr, "[错误] 请指定 WiFi 名称")
			os.Exit(1)
		}
		core.DisconnectWiFi(args[0], *apply)
	case "wifi-analysis":
		core.PrintWiFiAnalysis()
	case "wifi-priority":
		fs := flag.NewFlagSet("wifi-priority", flag.ExitOnError)
		_ = fs.Parse(os.Args[2:])
		args := fs.Args()
		if len(args) == 0 {
			core.PrintWiFiPriorities()
		} else if len(args) == 1 {
			fmt.Fprintln(os.Stderr, "[错误] 用法: nettune wifi-priority [<连接名> <优先级>]")
			os.Exit(1)
		} else {
			switch strings.ToLower(args[1]) {
			case "on", "auto":
				core.SetWiFiAutoConnect(args[0], true)
			case "off":
				core.SetWiFiAutoConnect(args[0], false)
			default:
				n, err := strconv.Atoi(args[1])
				if err != nil {
					fmt.Fprintf(os.Stderr, "[错误] 第二个参数需为优先级数字（-999~999），或 on/off（自动连接开关）: %s\n", args[1])
					os.Exit(1)
				}
				core.SetWiFiPriority(args[0], n)
			}
		}
	case "wifi-optimize":
		fs := flag.NewFlagSet("wifi-optimize", flag.ExitOnError)
		apply := fs.Bool("apply", false, "真正执行切换（默认只预览）")
		_ = fs.Parse(os.Args[2:])
		core.PrintWiFiOptimize(*apply)
	case "speedtest":
		core.RunSpeedTest()
	case "ports":
		core.RunLocalPorts()
	case "port-scan":
		fs := flag.NewFlagSet("port-scan", flag.ExitOnError)
		portStr := fs.String("ports", "", "要扫描的端口，用逗号分隔，默认扫描常用端口")
		_ = fs.Parse(os.Args[2:])
		args := fs.Args()
		if len(args) == 0 {
			fmt.Fprintln(os.Stderr, "[错误] 请指定目标主机")
			os.Exit(1)
		}
		var ports []int
		if *portStr != "" {
			for _, p := range strings.Split(*portStr, ",") {
				p = strings.TrimSpace(p)
				if p == "" {
					continue
				}
				port, err := strconv.Atoi(p)
				if err != nil {
					fmt.Fprintf(os.Stderr, "[错误] 无效端口: %s\n", p)
					os.Exit(1)
				}
				ports = append(ports, port)
			}
		}
		core.RunPortScan(args[0], ports)
	case "trace":
		fs := flag.NewFlagSet("trace", flag.ExitOnError)
		_ = fs.Parse(os.Args[2:])
		args := fs.Args()
		if len(args) == 0 {
			fmt.Fprintln(os.Stderr, "[错误] 请指定目标主机")
			os.Exit(1)
		}
		core.RunTraceroute(args[0])
	case "ip-detail":
		core.RunPublicIPDetail()
	case "whois":
		fs := flag.NewFlagSet("whois", flag.ExitOnError)
		_ = fs.Parse(os.Args[2:])
		args := fs.Args()
		if len(args) == 0 {
			fmt.Fprintln(os.Stderr, "[错误] 请指定域名")
			os.Exit(1)
		}
		core.RunWhois(args[0])
	case "deps":
		fs := flag.NewFlagSet("deps", flag.ExitOnError)
		apply := fs.Bool("apply", false, "自动安装缺失的依赖（需要 root 权限）")
		all := fs.Bool("all", false, "连同可选的 dig/traceroute/whois 等一起安装")
		_ = fs.Parse(os.Args[2:])
		core.RunDepsCLI(*apply, *all)
	case "version", "--version":
		core.PrintVersion()
	case "changelog":
		core.PrintChangelog()
	case "update":
		fs := flag.NewFlagSet("update", flag.ExitOnError)
		apply := fs.Bool("apply", false, "下载并安装最新版本（需要 root 权限）")
		_ = fs.Parse(os.Args[2:])
		core.RunUpdate(*apply)
	case "-h", "--help", "help":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "未知命令: %s\n", cmd)
		printUsage()
		os.Exit(1)
	}
}

// cliLang 返回命令行语言：NETTUNE_LANG=en 或系统 LANG 为英文时用英文
func cliLang() string {
	if v := strings.ToLower(os.Getenv("NETTUNE_LANG")); v != "" {
		if strings.HasPrefix(v, "zh") {
			return "zh"
		}
		if strings.HasPrefix(v, "en") {
			return "en"
		}
	}
	if l := strings.ToLower(os.Getenv("LC_ALL")); l != "" {
		if strings.HasPrefix(l, "zh") {
			return "zh"
		}
		if strings.HasPrefix(l, "en") {
			return "en"
		}
	}
	if l := strings.ToLower(os.Getenv("LANG")); l != "" {
		if strings.HasPrefix(l, "zh") {
			return "zh"
		}
		if strings.HasPrefix(l, "en") {
			return "en"
		}
	}
	return "en"
}

func printUsage() {
	if cliLang() == "en" {
		printUsageEN()
		return
	}
	fmt.Println(`用法: nettune <子命令> [选项]

信息/诊断:
  info              显示本机网络信息
  check             执行连通性诊断
  ip-detail         显示公网 IP 详细信息

网络重置:
  reset             执行网络重置/修复（默认仅预览）
  flush-dns         刷新 DNS 缓存
  renew-dhcp        释放并续期 DHCP
  restart-net       重启网络管理服务
  reset-iface       重启指定网卡
  reset-routes      重置路由表

WiFi:
  wifi-list         列出已保存的 WiFi
  wifi-password     查看指定 WiFi 的密码
  wifi-passwords    查看所有本地保存的 WiFi 密码
  wifi-scan         扫描附近 WiFi
  wifi-current      显示当前 WiFi 连接
  wifi-connect      连接 WiFi（--apply 执行，--password 指定密码）
  wifi-disconnect   断开 WiFi
  wifi-analysis     分析 WiFi 信道占用 / 信道带宽（20/40/80MHz），给出优化建议
  wifi-optimize     一键优化（切 5G / 换更宽带宽的 AP / 锁最佳节点 / 关省电），默认预览
  wifi-priority     显示/设置已保存 WiFi 的自动连接优先级（数字越大越优先）
                    例: nettune wifi-priority "501-5G" 20 / nettune wifi-priority "501-5G" off

运行环境:
  deps              检查运行依赖（--apply 自动安装缺失依赖，--all 含可选工具）

更新:
  version           显示当前版本
  changelog         显示更新日志
  update            检查新版本（--apply 下载并安装）

小工具:
  speedtest         下载速度测试
  ports             显示本机监听端口
  port-scan         端口扫描（默认常用端口，--ports 指定）
  trace             路由追踪
  whois             Whois 查询

reset/wifi-connect/wifi-disconnect 选项:
  --apply           真正执行命令（需要 root 权限）

示例:
  nettune info
  nettune check
  nettune wifi-current
  nettune wifi-password MyHomeWiFi
  nettune port-scan 192.168.1.1 --ports 22,80,443
  sudo nettune reset --apply --backup
  sudo nettune reset-iface eth0 --apply`)
}

func printUsageEN() {
	fmt.Println(`Usage: nettune <command> [options]

Info / diagnostics:
  info              Show network interfaces, IPs, gateway, DNS, public IP
  check             Run layered connectivity diagnostics
  ip-detail         Show public IP details

Network reset:
  reset             Repair network (preview by default, --apply to run)
  flush-dns         Flush DNS cache
  renew-dhcp        Release and renew DHCP lease
  restart-net       Restart network manager service
  reset-iface       Restart a network interface
  reset-routes      Reset routing table

WiFi:
  wifi-list         List saved WiFi networks
  wifi-password     Show password of a saved WiFi
  wifi-passwords    Show all locally saved WiFi passwords
  wifi-scan         Scan nearby WiFi networks
  wifi-current      Show current WiFi connection
  wifi-connect      Connect to WiFi (--apply to run, --password for the key)
  wifi-disconnect   Disconnect WiFi
  wifi-analysis     Analyse channel usage / bandwidth (20/40/80MHz) with advice
  wifi-optimize     One-click optimize (switch to 5G / wider AP / best BSSID / power save)
  wifi-priority     Show/set auto-connect priority of saved WiFi
                    e.g. nettune wifi-priority "Home-5G" 20 / nettune wifi-priority "Home-5G" off

Environment:
  deps              Check runtime dependencies (--apply to install, --all includes optional tools)

Update:
  version           Show current version
  changelog         Show changelog
  update            Check for new version (--apply downloads and installs)

Tools:
  speedtest         Download speed test
  ports             Show local listening ports
  port-scan         Port scan (default common ports, --ports to specify)
  trace             Traceroute
  whois             Whois lookup

Options for reset/wifi-connect/wifi-disconnect:
  --apply           Really execute the command (requires root)

Examples:
  nettune info
  nettune check
  nettune wifi-current
  nettune wifi-password HomeWiFi
  nettune port-scan 192.168.1.1 --ports 22,80,443
  sudo nettune reset --apply --backup
  sudo nettune reset-iface eth0 --apply`)
}
