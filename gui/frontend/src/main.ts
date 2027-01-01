import './style.css';
import './app.css';
import { applyDocumentLang, langPref, localizeNode, setLangPref, setSystemLang, startLocalizationObserver, type LangPref } from './i18n';

import {
    IsRoot,
    RelaunchAsRoot,
    GetVersion,
    VersionInfoJSON,
    CheckUpdateJSON,
    ApplyUpdateJSON,
    RestartApp,
    CheckDepsJSON,
    InstallDepsJSON,
    GetSystemLang,
    GetNetworkInfoJSON,
    RunCheckJSON,
    GetPublicIPDetailJSON,
    RunSpeedTestJSON,
    RunPortScanJSON,
    DiagnoseTargetJSON,
    TracerouteJSON,
    DNSQueryJSON,
    WhoisJSON,
    LanScanJSON,
    IfaceStatsJSON,
    GetWiFiPasswordJSON,
    GetAllWiFiPasswordsJSON,
    GetWiFiListJSON,
    GetWiFiCurrentJSON,
    GetWiFiScanJSON,
    ConnectWiFi,
    DisconnectWiFi,
    WiFiChannelAnalysisJSON,
    WiFiAutoOptimizeJSON,
    WiFiAutoOptimizePreviewJSON,
    GetWiFiPrioritiesJSON,
    SetWiFiPriorityJSON,
    SetWiFiAutoConnectJSON,
    RouterSetChannelJSON,
    WiFiLockBSSIDJSON,
    RouterInfoJSON,
    OpenURL,
    RunLocalPortsJSON,
    RunReset,
    FlushDNS,
    RenewDHCP,
    RestartNetworkManager,
    ResetInterface,
} from '../wailsjs/go/main/App';

/* ============================================================
   图标：24 网格 / 1.5 描边 / 圆头，只用 14 与 16 两档
   ============================================================ */
const svg = (d: string, cls = 'ico') => `<svg class="${cls}" viewBox="0 0 24 24">${d}</svg>`;

const IC = {
    navInfo: '<rect x="3" y="4" width="18" height="6" rx="1.5"/><rect x="3" y="14" width="18" height="6" rx="1.5"/>',
    navCheck: '<path d="M12 3l7 4v5c0 4.4-3 7.7-7 9-4-1.3-7-4.6-7-9V7z"/><path d="M9.5 12l1.8 1.8 3.6-3.6"/>',
    navWifi: '<path d="M4 9a12 12 0 0 1 16 0"/><path d="M7.5 12.5a7.5 7.5 0 0 1 9 0"/><circle cx="12" cy="17.5" r="1.2"/>',
    navTools: '<path d="M14.7 6.3a4 4 0 0 1 5 5L9 22l-5 1 1-5z"/>',
    navReset: '<path d="M20 12a8 8 0 1 1-2.3-5.6"/><path d="M20 4v4h-4"/>',
    globe: '<circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3a15 15 0 0 1 0 18 15 15 0 0 1 0-18z"/>',
    brand: '<defs><linearGradient id="ntg" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#6872E8"/><stop offset="1" stop-color="#2480A8"/></linearGradient></defs><rect x="1.5" y="1.5" width="21" height="21" rx="5.2" fill="url(#ntg)"/><rect x="4" y="4" width="16" height="16" rx="3.4" fill="#10131C" fill-opacity=".62"/><path d="M5.6 13.4h2.3l1.3-3.1 1.9 6.1 1.9-6.9 1.4 3.9h2.9" fill="none" stroke="#fff" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"/><circle cx="18.1" cy="18.1" r="1.25" fill="#8FF0C4"/>',
    search: '<circle cx="11" cy="11" r="7"/><path d="M20 20l-4-4"/>',
    sun: '<circle cx="12" cy="12" r="4"/><path d="M12 3v2M12 19v2M3 12h2M19 12h2M5.6 5.6l1.4 1.4M17 17l1.4 1.4M18.4 5.6L17 7M7 17l-1.4 1.4"/>',
    moon: '<path d="M20.5 14.6A8.6 8.6 0 1 1 9.4 3.5a7 7 0 0 0 11.1 11.1z"/>',
    auto: '<circle cx="12" cy="12" r="9"/><path d="M12 3a9 9 0 0 1 0 18z" fill="currentColor" stroke="none"/>',
    alert: '<path d="M12 4l9 16H3z"/><path d="M12 10v4M12 17.5v.2"/>',
    chev: '<path d="M6 9.5l6 6 6-6"/>',
    empty: '<circle cx="12" cy="12" r="9"/><path d="M8 12h8"/>',
};

/* ============================================================
   状态
   ============================================================ */
let root = false;

const NAV_LABEL: Record<string, string> = {
    info: '网络信息',
    check: '连通诊断',
    wifi: 'WiFi',
    tools: '小工具',
    reset: '网络重置',
};

/* ============================================================
   工具函数
   ============================================================ */
function escapeHtml(text: string): string {
    return String(text)
        .replace(/&/g, '&amp;')
        .replace(/</g, '&lt;')
        .replace(/>/g, '&gt;');
}

const $ = <T extends HTMLElement = HTMLElement>(sel: string) =>
    document.querySelector(sel) as T;

/** 轻提示：右下角滑入，自动消失 */
function toast(msg: string, kind: 'ok' | 'err' | 'info' = 'info') {
    let host = document.getElementById('toast-host');
    if (!host) {
        host = document.createElement('div');
        host.id = 'toast-host';
        (document.getElementById('app') || document.body).appendChild(host);
    }
    const el = document.createElement('div');
    el.className = `toast toast-${kind}`;
    el.textContent = msg;
    host.appendChild(el);
    requestAnimationFrame(() => el.classList.add('show'));
    setTimeout(() => {
        el.classList.remove('show');
        setTimeout(() => el.remove(), 220);
    }, 2600);
}

/** 顶栏进度条：异步操作进行中显示细进度条（不阻塞操作） */
let progressCount = 0;
let progressTimer: number | null = null;
function progressStart() {
    progressCount++;
    const el = document.getElementById('top-progress');
    if (!el) return;
    el.classList.add('active');
    el.style.setProperty('--p', '0%');
    clearInterval(progressTimer as any);
    let w = 0;
    progressTimer = window.setInterval(() => {
        // 缓动逼近 90%，等待真正完成
        w += Math.max(0.6, (90 - w) * 0.12);
        if (w > 90) w = 90;
        el.style.setProperty('--p', w.toFixed(1) + '%');
    }, 120);
}
function progressDone() {
    progressCount = Math.max(0, progressCount - 1);
    if (progressCount > 0) return;
    const el = document.getElementById('top-progress');
    if (!el) return;
    clearInterval(progressTimer as any);
    el.style.setProperty('--p', '100%');
    setTimeout(() => {
        el.classList.remove('active');
        el.style.setProperty('--p', '0%');
    }, 180);
}

/** 简单的数字滚动动画（仅用于实时数值展示） */
function animateNumber(el: HTMLElement, to: number, digits = 1, unit = '') {
    const from = Number(el.dataset.val || '0');
    const start = performance.now();
    const dur = 320;
    const tick = (now: number) => {
        const p = Math.min(1, (now - start) / dur);
        const v = from + (to - from) * p;
        el.textContent = `${v.toFixed(digits)}${unit}`;
        if (p < 1) requestAnimationFrame(tick);
        else {
            el.dataset.val = String(to);
            el.textContent = `${to.toFixed(digits)}${unit}`;
        }
    };
    requestAnimationFrame(tick);
}

function nowStamp(): string {
    const d = new Date();
    const p = (n: number) => String(n).padStart(2, '0');
    return `${p(d.getHours())}:${p(d.getMinutes())}:${p(d.getSeconds())}`;
}

/** 页头：标题 + 数据时效 + 操作按钮 */
function pageHead(title: string, actions = ''): string {
    return `
        <div class="page-head">
            <h1>${title}</h1>
            <span class="stamp" id="stamp"><i></i>${nowStamp()}</span>
            <span class="head-actions" id="actions">${actions}</span>
        </div>`;
}

/** 骨架行：匹配真实列宽，不是整屏遮罩 */
function skeletonRows(n = 4): string {
    return `<div class="rows">
        ${Array.from({ length: n }).map(() => `
            <div class="sk-row">
                <span class="skel" style="width:72%"></span>
                <span class="skel" style="width:60%"></span>
                <span class="skel" style="width:80%"></span>
                <span class="skel" style="width:52%;margin-left:auto"></span>
            </div>`).join('')}
    </div>`;
}

function blank(title: string, detail: string, actionLabel = ''): string {
    return `<div class="empty">
        ${svg(IC.empty)}
        <b>${escapeHtml(title)}</b>
        <p>${escapeHtml(detail)}</p>
        ${actionLabel ? `<button class="btn" style="margin-top:13px" data-blank-action>${actionLabel}</button>` : ''}
    </div>`;
}

function errorBox(title: string, detail = ''): string {
    return `<div class="error-box">${svg(IC.alert, 'ico ico-14')}
        <div><b>${escapeHtml(title)}</b>${detail ? ` — ${escapeHtml(detail)}` : ''}</div>
    </div>`;
}

/** 给异步按钮上一把锁，并在结果区显示骨架 */
async function runAction(
    btn: HTMLButtonElement | null,
    resultEl: HTMLElement | null,
    fn: () => Promise<void>,
    opts: { skeleton?: boolean } = {},
) {
    if (btn) btn.disabled = true;
    progressStart();
    const showSkeleton = opts.skeleton !== false && resultEl;
    if (showSkeleton) resultEl!.innerHTML = skeletonRows();
    try {
        await fn();
    } catch (err) {
        if (resultEl) resultEl.innerHTML = errorBox('操作失败', String(err));
        else alert('操作失败: ' + String(err));
    } finally {
        if (btn) btn.disabled = false;
        progressDone();
    }
}

/* ============================================================
   外观主题：浅色 / 深色 / 跟随系统
   ============================================================ */
type ThemePref = 'light' | 'dark' | 'system';
const THEME_LABEL: Record<ThemePref, string> = { light: '浅色', dark: '深色', system: '跟随系统' };
let themePref: ThemePref = 'system';

function systemPrefersDark(): boolean {
    return matchMedia('(prefers-color-scheme: dark)').matches;
}

function applyTheme(pref: ThemePref) {
    themePref = pref;
    const resolved = pref === 'system' ? (systemPrefersDark() ? 'dark' : 'light') : pref;
    document.documentElement.dataset.theme = resolved;
    document.documentElement.dataset.themePref = pref;
    localStorage.setItem('nettune-theme', pref);
    const label = document.getElementById('theme-label');
    if (label) label.textContent = THEME_LABEL[pref];
    const btn = document.getElementById('theme');
    if (btn) btn.title = `外观：${THEME_LABEL[pref]}（点击切换）`;
}

function initTheme() {
    const saved = localStorage.getItem('nettune-theme') || localStorage.getItem('nettool-theme');
    const pref: ThemePref = saved === 'light' || saved === 'dark' || saved === 'system'
        ? saved
        : (saved ? (saved === 'dark' ? 'dark' : 'light') : 'system');
    applyTheme(pref);
    // 跟随系统时，系统深浅色变化自动切换
    const mq = matchMedia('(prefers-color-scheme: dark)');
    const onChange = () => {
        if (themePref === 'system') applyTheme('system');
    };
    if (mq.addEventListener) mq.addEventListener('change', onChange);
    else if ((mq as any).addListener) (mq as any).addListener(onChange);
}

/* ============================================================
   运行依赖检查与自动安装（减少用户手工装包的麻烦）
   ============================================================ */
let depsReport: any = null;

function missingRequired(report: any): any[] {
    const all: any[] = Array.isArray(report?.all) ? report.all : [];
    return all.filter((d) => d.missing && d.required);
}
function missingOptional(report: any): any[] {
    const all: any[] = Array.isArray(report?.all) ? report.all : [];
    return all.filter((d) => d.missing && !d.required);
}

async function initDepsCheck() {
    try {
        depsReport = JSON.parse(await CheckDepsJSON());
    } catch { return; }
    const missReq = missingRequired(depsReport);
    if (!missReq.length) return;
    let isRoot = root;
    try { isRoot = await IsRoot(); } catch { /* ignore */ }
    if (isRoot) {
        // GUI 以管理员运行：后台自动安装必需依赖，无需用户操作
        await installDepsNow(false, true);
    } else {
        showDepsBanner(missReq);
    }
}

/** 顶部横幅：提示缺少依赖，一键安装（非 root 场景） */
function showDepsBanner(miss: any[]) {
    if (document.getElementById('deps-banner')) return;
    const bar = document.createElement('div');
    bar.id = 'deps-banner';
    bar.className = 'restart-bar deps-banner';
    bar.innerHTML = `
        <span>缺少 ${miss.length} 项运行依赖：${escapeHtml(miss.map((m) => m.name).join('、'))}</span>
        <button class="btn btn-sm btn-solid" id="deps-install-btn">一键安装</button>`;
    const host = document.getElementById('app') || document.body;
    host.appendChild(bar);
    requestAnimationFrame(() => bar.classList.add('show'));
    bar.querySelector('#deps-install-btn')!.addEventListener('click', () => {
        // 普通用户无法直接装包：引导以管理员身份重开，或命令行安装
        const m = openModal('安装缺失的运行依赖', `
            <div class="modal-form">
                <div class="next-hint" style="margin:0;color:var(--fg-2)">
                    当前以普通用户运行，安装系统依赖需要管理员权限。可以：
                </div>
                <ol class="next-list" style="margin:0 0 4px 18px">
                    <li>点击下方「以管理员身份重新打开」（会请求一次系统认证），之后启动时会自动装好缺失依赖；</li>
                    <li>或在终端执行：<code>sudo nettune deps --apply</code>（安装必需依赖），<code>sudo nettune deps --apply --all</code> 连同可选工具一起装。</li>
                </ol>
                <div class="modal-actions" style="padding:8px 0 0;border:0">
                    <button class="btn btn-solid" id="deps-elevate">以管理员身份重新打开</button>
                    <button class="btn" data-close>取消</button>
                </div>
            </div>`);
        m.body.querySelector('#deps-elevate')!.addEventListener('click', async () => {
            const err = await RelaunchAsRoot();
            if (err) toast(err, 'err');
            else m.close();
        });
        m.body.querySelector('[data-close]')!.addEventListener('click', m.close);
    });
}

/** 安装缺失依赖；silent=true 时只提示结果（用于启动自动安装） */
async function installDepsNow(includeOptional: boolean, silent: boolean) {
    progressStart();
    let res: any;
    try {
        if (!silent) toast('正在安装缺失依赖，请稍候…', 'info');
        res = JSON.parse(await InstallDepsJSON(includeOptional));
    } catch (err) {
        res = { ok: false, message: String(err) };
    } finally {
        progressDone();
    }
    try { depsReport = JSON.parse(await CheckDepsJSON()); } catch { /* ignore */ }
    if (res?.ok) {
        if (silent) {
            const miss = missingOptional(depsReport || {});
            toast(res.message || '依赖已自动安装完成', 'ok');
            // 可选依赖缺失时给个轻量提示，不阻塞
            if (miss.length) {
                showOptionalDepsTip(miss);
            }
        } else {
            toast(res.message || '依赖已安装完成', 'ok');
        }
    } else {
        toast(`依赖安装失败：${res?.message || '未知错误'}`, 'err');
    }
    return res;
}

/** 可选依赖缺失的提示条（不强制安装） */
function showOptionalDepsTip(miss: any[]) {
    if (document.getElementById('deps-opt-tip')) return;
    const bar = document.createElement('div');
    bar.id = 'deps-opt-tip';
    bar.className = 'restart-bar deps-banner';
    bar.innerHTML = `
        <span>可选工具未安装：${escapeHtml(miss.map((m) => m.name).join('、'))}（不装也能用，装后对应功能更完整）</span>
        <button class="btn btn-sm" id="deps-opt-install">安装</button>
        <button class="btn btn-sm" id="deps-opt-later">忽略</button>`;
    const host = document.getElementById('app') || document.body;
    host.appendChild(bar);
    requestAnimationFrame(() => bar.classList.add('show'));
    bar.querySelector('#deps-opt-install')!.addEventListener('click', async () => {
        bar.remove();
        await installDepsNow(true, true);
    });
    bar.querySelector('#deps-opt-later')!.addEventListener('click', () => bar.remove());
}

/** 关于与更新弹窗中的运行依赖区块 */
function depsSectionHtml(report: any): string {
    const all: any[] = Array.isArray(report?.all) ? report.all : [];
    if (!all.length) return '';
    const missReq = missingRequired(report);
    const missOpt = missingOptional(report);
    return `
        <div class="upd-section">
            <div class="upd-section-title">
                运行依赖
                ${missReq.length ? '<span class="pill pill-bad">缺少必需依赖</span>' : '<span class="pill pill-ok">必需依赖完整</span>'}
                ${missOpt.length ? `<span class="pill pill-off">可选缺少 ${missOpt.length}</span>` : ''}
            </div>
            <div class="deps-list">
                ${all.map((d) => `
                    <div class="deps-item ${d.missing ? (d.required ? 'is-miss-req' : 'is-miss-opt') : 'is-ok'}">
                        <span class="deps-dot"></span>
                        <span class="deps-name">${escapeHtml(d.name)}</span>
                        <span class="deps-desc">${escapeHtml(d.desc || '')}</span>
                        <span class="deps-state">${d.missing ? (d.required ? '缺失' : '未安装（可选）') : '已安装'}</span>
                    </div>`).join('')}
            </div>
            ${(missReq.length || missOpt.length) ? `
            <div class="upd-actions">
                ${missReq.length ? `<button class="btn btn-solid btn-sm" id="upd-deps-req">一键安装缺失依赖${missReq.length > 1 ? `（${missReq.length} 项）` : ''}</button>` : ''}
                ${missOpt.length ? `<button class="btn btn-sm" id="upd-deps-opt">安装可选工具</button>` : ''}
            </div>` : ''}
        </div>`;
}

/* ============================================================
   版本、更新日志与新版本检测 / 自动更新
   ============================================================ */
const UPDATE_SKIP_KEY = 'nettune-skip-version';
let updateInfo: any = null;

function autoUpdateEnabled(): boolean {
    return localStorage.getItem('nettune-autoupdate') !== '0';
}
function setAutoUpdateEnabled(on: boolean) {
    localStorage.setItem('nettune-autoupdate', on ? '1' : '0');
}
function installModeLabel(mode: string): string {
    switch (mode) {
        case 'deb': return 'deb 安装包';
        case 'user': return '用户级安装（~/.local/bin）';
        default: return '系统安装（/usr/local/bin）';
    }
}

async function initVersionAndUpdate() {
    try {
        const v = await GetVersion();
        const el = document.getElementById('ws-ver');
        if (el) el.textContent = v === 'dev' ? 'dev' : `v${v}`;
    } catch { /* ignore */ }
    // 启动后稍等再后台检查更新，不阻塞首屏
    setTimeout(() => { void autoCheckUpdate(); }, 900);
}

/** 启动时自动检查新版本，开启自动更新则后台安装 */
async function autoCheckUpdate() {
    try {
        const info = JSON.parse(await CheckUpdateJSON());
        updateInfo = info;
        markUpdateBadge();
        if (!info || !info.hasUpdate) return;
        if (localStorage.getItem(UPDATE_SKIP_KEY) === info.latest) return;
        if (autoUpdateEnabled()) {
            toast(`发现新版本 v${info.latest}，正在自动更新…`, 'info');
            await applyUpdate(true);
        } else {
            toast(`发现新版本 v${info.latest}，点击侧栏版本号查看更新`, 'info');
        }
    } catch { /* 检查失败不影响使用 */ }
}

function markUpdateBadge() {
    const el = document.getElementById('ws-ver');
    if (el) el.classList.toggle('has-update', !!updateInfo?.hasUpdate);
}

function formatReleaseNotes(md: string): string {
    const lines = String(md || '').split('\n');
    let html = '';
    for (const raw of lines) {
        const t = raw.trim();
        if (!t) continue;
        if (t.startsWith('### ')) {
            html += `<div class="rel-h">${escapeHtml(t.slice(4))}</div>`;
        } else if (t.startsWith('## ')) {
            html += `<div class="rel-h">${escapeHtml(t.slice(3))}</div>`;
        } else if (t.startsWith('- ') || t.startsWith('* ')) {
            html += `<div class="rel-item">${escapeHtml(t.slice(2))}</div>`;
        } else {
            html += `<div class="rel-item">${escapeHtml(t)}</div>`;
        }
    }
    return html;
}

async function applyUpdate(silent = false) {
    progressStart();
    let res: any;
    try {
        res = JSON.parse(await ApplyUpdateJSON());
    } catch (err) {
        res = { ok: false, message: String(err) };
    } finally {
        progressDone();
    }
    if (res?.ok) {
        markUpdateBadge();
        const el = document.getElementById('ws-ver');
        if (el) el.classList.remove('has-update');
        if (silent) {
            toast(`已更新到 v${res.to}，重新启动后生效`, 'ok');
            showRestartBar();
        } else {
            openUpdateModal(res);
        }
        return res;
    }
    if (silent) {
        toast(`自动更新失败：${res?.message || '未知错误'}`, 'err');
    } else {
        openUpdateModal(null, res?.message || '更新失败');
    }
    return res;
}

/** 提示条：「重启生效」 */
function showRestartBar() {
    if (document.getElementById('restart-bar')) return;
    const bar = document.createElement('div');
    bar.id = 'restart-bar';
    bar.className = 'restart-bar';
    bar.innerHTML = `
        <span>新版本已安装，重启后生效</span>
        <button class="btn btn-sm btn-solid" id="restart-now">立即重启</button>
        <button class="btn btn-sm" id="restart-later">稍后</button>`;
    const host = document.getElementById('app') || document.body;
    host.appendChild(bar);
    bar.querySelector('#restart-now')!.addEventListener('click', () => { void restartApp(); });
    bar.querySelector('#restart-later')!.addEventListener('click', () => bar.remove());
    requestAnimationFrame(() => bar.classList.add('show'));
}

async function restartApp() {
    try {
        const err = await RestartApp();
        if (err) toast(err, 'err');
    } catch (e) {
        toast('重启失败: ' + String(e), 'err');
    }
}

