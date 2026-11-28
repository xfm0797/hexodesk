# HexoDesk

> 一个用 Go 开发的 Hexo 博客桌面端 GUI 管理器。**安装后全程图形界面操作，无需打开终端、无需手敲 Hexo 命令。**

支持 Windows / macOS / Linux，实现「新建站点 → 新建文章 → 预览 → 生成 → 部署」的完整闭环。

---

## 一、技术选型与关键设计决策

### 1.1 GUI 框架：选择 Wails v2（而非 Fyne）

| 维度 | Wails v2 ✅ | Fyne |
| --- | --- | --- |
| 界面开发 | 复用 Web 前端（HTML/CSS/JS），Markdown 分栏预览、表格、表单非常自然 | Canvas 自绘，富文本/实时预览需大量自研 |
| 打包体积 | 复用系统 WebView（WebView2 / WKWebView / WebKitGTK），安装包约 5–15 MB | 需携带渲染层，体积相对更大 |
| 跨平台 | Windows / macOS / Linux 一套代码 | 同样支持，但 UI 细节各平台差异处理成本高 |
| Go 后端集成 | `Bind` 机制直接把 Go 方法暴露为 JS Promise，类型自动生成 | 需通过回调/通道桥接，样板代码更多 |

结论：**Wails v2 更适合本需求**——前端可直接使用成熟的 Web 组件思路，Go 后端服务方法调用风格干净，打包体积可控。

> 本项目前端刻意写成**零依赖静态页面**（无 npm、无 Vite），`wails.json` 中 `frontend:build` 为空，进一步降低构建链路复杂度与离线可用性风险。

### 1.2 Hexo 调用封装

- 所有外部命令统一经过 `internal/core.Runner`：
  - `exec.CommandContext` + `context.CancelFunc`，**异步执行，UI 永不阻塞**；
  - `StdoutPipe` / `StderrPipe` + `bufio.Scanner` 按行读取，通过 Wails 事件 `task:log` **实时推送**到日志面板；
  - Unix 下设置 `Setpgid`、Windows 下 `CREATE_NEW_PROCESS_GROUP`，取消时**连同 npm/node 子进程一起终止**；
  - 任务状态通过 `task:status` 事件推送（进行中 / 成功 / 失败 / 已取消）。
- 启动时检测 `node`、`npm`、`hexo`（含全局 npm prefix 与常见用户目录兜底），失败时给出**中文安装引导**，并提供「一键安装 Hexo」按钮。
- 新建文章默认直接生成带 front matter 的 Markdown（避免中文标题进入文件名、无需启动 CLI）；同时保留 `hexo new`、`hexo publish` 的封装，草稿的「CLI 发布」按钮走 `hexo publish`。

### 1.3 配置读写方式

- 表单模式使用 `gopkg.in/yaml.v3` 的 **`yaml.Node` 原地修改**：保留原文件的注释、键顺序与未涉及的自定义配置，只覆盖界面暴露的字段。
- 原始 YAML 模式在写回前用 `yaml.Unmarshal` 做**语法校验**并校验顶层必须是映射，格式非法时拒绝写入，保证 Hexo 始终能读取配置。
- 写入采用「临时文件 + 原子重命名」，避免写入中断导致配置损坏。

### 1.4 前后端职责

```
前端（frontend/dist）  ──调用──>  window.go.main.App.<方法>()
      ▲                                      │
      └──事件 task:log / task:status ─────────┘
Go 层（app.go）        ：参数校验、中文错误、事件转发、任务编排
core 包（internal/core）：纯业务逻辑，不依赖 GUI，可独立测试
```

前端只负责渲染与交互，不含任何命令拼接；后端方法返回的都是普通结构体与中文错误信息。

---

## 二、环境依赖

### 2.1 运行应用（终端用户）

| 依赖 | 说明 | 检测失败时的引导 |
| --- | --- | --- |
| Node.js 18+（含 npm） | Hexo 的运行基础 | 应用首页显示安装链接 https://nodejs.org/ |
| Hexo CLI | `npm install -g hexo-cli` | 首页提供「一键安装 Hexo」按钮与安装指引 |

**不内置 Node.js 运行时**，这也是边界要求；但应用会在缺失时明确提示而不是崩溃。

### 2.2 从源码构建

- Go **1.22+**（Wails v2.10.2 要求）
- Wails CLI（脚本会自动安装）：
  ```bash
  go install github.com/wailsapp/wails/v2/cmd/wails@v2.10.2
  ```
- 系统 WebView 开发库：
  - **Linux (Debian/Ubuntu 24.04)**：`sudo apt install libgtk-3-dev libwebkit2gtk-4.1-dev`（构建时加 `-tags webkit2_41`）
  - **Linux (Ubuntu 22.04 及更早)**：`sudo apt install libgtk-3-dev libwebkit2gtk-4.0-dev`（不加 tag）
  - **Windows**：WebView2 Runtime（Win11 自带；Win10 需安装）
  - **macOS**：系统自带 WKWebView，无需额外依赖

---

## 三、安装与使用

### 3.1 安装

- **Windows**：运行 `HexoDesk-1.0.0-setup.exe`（Inno Setup 制作），或解压 NSIS 安装包。
- **macOS**：打开 `HexoDesk.dmg`，把应用拖进「应用程序」。
- **Linux**：`sudo dpkg -i hexodesk_1.0.0_amd64.deb`，或赋予 `HexoDesk-1.0.0-x86_64.AppImage` 可执行权限后直接运行。

