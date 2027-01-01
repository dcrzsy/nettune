<p align="center">
  <img src="packaging/icons/nettune-256.png" width="128" alt="NetTune logo" />
</p>

# NetTune · 网络诊断与调优工具

基于 **Go** 编写的高性能 Linux 网络诊断与调优工具，提供 **CLI** 和 **桌面 GUI** 两种形态。一次点击即可完成多层网络排查、WiFi 信道分析与一键优化、实时网速、局域网扫描等常用操作。

## 功能

- **网络信息**：网卡、IP/MAC、默认网关、DNS、公网 IP（含归属地/运营商详情）、路由表、ARP 表。
- **连通诊断**：分层诊断引擎，覆盖
  - 基础链路：默认路由、出口网卡状态、IP 配置（含 169.254 自动地址）、VPN/隧道检测、网关延迟、路径 MTU；
  - 域名解析：DNS 配置、多域名解析耗时、逐个 DNS 服务器可达性、hosts 劫持检查、异常解析结果检查；
  - 外网连通：ICMP 多目标、TCP 443 连通性、IPv6 是否黑洞；
  - 应用层：HTTPS/HTTP 状态与耗时、TLS 证书有效期、系统时间偏差；
  - 代理与安全：环境变量/系统代理可达性、本机代理端口、防火墙状态。
  - 给出结论与修复建议，可一键执行刷新 DNS、续期 DHCP、重启网络服务/网卡。
- **WiFi**
  - 当前连接（IP、网关、信号强弱）、附近网络（同名 AP 合并去重）、已保存网络，一键连接/断开；
  - 查看已保存的密码（含弱密码自查）；
  - **信道优化**：统计邻居网络对 2.4G/5G 各信道的干扰（自动排除自家路由器），给出推荐信道与同 SSID 多节点优选；
  - **一键优化**：自动切换 5G 频段、锁定最佳 AP、关闭 WiFi 省电；支持自动登录中兴 ZXHN 光猫/路由修改信道（其余型号给出管理页入口与操作指引）；
  - 自动连接优先级管理（越常用越优先）。
- **实时网速**：每秒采样网卡收发速率，实时走势图 + 峰值。
- **小工具**
  - 目标诊断（域名/URL 一站式：DNS、Ping、端口、HTTPS、证书）；
  - 网速测试（下载速度 + 延迟/抖动）、本机监听端口、端口扫描（并发，支持范围）、路由追踪、DNS 查询（A/AAAA/CNAME/MX/TXT/NS，可指定 DNS 服务器）、Whois、局域网设备扫描、接口流量统计。
- **网络重置**：刷新 DNS、续期 DHCP、重启 NetworkManager、重启网卡、重置路由表（默认预览，`--apply` 才执行，可先备份 `/etc/resolv.conf`）。
- **界面**：浅色 / 深色 / 跟随系统三种外观；按窗口尺寸自动缩放适配大屏；内置页面筛选（`/` 聚焦）。

## 安装

依赖：Linux 桌面环境（GUI 需要 `webkit2gtk-4.1`）；CLI 依赖常见系统命令，如 `ip`、`nmcli`、`ping`、`resolvectl`、`iw` 等（缺失时会给出提示）。

### 方式一：`.deb` 安装包（Debian / Ubuntu / Mint，推荐）

`.deb` 的必需依赖（WebKitGTK、GTK3、iproute2、ping、pkexec）会由 apt 自动安装；NetworkManager、iw、dig、traceroute、whois 等作为推荐包也会一并装好，无需手工处理依赖。

