#!/usr/bin/env bash
# 打包 .deb（Debian / Ubuntu / Mint 等）
# 用法：
#   ./packaging/build-deb.sh                       # 自动读取 git tag 作为版本
#   VERSION=1.2.3 ./packaging/build-deb.sh         # 指定版本
#   CLI=build/nettune GUI=gui/build/bin/nettune-gui ./packaging/build-deb.sh
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"

# 默认找构建产物，找不到则退回源码根的 ./nettune
CLI="${CLI:-${ROOT}/build/nettune}"
[ -x "${CLI}" ] || CLI="${ROOT}/nettune"
GUI="${GUI:-${ROOT}/gui/build/bin/nettune-gui}"
OUT_DIR="${OUT_DIR:-${ROOT}/dist}"

if [ ! -x "${CLI}" ]; then
    echo "[错误] 未找到 CLI 可执行文件: ${CLI}" >&2
    echo "请先在项目根目录执行 go build -o build/nettune ." >&2
    exit 1
fi
if [ ! -x "${GUI}" ]; then
    echo "[错误] 未找到 GUI 可执行文件: ${GUI}" >&2
    echo "请先在 gui/ 下执行 wails build -tags webkit2_41" >&2
    exit 1
fi

if [ -z "${VERSION:-}" ]; then
    VERSION="$(git -C "${ROOT}" describe --tags --abbrev=0 2>/dev/null | sed 's/^v//' || true)"
fi
VERSION="${VERSION:-1.0.0}"
ARCH="${ARCH:-amd64}"
# dpkg 版本号不允许有 '-' 前半段带 commit 时截取
VERSION="$(echo "${VERSION}" | sed 's/-.*$//')"

PKG="nettune"
STAGE="$(mktemp -d)"
trap 'rm -rf "${STAGE}"' EXIT
ROOTFS="${STAGE}/root"

mkdir -p "${ROOTFS}/DEBIAN"
mkdir -p "${ROOTFS}/usr/bin"
mkdir -p "${ROOTFS}/usr/lib/nettune"
mkdir -p "${ROOTFS}/usr/share/applications"
mkdir -p "${ROOTFS}/usr/share/icons/hicolor"
mkdir -p "${ROOTFS}/usr/share/polkit-1/actions"
mkdir -p "${ROOTFS}/usr/share/polkit-1/rules.d"
mkdir -p "${ROOTFS}/usr/share/doc/nettune"
mkdir -p "${ROOTFS}/etc/sudoers.d"

# 可执行文件：CLI 放 /usr/bin，GUI 真实二进制放 /usr/lib/nettune，/usr/bin 放包装器
install -m 0755 "${CLI}" "${ROOTFS}/usr/bin/nettune"
install -m 0755 "${GUI}" "${ROOTFS}/usr/lib/nettune/nettune-gui"

cat > "${ROOTFS}/usr/bin/nettune-gui" <<'EOF'
#!/bin/bash
# NetTune GUI 启动器：通过 pkexec 提权（polkit 策略中已配置 allow_gui）
if [ "$EUID" -eq 0 ]; then
    exec /usr/lib/nettune/nettune-gui "$@"
fi
exec pkexec /usr/lib/nettune/nettune-gui "$@"
EOF
chmod 0755 "${ROOTFS}/usr/bin/nettune-gui"

cat > "${ROOTFS}/usr/share/applications/nettune-gui.desktop" <<'EOF'
[Desktop Entry]
Name=NetTune 网络工具
Comment=网络诊断、WiFi 调优与修复工具
Exec=/usr/bin/nettune-gui
Type=Application
Terminal=false
Categories=Network;System;
Icon=nettune
EOF
chmod 0644 "${ROOTFS}/usr/share/applications/nettune-gui.desktop"

cat > "${ROOTFS}/usr/share/polkit-1/actions/com.nettune.gui.policy" <<'EOF'
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE policyconfig PUBLIC
 "-//freedesktop//DTD PolicyKit Policy Configuration 1.0//EN"
 "http://www.freedesktop.org/standards/PolicyKit/1/policyconfig.dtd">
