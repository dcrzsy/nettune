package core

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type ChannelScore struct {
	Channel     int    `json:"channel"`
	Band        string `json:"band"`
	Score       int    `json:"score"`
	Networks    int    `json:"networks"`
	MaxSignal   int    `json:"maxSignal"`
	Recommended bool   `json:"recommended"`
	Current     bool   `json:"current"`
}

type ChannelAdvice struct {
	Band         string `json:"band"`
	Recommended  []int  `json:"recommended"`
	Current      int    `json:"current"`
	CurrentScore int    `json:"currentScore"`
	BestScore    int    `json:"bestScore"`
	Verdict      string `json:"verdict"` // ok | warn | improve
	Reason       string `json:"reason"`
	Suggestion   string `json:"suggestion"`
	ScoreGain    int    `json:"scoreGain"`
	Width        int    `json:"width,omitempty"`     // 当前该频段的信道带宽（MHz）
	BestWidth    int    `json:"bestWidth,omitempty"` // 该频段可达的最大带宽（MHz）
}

type APOption struct {
	SSID      string `json:"ssid"`
	BSSID     string `json:"bssid"`
	Channel   int    `json:"channel"`
	Band      string `json:"band"`
	Width     int    `json:"width,omitempty"`
	Signal    int    `json:"signal"`
	EstMbps   int    `json:"estMbps,omitempty"`
	IsCurrent bool   `json:"isCurrent"`
	Best      bool   `json:"best"`
}

type WiFiChannelAnalysis struct {
	CurrentSSID        string          `json:"currentSSID"`
	CurrentBSSID       string          `json:"currentBSSID"`
	CurrentChannel     int             `json:"currentChannel"`
	CurrentBand        string          `json:"currentBand"`
	CurrentWidth       int             `json:"currentWidth,omitempty"`
	CurrentSignal      int             `json:"currentSignal"`
	CurrentBSSIDLocked string          `json:"currentBSSIDLocked,omitempty"`
	Scores             []ChannelScore  `json:"scores"`
	Advice             []ChannelAdvice `json:"advice"`
	APs                []APOption      `json:"aps"`
	FasterAPs          []APCandidate   `json:"fasterAPs,omitempty"`
	Overall            string          `json:"overall"` // ok | warn | improve
	Summary            string          `json:"summary"`
}

// activeBSSID 返回当前连接使用的 BSSID
func activeBSSID() string {
	if !nmcliAvailable() {
		return ""
	}
	code, out, _ := runCmd("nmcli", "-t", "-f", "IN-USE,BSSID", "device", "wifi", "list")
	if code != 0 {
		return ""
	}
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		p := splitNmcliTerse(line)
		if len(p) >= 2 && (p[0] == "*" || p[0] == "yes" || p[0] == "是") {
			return p[1]
		}
	}
	return ""
}

func channelBand(ch int) string {
	if ch <= 0 {
		return ""
	}
	if ch <= 14 {
		return "2.4G"
	}
	return "5G"
}

// score2G4 计算 2.4G 候选信道的干扰分数（越低越好）
func score2G4(nets []WiFiScanResult) map[int]int {
	// 2.4G AP 实际占用 ±2~3 个信道带宽；加权：同信道 1.0，±1 0.8，±2 0.55，±3 0.25，±4 0.1
	overlap := map[int]float64{0: 1.0, 1: 0.8, 2: 0.55, 3: 0.25, 4: 0.1}
	scores := map[int]int{}
	for ch := 1; ch <= 13; ch++ {
		total := 0.0
		for _, n := range nets {
			c, _ := strconv.Atoi(n.Channel)
			if c < 1 || c > 14 {
				continue
			}
			d := c - ch
			if d < 0 {
				d = -d
			}
			if f, ok := overlap[d]; ok {
				sig := n.Signal
				if sig <= 0 {
					sig = 1
				}
				total += float64(sig) * f
			}
		}
		scores[ch] = int(total + 0.5)
	}
	return scores
}

// score5G 计算 5G 候选信道的干扰分数（5G 信道基本正交，只算同信道）
func score5G(nets []WiFiScanResult) map[int]int {
	scores := map[int]int{}
	for _, ch := range []int{36, 40, 44, 48, 52, 56, 60, 64, 100, 104, 108, 112, 116, 120, 124, 128, 132, 136, 140, 144, 149, 153, 157, 161, 165} {
		total := 0
		for _, n := range nets {
			c, _ := strconv.Atoi(n.Channel)
			if c == ch {
				total += n.Signal
			}
		}
		scores[ch] = total
	}
	return scores
}

// routerBaseName 把 SSID 归一成“同一台路由器”的基础名：
// 去掉 5G / 2.4G 后缀、空格与大小写差异，例如 "501-5G" → "501"
func routerBaseName(ssid string) string {
	s := strings.ToLower(strings.TrimSpace(ssid))
	for _, suf := range []string{"-5g", "_5g", " 5g", "5g", "-2.4g", "_2.4g", " 2.4g", "2.4g"} {
		if strings.HasSuffix(s, suf) && len(s) > len(suf) {
			s = strings.TrimSuffix(s, suf)
			break
		}
	}
	return strings.TrimSpace(s)
}