async function openUpdateModal(updateResult: any = null, errorMsg = '') {
    const m = openModal('关于与更新', `<div class="modal-state"><span class="spinner"></span><div><b>正在获取版本信息…</b><span>检查最新版本与更新日志</span></div></div>`);
    let vinfo: any = { version: 'dev', installMode: 'system', changelog: [] };
    let info: any = updateInfo;
    try {
        vinfo = JSON.parse(await VersionInfoJSON());
        info = JSON.parse(await CheckUpdateJSON());
        updateInfo = info;
        markUpdateBadge();
    } catch { /* ignore */ }
    try { depsReport = JSON.parse(await CheckDepsJSON()); } catch { /* ignore */ }
    const cur = vinfo.version === 'dev' ? 'dev' : 'v' + vinfo.version;
    const latest = info?.latest ? 'v' + info.latest : '—';
    const hasUpdate = !!info?.hasUpdate;
    const history: any[] = Array.isArray(vinfo.changelog) ? vinfo.changelog : [];

    let statusHtml = '';
    if (updateResult?.ok) {
        statusHtml = `<span class="pill pill-ok">已更新到 v${escapeHtml(updateResult.to || info?.latest || '')}</span>`;
    } else if (info?.error && !info?.latest) {
        statusHtml = `<span class="pill pill-off">检查失败</span><span class="dim">${escapeHtml(info.error)}</span>`;
    } else if (hasUpdate) {
        statusHtml = `<span class="pill pill-bad">发现新版本 ${escapeHtml(latest)}</span>`;
    } else {
        statusHtml = `<span class="pill pill-ok">已是最新版本</span>`;
    }

    m.body.innerHTML = `
        <div class="modal-result">
            <div class="upd-head">
                <div class="upd-cur">
                    <span class="mut">当前版本</span>
                    <b class="mono">${escapeHtml(cur)}</b>
                    <span class="dim upd-mode">${escapeHtml(installModeLabel(vinfo.installMode || 'system'))}</span>
                </div>
                <div class="upd-status">${statusHtml}</div>
            </div>

            ${updateResult?.ok ? `
            <div class="upd-done">
                <span class="pill pill-ok">更新完成</span>
                <span>${escapeHtml(updateResult.message || '')}</span>
                <button class="btn btn-solid btn-sm" id="upd-restart">立即重启</button>
            </div>` : ''}
            ${errorMsg ? `<div class="error-box" style="margin-top:8px">${svg(IC.alert, 'ico ico-14')}<div><b>更新失败</b> — ${escapeHtml(errorMsg)}</div></div>` : ''}

            ${depsSectionHtml(depsReport)}

            ${hasUpdate && info?.notes ? `
            <div class="upd-section">
                <div class="upd-section-title">新版本 v${escapeHtml(info.latest)} 更新内容${info.publishedAt ? ` <span class="dim">· ${escapeHtml(String(info.publishedAt).slice(0, 10))}</span>` : ''}</div>
                <div class="rel-notes">${formatReleaseNotes(info.notes)}</div>
            </div>` : ''}

            <div class="upd-actions">
                ${hasUpdate
                    ? `<button class="btn btn-solid" id="upd-apply">立即更新${info?.downloadName ? `（${info.downloadName.endsWith('.deb') ? '.deb' : '压缩包'}）` : ''}</button>`
                    : `<button class="btn" id="upd-check">重新检查</button>`}
                ${hasUpdate ? `<button class="btn" id="upd-skip">忽略此版本</button>` : ''}
                <button class="btn" id="upd-release">打开发布页面</button>
            </div>
            <div class="upd-pref">
                <label class="check">
                    <input type="checkbox" id="upd-auto" ${autoUpdateEnabled() ? 'checked' : ''}/>
                    <span>启动时自动检查并安装更新</span>
                </label>
            </div>

            <div class="upd-section">
                <div class="upd-section-title">语言</div>
                <div class="lang-row" id="lang-row">
                    ${(['auto', 'zh', 'en'] as LangPref[]).map((p) => `
                        <button class="chip lang-chip ${langPref() === p ? 'active' : ''}" data-lang="${p}">
                            ${p === 'auto' ? '跟随系统' : p === 'zh' ? '中文' : 'English'}
                        </button>`).join('')}
                </div>
            </div>

            <div class="upd-section">
                <div class="upd-section-title">更新日志</div>
                <div class="rel-history">
                    ${history.map((e, i) => `
                        <details class="rel-entry" ${i === 0 ? 'open' : ''}>
                            <summary><b class="mono">v${escapeHtml(e.version)}</b><span class="dim">${escapeHtml(e.date || '')}</span></summary>
                            <div class="rel-notes">${formatReleaseNotes(e.notes || '')}</div>
                        </details>`).join('') || '<div class="dim">暂无更新日志</div>'}
                </div>
            </div>
        </div>
        <div class="modal-actions">
            <button class="btn" data-close>关闭</button>
        </div>`;

    const closeBtn = m.body.querySelector('[data-close]');
    if (closeBtn) closeBtn.addEventListener('click', m.close);
    const bind = (id: string, fn: () => void) => {
        const el = document.getElementById(id);
        if (el) el.addEventListener('click', fn);
    };
    bind('upd-apply', () => { void applyUpdate(false); });
    bind('upd-check', () => { void openUpdateModal(); });
    bind('upd-skip', () => {
        localStorage.setItem(UPDATE_SKIP_KEY, info?.latest || '');
        toast(`已忽略 v${info?.latest || ''}`, 'info');
        m.close();
    });
    bind('upd-release', () => { void OpenURL(info?.url || 'https://github.com/dcrzsy/nettune/releases'); });
    bind('upd-restart', () => { void restartApp(); });
    bind('upd-deps-req', async () => {
        await installDepsNow(false, false);
        void openUpdateModal();
    });
    bind('upd-deps-opt', async () => {
        await installDepsNow(true, false);
        void openUpdateModal();
    });
    const auto = document.getElementById('upd-auto') as HTMLInputElement | null;
    if (auto) {
        auto.addEventListener('change', () => {
            setAutoUpdateEnabled(auto.checked);
            toast(auto.checked ? '已开启自动更新' : '已关闭自动更新', 'info');
        });
    }
    m.body.querySelectorAll<HTMLButtonElement>('.lang-chip').forEach((chip) => {
        chip.addEventListener('click', () => {
            setLangPref(chip.dataset.lang as LangPref);
        });
    });
}

/* ============================================================
   自适应缩放（只根据窗口大小自动调整，不提供手动开关）
   目标：高分辨率屏 / 大窗口 / 投影演示下字号与元素不显得过小
   ============================================================ */
const UI_ZOOM_MIN = 0.8;
const UI_ZOOM_MAX = 1.6;

function autoUiZoom(): number {
    const w = window.innerWidth;
    // 以 13px 基准字号视觉舒适区为参考，按宽度线性提升，避免大屏内容过小
    let z = 1;
    if (w >= 2400) z = 1.4;
    else if (w >= 2000) z = 1.3;
    else if (w >= 1700) z = 1.2;
    else if (w >= 1450) z = 1.1;
    else if (w < 900) z = 0.95;
    return Math.min(UI_ZOOM_MAX, Math.max(UI_ZOOM_MIN, z));
}

function applyAutoZoom() {
    const z = autoUiZoom();
    const root = document.documentElement;
    root.style.setProperty('--ui-zoom', String(z));
    // #app 内部按缩放比换算成 CSS 像素，zoom 放大后正好等于视口大小
    root.style.setProperty('--app-w', `${Math.round(window.innerWidth / z)}px`);
    root.style.setProperty('--app-h', `${Math.round(window.innerHeight / z)}px`);
    applyFilter();
}

/* ============================================================
   外壳
   ============================================================ */
function buildShell() {
    const app = $('#app');

    app.innerHTML = `
        <aside class="side">
            <div class="ws">
                <span class="ws-mark">${svg(IC.brand, '')}</span>
                <span class="ws-name">NetTune</span>
                <button class="ws-ver" id="ws-ver" title="关于与更新">dev</button>
            </div>
            <nav class="nav" id="nav">
                <div class="nav-cap">诊断</div>
                <button class="nav-item" data-page="wifi" aria-current="page">${svg(IC.navWifi)}<span class="nav-txt">WiFi</span></button>
                <button class="nav-item" data-page="info">${svg(IC.navInfo)}<span class="nav-txt">网络信息</span></button>
                <button class="nav-item" data-page="check">${svg(IC.navCheck)}<span class="nav-txt">连通诊断</span></button>
                <div class="nav-cap">工具</div>
                <button class="nav-item" data-page="tools">${svg(IC.navTools)}<span class="nav-txt">小工具</span></button>
                <button class="nav-item" data-page="reset">${svg(IC.navReset)}<span class="nav-txt">网络重置</span></button>
            </nav>
            <div class="side-foot">
                <div class="acct">
                    <span class="acct-dot" id="root-dot"></span>
                    <span class="acct-txt">
                        <b id="root-title">检测中</b>
                        <span id="root-sub">读取权限…</span>
                    </span>
                </div>
            </div>
        </aside>

        <main class="main">
            <header class="topbar">
                <span class="crumb" id="crumb">NetTune / WiFi</span>
                <div class="topbar-right">
                    <span class="filter-count dim" id="filter-count"></span>
                    <div class="search">
                        ${svg(IC.search, 'ico ico-14')}
                        <input id="filter" placeholder="筛选当前页…（/ 聚焦）" autocomplete="off"/>
                    </div>
                    <button class="iconbtn theme-btn" id="theme" title="外观：跟随系统（点击切换：浅色 / 深色 / 跟随系统）">
                        <span class="theme-ico sun">${svg(IC.sun, 'ico sun')}</span>
                        <span class="theme-ico moon">${svg(IC.moon, 'ico moon')}</span>
                        <span class="theme-ico auto">${svg(IC.auto, 'ico auto')}</span>
                        <span class="theme-label" id="theme-label">跟随系统</span>
                    </button>
                </div>
            </header>
            <div class="top-progress" id="top-progress"></div>
            <div class="content"><div class="page" id="page"></div></div>
        </main>
    `;

    // 导航
    $('#nav').querySelectorAll<HTMLButtonElement>('.nav-item').forEach((b) => {
        b.addEventListener('click', () => {
            $('#nav').querySelectorAll('.nav-item').forEach((x) => x.removeAttribute('aria-current'));
            b.setAttribute('aria-current', 'page');
            go(b.dataset.page!);
        });
    });

    // 筛选
    const filterInput = $('#filter') as HTMLInputElement;
    filterInput.addEventListener('input', applyFilter);

    // 主题：浅色 → 深色 → 跟随系统 循环
    $('#theme').addEventListener('click', () => {
        const order: ThemePref[] = ['light', 'dark', 'system'];
        const next = order[(order.indexOf(themePref) + 1) % order.length];
        applyTheme(next);
        toast(`外观：${THEME_LABEL[next]}`, 'info');
    });

    // 关于与更新：点击侧栏版本号
    document.getElementById('ws-ver')?.addEventListener('click', () => openUpdateModal());

    // 加载版本号，并在后台检查更新
    void initVersionAndUpdate();
    // 启动时检查运行依赖，缺失则自动安装
    void initDepsCheck();

    // 自适应缩放：窗口大小变化时自动调整
    applyAutoZoom();
    window.addEventListener('resize', applyAutoZoom);

    // 权限状态
    IsRoot().then((ok) => {
        root = ok;
        const dot = $('#root-dot');
        const title = $('#root-title');
        const sub = $('#root-sub');
        if (ok) {
            dot.classList.remove('off');
            title.textContent = '管理员权限';
            sub.textContent = 'root · uid 0';
        } else {
            dot.classList.add('off');
            title.textContent = '普通用户';
            sub.textContent = '部分操作需 sudo';
        }
    });
}

/** 顶层筛选：对当前页所有 data-f 元素做子串匹配 */
function applyFilter() {
    const input = document.getElementById('filter') as HTMLInputElement | null;
    const q = (input?.value || '').trim().toLowerCase();
    const items = document.querySelectorAll<HTMLElement>('#page [data-f]');
    let shown = 0;
    items.forEach((el) => {
        const match = !q || (el.dataset.f || '').toLowerCase().includes(q);
        el.style.display = match ? '' : 'none';
        if (match) shown++;
    });
    const countEl = document.getElementById('filter-count');
    if (countEl) countEl.textContent = q ? `匹配 ${shown} 项` : '';
}

// 全局快捷键：Alt+1..5 切换页面，Alt+R 刷新当前页；/ 聚焦筛选，Esc 清空筛选
document.addEventListener('keydown', (e) => {
    if (!e.altKey || e.ctrlKey || e.metaKey) return;
    const pages = ['wifi', 'info', 'check', 'tools', 'reset'];
    const idx = ['1', '2', '3', '4', '5'].indexOf(e.key);
    if (idx >= 0) {
        e.preventDefault();
        const p = pages[idx];
        document.querySelectorAll<HTMLButtonElement>('#nav .nav-item').forEach((b) => {
            if (b.dataset.page === p) b.setAttribute('aria-current', 'page');
            else b.removeAttribute('aria-current');
        });
        go(p);
        return;
    }
    if (e.key === 'r' || e.key === 'R') {
        e.preventDefault();
        const cur = document.querySelector<HTMLButtonElement>('#nav .nav-item[aria-current="page"]');
        const page = cur?.dataset.page || 'wifi';
        if (page === 'wifi') (document.getElementById('btn-rescan') as HTMLButtonElement | null)?.click();
        else if (page === 'info') (document.getElementById('btn-refresh') as HTMLButtonElement | null)?.click();
        else if (page === 'check') (document.getElementById('btn-run') as HTMLButtonElement | null)?.click();
        else go(page);
    }
});

// 全局快捷键：/ 聚焦筛选，Esc 清空筛选（弹窗自己处理 Esc）
document.addEventListener('keydown', (e) => {
    if (e.key === '/' && !e.ctrlKey && !e.metaKey && !e.altKey) {
        const t = e.target as HTMLElement | null;
        const tag = (t?.tagName || '').toLowerCase();
        if (tag === 'input' || tag === 'textarea' || tag === 'select' || t?.isContentEditable) return;
        const input = document.getElementById('filter') as HTMLInputElement | null;
        if (input) {
            e.preventDefault();
            input.focus();
            input.select();
        }
    }
    if (e.key === 'Escape' && !document.querySelector('.modal-mask')) {
        const input = document.getElementById('filter') as HTMLInputElement | null;
        if (input && document.activeElement === input && input.value) {
            input.value = '';
            applyFilter();
        }
    }
});

/* ============================================================
   页面路由
   ============================================================ */
function go(page: string) {
    stopLiveSpeed();
    const crumb = document.getElementById('crumb');
    if (crumb) crumb.textContent = `NetTune / ${NAV_LABEL[page] || page}`;
    // 切换页面时清空筛选，避免把新页面的列表项误隐藏
    const filterEl = document.getElementById('filter') as HTMLInputElement | null;
    if (filterEl && filterEl.value) {
        filterEl.value = '';
        applyFilter();
    }
    // 切换页面时内容区回到顶部，否则上一个页面的滚动位置会让新页面看起来是空白
    const scrollEl = document.querySelector<HTMLElement>('.content');
    if (scrollEl) scrollEl.scrollTop = 0;
    const pageEl = $('#page');
    pageEl.classList.remove('view-enter');
    pageEl.innerHTML = '';
    void pageEl.offsetWidth;
    pageEl.classList.add('view-enter');

    try {
        switch (page) {
            case 'info': openInfo(); break;
            case 'check': openCheck(); break;
            case 'wifi': openWifi(); break;
            case 'tools': openTools(); break;
            case 'reset': openReset(); break;
        }
    } catch (err) {
        // 任何页面渲染异常都不要留下空白页
        pageEl.innerHTML = pageHead(NAV_LABEL[page] || '页面') +
            errorBox('页面加载失败', String(err));
        return;
    }
    // 渲染兜底：若页面没有产生任何内容，显示加载占位而不是空白
    if (!pageEl.children.length) {
        pageEl.innerHTML = pageHead(NAV_LABEL[page] || '页面') + skeletonRows(5);
    }
}

/* ============================================================
   页面 1 · 网络信息
   ============================================================ */
let infoCache: any = null;

function openInfo() {
    const page = $('#page');
    page.innerHTML = `
        ${pageHead('网络信息', `
            <button class="btn" id="btn-pubip">${svg(IC.globe, 'ico ico-14')}公网 IP 详情</button>
            <button class="btn btn-solid" id="btn-refresh">${svg(IC.navReset, 'ico ico-14')}刷新信息</button>
        `)}
        <div id="info-body"></div>
    `;

    $('#btn-refresh').addEventListener('click', (e) => loadInfo(e.currentTarget as HTMLButtonElement));
    $('#btn-pubip').addEventListener('click', async (e) => {
        const btn = e.currentTarget as HTMLButtonElement;
        btn.disabled = true;
        const m = openModal('公网 IP 详情', `
            <div class="modal-state">
                <span class="spinner"></span>
                <div><b>正在查询公网 IP 详情</b><span>通过公共 IP 查询服务获取归属地与运营商</span></div>
            </div>`);
        try {
            const data = JSON.parse(await GetPublicIPDetailJSON());
            renderPublicIPDetail(data, m.body);
        } catch (err) {
            m.body.innerHTML = errorBox('查询失败', String(err));
        } finally {
            btn.disabled = false;
        }
    });

    // 有缓存时先秒显上次数据，再后台刷新
    if (infoCache) renderNetworkInfo(infoCache, $('#info-body'));
    loadInfo(null);
}

function renderPublicIPDetail(data: any, body: HTMLElement) {
    if (!data || data.error || !data.ip) {
        body.innerHTML = blank('无法获取公网 IP 详情', data?.error || '公网 IP 查询服务暂时不可用，请检查网络后重试。');
        return;
    }
    const country = [data.countryName, data.country && data.countryName !== data.country ? `(${data.country})` : '']
        .filter(Boolean).join(' ');
    const regionLine = [data.region, data.city].filter(Boolean).join(' · ');
    body.innerHTML = `
        <div class="modal-result">
        <div class="answer">
            <span class="answer-dot"></span>
            <span class="answer-main">
                <b>${escapeHtml(data.ip)}</b>
                <span>${escapeHtml(regionLine || '未知地区')}${country ? ` · ${escapeHtml(country)}` : ''}</span>
            </span>
            <span class="answer-stat"><em>${escapeHtml(data.city || '—')}</em><i>城市</i></span>
        </div>

        <div class="sec"><h2>公网 IP 详情</h2>${data.source ? `<span>${escapeHtml(data.source)}</span>` : ''}</div>
        <div class="rows">
            <div class="row" data-f="IP ${escapeHtml(data.ip)}" style="grid-template-columns:140px minmax(0,1fr)">
                <span class="mut">IP 地址</span><span class="c ip">${escapeHtml(data.ip)}</span>
            </div>
            <div class="row" data-f="${escapeHtml(data.city || '')}" style="grid-template-columns:140px minmax(0,1fr)">
                <span class="mut">城市</span><span class="c">${escapeHtml(data.city || '—')}</span>
            </div>
            <div class="row" data-f="${escapeHtml(data.region || '')}" style="grid-template-columns:140px minmax(0,1fr)">
                <span class="mut">地区</span><span class="c">${escapeHtml(data.region || '—')}</span>
            </div>
            <div class="row" data-f="${escapeHtml(data.countryName || '')} ${escapeHtml(data.country || '')}" style="grid-template-columns:140px minmax(0,1fr)">
                <span class="mut">国家 / 地区</span><span class="c">${escapeHtml(country || '—')}</span>
            </div>
            <div class="row" data-f="${escapeHtml(data.org || '')}" style="grid-template-columns:140px minmax(0,1fr)">
                <span class="mut">运营商</span><span class="c">${escapeHtml(data.org || '—')}</span>
            </div>
            <div class="row" data-f="${escapeHtml(data.asn || '')}" style="grid-template-columns:140px minmax(0,1fr)">
                <span class="mut">ASN</span><span class="c ip">${escapeHtml(data.asn || '—')}</span>
            </div>
            ${data.timezone ? `
            <div class="row" data-f="${escapeHtml(data.timezone)}" style="grid-template-columns:140px minmax(0,1fr)">
                <span class="mut">时区</span><span class="c">${escapeHtml(data.timezone)}</span>
            </div>` : ''}
        </div>
        </div>
        <div class="modal-actions">
            <button class="btn btn-solid" id="ip-copy">复制 IP 地址</button>
            <button class="btn" id="ip-close">关闭</button>
        </div>
    `;
    const copyBtn = document.getElementById('ip-copy');
    if (copyBtn) copyBtn.addEventListener('click', () => copyText(data.ip, '已复制公网 IP'));
    const closeBtn = document.getElementById('ip-close');
    if (closeBtn) closeBtn.addEventListener('click', () => {
        const mask = document.querySelector('.modal-mask');
        if (mask) (mask as HTMLElement).remove();
    });
}

async function loadInfo(btn: HTMLButtonElement | null) {
    const body = $('#info-body');
    // 已有缓存时刷新不再闪骨架
    await runAction(btn, body, async () => {
        const json = await GetNetworkInfoJSON();
        infoCache = JSON.parse(json);
        renderNetworkInfo(infoCache, body);
    }, { skeleton: !infoCache });
    const stamp = document.getElementById('stamp');
    if (stamp) stamp.innerHTML = `<i></i>${nowStamp()}`;
}

