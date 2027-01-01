package core

import (
	"encoding/json"
	"fmt"
	"strings"
)

// PrintWiFiAnalysis 以文本形式输出 WiFi 信道/带宽分析（CLI 用）
func PrintWiFiAnalysis() {
	printSection("WiFi 信道与带宽分析")
	var ana WiFiChannelAnalysis
	if err := json.Unmarshal([]byte(WiFiChannelAnalysisJSON()), &ana); err != nil {
		fmt.Println("[错误] 无法解析分析结果:", err)
		return
	}
	cur := fmt.Sprintf("%s · 信道 %d · 信号 %d%%", ana.CurrentSSID, ana.CurrentChannel, ana.CurrentSignal)
	if ana.CurrentWidth > 0 {
		cur += " · 带宽 " + bandwidthLabel(ana.CurrentWidth)
	}
	fmt.Printf("  当前连接: %s\n", cur)
	fmt.Printf("  结论: %s\n\n", ana.Summary)

	for _, a := range ana.Advice {
		tag := map[string]string{"ok": "良好", "warn": "注意", "improve": "可优化"}[a.Verdict]
		if tag == "" {
			tag = a.Verdict
		}
		line := fmt.Sprintf("  [%s] %s", a.Band, tag)
		if a.Current > 0 {
			line += fmt.Sprintf(" 当前信道 %d", a.Current)
		}
		if a.Width > 0 {
			line += " / " + bandwidthLabel(a.Width)
		}
		if len(a.Recommended) >= 2 {
			line += fmt.Sprintf("（推荐 %d / %d）", a.Recommended[0], a.Recommended[1])
		}
		fmt.Println(line)
		if a.Reason != "" {
			fmt.Println("       原因: " + a.Reason)
		}
		if a.Suggestion != "" {
			fmt.Println("       建议: " + a.Suggestion)
		}
	}

	if len(ana.APs) > 1 {
		fmt.Println("\n  同一 SSID 的可用节点:")
		for _, ap := range ana.APs {
			mark := "  "
			if ap.IsCurrent {
				mark = "→ "
			}
			line := fmt.Sprintf("    %s%-24s 信道 %-4d 信号 %3d%%", mark, ap.SSID, ap.Channel, ap.Signal)
			if ap.Width > 0 {
				line += " 带宽 " + bandwidthLabel(ap.Width)
			}
			if ap.EstMbps > 0 {
				line += fmt.Sprintf(" 估算 %d Mbps", ap.EstMbps)
			}
			if ap.Best {
				line += "  [最佳]"
			}
			fmt.Println(line)
		}
	}

	if len(ana.FasterAPs) > 0 {
		fmt.Println("\n  可切换的更快网络（已保存的连接）:")
		for _, f := range ana.FasterAPs {
			fmt.Printf("    %-24s 信道 %-4d 带宽 %-7s 信号 %3d%% 估算 %d Mbps（当前 %d）  %s\n",
				f.SSID, f.Channel, bandwidthLabel(f.Width), f.Signal, f.EstMbps, f.CurMbps, f.Reason)
		}
		fmt.Println("  提示: 用 `nettune wifi-optimize --apply` 可自动切到其中最快的网络")
	}
}

// PrintWiFiOptimize 以文本形式输出一键优化结果
func PrintWiFiOptimize(apply bool) {
	title := "WiFi 一键优化（预览）"
	if apply {
		title = "WiFi 一键优化"
	}
	printSection(title)
	raw := WiFiAutoOptimizePreviewJSON()
	if apply {
		raw = WiFiAutoOptimizeJSON()
	}
	var res AutoOptResult
	if err := json.Unmarshal([]byte(raw), &res); err != nil {
		fmt.Println("[错误] 无法解析优化结果:", err)
		return
	}
	for _, s := range res.Steps {
		icon := map[string]string{"ok": "✓", "skip": "·", "err": "✗", "warn": "!", "planned": "→"}[s.Status]
		if icon == "" {
			icon = "-"
		}
		fmt.Printf("  %s %s\n      %s\n", icon, s.Title, strings.TrimSpace(s.Detail))
	}
	fmt.Printf("\n  小结: %s\n", res.Summary)
	if !apply {
		fmt.Println("  提示: 加 --apply 后才会真正执行切换动作")
	}
}