// isOwnRouterAP 判断某个扫描到的 AP 是否属于“当前连接的路由器”（同一 SSID 基础名或 BSSID 前缀相同）
func isOwnRouterAP(n WiFiScanResult, curSSID, curBSSID string) bool {
	if curSSID != "" && n.SSID != "" {
		base := routerBaseName(curSSID)
		if base != "" && routerBaseName(n.SSID) == base {
			return true
		}
	}
	if curBSSID != "" && n.BSSID != "" {
		// 同型号双频路由器两个频段的 BSSID 通常前 5 段相同
		a := strings.ToUpper(curBSSID)
		b := strings.ToUpper(n.BSSID)
		if len(a) == 17 && len(b) == 17 && a[:14] == b[:14] {
			return true
		}
	}
	return false
}

// WiFiChannelAnalysisJSON 分析附近 WiFi 信道占用情况并给出优化建议
func WiFiChannelAnalysisJSON() string {
	curSSID, dev, sigStr, connName := activeWiFiInfo()
	curBSSID := activeBSSID()
	curSig, _ := strconv.Atoi(sigStr)
	// 信道带宽（MHz）：优先 iw 主动扫描；普通用户拿不到时退回缓存扫描 + 当前链路实际带宽
	widths := scanWidths(dev)
	curWidth := linkWidth(dev)
	if curWidth == 0 && widths != nil {
		curWidth = widths[strings.ToUpper(curBSSID)]
	}

	var nets []WiFiScanResult
	lockedBSSID := ""
	if connName != "" && nmcliAvailable() {
		if c, out, _ := runCmd("nmcli", "-g", "802-11-wireless.bssid", "connection", "show", connName); c == 0 {
			v := strings.TrimSpace(out)
			if v != "" && v != "--" {
				lockedBSSID = strings.ToUpper(v)
			}
		}
	}
	res := WiFiChannelAnalysis{
		CurrentSSID:        curSSID,
		CurrentBSSID:       curBSSID,
		CurrentWidth:       curWidth,
		CurrentSignal:      curSig,
		CurrentBSSIDLocked: lockedBSSID,
	}
	if nmcliAvailable() {
		code, stdout, _ := runCmd("nmcli", "-t", "-f", "ACTIVE,BSSID,SSID,MODE,CHAN,RATE,SIGNAL,BARS,SECURITY", "device", "wifi", "list")
		if code == 0 {
			for _, line := range strings.Split(strings.TrimSpace(stdout), "\n") {
				p := splitNmcliTerse(line)
				if len(p) < 9 {
					continue
				}
				sig, _ := strconv.Atoi(p[6])
				nets = append(nets, WiFiScanResult{
					InUse:    p[0] == "*" || p[0] == "yes" || p[0] == "是",
					BSSID:    p[1],
					SSID:     p[2],
					Mode:     p[3],
					Channel:  p[4],
					Rate:     p[5],
					Signal:   sig,
					Bars:     p[7],
					Security: p[8],
				})
			}
		}
	}

	// 当前连接信息
	curChan := 0
	for _, n := range nets {
		if n.BSSID != "" && strings.EqualFold(n.BSSID, curBSSID) {
			curChan, _ = strconv.Atoi(n.Channel)
			if curSig == 0 {
				curSig = n.Signal
				res.CurrentSignal = curSig
			}
			break
		}
	}
	if curChan == 0 {
		for _, n := range nets {
			if n.InUse {
				curChan, _ = strconv.Atoi(n.Channel)
				break
			}
		}
	}
	res.CurrentChannel = curChan
	res.CurrentBand = channelBand(curChan)

	// 区分自家路由器 AP（不算干扰）与邻居 AP
	var neighborNets []WiFiScanResult
	ownBands := map[string]int{} // 频段 → 自家路由器在该频段的信道
	for _, n := range nets {
		if isOwnRouterAP(n, curSSID, curBSSID) || n.InUse {
			ch, _ := strconv.Atoi(n.Channel)
			band := channelBand(ch)
			if band != "" && ownBands[band] == 0 {
				ownBands[band] = ch
			}
			continue
		}
		neighborNets = append(neighborNets, n)
	}
	// 自家路由器当前频段信道以实际连接为准
	if res.CurrentBand != "" && res.CurrentChannel > 0 {
		ownBands[res.CurrentBand] = res.CurrentChannel
	}

	scores24 := score2G4(neighborNets)
	scores5 := score5G(neighborNets)

	// 2.4G 建议信道：只考虑 1 / 6 / 11 三个互不重叠信道，其余作为备选
	best24, second24, best24Score, second24Score := 1, 6, 1<<30, 1<<30
	for _, ch := range []int{1, 6, 11} {
		sc := scores24[ch]
		if sc < best24Score {
			second24, second24Score = best24, best24Score
			best24, best24Score = ch, sc
		} else if sc < second24Score {
			second24, second24Score = ch, sc
		}
	}
	// 自家路由器的 2.4G 信道本身可用时优先作为推荐（避免让用户改到和 5G 不一致的信道）
	if own2 := ownBands["2.4G"]; own2 == 1 || own2 == 6 || own2 == 11 {
		if best24 != own2 {
			second24 = best24
			best24 = own2
			best24Score = scores24[own2]
		} else {
			second24 = 6
			if own2 == 6 {
				second24 = 1
			}
		}
	}
	// 4) 5G 建议信道：取分数最低的两个非 DFS 信道（36/40/44/48, 149/153/157/161/165）
	nonDFS := []int{36, 40, 44, 48, 149, 153, 157, 161, 165}
	sort.Slice(nonDFS, func(i, j int) bool { return scores5[nonDFS[i]] < scores5[nonDFS[j]] })
	best5, second5 := nonDFS[0], nonDFS[1]
	// 若自家路由器当前 5G 信道本身很干净（邻居干扰分低），就保持它作为首选推荐
	if own5 := ownBands["5G"]; own5 >= 36 && scores5[own5] <= 40 {
		if best5 != own5 {
			second5 = best5
			best5 = own5
		}
	}
	best5Score := scores5[best5]

	// 组装信道分数列表（只保留有 AP 的信道 + 2.4G 1-13 + 5G 标准信道）
	seenChan := map[int]bool{}
	addScore := func(ch int, band string, scores map[int]int) {
		if seenChan[ch] {
			return
		}
		seenChan[ch] = true
		sc := scores[ch]
		cs := ChannelScore{Channel: ch, Band: band, Score: sc}
		for _, n := range nets {
			c, _ := strconv.Atoi(n.Channel)
			if c == ch {
				cs.Networks++
				if n.Signal > cs.MaxSignal {
					cs.MaxSignal = n.Signal
				}
			}
		}
		if ch == curChan {
			cs.Current = true
		}
		res.Scores = append(res.Scores, cs)
	}
	for ch := 1; ch <= 13; ch++ {
		addScore(ch, "2.4G", scores24)
	}
	for _, ch := range []int{36, 40, 44, 48, 52, 56, 60, 64, 100, 104, 108, 112, 116, 120, 124, 128, 132, 136, 140, 144, 149, 153, 157, 161, 165} {
		addScore(ch, "5G", scores5)
	}
	sort.SliceStable(res.Scores, func(i, j int) bool {
		if res.Scores[i].Band != res.Scores[j].Band {
			return res.Scores[i].Band == "2.4G"
		}
		return res.Scores[i].Channel < res.Scores[j].Channel
	})

	// 2.4G 建议
	advice24 := ChannelAdvice{
		Band:        "2.4G",
		Recommended: []int{best24, second24},
		Current:     0,
		BestScore:   best24Score,
	}
	if curChan >= 1 && curChan <= 14 {
		advice24.Current = curChan
		advice24.CurrentScore = scores24[curChan]
		advice24.ScoreGain = advice24.CurrentScore - best24Score
		if advice24.ScoreGain < 0 {
			advice24.ScoreGain = 0
		}
		if curChan != 1 && curChan != 6 && curChan != 11 {
			advice24.Verdict = "improve"
			advice24.Reason = fmt.Sprintf("当前在信道 %d，属于与其他信道重叠的“非标信道”，容易互相干扰", curChan)
			advice24.Suggestion = fmt.Sprintf("建议在路由器把 2.4G 信道改为 %d（或 %d）", best24, second24)
		} else if best24 != curChan && advice24.CurrentScore >= 80 && advice24.CurrentScore-best24Score >= 60 {
			advice24.Verdict = "improve"
			advice24.Reason = fmt.Sprintf("当前信道 %d 较拥挤（干扰分 %d），信道 %d 更空闲（干扰分 %d）", curChan, advice24.CurrentScore, best24, best24Score)
			advice24.Suggestion = fmt.Sprintf("建议在路由器把 2.4G 信道改为 %d", best24)
		} else if advice24.CurrentScore > 150 {
			advice24.Verdict = "warn"
			advice24.Reason = fmt.Sprintf("当前信道 %d 有较多邻居网络（干扰分 %d），2.4G 频段整体拥堵", curChan, advice24.CurrentScore)
			advice24.Suggestion = "2.4G 拥堵时可优先连接 5G 频段；路由器信道保持 " + strconv.Itoa(best24)
		} else {
			advice24.Verdict = "ok"
			advice24.Reason = fmt.Sprintf("当前信道 %d 比较空闲（干扰分 %d）", curChan, advice24.CurrentScore)
			advice24.Suggestion = "无需调整"
		}
	} else {
		advice24.Verdict = "ok"
		advice24.Current = ownBands["2.4G"]
		if ch := ownBands["2.4G"]; ch > 0 {
			advice24.CurrentScore = scores24[ch]
			advice24.Reason = fmt.Sprintf("当前连在 5G；检测到自家路由器 2.4G 在信道 %d（邻居干扰分 %d）", ch, scores24[ch])
			if ch == 1 || ch == 6 || ch == 11 {
				advice24.Suggestion = fmt.Sprintf("2.4G 信道 %d 合理，无需调整", ch)
			} else {
				advice24.Suggestion = fmt.Sprintf("如使用 2.4G，建议在路由器改为标准信道 %d", best24)
			}
		} else {
			advice24.Reason = "当前未连接 2.4G 网络，附近也没有检测到自家路由器的 2.4G 信号"
			advice24.Suggestion = fmt.Sprintf("2.4G 推荐信道：%d / %d", best24, second24)
		}
	}
	if advice24.Verdict == "ok" && curChan >= 1 && curChan <= 14 {
		advice24.Suggestion = fmt.Sprintf("保持当前信道 %d 即可（备选 %d）", curChan, second24)
	}

	// 5G 建议
	advice5 := ChannelAdvice{
		Band:        "5G",
		Recommended: []int{best5, second5},
		BestScore:   best5Score,
	}
	if curChan >= 36 {
		advice5.Current = curChan
		advice5.CurrentScore = scores5[curChan]
		advice5.ScoreGain = advice5.CurrentScore - best5Score
		if advice5.ScoreGain < 0 {
			advice5.ScoreGain = 0
		}
		advice5.Width = curWidth
		isDFS := curChan >= 52 && curChan <= 144
		switch {
		case curWidth > 0 && curWidth < 80:
			advice5.Verdict = "improve"
			advice5.Reason = fmt.Sprintf("当前 5G 实际只跑 %s（20MHz 的理论速率只有 80MHz 的约 1/4）；带宽由 AP 侧的信道/带宽设置决定，和信号强弱无关", bandwidthLabel(curWidth))
			if curWidth <= 20 {
				advice5.Reason = fmt.Sprintf("当前 5G 实际只跑 %s：信道 %d 在部分路由器上被限制为 20MHz，理论速率只有 80MHz 的约 1/4", bandwidthLabel(curWidth), curChan)
			}
			advice5.Suggestion = "如果同一环境还有能跑 80MHz 的 AP（其他路由器/光猫），连它比在 20MHz 上换信道更有效；或在路由器后台把 5G 带宽改成 80MHz、信道改为 149-161 中的非 165 信道"
		case curWidth > 0 && curWidth < 160 && !isDFS && best5 == curChan:
			advice5.Verdict = "ok"
			advice5.Reason = fmt.Sprintf("当前 5G 信道 %d 比较空闲（干扰分 %d），带宽 %s", curChan, advice5.CurrentScore, bandwidthLabel(curWidth))
			advice5.Suggestion = "无需调整"
		case best5 != curChan && advice5.CurrentScore >= 80 && advice5.ScoreGain >= 60:
			advice5.Verdict = "improve"
			advice5.Reason = fmt.Sprintf("当前 5G 信道 %d 较拥挤（干扰分 %d），信道 %d 更空闲（干扰分 %d）", curChan, advice5.CurrentScore, best5, best5Score)
			advice5.Suggestion = fmt.Sprintf("建议在路由器把 5G 信道改为 %d", best5)
		case isDFS:
			advice5.Verdict = "warn"
			advice5.Reason = fmt.Sprintf("当前 5G 信道 %d 属于 DFS 雷达信道，部分路由器/地区可能不稳定或掉线", curChan)
			advice5.Suggestion = fmt.Sprintf("如遇到断流可改用非 DFS 信道 %d", best5)
		default:
			advice5.Verdict = "ok"
			advice5.Reason = fmt.Sprintf("当前 5G 信道 %d 比较空闲（干扰分 %d）", curChan, advice5.CurrentScore)
			advice5.Suggestion = "无需调整"
		}
	} else {
		advice5.Verdict = "ok"
		advice5.Current = ownBands["5G"]
		if ch := ownBands["5G"]; ch > 0 {
			advice5.CurrentScore = scores5[ch]
			advice5.Reason = fmt.Sprintf("当前连在 2.4G；检测到自家路由器 5G 在信道 %d（邻居干扰分 %d）", ch, scores5[ch])
			advice5.Suggestion = fmt.Sprintf("5G 信道 %d 可用，切换到 5G 通常更快", ch)
		} else {
			advice5.Reason = "当前未连接 5G 网络"
			advice5.Suggestion = fmt.Sprintf("5G 推荐信道：%d / %d", best5, second5)
		}
	}

	res.Advice = []ChannelAdvice{advice24, advice5}

	// 各信道的推荐标记（每频段标出推荐）
	for i := range res.Scores {
		s := &res.Scores[i]
		if s.Band == "2.4G" && (s.Channel == best24 || s.Channel == second24) {
			s.Recommended = true
		}
		if s.Band == "5G" && (s.Channel == best5 || s.Channel == second5) {
			s.Recommended = true
		}
	}

	// 同一 SSID 的 AP 列表（当前 SSID 优先，按信号强度排序）
	apSeen := map[string]bool{}
	for _, n := range nets {
		if n.SSID == "" {
			continue
		}
		// 只列当前 SSID，或所有未隐藏网络（排序时当前 SSID 在前）
		if curSSID != "" && n.SSID != curSSID {
			continue
		}
		ch, _ := strconv.Atoi(n.Channel)
		w := 0
		if widths != nil {
			w = widths[strings.ToUpper(n.BSSID)]
		}
		if w == 0 && strings.EqualFold(n.BSSID, curBSSID) {
			w = curWidth
		}
		ap := APOption{
			SSID:      n.SSID,
			BSSID:     n.BSSID,
			Channel:   ch,
			Band:      channelBand(ch),
			Width:     w,
			Signal:    n.Signal,
			EstMbps:   estMbps(w, n.Signal),
			IsCurrent: strings.EqualFold(n.BSSID, curBSSID),
		}
		key := strings.ToUpper(ap.BSSID)
		if apSeen[key] {
			continue
		}
		apSeen[key] = true
		res.APs = append(res.APs, ap)
	}
	sort.Slice(res.APs, func(i, j int) bool {
		// 优先按估算吞吐排（带宽×信号），吞吐相同再比信号
		if res.APs[i].EstMbps != res.APs[j].EstMbps {
			return res.APs[i].EstMbps > res.APs[j].EstMbps
		}
		return res.APs[i].Signal > res.APs[j].Signal
	})
	if len(res.APs) > 0 {
		res.APs[0].Best = true
	}

	// 可切换的更优 AP（已保存网络 + 带宽更宽 / 吞吐更高）
	res.FasterAPs = fasterAPs(nets, widths, curSSID, curWidth, curSig)
	if len(res.FasterAPs) > 0 {
		best := res.FasterAPs[0]
		for i := range res.Advice {
			if res.Advice[i].Band == "5G" {
				if res.Advice[i].Verdict != "improve" {
					res.Advice[i].Verdict = "improve"
				}
				if res.Advice[i].Reason != "" {
					res.Advice[i].Reason += "；"
				}
				res.Advice[i].Reason += fmt.Sprintf("发现可切换的更优网络 %s（%s，信号 %d%%，估算 %d Mbps vs 当前 %d Mbps）", best.SSID, bandwidthLabel(best.Width), best.Signal, best.EstMbps, best.CurMbps)
				res.Advice[i].Suggestion = fmt.Sprintf("直接切换到 %s（%s）即可提速", best.SSID, best.Reason)
			}
		}
	}

	// 总体结论
	improve, warn := 0, 0
	for _, a := range res.Advice {
		if a.Current == 0 {
			continue
		}
		switch a.Verdict {
		case "improve":
			improve++
		case "warn":
			warn++
		}
	}
	switch {
	case improve > 0:
		res.Overall = "improve"
		res.Summary = "当前信道存在优化空间，可参考下方建议调整路由器信道"
	case warn > 0:
		res.Overall = "warn"
		res.Summary = "当前信道可用，但存在一些需要注意的情况"
	default:
		res.Overall = "ok"
		res.Summary = "当前信道选择合理，无需调整"
	}

	// 同一 SSID 的最优 AP 若显著更强，提示可切换节点
	if len(res.APs) > 1 && res.APs[0].Best && !res.APs[0].IsCurrent {
		best := res.APs[0]
		for _, a := range res.APs {
			if a.IsCurrent && best.Signal-a.Signal >= 10 && best.SSID == curSSID {
				res.Summary += fmt.Sprintf("；同一网络有更强的节点（信道 %d，信号 %d%%），可锁定切换", best.Channel, best.Signal)
			}
		}
	}
	return ToJSON(res)
}