function renderNetworkInfo(data: any, body: HTMLElement) {
    const ifaces: any[] = Array.isArray(data.interfaces) ? data.interfaces : [];
    // 注意：Go 侧 Gateway 结构体没有 json tag，序列化后是 Gateway / Iface / Metric
    const rawGw = data.gateway || {};
    const gw = {
        address: rawGw.Gateway || rawGw.gateway || '',
        iface: rawGw.Iface || rawGw.iface || '',
        metric: rawGw.Metric || rawGw.metric || '',
    };
    // 按「是否分配了地址」判定在线，state 字段对 lo/tun0 这类接口是 UNKNOWN
    const addrCount = ifaces.filter((i) => (i.ips || []).length > 0).length;
    const dns: string[] = Array.isArray(data.dns) ? data.dns : [];

    const routeLines: string[] = (data.routes || []).filter((l: string) => l.trim());
    const routes = routeLines.map((line) => {
        const p = line.trim().split(/\s+/);
        const pick = (key: string) => {
            const i = p.indexOf(key);
            return i >= 0 && p[i + 1] ? p[i + 1] : '—';
        };
        return { dest: p[0], gw: pick('via'), dev: pick('dev'), metric: pick('metric') };
    });

    const arpLines: string[] = (data.arp || []).filter((l: string) => l.trim());
    const arps = arpLines.map((line) => {
        const p = line.trim().split(/\s+/);
        const pick = (key: string) => {
            const i = p.indexOf(key);
            return i >= 0 && p[i + 1] ? p[i + 1] : '—';
        };
        return { ip: p[0], dev: pick('dev'), mac: pick('lladdr'), state: p[p.length - 1] };
    });

    body.innerHTML = `
        <div class="answer">
            <span class="answer-dot"></span>
            <span class="answer-main">
                <b>${addrCount} / ${ifaces.length} 个接口已分配地址</b>
                <span>默认路由经 ${escapeHtml(gw.iface || '未知设备')}${dns.length ? ` · ${dns.length} 个 DNS 服务器` : ''}</span>
            </span>
            <span class="answer-stat"><em>${escapeHtml(gw.address || 'N/A')}</em><i>默认网关</i></span>
            <span class="answer-stat"><em>${escapeHtml(data.publicIP || 'N/A')}</em><i>公网 IP</i></span>
        </div>

        <div class="sec"><h2>网卡</h2><span>${ifaces.length}</span></div>
        ${ifaces.length ? `
        <div class="rows">
            <div class="row row-head" style="grid-template-columns:minmax(120px,1.1fr) minmax(0,1.5fr) minmax(0,1fr) 78px">
                <span>接口</span><span>IP 地址</span><span class="col-opt">MAC</span><span class="c-r">状态</span>
            </div>
            ${ifaces.map((i) => {
                const up = String(i.state).toUpperCase().startsWith('UP');
                const ips: string[] = i.ips || [];
                const ipText = ips.length ? `${ips[0]}${ips.length > 1 ? ` (+${ips.length - 1})` : ''}` : 'N/A';
                return `
                <div class="row" data-f="${escapeHtml(i.name)} ${escapeHtml(ips.join(' '))} ${escapeHtml(i.mac)} ${escapeHtml(i.state)}"
                     style="grid-template-columns:minmax(120px,1.1fr) minmax(0,1.5fr) minmax(0,1fr) 78px">
                    <span class="iface-cell c">
                        <span class="dot ${up ? 'dot-up' : 'dot-down'}"></span>
                        <span class="iface-name">${escapeHtml(i.name)}</span>
                    </span>
                    <span class="c ip" title="${escapeHtml(ips.join('\n'))}">${escapeHtml(ipText)}</span>
                    <span class="c ip dim col-opt">${escapeHtml(i.mac || '—')}</span>
                    <span class="c c-r">
                        <span class="pill ${up ? 'pill-ok' : 'pill-off'}">${escapeHtml(String(i.state))}</span>
                    </span>
                </div>`;
            }).join('')}
        </div>` : blank('没有网络接口', '请检查网卡驱动或网络服务是否正常运行。')}

        <div class="sec"><h2>默认网关</h2></div>
        <div class="metrics">
            <dl class="metric"><dt>网关地址</dt><dd>${escapeHtml(gw.address || 'N/A')}</dd></dl>
            <dl class="metric"><dt>出口网卡</dt><dd>${escapeHtml(gw.iface || 'N/A')}</dd></dl>
            <dl class="metric"><dt>Metric</dt><dd>${escapeHtml(gw.metric || 'N/A')}</dd></dl>
            <dl class="metric"><dt>DNS 服务器</dt><dd>${dns.length || 0}</dd></dl>
        </div>

        <div class="sec"><h2>路由表</h2><span>${routes.length}</span></div>
        ${routes.length ? `
        <div class="rows">
            <table class="tbl">
                <thead><tr>
                    <th>目标</th><th>网关</th><th>设备</th><th class="t-r">Metric</th>
                </tr></thead>
                <tbody>
                ${routes.map((r) => `
                    <tr data-f="${escapeHtml(r.dest)} ${escapeHtml(r.gw)} ${escapeHtml(r.dev)}">
                        <td class="mono strong">${escapeHtml(r.dest)}</td>
                        <td class="mono">${escapeHtml(r.gw)}</td>
                        <td class="mono">${escapeHtml(r.dev)}</td>
                        <td class="mono t-r">${escapeHtml(r.metric)}</td>
                    </tr>`).join('')}
                </tbody>
            </table>
        </div>` : `<pre class="code-block">${escapeHtml((data.routes || []).join('\n'))}</pre>`}

        <div class="sec"><h2>ARP 表</h2><span>${arps.length}</span></div>
        ${arps.length ? `
        <div class="rows">
            <table class="tbl">
                <thead><tr>
                    <th>IP 地址</th><th class="col-opt">设备</th><th class="col-opt">MAC</th><th class="t-r">状态</th>
                </tr></thead>
                <tbody>
                ${arps.map((a) => `
                    <tr data-f="${escapeHtml(a.ip)} ${escapeHtml(a.mac)} ${escapeHtml(a.dev)}">
                        <td class="mono strong">${escapeHtml(a.ip)}</td>
                        <td class="mono col-opt">${escapeHtml(a.dev)}</td>
                        <td class="mono col-opt">${escapeHtml(a.mac)}</td>
                        <td class="mono t-r">${escapeHtml(a.state)}</td>
                    </tr>`).join('')}
                </tbody>
            </table>
        </div>` : `<pre class="code-block">${escapeHtml((data.arp || []).join('\n'))}</pre>`}

        ${dns.length ? `
        <div class="sec"><h2>DNS 服务器</h2><span>${dns.length}</span></div>
        <div class="rows">
            ${dns.map((d, i) => `
                <div class="row" data-f="${escapeHtml(d)}" style="grid-template-columns:minmax(0,1fr) 90px">
                    <span class="c ip">${escapeHtml(d)}</span>
                    <span class="c c-r dim">${i === 0 ? '主用' : '备用'}</span>
                </div>`).join('')}
        </div>` : ''}
    `;
    applyFilter();
}

/* ============================================================
   修复动作
   ============================================================ */
type FixKind = 'flushdns' | 'renewdhcp' | 'restartnm' | 'resetiface';

interface FixStep {
    kind: FixKind;
}

/** 取当前出口网卡（用于续期 DHCP / 重启网卡） */
async function currentIface(): Promise<string> {
    try {
        const info = JSON.parse(await GetNetworkInfoJSON());
        const gw = info.gateway || {};
        return gw.Iface || gw.iface || '';
    } catch {
        return '';
    }
}

/** 执行单个修复动作，返回命令输出 */
async function runFixStep(kind: string, iface: string): Promise<string> {
    switch (kind) {
        case 'flushdns': return await FlushDNS();
        case 'renewdhcp': return await RenewDHCP(iface);
        case 'restartnm': return await RestartNetworkManager();
        case 'resetiface': return iface ? await ResetInterface(iface) : '未找到出口网卡，跳过';
        default: return `[提示] 不支持的修复动作: ${kind}`;
    }
}

const FIX_LABEL: Record<string, string> = {
    flushdns: '刷新 DNS 缓存',
    renewdhcp: '续期 DHCP 租约',
    restartnm: '重启网络服务',
    resetiface: '重启网卡',
};

const fixLabel = (kind: string) => FIX_LABEL[kind] || kind;

/* ============================================================
   命令输出结构化解析：把 CLI 文本解析成带状态的行，统一渲染
   ============================================================ */
type OutKind = 'cmd' | 'ok' | 'err' | 'warn' | 'info' | 'text';
interface OutLine { kind: OutKind; text: string; }

const OUT_LABEL: Record<Exclude<OutKind, 'text' | 'cmd'>, string> = {
    ok: '成功',
    err: '错误',
    warn: '提示',
    info: '开放',
};

const OUT_PILL: Record<Exclude<OutKind, 'text' | 'cmd'>, string> = {
    ok: 'pill-ok',
    err: 'pill-bad',
    warn: 'pill-off',
    info: 'pill-ok',
};

/** 已知的 CLI 分节标题（解析时跳过，由页面标题展示） */
const SECTION_TITLES = /^(刷新 DNS 缓存|续期 DHCP|重启网络管理服务|重启网卡\b.*|连接 WiFi[:：].*|断开 WiFi[:：].*)$/;

function parseOutputLines(text: string): OutLine[] {
    const out: OutLine[] = [];
    for (const raw of String(text || '').split('\n')) {
        const trimmed = raw.replace(/\s+$/, '').trim();
        if (!trimmed || /^=+$/.test(trimmed)) continue;
        const tagged = /^\[(执行|成功|错误|警告|提示|预览|备份|开放)\]\s*(.*)$/.exec(trimmed);
        if (tagged) {
            const tag = tagged[1];
            const body = tagged[2];
            if (tag === '执行') { out.push({ kind: 'cmd', text: body }); continue; }
            if (tag === '成功') { out.push({ kind: 'ok', text: body || '完成' }); continue; }
            if (tag === '错误') { out.push({ kind: 'err', text: body }); continue; }
            if (tag === '开放') { out.push({ kind: 'info', text: body }); continue; }
            out.push({ kind: 'warn', text: body });
            continue;
        }
        if (SECTION_TITLES.test(trimmed)) continue;
        out.push({ kind: 'text', text: trimmed });
    }
    return out;
}

function renderOutLines(lines: OutLine[]): string {
    if (!lines.length) {
        return `<div class="row" style="grid-template-columns:minmax(0,1fr)"><span class="c dim">(无输出)</span></div>`;
    }
    return lines.map((l) => {
        const f = escapeHtml(l.text);
        if (l.kind === 'cmd') {
            return `
                <div class="row" data-f="${f}" style="grid-template-columns:minmax(0,1fr)">
                    <span class="c c-wrap mono"><span class="dim">$ </span>${f}</span>
                </div>`;
        }
        if (l.kind === 'text') {
            return `
                <div class="row" data-f="${f}" style="grid-template-columns:minmax(0,1fr)">
                    <span class="c c-wrap mono">${f}</span>
                </div>`;
        }
        return `
            <div class="row" data-f="${f}" style="grid-template-columns:76px minmax(0,1fr)">
                <span><span class="pill ${OUT_PILL[l.kind]}">${escapeHtml(OUT_LABEL[l.kind])}</span></span>
                <span class="c c-wrap mono">${f}</span>
            </div>`;
    }).join('');
}

/** 按顺序执行一组修复动作，把每一步结果写到 outEl */
async function runFixes(
    steps: FixStep[],
    outEl: HTMLElement,
    btn: HTMLButtonElement | null,
) {
    if (!root) {
        outEl.innerHTML = errorBox('需要管理员权限', '请用 sudo 或 pkexec 启动本程序后再执行修复');
        return;
    }
    if (btn) btn.disabled = true;
    outEl.innerHTML = skeletonRows(2);

    const iface = await currentIface();
    const results: { label: string; lines: OutLine[]; status: 'ok' | 'warn' | 'err' }[] = [];
    for (const s of steps) {
        const label = `${fixLabel(s.kind)}${s.kind === 'renewdhcp' || s.kind === 'resetiface' ? ` (${iface || '自动'})` : ''}`;
        let out = '';
        try {
            out = await runFixStep(s.kind, iface);
        } catch (err) {
            out = `[错误] ${String(err)}`;
        }
        const lines = parseOutputLines(out);
        const hasErr = lines.some((l) => l.kind === 'err');
        const hasOk = lines.some((l) => l.kind === 'ok' || l.kind === 'info');
        const status: 'ok' | 'warn' | 'err' = hasErr ? (hasOk ? 'warn' : 'err') : 'ok';
        results.push({ label, lines, status });
    }

    const summary = results.every((r) => r.status === 'ok')
        ? '全部修复步骤已完成'
        : results.some((r) => r.status === 'ok' || r.status === 'warn')
            ? '部分步骤未成功，请查看详情'
            : '修复步骤均未成功，请查看详情';

    const statusPill: Record<'ok' | 'warn' | 'err', string> = {
        ok: 'pill-ok', warn: 'pill-off', err: 'pill-bad',
    };
    const statusText: Record<'ok' | 'warn' | 'err', string> = {
        ok: '完成', warn: '部分成功', err: '失败',
    };

    outEl.innerHTML = `
        <div class="answer ${results.some((r) => r.status === 'err') ? 'bad' : ''}">
            <span class="answer-dot"></span>
            <span class="answer-main">
                <b>${escapeHtml(summary)}</b>
                <span>${steps.map((s) => escapeHtml(fixLabel(s.kind))).join(' · ')}</span>
            </span>
            <span class="answer-stat"><em>${results.length}</em><i>修复步骤</i></span>
        </div>
        <div class="sec"><h2>修复结果</h2><span>${results.length}</span></div>
        ${results.map((r) => `
            <div class="rows" style="margin-bottom:10px">
                <div class="row row-head" data-f="${escapeHtml(r.label)}" style="grid-template-columns:88px minmax(0,1fr) 84px">
                    <span><span class="pill ${statusPill[r.status]}">${statusText[r.status]}</span></span>
                    <span>${escapeHtml(r.label)}</span>
                    <span class="c-r dim">${r.lines.filter((l) => l.kind === 'cmd').length} 条命令</span>
                </div>
                ${renderOutLines(r.lines)}
            </div>`).join('')}
        <div style="margin-top:10px;display:flex;gap:8px">
            <button class="btn btn-solid" data-recheck>重新诊断</button>
        </div>`;
    applyFilter();
    if (btn) btn.disabled = false;

    const recheck = outEl.querySelector<HTMLButtonElement>('[data-recheck]');
    if (recheck) {
        recheck.addEventListener('click', () => {
            const runBtn = document.getElementById('btn-run') as HTMLButtonElement | null;
            if (runBtn) runBtn.click();
        });
    }
}

/* ============================================================
   页面 2 · 连通诊断
   ============================================================ */
function openCheck() {
    const page = $('#page');
    page.innerHTML = `
        ${pageHead('连通诊断', `
            <button class="btn btn-solid" id="btn-run">${svg(IC.navReset, 'ico ico-14')}开始诊断</button>
        `)}
        <div id="check-body">
            ${blank('尚未开始诊断', '将检测基础链路、DNS 解析、外网连通、应用层与代理安全等复杂场景。', '开始诊断')}
        </div>
    `;

    const start = (btn: HTMLButtonElement | null) =>
        runAction(btn, $('#check-body'), async () => {
            const box = $('#check-body');
            // 诊断约需 3 秒，展示分阶段进度，避免只看到单一骨架
            const stages = [
                ['基础链路', '检测默认路由、网卡、IP 与网关'],
                ['域名解析', '检测 DNS 配置、解析与服务器响应'],
                ['外网连通', '检测 Ping、TCP 443 与 IPv6'],
                ['应用层', '检测 HTTPS、TLS 证书与系统时间'],
                ['代理与安全', '检测系统代理、本地代理端口与防火墙'],
            ];
            box.innerHTML = `
                <div class="diag-progress">
                    <div class="diag-progress-head">
                        <span class="spinner"></span>
                        <div class="diag-progress-text"><b id="diag-stage">正在诊断…</b><span id="diag-detail"></span></div>
                    </div>
                    <div class="diag-progress-bar"><i id="diag-bar"></i></div>
                    <div class="diag-progress-steps" id="diag-steps">
                        ${stages.map((s, i) => `<span class="diag-step" data-i="${i}">${escapeHtml(s[0])}</span>`).join('')}
                    </div>
                </div>`;
            let step = 0;
            const paint = () => {
                const st = stages[Math.min(step, stages.length - 1)];
                const t = document.getElementById('diag-stage');
                const d = document.getElementById('diag-detail');
                const bar = document.getElementById('diag-bar');
                if (t) t.textContent = `正在检测：${st[0]}`;
                if (d) d.textContent = st[1];
                if (bar) bar.style.width = `${Math.round(((step + 1) / stages.length) * 85)}%`;
                document.querySelectorAll<HTMLElement>('#diag-steps .diag-step').forEach((el, i) => {
                    el.classList.toggle('done', i < step);
                    el.classList.toggle('cur', i === step);
                });
            };
            paint();
            const timer = window.setInterval(() => {
                step = Math.min(step + 1, stages.length - 1);
                paint();
            }, 520);
            let json = '';
            try {
                json = await RunCheckJSON();
            } finally {
                clearInterval(timer);
            }
            renderCheckResult(JSON.parse(json), $('#check-body'));
            const stamp = document.getElementById('stamp');
            if (stamp) stamp.innerHTML = `<i></i>${nowStamp()}`;
        });

    $('#btn-run').addEventListener('click', (e) => start(e.currentTarget as HTMLButtonElement));
    const blankBtn = page.querySelector<HTMLButtonElement>('[data-blank-action]');
    if (blankBtn) blankBtn.addEventListener('click', () => start($('#btn-run') as HTMLButtonElement));
}

const DIAG_STATUS: Record<string, { pill: string; label: string }> = {
    pass: { pill: 'pill-ok', label: 'PASS' },
    warn: { pill: 'pill-off', label: 'WARN' },
    fail: { pill: 'pill-bad', label: 'FAIL' },
    skip: { pill: 'pill-off', label: 'SKIP' },
};

let checkLastData: any = null;
let checkOnlyIssues = false;
const checkDetailOpen: Record<string, boolean> = {};

function renderCheckResult(data: any, body: HTMLElement) {
    checkLastData = data;
    const groups: any[] = Array.isArray(data?.groups) ? data.groups : [];
    const remedies: any[] = Array.isArray(data?.remedies) ? data.remedies : [];
    const verdict = data?.verdict || 'ok';
    const cls = verdict === 'fail' ? 'bad' : verdict === 'warn' ? 'warn' : '';
    const total = (data?.passed || 0) + (data?.warned || 0) + (data?.failed || 0);
    const issueCount = (data?.failed || 0) + (data?.warned || 0);

    body.innerHTML = `
        <div class="answer ${cls}">
            <span class="answer-dot"></span>
            <span class="answer-main">
                <b>${escapeHtml(data?.headline || '诊断完成')}</b>
                <span>${escapeHtml(data?.subline || '')}</span>
            </span>
            <span class="answer-stat"><em>${data?.passed || 0} / ${total}</em><i>通过项</i></span>
            ${data?.failed ? `<span class="answer-stat"><em style="color:var(--bad)">${data.failed}</em><i>失败</i></span>` : ''}
            ${data?.warned ? `<span class="answer-stat"><em style="color:var(--warn)">${data.warned}</em><i>警告</i></span>` : ''}
        </div>

        <div class="check-toolbar">
            <button class="btn btn-sm ${checkOnlyIssues ? 'btn-solid' : ''}" id="chk-only" title="只显示失败和警告项">
                ${checkOnlyIssues ? '显示全部项' : `只看异常项${issueCount ? `（${issueCount}）` : ''}`}
            </button>
            <span class="dim check-hint">点击带「详情」的检测项可展开/收起明细</span>
        </div>

        ${remedies.length ? `
            <div class="sec"><h2>修复建议</h2><span>${remedies.length}</span>
                ${remedies.some((r) => (r.steps || []).length) ? `<button class="btn btn-solid" id="fix-all" style="margin-left:auto">一键修复全部</button>` : ''}
            </div>
            ${remedies.some((r) => (r.steps || []).length) ? `<div id="fix-all-out"></div>` : ''}
            ${remedies.map((r, i) => {
                const sev = r.severity === 'fail' ? 'pill-bad' : r.severity === 'warn' ? 'pill-off' : 'pill-ok';
                const sevText = r.severity === 'fail' ? '失败' : r.severity === 'warn' ? '警告' : '提示';
                return `
                <div class="remedy">
                    <div class="remedy-head">
                        <span class="pill ${sev}">${sevText}</span>
                        <span class="remedy-problem">${escapeHtml(r.problem || '')}</span>
                    </div>
                    <div class="remedy-reason">${escapeHtml(r.reason || '')}</div>
                    ${r.skip ? `<div class="remedy-reason" style="color:var(--fg-4);padding-top:0">${escapeHtml(r.skip)}</div>` : ''}
                    ${(r.steps || []).length ? `
                    <div class="remedy-actions">
                        <button class="btn" data-fix="${i}">
                            ${r.steps.map((k: string) => fixLabel(k)).join(' → ')}
                        </button>
                    </div>
                    <div class="remedy-out" id="fix-out-${i}"></div>` : ''}
                </div>`;
            }).join('')}
        ` : ''}

        ${groups.map((g) => {
            const items = (g.items || []).filter((it: any) => !checkOnlyIssues || it.status === 'fail' || it.status === 'warn');
            if (!items.length) return '';
            return `
            <div class="sec"><h2>${escapeHtml(g.title || '')}</h2><span>${items.length}</span></div>
            <div class="rows">
                <div class="row row-head" style="grid-template-columns:64px minmax(130px,190px) minmax(0,1fr) 64px">
                    <span>结果</span><span>检测项</span><span>说明</span><span></span>
                </div>
                ${items.map((it: any) => {
                    const st = DIAG_STATUS[it.status] || DIAG_STATUS.skip;
                    const f = `${it.name || ''} ${it.summary || ''} ${it.detail || ''}`;
                    const extras = Object.entries(it.extra || {}).filter(([, v]) => String(v || '').trim() !== '');
                    const hasDetail = !!(it.detail || extras.length);
                    const key = `${g.title || ''}|${it.name || ''}`;
                    const open = hasDetail && (checkDetailOpen[key] ?? (it.status === 'fail' || it.status === 'warn'));
                    return `
                    <div class="row diag-row" data-f="${escapeHtml(f)}" style="grid-template-columns:64px minmax(130px,190px) minmax(0,1fr) 64px">
                        <span><span class="pill ${st.pill}">${st.label}</span></span>
                        <span class="c strong">${escapeHtml(it.name || '')}</span>
                        <span class="c c-wrap diag-sum">${escapeHtml(it.summary || '')}</span>
                        <span class="c-r">${hasDetail ? `<button class="diag-toggle" data-diag-key="${escapeHtml(key)}" aria-expanded="${open}">${open ? '收起' : '详情'}</button>` : '<span class="dim">—</span>'}</span>
                    </div>
                    ${hasDetail ? `
                    <div class="diag-detail" data-f="${escapeHtml(f)}" data-diag-detail="${escapeHtml(key)}" ${open ? '' : 'hidden'}>
                        ${extras.map(([k, v]) => `<div class="diag-kv"><span class="mut">${escapeHtml(k)}</span><span class="c-wrap mono">${escapeHtml(String(v))}</span></div>`).join('')}
                        ${it.detail ? `<div class="diag-detail-text">${String(it.detail).split('\n').map((ln: string) => `<div title="${escapeHtml(ln)}">${escapeHtml(ln)}</div>`).join('')}</div>` : ''}
                    </div>` : ''}`;
                }).join('')}
            </div>
        `;
        }).join('')}


    `;
    applyFilter();

    const onlyBtn = body.querySelector<HTMLButtonElement>('#chk-only');
    if (onlyBtn) {
        onlyBtn.addEventListener('click', () => {
            checkOnlyIssues = !checkOnlyIssues;
            if (checkLastData) renderCheckResult(checkLastData, body);
        });
    }
    body.querySelectorAll<HTMLButtonElement>('.diag-toggle').forEach((btn) => {
        btn.addEventListener('click', () => {
            const key = btn.dataset.diagKey!;
            const detail = body.querySelector<HTMLElement>(`[data-diag-detail="${CSS.escape(key)}"]`);
            if (!detail) return;
            const willOpen = detail.hidden;
            detail.hidden = !willOpen;
            btn.textContent = willOpen ? '收起' : '详情';
            btn.setAttribute('aria-expanded', String(willOpen));
            // 记录用户显式选择，避免重绘后被默认状态覆盖
            checkDetailOpen[key] = willOpen;
        });
    });

    // 单个修复
    body.querySelectorAll<HTMLButtonElement>('[data-fix]').forEach((btn) => {
        btn.addEventListener('click', () => {
            const r = remedies[Number(btn.dataset.fix)];
            const steps = (r?.steps || []).map((k: string) => ({ kind: k as FixKind }));
            runFixes(steps, document.getElementById(`fix-out-${btn.dataset.fix}`)!, btn);
        });
    });

    // 一键全部修复
    const allBtn = body.querySelector<HTMLButtonElement>('#fix-all');
    if (allBtn) {
        allBtn.addEventListener('click', () => {
            const seen = new Set<string>();
            const allSteps: FixStep[] = [];
            for (const r of remedies) {
                for (const k of (r.steps || [])) {
                    if (!seen.has(k)) { seen.add(k); allSteps.push({ kind: k as FixKind }); }
                }
            }
            runFixes(allSteps, document.getElementById('fix-all-out')!, allBtn);
        });
    }
}

