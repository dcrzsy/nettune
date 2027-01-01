/* ============================================================
   多语言支持（中文 / English）
   - 通过精确短语替换的方式对已渲染的 DOM 文本与属性做本地化：
     好处是无需改动上千处模板字符串，且未翻译内容自动保持中文原样
   - 语言偏好持久化在 localStorage('nettune-lang')：auto | zh | en
   - auto 时跟随系统语言（navigator.language）
   ============================================================ */

export type Lang = 'zh' | 'en';
export type LangPref = 'auto' | 'zh' | 'en';

const LANG_KEY = 'nettune-lang';

export function langPref(): LangPref {
    const v = localStorage.getItem(LANG_KEY);
    return v === 'zh' || v === 'en' || v === 'auto' ? v : 'auto';
}

export function systemLang(): Lang {
    const l = effectiveNavigatorLang().toLowerCase();
    return l.startsWith('zh') ? 'zh' : 'en';
}

/** 供外部（如 Wails 后端 GetSystemLang）覆盖系统语言（Wails/Linux 下 navigator.language 可能固定为 en-US） */
let systemLangOverride: string = '';
export function setSystemLang(lang: string): void {
    systemLangOverride = (lang || '').toLowerCase();
}
function effectiveNavigatorLang(): string {
    // 优先使用后端探测到的真实系统语言（LC_ALL/LANG/LC_MESSAGES）
    if (systemLangOverride) return systemLangOverride;
    return navigator.language || 'zh-CN';
}

export function currentLang(): Lang {
    const p = langPref();
    return p === 'auto' ? systemLang() : p;
}

export function isEn(): boolean {
    return currentLang() === 'en';
}

