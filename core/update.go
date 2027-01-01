package core

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Version 由构建时通过 -ldflags "-X nettune/core.Version=x.y.z" 注入；
// 源码直接构建时为 dev，不参与自动更新比较。
var Version = "dev"

// 仓库与发布地址
var (
	RepoOwner  = "dcrzsy"
	RepoName   = "nettune"
	ReleaseURL = "https://github.com/dcrzsy/nettune/releases"
)

//go:embed CHANGELOG.md
var changelogMD string

// ChangelogEntry 一条版本更新记录
type ChangelogEntry struct {
	Version string `json:"version"`
	Date    string `json:"date"`
	Notes   string `json:"notes"`
}

// ChangelogJSON 返回解析后的更新日志
func ChangelogJSON() string {
	return ToJSON(ParseChangelog())
}

// ParseChangelog 解析 CHANGELOG.md，返回按版本倒序的条目
func ParseChangelog() []ChangelogEntry {
	var out []ChangelogEntry
	lines := strings.Split(changelogMD, "\n")
	var cur *ChangelogEntry
	var buf []string
	flush := func() {
		if cur == nil {
			return
		}
		cur.Notes = strings.TrimSpace(strings.Join(buf, "\n"))
		out = append(out, *cur)
		buf = nil
	}
	headRe := regexp.MustCompile(`^##\s+\[?v?([0-9][^\]\s]*)\]?\s*(?:-\s*(\S+))?`)
	for _, line := range lines {
		if m := headRe.FindStringSubmatch(line); m != nil {
			flush()
			cur = &ChangelogEntry{Version: m[1], Date: m[2]}
			continue
		}
		if cur != nil {
			buf = append(buf, line)
		}
	}
	flush()
	return out
}

// -- 版本比较 --

func normalizeVersion(v string) string {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(v, "v")
	v = strings.TrimPrefix(v, "V")
	return v
}

func splitVersion(v string) (nums []int, pre string) {
	v = normalizeVersion(v)
	if i := strings.IndexAny(v, " -+"); i >= 0 {
		if v[i] == '+' {
			v = v[:i]
		} else {
			pre = strings.TrimSpace(v[i+1:])
			v = v[:i]
		}
	}
	for _, p := range strings.Split(v, ".") {
		n, _ := strconv.Atoi(strings.Map(func(r rune) rune {
			if r >= '0' && r <= '9' {
				return r
			}
			return -1
		}, p))
		nums = append(nums, n)
	}
	return
}

// CompareVersions 返回 a>b 时的正数、a<b 时负数、相等 0
func CompareVersions(a, b string) int {
	an, ap := splitVersion(a)
	bn, bp := splitVersion(b)
	for i := 0; i < 4; i++ {
		var x, y int
		if i < len(an) {
			x = an[i]
		}
		if i < len(bn) {
			y = bn[i]
		}
		if x != y {
			if x > y {
				return 1
			}
			return -1
		}
	}
	// 预发布版本低于正式版本
	if ap == "" && bp != "" {
		return 1
	}
	if ap != "" && bp == "" {
		return -1
	}
	return strings.Compare(ap, bp)
}

// -- 新版本检测 --

// UpdateInfo 新版本检测结果
type UpdateInfo struct {
	Current      string `json:"current"`
	Latest       string `json:"latest"`
	Tag          string `json:"tag"`
	HasUpdate    bool   `json:"hasUpdate"`
	IsDev        bool   `json:"isDev"`
	PublishedAt  string `json:"publishedAt,omitempty"`
	Notes        string `json:"notes,omitempty"`
	URL          string `json:"url,omitempty"`
	DownloadURL  string `json:"downloadUrl,omitempty"`
	DownloadName string `json:"downloadName,omitempty"`
	InstallMode  string `json:"installMode"` // deb | system | user
	Error        string `json:"error,omitempty"`
}

type ghRelease struct {
	TagName     string `json:"tag_name"`
	Name        string `json:"name"`
	Body        string `json:"body"`
	HTMLURL     string `json:"html_url"`
	PublishedAt string `json:"published_at"`
	Assets      []struct {
		Name               string `json:"name"`
		BrowserDownloadURL string `json:"browser_download_url"`
	} `json:"assets"`
}

