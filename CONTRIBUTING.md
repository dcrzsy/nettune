# 贡献指南（Contributing to NetTune）

欢迎贡献代码、文档、翻译与问题反馈。为了让项目长期保持可维护，请在提交 PR 前阅读下面的约定。

## 1. 目录结构

```
nettune/
├── core/                # 核心逻辑包（CLI 与 GUI 共用，纯 Go，不依赖 UI）
│   ├── diag.go          # 分层连通诊断引擎
│   ├── tools.go         # 目标诊断 / DNS / Whois / 局域网 / 接口流量
│   ├── channel.go       # WiFi 信道分析、优化、节点锁定
│   ├── bandwidth.go     # 信道带宽（iw）解析与 AP 速率估算
│   ├── router_admin.go  # 自动登录路由器改信道（ZXHN）
│   ├── deps.go          # 运行依赖检测与自动安装
│   ├── update.go        # 版本比较、更新检查、自动更新
│   ├── json.go          # 结构化输出（GUI 用）
│   ├── info.go / wifi.go / reset.go / extras.go / utils.go
│   └── go.mod
├── main.go              # CLI 入口（命令路由 + 用法）
├── gui/                 # Wails GUI 工程（自己的 go.mod）
│   ├── app.go           # 暴露给前端的方法（全部返回 string/JSON）
│   ├── main.go          # Wails 应用配置
│   └── frontend/        # TypeScript 前端（src/main.ts, app.css, i18n.ts）
├── packaging/build-deb.sh  # .deb 打包脚本
├── install.sh           # 压缩包安装脚本（自动装依赖、写 polkit/sudoers）
├── CHANGELOG.md         # 更新日志（软链接到 core/CHANGELOG.md）
└── .github/workflows/   # CI / 自动发布
```

**分层约束**：
- `core/` 不得 import GUI 相关包（Wails），保证 CLI 可独立编译；
- `gui/app.go` 只做适配（捕获 stdout、转 JSON），业务逻辑写在 `core/`；
- 前端不写业务判断，只展示后端返回的结构化结果（除少量 UI 偏好，如主题、语言）。

## 2. 开发环境

- Go 1.26（仓库带本地工具链 `.tools/go`，或使用系统 Go）
- Node.js 20+（构建前端）
- Wails v2：`go install github.com/wailsapp/wails/v2/cmd/wails@v2.13.0`
- 系统库（GUI 构建需要）：`libgtk-3-dev libwebkit2gtk-4.1-dev pkg-config`

常用命令见 `make help`：

```bash
make fmt        # gofmt
make vet        # go vet
make test       # 单元测试（core）
make typecheck  # 前端类型检查
make lint       # 格式 + vet 检查
make build      # 构建 CLI + GUI
make deb        # 打 .deb
make clean
```

## 3. 代码规范

### Go
- 提交前必须 `gofmt -w`（CI 会检查），`go vet ./...` 零告警；
- 遵循 `golangci-lint` 配置（`.golangci.yml`）：`govet/staticcheck/errcheck/unused/ineffassign/misspell/gosec/bodyclose/noctx`；
- 错误处理：对用户可见的失败要给出清晰、可操作的中文/英文信息；底层命令失败先经 `nmcliErrLine` 等函数提炼再输出；
- 新增对外函数要有注释，导出类型要有 JSON tag（GUI 通过 JSON 消费）；
- 纯逻辑函数应配单元测试（见 `core/core_test.go` 的风格），不依赖真实网络/系统状态。

### 前端（TypeScript / CSS）
- 开启 `strict`；`npm run typecheck` 必须通过（`build` 也会执行 tsc）；
- 渲染用户数据一律经过 `escapeHtml`；表格行统一用 `data-f` 属性以支持顶栏筛选；
- 异步操作统一走 `runAction`（自动禁用按钮、骨架屏、进度条、错误提示）；
- **所有动画只能位移/缩放，不可以从 `opacity: 0` 开始并 `fill both`**：WebKitGTK 在窗口失焦时会暂停动画，停在透明帧会让页面/弹窗不可见；
- 页面切换需清理筛选框、重置滚动位置；所有页面都必须有异常兜底，不能留下空白页；
- 颜色、字号、圆角、间距只用 `app.css` 顶部的 CSS 变量，不写死色值（保证深浅色主题都正常）；
- 新增界面文案：中文直接写，同时在 `gui/frontend/src/i18n.ts` 的词典里补英文（键 = 中文原句）。