// WiFiLockBSSIDJSON 把当前连接锁定到指定 BSSID（或传空字符串取消锁定）
func WiFiLockBSSIDJSON(bssid string) string {
	if !nmcliAvailable() {
		return "[错误] 未找到 nmcli"
	}
	bssid = strings.TrimSpace(bssid)
	_, _, _, connName := activeWiFiInfo()
	if connName == "" {
		return "[错误] 当前没有已连接的 WiFi"
	}
	if bssid == "" {
		code, out, errOut := runCmd("nmcli", "connection", "modify", connName, "802-11-wireless.bssid", "")
		if code != 0 {
			return "[错误] 取消锁定失败: " + nmcliErrLine(out, errOut)
		}
		code2, out2, errOut2 := runCmd("nmcli", "connection", "up", connName)
		if code2 != 0 {
			return "[错误] 重新连接失败: " + nmcliErrLine(out2, errOut2)
		}
		return fmt.Sprintf("[执行] nmcli connection modify %s 802-11-wireless.bssid ''\n[成功] 已取消节点锁定", connName)
	}
	if _, err := parseBSSID(bssid); err != true {
		return "[错误] BSSID 格式不正确: " + bssid
	}
	code, out, errOut := runCmd("nmcli", "connection", "modify", connName, "802-11-wireless.bssid", bssid)
	if code != 0 {
		return "[错误] 锁定节点失败: " + nmcliErrLine(out, errOut)
	}
	code2, out2, errOut2 := runCmd("nmcli", "connection", "up", connName)
	if code2 != 0 {
		return "[错误] 切换节点失败: " + nmcliErrLine(out2, errOut2)
	}
	return fmt.Sprintf("[执行] nmcli connection modify %s 802-11-wireless.bssid %s\n[执行] nmcli connection up %s\n[成功] 已锁定到节点 %s", connName, bssid, connName, bssid)
}