首次启动请确认首页「运行环境」显示全部就绪；若未就绪，按页面提示安装依赖并重启应用。

### 3.2 使用流程（全程无命令行）

1. **新建站点**：首页 →「新建站点」→ 选择父目录与站点名 → 自动执行 `hexo init`，完成后自动打开。
2. **打开已有站点**：顶栏「打开站点」→ 选择包含 `_config.yml` 的目录 → 应用自动校验。
3. **新建文章**：左侧「文章」→「新建文章」→ 填写标题、文件名、日期、标签、分类 → 创建。
4. **编辑文章**：在列表中点「编辑」→ 左侧 Markdown、右侧实时预览 → `Ctrl/Cmd + S` 或点「保存」。
5. **草稿**：左侧「草稿」可新建、编辑，并支持「发布」（直接移动文件）或「CLI 发布」（`hexo publish`）。
6. **站点配置**：「站点配置」以表单修改常用项；切到「原始 YAML」可编辑完整配置，保存前自动校验。
7. **主题与插件**：输入包名安装（如 `hexo-theme-butterfly`），勾选「安装后设为当前主题」；可一键启用已安装主题、卸载插件。
8. **构建与预览**：「构建与预览」→「一键生成」或「启动预览」（可配置端口、自动打开浏览器、停止服务）。
9. **部署**：「部署」页会先检查 `deploy.type` / `deploy.repo`，通过后「一键部署」。
10. **日志**：底部「任务日志」抽屉实时显示所有输出；「任务日志」页可查看历史、复制日志、取消进行中的任务。

---

## 四、构建与打包

### 4.1 一键构建（推荐）

```bash
bash scripts/build-all.sh
```

该脚本会：构建当前平台 → 生成对应安装包 → 在 Linux 上尝试 Windows 交叉构建 → 产物统一放入 `dist/`。

### 4.2 分平台构建

```bash
# 当前平台（Linux 自动带 webkit2_41 tag）
bash scripts/build.sh

# Linux：AppImage + .deb
bash scripts/package-linux.sh

# Windows x64（Linux 上交叉编译，需 mingw-w64）
bash scripts/build-windows.sh
# 然后在 Windows 上用 Inno Setup 编译 installer/windows/setup.iss

# macOS universal + .dmg（必须在 macOS 上执行）
bash scripts/build-macos.sh
```

原生 Go 构建（仅验证后端逻辑，不产出 GUI 资源）：

```bash
go test ./internal/...
go build -tags webkit2_41 -o hexodesk .
```

### 4.3 产物对照

| 平台 | 构建脚本 | 分发格式 |
| --- | --- | --- |
| Windows | `build-windows.sh` | `HexoDesk.exe` + Inno Setup 安装包（也支持 Wails 内置 NSIS：`wails build -nsis`） |
| macOS | `build-macos.sh` | `HexoDesk.app` / `HexoDesk.dmg` |
| Linux | `build.sh` + `package-linux.sh` | `*.AppImage` / `*.deb` |

---

## 五、项目结构

```
hexodesk/
├── main.go                    # Wails 入口、窗口与平台选项
├── app.go                     # 暴露给前端的服务门面（GUI 层）
├── wails.json                 # Wails 项目配置（静态前端，无 npm 构建）
├── internal/core/             # 纯 Go 业务层，可独立测试
│   ├── models.go              # 数据模型
│   ├── runner.go              # 异步命令执行器（实时日志 + 取消）
│   ├── proc_unix.go / proc_windows.go  # 进程组管理（平台相关）
│   ├── deps.go                # Node/npm/Hexo 检测与安装引导
│   ├── site.go / store.go     # 站点校验、最近站点、设置持久化
│   ├── article.go             # 文章与草稿 CRUD、路径安全校验
│   ├── config.go              # yaml.Node 表单读写 + 原始模式校验
│   ├── package.go / commands.go / utils.go
│   └── *_test.go              # 单元测试
├── frontend/dist/             # 零依赖静态前端
│   ├── index.html / app.css / app.js / markdown.js
├── build/                     # 应用图标（png/ico）
├── scripts/                   # 构建与打包脚本
├── installer/windows/setup.iss
└── README.md
```

---

## 六、测试

```bash
go test ./internal/... -v
```

覆盖：slug 生成与路径穿越防护、front matter 解析、YAML 表单修改保留注释/未知键、非法 YAML 拒绝写入、文章/草稿完整生命周期、异步命令的日志捕获与取消。

---

## 七、常见问题

**Q：首页提示 Hexo CLI 未安装？**
A：点击「一键安装 Hexo」，或手动执行 `npm install -g hexo-cli`；macOS/Linux 若权限不足需加 `sudo`。安装后重启应用。

**Q：Linux 构建报错找不到 `webkit2gtk-4.0`？**
A：Ubuntu 24.04 只有 4.1，请使用 `-tags webkit2_41`（`scripts/build.sh` 已自动处理）；旧系统则改用 4.0 开发包并去掉该 tag。

**Q：部署按钮提示配置不完整？**
A：到「站点配置」填写 `deploy.type`（如 `git`）与 `deploy.repo`；首次使用 git 部署还需安装 `hexo-deployer-git` 插件。

**Q：保存原始 YAML 被拒绝？**
A：应用会校验 YAML 语法与顶层结构，请修正提示中的语法错误后再保存；原文件不会被破坏。

---

## 八、许可证

MIT License，详见 [LICENSE](LICENSE)。