// DetectInstallMode 判断当前安装方式：deb 包、系统级（/usr/local/bin）、用户级（~/.local/bin）
func DetectInstallMode() string {
	if _, err := exec.LookPath("dpkg-query"); err == nil {
		if c, out, _ := runCmdTimeout(3*time.Second, "dpkg-query", "-W", "-f", "${Status}", "nettune"); c == 0 && strings.Contains(out, "install ok installed") {
			return "deb"
		}
	}
	if _, err := os.Stat("/usr/local/bin/nettune"); err == nil {
		return "system"
	}
	if _, err := os.Stat("/usr/local/bin/nettune-gui.real"); err == nil {
		return "system"
	}
	if home, err := os.UserHomeDir(); err == nil {
		if _, err := os.Stat(filepath.Join(home, ".local/bin/nettune")); err == nil {
			return "user"
		}
		if _, err := os.Stat(filepath.Join(home, ".local/bin/nettune-gui.real")); err == nil {
			return "user"
		}
	}
	return "system"
}

// CheckUpdate 向 GitHub 检查最新版本并返回更新信息
func CheckUpdate() UpdateInfo {
	info := UpdateInfo{
		Current:     Version,
		Latest:      normalizeVersion(Version),
		InstallMode: DetectInstallMode(),
	}
	if Version == "" || Version == "dev" {
		info.IsDev = true
		info.Latest = ""
	}

	tag, notes, published, htmlURL, assets, apiErr := fetchLatestRelease()

	// API 失败（如限流）时改用 releases/latest 的重定向获取最新 tag
	if tag == "" && apiErr != nil {
		if t, err := fetchLatestTagByRedirect(); err == nil {
			tag = t
		}
	}
	if tag == "" {
		if !info.IsDev {
			info.Error = "检查更新失败"
			if apiErr != nil {
				info.Error += "：" + apiErr.Error()
			}
		} else {
			info.Error = "当前为开发版本，跳过更新检查"
		}
		return info
	}
	info.Tag = tag
	info.Latest = normalizeVersion(tag)
	info.PublishedAt = published
	info.URL = htmlURL
	if info.URL == "" {
		info.URL = fmt.Sprintf("%s/tag/%s", ReleaseURL, tag)
	}
	if notes == "" {
		for _, e := range ParseChangelog() {
			if e.Version == info.Latest {
				notes = e.Notes
				break
			}
		}
	}
	info.Notes = notes

	// 选择下载资源：优先 .deb，其次完整安装包
	for _, a := range assets {
		if a.Name == "nettune_amd64.deb" {
			info.DownloadURL = a.BrowserDownloadURL
			info.DownloadName = a.Name
			break
		}
	}
	if info.DownloadURL == "" {
		for _, a := range assets {
			if strings.HasSuffix(a.Name, ".deb") {
				info.DownloadURL = a.BrowserDownloadURL
				info.DownloadName = a.Name
				break
			}
		}
	}
	if info.DownloadURL == "" {
		for _, a := range assets {
			if a.Name == "nettune-linux-x64.tar.gz" {
				info.DownloadURL = a.BrowserDownloadURL
				info.DownloadName = a.Name
				break
			}
		}
	}
	if info.DownloadURL == "" {
		// 资源列表拿不到时按固定命名拼 URL
		info.DownloadName = "nettune_amd64.deb"
		info.DownloadURL = fmt.Sprintf("https://github.com/%s/%s/releases/download/%s/nettune_amd64.deb", RepoOwner, RepoName, tag)
	}

	if !info.IsDev {
		info.HasUpdate = CompareVersions(info.Latest, normalizeVersion(Version)) > 0
	}
	return info
}

// updateClients 返回按顺序尝试的 HTTP 客户端：先走环境默认（含环境变量代理），
// 失败再探测本机常见代理端口（GUI 以 root 运行时环境变量代理会丢失）。
func updateClients(timeout time.Duration) []*http.Client {
	clients := []*http.Client{{Timeout: timeout}}
	for _, port := range []int{7897, 7890, 7891, 10809, 10808, 8080, 2080} {
		pu, err := url.Parse(fmt.Sprintf("http://127.0.0.1:%d", port))
		if err != nil {
			continue
		}
		clients = append(clients, &http.Client{
			Timeout:   timeout,
			Transport: &http.Transport{Proxy: http.ProxyURL(pu)},
		})
	}
	return clients
}