/* ============================================================
   页面 3 · WiFi
   ============================================================ */
interface WifiState {
    current: any;
    saved: any[];
    scan: any[];
    scanning: boolean;
    showAllSaved: boolean;
    showAllNear: boolean;
    joinSsid: string;
    /** 当前展开密码的那一行（用 SSID 标识，空串表示都收起） */
    openPass: string;
    /** 已查询过的密码缓存，展开/收起不用重复请求 */
    passCache: Record<string, any>;
    /** 信道分析结果 */
    channel: any;
    /** 一键优化预览（不执行）：用于判断是否有可自动优化项 */
    autoPreview: any;
    /** 已保存 WiFi 的自动连接优先级（name → priority） */
    priorities: Record<string, any>;
    /** 路由器管理页信息（惰性加载） */
    router: any;
    /** 用户点了“重新检测”后待验证的目标 */
    verifyPending: { band: string; from: number; recommended: number[] } | null;
}

const wifiState: WifiState = {
    current: null,
    saved: [],
    scan: [],
    scanning: false,
    showAllSaved: false,
    showAllNear: false,
    joinSsid: '',
    openPass: '',
    passCache: {},
    channel: null,
    autoPreview: null,
    priorities: {},
    router: null,
    verifyPending: null,
};

function wifiBand(channel: string | number): string {
    const ch = Number(channel);
    if (!ch) return '';
    if (ch <= 14) return '2.4G';
    return '5G';
}

function channelLabel(channel: string | number): string {
    return channel ? String(channel) : '—';
}

function wifiSecurityLabel(sec: string): string {
    const s = String(sec || '').trim();
    if (!s || s === '--' || s === '—') return '开放';
    return s.replace(/WPA1/g, 'WPA').replace(/\s+/g, '/');
}

/** 信号强度 → 4 格柱状图 + 百分比 */
function signalBars(signal: number | string): string {
    const v = Number(signal) || 0;
    const lit = v >= 75 ? 4 : v >= 50 ? 3 : v >= 25 ? 2 : v > 0 ? 1 : 0;
    return `<span class="bars" title="${v}%">${[1, 2, 3, 4]
        .map((i) => `<i class="${i <= lit ? 'on' : ''}" style="height:${4 + i * 2}px"></i>`)
        .join('')}</span>`;
}

/** 把扫描结果按 SSID 合并，保留信号最强的一条 */
function groupScanResults(scan: any[]): any[] {
    const map = new Map<string, any>();
    for (const n of scan) {
        if (!n || !n.ssid) continue; // 隐藏 SSID 对普通用户无意义，跳过
        const prev = map.get(n.ssid);
        if (!prev || n.inUse || Number(n.signal) > Number(prev.signal)) {
            map.set(n.ssid, n);
        }
    }
    return Array.from(map.values());
}

/** 在已保存连接里找到某个 SSID 对应的连接（优先已激活的） */
function savedForSsid(ssid: string): any | null {
    const items = wifiState.saved.filter((w) => w.ssid === ssid || w.name === ssid);
    if (!items.length) return null;
    return items.find((w) => w.active) || items[0];
}

/* ---------- 通用弹窗（WiFi 连接 / 结果都用居中弹窗，不再把结果塞到页面底部） ---------- */
interface ModalHandle {
    mask: HTMLElement;
    body: HTMLElement;
    headTitle: HTMLElement;
    close: () => void;
}

function openModal(title: string, bodyHtml: string): ModalHandle {
    const old = document.querySelector('.modal-mask');
    if (old) old.remove();
    const mask = document.createElement('div');
    mask.className = 'modal-mask';
    mask.innerHTML = `
        <div class="modal" role="dialog" aria-modal="true">
            <div class="modal-head">
                <b class="modal-title"></b>
                <button class="btn btn-sm modal-close" aria-label="关闭">关闭</button>
            </div>
            <div class="modal-body"></div>
        </div>`;
    (document.getElementById('app') || document.body).appendChild(mask);
    const headTitle = mask.querySelector('.modal-title') as HTMLElement;
    headTitle.textContent = title;
    const body = mask.querySelector('.modal-body') as HTMLElement;
    body.innerHTML = bodyHtml;

    const onKey = (e: KeyboardEvent) => { if (e.key === 'Escape') close(); };
    const close = () => {
        mask.remove();
        document.removeEventListener('keydown', onKey, true);
    };
    document.addEventListener('keydown', onKey, true);
    mask.addEventListener('click', (e) => { if (e.target === mask) close(); });
    mask.querySelector('.modal-close')!.addEventListener('click', close);
    return { mask, body, headTitle, close };
}

function openWifi() {
    const page = $('#page');
    page.innerHTML = `
        ${pageHead('WiFi', `
            <button class="btn btn-solid" id="btn-rescan">${svg(IC.navReset, 'ico ico-14')}重新扫描</button>
        `)}
        <div id="wifi-current">${skeletonRows(1)}</div>
        <div id="wifi-channel"></div>

        <div class="sec"><h2>附近网络</h2><span id="wifi-near-count"></span></div>
        <div id="wifi-near">${skeletonRows(4)}</div>

        <div class="sec">
            <h2>已保存的网络</h2><span id="wifi-saved-count"></span>
            <button class="btn" id="btn-allpass" style="margin-left:auto">查看已保存密码</button>
        </div>
        <div id="wifi-saved">${skeletonRows(3)}</div>
    `;

    // 有上次数据时先秒显，再后台静默刷新
    if (wifiState.current) {
        renderWifiAll();
        showWifiSyncing(true);
    }

    $('#btn-rescan').addEventListener('click', (e) => loadWifi(e.currentTarget as HTMLButtonElement));
    $('#btn-allpass').addEventListener('click', async (e) => {
        const btn = e.currentTarget as HTMLButtonElement;
        btn.disabled = true;
        try {
            const data = JSON.parse(await GetAllWiFiPasswordsJSON());
            openPasswordsModal(data);
        } catch (err) {
            openPasswordsModal({ error: String(err) });
        } finally {
            btn.disabled = false;
        }
    });

    loadWifi(null);
}

/** 把一次 WiFi 操作的结果显示成弹窗内容 */
function wifiResultHtml(out: string, ok: boolean): string {
    const lines = parseOutputLines(out);
    return `
        <div class="modal-result ${ok ? '' : 'bad'}">
            ${lines.length ? renderOutLines(lines) : '<div class="modal-empty">（无输出）</div>'}
        </div>`;
}

/** 已保存网络：直接连接，结果在弹窗里显示 */
async function connectSaved(saved: any, btn?: HTMLButtonElement | null) {
    const ssid = saved.ssid || saved.name;
    if (btn) btn.disabled = true;
    const m = openModal(`连接 ${ssid}`, `
        <div class="modal-state">
            <span class="spinner"></span>
            <div><b>正在连接</b><span>使用已保存的配置，不需要密码</span></div>
        </div>`);
    let out = '';
    let ok = true;
    try {
        out = await ConnectWiFi(saved.name, '');
    } catch (err) {
        out = `[错误] ${String(err)}`;
    }
    ok = !out.includes('[错误]');
    m.body.innerHTML = wifiResultHtml(out, ok) + `
        <div class="modal-actions">
            <button class="btn btn-solid" data-close>完成</button>
        </div>`;
    m.body.querySelector('[data-close]')!.addEventListener('click', m.close);
    if (btn) btn.disabled = false;
    // 等待 NetworkManager 切换完成再刷新状态
    await new Promise((r) => setTimeout(r, 1200));
    await loadWifi(null);
}

/** 未保存网络：弹窗输入密码并连接，结果同一弹窗展示 */
function openJoinModal(ssid: string, openNetwork: boolean) {
    const m = openModal(`连接到 ${ssid}`, `
        <div class="modal-form">
            ${openNetwork ? '' : `
            <label class="modal-field">
                <span>密码</span>
                <input type="password" id="wifi-join-pass" placeholder="输入 WiFi 密码" autocomplete="off"/>
            </label>
            <label class="check">
                <input type="checkbox" id="wifi-join-show"/><span>显示密码</span>
            </label>`}
            <div class="modal-actions">
                <button class="btn btn-solid" id="wifi-join-go">${openNetwork ? '连接开放网络' : '连接'}</button>
                <button class="btn" id="wifi-join-cancel">取消</button>
            </div>
        </div>`);
    const pass = m.body.querySelector<HTMLInputElement>('#wifi-join-pass');
    const show = m.body.querySelector<HTMLInputElement>('#wifi-join-show');
    if (show && pass) {
        show.addEventListener('change', () => { pass.type = show.checked ? 'text' : 'password'; });
    }
    m.body.querySelector('#wifi-join-cancel')!.addEventListener('click', m.close);
    if (pass) setTimeout(() => pass.focus(), 30);

    let busy = false;
    const go = async () => {
        if (busy) return;
        busy = true;
        const btn = m.body.querySelector<HTMLButtonElement>('#wifi-join-go');
        if (btn) btn.disabled = true;
        const pwd = pass ? pass.value : '';
        m.body.innerHTML = `
            <div class="modal-state">
                <span class="spinner"></span>
                <div><b>正在连接 ${escapeHtml(ssid)}</b><span>正在验证密码并获取地址…</span></div>
            </div>`;
        let out = '';
        try {
            out = await ConnectWiFi(ssid, pwd);
        } catch (err) {
            out = `[错误] ${String(err)}`;
        }
        const ok = !out.includes('[错误]');
        m.body.innerHTML = wifiResultHtml(out, ok) + `
            <div class="modal-actions">
                <button class="btn btn-solid" data-close>完成</button>
            </div>`;
        m.body.querySelector('[data-close]')!.addEventListener('click', m.close);
        busy = false;
        await new Promise((r) => setTimeout(r, 1200));
        await loadWifi(null);
    };
    m.body.querySelector('#wifi-join-go')!.addEventListener('click', go);
    if (pass) pass.addEventListener('keydown', (e) => { if (e.key === 'Enter') void go(); });
}

/** 本地密码强度自查：只对已保存（自己的）WiFi 做简单弱口令判断 */
function wifiPasswordWeak(pwd: string): boolean {
    const p = String(pwd || '');
    if (p.length < 8) return true;
    if (/^\d+$/.test(p) || /^[a-z]+$/i.test(p)) return true;
    const common = ['12345678', '123456789', '1234567890', '88888888', '66666666', '00000000', '11111111', 'password', 'admin123', '1qaz2wsx'];
    if (common.includes(p.toLowerCase())) return true;
    // 单一字符重复或简单递增
    if (new Set(p).size <= 2) return true;
    if (/^(0123456789|1234567890|abcdefghij)/.test(p.toLowerCase())) return true;
    return false;
}

/** 弹窗：所有已保存的 WiFi 密码（和所在行无关，不再把结果堆到页面最底部） */
function openPasswordsModal(data: any) {
    const old = document.querySelector('.modal-mask');
    if (old) old.remove();

    const items: any[] = Array.isArray(data?.items) ? data.items : [];
    let bodyHtml = '';
    if (data?.error) {
        bodyHtml = `<div class="modal-empty">${escapeHtml(data.error)}</div>`;
    } else if (!items.length) {
        bodyHtml = `<div class="modal-empty">本地没有找到包含密码的 WiFi 配置。</div>`;
    } else {
        bodyHtml = `
            <div class="modal-list">
                <table class="tbl">
                    <thead><tr><th>SSID</th><th>密码</th><th style="width:64px"></th></tr></thead>
                    <tbody>
                    ${items.map((w, i) => {
                        const weak = wifiPasswordWeak(w.password);
                        return `
                        <tr data-f="${escapeHtml(w.ssid)} ${weak ? '弱密码' : ''}">
                            <td class="strong">${escapeHtml(w.ssid)}</td>
                            <td class="mono pwd-text">${escapeHtml(w.password)}${weak ? ' <span class="pill pill-bad">弱密码</span>' : ''}</td>
                            <td class="t-r"><button class="btn btn-sm" data-modal-copy="${i}">复制</button></td>
                        </tr>`;
                    }).join('')}
                    </tbody>
                </table>
            </div>`;
    }

    const mask = document.createElement('div');
    mask.className = 'modal-mask';
    mask.innerHTML = `
        <div class="modal" role="dialog" aria-modal="true">
            <div class="modal-head">
                <b>已保存的 WiFi 密码</b>
                <span class="dim">${items.length} 个</span>
                <button class="btn btn-sm modal-close" aria-label="关闭">关闭</button>
            </div>
            ${bodyHtml}
        </div>`;
    (document.getElementById('app') || document.body).appendChild(mask);

    const close = () => {
        mask.remove();
        document.removeEventListener('keydown', onKey, true);
    };
    const onKey = (e: KeyboardEvent) => { if (e.key === 'Escape') close(); };
    document.addEventListener('keydown', onKey, true);
    mask.addEventListener('click', (e) => { if (e.target === mask) close(); });
    mask.querySelector('.modal-close')!.addEventListener('click', close);
    mask.querySelectorAll<HTMLButtonElement>('[data-modal-copy]').forEach((btn) => {
        btn.addEventListener('click', async () => {
            const w = items[Number(btn.dataset.modalCopy)];
            if (!w) return;
            try {
                await navigator.clipboard.writeText(w.password);
                btn.textContent = '已复制';
                setTimeout(() => { btn.textContent = '复制'; }, 1500);
            } catch {
                btn.textContent = '失败';
            }
        });
    });
}

/** 静默刷新时页头的小提示（不打断阅读） */
function showWifiSyncing(on: boolean) {
    let tip = document.getElementById('wifi-syncing');
    if (on) {
        if (!tip) {
            const head = document.querySelector('#page .page-head .stamp');
            if (!head) return;
            tip = document.createElement('span');
            tip.id = 'wifi-syncing';
            tip.className = 'sync-tip';
            tip.innerHTML = '<i class="sync-dot"></i>同步中…';
            head.insertAdjacentElement('afterend', tip);
        }
    } else if (tip) {
        tip.remove();
    }
}

/** 加载当前连接、已保存网络与附近扫描（自动执行，不需要用户先点按钮） */
async function loadWifi(btn: HTMLButtonElement | null) {
    if (btn) btn.disabled = true;
    progressStart();
    showWifiSyncing(true);
    const near = $('#wifi-near');
    const saved = $('#wifi-saved');
    if (!wifiState.current) {
        const cur = $('#wifi-current');
        if (cur) cur.innerHTML = skeletonRows(1);
        if (near) near.innerHTML = skeletonRows(4);
        if (saved) saved.innerHTML = skeletonRows(3);
    }
    try {
        const [curRaw, savedRaw, scanRaw, chanRaw, prioRaw, autoRaw] = await Promise.all([
            GetWiFiCurrentJSON(),
            GetWiFiListJSON(),
            GetWiFiScanJSON(),
            WiFiChannelAnalysisJSON(),
            GetWiFiPrioritiesJSON().catch(() => '[]'),
            WiFiAutoOptimizePreviewJSON().catch(() => ''),
        ]);
        try {
            const prioList = JSON.parse(prioRaw);
            const map: Record<string, any> = {};
            if (Array.isArray(prioList)) {
                for (const p of prioList) {
                    if (p && p.name) map[p.name] = p;
                }
            }
            wifiState.priorities = map;
        } catch {
            wifiState.priorities = {};
        }
        wifiState.current = JSON.parse(curRaw);
        const savedParsed = JSON.parse(savedRaw);
        wifiState.saved = Array.isArray(savedParsed) ? savedParsed : [];
        const scanParsed = JSON.parse(scanRaw);
        wifiState.scan = Array.isArray(scanParsed) ? scanParsed : [];
        try {
            wifiState.channel = JSON.parse(chanRaw);
        } catch {
            wifiState.channel = null;
        }
        try {
            wifiState.autoPreview = autoRaw ? JSON.parse(autoRaw) : null;
        } catch {
            wifiState.autoPreview = null;
        }
        if (!wifiState.router) {
            RouterInfoJSON().then((r) => {
                try {
                    wifiState.router = JSON.parse(r);
                    if (wifiState.channel) renderWifiChannel();
                } catch { /* ignore */ }
            }).catch(() => {});
        }
    } catch (err) {
        $('#wifi-current').innerHTML = errorBox('无法读取 WiFi 状态', String(err));
        if (near) near.innerHTML = blank('扫描失败', '请确认无线网卡已启用，并处于有信号覆盖的位置。');
        if (saved) saved.innerHTML = '';
        return;
    } finally {
        if (btn) btn.disabled = false;
        progressDone();
        showWifiSyncing(false);
    }
    renderWifiAll();
}

/** 全部重绘（保留当前展开/选择状态） */
function renderWifiAll() {
    renderWifiCurrentCard();
    renderWifiChannel();
    renderWifiNear();
    renderWifiSaved();
}

function renderWifiCurrentCard() {
    const el = $('#wifi-current');
    if (!el) return;
    const cur = wifiState.current || {};
    const ssid = cur.ssid || '';
    const connected = !!ssid && !!cur.device;
    if (!connected) {
        el.innerHTML = `
            <div class="answer warn">
                <span class="answer-dot"></span>
                <span class="answer-main">
                    <b>当前未连接 WiFi</b>
                    <span>可在下方选择附近网络连接，或使用已保存的网络。</span>
                </span>
            </div>`;
        return;
    }
    const sig = Number(cur.signal) || 0;
    const sigLabel = sig >= 75 ? '信号强' : sig >= 50 ? '信号一般' : sig > 0 ? '信号弱' : '';
    const extras: string[] = [`设备 ${escapeHtml(cur.device || '—')}`];
    if (cur.ip) extras.push(`IP ${escapeHtml(String(cur.ip))}`);
    if (cur.gateway) extras.push(`网关 ${escapeHtml(String(cur.gateway))}`);
    el.innerHTML = `
        <div class="answer">
            <span class="answer-dot"></span>
            <span class="answer-main">
                <b>${escapeHtml(ssid)}</b>
                <span>已连接 · ${extras.join(' · ')}</span>
            </span>
            <span class="answer-stat">${signalBars(cur.signal)}<em style="margin-left:8px">${escapeHtml(String(cur.signal || '—'))}%</em><i>${sigLabel || '信号强度'}</i></span>
            <button class="btn btn-danger" id="btn-disconnect-cur" style="margin-left:12px">断开连接</button>
        </div>`;

    const btn = document.getElementById('btn-disconnect-cur') as HTMLButtonElement | null;
    if (btn) {
        btn.addEventListener('click', async () => {
            btn.disabled = true;
            const m = openModal(`断开 ${ssid}`, `
                <div class="modal-state">
                    <span class="spinner"></span>
                    <div><b>正在断开</b><span>${escapeHtml(ssid)}</span></div>
                </div>`);
            let out = '';
            try {
                const target = cur.name || cur.ssid;
                out = await DisconnectWiFi(target);
            } catch (err) {
                out = `[错误] ${String(err)}`;
            }
            m.body.innerHTML = wifiResultHtml(out, !out.includes('[错误]')) + `
                <div class="modal-actions"><button class="btn btn-solid" data-close>完成</button></div>`;
            m.body.querySelector('[data-close]')!.addEventListener('click', m.close);
            btn.disabled = false;
            await new Promise((r) => setTimeout(r, 800));
            await loadWifi(null);
        });
    }
}

