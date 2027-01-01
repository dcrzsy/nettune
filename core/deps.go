package core

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// 依赖项：一部分是命令，一部分是 GUI 运行库
type DepItem struct {
	Key      string `json:"key"`
	Name     string `json:"name"`
	Desc     string `json:"desc"`
	Required bool   `json:"required"`
	Missing  bool   `json:"missing"`
	Detail   string `json:"detail,omitempty"`
}

// DepsReport 依赖检查结果
type DepsReport struct {
	PM      string    `json:"pm"` // apt | dnf | pacman | zypper | ""
	Ready   bool      `json:"ready"`
	Missing []DepItem `json:"missing"`
	All     []DepItem `json:"all"`
}

// DepsInstallResult 依赖安装结果
type DepsInstallResult struct {
	OK      bool   `json:"ok"`
	Message string `json:"message"`
	Output  string `json:"output,omitempty"`
	Report  string `json:"report,omitempty"` // 安装后的检查结果 JSON
}

func detectPM() string {
	for _, pm := range []string{"apt-get", "dnf", "pacman", "zypper"} {
		if _, err := exec.LookPath(pm); err == nil {
			return pm
		}
	}
	return ""
}

func hasCmd(c string) bool {
	_, err := exec.LookPath(c)
	return err == nil
}

// hasSharedLib 检查动态库是否存在（ldconfig -p 输出里查）
var ldconfigCache string

func hasSharedLib(name string) bool {
	if ldconfigCache == "" {
		// 常见路径直接找，避免每次执行 ldconfig
		paths := []string{
			"/usr/lib/x86_64-linux-gnu", "/usr/lib/aarch64-linux-gnu",
			"/usr/lib64", "/usr/lib", "/lib/x86_64-linux-gnu", "/lib64",
		}
		var sb strings.Builder
		for _, p := range paths {
			entries, err := os.ReadDir(p)
			if err != nil {
				continue
			}
			for _, e := range entries {
				sb.WriteString(e.Name())
				sb.WriteByte('\n')
			}
		}
		ldconfigCache = sb.String()
	}
	for _, line := range strings.Split(ldconfigCache, "\n") {
		if strings.HasPrefix(line, name) {
			return true
		}
	}
	return false
}

// depSpec 一项依赖的检测方式与各包管理器对应的包名
type depSpec struct {
	Key      string
	Name     string
	Desc     string
	Required bool
	Check    func() bool
	// 包名：按 apt / dnf / pacman 给出候选列表（取第一个可用的）
	Pkgs map[string][]string
}

