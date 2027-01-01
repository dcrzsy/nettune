# nettune-gui 界面重设计 · 3.0（基于公开设计系统调研）

> 1.0 只是换配色；2.0 换了布局骨架但**视觉语言"AI 味"很重**；
> 3.0 先去查了 Linear / Raycast / Vercel / Material 3 / Lucide / 数据看板规范，
> 再按它们的规则重做。
>
> 原型：`v3-1-monolith.html` · `v3-2-paper.html` · `v3-3-console.html`
> 三套都支持明暗主题切换（右上角太阳/月亮），都含真实状态（空态/骨架/警示）。

---

## 一、前 3 版为什么"不够好"（对照调研）

| 病症 | 出处 |
|---|---|
| 渐变按钮 + 发光 + 渐变数字 + 每卡一个彩色徽章 → 饱和色铺满整个界面 | Raycast：饱和色**只**出现在扩展图标里，chrome 上永远没有；全系统**只有一个白色 CTA** |
| 所有卡片等权重，没有主次 | Linear：「**不要为没挣到的注意力竞争**」；看板规范：反面模式 =「20 个等权重 KPI 磁贴（wall-of-KPIs）」 |
| 用字号大小表达层级 | Linear：**层级靠亮度，不靠字号** |
| 卡片阴影 + 圆角堆层次 | Raycast：**零投影**，全靠 1px hairline；Material 3：靠 tonal overlay 提层 |
| 数字居左、比例字体 | 数据表规范：数字**右对齐 + tabular figures**，否则列内比较不了大小 |
| 没有数据时效、没有空态/骨架 | 看板规范：必须标注数据新鲜度；加载用**匹配真实布局的骨架行**；区分「没数据」和「没结果」 |
| 图标 1.7~2.1 抖动、尺寸任意 | Lucide：24 网格、**1.5 描边**、只用 14/16/20/24 四档，绝不脱网格 |

---

## 二、3.0 落地的硬规则（三套共用）

1. **颜色预算**：每屏彩色像素 < 3%，只放在状态点和状态字符上
2. **零投影**（深色模式），层次 = 4 阶 surface ladder + hairline
3. **数字右对齐 + `font-variant-numeric: tabular-nums`**
4. **字阶对比拉满**：10px 大写标签 ↔ 34–38px display 标题
5. **图标统一**：24 网格 / 1.5 描边 / 圆头，只用 14 与 16 两档
6. **唯一实心按钮**（主操作），其余全是 ghost 按钮
7. **微动效 ≤ 340ms**，只有位移与淡入，没有弹跳/缩放

---

## 三、三套方案

### ① Monolith — 近黑克制（Raycast / Linear）
- **surface ladder**：`#08090A` canvas → `#0F1011` surface → `#161718` elevated → `#1C1D1F` card
- **零投影**，卡片边界全靠 `rgba(255,255,255,.07)` hairline
- 唯一白色实心 CTA（刷新）；其他按钮都是 1px 边框 ghost
- 侧栏激活态只用「亮度 + 背景」，**没有任何彩色**
- 顶部 **answer 区**（5 秒规则）：一句话结论 + 两个数字，其余用 hairline 列表铺开
- 状态 = 6px 圆点 + 小号等宽 `UP/IDLE/DOWN` 药丸，三档色只用绿/琥珀/灰
- 暗色：`#F7F8F8` 文字 / `#B4B8BF` 次级 / `#6B6F76` 三级 —— 靠亮度分层

### ② Paper — 瑞士编辑排版（Vercel / Stripe）
- **完全不用盒子**：区块之间只有 1px 横线与留白，**零圆角、零阴影**
- 38px display 标题（`letter-spacing -0.035em`）跳到 10px 大写标签
- 左侧目录用 `01 02 03` 编号，激活标记是一条 1px 竖线
- 数字用 26px 等宽 + 右对齐，横排 4 列用竖线分隔
- 强调色 = **黑色**（按钮），告警用**左侧 2px 竖线**而不是底色条
- 空态是纯文字居中 + 一条短横线，没有插画

### ③ Console — 等宽控制台（btop / k9s / Charm）
- **等宽字体就是主字体**，对齐本身即排版
- 顶栏一行：`nettune │ 1 info  2 check  3 wifi …` + 右侧实时指标，像 tmux 状态行
- 区块标题做成 `── 接口 4 ──────` 的分隔线
- 行高 32px（三套里最密），一屏能看到 15+ 行
- 进度条是 6px 实心条，颜色只有绿/琥珀两种
- 状态直接用 `UP/IDLE/DOWN` 文本着色，**没有药丸没有圆点描边**

---

## 四、对比表

| | ① Monolith | ② Paper | ③ Console |
|---|---|---|---|
| 主导语言 | 亮度分层 | 排版与留白 | 等宽对齐 |
| 主背景 | `#08090A` | `#FFFFFF` | `#0A0C0B` |
| 层次表达 | 4 阶 surface + hairline | 1px 横线 + 留白 | 1px 横线 + 亮度 |
| 圆角 | 5/7/10px | **0** | 0/3px |
| 阴影 | **无** | **无** | **无** |
| 强调色 | 白 CTA + 靛蓝焦点环 | 黑 CTA | 反白 tab |
| 行高 | 40px | 44px | **32px** |
| 正文字体 | Inter 13px | Inter 14px | JetBrains Mono 12.5px |
| 陈列标题 | 19px | **38px** | 12.5px |
| 密度 | 中 | 低（最疏朗） | **高** |
| 气质 | 专业暗色工具 | 编辑/出版 | 终端/仪表 |
| 夜晚可读 | ★★★ | ★★（浅色刺眼） | ★★★ |

---

## 五、动效（克制版）

- **入场**：`translateY(4~6px)` + 淡入，**没有弹跳**，行项目 20–30ms 逐行错开
- **导航切换**：整块淡入 200ms
- **刷新**：先渲染**匹配真实列宽的骨架行**，900ms 后替换（不是整屏遮罩）
- **进度条**：宽度 800ms `cubic-bezier(.22,1,.36,1)` 增长
- **悬停**：仅背景色变化，`translateY` 抬升在 3.0 里**全部取消**（Raycast/Linear 都没有）
- 三套都带 `@media (prefers-reduced-motion: reduce)` 降级

---

## 六、选型建议

- 想要**接近 Linear / Raycast 的观感**，且日常深夜排障 → **① Monolith**
- 想要**截图最"贵"、最耐看**、给同事看 → **② Paper**
- 想要**信息密度最高**、最像专业网络工具 → **③ Console**

不过我的提醒：**② Paper 的浅色版在长时间排障时容易累眼**（它是浅色优先设计）。
如果只能选一套且要兼顾明暗 → 选 **① Monolith**；它两套主题都调过亮度阶梯。

---

## 七、调研出处

- Linear — *How we redesigned the Linear UI (part Ⅱ)* / *A calmer interface for a product in motion*
  —— 「Don't compete for attention you haven't earned」、靠亮度建立层级、密集区 10–13px
- Raycast DESIGN.md（shadcn.io 收录）—— 4 阶 surface ladder、零投影、单一白色 CTA、Inter `ss03`
- Vercel Geist —— 4px 间距基数、极强字阶对比、黑白为主
- Material Design 3 — *Tone-based Surfaces* —— tonal overlay 提层而非阴影
- Lucide Icon Specification —— 24px 画布、1.5 描边、圆头圆角
- Data Tables / Dashboards 规范（Clever & McGill 感知层级、Few 仪表盘三型）
  —— 数字右对齐 + tabular、5 秒规则、渐进披露、空白/骨架/错误态、wall-of-KPIs 反模式