// parseBSSID 校验 MAC/BSSID 格式
func parseBSSID(s string) (string, bool) {
	parts := strings.Split(s, ":")
	if len(parts) != 6 {
		return "", false
	}
	for _, p := range parts {
		if len(p) != 2 {
			return "", false
		}
		if _, err := strconv.ParseUint(p, 16, 8); err != nil {
			return "", false
		}
	}
	return strings.ToUpper(s), true
}

/* ============================================================
   路由器管理页信息（把“建议”变成可操作的下一步）
   ============================================================ */

type RouterInfo struct {
	Gateway   string `json:"gateway"`
	URL       string `json:"url"`
	Reachable bool   `json:"reachable"`
	Title     string `json:"title,omitempty"`
	HTTPS     bool   `json:"https"`
	Error     string `json:"error,omitempty"`
}

var htmlTitleRe = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)

func fetchRouterTitle(rawURL string) (string, bool) {
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get(rawURL)
	if err != nil {
		return "", false
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 32*1024))
	title := ""
	if m := htmlTitleRe.FindStringSubmatch(string(body)); len(m) > 1 {
		title = strings.TrimSpace(html2Text(m[1]))
	}
	if len(title) > 60 {
		title = title[:60]
	}
	return title, true
}

func html2Text(s string) string {
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\t", " ")
	return strings.TrimSpace(s)
}