func fetchLatestRelease() (tag, notes, published, htmlURL string, assets []struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}, err error) {
	u := fmt.Sprintf("https://api.github.com/repos/%s/%s/releases/latest", RepoOwner, RepoName)
	var lastErr error
	for _, client := range updateClients(8 * time.Second) {
		req, _ := http.NewRequest("GET", u, nil)
		req.Header.Set("Accept", "application/vnd.github+json")
		req.Header.Set("User-Agent", "nettune/"+Version)
		resp, e := client.Do(req)
		if e != nil {
			lastErr = e
			continue
		}
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
		resp.Body.Close()
		if resp.StatusCode != 200 {
			lastErr = fmt.Errorf("GitHub 返回 HTTP %d", resp.StatusCode)
			continue
		}
		var rel ghRelease
		if e := json.Unmarshal(body, &rel); e != nil {
			lastErr = e
			continue
		}
		if rel.TagName == "" {
			lastErr = fmt.Errorf("发布信息缺少版本号")
			continue
		}
		return rel.TagName, rel.Body, rel.PublishedAt, rel.HTMLURL, rel.Assets, nil
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("无法连接 GitHub")
	}
	return "", "", "", "", nil, lastErr
}

// fetchLatestTagByRedirect 通过 /releases/latest 的重定向地址解析最新 tag
func fetchLatestTagByRedirect() (string, error) {
	u := fmt.Sprintf("https://github.com/%s/%s/releases/latest", RepoOwner, RepoName)
	var lastErr error
	for _, base := range updateClients(8 * time.Second) {
		c := &http.Client{
			Timeout:   base.Timeout,
			Transport: base.Transport,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			},
		}
		resp, err := c.Get(u)
		if err != nil {
			lastErr = err
			continue
		}
		loc := resp.Header.Get("Location")
		resp.Body.Close()
		if loc == "" {
			lastErr = fmt.Errorf("未获取到最新版本信息")
			continue
		}
		loc = strings.TrimRight(loc, "/")
		i := strings.LastIndex(loc, "/")
		if i < 0 || i == len(loc)-1 {
			lastErr = fmt.Errorf("未解析到版本号")
			continue
		}
		return loc[i+1:], nil
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("未解析到版本号")
	}
	return "", lastErr
}

// -- 更新安装 --

// UpdateResult 安装更新结果
type UpdateResult struct {
	OK            bool   `json:"ok"`
	From          string `json:"from"`
	To            string `json:"to"`
	Mode          string `json:"mode"`
	Message       string `json:"message"`
	RestartNeeded bool   `json:"restartNeeded"`
	Output        string `json:"output,omitempty"`
}

func downloadFile(downloadURL, dest string) error {
	var lastErr error
	for _, client := range updateClients(120 * time.Second) {
		req, _ := http.NewRequest("GET", downloadURL, nil)
		req.Header.Set("User-Agent", "nettune/"+Version)
		resp, err := client.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		if resp.StatusCode != 200 {
			resp.Body.Close()
			lastErr = fmt.Errorf("下载失败：HTTP %d", resp.StatusCode)
			continue
		}
		f, err := os.Create(dest)
		if err != nil {
			resp.Body.Close()
			return err
		}
		_, copyErr := io.Copy(f, io.LimitReader(resp.Body, 200*1024*1024))
		f.Close()
		resp.Body.Close()
		if copyErr != nil {
			lastErr = copyErr
			os.Remove(dest)
			continue
		}
		return nil
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("下载失败")
	}
	return lastErr
}