/** 打开路由器管理页并复制指引等“下一步”操作 */
async function openRouterAdmin() {
    let router = wifiState.router;
    if (!router) {
        try {
            router = JSON.parse(await RouterInfoJSON());
            wifiState.router = router;
        } catch { /* ignore */ }
    }
    if (!router || !router.url) {
        toast('未找到路由器管理地址', 'err');
        return;
    }
    await OpenURL(router.url);
    toast(`已在浏览器打开 ${router.url}`, 'info');
}

function copyText(text: string, okMsg: string) {
    navigator.clipboard.writeText(text).then(
        () => toast(okMsg, 'ok'),
        () => toast('复制失败，请手动选择文本复制', 'err'),
    );
}

/** 自动修改路由器信道的凭据弹窗 */
function openRouterAdminModal(band: string, target: number) {
    const router = wifiState.router;
    const gw = router?.gateway || '';
    const m = openModal(`自动修改 ${band} 信道为 ${target}`, `
        <div class="modal-form">
            <div class="next-hint" style="margin:0;color:var(--fg-2)">
                将尝试登录路由器管理页${gw ? `（${escapeHtml(gw)}）` : ''}，把 <b>${escapeHtml(band)}</b> 信道设置为 <b>${target}</b>。
            </div>
            <label class="modal-field">
                <span>路由器管理员账号</span>
                <input type="text" id="ra-user" value="admin" autocomplete="off"/>
            </label>
            <label class="modal-field">
                <span>路由器管理员密码（通常印在路由器背面标签）</span>
                <input type="password" id="ra-pass" placeholder="输入管理员密码" autocomplete="off"/>
            </label>
            <div class="next-hint dim" style="margin:0">
                凭据只发送给局域网内的路由器，不保存、不上传。若自动适配失败，会自动提示改用浏览器手动修改。
            </div>
            <div class="modal-actions" style="padding:6px 0 0;border:0">
                <button class="btn btn-solid" id="ra-go">确认修改</button>
                <button class="btn" id="ra-cancel">取消</button>
            </div>
        </div>`);
    const user = m.body.querySelector<HTMLInputElement>('#ra-user')!;
    const pass = m.body.querySelector<HTMLInputElement>('#ra-pass')!;
    setTimeout(() => pass.focus(), 30);
    m.body.querySelector('#ra-cancel')!.addEventListener('click', m.close);
    let busy = false;
    const go = async () => {
        if (busy) return;
        busy = true;
        const goBtn = m.body.querySelector<HTMLButtonElement>('#ra-go')!;
        goBtn.disabled = true;
        m.body.innerHTML = `
            <div class="modal-state">
                <span class="spinner"></span>
                <div><b>正在修改路由器信道</b><span>登录路由器并设置 ${band} 信道为 ${target}，可能需要几秒…</span></div>
            </div>`;
        let data: any;
        try {
            data = JSON.parse(await RouterSetChannelJSON(user.value.trim(), pass.value, band, target));
        } catch (err) {
            data = { ok: false, message: String(err), steps: [] };
        }
        const steps: string[] = Array.isArray(data?.steps) ? data.steps : [];
        const ok = !!data?.ok;
        m.body.innerHTML = `
            <div class="modal-result ${ok ? '' : 'bad'}">
                <div class="answer ${ok ? '' : 'bad'}" style="margin:4px 0 8px">
                    <span class="answer-dot"></span>
                    <span class="answer-main">
                        <b>${ok ? '信道修改成功' : '未能自动修改'}</b>
                        <span>${escapeHtml(data?.message || '')}</span>
                    </span>
                </div>
                ${steps.length ? `
                <div class="rows">
                    ${steps.map((s) => `
                        <div class="row" style="grid-template-columns:76px minmax(0,1fr)">
                            <span><span class="pill ${ok && s.includes('成功') ? 'pill-ok' : 'pill-off'}">${ok && s.includes('成功') ? '完成' : '步骤'}</span></span>
                            <span class="c c-wrap">${escapeHtml(s)}</span>
                        </div>`).join('')}
                </div>` : ''}
            </div>
            <div class="modal-actions">
                <button class="btn btn-solid" data-close>完成</button>
                ${!ok ? `<button class="btn" id="ra-manual">打开路由器管理页手动修改</button>` : ''}
            </div>`;
        m.body.querySelector('[data-close]')!.addEventListener('click', m.close);
        const manual = m.body.querySelector<HTMLButtonElement>('#ra-manual');
        if (manual) manual.addEventListener('click', () => { m.close(); void openRouterAdmin(); });
        busy = false;
        if (ok) {
            toast(`已将 ${band} 信道改为 ${target}`, 'ok');
            await new Promise((r) => setTimeout(r, 1500));
            await loadWifi(null);
        }
    };
    m.body.querySelector('#ra-go')!.addEventListener('click', go);
    pass.addEventListener('keydown', (e) => { if (e.key === 'Enter') void go(); });
}

/** 信道分析：占用柱状图 + 优化建议 + 下一步可执行操作 + 同 SSID 节点选择 */
function renderWifiChannel() {
    const el = $('#wifi-channel');
    if (!el) return;
    const data = wifiState.channel;
    if (!data) {
        el.innerHTML = '';
        return;
    }
    const advice: any[] = Array.isArray(data.advice) ? data.advice : [];
    const scores: any[] = Array.isArray(data.scores) ? data.scores : [];
    const aps: any[] = Array.isArray(data.aps) ? data.aps : [];
    const overall = data.overall || 'ok';
    const verdictPill: Record<string, string> = { ok: 'pill-ok', warn: 'pill-off', improve: 'pill-bad' };
    const verdictText: Record<string, string> = { ok: '良好', warn: '注意', improve: '可优化' };

    // 验证用户“我已改好，重新检测”
    if (wifiState.verifyPending) {
        const v = wifiState.verifyPending;
        wifiState.verifyPending = null;
        const curBandAdvice = advice.find((a) => a.band === v.band);
        const nowCh = curBandAdvice ? Number(curBandAdvice.current) || 0 : 0;
        if (nowCh === 0) {
            toast(`当前未连接 ${v.band} 网络，无法验证；请确认已连接该频段`, 'info');
        } else if (nowCh !== v.from) {
            if (v.recommended.includes(nowCh)) {
                toast(`已生效：${v.band} 信道已切到推荐的 ${nowCh}`, 'ok');
            } else {
                toast(`${v.band} 信道已变为 ${nowCh}`, 'ok');
            }
        } else {
            toast(`尚未检测到变化：${v.band} 信道仍为 ${nowCh}`, 'info');
        }
    }

    // 每个频段的信道柱状图
    const chartFor = (band: string) => {
        let list = scores.filter((x) => x.band === band);
        if (band === '5G') {
            list = list.filter((x) => x.networks > 0 || x.recommended || x.current);
        }
        if (!list.length) return '';
        const maxScore = Math.max(20, ...list.map((x) => Number(x.score) || 0));
        return `
            <div class="chan-chart" data-band="${band}">
                ${list.map((x) => {
                    const h = Math.max(4, Math.round(((Number(x.score) || 0) / maxScore) * 56));
                    const cls = x.current ? 'current' : x.recommended ? 'recommended' : (x.networks > 0 ? 'busy' : '');
                    return `
                        <div class="chan-col ${cls}" title="${band} 信道 ${x.channel} · 干扰分 ${x.score}（不含自家路由器）· ${x.networks} 个网络${x.current ? ' · 当前' : ''}${x.recommended ? ' · 推荐' : ''}">
                            <span class="chan-bar" style="height:${h}px"></span>
                            <span class="chan-num">${x.channel}</span>
                            <span class="chan-tip">${x.score}</span>
                        </div>`;
                }).join('')}
            </div>`;
    };

    // 待办步骤（只针对需要调整的频段）
    const todoBands = advice.filter((a) => a.violation !== true && (a.verdict === 'improve' || a.verdict === 'warn') && Number(a.current) > 0 && Number(a.current) === Number(data.currentChannel));
    const router = wifiState.router;
    const routerUrl = router?.url || (data.currentChannel ? `http://${router?.gateway || '路由器网关'}` : '');

    // 可切换的同名 5G 已保存网络（当当前在 2.4G 且 5G 有扫描到时）
    const curBand = data.currentBand || '';
    const curSSID = data.currentSSID || '';
    const fiveGCandidates: any[] = [];
    if (curBand === '2.4G') {
        for (const s of wifiState.saved) {
            const ssid = s.ssid || s.name;
            if (!ssid || ssid === curSSID) continue;
            if (!/-5G$|_5G$|5G$/i.test(ssid)) continue;
            const inScan = wifiState.scan.some((n) => n.ssid === ssid);
            if (inScan) fiveGCandidates.push(s);
        }
    }

    // 已保存网络里带宽更宽 / 估算吞吐更高的 AP（可直接切换）
    const fasterAPs: any[] = Array.isArray(data.fasterAPs) ? data.fasterAPs : [];

    // 只有确实存在“可自动执行的优化”时才显示「一键优化」按钮：
    // 信道看起来最优（或问题只能去路由器上改）时，不显示一个点了也没用的按钮
    const plannedSteps = ((wifiState.autoPreview?.steps || []) as any[]).filter((s) => s && s.status === 'planned');
    const hasAutoAction = plannedSteps.length > 0;
    const autoTitle = hasAutoAction
        ? `将自动执行：${plannedSteps.map((s) => s.title).join('、')}`
        : '自动执行本机能做的优化：切 5G 频段、锁定最佳节点、关闭 WiFi 省电';

    el.innerHTML = `
        <div class="sec">
            <h2>信道优化</h2>
            <span class="chan-verdict"><span class="pill ${verdictPill[overall] || 'pill-off'}">${verdictText[overall] || '良好'}</span></span>
        </div>
        <div class="chan-card">
            <div class="chan-top">
                <div class="chan-summary">${escapeHtml(data.summary || '')}</div>
                ${hasAutoAction ? `<button class="btn btn-solid" id="btn-auto-opt" title="${escapeHtml(autoTitle)}">一键优化${plannedSteps.length > 1 ? ` (${plannedSteps.length})` : ''}</button>` : ''}
            </div>
            <div class="chan-band-row">
                <div class="chan-band">
                    <div class="chan-band-head"><b>2.4G</b><span class="dim">信道 1 – 13</span></div>
                    ${chartFor('2.4G')}
                </div>
                <div class="chan-band">
                    <div class="chan-band-head"><b>5G</b><span class="dim">仅显示有网络/推荐/当前信道</span></div>
                    ${chartFor('5G') || '<div class="dim chan-empty">附近没有 5G 网络</div>'}
                </div>
            </div>
            <div class="chan-legend">
                <span><i class="lg current"></i>当前信道</span>
                <span><i class="lg recommended"></i>推荐信道</span>
                <span><i class="lg busy"></i>有网络占用</span>
                <span class="dim">干扰分只统计邻居网络，自家路由器不算干扰</span>
            </div>
            <div class="chan-advice-list">
                ${advice.map((a) => `
                    <div class="chan-advice chan-${a.verdict || 'ok'}">
                        <div class="chan-advice-head">
                            <span class="pill ${verdictPill[a.verdict] || 'pill-off'}">${verdictText[a.verdict] || '良好'}</span>
                            <b>${escapeHtml(a.band)}</b>
                            ${a.current ? `<span class="dim">${a.current === Number(data.currentChannel) ? '当前信道' : '路由器信道'} ${a.current}</span>` : ''}
                            ${Array.isArray(a.recommended) && a.recommended.length ? `<span class="chan-rec">推荐 ${a.recommended.join(' / ')}</span>` : ''}
                            ${a.width ? `<span class="chan-rec" title="当前该频段的信道带宽（决定理论速率上限）">带宽 ${escapeHtml(String(a.width))}MHz${Number(a.width) < 80 ? '（偏窄）' : ''}</span>` : ''}
                        </div>
                        <div class="chan-advice-reason">${escapeHtml(a.reason || '')}</div>
                        <div class="chan-advice-suggest">${escapeHtml(a.suggestion || '')}</div>
                    </div>`).join('')}
            </div>

            ${todoBands.length ? `
            <div class="next-steps">
                <div class="next-head">下一步怎么做</div>
                <ol class="next-list">
                    ${todoBands.map((a) => {
                        const target = (a.recommended || [])[0] || '';
                        return `<li>
                            <b>${escapeHtml(a.band)}</b>：打开路由器管理页 → 无线设置 → 把 <b>${a.band}</b> 信道由 <span class="mono">${escapeHtml(String(a.current))}</span> 改为 <span class="mono next-target">${escapeHtml(String(target))}</span> 并保存。
                        </li>`;
                    }).join('')}
                    <li>改完回来后点「我已改好，重新检测」，会自动核对是否生效。</li>
                </ol>
                <div class="next-actions">
                    <button class="btn btn-solid" id="btn-open-router">打开路由器管理页${routerUrl ? `（${escapeHtml(routerUrl.replace(/^https?:\/\//, ''))}）` : ''}</button>
                    ${todoBands.map((a) => `
                        <button class="btn btn-solid" data-auto-chan-band="${escapeHtml(a.band)}" data-auto-chan-target="${(a.recommended || [])[0] || ''}">自动修改 ${escapeHtml(a.band)} 信道为 ${(a.recommended || [])[0] || ''}</button>`).join('')}
                    <button class="btn" id="btn-copy-guide">复制操作指引</button>
                    ${todoBands.map((a) => {
                        return `<button class="btn" data-verify-band="${escapeHtml(a.band)}" data-from="${a.current}" data-rec="${escapeHtml((a.recommended || []).join(','))}">我已改好，重新检测</button>`;
                    }).join('')}
                </div>
                <div class="next-hint dim">路由器后台账号密码通常印在路由器背面标签；登录后找「无线设置 / Wi-Fi 设置 / WLAN」即可改信道，保存后通常几秒内生效。</div>
                ${router?.title ? `<div class="next-hint dim">已识别网关页面：${escapeHtml(router.title)}</div>` : ''}
            </div>` : `
            <div class="next-steps next-ok">
                <div class="next-head">已是最优配置</div>
                <div class="next-hint dim">当前信道没有明显干扰，不需要修改路由器设置。</div>
            </div>`}

            ${fiveGCandidates.length ? `
            <div class="next-steps">
                <div class="next-head">立即提速：切换到 5G 频段</div>
                <div class="next-hint dim">当前连接在 2.4G，且 2.4G 信道拥挤。同一路由器有可用的 5G 网络，切换后速度与稳定性通常明显更好。</div>
                <div class="next-actions">
                    ${fiveGCandidates.map((s) => `<button class="btn btn-solid" data-switch-5g="${escapeHtml(s.name)}">切换到 ${escapeHtml(s.ssid || s.name)}</button>`).join('')}
                </div>
            </div>` : ''}

            ${fasterAPs.length ? `
            <div class="next-steps">
                <div class="next-head">立即提速：切换到更宽带宽的网络</div>
                <div class="next-hint dim">当前 ${escapeHtml(data.currentSSID || '')} 只有 ${data.currentWidth ? escapeHtml(String(data.currentWidth)) + 'MHz' : '较窄带宽'}（理论速率受 AP 带宽限制，与信号强弱无关）。以下是已保存且带宽更宽、估算吞吐更高的网络：</div>
                <div class="next-actions">
                    ${fasterAPs.map((f) => `<button class="btn btn-solid" data-switch-faster="${escapeHtml(f.ssid)}">切换到 ${escapeHtml(f.ssid)}（${Number(f.width) || '?'}MHz · ${Number(f.signal) || 0}% · ≈${Number(f.estMbps) || 0} Mbps）</button>`).join('')}
                </div>
            </div>` : ''}

            ${data.currentBSSIDLocked ? `
            <div class="next-steps">
                <div class="next-head">已锁定节点 <span class="mono">${escapeHtml(data.currentBSSIDLocked)}</span></div>
                <div class="next-hint dim">当前连接固定使用这个 AP。如果有更合适的节点或想恢复自动漫游，可以取消锁定。</div>
                <div class="next-actions">
                    <button class="btn" id="btn-unlock-bssid">取消锁定</button>
                </div>
            </div>` : ''}

            ${aps.length > 1 ? `
            <div class="chan-aps">
                <div class="chan-aps-head">同一网络「${escapeHtml(data.currentSSID || '')}」的可用节点</div>
                ${aps.map((a) => `
                    <div class="chan-ap ${a.isCurrent ? 'is-cur' : ''}">
                        <span class="dot ${a.isCurrent ? 'dot-up' : 'dot-down'}"></span>
                        <span class="mono chan-ap-ssid">${escapeHtml(a.ssid)}</span>
                        <span class="mono dim">信道 ${a.channel} · ${escapeHtml(a.band || '')}${a.width ? ` · ${a.width}MHz` : ''}</span>
                        <span class="mono">${a.signal}%${a.estMbps ? ` · ≈${a.estMbps}Mbps` : ''}</span>
                        ${a.best ? '<span class="pill pill-ok">最佳节点</span>' : ''}
                        <span class="chan-ap-actions">
                            ${a.isCurrent
                                ? `<span class="dim">当前节点</span>`
                                : `<button class="btn btn-sm" data-lock-bssid="${escapeHtml(a.bssid)}">锁定此节点</button>`}
                        </span>
                    </div>`).join('')}
                <div class="chan-ap-note dim">锁定节点后，系统会固定使用该 AP 的 BSSID，避免在多个同名 AP 之间来回切换。</div>
            </div>` : ''}
        </div>`;

    // 一键优化（直接执行本机可做的动作）
    const autoBtn = document.getElementById('btn-auto-opt') as HTMLButtonElement | null;
    if (autoBtn) {
        autoBtn.addEventListener('click', async () => {
            autoBtn.disabled = true;
            const m = openModal('一键优化', `
                <div class="modal-state">
                    <span class="spinner"></span>
                    <div><b>正在优化</b><span>检查 5G 频段、信道带宽（20/40/80MHz）、最佳接入节点与 WiFi 省电设置…</span></div>
                </div>`);
            let data: any;
            try {
                data = JSON.parse(await WiFiAutoOptimizeJSON());
            } catch (err) {
                m.body.innerHTML = wifiResultHtml(`[错误] ${String(err)}`, false) + `
                    <div class="modal-actions"><button class="btn btn-solid" data-close>完成</button></div>`;
                m.body.querySelector('[data-close]')!.addEventListener('click', m.close);
                autoBtn.disabled = false;
                return;
            }
            const steps: any[] = Array.isArray(data?.steps) ? data.steps : [];
            const pillBy: Record<string, string> = { ok: 'pill-ok', planned: 'pill-off', skip: 'pill-off', warn: 'pill-off', err: 'pill-bad' };
            const labelBy: Record<string, string> = { ok: '已执行', planned: '待执行', skip: '无需改动', warn: '部分完成', err: '失败' };
            const anyOk = steps.some((x: any) => x.status === 'ok' || x.status === 'warn');
            const anyErr = steps.some((x: any) => x.status === 'err');
            m.body.innerHTML = `
                <div class="modal-result ${anyErr ? 'bad' : ''}">
                    <div class="rows">
                        ${steps.map((x: any) => `
                            <div class="row" style="grid-template-columns:64px 132px minmax(0,1fr);align-items:start;padding:6px 0">
                                <span><span class="pill ${pillBy[x.status] || 'pill-off'}">${labelBy[x.status] || escapeHtml(x.status || '')}</span></span>
                                <span class="strong">${escapeHtml(x.title || '')}</span>
                                <span class="c-wrap diag-sum">${escapeHtml(x.detail || '')}</span>
                            </div>`).join('')}
                    </div>
                </div>
                <div class="modal-actions">
                    <span class="dim" style="flex:1;font-size:12px;align-self:center">${escapeHtml(data?.summary || '')}</span>
                    <button class="btn btn-solid" data-close>完成</button>
                </div>`;
            m.body.querySelector('[data-close]')!.addEventListener('click', m.close);
            autoBtn.disabled = false;
            if (anyOk) {
                toast('已完成本地优化', 'ok');
                await new Promise((r) => setTimeout(r, 1200));
                await loadWifi(null);
            }
        });
    }

    // 自动改信道：弹窗输入路由器管理员账号密码
    el.querySelectorAll<HTMLButtonElement>('[data-auto-chan-band]').forEach((btn) => {
        btn.addEventListener('click', () => {
            const band = btn.dataset.autoChanBand!;
            const target = Number(btn.dataset.autoChanTarget || '0');
            if (!target) return;
            openRouterAdminModal(band, target);
        });
    });

    // 打开路由器管理页
    const openBtn = document.getElementById('btn-open-router');
    if (openBtn) openBtn.addEventListener('click', () => { void openRouterAdmin(); });

    // 复制指引
    const copyBtn = document.getElementById('btn-copy-guide');
    if (copyBtn) {
        copyBtn.addEventListener('click', () => {
            const lines: string[] = [];
            lines.push(`路由器管理页：${routerUrl || '默认网关地址'}`);
            for (const a of todoBands) {
                const target = (a.recommended || [])[0] || '';
                lines.push(`1. 打开路由器管理页，登录后进入「无线设置」`);
                lines.push(`2. 把 ${a.band} 信道从 ${a.current} 改为 ${target}，保存`);
                break;
            }
            lines.push('3. 回到工具点「我已改好，重新检测」确认生效');
            copyText(lines.join('\n'), '操作指引已复制');
        });
    }

    // 重新检测
    el.querySelectorAll<HTMLButtonElement>('[data-verify-band]').forEach((btn) => {
        btn.addEventListener('click', async () => {
            const band = btn.dataset.verifyBand!;
            const from = Number(btn.dataset.from);
            const rec = (btn.dataset.rec || '').split(',').map((x) => Number(x)).filter((x) => x > 0);
            wifiState.verifyPending = { band, from, recommended: rec };
            btn.disabled = true;
            await loadWifi(null);
        });
    });

    // 切换到更宽带宽的网络
    el.querySelectorAll<HTMLButtonElement>('[data-switch-faster]').forEach((btn) => {
        btn.addEventListener('click', () => {
            const ssid = btn.dataset.switchFaster!;
            const w = wifiState.saved.find((x) => (x.ssid || x.name) === ssid || x.name === ssid);
            if (w) void connectSaved(w, btn);
        });
    });

    // 切换到 5G
    el.querySelectorAll<HTMLButtonElement>('[data-switch-5g]').forEach((btn) => {
        btn.addEventListener('click', () => {
            const name = btn.dataset.switch5g!;
            const w = wifiState.saved.find((x) => x.name === name);
            if (w) void connectSaved(w, btn);
        });
    });

    // 取消锁定
    const unlockBtn = document.getElementById('btn-unlock-bssid') as HTMLButtonElement | null;
    if (unlockBtn) {
        unlockBtn.addEventListener('click', async () => {
            unlockBtn.disabled = true;
            try {
                const out = await WiFiLockBSSIDJSON('');
                const ok = !out.includes('[错误]');
                toast(ok ? '已取消节点锁定' : (out.replace(/^\[错误\]\s*/, '') || '取消失败'), ok ? 'ok' : 'err');
            } catch (err) {
                toast('取消失败: ' + String(err), 'err');
            }
            await new Promise((r) => setTimeout(r, 1000));
            await loadWifi(null);
        });
    }

    // 绑定锁定节点按钮
    el.querySelectorAll<HTMLButtonElement>('[data-lock-bssid]').forEach((btn) => {
        btn.addEventListener('click', async () => {
            const bssid = btn.dataset.lockBssid!;
            btn.disabled = true;
            try {
                const out = await WiFiLockBSSIDJSON(bssid);
                const ok = !out.includes('[错误]');
                toast(ok ? '已锁定到最佳节点' : (out.replace(/^\[错误\]\s*/, '') || '锁定失败'), ok ? 'ok' : 'err');
            } catch (err) {
                toast('锁定失败: ' + String(err), 'err');
            }
            btn.disabled = false;
            await new Promise((r) => setTimeout(r, 1200));
            await loadWifi(null);
        });
    });
}