// RouterInfoJSON 探测默认网关的 Web 管理页，便于直接打开调整信道
func RouterInfoJSON() string {
	gw := GetDefaultGateway()
	info := RouterInfo{Gateway: gw.Gateway}
	if gw.Gateway == "" {
		info.Error = "未找到默认网关"
		return ToJSON(info)
	}
	httpURL := "http://" + gw.Gateway + "/"
	if title, ok := fetchRouterTitle(httpURL); ok {
		info.URL = httpURL
		info.Reachable = true
		info.Title = title
		return ToJSON(info)
	}
	httpsURL := "https://" + gw.Gateway + "/"
	if title, ok := fetchRouterTitle(httpsURL); ok {
		info.URL = httpsURL
		info.HTTPS = true
		info.Reachable = true
		info.Title = title
		return ToJSON(info)
	}
	info.URL = httpURL
	info.Error = "网关管理页暂时无法访问，可手动在浏览器打开"
	return ToJSON(info)
}

/* ============================================================
   一键优化：在本地真正能做的动作（切换 5G / 锁定最佳 AP / 关闭省电）
   路由器上的信道只能在路由器管理页改（需要管理员密码，各家界面不同），
   本地客户端无法直接改 AP 信道；这里把本机能自动做的直接做掉。
   ============================================================ */