// ApplyUpdate 下载并安装最新版本（需要 root 权限；deb 安装用 apt 升级，压缩包安装替换二进制）
func ApplyUpdate() UpdateResult {
	cur := normalizeVersion(Version)
	res := UpdateResult{From: cur}
	info := CheckUpdate()
	res.To = info.Latest
	res.Mode = info.InstallMode
	if info.Error != "" && info.Latest == "" {
		res.Message = info.Error
		return res
	}
	if info.IsDev {
		res.Message = "当前为开发版本（" + Version + "），不执行自动更新"
		return res
	}
	if !info.HasUpdate {
		res.Message = fmt.Sprintf("已是最新版本 v%s", cur)
		res.OK = true
		return res
	}
	if !isRoot() {
		res.Message = "更新需要管理员权限，请在终端执行 sudo nettune update --apply"
		return res
	}

	tmpDir, err := os.MkdirTemp("", "nettune-update-*")
	if err != nil {
		res.Message = "创建临时目录失败: " + err.Error()
		return res
	}
	defer os.RemoveAll(tmpDir)

	// 优先 deb 包
	debURL := ""
	for _, cand := range []string{
		fmt.Sprintf("https://github.com/%s/%s/releases/download/%s/nettune_amd64.deb", RepoOwner, RepoName, info.Tag),
		info.DownloadURL,
	} {
		if strings.HasSuffix(cand, ".deb") {
			debURL = cand
			break
		}
	}
	if debURL != "" && info.DownloadName != "" && strings.HasSuffix(info.DownloadName, ".deb") {
		debURL = info.DownloadURL
	}
	if info.InstallMode == "deb" && debURL == "" {
		debURL = fmt.Sprintf("https://github.com/%s/%s/releases/download/%s/nettune_amd64.deb", RepoOwner, RepoName, info.Tag)
	}

	if info.InstallMode == "deb" {
		dest := filepath.Join(tmpDir, "nettune.deb")
		if err := downloadFile(debURL, dest); err != nil {
			res.Message = "下载更新包失败: " + err.Error()
			return res
		}
		code, out, errOut := runCmdTimeout(180*time.Second, "apt-get", "install", "-y", "--allow-downgrades", dest)
		res.Output = strings.TrimSpace(out + errOut)
		if code != 0 {
			code2, out2, errOut2 := runCmdTimeout(120*time.Second, "dpkg", "-i", dest)
			res.Output += "\n" + strings.TrimSpace(out2+errOut2)
			if code2 != 0 {
				res.Message = "安装更新失败（dpkg 退出码 " + strconv.Itoa(code2) + "）"
				return res
			}
		}
		res.OK = true
		res.RestartNeeded = true
		res.Message = fmt.Sprintf("已更新到 v%s，重新启动后生效", info.Latest)
		return res
	}

	// 压缩包安装（install.sh 方式）
	tarURL := fmt.Sprintf("https://github.com/%s/%s/releases/download/%s/nettune-linux-x64.tar.gz", RepoOwner, RepoName, info.Tag)
	tarPath := filepath.Join(tmpDir, "nettune.tar.gz")
	if err := downloadFile(tarURL, tarPath); err != nil {
		res.Message = "下载更新包失败: " + err.Error()
		return res
	}
	extractDir := filepath.Join(tmpDir, "extract")
	if err := os.MkdirAll(extractDir, 0755); err != nil {
		res.Message = "创建目录失败: " + err.Error()
		return res
	}
	if code, out, errOut := runCmdTimeout(60*time.Second, "tar", "-xzf", tarPath, "-C", extractDir); code != 0 {
		res.Message = "解压更新包失败: " + strings.TrimSpace(out+errOut)
		return res
	}
	pkgDir := filepath.Join(extractDir, "nettune-linux-x64")
	installSh := filepath.Join(pkgDir, "install.sh")

	if info.InstallMode == "user" {
		// 用户级安装：直接替换 ~/.local/bin 下的二进制
		home, _ := os.UserHomeDir()
		binDir := filepath.Join(home, ".local/bin")
		copySources := [][2]string{
			{filepath.Join(pkgDir, "nettune"), filepath.Join(binDir, "nettune")},
			{filepath.Join(pkgDir, "gui/build/bin/nettune-gui"), filepath.Join(binDir, "nettune-gui.real")},
		}
		for _, pair := range copySources {
			if _, err := os.Stat(pair[0]); err != nil {
				continue
			}
			if err := copyFileAtomic(pair[0], pair[1], 0755); err != nil {
				res.Message = "替换文件失败: " + err.Error()
				return res
			}
			chownToSudoUser(pair[1])
		}
		res.OK = true
		res.RestartNeeded = true
		res.Message = fmt.Sprintf("已更新到 v%s，重新启动后生效", info.Latest)
		return res
	}

	if _, err := os.Stat(installSh); err != nil {
		// 没有 install.sh 时退回直接替换 /usr/local/bin
		_ = copyFileAtomic(filepath.Join(pkgDir, "nettune"), "/usr/local/bin/nettune", 0755)
		_ = copyFileAtomic(filepath.Join(pkgDir, "gui/build/bin/nettune-gui"), "/usr/local/bin/nettune-gui.real", 0755)
	} else {
		// install.sh 会把安装用户（SUDO_USER）的免密 sudo 规则一起写对，这里显式指定
		cmd := exec.Command("bash", installSh)
		cmd.Env = append(os.Environ(), "NETTUNE_UPDATE=1")
		out, err := cmd.CombinedOutput()
		res.Output = strings.TrimSpace(string(out))
		if err != nil {
			res.Message = "执行安装脚本失败: " + err.Error()
			return res
		}
	}
	res.OK = true
	res.RestartNeeded = true
	res.Message = fmt.Sprintf("已更新到 v%s，重新启动后生效", info.Latest)
	return res
}