function renderWifiNear() {
    const el = $('#wifi-near');
    const countEl = $('#wifi-near-count');
    if (!el) return;
    const nets = groupScanResults(wifiState.scan);
    const curSsid = wifiState.current?.ssid || '';
    nets.sort((a, b) => {
        const aCur = a.ssid === curSsid || a.inUse ? 0 : 1;
        const bCur = b.ssid === curSsid || b.inUse ? 0 : 1;
        if (aCur !== bCur) return aCur - bCur;
        const aSaved = savedForSsid(a.ssid) ? 0 : 1;
        const bSaved = savedForSsid(b.ssid) ? 0 : 1;
        if (aSaved !== bSaved) return aSaved - bSaved;
        return Number(b.signal) - Number(a.signal);
    });
    if (countEl) countEl.textContent = String(nets.length);
    if (!nets.length) {
        el.innerHTML = blank('没有扫描到 WiFi', '请确认无线网卡已启用，并处于有信号覆盖的位置。');
        return;
    }
    const NEAR_LIMIT = 6;
    const shownNets = wifiState.showAllNear ? nets : nets.slice(0, NEAR_LIMIT);
    const cols = 'minmax(0,1fr) 104px 78px 92px 62px';
    el.innerHTML = `
        <div class="row row-head" style="grid-template-columns:${cols}">
            <span>网络</span><span class="c-r">信号</span><span class="c-r">信道</span><span class="c-r">安全</span><span class="c-r">操作</span>
        </div>
        ${shownNets.map((n) => {
            const connected = n.ssid === curSsid || n.inUse;
            const saved = savedForSsid(n.ssid);
            const sec = wifiSecurityLabel(n.security);
            return `
            <div class="row" data-f="${escapeHtml(n.ssid)} ${escapeHtml(n.security || '')}" style="grid-template-columns:${cols}">
                <span class="c iface-cell">
                    <span class="dot ${connected ? 'dot-up' : 'dot-down'}"></span>
                    <span class="wifi-name" title="${escapeHtml(n.ssid)}">${escapeHtml(n.ssid)}</span>
                    ${connected
                        ? `<span class="wifi-badge wifi-badge-on">已连接</span>`
                        : saved ? `<span class="wifi-badge">已保存</span>` : ''}
                </span>
                <span class="c c-r wifi-signal">${signalBars(n.signal)}<span class="mono">${escapeHtml(String(n.signal))}%</span></span>
                <span class="c c-r mono wifi-chan">${escapeHtml(channelLabel(n.channel))}<i>${escapeHtml(wifiBand(n.channel) || '')}</i></span>
                <span class="c c-r wifi-sec ${sec === '开放' ? 'wifi-sec-open' : ''}">${escapeHtml(sec)}</span>
                <span class="c c-r">
                    ${connected
                        ? `<span class="dim">—</span>`
                        : `<button class="btn btn-sm" data-connect="${escapeHtml(n.ssid)}">连接</button>`}
                </span>
            </div>`;
        }).join('')}
        ${nets.length > NEAR_LIMIT ? `
        <div class="row row-more">
            <button class="btn btn-sm" id="btn-toggle-near">${wifiState.showAllNear ? '收起' : `显示全部 ${nets.length} 个`}</button>
        </div>` : ''}
    `;
    el.querySelectorAll<HTMLButtonElement>('[data-connect]').forEach((btn) => {
        btn.addEventListener('click', () => {
            const ssid = btn.dataset.connect!;
            const saved = savedForSsid(ssid);
            if (saved) {
                void connectSaved(saved, btn);
            } else {
                const net = nets.find((n) => n.ssid === ssid);
                openJoinModal(ssid, wifiSecurityLabel(net?.security || '') === '开放');
            }
        });
    });
    const nearToggle = document.getElementById('btn-toggle-near') as HTMLButtonElement | null;
    if (nearToggle) {
        nearToggle.addEventListener('click', () => {
            wifiState.showAllNear = !wifiState.showAllNear;
            renderWifiNear();
        });
    }
}

/** 自动连接优先级预设等级（值 → 文案），与 NetworkManager 的 autoconnect-priority 对应 */
const PRIO_LEVELS: { v: string; l: string }[] = [
    { v: '99', l: '最高 · 99' },
    { v: '20', l: '高 · 20' },
    { v: '0', l: '普通 · 0' },
    { v: '-20', l: '低 · -20' },
    { v: 'off', l: '不自动连接' },
];

function prioDisplay(v: string): { text: string; cls: string } {
    if (v === 'off') return { text: '不自动连接', cls: 'prio-off' };
    const n = Number(v);
    if (n >= 99) return { text: `最高 ${n}`, cls: 'prio-high' };
    if (n > 0) return { text: `高 ${n}`, cls: 'prio-high' };
    if (n === 0) return { text: '普通 0', cls: '' };
    return { text: `低 ${n}`, cls: 'prio-low' };
}

/** 浮层菜单：选优先级（锚点在按钮下方/上方，自动避让窗口边缘） */
function openPrioMenu(anchor: HTMLElement, curVal: string, curPrio: number, onPick: (v: string) => void) {
    document.querySelectorAll('.prio-menu').forEach((m) => m.remove());
    const levels = [...PRIO_LEVELS];
    if (!levels.some((l) => l.v === curVal)) levels.splice(3, 0, { v: curVal, l: `当前 · ${curPrio}` });
    const menu = document.createElement('div');
    menu.className = 'prio-menu';
    menu.innerHTML = levels.map((l) => `
        <button type="button" class="prio-item${l.v === curVal ? ' is-cur' : ''}" data-v="${l.v}">
            <span>${l.l}</span>${l.v === curVal ? '<i>✓</i>' : ''}
        </button>`).join('');
    (document.getElementById('app') || document.body).appendChild(menu);
    const z = autoUiZoom();
    const r = anchor.getBoundingClientRect();
    const vw = window.innerWidth / z;
    const vh = window.innerHeight / z;
    const rr = { left: r.left / z, right: r.right / z, top: r.top / z, bottom: r.bottom / z };
    const mw = menu.offsetWidth;
    const mh = menu.offsetHeight;
    menu.style.left = Math.max(12, Math.min(vw - mw - 12, rr.right - mw)) + 'px';
    let top = rr.bottom + 6;
    if (top + mh > vh - 12) top = Math.max(12, rr.top - mh - 6);
    menu.style.top = top + 'px';
    const close = () => {
        menu.remove();
        document.removeEventListener('mousedown', onDoc, true);
        document.removeEventListener('keydown', onKey, true);
    };
    const onDoc = (e: MouseEvent) => { if (!menu.contains(e.target as Node)) close(); };
    const onKey = (e: KeyboardEvent) => { if (e.key === 'Escape') close(); };
    document.addEventListener('mousedown', onDoc, true);
    document.addEventListener('keydown', onKey, true);
    menu.querySelectorAll<HTMLButtonElement>('.prio-item').forEach((it) => {
        it.addEventListener('click', () => {
            const v = it.dataset.v!;
            close();
            if (v !== curVal) onPick(v);
        });
    });
}

function renderWifiSaved() {
    const el = $('#wifi-saved');
    const countEl = $('#wifi-saved-count');
    if (!el) return;
    // 同一 SSID 只保留一个（优先已连接）
    const seen = new Map<string, any>();
    for (const w of wifiState.saved) {
        const key = w.ssid || w.name;
        const prev = seen.get(key);
        if (!prev || (w.active && !prev.active)) seen.set(key, w);
    }
    const list = Array.from(seen.values());
    if (countEl) countEl.textContent = String(list.length);
    if (!list.length) {
        el.innerHTML = blank('没有已保存的 WiFi', '连接过的 WiFi 会自动保存，下次可直接连接。');
        return;
    }
    const LIMIT = 5;
    const shown = wifiState.showAllSaved ? list : list.slice(0, LIMIT);
    const cols = 'minmax(0,1fr) 68px 108px 154px';
    el.innerHTML = `
        <div class="row row-head" style="grid-template-columns:${cols}">
            <span>网络</span><span class="c-r">状态</span><span class="c-r">优先级</span><span class="c-r">操作</span>
        </div>
        ${shown.map((w, idx) => {
            const ssid = w.ssid || w.name;
            const nameDiff = w.name && w.ssid && w.name !== w.ssid;
            const open = wifiState.openPass === ssid;
            const prioRec = wifiState.priorities[w.name];
            const prio = prioRec ? Number(prioRec.priority) || 0 : 0;
            const autoOn = prioRec ? prioRec.autoconnect !== false : true;
            const curVal = autoOn ? String(prio) : 'off';
            const pd = prioDisplay(curVal);
            return `
            <div class="row" data-f="${escapeHtml(ssid)} ${escapeHtml(w.name)}" style="grid-template-columns:${cols}">
                <span class="c iface-cell">
                    <span class="dot ${w.active ? 'dot-up' : 'dot-down'}"></span>
                    <span class="wifi-name">${escapeHtml(ssid)}</span>
                    ${nameDiff ? `<span class="dim wifi-conn-name">${escapeHtml(w.name)}</span>` : ''}
                </span>
                <span class="c c-r">
                    <span class="pill ${w.active ? 'pill-ok' : 'pill-off'}">${w.active ? '已连接' : '未连接'}</span>
                </span>
                <span class="c c-r">
                    <button type="button" class="prio-btn ${pd.cls}" data-prio-open="${escapeHtml(w.name)}"
                            title="自动连接优先级：数字越大越优先（相同则比最近使用时间）">
                        <span>${pd.text}</span>${svg(IC.chev, 'ico prio-chev')}
                    </button>
                </span>
                <span class="c c-r wifi-actions">
                    ${w.active
                        ? `<span class="dim">—</span>`
                        : `<button class="btn btn-sm" data-saved-connect="${escapeHtml(w.name)}">连接</button>`}
                    <button class="btn btn-sm" data-saved-pass="${escapeHtml(ssid)}" data-pass-idx="${idx}">${open ? '收起' : '查看密码'}</button>
                </span>
            </div>
            <div class="wifi-pwd-inline" id="wifi-pwd-inline-${idx}" ${open ? '' : 'hidden'}></div>`;
        }).join('')}
        ${list.length > LIMIT ? `
        <div class="row row-more">
            <button class="btn btn-sm" id="btn-toggle-saved">${wifiState.showAllSaved ? '收起' : `显示全部 ${list.length} 个`}</button>
        </div>` : ''}
        <div class="next-hint dim" style="margin-top:8px">
            自动连接优先级：数字越大越优先（相同时比最近使用时间）。开机或断线重连时，系统会挑可用网络中优先级最高的那个；设为「不自动连接」的网络只能手动连接。改完立即生效。
        </div>
    `;

    el.querySelectorAll<HTMLButtonElement>('[data-saved-connect]').forEach((btn) => {
        btn.addEventListener('click', () => {
            const name = btn.dataset.savedConnect!;
            const w = list.find((x) => x.name === name);
            if (w) void connectSaved(w, btn);
        });
    });
    const applyPrio = async (name: string, v: string) => {
        let res: any;
        try {
            if (v === 'off') {
                res = JSON.parse(await SetWiFiAutoConnectJSON(name, false));
            } else {
                const rec = wifiState.priorities[name];
                if (rec && rec.autoconnect === false) {
                    await SetWiFiAutoConnectJSON(name, true);
                }
                res = JSON.parse(await SetWiFiPriorityJSON(name, Number(v)));
            }
        } catch (err) {
            res = { ok: false, message: String(err) };
        }
        if (res?.ok) {
            toast(res.message || '已更新连接优先级', 'ok');
            await loadWifi(null);
        } else {
            toast(res?.message || '设置失败', 'err');
        }
    };

    el.querySelectorAll<HTMLButtonElement>('button[data-prio-open]').forEach((btn) => {
        btn.addEventListener('click', (e) => {
            e.stopPropagation();
            const name = btn.dataset.prioOpen!;
            const rec = wifiState.priorities[name];
            const prio = rec ? Number(rec.priority) || 0 : 0;
            const curVal = rec && rec.autoconnect === false ? 'off' : String(prio);
            openPrioMenu(btn, curVal, prio, (v) => { void applyPrio(name, v); });
        });
    });

    el.querySelectorAll<HTMLButtonElement>('[data-saved-pass]').forEach((btn) => {
        btn.addEventListener('click', async () => {
            const ssid = btn.dataset.savedPass!;
            const idx = btn.dataset.passIdx!;
            // 再点一次收起
            if (wifiState.openPass === ssid) {
                wifiState.openPass = '';
                renderWifiSaved();
                return;
            }
            wifiState.openPass = ssid;
            renderWifiSaved();
            let data = wifiState.passCache[ssid];
            if (!data) {
                data = JSON.parse(await GetWiFiPasswordJSON(ssid));
                wifiState.passCache[ssid] = data;
            }
            const slot = document.getElementById(`wifi-pwd-inline-${idx}`);
            if (!slot) return;
            if (!data || data.error || !data.password) {
                slot.innerHTML = `<div class="wifi-pwd-box wifi-pwd-empty">${escapeHtml(data?.error || '该 WiFi 没有保存密码，或使用企业级认证。')}</div>`;
                return;
            }
            slot.innerHTML = `
                <div class="wifi-pwd-box">
                    <span class="mut">密码</span>
                    <span class="mono pwd-text">${escapeHtml(data.password)}</span>
                    <button class="btn btn-sm" data-inline-copy>复制</button>
                </div>`;
            const copyBtn = slot.querySelector<HTMLButtonElement>('[data-inline-copy]');
            if (copyBtn) {
                copyBtn.addEventListener('click', async () => {
                    try {
                        await navigator.clipboard.writeText(data.password);
                        copyBtn.textContent = '已复制';
                        setTimeout(() => { copyBtn.textContent = '复制'; }, 1500);
                    } catch {
                        copyBtn.textContent = '失败';
                    }
                });
            }
        });
    });
    const toggle = document.getElementById('btn-toggle-saved') as HTMLButtonElement | null;
    if (toggle) {
        toggle.addEventListener('click', () => {
            wifiState.showAllSaved = !wifiState.showAllSaved;
            renderWifiSaved();
        });
    }
    applyFilter();
}

/* ============================================================
   页面 4 · 小工具
   ============================================================ */
type ToolId = 'target' | 'speed' | 'livespeed' | 'localports' | 'portscan' | 'trace' | 'dns' | 'whois' | 'lan' | 'traffic';

interface ToolMeta {
    id: ToolId;
    group: string;
    name: string;
    desc: string;
}

const TOOLS: ToolMeta[] = [
    { id: 'target', group: '诊断', name: '目标诊断', desc: '域名 / URL 一站式排查：DNS、延迟、端口、HTTPS 与证书' },
    { id: 'speed', group: '诊断', name: '网速测试', desc: '下载 10MB 测试文件，测量下载速度、延迟与抖动' },
    { id: 'livespeed', group: '诊断', name: '实时网速', desc: '每秒刷新当前网卡的即时上传/下载速率与走势图' },
    { id: 'localports', group: '端口', name: '本机端口', desc: '当前正在监听的 TCP 端口及对应进程' },
    { id: 'portscan', group: '端口', name: '端口扫描', desc: '探测指定主机端口的开放情况' },
    { id: 'trace', group: '网络', name: '路由追踪', desc: '查看数据包到目标主机经过的路由节点' },
    { id: 'dns', group: '网络', name: 'DNS 查询', desc: '查询指定域名与记录类型的解析结果' },
    { id: 'whois', group: '网络', name: 'Whois', desc: '查询域名注册商、有效期与 DNS 服务器' },
    { id: 'lan', group: '局域网', name: '局域网扫描', desc: '发现同一网段内在线的设备与主机名' },
    { id: 'traffic', group: '局域网', name: '接口流量', desc: '各网卡累计收发流量、错包与丢包统计' },
];

let activeTool: ToolId = 'target';

function openTools() {
    const page = $('#page');
    const groups: string[] = [];
    for (const t of TOOLS) if (!groups.includes(t.group)) groups.push(t.group);
    page.innerHTML = `
        ${pageHead('小工具', `<button class="btn" id="btn-tool-refresh">${svg(IC.navReset, 'ico ico-14')}刷新</button>`)}
        <div class="tools-layout">
            <nav class="tools-nav" id="tools-nav">
                ${groups.map((g) => `
                    <div class="tools-group">${escapeHtml(g)}</div>
                    ${TOOLS.filter((t) => t.group === g).map((t) => `
                        <button class="tool-btn ${t.id === activeTool ? 'active' : ''}" data-tool="${t.id}" title="${escapeHtml(t.desc)}">
                            <span class="tool-btn-name">${escapeHtml(t.name)}</span>
                        </button>`).join('')}
                `).join('')}
            </nav>
            <section class="tool-pane" id="tool-pane"></section>
        </div>
    `;

    page.querySelectorAll<HTMLButtonElement>('.tool-btn').forEach((btn) => {
        btn.addEventListener('click', () => {
            const id = btn.dataset.tool as ToolId;
            if (id === activeTool) return;
            activeTool = id;
            page.querySelectorAll('.tool-btn').forEach((b) => b.classList.toggle('active', (b as HTMLElement).dataset.tool === id));
            const content = document.querySelector<HTMLElement>('.content');
            if (content) content.scrollTop = 0;
            renderActiveTool();
        });
    });
    $('#btn-tool-refresh').addEventListener('click', () => renderActiveTool());
    renderActiveTool();
}

let liveTimer: number | null = null;
function stopLiveSpeed() {
    if (liveTimer !== null) {
        clearInterval(liveTimer);
        liveTimer = null;
    }
}

function renderActiveTool() {
    stopLiveSpeed();
    const t = TOOLS.find((x) => x.id === activeTool) || TOOLS[0];
    const pane = $('#tool-pane');
    if (!pane) return;
    pane.innerHTML = `
        <div class="tool-head">
            <h2>${escapeHtml(t.name)}</h2>
            <p>${escapeHtml(t.desc)}</p>
        </div>
        <div id="tool-form"></div>
        <div id="tool-result"></div>
    `;
    switch (t.id) {
        case 'target': toolTarget(); break;
        case 'speed': toolSpeed(); break;
        case 'livespeed': toolLiveSpeed(); break;
        case 'localports': toolLocalPorts(); break;
        case 'portscan': toolPortScan(); break;
        case 'trace': toolTrace(); break;
        case 'dns': toolDNS(); break;
        case 'whois': toolWhois(); break;
        case 'lan': toolLanScan(); break;
        case 'traffic': toolTraffic(); break;
    }
}

/* ---------- 小工具通用渲染片段 ---------- */
function fmtMs(v: any): string {
    const n = Number(v);
    if (!isFinite(n) || n <= 0) return '—';
    return n >= 100 ? `${Math.round(n)} ms` : `${n.toFixed(1)} ms`;
}

function fmtBytes(n: number): string {
    if (!isFinite(n) || n <= 0) return '0 B';
    const units = ['B', 'KB', 'MB', 'GB', 'TB'];
    let i = 0;
    let v = n;
    while (v >= 1024 && i < units.length - 1) { v /= 1024; i++; }
    return `${v.toFixed(i === 0 ? 0 : v >= 100 ? 0 : 1)} ${units[i]}`;
}

/** 2 列键值行 */
function kvRows(rows: [string, string][]): string {
    return `
        <div class="rows">
            ${rows.map(([k, v]) => `
                <div class="row kv-row" style="grid-template-columns:140px minmax(0,1fr)">
                    <span class="mut">${escapeHtml(k)}</span>
                    <span class="c c-wrap mono">${escapeHtml(v || '—')}</span>
                </div>`).join('')}
        </div>`;
}

/** 指标卡 */
function metricCards(items: { label: string; value: string; sub?: string }[]): string {
    return `
        <div class="metrics">
            ${items.map((m) => `
                <dl class="metric">
                    <dt>${escapeHtml(m.label)}</dt>
                    <dd>${escapeHtml(m.value)}${m.sub ? ` <small>${escapeHtml(m.sub)}</small>` : ''}</dd>
                </dl>`).join('')}
        </div>`;
}

function toolBlank(title: string, detail: string): string {
    return blank(title, detail);
}

