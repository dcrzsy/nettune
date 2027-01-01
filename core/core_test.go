package core

import (
	"reflect"
	"testing"
)

func TestSplitNmcliTerse(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{"否:E0\\:B6\\:68\\:57\\:CF\\:A9:501:Infra:6:130 Mbit/s:100:▂▄▆█:WPA1 WPA2",
			[]string{"否", "E0:B6:68:57:CF:A9", "501", "Infra", "6", "130 Mbit/s", "100", "▂▄▆█", "WPA1 WPA2"}},
		{"a:b:c", []string{"a", "b", "c"}},
		{"", []string{""}},
		{`name:with\:colon:\:start`, []string{"name", "with:colon", ":start"}},
	}
	for _, c := range cases {
		got := splitNmcliTerse(c.in)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("splitNmcliTerse(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		a, b string
		want int // -1, 0, 1 (sign)
	}{
		{"1.0.0", "1.0.0", 0},
		{"v1.0.1", "1.0.0", 1},
		{"1.0.0", "1.0.1", -1},
		{"1.10.0", "1.9.9", 1},
		{"2", "1.9.9", 1},
		{"1.0.0", "1.0.0-rc1", 1},
		{"1.0.0-rc1", "1.0.0", -1},
		{"", "1.0.0", -1},
	}
	for _, c := range cases {
		got := CompareVersions(c.a, c.b)
		sign := 0
		if got > 0 {
			sign = 1
		} else if got < 0 {
			sign = -1
		}
		if sign != c.want {
			t.Errorf("CompareVersions(%q, %q) = %d, want sign %d", c.a, c.b, got, c.want)
		}
	}
}

func TestParseChangelog(t *testing.T) {
	entries := ParseChangelog()
	if len(entries) == 0 {
		t.Fatal("ParseChangelog returned no entries")
	}
	seen := map[string]bool{}
	for _, e := range entries {
		if e.Version == "" {
			t.Errorf("entry with empty version: %+v", e)
		}
		if seen[e.Version] {
			t.Errorf("duplicate version %q", e.Version)
		}
		seen[e.Version] = true
	}
	// 必须按版本号从新到旧排列
	for i := 1; i < len(entries); i++ {
		if CompareVersions(entries[i-1].Version, entries[i].Version) < 0 {
			t.Errorf("changelog not sorted descending: %s before %s", entries[i-1].Version, entries[i].Version)
		}
	}
	// 最新条目应有正文
	if entries[0].Notes == "" {
		t.Errorf("latest changelog entry %s has no notes", entries[0].Version)
	}
}

func TestParseScanWidths(t *testing.T) {
	out := `BSS 00:11:22:33:44:55(on wlan0)
	channel: 36
	VHT operation:
		* channel width: 1 (80 MHz)
BSS 00:11:22:33:44:66(on wlan0)
	channel: 6
	HT operation:
		* secondary channel offset: above
BSS 00:11:22:33:44:77(on wlan0)
	channel: 149
	VHT operation:
		* channel width: 2 (160 MHz)
BSS 00:11:22:33:44:88(on wlan0)
	channel: 1
	HT operation:
		* primary channel: 1
`
	got := parseScanWidths(out)
	want := map[string]int{
		"00:11:22:33:44:55": 80,
		"00:11:22:33:44:66": 40,
		"00:11:22:33:44:77": 160,
		"00:11:22:33:44:88": 20,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("parseScanWidths = %v, want %v", got, want)
	}
}