// scanWiFiList 读取附近 WiFi 扫描列表
func scanWiFiList() []WiFiScanResult {
	if !nmcliAvailable() {
		return nil
	}
	code, stdout, _ := runCmd("nmcli", "-t", "-f", "ACTIVE,BSSID,SSID,MODE,CHAN,RATE,SIGNAL,BARS,SECURITY", "device", "wifi", "list")
	if code != 0 {
		return nil
	}
	var list []WiFiScanResult
	for _, line := range strings.Split(strings.TrimSpace(stdout), "\n") {
		p := splitNmcliTerse(line)
		if len(p) < 9 {
			continue
		}
		sig, _ := strconv.Atoi(p[6])
		list = append(list, WiFiScanResult{
			InUse:    p[0] == "*" || p[0] == "yes" || p[0] == "是",
			BSSID:    p[1],
			SSID:     p[2],
			Mode:     p[3],
			Channel:  p[4],
			Rate:     p[5],
			Signal:   sig,
			Bars:     p[7],
			Security: p[8],
		})
	}
	return list
}

// wifiSavedList 读取已保存的 WiFi 连接
func wifiSavedList() []WiFiConnection {
	if !nmcliAvailable() {
		return nil
	}
	code, stdout, _ := runCmd("nmcli", "-t", "-f", "NAME,TYPE,DEVICE", "connection", "show")
	if code != 0 {
		return nil
	}
	var list []WiFiConnection
	for _, line := range strings.Split(strings.TrimSpace(stdout), "\n") {
		parts := splitNmcliTerse(line)
		if len(parts) < 2 || !strings.Contains(parts[1], "wireless") {
			continue
		}
		device := ""
		if len(parts) >= 3 {
			device = parts[2]
		}
		ssid := ssidFromConnFile(parts[0])
		if ssid == "" {
			ssid = strings.TrimPrefix(parts[0], "自动 ")
		}
		list = append(list, WiFiConnection{
			Name:   parts[0],
			SSID:   ssid,
			Active: device != "" && device != "--",
			Device: device,
		})
	}
	return list
}

type OptStep struct {
	Title  string `json:"title"`
	Detail string `json:"detail"`
	Status string `json:"status"` // ok | skip | err | planned
}

type AutoOptResult struct {
	Applied bool      `json:"applied"`
	Steps   []OptStep `json:"steps"`
	Summary string    `json:"summary"`
	Changed bool      `json:"changed"`
}