/* ---------- 1. 目标诊断 ---------- */
function toolTarget() {
    const form = $('#tool-form');
    const result = $('#tool-result');
    form.innerHTML = `
        <div class="panel tool-form">
            <span class="field">
                <label>目标</label>
                <input type="text" id="tt-input" class="w-xl" placeholder="域名或 URL，如 baidu.com" autocomplete="off"/>
            </span>
            <button class="btn btn-solid" id="tt-go">开始诊断</button>
        </div>`;
    result.innerHTML = toolBlank('输入目标开始诊断', '一次检查：DNS 解析、Ping 延迟、80/443 端口、HTTPS 状态与 TLS 证书。');
    const input = $('#tt-input') as HTMLInputElement;
    const go = () => {
        const target = input.value.trim();
        if (!target) { input.focus(); return; }
        const btn = $('#tt-go') as HTMLButtonElement;
        runAction(btn, result, async () => {
            const data = JSON.parse(await DiagnoseTargetJSON(target));
            const verdictCls = data.verdict === 'fail' ? 'bad' : data.verdict === 'warn' ? 'warn' : '';
            const dns = data.dns || {};
            const ping = data.ping || {};
            const tcp: any[] = Array.isArray(data.tcp) ? data.tcp : [];
            const https = data.https || null;
            const http = data.http || null;
            const httpsOk = https && https.ok;
            const certWarn = https && https.certDaysLeft !== undefined && https.certDaysLeft < 14;

            result.innerHTML = `
                <div class="answer ${verdictCls}">
                    <span class="answer-dot"></span>
                    <span class="answer-main">
                        <b>${escapeHtml(data.summary || '诊断完成')}</b>
                        <span>${escapeHtml(data.target || target)}</span>
                    </span>
                    <span class="answer-stat"><em>${ping.reachable ? fmtMs(ping.avgMs) : '—'}</em><i>平均延迟</i></span>
                    <span class="answer-stat"><em>${httpsOk ? `HTTP ${https.status}` : '—'}</em><i>HTTPS</i></span>
                </div>

                <div class="sec"><h2>域名解析</h2></div>
                ${kvRows([
                    ['域名', data.host || ''],
                    ['IPv4', (dns.ipv4 || []).join(', ') || (dns.ok ? '无' : '—')],
                    ['IPv6', (dns.ipv6 || []).join(', ') || '无'],
                    ['解析耗时', fmtMs(dns.ms)],
                ])}
                ${!dns.ok ? `<div class="tool-note">${escapeHtml(dns.error || '域名解析失败')}</div>` : ''}

                <div class="sec"><h2>延迟与端口</h2></div>
                ${metricCards([
                    { label: 'Ping 延迟', value: ping.reachable ? fmtMs(ping.avgMs) : '不可达', sub: ping.reachable && ping.minMs ? `最低 ${fmtMs(ping.minMs)}` : '' },
                    { label: '丢包率', value: ping.loss || '—', sub: '3 次探测' },
                    { label: '开放端口', value: tcp.filter((c) => c.open).map((c) => c.port).join(', ') || '无', sub: `已测 ${tcp.length} 个` },
                ])}
                <div class="rows" style="margin-top:10px">
                    <table class="tbl">
                        <thead><tr><th style="width:100px">端口</th><th class="t-r">状态</th><th class="t-r">耗时</th></tr></thead>
                        <tbody>
                        ${tcp.map((c) => `
                            <tr>
                                <td class="mono strong">${escapeHtml(String(c.port))}</td>
                                <td class="t-r"><span class="pill ${c.open ? 'pill-ok' : 'pill-off'}">${c.open ? '开放' : '不通'}</span></td>
                                <td class="mono t-r">${escapeHtml(fmtMs(c.ms))}</td>
                            </tr>`).join('')}
                        </tbody>
                    </table>
                </div>

                <div class="sec"><h2>HTTPS 与证书</h2>${https ? `<span>${escapeHtml(https.tlsVersion || '')}</span>` : ''}</div>
                ${https ? (https.ok ? kvRows([
                    ['状态码', https.statusText || String(https.status)],
                    ['请求耗时', fmtMs(https.latencyMs)],
                    ['最终地址', https.finalUrl || ''],
                    ['重定向', (https.redirects || []).length ? (https.redirects || []).join(' → ') : '无'],
                    ['服务器', https.server || '—'],
                    ['证书主体', https.certSubject || '—'],
                    ['证书签发者', https.certIssuer || '—'],
                    ['证书有效期', https.certNotBefore && https.certNotAfter ? `${https.certNotBefore} 至 ${https.certNotAfter}（剩余 ${https.certDaysLeft} 天）` : '—'],
                ]) : `<div class="error-box">${svg(IC.alert, 'ico ico-14')}<div><b>HTTPS 访问失败</b> — ${escapeHtml(https.error || '未知错误')}</div></div>
                    ${https.certDaysLeft !== undefined ? kvRows([
                        ['证书主体', https.certSubject || '—'],
                        ['证书签发者', https.certIssuer || '—'],
                        ['证书有效期', `${https.certNotBefore} 至 ${https.certNotAfter}`],
                    ]) : ''}`) : toolBlank('未执行 HTTPS 检查', '')}
                ${certWarn && https && https.ok ? `<div class="tool-note warn">证书将在 ${https.certDaysLeft} 天后过期。</div>` : ''}
                ${http && http.ok && http.status !== (https && https.status) ? `
                <div class="sec"><h2>HTTP 访问</h2></div>
                ${kvRows([
                    ['状态码', http.statusText || String(http.status)],
                    ['最终地址', http.finalUrl || ''],
                    ['耗时', fmtMs(http.latencyMs)],
                ])}` : ''}
            `;
            applyFilter();
        });
    };
    $('#tt-go').addEventListener('click', go);
    input.addEventListener('keydown', (e) => { if (e.key === 'Enter') go(); });
}

/* ---------- 2. 网速测试 ---------- */
const speedCache: { data: any } = { data: null };

function toolSpeed() {
    const form = $('#tool-form');
    const result = $('#tool-result');
    form.innerHTML = `
        <div class="panel tool-form">
            <button class="btn btn-solid" id="sp-go">开始测速</button>
            <span class="tool-hint">下载 10MB 测试文件，同时测量到公共 DNS 的延迟与抖动</span>
        </div>`;
    const render = (data: any) => {
        if (!data || !data.ok) {
            result.innerHTML = toolBlank('测速失败', data?.error || '所有测速地址均不可用，请检查网络连接。');
            return;
        }
        result.innerHTML = `
            <div class="answer">
                <span class="answer-dot"></span>
                <span class="answer-main">
                    <b>下载速度 ${Number(data.mbps).toFixed(1)} Mbps</b>
                    <span>${escapeHtml(data.url || '')}</span>
                </span>
                <span class="answer-stat"><em>${fmtMs(data.latencyMs)}</em><i>延迟${data.latencyTo ? ` · ${escapeHtml(data.latencyTo)}` : ''}</i></span>
            </div>
            ${metricCards([
                { label: '下载速度', value: `${Number(data.mbps).toFixed(1)} Mbps`, sub: `${Number(data.sizeMB).toFixed(1)} MB` },
                { label: '平均延迟', value: fmtMs(data.latencyMs) },
                { label: '抖动', value: fmtMs(data.jitterMs) },
                { label: '丢包率', value: data.loss || '—' },
            ])}
            <div class="tool-note">下载 ${Number(data.sizeMB).toFixed(1)} MB 用时 ${Number(data.seconds).toFixed(2)} 秒。</div>`;
    };
    if (speedCache.data) render(speedCache.data);
    else result.innerHTML = toolBlank('尚未测速', '点击「开始测速」测量当前网络的下载速度与质量。');
    $('#sp-go').addEventListener('click', (e) => {
        const btn = e.currentTarget as HTMLButtonElement;
        runAction(btn, result, async () => {
            const data = JSON.parse(await RunSpeedTestJSON());
            speedCache.data = data;
            render(data);
        });
    });
}

/* ---------- 实时网速（每秒采样网卡计数器） ---------- */
function toolLiveSpeed() {
    stopLiveSpeed();
    const form = $('#tool-form');
    const result = $('#tool-result');
    form.innerHTML = `
        <div class="panel tool-form">
            <span class="field">
                <label>网卡</label>
                <select id="ls-iface" class="select"></select>
            </span>
            <button class="btn" id="ls-toggle">暂停</button>
            <span class="tool-hint">每秒采样一次，展示最近 40 秒的上传 / 下载速率走势</span>
        </div>`;
    result.innerHTML = `
        <div class="live-head">
            <div class="live-rate live-down">
                <span class="live-arrow">↓</span>
                <span class="live-val" id="ls-down">0.0</span>
                <span class="live-unit">KB/s</span>
                <span class="live-cap">下载</span>
            </div>
            <div class="live-rate live-up">
                <span class="live-arrow">↑</span>
                <span class="live-val" id="ls-up">0.0</span>
                <span class="live-unit">KB/s</span>
                <span class="live-cap">上传</span>
            </div>
            <div class="live-meta">
                <span class="live-dot"></span><span id="ls-status">采样中…</span>
            </div>
        </div>
        <div class="live-chart-wrap">
            <svg class="live-chart" id="ls-chart" viewBox="0 0 600 140" preserveAspectRatio="none">
                <defs>
                    <linearGradient id="lsGradDown" x1="0" y1="0" x2="0" y2="1">
                        <stop offset="0" stop-color="#5E6AD2" stop-opacity=".35"/>
                        <stop offset="1" stop-color="#5E6AD2" stop-opacity="0"/>
                    </linearGradient>
                    <linearGradient id="lsGradUp" x1="0" y1="0" x2="0" y2="1">
                        <stop offset="0" stop-color="#2F9E68" stop-opacity=".30"/>
                        <stop offset="1" stop-color="#2F9E68" stop-opacity="0"/>
                    </linearGradient>
                </defs>
                <polyline id="ls-area-down" fill="url(#lsGradDown)" stroke="none" points=""/>
                <polyline id="ls-area-up" fill="url(#lsGradUp)" stroke="none" points=""/>
                <polyline id="ls-line-down" fill="none" stroke="#5E6AD2" stroke-width="2" stroke-linejoin="round" stroke-linecap="round" points=""/>
                <polyline id="ls-line-up" fill="none" stroke="#2F9E68" stroke-width="2" stroke-linejoin="round" stroke-linecap="round" points=""/>
            </svg>
            <div class="live-peak"><span class="dim">峰值</span> <b id="ls-peak">0.0</b> <span id="ls-peak-unit">KB/s</span></div>
        </div>
        <div class="rows" style="margin-top:10px">
            <div class="row row-head" style="grid-template-columns:minmax(0,1fr) 96px 96px 96px">
                <span>接口</span><span class="c-r">下载</span><span class="c-r">上传</span><span class="c-r">累计接收</span>
            </div>
            <div id="ls-table"></div>
        </div>
    `;

    const sel = $('#ls-iface') as HTMLSelectElement;
    let samples: { down: number; up: number }[] = [];
    let prev: Record<string, { t: number; rx: number; tx: number }> = {};
    let paused = false;
    let peak = 0;
    let iface = '';

    const setLine = (id: string, areaId: string, vals: number[], max: number) => {
        const W = 600, H = 140;
        const n = 40;
        const pts: string[] = [];
        for (let i = 0; i < n; i++) {
            const idx = vals.length - n + i;
            const v = idx >= 0 ? vals[idx] : 0;
            const x = (i / (n - 1)) * W;
            const y = H - 4 - (max > 0 ? Math.min(1, v / max) * (H - 14) : 0);
            pts.push(`${x.toFixed(1)},${y.toFixed(1)}`);
        }
        const line = document.getElementById(id) as any;
        const area = document.getElementById(areaId) as any;
        if (line) line.setAttribute('points', pts.join(' '));
        if (area) area.setAttribute('points', `${pts.join(' ')} ${W},${H} 0,${H}`);
    };

    const fmtRate = (bps: number) => {
        // 输入为 KB/s
        if (bps >= 1024) return { v: bps / 1024, unit: 'MB/s' };
        return { v: bps, unit: 'KB/s' };
    };

    const tick = async () => {
        if (paused) return;
        try {
            const list: any[] = JSON.parse(await IfaceStatsJSON());
            if (!Array.isArray(list) || !list.length) return;
            if (!iface) {
                iface = list.find((s) => String(s.state).toLowerCase() === 'up' && s.name !== 'lo')?.name || list[0].name;
                sel.innerHTML = list.map((s) => `<option value="${escapeHtml(s.name)}">${escapeHtml(s.name)} (${escapeHtml(String(s.state).toUpperCase())})</option>`).join('');
                sel.value = iface;
            }
            const now = Date.now();
            const cur = list.find((s) => s.name === iface);
            if (!cur) return;
            const p = prev[iface];
            let down = 0, up = 0;
            if (p) {
                const dt = (now - p.t) / 1000;
                if (dt > 0.2) {
                    down = Math.max(0, (Number(cur.rxBytes) - p.rx) / dt / 1024);
                    up = Math.max(0, (Number(cur.txBytes) - p.tx) / dt / 1024);
                }
            }
            prev[iface] = { t: now, rx: Number(cur.rxBytes), tx: Number(cur.txBytes) };
            if (p) {
                samples.push({ down, up });
                if (samples.length > 40) samples.shift();
                const max = Math.max(10, ...samples.map((s) => Math.max(s.down, s.up)));
                setLine('ls-line-down', 'ls-area-down', samples.map((s) => s.down), max);
                setLine('ls-line-up', 'ls-area-up', samples.map((s) => s.up), max);
                peak = Math.max(peak, down, up);
                const pk = fmtRate(peak);
                ($('#ls-peak') as HTMLElement).textContent = pk.v.toFixed(1);
                const pkUnit = document.getElementById('ls-peak-unit');
                if (pkUnit) pkUnit.textContent = pk.unit;

                const d = fmtRate(down), u = fmtRate(up);
                const dEl = $('#ls-down') as HTMLElement, uEl = $('#ls-up') as HTMLElement;
                animateNumber(dEl, d.v, 1);
                animateNumber(uEl, u.v, 1);
                const dUnit = dEl.parentElement!.querySelector('.live-unit') as HTMLElement;
                const uUnit = uEl.parentElement!.querySelector('.live-unit') as HTMLElement;
                dUnit.textContent = d.unit; uUnit.textContent = u.unit;
            }
            ($('#ls-status') as HTMLElement).textContent = `采样中 · ${iface}`;
            ($('#ls-table') as HTMLElement).innerHTML = `
                <div class="row" style="grid-template-columns:minmax(0,1fr) 96px 96px 96px">
                    <span class="mono strong">${escapeHtml(cur.name)}</span>
                    <span class="mono c-r">${fmtRate(down).v.toFixed(1)} ${fmtRate(down).unit}</span>
                    <span class="mono c-r">${fmtRate(up).v.toFixed(1)} ${fmtRate(up).unit}</span>
                    <span class="mono c-r dim">${fmtBytes(Number(cur.rxBytes))}</span>
                </div>`;
        } catch {
            ($('#ls-status') as HTMLElement).textContent = '采样失败';
        }
    };

    sel.addEventListener('change', () => {
        iface = sel.value;
        samples = [];
        prev = {};
        peak = 0;
    });
    $('#ls-toggle').addEventListener('click', (e) => {
        paused = !paused;
        (e.currentTarget as HTMLButtonElement).textContent = paused ? '继续' : '暂停';
        ($('#ls-status') as HTMLElement).textContent = paused ? '已暂停' : `采样中 · ${iface || ''}`;
        document.querySelector('.live-dot')?.classList.toggle('paused', paused);
    });

    tick();
    liveTimer = window.setInterval(tick, 1000);
}

/* ---------- 3. 本机端口 ---------- */
function toolLocalPorts() {
    const form = $('#tool-form');
    const result = $('#tool-result');
    form.innerHTML = `
        <div class="panel tool-form">
            <button class="btn" id="lp-refresh">${svg(IC.navReset, 'ico ico-14')}刷新</button>
            <span class="tool-hint">列出本机处于 LISTEN 状态的 TCP 端口与占用进程</span>
        </div>`;
    const load = (btn: HTMLButtonElement | null) => runAction(btn, result, async () => {
        const data = JSON.parse(await RunLocalPortsJSON());
        renderPorts(data, result);
    });
    $('#lp-refresh').addEventListener('click', (e) => load(e.currentTarget as HTMLButtonElement));
    load(null);
}

function renderPorts(data: any[], body: HTMLElement) {
    if (!Array.isArray(data) || data.length === 0) {
        body.innerHTML = toolBlank('没有监听端口', '本机当前没有处于 LISTEN 状态的 TCP 端口。');
        return;
    }
    body.innerHTML = `
        <div class="sec"><h2>本机监听端口</h2><span>${data.length}</span></div>
        <div class="rows">
            <table class="tbl">
                <thead><tr>
                    <th style="width:64px">协议</th><th>本地地址</th>
                    <th style="width:92px" class="t-r">状态</th><th>进程</th>
                </tr></thead>
                <tbody>
                ${data.map((p) => `
                    <tr data-f="${escapeHtml(p.proto)} ${escapeHtml(p.local)} ${escapeHtml(p.program)}">
                        <td class="mono dim">${escapeHtml(p.proto)}</td>
                        <td class="mono strong">${escapeHtml(p.local)}</td>
                        <td class="t-r"><span class="pill pill-ok">LISTEN</span></td>
                        <td class="mono">${escapeHtml(p.program || '—')}</td>
                    </tr>`).join('')}
                </tbody>
            </table>
        </div>
    `;
    applyFilter();
}

/* ---------- 4. 端口扫描 ---------- */
function toolPortScan() {
    const form = $('#tool-form');
    const result = $('#tool-result');
    const presets: { label: string; ports: string }[] = [
        { label: '常用端口', ports: '21,22,23,25,53,80,110,143,443,445,3306,3389,5432,8080,8443' },
        { label: 'Web', ports: '80,443,8000,8080,8443' },
        { label: '远程管理', ports: '22,23,3389,5900' },
        { label: '数据库', ports: '1433,1521,3306,5432,6379,27017' },
    ];
    form.innerHTML = `
        <div class="panel tool-form">
            <span class="field">
                <label>主机</label>
                <input type="text" id="ps-host" class="w-md" value="127.0.0.1" placeholder="IP 或域名" autocomplete="off"/>
            </span>
            <span class="field">
                <label>端口</label>
                <input type="text" id="ps-ports" class="w-xl" value="${presets[0].ports}" placeholder="逗号分隔，或起止范围 1-1024" autocomplete="off"/>
            </span>
            <button class="btn btn-solid" id="ps-go">开始扫描</button>
            <div class="tool-chips">
                ${presets.map((p) => `<button class="chip" data-ports="${p.ports}">${escapeHtml(p.label)}</button>`).join('')}
            </div>
        </div>`;
    result.innerHTML = toolBlank('输入主机与端口开始扫描', '支持 "22,80,443" 或范围 "1-1024"，扫描结果只列出开放端口。');
    const hostInput = $('#ps-host') as HTMLInputElement;
    const portsInput = $('#ps-ports') as HTMLInputElement;

    form.querySelectorAll<HTMLButtonElement>('.chip').forEach((chip) => {
        chip.addEventListener('click', () => { portsInput.value = chip.dataset.ports || ''; portsInput.focus(); });
    });

    const expandPorts = (raw: string): string | null => {
        const parts = raw.split(',').map((s) => s.trim()).filter(Boolean);
        const out: number[] = [];
        for (const p of parts) {
            const m = /^(\d+)\s*-\s*(\d+)$/.exec(p);
            if (m) {
                let a = Number(m[1]), b = Number(m[2]);
                if (a > b) [a, b] = [b, a];
                if (b - a > 2048) return null;
                for (let i = a; i <= b; i++) out.push(i);
            } else if (/^\d+$/.test(p)) {
                const v = Number(p);
                if (v < 1 || v > 65535) return null;
                out.push(v);
            } else {
                return null;
            }
        }
        return out.length ? out.join(',') : '';
    };

    const go = () => {
        const host = hostInput.value.trim();
        const raw = portsInput.value.trim();
        if (!host) { hostInput.focus(); return; }
        const ports = expandPorts(raw);
        if (ports === null) {
            result.innerHTML = errorBox('端口格式不正确', '请输入逗号分隔的端口号，或 "起始-结束" 范围（最多 2048 个）。');
            return;
        }
        const btn = $('#ps-go') as HTMLButtonElement;
        runAction(btn, result, async () => {
            const data = JSON.parse(await RunPortScanJSON(host, ports));
            const all: any[] = Array.isArray(data?.ports) ? data.ports : [];
            const open = all.filter((p) => p.open);
            if (data?.error) {
                result.innerHTML = toolBlank(`端口扫描 · ${data.host || host}`, data.error);
                return;
            }
            result.innerHTML = `
                <div class="answer ${open.length ? '' : 'warn'}">
                    <span class="answer-dot"></span>
                    <span class="answer-main">
                        <b>${open.length ? `发现 ${open.length} 个开放端口` : '未发现开放端口'}</b>
                        <span>目标 ${escapeHtml(host)} · 已扫描 ${all.length} 个端口</span>
                    </span>
                    <span class="answer-stat"><em>${open.length} / ${all.length}</em><i>开放 / 已扫描</i></span>
                </div>
                ${open.length ? `
                <div class="sec"><h2>开放端口</h2><span>${open.length}</span></div>
                <div class="rows">
                    <table class="tbl">
                        <thead><tr><th style="width:110px">端口</th><th class="t-r">状态</th></tr></thead>
                        <tbody>
                        ${open.map((p) => `
                            <tr data-f="${escapeHtml(String(p.port))}">
                                <td class="mono strong">${escapeHtml(String(p.port))}</td>
                                <td class="t-r"><span class="pill pill-ok">开放</span></td>
                            </tr>`).join('')}
                        </tbody>
                    </table>
                </div>` : toolBlank('没有开放端口', '在指定端口范围内没有检测到开放的 TCP 端口。')}
            `;
            applyFilter();
        });
    };
    $('#ps-go').addEventListener('click', go);
    hostInput.addEventListener('keydown', (e) => { if (e.key === 'Enter') go(); });
    portsInput.addEventListener('keydown', (e) => { if (e.key === 'Enter') go(); });
}

