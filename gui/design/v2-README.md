# nettune-gui 界面重设计 · 2.0 三套方案

> 相比 1.0（只是同一套侧栏布局换配色），2.0 是**三种不同的布局骨架**，全部支持明暗主题切换 + 动效。
>
> 直接用浏览器打开对比：
> - `v2-scheme-1-deck.html` — ① 顶栏分段 Deck（无侧边栏）
> - `v2-scheme-2-master-detail.html` — ② 母版-详情 Master-Detail（左列表 + 右侧抽屉）
> - `v2-scheme-3-bento.html` — ③ Bento 看板 Dashboard（状态条 + 图标栏 + 不规则网格）

---

## 一、三套的骨架差异（这次真的不一样）

| | ① 顶栏分段 Deck | ② 母版-详情 Master-Detail | ③ Bento 看板 Dashboard |
|---|---|---|---|
| **导航形态** | 顶栏居中 **分段控件**（滑动胶囊指示器），完全没侧栏 | 左侧 **列表式导航**（标题+描述双行），主区顶部面包屑 | 左侧 **58px 图标栏** + 顶部 **46px 实时状态条** |
| **内容区** | 居中最大 1100px 单列 | 通栏流式 | **12 列 Bento 网格**，卡片按 3/4/6/8 列跨列混排 |
| **信息密度** | 低（留白多，适合日常查看） | 中（列表+内容两级） | 高（一屏塞下 IP/曲线/环形仪表/条形指标/路由/事件） |
| **二级详情** | 无（卡片内联全部字段） | **右侧滑出抽屉**（点击卡片或 Esc 关闭），可复制全部 | 无（卡片内联） |
| **典型可加能力** | 大标题页、文档感 | 接口/路由/规则的选中-详情流 | 实时刷新看板、监控式 |
| **实现改动量** | 中（CSS + 少量结构） | 中（新增抽屉 + 列表） | 大（布局全面重写） |

---

## 二、每个方案独有的交互

### ① Deck
- 分段控件的 **滑动胶囊**：`transform: translateX()` + `cubic-bezier(.34,1.28,.64,1)`，切换页面时指示器弹性滑过去
- 页面切换 `fadeUp`（opacity + translateY 10px，420ms）
- 卡片 hover 抬升 3px + 顶部一条渐隐发丝光
- 数字 **count-up**（`data-count` 属性，700ms ease-out）
- 品牌图标 hover 微旋转

### ② Master-Detail
- 点击卡片 → **右侧抽屉滑入**（`translateX(100%)` → 0，420ms），背景 scrim 淡入
- 抽屉内「复制全部」→ **toast** 从底部弹出
- 列表项 hover 右移 2px；激活项左侧 **2px 竖条从中间展开**（`scaleY`）
- Esc / 点遮罩关闭抽屉

### ③ Bento
- **顶部状态条**常驻：接口/隧道/DNS 芯片，绿色 LED 带 **呼吸脉冲环**（`pulse` 2s）
- 公网 IP 卡片内 **SVG 折线 sparkline**：`stroke-dasharray:1; stroke-dashoffset:1` → 0 描线动画（draw 1.1s），面积渐变随后淡入
- DNS **环形仪表**：`stroke-dashoffset` 1.1s 过渡到目标值
- 链路指标 **条形填充**从 0 增长到目标宽度（`cubic-bezier(.22,1,.36,1)`，900ms）
- 卡片 stagger 入场（8 档延迟 0.01–0.29s）
- 图标栏 hover 放大 1.06 + **文字 tooltip** 从左滑入

---

## 三、明暗主题（三套统一做法）

```html
<html data-theme="dark">   <!-- light | dark -->
```
```css
html[data-theme="light"]{ --bg:#F6F8FB; --text:#0E1524; --accent:#4F46E5; ... }
html[data-theme="dark"{  --bg:#0A0C12; --text:#E8EDF6; --accent:#7C86FF; ... }
```
- 所有颜色走 CSS 变量，组件不写死色值
- 切换按钮：`body` 上 `transition: background-color .42s, color .42s`，按钮图标 sun/moon 互换
- 状态写入 `localStorage('demo-theme')`；首次打开跟随系统 `prefers-color-scheme`
- 三套都是**同一套变量名**（`--bg/--surface/--text/--text-2/--text-3/--line/--accent/--ok/--warn/--bad`），迁移到正式代码时只需保留一份 token 文件

三套各自的配色：

| | 浅色主色 | 深色主色 | 深色背景 |
|---|---|---|---|
| ① Deck | 靛蓝 `#4F46E5` → 紫 `#7C3AED` | `#7C86FF` → `#A78BFA` | `#0A0C12` |
| ② Master-Detail | 青绿 `#0F766E` | `#2DD4BF` | `#0F1214` |
| ③ Bento | 天蓝 `#0EA5E9` → 靛 `#6366F1` | `#38BDF8` → `#818CF8` | `#0A0F16` |

---

## 四、动效清单（全部已实现，带 `prefers-reduced-motion` 降级）

| 动效 | 触发 | 实现要点 |
|---|---|---|
| 分区入场 stagger | 页面渲染 | `animation: fadeUp .5s` + `nth-child` delay |
| 页面切换 | 导航点击 | 重新挂载内容 + 淡入上移 |
| 导航指示器滑动 | 导航点击 | `translateX + width` 过渡，弹性曲线 |
| 卡片 hover 抬升 | hover | `translateY(-3px)` + 边框变色 + 阴影 |
| 数字滚动 | 页面渲染 | rAF + ease-out cubic |
| 描线（sparkline） | 页面渲染 | `stroke-dashoffset` 动画 |
| 环形/条形进度 | 页面渲染 | 过渡到目标值 |
| 抽屉滑入 / scrim | 点击卡片 | `translateX(100%)→0` 420ms |
| Toast | 复制 | 底部滑入，1.6s 自动消失 |
| LED 脉冲 | 常驻 | `::after` 扩散环 keyframes |
| 主题切换 | 点击按钮 | 全局颜色过渡 .4s |

`@media (prefers-reduced-motion: reduce)` 已把动画时长压到 0.01ms。

---

## 五、实现时踩到的坑（WebKitGTK 2.52.6）

写 Bento 布局时发现两个本机 WebKit 的行为差异，正式实现要避开：

1. **`grid-auto-rows: minmax(96px, auto)` 和 `auto` 都不会按内容撑高行**，会被压成均分容器高度（3 行各 150px），内容溢出裁切。改成 `grid-auto-rows: max-content` 正常。
2. **grid item 上 `overflow: hidden` 会让该元素的内容不计入行高**，同样导致裁切。tiles 不要加 `overflow: hidden`（圆角靠 `border-radius` 即可）。

---

## 六、选型建议

- **要干净、现代、少维护** → ① **Deck**（结构最简单，动效点最多且不复杂）
- **要"专业工具"感、需要看详情** → ② **Master-Detail**（抽屉模式很适合接口/路由的深层字段）
- **要一屏看全、监控感** → ③ **Bento**（信息密度最高，但布局改动最大）

三套的 token 变量名一致，**可以混搭**：例如 ① 的顶栏分段 + ③ 的 sparkline/环形仪表 + ② 的抽屉。

确定方案后我直接改 `frontend/src/app.css` + `main.ts`，并重新 `wails build -tags webkit2_41`。