### 依赖与命令调用
- 外部命令（`nmcli`、`iw`、`ip`、`resolvectl` 等）调用前先检测是否存在，缺失时跳过并给出提示，不要直接报错退出；
- 新增系统依赖时同步更新三处：`core/deps.go`（检测与包名映射）、`install.sh`（自动安装）、`packaging/build-deb.sh`（Depends/Recommends）；
- 网络请求统一带超时；会阻塞界面/CLI 的操作必须可缓存或并行化。

## 4. 提交与分支规范

- 主干为 `main`，保持随时可发布；
- 功能/修复从 `main` 拉分支：`feat/xxx`、`fix/xxx`、`docs/xxx`，完成后以 PR 合并；
- 提交信息使用 [Conventional Commits](https://www.conventionalcommits.org/zh-hans/)：
  ```
  feat(i18n): 多语言支持
  fix(ui): 修复信道最优时仍显示一键优化按钮
  ci: 增加 gofmt / go vet 检查
  docs: 更新 README 安装说明
  ```
  常用 scope：`cli`、`gui`、`core`、`ui`、`wifi`、`diag`、`deps`、`update`、`i18n`、`packaging`、`ci`；
- 一个提交只做一件事，避免混入无关的格式化改动；
- 不提交本地产物：`build/`、`dist/`、`gui/build/bin`、`gui/frontend/dist`、`node_modules`、`.tools/`（已在 `.gitignore`）。

## 5. PR 检查清单

- [ ] `make lint`（gofmt + go vet）通过
- [ ] `make test` 通过，新增逻辑有对应测试
- [ ] `make typecheck` 通过（涉及前端）
- [ ] 涉及界面：浅色 / 深色 / 跟随系统都验证，窗口缩放（大屏自动放大）不破版
- [ ] 涉及界面：补齐英文翻译；英文界面下无中文残片
- [ ] 涉及新命令/依赖：同步 `deps.go` + `install.sh` + `build-deb.sh`
- [ ] 用户可见的功能变化已写入 `core/CHANGELOG.md`
- [ ] 不包含任何个人环境信息（密钥、路由器密码、本机路径等）

## 6. 版本与发布

### 版本号语义（SemVer）

`主版本.次版本.修订号`（如 `1.0.0`）：

- **主版本**：架构、界面或使用方式的大改，或有不兼容的变更（如配置格式、依赖大版本）；
- **次版本**：一组对用户可见的新功能或成规模的体验改进；**一次发版应包含一组完整的功能**；
- **修订号**：仅用于紧急缺陷修复（会影响使用、崩溃、安全、严重显示错误），**不用于功能调整**。

版本号只表示软件演进阶段，**不按功能拆分版本**——所有功能在同一个软件里，不会出现「某功能是某版本才有」的情况。

### 发布节奏

- **不要每做一个功能/每修一个小问题就发版、打 tag**：日常提交只把改动写进 `core/CHANGELOG.md` 的 `## 未发布` 段；
- 当一组功能做完、或积累的修复达到值得用户升级的程度，再统一发一次版本；
- 发版前整理 `## 未发布` 下来：把 `## 未发布` 改成 `## <版本> - <日期>`，保留新的一行 `## 未发布` 占位；
- `修订号` 发版只用于紧急修复，若只是改进体验/调整行为，跟下一次次版本一起发。

### 发布步骤

1. 在 `core/CHANGELOG.md` 顶部把 `## 未发布` 下的内容定为 `## <版本> - <YYYY-MM-DD>`，并保留新的 `## 未发布`；
2. 提交后执行：
   ```bash
   make release VERSION=1.1.0
   ```
   脚本会检查：工作区干净、`core/CHANGELOG.md` 中存在该版本段落、tag 不重复，然后创建带注释的 tag 并推送；
3. GitHub Actions 自动构建 CLI / GUI / `.deb` / 压缩包并创建 Release（说明取自 CHANGELOG 对应段落）；
4. 客户端（GUI 自动更新 / `nettune update --apply`）检测到新版本。

## 7. 安全与隐私

- 凭据（WiFi 密码、路由器管理员密码）仅在本机处理，绝不写入日志或上传；路由器登录弹窗中明确提示「只发送给局域网内的路由器」；
- 不实现任何绕过认证的功能（如 WiFi 密码爆破、字典猜解）；
- 修改类操作默认预览，`--apply` 才执行；涉及网络中断的操作要二次确认。

## 8. 报告问题

使用 GitHub Issue 模板提交，附上：
- 系统版本（`cat /etc/os-release`）、`nettune version`、安装方式（deb / 压缩包）；
- 复现步骤、期望结果、实际结果；
- 相关截图或 `nettune <命令>` 输出（注意先脱敏：去掉 WiFi 名称、MAC、公网 IP 等）。
