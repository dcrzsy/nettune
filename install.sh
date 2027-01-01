#!/usr/bin/env bash
# 安装 nettune CLI 与 GUI
# 若能以 root 执行，则安装到 /usr/local/bin（推荐，便于 pkexec 提权）
# 否则安装到 ~/.local/bin

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# GUI 工程目录（本目录下的 gui/）
GUI_DIR="${GUI_DIR:-${SCRIPT_DIR}/gui}"
if [ ! -x "${GUI_DIR}/build/bin/nettune-gui" ] && [ -x "${GUI_DIR}/nettune-gui" ]; then
    GUI_BIN="${GUI_DIR}/nettune-gui"
else
    GUI_BIN="${GUI_DIR}/build/bin/nettune-gui"
fi

# 判断是否以 root 运行
if [ "$EUID" -eq 0 ]; then
    INSTALL_DIR="/usr/local/bin"
    DESKTOP_DIR="/usr/share/applications"
    POLICY_DIR="/usr/share/polkit-1/actions"
    SCOPE="system"
else
    INSTALL_DIR="${HOME}/.local/bin"
    DESKTOP_DIR="${HOME}/.local/share/applications"
    POLICY_DIR=""
    SCOPE="user"
fi

REAL_GUI="${INSTALL_DIR}/nettune-gui.real"
WRAPPER="${INSTALL_DIR}/nettune-gui"

# 非 root 安装时，如果系统级已经安装过，就不要再装一份用户级：
# 用户级桌面项会遮蔽系统菜单项，而且它的包装器走的是 pkexec env，匹配不到免密规则。
if [ "$EUID" -ne 0 ] && [ -x "/usr/local/bin/nettune-gui.real" ]; then
    echo "检测到系统级已安装（/usr/local/bin），改用系统级安装："
    echo "  sudo ./install.sh"
    echo "已跳过用户级安装，避免两份程序互相遮蔽。"
    exit 0
fi

echo "==> 安装范围: ${SCOPE}"
echo "==> 安装目录: ${INSTALL_DIR}"

# ---------- 自动安装运行依赖（仅系统安装时；SKIP_DEPS=1 可跳过） ----------
install_deps() {
    [ "${SKIP_DEPS:-0}" = "1" ] && return 0
    [ "$EUID" -eq 0 ] || return 0
    local pm="" pkgs=() missing=()
    for p in apt-get dnf pacman zypper; do command -v "$p" >/dev/null 2>&1 && pm="$p" && break; done
    [ -n "$pm" ] || return 0

    # GUI 运行库
    if ! ldconfig -p 2>/dev/null | grep -q 'libwebkit2gtk-4\.[01]'; then
        case "$pm" in
            apt-get) pkgs+=("libwebkit2gtk-4.1-0") ;;
            dnf) pkgs+=("webkit2gtk4.1") ;;
            pacman) pkgs+=("webkit2gtk-4.1") ;;
            zypper) pkgs+=("libwebkit2gtk-4_1-0") ;;
        esac
    fi
    if ! ldconfig -p 2>/dev/null | grep -q 'libgtk-3\.so'; then
        case "$pm" in
            apt-get) pkgs+=("libgtk-3-0") ;;
            dnf) pkgs+=("gtk3") ;;
            pacman) pkgs+=("gtk3") ;;
            zypper) pkgs+=("libgtk-3-0") ;;
        esac
    fi
    # 常用命令行工具（含 /usr/sbin 等不在普通用户 PATH 里的位置）
    for bin in pkexec nmcli ip ping iw dig traceroute whois; do
        if command -v "$bin" >/dev/null 2>&1 || [ -x "/usr/sbin/$bin" ] || [ -x "/sbin/$bin" ]; then
            continue
        fi
        missing+=("$bin")
    done
    if [ ${#missing[@]} -gt 0 ]; then
        for bin in "${missing[@]}"; do
            case "$pm:$bin" in
                apt-get:pkexec) pkgs+=("policykit-1") ;;
                *:pkexec) pkgs+=("polkit") ;;
                apt-get:nmcli) pkgs+=("network-manager") ;;
                dnf:nmcli|zypper:nmcli) pkgs+=("NetworkManager") ;;
                pacman:nmcli) pkgs+=("networkmanager") ;;
                apt-get:ip|pacman:ip|zypper:ip) pkgs+=("iproute2") ;;
                dnf:ip) pkgs+=("iproute") ;;
                apt-get:ping) pkgs+=("iputils-ping") ;;
                *:ping) pkgs+=("iputils") ;;
                *:iw) pkgs+=("iw") ;;
                apt-get:dig) pkgs+=("dnsutils") ;;
                dnf:dig|zypper:dig) pkgs+=("bind-utils") ;;
                pacman:dig) pkgs+=("bind") ;;
                *:traceroute) pkgs+=("traceroute") ;;
                *:whois) pkgs+=("whois") ;;
            esac
        done
    fi
    # 去重
    local uniq=()
    for x in "${pkgs[@]:-}"; do
        [ -n "$x" ] || continue
        case " ${uniq[*]:-} " in *" $x "*) ;; *) uniq+=("$x") ;; esac
    done
    [ ${#uniq[@]} -gt 0 ] || return 0

    echo "==> 检测到缺少运行依赖，正在自动安装: ${uniq[*]}"
    local rc=0
    case "$pm" in
        apt-get)
            apt-get update -qq >/dev/null 2>&1 || true
            DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends "${uniq[@]}" || rc=$?
            ;;
        dnf) dnf install -y "${uniq[@]}" || rc=$? ;;
        pacman) pacman -S --noconfirm --needed "${uniq[@]}" || rc=$? ;;
        zypper) zypper --non-interactive install "${uniq[@]}" || rc=$? ;;
    esac
    if [ "$rc" -ne 0 ]; then
        echo "[警告] 部分依赖安装失败（退出码 ${rc}），可稍后手动安装：${uniq[*]}"
    else
        echo "==> 依赖安装完成"
    fi
}
install_deps

