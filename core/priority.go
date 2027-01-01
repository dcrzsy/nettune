package core

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// WiFiPriority 一条已保存 WiFi 的连接优先级信息（NetworkManager connection.autoconnect-priority）
type WiFiPriority struct {
	Name        string `json:"name"`
	SSID        string `json:"ssid"`
	Active      bool   `json:"active"`
	Device      string `json:"device"`
	Priority    int    `json:"priority"`
	Autoconnect bool   `json:"autoconnect"`
	Timestamp   int64  `json:"timestamp"`
}

func wifiPriorities() []WiFiPriority {
	if !nmcliAvailable() {
		return nil
	}
	c, out, _ := runCmd("nmcli", "-t", "-f", "NAME,TYPE,DEVICE,AUTOCONNECT,AUTOCONNECT-PRIORITY,TIMESTAMP", "connection", "show")
	if c != 0 {
		return nil
	}
	var list []WiFiPriority
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		p := splitNmcliTerse(line)
		if len(p) < 5 {
			continue
		}
		if !strings.Contains(p[1], "wireless") {
			continue
		}
		dev := p[2]
		active := dev != "" && dev != "--"
		ac := p[3] == "yes" || p[3] == "是"
		prio, _ := strconv.Atoi(strings.TrimSpace(p[4]))
		ts := int64(0)
		if len(p) >= 6 {
			if v, err := strconv.ParseInt(strings.TrimSpace(p[5]), 10, 64); err == nil {
				ts = v
			}
		}
		ssid := ssidFromConnFile(p[0])
		if ssid == "" {
			ssid = strings.TrimPrefix(p[0], "自动 ")
		}
		list = append(list, WiFiPriority{
			Name:        p[0],
			SSID:        ssid,
			Active:      active,
			Device:      dev,
			Priority:    prio,
			Autoconnect: ac,
			Timestamp:   ts,
		})
	}
	// 优先级高的在前，其次最近使用过的
	sort.Slice(list, func(i, j int) bool {
		if list[i].Active != list[j].Active {
			return list[i].Active
		}
		if list[i].Priority != list[j].Priority {
			return list[i].Priority > list[j].Priority
		}
		return list[i].Timestamp > list[j].Timestamp
	})
	return list
}

// WiFiPrioritiesJSON 列出已保存 WiFi 的连接优先级（JSON）
func WiFiPrioritiesJSON() string {
	return ToJSON(wifiPriorities())
}

// SetWiFiPriorityJSON 设置某个已保存连接的自动连接优先级（数字越大越优先）
func SetWiFiPriorityJSON(name string, priority int) string {
	return ToJSON(setWiFiPriority(name, priority))
}

type PriorityResult struct {
	OK       bool   `json:"ok"`
	Name     string `json:"name,omitempty"`
	SSID     string `json:"ssid,omitempty"`
	Priority int    `json:"priority,omitempty"`
	Message  string `json:"message"`
}

func setWiFiPriority(name string, priority int) PriorityResult {
	name = strings.TrimSpace(name)
	if !nmcliAvailable() {
		return PriorityResult{OK: false, Message: "未找到 nmcli"}
	}
	if name == "" {
		return PriorityResult{OK: false, Message: "请指定连接名称"}
	}
	if priority < -999 || priority > 999 {
		return PriorityResult{OK: false, Name: name, Message: "优先级取值范围 -999 ~ 999"}
	}
	// 先确认这条连接存在（并且是 WiFi）
	found := false
	ssid := ""
	for _, w := range wifiPriorities() {
		if w.Name == name || w.SSID == name {
			found = true
			name = w.Name
			ssid = w.SSID
			break
		}
	}
	if !found {
		return PriorityResult{OK: false, Name: name, Message: "没有找到已保存的 WiFi 连接：" + name}
	}
	c, out, errOut := runCmd("nmcli", "connection", "modify", name, "connection.autoconnect-priority", strconv.Itoa(priority))
	if c != 0 {
		return PriorityResult{OK: false, Name: name, SSID: ssid, Message: "设置失败：" + nmcliErrLine(out, errOut)}
	}
	return PriorityResult{
		OK:       true,
		Name:     name,
		SSID:     ssid,
		Priority: priority,
		Message:  fmt.Sprintf("已把 %s 的自动连接优先级设为 %d（数字越大越优先；下次自动连接/重启后生效）", name, priority),
	}
}