func depsSpecs() []depSpec {
	return []depSpec{
		{
			Key: "webkit", Name: "WebKitGTK 运行库", Desc: "GUI 界面渲染（libwebkit2gtk-4.1）", Required: true,
			Check: func() bool { return hasSharedLib("libwebkit2gtk-4.1.so") || hasSharedLib("libwebkit2gtk-4.0.so") },
			Pkgs: map[string][]string{
				"apt":    {"libwebkit2gtk-4.1-0", "libwebkit2gtk-4.0-37"},
				"dnf":    {"webkit2gtk4.1", "webkit2gtk3"},
				"pacman": {"webkit2gtk-4.1", "webkit2gtk"},
				"zypper": {"libwebkit2gtk-4_1-0", "libwebkit2gtk3"},
			},
		},
		{
			Key: "gtk3", Name: "GTK3 运行库", Desc: "GUI 窗口与控件（libgtk-3）", Required: true,
			Check: func() bool { return hasSharedLib("libgtk-3.so") },
			Pkgs: map[string][]string{
				"apt":    {"libgtk-3-0", "libgtk-3-0t64"},
				"dnf":    {"gtk3"},
				"pacman": {"gtk3"},
				"zypper": {"libgtk-3-0"},
			},
		},
		{
			Key: "pkexec", Name: "pkexec（PolicyKit）", Desc: "GUI 以管理员权限运行", Required: true,
			Check: func() bool { return hasCmd("pkexec") },
			Pkgs: map[string][]string{
				"apt":    {"policykit-1", "pkexec"},
				"dnf":    {"polkit"},
				"pacman": {"polkit"},
				"zypper": {"polkit"},
			},
		},
		{
			Key: "nmcli", Name: "NetworkManager (nmcli)", Desc: "WiFi 扫描、连接、信道分析与优先级", Required: true,
			Check: func() bool { return hasCmd("nmcli") },
			Pkgs: map[string][]string{
				"apt":    {"network-manager"},
				"dnf":    {"NetworkManager"},
				"pacman": {"networkmanager"},
				"zypper": {"NetworkManager"},
			},
		},
		{
			Key: "iproute2", Name: "iproute2 (ip / ss)", Desc: "网卡、路由表、端口列表", Required: true,
			Check: func() bool { return hasCmd("ip") },
			Pkgs: map[string][]string{
				"apt":    {"iproute2"},
				"dnf":    {"iproute"},
				"pacman": {"iproute2"},
				"zypper": {"iproute2"},
			},
		},
		{
			Key: "ping", Name: "ping (iputils)", Desc: "连通诊断、局域网扫描", Required: true,
			Check: func() bool { return hasCmd("ping") },
			Pkgs: map[string][]string{
				"apt":    {"iputils-ping"},
				"dnf":    {"iputils"},
				"pacman": {"iputils"},
				"zypper": {"iputils"},
			},
		},
		{
			Key: "iw", Name: "iw", Desc: "读取 WiFi 信道带宽（20/40/80/160MHz）", Required: false,
			Check: func() bool { return hasCmd("iw") || fileExists("/usr/sbin/iw") || fileExists("/sbin/iw") },
			Pkgs: map[string][]string{
				"apt":    {"iw"},
				"dnf":    {"iw"},
				"pacman": {"iw"},
				"zypper": {"iw"},
			},
		},
		{
			Key: "dns", Name: "DNS 查询工具 (dig/host)", Desc: "DNS 诊断与解析检查", Required: false,
			Check: func() bool { return hasCmd("dig") || hasCmd("host") || hasCmd("nslookup") },
			Pkgs: map[string][]string{
				"apt":    {"dnsutils", "bind9-dnsutils"},
				"dnf":    {"bind-utils"},
				"pacman": {"bind"},
				"zypper": {"bind-utils"},
			},
		},
		{
			Key: "traceroute", Name: "traceroute / tracepath", Desc: "路由追踪", Required: false,
			Check: func() bool {
				return hasCmd("traceroute") || fileExists("/usr/sbin/traceroute") || hasCmd("tracepath") || fileExists("/usr/bin/tracepath")
			},
			Pkgs: map[string][]string{
				"apt":    {"traceroute"},
				"dnf":    {"traceroute"},
				"pacman": {"traceroute"},
				"zypper": {"traceroute"},
			},
		},
		{
			Key: "whois", Name: "whois", Desc: "域名注册信息查询", Required: false,
			Check: func() bool { return hasCmd("whois") },
			Pkgs: map[string][]string{
				"apt":    {"whois"},
				"dnf":    {"whois"},
				"pacman": {"whois"},
				"zypper": {"whois"},
			},
		},
		{
			Key: "resolvectl", Name: "systemd-resolved (resolvectl)", Desc: "刷新 DNS 缓存", Required: false,
			Check: func() bool { return hasCmd("resolvectl") || fileExists("/usr/bin/resolvectl") },
			Pkgs: map[string][]string{
				"apt":    {"systemd-resolved"},
				"dnf":    {"systemd-resolved"},
				"pacman": {"systemd"},
				"zypper": {"systemd"},
			},
		},
	}
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

// CheckDeps 检查运行依赖
func CheckDeps() DepsReport {
	report := DepsReport{PM: detectPM()}
	for _, sp := range depsSpecs() {
		ok := sp.Check()
		it := DepItem{Key: sp.Key, Name: sp.Name, Desc: sp.Desc, Required: sp.Required, Missing: !ok}
		report.All = append(report.All, it)
		if !ok {
			report.Missing = append(report.Missing, it)
		}
	}
	report.Ready = true
	for _, m := range report.Missing {
		if m.Required {
			report.Ready = false
		}
	}
	return report
}

// CheckDepsJSON 依赖检查 JSON
func CheckDepsJSON() string {
	return ToJSON(CheckDeps())
}

// resolvePkgName 根据当前发行版选择可用的包名
func resolvePkgName(pm string, cands []string) string {
	if len(cands) == 0 {
		return ""
	}
	switch pm {
	case "apt":
		for _, c := range cands {
			if _, err := exec.LookPath("apt-cache"); err == nil {
				if code, _, _ := runCmdTimeout(4*time.Second, "apt-cache", "show", "--no-all-versions", c); code == 0 {
					return c
				}
			}
		}
	case "pacman":
		for _, c := range cands {
			if code, _, _ := runCmdTimeout(4*time.Second, "pacman", "-Si", c); code == 0 {
				return c
			}
		}
	case "dnf":
		for _, c := range cands {
			if code, _, _ := runCmdTimeout(4*time.Second, "dnf", "list", "--available", c); code == 0 {
				return c
			}
		}
	}
	return cands[0]
}

// InstallMissingDeps 自动安装缺失的依赖（需要 root 与包管理器）
func InstallMissingDeps(includeOptional bool) DepsInstallResult {
	res := DepsInstallResult{}
	rep := CheckDeps()
	if len(rep.Missing) == 0 {
		res.OK = true
		res.Message = "所有运行依赖都已安装"
		res.Report = CheckDepsJSON()
		return res
	}
	if rep.PM == "" {
		res.Message = "未找到可用的包管理器（apt/dnf/pacman/zypper），请手动安装依赖"
		return res
	}
	if !isRoot() {
		res.Message = "安装依赖需要管理员权限，请在终端执行 sudo nettune deps --apply"
		return res
	}
	var pkgs []string
	for _, sp := range depsSpecs() {
		if sp.Check() {
			continue
		}
		if !sp.Required && !includeOptional {
			continue
		}
		name := resolvePkgName(rep.PM, sp.Pkgs[rep.PM])
		if name == "" {
			continue
		}
		pkgs = append(pkgs, name)
	}
	if len(pkgs) == 0 {
		res.Message = "没有需要安装的包"
		res.Report = CheckDepsJSON()
		return res
	}
	var cmd []string
	switch rep.PM {
	case "apt":
		cmd = []string{"apt-get", "install", "-y", "--no-install-recommends"}
		cmd = append(cmd, pkgs...)
	case "dnf":
		cmd = []string{"dnf", "install", "-y"}
		cmd = append(cmd, pkgs...)
	case "pacman":
		cmd = []string{"pacman", "-S", "--noconfirm", "--needed"}
		cmd = append(cmd, pkgs...)
	case "zypper":
		cmd = []string{"zypper", "--non-interactive", "install"}
		cmd = append(cmd, pkgs...)
	}
	// apt 需要先 update 索引（失败不阻塞）
	if rep.PM == "apt" {
		runCmdTimeout(90*time.Second, "apt-get", "update")
	}
	code, out, errOut := runCmdTimeout(240*time.Second, cmd[0], cmd[1:]...)
	res.Output = strings.TrimSpace(out + "\n" + errOut)
	res.Report = CheckDepsJSON()
	if code != 0 {
		res.Message = fmt.Sprintf("安装依赖失败（%s 退出码 %d）：%s", rep.PM, code, firstErrLine(out, errOut))
		return res
	}
	after := CheckDeps()
	if after.Ready {
		res.OK = true
		res.Message = fmt.Sprintf("已安装 %d 个依赖包（%s），所有必需依赖就绪", len(pkgs), strings.Join(pkgs, " "))
	} else {
		res.OK = true
		var still []string
		for _, m := range after.Missing {
			if m.Required {
				still = append(still, m.Name)
			}
		}
		res.Message = fmt.Sprintf("已安装依赖包，但仍有必需依赖未满足：%s", strings.Join(still, "、"))
	}
	return res
}

func firstErrLine(out, errOut string) string {
	combined := strings.TrimSpace(errOut)
	if combined == "" {
		combined = strings.TrimSpace(out)
	}
	for _, l := range strings.Split(combined, "\n") {
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, "E:") || strings.Contains(strings.ToLower(l), "error") || strings.HasPrefix(l, "错误") {
			return l
		}
	}
	if combined == "" {
		return "无输出"
	}
	lines := strings.Split(combined, "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}

// InstallDepsJSON 安装缺失依赖 JSON
func InstallDepsJSON(includeOptional bool) string {
	return ToJSON(InstallMissingDeps(includeOptional))
}

// RunDepsCLI 命令行：nettune deps [--apply] [--all]
func RunDepsCLI(apply, includeOptional bool) {
	printSection("运行依赖检查")
	rep := CheckDeps()
	fmt.Printf("  包管理器: %s\n", orNA(rep.PM))
	if len(rep.Missing) == 0 {
		fmt.Println("  所有依赖已安装 ✓")
		return
	}
	for _, m := range rep.Missing {
		tag := "可选"
		if m.Required {
			tag = "必需"
		}
		fmt.Printf("  [缺失·%s] %-28s %s\n", tag, m.Name, m.Desc)
	}
	if !apply {
		fmt.Println("\n[提示] 加 --apply 自动安装缺失的必需依赖（--all 连同可选的 dig/traceroute/whois 等一起装）。")
		return
	}
	fmt.Println()
	res := InstallMissingDeps(includeOptional)
	if res.OK {
		fmt.Printf("[成功] %s\n", res.Message)
	} else {
		fmt.Printf("[错误] %s\n", res.Message)
	}
}