func TestRouterBaseName(t *testing.T) {
	cases := map[string]string{
		"Home-5G":   "home",
		"Home":      "home",
		"Home_2.4G": "home",
		"501-5G":    "501",
		"Office 5G": "office",
		"5G":        "5g", // 不能截成空串
	}
	for in, want := range cases {
		if got := routerBaseName(in); got != want {
			t.Errorf("routerBaseName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestIsOwnRouterAP(t *testing.T) {
	cur := WiFiScanResult{BSSID: "AA:BB:CC:DD:EE:01", SSID: "Home-5G"}
	own := WiFiScanResult{BSSID: "AA:BB:CC:DD:EE:02", SSID: "Home"}
	sibling := WiFiScanResult{BSSID: "11:22:33:44:55:66", SSID: "Neighbor-5G"}
	if !isOwnRouterAP(own, cur.SSID, cur.BSSID) {
		t.Error("same base SSID should be treated as own router")
	}
	if isOwnRouterAP(sibling, cur.SSID, cur.BSSID) {
		t.Error("unrelated SSID/BSSID should not be treated as own router")
	}
	// 同前缀 BSSID 但 SSID 不同也应识别为同一台路由器
	otherBand := WiFiScanResult{BSSID: "AA:BB:CC:DD:EE:99", SSID: "SomeOtherName"}
	if !isOwnRouterAP(otherBand, cur.SSID, cur.BSSID) {
		t.Error("same BSSID prefix should be treated as own router")
	}
}

func TestNmcliErrLine(t *testing.T) {
	cases := []struct {
		stdout, stderr, want string
	}{
		{"", "Error: Connection activation failed: (7) Secrets were required, but not provided.\nmore",
			"密码错误或该网络需要重新认证"},
		{"", "Error: No network with SSID 'xxx' found.", "未找到该 WiFi（可能信号消失或名称有误）"},
		{"", "", "nmcli 执行失败"},
	}
	for _, c := range cases {
		got := nmcliErrLine(c.stdout, c.stderr)
		if got != c.want {
			t.Errorf("nmcliErrLine(%q,%q) = %q, want %q", c.stdout, c.stderr, got, c.want)
		}
	}
}

func TestScoreChannels(t *testing.T) {
	nets := []WiFiScanResult{
		{SSID: "A", Channel: "6", Signal: 80},
		{SSID: "B", Channel: "6", Signal: 60},
		{SSID: "C", Channel: "11", Signal: 20},
		{SSID: "D", Channel: "149", Signal: 70},
	}
	s24 := score2G4(nets)
	// 干扰集中：信道 6 远高于信道 1
	if s24[6] <= s24[1] {
		t.Errorf("2.4G score: channel 6 (%d) should be worse than channel 1 (%d)", s24[6], s24[1])
	}
	if s24[6] <= s24[11] {
		t.Errorf("2.4G score: channel 6 (%d) should be worse than channel 11 (%d)", s24[6], s24[11])
	}
	s5 := score5G(nets)
	if s5[149] != 70 {
		t.Errorf("5G score channel 149 = %d, want 70", s5[149])
	}
	if s5[36] != 0 {
		t.Errorf("5G score channel 36 = %d, want 0", s5[36])
	}
}

func TestParseTraceroute(t *testing.T) {
	out := `traceroute to 114.114.114.114 (114.114.114.114), 15 hops max, 60 byte packets
 1  192.168.1.1  3.848 ms  4.148 ms  4.975 ms
 2  * * *
 3  221.183.149.49  16.052 ms * 15.753 ms
`
	hops := parseTraceroute(out)
	if len(hops) != 3 {
		t.Fatalf("got %d hops, want 3", len(hops))
	}
	if hops[0].IP != "192.168.1.1" || len(hops[0].RTTs) != 3 {
		t.Errorf("hop 1 parsed wrong: %+v", hops[0])
	}
	if !hops[1].Timeout || hops[1].IP != "" {
		t.Errorf("hop 2 should be timeout: %+v", hops[1])
	}
	if hops[2].IP != "221.183.149.49" || len(hops[2].RTTs) != 2 {
		t.Errorf("hop 3 parsed wrong: %+v", hops[2])
	}
}

func TestEstMbpsAndWidthScore(t *testing.T) {
	if estMbps(80, 90) <= estMbps(40, 90) {
		t.Error("80MHz should estimate higher throughput than 40MHz at same signal")
	}
	if estMbps(80, 90) <= estMbps(80, 30) {
		t.Error("better signal should estimate higher throughput")
	}
	if estMbps(0, 0) != 0 {
		t.Error("no signal should estimate 0")
	}
	if widthScore(160) <= widthScore(80) || widthScore(80) <= widthScore(40) || widthScore(40) <= widthScore(20) {
		t.Error("widthScore should grow with bandwidth")
	}
}