mkdir -p "${INSTALL_DIR}"

# CLI
cp "${SCRIPT_DIR}/nettune" "${INSTALL_DIR}/nettune.new"
chmod +x "${INSTALL_DIR}/nettune.new"
mv -f "${INSTALL_DIR}/nettune.new" "${INSTALL_DIR}/nettune"

# GUI 真实二进制（先写临时文件再原子替换，避免程序正在运行时 cp 报「文本文件忙」）
if [ ! -f "${GUI_BIN}" ]; then
    echo "[错误] 未找到 GUI 可执行文件: ${GUI_BIN}"
    echo "请在 ${GUI_DIR} 下执行 wails build -tags webkit2_41，或设置 GUI_DIR 指定目录。"
    exit 1
fi
cp "${GUI_BIN}" "${REAL_GUI}.new"
chmod +x "${REAL_GUI}.new"
mv -f "${REAL_GUI}.new" "${REAL_GUI}"

# GUI 包装器：非 root 时通过 pkexec 提权
# 系统安装：策略里已配 allow_gui + 免密规则，直接 pkexec 真实 GUI
# 用户安装：没有系统级 polkit 规则，只能靠 pkexec env 透传显示变量
if [ "$EUID" -eq 0 ]; then
cat > "${WRAPPER}" <<EOF
#!/bin/bash
if [ "\$EUID" -eq 0 ]; then
    exec "${REAL_GUI}" "\$@"
else
    exec pkexec "${REAL_GUI}" "\$@"
fi
EOF
else
cat > "${WRAPPER}" <<EOF
#!/bin/bash
if [ "\$EUID" -eq 0 ]; then
    exec "${REAL_GUI}" "\$@"
else
    exec pkexec env DISPLAY="\${DISPLAY:-:0}" XAUTHORITY="\${XAUTHORITY:-\$HOME/.Xauthority}" "${REAL_GUI}" "\$@"
fi
EOF
fi
chmod +x "${WRAPPER}"