<policyconfig>
  <vendor>nettune</vendor>
  <vendor_url>https://github.com/dcrzsy/nettune</vendor_url>
  <icon_name>nettune</icon_name>
  <action id="com.nettune.gui">
    <description>启动网络工具（需要管理员权限）</description>
    <message>网络工具需要管理员权限才能执行网络重置和 WiFi 连接等操作。</message>
    <defaults>
      <allow_any>auth_admin</allow_any>
      <allow_inactive>auth_admin</allow_inactive>
      <allow_active>yes</allow_active>
    </defaults>
    <annotate key="org.freedesktop.policykit.exec.path">/usr/lib/nettune/nettune-gui</annotate>
    <annotate key="org.freedesktop.policykit.exec.allow_gui">true</annotate>
  </action>
</policyconfig>
EOF
chmod 0644 "${ROOTFS}/usr/share/polkit-1/actions/com.nettune.gui.policy"

cat > "${ROOTFS}/usr/share/polkit-1/rules.d/50-nettune.rules" <<'EOF'
// 由 nettune 软件包安装：允许本机活动用户免密切换为 root 运行 NetTune
polkit.addRule(function(action, subject) {
    if (!subject.local || !subject.active) return polkit.Result.NOT_HANDLED;
    if (action.id == "com.nettune.gui") return polkit.Result.YES;
    if (action.id == "org.freedesktop.policykit.exec") {
        var prog = action.lookup("program");
        if (prog == "/usr/lib/nettune/nettune-gui" || prog == "/usr/bin/nettune") return polkit.Result.YES;
    }
    return polkit.Result.NOT_HANDLED;
});
EOF
chmod 0644 "${ROOTFS}/usr/share/polkit-1/rules.d/50-nettune.rules"

# sudoers：允许管理员组成员免密运行 CLI（等价于安装脚本给安装用户开的规则）
cat > "${ROOTFS}/etc/sudoers.d/nettune" <<'EOF'
# 由 nettune 软件包安装：管理员组用户免密运行 nettune
%sudo ALL=(root) NOPASSWD: /usr/bin/nettune
EOF
chmod 0440 "${ROOTFS}/etc/sudoers.d/nettune"

cp -L "${ROOT}/README.md" "${ROOTFS}/usr/share/doc/nettune/README.md"
chmod 0644 "${ROOTFS}/usr/share/doc/nettune/README.md"
if [ -f "${ROOT}/CHANGELOG.md" ]; then
    cp -L "${ROOT}/CHANGELOG.md" "${ROOTFS}/usr/share/doc/nettune/CHANGELOG.md"
    chmod 0644 "${ROOTFS}/usr/share/doc/nettune/CHANGELOG.md"
fi
if [ -f "${ROOT}/LICENSE" ]; then
    cp -L "${ROOT}/LICENSE" "${ROOTFS}/usr/share/doc/nettune/LICENSE"
    chmod 0644 "${ROOTFS}/usr/share/doc/nettune/LICENSE"
fi
cat > "${ROOTFS}/usr/share/doc/nettune/copyright" <<EOF
Format: https://www.debian.org/doc/packaging-manuals/copyright-format/1.0/
Upstream-Name: nettune
Source: https://github.com/dcrzsy/nettune

Files: *
Copyright: 2026 NetTune contributors
License: MIT
 See /usr/share/doc/nettune/LICENSE for the full text.
EOF
chmod 0644 "${ROOTFS}/usr/share/doc/nettune/copyright"

cat > "${ROOTFS}/DEBIAN/postinst" <<'EOF'
#!/bin/sh
set -e