/* ---------- 5. 路由追踪 ---------- */
function toolTrace() {
    const form = $('#tool-form');
    const result = $('#tool-result');
    form.innerHTML = `
        <div class="panel tool-form">
            <span class="field">
                <label>主机</label>
                <input type="text" id="tr-host" class="w-lg" value="baidu.com" placeholder="域名或 IP" autocomplete="off"/>
            </span>
            <button class="btn btn-solid" id="tr-go">开始追踪</button>
            <span class="tool-hint">最多 15 跳，每跳探测 3 次（最长约 20 秒）</span>
        </div>`;
    result.innerHTML = toolBlank('输入目标主机开始追踪', '查看数据包到目标主机经过的每一跳路由与延迟。');
    const input = $('#tr-host') as HTMLInputElement;
    const go = () => {
        const host = input.value.trim();
        if (!host) { input.focus(); return; }
        const btn = $('#tr-go') as HTMLButtonElement;
        runAction(btn, result, async () => {
            const data = JSON.parse(await TracerouteJSON(host));
            if (data.error) {
                result.innerHTML = toolBlank(`路由追踪 · ${host}`, data.error);
                return;
            }
            const hops: any[] = Array.isArray(data.hops) ? data.hops : [];
            result.innerHTML = `
                <div class="answer ${data.reached ? '' : 'warn'}">
                    <span class="answer-dot"></span>
                    <span class="answer-main">
                        <b>${data.reached ? `已到达 ${escapeHtml(host)}` : `追踪到 ${hops.length} 跳`}</b>
                        <span>${escapeHtml(data.tool || '')} · 耗时 ${(Number(data.ms) / 1000).toFixed(1)} 秒</span>
                    </span>
                    <span class="answer-stat"><em>${hops.length}</em><i>跳数</i></span>
                </div>
                <div class="sec"><h2>路由节点</h2><span>${hops.length}</span></div>
                <div class="rows">
                    <table class="tbl">
                        <thead><tr>
                            <th style="width:64px">跳</th><th>节点</th><th class="t-r" style="width:170px">延迟 (ms)</th>
                        </tr></thead>
                        <tbody>
                        ${hops.map((h) => {
                            const rtts: number[] = Array.isArray(h.rtts) ? h.rtts : [];
                            return `
                            <tr data-f="${escapeHtml(String(h.hop))} ${escapeHtml(h.ip || '')}">
                                <td class="mono dim">${escapeHtml(String(h.hop))}</td>
                                <td class="mono strong">${h.ip ? escapeHtml(h.ip) : '<span class="dim">超时无响应</span>'}</td>
                                <td class="mono t-r">${rtts.length ? rtts.map((v) => v.toFixed(1)).join(' / ') : '—'}</td>
                            </tr>`;
                        }).join('')}
                        </tbody>
                    </table>
                </div>
            `;
            applyFilter();
        });
    };
    $('#tr-go').addEventListener('click', go);
    input.addEventListener('keydown', (e) => { if (e.key === 'Enter') go(); });
}

/* ---------- 6. DNS 查询 ---------- */
function toolDNS() {
    const form = $('#tool-form');
    const result = $('#tool-result');
    const types = ['A', 'AAAA', 'CNAME', 'MX', 'TXT', 'NS'];
    let qtype = 'A';
    form.innerHTML = `
        <div class="panel tool-form">
            <span class="field">
                <label>域名</label>
                <input type="text" id="dns-domain" class="w-lg" value="baidu.com" placeholder="如 baidu.com" autocomplete="off"/>
            </span>
            <span class="field">
                <label>服务器</label>
                <input type="text" id="dns-server" class="w-md" placeholder="留空用系统 DNS" autocomplete="off"/>
            </span>
            <div class="tool-chips" id="dns-types">
                ${types.map((t) => `<button class="chip ${t === qtype ? 'active' : ''}" data-type="${t}">${t}</button>`).join('')}
            </div>
            <button class="btn btn-solid" id="dns-go">查询</button>
        </div>`;
    result.innerHTML = toolBlank('输入域名开始查询', '支持 A / AAAA / CNAME / MX / TXT / NS 记录类型，可指定 DNS 服务器。');
    const domainInput = $('#dns-domain') as HTMLInputElement;
    const serverInput = $('#dns-server') as HTMLInputElement;

    form.querySelectorAll<HTMLButtonElement>('#dns-types .chip').forEach((chip) => {
        chip.addEventListener('click', () => {
            qtype = chip.dataset.type || 'A';
            form.querySelectorAll('#dns-types .chip').forEach((c) => c.classList.toggle('active', c === chip));
        });
    });

    const go = () => {
        const domain = domainInput.value.trim();
        if (!domain) { domainInput.focus(); return; }
        const server = serverInput.value.trim();
        const btn = $('#dns-go') as HTMLButtonElement;
        runAction(btn, result, async () => {
            const data = JSON.parse(await DNSQueryJSON(domain, qtype, server));
            const records: string[] = Array.isArray(data?.records) ? data.records : [];
            if (data?.error) {
                result.innerHTML = `
                    <div class="error-box">${svg(IC.alert, 'ico ico-14')}<div><b>${escapeHtml(domain)} ${escapeHtml(data.type || qtype)} 查询失败</b> — ${escapeHtml(data.error)}</div></div>
                    ${kvRows([
                        ['域名', domain],
                        ['记录类型', data.type || qtype],
                        ['DNS 服务器', data.server || '系统默认'],
                        ['耗时', fmtMs(data.ms)],
                    ])}`;
                return;
            }
            result.innerHTML = `
                <div class="answer">
                    <span class="answer-dot"></span>
                    <span class="answer-main">
                        <b>${escapeHtml(domain)} · ${escapeHtml(data.type)}</b>
                        <span>DNS 服务器 ${escapeHtml(data.server || '系统默认')}</span>
                    </span>
                    <span class="answer-stat"><em>${records.length}</em><i>条记录</i></span>
                </div>
                <div class="sec"><h2>解析结果</h2><span>${records.length}</span></div>
                <div class="rows">
                    ${records.length ? records.map((r) => `
                        <div class="row kv-row" data-f="${escapeHtml(r)}" style="grid-template-columns:minmax(0,1fr)">
                            <span class="c c-wrap mono">${escapeHtml(r)}</span>
                        </div>`).join('') : `
                        <div class="row kv-row" style="grid-template-columns:minmax(0,1fr)">
                            <span class="c dim">该域名没有此类型的记录</span>
                        </div>`}
                </div>
                ${metricCards([
                    { label: '记录类型', value: data.type || qtype },
                    { label: '记录数量', value: String(records.length) },
                    { label: '查询耗时', value: fmtMs(data.ms) },
                ]).replace(/class="metrics"/, 'class="metrics" style="margin-top:10px"')}
            `;
            applyFilter();
        });
    };
    $('#dns-go').addEventListener('click', go);
    domainInput.addEventListener('keydown', (e) => { if (e.key === 'Enter') go(); });
    serverInput.addEventListener('keydown', (e) => { if (e.key === 'Enter') go(); });
}

/* ---------- 7. Whois ---------- */
function toolWhois() {
    const form = $('#tool-form');
    const result = $('#tool-result');
    form.innerHTML = `
        <div class="panel tool-form">
            <span class="field">
                <label>域名</label>
                <input type="text" id="wh-domain" class="w-lg" value="baidu.com" placeholder="如 baidu.com" autocomplete="off"/>
            </span>
            <button class="btn btn-solid" id="wh-go">查询</button>
        </div>`;
    result.innerHTML = toolBlank('输入域名开始查询', '查询域名的注册商、创建与到期时间、DNS 服务器等注册信息。');
    const input = $('#wh-domain') as HTMLInputElement;
    const go = () => {
        const domain = input.value.trim();
        if (!domain) { input.focus(); return; }
        const btn = $('#wh-go') as HTMLButtonElement;
        runAction(btn, result, async () => {
            const data = JSON.parse(await WhoisJSON(domain));
            if (data.error) {
                result.innerHTML = toolBlank(`Whois · ${domain}`, data.error);
                return;
            }
            const pairs: any[] = Array.isArray(data.pairs) ? data.pairs : [];
            const raw = String(data.raw || '');
            result.innerHTML = `
                <div class="sec"><h2>Whois · ${escapeHtml(domain)}</h2><span>${pairs.length}</span></div>
                ${pairs.length ? `
                <div class="rows">
                    ${pairs.map((p) => `
                        <div class="row kv-row" data-f="${escapeHtml(p.key)} ${escapeHtml(p.value)}" style="grid-template-columns:170px minmax(0,1fr)">
                            <span class="mut">${escapeHtml(p.key)}</span>
                            <span class="c c-wrap mono">${escapeHtml(p.value)}</span>
                        </div>`).join('')}
                </div>` : toolBlank('没有解析出关键字段', '原始 Whois 响应可能格式特殊，可在下方查看原始内容。')}
                ${raw ? `
                <details class="tool-raw">
                    <summary>查看原始 Whois 响应</summary>
                    <pre class="code-block">${escapeHtml(raw)}</pre>
                </details>` : ''}
            `;
            applyFilter();
        });
    };
    $('#wh-go').addEventListener('click', go);
    input.addEventListener('keydown', (e) => { if (e.key === 'Enter') go(); });
}

/* ---------- 8. 局域网扫描 ---------- */
function toolLanScan() {
    const form = $('#tool-form');
    const result = $('#tool-result');
    form.innerHTML = `
        <div class="panel tool-form">
            <button class="btn btn-solid" id="lan-go">开始扫描</button>
            <span class="tool-hint">并发探测本机所在网段（最多 2 个 /24），约需 2–4 秒</span>
        </div>`;
    result.innerHTML = toolBlank('尚未扫描', '点击「开始扫描」发现同一局域网内在线的设备、主机名与 MAC 地址。');
    $('#lan-go').addEventListener('click', (e) => {
        const btn = e.currentTarget as HTMLButtonElement;
        runAction(btn, result, async () => {
            const data = JSON.parse(await LanScanJSON());
            if (data.error) {
                result.innerHTML = toolBlank('局域网扫描失败', data.error);
                return;
            }
            const devices: any[] = Array.isArray(data.devices) ? data.devices : [];
            const subnets: string[] = Array.isArray(data.subnets) ? data.subnets : [];
            const roleLabel = (r: string) => r === 'gateway' ? '网关' : r === 'self' ? '本机' : '设备';
            const rolePill = (r: string) => r === 'gateway' ? 'pill-ok' : r === 'self' ? 'pill-off' : 'pill-off';
            result.innerHTML = `
                <div class="answer">
                    <span class="answer-dot"></span>
                    <span class="answer-main">
                        <b>发现 ${devices.length} 台在线设备</b>
                        <span>网段 ${escapeHtml(subnets.join('、') || '—')}</span>
                    </span>
                    <span class="answer-stat"><em>${(Number(data.ms) / 1000).toFixed(1)} s</em><i>耗时</i></span>
                </div>
                <div class="sec"><h2>在线设备</h2><span>${devices.length}</span></div>
                ${devices.length ? `
                <div class="rows">
                    <table class="tbl">
                        <thead><tr>
                            <th style="width:130px">IP 地址</th><th>主机名</th><th class="col-opt">MAC</th><th class="t-r" style="width:64px">类型</th>
                        </tr></thead>
                        <tbody>
                        ${devices.map((d) => `
                            <tr data-f="${escapeHtml(d.ip || '')} ${escapeHtml(d.hostname || '')} ${escapeHtml(d.mac || '')}">
                                <td class="mono strong">${escapeHtml(d.ip || '')}</td>
                                <td class="mono">${d.hostname ? escapeHtml(d.hostname) : '<span class="dim">—</span>'}</td>
                                <td class="mono col-opt">${escapeHtml(d.mac || '—')}</td>
                                <td class="t-r"><span class="pill ${rolePill(d.role)}">${roleLabel(d.role)}</span></td>
                            </tr>`).join('')}
                        </tbody>
                    </table>
                </div>` : toolBlank('没有发现在线设备', '请确认本机已连接到局域网。')}
            `;
            applyFilter();
        });
    });
}

/* ---------- 9. 接口流量 ---------- */
function toolTraffic() {
    const form = $('#tool-form');
    const result = $('#tool-result');
    form.innerHTML = `
        <div class="panel tool-form">
            <button class="btn" id="tf-refresh">${svg(IC.navReset, 'ico ico-14')}刷新</button>
            <span class="tool-hint">数据来自系统网卡统计，为开机以来的累计值</span>
        </div>`;
    const render = (data: any) => {
        const list: any[] = Array.isArray(data) ? data : [];
        if (!list.length) {
            result.innerHTML = toolBlank('没有网卡统计信息', data?.error || '无法读取 /sys/class/net。');
            return;
        }
        result.innerHTML = `
            <div class="sec"><h2>网卡流量统计</h2><span>${list.length}</span></div>
            <div class="rows">
                <table class="tbl">
                    <thead><tr>
                        <th>接口</th><th class="t-r" style="width:64px">状态</th>
                        <th class="t-r">接收</th><th class="t-r">发送</th>
                        <th class="t-r col-opt" style="width:84px">错包/丢包</th>
                    </tr></thead>
                    <tbody>
                    ${list.map((s) => {
                        const bad = (Number(s.rxErrors) || 0) + (Number(s.txErrors) || 0) + (Number(s.rxDropped) || 0) + (Number(s.txDropped) || 0);
                        const st = String(s.state || '').toLowerCase();
                        return `
                        <tr data-f="${escapeHtml(s.name)} ${escapeHtml(st)}">
                            <td class="mono strong">${escapeHtml(s.name)}</td>
                            <td class="t-r"><span class="pill ${st === 'up' ? 'pill-ok' : 'pill-off'}">${escapeHtml(st.toUpperCase() || '—')}</span></td>
                            <td class="mono t-r">${escapeHtml(fmtBytes(Number(s.rxBytes)))}</td>
                            <td class="mono t-r">${escapeHtml(fmtBytes(Number(s.txBytes)))}</td>
                            <td class="mono t-r col-opt ${bad > 0 ? '' : 'dim'}">${bad > 0 ? escapeHtml(String(bad)) : '0'}</td>
                        </tr>`;
                    }).join('')}
                    </tbody>
                </table>
            </div>`;
        applyFilter();
    };
    const load = (btn: HTMLButtonElement | null) => runAction(btn, result, async () => {
        const data = JSON.parse(await IfaceStatsJSON());
        render(data);
    });
    $('#tf-refresh').addEventListener('click', (e) => load(e.currentTarget as HTMLButtonElement));
    load(null);
}

/* ============================================================
   页面 5 · 网络重置
   ============================================================ */
function openReset() {
    const page = $('#page');
    page.innerHTML = `
        ${pageHead('网络重置')}

        ${root ? `
        <div class="answer warn">
            <span class="answer-dot"></span>
            <span class="answer-main">
                <b>重置会短暂中断网络连接</b>
                <span>建议先勾选「备份 /etc/resolv.conf」，出问题时可以回滚。</span>
            </span>
        </div>

        <div class="panel">
            <div class="panel-cap">参数</div>
            <span class="field">
                <label>网卡</label>
                <input type="text" id="reset-iface" placeholder="留空则自动" autocomplete="off"/>
            </span>
            <label class="check">
                <input type="checkbox" id="reset-backup"/><span>备份 /etc/resolv.conf</span>
            </label>
            <label class="check">
                <input type="checkbox" id="reset-routes"/><span>重置路由表（危险）</span>
            </label>
        </div>

        <div class="panel">
            <div class="panel-cap">操作</div>
            <button class="btn btn-danger" id="btn-reset" title="刷新 DNS + 续期 DHCP + 重启网络服务 + 重启网卡">一键重置</button>
            <button class="btn" id="btn-dns" title="清理系统 DNS 缓存（resolvectl flush-caches）">刷新 DNS</button>
            <button class="btn" id="btn-dhcp" title="重新向路由器申请 IP 地址（nmcli device reapply）">续期 DHCP</button>
            <button class="btn" id="btn-nm" title="重启 NetworkManager / systemd-networkd 服务">重启网络服务</button>
            <button class="btn" id="btn-iface" title="把指定网卡 link down 再 up">重启网卡</button>
        </div>

        <div id="reset-body">
            ${blank('选择一项操作开始', '单项操作会立即执行；「一键重置」会先列出全部步骤并请你确认。结果会在下方逐步显示。')}
        </div>
        ` : `
        <div class="answer bad">
            <span class="answer-dot"></span>
            <span class="answer-main">
                <b>需要管理员权限才能执行重置</b>
                <span>刷新 DNS、续期 DHCP、重启网络服务/网卡都需要 root 权限。可以点击下方按钮以管理员身份重新打开本程序（会请求一次系统认证）。</span>
            </span>
            <button class="btn btn-solid" id="btn-elevate" style="margin-left:12px">以管理员身份重新打开</button>
        </div>
        <div class="sec"><h2>可用操作（需管理员）</h2></div>
        <div class="rows">
            ${[
                ['刷新 DNS 缓存', '清空系统 DNS 缓存，解决域名解析异常'],
                ['续期 DHCP 租约', '重新向路由器申请 IP 地址'],
                ['重启网络服务', '重启 NetworkManager，恢复网络连接'],
                ['重启网卡', '对指定网卡执行 link down / up'],
                ['一键重置', '依次执行以上全部操作（会短暂断网）'],
            ].map(([k, v]) => `
                <div class="row kv-row" style="grid-template-columns:150px minmax(0,1fr)">
                    <span class="strong">${escapeHtml(k)}</span>
                    <span class="c c-wrap dim">${escapeHtml(v)}</span>
                </div>`).join('')}
        </div>
        `}
    `;

    if (!root) {
        const elevate = document.getElementById('btn-elevate') as HTMLButtonElement | null;
        if (elevate) {
            elevate.addEventListener('click', async () => {
                elevate.disabled = true;
                try {
                    const err = await RelaunchAsRoot();
                    if (err) {
                        toast(err, 'err');
                        elevate.disabled = false;
                    } else {
                        toast('已请求管理员权限，请在弹出的窗口确认', 'info');
                    }
                } catch (e) {
                    toast('启动失败: ' + String(e), 'err');
                    elevate.disabled = false;
                }
            });
        }
        return;
    }

    if (!root) return;

    const body = $('#reset-body');
    const ifaceVal = () => ($('#reset-iface') as HTMLInputElement).value.trim();

    $('#btn-reset').addEventListener('click', (e) => {
        const btn = e.currentTarget as HTMLButtonElement;
        const backup = ($('#reset-backup') as HTMLInputElement).checked;
        const routes = ($('#reset-routes') as HTMLInputElement).checked;
        const iface = ifaceVal();
        const m = openModal('确认执行一键重置', `
            <div class="modal-form">
                <div class="next-hint" style="margin:0;color:var(--fg-2)">
                    将依次执行以下操作，期间网络会短暂中断，约 10–30 秒后自动恢复：
                </div>
                <div class="rows">
                    ${[
                        ['刷新 DNS 缓存', 'resolvectl flush-caches'],
                        ['续期 DHCP', iface ? `网卡 ${iface}` : '自动选择当前网卡'],
                        ['重启网络服务', 'systemctl restart NetworkManager'],
                        ['重启网卡', iface || '自动（仅在一键重置时）'],
                        ...(backup ? [['备份 resolv.conf', '/etc/resolv.conf → .bak']] : []),
                        ...(routes ? [['重置路由表', '危险：清空并重建默认路由']] : []),
                    ].map(([k, v]) => `
                        <div class="row kv-row" style="grid-template-columns:140px minmax(0,1fr)">
                            <span class="strong">${escapeHtml(k)}</span>
                            <span class="c c-wrap dim">${escapeHtml(v)}</span>
                        </div>`).join('')}
                </div>
                <div class="modal-actions" style="padding:10px 0 0;border:0">
                    <button class="btn btn-danger btn-solid" id="reset-confirm-go">确认重置</button>
                    <button class="btn" id="reset-confirm-cancel">取消</button>
                </div>
            </div>`);
        m.body.querySelector('#reset-confirm-cancel')!.addEventListener('click', m.close);
        m.body.querySelector('#reset-confirm-go')!.addEventListener('click', () => {
            m.close();
            runAction(btn, body, async () => {
                const text = await RunReset(iface, backup, routes);
                renderText(body, '网络重置', text);
                toast('网络重置已执行', 'ok');
            });
        });
    });

    $('#btn-dns').addEventListener('click', (e) =>
        runAction(e.currentTarget as HTMLButtonElement, body, async () => {
            renderText(body, '刷新 DNS 缓存', await FlushDNS());
        }));

    $('#btn-dhcp').addEventListener('click', (e) =>
        runAction(e.currentTarget as HTMLButtonElement, body, async () => {
            renderText(body, '续期 DHCP 租约', await RenewDHCP(ifaceVal()));
        }));

    $('#btn-nm').addEventListener('click', (e) =>
        runAction(e.currentTarget as HTMLButtonElement, body, async () => {
            renderText(body, '重启网络服务', await RestartNetworkManager());
        }));

    $('#btn-iface').addEventListener('click', (e) => {
        const iface = ifaceVal();
        if (!iface) { alert('请输入网卡名称'); return; }
        runAction(e.currentTarget as HTMLButtonElement, body, async () => {
            renderText(body, `重启网卡 · ${iface}`, await ResetInterface(iface));
        });
    });
}

/* ============================================================
   通用：文本结果
   ============================================================ */
function renderText(body: HTMLElement, title: string, text: string) {
    const lines = parseOutputLines(text);
    if (!lines.length) {
        body.innerHTML = `
            <div class="sec"><h2>${escapeHtml(title)}</h2></div>
            ${blank('没有返回内容', '命令已执行，但没有输出结果。')}`;
        return;
    }
    // 纯键值型输出（如连接/断开结果）直接渲染成列表；否则渲染成「输出行」
    body.innerHTML = `
        <div class="sec"><h2>${escapeHtml(title)}</h2><span>${lines.length}</span></div>
        <div class="rows">${renderOutLines(lines)}</div>
    `;
    applyFilter();
}

/* ============================================================
   启动
   ============================================================ */
// 先从后端取真实系统语言（Wails/Linux 下 navigator.language 可能固定为 en-US），再应用界面语言
async function bootI18n() {
    try {
        const l = await GetSystemLang();
        if (l) setSystemLang(l);
    } catch { /* ignore */ }
    applyDocumentLang();
}
bootI18n();
initTheme();

buildShell();
const appRoot = document.getElementById('app') as HTMLElement;
startLocalizationObserver(appRoot);
localizeNode(appRoot);
// 后端语言探测完成后再次本地化首屏（初始渲染时可能还没拿到系统语言）
void bootI18n().then(() => { localizeNode(appRoot); });
// buildShell 生成顶栏按钮后，同步一次主题图标与文字
applyTheme(themePref);
go('wifi');