# system 安装时，清理/修正用户级残留（之前非 root 安装留下的桌面项会优先于系统项，
# 且它的包装器走 pkexec env 不会命中 polkit 免密规则，导致从菜单启动仍要密码）
if [ "$EUID" -eq 0 ] && [ -n "${SUDO_USER:-}" ] && [ "${SUDO_USER}" != "root" ]; then
    SUDO_HOME=$(getent passwd "${SUDO_USER}" | cut -d: -f6)
    if [ -n "${SUDO_HOME}" ]; then
        USER_WRAPPER="${SUDO_HOME}/.local/bin/nettune-gui"
        USER_REAL_GUI="${SUDO_HOME}/.local/bin/nettune-gui.real"
        USER_DESKTOP="${SUDO_HOME}/.local/share/applications/nettune-gui.desktop"
        if [ -f "${USER_WRAPPER}" ]; then
            cat > "${USER_WRAPPER}" <<EOF
#!/bin/bash
if [ "\$EUID" -eq 0 ]; then
    exec "${USER_REAL_GUI}" "\$@"
else
    exec pkexec "${USER_REAL_GUI}" "\$@"
fi
EOF
            chmod +x "${USER_WRAPPER}"
            chown "${SUDO_USER}:${SUDO_USER}" "${USER_WRAPPER}" 2>/dev/null || true
        fi
        # 用户级桌面项会遮蔽系统菜单项，删掉它让菜单统一走系统包装器
        if [ -f "${USER_DESKTOP}" ]; then
            rm -f "${USER_DESKTOP}"
        fi
    fi
fi

# 清理旧名字 nettool 的安装残留（改名后避免菜单里出现两个同名程序）
if [ "$EUID" -eq 0 ]; then
    rm -f /usr/local/bin/nettool /usr/local/bin/nettool-gui /usr/local/bin/nettool-gui.real
    rm -f /usr/share/applications/nettool-gui.desktop
    rm -f /usr/share/polkit-1/actions/com.nettool.gui.policy
    rm -f /etc/polkit-1/rules.d/50-nettool.rules
    rm -f /etc/sudoers.d/nettool
fi

# 图标（安装到 hicolor 主题）
ICON_FOUND=""
if [ -d "${SCRIPT_DIR}/packaging/icons" ]; then
    for sz in 512 256 128 64 48 32; do
        src_icon="${SCRIPT_DIR}/packaging/icons/nettune-${sz}.png"
        [ -f "${src_icon}" ] || continue
        if [ "$EUID" -eq 0 ]; then
            dir="/usr/share/icons/hicolor/${sz}x${sz}/apps"
        else
            dir="${HOME}/.local/share/icons/hicolor/${sz}x${sz}/apps"
        fi
        mkdir -p "${dir}"
        cp "${src_icon}" "${dir}/nettune.png"
        ICON_FOUND="${dir}/nettune.png"
    done
fi
if [ -n "${ICON_FOUND}" ] && command -v gtk-update-icon-cache >/dev/null 2>&1; then
    if [ "$EUID" -eq 0 ]; then
        gtk-update-icon-cache -f -t /usr/share/icons/hicolor >/dev/null 2>&1 || true
    else
        gtk-update-icon-cache -f -t "${HOME}/.local/share/icons/hicolor" >/dev/null 2>&1 || true
    fi
fi

# 桌面启动项
mkdir -p "${DESKTOP_DIR}"
cat > "${DESKTOP_DIR}/nettune-gui.desktop" <<EOF
[Desktop Entry]
Name=NetTune 网络工具
Comment=网络诊断、WiFi 调优与修复工具
Exec=${WRAPPER}
Type=Application
Terminal=false
Categories=Network;System;
Icon=nettune
EOF

# PolicyKit 策略（仅 system 安装）
if [ -n "${POLICY_DIR}" ]; then
    mkdir -p "${POLICY_DIR}"
    cat > "${POLICY_DIR}/com.nettune.gui.policy" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE policyconfig PUBLIC
 "-//freedesktop//DTD PolicyKit Policy Configuration 1.0//EN"
 "http://www.freedesktop.org/standards/PolicyKit/1/policyconfig.dtd">