// copyFileAtomic 写入临时文件后原子替换，避免正在运行的可执行文件报「文本文件忙」
func copyFileAtomic(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	tmp := dst + ".new"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(tmp)
		return err
	}
	out.Close()
	if err := os.Chmod(tmp, mode); err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, dst)
}

func chownToSudoUser(path string) {
	user := os.Getenv("SUDO_USER")
	if user == "" || user == "root" {
		return
	}
	_ = exec.Command("chown", user+":", path).Run()
}

// UpdateCheckJSON 返回更新检查结果 JSON
func UpdateCheckJSON() string {
	return ToJSON(CheckUpdate())
}

// ApplyUpdateJSON 执行更新并返回结果 JSON
func ApplyUpdateJSON() string {
	return ToJSON(ApplyUpdate())
}

// VersionInfoJSON 返回当前版本与更新日志
func VersionInfoJSON() string {
	return ToJSON(map[string]interface{}{
		"version":     Version,
		"installMode": DetectInstallMode(),
		"changelog":   ParseChangelog(),
	})
}

// PrintVersion 打印当前版本
func PrintVersion() {
	mode := DetectInstallMode()
	fmt.Printf("NetTune %s", Version)
	switch mode {
	case "deb":
		fmt.Print("（deb 安装）")
	case "user":
		fmt.Print("（用户级安装）")
	case "system":
		fmt.Print("（系统安装）")
	}
	fmt.Println()
}

// PrintChangelog 打印更新日志
func PrintChangelog() {
	printSection("更新日志")
	for _, e := range ParseChangelog() {
		title := e.Version
		if e.Date != "" {
			title += "  " + e.Date
		}
		fmt.Println()
		fmt.Printf("  v%s\n", title)
		for _, line := range strings.Split(e.Notes, "\n") {
			t := strings.TrimSpace(line)
			if t == "" {
				continue
			}
			if strings.HasPrefix(t, "#") {
				fmt.Printf("    %s\n", strings.TrimSpace(strings.TrimLeft(t, "#")))
				continue
			}
			t = strings.TrimLeft(t, "-* ")
			fmt.Printf("    · %s\n", t)
		}
	}
}

// RunUpdate 检查更新（apply=true 时下载安装）
func RunUpdate(apply bool) {
	printSection("检查更新")
	fmt.Printf("  当前版本: %s（%s）\n", Version, DetectInstallMode())
	info := CheckUpdate()
	if info.Error != "" && info.Latest == "" {
		fmt.Printf("  [错误] %s\n", info.Error)
		return
	}
	if info.IsDev {
		fmt.Printf("  最新版本: %s\n", info.Latest)
		fmt.Println("  当前为开发版本，跳过自动更新")
		return
	}
	fmt.Printf("  最新版本: %s\n", info.Latest)
	if !info.HasUpdate {
		fmt.Println("  已是最新版本，无需更新")
		return
	}
	fmt.Println("  发现新版本，更新内容:")
	for _, line := range strings.Split(info.Notes, "\n") {
		t := strings.TrimSpace(line)
		if t != "" {
			fmt.Printf("    %s\n", t)
		}
	}
	fmt.Printf("  发布页面: %s\n", info.URL)
	if !apply {
		fmt.Println("\n[提示] 以上为检查结果，加 --apply 后会自动下载并安装（需要 root 权限）。")
		return
	}
	fmt.Println()
	res := ApplyUpdate()
	for _, line := range strings.Split(res.Output, "\n") {
		t := strings.TrimSpace(line)
		if t != "" {
			fmt.Printf("    %s\n", t)
		}
	}
	if res.OK {
		fmt.Printf("[成功] %s\n", res.Message)
	} else {
		fmt.Printf("[错误] %s\n", res.Message)
	}
}