/* ---------- 英文词典（键为界面中的中文短语） ---------- */
const EN: Record<string, string> = {
    // 导航 / 外壳
    '诊断': 'Diagnostics',
    '工具': 'Tools',
    '网络信息': 'Network Info',
    '连通诊断': 'Connectivity',
    'WiFi': 'WiFi',
    '小工具': 'Toolbox',
    '网络重置': 'Network Reset',
    '管理员权限': 'Administrator',
    '普通用户': 'Standard user',
    '部分操作需 sudo': 'some actions need sudo',
    '检测中': 'Checking',
    '读取权限…': 'Reading privileges…',
    '筛选当前页…（/ 聚焦）': 'Filter this page… (press /)',
    '匹配': 'Match',
    '项': 'items',
    '外观：跟随系统（点击切换：浅色 / 深色 / 跟随系统）': 'Appearance: follow system (click to switch)',
    '跟随系统': 'Follow system',
    '浅色': 'Light',
    '深色': 'Dark',
    '外观：': 'Appearance: ',
    '切换深色 / 浅色': 'Toggle dark / light',
    '关于与更新': 'About & Updates',
    '刷新': 'Refresh',
    '刷新信息': 'Refresh',
    '重新扫描': 'Rescan',
    '开始诊断': 'Run diagnostics',
    '重新诊断': 'Re-run',
    '取消': 'Cancel',
    '确定': 'OK',
    '确认': 'Confirm',
    '关闭': 'Close',
    '完成': 'Done',
    '复制': 'Copy',
    '已复制': 'Copied',
    '复制失败': 'Copy failed',
    '复制操作指引': 'Copy instructions',
    '已复制公网 IP': 'Public IP copied',
    '操作指引已复制': 'Instructions copied',
    '打开发布页面': 'Open release page',
    '立即重启': 'Restart now',
    '稍后': 'Later',
    '立即更新': 'Update now',
    '重新检查': 'Check again',
    '忽略此版本': 'Skip this version',
    '立即更新（.deb）': 'Update now (.deb)',
    '立即更新（压缩包）': 'Update now (tarball)',
    '启动时自动检查并安装更新': 'Check and install updates automatically on startup',
    '已开启自动更新': 'Auto-update enabled',
    '已关闭自动更新': 'Auto-update disabled',
    '发现新版本': 'New version available',
    '已是最新版本': 'You are up to date',
    '检查失败': 'Check failed',
    '当前版本': 'Current version',
    '新版本': 'New version',
    '更新内容': 'What\'s new',
    '更新日志': 'Changelog',
    '暂无更新日志': 'No changelog yet',
    '更新完成': 'Update installed',
    '更新失败': 'Update failed',
    '检查更新失败': 'Failed to check for updates',
    '当前为开发版本，跳过更新检查': 'Development build, skipping update check',
    '当前为开发版本，不执行自动更新': 'Development build, auto-update disabled',
    '已是最新版本，无需更新': 'Already up to date',
    '已更新到': 'Updated to ',
    '，重新启动后生效': ', restart to apply',
    '发现新版本，正在自动更新…': 'New version found, installing automatically…',
    '的更新内容': ' release notes',
    'deb 安装包': 'deb package',
    '用户级安装（~/.local/bin）': 'User install (~/.local/bin)',
    '系统安装（/usr/local/bin）': 'System install (/usr/local/bin)',

    // 运行依赖
    '运行依赖': 'Runtime dependencies',
    '必需依赖完整': 'Required deps OK',
    '缺少必需依赖': 'Missing required deps',
    '可选缺少': 'Optional missing',
    '已安装': 'Installed',
    '缺失': 'Missing',
    '未安装（可选）': 'Not installed (optional)',
    '一键安装': 'Install',
    '一键安装缺失依赖': 'Install missing dependencies',
    '安装可选工具': 'Install optional tools',
    '安装缺失的运行依赖': 'Install missing runtime dependencies',
    '缺少': 'Missing ',
    '项运行依赖：': ' runtime dependencies: ',
    '以管理员身份重新打开': 'Relaunch as administrator',
    '正在安装缺失依赖，请稍候…': 'Installing missing dependencies…',
    '依赖已自动安装完成': 'Dependencies installed',
    '依赖已安装完成': 'Dependencies installed',
    '依赖安装失败：': 'Dependency installation failed: ',
    '重启失败: ': 'Restart failed: ',
    '可选工具未安装：': 'Optional tools missing: ',
    '（不装也能用，装后对应功能更完整）': ' (optional, enables more features)',
    '安装': 'Install',
    '忽略': 'Ignore',
    '当前以普通用户运行，安装系统依赖需要管理员权限。可以：': 'Running as a standard user; installing system packages requires admin rights. You can:',
    '以管理员身份重新打开（会请求一次系统认证），之后启动时会自动装好缺失依赖；': 'Relaunch as administrator (one authentication prompt); missing dependencies will be installed automatically on next start;',
    '或在终端执行：': 'or run in a terminal: ',
    '（安装必需依赖），': ' (required deps), ',
    '连同可选工具一起装。': ' to include optional tools.',
    '正在获取版本信息…': 'Loading version info…',
    '检查最新版本与更新日志': 'Checking latest version and changelog',
    '已更新到 v': 'Updated to v',

    // 网络信息
    '个接口已分配地址': ' interfaces have addresses',
    '默认路由经': 'Default route via ',
    '未知设备': 'unknown device',
    '个 DNS 服务器': ' DNS servers',
    '默认网关': 'Default gateway',
    '公网 IP': 'Public IP',
    '公网 IP 详情': 'Public IP details',
    '网卡': 'Interfaces',
    '接口': 'Interface',
    'IP 地址': 'IP address',
    'MAC': 'MAC',
    '状态': 'State',
    '没有网络接口': 'No network interfaces',
    '请检查网卡驱动或网络服务是否正常运行。': 'Check the network driver or network service.',
    '网关地址': 'Gateway',
    '出口网卡': 'Outbound interface',
    'Metric': 'Metric',
    'DNS 服务器': 'DNS servers',
    '路由表': 'Routing table',
    '目标': 'Destination',
    '网关': 'Gateway',
    '设备': 'Device',
    'ARP 表': 'ARP table',
    '主用': 'Primary',
    '备用': 'Secondary',
    '正在查询公网 IP 详情': 'Looking up public IP details',
    '通过公共 IP 查询服务获取归属地与运营商': 'Fetching location and ISP from public IP services',
    '查询失败': 'Lookup failed',
    '无法获取公网 IP 详情': 'Unable to get public IP details',
    '公网 IP 查询服务暂时不可用，请检查网络后重试。': 'Public IP service unavailable. Check your network and retry.',
    '城市': 'City',
    '地区': 'Region',
    '国家 / 地区': 'Country / region',
    '运营商': 'ISP',
    'ASN': 'ASN',
    '时区': 'Timezone',
    '复制 IP 地址': 'Copy IP',

    // 连通诊断
    '将检测基础链路、DNS 解析、外网连通、应用层与代理安全等复杂场景。': 'Checks link layer, DNS, internet reachability, application layer, proxy and security.',
    '尚未开始诊断': 'No diagnostics yet',
    '正在诊断…': 'Running diagnostics…',
    '正在检测：': 'Checking: ',
    '基础链路': 'Link layer',
    '域名解析': 'DNS',
    '外网连通': 'Internet',
    '应用层': 'Application',
    '代理与安全': 'Proxy & security',
    '检测默认路由、网卡、IP 与网关': 'Checking route, interface, IP and gateway',
    '检测 DNS 配置、解析与服务器响应': 'Checking DNS config, resolution and servers',
    '检测 Ping、TCP 443 与 IPv6': 'Checking ping, TCP 443 and IPv6',
    '检测 HTTPS、TLS 证书与系统时间': 'Checking HTTPS, TLS certificate and time',
    '检测系统代理、本地代理端口与防火墙': 'Checking proxy, local proxy ports and firewall',
    '结果': 'Result',
    '检测项': 'Check',
    '说明': 'Details',
    '详情': 'Details',
    '收起': 'Collapse',
    '点击带「详情」的检测项可展开/收起明细': 'Click "Details" to expand/collapse',
    '只看异常项': 'Only issues',
    '显示全部项': 'Show all',
    '修复建议': 'Suggested fixes',
    '一键修复全部': 'Fix all',
    '修复结果': 'Fix results',
    '修复步骤': 'fix steps',
    '条命令': 'commands',
    '部分成功': 'Partial',
    '失败': 'Failed',
    '成功': 'OK',
    '警告': 'Warning',
    '提示': 'Info',
    '全部修复步骤已完成': 'All fix steps completed',
    '部分步骤未成功，请查看详情': 'Some steps were not successful, see details',
    '修复步骤均未成功，请查看详情': 'No fix step succeeded, see details',

    // WiFi
    '当前未连接 WiFi': 'Not connected to WiFi',
    '可在下方选择附近网络连接，或使用已保存的网络。': 'Pick a nearby network below or use a saved one.',
    '已连接': 'Connected',
    '未连接': 'Disconnected',
    '信号强': 'Strong',
    '信号一般': 'Fair',
    '信号弱': 'Weak',
    '信号强度': 'Signal',
    '断开连接': 'Disconnect',
    '断开': 'Disconnect',
    '正在断开': 'Disconnecting',
    '附近网络': 'Nearby networks',
    '已保存的网络': 'Saved networks',
    '查看已保存密码': 'Saved passwords',
    '查看密码': 'Show password',
    '密码': 'Password',
    '显示密码': 'Show password',
    '信道优化': 'Channel optimization',
    '良好': 'Good',
    '注意': 'Attention',
    '可优化': 'Can improve',
    '当前信道选择合理，无需调整': 'Channel looks good, no change needed',
    '当前信道没有明显干扰，不需要修改路由器设置。': 'No significant interference; no router change needed.',
    '已是最优配置': 'Optimal already',
    '一键优化': 'Auto optimize',
    '信道': 'Channel',
    '活跃': 'Active',
    '网络': 'Network',
    '信号': 'Signal',
    '安全': 'Security',
    '操作': 'Action',
    '连接': 'Connect',
    '连接中…': 'Connecting…',
    '正在连接': 'Connecting',
    '正在优化': 'Optimizing',
    '当前连接': 'Current connection',
    '已保存': 'Saved',
    '未保存': 'Not saved',
    '附近没有 5G 网络': 'No 5G networks nearby',
    '仅显示有网络/推荐/当前信道': 'Shows occupied / recommended / current channels',
    '信道 1 – 13': 'Channels 1 – 13',
    '当前信道': 'Current channel',
    '推荐信道': 'Recommended',
    '有网络占用': 'In use',
    '干扰分只统计邻居网络，自家路由器不算干扰': 'Interference excludes your own router',
    '路由器信道': 'Router channel',
    '当前连在 5G；检测到自家路由器 2.4G 在': 'On 5G; your router\'s 2.4G is on channel',
    '当前连在 2.4G；检测到自家路由器 5G 在': 'On 2.4G; your router\'s 5G is on channel',
    '邻居干扰分': 'neighbor interference',
    '如使用 2.4G，建议在路由器改为标准信道': 'If using 2.4G, change router to standard channel',
    '合理，无需调整': 'is fine, no change needed',
    '当前未连接 2.4G 网络': 'Not connected to 2.4G',
    '当前未连接 5G 网络': 'Not connected to 5G',
    '推荐信道：': 'Recommended channels: ',
    '无需调整': 'No change needed',
    '下一步怎么做': 'Next steps',
    '打开路由器管理页': 'Open router admin page',
    '自动修改': 'Auto change',
    '我已改好，重新检测': 'Recheck now',
    '路由器后台账号密码通常印在路由器背面标签；登录后找「无线设置 / Wi-Fi 设置 / WLAN」即可改信道，保存后通常几秒内生效。': 'Router admin credentials are usually on the label on the back. Log in and open "Wireless / Wi-Fi / WLAN" to change the channel; it takes effect in a few seconds after saving.',
    '已识别网关页面：': 'Detected gateway page: ',
    '立即提速：切换到更宽带宽的网络': 'Speed up: switch to a wider-bandwidth network',
    '立即提速：切换到 5G 频段': 'Speed up: switch to 5G',
    '切换到': 'Switch to ',
    '已锁定节点': 'Pinned node ',
    '绑定节点': 'Pin node',
    '锁定此节点': 'Pin this node',
    '当前节点': 'Current node',
    '取消锁定': 'Unpin',
    '信号最佳': 'Best signal',
    '同一网络的可用节点': 'Available APs for this network',
    '锁定节点后，系统会固定使用该 AP 的 BSSID，避免在多个同名 AP 之间来回切换。': 'Pinning fixes the BSSID, avoiding roaming between APs with the same name.',
    '正在修改路由器信道': 'Changing router channel',
    '登录路由器并设置': 'Logging in and setting',
    '信道修改成功': 'Channel changed',
    '未能自动修改': 'Could not change automatically',
    '打开路由器管理页手动修改': 'Open admin page manually',
    '管理员账号或密码错误': 'Wrong admin username or password',
    '自动修改 5G 信道为': 'Auto-set 5G channel to ',
    '自动修改 2.4G 信道为': 'Auto-set 2.4G channel to ',
    '将尝试登录路由器管理页': 'Will log into the router admin page',
    '路由器管理员账号': 'Router admin username',
    '路由器管理员密码（通常印在路由器背面标签）': 'Router admin password (on the back label)',
    '凭据只发送给局域网内的路由器，不保存、不上传。若自动适配失败，会自动提示改用浏览器手动修改。': 'Credentials are sent only to your local router; not stored or uploaded.',
    '确认修改': 'Apply change',
    '正在连接 ': 'Connecting ',
    '正在验证密码并获取地址…': 'Verifying password and getting an address…',
    '输入 WiFi 密码': 'WiFi password',
    '密码错误或该网络需要重新认证': 'Wrong password or re-authentication required',
    '使用已保存的配置，不需要密码': 'Using saved credentials',
    '已连接到': 'Connected to ',
    '连接开放网络': 'Connect (open network)',
    '优先': 'Priority',
    '自动连接优先级：数字越大越优先（相同时比最近使用时间）。开机或断线重连时，系统会挑可用网络中优先级最高的那个；设为「不自动连接」的网络只能手动连接。改完立即生效。': 'Auto-connect priority: higher wins (ties by last used). Set to "Never auto-connect" to connect manually only. Takes effect immediately.',
    '查看已保存的 WiFi 密码': 'Saved WiFi passwords',
    '本地没有找到包含密码的 WiFi 配置。': 'No saved WiFi password found locally.',
    '个': '',

    // 小工具
    '目标诊断': 'Target diagnostics',
    '网速测试': 'Speed test',
    '实时网速': 'Live traffic',
    '本机端口': 'Local ports',
    '端口扫描': 'Port scan',
    '路由追踪': 'Traceroute',
    'DNS 查询': 'DNS lookup',
    'Whois': 'Whois',
    '局域网扫描': 'LAN scan',
    '接口流量': 'Interface stats',
    '主机': 'Host',
    '端口': 'Ports',
    '域名': 'Domain',
    '服务器': 'Server',
    '留空用系统 DNS': 'Empty = system DNS',
    '开始扫描': 'Scan',
    '开始追踪': 'Trace',
    '查询': 'Query',
    '开始测速': 'Start test',
    '暂停': 'Pause',
    '继续': 'Resume',
    '输入目标开始诊断': 'Enter a target to start',
    '一次检查：DNS 解析、Ping 延迟、80/443 端口、HTTPS 状态与 TLS 证书。': 'Checks DNS, ping, ports 80/443, HTTPS status and TLS certificate.',
    '输入主机与端口开始扫描': 'Enter host and ports to scan',
    '支持 "22,80,443" 或范围 "1-1024"，扫描结果只列出开放端口。': 'Supports "22,80,443" or range "1-1024"; only open ports are listed.',
    '输入目标主机开始追踪': 'Enter a host to trace',
    '查看数据包到目标主机经过的每一跳路由与延迟。': 'Shows every hop and latency to the target host.',
    '输入域名开始查询': 'Enter a domain to query',
    '支持 A / AAAA / CNAME / MX / TXT / NS 记录类型，可指定 DNS 服务器。': 'Supports A / AAAA / CNAME / MX / TXT / NS records, optional DNS server.',
    '查询域名的注册商、创建与到期时间、DNS 服务器等注册信息。': 'Look up registrar, creation/expiry dates, DNS servers and more.',
    '下载 10MB 测试文件，测量下载速度、延迟与抖动': 'Downloads 10MB to measure speed, latency and jitter',
    '每秒刷新当前网卡的即时上传/下载速率与走势图': 'Refreshes current upload/download rates and chart every second',
    '域名 / URL 一站式排查：DNS、延迟、端口、HTTPS 与证书': 'One-stop check for a domain/URL: DNS, latency, ports, HTTPS, certificate',
    '当前正在监听的 TCP 端口及对应进程': 'Listening TCP ports and processes',
    '探测指定主机端口的开放情况': 'Scan open ports on a host',
    '查看数据包到目标主机经过的路由节点': 'Show route hops to a target',
    '查询指定域名与记录类型的解析结果': 'Resolve a domain for a record type',
    '发现同一网段内在线的设备与主机名': 'Discover hosts on your subnet',
    '各网卡累计收发流量、错包与丢包统计': 'Cumulative traffic, errors and drops per interface',
    '累计接收': 'Total RX',
    '下载': 'Download',
    '上传': 'Upload',
    '延迟': 'Latency',
    '丢包率': 'Loss',
    '峰值': 'Peak',
    '采样中': 'Sampling',
    '已暂停': 'Paused',
    '常用端口': 'Common ports',
    'Web': 'Web',
    '远程管理': 'Remote admin',
    '数据库': 'Databases',
    '开放端口': 'Open ports',
    '开放': 'Open',
    '不通': 'Closed',
    '可达': 'Reachable',
    '不可达': 'Unreachable',
    '状态码': 'Status',
    '请求耗时': 'Latency',
    '最终地址': 'Final URL',
    '重定向': 'Redirects',
    '证书主体': 'Certificate CN',
    '证书签发者': 'Issuer',
    '证书有效期': 'Validity',
    '监听': 'LISTEN',
    '进程': 'Process',
    '本机监听端口': 'Local listening ports',
    '没有监听端口': 'No listening ports',
    '本机当前没有处于 LISTEN 状态的 TCP 端口。': 'No TCP ports are in LISTEN state.',
    '没有开放端口': 'No open ports',
    '没有发现在线设备': 'No devices found',
    '尚未扫描': 'Not scanned yet',
    '点击「开始扫描」发现同一局域网内在线的设备、主机名与 MAC 地址。': 'Click Scan to discover devices, hostnames and MACs on your LAN.',
    '还没有数据': 'No data yet',
    '未找到 GUI 可执行文件': 'GUI binary not found',

    // 重置页
    '重置会短暂中断网络连接': 'Reset briefly interrupts the connection',
    '建议先勾选「备份 /etc/resolv.conf」，出问题时可以回滚。': 'Check "Backup /etc/resolv.conf" first so you can roll back.',
    '参数': 'Options',
    '留空则自动': 'Auto if empty',
    '备份 /etc/resolv.conf': 'Backup /etc/resolv.conf',
    '重置路由表（危险）': 'Reset routes (dangerous)',
    '一键重置': 'Full reset',
    '刷新 DNS 缓存': 'Flush DNS cache',
    '刷新 DNS': 'Flush DNS',
    '续期 DHCP': 'Renew DHCP',
    '重启网络服务': 'Restart network service',
    '重启网卡': 'Restart interface',
    '选择一项操作开始': 'Pick an action to start',
    '所有操作执行前都会再次确认，结果会在下方逐步显示。': 'Results are shown below.',
    '需要管理员权限才能执行重置': 'Administrator rights required',
    '刷新 DNS、续期 DHCP、重启网络服务/网卡都需要 root 权限。可以点击下方按钮以管理员身份重新打开本程序（会请求一次系统认证）。': 'Flushing DNS, renewing DHCP and restarting services require root. Click below to relaunch as administrator.',
    '确认执行一键重置': 'Confirm full reset',
    '将依次执行以下操作，期间网络会短暂中断，约 10–30 秒后自动恢复：': 'The following steps run in order; connection drops briefly (10–30s):',
    '确认重置': 'Confirm reset',
    '重置路由表': 'Reset routes',

    // 通知/提示
    '正在': 'Running',
    '操作失败': 'Action failed',
    '没有返回内容': 'No output',
    '命令已执行，但没有输出结果。': 'The command ran but produced no output.',
    '筛选当前页…': 'Filter this page…',
    // 空状态与句子
    '没有扫描到 WiFi': 'No WiFi networks found',
    '请确认无线网卡已启用，并处于有信号覆盖的位置。': 'Make sure the wireless adapter is enabled and you are within signal range.',
    '没有已保存的 WiFi': 'No saved WiFi networks',
    '连接过的 WiFi 会自动保存，下次可直接连接。': 'Networks you connect to are saved for quick reconnect.',
    '选择一项操作': 'Pick an action',
    '查看当前连接、已保存的网络，或扫描附近的 WiFi。': 'View the current connection, saved networks, or scan nearby.',
    '没有扫描结果': 'No scan results',
    '请检查目标主机和端口设置。': 'Check the target host and port settings.',
    '没有找到包含密码的 WiFi 配置': 'No saved WiFi password found',
    '无法读取 WiFi 状态': 'Cannot read WiFi state',
    '扫描失败': 'Scan failed',
    '未检测到 VPN 隧道接口': 'No VPN tunnel detected',
    '系统时间与网络时间一致': 'System time matches network time',
    '域名解析结果正常（公网地址）': 'DNS results look normal (public addresses)',
    '未发现测试域名被 hosts 劫持': 'No hosts hijacking for test domains',
    '未检测到启用中的 ufw 防火墙': 'No active ufw firewall',
    '未设置系统代理环境变量': 'No system proxy environment variables',
    '当前没有连接 WiFi': 'Not connected to WiFi',
    '当前没有连接': 'Not connected',
    '请用 sudo 或 pkexec 启动本程序后再执行修复': 'Run this app with sudo or pkexec to apply fixes',
    '需要管理员权限': 'Administrator rights required',
    '无法读取依赖状态': 'Cannot read dependency status',
    '语言': 'Language',
    '中文': '中文',
    '已忽略': 'Skipped ',
    '该 WiFi 没有保存密码，或使用企业级认证。': 'No saved password for this WiFi, or it uses enterprise auth.',
    '未找到密码': 'Password not found',
    '网络基本可用，': 'Network works, ',
    '项检测未通过': ' checks failed',
    '请查看下方失败项与修复建议': 'See failed items and suggested fixes below',
    '存在告警项，通常不影响上网，但可能有隐患': 'Warnings present; usually harmless but worth a look',
    '通过项': 'passed',
    '项需要注意': ' items need attention',
    '未知地区': 'Unknown region',
    '未知': 'Unknown',
    '无法获取': 'Unavailable',
    '连接详情': 'Connection details',

    // 动态句子的片段
    '发现新版本 ': 'New version ',
    '，正在自动更新…': ' found, installing automatically…',
    '，点击侧栏版本号查看更新': ', click the version in the sidebar',
    '正在自动更新…': 'installing automatically…',
    '更新到 v': 'Updated to v',
    '重新启动后生效': 'restart to apply',
    '连接 ': 'Connect to ',
    '正在修改路由器信道为': 'Changing router channel to ',
    '已忽略 ': 'Skipped ',
    '比较空闲（干扰分 ': ' is clear (interference ',
    '）': ')',
    '，带宽 ': ', bandwidth ',
    '当前 ': 'Current ',
    ' 信道 ': ' channel ',
    '较拥挤（干扰分 ': ' is crowded (interference ',
    '），信道 ': '), channel ',
    '更空闲（干扰分 ': ' is cleaner (interference ',
    '建议在路由器把 ': 'Suggested: change router ',
    ' 信道改为 ': ' channel to ',
    '当前该频段的信道带宽（决定理论速率上限）': 'Channel bandwidth (determines max throughput)',
    '带宽 ': 'Bandwidth ',
    '偏窄': 'narrow',
    '最强': 'strongest',
    '估算吞吐': 'est. throughput',
    '已锁定节点 ': 'Pinned to ',
    '正在扫描…': 'Scanning…',
    '扫描中…': 'Scanning…',
    '同步中…': 'Syncing…',
    '正在连接…': 'Connecting…',
    '正在检查依赖': 'Checking dependencies',
    '已安装依赖': 'Dependencies installed',
    '项通过': 'passed',
    '检测完成': 'Diagnosis complete',
    '网络基本可用': 'Network is usable',
    '网络连接正常': 'Network is healthy',
    '通过': 'Passed',
    '失败项': 'Failed',
    '已保存的 WiFi 密码': 'Saved WiFi passwords',

    '将自动执行：': 'Will run automatically: ',
    '、': ', ',
    '自动执行本机能做的优化：切 5G 频段、锁定最佳节点、关闭 WiFi 省电': 'Runs local optimizations: switch to 5G, pin best AP, disable WiFi power save',

    // 信道图提示 / 优先级等零散文案
    '信道 ': 'Channel ',
    ' · 干扰分 ': ' · interference ',
    '不含自家路由器': 'excludes own router',
    ' 个网络': ' networks',
    ' · 当前': ' · current',
    ' · 推荐': ' · recommended',
    '推荐 ': 'Rec ',
    '优先级': 'Priority',
    '普通 ': 'Normal ',
    '最高 ': 'Max ',
    '高 ': 'High ',
    '低 ': 'Low ',
    '不自动连接': 'Never auto-connect',

};