// wifiPowersaveState 查询当前无线网卡是否开启省电。
// 返回 "on" / "off" / ""（未知）。优先用 iw 读实际生效状态。
func wifiPowersaveState(dev string) string {
	if dev == "" {
		return ""
	}
	if iw := iwPath(); iw != "" {
		if c, out, _ := runCmd(iw, "dev", dev, "get", "power_save"); c == 0 {
			l := strings.ToLower(out)
			if strings.Contains(l, "power save: on") {
				return "on"
			}
			if strings.Contains(l, "power save: off") {
				return "off"
			}
		}
	}
	return ""
}

// wifiAutoOptimize 在本地执行可自动化的优化
func wifiAutoOptimize(apply bool) AutoOptResult {
	res := AutoOptResult{Steps: []OptStep{}}
	add := func(title, detail, status string) {
		res.Steps = append(res.Steps, OptStep{Title: title, Detail: detail, Status: status})
	}
	if !nmcliAvailable() {
		add("检查 nmcli", "未找到 nmcli，无法执行优化", "err")
		res.Summary = "环境缺少 nmcli"
		return res
	}

	// 取当前分析结果
	var ana WiFiChannelAnalysis
	if err := json.Unmarshal([]byte(WiFiChannelAnalysisJSON()), &ana); err != nil {
		add("读取 WiFi 状态", err.Error(), "err")
		res.Summary = "无法读取当前 WiFi 状态"
		return res
	}
	curSSID, _, sigStr, connName := activeWiFiInfo()
	curSig, _ := strconv.Atoi(sigStr)
	if curSSID == "" || connName == "" {
		add("检查当前连接", "当前没有已连接的 WiFi", "skip")
		res.Summary = "未连接 WiFi，无法优化"
		return res
	}

	actioned := false

	// 1. 当前在 2.4G，且同一路由器有已保存的 5G 网络可见 → 切到 5G
	if ana.CurrentBand == "2.4G" {
		cand := ""
		candSig := 0
		lower := strings.ToLower(curSSID)
		for _, n := range scanWiFiList() {
			if n.SSID == "" || n.SSID == curSSID {
				continue
			}
			ls := strings.ToLower(n.SSID)
			// 同一路由器 5G 通常是在 2.4G 名字后加 "-5G" / "_5G" / " 5G"
			if !(strings.HasPrefix(ls, lower) || strings.HasPrefix(lower, ls)) {
				continue
			}
			if !strings.Contains(ls, "5g") {
				continue
			}
			// 必须是已保存的连接
			saved := false
			for _, s := range wifiSavedList() {
				if s.SSID == n.SSID || s.Name == n.SSID {
					saved = true
					cand = s.Name
					break
				}
			}
			if saved && n.Signal >= 45 && n.Signal > candSig {
				candSig = n.Signal
			}
		}
		if cand != "" && candSig >= curSig-10 {
			detail := fmt.Sprintf("当前连接 %s（2.4G，信号 %d%%），附近有同一路由器的 5G 网络 %s（信号 %d%%），5G 信道更宽、干扰更小", curSSID, curSig, cand, candSig)
			if !apply {
				add("切换到 5G 频段", detail+"（预览，未执行）", "planned")
			} else {
				c, out, errOut := runCmd("nmcli", "connection", "up", cand)
				if c == 0 {
					add("切换到 5G 频段", detail+" → 已切换", "ok")
					actioned = true
					// 切换后刷新当前连接名
					_, _, _, connName = activeWiFiInfo()
				} else {
					add("切换到 5G 频段", detail+" → 切换失败："+nmcliErrLine(out, errOut), "err")
				}
			}
		} else if cand != "" {
			add("切换到 5G 频段", fmt.Sprintf("5G 网络 %s 信号只有 %d%%，比当前低太多，保持 2.4G", cand, candSig), "skip")
		} else {
			add("检查 5G 频段", "附近没有可用的已保存 5G 网络（同一路由器）", "skip")
		}
	} else if ana.CurrentBand == "5G" {
		add("检查 5G 频段", "当前已连接 5G 频段，无需切换", "skip")
	}

	// 1.5 信道带宽：当前 AP 带宽偏窄（<80MHz）且已保存网络里有更宽带宽又够强的 AP → 切过去
	if len(ana.FasterAPs) > 0 {
		best := ana.FasterAPs[0]
		detail := fmt.Sprintf("当前 %s 只有 %s（估算 %d Mbps）；已保存网络 %s 为 %s、信号 %d%%（估算 %d Mbps）",
			ana.CurrentSSID, bandwidthLabel(ana.CurrentWidth), best.CurMbps, best.SSID, bandwidthLabel(best.Width), best.Signal, best.EstMbps)
		connNameFor := best.ConnName
		if connNameFor == "" {
			connNameFor = best.SSID
		}
		if !apply {
			add("切换到更宽带宽的 AP", detail+"（预览，未执行）", "planned")
		} else {
			c, out, errOut := runCmd("nmcli", "connection", "up", connNameFor)
			if c == 0 {
				add("切换到更宽带宽的 AP", detail+" → 已切换", "ok")
				actioned = true
				_, _, _, connName = activeWiFiInfo()
			} else {
				add("切换到更宽带宽的 AP", detail+" → 切换失败："+nmcliErrLine(out, errOut), "err")
			}
		}
	} else if ana.CurrentWidth > 0 && ana.CurrentWidth < 80 {
		add("检查信道带宽", fmt.Sprintf("当前 %s 只跑 %s，但没找到可切换的更宽带宽已保存网络；可在路由器后台把 5G 带宽设为 80MHz", ana.CurrentSSID, bandwidthLabel(ana.CurrentWidth)), "skip")
	} else if ana.CurrentWidth >= 80 {
		add("检查信道带宽", fmt.Sprintf("当前 %s 已是 %s，带宽充足", ana.CurrentSSID, bandwidthLabel(ana.CurrentWidth)), "skip")
	} else {
		add("检查信道带宽", "无法读取当前带宽（需要 iw 权限），跳过", "skip")
	}

	// 2. 同一 SSID 有多个 AP，且最佳 AP 明显更强 → 锁定到最佳 BSSID
	bestBSSID := ""
	bestSig := 0
	for _, a := range ana.APs {
		if a.SSID == curSSID && a.Signal > bestSig {
			bestBSSID, bestSig = a.BSSID, a.Signal
		}
	}
	curLocked := strings.ToUpper(ana.CurrentBSSIDLocked)
	if bestBSSID != "" && !strings.EqualFold(bestBSSID, ana.CurrentBSSID) && bestSig >= curSig+8 && !strings.EqualFold(curLocked, bestBSSID) {
		detail := fmt.Sprintf("同一网络有更强节点 %s（信号 %d%%，当前 %d%%），锁定后不再来回切换 AP", bestBSSID, bestSig, curSig)
		if !apply {
			add("锁定到最佳节点", detail+"（预览，未执行）", "planned")
		} else {
			c, out, errOut := runCmd("nmcli", "connection", "modify", connName, "802-11-wireless.bssid", bestBSSID)
			if c == 0 {
				c2, out2, err2 := runCmd("nmcli", "connection", "up", connName)
				if c2 == 0 {
					add("锁定到最佳节点", detail+" → 已锁定", "ok")
					actioned = true
				} else {
					add("锁定到最佳节点", "锁定后重连失败："+nmcliErrLine(out2, err2), "err")
				}
			} else {
				add("锁定到最佳节点", "锁定失败："+nmcliErrLine(out, errOut), "err")
			}
		}
	} else if curLocked != "" {
		add("检查节点锁定", "当前已锁定节点 "+curLocked+"，且是最佳节点", "skip")
	} else {
		add("检查接入节点", "当前接入的就是最佳节点（或没有同名节点）", "skip")
	}

	// 3. 关闭 Wi-Fi 省电：可降低延迟抖动、减少断流
	_, device, _, _ := activeWiFiInfo()
	ps := wifiPowersaveState(device)
	if ps == "on" {
		detail := "网卡开启了 WiFi 省电（Power save on），空闲时会降速并增加延迟抖动；关闭后可减少卡顿和断流"
		if !apply {
			add("关闭 WiFi 省电", detail+"（预览，未执行）", "planned")
		} else {
			// 立即生效（本次运行）+ 写入连接配置（重连后保持）
			okNow := false
			if device != "" {
				if c, _, _ := runCmd("iw", "dev", device, "set", "power_save", "off"); c == 0 {
					okNow = true
				}
			}
			c, out, errOut := runCmd("nmcli", "connection", "modify", connName, "802-11-wireless.powersave", "2")
			if c == 0 {
				msg := " → 已关闭并保存（下次连接生效）"
				if okNow {
					msg = " → 已立即关闭并保存"
				}
				add("关闭 WiFi 省电", detail+msg, "ok")
				actioned = true
			} else {
				if okNow {
					add("关闭 WiFi 省电", detail+" → 本次已关闭，但保存配置失败："+nmcliErrLine(out, errOut), "warn")
					actioned = true
				} else {
					add("关闭 WiFi 省电", "修改失败："+nmcliErrLine(out, errOut), "err")
				}
			}
		}
	} else if ps == "off" {
		add("检查 WiFi 省电", "WiFi 省电已关闭，无额外延迟", "skip")
	} else {
		add("检查 WiFi 省电", "无法读取省电状态（跳过）", "skip")
	}

	res.Applied = apply
	res.Changed = actioned
	planned := 0
	for _, st := range res.Steps {
		if st.Status == "planned" {
			planned++
		}
	}
	if actioned {
		res.Summary = "已完成本地可执行的优化"
	} else if planned > 0 {
		res.Summary = fmt.Sprintf("发现 %d 项可自动执行的优化，加 --apply（或点「一键优化」）即可执行", planned)
	} else if len(res.Steps) > 0 {
		res.Summary = "本地没有需要改动的项"
	}
	return res
}

// WiFiAutoOptimizeJSON 一键优化（在本地执行切换 5G/锁定最佳节点/关闭省电）
func WiFiAutoOptimizeJSON() string {
	res := wifiAutoOptimize(true)
	return ToJSON(res)
}

// WiFiAutoOptimizePreviewJSON 一键优化预览（不执行）
func WiFiAutoOptimizePreviewJSON() string {
	res := wifiAutoOptimize(false)
	return ToJSON(res)
}