在 [Releases](https://github.com/dcrzsy/nettune/releases) 页面下载 `nettune_<版本>_amd64.deb`，或者直接用一行命令安装最新版：

```bash
# 下载最新版并安装（Debian / Ubuntu / Mint）
curl -fL -o /tmp/nettune.deb https://github.com/dcrzsy/nettune/releases/latest/download/nettune_amd64.deb
sudo apt install /tmp/nettune.deb
```

也可以下载指定版本的 `.deb` 后 `sudo apt install ./nettune_1.0.1_amd64.deb`。

安装完成后：
- 命令行：直接运行 `nettune`（例如 `nettune check`、`nettune wifi-analysis`）
- 桌面：在应用菜单里打开「NetTune 网络工具」，或运行 `nettune-gui`
- 自动配置好桌面启动项、polkit 策略与免密规则，之后使用不再反复询问管理员密码
- 若之前用 `install.sh` 装过，会自动清理旧的 `/usr/local/bin` 残留，避免两份程序冲突

卸载：`sudo apt remove nettune`

### 方式二：压缩包 / 单文件二进制

`install.sh` 会自动检测并安装缺失的运行依赖（WebKitGTK、GTK3、NetworkManager、iproute2、ping、iw、dig、traceroute、whois 等，支持 apt / dnf / pacman / zypper；设置 `SKIP_DEPS=1` 可跳过）。

Releases 页面还提供：

- `nettune-linux-x64.tar.gz`：完整安装包（CLI + GUI + install.sh），适用于任意 Linux 发行版
- `nettune` / `nettune-gui`：单独的可执行文件（可直接运行，不自动创建菜单项）

```bash
tar -xzf nettune-linux-x64.tar.gz
cd nettune-linux-x64
sudo ./install.sh     # 安装到 /usr/local/bin
```

### 方式三：从源码构建安装

```bash
git clone git@github.com:dcrzsy/nettune.git
cd nettune
sudo ./install.sh     # 需要先构建好 nettune 与 gui/build/bin/nettune-gui
```

以 root 安装时会写入 polkit 规则（`/etc/polkit-1/rules.d/50-nettune.rules`）与 sudoers 规则（`/etc/sudoers.d/nettune`）：安装时输入一次密码后，本机活动用户从菜单启动 GUI、执行重置类操作都不再反复询问密码。

## 使用

### CLI

```bash
# 信息 / 诊断
nettune info                      # 本机网络信息
nettune check                     # 分层连通性诊断
nettune ip-detail                 # 公网 IP 详细信息

# 网络重置（默认预览，加 --apply 执行）
sudo nettune reset --apply --backup
sudo nettune reset-iface eth0 --apply
sudo nettune reset-routes --apply

# WiFi
nettune wifi-current              # 当前 WiFi 连接与信号
nettune wifi-list                 # 已保存的 WiFi
nettune wifi-scan                 # 扫描附近 WiFi
nettune wifi-password Office      # 查看指定 WiFi 密码
nettune wifi-analysis             # 信道占用 + 带宽（20/40/80/160MHz）分析与建议
sudo nettune wifi-optimize --apply  # 一键优化（切 5G / 更宽带宽 AP / 锁最佳节点 / 关省电）
nettune wifi-priority             # 已保存 WiFi 的自动连接优先级
nettune wifi-priority "Home-5G" 20

# 更新与版本
nettune version                   # 当前版本
nettune changelog                 # 更新日志
nettune update                    # 检查新版本（只预览）
sudo nettune update --apply       # 下载并安装新版本

# 小工具
nettune speedtest
nettune ports
nettune port-scan 192.168.1.1 --ports 22,80,443
nettune trace baidu.com
nettune whois baidu.com
```

### GUI

```bash
nettune-gui        # 桌面菜单或命令行，按需请求一次管理员权限
```

共五个页面：**WiFi**、**网络信息**、**连通诊断**、**小工具**、**网络重置**。

## 运行依赖

GUI 启动时会自动检查依赖（WebKitGTK、GTK3、pkexec、NetworkManager、iproute2、ping 等），缺失时自动用系统包管理器安装；可选工具（iw、dig、traceroute、whois、resolvectl）缺失会提示但不阻塞使用。

命令行同样支持：

```bash
nettune deps                  # 查看依赖状态
sudo nettune deps --apply     # 自动安装缺失的必需依赖
sudo nettune deps --apply --all  # 连同可选工具一起安装
```

## 多语言

界面与命令行支持简体中文 / English：

- GUI 默认跟随系统语言，可在「关于与更新」弹窗中切换（跟随系统 / 中文 / English），即时生效；
- 命令行用法按 `LANG` / `LC_ALL` 自动选择，也可用 `NETTUNE_LANG=en` 或 `NETTUNE_LANG=zh_CN` 强制指定。

## 更新日志与自动更新

- 更新日志见 [CHANGELOG.md](CHANGELOG.md)（界面侧栏版本号 →「关于与更新」里也能看到完整日志）。
- **新版本检测**：GUI 启动后会在后台向 GitHub Releases 检查最新版本；发现新版本时侧栏版本号显示红点并提示。
- **自动更新**：默认开启。发现新版本后自动下载并安装（`.deb` 安装用 `apt-get` 升级，压缩包安装自动替换二进制），完成后提示「立即重启」生效；可在「关于与更新」里关闭自动更新，或临时忽略某个版本。
- 命令行：`nettune update` 只检查，`sudo nettune update --apply` 下载并安装。
- 源码构建的版本号为 `dev`，不会参与自动更新比较。

## 自动发布

推送 `v*` 标签（如 `v1.0.0`）会触发 GitHub Actions 自动构建 CLI 与 GUI，并创建 Release 附带 `nettune-linux-x64.tar.gz` 与单独二进制，可直接下载安装：

```bash
git tag v1.0.0
git push origin v1.0.0
```

## 构建

### CLI

```bash
go build -o nettune .
```

### GUI

需要 Go、Node.js、Wails v2 与 `webkit2gtk-4.1`：

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.13.0
cd gui
npm install
wails build -tags webkit2_41
```

产物：`gui/build/bin/nettune-gui`。

## 目录结构

```
nettune/
├── core/                # 核心逻辑包（CLI 与 GUI 共用）
│   ├── diag.go          # 分层诊断引擎
│   ├── channel.go       # 信道分析与优化
│   ├── router_admin.go  # 自动修改路由器信道
│   ├── tools.go         # 目标诊断 / DNS / Whois / 局域网 / 接口流量
│   ├── wifi.go / json.go / reset.go / info.go / extras.go ...
├── main.go              # CLI 入口
├── go.mod               # module nettune（replace nettune/core => ./core）
├── install.sh           # 安装脚本
├── CHANGELOG.md         # 更新日志（指向 core/CHANGELOG.md）
└── gui/                 # Wails GUI 工程
    ├── app.go           # 暴露给前端的后端方法
    ├── frontend/        # 前端（TypeScript + CSS）
    └── build/bin/       # 构建产物
```

## 版本规划

版本号按「一组完整功能 / 一轮改进」统一发布，不为单个功能单独发版，所有功能都在同一个软件里。更新记录见 [CHANGELOG.md](CHANGELOG.md)，后续方向见 [ROADMAP.md](ROADMAP.md)。

## 参与开发

欢迎贡献！开发环境、代码规范、提交约定、发布流程见 [CONTRIBUTING.md](CONTRIBUTING.md)。

```bash
make help       # 查看常用开发命令
make lint       # gofmt + go vet 检查
make test       # 单元测试
make typecheck  # 前端类型检查
make build      # 构建 CLI + GUI
```

## 说明

- 修改类操作（网络重置、WiFi 连接/优化）默认只预览，加 `--apply` 才执行。
- 自动修改路由器信道目前适配中兴 ZXHN 光猫/路由，其他品牌可打开管理页按页面指引手动修改。
- 部分功能依赖 `nmcli`、`iw`、`resolvectl`、`traceroute`、`whois` 等命令，未安装时对应项会跳过并提示。

## 许可证

MIT