// SetWiFiPriority 文本版设置（CLI 用）
func SetWiFiPriority(name string, priority int) {
	printSection("设置 WiFi 连接优先级")
	res := setWiFiPriority(name, priority)
	if res.OK {
		fmt.Println("  [成功] " + res.Message)
	} else {
		fmt.Println("  [错误] " + res.Message)
	}
}

// PrintWiFiPriorities 文本版优先级列表（CLI 用）
func PrintWiFiPriorities() {
	printSection("已保存 WiFi 的连接优先级")
	list := wifiPriorities()
	if len(list) == 0 {
		fmt.Println("  没有已保存的 WiFi 连接")
		return
	}
	fmt.Printf("  %-28s %-8s %-8s %s\n", "连接/SSID", "优先级", "自动连接", "状态")
	for _, w := range list {
		label := w.SSID
		if w.Name != w.SSID {
			label = fmt.Sprintf("%s (%s)", w.SSID, w.Name)
		}
		if r := []rune(label); len(r) > 26 {
			label = string(r[:26]) + "…"
		}
		state := ""
		if w.Active {
			state = "已连接"
		}
		ac := "否"
		if w.Autoconnect {
			ac = "是"
		}
		fmt.Printf("  %-28s %-8d %-8s %s\n", label, w.Priority, ac, state)
	}
	fmt.Println("\n  说明: 数字越大越优先（autoconnect-priority），空 (-) 视为 0；")
	fmt.Println("        用 `nettune wifi-priority \"<连接名>\" <数字>` 修改，例如把常用网络设为 20。")
}

// SetWiFiAutoConnectJSON 打开/关闭某条已保存连接的自动连接（connection.autoconnect yes|no）
func SetWiFiAutoConnectJSON(name string, on bool) string {
	return ToJSON(setWiFiAutoConnect(name, on))
}

func setWiFiAutoConnect(name string, on bool) PriorityResult {
	name = strings.TrimSpace(name)
	if !nmcliAvailable() {
		return PriorityResult{OK: false, Message: "未找到 nmcli"}
	}
	if name == "" {
		return PriorityResult{OK: false, Message: "请指定连接名称"}
	}
	found := false
	ssid := ""
	for _, w := range wifiPriorities() {
		if w.Name == name || w.SSID == name {
			found = true
			name = w.Name
			ssid = w.SSID
			break
		}
	}
	if !found {
		return PriorityResult{OK: false, Name: name, Message: "没有找到已保存的 WiFi 连接：" + name}
	}
	val := "no"
	msg := fmt.Sprintf("已关闭 %s 的自动连接（需要时仍可手动连接）", name)
	if on {
		val = "yes"
		msg = fmt.Sprintf("已开启 %s 的自动连接", name)
	}
	c, out, errOut := runCmd("nmcli", "connection", "modify", name, "connection.autoconnect", val)
	if c != 0 {
		return PriorityResult{OK: false, Name: name, SSID: ssid, Message: "设置失败：" + nmcliErrLine(out, errOut)}
	}
	return PriorityResult{OK: true, Name: name, SSID: ssid, Message: msg}
}

// SetWiFiAutoConnect 文本版（CLI 用）
func SetWiFiAutoConnect(name string, on bool) {
	printSection("设置 WiFi 自动连接")
	res := setWiFiAutoConnect(name, on)
	if res.OK {
		fmt.Println("  [成功] " + res.Message)
	} else {
		fmt.Println("  [错误] " + res.Message)
	}
}
