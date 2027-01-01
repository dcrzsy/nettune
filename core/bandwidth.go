package core

import (
	"encoding/json"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// iwPath 找到 iw 可执行文件（root 下 PATH 通常含 /usr/sbin，但普通用户可能没有）
func iwPath() string {
	if p, err := exec.LookPath("iw"); err == nil {
		return p
	}
	for _, c := range []string{"/usr/sbin/iw", "/sbin/iw", "/usr/bin/iw"} {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return ""
}

var (
	reIWbss     = regexp.MustCompile(`(?i)^BSS ([0-9a-f]{2}(?::[0-9a-f]{2}){5})`)
	reIWvhtW    = regexp.MustCompile(`(?i)channel width:\s*([0-9]+)\s*\(([^)]*MHz[^)]*)\)`)
	reIWhtW     = regexp.MustCompile(`(?i)STA channel width:\s*(\S+(?:\s\S+)?)`)
	reIWsecOff  = regexp.MustCompile(`(?i)secondary channel offset:\s*(\S+)`)
	reIWpriCh   = regexp.MustCompile(`(?i)primary channel:\s*([0-9]+)`)
	reIWanyMHz  = regexp.MustCompile(`(?i)\b(20|40|80|160)\s*MHz\b`)
	reIWMhzLink = regexp.MustCompile(`(?i)\b(20|40|80|160)MHz\b`)
)

// parseScanWidths 从 `iw dev <iface> scan` 输出解析每个 BSS 的信道带宽（MHz）
// 规则：VHT Operation 的 channel width（0=20/40 需看 HT 的 secondary offset，1=80，2=160），
// 没有 VHT 时退回 HT Operation（secondary channel offset / STA channel width）。
func parseScanWidths(out string) map[string]int {
	res := map[string]int{}
	var cur string
	var vhtW, htSec, htAny, priCh int
	var blockLines []string
	flush := func() {
		if cur == "" {
			return
		}
		w := 0
		switch vhtW {
		case 2:
			w = 160
		case 1:
			w = 80
		case 0:
			if htSec != 0 || htAny == 1 {
				w = 40
			} else if priCh > 0 {
				w = 20
			}
		}
		// VHT 段缺失时（2.4G/老 AP），用文本里出现的 MHz 兜底
		if w == 0 {
			for _, l := range blockLines {
				if strings.Contains(strings.ToLower(l), "operation") {
					if m := reIWanyMHz.FindStringSubmatch(l); len(m) > 1 {
						w, _ = strconv.Atoi(m[1])
					}
				}
			}
		}
		if w > 0 {
			res[strings.ToUpper(cur)] = w
		}
	}
	for _, line := range strings.Split(out, "\n") {
		if m := reIWbss.FindStringSubmatch(line); len(m) > 1 {
			flush()
			cur = m[1]
			vhtW, htSec, htAny, priCh = 0, 0, 0, 0
			blockLines = blockLines[:0]
			continue
		}
		if cur == "" {
			continue
		}
		blockLines = append(blockLines, line)
		if m := reIWpriCh.FindStringSubmatch(line); len(m) > 1 {
			priCh, _ = strconv.Atoi(m[1])
		}
		if m := reIWsecOff.FindStringSubmatch(line); len(m) > 1 {
			if strings.Contains(strings.ToLower(m[1]), "above") || strings.Contains(strings.ToLower(m[1]), "below") {
				htSec = 1
			}
		}
		if m := reIWhtW.FindStringSubmatch(line); len(m) > 1 {
			v := strings.ToLower(strings.TrimSpace(m[1]))
			if strings.Contains(v, "any") {
				htAny = 1
			} else if strings.Contains(v, "20") {
				htAny = 0
			}
		}
		if m := reIWvhtW.FindStringSubmatch(line); len(m) > 2 {
			vhtW, _ = strconv.Atoi(m[1])
			// 例：`channel width: 0 (20 or 40 MHz)` / `1 (80 MHz)` / `2 (160 MHz)`
			if strings.Contains(strings.ToLower(m[2]), "80") && !strings.Contains(strings.ToLower(m[2]), "20 or") {
				if vhtW == 0 {
					vhtW = 1
				}
			}
		}
	}
	flush()
	return res
}

// scanWidths 获取附近 AP 的信道带宽表（BSSID → MHz）。
// 主动扫描需要 root；普通用户退回 `iw scan dump`（只能拿到已缓存/当前关联的 AP）。
func scanWidths(dev string) map[string]int {
	if dev == "" {
		return nil
	}
	iw := iwPath()
	if iw == "" {
		return nil
	}
	// iw 主动扫描一次约 1 秒，缓存 20 秒，页面内多次读取直接命中
	widthCache.mu.Lock()
	if it, ok := widthCache.items[dev]; ok && time.Now().Before(it.exp) {
		widthCache.mu.Unlock()
		var m map[string]int
		if err := json.Unmarshal([]byte(it.val), &m); err == nil {
			return m
		}
	} else {
		widthCache.mu.Unlock()
	}
	var result map[string]int
	if c, out, _ := runCmdTimeout(8_000_000_000, iw, "dev", dev, "scan"); c == 0 && strings.Contains(out, "BSS ") {
		if m := parseScanWidths(out); len(m) > 0 {
			result = m
		}
	}
	if result == nil {
		if c, out, _ := runCmdTimeout(5_000_000_000, iw, "dev", dev, "scan", "dump"); c == 0 && strings.Contains(out, "BSS ") {
			if m := parseScanWidths(out); len(m) > 0 {
				result = m
			}
		}
	}
	if result != nil {
		if b, err := json.Marshal(result); err == nil {
			widthCache.mu.Lock()
			widthCache.items[dev] = cacheItem{val: string(b), exp: time.Now().Add(20 * time.Second)}
			widthCache.mu.Unlock()
		}
	}
	return result
}

// linkWidth 读取当前链路实际带宽（MHz），来源：`iw dev <iface> link` 的速率描述（如 `80MHz`）。
func linkWidth(dev string) int {
	if dev == "" {
		return 0
	}
	iw := iwPath()
	if iw == "" {
		return 0
	}
	if c, out, _ := runCmdTimeout(3_000_000_000, iw, "dev", dev, "link"); c == 0 {
		for _, line := range strings.Split(out, "\n") {
			if strings.Contains(strings.ToLower(line), "bitrate") {
				if m := reIWMhzLink.FindStringSubmatch(line); len(m) > 1 {
					w, _ := strconv.Atoi(m[1])
					return w
				}
			}
		}
	}
	return 0
}

// widthScore 把信道带宽换算成“相对可用容量”的权重（用于比较不同带宽的 AP）。
func widthScore(width int) float64 {
	switch {
	case width >= 160:
		return 5.0
	case width >= 80:
		return 3.4
	case width >= 40:
		return 1.8
	case width == 20:
		return 1.0
	default:
		return 1.2 // 未知带宽：给个中性值，不作过度奖励
	}
}

// estMbps 估算某 AP 的可用吞吐（Mbps），带宽与信号综合后的粗估。
func estMbps(width, signal int) int {
	if signal <= 0 {
		return 0
	}
	// 20/40/80/160 的基础吞吐（2x2 HE/VHT 的典型实测量级）
	base := map[int]float64{
		20:  110,
		40:  220,
		80:  430,
		160: 800,
	}
	b, ok := base[width]
	if !ok {
		b = 120
	}
	var f float64
	switch {
	case signal >= 85:
		f = 0.85
	case signal >= 70:
		f = 0.70
	case signal >= 55:
		f = 0.50
	case signal >= 40:
		f = 0.30
	default:
		f = 0.15
	}
	return int(b * f)
}

// fasterAPCandidate 一条“比当前更快”的候选 AP
type APCandidate struct {
	SSID     string `json:"ssid"`
	BSSID    string `json:"bssid"`
	Channel  int    `json:"channel"`
	Band     string `json:"band"`
	Width    int    `json:"width"`
	Signal   int    `json:"signal"`
	EstMbps  int    `json:"estMbps"`
	CurMbps  int    `json:"curMbps"`
	Saved    bool   `json:"saved"`
	LastUsed int64  `json:"lastUsed,omitempty"`
	ConnName string `json:"connName,omitempty"`
	Reason   string `json:"reason,omitempty"`
}

// savedWiFiNames 返回已保存 WiFi 连接（SSID/连接名）集合
func savedWiFiNames() (map[string]string, []WiFiConnection) {
	list := wifiSavedList()
	m := map[string]string{}
	for _, c := range list {
		if c.SSID != "" {
			m[c.SSID] = c.Name
		}
		if c.Name != "" {
			m[c.Name] = c.Name
		}
	}
	return m, list
}

// fasterAPs 找出可切换的更快 AP：必须是已保存的网络（能直接 nmcli up），
// 带宽更宽或估算吞吐明显更高，且信号不至于太差。
func fasterAPs(nets []WiFiScanResult, widths map[string]int, curSSID string, curWidth, curSignal int) []APCandidate {
	savedMap, _ := savedWiFiNames()
	lastUsed := wifiLastUsed()
	curEst := estMbps(curWidth, curSignal)
	var out []APCandidate
	seen := map[string]bool{}
	for _, n := range nets {
		if n.SSID == "" || n.SSID == curSSID || n.InUse {
			continue
		}
		connName, ok := savedMap[n.SSID]
		if !ok {
			continue
		}
		ch, _ := strconv.Atoi(n.Channel)
		// 只在 5G 里找：2.4G 带宽/干扰都差，切过去几乎不会更快
		if ch < 36 {
			continue
		}
		w := widths[strings.ToUpper(n.BSSID)]
		if w == 0 {
			continue
		}
		if curWidth == 0 && w < 40 {
			continue
		}
		est := estMbps(w, n.Signal)
		if n.Signal < curSignal-15 {
			continue
		}
		// 只推两种确实更快的情况：
		// ① 带宽更宽（当前被窄带宽卡住）且估算吞吐高 25% 以上
		// ② 带宽相同但信号强很多（估算吞吐 ≥ 2 倍、信号高 15% 以上）
		wider := curWidth > 0 && w > curWidth && est >= curEst*5/4
		muchStronger := w <= curWidth && est >= curEst*2 && n.Signal >= curSignal+15
		if !wider && !muchStronger {
			continue
		}
		key := strings.ToUpper(n.BSSID)
		if seen[key] {
			continue
		}
		seen[key] = true
		reason := ""
		if w > curWidth {
			reason = strconv.Itoa(curWidth) + "MHz → " + strconv.Itoa(w) + "MHz"
			if curWidth == 0 {
				reason = "带宽更宽（" + strconv.Itoa(w) + "MHz）"
			}
		} else {
			reason = "估算吞吐更高"
		}
		out = append(out, APCandidate{
			SSID:     n.SSID,
			BSSID:    strings.ToUpper(n.BSSID),
			Channel:  ch,
			Band:     channelBand(ch),
			Width:    w,
			Signal:   n.Signal,
			EstMbps:  est,
			CurMbps:  curEst,
			Saved:    true,
			ConnName: connName,
			Reason:   reason,
			LastUsed: lastUsed[connName],
		})
	}
	ownBase := routerBaseName(curSSID)
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		// 估算吞吐差 10% 以上才算拉开差距
		hi, lo := a.EstMbps, b.EstMbps
		if lo > hi {
			hi, lo = lo, hi
		}
		if lo > 0 && float64(hi) >= float64(lo)*1.10 {
			return a.EstMbps > b.EstMbps
		}
		// 差不多快时：优先自家同系列 SSID → 最近用过的连接 → 信号更强
		oi := ownBase != "" && routerBaseName(a.SSID) == ownBase
		oj := ownBase != "" && routerBaseName(b.SSID) == ownBase
		if oi != oj {
			return oi
		}
		if a.LastUsed != b.LastUsed {
			return a.LastUsed > b.LastUsed
		}
		return a.Signal > b.Signal
	})
	if len(out) > 6 {
		out = out[:6]
	}
	return out
}

// bandwidthLabel 把 MHz 数字变成短标签
func bandwidthLabel(w int) string {
	if w <= 0 {
		return "未知"
	}
	return strconv.Itoa(w) + "MHz"
}

// wifiLastUsed 已保存 WiFi 连接的最后使用时间（unix 秒）
func wifiLastUsed() map[string]int64 {
	res := map[string]int64{}
	if !nmcliAvailable() {
		return res
	}
	c, out, _ := runCmd("nmcli", "-t", "-f", "NAME,TIMESTAMP", "connection", "show")
	if c != 0 {
		return res
	}
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		p := splitNmcliTerse(line)
		if len(p) < 2 {
			continue
		}
		ts, err := strconv.ParseInt(strings.TrimSpace(p[1]), 10, 64)
		if err != nil {
			continue
		}
		res[p[0]] = ts
	}
	return res
}
