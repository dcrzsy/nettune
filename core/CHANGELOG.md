# 更新日志

## 1.4.1 - 2026-01-02

### 修复
- 窗口标题使用 NetTune；Linux 下通过 Wails `Linux.Icon` 设置窗口图标（最小化/任务栏），并设置 `ProgramName = nettune-gui` 使窗口正确归组到桌面启动项图标


## 1.4.0 - 2026-01-02

### 新增
- 全新软件图标与品牌标识：渐变底 + 网络脉冲波形 + 健康状态点，风格与界面配色（#5E6AD2 强调色 / #4CB782 正常色）一致
  - 应用窗口图标（Wails）、桌面菜单图标（hicolor 多尺寸 32–512）、`.deb` 内置图标、Windows `.ico`
  - 界面侧栏顶部品牌标识同步替换为新图标
  - README 顶部展示 Logo


## 1.3.2 - 2026-01-02

### 优化
- WiFi「信道优化」：只有确实存在可自动执行的优化项（切换 5G / 切更宽带宽 AP / 锁定最佳节点 / 关闭 WiFi 省电）时才显示「一键优化」按钮，信道已最优时不再出现点了也没用的按钮
  - 按钮悬停提示会列出将自动执行哪些动作；有多个动作时显示数量
- 补齐英文界面下信道提示、优先级等零散文案的翻译


## 1.3.1 - 2026-01-02

### 修复
- 「跟随系统」语言在 Wails/Linux 下不生效（`navigator.language` 固定为 en-US）：改为从后端读取 `LC_ALL/LANG` 判断系统语言


## 1.3.0 - 2026-01-02

### 新增
- 多语言支持（简体中文 / English）：
  - GUI 全部界面文案支持中英切换，「关于与更新」中可选择 跟随系统 / 中文 / English，设置即时生效并记住选择
  - 默认跟随系统语言（`navigator.language`：中文系统显示中文，其他显示英文）
  - 命令行：`-h` / `--help` 用法根据 `LANG` / `LC_ALL` / `NETTUNE_LANG` 自动切换中英文


## 1.2.0 - 2026-01-02

### 新增
- 依赖自动安装：
  - GUI 启动时自动检查运行依赖（WebKitGTK、GTK3、pkexec、NetworkManager、iproute2、ping 等），发现缺失自动用系统包管理器安装，无需用户手工装包
  - 普通用户运行时给出「一键安装」入口，可一键以管理员身份重开完成安装
  - `install.sh` 在系统安装时自动检测并安装缺失的系统依赖（支持 apt / dnf / pacman / zypper，`SKIP_DEPS=1` 可跳过）
  - 新增命令行 `nettune deps`（`--apply` 安装缺失依赖，`--all` 连同 dig / traceroute / whois 等可选工具一起装）
  - 「关于与更新」弹窗展示运行依赖状态，可单独安装必需依赖或可选工具
- `.deb` 依赖声明补全：必需依赖 `libwebkit2gtk-4.1-0 | libwebkit2gtk-4.0-37`、`libgtk-3-0 | libgtk-3-0t64`、`policykit-1 | pkexec`、`iproute2`、`iputils-ping`；推荐安装 NetworkManager、iw、dnsutils、traceroute、whois 等


## 1.1.0 - 2026-01-02

### 新增
- 版本信息与更新日志：命令行 `nettune version`、`nettune changelog`；界面侧栏版本号可点击查看「关于与更新」和完整更新日志
- 新版本检测：启动时自动向 GitHub Releases 检查新版本（支持 API 与重定向两种方式），发现新版本在侧栏显示红点提示
- 自动更新：界面默认自动下载并安装新版本（`.deb` 用 apt 升级，压缩包方式自动替换二进制），完成后一键重启生效；可在「关于与更新」中关闭自动更新
- 命令行更新：`nettune update` 预览、`nettune update --apply` 执行安装

### 优化
- 公网 IP 多源并发竞速 + 快速缓存，失败时回退上次结果
- WiFi 扫描、已保存列表、信道带宽表增加短时缓存，诊断/信道分析响应更快
- 顶栏细进度条、缓存秒显 + 后台静默刷新、连通诊断分阶段进度
- 页面切换、弹窗、导航等过渡动效

## 1.0.2 - 2026-01-02

- 发布固定文件名的 `nettune_amd64.deb`，支持 `releases/latest/download` 一行命令安装
- 支持 `.deb` 安装包（桌面项、polkit 策略、免密规则、sudoers 自动配置）

## 1.0.1 - 2026-01-02

- 新增 `.deb` 打包脚本与 CI 自动打包
- 修复非 tag 构建时 deb 版本号规范化问题

## 1.0.0 - 2026-01-01

- NetTune 首个版本：CLI + Wails 桌面 GUI
- 分层连通诊断、WiFi 信道分析与一键优化、实时网速、目标诊断、端口扫描、路由追踪、DNS 查询、Whois、局域网扫描、接口流量
- 浅色 / 深色 / 跟随系统主题，按窗口自动缩放