// 按长度降序排列的键，保证长短语优先匹配
const KEYS = Object.keys(EN).sort((a, b) => b.length - a.length);

export function t(text: string): string {
    if (currentLang() === 'zh') return text;
    if (EN[text] !== undefined) return EN[text];
    let out = text;
    for (const k of KEYS) {
        if (k.length < 2 || !out.includes(k)) continue;
        // 边界感知替换：只替换那些前后不是中文字符的独立短语，
        // 避免把长句里的字词拆开翻译导致句子乱掉
        let idx = out.indexOf(k);
        while (idx >= 0) {
            const before = idx > 0 ? out.charCodeAt(idx - 1) : 0;
            const after = idx + k.length < out.length ? out.charCodeAt(idx + k.length) : 0;
            const beforeCJK = before >= 0x4e00 && before <= 0x9fff;
            const afterCJK = after >= 0x4e00 && after <= 0x9fff;
            if (!beforeCJK && !afterCJK) {
                out = out.slice(0, idx) + EN[k] + out.slice(idx + k.length);
                idx = out.indexOf(k, idx + EN[k].length);
            } else {
                idx = out.indexOf(k, idx + 1);
            }
        }
    }
    // 英文界面下统一全角标点
    out = out.replace(/（/g, '(').replace(/）/g, ')').replace(/，/g, ', ').replace(/：/g, ': ');
    return out;
}