<policyconfig>
  <vendor>nettune</vendor>
  <vendor_url>https://github.com/</vendor_url>
  <icon_name>nettune</icon_name>
  <action id="com.nettune.gui">
    <description>启动网络工具（需要管理员权限）</description>
    <message>网络工具需要管理员权限才能执行网络重置和 WiFi 连接等操作。</message>
    <defaults>
      <allow_any>auth_admin</allow_any>
      <allow_inactive>auth_admin</allow_inactive>
      <allow_active>yes</allow_active>
    </defaults>
    <annotate key="org.freedesktop.policykit.exec.path">${REAL_GUI}</annotate>
    <annotate key="org.freedesktop.policykit.exec.allow_gui">true</annotate>
  </action>
</policyconfig>
EOF
fi

# PolicyKit 免密规则（仅 system 安装）：
# 本机活动会话用户启动/使用 nettune 时不再询问密码（安装时已输过一次）
if [ -n "${POLICY_DIR}" ]; then
    RULES_DIR="/etc/polkit-1/rules.d"
    mkdir -p "${RULES_DIR}"
    USER_REAL_GUI=""
    USER_BIN=""
    if [ -n "${SUDO_USER:-}" ] && [ "${SUDO_USER}" != "root" ]; then
        SUDO_HOME=$(getent passwd "${SUDO_USER}" | cut -d: -f6)
        if [ -n "${SUDO_HOME}" ]; then
            USER_BIN="${SUDO_HOME}/.local/bin"
            USER_REAL_GUI="${USER_BIN}/nettune-gui.real"
        fi
    fi
    cat > "${RULES_DIR}/50-nettune.rules" <<EOF
// 由 nettune install.sh 生成：允许本机活动用户免密切换为 root 运行 nettune
polkit.addRule(function(action, subject) {
    if (!subject.local || !subject.active) return polkit.Result.NOT_HANDLED;
    if (action.id == "com.nettune.gui") return polkit.Result.YES;
    if (action.id == "org.freedesktop.policykit.exec") {
        var prog = action.lookup("program");
        if (prog == "${REAL_GUI}" || prog == "${INSTALL_DIR}/nettune") return polkit.Result.YES;
        if (prog == "${USER_REAL_GUI}" || prog == "${USER_BIN}/nettune") return polkit.Result.YES;
    }
    return polkit.Result.NOT_HANDLED;
});
EOF
    systemctl try-reload-or-restart polkit 2>/dev/null || true
fi

# sudoers：允许安装时使用的用户免密运行 nettune CLI（仅 system 安装）
if [ "$EUID" -eq 0 ] && [ -n "${SUDO_USER:-}" ] && [ "${SUDO_USER}" != "root" ]; then
    if [ -d /etc/sudoers.d ]; then
        tmp_sudo=$(mktemp)
        echo "${SUDO_USER} ALL=(root) NOPASSWD: ${INSTALL_DIR}/nettune" > "${tmp_sudo}"
        chmod 440 "${tmp_sudo}"
        if visudo -cf "${tmp_sudo}" >/dev/null 2>&1; then
            mv -f "${tmp_sudo}" /etc/sudoers.d/nettune
        else
            rm -f "${tmp_sudo}" /etc/sudoers.d/nettune 2>/dev/null || true
            echo "[警告] sudoers 规则校验失败，已跳过"
        fi
    fi
fi

# 更新桌面数据库
if command -v update-desktop-database >/dev/null 2>&1; then
    update-desktop-database "${DESKTOP_DIR}" 2>/dev/null || true
fi

echo ""
echo "安装完成。"
echo ""
if [ "$EUID" -ne 0 ]; then
    echo "请确保 ${INSTALL_DIR} 在你的 PATH 中："
    echo "  export PATH=\"\${HOME}/.local/bin:\${PATH}\""
    echo ""
fi
echo "现在 GUI 启动与运行不再需要反复输入管理员密码："
echo "  nettune-gui"
echo ""
echo "CLI 可直接使用，重置类操作可免密 sudo："
echo "  nettune info"
echo "  sudo nettune reset --apply"