# 清理旧安装方式（install.sh / 旧名字 nettool）留下的文件，避免 /usr/local/bin 遮蔽 /usr/bin
rm -f /usr/local/bin/nettune /usr/local/bin/nettune-gui /usr/local/bin/nettune-gui.real
rm -f /usr/local/bin/nettool /usr/local/bin/nettool-gui /usr/local/bin/nettool-gui.real
rm -f /usr/share/applications/nettool-gui.desktop
rm -f /usr/share/polkit-1/actions/com.nettool.gui.policy
rm -f /etc/polkit-1/rules.d/50-nettool.rules
rm -f /etc/sudoers.d/nettool
# 用户级残留（之前非 root 安装的用户级桌面项会遮蔽系统菜单，包装器也不走系统策略）
for home in /home/* /root; do
    [ -d "$home" ] || continue
    rm -f "$home/.local/bin/nettune" "$home/.local/bin/nettune-gui" "$home/.local/bin/nettune-gui.real"
    rm -f "$home/.local/share/applications/nettune-gui.desktop"
done

# sudoers 语法校验，不通过则不保留
if [ -f /etc/sudoers.d/nettune ] && command -v visudo >/dev/null 2>&1; then
    visudo -cf /etc/sudoers.d/nettune >/dev/null 2>&1 || rm -f /etc/sudoers.d/nettune
fi

# 刷新 desktop 数据库、图标缓存与 polkit 规则
if command -v update-desktop-database >/dev/null 2>&1; then
    update-desktop-database /usr/share/applications >/dev/null 2>&1 || true
fi
if command -v gtk-update-icon-cache >/dev/null 2>&1; then
    gtk-update-icon-cache -f -t /usr/share/icons/hicolor >/dev/null 2>&1 || true
fi
if command -v systemctl >/dev/null 2>&1; then
    systemctl try-reload-or-restart polkit >/dev/null 2>&1 || true
fi

exit 0
EOF
chmod 0755 "${ROOTFS}/DEBIAN/postinst"

cat > "${ROOTFS}/DEBIAN/postrm" <<'EOF'
#!/bin/sh
set -e
if [ "$1" = "remove" ] || [ "$1" = "purge" ]; then
    if command -v update-desktop-database >/dev/null 2>&1; then
        update-desktop-database /usr/share/applications >/dev/null 2>&1 || true
    fi
    if command -v systemctl >/dev/null 2>&1; then
        systemctl try-reload-or-restart polkit >/dev/null 2>&1 || true
    fi
fi
exit 0
EOF
chmod 0755 "${ROOTFS}/DEBIAN/postrm"

# 图标文件
if [ -d "${ROOT}/packaging/icons" ]; then
    for sz in 512 256 128 64 48 32; do
        src_icon="${ROOT}/packaging/icons/nettune-${sz}.png"
        [ -f "${src_icon}" ] || continue
        dir="${ROOTFS}/usr/share/icons/hicolor/${sz}x${sz}/apps"
        mkdir -p "${dir}"
        cp "${src_icon}" "${dir}/nettune.png"
        chmod 0644 "${dir}/nettune.png"
    done
fi

INSTALLED_SIZE="$(du -sk "${ROOTFS}" | awk '{print $1}')"
cat > "${ROOTFS}/DEBIAN/control" <<EOF
Package: ${PKG}
Version: ${VERSION}
Section: net
Priority: optional
Architecture: ${ARCH}
Installed-Size: ${INSTALLED_SIZE}
Depends: libgtk-3-0 | libgtk-3-0t64, libwebkit2gtk-4.1-0 | libwebkit2gtk-4.0-37, iproute2, iputils-ping, policykit-1 | pkexec
Recommends: network-manager, dnsutils, traceroute, whois, iw, systemd-resolved
Maintainer: dcrzsy <zhaoziqiang@desmart.com.cn>
Homepage: https://github.com/dcrzsy/nettune
Description: NetTune - Linux 网络诊断与调优工具（CLI + GUI）
 网络信息、分层连通诊断、WiFi 信道分析与一键优化、实时网速、
 端口扫描、路由追踪、DNS 查询、Whois、局域网扫描、网络重置等。
 包含命令行工具 nettune 与桌面图形界面 nettune-gui。
EOF
chmod 0644 "${ROOTFS}/DEBIAN/control"

mkdir -p "${OUT_DIR}"
OUT="${OUT_DIR}/${PKG}_${VERSION}_${ARCH}.deb"
dpkg-deb --root-owner-group -Zxz --build "${ROOTFS}" "${OUT}" >/dev/null
echo "已生成: ${OUT}"