/** 判断文本是否包含中文字符 */
function hasCJK(s: string): boolean {
    return /[\u4e00-\u9fff]/.test(s);
}

/** 本地化一个 DOM 子树中的文本节点与常见属性 */
export function localizeNode(node: Node): void {
    if (currentLang() === 'zh') return;
    if (node.nodeType === Node.TEXT_NODE) {
        const txt = node.nodeValue || '';
        if (hasCJK(txt)) {
            const next = t(txt);
            if (next !== txt) node.nodeValue = next;
        }
        return;
    }
    if (node.nodeType !== Node.ELEMENT_NODE) return;
    const el = node as HTMLElement;
    for (const attr of ['title', 'placeholder', 'aria-label']) {
        const v = el.getAttribute(attr);
        if (v && hasCJK(v)) {
            const next = t(v);
            if (next !== v) el.setAttribute(attr, next);
        }
    }
    let child = el.firstChild;
    while (child) {
        const next = child.nextSibling;
        localizeNode(child);
        child = next;
    }
}

let observer: MutationObserver | null = null;

/** 监听整个应用的 DOM 变化并自动本地化 */
export function startLocalizationObserver(rootEl: HTMLElement): void {
    if (observer) observer.disconnect();
    observer = new MutationObserver((records) => {
        for (const rec of records) {
            if (rec.type === 'childList') {
                rec.addedNodes.forEach((n) => localizeNode(n));
            } else if (rec.type === 'characterData' && rec.target.nodeValue) {
                const txt = rec.target.nodeValue;
                if (hasCJK(txt)) {
                    const next = t(txt);
                    if (next !== txt) rec.target.nodeValue = next;
                }
            } else if (rec.type === 'attributes' && rec.target.nodeType === Node.ELEMENT_NODE) {
                const el = rec.target as HTMLElement;
                const attr = rec.attributeName || '';
                if (['title', 'placeholder', 'aria-label'].includes(attr)) {
                    const v = el.getAttribute(attr);
                    if (v && hasCJK(v)) {
                        const next = t(v);
                        if (next !== v) el.setAttribute(attr, next);
                    }
                }
            }
        }
    });
    observer.observe(rootEl, {
        childList: true,
        subtree: true,
        characterData: true,
        attributes: true,
        attributeFilter: ['title', 'placeholder', 'aria-label'],
    });
}

/** 切换语言后重新渲染：返回是否需要整页刷新 */
export function setLangPref(pref: LangPref): void {
    localStorage.setItem(LANG_KEY, pref);
    document.documentElement.lang = currentLang() === 'en' ? 'en' : 'zh-CN';
    // 重新加载界面（保持当前页由调用方处理，这里用简单 reload 最可靠）
    location.reload();
}

export function applyDocumentLang(): void {
    document.documentElement.lang = currentLang() === 'en' ? 'en' : 'zh-CN';
}
