package core

import (
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// RouterChangeResult 自动改信道结果
type RouterChangeResult struct {
	OK      bool     `json:"ok"`
	Vendor  string   `json:"vendor"`
	URL     string   `json:"url"`
	Band    string   `json:"band"`
	Channel int      `json:"channel"`
	Message string   `json:"message"`
	Steps   []string `json:"steps"`
}

func routerClient(timeout time.Duration) *http.Client {
	jar, _ := cookiejar.New(nil)
	return &http.Client{
		Timeout: timeout,
		Jar:     jar,
		Transport: &http.Transport{
			// 路由器管理页普遍使用自签名证书，这里必须跳过校验
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, //nolint:gosec
		},
		// 不允许自动跳转到外网
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 6 {
				return fmt.Errorf("重定向次数过多")
			}
			return nil
		},
	}
}

func httpGetBody(c *http.Client, u string) (string, int, error) {
	resp, err := c.Get(u)
	if err != nil {
		return "", 0, err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return string(b), resp.StatusCode, nil
}

func httpPostForm(c *http.Client, u string, vals url.Values) (string, int, error) {
	resp, err := c.PostForm(u, vals)
	if err != nil {
		return "", 0, err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return string(b), resp.StatusCode, nil
}

// detectRouterVendor 根据网关页面内容识别厂商
func detectRouterVendor(title, body string) string {
	all := strings.ToLower(title + " " + body)
	switch {
	case strings.Contains(all, "zxhn") || strings.Contains(all, "zte") || strings.Contains(all, "中兴"):
		return "zte"
	case strings.Contains(all, "huawei") || strings.Contains(all, "hg8245") || strings.Contains(all, "华为"):
		return "huawei"
	case strings.Contains(all, "miwifi") || strings.Contains(all, "小米") || strings.Contains(all, "redmi"):
		return "xiaomi"
	case strings.Contains(all, "asus") || strings.Contains(all, "asuswrt"):
		return "asus"
	case strings.Contains(all, "tp-link") || strings.Contains(all, "tplink"):
		return "tplink"
	case strings.Contains(all, "tenda") || strings.Contains(all, "腾达"):
		return "tenda"
	case strings.Contains(all, "netgear") || strings.Contains(all, "网件"):
		return "netgear"
	case strings.Contains(all, "h3c") || strings.Contains(all, "锐捷") || strings.Contains(all, "ruijie"):
		return "h3c"
	}
	return "other"
}

var (
	reCheckToken  = regexp.MustCompile(`getObj\("Frm_Loginchecktoken"\)\.value\s*=\s*"([^"]*)"`)
	reLoginToken  = regexp.MustCompile(`name="Frm_Logintoken"[^>]*value="([^"]*)"`)
	reFormAction  = regexp.MustCompile(`(?is)<form[^>]*action="([^"]*)"`)
	reSelectField = regexp.MustCompile(`(?is)<select[^>]*name="([^"]*(?:chan|channel|Channel)[^"]*)"[^>]*>(.*?)</select>`)
	reInputField  = regexp.MustCompile(`(?is)<input[^>]*name="([^"]+)"[^>]*value="([^"]*)"[^>]*>`)
	reOption      = regexp.MustCompile(`(?is)<option[^>]*value="([^"]*)"[^>]*>([^<]*)<`)
)

// zteLogin 对中兴光猫/路由（ZXHN 系列）执行经典登录，返回已登录的客户端
func zteLogin(c *http.Client, base, user, pass string) error {
	body, _, err := httpGetBody(c, base)
	if err != nil {
		return fmt.Errorf("无法访问路由器管理页: %v", err)
	}
	checkToken := ""
	if m := reCheckToken.FindStringSubmatch(body); len(m) > 1 {
		checkToken = m[1]
	}
	loginToken := ""
	if m := reLoginToken.FindStringSubmatch(body); len(m) > 1 {
		loginToken = m[1]
	}
	// 页面里 token 为空时用 "0"；checktoken 必须取页面当前下发值
	if loginToken == "" {
		loginToken = "0"
	}
	// ZTE 登录协议要求随机数，非加密用途
	randNum := strconv.Itoa(rand.Intn(90000000) + 10000000) //nolint:gosec
	sum := sha256.Sum256([]byte(pass + randNum))
	pwHash := hex.EncodeToString(sum[:])

	vals := url.Values{}
	vals.Set("Frm_Logintoken", loginToken)
	vals.Set("Frm_Loginchecktoken", checkToken)
	vals.Set("Right", "0")
	vals.Set("Username", user)
	vals.Set("UserRandomNum", randNum)
	vals.Set("Password", pwHash)
	vals.Set("action", "login")

	// ZTE 登录表单 action 是当前根路径
	resp, _, err := httpPostForm(c, base, vals)
	if err != nil {
		return fmt.Errorf("登录请求失败: %v", err)
	}
	// 再取一次首页判断是否已经登录：仍带登录表单（Frm_Username）说明未登录
	home, _, err := httpGetBody(c, base)
	if err != nil {
		return fmt.Errorf("登录后无法访问管理页: %v", err)
	}
	if strings.Contains(home, "Frm_Username") || strings.Contains(home, "Frm_Password") {
		if strings.Contains(strings.ToLower(resp), "errmsg") || strings.Contains(resp, "密码") || strings.Contains(resp, "错误") {
			return fmt.Errorf("管理员账号或密码错误")
		}
		return fmt.Errorf("登录失败：仍停留在登录页（账号或密码可能不正确）")
	}
	return nil
}

// findChannelForms 在页面里查找含信道下拉框的表单
type chanField struct {
	FormAction string
	SelectName string
	Options    []string
}

func findChannelForms(page, pageURL string) []chanField {
	var out []chanField
	locs := reSelectField.FindAllStringSubmatchIndex(page, -1)
	for _, loc := range locs {
		name := page[loc[2]:loc[3]]
		inner := page[loc[4]:loc[5]]
		var opts []string
		for _, m := range reOption.FindAllStringSubmatch(inner, -1) {
			opts = append(opts, m[1])
		}
		// 只关心信道取值范围像信道编号的字段（1-13 或 36/40/...）
		looksLikeChan := false
		for _, o := range opts {
			if n, err := strconv.Atoi(o); err == nil && (n >= 1 && n <= 13 || n == 36 || n == 40 || n == 44 || n == 48 || n >= 149) {
				looksLikeChan = true
				break
			}
		}
		if !looksLikeChan {
			continue
		}
		action := ""
		// 取该 select 之前最近的 form action
		before := page[:loc[0]]
		if fm := reFormAction.FindAllStringSubmatch(before, -1); len(fm) > 0 {
			action = fm[len(fm)-1][1]
		}
		if action == "" {
			action = pageURL
		}
		out = append(out, chanField{FormAction: resolveURL(pageURL, action), SelectName: name, Options: opts})
	}
	return out
}

func resolveURL(base, ref string) string {
	bu, err := url.Parse(base)
	if err != nil {
		return ref
	}
	ru, err := url.Parse(ref)
	if err != nil {
		return ref
	}
	return bu.ResolveReference(ru).String()
}

// applyChannelChangeOnPage 解析页面中的表单，把信道字段改成目标值后提交其余字段
func applyChannelChangeOnPage(c *http.Client, page, pageURL, selectName string, target int) (bool, string) {
	// 找包含该 select 的 form 区块
	formRe := regexp.MustCompile(`(?is)<form[^>]*>.*?</form>`)
	forms := formRe.FindAllString(page, -1)
	for _, form := range forms {
		if !strings.Contains(form, `name="`+selectName+`"`) {
			continue
		}
		action := pageURL
		if m := reFormAction.FindStringSubmatch(form); len(m) > 1 && m[1] != "" {
			action = resolveURL(pageURL, m[1])
		}
		vals := url.Values{}
		// 收集其它 input 的当前值
		for _, m := range reInputField.FindAllStringSubmatch(form, -1) {
			n := m[1]
			v := m[2]
			if n == selectName {
				continue
			}
			// 跳过按钮
			if strings.Contains(strings.ToLower(m[0]), `type="submit"`) || strings.Contains(strings.ToLower(m[0]), `type="button"`) {
				continue
			}
			vals.Set(n, v)
		}
		// 收集 select 的其他字段（保留原值），并设置目标信道
		for _, sm := range reSelectField.FindAllStringSubmatch(form, -1) {
			n := sm[1]
			inner := sm[2]
			if n == selectName {
				vals.Set(n, strconv.Itoa(target))
				continue
			}
			// 选中 selected 的 option，否则取第一个
			sel := ""
			for _, om := range regexp.MustCompile(`(?is)<option[^>]*selected[^>]*value="([^"]*)"`).FindAllStringSubmatch(inner, -1) {
				sel = om[1]
				break
			}
			if sel == "" {
				if om := reOption.FindStringSubmatch(inner); len(om) > 1 {
					sel = om[1]
				}
			}
			vals.Set(n, sel)
		}
		resp, code, err := httpPostForm(c, action, vals)
		if err != nil {
			return false, "提交失败: " + err.Error()
		}
		low := strings.ToLower(resp)
		if code == 200 && !strings.Contains(low, "错误") && !strings.Contains(low, "error") && !strings.Contains(low, "invalid") {
			return true, ""
		}
		return false, "路由器拒绝修改（返回页面含错误提示）"
	}
	return false, "页面上没有找到可提交的信道表单"
}

var reHref = regexp.MustCompile(`(?i)(?:href|src|onclick)\s*=\s*["'][^"']*?([^"'\s]*(?:wlan|wifi|wireless)[^"'\s]*)["']`)

// extractRouterPages 从已登录的主页里提取与 WLAN 相关的页面地址
func extractRouterPages(c *http.Client, base string) []string {
	body, _, err := httpGetBody(c, base)
	if err != nil {
		return nil
	}
	var out []string
	seen := map[string]bool{}
	for _, m := range reHref.FindAllStringSubmatch(body, -1) {
		u := m[1]
		u = strings.TrimPrefix(u, "./")
		u = strings.TrimPrefix(u, "/")
		if u == "" || seen[u] {
			continue
		}
		seen[u] = true
		out = append(out, u)
	}
	return out
}

// candidatePages 常见管理页里可能含无线设置（信道）的入口
var zteWLanPages = []string{
	"getpage.gch?pid=1002&nextpage=wlan_wlan_basic.gch",
	"getpage.gch?pid=1002&nextpage=wlan_wlan_base.gch",
	"getpage.gch?pid=1002&nextpage=wlan_basic.gch",
	"getpage.gch?pid=1002&nextpage=net_wlanbasic.gch",
	"getpage.gch?pid=1002&nextpage=wlan_wlan_basic_new.gch",
	"wlanbasic.gch",
}

func autoSetChannelZTE(c *http.Client, base, user, pass string, band string, target int) RouterChangeResult {
	res := RouterChangeResult{Vendor: "zte", URL: base, Band: band, Channel: target}
	if err := zteLogin(c, base, user, pass); err != nil {
		res.Message = err.Error()
		res.Steps = append(res.Steps, "登录路由器失败："+err.Error())
		return res
	}
	res.Steps = append(res.Steps, "登录路由器管理页成功")

	// 先从主页提取实际的 WLAN 菜单链接，再补充常见路径
	pages := extractRouterPages(c, base)
	pages = append(pages, zteWLanPages...)
	seenPage := map[string]bool{}
	// 依次尝试无线设置页
	for _, p := range pages {
		if seenPage[p] {
			continue
		}
		seenPage[p] = true
		u := base + p
		body, code, err := httpGetBody(c, u)
		if err != nil || code != 200 || len(body) < 200 {
			continue
		}
		fields := findChannelForms(body, u)
		if len(fields) == 0 {
			continue
		}
		// 按频段筛选：5G 字段名里带 5g 的优先，2.4G 不带 5g 的优先
		is5 := target >= 36
		pick := chanField{}
		found := false
		for _, f := range fields {
			ln := strings.ToLower(f.SelectName)
			is5Field := strings.Contains(ln, "5g") || strings.Contains(ln, "wl1") || strings.Contains(ln, "card2")
			if is5 == is5Field {
				pick = f
				found = true
				break
			}
		}
		if !found {
			pick = fields[0]
		}
		okTarget := false
		for _, o := range pick.Options {
			if o == strconv.Itoa(target) {
				okTarget = true
			}
		}
		if !okTarget {
			res.Steps = append(res.Steps, fmt.Sprintf("找到信道字段 %s，但该路由器不支持信道 %d（可选：%s）", pick.SelectName, target, strings.Join(pick.Options, ",")))
			res.Message = "路由器不支持目标信道"
			return res
		}
		ok, errMsg := applyChannelChangeOnPage(c, body, u, pick.SelectName, target)
		if ok {
			res.OK = true
			res.Message = fmt.Sprintf("已将 %s 信道修改为 %d", band, target)
			res.Steps = append(res.Steps, fmt.Sprintf("在 %s 页面将 %s 改为 %d 并保存成功", p, band, target))
			return res
		}
		res.Steps = append(res.Steps, fmt.Sprintf("尝试在 %s 修改失败：%s", p, errMsg))
	}
	if res.Message == "" {
		res.Message = "已登录，但未能在常见无线设置页找到信道设置项（该固件页面路径可能不同）"
		res.Steps = append(res.Steps, "可在浏览器打开管理页手动修改，或把该型号告知开发者适配")
	}
	return res
}

// RouterSetChannelJSON 尝试自动登录路由器并修改信道（目前适配中兴 ZXHN 光猫/路由，其余型号给出指引）
func RouterSetChannelJSON(user, pass, band string, target int) string {
	res := RouterChangeResult{Band: band, Channel: target}
	gw := GetDefaultGateway()
	if gw.Gateway == "" {
		res.Message = "未找到默认网关"
		return ToJSON(res)
	}
	base := "http://" + gw.Gateway + "/"
	res.URL = base
	c := routerClient(10 * time.Second)

	body, _, err := httpGetBody(c, base)
	if err != nil {
		res.Message = "无法访问路由器管理页: " + err.Error()
		return ToJSON(res)
	}
	title := ""
	if m := htmlTitleRe.FindStringSubmatch(body); len(m) > 1 {
		title = strings.TrimSpace(html2Text(m[1]))
	}
	vendor := detectRouterVendor(title, body)
	res.Vendor = vendor

	switch vendor {
	case "zte":
		return ToJSON(autoSetChannelZTE(c, base, user, pass, band, target))
	default:
		res.Message = fmt.Sprintf("自动登录暂只适配中兴 ZXHN 系列光猫/路由（识别到：%s %s）", vendorLabel(vendor), title)
		res.Steps = append(res.Steps, "已检测到你的路由器管理页，可点击“打开路由器管理页”手动修改；或把路由器品牌型号告知开发者补充适配")
		return ToJSON(res)
	}
}

func vendorLabel(v string) string {
	switch v {
	case "zte":
		return "中兴 ZTE"
	case "huawei":
		return "华为"
	case "xiaomi":
		return "小米"
	case "asus":
		return "华硕"
	case "tplink":
		return "TP-Link"
	case "tenda":
		return "腾达"
	case "netgear":
		return "网件"
	case "h3c":
		return "H3C/锐捷"
	}
	return "未知厂商"
}
