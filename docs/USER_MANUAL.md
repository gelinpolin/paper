# Paper 用户操作说明书与内核设计（100% 当前实现版）

> 适用基线：本地 `main` 分支（2027-01-02 工作树，含 MyGo `v1.0.0-beta.19`、ADR 0042 单窗口文档标签、ADR 0044 会话恢复/Quick Open/标签溢出拖动重开、ADR 0045 本地诊断日志、ADR 0046 图片升级（WebP/SVG 渲染、块级/浮动图片查看器、批次回滚与 Untitled Save As 插图）、ADR 0047 独立 HTML 导出渲染一致性（安全 raw HTML/CSS、数学/Mermaid 静态 SVG、代码高亮）、ADR 0048 设置/主题/正文字号（Appearance、Body font size、Zoom、侧栏开关与只读摘要）、ADR 0053 懒加载异步工作区文件树、ADR 0054 命名编码主题预设、ADR 0049 文件树工作区监听/上下文菜单/受保护树内移动/系统回收站删除、ADR 0050 Markdown 扩展（脚注/GitHub 提示块/front matter/独立 [TOC]）、ADR 0043 本地链接/链接标签蓝色/表格默认展开/右浮动 HTML 图片、ADR 0024/0034 修正案的 Mermaid 全屏左右分栏源码编辑/实时预览、ADR 0052 界面语言（English / 简体中文））
> 文档标签页生命周期（单窗口多标签、会话恢复文件型标签、Quick Open、Ctrl+Tab 文档切换、标签溢出/拖动/重开、File 菜单 New/Open/Open Recent/Quick Open/Reopen Closed Tab/Save As/Revert/Export/Close Tab、关闭/退出保存提示与恢复副本；无后台自动保存）、
> 工作区文件树与持久化视图偏好、图片选择/剪贴板粘贴/文件拖放、图片渲染（块级/行内/表格/右浮动 HTML 图）、HTML/CSS 选择器与
> `!important`/`font-family` 扩展、表格键盘网格选区与默认展开、
> File > Export to HTML… 菜单（ADR 0038）与 File > Export to PDF… 菜单（ADR 0039），Go 1.27.3，MyGo `v1.0.0-beta.19`，Untie `v0.5.1`，
> Pele `1.13.0`（goja）、fpdf `v0.9.0`。
> 本文档只描述**已经实现并有源码/测试证据**的行为；未实现、受限或仅计划中的能力会在“已知限制”
> 与各节“限制”中明确标出。因此“100%”指覆盖当前实现提供的全部用户可见功能与全部主要内核逻辑，
> 仅描述当前实现的功能与边界。

---

## 目录

1. [一分钟速查](#1-一分钟速查)
2. [快速开始：构建、启动与窗口](#2-快速开始构建启动与窗口)
3. [内核设计：源码唯一事实来源](#3-内核设计源码唯一事实来源)
4. [编辑基础操作](#4-编辑基础操作)
5. [Live Preview：语法隐藏与按需显示](#5-live-preview语法隐藏与按需显示)
6. [Markdown 语法逐项操作指南](#6-markdown-语法逐项操作指南)
7. [表格完全操作指南](#7-表格完全操作指南)
8. [代码块与语法高亮](#8-代码块与语法高亮)
9. [图片操作指南](#9-图片操作指南)
10. [数学公式操作指南](#10-数学公式操作指南)
11. [Mermaid 图表操作指南](#11-mermaid-图表操作指南)
12. [查找替换、跳转与大纲](#12-查找替换跳转与大纲)
13. [剪贴板与复制语义](#13-剪贴板与复制语义)
14. [右键菜单、工具栏与快捷键总表](#14-右键菜单工具栏与快捷键总表)
15. [文件保存、关闭、退出与恢复](#15-文件保存关闭退出与恢复)
16. [状态消息与故障排查](#16-状态消息与故障排查)
17. [已知限制清单](#17-已知限制清单)
18. [测试、验收与开发验证命令](#18-测试验收与开发验证命令)
19. [附录：包地图、常量、ADR 索引与文档可信度](#19-附录包地图常量adr-索引与文档可信度)

---

## 1. 一分钟速查

```text
启动：          ./paper [选项] [file.md ...]（可一次打开多个文件，同一窗口内各为一个文档标签；CLI 参数优先于上次会话）
选项：          -h/--help、-v/--version；未知选项报错退出；-- 之后全按文件名
无参数启动：    ./paper                恢复上次会话仍存在的文件型标签（顺序/活动标签；缺失/非法跳过），无可用标签时打开 Untitled
新建/打开/最近：Ctrl/Cmd + N / Ctrl/Cmd + O / File > Open Recent
Quick Open：    Ctrl/Cmd + P（过滤打开的标签与工作区 Markdown 文件；↑/↓/Enter/Esc）
文档切换：      Ctrl + Tab / Ctrl + Shift + Tab（下一个/上一个标签，首尾循环）
重开已关闭标签：Ctrl/Cmd + Shift + T（最近 20 个文件型标签；Untitled 不记录/不可重开，编辑中 Untitled 草稿崩溃后可恢复）
保存/另存为：   Ctrl/Cmd + S / Ctrl/Cmd + Shift + S
关闭/退出：     Ctrl/Cmd + W / Ctrl/Cmd + Q（Windows 菜单 Exit 无快捷键）
导出 HTML：     File > Export to HTML…（无快捷键，原生保存对话框）
导出 PDF：      File > Export to PDF…（无快捷键，原生保存对话框）
粗体/斜体/下划线：Ctrl/Cmd + B / I / U
行内代码切换：  Ctrl/Cmd + Shift + `    （macOS 同；空光标成对插入并停在中间）
删除线切换：    Alt+Shift+5            （macOS：Ctrl+Shift+`）
链接/图片：     Ctrl/Cmd + K / Ctrl/Cmd+Shift+I（macOS 图片：Cmd+Ctrl+I；打开图片选择器）
清除格式：      Ctrl/Cmd + \           移除粗体/斜体/删除线/代码/链接/<u> 标记
标题 1-6 / 段落：Ctrl/Cmd + 1…6 / 0
提升/降低标题： Ctrl/Cmd + = / -
引用：          Ctrl+Shift+Q           （macOS：Cmd+Alt+Q）
有序/无序列表： Ctrl+Shift+[ / ]       （macOS：Cmd+Alt+O / Cmd+Alt+U）
代码围栏/数学块：Ctrl+Shift+K / M       （macOS：Cmd+Alt+C / Cmd+Alt+B）
插入表格：      Ctrl+T                 （macOS：Cmd+Alt+T）
Source Code Mode：Ctrl/Cmd + /
侧栏开关：      状态栏 Sidebar 按钮 或 View > Toggle Sidebar（保留当前标签）
Files 标签：    Ctrl/Cmd+Shift+E        （已显示 Files 标签时隐藏侧栏）
Outline 标签：  Ctrl+Shift+1（macOS Cmd+Ctrl+1）或 Ctrl/Cmd+Shift+L（已显示 Outline 标签时隐藏侧栏）
Workspace 菜单：Open Folder… / New File… / New Folder… / Rename… / Move to… / Delete… / Refresh（无快捷键）
诊断日志：      View > Open Log Folder / Copy Diagnostics（无快捷键）
缩放：          Ctrl/Cmd+Shift+= / - / 0（Zoom In / Zoom Out / Actual Size）
设置：          Ctrl/Cmd+,（File > Settings…；外观/正文字号/缩放/侧栏/语言）
全屏：          F11（Linux/Windows）或 Ctrl+Cmd+F（macOS）
选择/删除词：   Ctrl/Cmd + D / Shift+D
选择行/作用域： Ctrl/Cmd + L / E       （L 为 MyGo 默认 SelectLine）
跳转到选区：    Ctrl/Cmd + J
缩进/反缩进：   Ctrl/Cmd + [ / ] 或列表行 Tab / Shift+Tab
粘贴纯文本：    Ctrl/Cmd + Shift + V
查找：          Ctrl/Cmd + F
替换：          Ctrl+H（macOS：Cmd+H），另有通用 Ctrl/Cmd+Alt+F
复制渲染文本：  Ctrl/Cmd + C            去掉选区内部完整结构的 Markdown 标记
复制选区源码：  Ctrl/Cmd + Shift + C    复制选区源文本（LF 快照；CRLF/CR 换行会规范为 LF）
块内拆分：      Ctrl/Cmd + Enter        在光标处拆分段落/标题/列表项/引用/围栏代码
文档硬换行：    Shift+Enter            插入反斜杠硬换行（代码/数学/源码模式内为普通换行）
任务勾选：      鼠标点击复选框        [ ] ↔ [x]，一步撤销
打开链接：      Ctrl/Cmd + 单击        http/https/mailto；本地文件/目录；#锚点滚动到标题
当前链接定义：  F12                    打开光标处链接目标
```
---

## 2. 快速开始：构建、启动与窗口

### 2.1 环境与构建

- 语言与工具链：Go。`go.mod` 声明 `go 1.27.3`。
- 直接依赖（`go.mod`）：
  - `github.com/egoist/mygo v1.0.0-beta.19`：原生 UI 与编辑器。
  - `github.com/caelyreth/untie v0.5.1`：TeX 排版内核（仅 `internal/math` 导入）。
  - `github.com/dop251/goja`（固定伪版本）：在纯 Go 中执行 Mermaid 渲染器 Pele（仅 `internal/mermaid` 导入）。
- 不包含 WebView、HTML 编辑器或浏览器运行时；Mermaid 的 JavaScript 只在嵌入式 goja 引擎里运行，不访问浏览器 DOM/网络。

构建与启动（在仓库根目录执行）：

```sh
go build -o paper .          # 生成可执行文件 ./paper
./paper                      # 打开 Untitled 空文档（无路径）
./paper path/to/note.md      # 打开已有文件（文件必须存在且可读）
go run . path/to/note.md     # 开发期直接运行
```

命令行规则（`main.go` 的 `parseArgs`/`checkFiles`）：

- 用法：`paper [-h|--help] [-v|--version] [--] [file.md ...]`。`-h/--help` 打印用法；`-v/--version` 打印 `paper <version>`；未知选项打印错误和提示并以退出码 2 结束。
- `--` 结束选项解析，其后参数即使以 `-` 开头也按文件名处理。
- 每个位置参数必须是已经存在、可读的普通文件，扩展名（大小写不敏感）为 `.md` 或 `.markdown`；缺失文件、目录或其它扩展名在启动前报错退出（退出码 1）。
- 0 个文件参数：先按 `settings.json` 的 `sessionTabs`/`sessionActive` 恢复仍存在的文件型标签（按保存顺序，聚焦保存的活动标签；缺失、目录、非 Markdown、不可读或非法内容的路径被跳过并在状态栏显示 `Skipped N unavailable tab(s) from last session`）。恢复后合并仍匹配的文件型恢复副本（同路径恢复标签保留草稿），清空/修正过期会话；没有可用标签时打开一个无路径的 Untitled 文档标签，可稍后用 File > Save As 保存（ADR 0044）。
- 1 个及以上文件参数：CLI 参数**优先于**上次会话，不恢复旧会话标签；同一窗口内为每个文件打开一个文档标签（单窗口标签工作台，ADR 0042），且最终会话被本次实际打开的文件覆盖。重复打开已打开的文件会聚焦其已有标签。`os.Args` 在启动 MyGo 前被替换为位置文件列表，Paper 自己的选项不会被当作文档扫描。
- 应用名与版本通过 `mygo.App.SetName("Paper")` / `SetVersion(version)` 设置（`version` 默认 `dev`，可用 `-ldflags "-X main.version=..."` 覆盖）。

### 2.2 窗口布局

应用单窗口默认 `900 × 700`（`workbench.go` 的单窗口工作台）。

```text
┌────────────────────────────────────────────────────────────────────┐
│ 文档标签栏：[文档名 ×] [文档名 • ×] … [All Tabs ▾] [＋]           │
├──────────────┬─────────────────────────────────────────────────────┤
│ 侧栏(220,可拖)│ 编辑器（当前文档标签、软换行、无行号）              │
│ Files 或     │                                                     │
│ Outline      ├─────────────────────────────────────────────────────┤
│ 默认隐藏     │ 状态栏：Sidebar | Ln x, Col y | 提示/通知 | 文件名•   │
└──────────────┴─────────────────────────────────────────────────────┘
```

- **窗口标题与标签栏**：窗口标题来自当前标签标题（`<basename> - Paper` 或 `Paper`）；顶部 34 DIP 文档标签栏显示每个标签的 basename、编辑 ` •` 标记与关闭 `×`，末尾固定 `All Tabs` 溢出菜单与 `+` 新建标签；`×` 为 22×22、`+` 为 24×24 的居中方形按钮（图标 11×11 / 13×13），与 12 号标题文字垂直居中。标签行位于水平滚动容器中（`Overflow(ScrollX)`），活动标签变化时自动滚动到可见位置；`All Tabs` 菜单列出全部打开标签（活动标签带选中标记），因此被裁剪的标签也可到达（ADR 0044）。状态栏同时显示当前文件名与 ` •` 修改标记。
- **侧栏**：位于编辑器左侧，默认宽 220 DIP、默认隐藏；右边界有 6 DIP 拖拽手柄（`RoleSplitter`，名称 `Resize sidebar`/`调整侧边栏宽度`，悬停高亮），可用鼠标拖动在 140–480 DIP 间调整（默认 220；双击恢复 220；聚焦后左右方向键每次 ±10、Home/End 到边界；拖动中实时更新，松开时一次性持久化，窗口失去焦点取消并恢复；窄窗口自动收窄布局宽度以保留至少 160 DIP 编辑区且手柄保持在窗口内，存储宽度在窗口变宽后恢复）。使用 MyGo `ui.Tabs` 的底部等宽 `Outline` 与 `Files` 标签，上面显示所选面板（大纲或文件树）。侧栏显示/隐藏、当前标签与宽度持久化为 `sidebarVisible`/`sidebarTab`/`sidebarWidth`；隐藏时记住当前标签与宽度。各自行为见第 12 节。
- **编辑器**：软换行开启、行号关闭；`Markdown` 语言标记驱动列表续行、围栏判断与 token 着色。
- **状态栏**（`internal/shell/shell.go` 的 `statusBar`）：
  1. 最左侧：单一 `Sidebar` 开关（`RoleButton`、带按下态 `Checked`、`KeepFocus`，点击不抢编辑器键盘焦点；显示为无底色/无边框的 16 DIP 面板图标），显示/隐藏整个侧栏并在下次打开时恢复当前标签。
  2. 位置：`Ln 行, Col 列`，均为 1 基显示（内部为 0 基行号/列偏移）。
  3. 提示/状态：优先显示鼠标悬停链接的目标；否则在文件有冲突/删除/只读状态时显示对应通知（见 15.5/16.1）；否则显示最近状态消息。
  4. 右侧：最右端的绑定文档名（无路径时 `Untitled`；未保存修改时末尾 ` •`）。
  5. **开关样式**：`Sidebar` 是仅图标按钮，悬停/选中只改变图标颜色、不绘制背景；与普通小号弱化状态文本区分，点击不改变编辑器键盘焦点。
- **原生菜单栏**：File / Edit / View / Workspace / Window（macOS 还显示应用菜单）。File 由 Paper 自定义（New、Open…、Open Recent、Quick Open…、Save、Save As…、Revert、Export to HTML…/PDF…、Print (PDF Preview)…（`CmdOrCtrl+Shift+P`）、Close Tab、Reopen Closed Tab、Settings…（`CmdOrCtrl+,`）、Quit）；Edit/Window 由 MyGo 角色展开；View 由 Paper 自定义，含 Next Tab、Previous Tab、Move Tab Left、Move Tab Right、Focus Mode（`F8`）、Typewriter Mode（`F9`）、Toggle Sidebar、Toggle Outline、Toggle Files、Zoom In、Zoom Out、Actual Size、Toggle Full Screen、Open Log Folder、Copy Diagnostics；Workspace 由 Paper 自定义，含 Open Folder…、New File…、New Folder…、Rename…、Move to…、Delete…、Refresh（原 Files 侧栏操作）。详见 14.3 与 15 节。

### 2.3 多文档标签模型

- 采用**单窗口文档标签页**（ADR 0042/0044）：CLI 多个文件、File > New/Open/Open Recent、本地文件链接、文件树/拖放打开与 Save As 都在同一窗口内添加或聚焦标签；没有分屏、独立窗口或跨文档合并窗口。
- **标签栏**：每个标签显示 basename、编辑 ` •` 与关闭 `×`，末尾 `All Tabs` 溢出菜单与 `+` 新建 Untitled 标签；点击标签切换当前文档，活动标签高亮，切换时保留各自源码缓冲区、选区/撤销历史和表格/加载器状态。标签重名时按顺序与活动态区分。标签行横向滚动并在激活时自动滚动到可见；`All Tabs` 菜单可选中任何标签（包括滚出视口的标签）。
- **拖动重排**：在标签标题上按下并移动超过 4 DIP 后进入拖拽，释放时以指针 X 最近标签行中心为目标最终索引重排；活动标签 id 保持不变，源码、选区、撤销历史和脏标记都不变，仅更新会话标签顺序。没有拖影/落点线；键盘/菜单替代为 View > Move Tab Left / Move Tab Right（在两端钳制）。
- **文档切换与重开**：`Ctrl+Tab` 激活下一个标签、`Ctrl+Shift+Tab` 激活上一个标签（首尾循环；少于两个标签不动），更新会话活动索引。`Ctrl/Cmd+Shift+T` 或 File > Reopen Closed Tab 从有界 20 条 LIFO 栈重开最近关闭的文件型标签；已打开则聚焦，缺失/不可读候选逐个记录日志并跳过，仅当全部剩余候选都失败时显示 `Reopen failed: <错误>`，空栈显示 `No closed tab to reopen`。Untitled 标签不记录、不可重开（关闭时若有其它标签仍打开，显示 `Closed untitled tab (cannot be reopened)`）；编辑中的 Untitled 草稿由 `internal/recovery` 在崩溃/强杀后恢复（≤1 MiB，见 15.4）。
- **Quick Open**（`Cmd/Ctrl+P` 或 File > Quick Open…）：原生模态对话框（MyGo `ui/command.Palette`），输入框保持焦点，↑/↓/PageUp/PageDown 移动、Enter 选择、Esc 或点击外部关闭并恢复编辑器焦点。候选先列所有打开标签（包括 Untitled 标签；已编辑标签标题带与标签栏一致的 ` •` 脏标记），再列工作区中尚未打开且未超过 200 个上限的 Markdown 文件（`workspace.MarkdownFiles`：跳过隐藏项、`.git`、`node_modules`、符号链接；排序确定）；达到上限时末尾显示禁用的 `Showing first 200 workspace files` 提示。选择打开标签仅聚焦，选择工作区文件用 `OpenFile` 打开并更新会话；Quick Open 绝不修改源码、选区、撤销历史或脏状态，键盘输入在关闭后回到编辑器并继续生效；工作区列表不是实时 watcher（每次打开/失效后刷新）。
- **会话恢复与持久化**：`settings.json` 新增 `sessionTabs`（文件型标签绝对路径，按标签顺序）与 `sessionActive`（活动标签索引）。未保存缓冲区文本**不**写入设置；Untitled 标签不进入会话（若活动标签是 Untitled，保存最近的左侧优先否则右侧文件型标签为活动索引）。打开/激活/关闭/重排/Save As/Files 面板重命名都会通过原子 `preferencesStore.ApplySession` 保持会话最新；普通关窗/退出保留当前文件型标签会话，显式关闭标签从会话移除，显式关闭最后一个标签并确认关窗后清空会话（取消则保持）。启动规则见 15.1/15.8。
- **File 菜单**（Paper 自定义，跨平台一致）：New（`Cmd/Ctrl+N`，新 Untitled 标签）、Open…（`Cmd/Ctrl+O`，多选 `.md`/`.markdown`）、Open Recent（含 Clear Recent）、Quick Open…（`Cmd/Ctrl+P`）、Save（`Cmd/Ctrl+S`）、Save As…（`Cmd/Ctrl+Shift+S`）、Revert、Export to HTML…、Export to PDF…、Print (PDF Preview)…（`Cmd/Ctrl+Shift+P`）、Close Tab（`Cmd/Ctrl+W`）、Reopen Closed Tab（`Cmd/Ctrl+Shift+T`）、Settings…（`Cmd/Ctrl+,`）、Quit。Open Recent 由 MyGo `App.RecentDocuments` 维护；任何平台都不提供 Duplicate/Rename/Move To 文档角色（需要新路径用 Save As；文件树操作负责重命名/删除文件）。
- **View 菜单**：Next Tab（`Ctrl+Tab`）、Previous Tab（`Ctrl+Shift+Tab`）、Move Tab Left / Move Tab Right（无快捷键）、Focus Mode（勾选项，`F8`）、Typewriter Mode（勾选项，`F9`）、Toggle Sidebar（无快捷键）、Toggle Outline（`Cmd/Ctrl+Shift+L`）、Toggle Files（`Cmd/Ctrl+Shift+E`）、Zoom In / Zoom Out / Actual Size、Toggle Full Screen、Open Log Folder、Copy Diagnostics（诊断入口均无快捷键）。
- **Edit 菜单**：MyGo 默认 Cut/Copy/Paste/Select All/Undo/Redo 等角色，与编辑器、活动单元格和表格选区路由集成。
- **打开方式**：CLI 位置参数；File > New/Open/Open Recent；OS 文件管理器打开文件（MyGo `OnOpenFiles` 批量事件）；本地 Markdown 文件链接；把 `.md`/`.markdown` 拖到窗口；文件树点击。已打开的文件被再次打开时聚焦已有标签。
- **视图偏好与 Settings 对话框**：工作区路径、侧栏可见性与当前标签（`sidebarVisible`/`sidebarTab`）、缩放、正文字号（`fontSize`，10–32 DIP，默认 16）、外观主题（`theme`：`system`/`light`/`dark` 及 `github-light`/`github-dark`/`one-dark`/`dracula`/`nord`/`solarized-light`/`solarized-dark`/`monokai`/`tokyo-night`/`catppuccin-mocha`，默认 `system`，ADR 0054）、界面语言（`language`：`system`/`en`/`zh-Hans`，默认 `system`，ADR 0052）和文件型标签会话（`sessionTabs`/`sessionActive`）持久化在 MyGo 用户数据目录的 `settings.json`，所有标签共享并实时广播（见 12.5）。`File > Settings…` 或 `Cmd/Ctrl+,` 打开原生模态设置对话框（ADR 0048）：Appearance 选择器（System/Light/Dark 及 GitHub Light、GitHub Dark、One Dark、Dracula、Nord、Solarized Light、Solarized Dark、Monokai、Tokyo Night、Catppuccin Mocha）、Body font size 文本+步进按钮（校验 10–32）、Zoom 文本+步进按钮（校验 0.5–3）、Show sidebar 开关、只读的 Workspace/Session 摘要与 Language 选择器（跟随系统/English/简体中文，位于 Session 之后）；表单可滚动、标题与 Close 页脚固定，Tab 在对话框内循环、Esc/点击背景/Close 关闭并把焦点还给编辑器。修改立即持久化并应用到所有标签：字体与主题实时重绘正文、标题、表格、公式、HTML/CSS、图片几何与 Mermaid，语言实时重建菜单、标签栏、侧栏/大纲、状态栏、Settings 表单、Quick Open 与文档视图（切换时 Language 选择器保持焦点，关闭设置/Quick Open 后焦点回到编辑器）；无活动表格单元格时不修改任何源码、选区、版本或撤销历史（若存在活动表格单元格未提交文本，切换重建前先将其作为一次正常可撤销编辑提交并干净退出单元格，与打开 Settings/Save/Export 的边界一致），瞬态状态栏消息/表格选区提示与 prompt 错误清空，prompt 标题/按钮、工作区错误与图片查看器默认 alt 随新语言重新本地化。未命名标签的显示名本地化（未命名/未命名 2…），内部会话/恢复 key 保持 `Untitled`/`Untitled N`；MyGo 原生控件通过 `mygo.App.SetLocale` 跟随。主题由 MyGo `Context.SetTheme`/`SetThemes` 驱动：System 跟随桌面，Light/Dark 使用 MyGo 默认浅/深主题，命名编码主题使用 `internal/shell/themes.go` 的固定 `ui.Theme` 调色板、Markdown 链接/行内代码/提示块色、表格链接色与编辑器语法 token 色；命名主题切换同时刷新主编辑器、活动表格单元格与打开的全屏 Mermaid 源码编辑器（保持 Focus Mode 的弱化 token），不修改源码/选区/撤销。没有用户自定义配色、字体族或快捷键编辑器。
- **关闭/退出**：关闭有未保存修改的标签/退出时提示保存、放弃或取消；关闭当前标签按历史聚焦栈切回最近标签，没有历史时切到相邻标签；最后一个标签关闭即关闭窗口（见第 15 节）。恢复副本覆盖文件型与 Untitled 标签（Untitled 使用稳定 key；保存/另存/放弃/关闭时清理；详见 15.4）；关窗/退出保留文件型会话路径，显式关闭移除该标签，显式关闭最后一个标签并确认关窗清空会话。

## 3. 内核设计：源码唯一事实来源

### 3.1 不可协商的不变量

1. **Markdown 源文本是唯一权威文档**（ADR 0001）。缓冲区由 MyGo `editor.Buffer` 持有；没有并行的富文本文档模型。
2. **文档始终是合法普通 Markdown**。保存到磁盘的就是缓冲区逐行原文（保留每行自己的行尾）。
3. **AST/语法节点、投影、装饰、布局、渲染控件、图片/图表/公式缓存全是派生状态**，任何时刻可丢弃并从源重建。
4. **编辑操作只能修改源缓冲区**；不能为了显示去改源，也不能在渲染时悄悄规范化/重写源。
5. **原生 UI**：编辑器、检查框、表格网格、图片、Mermaid SVG、数学路径都由 MyGo Native UI 绘制；没有 WebView/HTML/JavaScript 编辑器实现。
6. **坐标单位显式**：应用层内部统一使用 UTF-8 字节偏移；另一个坐标只有“行号”。字素簇移动由 MyGo 编辑器内部处理，应用不做字节↔字素↔UTF-16 的隐式转换。

### 3.2 包边界与职责

```text
main.go / workbench.go / menu.go / i18n.go / diagnostics.go / preferences.go / workspace_host.go / media.go / export_menu.go / pdf_export.go / recovery_import.go
  └─ CLI 解析与校验、本地诊断日志初始化与菜单动作、单窗口文档标签工作台（会话恢复/Quick Open/重开/关闭提示/文件型与 Untitled 恢复副本）、
     自定义应用菜单（File/Edit/View/Workspace/Window）、settings.json 偏好与会话原子存储、旧版恢复导入、
     HTML/PDF 导出对话框与后台导出、图片/文件夹/保存对话框宿主、文件拖放分类与派发

internal/document      唯一编辑缓冲区封装、逐行行尾快照、快照比较/重置辅助（文件读写由 MyGo 回调驱动）
internal/markdown      MyGo 解析器的唯一使用处；输出只含本地类型（Kind/Node/Doc/Table/Item…）与字节区间
internal/projection   纯函数 Build(doc, selections, mode) → 隐藏范围、引用条、任务框、标题行、face run、表格/图片/图表/公式/HTML 描述符
internal/editing       源码级编辑命令：加粗切换、列表缩进、块拆分、表格结构编辑、渲染文本复制、emoji 短代码
internal/htmlcss       纯样式层：HTML 片段与 CSS 子集解析、选择器/优先级/继承/!important/字体族计算
internal/math          Untie 后端中立边界（Engine/Request/Result）；内嵌 STIX Two Math 字体；唯一导入 Untie 的包
internal/mermaid       Pele + goja 后端中立边界；输出 SVG 字节与稳定错误码；唯一导入 goja 的包
internal/assets        图片验证/导入与 Markdown 图片语法（PNG/JPEG/GIF/WebP/SVG 校验、SVG 安全/嵌套 data URL 检查、文档目录内相对引用、assets/ 唯一命名与失败批次回滚）
internal/export        独立 HTML 与 A4 PDF 导出纯 Go 渲染器：HTML 安全转义/嵌入 CSS/无 JS，复用 `internal/htmlcss` 输出白名单标签与计算后内联样式，数学经 `internal/math` 输出静态无脚本 SVG，闭合 Mermaid 围栏经 `internal/mermaid` 输出静态 SVG（失败回退转义源码），围栏代码用 MyGo 纯 Go `ui/syntax` 分词器高亮（ADR 0047）；PDF 用 fpdf + 嵌入字体回退栈（Droid Sans 常规/粗体、Droid Sans Fallback CJK、Liberation Mono、DejaVu Sans、Noto Sans Symbols/Symbols 2、Noto Emoji、多语 Droid Sans 脚本字体、NanumGothic）及非 BMP 码点 BMP PUA 重映射；复用 `internal/htmlcss` 做块级/行内 HTML/CSS 排版，数学经 `internal/math` 生成向量路径，完整表格分页（含行内原子行高）、PDF 书签大纲与 `#标题` 内部跳转、代码高亮回调、本地/`data:` 图片（块级与行内）；只依赖标准库、markdown、htmlcss、math、mermaid、MyGo ui/syntax、fpdf、x/image sfnt
internal/settings      settings.json 值类型、规范化/夹取、读取与原子保存（缺省/损坏回退默认；含 language 规范化）
internal/i18n          纯 Go 界面文案目录（英文文案作 key + 简体中文映射、语言选择规范化/系统首选语言解析、fmt 动词一致性测试；无 MyGo UI 依赖）
internal/diag          本地诊断日志（<userData>/logs/paper.log）：线程安全、stderr 镜像、1 MiB 上限与 .1 轮转、失败回退；无网络/遥测
internal/workspace     工作区目录列举（Markdown 过滤、深度上限）与受保护的创建/重命名/移动（MoveInto：防覆盖 UniquePath、.. / 根 / 越界 / 符号链接 / 自身后代拒绝）/删除操作
internal/shell         唯一导入 MyGo ui/style/editor.View 的包：挂载编辑器、执行投影、快捷键、表格/图片/图表/公式/大纲/文件树/图片插入/生命周期桥接/查找等交互
internal/recovery      文件型与 Untitled 标签的恢复副本 sidecar 存储与 per-tab Keeper（Store/Keeper/Restore、untitled key）；启动恢复与旧版副本导入
internal/boundary      边界测试：阻止 ui/style/editor.View、goja、Untie 越界泄漏
internal/markdowntest  测试/语料辅助（不参与生产运行时）
```

强制的架构边界（`internal/boundary` 测试守护）：

- 只有 `internal/shell` 可以导入 `github.com/egoist/mygo/ui`、`ui/style`、`ui/editor` 的视图类型；`main` 包导入 MyGo 根包（App/Window/Menu/Dialog），通过 `FileHost`/`WorkspaceHost`/`MediaHost` 接口与 shell 解耦。
- `internal/assets`、`internal/export`、`internal/htmlcss`、`internal/settings`、`internal/workspace`、`internal/i18n` 都是无 UI 依赖的纯 Go 包。PDF 的纯 Go 渲染（含字体覆盖检查、`internal/math` 向量公式）位于 `internal/export`；只有 `main` 包把 MyGo `ui.ParseSVG` 用于 Mermaid 栅格化、把 `ui/editor` 分词器用于代码高亮，再通过回调交给导出器。
- `internal/markdown` 是唯一接触 MyGo `ui/markdown/parser` 的包，且不向外交出任何 MyGo 类型。
- 只有 `internal/math` 导入 Untie；只有 `internal/mermaid` 导入 goja。
- `markdown`、`projection`、`editing`、`document` 都不依赖 UI 世代，因此升级 MyGo 主版本时优先只改 `shell`。

### 3.3 一帧的数据流

```text
用户按键 / 鼠标 / 粘贴 / 菜单命令
        │
        ▼
MyGo editor.Buffer（权威 Markdown 源码，UTF-8 字节偏移）
        │  version 递增
        ├──────────────► document.SrcVersion()：按版本缓存 LF 规范化快照
        ▼
markdown.Parse(src)（每次源变化完整解析；仅选区变化时复用上次 Doc）
        │  nodes / tables / items / outline / definitions / anchors…
        ▼
projection.Build(doc, selections, RevealSpan)（纯函数）
        │  Replacements / QuoteBars / TaskBoxes / Headings / Runs / Code / Tables / Images / Diagrams / Math…
        ▼
shell.Apply()
        ├─ 请求异步图片 / Mermaid / 数学渲染（按内容/主题键缓存，不阻塞 UI）
        ├─ 生成 editor.Replacements（隐藏标记、引用条、任务框、<sup>/<sub>、数学内联对象）
        ├─ 生成 editor.Blocks（表格、分隔线、图片、Mermaid、数学块）
        ├─ 生成 editor.LineStyles（标题字号、代码等宽）与 LineBackgrounds（代码底色）
        ├─ 生成每行 token face（粗体/斜体/删除线/行内代码及 15 种组合、下划线、引用弱化、代码高亮；源码模式清空）
        ▼
MyGo 编辑器布局/绘制；源缓冲区从不被投影写入
```

关键点：

- 用户输入首先修改缓冲区。MyGo 编辑器通过 `onInput` 钩子把 Tab、Cmd/Ctrl+Enter、Cmd/Ctrl+C、emoji 短代码等拦截并转换为缓冲区事务；其它按键走编辑器自己的编辑路径。
- `Mount` 中注册 `ui.Effect`：依赖 `st.Version()` 与 `st.Selections()`；在 `ui.Untrack` 中调用 `Apply()`。任何文本或选区变化都会重建投影。
- 表格单元格激活时，主编辑器的 `Apply` 被暂停；单元格用一个小型 MyGo 编辑器内嵌在被隐藏的源单元范围内，输入实时写回缓冲区（见第 3.8 与第 7 节）。

### 3.4 坐标、编码与行尾

- **规范坐标：UTF-8 字节偏移**，与 `editor.Buffer` 的 `Pos{Line, Col}`（Col 为字节）、解析器的 `Node.Start/End`、投影的 `Range`、`Selection{Anchor,Head}` 一致。区间为 `[Start, End)`。
- **行号**是应用拥有的第二坐标（0 基）；`Doc.LineStart/LineEnd/LineTextEnd/LineOf` 提供映射。
- **字素簇**：光标左右移动、按词移动、退格删字、IME 提交由 MyGo 编辑器内部按字素处理；公开偏移始终是字节，因此应用不需要做字素↔字节转换。
- **UTF-16**：当前没有任何 OS/剪贴板边界要求 UTF-16 偏移，代码中也没有相关转换。
- **行尾**：`editor.Buffer` 记住每一行自己的行尾；`Document.Bytes()` 通过 `buf.WriteTo` 逐行写回，因此 LF、CRLF、CR（老式 Mac）和混合行尾在保存后逐字节保留。
  - 解析器读取的是 `Document.Src()`：按 `\n` 规范化的快照（`SrcVersion` 按缓冲区版本缓存）。解析器看到的行尾统一为 LF，但源缓冲区/保存保持原始行尾。
  - `Document.Replace(start,end,text)` 插入换行时，把文本中的换行改写成文档的主流行尾（`buf.LineEnding()`）；表格编辑使用 EOL-aware 行插入助手，按锚点行/最近前行的 LF/CRLF/CR 与 EOF 无尾换行保持原行尾。在 EOF 无尾换行时删除最后一个表体行或表尾表格，`DeleteTableRow`/`DeleteTable` 会从前一行文本末尾开始删除，连同该行完整 LF/CRLF/CR 行尾与目标行/表到 EOF 一起移除，保留前一行文本且不留下孤立 `\r`/`\n`；表格位于文档首行时删除到 EOF。
  - 已知限制：应用级“复制渲染文本”走 LF 快照，所以 CRLF/CR 文件的渲染复制结果是 LF 规范化文本；直接源码复制（Ctrl/Cmd+Shift+C）仍是原文。
- **Unicode 测试**：CJK、emoji/ZWJ、组合字符、混合行尾、无末尾换行、无效 UTF-8/NUL 都有解析、投影与保存测试覆盖。

### 3.5 Markdown 解析层（`internal/markdown`）

解析调用：

```go
p := parser.New(parser.Default | parser.ExtDollarMath)
```

- 使用 MyGo 内置 Markdown 解析器（`parser.Default` 已包含 GFM 表格/任务列表/删除线/自动链接、脚注、数学、告警、提及、引用等扩展；再额外开启单美元 `ExtDollarMath`）。
- **Parse 永不失败**：不完整或非法结构只是不产生对应节点，源码按原样显示，用户继续编辑。
- 输出是本地类型，不导出 MyGo 类型：
  - `Doc` 保存源字符串、行起点索引、节点列表、列表项 `Item`、表格 `Table`、引用块、缩进代码范围、块列表、定义行、锚点等。
  - `Node` 带 `Kind`、`Start/End`（字节）、所属块、行号、`Markers`（要隐藏/替换的语法字节）、`Code`（围栏/公式体）、`Lang`、`Dest`、`Title`、`Alt`、`Open`、`Checked`、`Level`、`BoxStart/BoxEnd` 等。
- 节点种类（`markdown.Kind`）：`Heading`、`Strong`、`Emphasis`、`Code`、`Link`、`Bullet`、`Definition`、`CodeBlock`、`TableBlock`、`Quote`、`Task`、`ThematicBreak`、`Image`、`InlineHTML`、`HTMLComment`、`HTMLBlock`、`HardBreak`、`Entity`、`Script`、`MathBlock`、`Math`。
- 解析器不做增量 diff；每次源版本变化完整解析（见第 3.11 性能）。仅当源版本未变（例如只移动光标/改选区）时 `shell.ensureParsed` 复用上次 `Doc` 与派生结果（大纲、定义文本、引用弱化行、`<mark>` 范围、代码 token）。
- 解析器把“源码中真实存在”的字节范围交给投影；投影只根据这些范围隐藏标记，不会重写任何字节。例如 ATX 标题 `## 标题 ##` 的开头 `## ` 和结尾 ` ##` 都是 marker；Setext 标题的下划线行是 marker；围栏的开/闭围栏行是 marker；链接的括号与目标部分是 marker。

### 3.6 投影层（`internal/projection`）

`Build(doc, selections, mode) Result` 是纯函数：相同源码与选区永远得到相同结果。当前 shell 固定使用 `RevealSpan`（ADR 0004；`RevealLine`/`RevealBlock` 仍存在但已被比较后否决）。

投影输出（`projection.Result`）：

| 字段 | 用途 |
|---|---|
| `Replacements` | 要隐藏/替换的源码区间及可选显示文本（如无序列表 `• `、实体解码文本、`<sup>/<sub>` 空替换等） |
| `QuoteBars` | 引用前缀区间，shell 画成连续左边框 |
| `TaskBoxes` | 任务项复选框区间及勾选状态 |
| `Headings` | 标题行与级别，映射为行字号样式 |
| `Runs` | 粗体/斜体/删除线/行内代码的字节区间（含分隔符）与组合 `Style` 位掩码；交给 token 管线映射到 token face |
| `Code` | 围栏代码块内容行范围（`CodeSpan`），用于等宽与底色 |
| `Tables` | GFM 表格描述（行列、对齐、单元格范围、行号） |
| `Rules` | 分隔线所在行 |
| `Images` | 独占一行的块图片描述 |
| `ImageInlines` | 非块级行内图片描述（源码区间、alt/src/title/link、raw HTML `width`/`height`/`max-width` 上界）；触及区间即揭示源码 |
| `Diagrams` | Mermaid 围栏块描述（源码范围、代码范围、是否已显示源码） |
| `Scripts` | 成对简单 `<sup>/<sub>` 描述 |
| `MathBlocks` / `MathInline` | 显示公式块/行内公式描述 |

投影的合并/去重规则：

- `Replacements` 按起点排序；起点相同时范围更长者优先（例如整行隐藏的分隔线/表格/围栏优先于行内的列表 bullet/任务框/引用条）。
- `filterDescriptors` 丢弃与文本替换重叠的引用条/任务框，保证同一区间不被两个描述符争抢。
- 对**已显示源码的 Mermaid 块**，`suppressRevealedDiagramMarks` 移除与其重叠的父级标记（引用条、bullet、checkbox、替换），避免围栏源码上叠画 `│`、`•` 或复选框。
- 被成功投影的公式/表格/图片如果落在表格单元格内，主投影会跳过（表格单元有自己的局部渲染规则；数学在单元格内保持源码）。

### 3.7 Shell 与 MyGo 编辑器的集成（`internal/shell`）

`App` 持有：

- `doc *document.Document`：文件 + 缓冲区；`st *editor.State`：MyGo 编辑器状态（绑定同一 `Buffer`，`SoftWrap: true`、`LineNumbersOff`）。
- `host FileHost`、`hostState FileState`：绑定 workbench 标签宿主的保存/状态桥（名称、路径、Edited、ReadOnly、Conflict、Deleted；生产由 `main` 包 `tabDocumentHost` 实现）；未绑定宿主时 shell 走独立的 `internal/document` 路径（测试/旧用）。
- `media MediaHost`：原生图片选择器回调（未绑定时 Insert Image 回退为 `![]()` 占位）。
- `workspaceHost WorkspaceHost` 与文件树状态（工作区根、树快照、展开/选中行、内嵌命名对话框）；`prefs` 共享视图偏好（工作区、侧栏可见性、缩放、正文字号、外观主题）。
- `parsed *markdown.Doc`、`parsedVersion/parsedValid`、`runs`、`codeTokens/codeCache`、`defsText`、`quoteLines`、`markRanges` 等派生缓存；`sourceMode bool` 是 Source Code Mode 的纯派生 UI 状态（不改源）；进入源码模式会清空/失效表格多单元格选区，源码模式下的复制/剪切/粘贴/删除与菜单都作用于可见源码编辑器。
- 查找、大纲、链接悬停、表格单元格、表格网格选区、图片/图表/数学加载器、滚动状态、尺寸效应等交互状态。

`App.Mount` 做这些事：

1. 注册编辑器语言 `Markdown`（`editor.Language` + `HighlighterFunc` 返回 `faces` tokenizer）。
2. 图片/Mermaid/数学加载器完成时通过 `ctx.Post` 回调 `Apply + Relayout`（只做一次合并刷新）。
3. 注册快捷键（格式/段落/编辑/视图，详见 14.3），并通过 `ui.Shortcut` 提供编辑器外焦点回退；`App.handleShortcutKey` 在 `onInput` 与 `cellInput` 最前面拦截与 MyGo 默认键位冲突的按键并消费事件。
4. 建立两个 `ui.Effect`：一个跟踪活动单元格编辑器；一个跟踪主编辑器 `Version/Selections` 并调用 `Apply`（单元格激活期间仅重解析派生数据）。
5. 布局：`Column(workspace Row[outline (可显隐), editorCol Column[editor, statusBar]])`；设置 `OnInput`、`OnDefinition`、`NoDefinitionLink`、右键菜单和焦点。
6. 监听窗口尺寸变化：编辑器高度/宽度变化时重建投影并 `Relayout`（单元格激活时暂缓重建，避免丢焦点）；图表主题签名变化时重绘；正文字号变化时更新编辑器/单元格字体、重建投影并 `Relayout`，不改源码或选区。

`Apply` 的职责：解析（必要时）→ `projection.Build` → 请求异步图片/图表/公式 → 组装 `editor.Replacement`、`editor.Block`、`editor.LineStyle`、`editor.LineBackground`、`TextBackground`、token runs → 交给 MyGo 编辑器。它**只读**缓冲区。

### 3.8 编辑事务与命令

所有应用命令都直接改 `doc.Buffer()`，因此：

- 撤销/重做与普通输入共用同一历史（MyGo `Buffer`）；
- 一个用户动作若涉及多段字节修改，使用 `Buffer.Transact` 合并为一步撤销；
- 执行命令后把选区设到合适位置（`st.SetSelections`），再触发 `Apply`。

应用层命令（`internal/editing` 与 `shell/input.go`、`table.go`）：

| 命令 | 源码行为 | 撤销 |
|---|---|---|
| 粗体/斜体/删除线切换（Ctrl/Cmd+B、Ctrl/Cmd+I、Alt+Shift+5 或 mac Ctrl+Shift+`） | 在选区两侧插入/删除 `**`/`*`/`~~`；空光标成对插入并把光标放中间；若标记在选区外侧或包含在选区内也能识别并去除；活动单元格改作用于单元格 | 一步 |
| 下划线/行内代码/链接/图片/清除格式（4.9） | `<u>…</u>`、反引号定界符（自动升长、空光标成对）、`[text]()`/`[]()`、`![alt]()`/`![]()`、移除与选区重叠的标记与 `<u>/<ins>` 标签（嵌套范围合并） | 一步 |
| 段落命令（4.9） | `Ctrl/Cmd+1…6`/`0` 设置 ATX 标题/段落（保留引用 `>` 容器前缀）；`Ctrl/Cmd+=`/`-` 提升/降低级别；引用/有序/无序列表逐行增删/转换（保留引用前缀）；代码/数学围栏包裹或移除；2×2 表格在独立行插入 | 一步 |
| 编辑辅助（4.9） | SelectWord/DeleteWord（Unicode 含 CJK）、SelectScope（当前行/单元格）、Indent/Outdent、JumpToSelection、PastePlain、文档 `Shift+Enter` 硬换行 | 一步 |
| 列表缩进（Tab / Shift+Tab） | 光标所在列表项行首插入/删除最多 2 个空格；不到行首或无空格不破坏内容 | 一步 |
| 块拆分（Ctrl/Cmd+Enter） | 在空光标处拆段落/引用/列表项/标题/围栏代码，见第 4.4 节 | 一步 |
| emoji 短代码 | 在正文输入 `:name:` 结束时替换为 emoji，见第 4.6 节 | 一步（恢复到本次输入前） |
| 任务勾选 | 点击复选框，把 `[ ]`↔`[x]`（`[X]` 也视为勾选） | 一步 |
| 表格结构操作 | 增删行列、移动行列、对齐、删除表、清空多选单元格、单元格文字写回 | 一步（每动作） |
| 链接打开 | 不修改源码 | — |

表格激活单元格是一个独立的小 `editor.State`（`editor.NewBuffer(local)`），它：

- 显示已解码的单元格文本（仅规范 `<br>` 在代码 span 外解码为本地换行）；非活动单元格也按同一规则把规范 `<br>` 显示为换行，并按列宽自动软换行（ADR 0030）；
- 本地输入通过 `SanitizeCellText` 写回（`|`→`\|`、换行→`<br>` 等，保持 GFM 合法）；
- 立即用 `doc.Replace` 写回单元格的源字节区间，保持主缓冲区为唯一历史；
- 主缓冲区被其它途径修改（如菜单撤销）时，从源重建单元格编辑器（`resyncCellFromSource`）。

### 3.9 持久化与文档生命周期（`workbench.go` 与 `internal/document`）

桌面应用的文档生命周期由 Paper 的 `appWorkbench` / `tabDocumentHost` 管理（ADR 0042/0044，取代 ADR 0035 的 MyGo `Documents` 多窗口模型）；`main.go` 创建单窗口 workbench，每个文档标签是一个 `docTab`：

- **读取**（`readSnapshot`）：`io.ReadAll` 后交给 `editor.NewBuffer(string(data)).Snapshot()`，不做编码转换、BOM 剥离或行尾规范化；文件不是合法 UTF-8 或含 NUL 字节时拒绝打开。
- **写入**（`writeSnapshotAtomic`）：取出缓冲区快照的精确字节，同目录临时文件 + `fsync` + `rename` 原子替换，保留已有文件权限位（新建 `0644`）；逐行行尾（LF/CRLF/CR/混合）和末尾是否有换行都逐字节保留。
- **相等比较**（`snapshotsEqual`）：逐行比较内容与每行自己的行尾；撤销回文件原内容时标签恢复为“未编辑”，不重写源。
- **路径与状态**：`tabDocumentHost` 实现 `shell.FileHost`，负责标签标题、Save As 路径更新、关闭/退出保存提示、原生保存对话框、冲突/只读/删除状态与恢复副本。`UpdateFileState` 把 `FileState` 更新到状态栏/文档路径并触发相对图片/链接重新解析；`App.Reload` 重载精确快照并清空活动单元格、表格选区与行级表格 UI 状态、重置撤销历史。Save As/文件树 Rename 还会更新路径、标签名、文件监听、keeper、会话与重开栈，并强制 Markdown 扩展名（见 15.2/15.5）。
- **会话持久化**：文件型标签路径与活动索引通过 `preferencesStore.ApplySession` 原子写入用户数据目录的 `settings.json`（不保存未保存缓冲区文本，Untitled 标签省略；Untitled 草稿由恢复 sidecar 单独保护）；启动恢复/CLI 优先级见 15.8。
- `internal/document` 仍保留文件读写/原子保存/CanSave/Reload API，用于无宿主的 shell 测试与兼容路径；`Snapshot` 精确保留逐行行尾，导入/导出与撤销语义不依赖第二个文档模型。
- 没有并行富文本文档或规范化层；保存到磁盘的就是缓冲区快照的原始 Markdown。

### 3.10 崩溃恢复（`internal/recovery`）

- 恢复副本由 `internal/recovery`（用户数据目录内的 sidecar store）管理，由 `workbench.go` 的 `startKeeper`/`restoreRecovery` 接线：每个文件型标签和每个已编辑的 Untitled 标签各启动独立 `Keeper`；空/未修改的 Untitled 不写副本。Untitled 使用稳定的 `untitled-<16 hex>` key 并记录显示名（`Untitled`、`Untitled 2`…）。
- 编辑停止约 1 秒且最长 5 秒内为未保存变更写副本（约 200 ms 轮询、原子写入）；保存成功、File > Save As、File > Revert、放弃并关闭标签或正常关闭/退出后清除/迁移副本（退出时在全部标签确认后才清除，取消会保留）。Save As 到新路径会停止旧 keeper、移除旧路径副本并在新路径重启 keeper（不复制旧副本）；文件树 Rename 会把现有旧路径副本迁移到新 key、更新路径与文件戳并重启 keeper。
- 崩溃或强制终止后，下次启动 `restoreRecovery` 先恢复文件型草稿（原文件仍存在且大小/修改时间匹配副本、草稿内容与磁盘不同、合法 UTF-8、无 NUL；若对应已从会话恢复的干净文件标签，则把草稿合并进该标签并标记已编辑而不是复制标签），再恢复 Untitled 草稿（key 为 `untitled-<16 hex>`、`Entry.Path` 为空、内容非空/合法 UTF-8/无 NUL/≤1 MiB；按保存名称自然排序并避开已有文件标签及其它草稿标题）；无会话恢复时恢复标签标为已编辑并激活，有会话恢复时恢复草稿不会抢走会话活动标签（见 15.4/15.8）。
- 无效 UTF-8、含 NUL 或超过 1 MiB 的 Untitled 草稿不写入副本；若同一 key 已有旧副本，会在下一次 keeper tick（约 200 ms，未去抖）移除；在该 tick 之前崩溃仍可能恢复上一份有效副本，tick 之后重启不会恢复过期内容。更大的草稿需先 Save As 才会受保护。
- 旧版恢复副本由 `recovery_import.go` 在启动时一次性非破坏导入：从 `recovery.legacy`/`recovery.legacy.*` 旧 store 目录和遗留 MyGo Documents 布局 `Recovery/Markdown-Document-md` 读取仍与磁盘匹配、合法且与磁盘不同的文件型草稿，写入当前 `<userData>/recovery` store（已存在 key 跳过），并写 `recovery.imported` 标记；旧目录不改名不删除；旧版无路径草稿不导入。恢复/导入失败只记日志，没有恢复提示弹窗。
- 关闭/退出时对每个已编辑标签逐项询问保存/放弃/取消（不静默写盘）；恢复失败/非法副本只记日志并跳过。详见 15.4 与 15.8。

### 3.11 异步任务、版本守卫与缓存

| 子系统 | 执行方式 | 缓存/限制 | 过期结果处理 |
|---|---|---|---|
| 图片（`shell/images.go`） | 单个后台 worker 读取/解码（PNG/JPEG/GIF 首帧），UI 线程只取缓存并请求刷新 | 进程级缓存，按解析后的路径或 `data:` 摘要；源尺寸上限 16384 px/边、64 Mi 像素；解码最长边 4096 px；文件变化请求驱动的重查（默认 2s 冷却，尺寸/修改时间变化重读；同尺寸同 mtime 时用 SHA-256 内容比对） | 按条目 generation 应用结果；只对当前条目应用，状态或位图指针变化才发一次合并刷新 |
| Mermaid（`shell/mermaid.go`、`internal/mermaid`） | 单个 worker 串行调用 goja 中的 Pele；一个 goja runtime 串行渲染 | 解析后的 `*ui.SVG` 缓存 64 项/32 MiB（当前帧用到的条目固定不驱逐）；源码上限 100 KiB、边 5000、输出 4 MiB、像素 16M、单次超时 2s；超时丢弃 runtime，下次懒重建 | 请求按 (源码, 主题, 字体) 哈希；过期 generation 不覆盖新条目；同一槽位排队合并 |
| 数学（`shell/math.go`、`internal/math`） | 单个 worker 懒加载 Untie 引擎/字体；显示公式在列宽未知时不排版，列宽变化重新请求 | 结果缓存 128 项（当前帧条目固定，可能暂时超界）；key 含渲染器版本、源码、模式、字号、对齐、最大宽度 | 按 generation/slot 合并与拒绝过期；关闭窗口取消并关闭引擎（worker 不 join） |
| 代码高亮（`shell/highlight.go`） | UI 线程同步分词，但命中缓存可复用 | 每 App LRU：64 项/32 MiB，key=语言+行前缀+内容 SHA-256（不含偏移，块移动也能复用） | 缓存属派生状态，源变化后按 key 自然失效 |
| 解析文档（`shell.ensureParsed`） | 源版本不变时复用 `Doc` 及派生缓存；任何编辑回退完整解析 | 源快照按缓冲区版本缓存（`Document.SrcVersion`） | 版本守卫避免“旧文本+新版本”配对 |

`internal/mermaid` 的引擎契约是后端的：`Describe() Capabilities`、`Render(ctx, Request) (Result, error)`、`Close()`；`Result` 只含格式、SVG 字节、宽高、图类型。调用者看不到 goja/Pele 类型或原始错误文本。`internal/math` 同理：`Engine.Render` 返回 `Result`（宽度、基线、命令列表、诊断、无障碍文本），错误被映射为稳定错误码/消息，shell 收到失败时回退到源码。

### 3.12 渲染子系统要点

- **排版**：正文字号来自 `fontSize` 设置（默认 16 DIP、范围 10–32 DIP；`shell.documentFontSize` 为默认值），主编辑器、表格单元格、行内公式与脚本共用；标题 H1–H6 行内字号按正文的 `2.0/1.75/1.5/1.3125/1.125/1.0` 倍缩放（默认 `32/28/24/21/18/16` DIP）、字重 700（`projection.HeadingFontSizeFor`）；`<sup>/<sub>` 与表格单元格脚本按正文 0.72× 缩放，上标基线 +0.30×、下标 −0.18×；显示公式 1.25× 正文（默认 20 DIP），行内图片行高与 alt chip、浮动图片段落高度、链接下划线与 HTML/CSS 根字号同源缩放。
- **行内 face**：`Strong/Emphasis/Strikethrough/Code/Underline` 通过每行 `projection.Run` 的 `Style` 位掩码转为 token；`resolveRuns` 合并所有覆盖同一区间的 face，粗体/斜体/删除线/行内代码可任意组合（15 种非下划线组合分别占用 `TokenStrong`、`TokenEmphasis`、`TokenVariable`、`TokenPunctuation`、`TokenConstant`、`TokenNumber`、`TokenString`、`TokenCode`、`TokenEscape`、`TokenOperator`、`TokenTag`、`TokenAttribute`、`TokenMeta`、`TokenLink`、`TokenInserted`；主题模板用 `Palette.Text` 或行内代码色（`TokenLink` 用链接色并由 `TokenCode` 语义覆盖保持斜体+删除线+代码组合的代码色）并打开对应 Bold/Italic/Strikethrough/Font 设置）。`TokenDeleted` 恢复 MyGo 默认 diff 红色；围栏代码高亮在 `codeTokenKind` 中把语法 token 归并到保留默认颜色的类别槽（Text/Keyword/Type/Function/Property/Code/Regexp/Comment/Heading/Deleted/Strong/Emphasis），避免与组合 face 冲突。`<u>/<ins>` 下划线节点使用唯一备用槽 `TokenInvalid`（主题为 `Palette.Text` + Underline）；由于 MyGo 只有 25 个 `TokenKind`，下划线与其它 face 的组合无法全部同时呈现（详见 17.3 与 ADR 0005/0029 修订）。`<mark>` 用文本背景色 `rgba(255,214,0,0.35)` 自绘，链接悬停高亮用 `Palette.Accent` 18% alpha。Source Code Mode 时 `Apply` 清空 replacements/blocks/行样式/背景/runs/token，不改源码。
- **引用**：引用前缀 `>` 隐藏，换成左侧 4 DIP 边框 + 15 DIP 内边距（总替换宽 19 DIP），逐层嵌套逐条绘制；引用内普通文本使用 `TokenComment` 基础 face 变弱（代码行/围栏/缩进代码除外）。
- **列表**：无序列表 marker 隐藏并显示 `• `；有序列表数字保留源码原样（不自动重排编号）；嵌套缩进保留；任务列表 marker 换成 14×14 复选框（20 DIP 占位），可点击切换源。
- **分隔线**：`***`/`---`/`___` 整行替换为 17 DIP 高的线条块。
- **代码**：围栏行隐藏，内容行等宽字体 + `Palette.Surface` 背景；System/Light/Dark 的语法 token 颜色来自 MyGo 默认编辑器主题，命名编码主题使用 `themeSpec.syntax` 调色板（关键字、类型、函数、属性、字符串/行内代码、正则、注释、删除等）；Mermaid 围栏不画普通代码底色，而是图表块。
- **表格**：整块替换为原生网格块（块高由实际内容测量；默认完全展开显示全部行，可用工具栏/右键菜单 `Collapse table` 折叠为最高 280 DIP 的内部滚动视口、`Expand table` 恢复全部行；行最小高 28 DIP、随多行内容自动增长），单元格支持行内 Markdown 多行渲染、列宽内软换行与就地编辑（第 7 节，ADR 0030）；多单元格选区支持指针框选与**键盘网格导航/扩展**、TSV 复制/剪切/粘贴、ragged/显式空语义、短行物化与自动扩行列，raw 收尾安全修复/紧凑无外管行与任务列表前缀支持、失效选区落回文档编辑器、清空/剪切/右键菜单路由到选区（ADR 0030/0031 及 2026-12-22 修正案）。
- **HTML/CSS**：块级与行内 HTML 由 `internal/htmlcss` 计算后原生渲染（ADR 0032 及 2026-12-22 修正案）：支持标签/类/ID/复合/后代/子/相邻兄弟（`+`）/通用兄弟（`~`）/逗号选择器、属性选择器（`[attr]`、`= ~= |= ^= $= *=`，可选 `i`）、结构伪类（`:first-child`/`:last-child`/`:only-child`/`:nth-child(an+b)`、受限 `:not()`）、`!important` 优先级、首字体族与行内根边框/圆角；不执行脚本、不加载外部 CSS、无 WebView 或完整 CSS 引擎；源字节不变，光标进入块/span 时显示源码。详见 6.12 与 17.4。
- **图片**：独占一行的图片整行替换为位图块（Markdown/未指定尺寸的 raw HTML 默认居中，不超过 640 DIP 或编辑器列宽；raw HTML `<img>` 支持 `width`/`height`/`align`/`style`/`max-width` 并限制在列宽内），不可交互的图片点击后回到源行编辑；可渲染 HTML 块内的 `<img>` 由同一异步 loader 原生绘制并显示 alt 回退；百分比尺寸按容器有效内容宽（显式宽度扣除内边距/边框/外边距；flex 行内先扣除 `gap*(n-1)` 并按子项份额收缩）解析，行内图片同时受列宽与行高限制；PDF 行内 raw HTML `<img>` 的百分比 `width`/`max-width` 按实际段落宽解析；加载后的图片保留 alt（或 `Image`）可访问名称。
- **数学**：显示公式块画在首行上方（`Block.Above`），居中、按列宽折行；行内公式在就绪后作为测量过的替换对象画在文本基线上；失败时去掉块/替换，露出可编辑源码。
- **Mermaid**：整段围栏（开围栏到闭围栏，含结尾换行）隐藏，图表位于块上方；就绪图表在光标/选区进入块内时就地显示围栏源码并隐藏预览块（就地揭示），离开后恢复预览；加载/错误卡片仍显示卡片与下方源码；控制按钮、缩放/平移和全屏对话框均为派生 UI 状态，不写源。

### 3.13 性能数据（仓库记录的基准，非本次重测）

以下数字来自 `docs/PROJECT_STATE.md` / ADR 0016/0021/0022/0023/0028，属于特定机器（如 Ryzen 5 5600）的测量，仅供趋势参考，不应当作本机保证：

- 1 MB 文档：`markdown.Parse` 约 42.8 ms、86.6 MB 分配、128,938 allocs；`projection.Build` 约 9.25 ms、15.6 MB、219 allocs（M3 优化后）。
- 源不变时的 `ensureParsed` 复用：约 360 ns/op、0 allocs（1 MB 文档）。
- Go 代码高亮首次构建（无缓存）：约 24 ms/op、13.87 MB、68k allocs / 1 MB Go 代码；缓存复用约 2.78 ms/op、1.65 MB、2 allocs。
- Mermaid 首次引擎加载约 247 ms，稳定渲染约 1.8–2.4 ms；引擎链接体积约 15 MB 级。
- 解析仍为每次编辑完整解析；增量解析被测量后推迟（ADR 0016）。

### 3.14 决策记录（ADR）索引

完整文本在 `docs/decisions/`，关键决策：

| ADR | 主题 |
|---|---|
| 0001 | Markdown 源码是权威文档（Source-First） |
| 0002 | MyGo Native UI 平台及版本固定 |
| 0003 | 解析器边界：封装 MyGo parser，不引入 Goldmark 运行时 |
| 0004 | Live Preview 揭示粒度：span 级（行/块级被否决） |
| 0005 | 行内 face：strong/emphasis/code → MyGo token |
| 0006 | 列表续行交给编辑器 Markdown newline |
| 0007 | 复制过滤语义（渲染复制 vs 源码复制） |
| 0008 | 链接可操作性与提示 |
| 0009 | 链接形式（内联/标题/引用/自动/裸 URL/邮件） |
| 0010 | 引用定义行隐藏 |
| 0011 | 引用块揭示与连续左边框 |
| 0012 | 交互式任务复选框 |
| 0013 | 块级图片渲染与异步加载 |
| 0014 | 行内 HTML、注释、硬换行、实体 |
| 0015 | 大纲与查找替换 |
| 0016 | 解析器测试、模糊测试与性能；增量解析推迟 |
| 0017 | M4 审计：缓存/异步、剪贴板、无障碍、恢复、CI |
| 0018 | Mermaid 预览（Pele + goja + MyGo SVG） |
| 0019 | 交互式表格编辑 |
| 0020 | 活动单元格内嵌编辑器 |
| 0021 | 代码语法高亮 |
| 0022 | 内核补全批次（缓存、块拆分、锚点、引用/标记样式等） |
| 0023 | 推迟项清理批次 1（行/列移动、高表滚动、多选清除、HTML img 等） |
| 0024 | Mermaid 交互（缩放/平移/全屏） |
| 0025 | 表格拖拽排序与滚动 |
| 0026 | 图片重验证（无 UI 线程 I/O） |
| 0027 | 行内 HTML `<sup>/<sub>` 基线脚本 |
| 0028 | 基于 Untie 的原生数学渲染 |
| 0029 | 快捷键约定、编辑命令与 Source Code Mode |
| 0030 | 表格多行/自动换行/自适应行高与块高、TSV 多选剪贴板 |
| 0031 | 表格行/列移动保留原始空格、管道形状与行尾 |
| 0032 | 原生 HTML 块/行内 HTML 与基础 CSS；修正案加入属性选择器、结构伪类、兄弟组合器、`!important`、`font-family` 首族与行内根边框 |
| 0033 | 交互/侧栏/滚动动画（原生、派生、可中断） |
| 0034 | Mermaid 查看器缩放/平移/全屏与就地源码编辑 |
| 0035 | MyGo Documents 桌面文档生命周期（历史设计：多窗口、菜单、保存提示、恢复；已由 ADR 0042 单窗口标签取代） |
| 0036 | 工作区文件树、持久化偏好、View 菜单与缩放 |
| 0037 | 图片选择、剪贴板粘贴与文件拖放 |
| 0038 | HTML 导出菜单与原生保存对话框（File > Export to HTML…，无快捷键） |
| 0039 | PDF 导出菜单、fpdf + 嵌入字体回退栈（Droid Sans/DejaVu/Noto Symbols/Noto Emoji/NanumGothic 与脚本字体，非 BMP PUA 重映射）、复用 htmlcss 的 HTML/CSS 排版、PDF 书签大纲/内部跳转、表格全量分页与 Mermaid 整图（File > Export to PDF…，无快捷键） |
| 0040 | 编辑器与 PDF 大纲和跳转：共享 `markdown.AnchorIndex`、PDF 书签/内部锚点链接、编辑器原始 HTML `<a href>` 链接 |
| 0041 | 标签式侧栏、单一 Sidebar 开关与 Workspace 菜单 |
| 0042 | 单窗口文档标签、侧栏底部等宽标签、Files 面板与工作区隔离 |
| 0043 | 本地文件链接、链接标签蓝色、表格默认展开、右浮动 HTML 图片与文档标签图标对齐 |
| 0044 | 文件型标签会话恢复（`sessionTabs`/`sessionActive`）、Quick Open、`Ctrl+Tab` 文档切换、标签溢出/拖动/重开（ADR 0042/0036/0041 修正案） |
| 0045 | 本地诊断日志（<userData>/logs/paper.log，轮转/上限、stderr 镜像、隐私）与 View 菜单 Open Log Folder / Copy Diagnostics |
| 0046 | 图片升级：本地 WebP/SVG（安全校验与 alt 回退）、块级/浮动图片原生查看器（指针/AT press 激活、极小图片隐藏按钮、窗口缩放重新适配）、多图批次回滚与 Untitled Save As 插图（含 ADR 0013/0026/0032/0037 修正） |
| 0047 | 独立 HTML 导出渲染一致性：复用 htmlcss 的安全 raw HTML/CSS 子集、数学/Mermaid 静态 SVG（严格 SVG 白名单清洗）、MyGo 纯 Go 分词器代码高亮、`Options.Lang` |
| 0048 | 设置对话框与外观/主题/正文字号：原生模态 Settings（Appearance System/Light/Dark、Body font size 10–32 DIP、Zoom 0.5–3、Sidebar 开关与只读 Workspace/Session 摘要）、实时共享偏好与标题/脚本/行内公式等比缩放 |
| 0049 | 文件树工作区监听（防抖/过滤/生命周期）、行/面板上下文菜单与禁用态、受保护树内移动（拖动与 Move to… 提示）以及 Delete 移入系统回收站（MyGo `Shell.TrashItem`，无应用内回收站） |
| 0050 | Markdown 扩展：脚注（引用/定义、统一导出渲染顺序编号、跳转与复制）、GitHub 提示块（解析器分类的彩色 callout）、文档开头 YAML/TOML front matter（元数据卡片与导出标题回退）、独立 `[TOC]`（派生目录与内部链接）；HTML/PDF 导出、复制语义与限制 |
| 0051 | 编辑器视图模式（Focus Mode F8 语义色弱化、Typewriter Mode F9 光标行居中）与打印预览回退（File > Print (PDF Preview)…，临时 A4 PDF + 系统查看器）；通用分屏延期评估 |
| 0052 | 界面语言 i18n（English/简体中文）：`internal/i18n` 纯 Go 文案目录、`settings.json` `language` 持久化、Settings Language 选择器、菜单/对话框/窗口/Quick Open 实时切换与 MyGo `SetLocale`；切换重建视图不改源码/选区/撤销，挂载代际守卫与浮层焦点恢复 |

---
## 4. 编辑基础操作

### 4.1 编辑模型

- 打开文档后，编辑器获得键盘焦点。整个文档就是一个 Markdown 文本缓冲区；所见即源码（隐藏只是视觉投影）。
- 编辑器基于 MyGo `ui/editor`：支持选区、软换行、IME、撤销/重做、多选区基础能力、查找替换条、转到行、右键菜单。应用层只补充 Markdown 专用命令。
- 主光标/选区以字节偏移保存；状态栏显示 1 基行列。
- **多光标/多选区**：MyGo 编辑器仍支持 `Ctrl/Cmd+Alt+↑/↓`（上/下加光标）以及右键菜单 Selection 子项（Select Next Occurrence / Select All Occurrences / Expand Selection）；原 MyGo 默认 `Ctrl/Cmd+D` 与 `Ctrl/Cmd+Shift+L` 已分别改绑 Select Word 与 Toggle Sidebar，因此这两个快捷键不再触发多选区。注意：应用级 Markdown 命令（格式/段落命令、`Ctrl/Cmd+Enter`、emoji 短代码）以主选区/单光标为准；`Ctrl/Cmd+Enter` 要求恰好一个空选区，emoji 转换要求恰好一个空选区。

### 4.2 光标、选区、输入法与撤销

- 点击定位光标；拖拽选择；`Shift+方向键/Home/End/PageUp/PageDown` 扩展选区；平台修饰键按词/按文档边界移动（见第 14 节）。
- **隐藏标记上的光标移动**：MyGo 编辑器把替换区间当作一个对象字符，方向键一次跨过整个隐藏标记；空替换（如隐藏的 `**`）不占一步；点击/选区映射由编辑器处理，不需要应用转换。
- **IME（中文/日文等）**：输入法组合过程由 MyGo 编辑器内部管理；应用不拦截组合按键。提交后的文字进入缓冲区并触发重解析/重投影。仓库已有人工验证过的 CJK IME 基本路径；表格单元格内 IME、Mermaid 揭示块内 IME 仍列在人工验证矩阵中。
- **撤销/重做**：使用 `Buffer` 的统一历史。应用每条命令使用一步事务；表格单元格输入与表格结构操作共用主缓冲区历史。菜单撤销（`Editor` 菜单命令）若在单元格激活时触发，会同步重置单元格字段。网格（未激活单元格）中的表格结构操作执行后，主光标停在被操作表格起始位置的前一字节边界并保持当前文档视口；随后 `Ctrl/Cmd+Z` 撤销只恢复源码/表格网格，不把光标或视口跳回文档顶部，也不把表格揭示为源码。
- 常用：`Ctrl/Cmd+Z` 撤销；`Ctrl/Cmd+Shift+Z` 重做（Windows/Linux 也支持 `Ctrl+Y`）。

### 4.3 Enter：列表/引用续行（编辑器 Markdown 行为）

编辑器语言被注册为 `Markdown`，因此 MyGo 的 `markdownNewline` 生效（`internal/shell/shell.go` 设置语言名；`ui/editor/markdown.go` 实现）：

- 在**引用行**按 Enter：新行自动延续同一组 `>` 前缀（`> `、`>> ` 等）。
- 在**无序列表项**按 Enter：新行延续缩进、引用前缀和同一 marker（`- `、`* `、`+ `）。
- 在**任务项**按 Enter：新行延续 marker，但复选框重置为未勾选 `[ ]`。
- 在**有序列表项**按 Enter：新行延续 delimiter（`.` 或 `)`），数字自动加 1（`1.`→`2.`，`2)`→`3)`）。
- 在**空列表项**（marker 后无内容）按 Enter：删除该行 marker（结束列表）；引用+列表组合时保留引用前缀的清除规则由编辑器决定。
- 在**围栏代码块内部**按 Enter：不触发列表/引用续行，只做普通换行。
- 其他位置按 Enter：普通换行。

这些行为全部由编辑器直接修改缓冲区实现，不在应用层重写。测试证据：`internal/shell/input_test.go` 的 `TestEditorContinuesLists`（含 CJK）、`TestContinuationIsOneUndoStep`、`TestLanguageIsNamedMarkdown`；ADR 0006。

### 4.4 Tab / Shift+Tab：列表项缩进

当且仅当（`shell/input.go` 的 `indentList`）：

- 当前**只有一个空光标**；
- 光标位于某个列表项的行上（`markdown.ItemAt(line)` 成功）；

则：

- `Tab`：在该行行首插入两个空格，把该项降一级（缩进 2 空格），光标随内容右移 2。
- `Shift+Tab`：删除行首最多两个已有空格，把该项升一级；行首没有空格则什么都不做。
- 作为一步撤销。

其他场景 `Tab`/`Shift+Tab` 交还 MyGo 编辑器默认 Tab/Backtab 行为（例如段落中 Tab 按编辑器规则缩进/插入，不对文本做结构改写）。测试：`TestTabIndentsAndOutdents`、`TestTabLeavesParagraphs`、`TestIndentItem`。

### 4.5 块拆分：`Ctrl/Cmd+Enter`

在**恰好一个空光标**处触发（`shell/input.go` 调用 `editing.SplitBlock`）；无论成功与否，按键都被应用消费，不会落回编辑器默认 `NewlineBelow`。规则（`internal/editing/split.go`）：

| 光标位置 | 结果 |
|---|---|
| 空行（行首即行尾） | 拒绝：交给默认换行行为（不额外插空行） |
| 普通段落中间 | 在光标处插入 `\n\n`，光标移到第二段开头 |
| 行尾（非最后一行） | 在当前行后插入空行，光标落在空行开头 |
| 行尾（最后一行，EOF 无换行） | 补 `\n\n`，光标落在新段落行首 |
| 引用、ATX 标题、列表项、任务项 | 插入 `\n\n` + 重复其结构前缀（如 `> `、`## `、`- `、`1. `/下一编号、`- [ ] `），第二块保持同一类型；标题内的容器前缀也保留 |
| 列表项/引用里嵌套标题 | 重复完整容器前缀与标题前缀（如 `> - # `） |
| Setext 标题 | 在标题文字中间拆分：第一块保留 `=`/`-` 下划线，第二块复制标题文字前缀；多行 Setext 标题只能在最后一行行尾或下划线行尾打开新块；在下划线不合法位置拒绝 |
| 围栏代码块内容行中间 | 关闭旧围栏、用相同围栏字符/长度与 info string 重新打开新围栏；若在引用/列表容器内，代码行续行前缀（如 `> `）会保留在新围栏前 |
| 围栏代码块开头/结尾行或最后内容行行尾 | 在整块之后插入新空段落（若块未闭合，先自动补上闭围栏）；拒绝在围栏行的结构字符内部拆 |
| 结构 marker/定义行/隐藏块（表格、分隔线、HTML 块/块注释、定义、缩进代码、setext 下划线、闭哈希串、容器前缀） | 拒绝，不损坏源码 |

整个操作是一个 `Transact` 撤销步骤。测试：`internal/editing/split_test.go`、`internal/shell/split_test.go`（含 `TestCtrlEnterSplitsBlocksAndUndoesOneStep`、`TestCtrlEnterOnFenceLineOpensParagraphAfterBlock`、`TestCtrlEnterOnOpenFenceClosesBlock`、`TestCtrlEnterRefusedInMarkers`）。

### 4.6 Emoji 短代码自动转换

在正文（非行内代码、非围栏代码；`shell/inCodeRange` 排除代码节点内部）输入以冒号结尾的文本时，若末尾形成已知 `:name:` 短代码（`internal/editing/emoji.go`）：

- 仅在恰好一个空选区、非表格单元格（`a.cell == nil`）时触发（单元格内由单元格编辑器处理普通输入）。
- 名称大小写不敏感，字符范围限 ASCII 字母/数字/`_`/`+`/`-`；完整名称最多 32 字节。
- 匹配成功时：写入本次输入文本并把完整 `:name:` 替换为对应 emoji 的两个编辑包在同一个 `Buffer.Transact` 中；因此单次 `Ctrl/Cmd+Z` 直接恢复本次输入前的缓冲区内容，不产生中间 `:name:` 撤销步骤。
- 未知名称、非正文（代码内）、带选区、或不以结束冒号结尾：不触发，保留普通输入。
- 短代码表内嵌在 `internal/editing/emoji.go`（常见 GitHub 风格名称）。测试：`TestEmojiShortcodeTypingAndUndo`、`TestEmojiShortcodePerCharacterTyping`、`TestEmojiShortcodeLeavesUnknownAndCodeAlone`、`TestEmojiShortcodeAtCodeBoundaries`。

### 4.7 粗体切换：`Ctrl/Cmd+B`

`shell.ToggleBold` 调用 `editing.ToggleEmphasis(buf, selection, "**")`：

1. 若选区两侧紧邻 `**`：删除两侧标记，选区回到文字上；
2. 若空光标：插入 `****` 并把光标放在中间（下一步输入即斜体/粗体文本）；
3. 若选区自身以 `**` 开头且以 `**` 结尾（长度至少 4）：删除选区首尾的标记，选区收缩到内部文字；
4. 否则在选区首尾各插入 `**`，选区包含原文字（位于标记内）。

实现用“在选区边界做两次插入/删除”的原子事务，使撤销时选区能精确映射回原位。整个操作一步撤销。表格单元格激活时，`Ctrl/Cmd+B` 改作用于**当前单元格的小编辑器**（`toggleCellBold`），不会误改主编辑器隐藏的表格源码选区。

### 4.8 删除线切换：`Alt+Shift+5`（macOS ``Ctrl+Shift+` ``）

`shell.ToggleStrikethrough` 与粗体共用 `editing.ToggleEmphasis`，标记为 `~~`：

1. 若选区两侧紧邻 `~~`：删除两侧标记，选区回到文字上；
2. 若空光标：插入 `~~~~` 并把光标放在中间；
3. 若选区自身以 `~~` 开头且以 `~~` 结尾（长度至少 4）：删除选区首尾标记；
4. 否则在选区首尾各插入 `~~`，选区包含原文字。

一步撤销。活动表格单元格内由 `toggleCellStrikethrough` 作用于单元格小编辑器；主编辑器与单元格右键菜单都提供 `Strikethrough` 项（菜单显示当前平台的快捷键）。

### 4.9 其它格式与段落命令

- **行内**（主编辑器与活动单元格小编辑器均可用）：`Ctrl/Cmd+I` 斜体（`*`）；`Ctrl/Cmd+U` 下划线（`<u>…</u>`，支持成对插入/删除）；``Ctrl/Cmd+Shift+` `` 行内代码（自动选择比内容更长的反引号定界符，空光标插入成对反引号并停在中间）；`Ctrl/Cmd+K` 链接（空光标 `[]()`，选区包成 `[text]()` 并把光标放到目标括号；整段 `[text](dest)` 选区再次触发会移除链接语法）；图片（Windows/Linux `Ctrl+Shift+I`，macOS `Cmd+Ctrl+I`）；`Ctrl/Cmd+\` 清除格式（移除与选区重叠的粗体/斜体/删除线/代码/链接以及成对 `<u>`/`<ins>` 标记；空光标先自动选中所在词；嵌套标记的删除区间会合并，一步撤销）。
- **块级**（仅主文档；活动单元格激活时块级快捷键忽略）：`Ctrl/Cmd+1…6` 设置 ATX 标题、`Ctrl/Cmd+0` 转回段落（保留最多 3 个前导空格与 `>` 引用容器前缀）；`Ctrl/Cmd+=` / `Ctrl/Cmd+-` 提升/降低标题级别（段落 → H1、H3 → H2、H1 保持；降低 H1 → H2 … H6 → 段落）；`Ctrl+Shift+Q`（macOS `Cmd+Alt+Q`）引用；`Ctrl+Shift+[` / `]`（macOS `Cmd+Alt+O/U`）有序/无序列表（转换已有列表并保留引用容器前缀，逐行编号）；`Ctrl+Shift+K`（macOS `Cmd+Alt+C`）代码围栏；`Ctrl+Shift+M`（macOS `Cmd+Alt+B`）数学块围栏；`Ctrl+T`（macOS `Cmd+Alt+T`）在独立行插入 2×2 表格模板（替换选区、行中插入会先断行）。围栏/数学块命令在对应围栏内部再次触发会移除围栏行。
- **编辑与视图**（主编辑器）：`Ctrl/Cmd+D` 选中光标所在词（Unicode 字母/数字/组合标记/下划线，含 CJK）；`Ctrl/Cmd+Shift+D` 删除选区或光标所在词；`Ctrl/Cmd+E` 选中当前活动单元格全部或当前行文本；`Ctrl/Cmd+J` 把光标行滚动到视口中央；`Ctrl/Cmd+Shift+V` 粘贴纯文本（活动单元格内走单元格粘贴路径）；`Ctrl/Cmd+[` / `]` 缩进/反缩进列表项（否则执行编辑器 Indent/Outdent）；`Ctrl/Cmd+/` 切换 Source Code Mode；`Ctrl/Cmd+L` 使用 MyGo 默认 `SelectLine`（即 Select Line 命令）。
- **表格单元格内**：`Shift+Enter` 仍由单元格路径处理为本地换行并写回 `<br>`（不是文档硬换行）；`Ctrl/Cmd+Shift+Backspace` 删除当前数据行；`Ctrl/Cmd+B` 等行内快捷键作用于单元格小编辑器。
- **硬换行**：主文档（非源码模式、非代码/数学节点内）按 `Shift+Enter` 在选区处插入 `\`+换行的 Markdown 硬换行标记，一步撤销；代码块、行内代码、数学与 Source Code Mode 内回退为编辑器普通换行，避免把反斜杠写成代码内容。
- **视图与窗口**：状态栏单一 `Sidebar` 按钮或 View > Toggle Sidebar 显示/隐藏整个标签式侧栏并记住当前标签；`Ctrl/Cmd+Shift+E`（View > Toggle Files）与 `Ctrl/Cmd+Shift+L`（View > Toggle Outline）分别显示/切换 Files 与 Outline 标签（已显示该标签时隐藏侧栏）；Workspace 菜单提供 Open Folder…/New File…/New Folder…/Rename…/Delete…/Refresh；`Ctrl/Cmd+Shift+=` / `-` / `0` 放大/缩小/实际大小（0.5–3 并持久化）；`F11`（Linux/Windows）或 `Ctrl+Cmd+F`（macOS）切换原生全屏；文件/保存/导出命令见 14.3 与第 15 节。
- 所有命令统一在 `internal/editing/commands.go` 中以 `editor.Buffer` + `editor.Selection` 操作，使用单次 `Transact` 保证一步撤销，选区通过 `applyEdits` 映射；命令只改源缓冲区，不写渲染层。

---

## 5. Live Preview：语法隐藏与按需显示

### 5.1 总体规则

- 默认使用 **span 级揭示**（ADR 0004）：
  - 行内结构（强调、粗体、行内代码、链接、行内 HTML、实体、硬换行等）：选区/光标**触及该结构的源区间（包含边界）**时，其源码标记显示；选区离开后隐藏。
  - 块/行级结构（标题行、列表/任务/引用、块级图片整行、注释块、数学块、Mermaid 块、表格块等）按各自的区间/行规则揭示；具体见下表。
  - “触及”包含零宽光标恰好位于区间边界。
- 显示切换只是重新计算投影；**从不修改源字节**，也不移动光标/选区（点击引发的除外）。
- 隐藏的语法在缓冲区里仍然存在；光标跨过隐藏标记时由编辑器视为一个对象字符。

### 5.2 各类结构的揭示粒度与显示方式

| 结构 | 平时（未触及） | 触及/进入时 | 粒度 |
|---|---|---|---|
| ATX/Setext 标题 | `#`/闭合 `#` 或下划线隐藏；行按标题字号显示 | 原来字节可见，标题样式保留 | 标题结构区间（通常为标题所在行；Setext 含下划线行） |
| 粗体/斜体/删除线/下划线/行内代码及组合 | 分隔符与 `<u>`/`<ins>` 标签隐藏；文本按组合 face 显示（下划线仅支持简单纯文本） | 分隔符/标签显示为源码，样式保留 | 每个 span |
| 链接（内联/引用/自动/裸 URL） | 方括号、目标、标题等隐藏；只显示链接文本 | 整个链接源码显示 | 每个链接 span |
| 无序列表 bullet | `- `/`* `/`+ ` 隐藏，显示 `• ` | 原 marker 显示，bullet 替换消失 | 每个 item marker（受块级替换优先级影响） |
| 有序列表编号 | **不隐藏**，始终按源数字显示 | 同左（无变化） | — |
| 任务项 | 复选框绘制为 14×14 原生控件；前导 bullet/空格隐藏 | 进入该区域时显示原始 `[ ]`/`[x]` 源码 | 任务 marker 区间（点击复选框切换是独立操作） |
| 引用 | `>` 前缀隐藏，绘制左边框；引用内普通文本弱化 | 引用区间被选区内触及/包含时，所有 `>` 前缀与原始文本显示（无边框替换） | 引用块（整个引用节点） |
| 分隔线 | 整行隐藏，绘制 17 DIP 水平线块 | 显示 `***`/`---`/`___` 原文 | 所在行 |
| 围栏代码块 | 开闭围栏隐藏；内容行等宽 + 代码底色/高亮 | 光标进入围栏/内容范围时显示完整围栏与源码（仍等宽/高亮） | 代码块节点区间 |
| 表格 | 整个表格源块隐藏，显示原生网格 | 单元格编辑是在网格内进行（不整体变源码）；若主编辑器选区严格落在表格内部，会回退显示表格源码 | 表格块（特殊，见第 7 节） |
| 块级图片 | 独占一行的图片整行隐藏，显示图片块/占位 | 光标位于该行时显示 `![alt](src)` 源行 | 该行（line 级） |
| 硬换行（行尾两空格/反斜杠） | 尾部标记隐藏，保留换行 | 光标在该行时显示标记 | 该行 |
| 下划线 `<u>/<ins>` | 标签隐藏，纯文本内容按下划线显示 | 标签显示为源码，下划线样式保留 | 每个标签对 |
| 块 HTML 注释 | 注释块整行隐藏 | 光标位于任何一行时显示源码 | 注释块行范围 |
| 行内 HTML 标签 | 可绘制的普通标签隐藏（保留内部文字） | 光标触及标签/内容时显示整个标签源码 | span/标签区间 |
| 实体 `&amp;` | 显示解码后的字符（如 `&`） | 光标触及时显示实体源码 | span |
| 简单 `<sup>/<sub>` 对 | 整段替换为缩小并上/下移基线的文本对象 | 触及该 span 时按普通行内 HTML/源码显示 | span |
| 显示数学块（`$$…$$`、`\[…\]`） | 整块隐藏，公式块画在其上方 | 光标/选区触及块内任意行时，公式保持可见且其下方显示原始 TeX 源 | 块（行范围） |
| 行内数学（`$…$`、`\(…\)`） | 公式渲染为行内测量对象 | 触及时公式隐藏，显示 `<delimiter>code<delimiter>` 源码 | span |
| Mermaid 围栏块（就绪） | 整个围栏块隐藏，图表画在其上方 | 光标/选区触及块内任意行时，预览块不绘制，源码就地显示；离开后恢复预览（加载/错误卡片仍保留卡片并在下方显示源码） | 块（行范围） |

### 5.3 隐藏/显示的边界细节

- **优先级**：同一字节区间若同时被整行块（分隔线、表格、围栏、Setext 下划线、定义行等）和行内 marker（bullet、任务框、引用条）覆盖，整行替换胜出；`filterDescriptors` 保证不出现两个描述符覆盖同一区间。
- **表格边界**：主编辑器光标停在表格块起始/结束边界时**不会**把表格变成源码（这样在表格紧邻位置输入不会破坏隐藏源码）；连续输入会进入相应单元格。主编辑器选区与表格块发生非零重叠时则回退显示源码，作为直接编辑兜底。
- **Mermaid 揭示屏蔽**：Mermaid 块显示源码时，投影会移除落在其范围内/与它重叠的父级引用条、bullet、任务框、文本替换，确保围栏源码上没有叠画 `│`、`•` 或复选框；就绪图表的预览块在揭示时不再绘制。
- **列表内引用**：引用作为列表项内容时，连续引用前缀按引用块处理；列表续行上的引用条会用不可见占位文本把宽度补到与列表内容对齐（`Invisible` 替换用背景色绘制）。
- **行尾归一化的可见差异**：编辑器缓冲区保留每行原始行尾；解析/投影读 LF 快照，但所有范围映射回源字节偏移，因此 CRLF/CR 文档的视觉与行号正常。

---

## 6. Markdown 语法逐项操作指南

以下按“源码怎么写 → 平时看到什么 → 怎么编辑/揭示 → 限制”说明。未列出的 MyGo 解析器扩展不等于有专门渲染；见 6.14。

### 6.1 标题（ATX 与 Setext）

```markdown
# 一级标题
## 二级标题 ##
### 三级标题

Setext 一级
==========

Setext 二级
----------
```

- **ATX**：1–6 个 `#` 后跟空格/制表符（或行尾）。开头 `#` 串及其后一个空格、结尾成对的闭合 `#` 串作为 marker 隐藏；行应用标题字号与粗体。
- **Setext**：标题文本下一行的 `===…`（1 级）或 `---…`（2 级）作为下划线行隐藏；标题行仍按级别显示；`---` 在无前置标题文字时才是分隔线，解析按 CommonMark/MyGo 规则区分。
- 字号（`projection.HeadingFontSizeFor`）：H1–H6 默认 `32/28/24/21/18/16` DIP（分别 2.0/1.75/1.5/1.3125/1.125/1.0 × 正文字号）；字重 700；正文字号默认 16 DIP，可由 Settings 设为 10–32 DIP 并实时缩放。
- 标题级别变化、增删标题后，大纲在同一帧更新（`doc.Outline()` 由同一解析结果派生）。
- 光标进入标题结构时显示原始 `#`/下划线；标题行文字可在源码中继续编辑。
- 大纲标签从解析节点构造：去掉 `#`/闭合哈希/下划线/链接括号与目标/强调分隔符/HTML 标签，图片用 alt，实体用解码字符，折叠多余空白；空标题显示 `(empty heading)`。

### 6.2 段落、软换行与硬换行

```markdown
这是一个段落，可以软换行
仍然属于同一段。

这一行末尾有两个空格  
强制换行。

这一行末尾有反斜杠\
也强制换行。
```

- 普通换行是软换行：同一段落内排版时可视作换行/折行，空行才分段。
- **硬换行**：行尾两个及以上空格，或行尾反斜杠 `\`。标记在非当前行隐藏（保留真实换行）；光标在该行时显示空格/反斜杠，便于修改。
- 硬换行的换行字节本身永远不会被删除或改动。
- 主题中普通正文自动软换行（编辑器 `SoftWrap: true`）。

### 6.3 行内样式：粗体、斜体、删除线、行内代码、下划线及组合

```markdown
**粗体** · *斜体* · ***粗斜体*** · `行内代码` · ~~删除线~~ · <u>下划线</u>
**粗体 `代码`** · ~~删除线 `代码`~~ · *斜体 `代码`* · **~~粗体删除线~~**
转义：\*不是斜体\*、\# 不是标题、\`不是代码\`
```

- 支持 `*`/`_` 的强调与 `**`/`__` 的加粗，以及组合（如 `***`）；MyGo 解析器按 CommonMark 定界规则匹配。
- 删除线支持 `~~删除线~~` 与单波浪号 `~删除线~`（MyGo `ExtStrikethrough`）；渲染为普通文字颜色加删除线。表格的活动单元格与静态单元格同样渲染。
- 下划线支持行内 HTML `<u>…</u>` 与 `<ins>…</ins>`（属性允许，例如 `<u class="x">`），标签本身作为行内 HTML 标记平时隐藏，内层纯文本带下划线显示；光标进入对应 span 时显示源码标签。当前只接受简单纯文本 inner（无嵌套节点/尖括号/换行）；`<u>**x**</u>` 这类嵌套写法回退为普通行内 HTML，不产生下划线节点。
- **15 种组合完整叠加**：粗体、斜体、删除线、行内代码四个面可任意组合（`***粗斜体***`、`~~**x**~~`、`**~~x~~**`、`~~*x*~~`、`~~***x***~~`、`**`+行内代码、`~~`+行内代码、`**~~`+行内代码 等）。投影用 `Style` 位掩码合并所有覆盖同一区间的 face（`resolveRuns` 联合所有 face，不再只取最内层，行内代码也不再原子胜出）；`internal/shell` 为 15 种组合各分配一个 token kind 并设置对应主题 flags，代码组合使用等宽 + 代码色 + 对应粗体/斜体/删除线。
- **下划线组合边界**：`Underline` 是第五个位，但 MyGo 只有 25 个 `TokenKind`（15 个已用于上述组合、8 个代码高亮默认类别、1 个正文 `TokenText`、1 个备用槽）。因此单独的下划线使用备用槽 `TokenInvalid` 渲染；下划线与粗体/斜体/删除线/行内代码同时出现时，编辑器只能落到下划线槽（显示下划线、丢失其它面），源码仍是完整的组合标记。表格非活动单元格用 `ui.RichText` runs，可同时叠加粗体/斜体/删除线/下划线/行内代码；活动单元格与主编辑器同一限制。详见 17.3 与 ADR 0005/0029。
- 行内代码支持单个/多个反引号定界，内容按等宽 token 显示；代码内部不解析强调、链接、emoji 短代码或 Mermaid 等。
- 分隔符在未触及时隐藏；光标进入该 span 时显示原文。粗体/斜体/删除线/下划线/行内代码及组合的 token face 在标记隐藏后继续覆盖显示文字（token 终点由源字节映射到显示文本）。
- 格式切换（详见 4.7–4.9）：`Ctrl/Cmd+B` 粗体、`Ctrl/Cmd+I` 斜体、`Ctrl/Cmd+U` 下划线（`<u>…</u>`）、`Ctrl/Cmd+Shift+反引号` 行内代码、`Alt+Shift+5`（macOS `Ctrl+Shift+反引号`）删除线、`Ctrl/Cmd+K` 链接、`Ctrl/Cmd+Shift+I`（macOS `Cmd+Ctrl+I`）图片、`Ctrl/Cmd+\` 清除格式；均支持选区与空光标，一步撤销。
- MyGo token 面支持颜色、粗体、斜体、删除线、下划线与字体族/缩放/基线偏移；代码背景由应用自绘，代码字体切换行样式 `Font{Family:"monospace"}` 与组合 token 的 `Font:"monospace"` 共同提供。
- 链接标签文字（Markdown 链接可见标签与成对 raw HTML `<a href>` 内部文本）以链接蓝色（亮色 `#0969da` / 暗色 `#58a6ff`）绘制；通过 `SemanticTokens`/表格 `RichText` 颜色叠加，不新增 token 槽，粗体/斜体/删除线/行内代码组合仍保留；活动单元格与 Source Code Mode 显示源码时不着色（详见 6.4）。
- 支持中日韩文字与 emoji 混排；字节偏移按 UTF-8 计算。

### 6.4 链接、引用定义与锚点

```markdown
[内联链接](https://example.com "标题")
[引用链接][ref]   或   [ref][]  或   [ref]
[ref]: https://example.com "可选标题"
<https://example.com>   <user@example.com>
https://example.com   user@example.com
[跳到本章](#6-markdown-语法逐项操作指南)
```

- 解析器识别内联、带标题、引用式（完整/折叠/快捷）、自动链接、邮件、裸 URL（GFM 自动链接）。
- 平时只显示链接文字（括号、目标、标题、引用标记隐藏）；光标进入链接 span 时显示完整源码。链接标签文字（Markdown 可见标签、裸 URL、成对 raw HTML `<a href>` 内部文本）以链接蓝色显示（亮色 `#0969da` / 暗色 `#58a6ff`）；以 `SemanticTokens`（复用 Heading token 槽的颜色，组合 face 不变）和非活动表格单元格 `RichText` 颜色实现，不改变悬停/点击/复制语义；Source Code Mode 与活动表格单元格显示源码时不着色；HTML/PDF 导出链接颜色不变。
- **引用定义行**（`[ref]: ...`）作为定义节点隐藏（多行定义完整处理）；`DefinitionsText()` 把文档中的定义文本提供给表格等局部解析上下文，使单元格内引用链接仍可解析。
- **悬停**：鼠标停在链接文字上时，状态栏显示目标 URL（`hint`）；按住 `Ctrl/Cmd` 悬停时，链接范围叠加 `Palette.Accent` 18% alpha 背景高亮，鼠标指针变为可点击的手型（`CursorPointer`），并在整条链接标签下方绘制连续的链接色下划线（编辑器 `DrawOver` 按 `Apply` 收集的链接标签 run 从首个字符位置画到末个字符位置，跨空格/多词，格式化标签的相邻 run 合并，raw HTML 锚点与 CJK 标签同样覆盖；Source Code Mode 覆盖整段链接源码）；普通文字在按住 `Ctrl/Cmd` 时仍为 I-beam 且不产生词高亮或下划线。MyGo 的定义链接手型按词判定，因此手型显示在链接标签的词/CJK 字符上，标签内空格/标点仍保持 I-beam；悬停不改源码、选区或撤销历史。
- **打开**：`Ctrl/Cmd+单击`（`input.go` 的 `clickLink`）或 `F12`（`OnDefinition` → `openLink`）打开链接：
  - `http://`、`https://`、`mailto:` → 交给系统 `OpenURL`；
  - `#fragment` → 在当前文档中按 GitHub 风格标题 slug 查找标题并滚动到该行（`AnchorLine`；大写转小写、空格转 `-`，重名标题追加序号；中文/百分号标签有支持）；找不到不动作；
  - 本地文件/目录（相对当前文档目录或绝对路径、`file://`）→ 本地解析并交给工作台 host：相对路径按文档目录解析，百分号解码，`?query` 忽略并分离 `#fragment`，Windows 盘符/绝对路径保持；已存在的 `.md`/`.markdown`（扩展名大小写不敏感）打开或聚焦对应文档标签，有 fragment 时在挂载后滚动到标题；目录或其它已存在文件交给系统 `mygo.Shell.OpenPath`；缺失路径、Untitled 文档相对路径（`document has no path`）、`file://` 非本机 host、无 host 或打开失败写入状态栏 `Open failed: <原因>`，不改源码/选区/撤销历史；
  - `//host`、其他未知 scheme → 不动作（无法识别为本地路径）。
- 链接打开不改变光标/选区（点击链接会消费该次点击，避免同时放置光标）。“复制”默认带渲染过滤（见第 13 节）。
- **原始 HTML `<a href>`**：成对、被预览隐藏的 inline `<a href>` 与 Markdown 链接共享同一悬停/`Ctrl/Cmd+单击`/`F12` 路径与蓝色链接标签样式；`href` 属性实体解码（单/双引号或无引号），无 `href`/空 `href`/自闭合/未闭合/不匹配、SVG 等源码保留上下文内的 `<a>` 不产生链接；悬停显示目标、`#标题` 滚动到标题、`http`/`https`/`mailto` 交给系统，相对/本地路径按上面的本地链接规则打开，未知 scheme 不动作。裸 HTML 锚点不生成新的 Markdown `Link` 节点，导出 HTML 与编辑命令仍按原节点语义处理。
- 测试：`TestCtrlClickOpensLink`、`TestCtrlClickOpensEveryLinkInFixture`、`TestSection10LinksOpen`、`TestHoverNamesTheLinkInStatus`、`TestCtrlHoverHighlightsTheLink`、`TestAnchorLinksScrollToHeadings`、`TestMissingAnchorDoesNothing`、`TestRawHTMLAnchorLinkJumpsToHeading`、`TestRawHTMLAnchorLinkOpensExternalURL`、`TestRawHTMLAnchorLinkRangeAt`、`TestRawHTMLAnchorLinkAttributesAndEdges`、`TestCopyDefinitionLine`、`TestLocalLinkTarget`、`TestCtrlClickLocalFileLinkUsesHost`、`TestLocalFileLinkFailuresReportStatus`、`TestWorkbenchLocalMarkdownLinkOpensTabAndAnchor`、`TestWorkbenchLocalNonMarkdownAndMissingLinks`、`TestLinkLabelRuns`、`TestLinkLabelsRenderBlue`、`TestCtrlHoverShowsLinkPointerCursor`、`TestSemanticTokensPreserveCodeComboColour`。

### 6.5 列表（无序、有序、嵌套）

```markdown
- 无序项 A
  - 嵌套项 A1
- 无序项 B

1. 第一步
2. 第二步
   1. 嵌套有序
```

- **无序列表**：`- `、`* `、`+ ` 后接空格/制表符的行；marker 隐藏并替换为 `• `，保留缩进（嵌套层级由行首空格表现）。
- **有序列表**：`1. `、`2) ` 等；编号作为文字**保留显示**，应用不会自动重排已有编号（这是 Markdown 的既定语义）；Enter 续行时新行编号加 1。
- **嵌套**：缺少 4 空格/制表符规则由 MyGo 编辑器 `markdownNewline` 的缩进活动规则判断；应用只负责 Tab/Shift+Tab 的 2 空格缩进/反缩进。
- Enter 续行与空项结束见 4.3；Tab 缩进见 4.4。
- 若列表项内部首块是围栏/表格，整块替换优先于列表 marker，可能导致该项 bullet 不绘制（已知层级优先级行为，见“已知限制”）。

### 6.6 任务列表

```markdown
- [ ] 待办事项
- [x] 已完成事项
- [X] 大写勾选也视为已完成
1. [ ] 有序任务也保留编号
```

- 普通任务 marker 隐藏，只绘制 14×14 复选框（占 20 DIP 宽单元格）；勾选时填充 `Palette.Accent` 并绘制 `✓`，未勾选为描边空框。
- **点击**：整个 20 DIP 宽区域都可点击（`KeepFocus` 不抢编辑器焦点）；`toggleTask(start)` 直接把源字节中 `[ ]`↔`[x]` 的中间字符替换，一步撤销，光标/选区不动。`[X]` 点击后变为空格（未勾选）。
- 有序任务（`1. [ ] ...`）保留数字，只把 `[ ]` 区域替换为复选框。
- 光标进入/选中该任务 marker 时显示源码 `[ ]`/`[x]`。
- 无障碍：复选框角色 `RoleCheckBox`，标签为 `Done: 文本` / `Not done: 文本`（空文本时仅状态），复选框的 `Checked` 状态同步。
- 限制：列表项首块为表格/围栏时整块优先可能吞掉复选框；`- [ ]` 在行尾尚未完成时可能保持源码；任务名相同且状态相同时无障碍名称会重复（见第 17 节）。

### 6.7 引用块

```markdown
> 一级引用
>
> 引用内分段
>
> > 二级嵌套引用
>
> - 引用里的列表
> ```rust
> // 引用里的代码
> ```
```

- 平时 `>` 前缀隐藏，每一级前缀绘制为一条 4 DIP 宽左边框（引用条替换宽 19 DIP，文本区留 15 DIP 内边距）；相邻引用行因行高填满而连成连续竖线。
- 嵌套引用每层各画一条；引用的 plain text 行使用 `TokenComment` 基础 face 变弱（围栏/缩进代码行除外）。
- 光标/选区触及引用块时，投影不再画引用条而显示原始 `>` 源码（原文以 `>` 开头，可编辑）。
- 引用内的列表/任务/标题/表格/公式等由各自节点继续处理；引用前缀与其内部结构的 marker 通过范围优先级消解。
- 限制：
  - 软换行的引用行边框只画在源码行的第一视觉行（MyGo beta.14 的 `wrapIndent` 不读取替换宽度，`TestSoftWrappedQuoteBorderPinsMyGoLimit` 固定此行为）；列 0 引用的折行起始列取决于 MyGo 规则。
  - 懒续行（无 `>` 的行）、列表项内四空格后的字面 `>`、引用里的分隔线没有边框。
  - 以任务项开头的引用，其续行不会补任务复选框宽度的对齐占位。

### 6.8 分隔线（Thematic break）

```markdown
***
---
___
```

- 三个及以上相同的 `*`、`-` 或 `_`（中间只允许空格/制表符）构成分隔线；整行隐藏，替换为 17 DIP 高的水平线块。
- 光标位于该行时显示原始字符。
- 与列表/引用冲突时整行分隔线替换优先（例如 `- ***`、`> ***` 不会同时画 bullet/bar 和细线）。

### 6.9 表格（GFM）

```markdown
| 姓名 | 年龄 | 备注 |
|:-----|:----:|-----:|
| 张三 | 28   | 工程师 |
| 李四 | 30   | 设计师 |
```

- 必须包含表头行和分隔行（由 MyGo GFM 解析器识别）；可选左右外边框 `|`，对齐由分隔行中的 `:---`、`:---:`、`---:` 决定。
- 平时整个表格源块隐藏，显示原生网格块；**默认完全展开**显示全部行，可通过工具栏/右键菜单折叠为最高 280 DIP 的内部滚动视口；详细交互见第 7 节。
- 表格内公式保持原始源码；表格单元格的局部 Markdown 渲染支持强调/粗体/删除线及组合/下划线（`<u>/<ins>` 纯文本）/行内代码及组合/实体/`<sup>/<sub>` 等，引用定义从文档 `DefinitionsText` 注入；非活动单元格还把 Markdown 图片（含引用式与链接包裹）和独立原始 HTML `<img ...>` 渲染为原生行内图片（ADR 0030 2026-12-24 修正案）。

### 6.10 围栏代码块（含语法高亮）

````markdown
```go
package main
func main() {}
```

~~~text
波浪号围栏也支持
~~~
````

- 支持反引号（`` ``` ``）与波浪号（`~~~`）围栏；开围栏可带 info string（语言名等）。
- 平时开/闭围栏行隐藏；代码内容行使用等宽字体 + `Palette.Surface` 背景；已知语言按 MyGo 语法 token 着色（关键字、字符串、注释、数字、类型、函数名等，具体 token 种类由 MyGo 主题决定）。
- 语言名取 info string 第一个词并按 MyGo `ui/syntax` 语言表/别名大小写不敏感匹配（Go、Rust、Python、JavaScript/TypeScript、JSON、TOML、YAML、Shell、SQL、HTML/XML、CSS、C/C++、Java、C#、Kotlin、Swift、Dart、Ruby、PHP、Lua、R、Diff、Dockerfile、Makefile、Markdown、Protobuf、GraphQL、Zig、Nix、HCL、ERB、Jinja、Svelte 等）。未知语言、空语言、Mermaid 围栏、缩进代码、含填充制表符的块保持普通等宽（Mermaid 另有渲染，见第 11 节）。
- 光标进入代码块（包括包围栏行/内容行）时显示原始围栏与代码；着色仍保持。
- 围栏代码块内不解析 Markdown 行内语法（强调/链接/emoji 等）。
- 用 `Cmd/Ctrl+Enter` 可在代码块中间拆分并自动生成闭合+重开围栏（见 4.5）。
- 细节见第 8 节。

### 6.11 图片

```markdown
![替代文本](images/pic.png "可选标题")
![替代文本](data:image/png;base64,...)
[![徽章](badge.png)](https://example.com)
[![引用图][img]]
[img]: images/pic.png "标题"
<img src="images/pic.png" alt="替代文本" title="可选标题">
```

- 只有**一行段落中唯一内容且位于容器前缀之后**的 Markdown 图片（或只包着该图片的链接）才成为块级图片。其余 Markdown 图片（与文字混排、标题/列表项/引用文本中、强调内或链接包裹的徽章 `[![alt](src)](url)`）在非活动时由行内图片路径绘制为单行高的原生对象（见 9.2）；光标/选区触及图片源码区间时显示精确源码。表格非活动单元格内的 Markdown/HTML 图片由单元格本地渲染器显示（见 7.1 与 ADR 0030 修正案），活动单元格编辑时仍显示源码。
- 引用式图片与内联图片一样可成为块图片；单独一行的 raw HTML `<img ...>` 块也会被解析成块级图片，并记录 `width`/`height`/`align`/`style` 显示属性。正文/标题/列表/引用中的单行完整 raw HTML `<img ...>`（`src` 非空、不在 `svg`/`picture`/`object` 等 source-only 容器内）同样走行内图片路径；空 `src`、跨行标签与 source-only 容器内的 `<img>` 保持源码。
- **右侧浮动图片（ADR 0043）**：独立 raw HTML 块图片若计算样式为右对齐（`align="right"` 或内联 `text-align:right`），且其后仅隔空行紧跟一个顶层普通段落（非另一个块图），则从图片行到该段落末行整体隐藏为派生块：左侧用派生 `RichText` 显示段落（软换行转空格、硬换行转换行），右侧显示图片或 alt 占位，间隔 16 DIP 并至少保留 160 DIP 文字宽；图片按 HTML/样式尺寸与 `max-width` 等比缩放，加载前用所请求尺寸或 96×96 占位，加载完成后重排。该段落只读预览，内部链接保持蓝色但不可点击；点击或选区触及隐藏区域会在下一帧揭示图片行与整段源码后再编辑；仅支持右对齐、单段落，其它对齐/标题/列表/引用/表格/围栏/HTML 块/多段落/后续块图均不浮动。
- 平时整行隐藏，显示图片：Markdown 与未指定尺寸的 raw HTML `<img>` 默认居中、不放大，最大 640 DIP 或窗口变窄后的编辑器内容宽；raw HTML `<img>` 的 `width`/`height`（px 数值或百分比）、内联 `style` 的 `width`/`height`/`max-width` 与 `align="left|center|right"` 按自然宽高比生效并限制在编辑器列宽内，默认仍居中；加载中/失败/缺失/远程/无文档路径显示含 alt 的占位卡片（高 96 DIP）。
- 位于可渲染 HTML 块（`<div>`、`<p>` 等）内部的 `<img>` 也由同一异步图片加载器绘制为原生图片，读取 `src`/`alt`/`title`、`width`/`height` 属性、内联/样式表 `width`/`height`/`max-width` 与 `align`；加载中/缺失/不支持/远程显示 alt 文本回退，块高随异步加载完成更新；百分比尺寸按所在容器的有效内容宽解析（固定宽度扣除内边距/边框/外边距，flex 行按子项份额收缩），块高估计与实际绘制尺寸一致；加载完成后的图片元素保留 alt（空 alt 回退 `Image`）可访问名称，title 提示不变。光标进入该 HTML 块时只显示源码，不叠加图片。
- **行内图片**固定占编辑器一行高度：按该行的 MyGo 行高（正文 24 DIP，标题按级别 `32/28/24/21/18/16 × 1.5` 四舍五入）等比缩小位图；自然高度小于行高时保持自然像素尺寸不放大；raw HTML `<img>` 的 `width`/`height`/`max-width` 作为最大上界并与行高共同取最小。加载中/缺失/坏图/远程/不支持显示可读的 alt chip 占位，加载完成经既有 `Apply`+`Relayout` 更新宽度/布局；alt 为无障碍名称，`title` 为原生 tooltip。普通行内图片非交互（点击穿透到文本光标，触及源码区间显示精确源码）；被单个链接包裹的行内图片可点击打开链接（不移动选区、不揭示源码、不改源）。
- 光标位于源行时显示 Markdown 源码（点击未链接的图片/占位可进入源码行）；带链接的图片点击会打开链接（见第 9 节）。
- 图片格式：PNG、JPEG（按 EXIF 方向旋转）、GIF（首帧）；支持相对路径（相对文档目录）、绝对路径、百分号编码路径、`data:` base64（仅 base64）；不访问网络（`http(s)`、`//` 等显示占位）。
- 细节见第 9 节。

### 6.12 行内 HTML、块级 HTML/CSS、注释、实体、硬换行

```markdown
行内 <kbd>Ctrl</kbd> + <b>粗体</b> 与 <mark>高亮</mark>
<sup>上标</sup> / <sub>下标</sub>
带样式行内 <span style="color:#d33;font-weight:bold">红色粗体</span>
<!-- 行内或块注释 -->
&amp; &lt; &gt; &copy; &#x4E2D;

<style>
.note { background-color: #f5f5f5; padding: 12px; border-radius: 8px; }
</style>

<div class="note">块级 HTML 由原生控件绘制</div>
```

- **普通行内 HTML 标签**（`kbd`、`b`、`i`、`em`、`strong`、`mark`、`span`、`a`、`sup`、`sub` 等）：平时标签本身隐藏，只显示内部文字/文本；光标触及标签区间时显示原始标签与源码（可编辑）。普通标签属性不产生交互或链接（Markdown 链接仍走自己的路径）。
- **带样式的行内 HTML**（ADR 0032）：成对元素带内联 `style` 属性或至少命中一条文档 `<style>` 规则时，光标不在 span 内时按计算样式绘制为原生测量行内对象（颜色、字号/字重/斜体、下划线/删除线、背景/内边距/外边距/圆角，以及根元素的实线/虚线边框与圆角）；触及该 span 时恢复为普通行内 HTML 源码进行编辑。`font-family` 取首个字体族并继承；未知字体族回退到 MyGo 主题字体。
- **保留为源码的标签**（`htmlSourceTags`）：`br`、`hr`、`input`、`button`、`select`、`textarea`、`audio`、`video`、`svg`、`picture`、`object`、`script`、`iframe`、`canvas`、`math`、`template` 等无法用当前预览正确绘制效果的标签，其开/闭标签及内部内容保持源码；遇到这些标签进入“source-only context”，直到匹配的关闭标签前都不隐藏；HTML void 标签不推入上下文。`<style>` 作为样式规则来源被解析，不在正文绘制。`<img>` 是例外：非 source-only 容器内的单行完整 `<img ...>`（`src` 非空）走行内图片路径绘制，空 `src`、跨行或位于 source-only 容器内时保持源码（见 6.11/9.2）；可渲染块级 HTML 块内部的 `<img>` 也会原生绘制（见 6.11 与 ADR 0032 修正案）。
- **块级 HTML 与 CSS**（ADR 0032 及 2026-12-22 修正案）：
  - 原始 HTML 块（如 `<div>`、`<p>`、`<details>`、`<pre>` 等）在光标/选区不触及该块时隐藏源行并按计算样式原生渲染；光标进入块内任意行时隐藏原生块并就地显示源码（与围栏/Mermaid 块一致）。只含 `<style>`/元数据的块不绘制正文：未触及时隐藏，触及时显示源码；声明/脚本块和 doctype 保持源码。`<details>` 渲染为原生块但不提供交互折叠。
  - **`<style>` 规则**按文档顺序收集，只影响渲染，不改写 Markdown；`<style>` 块本身不显示为正文。
  - **选择器**：标签、类、ID、复合、后代、子代、逗号列表；属性选择器 `[attr]`、`[attr=value]`（可带引号或不带）及 `~=`、`|=`、`^=`、`$=`、`*=`（可选 `i` 大小写不敏感标志）；相邻兄弟 `+` 与通用兄弟 `~`；结构伪类 `:first-child`、`:last-child`、`:only-child`、`:nth-child(an+b)`（`odd`/`even`/整数/基本 `an+b`）以及受限的 `:not(simple-selector)`。属性选择器与结构伪类按类优先级计数，`:not()` 计入其参数的特异性；不支持的伪类/伪元素、畸形选择器与 at-rule 被忽略且不会使其它规则失效。
  - **级联与优先级**：普通样式表规则（按特异性/顺序） < 普通内联声明 < 重要样式表规则（`!important`，按特异性/顺序） < 重要内联声明（`!important`）。常见文本属性继承；`em`/`rem` 按字号解析；百分比盒间距/圆角以编辑器内容宽为基准，百分比宽高交给 MyGo 原生百分比长度。
  - **支持的属性**：`color`、`font-size`、`font-weight`、`font-style`、`text-decoration`、`text-align`、`background-color`、`width`、`height`、`max-width`、`margin`、`padding`、`border`、`border-radius`、`display`、`flex-direction`、`justify-content`、`align-items`、`gap`、`font-family`；颜色支持常见命名色、`#rgb/#rgba/#rrggbb/#rrggbbaa`、`rgb()/rgba()`、`hsl()/hsla()`。不支持/非法值（包括 `expression()`、`javascript:`、`url()`、`@import`）被忽略。HTML 呈现属性 `align="left|center|right|justify"` 映射为文本/盒对齐（未样式化块默认仍为左对齐），`<img>` 的 `width`/`height` 映射为 px 或百分比长度；样式表与内联 `style` 优先于呈现属性。
  - **原生映射**：文本 run 映射颜色、字号/字重/斜体、下划线/删除线、行内背景/内边距/外边距/圆角与字体族；块盒映射背景、宽高、间距、边框、圆角、`display` 与 flex（方向/反转、主轴/交叉轴对齐、gap），非 flex 块的文本/呈现对齐同时映射到盒对齐；行内根元素的边框（实线/虚线）与圆角画在替换包装上，其水平边框宽度计入测量宽度。可渲染 HTML 块内的 `<img>` 通过共享异步图片加载器绘制为原生图片，支持 `src`/`alt`/`title`、`width`/`height` 属性、内联/样式表 `width`/`height`/`max-width` 与 `align`，按自然宽高比并限制在可用列宽内；百分比尺寸按容器有效内容宽解析（含固定宽度、内边距与 flex 行份额），与块高估计一致；加载后的图片元素带 alt（或 `Image`）可访问名称，HTML 块包装以命名分组暴露子内容；加载中/缺失/不支持/远程显示 alt 文本回退，块高计入图片尺寸并随加载完成刷新。`<script>` 不执行，事件处理器不触发，不加载外部 CSS，不引入 WebView、HTML 渲染器或 JavaScript 运行时。
  - **限制**：不支持 `:hover` 等状态伪类、伪元素、媒体查询、外部样式表、完整 CSS grid/flex 引擎、行内样式对象自动换行、行内 `width`/`height`/`flex` 或嵌套行内边框；属性选择器的 `s` 标志不支持；未知 `font-family` 回退主题字体；百分比盒间距/圆角依赖当前编辑器内容宽；`max-width` 只用于图片尺寸，其他盒子不参与布局；HTML 块内图片不支持浮动/文字环绕或点击打开链接。
- **注释**：行内 `<!-- ... -->` 隐藏；独占行的块注释整块隐藏，光标在块内任意行时显示源码。列表/任务/引用前缀后的注释保留块级 marker 规则。注释复制时保持行结构（见第 13 节限制）。
- **实体**：解析器解码的字符平时显示为字符（`&amp;`→`&`）；光标触及时显示 `&amp;` 源码。自动链接标签里的 `&amp;` 不解码（保持与 URL 一致）；转义的 `\&amp;`、或解码为换行的实体保持源码。
- **`<mark>`**：标签元素被隐藏，内部文本获得黄色背景高亮 `rgba(255,214,0,0.35)`；与 Ctrl/Cmd 悬停链接高亮可叠加（`refreshTextBackgrounds`）。`<mark>` 本身不解析 `style`/`color` 属性。
- **简单 `<sup>/<sub>`**：成对且内部只有纯文本（无嵌套标签/实体/换行）时隐藏整个源 span，显示 0.72× 字号、基线偏移（上标 +0.30×，下标 −0.18×）的原生文本对象；光标触及 span 时回退为普通行内 HTML 源码/文本行为。复杂/嵌套/实体/多行/不匹配的对不成为对象，按普通行内 HTML 规则处理或保持源码；活动表格单元格里显示为普通基线文本。单行完整 `<img ...>` 原始 HTML 块是块级图片特例（见 9.1）。
- **硬换行**：见 6.2。
- 其它行内 `br/hr/input`、媒体、SVG 等保持源码；可选结束标签可能让源码上下文延续比预期更久；表格单元格内的实体在非活动状态保持源码。`<img>` 的行内图片行为与限制见 6.11/9.2（固定单行高、不换行）。

### 6.13 数学公式

```markdown
行内：$x^2 + y^2 = z^2$ 或 \(x^2\)

显示块：
$$
\int_0^1 x^2 \, dx = \frac{1}{3}
$$

或者：
\[
\sum_{i=1}^{n} i = \frac{n(n+1)}{2}
\]
```

- 解析由 MyGo 的 `ExtMath` + `ExtDollarMath` 完成；完整、非空、闭合且闭合行有换行的显示块渲染为原生公式块；行内公式就绪后按测量宽度绘制在文本基线。
- 平时公式隐藏并绘制 TeX；光标进入显示块任意行时公式保留、其下方显示精确 TeX 源码；光标进入行内公式时显示源定界符+TeX。
- 非法公式/加载失败/开放或末尾无换行的显示块回退为可编辑源码；不使用错误卡片或泄露渲染器内部信息。
- `$5 and $10`、转义 `\$5` 等按 MyGo 货币启发式保持普通文本。
- 表格单元格里的数学公式保持源码，不渲染。
- 完整操作与限制见第 10 节。

### 6.14 Mermaid 图表

````markdown
```mermaid
flowchart TD
  A[开始] --> B{判断}
  B -->|是| C[结束]
```
````

- 语言标识第一个词为 `mermaid` 的围栏块成为图表候选；整段源码隐藏后，在块上方绘制原生 SVG 图表。
- 平时显示图表；光标/选区进入块内任意行时，就绪图表的预览块隐藏，源码围栏就地显示供编辑（就地揭示，ADR 0034）；离开后恢复预览；一次点击图表可把光标放到块起始并就地揭示源码。加载/错误卡片保留卡片与下方源码。
- 图表右上角覆盖缩放控件（`Fit` 重置、全屏等）；内联放大增高不纵向裁切，完整手势与全屏交互见第 11 节。全屏查看器为左右分栏：左侧编辑该围栏块的完整 Markdown 源码（含开闭围栏，直接写入文档源缓冲区并共享撤销/重做历史），右侧随编辑实时渲染预览（加载中保留上一张有效预览并显示 `Rendering…`，错误/损坏围栏显示诊断卡片）；打开全屏只改派生 UI 状态，关闭保留编辑且不改正文光标/选区（ADR 0024/0034 修正案）。
- 语法错误或不支持图表显示紧凑错误卡片（可点击揭示源码）；其他渲染失败/引擎失败则直接在卡片下方露出可编辑源码。
- 闭合围栏位于文件末尾且无尾随换行时整块保持源码（MyGo beta.14 无法隐藏未终止末行）；在末尾补一个换行即可预览；详见 11.1/11.5 与 ADR 0018 修正案。

### 6.15 解析器支持但无专属预览的语法

MyGo `parser.Default` 还启用提及（`@user`）、议题引用（`#123` 等），以及 `ExtDollarMath`（本应用额外开启）。

- 提及与议题引用**没有**应用级专门渲染器/交互（没有提及补全或议题链接解析），按解析结果以普通可编辑源码或普通文本呈现；应用不会为了展示而重写它们。
- 缩进代码块（4 空格）没有成为 `CodeBlock` 节点，保持源码（无围栏隐藏/高亮/底色）。
- 脚注、GitHub 提示块、front matter 与 `[TOC]` 已有专属预览/交互，见 6.16（ADR 0050）。

### 6.16 脚注、GitHub 提示块、Front Matter 与目录（ADR 0050）

- **脚注**：`[^label]` 引用与 `[^label]: ...` 定义（支持缩进续行、多段与 CJK 标签；标签不能含空白；续行缩进按 4 列制表位剥离空格/Tab，超出 4 列保留；空定义 `[^a]:` 仍解析引用并生成空脚注项）。Live Preview 中引用显示为可点击的上标编号链接（编号与导出渲染顺序一致：先按源码顺序编号正文——脚注定义之外——的引用，再按已编号标签顺序处理其首个定义内容中的引用并动态追加新标签；重复引用同号；未引用/重复定义及其内部引用保持未编号，编辑器显示 `*` 引用与 `•` 定义徽标，导出省略），点击后光标跳到定义行并露出源码；定义行有独立背景与编号徽标，光标/选区进入定义行时徽标隐藏并显示精确的 `[^label]: ` 源码。未定义引用、代码围栏/行内代码中的 `[^x]` 保持普通文本；表格单元格中的引用保持源码。复制渲染文本时引用变为 `[n]`、定义前缀变为 `n. `（未引用/重复定义为 `• `，未编号引用变为 `*`）；复制源码逐字节一致。HTML 导出生成 `section.footnotes` 列表、编号链接与回链（重复引用 `fnref-N-2`）；PDF 导出生成上标编号并在文末列出脚注（可跨页，无回链/点击跳转）。重复定义只渲染第一条；未引用定义不进入导出脚注列表；脚注内容中的嵌套引用会继续编号并渲染（循环引用复用编号并终止）；标题内脚注引用以编号进入大纲/TOC/标题，脚注定义内标题不进入大纲/TOC/PDF 书签；多级容器（引用/列表/脚注内容内嵌套）标题的编号/slug 与根编号一致。
- **GitHub 提示块**：顶层引用块首行（允许前置空引用行）为 `[!NOTE]`、`[!TIP]`、`[!IMPORTANT]`、`[!WARNING]` 或 `[!CAUTION]`（大小写不敏感、前后可有空格）时显示彩色左边框、图标与标题（Note/Tip/Important/Warning/Caution），正文继续按 Markdown 渲染；光标/选区进入引用块时恢复精确的 `> [!KIND]` 源码与普通引用前缀。未知标记、嵌套引用、列表内引用、标记后跟正文、仅标记无正文（`> [!NOTE]`）、缩进代码标记（`>     [!NOTE]`）或代码围栏内标记保持普通引用/源码。复制渲染文本时标记行变为 `│ Note` 等标题；HTML 导出为 `div.markdown-alert.markdown-alert-<kind>` 与 `p.markdown-alert-title`；PDF 绘制同色左边框与标题。
- **Front Matter**：仅当文档字节 0 处是闭合的 `---`（YAML）或 `+++`（TOML）块时识别；未闭合的前导 `---` 仍按 CommonMark 解析（不会成为 front matter）。Live Preview 显示为独立元数据卡片（格式标题 + 原始元数据行，最多显示 20 行，其余显示摘要；光标/选区进入任意 front matter 行时露出精确源码）；不误判为分隔线/Setext 标题/引用，不重写或规范化源码。导出 HTML/PDF 时 front matter 不进入正文；最小行解析器读取单行顶层 `title`（YAML `title: value` / TOML `title = value`，去掉匹配引号并忽略尾随注释；块标量、流式集合、三引号字符串、未闭合引号、嵌套键与多行值不解析）作为显式标题缺省时的文档标题，其次回退首个标题。闭合围栏位于 EOF 且无尾随换行时编辑器保持源码（仍作为导出标题元数据）。
- **目录**：独立成段的 `[TOC]`/`[toc]`（允许前后空格，仅顶层段落；代码围栏、引用、列表与缩进代码内不解析）在 Live Preview 中就地显示由当前标题派生的目录（按级别缩进，空标题显示 `(empty heading)`，无标题显示 `No headings`）；点击条目只滚动到对应标题，不移动选区、不改源码；标题变化后下一次投影自动更新；光标/选区进入该行时露出 `[TOC]` 源码。复制渲染文本保留 `[TOC]` 源码。标题内脚注引用以编号显示在目录标签中；脚注定义内标题不进入目录与 PDF 书签；重名标题与脚注内标题的 slug 顺序与渲染顺序一致；多级容器（引用/列表/脚注内容内嵌套）标题的编号/slug 与根编号一致。HTML 导出为 `nav.table-of-contents` 内部 `#anchor` 链接（与标题 id 及重名 `-1` 后缀一致）；PDF 导出为可点击的内部跳转条目（空标题锚点不可解析，仅显示文本）。
- **限制**：脚注标签不能含空白；重复定义仅首条生效；未引用/重复定义及其内部引用保持未编号（`Index` 0，编辑器 `*`/`•`，导出省略）且不影响正文/已引用脚注编号；未引用定义不导出；PDF 脚注引用不可点击且无回链；front matter 标题解析仅支持单行顶层 `title`（无 YAML/TOML 依赖；三引号/块标量/未闭合引号不解析，尾随注释忽略）；TOC 仅顶层独立段落生效且 HTML 为扁平列表 + 级别类；表格单元格内脚注引用保持源码（导出仍渲染）；嵌套在脚注内容中的脚注引用会继续编号并渲染（循环引用复用编号）；标题内脚注引用以编号进入大纲/TOC/标题，脚注定义内标题不进入大纲/TOC/PDF 书签；未编号引用渲染复制为 `*`；仅标记无正文或缩进代码标记的引用块保持普通引用。

---
## 7. 表格完全操作指南

表格是交互最密集的部分：源字节永远是 GFM 表格，界面是在网格与内嵌单元格编辑器之间的局部投影。

### 7.1 结构识别与显示

- 识别条件：MyGo GFM 表格解析器；通常至少需要表头行、分隔行（`|:---|:---:|`）和任意数据行。无外框管道的表格也可识别（`a | b` 形式），行列数由解析器决定。
- 平时整个源块隐藏，替换为一个 `editor.Block`，内部是原生网格：
  - 行最小高 28 DIP，行高随该行最高单元格的实际内容增长；表头行（`t.Header`）加粗、底色 `Palette.Surface`；
  - 工具栏位于网格上方，**始终可见**且不随网格滚动（初始块高估算为行数×28 + 38 DIP，首帧测量后使用实际内容高度）；
  - **默认完全展开**显示全部行（块高按内容测量）；每张表可通过工具栏 `Collapse`（无障碍标签 `Collapse table`）或右键菜单 `Collapse table` 折叠为最高 280 DIP（约 10 个单行行高）的内部滚动视口（按钮变为 `Expand` / `Expand table` 恢复全部行），此状态是会话级 UI 派生状态、按表首行行号记录、不写源码（Reload 后恢复默认展开）；多行行高按实际像素累计；
  - 左侧有 18 DIP 的行拖拽装订槽，手柄随所在行高度拉伸；
  - 列宽是派生的（默认把编辑器内容宽度减去 18 DIP 槽后平分，最小 88 DIP；所以列多时会横向溢出并可滚动，而不是把列压扁）。
- 非活动单元格用 `ui.RichText` 显示行内渲染结果（粗体/斜体/删除线/下划线/行内代码及可叠加组合/实体/`<sup>/<sub>`/链接标签蓝色等；表格单元格投影不渲染数学公式，保持源码）；单元格内容超过列宽时自动软换行，规范 `<br>`（代码 span 外）显示为换行、连续 `<br><br>` 显示为空行（与活动单元格解码规则一致，源拼写不变）；非规范拼写 `<br/>`/`<BR>`/`<br />` 与代码 span 内 `<br>` 保持源码文本显示。非活动单元格还会把 Markdown 图片（内联、引用式经 `DefinitionsText` 解析、链接包裹）和独立原始 HTML `<img ...>`（非代码 span、非 source-only 容器、有非空 `src`）渲染为原生行内图片：走现有异步 `imageLoader`（相对文档目录/绝对/百分号解码/base64 `data:`；PNG/JPEG/GIF；不联网），默认按位图像素尺寸且不超过单元格内容宽（保持比例、不放大）；HTML `width`/`height` 属性（像素或百分比宽）与内联 style `width`/`height`（style 优先，px/百分比宽；百分比高忽略）被遵循，单边尺寸按位图比例推导。加载中/缺失/坏图/远程/不支持显示含 alt 的占位，不显示原始语法；加载完成经既有 `Apply`+`Relayout` 刷新，行高/表格块高随图片实际尺寸增长或收缩，列宽调整实时重排图片，展开/收起/滚动与 TSV 选区行为不变；单元格无障碍标签包含图片 alt。空单元格的无障碍标签为 `Empty cell`。
- 表格区域带无障碍语义：`RoleTable`（标签 `Table`）、`RoleRow`、`RoleColumnHeader`/`RoleCell`（标签为单元格显示文本，含换行，或 `Empty cell`）。

### 7.2 编辑一个单元格

1. **单击任意单元格**：该单元格进入活动编辑状态，原网格保留，只有这个单元格被一个内嵌 MyGo 编辑器字段替代；光标落在单元格文本末尾。
2. **输入/删除/选区/IME**：全部由内嵌小编辑器处理；每次变化（UI effect 同步或立即命令）通过 `SanitizeCellText` 写回主缓冲区对应字节区间：
   - `|` → `\|`（反斜杠转义，保持 GFM 列结构）；
   - 换行 → `<br>`；
   - 其它字节（CJK、emoji 等）按原样 UTF-8 保留；
   - 已存在的转义、`<br>` 其它拼写、代码 span 内在未编辑处保持原拼写（只有规范 `<br>` 在代码 span 外被本地解码为换行）。
3. **活动单元格的行内渲染**：小编辑器同样应用局部投影：外部隐藏强调/代码等 marker 并用 face 显示，光标进入某个行内结构时显示其源码；引用定义由文档的 `DefinitionsText` 注入解析上下文。
4. **离开单元格**：按 `Esc` 会结束单元格编辑，并在该格留下一个单格**网格选区**（继续按方向键可网格导航；第二次 `Esc` 清除选区回到文档）；点击其它单元格、点击文档其它位置/编辑器、或键盘焦点回到主编辑器也会离开；离开前 `flushCell()` 会把尚未提交的字段文本写回源（保存前也会先 flush）。

### 7.3 单元格内键盘与命令

以下按键在活动单元格内由 `cellInput` 优先处理：

| 按键 | 作用 |
|---|---|
| `Tab` | 移到下一个单元格（按行优先顺序，行末回到下一行首；在**最后一个单元格**按 Tab 会在表尾追加一行并进入新行第一列） |
| `Shift+Tab` | 移到上一个单元格（在第一格处钳制不动；不会自动加行） |
| `Enter` | 移到同列下一行；已在最后一行时在下方追加一行并进入新行的同列 |
| `Ctrl/Cmd+Enter` | 在当前行下方插入一行（活动单元格保持/回到当前单元格） |
| `Shift+Enter` | 在单元格光标处插入本地换行；写回源时成为 `<br>` |
| `Ctrl/Cmd+Shift+Backspace` | 删除当前数据行（表头行不可删；表体至少保留一行；行数 ≤ 2 时禁用）；若删除的是 EOF 无尾换行的最后一行，会连同前一行完整行尾一起移除并保留前一行文本 |
| `Esc` | 结束单元格编辑并留下单格网格选区；网格选区中再按 `Esc` 清除并回到文档（见 7.8） |
| `Ctrl/Cmd+Z` / `Ctrl/Cmd+Shift+Z` | 主缓冲区撤销/重做，然后按新源重建活动单元格字段（共用一份历史） |
| `Ctrl/Cmd+B/I/U` / `Ctrl/Cmd+Shift+反引号` / `Alt+Shift+5`（macOS `Ctrl+Shift+反引号`） | 在单元格选区上切换粗体/斜体/下划线/行内代码/删除线（空光标成对插入并置中） |
| `Ctrl/Cmd+K` / `Ctrl/Cmd+\` | 单元格内切换链接 / 清除选区重叠的行内标记（marker 与 `<u>/<ins>` 标签） |
| `Ctrl/Cmd+C` / `X` / `V` | 单元格级复制/剪切/粘贴（见下） |
| `Ctrl/Cmd+A` | 选中该单元格全部文本 |
| `Delete` / `Backspace` | 单元格内正常删除（有选区时先删选区；无选区时走编辑器删除命令）；注意表格**多单元格选区**（指针或键盘）存在且无活动单元格时，这两个键改为清空选中单元格（7.7、7.8） |
| 其它按键（含 Shift/Ctrl/Cmd 组合、字符输入、IME） | 留在单元格编辑器内，不逃回主编辑器 |

单元格级剪贴板（`shortcut` 通过菜单命令或键触发）：

- `copyCell`：复制选中的本地文本；无选区时复制整个单元格文本；不触碰主编辑器选区。
- `cutCell`：有选区时复制并删除选区并立即同步源；无选区时不做。
- `pasteCell`：把系统剪贴板文本插入活动单元格；`\r\n`/`\r` 先规范成 `\n`，写回源时每个换行成为 `<br>`。Cmd/Ctrl+V 与菜单/平台 `paste` 命令都会走这里。多单元格选区（无活动单元格）的 TSV 复制/剪切/粘贴见 7.7。
- 表格单元格内的右键菜单（指针位于活动单元格上）提供 `Cut`、`Copy`、`Paste`、`Select All`，后接表格菜单（7.4）。
- 编辑器/系统平台发出的 `undo`、`redo`、`cut`、`copy`、`paste`、`selectAll`、`delete` 命令映射到上述单元格行为（`cellInput` 的 `InputCommand` 分支）。

**焦点与修饰键细节**（ADR 0020、issue #12 修复）：

- 仅 Shift/Ctrl 等的“修饰键按下”事件可能到达主编辑器；只有主编辑器真正获得焦点后的事件才结束单元格，避免破坏 Shift+符号输入。
- 点击大纲等使焦点离开时，主编辑器收到焦点离开相关事件会结束当前单元格。
- 在编辑器菜单执行撤销等动作会改变主缓冲区；检测到 `cellSourceMatches` 失败时从源重建当前单元格，不会把旧字段写回覆盖。

### 7.4 表格工具栏与菜单

**工具栏按钮**（位于表格上方，始终显示；无活动单元格时也能用）：

| 按钮 | 条件 | 行为 |
|---|---|---|
| `+ Row`（标签 `Add row`） | 总是可用 | 若没有活动单元格：在最后一行下方追加空行；有活动单元格：在当前行下方追加（活动单元格留在原行） |
| `+ Column`（`Add column`） | 总是可用 | 无活动单元格：在最右列右侧加空列；有活动单元格：在当前列右侧加空列 |
| `Delete row` | 有活动单元格、且不是表头行、且表格行数 > 2 | 删除活动单元格所在数据行；活动单元格移到相邻合法行（优先原列） |
| `Delete column` | 有活动单元格、且列数 > 1 | 删除活动单元格所在列；活动单元格移到相邻合法列 |
| `Collapse` / `Expand`（标签 `Collapse table` / `Expand table`） | 总是可用 | 表格默认完全展开（显示全部行）；点击 `Collapse table` 折叠为该表最高 280 DIP 的内部滚动视口，再点 `Expand table` 恢复全部行；不修改源码/撤销历史，展开时保留横向内部滚动，垂直滚轮交回文档滚动；状态按表首行行号记录在会话内，Reload 恢复默认展开 |

**右键菜单/表格菜单**（`tableMenu`，可从单元格右键或在活动单元格菜单的下半部分获得）：

- `Insert row above`（当前行非表头时可用）
- `Insert row below`（快捷键 `Ctrl/Cmd+Enter`）
- `Insert column left` / `Insert column right`
- 分隔线
- `Delete row`（快捷键 `Ctrl/Cmd+Shift+Backspace`；表头/行数≤2 时禁用）
- `Delete column`（最后一列/无当前列时禁用）
- `Move` 子菜单：`Row up`（行号>1 时）、`Row down`（行号≥1 且 < 最后一行）、`Column left`（列>0）、`Column right`（列<最后一列）
- `Alignment` 子菜单：`Default` / `Left` / `Center` / `Right`（单选项显示当前列对齐）
- 分隔线
- `Collapse table` / `Expand table`（默认完全展开，切换到折叠的 280 DIP 内部滚动视口或恢复全部行；不写源码）
- 分隔线
- `Delete table`（删除整张表，包括尾随空行分隔符）

表格操作对源的效果：

- 移动行列、`PasteTableCells`、`ClearTableCells` 与 `InsertTableColumn` 走原始行/单元格槽位重建：保留容器前缀（缩进/引用/列表/任务列表标记）、每行外框管道写法、已有管道/空白/转义管道、未触及单元格原始字节；`PasteTableCells` 扩展列时保留表头/分隔行既有 dash/对齐/空格/前缀写法，只追加新列（默认 `AlignNone` `---`、标准单空格填充）。
- 所有 raw 编辑收尾统一经 `finalizeRawTableRow`：无前导外管且首格为空时补前导 `|`；无尾管且末格为空时补尾管 `|`；内容以反斜杠结尾且紧邻结构管道（列分隔或尾管）且右侧无空白时补一个安全空格（解析器会 trim 掉，避免反斜杠转义管道）。已合法的满行逐字节不动。`SanitizeCellText` 结果以 `\` 结尾时也追加安全空格；raw 槽位路径仅在管道紧跟时补空格。
- `ClearTableCells` 逐行改写 raw 槽位并 finalize，保留既有 padding/前缀/行尾；没有实际源编辑（全空或缺失源单元格）时返回 false。清空无外管紧凑行首/末/全部单元格后表格仍可解析。
- `InsertTableColumn` 现按 raw 槽位插入新列：无外管表左/中/右插入都生成合法 GFM（空边缘单元格补必需外管），保留容器/引用/列表/任务前缀与已有槽位字节；分隔行 raw 可恢复时用 `rawDelimiterRow` 插入默认 `---`，保留已有 dash/对齐/空格/前缀/外管写法，仅在 raw 无法恢复时回退 `formatDelimiter`。
- `InsertTableRow` 仍生成规范空行（沿用分隔行续行前缀），`DeleteTableColumn`/`SetTableColumnAlign` 仍生成规范分隔行 token（保留前缀/外管风格）；插入行/列和粘贴追加行保持原文件行尾风格（LF/CRLF/CR、EOF 无尾换行）；编辑列表按“从后往前”排序后在一个 `Buffer.Transact` 中应用，一次撤销。
- 新增行的单元格按该表行风格生成空单元格与管道；无外框风格的表格也保持合法；无外框行追加新行时若首尾单元格为空，会回退为完整外框以保证合法 GFM。
- 对齐只改写分隔行对应列（`:---`/`:---:`/`---:` 等），单元格内容不动；网格按对齐设置 `TextAlign`。
- 删除表会移除整块所有行，并吃掉块尾随的空白分隔；若表格位于 EOF 且无尾换行，会从前一行文本末尾开始删除（保留前一行文本且不留孤立行尾），表格在文档首行时删除到 EOF（具体见实现）。
- 网格（未激活单元格）中执行 `Insert column left`、`Insert row above/below` 或工具栏 `Add row`/`Add column` 等结构操作后，主编辑器光标停在该表起始位置前一个字节边界（若表在文档开头则为表首）并保持当前滚动视口；随后撤销/重做继续围绕同一表格更新派生网格，不把视口拉回文档顶部，也不因列改写映射使光标落入表内而揭示整表源码。活动单元格内的结构操作仍保留活动单元格与网格焦点，撤销走单元格路径。

### 7.5 移动行/列与拖拽排序

**菜单/键盘路径**：`Move` 子菜单移动当前行/列；源编辑为整行/整列重排，表头固定不动，表体数据行/各列内容与对齐一起移动；一次撤销。列移动时若该表有会话内自定义列宽，宽度跟随列一起移动。

**源码保真（ADR 0031）**：
- 列移动不重建整行，而是把每一列**去首尾空白后的单元格内容**（分隔行是对齐 token，如 `:---:`、`----`）移到目标位置，同时保留每个位置的原始左右空白/制表符、管道、空单元格填充、每行各自的外框管道写法、引用/列表/任务列表前缀；对已合法/带 padding/有外管或仅在已有槽位间移动的行，移回原位可逐字节恢复源码。例如 `|  名称  | 说明    | 备注 |` 移动第一列到右侧时只换内容，原位置空格宽度与分隔行空格/破折号写法不变。
- 当 `finalizeRawTableRow` 必须补前导/尾随管道或反斜杠安全空格时（例如无外管紧凑行把尾部空格移到首格、无尾管行的末格变为空、尾随反斜杠单元格移到紧凑槽位紧邻管道、短行移动需要新建槽位），结果是保证表格与单元格正确的**最小结构修复**：反向移动恢复表格结构和单元格值，但不保证字节完全还原。
- 行移动直接搬移整行文本，并保留相邻行之间原始行尾字节（LF、CRLF、CR、混合行尾）以及 EOF 无尾换行状态；不规范化行尾。
- 菜单 `Move`、右键菜单和拖拽手柄走同一套源码编辑；拖拽/撤销前后空格与源拼写一致。
- 限制：短行（源单元格数少于表列数）若移动或粘贴后必须在**新位置**生成单元格，只为该行生成标准单空格填充（粘贴会按目标列物化缺失的中间/末尾源单元格，每个值落到正确列）；只在已有槽位间移动时 padding 不动（紧凑短行 `|1|2` / `|1|2|` 可逐字节往返）；多出的表外多余单元格保持原样不参与列交换/粘贴覆盖。
- 插入行/列与 `PasteTableCells` 追加行同样保留 LF/CRLF/CR 和 EOF 无尾换行；`InsertTableColumn` 现按 raw 槽位保留已有行与分隔行拼写（可恢复时），`InsertTableRow` 仍生成规范空行，`DeleteTableColumn`/`SetTableColumnAlign` 仍生成规范分隔行 token（保留前缀/外管与行尾）。ADR 0031 覆盖行列位置移动与粘贴的结构扩展；raw 无法恢复/紧凑短行回退与 finalize 例外见 ADR 0031 Amendment。

**鼠标拖拽手柄**（ADR 0025）：

1. **行拖拽**：每个**数据行**（非表头）左侧 18 DIP 装订槽里有一个行手柄（角色 `RoleButton`，标签 `Move row N`，提示 `Drag to move row N`；手柄随行高拉伸）。按住拖动：按已布局单元格的实际行边界把指针 Y 映射到目标数据行（不在行内时取最近行中心；夹在 `[1, 行数-1]`，第 0 行是表头，表头不能移动），因此多行/不同行高下仍按视觉行排序。释放时若目标行不同，整行重排写回源，一步撤销；取消拖动不改源。
2. **列拖拽**：表头单元格左侧叠放 12 DIP 宽的列手柄（标签 `Move column N`，提示 `Drag to move column N`）。拖动时按当前派生列宽计算各列中心，把被拖列中心 + 水平位移映射到最近列中心作为目标；释放时整列（每行单元格 + 对齐标记）重排写回源，一步撤销；自定义列宽跟随移动。
3. **列宽调整**（不是源编辑）：表头单元格右边缘叠放 7 DIP 宽调整手柄（角色按钮，标签 `Resize column N`，提示 `Drag to resize column N`，鼠标为水平调整形状）。拖动实时改变派生宽度，夹在 **88–1200 DIP**；释放后该布局标记为 `custom`，此后窗口变宽变窄不再自动平分缩放；取消拖动时恢复起始宽度。**整个过程中源字节与撤销历史不改变**；列宽只在当前会话有效。列宽变化会导致单元格软换行重排，应用会重新测量行高和表格块高度并移动下方内容。
4. **活动表头单元格时**：该表头单元格进入编辑状态后不绘制列手柄/调整手柄，避免与文本选择冲突。

限制：手柄只对表头/数据行的可交互块生效；拖拽重排释放时如果活动单元格属于该表，会先结束单元格再重排；自定义列宽按“表格首行行号”记录，行号移动或列数变化后会重置；没有跨表拖拽。

### 7.6 表格滚动

- **垂直滚动**：表格默认完全展开（显示全部行，不夹取；垂直滚轮交回文档滚动，仍可横向滚动宽表）。通过工具栏或菜单 `Collapse table` 折叠后，网格内容总高度超过 280 DIP 时视口夹在 280 DIP，内部滚动；多行单元格使行高增长后按实际高度累计。工具栏固定在块顶部不随网格滚走；最后几行可通过内部滚动到达并点击。点击 `Expand table` 后恢复完全展开并取消垂直夹取，块高随全部行内容增长；折叠会重置内部垂直偏移。
- **水平滚动**：列宽合计 + 18 DIP 槽超过可用宽度时，网格横向可滚动。
- **滚轮路由**（`tableScrollWheel`）：
  - 鼠标悬停在表格某个单元格上且当前不在编辑单元格时，滚轮事件先由表格消费：折叠表格的垂直滚轮滚动内部 Y；`Shift+滚轮` 或水平滚轮增量滚动内部 X；完全展开的表格不消费垂直滚轮（交回文档滚动），仍可横向/`Shift+滚轮` 滚动宽表；
  - 到达边界或表格不可滚时返回 `false`，事件交还编辑器/文档滚动；
  - 滚动位置按表格**首行行号**持久化在会话内（`tableScroll`），重建投影后保持。
- 滚动条由 MyGo 绘制（Overlay bar 风格）；单元格激活时，滚轮走编辑器默认路径（不抢占）。

### 7.7 多单元格选区、TSV 剪贴板与批量清空

- **Shift+单击**：在一个单元格上 Shift+按下，进入/建立多单元格矩形选区；再 Shift+单击同一表中的其它单元格扩展焦点。按下时屏蔽该次单击的“打开单元格”行为。
- **普通按下并拖动**：在单元格上按下后移动到同一表的其它单元格，也会自动形成从按下格到当前格的矩形选区；释放时应用。只按一下不移动则仍是普通单击（进入单元格编辑）。
- 选区为闭区间矩形 `[min(row),max(row)] × [min(col),max(col)]`，按当前文档版本绑定；文档被修改或进入 Source Code Mode 后选区自动失效/被清空（退出源码模式不会恢复旧选区，需要重新选择）。选中单元格以 `Palette.SurfacePressed` 背景高亮。
- **复制 / 剪切（TSV）**：存在多单元格选区且无活动单元格时，`Ctrl/Cmd+C`、`Ctrl/Cmd+X` 或右键菜单的 `Copy`/`Cut` 把选区按行输出为 TSV：行内单元格用制表符分隔，行间用 `\n`（来自解析器的 LF 快照，复制不会重写源文件行尾），每个单元格取解析器的去首尾空白源文本（保留行内 Markdown 标记、`<br>` 与转义管道；与整表渲染复制一致）。`Cut` 复制后清空矩形内所有有效源单元格，作为一次撤销；复制本身不改源，状态栏显示 `Copied`。平台 `copy`/`cut` 命令同样作用于有效表格选区，`cut`/`delete` 不会落回隐藏的主编辑器。无 UI 上下文（无法访问剪贴板）时，复制/剪切设置状态 `Copy failed: clipboard unavailable`、不 panic、不改源码与选区（剪切复制失败也保持选区与源码不变并消费选区命令）。选区的有效性要求版本匹配、已解析表索引有效、无活动单元格且不在 Source Code Mode；失效选区会被丢弃，随后命令交回普通文档编辑器路径，不再吞掉 Cmd/Ctrl+X/V/C、Backspace/Delete、Paste Plain 或平台 copy/cut/delete/paste。Source Code Mode 下复制/剪切直接复制可见源码原文（不经过 RenderedText 过滤，也不会复制旧表格 TSV），粘贴/删除/菜单命令同样只作用于可见源码编辑器。
- **粘贴（TSV 范围填充）**：`Ctrl/Cmd+V`、`Ctrl/Cmd+Shift+V` 或右键菜单 `Paste`（无活动单元格且有选区）从选区左上角开始粘贴：
  - 剪贴板文本先规范化行尾（`\r\n`/`\r` → `\n`）并恰好去掉一个末尾换行，再按换行/制表符切分；**不补齐短行**：行末尾缺失项表示“未提供”，对应已有源单元格保持原样；显式空字段（如 `"X\t"` 的第二个 `""`）表示提供空值，清空/写入该格（保留已有内容槽位两侧的空白填充）。空文本、`"\n"`、`"\r"`、`"\r\n"` 解析为空网格，粘贴是 no-op 并消费事件（源码、活动选区引用/矩形、状态栏与编辑器选区均保持不变，不调用 `Apply`）。
  - 仅当解析结果**恰好是 1×1**（单个值，无制表符/换行）且选区为多格时，填满整个选区矩形；`"X\t"` 是 1×2 网格，不会放大填满。
  - 网格宽度取各行之最大列数；列扩展时为每一现有行追加新列：保留容器前缀、每行外框管道/空白/转义管道/未触及单元格原始字节，表头/分隔行保留已有 dash/对齐/空格写法，只追加新列（默认 `AlignNone` `---`，标准单空格填充）；超出表列数的源码多余单元格保留。短行中显示但无源区间的缺失单元格（`Cell{-1,-1}`）在粘贴值命中该列时物化，缺失的中间/末尾单元格用标准单空格填充，使多列值对齐到正确目标列而不是静默跳过或错位。
  - 超出行数时按当前表格前缀/外框风格在表尾追加新行（提供值写入，其余为空）；无外框行追加的新行若首尾单元格为空，会回退为完整外框以保证合法 GFM；追加行保持原文件行尾（LF/CRLF/CR、EOF 无尾换行）。
  - 每个值经 `SanitizeCellText` 处理（裸 `|` 写成 `\|`，值内换行写成 `<br>`）；整次粘贴在一个 `Buffer.Transact` 中完成，一步撤销；粘贴后清除选区并把焦点还给编辑器（若网格没有产生可写编辑也消费粘贴、清除选区并重建投影）。原始行扫描不可用时才对该异常行回退到规范化重建路径。
  - 无 UI 上下文（无法访问剪贴板）时，状态栏设置 `Paste failed: clipboard unavailable` 并消费粘贴事件，源码与主编辑器选区保持不变。
- **右键菜单**：存在有效多单元格选区（版本匹配、表有效且无活动单元格）时，主编辑器菜单顶部的 `Cut` / `Copy` / `Paste` 作用于选区矩形——即使右键点在**同表未选中的单元格**上也是如此；悬停在单元格上时其后恰好追加一个分隔符 + 普通表格菜单，无悬停时菜单只有 `Cut`/`Copy`/`Paste`，没有尾随分隔符。活动单元格右键仍是单元格编辑菜单。
- **Delete / Backspace 与清空**：当存在有效多单元格选区且没有活动单元格时，调用 `ClearTableCells` 清空矩形内所有有效源单元格（逐行 raw 槽位改写并 finalize，保留 padding/前缀/行尾，保持管道/表头/分隔行与无外管紧凑行结构），作为一次撤销写入；随后清空选区并把焦点还给编辑器，**不再落回主编辑器删除正文**。选区全为空、缺失源单元格或无实际源编辑时仍清除选区并消费按键，但源码不变。若选区已失效（文档被修改、表索引无效或出现活动单元格），`Apply`/输入路由会先丢弃它，Delete/Backspace 等按键随后按普通文档编辑器路径处理，不会被表格吞掉。
- **Esc** 或点击文档其它位置（表格外）清除多单元格选区；`Esc` 被消费并重建投影。
- 释放后网格保持显示（不会打开某个单元格）；选区高亮应用后焦点回到主编辑器。
- 限制：单元格内容含制表符时 TSV 分隔有歧义；空剪贴板/仅换行粘贴为 no-op 并保留选区，单个空值无法仅通过剪贴板文本表达（需要清空时用 Delete/Cut）；表格选区 TSV 复制仍是 LF 归一化文本（不重写源）；选区清空只清内容，不删行/列；被 `finalizeRawTableRow` 补齐管道或反斜杠安全空格的行属于最小修复，不保证反向操作逐字节还原。键盘网格选区见 7.8。

### 7.8 键盘网格选区

当存在**有效的渲染网格选区**（无活动单元格、绑定当前源版本与表、非 Source Code Mode，且主编辑器选区自选区创建后未移动）时，网格导航键由表格消费，不编辑源、不移动主编辑器选区或文档视口，也不改变撤销历史与修改状态：

- **开始/扩展/清除**：
  - 指针：`Shift+单击` 或按下后拖到同表其它单元格仍可建立/扩展矩形选区（7.7）；
  - 键盘：在活动单元格中按 `Esc` 结束编辑并在该格留下**单格网格选区**；第二次 `Esc` 清除选区并把焦点还给文档编辑器；
  - 开始选区时状态栏显示：`Table selection: arrows move, Shift+arrows extend, Enter edit, Esc clear`。
- **方向键**：`←/→/↑/↓` 把焦点移动一格并钳制在表格边界；不按 `Shift` 时选区折叠到移动后的单格；`Shift+方向键` 从现有锚点扩展矩形选区（钳制在表内）。
- **Tab/Home/End**：`Tab`/`Shift+Tab` 在当前行内向右/左移动一列（有界，不换行到下一行/上一行）；`Home`/`End` 移到当前行第一/最后一列（按住 `Shift` 从锚点扩展）。
- **全选**：存在实时网格选区时，`Ctrl/Cmd+A`（以及平台 `selectAll` 命令）只选择整张表矩形；没有网格选区时仍是文档编辑器全选。
- **打开单元格**：`Enter`（无修饰键）按现有 `beginCell` 路径打开焦点单元格并清除网格选区，焦点进入单元格编辑器。
- **复制/剪切/粘贴/清除**：`Ctrl/Cmd+C/X/V`、菜单复制/剪切/粘贴、`Paste Plain` 继续按 7.7 的 TSV 矩形语义作用于键盘选区；`Backspace/Delete` 清空选中单元格（一步撤销）；`Esc` 清除选区并把键盘焦点交回文档编辑器；点击文档其它位置也会清除。
- **滚动**：焦点移动时通过该表已有的持久化滚动状态把焦点单元格滚入网格视口；不移动文档视口/主选区，不写源。
- **失效规则**：网格选区绑定源版本、解析表与创建时的主编辑器选区；以下任一情况使其失效，并在下一次输入或 `Apply` 时自动丢弃（高亮消失，按键回落普通文档路径）：文档内容被编辑（源版本变化）、出现活动单元格、进入 Source Code Mode、解析结果中不存在该表、主编辑器选区发生移动。失效后不会拦截方向键、Tab、全选、Delete/Backspace 或 Cmd/Ctrl+X/V/C。
- **限制**（ADR 0030 修正案）：导航不跨表；没有键盘列宽调整或行/列重排快捷键；`Tab` 不换行到下一行（只在当前行内有界移动）；没有表格展开/折叠的键盘快捷键；状态提示是简短单行而非帮助浮层；`Cmd/Ctrl+方向键` 组合键仍交给编辑器/宿主；合并单元格、单元格内数学/图片与 TSV 制表符限制沿用 7.7/7.9。

### 7.9 表格源码回退与数据一致性

- 如果主编辑器选区与表格块范围发生非零重叠（例如用主编辑器选中了表格源码区间），投影会按普通规则回退显示原始 Markdown 表格供直接编辑；这是表格交互之外的兜底路径。
- 在表格块起始/结束边界放置光标（如文档开头就是表格、或从单元格按 Esc）不会把表格变成源码；在边界键入字符会通过 `renderedTableAt` 定位到对应单元格并进入单元格编辑（在开头输入落第一格，在末尾输入落最后一格）。
- 在表格紧邻的上一行按 `Down` 或下一行按 `Up`（无选区、无修饰键）会直接进入表格第一行/最后一行第一列（`onInput` 箭头入口）。
- 表格末尾没有尾随换行符时同样可用；最后一个单元格仍可编辑。
- 单元格输入不会写隐藏的表格源码行；若外部动作（菜单撤销/缓冲区变更）改了源，字段按源重建；按需 flush 保证保存包含最后输入。
- 已知限制：单元格局部解析是孤立解析（不加载文档级原始 HTML 块等），仅通过 `DefinitionsText` 注入文档引用定义；活动单元格内 `<sup>/<sub>` 显示为普通基线文本；列宽自定义不跨会话；没有表格内公式排版；仅规范 `<br>` 在代码 span 外显示为换行，单元格内数学公式保持源码，非活动单元格的 Markdown/独立 HTML 图片显示为原生单元格图片（活动单元格仍编辑源语法；ADR 0030 2026-12-24 修正案）；`InsertTableRow`、`DeleteTableColumn`、`SetTableColumnAlign` 仍生成规范行/分隔行内容语法（保留前缀/外管与行尾），`InsertTableColumn` 在 raw 可恢复时会保留已有行与分隔行拼写；`PasteTableCells`/`ClearTableCells` 的规范化回退仅用于异常/无法匹配或紧凑无外管短行；被 `finalizeRawTableRow` 补齐管道或反斜杠安全空格的行不保证逐字节反向还原。

---

## 8. 代码块与语法高亮

### 8.1 显示

- 只有带围栏（`` ``` `` 或 `~~~`，至少 3 个字符）的代码块获得 `CodeBlock` 节点；缩进代码（4 空格）保持普通源码，没有围栏隐藏、等宽转换或语法底色。
- 围栏字符与 info string 平时隐藏；代码内容行（`CodeLines`，解析器给出的每行内容起始字节）显示为等宽字体 `monospace`，行背景 `Palette.Surface`。
- 代码块行样式在 `shell.Apply` 中按 `res.Code` 的 `First..Last` 行添加 `LineStyle{Family: "monospace"}`；Mermaid 围栏行被排除在普通代码背景之外（由图表块接管）。
- 光标/选区进入代码块范围时，围栏与源码原文显示；着色保持（不会因为揭示而丢失颜色）。

### 8.2 语言选择与高亮

1. 取 info string 的第一个词作为语言名（忽略后续参数，如 `go title=x` → `go`）。
2. 在 MyGo `ui/syntax` 的语言表里按名称/别名大小写不敏感匹配。
3. 匹配成功后用该语言的 `Tokenizer` 从代码块第一内容行到最后一个内容行**顺序喂入**（保留跨行词法状态：多行注释、字符串、模板串等）。
4. token 结束偏移从块内文本坐标加回行首容器前缀（引用/列表前缀）偏移，确保容器引用块内代码的着色位置正确。
5. 每行 token 序列末会补齐到行宽；空白行也有非 nil 的 token 列表以覆盖行内 runs。
6. 匹配失败（未知语言、空 info、`mermaid`、含填充制表符的块、缩进代码、格式坏到无法映射）：不报错，退回普通等宽文本（无语法颜色，仍有底色）。

支持的语法族由 MyGo 决定，常见包括：Go、Rust、Python、JavaScript/TypeScript、JSON、TOML、YAML、Shell、SQL、HTML/XML、CSS、C/C++、Java、C#、Kotlin、Scala、Swift、Dart、Ruby、PHP、Lua、R、Diff、Dockerfile、Makefile、Markdown、Protobuf、GraphQL、Zig、Nix、HCL、ERB、Jinja、Svelte 等。System/Light/Dark 使用 MyGo 默认编辑器主题的 `TokenKind` 配色，命名编码主题使用 `themeSpec.syntax` 的语法配色；不能配置自定义语言、用户自定义高亮配色或逐 token 编辑器。

### 8.3 缓存与性能

- 每 App 一个 `codeTokenCache`：LRU，最多 **64 项 / 32 MiB**；单项超过预算则不缓存。
- 缓存 key = 语言名 + 每行前缀偏移 + 内容 SHA-256（不包含绝对偏移），所以同一代码块在行号移动后仍能命中。
- 目的：每次键入/移动光标都会 `Apply` 重解析，但未变代码块无需重新分词；基准（仓库记录）命中约 2.78 ms/1 MB 代码，而首次分词约 24 ms。
- 限制：首次遇到/内容变化时仍在 UI 线程同步分词；缓存是派生状态，可随时丢弃重建。

### 8.4 已知限制

- 未识别语言只保留底色，不会乱涂颜色；`mermaid` 围栏由图表接管，不按代码着色。
- 巨大代码块首次分词可能造成一次卡顿（毫秒级到数十毫秒级，取决于内容）；输入时若每行都变，缓存无法复用整块。
- 语法高亮不是完整解析器，只是 MyGo 的轻量与全语言共享 lexer；字符串/正则复杂边界以 MyGo 测试为准。
- 代码块内的 `Cmd/Ctrl+Enter` 拆分遵循围栏重开规则（4.5），不会破坏语言 info string。

---

## 9. 图片操作指南

### 9.1 什么图片会成为块级预览

块级图片候选必须满足（`markdown/image.go` 的 `blockImage`）：

1. 位于一个**单行段落**中（`first == last`）；
2. 段落唯一内容是一张 Markdown 图片 `![alt](dest "title")`，或者是一个只包着这张图片的链接 `[![alt](dest "title")](link)`；
3. 行首允许空格/制表符缩进及引用/列表容器前缀，但图片必须是该行内容区的唯一元素；
4. 图片本身不跨行。

满足条件时整行（含该行换行）被一个 `editor.Block` 替换；否则保持普通源码/行内呈现：

- 与文字混排的行内图片、标题/列表项/引用文本中的图片、强调内或链接包裹的行内图片不成为块级图片，而非活动时由行内图片路径渲染为单行高的原生对象（见 9.2）；
- 多行段落里独占一行的图片不成为块级图片，也按普通行内图片渲染（其所在行其余空白仍按文本）；
- 表格单元格中的图片不成为块级图片，但非活动单元格由单元格本地投影渲染为原生行内图片（见 7.1 与 ADR 0030 修正案）；
- 引用、列表项、任务项（作为唯一内容）的图片可作为块级图片；
- 引用式图片 `![alt][id]` 与内联图片一样可成为块级图片；
- 单独一行、内容恰好一个 `<img ...>` 标签的 raw HTML 块也会被解析为块级图片（读取 `src`/`alt`/`title` 以及 `width`/`height`/`align`/`style` 显示属性，支持引号/无引号值与实体解码；无有效 `src`/有多余内容/跨行则保持源码）。
- 右对齐的独立 raw HTML 块 `<img>`（`align="right"` 或内联 `text-align:right`）若后面仅隔空行紧跟一个顶层普通段落（非另一个块图），会触发左文右图浮动布局；其余情形仍为普通块图（见 6.11 与 9.2）。
- 正文/标题/列表/引用文本中的单行完整 raw HTML `<img ...>`（`src` 非空、不在 source-only 容器内）也走行内图片路径（见 9.2）；source-only 容器内的 `<img>` 保持源码。
- 位于可渲染块级 HTML 块（`<div>`、`<p>` 等）内部的 `<img>` 不是独立块，而是在该原生 HTML 块内部原生绘制（读取 `src`/`alt`/`title`、`width`/`height`、内联/样式表 `width`/`height`/`max-width` 与 `align`），共享同一异步图片加载器。

### 9.2 渲染与布局

- 显示宽度：Markdown 图片与未指定尺寸的 raw HTML `<img>` 使用位图像素尺寸（SVG 使用其 width/height 或 viewBox 的自然尺寸）按 1 px = 1 DIP，按比例缩小到不超过 `min(640, 编辑器内容宽度)` DIP，不放大；垂直方向随之缩放。raw HTML `<img>` 的 `width`/`height` 属性（px 数值或百分比）、内联 `style` 的 `width`/`height`/`max-width`（百分比相对编辑器列宽）覆盖自然尺寸：只给一边时按自然宽高比推导另一边，显式尺寸限制在编辑器列宽内并保持比例缩放；`align="left|center|right"` 或 `text-align` 控制水平对齐，缺省居中。
- 居中在文本列，行块高 = 显示高 + 上下各 8 DIP 内边距；占位状态固定高 96 DIP。可渲染 HTML 块内的 `<img>` 同样按属性/样式与自然宽高比计算显示尺寸，加载中/失败/缺失/远程/不支持的 data URL 显示 alt 文本回退（计入块高测量），异步加载完成后刷新块高度。
- **右浮动布局（ADR 0043）**：仅右对齐独立 raw HTML `<img>` 后紧跟一个顶层段落时，图片行与段落行隐藏为派生块，左侧显示段落 `RichText`、右侧显示图片/占位（16 DIP 间隔，至少 160 DIP 文字宽）；图片按 HTML/样式尺寸等比缩放，占位按 width/height 或 96×96。段落只读、内部链接蓝色但不可点击；点击或选区触及会一起揭示图片行和整段源码。若后续块是标题/列表/引用/表格/代码块/HTML 块、多个段落或另一块图，则不浮动，按普通块图/源码处理。
- 块标签使用去掉首尾空白的 `alt`（空时 `Image`），无障碍可读到（就绪块以命名分组暴露带 alt 的图片与查看器按钮）；有 `title` 时图片外框设置原生 tooltip。
- 图块本身在**没有链接**时是非交互的：点击/指针事件穿透到编辑器，使光标进入该源行，源码显示出来供修改。
- **带链接的图片**（外层链接目标非空）：块为交互式，指针形状变为手型，点击图片调用系统打开链接目标（http/https/mailto 等可打开地址；不写源、不移动选区、不揭示源码）；右上角查看器按钮仍独立打开查看器。
- **图片查看器（ADR 0046）**：就绪的块级图片（Markdown、独立 raw HTML `<img>`，以及右浮动 HTML 图片的右侧图片；位图或 SVG）在**图片自身右上角**显示紧凑 `⤢` 按钮——图片被包在图片尺寸的相对容器中并随左/中/右对齐移动（左对齐图片的按钮不会停在编辑器最右端）；无障碍名称 `Open image viewer: <alt>`，为 `RoleButton`，**仅通过指针点击或辅助技术 press 操作激活**（指针激活后保持正文焦点）；没有专用全局快捷键，Tab/Enter/Space 在编辑时仍由编辑器处理，不构成可用的按钮键盘聚焦/回车激活路径。**极小图片例外**：显示尺寸任一边 **<20 DIP**（如 16×16 图标）隐藏该按钮，点击图片中心仍按上一条揭示源码/打开链接；20 DIP 起显示按钮。图片本身仍按上一条点击中心穿透/打开链接，不会因新增按钮而误揭示源码。点击按钮打开原生模态对话框 `Image viewer`：标题显示 alt 与可选 title，图片视口带 alt 可访问名称并自动聚焦；提供 `Zoom out image` / `Zoom in image` / `Reset image zoom to fit`（Fit/重置）/ `Close image viewer` 按钮与 0.5–4× 缩放百分比；视口聚焦时 `+`/`=` 放大、`-` 缩小、`0` 适配、方向键平移，拖拽平移、双击在适配/2× 切换、Ctrl/Cmd+滚轮或捏合围绕指针缩放、普通滚轮/Shift+滚轮平移；Esc、Close 或点击背景关闭并恢复正文焦点。查看器打开期间观察舞台尺寸信号：窗口缩放时若处于 Fit（100%）立即重新测量并重新适配/居中图片，放大状态下保持缩放并钳制平移；查看操作只改派生缩放/平移状态，不修改 Markdown 源、正文选区或撤销历史，不产生撤销条目。查看器只覆盖块级与浮动块图片，不含行内图片、表格单元格图片或 HTML 块内 `<img>`。
- **行内图片**（非块级 Markdown/raw HTML `<img>`）：替换范围绘制为单个编辑器行高的原生对象（MyGo 行内 `editor.Replacement` 只有一行高）；位图按行高等比缩小，自然高度小于行高时保持自然尺寸，raw HTML `width`/`height`/`max-width` 作为最大上界；不放大、不扩行高、不换行。加载中/缺失/坏图/远程/无文档路径/不支持显示 alt chip 占位；加载完成经既有 `Apply`+`Relayout` 刷新宽度/布局。alt 为无障碍名称，`title` 为原生 tooltip；链接包裹的行内图片可点击打开链接，普通行内图片非交互并让点击穿透到文本/光标。**限制**：行内图片高度被 MyGo 行高硬性限制（正文 24 DIP，标题按级别更高），高图会缩小；极宽图宽度可超过行高；不参与块级 640 DIP/列宽适配。

### 9.3 加载、解码与刷新

- 加载完全在专用后台 worker 中进行：UI 帧只查缓存并读取快照，不在 UI 线程 stat/read/decode。
- 支持的本地格式：PNG、JPEG（解码时按 EXIF 方向旋转）、GIF（首帧）、WebP（使用现有 `golang.org/x/image/webp` 解码器）与 SVG（MyGo `ui.ParseSVG` 原生矢量解析，通过 `ui.Image` 绘制，不执行脚本、不联网）。不支持 BMP/TIFF（会显示占位）。
- SVG 安全与限制：导入与加载都会校验 XML/SVG——仅接受 UTF-8（拒绝旧式 ISO-8859-1 声明/字节），拒绝 `<script>`、`foreignObject`、iframe/object/embed、事件属性（`on*`）、DOCTYPE/非 XML 处理指令、`</svg>` 后的尾随内容/第二个根。URL/样式检查仅作用于 `<style>` 文本、`style` 属性、`href`/`src`（含 `xlink:href`）与绘制/引用属性（`fill`、`stroke`、`clip-path`、`mask`、`filter`、`marker*`、`cursor`、`color-profile`、`shape-inside`、`offset-path`）：拒绝外部 URL（`http:`/`https:`/`file:`/`//` 等）、`@import`、`javascript:`/`vbscript:`/`expression(` 以及所有**非片段 `url(...)`**（只允许 `#id`；样式里的 `url(data:...)` 也拒绝）。普通文本/标题/描述与不承载 URL 的属性不受影响，因此 `<text>url(foo)</text>`、`<title>@import url(http://...)</title>`、`id="data:x"`、`aria-label="url(foo) https://example.com"` 可正常通过并渲染。XML 实体先由解析器解码再检查，因此实体编码的 `javascript:`/外部 URL 同样被拒。`data:image/svg+xml` 的 URI/样式属性值（base64 或百分号编码）会解码并按同一规则递归校验（共享 4 MiB 预算、嵌套深度上限 4；嵌套 script/外部引用/畸形文档会拒绝整个 SVG）；开头的栅格 `data:image/png|jpeg|gif|webp` 在验证层允许（MyGo 不绘制 `<image>`，加载时回退 alt），其他 data 类型拒绝。文档大小上限 **4 MiB**，元素/深度有界。MyGo 报告不支持的特性（如 filter/pattern/外部 `<image>`）会让该 SVG 回退 alt 占位，不会只画一半；数据 URL `data:image/svg+xml;base64,...` 同样适用。导入时 SVG 文件名扩展名规范为 `.svg`；SVG 的 MyGo 默认尺寸（缺少 width/height/viewBox 时为默认画布）与位图一样受尺寸上限约束。
- 源尺寸保护：解码前检查图像头部尺寸，单边超过 **16384 px** 或总像素超过 **64 Mi px** 拒绝解码并显示占位；解码时最长边缩小到 **4096 px** 以内（SVG 检查其自然尺寸且不缩放位图）。
- 路径解析（`imageTarget`）：
  - 去掉目标首尾空白；
  - `data:` URL：仅支持包含 `;base64` 的 base64 数据（标准或原始编码），内容可为 PNG/JPEG/GIF/WebP/SVG；非 base64 的 data URL 视为不可用；
  - 带 scheme 的远程地址（`http:`、`https:`、`file:`、`//…` 等）**不读取、不联网**，显示占位；Windows 盘符（`C:\…`）不被误判为 scheme；
  - 本地路径做百分号解码（`%20` 等）；相对路径相对**当前文档所在目录**解析；绝对路径直接使用；无路径的 Untitled 文档无法解析相对路径；
  - 路径/`data:` 转为缓存 key（`file:<clean path>` 或 `data:<sha256>`）。
- 读取/解码失败（不存在、无权限、不是图片、格式不支持、不安全或不支持的 SVG）会缓存失败状态并显示带 alt 的占位卡片；不会循环重试。
- 文件变化刷新（ADR 0026）：
  - worker 在读取时 stat 文件；文件存在性/大小/修改时间变化（或缺失→重新出现）会重新读取/解码；
  - 对于“同尺寸、同修改时间”的重写，经过 `recheckEvery`（默认 2 秒冷却）后的后续请求会重新读文件并 SHA-256 比对字节；内容变了才重新解码，字节相同只更新元数据不重绘；
  - 重查是**请求驱动**的：没有文件监听器/定时轮询，空闲窗口不会主动重查；`data:` 图片不重查；
  - 每个条目有 generation，旧异步结果不能覆盖新条目的状态；只有状态或位图指针实际变化才发一次合并刷新，纯 stamp 更新不会触发布局循环。
- 缓存是进程生命周期，按解析后的路径/data 摘要；文件被删/改写/移动可在后续请求中反映，但“同尺寸同 mtime 重写”需要等到冷却时间后的请求。
- 窗口尺寸变化时（非活动表格单元格状态下）重新按新列宽适配图片并重建布局；表格单元格激活期间宽度重排暂缓。
- 旧版/已知限制：被覆盖的文件刷新依赖上述重查机制；非常大的图片在 worker 上可能较慢，但不会阻塞编辑。

### 9.4 插入、粘贴与拖放图片

- **Insert Image（Windows/Linux `Ctrl+Shift+I`；macOS `Cmd+Ctrl+I`）**：在桌面窗口打开原生图片选择器（单选，过滤器 `png`/`jpg`/`jpeg`/`gif`/`webp`/`svg`，标题 `Insert Image`）。取消是静默 no-op（保留上一条状态消息）；选择成功后：
  - 若图片已在当前文档文件夹内（含子目录），以正斜杠相对路径就地引用，不复制；
  - 否则校验并复制到 `<文档目录>/assets/`，保留原文件名，重名时追加 `-2`、`-3`…（最多 1000 次），扩展名按实际检测格式规范为 `.png/.jpg/.gif/.webp/.svg`；
  - 在选区处插入 `![文件名词干](相对路径)`（alt 中的 `]`/`\` 转义；目标含空格/括号/换行时用 `<...>` 包裹），光标落在插入内容之后，整个操作一步撤销；
  - **Untitled 先走 Save As**：绑定工作台的 Untitled 标签在导入前调用正常保存流程（原生 Save As）；保存成功取得文档目录后继续导入，取消保存报 `Save the document before inserting images` 且不打开选择器、不改源，保存失败保留 `Save failed: <错误>` 且不改源。未绑定宿主的独立 shell（测试/旧用）仍报 save-first 并回退到原有占位行为；
  - 状态：成功 `Image inserted`；不支持/不可读/超限/不安全 SVG/复制失败报 `Insert image failed: <错误>` 且源不变。
  - 活动表格单元格激活时，插入通过同一行内编辑路由写入当前单元格的本地缓冲区并提交到单元格源范围；活动单元格外仍作用于主编辑器选区。
- **剪贴板粘贴 PNG**：在编辑器粘贴（`Cmd/Ctrl+V`、菜单 Paste / Paste and Match Style、平台 `paste` 命令）时，shell 在默认文本粘贴前读取剪贴板的 PNG 与 Text 表示：
  - 同时提供 PNG 与文本时**优先 PNG**（浏览器复制图片常附带文本）；没有 PNG 或读取 PNG 失败时落回普通文本粘贴；
  - 有效 PNG 导入为 `<文档目录>/assets/pasted image.png`（重名追加 `-N`），以 alt `pasted image` 插入，一步撤销，状态 `Image pasted`；绑定工作台的 Untitled 标签先走 Save As：保存成功再导入，取消报 `Save the document before pasting images` 并消费事件、不改源，保存失败保留 `Save failed: <错误>`；无宿主仍报 `Save the document before pasting images`。损坏/非法/超限 PNG 报 `Insert image failed: <错误>`；
  - **表格路由优先**：有活动表格单元格时粘贴仍走单元格粘贴；有活动的表格网格选区时粘贴仍走表格 TSV 范围粘贴/清理；这两种情况都不触发图片粘贴，`Cmd/Ctrl+V` 也不会先被图片路径消费；
  - 限制：只读取剪贴板 PNG 表示，不读取 JPEG/GIF 剪贴板格式作为回退（由系统是否提供 PNG 决定），不从 HTML/URL 提取或下载图片。
- **文件拖放到窗口**：每个文档窗口注册 MyGo `Window.OnFileDrop`：
  - `.md`/`.markdown` 文件通过 `workbench.OpenFile` 在当前窗口打开为标签；已打开时聚焦已有标签；
  - `.png/.jpg/.jpeg/.gif/.webp/.svg` 图片插入到当前活动标签的编辑器选区（不是拖放坐标）：多个图片先全部导入，再以换行分隔作为一个源事务/一步撤销插入；单图状态 `Image inserted`，多图 `N images inserted`；任一失败则源保持不变并报 `Insert image failed: <错误>`，并回滚本批新复制到 `assets/` 的文件（原地引用与批次前已有文件不受影响）；若回滚本身也失败，状态在原始错误后追加 `; cleanup failed: <错误>` 而不掩盖任一失败。绑定工作台的 Untitled 标签在导入前先走 Save As（取消/保存失败不改源，保存错误保留）；
  - 缺失路径、目录、不支持类型分别报 `File not found: <路径>`、`Folders are not supported: <路径>`、`Unsupported file type: <路径>`；打开文档失败报 `Open failed: <错误>`；多个拒绝/错误以 `; ` 合并在拖放窗口状态栏；
  - 混合拖放先处理文档打开，再处理图片插入，最后汇总拒绝；只修改当前窗口的活动标签，不触碰其它标签。
- **资源限制与清理**：导入上限 32 MiB（SVG 4 MiB）、单边 16384 px、总像素 64M，接受 PNG/JPEG/GIF/WebP/SVG；多图批次部分失败会回滚本批新复制的 `assets/` 文件（仅删除 O_EXCL 新建且位于文档 `assets/` 内的普通文件，原地引用与已有文件绝不删除，空 `assets/` 目录可能保留）；回滚错误以 `; cleanup failed: ...` 追加在原始 `Insert image failed` 状态后。撤销/重做不会删除已复制文件：自动孤儿清理需要跨标签引用跟踪与 redo 恢复，当前不实现，避免重做后图片丢失或误删用户文件；应用没有资源管理/孤儿清理 UI。没有图片裁剪、字幕/alt 编辑 UI或按落点定位；块级图片查看器见 9.2（不含行内/表格/HTML 块图片）；Save As 会更新文档路径，后续插入按新目录解析。

---

## 10. 数学公式操作指南

### 10.1 支持的写法

| 形态 | 源写法 | 识别与渲染 |
|---|---|---|
| 显示块 | `$$` … `$$`（各自成行/块） | `MathBlock` 节点；完整且非空、闭合行带换行时渲染为块 |
| 显示块 | `\[` … `\]` | 同上 |
| 行内 | `$...$`（单美元） | `Math` 节点，受 MyGo `ExtDollarMath` 货币/空格启发式约束；行内渲染 |
| 行内 | `\(...\)` | `Math` 节点，行内渲染 |
| 行内显示型 | `$$...$$` 出现在行内文本中 | 解析为 `Display` 标记的行内 `Math`，仍按行内对象渲染（限制） |

保持为普通文本/源码的情况：未闭合/开放块、空公式块、闭合行位于 EOF 且没有尾随换行、行内数学出现在表格单元格内；`$5 and $10`、`\$5` 等按货币或转义规则保持字面。

### 10.2 渲染与显示

- 引擎：`internal/math` 封装 Untie `v0.5.1`；内嵌未经修改的 `STIXTwoMath-Regular.otf`（SIL OFL 1.1，许可证随包嵌入 `STIX-OFL-1.1.txt`）；无系统字体回退链。渲染器身份 `untie@v0.5.1/stix-two-math@2.13b171` 进入缓存 key。
- 显示块：
  - 在块首行上方创建一个 `editor.Block`（`Above: true`），高 = 排版结果高度 + 上下各 10 DIP 内边距；初始/未就绪高 72 DIP；
  - 字号按显示模式 1.25× 正文字号（默认 20 DIP），居中对齐；布局宽度为编辑器内容列宽，超宽公式自动折行；窗口宽度变化时以新 `MaxWidth` 重新请求排版并重排；
  - 就绪时用 MyGo `Painter`/`Path` 直接绘制扁平的绝对路径/线段命令，不经过 SVG 中转；
  - 编辑/移动公式时，在异步新结果到达前保留该行/该源码的上一次渲染高度，页面不塌陷；
  - 光标/选区进入块内任意行：公式块仍显示，其下方显示精确的 TeX 源码行；一个透明 shield 覆盖公式块吸收按压，防止点击公式把光标移入源码内部；
  - 排版失败或引擎初始化失败：移除该块和整块替换，直接露出可编辑源码；没有错误卡片/原始错误文本。
- 行内公式：
  - 在公式就绪前保持源码可见（不隐藏）；就绪后用一个带测量宽度和无障碍标签的 `editor.Replacement` 对象替换整个 `$…$`/`\(…\)` 区间，绘制在编辑器的文本基线上（字号与正文一致，默认 16 DIP，随正文字号设置缩放）；
  - 光标/选区触及时恢复显示源定界符+TeX，伙伴公式保持渲染；
  - 加载期间/失败时保持源码可编辑；相邻文本/公式正常布局；
  - 行内公式不增加行高：高公式仍占单行，可能向上/下溢出（限制）。
- 颜色：公式的语义绘制角色（正文墨色、错误/恢复提示、占位）在**绘制时**从当前 MyGo 调色板解析（`PaintRole`），所以切换明暗主题无需重新排版即可保持可读；公式显式指定的颜色原样保留。
- 主题变化：显示块重绘颜色；无持久跨启动缓存。

### 10.3 异步、缓存与失败

- 单 worker 懒启动：开始时才加载 Untie 引擎与内嵌字体（不在 UI 线程）；同一引擎按请求 key 渲染；显示请求必须等编辑器列宽已知才发出（宽度为 0 时不猜宽度）。
- 请求 key（`math.Key`）：版本/源码/模式/字号/对齐/最大宽度的 SHA-256；结果缓存最多 **128 项**，当前帧使用的条目固定、不会被驱逐（因此同屏公式很多时可能暂时超过 128）。
- 同一块槽位的排队请求合并为最新；generation 检查拒绝过期结果覆盖新条目；完成批次合并为一次 UI 刷新；窗口关闭取消在途工作并关闭引擎（worker 不 join，依赖渲染器响应 context）。
- 失败回退：排版错误/引擎失败都返回 `mathFailed`，shell 不发块/替换，于是源码可见可编辑；不泄露诊断文本到界面。

### 10.4 无障碍与复制

- 显示块和行内公式的标签：优先 Untie 提供的 `AltSpeech`（朗读文本），其次 `AltText`，否则回退 `Math formula: <源码>`；空源码时为 `Math formula`。
- 复制渲染文本时按源码语义处理（公式块/行内保留为源文本还是被移除取决于整体选区与标记过滤规则；见第 13 节）；复制源码（Ctrl/Cmd+Shift+C）始终得到原字节。

### 10.5 限制

- 表格单元格里的公式**保持原始 `$…$` 源码**（主投影与表格投影都跳过）。
- STIX Two Math 没有 CJK 字形：`\text{中文}` 等由 Untie 给出可见的恢复/诊断（可能显示占位/提示），不会回退到系统中文字体；源字节不变。
- 行内高公式只占一行高；显示块没有高度上限/滚动夹取；开放/空/无末尾换行的显示块不渲染。
- 单美元公式遵循 MyGo `ExtDollarMath` 启发式，可能把某些成对美元文本解释为公式；要保留字面请转义 `\$` 或使用代码 span。
- 仅启用 TeX 方言（Untie 支持范围），不是完整 LaTeX 文档；无公式源码映射/光标编辑（点进公式只能编辑原始源码），无跨启动缓存。
- 即使显示块保留高度，异步重排过程中仍可能有短暂占位/保持上一高度的过渡状态。

---

## 11. Mermaid 图表操作指南

### 11.1 触发与显示

- 围栏代码块 info string 的第一个词为 `mermaid`（大小写不敏感由解析器/节点 `IsMermaid` 判断）时，成为 `Diagram` 候选。
- 空内容（仅空白）不绘制，保持源码；**闭合围栏正好位于文件末尾且无尾随换行时预览保持源码**（已验证的 MyGo 上游限制，ADR 0018 修正案）：Markdown 解析器实际已把它解析为闭合 `CodeBlock`（`Open == false`、`End == len(src)`），但 MyGo `v1.0.0-beta.14` 的 `ui/editor/replace.go` 中 `replacedLines` 只隐藏 `LineOf(Start)..LineOf(End)-1` 行，未终止的最后一行无法被整块替换隐藏；因此投影主动拒绝该形状并回退为普通围栏源码，不请求渲染、不改缓冲区字节。只要在文件末尾**新增一个换行**使闭合围栏成为正常终止行，重新解析/投影后即可显示预览。回归测试：`internal/markdown.TestMermaidClosingFenceAtEOFWithoutNewlineParsed`、`internal/projection.TestMermaidClosingFenceAtEOFWithoutNewlineStaysSource`、`internal/shell.TestMermaidClosingFenceAtEOFWithoutNewlineStaysSource`。未闭合的围栏若最后内容行以换行结尾且占据到文件末尾，可作为开放块渲染（逻辑同 `diagramBlock`）。
- 平时整段围栏（从开围栏行到闭围栏行及其结尾换行）被隐藏，图表块位于其上方（`Block.Above`，`Line` 为开围栏行）；块标签含图表类型，如 `Mermaid flowchart diagram`。
- 光标/选区进入围栏内任意行：就绪图表的预览块停止绘制，原围栏和代码在图表的位置就地显示（源码可编辑，围栏内的容器前缀按原样出现）；离开后重新隐藏源码并恢复图表预览。加载/错误卡片不在此列：它们仍保留诊断卡片并在其下方显示源码。
- 在未揭示状态下**单击图表图片**（不含控件）会把光标放到块的起始偏移并就地揭示源码；此时预览块已隐藏，不存在预览遮挡源码的问题，源码可直接编辑。错误卡片揭示后仍有透明 shield 吸收卡片上的按压，避免把光标移进围栏。
- 图表按文本列居中；最大显示宽 640 DIP，窗口更窄时适配到编辑器内容宽度；高度超过编辑器视口 55% 时按比例缩到 55%；渲染请求的布局宽度固定为 640。
- 载入中占位卡高 96 DIP，文案 `Rendering Mermaid diagram…`；错误卡高 64 DIP。
- 编辑导致重渲染时，在结果到达前保持该围栏行/相同源码上一次的就绪高度（先按开围栏行、再按源码 key 查找），页面不跳动；切换明暗主题/字体时旧高度保持到新渲染完成。

### 11.2 渲染后端与支持范围

- `internal/mermaid` 用嵌入式 goja 运行固定版本 **Pele 1.13.0**（编译为 IIFE 的资源包），输出 SVG 字节；不启动浏览器/外部进程、不联网、不访问文件系统/DOM。
- SVG 由 MyGo `ui.ParseSVG` 解析一次并缓存为 `*ui.SVG`；若解析出 MyGo 不支持的 SVG 特性（`svg.Unsupported()` 非空），视为渲染失败（不会只画一半）。
- 主题：把当前 MyGo 调色板映射为 Mermaid 主题（Dark 标志、背景、前景、弱化、线、表面/表面次色、边框、强调色、字体族）；主题/字体变化触发重新渲染，旧块保持高度。
- 后端声明的图表类型（`Capabilities.Kinds`，共 33 项）：`flowchart`、`sequence`、`class`、`state`、`er`、`pie`、`gantt`、`gitGraph`、`mindmap`、`timeline`、`journey`、`xychart`、`quadrantChart`、`requirement`、`c4`、`sankey`、`block`、`packet`、`kanban`、`architecture`、`radar`、`treemap`、`info`、`agentflow`、`usecase`、`railroad`、`treeView`、`venn`、`cynefin`、`wardley`、`swimlane`、`ishikawa`、`eventmodeling`。
- 自动化端到端集成测试覆盖其中 12 种常见类型：`flowchart`、`sequence`、`class`、`state`、`er`、`pie`、`gantt`、`mindmap`、`journey`、`gitGraph`、`timeline`、`quadrantChart`（含 CJK 流图）；其余类型只要 Pele 支持且 MyGo 能解析 SVG 就能渲染；若不支持/无法解析，按 11.4 的错误路径显示卡片与源码。
- 渲染限制（默认值）：源码 ≤ 100 KiB、边数 ≤ 5000、输出 SVG ≤ 4 MiB、像素面积 ≤ 16,000,000、单次渲染超时 2 秒（超时中断 goja 并丢弃 runtime，下次请求懒重建）。
- 缓存：解析后的 SVG 缓存上限 64 项 / 32 MiB，当前帧用到的条目固定不驱逐（同屏图表极多时可能超过该上限）；缓存按 (源码 SHA-256, 主题, 字体族) 建键，并记录引擎身份，引擎版本变化不会误用旧 SVG。

### 11.3 缩放、平移与全屏

- **内联控制条**覆盖在图表区域右上角：
  - `−`（标签 `Zoom out Mermaid diagram`）缩小一档；
  - 当前百分比文本（如 `100%`，100% 表示适配尺寸）；
  - `+`（`Zoom in Mermaid diagram`）放大一档；
  - `Fit` 按钮（辅助标签 `Reset Mermaid diagram zoom`）恢复适配尺寸；
  - `⤢`（`Open Mermaid diagram full screen`）打开全屏。
- 缩放规则：每档 ×1.25 或 ÷1.25，夹在 **50%–400%**；默认缩放 1（适配尺寸）。
- **内联放大不裁切高度**：缩放变化会通过 `Apply` 重建图表块（只更新派生布局，不改源码/选区/撤销）；块的可视高度 = 适配高度 × 缩放，可视宽度 = min(适配宽度 × 缩放, 编辑器列宽)。因此放大后整张图的高度始终完整可见并随页面滚动；只有宽度超过编辑器列宽时才横向裁切，可拖动平移。缩小于 1 时块相应缩小。
- **矢量清晰度**：SVG 图像元素按当前缩放后的布局尺寸重新栅格化（而不是只放大旧位图），所以放大后的路径与文字保持矢量锐利；若超过 MyGo 单边 4096 设备像素的图片上限，则把布局尺寸封顶并用剩余位图缩放保持视觉尺寸（仍会绘制，不会消失）。
- **平移**：按下并拖动图表图像（移动超过 3 px 阈值）可平移；平移量被夹取，保证图像始终覆盖其可视区域（无空白条）；内联时通常只有横向溢出可平移，纵向不裁切。单击（未拖动）仍用于就地揭示源码。
- **Ctrl/Cmd+滚轮**：鼠标悬停在图表上（内联）或全屏视口内滚动时，按指针位置缩放一档（保持指针下的图像点不动）；内联普通滚轮仍滚动文档（不由图表消费）。
- **捏合**：触控板/触屏双指捏合按手势中心缩放图表（内联与全屏均支持）。
- **全屏对话框（左右分栏，ADR 0024/0034 修正案）**：
  - 点击 `⤢` 打开模态 `DialogBase`，面板占窗口宽 96%、高 94%，背景为 55% 黑色遮罩；标题栏下方是等宽左右两栏（固定 50/50，不提供拖拽分栏宽度）：
    - **左栏**：可编辑的 `Mermaid source` 文本框（RoleTextField），显示并编辑该围栏块的**完整 Markdown 源码**，包括开/闭围栏行、缩进、空白与引用/列表容器前缀；直接作用于文档唯一的 Markdown 源缓冲区，支持正常光标、选区、输入、删除、撤销/重做与 IME，不静默规范化未编辑字节（CRLF/混合行尾、缺少末尾换行均保持）。
    - **右栏**：随左栏源码变化实时更新的渲染预览（沿用现有 `diagramLoader` 异步渲染与缓存；从完整文档解析并选取完整行落在可见窗口内的闭合非空 Mermaid 块，保留列表/引用容器上下文，坏围栏/跨隐藏文本的块不渲染，拒绝过期结果）。
  - **焦点与键盘路由**：打开后焦点落在左栏源码编辑器；在源码编辑器中输入 `+`、`-`、`0`、`=` 和方向键只编辑/移动源码，不触发查看器缩放或平移——源码编辑器不再吞掉任何输入字符键（返回未处理以保证 macOS/Windows 平台文本输入正常）。单击右侧预览（或辅助技术聚焦带名称的预览 RoleImage）后焦点移到预览，查看器快捷键改由预览视口自己的 OnKey 处理：`+`/Shift+= 放大、`-` 缩小、`0` 适配、方向键平移。Tab 在源码中仍用于缩进；Escape 或 Close 关闭后焦点回到正文编辑器；模态层继续屏蔽窗口级应用快捷键。
  - **选区与隐藏边缘**：存在隐藏尾行时最大可编辑光标为 `end-1`（最后一个可见行在换行符之前），在任何隐藏边缘都不允许光标/选区落到隐藏行起点或覆盖隐藏文本；所有选区（含多光标）都会被夹取到可见范围。`Ctrl/Cmd+A` 只选中该范围内的可见围栏源码。Backspace/Delete、按词删除、行首/行尾删除、Copy/Cut、DeleteLine、SelectLine、MoveLinesUp/Down、JoinLines、DuplicateLines 等常用键位不会触碰隐藏前后行：边缘删除/移动/连接会被拦截，剪贴板与撤销/重做只反映可见源码编辑。当可见窗口被删空但前后仍有隐藏行时（例如全选可见源码后删至只剩围栏换行再剪切掉），除文字输入/IME、粘贴、撤销/重做、导航/选择与 Esc/关闭外的编辑键、InputCommand（`copy`/`cut`/`delete` 等）以及左栏上下文菜单 Cut/Copy 都会被拦截，避免 MyGo 的行/剪贴板命令作用于相邻隐藏行；继续输入、粘贴或撤销即恢复可见窗口与实时预览。左栏上下文菜单替换 MyGo 默认菜单，只提供经同样守卫的 Cut/Copy/Paste/Select All，不提供整行/转换/注释命令。
  - **辅助功能值**：左栏可访问 `Value` 只报告当前可见窗口源码（随编辑/撤销更新），并报告多行状态与窗口内选区；MyGo beta.19 编辑器根节点通过 `AccessText` 输出整条缓冲区，应用安装了自定义 `ui.AccessText` 回调替换它（不再使用已移除的反射 `Element.Access` 桥）。该回调清空 `Runs`/`Lines`（不提供 `LineBoxes`）；MyGo `TextInputClient.TextForRange`（输入法与范围 API）仍读取完整共享缓冲区，属于上游限制，真实屏幕阅读器检查仍需人工完成。
  - 标题栏左侧显示图表类型标签（或 `Mermaid diagram`），渲染中显示 `Rendering…` 状态；右侧有全屏缩放控件（`Zoom out full-screen Mermaid diagram`、百分比、`Zoom in full-screen Mermaid diagram`、`Fit`（辅助标签 `Reset full-screen Mermaid diagram zoom`））与 `Close full-screen Mermaid diagram`（`Close`）。
  - **右栏图片视口铺满右侧预览舞台**：全屏打开时按右栏可用区域重新适配（小图可放大）并居中；放大后图像在右栏舞台内平移，`Fit` 预算与测量只使用右栏舞台（不是整个模态）。
  - 全屏手势：拖动平移；普通滚轮上下平移、Shift+滚轮左右平移（不改变缩放）；Ctrl/Cmd+滚轮或捏合按指针位置缩放；双击在适配与 2× 间切换；
  - 全屏键盘（预览视口聚焦时；标题栏缩放/Close 控件为点击按钮，不处理这些键）：`+`（或 Shift+=）放大、`-` 缩小、`0` 适配；方向键按 40 DIP 步长平移；
  - `Fit` 会按当前右栏舞台重新计算适配尺寸（窗口缩放后可完整显示整张图）；缩放比例以适配尺寸为 100%；
  - **加载/错误策略**：新源码渲染中若已有上一张有效预览，则保留该预览并在标题栏显示 `Rendering…`；若没有有效预览（例如刚发生错误），右栏显示 `Rendering Mermaid diagram…` 加载卡片；语法/渲染失败用错误卡片替换旧预览（显示稳定错误句与行列号，不显示 goja/Pele 原文）；围栏被改名、删除、未闭合或块为空时不请求渲染，显示 `Mermaid preview unavailable — keep one complete fenced mermaid block`；修正源码后恢复预览。错误路径不改写源码。
  - 关闭：Close 按钮、Esc、点击遮罩（由 MyGo Dialog 行为处理）；关闭保留左栏编辑、文档脏标记与共享撤销/重做历史，重新打开左侧与预览反映已保留修改；仅打开/关闭/缩放/平移/Fit/滚轮/捏合/键盘查看操作不改源码、不移动正文光标/选区、不新增撤销记录。
  - 全屏期间正文编辑器被模态层阻挡；右侧预览和左栏编辑器均以派生状态展示，任何查看操作都不改 Markdown 源。
- 缩放/平移/全屏状态是**派生的会话内 UI 状态**：按图表源码内容哈希（`diagramStates[code]`）保存，进程退出即丢；不写 Markdown、不纳入撤销历史。主题切换/内容修改后会保留同一图表运动状态并按新渲染重算边界；编辑源码期间就绪预览块不显示，离开块后按最新渲染恢复。全屏查看器中的源码编辑是唯一会写入源缓冲区的操作（通过左栏编辑器），查看/缩放/平移/Fit 等不写入源码、正文选区或撤销历史。

### 11.4 错误与回退

| 情况 | 显示 | 源码 |
|---|---|---|
| 加载中 | `Rendering Mermaid diagram…` 占位卡（96 DIP，标签 `Mermaid diagram rendering`） | 隐藏（除非选区在块内） |
| 就绪图表揭示中 | 预览块隐藏，源码就地显示（就地揭示） | 显示 |
| 语法错误 `CodeSyntax`、不支持图表 `CodeUnsupportedDiagram` | 紧凑错误卡（64 DIP，标签 `Mermaid diagram error`）：`Mermaid syntax error at 行:列` / 位置，或 `Unsupported Mermaid diagram …`，并提示 `Press the diagram to edit the source` | 保持隐藏；点击图表一次即可揭示源码 |
| 超时 `CodeTimeout` | 卡片 `Diagram took too long to render` | 直接露出可编辑源码（不等点击） |
| 过大 `CodeTooLarge` | 卡片 `Diagram is too large to render` | 直接露出可编辑源码 |
| MyGo 无法解析的 SVG（`unsupported-svg`） | 卡片 `Diagram uses elements the preview cannot draw` | 直接露出可编辑源码 |
| 其它内部渲染失败 | 卡片 `Diagram could not be rendered` | 直接露出可编辑源码 |

- 错误卡只显示稳定错误码对应的句子与渲染器给出的行列号，**不会**显示 goja/Pele 的原始异常字符串。全屏查看器右栏遵循相同诊断文案：失败时错误卡替换上一张预览；渲染新源码期间保留上一张有效预览并在标题栏显示 `Rendering…`（无有效预览时显示加载卡）；围栏缺失/改名/未闭合/空块显示 `Mermaid preview unavailable — keep one complete fenced mermaid block` 且不发起渲染。
- 空 Mermaid 块、位于文件末尾且无尾随换行的闭合围栏保持普通源码，不进入图表块（上游 MyGo 无法隐藏未终止末行，见 11.1）；在末尾补一个换行即可启用预览。

### 11.5 复制、IME 与限制

- **复制渲染文本**（Ctrl/Cmd+C）：整段 Mermaid 块按完整围栏源文本复制（含开/闭围栏与引用/列表容器前缀），这样粘贴到另一个支持 Mermaid 的编辑器仍是一个图表；Ctrl/Cmd+Shift+C 复制精确字节。
- **IME**：Mermaid 围栏被揭示后，可以在源码中正常使用 CJK IME 编辑标签；全屏查看器左栏同样支持 CJK IME 组合提交并作为一步撤销；无头测试覆盖揭示块内与全屏左栏 CJK IME（`TestMermaidCJKIMECompositionInRevealedBlock`、`TestMermaidFullScreenSourceFidelityUndoAndClose`），真实物理输入法仍见第 18 节人工矩阵。
- **空闲引擎回收**：Mermaid 与数学公式渲染引擎在最后一次渲染/排版后空闲 5 秒会自动关闭并释放其常驻内存（Pele 编译产物在进程内最后一个引擎关闭时释放）；已缓存的图表/公式预览保持显示，滚动或普通正文编辑不会触发重新渲染；之后首次新增或修改 Mermaid/公式时会在后台重新加载引擎（旧预览保留期间显示渲染中状态），不会阻塞编辑或改写源码。
- **限制**：图表节点不可点击跳转（无 clickable nodes）；没有 Mermaid.js 像素级一致保证（Pele 目标 Mermaid 12.1.0，方言/像素细节可能与官方不同）；文件末尾无换行的闭合围栏保持源码（MyGo beta.14 编辑器限制，补尾随换行后渲染）；全屏左栏用空整行替换隐藏围栏外源码，文件末尾无换行的最后一行内容由单行替换隐藏，底部可能留下一个空白行（不会显示/编辑隐藏文本；选区被夹在可见窗口内）；可见窗口为空且前后仍有隐藏行时，除文字输入/IME、粘贴、撤销/重做、导航/选择与 Esc/关闭外的所有编辑键、InputCommand（`copy`/`cut`/`delete` 等）与左栏上下文菜单 Cut/Copy 都被拦截（输入/粘贴/撤销恢复可见窗口与预览）；左栏上下文菜单替换 MyGo 默认菜单，只提供经守卫的 Cut/Copy/Paste/Select All；全屏左栏只支持通过该编辑窗口进行的源码修改，直接 `State.Run` 或自定义绑定仍绕过 OnInput 守卫、不属于支持路径，打开期间不支持的任意程序化外部编辑也不保证窗口锚定；渲染是异步即时刷新，无防抖；同步关闭窗口会取消在途渲染但不 join 渲染线程（引擎关闭可能等待其自有截止时间）；缓存当前帧固定可能超过计数上限。

---
## 12. 查找替换、跳转与大纲

### 12.1 查找与替换（MyGo 编辑器查找栏）

#### 打开

- 查找：`Ctrl/Cmd+F`。
- 替换：`Ctrl+H`（macOS `Cmd+H`，本应用在 macOS 额外注册；Linux/Windows 由编辑器默认 `Ctrl+H` 提供）；同时保留应用额外注册的 `Ctrl/Cmd+Alt+F`（全平台）及 MyGo 默认的 macOS `Option+Cmd+F` / `Cmd+Shift+H`。
- 查找栏出现在编辑器上部；查找输入框自动获得焦点并选中当前查询。
- 查找/替换只通过编辑器命令操作缓冲区；替换是撤销历史的一部分，不改源码之外的东西（渲染标记永远不会被写回）。

#### 查找栏控件

| 控件 | 说明 |
|---|---|
| 查询输入框 | 输入关键字/正则；旁边显示匹配计数或 `No results`；非法正则显示 `Invalid` 且输入框边框变危险色 |
| `Aa` 开关 | 区分大小写 |
| `ab` 开关 | 全词匹配 |
| `.*` 开关 | 正则表达式；替换文本支持 `$1`、`${name}` 展开 |
| `[ ]` 开关 | 仅在当前选区内查找 |
| `↑` / `↓` 按钮 | 上一个 / 下一个匹配（循环） |
| `⇄` 按钮 | 展开/收起替换行（只读编辑器不显示） |
| `✕` 按钮 | 关闭查找栏并把焦点还给编辑器 |
| 替换输入框 | 要替换成的文本 |
| `Replace` 按钮 | 替换当前选中的匹配并跳到下一个（一个撤销步骤） |
| `Replace All` 按钮 | 全部替换为**一步撤销** |

窄窗口时控件逐步折叠：宽度 < 520 DIP 时隐藏计数/开关，< 360 DIP 时只保留核心输入框、替换开关与关闭按钮；输入字段保留可操作。

#### 键盘操作

- 查询框聚焦时：
  - `Enter`：下一个匹配；
  - `Shift+Enter`：上一个匹配；
  - `Alt+Enter`：选中所有匹配（多光标）并关闭查找栏；
  - `Esc`：关闭查找栏并恢复编辑器焦点。
- 替换输入框聚焦时：
  - `Enter`：替换当前匹配并下一个；
  - `Ctrl/Cmd+Enter`：全部替换；
  - `Esc`：关闭。
- 查找栏打开时（或编辑器焦点下）：
  - macOS：`Cmd+G` 下一个，`Shift+Cmd+G` 上一个；
  - Linux/Windows：`F3` 下一个，`Shift+F3` 上一个。
- 其它：macOS `Cmd+E` / Linux Windows `Ctrl+E` 用当前选区作为查找内容；`Cmd+Alt+L` / `Ctrl+Alt+L` 在选区内查找。
- 查找面板打开时切换大纲不会破坏查找状态；但把大纲从显示切到隐藏会把键盘焦点还给编辑器（下一次按键编辑文档），这是已知焦点行为（ADR 0015）。

注意：查找/替换由 MyGo 编辑器实现，正则方言与匹配细节以其实现为准（`ui/editor/find.go`）；本应用只通过 `st.Run(editor.FindReplace)` 打开编辑器自带查找栏，未另写搜索逻辑。

### 12.2 转到行（Go to Line）

- 打开：`Ctrl+G`（两个平台都是 Ctrl+G；macOS 的 `Cmd+G` 留给查找下一个）。
- 输入格式：`行号` 或 `行号:列号`，也支持相对当前行的 `+N` / `-N`。
- 输入时编辑器会实时滚动预览目标位置；`Enter` 跳到该行/列；`Esc` 关闭并回到原位置。
- 行号从 1 开始计数（与状态栏一致）。

### 12.3 大纲侧栏（Outline）

- **开关**：
  - 侧栏是默认 220 DIP、右边界可拖动调宽（140–480 DIP，见 12.5）的面板，顶部用 MyGo `ui.Tabs` 提供 `Outline` 与 `Files` 两个标签（`RoleTabList`/`RoleTab`/`RoleTabPanel`；点击切换，聚焦后方向键/Home/End 移动选择）；大纲是其中的 `Outline` 标签（`ui.Sidebar` 树仍命名为 `Outline`）；
  - 状态栏最左侧只有一个 `Sidebar` 按钮（`RoleButton`，带底色/边框/悬停/选中态 chip 样式与按下态 `Checked`、`KeepFocus`；文件名位于最右端），点击显示/隐藏整个侧栏并保留当前标签；
  - 快捷键 `Ctrl+Shift+1`（macOS `Cmd+Ctrl+1`）或 `Ctrl/Cmd+Shift+L`（View > Toggle Outline）：当前显示 Outline 标签时隐藏侧栏，否则显示侧栏并切到 Outline；
  - 默认隐藏；可见性与当前标签持久化到 `settings.json` 的 `sidebarVisible` 与 `sidebarTab`（`outline`/`files`；旧字段 `outlineVisible`/`fileTreeVisible` 读取迁移并清除），启动挂载前应用；所选大纲行仍只属于当前会话，不持久化。
- **内容**：每个 ATX/Setext 标题一行（含引用/列表容器里的标题），按文档顺序列出；行首内边距按级别加深：`8 + (level-1)*12` DIP（1 级 8，6 级 68）；无障碍读取为平坦列表但保留 `Level` 1–6；文档没有标题时显示 `No headings`。
- 标签由解析结果构造：去掉 ATX 的 `#`/闭合 `#`、Setext 下划线、强调/粗体/删除线/行内代码分隔符、链接的括号与目标、HTML 标签/注释；图片用 alt 文本；实体用解码字符；空白折叠；空标题显示 `(empty heading)`。
- **交互**：
  - 鼠标点击标题行：滚动文档使该标题出现在顶部附近；高亮该行；不移动主编辑器光标/选区、不修改缓冲区；鼠标点击选中的行后把键盘焦点还给编辑器（可以继续输入）；
  - 键盘/辅助技术选择：焦点留在大纲（方向键、Home/End、首字母等在列表中浏览）；不会把焦点抢到编辑器；
  - 再次点击已选中且经过手动滚动的同一行：直接调用 `ScrollTo` 再次滚动（不依赖信号变化）；
  - 隐藏侧栏或切换到 Files 标签时清空大纲选中项；若焦点在侧栏，隐藏时回到编辑器；再次打开/切回大纲后点击同一标题仍是一次新选择并滚动；
  - 侧栏行按标题所在行号标识；结构性编辑（增删行）可能移动已选中的行号（限制）；
  - 大纲更新在同一帧由 `Apply` 的 `ensureParsed` 写入 `outline` 信号，因此输入标题时实时刷新。

### 12.4 工作区文件树（Files 标签）

- **开关**：状态栏单一 `Sidebar` 按钮（见 12.3）或点击侧栏顶部 `Files` 标签；快捷键 `Ctrl/Cmd+Shift+E`（View > Toggle Files）：当前显示 Files 标签时隐藏侧栏，否则显示侧栏并切到 Files。与 Outline 共用同一可调宽侧栏（默认 220 DIP）的标签（见 12.3/12.5）。
- **空状态/错误**：未选工作区时显示 `Open a folder to browse files`；工作区路径缺失/不是目录/读取失败时显示 `Folder not found`、`Not a folder`、`Could not open folder: <错误>` 或 `Could not read folder: <错误>`。侧栏内不再保留打开/新建/重命名/删除/刷新按钮。
- **标题与 Workspace 菜单**：顶部只显示工作区文件夹基名（无工作区时 `Files`）。原侧栏操作全部移到顶层 **Workspace** 菜单（位于 View 之后、Window 之前，均无快捷键）：`Open Folder…`、`New File…`、`New Folder…`、`Rename…`、`Move to…`、`Delete…`、`Refresh`。Open Folder… 打开标题为 `Open Folder` 的原生目录选择对话框，选中文件夹后加载并显示 Files 标签（取消不改状态/侧栏）；New File…/New Folder…/Rename…/Move to…/Delete…/Refresh 在有工作区时显示 Files 标签；缺少工作区或选中条目时保留原有状态栏提示（如 `Open a folder first`、`Select a file or folder to rename`）。Move to… 打开窗口内 `Move to Folder` 面板（见下）。
- **列表规则**（`internal/workspace`）：只列出非隐藏目录与 `.md`/`.markdown` 文件（大小写不敏感）；隐藏条目跳过；符号链接目录不递归；`.git` 与 `node_modules` 不展开（跳过噪声）；目录排在文件前，各自按名称大小写不敏感排序；递归深度上限 **32**（更深目录不加载子项，当前没有点击懒加载）。
- **自动刷新（工作区监听）**：workbench 在视图挂载且配置工作区时用 MyGo `WatchFiles` 递归监听工作区根（150 ms 防抖、最大延迟 500 ms、不支持系统监听时回退 2 s 轮询；忽略任意层隐藏项/.git、`node_modules` 子项与非 Markdown 文件，符号链接不跟随；`node_modules` 目录行本身仍被监听且名称大小写不敏感（与 `workspace.tree` 一致），因此新增/删除该行会刷新树，但不会监听/展开其子项）；工作区切换/清空、关窗或视图销毁时取消并等待监听 goroutine 退出，旧监听排队的事件按监听器指针/根路径丢弃，无 goroutine 泄漏。外部创建/重命名/删除/修改 Markdown 文件或目录后，每个标签的树通过 `RefreshWorkspaceTree` 重新读取：保留展开状态与仍存在的选中行（消失的选中清空）、展开当前绑定文档祖先并保留当前文档高亮，不切换标签/侧栏、不改状态栏或偏好、不改写文档缓冲区；文件型标签的冲突/重载仍完全由原有文件监听处理。监听失败（如 MyGo 条目上限 `ErrWatchLimit`）只记录日志，手动 `Refresh` 继续可用；监听运行中的 `Next` 错误在上下文未取消时记录日志并结束 goroutine，已结束的监听（`done` 关闭，如工作区根被外部删除）视为未运行，重建根后通过手动 Refresh（经树编辑同步）、同根偏好更新、新标签或重新挂载即可在同一根上重启监听。
- **打开/高亮**：单击文件行通过 workbench 打开（已打开则聚焦已有标签）；单击目录行切换展开/折叠；树（MyGo `ui.Tree`）支持箭头与键盘 Left/Right 展开/折叠，虚拟化，带 `RoleTree`/`RoleTreeItem` 与层级无障碍语义。当前绑定文档按规范化绝对路径高亮并自动展开祖先目录；为 Rename/Delete/移动选中其它行不会清除当前文档高亮。文件树从不触碰文档缓冲区、选区或撤销历史。
- **右键与键盘上下文菜单**：每行与 Files 面板/树背景都有 MyGo `ContextMenu`；右键行或聚焦树后按菜单键/`Shift+F10` 打开选中行菜单（背景菜单作用于当前选中项）。行菜单按适用性列出：文件行 `Open`、`Rename…`、`Delete…`、`Move to…`、`Copy Path`、`Reveal in File Manager`、`Refresh`；目录/根行增加 `New File…`/`New Folder…`（根行 `Rename…`/`Delete…`/`Move to…` 禁用并带 “workspace folder cannot be modified” 说明）；根/面板菜单末尾有 `Open Folder…`。菜单动作作用于被点击的行（即使选中的是别的行）；不可用动作带说明禁用：无工作区（“Open a folder first”）、无选中（“Select a file or folder”）、根行、宿主不支持回收站（Delete：“Move to Trash is unavailable”）、无剪贴板/文件管理器（Copy Path / Reveal in File Manager）。`Copy Path` 把规范化绝对路径写入剪贴板并显示 `Copied path`；`Reveal in File Manager` 调系统文件管理器选中并显示 `Revealed <名称>`（失败 `Reveal failed: <错误>`、无能力 `Reveal is unavailable` / `Copy path is unavailable`）。菜单从不修改文档源/选区/撤销。
- **New File / New Folder / Rename**：使用窗口内模态面板（`DialogBase` + `TextInput`，标题与主按钮同名）：`Enter` 提交，`Esc`/Cancel 取消；错误显示在面板内并写入状态栏。名称校验拒绝空名、`.`/`..`、包含 `/`、`\\` 或 NUL 的名称；目标已存在时不覆盖（重命名报 `destination already exists: <名称>`）。New File 无扩展名时自动补 `.md`，创建空文件后经 workspace host 打开。New Folder 创建目录。右键菜单的 New File…/New Folder… 直接以被点击的文件夹（或根）为目标，不受当前选中行影响；Workspace 菜单/标题按钮仍使用当前所选条目的目录（选中文件取父目录，未选则工作区根）。Rename 只在原目录内改名；对**文件**强制 Markdown 扩展名：无扩展名自动补 `.md`，其它扩展名被拒绝并显示 `Markdown file names must use .md or .markdown`（不移动文件、不触发回调、不改会话）；目录可任意名称。成功重命名会回调 workbench 重定向匹配旧文件/旧目录前缀的打开标签、迁移恢复副本、重启监听并更新会话与重开栈。所有操作经 `filepath.Rel` 包含性检查限制在工作区内，工作区根自身不能被重命名/移动/删除。
- **Move to… 与树内拖动移动**：把文件/文件夹行拖到另一个文件夹行或工作区根行（源行不可是根；指针移动超过 MyGo 4 DIP 阈值开始拖动，行副本跟随，目标文件夹行高亮；拖到普通文件行或树外不动作）。Workspace > Move to…、标题省略号菜单、行/背景上下文菜单提供键盘替代：窗口内 `Move to Folder` 面板含 `Folder` 字段（工作区相对路径，默认当前父目录或根 `.`），`Enter` 移动、`Esc` 取消；非法/越界/不存在目标保持面板打开并显示 `Move failed: <错误>` 内联与状态栏。两者共用 `workspace.MoveInto` 的单次受保护重命名：拒绝空路径、含 `..`、工作区根、越界源/目标、符号链接条目或目标文件夹（解析 `EvalSymlinks` 防经链接逃逸）、把文件夹移入自身/后代以及非 Markdown 文件；移动到当前目录为 no-op（状态 `Already in <文件夹名>`）。目标已有同名项时用 `UniquePath` 追加 ` 2`/` 3`… 而在移动前复查，不覆盖已有项。成功移动后更新选中行（含其后代）、展开新祖先、重载树、状态 `Moved to <相对路径>`，并通过 `onWorkspaceRename` 回调 workbench 把匹配旧路径的打开标签（含目录前缀）、恢复副本/keeper、文件监听、会话与重开栈重定向到新路径，同时通知其它标签刷新树；磁盘文件字节与文档缓冲区均不被改写。移动/重命名的 retarget 保留打开标签的 `Conflict`/`Deleted` 标记与移动前保存基线戳：若文件在移动前已被外部修改或删除，`Save` 仍会弹出 `File changed on disk` 的 Cancel/Overwrite 确认（Cancel 不写盘，Overwrite 才覆盖），被外部删除的文件仍保持删除提示；恢复副本迁移只有在新 key 写入成功后才移除旧 sidecar，写入失败会保留旧 sidecar 并记录日志。外部 OS 文件拖放（Markdown 打开标签、图片导入、拒绝提示）仍走原有窗口拖放路径。
- **Delete（移入系统回收站）**：原生确认对话框（标题 `Move <名称> to Trash?`，正文说明可从系统回收站恢复，按钮 `Cancel` / `Move to Trash`，Cancel 为默认/取消按钮，Move to Trash 为破坏性按钮）。确认后要求宿主实现 `WorkspaceTrasher`（桌面宿主调用 MyGo `Shell.TrashItem`）把条目移入系统回收站/废纸篓；不提供应用内回收站/撤销，恢复请使用系统回收站；宿主不支持回收站时返回 `move to trash is unavailable` 且不删除，回收站失败时条目留在原处并报告 `Delete failed: <错误>`，不会回退到 `os.RemoveAll`。工作区根、越界路径先被拒绝；符号链接条目通过 `Lstat` 拒绝；取消则不动。成功后清除落在被删路径内的选中行、刷新树并显示 `Moved to Trash: <名称>`；绑定文档的状态仍由文件型标签监听按删除规则标记。
- **Refresh**：Workspace > Refresh 会重新读取工作区（有工作区时显示 Files 标签）并报告错误；成功状态 `Refreshed <文件夹名>`。手动 Refresh 始终可用（包括监听失败/超大目录回退）。打开工作区成功 `Opened <文件夹名>`；选取失败 `Open folder failed: <错误>`；宿主缺失 `Open folder is unavailable` / `Opening files is unavailable`；越界打开 `Refusing to open a file outside the workspace`；打开文件状态 `Opening <文件名>`。其它消息见 16.1。
- **限制**：单行操作，不支持多选/批量移动或删除；无应用内回收站/文件系统撤销（恢复依赖系统回收站），无应用内 Trash 面板；移动只允许 Markdown 文件与文件夹并保留名称（文件扩展名规则仍在 Rename；同名冲突生成 ` 2`… 而不覆盖；不跨文件系统复制）；符号链接、根、越界与自身/后代移动被拒绝；树内拖动仅指针拖动（无自定义拖影/落点动画，只有目标行高亮）；监听仅覆盖当前工作区且在视图挂载期间运行，工作区根被删除后需手动恢复，超大目录/系统监听不支持时可能回退轮询或仅手动 Refresh，监听不重载/修改文档缓冲区；右键菜单、原生菜单、系统回收站、文件管理器与剪贴板行为仍需真实窗口手测。

### 12.5 视图偏好、缩放、全屏与 settings.json

- **菜单**（`menu.go` 的自定义原生菜单）：
  - **File**：除文档工作流项外，`Print (PDF Preview)…`（`CmdOrCtrl+Shift+P`）生成临时 A4 PDF 后用系统 PDF 查看器打开打印（不是原生打印对话框，见 15.9 与 ADR 0051），`Settings…`（`CmdOrCtrl+,`）打开原生模态设置对话框（见下）。
  - **View**：`Next Tab`（`Ctrl+Tab`）、`Previous Tab`（`Ctrl+Shift+Tab`）、`Move Tab Left` / `Move Tab Right`（无快捷键）、分隔线后 `Focus Mode`（勾选项，`F8`）、`Typewriter Mode`（勾选项，`F9`）、`Toggle Sidebar`（无快捷键，切换当前标签的侧栏显示）、`Toggle Outline`（`CmdOrCtrl+Shift+L`）、`Toggle Files`（`CmdOrCtrl+Shift+E`）、`Zoom In`（`CmdOrCtrl+Shift+=`）、`Zoom Out`（`CmdOrCtrl+Shift+-`）、`Actual Size`（`CmdOrCtrl+Shift+0`）、分隔线后 `Toggle Full Screen`（MyGo `RoleToggleFullScreen`；Linux/Windows `F11`，macOS `Ctrl+Cmd+F`）、再分隔线后 `Open Log Folder` 与 `Copy Diagnostics`（均无快捷键；本地诊断日志见 16.3）。
  - **Workspace**：`Open Folder…`、`New File…`、`New Folder…`、`Rename…`、`Move to…`、`Delete…`、`Refresh`（均无快捷键，带分隔线；经窗口注册表在 UI 线程调用 shell 动作；Delete… 确认后移入系统回收站）。
  - 侧栏/大纲/文件树与缩放快捷键同时注册为 `ui.Shortcut` 并在 `handleShortcutKey` 处理，保证未绑定/独立窗口同样可用；均为 Shift 组合，不与 `Cmd/Ctrl+0`（段落）、`Cmd/Ctrl+=`/`-`（标题级别）或 `Ctrl+Shift+1`/macOS `Cmd+Ctrl+1`（Outline）冲突。
- **缩放**：`ui.Context.SetZoom` / `Zoom` 作用于窗口内容（矢量布局缩放，不是位图缩放）。`Zoom In`/`Zoom Out` 在档位 **0.5、0.67、0.75、0.8、0.9、1、1.1、1.25、1.5、1.75、2、2.5、3** 间步进；`Actual Size` 回到 1；范围夹在 **0.5–3**；当前缩放持久化并在窗口挂载前应用。
- **Focus Mode（`F8` / View > Focus Mode）**：默认关闭。View 菜单项为勾选项；键盘快捷键与菜单切换都写入 `focusMode` 并广播到其它标签。只有当前选区/光标所在（或触及）的 Markdown 叶块（段落、标题、引用、列表项、围栏代码、表格、数学/HTML 块等）、链接引用定义行（`Definition` 节点，含多行 title/destination 续行与仅含定义的文档）、告警标记行（`Quote.Alert` 的 `AlertStart..AlertEnd`）以及脚注定义标记行（`FootnoteDefinition` 的 `MarkerStart..MarkerEnd`，含 marker-only 定义与同行定义）扩展到整行后保持正常对比度，其余**编辑器文本**通过 MyGo `SemanticTokens` 叠加复用 `TokenDeleted` 槽的弱化 token（专用 Focus 主题中为 `Palette.Text` 的 38% 不透明度，随明暗主题解析）。光标在空行时取最近候选（候选在选择前按源行位置排序，距离相同取源位置较早者）；多光标保留每个选区触及的块；跨块选区保留所有触及块。Source Code Mode 下同样生效（只输出活动块补集的弱化 token）。不改源码、选区、版本、撤销/复制/查找/IME；活动块内链接保持链接蓝色，块外链接语义色被弱化 token 取代。**限制**：只改变编辑器字形颜色——表格与原生 HTML 块由 `editor.Blocks` 控件绘制，和图片、Mermaid/数学块、任务复选框等嵌入控件一样不弱化、保持完整对比度；活动块内 fenced diff 代码的删除行与弱化 token 共用 `TokenDeleted` 槽而显得弱化；固定 38% 透明度，无句子级聚焦、无主题/强度设置。Markdown 扩展节点（脚注定义内正文段落与标记行、提示块正文与标记行、`[TOC]` 与 front matter 卡片叶块）经新版真叶块、容器标记行候选与整行扩展按当前选区保持活动（不会让所有告警/脚注定义永久保持正常对比度）。
- **Typewriter Mode（`F9` / View > Typewriter Mode）**：默认关闭，路由/持久化同上（`typewriter`）。挂载后两个 effect 分别跟踪源码版本/选区/唤醒信号（移动、输入、粘贴、撤销/重做、IME 提交以及守卫解除后通过共享 `motionScroll` 动画居中）与编辑器布局尺寸（resize 立即居中并取消旧动画）；减少动态效果时直接跳到居中位置。活动表格单元格、表格网格选区、IME 组合中、Mermaid 全屏/图片查看器/设置/窗口提示弹窗或 Quick Open 打开时不移动视口；**结束单元格（`endCell`）、清除表格网格选区、关闭这些弹窗/Quick Open/设置后通过唤醒信号在下一帧立即恢复居中**，不需要下一次输入或选区变化。关闭模式会停止当前居中动画并恢复 MyGo 普通的最小揭示滚动。不改源码、选区或撤销历史。**限制**：居中受滚动边界夹取（文档首尾可能无法居中）；空格/指针拖动滚动不会强制回中；活动表格单元格/网格选区结束后自动恢复。实现见 ADR 0051。
- **持久化文件**：`settings.json` 位于 MyGo 用户数据目录（`mygo.App.Path(mygo.PathUserData)/settings.json`）。字段：
  - `workspace`：文件树工作区绝对路径（空为未选择）；
  - `sidebarVisible`：侧栏是否显示；
  - `sidebarTab`：当前侧栏标签（`outline` 默认 / `files`）；
  - `sidebarWidth`：侧栏宽度（DIP，140–480，默认 220；0/NaN/Inf 归一为默认，负值夹到 140；拖动手柄仅在松开且宽度改变时保存）；
  - 旧字段 `outlineVisible`、`fileTreeVisible` 仅在加载时兼容读取：未指定 `sidebarTab` 且任一为 true 时设置 `sidebarVisible=true` 并迁移到对应标签（两者同时为 true 时 files 优先，否则 outline），随后清除旧字段且不再写入；
  - `zoom`：窗口内容缩放，默认 1，夹在 0.5–3；
  - `fontSize`：正文字号（DIP，默认 16，允许 10–32；缺失/NaN/0 回退 16，越界夹取）；Settings 对话框实时应用并持久化，并驱动标题、表格、公式、HTML/CSS、图片几何与脚本缩放；
  - `theme`：外观（`system` 默认 / `light` / `dark` / `github-light` / `github-dark` / `one-dark` / `dracula` / `nord` / `solarized-light` / `solarized-dark` / `monokai` / `tokyo-night` / `catppuccin-mocha`；空白/未知值规范化为 `system`，大小写/首尾空白被裁剪并小写化，如 `"  ONE-DARK "` → `one-dark`；旧文件无此字段按 `system` 加载，ADR 0054）；System/Light/Dark 由 MyGo `Context.SetTheme`/`SetThemes` 驱动，命名主题设置固定 `ui.Theme` 并同步刷新编辑器主题、Markdown 语义色、表格链接色与图表/公式配色；
  - `typewriter`：Typewriter Mode 开关（bool，默认 false，省略不写）；旧文件缺省为 false；
  - `focusMode`：Focus Mode 开关（bool，默认 false，省略不写）；旧文件缺省为 false；
  - `language`：界面语言（`system` 默认 / `en` / `zh-Hans`；空/未知/auto 归一为 `system`，`en_US`/`zh_CN`/`zh-Hant`/中文别名等归一为对应受支持语言，ADR 0052）；`system` 在生产窗口跟随 MyGo `PreferredLanguages`（测试默认 English），非支持语言回退 English。
- **保存/加载行为**：启动时先读取设置再创建 workbench 与主窗口，使窗口挂载前应用工作区/侧栏/缩放/字号/主题。缺失文件按默认值处理；JSON 损坏或不可读时记录 `paper: settings: ... (using defaults)` 日志并回退默认值，应用仍能启动。保存使用同目录临时文件 + `fsync` + `rename` 原子替换，文件权限 `0600`、目录 `0700`；保存失败保留旧文件并清理临时文件。侧栏/侧栏宽度/缩放/工作区/字号/主题/语言/Focus Mode/Typewriter Mode 变化通过 `OnPreferencesChanged` 或 Settings 对话框回调立即保存，并同步到所有标签（侧栏拖动仅在松开时触发一次回调）；应用偏好时用静默 `SetPreferences` 避免回环。
- **Settings 对话框**（`shell.Window` 的 `ui.Dialog`，ADR 0048）：菜单 `File > Settings…` 或 `Cmd/Ctrl+,`（`handleShortcutKey` 与窗口 `ui.Shortcut` 双路径）打开；控件加载当前值，不因打开而写盘。Appearance 为 MyGo `ui.SelectNamed`（`theme.All()` 顺序：System、Light、Dark、GitHub Light、GitHub Dark、One Dark、Dracula、Nord、Solarized Light、Solarized Dark、Monokai、Tokyo Night、Catppuccin Mocha），Body font size 与 Zoom 为带唯一名称步进按钮的文本输入（非法/越界显示错误并把控件标为 invalid，保留最后有效值），Sidebar 为 `ui.Switch`，Workspace/Session 为只读摘要，Language 为 `ui.SelectNamed`（`system`/`en`/`zh-Hans`，标签 跟随系统/English/简体中文，位于 Session 之后，ADR 0052）；表单在可滚动区域中、标题与 Close 页脚固定，字段标签位于控件上方（堆叠布局），2×/3× 缩放与 500×450 窗口仍可用；控件具备可见标签与无障碍名称。Tab 在对话框内循环，Esc、点击背景或 Close 关闭并恢复编辑器焦点。打开前先 flush 并结束活动表格单元格；字体/主题重建在单元格激活期间跳过块重建，活动单元格视图仅在首次绘制时聚焦。语言切换时 Settings 表单通过 `DynamicOn(langRev)` 重建并重新聚焦 Language 选择器，窗口/Quick Open 同步重标；对话框修改只更新偏好与派生 UI，绝不修改任何文档缓冲区、选区或撤销历史，也不触发恢复副本写入。
- 内置 10 套常见编码主题预设（ADR 0054），但没有用户自定义主题色板/导入主题、字体族或快捷键编辑器；System/Light/Dark 保持 MyGo 默认主题与系统跟随，命名主题为固定离线调色板（GitHub/One Dark/Dracula/Nord/Solarized/Monokai/Tokyo Night/Catppuccin Mocha 的整理近似）。

### 12.6 链接导航与锚点

- 悬停链接：状态栏显示目标地址；按住 `Ctrl/Cmd` 悬停高亮链接范围并显示手型指针（Markdown 链接、CJK 链接与成对隐藏的原始 HTML `<a href>` 都可悬停/高亮，原始 HTML 的 `href` 实体解码；手型按 MyGo 链接词判定，标签内空格/标点保持 I-beam）；链接标签文字以链接蓝色显示（见 6.3/6.4）。
- `Ctrl/Cmd+单击` 或 `F12`：打开光标/指针处的链接（http/https/mailto 交给系统；`#fragment` 滚动到匹配标题；本地路径相对文档目录解析：`.md`/`.markdown` 打开或聚焦标签并跳到 fragment，存在目录/其他文件交给系统 `OpenPath`，缺失或 opener 失败显示 `Open failed: ...`；`//host` 与未知 scheme 不动作）。原始 HTML `<a href="#…">` 跳转、`<a href="https://…">` 外链和本地相对路径与 Markdown 链接一致。
- 锚点匹配按 GitHub 风格 slug：小写、空格转 `-`、保留/百分号编码 CJK 等、重名追加唯一后缀；与大纲标签共享标题文本派生。编辑器的 `Doc.AnchorLine` 与 PDF 书签/内部跳转共用 `markdown.AnchorIndex`，两边对同一 `#fragment` 命名同一标题。
- 大纲侧栏仍只列出解析器的 Markdown 标题（ATX/Setext，含引用/列表内标题）；原始 HTML 块里的 `<h1>`–`<h6>` 与 PDF 书签一样不作为大纲项。

---

## 13. 剪贴板与复制语义

应用区分两条复制路径（ADR 0007）：

| 操作 | 路径 | 结果 |
|---|---|---|
| `Ctrl/Cmd+C` | 渲染复制（过滤） | 选区中**完整包含**的结构的标记被替换/移除，贴近预览文本；存在多单元格表格选区时改为复制选区 TSV |
| `Ctrl/Cmd+Shift+C` | 源码复制（不过滤） | 复制选区的 Markdown 源文本（使用 LF 缓冲区快照） |
| 菜单 `Copy` | 与 `Ctrl/Cmd+C` 相同的过滤路径 | 同上（`InputCommand` 的 `copy` 分支） |
| `Ctrl/Cmd+X` / 菜单 `Cut` | 编辑器默认剪切 | 复制源文本并删除选区（不经过渲染过滤） |
| `Ctrl/Cmd+V` / `Paste` | 编辑器粘贴（文本或 PNG 图片优先） | 当前无活动单元格/有效表格选区且剪贴板提供 PNG 时，优先按图片粘贴（9.4）；否则插入剪贴板文本；活动单元格见 7.3；多单元格/键盘网格选区从左上角粘贴 TSV 并可按需扩行列（7.7/7.8） |

### 13.1 渲染复制的具体规则（`editing.RenderedText`）

- 仅当节点完整位于选区范围内（`n.Start >= start && n.End <= end`）且某个 `Marker` 也完整位于选区内时，才处理该 marker；选区切穿结构或其标记时保持原样（部分选区仍复制为源）。
- 替换文本（`renderedFill`）：
  - 无序列表 marker（`Bullet`）→ `• `（带尾随空格）
  - 任务 marker（`Task`）→ `☑ `（已勾选）或 `☐ `（未勾选）
  - 引用 marker（`Quote`）→ `│ `
  - HTML 实体（`Entity`）→ 解码后的字符（`n.Text`）
  - 整张表格（`TableBlock`）→ **TSV**：每行一行，单元格用制表符分隔，行间用表格自己的首个行尾（CRLF/CR/LF），表格最后一个行尾若存在则保留；首行是表头；每个单元格取源文本（不解析转义/不展开格式）；空表/解析未记录表格回退为空
  - 其它 marker：替换为空字符串（去掉分隔符/括号/目标/围栏等）。
- **Mermaid 块**：整体跳过过滤（不处理其内部 marker）；复制渲染文本时保留完整围栏源码（包括其行上的引用/列表容器前缀），保证粘贴到支持 Mermaid 的编辑器仍是图。
- **带前缀的块注释**：若注释块位于列表/引用前缀之后，填充文本为 `\n`，避免前缀与下一行粘连成一行。
- **块级公式/图片/raw HTML 等**：节点没有复制过滤 marker 或未在 `renderedFill` 中定义填充，因此渲染复制仍包含其 Markdown 源语法（例如 `$x$`、`![alt](src)`）；这与表格/列表/引用/实体的替换不同。
- `Mermaid` 是唯一明确保留围栏源的特殊块。
- 应用执行复制后状态栏显示 `Copied`；空选区时应用不拦截（返回 false 交回编辑器默认复制行为）。
- **行尾限制**：复制文本来自 `Document.Src()` 的 LF 规范化快照，因此 CRLF/CR 文件的任何复制（包括 `Ctrl/Cmd+Shift+C`）换行都会变成 `\n`；只有保存到文件时才逐行保留原行尾。LF 文件则与源字节一致。
- 复制永远不改文档；`Modified` 状态不变。

### 13.2 表格单元格与选区剪贴板

- 活动单元格内 `Ctrl/Cmd+C`/菜单 Copy：有选区复制选中局部文本，无选区复制整个单元格当前文本。
- 活动单元格内 `Ctrl/Cmd+X`：仅当单元格内有非空选区时复制并删除；无选区不做。
- 活动单元格内 `Ctrl/Cmd+V`/菜单 Paste：剪贴板文本插入单元格；`\r\n`/`\r` 先转为 `\n`；写回源时换行成为 `<br>`，`|` 转义为 `\|`。（多行 TSV 粘贴进单格会按普通文本留在该格，不自动分格。）
- **多单元格选区**（无活动单元格）：`Ctrl/Cmd+C`/`Ctrl/Cmd+X`/右键 `Copy`/`Cut` 复制选区矩形为 TSV（源拼写；行间 `\n` 来自 LF 快照）；`Ctrl/Cmd+V`/`Ctrl/Cmd+Shift+V`/右键 `Paste` 从选区左上角粘贴：ragged 网格缺失项保持源单元格不变、显式空字段清空、短行缺失源单元格按目标列物化、仅恰好 1×1 才填满选区、较大网格自动追加行列并保留未触及拼写、空/仅换行剪贴板为 no-op，一步撤销（详情见 7.7）。平台 `copy`/`cut`/`delete`/`paste` 与 Delete/Backspace 同样路由到有效表格选区，不落回主编辑器；失效选区会先被丢弃并落回普通文档编辑器。无 UI 上下文时粘贴显示 `Paste failed: clipboard unavailable`、复制/剪切显示 `Copy failed: clipboard unavailable`，不 panic、不改源码/选区（剪切复制失败保持选区与源码并消费选区命令）；空/仅换行剪贴板粘贴为 no-op 并保持选区不变。Source Code Mode 下表格选区失效，复制/剪切/粘贴/删除走可见源码编辑器路径（复制原文、不做 RenderedText 过滤或 TSV 表格复制）。
- `Ctrl/Cmd+Shift+C`（源码复制）同样复制表格选区为 TSV；主编辑器空选区不拦截。
- 表格选区版本失效、表无效、全空或缺失源单元格时，直接调用清空/剪切仍会消费并清除选区但不编辑源码；正常清空/剪切一步撤销。输入路由与 `Apply` 会先丢弃失效选区，使后续 Cmd/Ctrl+X/V/C、Backspace/Delete、Paste Plain 与平台 copy/cut/delete/paste 落回文档编辑器。清空/粘贴/移动/插入列走 raw 槽位并 finalize（补齐必需外管或反斜杠安全空格）；被修复的行不保证反向逐字节还原。不触碰主编辑器选区；不会把表格搞坏。

### 13.3 复制/粘贴相关已知行为

- 整表渲染复制生成 TSV；多单元格选区也支持 TSV 复制/剪切/粘贴，单元格按解析器去空白源文本处理（制表符分隔、行间换行），不展开行内格式；粘贴按 ragged 语义区分“未提供”与显式空字段，空剪贴板/仅换行为 no-op 并保留选区，单个空值无法仅靠剪贴板文本表达（用 Delete/Cut 清空）；无 UI 上下文时 copy/cut/paste 分别显示 `Copy failed: clipboard unavailable` / `Paste failed: clipboard unavailable` 且保持状态；失效选区落回文档编辑器；raw 收尾安全修复可能为紧凑/无外管/反斜杠紧邻管道补齐必需外管或安全空格（结构/值保留，不保证字节反向还原）。
- 剪贴板图片粘贴：编辑器上下文可把 PNG 粘贴为 Markdown 图片（同时有 PNG/文本时优先 PNG，见 9.4）；活动单元格/表格网格选区保持自己的文本/TSV 粘贴，不从 HTML/URL 提取或下载图片；没有剪贴板链接自动转 Markdown 的功能（由编辑器普通粘贴决定）。
- 表格单元格里复制出来的文本是单元格局部文本（`<br>` 源拼写保持为源文本，不转回换行），粘贴时按普通文本进入目标；多单元格选区粘贴时 `<br>` 文本原样写回并在显示时还原为换行。

---

## 14. 右键菜单、工具栏与快捷键总表

### 14.1 编辑器右键菜单

右键发生在**活动表格单元格内部**时，显示单元格菜单：

1. `Cut`（`Ctrl/Cmd+X`，无选区禁用）
2. `Copy`（`Ctrl/Cmd+C`）
3. `Paste`（`Ctrl/Cmd+V`）
4. 分隔线
5. `Select All`（`Ctrl/Cmd+A`）
6. 分隔线
7. 表格菜单（见 7.4：插入/删除行列、Move、Alignment、Delete table）

存在有效多单元格选区（版本匹配、表有效且无活动单元格）时（无论右键位于选区内还是同表未选中单元格），菜单顶部为作用于选区的 `Cut` / `Copy` / `Paste`；悬停在单元格上时其后恰好追加一个分隔符 + 表格菜单，无悬停时没有尾随分隔符（7.4、7.7）。

右键在**其它编辑器位置**时（包括 Source Code Mode，此时表格选区失效、菜单作用于源码文档），显示文档菜单：

1. `Go to Definition`（`F12`；本应用中打开光标处链接）
2. 分隔线
3. `Cut`（`Ctrl/Cmd+X`）、`Copy`（`Ctrl/Cmd+C`）、`Paste`（`Ctrl/Cmd+V`）
4. 分隔线
5. `Select All`（`Ctrl/Cmd+A`）
6. `Toggle Comment`（`Ctrl/Cmd+/`）
7. `Selection` 子菜单：`Select Next Occurrence`（`Ctrl/Cmd+D`）、`Select All Occurrences`（`Ctrl/Cmd+Shift+L`）、`Expand Selection`、`Split Into Lines`（无选区禁用）
8. `Transform` 子菜单：`Uppercase`、`Lowercase`、`Title Case`、`Snake Case`、`Kebab Case`、`Camel Case`、`Pascal Case`；分隔线；`Sort Lines`、`Reverse Lines`、`Unique Lines`、`Join Lines`、`Trim Trailing Whitespace`
9. `Folding` 子菜单：`Fold`、`Unfold`、`Fold All`、`Unfold All`
10. 若指针正悬停在某个已渲染表格单元格上：额外附加分隔线 + 该单元格的表格菜单（即使没有进入单元格）。

在活动单元格外部右键：先用文档焦点结束当前单元格，再打开文档菜单；如果右键落在另一个表格单元格上，保留该单元格的表格菜单目标（7.4）。

### 14.2 表格工具与控件清单

| 控件 | 位置/标签 |
|---|---|
| `+ Row`（`Add row`） | 表格工具栏 |
| `+ Column`（`Add column`） | 表格工具栏 |
| `Delete row` | 表格工具栏（需活动数据行） |
| `Delete column` | 表格工具栏（需活动单元格、列数>1） |
| `Expand` / `Collapse`（`Expand table` / `Collapse table`） | 表格工具栏（总是可用；右键菜单同名项） |
| `Move row N` | 数据行左侧装订槽，`RoleButton`，tooltip `Drag to move row N` |
| `Move column N` | 表头单元格左侧，`RoleButton`，tooltip `Drag to move column N` |
| `Resize column N` | 表头单元格右边缘，`RoleButton`，tooltip `Drag to resize column N` |

### 14.3 快捷键总表

下表列出**本应用已实现并可用**的键位；`ui.Cmd` 在 macOS 指 Command，在 Linux/Windows 指 Ctrl。平台专有键位按 macOS 与 Linux/Windows 分列。

#### 已实现（应用 / MyGo 键位）

| 类别 | 操作 | macOS | Linux / Windows |
|---|---|---|---|
| 文件 | 新建文档（当前窗口 Untitled 标签） | `Cmd+N` | `Ctrl+N` |
| 文件 | 打开…（原生对话框，可多选 `.md/.markdown`） | `Cmd+O` | `Ctrl+O` |
| 文件 | 打开最近（File > Open Recent） | 菜单 | 菜单 |
| 文件 | Quick Open…（过滤打开标签与工作区文件） | `Cmd+P` | `Ctrl+P` |
| 文件 | Reopen Closed Tab（重开最近关闭的文件型标签） | `Cmd+Shift+T` | `Ctrl+Shift+T` |
| 文件 | 保存 | `Cmd+S` | `Ctrl+S` |
| 文件 | 另存为… | `Cmd+Shift+S` | `Ctrl+Shift+S` |
| 文件 | Duplicate / Rename… / Move To… | 未实现（无菜单项） | 未实现（无菜单项） |
| 文件 | Revert | File > Revert（菜单） | File > Revert（菜单） |
| 文件 | 关闭标签（最后一个标签关闭窗口） | `Cmd+W` | `Ctrl+W` |
| 文件 | 退出 | `Cmd+Q` | Linux `Ctrl+Q`；Windows 菜单 Exit |
| 文件 | File > Export to HTML… | 菜单（无快捷键） | 菜单（无快捷键） |
| 文件 | File > Export to PDF… | 菜单（无快捷键） | 菜单（无快捷键） |
| 文件 | File > Print (PDF Preview)…（后台生成临时 A4 PDF 并用系统 PDF 查看器打开打印；不是原生打印对话框） | `Cmd+Shift+P` | `Ctrl+Shift+P` |
| 文件 | Workspace > Open Folder… / New File… / New Folder… / Rename… / Move to… / Delete… / Refresh | 菜单（无快捷键） | 菜单（无快捷键） |
| 文件 | 关闭/退出保存提示 | Paper workbench：对每个已编辑标签弹保存/放弃/取消；仅显式 Save 写盘 | 同 |
| 格式 | 粗体 Strong | `Cmd+B` | `Ctrl+B` |
| 格式 | 斜体 Emphasis | `Cmd+I` | `Ctrl+I` |
| 格式 | 下划线 Underline（`<u>…</u>`） | `Cmd+U` | `Ctrl+U` |
| 格式 | 行内代码 Code | ``Cmd+Shift+` `` | ``Ctrl+Shift+` `` |
| 格式 | 删除线 Strike | ``Ctrl+Shift+` `` | `Alt+Shift+5` |
| 格式 | 链接 Hyperlink | `Cmd+K` | `Ctrl+K` |
| 格式 | 图片 Image（原生选择器） | `Cmd+Ctrl+I` | `Ctrl+Shift+I` |
| 格式 | 清除格式 Clear Format | `Cmd+\\` | `Ctrl+\\` |
| 段落 | 标题 1–6 / 段落 | `Cmd+1…6` / `Cmd+0` | `Ctrl+1…6` / `Ctrl+0` |
| 段落 | 提升 / 降低标题级别 | `Cmd+=` / `Cmd+-` | `Ctrl+=` / `Ctrl+-` |
| 段落 | 表格 | `Cmd+Alt+T` | `Ctrl+T` |
| 段落 | 代码围栏 | `Cmd+Alt+C` | `Ctrl+Shift+K` |
| 段落 | 数学块 | `Cmd+Alt+B` | `Ctrl+Shift+M` |
| 段落 | 引用 Quote | `Cmd+Alt+Q` | `Ctrl+Shift+Q` |
| 段落 | 有序列表 | `Cmd+Alt+O` | `Ctrl+Shift+[` |
| 段落 | 无序列表 | `Cmd+Alt+U` | `Ctrl+Shift+]` |
| 段落 | 缩进 / 反缩进 | `Cmd+[` / `Cmd+]`，或列表行 `Tab` / `Shift+Tab` | `Ctrl+[` / `Ctrl+]`，或列表行 `Tab` / `Shift+Tab` |
| 编辑 | 新段落（自动续列表/引用） | `Enter` | `Enter` |
| 编辑 | 新行（文档硬换行 `\`+LF；单元格 `<br>`） | `Shift+Enter` | `Shift+Enter` |
| 编辑 | 剪切 / 复制 / 粘贴 | `Cmd+X/C/V` | `Ctrl+X/C/V` |
| 编辑 | 复制为 Markdown / 复制源码 | `Cmd+Shift+C`（另 `Cmd+C` 复制渲染文本） | `Ctrl+Shift+C`（另 `Ctrl+C` 复制渲染文本） |
| 编辑 | 粘贴为纯文本 | `Cmd+Shift+V` | `Ctrl+Shift+V` |
| 编辑 | 全选（表格网格选区存在时只选整表） | `Cmd+A` | `Ctrl+A` |
| 编辑 | 选择行/句（MyGo SelectLine） | `Cmd+L` | `Ctrl+L` |
| 编辑 | 删除行（表格活动单元格） | `Cmd+Shift+Backspace` | `Ctrl+Shift+Backspace` |
| 编辑 | 选择样式作用域 / 单元格 | `Cmd+E` | `Ctrl+E` |
| 编辑 | 选择词 Select Word | `Cmd+D` | `Ctrl+D` |
| 编辑 | 删除词 Delete Word | `Cmd+Shift+D` | `Ctrl+Shift+D` |
| 编辑 | 跳到文首 / 文末 | `Cmd+↑/↓` 或 `Cmd+Home/End` | `Ctrl+Home/End` |
| 编辑 | 跳转到选区（居中光标行） | `Cmd+J` | `Ctrl+J` |
| 编辑 | 查找 | `Cmd+F` | `Ctrl+F` |
| 编辑 | 查找下一个 / 上一个 | `Cmd+G` / `Cmd+Shift+G`（查找框内 `Enter` / `Shift+Enter`） | `F3` / `Shift+F3`（查找框内 `Enter` / `Shift+Enter`） |
| 编辑 | 替换 | `Cmd+H`（另 `Cmd+Alt+F` / `Option+Cmd+F` / `Cmd+Shift+H`） | `Ctrl+H`（另 `Ctrl+Alt+F`） |
| 视图 | Next Tab / Previous Tab（首尾循环） | `Ctrl+Tab` / `Ctrl+Shift+Tab` | `Ctrl+Tab` / `Ctrl+Shift+Tab` |
| 视图 | Move Tab Left / Move Tab Right（拖动重排的键盘替代） | 菜单（无快捷键） | 菜单（无快捷键） |
| 视图 | Focus Mode（勾选项） | `F8` | `F8` |
| 视图 | Typewriter Mode（勾选项） | `F9` | `F9` |
| 视图 | Toggle Sidebar（侧栏开关，保留当前标签） | 菜单 / 状态栏 `Sidebar` 按钮 | 同 |
| 视图 | Toggle Outline（Outline 标签；已显示则隐藏侧栏） | `Cmd+Shift+L` / `Cmd+Ctrl+1` | `Ctrl+Shift+L` / `Ctrl+Shift+1` |
| 视图 | Toggle Files（Files 标签；已显示则隐藏侧栏） | `Cmd+Shift+E` | `Ctrl+Shift+E` |
| 视图 | Zoom In / Zoom Out / Actual Size | `Cmd+Shift+=` / `Cmd+Shift+-` / `Cmd+Shift+0` | `Ctrl+Shift+=` / `Ctrl+Shift+-` / `Ctrl+Shift+0` |
| 视图 | Toggle Full Screen（原生全屏） | `Ctrl+Cmd+F` | `F11` |
| 视图 | Source Code Mode | `Cmd+/` | `Ctrl+/` |
| 应用 | 块内拆分（段落/标题/列表/引用/围栏） | `Cmd+Enter` | `Ctrl+Enter` |
| 应用 | 打开链接 / 定义 | `Cmd+单击` 或 `F12` | `Ctrl+单击` 或 `F12` |

表格活动单元格模式下的覆盖键位：`Tab`/`Shift+Tab` 切格、`Enter` 下一行、`Ctrl/Cmd+Enter` 加行、`Shift+Enter` 单元格换行（写回 `<br>`）、`Ctrl/Cmd+Shift+Backspace` 删行、`Ctrl/Cmd+B/I/U`/行内代码/删除线/链接/清除格式作用于单元格缓冲区、`Ctrl/Cmd+Z/Shift+Z` 缓冲区撤销/重做、`Esc` 退出单元格并留下单格网格选区；块级快捷键在单元格激活时忽略。详见 7.3。

**表格键盘网格选区**（无活动单元格、有有效网格选区时）：方向键移动、`Shift+方向键` 扩展、`Tab`/`Shift+Tab` 行内有界移列、`Home`/`End` 首末列（Shift 扩展）、`Ctrl/Cmd+A` 选整表、`Enter` 打开焦点单元格、`Esc` 清除、`Backspace/Delete` 清空、`Ctrl/Cmd+C/X/V` 走 TSV 复制/剪切/粘贴；详见 7.8。

MyGo 编辑器继承且不冲突的默认键位（未列出者仍可在上下文菜单查看）：撤销/重做、剪切/复制/粘贴、按词移动/选择、行首/行尾、上/下翻页、复制/移动当前行（`Alt+↑/↓`、`Alt+Shift+↑/↓`）、多光标 `Ctrl/Cmd+Alt+↑/↓`、折叠/展开等；没有用户可编辑的快捷键配置界面。`Toggle Comment` 仍在编辑器右键菜单中，但不再占用 `Ctrl/Cmd+/`（已改为 Source Code Mode）。

#### 未实现的其他编辑器功能与快捷键（本应用无对应功能）

- **File**：Quick Open（`Ctrl/Cmd+P`）以 Paper 的 `File > Quick Open…` 实现（过滤打开标签与最多 200 个工作区 Markdown 文件）；Reopen Closed Tab（`Ctrl/Cmd+Shift+T`）已实现（20 条会话内栈，仅文件型标签）；Preference 以 `File > Settings…`（`Cmd/Ctrl+,`）实现（ADR 0048）；Print 以 `File > Print (PDF Preview)…`（`CmdOrCtrl+Shift+P`）回退实现——后台生成临时 A4 PDF 后用系统查看器打开打印，不是 OS 原生打印对话框（见 15.9 与 ADR 0051）；没有单独的 New Window；`New`（`Ctrl/Cmd+N`）在单窗口内创建新的 Untitled 标签；`Open…`、`Open Recent`、`Save`、`Save As…`、`Revert`、`Close Tab`（`Ctrl/Cmd+W`）、`Quit` 与 HTML/PDF 导出由 Paper 自定义 File 菜单提供。
- **View**：Switch Between Opened Documents 由 Paper 的 `Ctrl+Tab` / `Ctrl+Shift+Tab`（以及 View > Next Tab / Previous Tab、Move Tab Left/Right）实现；Focus Mode（`F8`）与 Typewriter Mode（`F9`）已实现（见 12.5 与 ADR 0051）；Articles 面板（`Ctrl+Shift+2` / macOS `Cmd+Ctrl+2`）、Toggle DevTools（`Shift+F12`）仍未实现，本应用没有 Articles 面板或 DevTools 集成。File Tree 已实现，使用 `Ctrl/Cmd+Shift+E` 与 View 菜单。
- 这些未实现项没有注册空快捷键，也没有用同名近似的空动作假装支持；没有快捷键自定义 UI，需要时直接在源码中编辑 Markdown。

实现说明：由于 MyGo 编辑器默认键位在 `ui.Shortcut` 之前处理冲突按键，应用在 `App.handleShortcutKey`（主编辑器 `onInput` 与活动单元格 `cellInput` 的最前面）统一拦截与 MyGo 冲突的快捷键并消费事件；`ui.Shortcut` 仍注册同名键位以便编辑器外获得焦点时也能工作。测试见 `internal/shell/shortcuts_test.go`。

---

## 15. 文件保存、关闭、退出与恢复

> 本章描述单窗口标签工作台的桌面文档生命周期（ADR 0042；早先 ADR 0035 的 MyGo `Documents` 多窗口模型已被取代）。每个文档标签有独立源缓冲区、撤销历史与文件状态；恢复副本由 `internal/recovery` 的 per-tab keeper（文件型与 Untitled 标签）管理，启动时一次性导入旧版遗留副本。旧的“文件只能由启动参数打开”、`finish` 退出保存、`Ctrl+Shift+R` 重载快捷键和 `Restored unsaved changes` 状态均已移除。

### 15.1 打开、新建与窗口

- **命令行**：`paper [-h|--help] [-v|--version] [--] [file.md ...]`。位置参数必须存在、为普通文件且扩展名为 `.md`/`.markdown`（大小写不敏感）；缺失、目录或其它扩展名在启动前报错。未知选项报错退出（退出码 2）。
- **单窗口文档标签**：启动时列出的多个文件在同一窗口内打开为文档标签；无参数启动先恢复上次会话的文件型标签（顺序/活动标签），无可用标签才打开一个无路径 Untitled 标签；通过菜单、本地链接、文件树或拖放打开已存在文件会聚焦已有标签（ADR 0042/0044）。CLI 文件参数优先于会话：带文件参数启动时不恢复旧会话，并以本次打开的文件覆盖保存的会话。
- **File > New**（`Cmd/Ctrl+N`）：在当前窗口新建 Untitled 文档标签（`Untitled`、`Untitled 2`…，可稍后用 Save As 命名）；没有单独的 New Window 菜单项。
- **File > Open…**（`Cmd/Ctrl+O`）：原生打开对话框，过滤 `.md`/`.markdown`，支持多选；选中的文件在当前窗口打开或聚焦标签。
- **File > Open Recent**：列出最近文档（含 Clear Recent），可点击打开/聚焦标签。
- **OS 打开 / 拖放**：文件管理器或 OS 的打开文件事件、以及拖放到窗口的 `.md`/`.markdown` 文件，都会在当前窗口打开或聚焦对应标签；拖放图片见 9.4。
- **读取语义**：MyGo 的 `Read` 回调把原始字节读入 `editor.Buffer` 快照；不做编码转换、BOM 剥离或行尾规范化。LF/CRLF/CR/混合行尾和末尾是否有换行都会在缓冲区保留，保存时逐行写回。
- **文件树**：打开工作区后可单击文件行打开/聚焦；见 12.4。

### 15.2 保存、关闭/退出提示与另存为

- **仅显式保存（无后台自动保存）**：没有后台自动保存，也不会在失焦或定时后静默写盘；编辑只修改内存缓冲区并更新恢复副本文档（文件型与 Untitled 标签）。写盘只发生在 `Ctrl/Cmd+S`、File > Save，或关闭/退出提示中选择保存。
- **手动保存**：`Ctrl/Cmd+S`（File > Save）是即时写盘入口。保存前 shell 先 `FlushPending()`（提交活动表格单元格输入并 `pushSnapshot()`），再调用绑定宿主 `tabDocumentHost.Save()` → `workbench.saveTab`；Untitled/只读走原生 Save As 对话框。成功后状态栏显示 `Saved`；取消显示 `Not saved`；失败显示 `Save failed: <错误>` 并保留内存编辑。
- **Untitled**：没有路径的文档保存时弹出原生 **Save As** 对话框；取消则保持 Untitled，不创建文件。
- **Save As**：File > Save As… 弹出原生保存对话框（使用首个注册扩展名 `.md`；GTK 等未自动补扩展名时补 `.md`）。目标强制为 Markdown 路径：无扩展名自动补 `.md`；其它扩展名（如 `notes.txt`）被拒绝，状态显示 `Save failed: save path must use .md or .markdown`，不写文件也不改标签/会话。若目标路径已被另一打开标签占用，则在写入前拒绝并显示 `Save failed: file is already open in another tab: <文件名>`，避免重复路径在重启时被会话归一化吞并。保存到新路径后，Paper 更新文档路径、标签名与文件监听，并重新解析相对图片/链接；旧 keeper 停止、旧路径恢复副本被移除、新路径重启 keeper；后续关闭/退出提示、保存与恢复副本跟随新路径。 Untitled 另存后旧 `untitled-...` 副本被移除，文件型 keeper/监听切到新路径并开始文件型恢复。
- **只读/冲突/删除**：没有静默自动写盘，异常状态不会被覆盖。只读文件保存时自动转为 Save As（取消不写）；磁盘冲突保存时在写盘前弹 `File changed on disk`（Cancel / Overwrite；取消不改磁盘，没有自动合并，可先 File > Revert）；已删除文件保存时重新写出（若磁盘戳与上次不同仍先确认）。详见 15.5。
- **字节保真**：`writeSnapshotAtomic`（`workbench.go`）写出的就是缓冲区快照的逐行原文；不补末尾换行、不统一行尾、不重排/规范化 Markdown，使用同目录临时文件 + sync + rename 原子替换并保留原文件权限位（新建为 `0644`）。
- **状态**：
  - shell/测试路径保存成功显示 `Saved`；取消保存显示 `Not saved`；独立 document 保护拒绝显示 `Not saved: <原因>`；写入失败显示 `Save failed: <错误>`（原文件不被截断，内存编辑保留）。
  - File > Save / Save As 写盘成功显示 `Saved`，取消显示 `Not saved`，失败显示 `Save failed: <错误>`；标签上的未保存标记（` •`）、冲突/删除/只读提示由标签 host 状态更新。
- **路径与相对资源**：Save As 后路径变化会触发 `Apply`/`Relayout`，相对图片与链接按新目录解析。

### 15.3 关闭与退出

- **关闭标签**（`Ctrl/Cmd+W`，File > Close Tab）：关闭当前文档标签。未编辑文档直接关闭；已编辑文档（无论是否有路径）弹出原生保存提示：保存 / 放弃 / 取消（Untitled 选择保存则进入 Save As）。选择保存会写入后关闭，选择放弃会丢弃未保存修改并关闭，取消保持标签打开且不丢内容。
- **退出**（macOS `Cmd+Q`，Linux `Ctrl+Q`，Windows File > Exit）：退出或关闭窗口时 `closeAll` 逐个确认所有已编辑标签（保存 / 放弃 / 取消），保存选择先写盘，任何取消都会中止退出并保留所有标签；未修改标签不提示。不是静默写盘或留到下次启动。普通关窗/退出**保留**当前文件型标签会话供下次启动恢复；显式关闭标签从会话移除该标签，显式关闭最后一个标签（`Ctrl/Cmd+W` 或关闭其 `×`）并在确认关窗后清空会话，取消则保留。
- 只有未修改文档会无提示关闭；已保存但已编辑的文档也必须确认，不会静默写盘。
- 崩溃或强制终止不会运行关闭流程，未保存内容依赖 `internal/recovery` 保存的恢复副本（文件型标签与已编辑 Untitled 草稿；15.4）。
- 不存在旧 `main.finish` 的退出自动保存或 `not saved on exit` 进程日志路径；关闭/退出走 `closeAll` 保存提示，恢复副本由 `internal/recovery` 管理（覆盖文件型与已编辑 Untitled 草稿）。

### 15.4 崩溃恢复与恢复副本

- 恢复副本由 `internal/recovery`（用户数据目录内的 sidecar store）管理；每个文件型标签和每个已编辑的 Untitled 标签启动独立 keeper，持续保存未保存缓冲，不修改任何 `.md` 文件；空/未修改的 Untitled 不写副本。
- 恢复副本随保存/另存/放弃/关闭清除或更新；Save As 到新路径后 keeper 与文件监听切到新路径并移除旧路径副本（Untitled 另存同时移除旧 `untitled-...` 副本并切到文件型恢复）；文件树 Rename 则把现有旧路径副本迁移到新 key 并更新路径/文件戳后重启 keeper/监听。只读/冲突/已删除但已有路径的标签仍可保留恢复副本。
- 崩溃、断电或强杀后，下次启动 `restoreRecovery` 先重新打开满足以下条件的**文件型**草稿标签：原文件仍存在且大小/修改时间匹配副本、缓冲内容与磁盘不同、内容为有效 UTF-8 且不含 NUL；若对应文件已由会话恢复为干净标签（无本地编辑），则把草稿合并进该标签并标记已编辑（保留会话标签顺序与活动标签）而不是复制标签；无会话恢复时恢复的草稿标签激活（最后一个草稿为活动），有会话恢复时其它草稿追加为标签但不抢走会话活动标签。随后恢复 **Untitled** 草稿副本：key 必须为 `untitled-<16 hex>`、`Entry.Path` 为空、内容非空/有效 UTF-8/无 NUL/不超过 1 MiB；按保存的显示名自然排序（`Untitled`、`Untitled 2`…），显示名被现有标签（含文件型标签标题）或其它草稿占用/非法时回退 `uniqueUntitledName`。恢复标签以“已编辑”状态出现；无会话恢复时激活恢复标签，有会话恢复时不抢走会话活动标签；字节（含 CRLF/混合行尾、缺失末尾换行、CJK）逐字节保留；不匹配/非法/超大/已打开标签/重复 key 的副本被跳过，损坏 sidecar 不影响其它副本。
- 恢复失败的底层错误记录到本地诊断日志（`log.Printf` → stderr 与 `<userData>/logs/paper.log`，见 16.3），没有恢复提示弹窗或自动重试界面；恢复顺序/多标签恢复/物理强杀的真实桌面验证仍待人工执行（见 18.5）。
- 从旧版升级时，启动会一次性扫描 `recovery.legacy`/`recovery.legacy.*` 旧 store 目录和遗留 `Recovery/Markdown-Document-md` 布局，把仍匹配磁盘、内容合法且与磁盘不同的文件型草稿复制进当前 `<userData>/recovery` store（已存在 key 跳过），并写入 `recovery.imported` 标记；旧目录不改名、不删除；Untitled MyGo 草稿不导入。
- **Untitled 草稿恢复边界**：编辑中的 Untitled 标签写入 `untitled-<16 hex>` 副本并记录显示名，重启后恢复为已编辑的 Untitled 标签；空/未修改不产生副本。无效 UTF-8、含 NUL 或超过 1 MiB 的内容不写入副本，且会在下一次 keeper tick（约 200 ms、未去抖）移除同一 key 已有的旧副本；在此 tick 之前崩溃仍可能恢复上一份有效副本，之后重启不会恢复过期内容。新草稿仍保留在内存，重新编辑为合法内容会写入新副本。更大的草稿需先 Save As 才会受保护；在恢复标签中清空全部内容回到空基线或选择 Don't Save/关闭会清除副本。恢复 Untitled 名称时也会避开已有文件型标签标题（例如无扩展名文件 `Untitled`），必要时回退到下一个 `Untitled N`。

### 15.5 外部变化、冲突、只读、删除与 Revert

- **监听**：每个文件型标签通过 `mygo.WatchFiles`（约 100 ms 去抖）监听磁盘变化，并调用 `checkTabDisk` 更新冲突/删除状态；Paper 不只靠保存前检查。
- **外部修改**：
  - **未编辑文档**：`checkTabDisk` 读取磁盘并用 `Reload` 以精确快照替换缓冲区、清空活动单元格/表格选区与按行记录的表格 UI 状态，撤销历史重置（等同重新打开），路径不变。
  - **已编辑文档**：标记冲突且不会自动写盘（以恢复副本保护当前编辑），状态栏显示 `File changed on disk — Save asks or use File > Revert`。保存时若磁盘戳已变化，弹出 `File changed on disk` 确认（Cancel / Overwrite）；取消不改磁盘，没有自动合并。可先 File > Revert 放弃本地修改再重载。
- **删除**：已打开文件在磁盘被删除时标记删除并显示 `File deleted on disk — Save writes it again`；保留内存编辑与恢复副本，保存时重新写出文件（若戳变化仍先确认）。
- **只读**：文件不可写时显示 `Read-only file — Save asks for another file`；Save 转为 Save As 另存，取消则不写。
- **File > Revert**：无路径 Untitled 显示 `Not saved: the document has no path`；已编辑文档先弹原生确认（Cancel / Revert），未编辑文档直接重载。确认后从磁盘读取精确快照并 `Reload`：重置缓冲区、清空活动单元格/表格选区/行记录的表格 UI 状态并**清空撤销历史**，清除冲突/删除状态与恢复副本，状态 `Reverted`（`ReadOnly` 标志保持打开时状态，成功 Save/Save As 后才清除；失败 `Revert failed: <错误>`）。
- **文档重命名/移动/复制**：单窗口标签工作台的 File 菜单不提供 Duplicate/Rename/Move To 文档角色（ADR 0042）；需要新路径时使用 File > Save As…（更新标签路径与会话；强制 Markdown 扩展名并拒绝已打开路径，见 15.2）。文件树自己的 `Rename`/`Delete` 是独立文件系统操作；文件重命名强制 `.md/.markdown`（无扩展名补 `.md`，其它扩展名拒绝），目录重命名可任意名称；成功重命名会通过 shell 回调通知 workbench，把路径匹配旧文件/旧目录前缀的打开标签重定向到新路径、迁移恢复副本、重启监听并更新会话与重开栈（ADR 0044）；`Delete` 仍由文件监听标记删除。
- 原子写（`writeSnapshotAtomic`）、保存冲突确认、Revert 与恢复副本清除由 workbench 负责；外部监听使用 `mygo.WatchFiles`，对话框使用 MyGo 原生对话框；Paper 把状态呈现在标签/状态栏、及时重排相对资源，并在重载时保持“源缓冲区是唯一权威内容”。

### 15.6 导出为 HTML（File > Export to HTML…）

> 该菜单项由 ADR 0038（`docs/decisions/0038-html-export-ui.md`）实现，渲染一致性由 ADR 0047（`docs/decisions/0047-standalone-html-export-parity.md`）补充，独立渲染器位于 `internal/export`；以下描述与当前实现一致。

- **入口**：应用菜单 File 下的 `Export to HTML…` 菜单项，**没有快捷键**。点击后经 native Save 对话框选择目标文件，默认文件名为 `<文档名>.html`（与当前文档同目录；去掉原扩展名加 `.html`），Untitled 文档默认 `Untitled.html`；取消则不改源、不写文件。
- **写入与状态**：使用原子写入（临时文件 + rename，避免目标被截断），成功后状态栏显示 `Exported to <文件名>`，失败显示 `Export failed: <错误>`；导出先经 `shell.App.ExportSource` 读取当前源快照：无活动表格单元格时只读（不改缓冲区、选区或撤销历史）；若活动表格单元格有挂起文本，则先按 Save 语义把该单元格文本提交为普通可撤销编辑（缓冲区/版本/撤销历史随之变化，主选区不变）再取快照。
- **输出**：单个可离线打开的独立 HTML 文档（`<!DOCTYPE html>`、UTF-8 meta、viewport、`<title>` 取显式标题/front matter 最小 `title`/首个标题/无标题时 `Untitled`，`<html lang>` 默认 `en`，内嵌固定 CSS 样式表，含明暗配色、代码高亮色与打印样式）；**不包含 JavaScript**，不内嵌或主动加载外部 CSS/字体/脚本/图片（链接/图片 URL 按既有策略保留），不启动浏览器。
- **内容映射**：标题及唯一 slug id、段落、强调/粗体/删除线/行内代码、链接、图片（相对 src 原样保留）、引用、有序/无序/任务列表（任务项输出 disabled checkbox）、GFM 表格（列对齐）、分隔线、围栏/缩进代码块（`pre/code` + 可选 `language-*` 类；已知语言用 MyGo 纯 Go 分词器输出 `hl-*` 高亮 span，未知语言纯转义文本）、实体和硬换行；脚注（`sup.footnote-ref` 编号链接、`section.footnotes` 列表与回链）、GitHub 提示块（`div.markdown-alert.markdown-alert-<kind>` + 标题）、`[TOC]`（`nav.table-of-contents` 内部锚点链接）与 front matter 标题（不进入正文，仅用于 `<title>` 回退）见 ADR 0050。**数学**：行内/显示公式经 `internal/math` 静态排版为无脚本内联 SVG（`svg.math-inline.math-svg` / `svg.math-display.math-svg`，含 `role="img"`、`aria-label` 与 `<title>`；语义颜色跟随文档明暗 CSS 变量）；可恢复 TeX 诊断显示为错误/占位字形，引擎/排版失败回退为转义 TeX（`code.math-inline.math-error` / `pre.math-display.math-error > code`）；空显示公式输出空 `code` 的 `math-error` 回退，未闭合或末尾无换行的显示公式保持转义源码（与编辑器投影一致，不排版恢复字形）。**Mermaid**：闭合、非空且闭围栏后带换行的围栏经 `internal/mermaid` 渲染为静态内联 SVG（`div.mermaid-diagram`，含 `<title>Mermaid diagram (类型)>` 与 `aria-label`，固定浅色主题）；语法错误、不支持图表、超限/超时、引擎失败或末尾无换行（含引用/列表内）/未闭合围栏回退为转义 `pre > code.language-mermaid`。
- **原始 HTML/CSS**：复用 `internal/htmlcss` 解析与级联（文档内所有 `<style>` 规则按顺序收集并保留重复样式表，仅用于计算样式，不输出用户 CSS 文本）。块级 HTML 输出白名单标签（结构/文本/表格/图片等）与计算后的内联 `style`，仅保留 `id`/`title`/安全 `href`/`src`/`alt`/数字 `colspan`/`rowspan`；事件处理器、`class`、原始 `style` 文本与其它属性一律丢弃；仅含 `<style>` 的块静默消费，仅含 `<script>`/元数据或含不支持/活动标签（`script`/`iframe`/`object`/`embed`/`form`/`input`/`svg`/`audio`/`video` 等）的块回退为转义源码（`pre.raw-html`）。成对行内 HTML：带 `style` 属性或命中规则的标签输出带计算样式的包装元素（内层 Markdown 继续渲染），但 `mark`/`sup`/`sub`/`u`/`ins` 与编辑器投影一致不应用计算样式；无样式语义标签（`strong`/`em`/`mark`/`kbd`/`code`/`del`/`u`/`ins`/`sup`/`sub`/安全 `a` 等）输出语义元素，其余成对标签隐藏标记；未配对/source-only 标签保持转义文本；行内 raw `<img>` 走同一安全 URL 策略与计算样式，显式 `align`（或显式 `text-align` 样式）映射为有效块对齐（`display: block` + auto margins），不再把无用的 `text-align` 写在图片自身。HTML 注释直接丢弃。
- **安全策略**：文本与属性统一 HTML 转义；输出只包含白名单元素/属性与由 `htmlcss` 计算出的安全样式值，不输出 `<script>`、事件处理器、外部 CSS/字体/图片或用户 CSS 文本；Mermaid SVG 经严格 XML 解析后按 SVG 元素/属性白名单重建：拒绝脚本/嵌入/HTML/MathML 集成元素（`script`/`style`/`iframe`/`object`/`embed`/`foreignObject`/`image`/`img`/`meta`/`base`/`form`/`input`/`math`/`mtext`/`annotation-xml` 等）、非 SVG 命名空间、`href` 非本地 `#id`、`on*`/`srcset`/`action`/`formaction`/`ping`/`content`/`http-equiv` 等属性、外部/相对 URL、CSS 转义/控制字符、非本地 `url()`/`expression()`/`@import` 等不安全样式；注释/PI（含 `xml-stylesheet`）丢弃，CDATA/doctype 拒绝，默认 `xmlns` 剥离并补充转义后的 `<title>`/`aria-label`；数学 SVG 只含数字坐标的 `path`/`rect` 与转义后的可访问文本。链接/图片 URL 只允许相对路径、片段/查询以及 `http`/`https`/`mailto`/`tel`/`ftp`；`javascript:`、`vbscript:`、`data:` 等不安全 scheme 不生成 `href`/`src`（alt/title 仍保留），并会先剥离控制/空白字符、解码实体后再判定，防止混淆绕过。
- **限制**：HTML 导出不含原生打印/图片导出、导出模板/主题选项或批量导出；Mermaid 为固定浅色主题静态 SVG（不随暗色模式切换；严格 SVG 白名单可能拒绝白名单外的后端输出并回退转义围栏源码），数学可恢复诊断显示为错误/占位字形而非回退 TeX，空显示公式输出空 `code` 的 `math-error` 回退，未闭合/末尾无换行的显示公式保持转义源码，无 MathML；raw HTML 只输出白名单标签与计算后内联样式（不输出用户 `<style>` 文本，不支持/活动标签回退转义源码；跨独立行内 HTML span 的后代选择器不匹配，行内块级标签带样式时映射为 `span`，默认 `display:block/inline` 省略以保留列表/表格浏览器布局；`mark`/`sup`/`sub`/`u`/`ins` 不应用计算样式）；`data:` 图片 URL 仍被拒绝，raw HTML 图片不内嵌；代码高亮仅覆盖 MyGo 分词器已知语言；`lang` 不自动检测（默认 `en`，API 可用 `Options.Lang` 指定 BCP 47 标签）；HTML 导出不是编辑器原生渲染的像素复制。脚注仅渲染被引用的标签、重复定义取首条、未引用定义不输出，编号按导出渲染顺序（正文引用优先，再按已编号标签处理首个定义内容），嵌套脚注引用继续编号并渲染；front matter 标题仅支持单行顶层 `title`（三引号/块标量/未闭合引号不解析，尾随注释忽略）；TOC 为扁平列表 + 级别类，空标题显示 `(empty heading)`，脚注定义内标题不进入 TOC。PDF 导出见 15.7。

### 15.7 导出为 PDF（File > Export to PDF…）

> 该菜单项由 ADR 0039（`docs/decisions/0039-pdf-export.md`）实现，渲染器位于 `internal/export`，Mermaid 栅格化与代码高亮由 `main` 包回调提供；以下描述与当前实现一致。

- **入口**：应用菜单 File 下的 `Export to PDF…` 菜单项，**没有快捷键**，紧邻 `Export to HTML…` 并位于 Revert 之后。点击后经原生 Save 对话框选择目标文件，默认文件名为 `<文档名>.pdf`（与当前文档同目录；去掉原扩展名加 `.pdf`），Untitled 文档默认 `Untitled.pdf`；取消不改源、不写文件、不改变状态。
- **写入与状态**：保存对话框与源快照在 UI 线程执行；用户确认目标后，PDF 渲染与原子写入在后台 goroutine 完成，并通过 `Window.Update` 回到 UI 线程更新状态栏：成功 `Exported to <文件名>`，失败 `Export failed: <错误>`；大文档和多张 Mermaid 不会卡住窗口。写入沿用临时文件 + sync + rename（保留已有文件权限，无扩展名时补 `.pdf`）；导出先经 `shell.App.ExportSource` 读取当前源快照：无活动表格单元格时只读（不修改缓冲区、选区、撤销历史或文件脏标记）；若活动表格单元格有挂起文本，则先按 Save 语义把该单元格文本提交为普通可撤销编辑（缓冲区/版本/撤销历史随之变化，主选区不变）再取快照。
- **文档格式**：纯 Go `fpdf` 生成 A4 纵向、16 mm 页边距的多页 PDF；元数据写入标题/作者 `Paper`/创建器/主题，页脚居中显示 `<标题> · <页码> / <总页数>`。内嵌字体回退栈：`DroidSans.ttf`/`DroidSans-Bold.ttf`（拉丁/符号常规与粗体）、`DroidSansFallbackFull.ttf`（CJK）、`LiberationMono-Regular.ttf`（等宽代码）、`DejaVuSans.ttf`（拉丁扩展/希腊/西里尔/数学/符号）、`NotoSansSymbols2-Regular.ttf` 与 `NotoSansSymbols-Regular.ttf`（补充箭头/符号）、`NotoEmoji.ttf`（单色矢量 emoji）、`DroidSansThai.ttf`/`Devanagari`/`Hebrew`/`Armenian`/`Georgian`/`Tamil`/`Ethiopic` 与 `NanumGothic-Regular.ttf`（韩文）。按 rune 覆盖分段测量/绘制，emoji 优先使用 Noto Emoji；拉丁粗体为真实粗体字形，CJK/其它非拉丁粗体用描边模式 2 模拟，斜体以 12° 剪切变换实现。fpdf 的 UTF-8 字体只支持 BMP，故 CJK/Fallback、DejaVu、Symbols 2、Symbols 与 Emoji 的嵌入副本经 cmap 重映射把非 BMP 码点映射到 BMP 私用区 `U+E000+`（`internal/export/pdf_font_remaps.go` 与字体副本同步生成），复制/抽取这些字符时得到 PUA 码点。没有内嵌字体覆盖的字符（如大部分 CJK 扩展 B 区、少数尚缺字形的脚本）才替换为 `?`；零宽/变体选择字符（ZWJ/ZWNJ/VS/BOM 等）被丢弃，控制字符按空格处理。不做 GSUB/GPOS 整形或双向重排：阿拉伯/印度等复杂文字不连写，从右向左文字不重排，emoji ZWJ/家庭/国旗/肤色序列按组件字形显示。
- **大纲与内部跳转**：每个渲染的 Markdown 标题（含引用/列表内标题；**脚注定义内的标题不进入大纲/TOC/PDF 书签**）生成 PDF 书签/大纲条目，层级按级别嵌套（首项为顶层，跳级时每次最多加深一层），空标题显示 `(empty heading)`；记录标题所在页与顶部位置作为书签目的地，PDF 打开时设置 `/PageMode /UseOutlines`。`#标题` 锚点链接（Markdown 链接、行内/块级 HTML `<a href>`、表格单元格）先用 `markdown.AnchorIndex` 检查是否存在匹配标题（大小写不敏感、CJK/百分号编码、重名 `-1` 后缀），存在则在绘制处创建可点击内部跳转注释，待全部标题排版后 `SetLink` 到与书签相同的页/Y 坐标；缺失锚点不产生注释。外部 http/https/mailto/ftp 链接仍生成 URI 注释；没有单独印刷目录页，原始 HTML `<h1>`–`<h6>` 不在 Markdown 大纲中、不生成书签。
- **内容映射**：标题（1–6 级字号，1–2 级下方分隔线）、段落、粗体、斜体、删除线、下划线、链接（下划线 + http/https/mailto/ftp PDF 链接注释与同文档 `#锚点` 内部跳转，相对链接只保留文本）、行内代码（等宽 + 灰底）、实体、上下标、引用（缩进 + 左侧竖线）、无序/有序/任务列表（`•`、`1.`、`[ ]`/`[x]`）、分隔线、围栏代码块（等宽灰底代码面板、MyGo 分词器语法高亮、自动折行与跨页续排；未知语言纯等宽）、缩进代码块（等宽灰底、无高亮）、数学（通过 `internal/math`/Untie 排版为向量路径：块级居中并自动折行/分页，行内公式按基线嵌入文本行并含宽高溢出；排版失败回退代码块）、Mermaid。
  - **Markdown 扩展**（ADR 0050）：GitHub 提示块按解析器 `Quote.Alert` 分类绘制同色左边框与粗体标题（仅标记无正文/缩进代码标记保持普通引用）；`[TOC]` 绘制按级别缩进的内部跳转条目（经现有标题锚点/书签解析，空标题锚点不可解析仅显示文本；脚注定义内标题不进入 TOC 与 PDF 书签/大纲）；脚注引用为上标编号（与导出渲染顺序一致：正文引用优先，再按已编号标签处理首个定义内容），被引用脚注（含嵌套引用）在文末分隔线后按首次引用顺序列出并随正常布局分页（无点击跳转/回链）；front matter 不进入正文，其单行顶层 `title`（忽略尾随注释，三引号/块标量不解析）作为 PDF 标题回退（显式 `PDFOptions.Title` 优先）。
  - **HTML/CSS 排版**（复用 `internal/htmlcss`）：块级 HTML 按与编辑器相同的计算样式布局——块流与匿名行内段落、颜色/字号/字重/斜体/下划线/删除线/对齐、背景色与透明度、padding/margin（含 `auto` 水平居中）、宽高、solid/dashed 边框、圆角、`display:flex` 行列/reverse/`justify-content`/`align-items`/`gap`、等宽 `font-family`、`<pre>` 保留重复空格/换行（HTML 规则忽略 `<pre>`/`<listing>`/`<textarea>` 起始的单个换行）、`<br>`/`<hr>`/`<img>`、`display:none` 跳过；只含 `<style>`/元数据的块跳过，不可渲染的非样式块（如 `<script>`）回退可读代码面板。块内与文档其它位置（包括引用/列表内）的 `<style>` 规则统一参与级联；长 HTML 盒按页切片背景/边框并分页续排。
  - **行内 HTML**：成对标签带内联 `style`、命中 CSS 规则或属于语义标签（`strong/b/em/i/cite/var/dfn/del/s/strike/mark/code/kbd/samp/tt/a[href]`）时，按计算样式绘制为行内原子盒（含内层 Markdown：粗体/斜体/代码/链接/图片/换行/嵌套标签会转换成对应 HTML 后再计算样式，不再输出字面 `**` 等标记）；普通无样式成对标签隐藏标签并正常渲染内部 Markdown；`<u>/<ins>` 下划线、`<br>` 换行与简单 `<sup>/<sub>` 沿用语义；无法配对或保持源码的标签保留字面文本。
  - **图片**：单独成段与段落内的 Markdown 图片、HTML `<img>` 都支持本地相对路径 PNG/JPEG/GIF/WebP（≤64 MiB；GIF 取首帧、WebP 解码后转 PNG）与 base64 `data:image/png|jpeg|gif|webp` 内嵌 URL（≤64 MiB），所有栅格图在完整解码/嵌入前先检查单边 ≤16384 px、总像素 ≤64M（超限按缺失回退 `[image: alt]`，包括仅头部声明超大尺寸的 WebP），按 CSS/属性宽高或自然尺寸等比缩放并适配内容区/页面高度（CSS `max-width` 同样限制宽度并按自然宽高比缩放）；行内图片作为原子盒参与折行、行高与表格行高。SVG 不嵌入 PDF（回退 `[image: alt]`）；缺失、远程 URL、非普通文件、畸形 data URL 或解码失败时显示 `[image: alt]`（块级 Markdown 图与行内图均回退占位文本）。
- **表格完整展开**：表格独立于编辑器的折叠/滚动限制排版。先测量所有单元格的自然列宽（含 `<br>` 与多行），再按可用宽度拟合列宽（最窄列宽 9 mm，超宽表按比例收缩）；每个单元格按词/CJK/长串折行，行高取最高单元格；表格跨页自动分页，每页重复表头行；单行过高时按行块跨页续排，不裁剪内容。保留列对齐（左/中/右）、表头灰底、网格边框、行内样式、公式与链接。
- **Mermaid 完整显示**：Mermaid 围栏经现有 Pele 引擎（浅色主题、`MaxWidth: 1200`、SVG、8 秒超时）渲染，MyGo `ui.ParseSVG` 解析后以 8× 逻辑尺寸栅格化为白底 PNG（每边最多 3600 px），再嵌入 PDF 并按内容区宽度与页面可用高度等比缩放、居中；在 2.5× 显示上限下约为 307 DPI，适配 A4 宽度时超过 500 DPI。若当前页剩余高度不足则换页，保证整张图不被裁剪。同一导出内按源码缓存渲染结果；引擎缺失、渲染失败或不支持的 SVG 回退为可读代码块，不丢内容。
- **限制**：只生成 A4 纵向 PDF，无原生打印对话框/纸张尺寸/方向/批量导出；HTML/CSS 只覆盖编辑器 `htmlcss` 子集：无外部样式表、媒体查询、`:hover`/状态伪类、伪元素、完整 CSS grid/绝对定位、`flex-wrap`，HTML 表格按块流而非表格布局，`<details>` 不交互，脚本不执行、不安全值忽略；超过一页高的单个行内样式盒不跨页拆分（块级 HTML 盒会切片分页）；不联网、不嵌入远程图片，`data:` 仅支持 base64 PNG/JPEG/GIF/WebP（SVG 回退 alt），未保存的 Untitled 文档没有基准目录，相对图片回退 alt；不做 GSUB/GPOS 整形或双向重排（阿拉伯/印度等复杂文字不连写、从右向左文字不重排，emoji ZWJ/家庭/国旗/肤色序列按组件字形显示，emoji 为单色矢量而非彩色位图）；未内嵌字体覆盖的字符（如大部分 CJK 扩展 B 区）显示 `?`，重映射的非 BMP 字符复制/抽取时得到 PUA；拉丁粗体为真实粗体、其它粗体为描边模拟、斜体为剪切变换、代码高亮依赖 MyGo 内置语言分词（未知语言无高亮）；Mermaid 为 8× 栅格图而非矢量（极大图会略软）；PDF 大纲只覆盖 Markdown 标题（原始 HTML 标题与脚注定义内标题不生成书签），没有可见/印刷目录页，缺失 `#锚点` 不产生内部链接注释；发送对话框仍在 UI 线程，但渲染与写盘在后台执行。

### 15.8 会话/标签恢复、Quick Open 与标签栏操作

> 由 ADR 0044 实现；文件型标签持久化到 `settings.json` 的 `sessionTabs`/`sessionActive`，不保存任何未保存缓冲区文本。

- **会话模式**：`sessionTabs` 是打开的文件型标签绝对路径（按标签顺序），`sessionActive` 是其中活动标签的 0 基索引。设置加载时丢弃空路径/重复路径并把活动索引夹到有效范围；缺失字段的旧设置文件得到空会话。`ApplySession` 通过现有原子 `Save`（0600 临时文件 + sync + rename）持久化并保留 `fontSize`、`workspace`、`sidebarVisible`/`sidebarTab` 与 `zoom`。
- **更新时机**：打开/激活/关闭/拖动或菜单重排/Save As/Files 面板重命名都会更新会话；普通窗口关闭或退出保留当前文件型标签会话，显式关闭标签移除该标签，显式关闭最后一个标签并确认关窗清空会话。Untitled 标签不进入会话；若活动标签是 Untitled，保存最近的左侧（否则右侧）文件型标签为活动索引。
- **启动恢复与优先级**：无 CLI 文件参数时按顺序打开 `sessionTabs` 中仍为可读普通 `.md`/`.markdown` 的文件；不存在、目录、非 Markdown、不可读、非 UTF-8 或含 NUL 的路径跳过，写入 `log.Printf` 并在启动状态栏显示 `Skipped N unavailable tab(s) from last session`。保存的活动路径若仍存在则聚焦，否则聚焦第一个恢复标签；随后合并恢复副本并持久化清理后的会话（全部不可用时清空旧会话，再打开 Untitled）。带 CLI 文件参数时不恢复旧会话，CLI 文件打开后覆盖保存的会话；恢复副本仍按文件戳验证并合并（见 15.4）。
- **Quick Open**：`Ctrl/Cmd+P` 或 File > Quick Open… 打开模态面板（`RoleDialog`/组合框/列表标签 `Quick Open`）；输入过滤打开标签与工作区 Markdown 文件，↑/↓（PageUp/PageDown）移动、Enter 选择、Esc 或点击外部关闭。候选顺序为全部打开标签（含 Untitled，id `tab:<id>`）再是未打开的工作区文件（id `file:<绝对路径>`，工作区相对路径作为详情）；工作区扫描 `workspace.MarkdownFiles` 跳过隐藏项、`.git`、`node_modules`、符号链接，最多 200 个文件，截断时追加禁用的 `Showing first 200 workspace files`。选择已打开标签仅聚焦，选择文件调用 `OpenFile` 并更新会话；不修改源码、选区、撤销历史或脏状态。工作区列表在每次打开 Quick Open 或工作区变化时刷新，不监视目录。
- **文档切换与重开**：`Ctrl+Tab`/`Ctrl+Shift+Tab` 或 View > Next/Previous Tab 首尾循环切换（少于两个标签不动），更新会话活动索引；编辑焦点在正文或窗口其它控件时都生效。`Ctrl/Cmd+Shift+T` 或 File > Reopen Closed Tab 从 20 条会话内 LIFO 栈重开最近关闭的文件型标签：已打开则聚焦，成功显示 `Reopened <basename>`，缺失/不可读则记录日志并继续尝试更早项，全部失败显示 `Reopen failed: <错误>`，空栈显示 `No closed tab to reopen`。重新打开读取磁盘当前内容；关闭时放弃的未保存修改不会从重开栈恢复。Untitled 标签不记录且不能重开；关闭 Untitled 标签时（还有其它标签）显示 `Closed untitled tab (cannot be reopened)`。
- **标签栏溢出与拖动**：标签行在水平 `ScrollView` 中滚动，活动标签变化/切换/重排后自动 `ScrollIntoView` 居中保持可见；右侧固定的 `All Tabs` 菜单列出全部标签（活动项选中）以到达任何被裁剪标签，`New Tab` 按钮保持可见。在标签标题上用指针按下并移动超过 4 DIP 后可拖动重排，释放时以最近的标签行中心确定目标索引；活动标签 id、源码、选区、撤销历史和脏状态不变，结果仅写入会话顺序。没有拖影或落点线；View > Move Tab Left/Right 提供键盘/菜单替代并在两端钳制。
- **状态消息**：`Skipped N unavailable tab(s) from last session`、`Reopened <basename>`、`Reopen failed: <错误>`、`No closed tab to reopen`、`Closed untitled tab (cannot be reopened)`。

### 15.9 打印预览回退（File > Print (PDF Preview)…）

> MyGo v1.0.0-beta.19 仍只提供 WebView 的 `Page.Print()`，原生 `ui/editor` 没有打印 API/打印对话框；Paper 不引入 WebView，因此以现有纯 Go A4 PDF 导出管线实现安全的临时 PDF 预览/打开回退（ADR 0051）。该菜单项**不是 OS 原生打印对话框**，真正的打印发生在系统 PDF 查看器自己的打印对话框中。

- **入口与快捷键**：File 菜单 `Print (PDF Preview)…`，快捷键 `CmdOrCtrl+Shift+P`（`CmdOrCtrl+P` 已被 Quick Open 占用，避免冲突）；菜单项 tooltip 明确写明生成临时 A4 PDF 并用系统查看器打开。没有应用内打印预览窗格、页面设置、份数/纸张/方向选项或批量打印。
- **快照与异步**：点击时在 UI 线程通过 `App.ExportSource()` 读取当前源（先刷出活动表格单元格，与 Save/PDF 导出一致）。**无活动表格单元格时快照只读**（不改缓冲区、版本、选区、撤销历史或脏标记）；**若存在带挂起文本的活动表格单元格，`flushCell` 会先把该单元格文本提交为一个普通可撤销编辑**（缓冲区/版本/撤销条目随之变化，主选区不变），然后才取只读快照——打印预览不会写入额外内容，但这次提交与 Save/PDF 导出语义相同。随后在后台 goroutine 调用现有 `writePDFForDocument`（`export.PDF` + 字体/Mermaid/代码高亮管线）把 PDF 写入 `os.TempDir()/paper-print-*/preview.pdf`（每次新建 `0700` 临时目录），完成后调用 `mygo.Shell.OpenPath` 交给系统默认 PDF 查看器打开；状态消息经 `Window.Update` 回到 UI 线程。
- **状态消息**：成功 `Print preview PDF opened: preview.pdf (print from the system PDF viewer)`；渲染/写盘/打开失败 `Print preview failed: <错误>`（同时写入本地诊断日志）。
- **失败/清理/保留**：没有可取消的对话框；渲染、写入（包括返回空路径）或系统打开器失败时立即删除本次临时目录，不留下半成品。成功后文件保留供外部 PDF 查看器读取；之后每次成功打印会清理 `paper-print-*` 临时目录中超过 24 小时或超过最新 8 份（含当前份）的旧快照，不触碰无关临时目录。若外部查看器在保留窗口之后仍未读取文件则不保证仍可打开。
- **输出限制**：完全继承 15.7 的 A4 PDF 导出限制（仅 A4 纵向；HTML/CSS 子集；本地 PNG/JPEG/GIF/WebP 与 base64 `data:` 图片，SVG 回退 alt，无远程图片；无 GSUB/GPOS/bidi；未覆盖字形 `?`；Mermaid 8× 栅格；大纲仅 Markdown 标题（不含脚注定义内标题）与 Markdown 扩展限制等）。系统打开器不可用（如无桌面会话）时报告失败并清理；不会回退到网络、WebView 或 JavaScript。

---

## 16. 状态消息与故障排查

### 16.1 状态栏消息

状态栏第三段显示优先级：**链接悬停目标**（悬停时） > **文件状态通知**（冲突/删除/只读时） > **最近状态消息**；文件状态通知存在时普通瞬时消息可能被覆盖。

| 消息 | 触发位置 | 含义 / 处理 |
|---|---|---|
| `Saved` | 状态栏 | File > Save 或 File > Save As… 成功 |
| `Reverted` | 状态栏 | File > Revert 成功从磁盘重载（失败显示 `Revert failed: <错误>`） |
| `Not saved` | 状态栏 | 保存对话框/提示被取消 |
| `Not saved: <原因>` | 状态栏（独立 document 路径） | 无路径等保护拒绝（未绑定宿主的独立 document/测试路径；桌面工作台由原生提示与状态处理） |
| `Save failed: <错误>` | 状态栏 | 写入/另存失败；原文件未被截断，内存编辑保留；Save As 非 Markdown 扩展或目标已被另一标签打开时分别显示 `save path must use .md or .markdown` / `file is already open in another tab: <文件名>` |
| `File changed on disk — Save asks or use File > Revert` | 状态栏文件通知 | 已编辑文档的磁盘文件被外部修改；保存会询问或使用 File > Revert |
| `File deleted on disk — Save writes it again` | 状态栏文件通知 | 打开/保存后磁盘文件被删除 |
| `Read-only file — Save asks for another file` | 状态栏文件通知 | 文件不可写；保存提示另存为 |
| `Copied` | 状态栏 | 渲染复制或表格选区复制成功 |
| `Skipped N unavailable tab(s) from last session` | 启动状态栏 | 上次会话中不可用/非法路径被跳过，会话已清理 |
| `Reopened <basename>` / `Reopen failed: <错误>` / `No closed tab to reopen` | 状态栏 | Reopen Closed Tab / Cmd/Ctrl+Shift+T 的结果或空栈提示 |
| `Closed untitled tab (cannot be reopened)` | 状态栏 | 关闭 Untitled 标签后的限制提示（Untitled 不记录重开） |
| `Copy failed` / `Copy failed: clipboard unavailable` | 状态栏 | 表格选区复制失败或无法访问剪贴板；源码/选区未改 |
| `Paste failed: clipboard unavailable` | 状态栏 | 表格选区粘贴无法访问剪贴板；源码/选区未改 |
| `Table selection: arrows move, Shift+arrows extend, Enter edit, Esc clear` | 状态栏 | 开始表格网格选区后的操作提示（7.8） |
| `Image inserted` | 状态栏 | 选择/拖放单张图片插入成功 |
| `N images inserted` | 状态栏 | 一次拖放多张图片插入成功 |
| `Image pasted` | 状态栏 | 剪贴板 PNG 粘贴成功 |
| `Save the document before inserting images` | 状态栏 | Untitled 文档选择/拖放图片被拒绝，源未改 |
| `Save the document before pasting images` | 状态栏 | Untitled 文档粘贴图片被拒绝，源未改 |
| `Insert image failed: <错误>` | 状态栏 | 图片选择/粘贴/拖放失败；源不变；多图部分失败已回滚本批新复制的 assets 文件 |
| `File not found: <路径>` / `Folders are not supported: <路径>` / `Unsupported file type: <路径>` | 状态栏 | 拖放被拒绝的路径；多条以 `; ` 合并 |
| `Open failed: <错误>` | 状态栏 | 拖放的 Markdown 文件打开失败，或本地文件链接缺失/Untitled 相对路径/无 host/系统 opener 失败（`Open failed: local file links are unavailable`、`Open failed: document has no path` 等）；源与选区不变 |
| `Opened <文件夹名>` / `Open folder failed: <错误>` / `Open folder is unavailable` | 状态栏 | 文件树选择工作区成功/失败/无宿主 |
| `Refreshed <文件夹名>` | 状态栏 | 文件树刷新成功；错误时显示 `Folder not found`/`Not a folder`/`Could not open folder: <错误>`/`Could not read folder: <错误>` |
| `Opening <文件名>` / `Opening files is unavailable` / `Refusing to open a file outside the workspace` | 状态栏 | 文件树打开文件的状态/无宿主/越界保护 |
| `Created <文件名>` / `Created folder <名称>` / `Renamed to <名称>` / `Moved to <相对路径>` / `Already in <文件夹名>` / `Moved to Trash: <名称>` / `Copied path` / `Revealed <名称>` | 状态栏 | 文件树新建/重命名/移动（无操作）/移入回收站/复制路径/在文件管理器显示成功 |
| `Open a folder first` / `Select a file or folder to rename` / `Select a file or folder to delete` / `Select a file or folder to move` | 状态栏 | 文件树操作缺少前置条件 |
| `New File failed: <错误>` / `New Folder failed: <错误>` / `Rename failed: <错误>` / `Move failed: <错误>` / `Delete failed: <错误>` / `Rename: <错误>` / `Move: <错误>` / `Name failed: <错误>` / `Copy path failed: <错误>` / `Reveal failed: <错误>` / `Copy path is unavailable` / `Reveal is unavailable` | 状态栏（Move 面板错误同时内联显示） | 文件树操作/名称/路径校验/回收站/剪贴板/文件管理器失败；文件重命名非 Markdown 扩展显示 `Rename failed: Markdown file names must use .md or .markdown`；回收站不可用/失败保持原状 |
| `Exported to <文件名>` / `Export failed: <错误>` | 状态栏（File > Export to HTML… / Export to PDF…） | 独立 HTML / PDF 导出成功/失败 |
| `Print preview PDF opened: <文件名> (print from the system PDF viewer)` / `Print preview failed: <错误>` | 状态栏（File > Print (PDF Preview)…） | 临时 A4 PDF 已交给系统 PDF 查看器/生成、写入或打开失败（失败清理临时目录，见 15.9） |
| `Opened log folder` / `Open log folder failed: <错误>` | 状态栏（View > Open Log Folder） | 打开本地日志目录成功/失败（目录不存在/宿主不可用/系统 opener 错误） |
| `Diagnostics copied` / `Copy diagnostics failed: <错误>` | 状态栏（View > Copy Diagnostics） | 复制诊断摘要到剪贴板成功/失败 |
| 链接目标 URL | 状态栏（悬停时替换消息） | 鼠标所在链接的目标；移开后恢复 |
| 无消息（空） | 状态栏 | 初始/无待显示消息 |

注意：`Opening <文件名>` 现在来自文件树打开动作；旧版 `Opening …` 启动提示与 `Ctrl+Shift+R` 重载快捷键不存在。旧的 `Restored unsaved changes`、`Recovery unavailable`、`Recovery failed`、`not saved on exit` 不再产生。

### 16.2 常见场景排查

| 现象 | 可能原因 | 处理 / 说明 |
|---|---|---|
| 找不到打开/新建/另存为/最近文件 | 仍按旧版单文档/多窗口启动方式理解 | 使用自定义 File 菜单（New/Open/Open Recent/Save/Save As…/Revert/Close Tab/Quit）；CLI 支持多个 `.md/.markdown` 文件，在同一窗口内打开为标签（ADR 0042） |
| 启动报错退出 | 未知选项、文件不存在、传了目录或非 `.md/.markdown` | 查看 stderr：`unknown flag`、`is a directory`、`unsupported file type (want .md or .markdown)`；用 `--` 处理以 `-` 开头的文件名 |
| 按保存没反应/显示无路径 | 以无参数启动的 Untitled | 按 Save 会弹出原生 Save As 对话框；输入/确认路径即可，取消显示 `Not saved` |
| 保存被取消/失败 | 用户在对话框或提示选择取消，或磁盘/权限错误 | `Not saved` 是取消；`Save failed: <错误>` 保留内存编辑，修复磁盘/权限后重试 |
| 外部修改文件后界面提示冲突 | 文件监听（`mygo.WatchFiles`）或窗口重新获焦检查发现磁盘变化且标签有未保存修改 | 状态栏 `File changed on disk — Save asks or use File > Revert`；保存时弹 `File changed on disk` 确认（Cancel / Overwrite），或 File > Revert 放弃当前编辑重载磁盘版本 |
| 文件被外部删除/只读 | 文件监听/获焦检查发现删除或权限变化 | 分别看 `File deleted on disk — Save writes it again` 与 `Read-only file — Save asks for another file`；保存按 workbench 规则处理（只读转 Save As、删除后重新写出、冲突先确认） |
| 恢复内容不见了/崩溃后如何恢复 | 恢复副本由 `internal/recovery` sidecar 管理（文件型与 Untitled 标签），保存/放弃/关闭/Revert 后清除；Untitled 仅恢复非空、有效 UTF-8、无 NUL 且 ≤1 MiB 的草稿（当前草稿变为不可存储时在下一次 keeper tick 移除旧副本） | 崩溃/强杀后重启：文件型若原文件戳仍匹配则重开对应草稿标签；Untitled 恢复为已编辑的 Untitled/Untitled N 标签（不改写任何 .md）；检查后保存或放弃；更大 Untitled 草稿需先 Save As |
| 关闭/退出时被询问 | 已编辑标签在 Close Tab 或退出/关窗时逐个弹原生保存提示（无自动保存） | 选择保存/另存/放弃/取消；选择放弃才丢弃修改；取消会中止关闭或退出并保留所有标签 |
| 文件树不显示外部新文件 | 只看非隐藏的 `.md/.markdown`，且在视图挂载并配置工作区时最多延迟约 150–500 ms 防抖刷新；隐藏目录/`.git`/`node_modules` 子项、非 Markdown 文件与符号链接不显示；监听失败或超过 MyGo 条目上限时仅记录日志 | 等防抖结束后重试；点 `Refresh`（监听失败/超大目录的回退）；确认扩展名正确且不在隐藏目录/超过 32 层；`node_modules` 只显示目录行不展开 |
| 文件树删除后找不到文件 | 删除经确认后调用 MyGo `Shell.TrashItem` 移入系统回收站/废纸篓，不提供应用内回收站或撤销 | 在系统回收站/废纸篓中恢复；若状态显示 `Delete failed: ...`，条目仍在原处，检查系统回收站是否可用 |
| 文件树无法移动/重命名/删除 | 工作区根、越界、符号链接条目或目标、文件夹移入自身/后代、非 Markdown 文件会被拒绝；宿主缺少回收站/文件管理器/剪贴板能力时对应菜单项禁用；树内移动只允许拖到文件夹/根行 | 查看状态栏或提示面板错误（如 `Move failed: ...`、`Move: ...`、`Rename: ...`）；用 Move to… 输入工作区相对文件夹路径；同名冲突会生成 ` 2`… 而不覆盖；回收站/文件管理器/剪贴板在真实桌面宿主中可用 |
| 图片插入/粘贴/拖放无反应 | Untitled 保存被取消/失败、未选文件、剪贴板无 PNG、表格单元格/网格选区拥有粘贴，或文件超限/格式不支持/不安全 SVG | Untitled 先 Save As（取消看 `Save the document before...`，保存失败看 `Save failed: ...`）；看状态栏 `Insert image failed: ...`；表格内粘贴走单元格/TSV；支持 PNG/JPEG/GIF/WebP/SVG，≤32 MiB（SVG 4 MiB）、单边 16384 px、64M 像素 |
| 表格方向键没移动选区 | 没有有效网格选区、主编辑器选区已移动、或正在单元格编辑/源码模式 | 在单元格按 Esc 留下单格选区，或 Shift+单击/拖动；用 Shift+方向键扩展（7.8） |
| PDF 大纲为空或锚点跳转没反应 | PDF 阅读器未打开目录/大纲侧栏；文档没有 Markdown 标题；`#锚点` 不匹配任何 Markdown 标题（重名需 `-1` 等后缀），或目标只是原始 HTML 标题 | 在阅读器打开大纲/书签面板；用 Markdown `#`/Setext 标题；核对锚点文本或 GitHub 风格 slug（CJK/百分号编码可用）；缺失锚点设计为不产生可点击注释 |
| 导出找不到/失败 | 保存对话框取消/路径不可写/渲染失败 | File > Export to HTML… / Export to PDF…（均无快捷键）弹原生保存对话框，默认 `<文档名>.html` / `<文档名>.pdf`（Untitled 为 `Untitled.html` / `Untitled.pdf`）；取消不写文件，失败显示 `Export failed: <错误>`。PDF 中公式应显示为排版后公式（排版失败或不可渲染 HTML 回退灰底代码块）；块级/行内 HTML 按背景、边框、圆角、flex、`<pre>`、链接与图片排版，带样式行内 HTML 内的 Markdown 显示格式化文本；emoji 以单色矢量显示（ZWJ/国旗/肤色序列按组件），多个脚本/稀有字符有字形，仅未覆盖字符（如大部分 CJK 扩展 B 区）显示 `?`；缺失/远程图片显示 `[image: alt]`，`data:` 需 base64 PNG/JPEG/GIF；Mermaid 失败时回退源码；导出在后台进行，完成后状态栏才更新 |
| 图片只显示 alt 占位 | 文件不存在/相对路径错误/无文档路径/远程 URL/格式不支持（非 PNG/JPEG/GIF）或超尺寸 | 检查相对文档目录路径；不要用 http；转 PNG/JPEG/GIF；`data:` 必须 base64 |
| 图片更新了却还显示旧图 | 请求驱动重查：同尺寸同 mtime 需 2s 冷却后的新请求 | 触发重绘（移动光标/缩放窗口/离开再回来）后等待；新会话最稳 |
| 表格看起来变回 Markdown 源码 | 主编辑器选区与表格块非零重叠，或源码模式 | 点击单元格回网格；普通选区严格落入表格是源码回退路径 |
| 表格右键没有表格项 | 右键不在渲染表格上（或单元格已切换/表格无） | 在单元格上右键；悬停单元格或进入单元格编辑后右键 |
| 表格删除行/列按钮不可用 | 没有活动单元格、选中表头行、表体只剩一行、或只剩一列 | 先单击数据行单元格；表头不可删/至少保留一行一列 |
| Tab 没缩进列表 | 光标不在列表项行、或存在非空选区 | 清空选区并把光标放在列表项行 |
| 有序列表编号没自动重排 | 设计如此：编号是源文字 | 需手动调整编号；Enter 续行增加新编号 |
| 中文粗体/斜体不显示 | 主题/系统字体缺少独立字面 | 更换带 Regular/Bold/Italic 独立字面的字体；应用无字体设置 UI |
| 代码块没颜色 | 语言未知/空/写错别名/缩进代码/Mermaid/含填充制表符 | 用已知语言名；未知语言仍有底色 |
| 引用换行第二行没有左边框 | MyGo beta.14 软换行限制 | 已知上游限制；未 fork MyGo |
| 块级 HTML 没按预期样式显示 | 选择器/属性超出支持子集、规则被更具体/important 规则覆盖，或光标在块内（显示源码） | 查看 6.12 支持列表；移开光标；用内联 style 或 `!important` 验证；不支持 `:hover`/外部 CSS |
| 行内 `br/hr/img`/媒体/SVG 不渲染 | 这些行内标签属于保持源码集合 | 设计限制；表格内规范 `<br>` 作为换行显示、非活动单元格内独立 Markdown/HTML 图片按单元格图片渲染；单行 `<img>` 块有特例 |
| 公式不渲染 | 表格单元格内/空块/未闭合/结尾无换行/非法 TeX/加载中/失败 | 看是否显示为源码；表格内永远源码；非法/失败回退源码；`\text{中文}` 用 Untie 诊断 |
| 公式/图表揭示后点击没反应 | 揭示状态 shield 保护 | 点源码区/用键盘；shield 只在揭示时覆盖本体 |
| Mermaid 显示错误卡 | 语法错误/不支持类型/超时/过大/含 MyGo 不支持的 SVG 元素 | 看卡片文案；语法/不支持类型点击图表揭示源码；其它直接露出源码 |
| Mermaid 最后一个围栏没渲染 | 闭合围栏是文件最后字节且无尾随换行（MyGo beta.14 无法隐藏未终止末行） | 在文件末尾加一个换行后预览；应用不会自动改源 |
| 找不到替换入口 | 平台快捷键不同 | `Ctrl+H`（macOS `Cmd+H`）已接入；另有 `Ctrl/Cmd+Alt+F`；macOS 也可 `Option+Cmd+F` 或 `Cmd+Shift+H` |
| 查找结果包含看不到的标记 | 查找在源缓冲区文本上执行 | 预期行为；搜索定位时通过选择/揭示显示源码 |
| 自定义主题色板/字体族/快捷键设置 | 当前没有用户自定义 UI | 原生 Settings 对话框提供 System/Light/Dark 及 10 套命名编码主题预设、正文字号 10–32 DIP、缩放、侧栏与工作区/会话摘要；无用户自定义主题、字体族或快捷键编辑器 |
| 启动/保存/导出/恢复失败但看不到错误 | Windows GUI 构建（`-H=windowsgui`）隐藏 stderr；瞬时状态消息已消失 | 查看 `<userData>/logs/paper.log`，或使用 View > Open Log Folder 打开日志目录、View > Copy Diagnostics 复制版本/OS/日志路径摘要；详见 16.3 |

### 16.3 本地诊断日志

- **位置**：`<userData>/logs/paper.log`，其中 `<userData>` 是 MyGo 的 `PathUserData`（与 `settings.json` 同一用户数据目录；Linux/Windows 通常为 `<UserConfigDir>/Paper`，macOS 为 `~/Library/Application Support/Paper`）。POSIX 平台上日志目录尽量收紧为 `0700`、文件为 `0600`（Windows 不强制这些模式位）。
- **轮转与上限**：单个日志文件上限 **1 MiB**；下一次写入会超过上限时，当前文件重命名为 `paper.log.1` 并新建当前日志，只保留这一个备份（目录总计约 2 MiB）。单条超过上限的日志会截断到上限。目标文件无法重命名时退化为截断当前文件。
- **写入方式**：标准库 `log` 输出被重定向到内部线程安全 logger，每条日志同时写入 **stderr** 与日志文件，因此原有失败日志仍出现在终端，同时可在日志文件中找回。启动时记录一行构建版本、OS/架构、数据目录与日志路径；正常退出记录 `paper: exit`。日志初始化之后的主流程由 `runWithLogging` 包裹：先注册关闭日志文件的 defer、再注册 recover defer，LIFO 顺序保证主 goroutine 未捕获 panic 在 `paper.log` 仍打开时先写入 `paper: panic` 与完整堆栈，再关闭文件并重新抛出（便于 Windows 隐藏 stderr 时保留堆栈）。日志初始化前的 panic（CLI 参数校验/路径解析）及其他 goroutine 的 panic 仍只输出到 stderr，不写入日志文件；CLI `checkFiles` 对缺失/目录/不支持扩展名的错误同样发生在日志初始化前，仅 stderr。
- **会记录的失败**：恢复 keeper/store/restore 及恢复副本导入失败、打开/读取失败、保存/Save As 失败、HTML/PDF 导出失败、图片选择/导入/粘贴失败、设置读写失败、诊断菜单动作失败。记录的是错误文本与相关路径，不包含文档源文本/缓冲区内容、剪贴板内容或密钥。
- **不联网**：日志仅保存在本机，没有遥测、上传或自动错误报告；需要反馈问题时由用户手动从 View > Open Log Folder 获取日志或从 View > Copy Diagnostics 复制摘要。
- **不可写时**：日志目录/文件无法创建或打开、或写入中途失败时，logger 关闭文件写入并继续仅输出到 stderr，不阻塞启动或编辑；`Copy Diagnostics` 会显示日志状态为 unavailable 及原因。
- **菜单入口**：View 菜单末尾（Toggle Full Screen 之后的独立分隔线后）提供 `Open Log Folder`（先确认日志初始化无错误且日志目录确为存在的目录，再经 `mygo.Shell.OpenPath` 打开；成功状态 `Opened log folder`，日志不可用/目录缺失或被同名文件占用时 `Open log folder failed: log folder unavailable` 且不调用系统 opener，系统 opener 错误显示 `Open log folder failed: <原因>` 并记录日志）与 `Copy Diagnostics`（经 `mygo.Clipboard.Write` 复制纯文本摘要：应用版本、OS、架构、Go 版本、日志文件路径与日志状态；成功 `Diagnostics copied`，失败 `Copy diagnostics failed: <原因>` 并记录日志）。两者均无快捷键，不包含工作区路径、已打开文档名或文档内容。
- **Windows GUI**：`-H=windowsgui` 构建仍隐藏控制台/stderr，但日志文件照常写入，可用 View > Open Log Folder 打开；真实 Windows 窗口下的菜单/文件管理器/剪贴板行为仍需人工验证（见 `docs/TESTING.md`）。

---

## 17. 已知限制清单

> 这些限制是当前代码与决策的既定边界，不是文档遗漏。部分在对应章节已述，此处按类别汇总。

### 17.1 应用、文件与桌面集成

- 单窗口文档标签页已实现（顶部标签栏横向滚动 + `All Tabs` 溢出菜单、拖动重排与 View > Move Tab Left/Right、关闭 `×` 与新建 `+` 固定居中按钮）；会话仅保存文件型标签路径与活动索引（不保存未保存缓冲区文本），Untitled 标签不进入会话、不可重开（编辑中的 Untitled 草稿由 `internal/recovery` 崩溃恢复，≤1 MiB）；CLI 文件参数优先并覆盖旧会话；Quick Open 每次最多扫描 200 个工作区 Markdown 文件且不监视目录；重开栈最多 20 条且不跨启动保留；拖动没有拖影/落点线；Save As 与文件树文件重命名强制 Markdown 扩展名并拒绝重复打开路径。没有通用分屏（仅 Mermaid 全屏查看器的左右源码/预览分栏；双窗格协调、活动窗格路由、会话/恢复身份与各交互子系统适配属于较大的架构改动，ADR 0051 记录其延期评估）、跨窗口标签或标签拖出成新窗口；侧栏的 Outline/Files 标签是侧栏面板而非文档标签。
- **Focus Mode / Typewriter Mode 限制**（已实现，`F8`/`F9`，持久化 `focusMode`/`typewriter`，旧文件默认关闭）：Focus Mode 只通过 `SemanticTokens` 改变**编辑器文本**的字形颜色（固定 38% 不透明度，无句子级聚焦/强度设置）；表格与原生 HTML 块由 `editor.Blocks` 控件绘制，和图片、Mermaid/数学块、任务复选框等嵌入控件一样不弱化、保持完整对比度；活动块内 fenced diff 删除行与弱化 token 共用 `TokenDeleted` 槽而显得弱化；Source Code Mode 只输出弱化补集、没有语法着色；链接语义色只保留在活动块内；链接引用定义行、告警标记行与脚注定义标记行（含仅含定义/脚注文档）按对应节点整行保持活动，空行平局取源位置较早候选。Typewriter Mode 受滚动边界夹取（文档首尾可能无法居中），在活动表格单元格/网格选区、IME 组合期间、Mermaid 全屏/图片查看器/设置/窗口提示弹窗与 Quick Open 打开时暂停居中；结束单元格、清除表格网格选区或关闭这些弹窗/Quick Open/设置后通过唤醒信号在下一帧自动恢复居中（不需要下一次输入/选择）；滚动/指针拖动不会强制回中；关闭时停止当前居中动画并恢复普通最小揭示滚动；两种模式都不修改源码、选区、撤销、复制/查找或 IME 文本。
- 没有用户自定义主题色板、字体族或快捷键编辑器；主题由原生 Settings 对话框在跟随系统/浅色/深色及 10 套命名编码主题预设间切换（ADR 0054，固定离线配色，不支持用户自定义配色）；有原生 Settings 对话框（`Cmd/Ctrl+,` 或 File > Settings…）设置外观、正文字号 10–32 DIP、缩放 0.5–3、侧栏开关与界面语言（跟随系统/English/简体中文），并持久化到 `settings.json`；没有独立窗口的分屏或每窗口偏好。
- 界面语言仅支持 English 与简体中文（`zh-Hans`；所有中文变体如 `zh_CN`/`zh-Hant` 归一为简体，其他系统首选语言回退 English；无 RTL、复数或区域数字/日期格式）。已本地化菜单、对话框/提示/状态、标签栏/侧栏/大纲/状态栏、文件树与工作区操作、表格、图片查看器、数学/HTML/Mermaid 标签、诊断、导出/PDF/打印预览对话框与 Quick Open；CLI 用法/错误、日志、导出文档正文/标题/脚注/元数据和部分底层 OS/工作区/资产错误详情仍为英文（状态前缀已本地化），`cellPiecesDisplayText` 的 `Image` 回退保持英文。MyGo 自带控件/原生对话框的本地化依赖 MyGo `locales/zh-Hans` 与 `SetLocale`；真实窗口中的中文菜单/控件/IME/辅助技术显示仍待人工验证。
- 没有应用内回收站/文件系统撤销：Workspace/上下文菜单的 Delete… 经原生确认（Move to Trash）后调用 MyGo `Shell.TrashItem` 移入系统回收站/废纸篓，恢复需使用系统回收站；宿主不支持或回收站失败时保持原状并报告 `Delete failed: ...`，不会回退到永久删除。文件树是递归快照（深度上限 32、无懒加载），工作区监听只在视图挂载且配置工作区时运行（150 ms 防抖，忽略隐藏项/.git/node_modules 子项/非 Markdown，符号链接不跟随，但 node_modules 目录行本身仍被监听且大小写不敏感），超大目录或监听失败时仍需手动 Refresh；工作区根被删除后监听结束并记录日志，重建根后需通过手动 Refresh/同根偏好更新/新标签/重新挂载重启监听；移动/重命名保留未解决的 Conflict/Deleted 状态与保存基线（Save 仍弹覆盖确认），恢复副本迁移失败时保留旧 sidecar；不支持多选/批量移动或删除、应用内回收站列表或跨文件系统移动；树内拖动仅指针拖动（无自定义拖影/落点动画，只有目标文件夹行高亮），键盘替代为 Move to… 提示；原生 Workspace 菜单无动态禁用态（缺少工作区/选中条目时在状态栏报告），右键/面板上下文菜单提供禁用态与说明。
- 导出只有独立 HTML 与 A4 PDF（File > Export to HTML… / Export to PDF…，均无快捷键）；没有 Markdown/图片导出或 OS 原生打印对话框。File > Print (PDF Preview)…（`CmdOrCtrl+Shift+P`）是打印预览回退（15.9）：后台生成临时 A4 PDF 后交给系统 PDF 查看器打开打印，不是原生打印对话框；没有应用内预览窗格/纸张/方向/份数/批量打印选项，输出继承 15.7/17.1 的全部 PDF 限制；无活动单元格时快照只读，存在带挂起文本的活动表格单元格时先按 Save/PDF 导出语义提交为一个普通可撤销编辑再取只读快照；失败删除临时目录，成功保留供查看器读取，之后成功打印按 24 小时/最多 8 份清理 `paper-print-*` 临时目录（不触碰其他目录）；系统 opener 不可用时失败并清理，且不会改用网络/WebView/JS。
- HTML 导出限制：复用 `internal/htmlcss` 子集但只输出白名单标签/属性与计算后内联样式（不输出用户 `<style>` 文本；不支持/活动标签回退转义源码；跨独立行内 HTML span 的后代选择器不匹配；行内块级标签带样式时映射为 `span`；默认 `display:block/inline` 省略以保留列表/表格浏览器布局；`mark`/`sup`/`sub`/`u`/`ins` 不应用计算样式）；`data:` 图片 URL 仍被拒绝，raw HTML 图片不内嵌；数学可恢复诊断显示为错误/占位字形而非回退 TeX，空显示公式输出空 `code` 的 `math-error` 回退，未闭合/末尾无换行的显示公式保持转义源码，无 MathML；Mermaid 为固定浅色主题静态 SVG（不随暗色模式切换），经严格 SVG 白名单清洗，失败/不支持/超时/超限/末尾无换行（含引用/列表内）回退转义围栏源码；代码高亮仅覆盖 MyGo 分词器已知语言；`lang` 默认 `en` 不自动检测（API 可用 `Options.Lang`）；不包含原生打印/图片导出、模板/主题选项或批量导出。
- PDF 导出限制（Print (PDF Preview)… 复用同一 A4 管线，同样受这些限制）：HTML/CSS 只支持编辑器 `internal/htmlcss` 子集（无外部 CSS/媒体查询/状态伪类/伪元素/完整 grid/绝对定位/flex-wrap，HTML 表格按块流，`<details>` 不交互，脚本不执行；超过一页高的行内样式盒不拆分；不可渲染非样式块回退代码块）；图片支持本地 PNG/JPEG/GIF/WebP 与 base64 `data:image/png|jpeg|gif|webp` URL（块级与行内 Markdown 图片、HTML `<img>` 均嵌入；栅格源统一先检查单边 ≤16384 px/总像素 ≤64M，超限回退 alt；SVG 不嵌入，回退 alt），远程 URL、未保存文档的相对路径或畸形/缺失图片显示 `[image: alt]`；不做 GSUB/GPOS 整形或双向重排，阿拉伯/印度等复杂文字不连写、从右向左文字不重排、emoji ZWJ/家庭/国旗/肤色序列按组件字形显示（ZWJ/变体选择符丢弃），emoji 为单色矢量；未覆盖字符（如大部分 CJK 扩展 B 区）替换为 `?`，非 BMP 重映射字符抽取为 PUA；拉丁粗体为真实字形、其它粗体为描边模拟、斜体为倾斜变换，代码高亮仅覆盖 MyGo 内置分词语言（未知语言纯等宽）；Mermaid 以 8× 高分辨率栅格 PNG 居中缩放嵌入（非矢量）并在失败时回退代码块；A4 固定版面，无纸张/方向/打印对话框/批量导出选项；PDF 大纲/书签只覆盖 Markdown 标题（原始 HTML `<h1>`–`<h6>` 与脚注定义内标题不书签），没有印刷目录页，缺失 `#锚点` 不产生跳转注释；内部跳转只支持同文档 `#fragment`，相对文件链接在 PDF 中不动作（编辑器本地文件链接规则见 6.4）；渲染与写盘在后台执行，但保存对话框仍在 UI 线程。
- 文件读写（仅显式保存或提示保存）、关闭/退出提示（无后台自动保存；`workbench` 对每个已编辑标签逐个弹保存/放弃/取消）、冲突/只读/删除提示与恢复副本由单窗口 `workbench` 与 `internal/recovery` 管理（ADR 0042/0044）；MyGo `Documents` 多窗口控制器不再使用；恢复副本覆盖文件型标签与已编辑 Untitled 草稿（Untitled 上限 1 MiB，空/未修改/非法草稿不存，变为不可存储时下一次 keeper tick（≤200 ms）清除旧副本）；`internal/recovery` 同时负责旧版恢复副本的启动一次性导入。
- 本地诊断日志为纯文本（标准 `log` 时间戳），只保留当前文件与一个 `paper.log.1` 备份，无应用内日志查看器、日志级别、按日轮转或额外保留策略；日志写入失败时回退为仅 stderr，不阻塞启动。日志只写本机（无网络/遥测），不包含文档内容、剪贴板内容或密钥，但会包含文件路径与错误文本；分享日志前请自行检查路径等本地信息。
- 不做 BOM/编码转换：文件按字节读取为 UTF-8；非 UTF-8 内容不保证正常显示。应用级复制的文本来自 LF 快照，CRLF/CR 文件的复制换行会规范化为 LF；保存则逐行保留原行尾。
- 发布包提供 Linux `.deb`/`.rpm`/AppImage/tar.gz、macOS universal `.dmg`（`Paper.app`）和 Windows NSIS 安装程序；可通过 `File > Check for Updates…`（中文：`文件 > 检查更新…`）在应用内检查更新（支持版本说明、下载、安装与重启），DEB/RPM 由 APT/DNF 更新，不应用内自我更新。安装步骤与首次打开提示见 [INSTALL.md](INSTALL.md)，发布与更新签名说明见 [RELEASE.md](RELEASE.md)。

### 17.2 解析与性能

- 每次源变化完整重新解析（无状态增量解析，ADR 0016 推迟）；1 MB 文档解析约 86 MB 分配，大文档可能每次编辑停顿数十毫秒级。
- 仅在源版本不变时复用解析结果与派生缓存（选区/光标移动不重新解析）；没有跨启动解析缓存。
- 解析器为 MyGo 内置实现，本应用不是 CommonMark 一致性认证；模糊测试验证的是本应用不变量（区间、顺序、重叠、投影不变量），不是语法符合度。
- 代码高亮首次构建在 UI 线程同步执行；超大代码块可能瞬时卡顿。

### 17.3 预览与语法

- 揭示粒度为 span 级；没有行级/块级揭示模式选项（代码保留但未暴露）。
- 粗体/斜体/删除线/行内代码 15 种组合完整支持；没有用户自定义主题、颜色或字体设置（内置系统/浅色/深色及命名编码主题预设）；行内 face 使用 token 默认颜色（正文 `Palette.Text`，代码组合用代码色 + 等宽）。链接标签（Markdown 可见标签与成对 raw HTML `<a href>` 内部文本）以当前主题链接色叠加显示（System/Light 为 `#0969da`，Dark 为 `#58a6ff`，命名主题使用各自 `themeSpec.link` 色），粗体/斜体/删除线/行内代码组合保持，活动单元格/Source Code Mode 显示源码时不着色；HTML/PDF 导出链接颜色不变。MyGo 定义链接的 `TokenLink` 槽也使用当前主题链接色（供 Ctrl/Cmd 悬停手型指针与下划线），斜体+删除线+行内代码组合在非链接范围由 `TokenCode` 语义覆盖保持代码色。**手型指针与下划线限制**：整条链接标签显示链接色下划线（`DrawOver` 按标签 run 绘制并合并格式化 run；Source Code Mode 覆盖整段链接源码）；手型仍按 MyGo 定义链接的词判定，仅链接标签的词/CJK 字符显示手型，标签内空格/标点保持 I-beam（整条标签仍有下划线）；非活动表格单元格与右浮动派生段落中的链接不显示手型/下划线（需先点击进入编辑/揭示源码）。
- 本地文件链接仅打开磁盘上已存在的路径（`.md`/`.markdown` 标签 + `#标题`，目录/其它文件交给系统 opener）；Untitled 相对链接、缺失路径、无 host 或系统 opener 失败报告 `Open failed: ...`，`?query` 忽略，`file://` 非本机 host 与未知 scheme 不动作。
- 下划线（`<u>/<ins>`）只支持简单纯文本 inner；与粗体/斜体/删除线/行内代码的组合受 MyGo 25 个 `TokenKind` 限制无法同时渲染（15 个组合槽 + 8 个代码高亮类别 + `TokenText` + 备用 `TokenInvalid` 已满），编辑器显示下划线时其它面丢失；非活动表格单元格由 RichText 可叠加，活动单元格受同一限制。
- Source Code Mode 清空全部投影、替换、块、行样式、行背景、文本背景与 token face，因此显示纯源码，**没有 Markdown/代码语法着色**，也不保留标题字号或引用条；切换不改源码，切换时先退出活动表格单元格并清空表格多单元格选区。源码模式下 `tableSelectionValid` 为 false，Cmd+C/X/V、Backspace/Delete、Paste Plain、InputCommand 与菜单/上下文菜单全部走源码编辑器；退出后不恢复旧选区。
- 引用块的软换行左边框仅画在源行第一视觉行（MyGo `wrapIndent` 限制）；懒续行、列表内四空格字面 `>`、引用内分隔线、任务开头引用的续行无正确边框/对齐；引用文字弱化已实现。
- 列表项首块为围栏/表格时，整行替换优先可能吞掉 bullet/任务复选框；`- [ ]` 在行尾未完成（如无尾随空格）可能保持源码；任务名相同且状态相同时无障碍标签重复。
- 无序列表 bullet 渲染为 `• `，不隐藏源字节但改变外观；有序列表编号保持源文字且不自动重排。
- Setext 多行标题只能在最后一行行尾/下划线行尾打开新块；不支持在结构 marker 内部用 `Ctrl/Cmd+Enter` 拆分。
- 脚注、GitHub 提示块、front matter 与 `[TOC]` 的专属预览/交互见 6.16 与 ADR 0050；提及、议题引用等 MyGo Default 扩展仍没有专属预览/交互，按普通文本或源码呈现。扩展限制：脚注标签不能含空白、重复定义仅首条生效、未引用定义不导出、PDF 脚注引用不可点击且无回链；脚注编号与导出渲染顺序一致（正文引用优先，再按已编号标签处理首个定义内容；未引用/重复定义及其内部引用保持未编号且不影响其它编号）；嵌套脚注引用继续编号并渲染（循环引用复用编号）；标题内脚注引用以编号进入大纲/TOC/标题，脚注定义内标题不进入大纲/TOC/PDF 书签；未编号引用渲染复制为 `*`；front matter 仅解析单行顶层 `title`（无 YAML/TOML 依赖；三引号/块标量/未闭合引号不解析，尾随注释忽略），编辑器最多显示 20 行元数据卡片，EOF 无尾随换行时保持源码；`[TOC]` 仅顶层独立段落生效，PDF 空标题目录项不可点击；表格单元格内脚注引用保持源码（导出仍渲染）；仅标记无正文或缩进代码标记的引用块保持普通引用。
- 缩进代码块（4 空格）保持源码，没有围栏隐藏/高亮/底色。
- 数学扩展 `ExtDollarMath` 作用于整个文档：某些单美元成对文本在 MyGo 货币启发式下可能被解释为公式；转义/代码 span 可避免。

### 17.4 HTML、实体、硬换行

- **HTML/CSS 仅支持原生子集**（ADR 0032 及修正案）：块级 HTML 与带样式/命中规则的行内 HTML 原生渲染；支持标签/类/ID/复合/后代/子/相邻兄弟 `+`/通用兄弟 `~`/逗号选择器、属性选择器 `[attr]` 与 `= ~= |= ^= $= *=`（可选 `i`）、结构伪类 `:first-child/:last-child/:only-child/:nth-child(an+b)` 与受限 `:not()`、普通/内联/`!important` 级联、首 `font-family` 继承、行内根边框/圆角；不支持 `:hover` 等状态伪类、伪元素、媒体查询、外部样式表、完整 CSS grid/flex 引擎、行内样式对象换行、行内 `width/height/flex`、嵌套行内边框、属性选择器 `s` 标志；未知字体族回退主题字体，百分比盒间距/圆角按编辑器内容宽计算。
- `<script>` 不执行，事件处理器不生效，`javascript:`/`expression()`/`url()`/`@import` 被忽略；不加载外部 CSS、不使用 WebView/HTML 渲染器/JS 运行时；`<style>` 只参与样式计算不绘制；`<details>` 渲染为块但不交互折叠。
- 行内 `br/hr/input/audio/video/svg/picture/object/script/style` 等仍保持源码并可能让后续子树处于 source-only 上下文；可选结束标签可能让上下文延续比预期更久；`<img>` 在空 `src`/跨行/source-only 容器内保持源码，其余行内单行 `<img>` 走行内图片路径（见 9.2），唯一独立行 `<img>` 块被提升为块级图片（9.1），可渲染块级 HTML 块内部的 `<img>` 原生绘制（按 `src`/`alt`/`title`、尺寸属性/样式/ `max-width` 与 `align`，加载中/缺失/远程显示 alt 回退，块高异步更新）；表格非活动单元格内独立 Markdown/HTML 图片是例外（见 7.1 与 ADR 0030 修正案）。
- HTML 呈现属性 `align` 映射为文本/盒对齐，`img` 的 `width`/`height` 属性与 CSS `max-width` 参与图片尺寸；`max-width` 只影响图片尺寸，其他盒子不应用；HTML 块内（容器内部）的图片不支持浮动/文字环绕或点击打开链接；独立 raw HTML 块 `<img>` 右对齐且后接单个顶层段落时的左文右图浮动见 6.11 与 9.2。
- `<mark>` 只用固定黄色背景 `rgba(255,214,0,0.35)`；`<sup>/<sub>` 仅简单纯文本配对生效，嵌套/实体/换行/不匹配按普通行内 HTML/源码处理，活动表格单元格显示普通基线文本；表格单元格内实体非活动状态保持源码。
- 行内普通标签属性不生成交互元素（`<a>` 不变成可点击链接）；脚本/外部资源不加载；HTML 导出复用 `internal/htmlcss` 子集但只输出白名单标签/属性与计算后的内联样式（不输出用户 `<style>` 文本，不支持/活动标签回退转义源码；`mark`/`sup`/`sub`/`u`/`ins` 与编辑器投影一致不应用计算样式；见 15.6 与 ADR 0047），与编辑器原生预览的渲染细节不同。

### 17.5 图片

- 仅独占一行段落的图片或单图片链接成为块图；混排行内、标题/列表/引用文本内、强调内和链接包裹的图片作为行内图片显示为单个编辑器行高的原生对象（不放大、按行高缩小、raw HTML `width`/`height`/`max-width` 只作上界；高图被行高限制，极宽图宽度可超过行高；不换行）；标题行内图片使用标题行高。行内图片的加载中/缺失/远程/不支持占位为 alt chip，链接包裹可点击打开链接，普通行内图片点击穿透到文本/光标；光标触及源码区间显示精确源码。表格非活动单元格内的 Markdown/独立 HTML 图片显示为原生单元格图片，活动单元格中仍为源码；单个 raw HTML `<img>` 行块支持 `width`/`height`/`align`/`style`/内联 `max-width`，右对齐时对紧随的一个顶层段落做左文右图浮动（见 9.2），可渲染 HTML 块内的 `<img>` 也原生绘制并共享 loader/缓存/重查；行内 `<img>` 的空 `src`/跨行/source-only 容器形式保持源码。
- 渲染格式支持 PNG/JPEG/GIF（首帧）/WebP 与 SVG；不支持 BMP/TIFF；SVG 由 MyGo 原生解析并先经 `ValidateSVG`：仅 UTF-8，拒绝 script/foreignObject/事件属性/外部 URL/非片段 `url(...)`/尾随内容/第二个根，递归校验嵌套 `data:image/svg+xml`（深度 4、共享 4 MiB），MyGo 不支持的特性回退 alt；不联网，远程 URL 显示占位；`data:` 仅 base64（可含 WebP/SVG）。源尺寸上限 16384 px/边、64 Mi 像素；解码最长边 4096 px；超限/坏图/不安全或不支持的 SVG 显示占位。PDF 导出同样对栅格图（含 WebP）执行 16384/边与 64M 像素上限。
- 图片缓存是进程生命周期；文件变化依赖请求驱动的 stamp 检查（同尺寸同 mtime 需 2 秒冷却后的后续请求做 SHA-256 校验）；无文件系统 watcher，空闲窗口不轮询；`data:` 不重查。
- 带链接图片点击打开链接而不是揭示源码；无链接图片点击才进入源码编辑；窗口很窄时按编辑器列宽适配（单元格编辑期间暂缓重排）。就绪块级与右浮动块图片在图片自身右上角有紧凑 `⤢` 查看器按钮（不改变图片中心点击行为/链接）；按钮仅通过指针点击或 AT press 操作激活（Tab/Enter 仍由编辑器处理，无专用快捷键），显示尺寸任一边 <20 DIP 的极小图片隐藏按钮；查看器支持缩放（0.5–4×）/Fit/平移/滚轮/捏合/双击/键盘与 Esc/Close/背景关闭（见 9.2），窗口缩放时 Fit 视图自动重新适配；只覆盖块级与浮动块图片，不含行内、表格单元格或 HTML 块内图片；查看操作不改源、选区或撤销历史。HTML 块内图片加载中/缺失/不支持/远程显示 alt 文本回退，不支持浮动/文字环绕或点击打开链接；HTML 块源码揭示时只显示源码，不叠加图片。
- 右浮动仅支持右对齐独立 raw HTML 块 `<img>`（`align="right"` 或内联 `text-align:right`）后仅隔空行紧跟一个顶层普通段落；左/居中对齐、后续是标题/列表/引用/表格/围栏/HTML 块、多个段落或另一块图均不浮动。浮动段落是派生只读 `RichText`（内部链接蓝色但不可点击），点击/选区触及一起揭示图片行与整段源码；图片加载前按请求尺寸或 96×96 占位，加载后重排，最小保留 160 DIP 文字宽与 16 DIP 间隔。
- 插入/粘贴/拖放限制：支持 PNG/JPEG/GIF/WebP/SVG，≤32 MiB（SVG 4 MiB）、单边 16384 px、64M 像素；剪贴板只读 PNG 表示、无 JPEG/GIF/WebP 回退、不从 HTML/URL 提取；拖放图片插入当前选区而非落点坐标；绑定工作台的 Untitled 先走 Save As 取得路径（取消/失败不改源；无宿主报 save-first）；多图部分失败回滚本批新复制的 `assets/` 文件（回滚错误追加到状态），撤销/重做保留已复制文件（无自动孤儿清理）；没有图片裁剪/字幕/alt 编辑 UI、资源管理或孤儿清理 UI；没有拖到文件树；相对路径在 Save As 后跟随新文档路径（新插入时解析）。

### 17.6 数学

- 表格单元格内公式保持源码。
- 内嵌 STIX Two Math 无 CJK 字形，`\text{中文}` 等走 Untie 可见恢复/诊断，不自动回退系统中文字体。
- 行内高公式只占一行高度不扩行盒；显示块无高度夹取/内部滚动；加载中行内公式保持源码可见；失败无错误卡片直接回退源码。
- 开放/空/闭合行在 EOF 无尾随换行的显示块保持源码；行内 `$$...$$` 解析为 display 标志的内联对象但仍按行内绘制。
- 缓存按条目数 128 限制（非字节），当前帧固定项可能让同屏很多公式暂时超界；关闭窗口取消 worker 但不 join；无跨启动缓存。
- 仅 TeX 方言（Untie 支持范围）；无公式源码映射/光标内定位编辑、无交互式选择子表达式、无公式编号/引用、无持久公式设置。

### 17.7 Mermaid

- 后端声明 33 种类型，自动化集成测试覆盖 12 种常见类型；其余取决于 Pele/MyGo SVG 支持，失败走卡片/源码回退；不同渲染器/版本可能存在方言/像素差异（Pele 目标 Mermaid 12.1.0）。
- 不支持可点击图表节点/链接；点击图表只用于揭示源码或缩放平移交互。
- **EOF 围栏限制**：闭合围栏位于文件末尾且无尾随换行时整块保持源码。这是已验证的 MyGo beta.14 上游限制——解析器已识别闭合 `CodeBlock`，但编辑器 `replacedLines` 无法隐藏未终止的最后一行，投影因此回退普通围栏源码（ADR 0018 修正案及三项回归测试）。在末尾补一个换行即可预览；应用不会为渲染改源。空块保持源码。
- 图表最大显示宽 640 或编辑器列宽，高最多视口 55%；没有内部滚动/导出 PNG/SVG 菜单（PNG 后端格式在接口中保留但未实现）；渲染立即异步刷新、无防抖。就绪图表编辑时只显示源码（就地揭示）；加载/错误卡片保留卡片与下方源码。
- 缩放/平移/全屏状态按源码内容在会话内保存，不持久化；内联放大可暂时超过视口高度（随文档滚动，Fit 恢复）；全屏查看器为左右分栏：左栏通过共享源缓冲区的第二 `editor.State` 编辑完整围栏源码（含开闭围栏与列表/引用容器前缀，共享撤销历史、CJK IME），右栏铺满右侧预览舞台并支持指针锚定滚轮/捏合缩放、滚轮平移、双击切换与（预览聚焦时）键盘操作；仅打开/关闭/缩放/平移/Fit 等查看操作不改源码/正文选区/撤销历史；全屏左栏隐藏围栏外源码时可能在无末尾换行的最后一行底部留下一个空白行，光标/选区被夹在 `end-1` 等可见边界内，默认键位的边缘删除/移动/连接与 Copy/Cut 不触碰隐藏行（直接 `State.Run` 或自定义绑定绕过 OnInput 守卫不属于支持路径）；全屏打开期间不支持程序化外部编辑的窗口锚定；可访问 `Value` 仅报告可见窗口且不带 `LineBoxes`，`TextForRange` 仍读全缓冲区（MyGo beta.14 上游限制）；当前帧固定缓存条目可能超过 64 项/32 MiB 上限；关闭窗口不 join 渲染线程（可能等到渲染自身超时释放）。
- 没有 Mermaid 代码折叠/大纲集成以外的导出；图表根据主题重绘但不提供单独主题设置。

### 17.8 表格

- 表格必须在源码中保持 GFM 语法；自定义列宽、默认展开/折叠状态只是会话 UI 状态，不写入 Markdown（Reload 后恢复默认完全展开）。
- 列宽/滚动/行/列拖拽手柄仍仅指针操作；键盘提供网格选区导航/扩展、行内有界 Tab/Home/End、全表选择、Enter 编辑、Esc 清除与 TSV 复制/剪切/粘贴/清空（7.8），但**不跨表**、没有键盘列宽调整或行/列重排快捷键、`Tab` 不换行到下一行、没有展开/折叠快捷键、没有帮助浮层，`Cmd/Ctrl+方向键` 组合键仍交给编辑器/宿主。
- 行/列拖拽重排仅表体行与列，表头固定不可拖；活动表头单元格不显示拖拽/调整手柄；自定义列宽按表首行行号记录，行移动或列数改变后重置；拖拽不跨表。没有合并单元格（GFM 无此语法）。
- 表格块高由内容自动测量，**默认完全展开**（显示全部行，不夹取；仍保留横向内部滚动）；每张表可在会话内用 `Collapse table` 折叠为最高 280 DIP（约 10 个单行行高）的内部滚动视口，再用 `Expand table` 恢复全部行；状态按表首行行号记录，首行行号改变、Reload 或重启后恢复默认展开；行最小高 28 DIP、多行/换行/图片时自动增长并在加载后重排。非活动与活动单元格都显示规范 `<br>` 换行与软换行；但 `<br/>`/`<BR>`/`<br />` 等其它拼写以及代码 span 内 `<br>` 仍按源文本显示，只有规范 `<br>`（代码 span 外）被解码；单元格内联数学公式保持源码；非活动单元格的 Markdown 图片（含引用式/链接包裹）与独立原始 HTML `<img>` 渲染为原生行内图片（默认适配单元格内容宽并保持比例；HTML `width`/`height` 属性与内联 style 宽高、百分比宽遵循，百分比高忽略；source-only 容器/空 `src`/代码 span 内保持源码；活动单元格仍编辑源语法）。
- 单元格局部解析隔离：文档级原始 HTML/某些上下文不进入单元格；数学在单元格内不渲染；活动单元格内 `<sup>/<sub>` 不偏移；定义仅通过 `DefinitionsText` 注入。
- 工具栏始终显示，不提供隐藏；单元格内容含制表符时 TSV 剪贴板分隔存在歧义；粘贴/插入列扩展保留现有前缀、外管与可恢复的分隔行拼写。任务列表前缀表格受支持；失效选区会被丢弃并让命令落回文档编辑器；无 UI 上下文时复制/剪切/粘贴报告 `Copy failed: clipboard unavailable` / `Paste failed: clipboard unavailable` 且不改状态；空/仅换行剪贴板粘贴为 no-op 并保留选区。
- 行/列移动保持原始空格、管道、每行外框写法、分隔行 token、引用/列表/任务列表前缀与位置性行尾（ADR 0031）；只有短行必须新生成中间/前导单元格时，该行新增位置使用标准单空格填充，只在已有槽位间移动时 padding 不动（紧凑短行可逐字节往返）。`finalizeRawTableRow` 为紧凑/无外管/紧邻管道内容补齐必需外管或反斜杠安全空格，这类最小修复后反向移动保持结构与值但不保证字节还原。`InsertTableColumn` 现按 raw 槽位保留已有行/分隔行拼写（可恢复时）；`InsertTableRow`、`DeleteTableColumn`、`SetTableColumnAlign` 仍生成规范行/分隔行内容语法（保留前缀/外管与行尾）。
- Source Code Mode 下多单元格表格选区失效并被清空，复制/剪切/粘贴/删除/菜单都作用于可见源码编辑器；退出源码模式不会恢复旧选区。EOF 无尾换行时删除最后一个表体行或表尾表格会连同前一行完整 LF/CRLF/CR 行尾移除并保留前一行文本，不留孤立 CR/LF；表格位于文档首行时删除到 EOF。
- 主编辑器选区与表格重叠时回退为源码视图，可能与网格编辑状态切换；没有独立表格属性面板或合并单元格/公式排版等扩展（GFM 本身无合并单元格）。活动单元格插入图片/斜体等走单元格范围，不会意外改写隐藏的表格源码。

### 17.9 代码高亮、查找、大纲、文件树、无障碍与平台

- 代码高亮语言/颜色由 MyGo 决定；未知语言仅底色；未识别/含填充制表符/缩进代码保持普通等宽；无自定义语言/颜色。
- 查找/替换的正则方言、Unicode 大小写等细节以 MyGo 编辑器实现为准；查找作用于源缓冲区（隐藏标记也参与），不是渲染文本搜索。
- 侧栏可见性、当前标签与宽度（`sidebarVisible`/`sidebarTab`/`sidebarWidth`，默认 220、可拖 140–480）、文件型标签会话（`sessionTabs`/`sessionActive`）持久化到 `settings.json`；所选大纲行仍为会话级，离开或隐藏 Outline 标签时清空。行号作为键，结构性编辑可能使已选大纲项偏移；侧栏视觉缩进而非无障碍树层级（行带级别信息）；极窄窗口下状态栏文件名/行列可能被省略到不可见。
- 文件树状态（工作区）持久化；侧栏当前标签随偏好持久化，树的展开状态、选中行/重命名目标、滚动位置是会话级；工作区目录不存在/不可读时显示错误空状态而不是崩溃；`.git`/`node_modules` 不展开，超过 32 层不加载。
- 表情短代码仅在正文/单个空选区触发，名称表固定，最多 32 字节；代码内保持字面；表格单元格内不触发（由单元格编辑器输入）。
- 设置文件损坏时只记日志并回退默认值，本次运行中的偏好修改仍会尝试写回新文件；无法确定用户数据目录时设置无法持久化（仍使用内存默认值）。
- 真实窗口人工验证矩阵（各平台 IME、系统剪贴板图片、真实 Ctrl/Cmd+click、辅助技术朗读、崩溃/强杀恢复、关闭/退出保存提示、菜单/对话框、文件拖放、全屏、明暗主题视觉）仍需人工执行；CI 的无头 `ui.Tester` 不能替代真实桌面/无障碍/OS 集成验证。
- 本次交付环境为 Linux；macOS/Windows 的菜单/对话框/文件打开事件/全屏/快捷键与回收站行为由同一 Go/MyGo 代码与平台键位表推导，未在本机真实窗口逐项验证。发布包使用 MyGo 原生打包生成，应用内更新使用 MyGo Updater；详见 `docs/INSTALL.md` 与 `docs/RELEASE.md`。

---

## 18. 测试、验收与开发验证命令

### 18.1 历史验证记录与本次文档更新说明

- 工作区文件树升级与 verifier 修复（2026-12-25，worktree `feat/filetree-upgrades` 基于并入的 main `be3e74f`（合并提交 `6abc289`；修复提交 `68cd025`），ADR 0049：工作区监听、行/面板上下文菜单、受保护树内移动、Delete 移入系统回收站，以及移动/重命名保留 Conflict/Deleted 与基线戳、恢复副本迁移失败保留旧 sidecar、node_modules 行监听与根删除后同根重启）：实际运行 `gofmt -l .`（无输出）、`env -u DISPLAY -u WAYLAND_DISPLAY go build ./...`（退出码 0）、`env -u DISPLAY -u WAYLAND_DISPLAY go vet ./...`（退出码 0）、`go mod tidy -diff`（无差异）、`git diff --check`（干净）、冲突标记扫描 `^(<<<<<<< |>>>>>>> |=======$)`（无匹配）、`env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...`（17 个包全部 ok，root 16.908s、export 3.459s、shell 5.510s、workspace 0.016s）、`env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...`（17 个包全部 ok，root 27.241s、export 27.158s、shell 32.579s、workspace 1.027s）；定向运行 workspace `TestMoveInto`（0.004s）、shell `TestFileTree|TestRefreshWorkspaceTree|TestDeleteEntryRefuses`（0.208s）、root `TestRetarget`（0.009s）、root `TestWorkspaceWatch|TestWorkspaceWatcher|TestWorkbenchMoveRetargets|TestWorkbenchFolderRename`（7.712s）全部 ok。新增/更新测试：`internal/workspace` MoveInto 移动/冲突/越界/符号链接/只读失败守卫；`internal/shell` 行/面板上下文菜单与禁用态/说明、菜单键与 Move to Folder 校验、树内拖动移动/冲突/自身后代拒绝/文件行 no-op、回收站确认/拒绝/失败/恢复与不永久删除、`RefreshWorkspaceTree` 保留展开/选中/当前徽标/状态/源，`filetree_internal_test.go` 符号链接删除拒绝与回收站失败保留；root `filetree_retarget_test.go` 移动/重命名前后 Conflict 标记与保存基线保留且 Save 弹 Cancel/Overwrite（取消不写外部文件、确认才写草稿）、Deleted 状态与存在基线保留且 Save 取消不创建新路径/确认后才重建并清除、恢复副本迁移写入失败保留旧 sidecar 并重启 keeper；root `workspace_watch_test.go` `workspaceWatchIgnore` 表、node_modules 目录行增删刷新（小写与混合大小写、不展开子项、子项变更不刷新）、根目录删除记录运行时 Next 错误与手动 Refresh 后同根重启监听、真实防抖创建/重命名/修改/删除、忽略隐藏/.git/非 Markdown/符号链接变化、工作区切换/清空停止与无泄漏、监听失败手动 Refresh 回退、UI 移动重连打开标签/恢复副本/keeper/会话/重开栈；`menu_test.go` Move to…；标题菜单 Delete 危险样式。真实窗口的原生上下文菜单/tooltip、系统回收站/废纸篓恢复、文件管理器显示、剪贴板 Copy Path、指针拖动与外部 OS 拖放共存仍待各平台手测。
- 合并验证（2026-12-25，`feat/local-diagnostics` 合并 `refs/heads/main`（`fbf60fc`），保留 ADR 0044 会话/Quick Open/标签溢出拖动重开 + ADR 0045 本地诊断日志）：实际运行 `gofmt -l .`（无输出）、`env -u DISPLAY -u WAYLAND_DISPLAY go build ./...`（退出码 0）、`env -u DISPLAY -u WAYLAND_DISPLAY go vet ./...`（退出码 0）、定向 `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./... -run 'Log|Diag|Menu|Workbench|Session|Untitled|Quick|Tab|Document|Panic|Initial'`（退出码 0）、`env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...`（17 个包全部 ok，root 8.862s、diag 0.014s、export 1.834s、shell 3.748s）、`env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...`（17 个包全部 ok，root 16.244s、diag 1.035s、export 15.091s、shell 25.601s）、`go mod tidy -diff`（无差异）、`git diff --check`（干净）。冲突解决保留 main 的会话启动 `workbench.startup`、Quick Open/标签命令与菜单测试/文档，同时保留诊断日志启动/`runWithLogging` panic/退出日志、失败日志与 View 菜单 Open Log Folder / Copy Diagnostics；诊断 ADR 重命名为 `docs/decisions/0045-local-diagnostics-log.md`。
- 会话/标签恢复、Quick Open、文档切换与标签溢出/拖动/重开（2026-12-25，ADR 0044）：实际运行 `gofmt -l .`（无输出）、`env -u DISPLAY -u WAYLAND_DISPLAY go build ./...`（退出码 0）、`env -u DISPLAY -u WAYLAND_DISPLAY go vet ./...`（退出码 0）、`go mod tidy -diff`（无差异）、`git diff --check`（干净）、`env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...`（16 个包全部 ok，root 0.883s、export 1.842s、shell 3.823s）、`env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...`（16 个包全部 ok，root 7.593s、export 14.822s、shell 25.529s）。新增/更新测试：`internal/settings` 会话往返/归一化/旧文件/损坏回退，`internal/workspace` `MarkdownFiles` 排序/过滤/上限/符号链接，root `session_workbench_test.go`（恢复顺序/活动/缺失跳过/CLI 优先/恢复副本合并/生命周期更新/关窗保留与显式关闭清空/重开栈上界与 Untitled 限制）、`document_tabs_ui_test.go`（Quick Open 过滤与键盘/无障碍/无源码或撤销修改/上限提示/脏标记/仅 Untitled/无工作区/焦点恢复与关闭后输入、Ctrl+Tab 切换、非活动与活动标签拖动重排与 MoveActiveTab、25 标签溢出菜单与活动可见、重开快捷键）、`preferences_test.go`/`menu_test.go`，shell `document_commands_test.go` 与重命名回调/扩展名强制测试。真实窗口菜单快捷键、物理 Ctrl/Cmd+P、拖动/滚动/辅助技术仍待各平台手测。
- 本次会话（2026-12-25，worktree `feat/local-diagnostics` 基于 `9ed18a0`，ADR 0045：本地诊断日志与 View 菜单 Open Log Folder / Copy Diagnostics；含 verifier 跟进修复）实际运行：`gofmt -l .`（无输出）、`env -u DISPLAY -u WAYLAND_DISPLAY go build ./...`（退出码 0）、`env -u DISPLAY -u WAYLAND_DISPLAY go vet ./...`（退出码 0）、定向 `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 . ./internal/diag ./internal/shell -run 'Log|Diag|Menu|Workbench|Panic|Initial'`（退出码 0）、`env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...`（17 个包全部 ok，root 0.762s、diag 0.009s、export 1.780s、shell 3.700s）、`env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...`（17 个包全部 ok，root 7.635s、diag 1.036s、export 14.968s、shell 25.703s）、`go mod tidy -diff`（无差异）、`git diff --check`（干净）。新增测试：`internal/diag` 的 `TestRotationAndCapDeterministic`、`TestOversizedEntryTruncatedToCap`、`TestPermissionsWhenPortable`、`TestOpenAndWriteFailureFallsBackToStderr`、`TestConcurrentWritesAndStderrMirror`、`TestNilLoggerAndCloseSafety`；根包 `TestInitLoggingTempDataDirStartupAndShutdown`、`TestInitLoggingUnwritableFallsBackWithoutBlocking`、`TestPanicLoggedBeforeLogFileCloses`（复现 main 的 defer 顺序，确认 `paper: panic` 与堆栈在关闭日志文件前写入 `paper.log` 并重新抛出）、`TestOpenLogFolderRequiresUsableDirectory`（初始化失败/目录缺失/同名文件阻塞目录均拒绝调用 opener，可用目录正常打开）、`TestWorkbenchFailuresLoggedWithoutDocumentContent`、`TestDiagnosticsMenuActions`、`TestViewMenuDiagnosticsItemsAndDispatch`。真实窗口的 Open Log Folder/剪贴板/Windows GUI 日志可见性仍待人工验证。
- 后续修复（2026-12-24，Ctrl/Cmd 悬停链接整条标签下划线；代码提交 `d93f216`）：实际运行 `gofmt -l .`（无输出）、`env -u DISPLAY -u WAYLAND_DISPLAY go build ./...`（退出码 0）、`env -u DISPLAY -u WAYLAND_DISPLAY go vet ./...`（退出码 0）、`go mod tidy -diff`（无差异）、`git diff --check`（干净）、`env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...`（16 个包全部 ok，root 0.755s、export 1.784s、shell 3.555s）、`env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...`（16 个包全部 ok，root 7.331s、export 14.659s、shell 23.514s）。新增测试：`TestCtrlHoverUnderlinesWholeLink`（多词链接悬停整条下划线像素覆盖到第二词、分段宽/高/位置、源码不变）、`TestLinkUnderlineRectsWholeLabelForms`（格式化标签相邻 Link run 合并、raw HTML 锚点、CJK 标签）。真实窗口下划线视觉仍需人工验证。
- 后续修复（2026-12-24，Ctrl/Cmd 悬停链接手型指针；代码提交 `4a5e105`）：实际运行 `gofmt -l .`（无输出）、`env -u DISPLAY -u WAYLAND_DISPLAY go build ./...`（退出码 0）、`env -u DISPLAY -u WAYLAND_DISPLAY go vet ./...`（退出码 0）、`go mod tidy -diff`（无差异）、`git diff --check`（干净）、`env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...`（16 个包全部 ok，root 1.302s、export 2.876s、shell 5.450s）、`env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...`（16 个包全部 ok，root 10.292s、export 20.508s、shell 30.085s）。新增/更新测试：`TestCtrlHoverShowsLinkPointerCursor`（Markdown 链接、raw HTML 锚点、CJK 链接在 Ctrl 按下/移动/释放时的手型与 I-beam，源码不变）、`TestSemanticTokensPreserveCodeComboColour`（斜体+删除线+代码组合颜色保持）、`TestLinkSemanticTokensAndThemeColor`/`TestProseThemeCombinesFaces`（`TokenLink` 主题颜色与链接蓝一致）。真实窗口手型指针/下划线视觉仍需人工验证。
- 本次会话（2026-12-24，ADR 0043：本地文件链接、链接标签蓝色、表格默认展开、右浮动 HTML 图片与文档标签关闭/新建图标对齐；代码提交 `46589c6`）实际运行：`gofmt -l .`（无输出）、`env -u DISPLAY -u WAYLAND_DISPLAY go build ./...`（退出码 0）、`env -u DISPLAY -u WAYLAND_DISPLAY go vet ./...`（退出码 0）、`go mod tidy -diff`（无差异）、`git diff --check`（干净）、`env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...`（16 个包全部 ok，root 0.757s、export 1.769s、shell 3.497s）、`env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...`（16 个包全部 ok，root 7.091s、export 14.558s、shell 23.771s）。新增/更新测试：`TestLocalLinkTarget`、`TestCtrlClickLocalFileLinkUsesHost`、`TestLocalFileLinkFailuresReportStatus`、`TestWorkbenchLocalMarkdownLinkOpensTabAndAnchor`、`TestWorkbenchLocalNonMarkdownAndMissingLinks`、`TestLinkLabelRuns`、`TestLinkLabelStaysColouredWhenRevealed`、`TestLinkSemanticTokensAndThemeColor`、`TestLinkLabelsRenderBlue`、`TestFloatRightImageWrapsFollowingParagraph`、`TestFloatRightImageNeedsImmediateParagraph`、`TestFloatRightImageMultiLineParagraphTextRange`、`TestHTMLImageFloatRightTextLeft`、`TestHTMLImageFloatRightMissingPlaceholderAndReveal`、`TestDocumentTabButtonsCenterIcons`，以及默认展开适配的 `TestTableExpandCollapseOption`、`TestTallTableScrollsInsideBlock`、`TestTableExpandKeepsHorizontalScroll`、`TestTableTallMultiLineRowsScroll`、`TestTableKeyboardScrollsFocusIntoView`、`TestTableImageTallTableScrollsAndKeepsSource`、`TestTableImageExpandedTableLayout`。无头 README 渲染检查确认 128×128 图标右浮动、首段左文右图、链接蓝色、表格单元格图片与默认展开；真实窗口的本地链接打开、默认展开/折叠点击、右浮动点击揭示、标签图标视觉与多平台差异仍需人工验证。
- 本手册此次针对 **PDF 导出（HTML/CSS 排版、emoji/生僻字字体栈）以及编辑器与 PDF 的大纲/跳转** 更新（ADR 0039 的 2026-12-23 修正、ADR 0040、`internal/export` PDF 渲染器、PDF 书签/内部链接与编辑器原始 HTML 锚点跳转，并同步文档），在本会话（2026-12-23）实际运行了：`gofmt -l .`（无输出）、`env -u DISPLAY -u WAYLAND_DISPLAY go build ./...`、`go vet ./...`、`go test -count=1 ./...`（16 个包全部 ok，root 0.727s、export 1.851s、shell 3.038s）、`env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...`（16 个包全部 ok，root 7.405s、export 15.401s、shell 17.641s）、`go mod tidy -diff`（无差异）与 `git diff --check`（干净）；新增 `internal/export/pdf_html_test.go`、`internal/export/pdf_nav_test.go`、`internal/htmlcss/html_pre_test.go`、`internal/markdown/html_anchor_test.go`、`internal/shell/html_anchor_test.go`。验证内容：PDF 书签/大纲（34 个 Markdown 标题书签、`/Outlines`、`/PageMode /UseOutlines`）、内部 `#标题` 跳转（Markdown、行内/块级 HTML 锚点、表格单元格与对应书签同页同 Y，重复/CJK/百分号编码，缺失锚点无注释）、外部 URI 保留；编辑器原始 HTML `<a href>` 的 Ctrl+单击滚动标题/打开实体解码外链且源码与选区不变；HTML/CSS 与 emoji/生僻字样例的既有视觉/字体扫描验证继续保留。最终 `all-features.md`（含第 10 节原始 HTML 锚点 fixture、第 12 节 emoji/生僻字样例）导出 23 页 A4、509841 字节、23 个链接注释，`pdftotext` 确认新 fixture 与 PDF 大纲说明。真实桌面 PDF 阅读器大纲面板与原生保存对话框仍未手测。
- 标签式侧栏、单一 Sidebar 开关与 Workspace 菜单（2026-12-23，ADR 0041）：在本会话实际运行 `gofmt -l .`（无输出）、`env -u DISPLAY -u WAYLAND_DISPLAY go build ./...`、`env -u DISPLAY -u WAYLAND_DISPLAY go vet ./...`、`env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...`（16 个包全部 ok，root 0.621s、export 1.705s、shell 3.085s）、`env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...`（16 个包全部 ok，root 7.190s、export 14.686s、shell 16.820s）、`go mod tidy -diff`（无差异）与 `git diff --check`（干净）。新增/更新测试覆盖：`TestFileTreeShowsWorkspaceFiltersAndTabsWithoutButtons`（`ui.Tabs` 标签列表/选中态、无侧栏操作按钮、单一 Sidebar 按钮、CJK 文件名）、`TestSidebarTabsSwitchAndStatusToggle`（Outline/Files 面板切换、隐藏记住标签、Toggle 方法）、`TestSidebarTabClickReportsPreferencesAndClearsOutlineChoice`（偏好回调、切换标签清空大纲选中行）、`TestSidebarHiddenRemembersTabAndPreferences`（隐藏标签持久化/回调顺序/未知标签回退）、`TestWorkspaceActionsWithoutWorkspaceReportStatus`、`TestStatusBarSidebarFirstFilenameLastAndButtonStyled`（左端 Sidebar chip/右端文件名/无独立 Files/Outline 开关/选中态颜色变化）、文件树新建/重命名/删除/刷新经 Workspace 动作方法及菜单 `TestAppMenuWorkspaceAndSidebarDispatch`、旧 `outlineVisible`/`fileTreeVisible` 到 `sidebarVisible`/`sidebarTab` 的设置迁移与保存清理。无头 900×700 渲染检查了 Files 与 Outline 两种标签状态：顶部 MyGo 标签条与选中下划线、220 DIP 侧栏连续右边框、CJK 工作区标题与文件树、Outline 标题缩进、状态栏左端 Sidebar chip 与右端路径；真实窗口标签点击/悬停/键盘与原生菜单仍需人工验证。
- 状态栏布局/按钮样式调整（2026-12-23）：在本会话实际运行 `gofmt -l .`（无输出）、`go build ./...`、`go vet ./...`、`go test -count=1 ./...`（16 个包全部 ok，root 0.621s、export 1.717s、shell 2.981s）、`go test -race -count=1 ./...`（16 个包全部 ok，root 7.050s、export 14.756s、shell 16.744s）、`go mod tidy -diff`（无差异）与 `git diff --check`（干净）；新增 `TestStatusBarOutlineFirstFilenameLastAndButtonStyled` 锁定 Outline 按钮位于状态栏最左、文件名在最右（Files 之后）、按钮背景区别于状态栏普通文本、选中态颜色变化；无头 900×700 渲染检查了大纲隐藏（Surface 底色+边框按钮）和显示（Accent 选中态按钮）两种状态。真实窗口悬停/指针验证仍未手测。
- 此前的 ADR 0030（表格多行/TSV 选区）与 ADR 0031（行列移动源码保真）会话在本地 `main` 上实际运行过：`gofmt -l .`（无输出）、`env -u DISPLAY -u WAYLAND_DISPLAY go build ./...`、`go vet ./...`、`go test -count=1 ./...`、`env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./internal/editing ./internal/shell`、`go mod tidy -diff`、`git diff --check`，并新增了表格多行/自适应高度/TSV 剪贴板与行列移动的回归测试（例如 `TestTableInactiveCellsRenderLineBreaksAndWrapCJK`、`TestTableActiveCellGrowthLiveUpdatesBlock`、`TestTableMultiCellSelectionCopyPasteTSV`、`TestTableTSVPasteFillAndExtend`、`TestMoveTableColumnPreservesSourceSpacing`、`TestMoveTableRowPreservesSpacingAndLineEndings` 等）；当时的命令输出记录为 11 个测试包。
- 当前仓库自那以后新增了 `internal/assets`、`internal/export`、`internal/htmlcss`、`internal/settings`、`internal/workspace` 等包，以及 main/menu/media/preferences/workspace 和 shell 的 filetree/preferences/imageinsert/tablekeys/lifecycle/htmlcss_more 等测试；因此**不要再把“11 个包”当作当前总数**。当前验证请直接运行 18.2 的命令，不要依赖本文档抄录的历史数字。
- 早期无头视觉证据（如 `docs/images/table-multiline.png`、`docs/images/k2-image.png` 等）保留在仓库；本批次新增/变更的真实窗口行为尚未由本会话截图或手工验收。
- 未执行（不能声称通过）：真实窗口/真实剪贴板与图片剪贴板测试、真实 OS 文件打开/拖放、原生菜单/对话框、关闭/退出保存提示/崩溃恢复、macOS/Windows 真机检查、物理 OS IME、屏幕阅读器与辅助技术、GitHub Actions 远端运行。

### 18.2 常用开发验证命令

```sh
# 纯包快速测试（无需显示环境）
go test -count=1 . ./internal/markdown ./internal/projection ./internal/editing ./internal/document ./internal/htmlcss ./internal/assets ./internal/export ./internal/settings ./internal/workspace ./internal/boundary ./internal/math ./internal/mermaid

# 无头 UI shell 测试（Linux 用 env -u DISPLAY）
env -u DISPLAY go test -count=1 ./internal/shell

# 竞态检测（重点包）
go test -race -count=1 . ./internal/shell ./internal/markdown ./internal/projection ./internal/editing ./internal/document ./internal/htmlcss ./internal/settings ./internal/workspace ./internal/math ./internal/mermaid

# 截图/视觉证据（按需开启；会改变测试产物）
PAPER_SCREENSHOT=1 go test -count=1 ./internal/shell -run TestMathScreenshot -v

# 构建
go build -o paper . && ./paper all-features.md
```

测试辅助（`docs/TESTING.md`）：CI 在 `.github/workflows/ci.yml` 中于 Ubuntu/macOS/Windows 跑纯包、gofmt/build/vet，Linux 跑竞态；另有无头 UI job 跑 shell/mermaid/math/boundary 无头套件。工作流未在本次会话于 GitHub 上实际运行。

### 18.3 测试包覆盖地图（证据索引）

| 包/入口 | 代表测试/验证内容 |
|---|---|
| `main`（根包） | `main_test.go`：CLI 解析/校验、快照字节与行尾往返/相等比较、`fileStateOf`；`media_test.go`：图片选择过滤、拖放分类与派发结果；`menu_test.go`：菜单角色/加速键/View 项展开、Workspace 菜单项与派发、Toggle Sidebar/Outline/Files；`preferences_test.go`：偏好加载/规范化/并发保存/字体保留、`sidebarVisible`/`sidebarTab` 映射；`export_menu_test.go`：HTML 导出路径/对话框/状态/原子写入；`pdf_export_test.go`：PDF 默认路径/对话框/取消/失败/成功、后台异步启动/状态回传、真实 Mermaid 栅格化端到端导出、8× 高分辨率 PNG 与缓存、代码高亮分词/色调映射、菜单项位置/派发、`.pdf` 默认扩展名 |
| `internal/markdown` | 解析 span 精度（分隔符包含）、行/字节范围、ATX/Setext、引用/列表/任务、围栏与语言、表格、图片/Alt、HTML/注释/实体/硬换行、数学节点/定界/货币启发式、定义/大纲/锚点与共享 `AnchorIndex`、原始 HTML `<a href>` 配对/属性实体/嵌套/源码保留、CRLF/CR/无末尾换行/CJK/emoji/无效 UTF-8、语料与模糊种子；Mermaid EOF 闭合围栏解析测试（ADR 0018 修正案） |
| `internal/projection` | `Build` 纯函数/确定性、三种揭示模式比较、span 揭示、替换排序与不重叠、描述符过滤、引用条/任务框/表格/图片/图表/公式/脚本/HTML 描述符、空引用/嵌套、模糊与恢复、大文档不变量；HTML/CSS 投影验收与修正案测试；Mermaid EOF 回退源码测试 |
| `internal/editing` | `ToggleEmphasis`、`IndentItem`、`SplitBlock`、`RenderedText` 复制过滤/TSV、`InsertEmojiForInput`、表格增删改/移动/清空/对齐/单元格转义与 TSV 范围粘贴（移动保留空白/管道/行尾，ADR 0031）、`commands.go` 的格式/段落/硬换行命令 |
| `internal/document` | 新建/打开/保存、行尾逐字节保留（LF/CRLF/CR/无末尾）、原子保存、外部修改/删除保护、`Reload`、快照版本缓存、`NewFromSnapshot`/`ResetSnapshot`/`SetPath` |
| `internal/htmlcss` | HTML 片段与 CSS 子集解析、选择器/优先级/继承/单位/默认值/边框/flex、属性选择器与结构伪类、兄弟组合器、`!important` 级联、`font-family` 首族校验、行内根边框/测量；不安全值忽略 |
| `internal/assets` | 图片字节校验/格式与尺寸限制、`ImportFile`/`ImportBytes` 复制与唯一命名、同目录相对引用、CJK/路径/Markdown 图片语法转义 |
| `internal/export` | 块/行内 HTML 渲染、转义与 URL 安全策略、注释丢弃、`<u>/<ins>/<sup>/<sub>` 子集、表格/列表/任务、数学与 Mermaid 源码回退、标题/独立文档输出；`file_test.go` 的 `TargetPathExt`/`WriteFileBytes`；PDF（`pdf_test.go`、`pdf_html_test.go`、`pdf_nav_test.go`）：PDF 书签/大纲与内部 `#fragment` 跳转（Markdown/HTML/表格、重复/CJK、缺失锚点）、字体覆盖与清洗、非 BMP PUA 重映射/emoji/稀有字符字体族选择、高亮代码 run 与折行、向量行内/块级数学与回退、`data:` 图片解码与回退、CJK/拉丁混排折行、列宽拟合与多行行高、表格行内原子（图片/HTML 盒）行高、70 行表格分页/表头重复、块级 HTML/CSS 布局（背景/边框/圆角/flex/居中/pre/hr/隐藏/样式局部注册/长盒分页）、行内 HTML 与嵌套 Markdown、行内/HTML 图片与占位、atom/math-only 段落可见性、长篇文档、Mermaid 回退与本地图片、空/畸形输入；`internal/htmlcss/html_pre_test.go` 覆盖 pre/textarea/listing 首换行规则 |
| `internal/settings` | 默认值/`Normalize` 夹取、坏 JSON 回退、缺失文件默认、原子保存/权限、并发保存、`sidebarVisible`/`sidebarTab` 往返与旧 `outlineVisible`/`fileTreeVisible` 迁移（files 优先、旧字段清除） |
| `internal/workspace` | `ListDir` Markdown/隐藏/符号链接/排序、`Tree` 深度上限、名称校验、创建/重命名/移动 `MoveInto`（UniquePath 不覆盖、.. / 根 / 越界 / 符号链接 / 自身后代 / 非 Markdown 拒绝）/删除/只读或存在冲突保护 |
| `internal/math` | 真实 Untie 集成、行内/显示、Unicode/CJK、非法公式诊断、MaxWidth 折行/对齐、Engine 边界、Key 区分请求 |
| `internal/mermaid` | 12 类图族渲染、CJK 流图度量、主题/字体注入、畸形源码/不支持类型错误码、资源限制、超时恢复、并发/重复渲染、Close、bundle 摘要 |
| `internal/shell` | 无头 `ui.Tester` 集成：Live Preview 揭示与编辑、IME 语义相关输入、复制过滤、emoji、查找/替换/撤销、大纲/锚点/原始 HTML 锚点跳转与无障碍、标签式侧栏（`ui.Tabs` Outline/Files、隐藏记住标签、偏好回调、无侧栏操作按钮）与状态栏单一 Sidebar 开关/文件名最右顺序与按钮样式（`TestStatusBarSidebarFirstFilenameLastAndButtonStyled`、`sidebar_test.go`）、Workspace 动作方法（OpenFolder/NewFile/NewFolder/RenameSelected/DeleteSelected/RefreshWorkspace）、代码高亮与缓存、HTML/CSS（含修正案选择器/important/font-family/inline border）、实体/硬换行/脚本标签/下划线、图片加载/缓存/重验证/异步、图片选择/粘贴/拖放与表格路由、数学加载/缓存/揭示/回退/表格源码、Mermaid 交互/全屏/缩放/错误/缓存/主题、表格全部交互/拖拽/滚动/指针与键盘网格选区/撤销、快捷键、文件树/偏好/生命周期宿主桥接、截图测试 |
| `internal/recovery` | Store/Keeper/Restore、文件型/Untitled sidecar 与 keeper（写入/清理/限制/兼容）、workbench 文件型与 Untitled 恢复/关闭/另存/冲突生命周期测试 |
| `internal/boundary` | 导入边界守护：ui/style/editor.View 只允许 shell；goja 只允许 mermaid；Untie 只允许 math；markdown/projection 等不引入 UI；settings/workspace/assets/htmlcss/export 保持纯 Go |
| `internal/markdowntest` | 测试辅助工具自身测试 |

### 18.4 本轮新增架构评审清单对照

| 评审问题（`agents/architect.md`） | 当前答案 |
|---|---|
| Markdown 源是唯一权威文档？ | 是；唯一 `document.Buffer`，无第二文档模型（ADR 0001） |
| 编辑后源区间如何维护？ | 每次编辑源版本递增，投影整帧从源重建；异步结果按请求 key/generation 对齐；无跨编辑的持久化范围缓存（除按版本/内容的派生缓存） |
| 每个 API 边界的坐标单位？ | 统一 UTF-8 字节偏移 + 行索引；字素簇由 MyGo 编辑器内部处理；无 UTF-16 转换 |
| 选区如何映射穿过隐藏/替换语法？ | 由 MyGo 编辑器把替换按对象字符处理；应用不做偏移换算；空替换零步长，隐藏范围整段跨过 |
| 什么会使解析/投影/布局缓存失效？ | 源版本变化：解析与投影全部重建；选区变化仅重建投影；图片按文件 stamp/内容摘要；Mermaid/数学按源码/主题/尺寸 key；代码 token 按语言+前缀+内容哈希 |
| 过期异步结果如何被拒绝？ | 各 loader 带条目 generation/请求 key/slot：只对当前条目/最新请求应用；源代码版本缓存按版本配对；Mermaid 缓存记录引擎身份 |
| 输入不完整/畸形 Markdown 会怎样？ | `Parse` 永不出错；未完成结构不产生节点或以 `Open` 标记保持源码；渲染失败回退可编辑源码 |
| IME 与撤销如何影响投影？ | 应用不拦截 IME 组合键；提交后源版本变化触发重建；所有命令单事务/一步撤销；表格字段撤销同步重建 |
| 增量解析无法确定安全局部区域时的兜底？ | 当前不做增量解析：每次编辑完整解析（ADR 0016），保证安全；源不变时复用上一 `Doc` |
| 保存/重开后的源码保真如何测试？ | `main_test.go` 的 `TestSnapshotRoundTrip`/`TestSnapshotsEqual` 覆盖 LF/CRLF/CR/混合/无末尾/CJK/emoji 与逐行行尾比较；`document` 逐字节保存/加载测试；表格/编辑源拼写往返测试；`all-features.md` 语料不变量测试 |

### 18.5 人工验证矩阵（仍需真实窗口）

按 `docs/TESTING.md` 的 Manual UI matrix 执行；以下项目尚未自动化或必须真实桌面/OS 验证：

1. 原生菜单与对话框：File/Edit/View/Workspace/Window 菜单各平台展开、自定义跨平台 File 菜单（New/Open 多选/Open Recent/Save/Save As…/Revert/Export/Close Tab/Quit；任何平台都无 Duplicate/Rename/Move To 文档角色）、macOS 应用菜单；原生打开/保存/文件夹/确认/警告对话框回退与取消。
2. 文档生命周期：无后台自动保存（暂停/失焦不写盘）、逐个标签关闭/退出提示（保存/放弃/取消）、Untitled Save As、只读另存、冲突 Cancel/Overwrite 与 File > Revert、外部修改/删除/重命名监听、File > Revert 重置撤销历史与表格临时状态、崩溃/强杀后文件型标签与已编辑 Untitled 草稿的恢复副本重开及清理（Untitled 超过 1 MiB 需 Save As；不可存储草稿在下一次 keeper tick 后不恢复旧副本）。
3. 真实系统剪贴板：表格 TSV 剪切/复制/粘贴/粘贴纯文本、剪贴板 PNG 粘贴（PNG 与文本并存优先 PNG、纯文本回落、损坏 PNG）、系统菜单 Copy/Cut/Paste。
4. 真实 OS 文件拖放：拖入 .md/.markdown 打开/聚焦、同窗口图片单/多图插入（一步撤销）、混合拖放、缺失/目录/不支持类型提示；拖入其它窗口不串扰。
5. 图片选择器：PNG/JPEG/GIF/WebP/SVG 过滤、文档目录内相对引用、目录外复制 assets、重名编号、Untitled 先 Save As（取消/保存失败/成功）、取消/超限/不支持/不安全 SVG 提示、多图失败回滚（保留原地引用与已有文件；模拟回滚失败时状态保留原错误并追加 `cleanup failed`）。
6. 文件树：侧栏 Outline/Files 标签切换与状态栏单一 Sidebar 开关（记住标签）、Workspace/标题/右键菜单 Open Folder/New File/New Folder/Rename/Move to…/Delete 确认（移入系统回收站，可在系统回收站恢复）/Copy Path/Reveal in File Manager/Refresh（不可用项禁用与说明）、无侧栏操作按钮、空/错误状态、选择工作区、目录展开/折叠、点击打开/聚焦、当前文件高亮与祖先展开、深度 32 与隐藏/.git/node_modules 子项/非 Markdown 过滤（node_modules 目录行本身仍显示并在创建/移除时刷新，大小写不敏感，不展开子项）、路径越界/符号链接/根目录保护；真实外部创建/重命名/删除/修改触发防抖自动刷新并保留展开/选中/当前高亮且不改源；工作区根被删除后重建并通过手动 Refresh 等同步点重启监听；树内拖动与 Move to… 提示移动（冲突自动追加 ` 2` 不覆盖、自身/后代/符号链接拒绝、打开标签/恢复副本/会话跟随，移动前已冲突/已删除的标签保留状态且 Save 仍弹覆盖确认，恢复副本迁移失败保留旧 sidecar）；外部 OS 文件拖放仍打开 Markdown/插入图片。
7. 缩放/全屏/设置/语言：View 菜单与快捷键 0.5–3 档位、Actual Size、F11/Ctrl+Cmd+F 原生全屏、`settings.json` 跨重启持久化与打开窗口内即时同步、损坏设置回退、Settings 对话框（外观/正文字号 10–32/缩放/侧栏/摘要/语言、校验、Tab/Esc/背景/Close 与焦点恢复、2×/3× 与 500×450 下可滚动且 Close 固定）、字体/主题/语言实时应用与活动表格单元格/选区/撤销保护、语言选择器（跟随系统/English/简体中文）切换后菜单/对话框/标签栏/侧栏/大纲/状态栏/文件树/表格/查看器/诊断/导出/Quick Open 文案与焦点、未命名标签显示名、重启恢复语言、窗口缩放后的布局清晰度与状态栏可见性。
8. 真实 IME：正文、表格活动单元格、Mermaid 揭示块内与 Mermaid 全屏左栏 CJK IME 组合；输入法候选/组合期间不误触格式或网格快捷键。
9. 屏幕阅读器与辅助技术：侧栏标签列表（Sidebar/Outline/Files 角色与选中态）、大纲层级、文件树树形/层级、任务框/图片/图表/公式/查找栏/状态栏 Sidebar 按钮/表格工具栏/网格选区与原生 View/Workspace 菜单名称与状态。
10. 表格键盘网格：Esc 起始单格选区、方向键/Tab/Home/End/Shift 扩展、Ctrl/Cmd+A 整表、Enter 编辑、Esc 清除、Delete/Backspace 清空、Ctrl/Cmd+C/X/V TSV、滚动焦点入视口、主选区移动/编辑/源码模式后的失效回落、表格内粘贴不触发图片粘贴。
11. HTML/CSS：块级与行内渲染、光标揭示源码、修改选择器/`!important`/`font-family`/内联根边框后的实时重绘、性能滚动、与主题切换/图片/表格混排。
12. 独立 HTML 导出：File > Export to HTML… 原生保存对话框、默认文件名/位置、原子写入、离线打开核对样式/表格/列表/任务/图片相对路径/转义/URL 过滤/注释丢弃/`<u><ins><sup><sub>`/数学与 Mermaid 源码回退、失败提示。
13. 明暗主题切换与极窄窗口：文本、引用、代码高亮、Mermaid、数学、表格、图片、HTML 预览；Linux/macOS/Windows 各自键盘修饰键与菜单差异。
14. PDF 导出与导航：File > Export to PDF… 原生保存对话框、默认 `<文档名>.pdf` / `Untitled.pdf` 与取消/失败提示；用系统 PDF 阅读器核对 A4 页眉页脚/页码、中文与英文、真实拉丁粗体与斜体、CJK 粗体、等宽语法高亮代码块分页、行内/块级向量数学、长表格跨页与每页重复表头/超高行续排、Mermaid 8× 整图清晰居中且不裁剪、本地与 `data:` 图片嵌入及缺失/远程占位、HTML/CSS 块级与行内排版（背景/边框/圆角/flex/pre/图片/带样式 span 内 Markdown）、emoji 单色矢量与多语言/稀有字符（含缺字形 `?` 边界）、链接可点击；打开 PDF 阅读器的大纲/书签面板核对 Markdown 标题层级与跳转，点击 Markdown/HTML/表格里的 `#标题` 锚点跳到对应标题，确认缺失锚点不可点、外部链接仍可点击；编辑器内核对大纲点击、Markdown 锚点与原始 HTML `<a href>` 的 Ctrl/Cmd+单击/F12 跳转；导出期间窗口仍可交互且完成后状态栏更新；检查源缓冲区、撤销历史与脏标记未被改动。
15. Markdown 扩展（ADR 0050）：在真实窗口打开 `all-features.md` 第 18 节，核对脚注上标编号/点击跳转/定义徽标与背景/光标揭示精确源码、CJK 与 CRLF 文件保存字节不变、提示块五种配色/图标/标题与揭示源码、front matter 元数据卡片与揭示源码、`[TOC]` 条目点击滚动不改选区/源码及标题编辑后更新；核对 HTML 导出脚注列表/回链、提示块样式、TOC 锚点与 front matter `<title>`，以及 PDF 提示块左边框/标题、TOC 内部跳转、文末脚注分页与 front matter 标题；真实屏幕阅读器核对脚注链接/定义徽标/提示块/TOC 条目可访问名称。
16. Mermaid 全屏左右分栏（ADR 0024/0034 修正案）：点击 `⤢` 打开后左侧为完整围栏源码（含开闭围栏/列表/引用前缀）且聚焦，右侧实时预览；在左栏输入普通文本/CJK IME/`+`、`-`、`0`、`=`/方向键只编辑/移动源码不触发缩放平移（macOS/Windows 真实键盘确认未处理字符键仍能插入文本）；`Ctrl/Cmd+A` 只选中可见围栏源；输入/删除多行、编辑/删除/恢复围栏时未编辑字节与 CRLF/混合行尾/缺失末尾换行保持不变；在隐藏尾行边界按 Ctrl/Cmd+End、点击空白处、Copy/Cut/DeleteLine/DeleteToLineStart/DeleteToLineEnd/MoveLines/JoinLines/按词删除及多光标选择时剪贴板和源缓冲区均不含隐藏文本；把可见窗口删空（隐藏尾行、EOF 隐藏前缀/单换行前缀及 CRLF/混合行尾）后所有非插入编辑/剪贴板/行命令、InputCommand 与上下文菜单 Cut/Copy 均不触碰隐藏字节，继续输入/粘贴/撤销/重做恢复窗口与预览，左栏上下文菜单只显示经守卫项且 Esc 仍关闭；4/6 空格嵌套列表与引用+列表内的 Mermaid 围栏编辑后预览正常更新；左栏可访问 `Value` 不含隐藏字节并随编辑/撤销/重做更新，`SelStart`/`SelEnd` 以窗口 Value 的 rune 偏移报告（含 CJK/反向选区；LineBoxes 不报告、TextForRange 上游仍读全缓冲区）；撤销/重做与关闭后正文编辑共享历史，关闭保留修改与脏状态，重开反映修改；单击预览后焦点移到预览，`+`/`-`/`0`/方向键/滚轮/双击/捏合作用于右栏舞台（`Fit` 只适配右栏）；语法/渲染错误显示稳定错误卡且不泄漏 goja/Pele 原文，修复后恢复；破坏围栏显示不可用卡片且不请求渲染；打开/关闭/缩放/平移/Fit 不改源码、正文光标/选区、不产生撤销条目；Esc/Close 恢复正文焦点；窗口级应用快捷键在模态期间不触发。
17. 图片查看器（ADR 0046）：就绪块图（Markdown/独立 raw HTML/右浮动图片）在**图片自身右上角**显示紧凑 `⤢`（无障碍名称 `Open image viewer: <alt>`，仅指针点击或 AT press 激活；Tab/Enter/Space 仍作用于编辑器而非按钮，无专用快捷键）；左/中/右对齐图片的按钮随图片移动并保持在图片右上角内，点击图片中心仍揭示源码或打开链接；显示尺寸任一边 <20 DIP 的极小图片（如 16×16）不显示按钮，中心点击仍揭示源码/打开链接；点击按钮打开 `Image viewer` 模态框，焦点落在带 alt 名称的图片视口；百分比在 100% 初始，Zoom in/Zoom out/Fit 按钮与视口内 `+`/`−`/`0`/方向键、拖拽平移、Ctrl/Cmd+滚轮/捏合、双击 2×/适配均可用并钳制 0.5–4×；窗口在查看器打开时缩小/放大（含小窗口打开后放大）且处于 Fit 时图片自动重新适配并完整显示在窗口内；Esc/Close/点击背景关闭并恢复正文焦点；SVG 与位图块图都可用；打开/缩放/平移/Fit/关闭不改源字节/版本/正文选区/不新增撤销条目（一次撤销仍回到查看前编辑），CRLF/CJK 保持逐字节不变；行内/表格/HTML 块内图片不显示查看器按钮；键盘/AT 行为与真实窗口手势需平台手测。

---

## 19. 附录：包地图、常量、ADR 索引与文档可信度

### 19.1 源码文件与关键符号

| 路径 | 关键内容 |
|---|---|
| `main.go` | CLI `parseArgs`/`checkFiles`、启动加载偏好、`importLegacyRecovery`、创建单窗口 `newWorkbench`、自定义 File 菜单、`mygo.Window`（900×700）、`OnBeforeQuit`/`OnOpenFiles`/文件拖放挂接 |
| `workbench.go` | `appWorkbench` 单窗口文档标签（`docTab`/`tabDocumentHost`）、`NewDocument`/`OpenFile`/`CloseActiveTab`/`OpenDocument`/`OpenRecent`、恢复副本与文件/工作区监听（`workspaceWatch`/`syncWorkspaceWatch`/`workspaceWatchIgnore`/`workspaceDiskChanged`）、保存/另存/回退/冲突提示、标签切换与焦点历史、本地链接打开 `.md` 标签 + 锚点/系统 opener |
| `menu.go` | Paper 自定义 File/View/Workspace 菜单模板、View 项/加速键、Workspace 文件操作项、`windowRegistry` 与菜单动作、偏好广播 |
| `preferences.go` | 进程级 `preferencesStore`（`loadPreferences`/`Snapshot`/`Modify`/`ApplyShellPreferences`）、`shellPreferencesFromSettings` |
| `workspace_host.go` | `desktopWorkspaceHost`：Open Folder 原生对话框、移入回收站确认对话框、`TrashItem`（MyGo `Shell.TrashItem`）、`RevealItem`（`Shell.RevealItem`）、`CopyPath`（`Clipboard.WriteText`）、`OpenFile` 经 workbench 打开/聚焦标签 |
| `media.go` | `dialogMediaHost`：Insert Image 原生对话框；`classifyDropPaths`/`runDropDispatch`/`handleFileDrop` 拖放分类与派发 |
| `internal/document/document.go` | `Document`、`New/NewFromSnapshot/Open/Path/SetPath/Buffer/Version/Src/SrcVersion/Bytes/Ending/Modified/Replace/CanSave/Reload/Save/ResetSnapshot/ResetSource/MarkSaved`（桌面读写由 workbench/FileHost 驱动） |
| `internal/markdown/markdown.go` | `Kind` 枚举（含 `Strikethrough`/`Underline`）、`Node/Doc`、`Parse`、`LineOf/LineStart/LineEnd/LineTextEnd`、`LinkAt/LinkRangeAt`、`DefinitionsText`、`Outline`、`AnchorLine`、表格/引用/列表/任务/代码/HTML/图片/数学节点构建；`html.go` 配对 `<sup>/<sub>` 与 `<u>/<ins>` |
| `internal/projection/projection.go` | `Mode`、`Selection`、各类描述符、`Result`、`Build`、`revealed/lineRevealed/linesRevealed`、`resolveRuns`、`filterDescriptors`、`diagramBlock/mathBlock/quoteBars`、HTMLBlock/HTMLInline 描述符 |
| `internal/htmlcss/` | `htmlcss.go` 等：HTML 片段/CSS 规则解析、选择器（属性/伪类/组合器）、级联与 `!important`、继承/默认样式、长度/颜色、`font-family` 首族、inline/block 计算与安全值过滤（纯 Go） |
| `internal/editing/emphasis.go`、`list.go`、`split.go`、`copy.go`、`emoji.go`、`commands.go`、`table.go` | `ToggleEmphasis`、`IndentItem`、`SplitBlock`、`RenderedText`/`tableText`、emoji 短代码、格式/段落/硬换行命令、表格 raw 结构编辑与单元格清洗 |
| `internal/shell/shell.go` | `App` 状态、`New/Mount/Apply/ensureParsed/handleShortcutKey/applyInlineEdit/applyBlockEdit`、格式/段落/视图/缩放/保存命令、`sidebarView/sidebarToggle/ToggleSidebar/ToggleOutline`、`statusBar`、`Save/openLink`、主题/faces/token 映射 |
| `internal/shell/input.go` | `onInput`、`inCodeRange`、`hover/highlight/refreshTextBackgrounds`、`clickLink`、`copySelection`、`indentList`、粘贴图片/表格选区路由 |
| `internal/shell/lifecycle.go` | `FileHost`/`FileState`/`Bind`/`pushSnapshot`/`UpdateFileState`/`Reload`、`fileStateNotice`、`ErrSaveCanceled` |
| `internal/shell/filetree.go` | `WorkspaceHost`（可选 `WorkspaceTrasher`/`WorkspaceRevealer`/`WorkspacePathCopier`）、`FileTreeVisible/ToggleFileTree`、`fileTreeView/fileTreeRow`（仅标题/提示/树，无操作按钮；行/面板 `ContextMenu`、树内 `Drag`/`OnDrop`/`OnDragOver`）、`fileTreeRowMenu/fileTreeBackgroundMenu/buildFileTreeMenu`、`OpenFolder/NewFile/NewFolder/RenameSelected/MoveSelected/DeleteSelected/RefreshWorkspace`、`RefreshWorkspaceTree`、`moveEntry`、`promptMoveEntry/confirmMovePrompt`、`OpenFolder/NewFile...` 提示与路径包含守卫、`deleteEntry` 回收站路径 |
| `internal/shell/preferences.go` | `Preferences`（`SidebarVisible`/`SidebarTab` 标签常量）、`SetPreferences/Preferences/OnPreferencesChanged`、`Zoom/ZoomIn/ZoomOut/ResetZoom` 与档位/夹取 |
| `internal/shell/imageinsert.go` | `MediaHost`、`BindMedia`、`prepareImageInsert`（Untitled 先 Save As）、`insertImageWithPicker`、`InsertImageFiles`（批次回滚）、`pasteClipboardImage`、`insertMarkdownAtSelection`、状态文案 |
| `internal/shell/table.go` | `tableCursor/tableSelection`、表格网格/工具栏绘制、`beginCell/activateCursor/endCell/flushCell`、`cellInput`、`tableOp/tableMenu`、拖拽/滚动/多选/清空/TSV、选区有效性与失效 |
| `internal/shell/tablekeys.go` | `newTableSelection`、`handleTableSelectionKey`（方向/Tab/Home/End/全选/Enter/Esc/Delete/X/V/C）、`moveTableSelection`、`selectAllTableSelection`、`scrollTableFocusIntoView` |
| `internal/shell/images.go` / `image_viewer.go` / `float_image.go` / `mermaid.go` / `math.go` / `highlight.go` | 图片加载/重验证（位图与 SVG）、块级图片原生查看器、右浮动左文右图块、Mermaid 加载/交互/错误/主题、数学加载/缓存/回退、代码 token 缓存与类别归并 |
| `internal/shell/locallinks.go` | `LocalLinkOpener`、`SetLocalLinkOpener`、`localLinkTarget`（本地路径解析/`file://`/百分号解码/fragment 分离） |
| `internal/settings/settings.go` | `Values`（fontSize/theme/sidebarVisible/sidebarTab/workspace/zoom；旧 outlineVisible/fileTreeVisible 仅加载迁移）、`Default/Normalize/ValidFontSize/ValidTheme/Load/Save` |
| `internal/workspace/workspace.go` | `MarkdownExt/ListDir/Tree/ValidateName/CreateMarkdownFile/CreateFolder/Rename/Remove/UniquePath`、`Entry` |
| `internal/assets/assets.go` | `MaxImageBytes/MaxSVGBytes/MaxImagePixels/MaxImageSide`、`Validate/ValidateSVG/AssetsDir/RelativePath/ImportBytes/ImportBytesTracked/ImportFile/ImportFileTracked/RemoveCreated/WriteStream/MarkdownImage` |
| `internal/export/` | `export.go`（`Options/HTML/documentCSS`）、`block.go`、`inline.go`（转义、`safeURL`、HTML/数学/Mermaid 回退、块/行内渲染） |
| `internal/math/math.go` | `Version`、`Mode/Align/PaintRole/Engine/Request/Result`、`Key`、内嵌字体、Untie 适配 |
| `internal/mermaid/engine.go`、`mermaid.go`、`theme.go` | `Engine/Render/Request/Result/Limits/Theme`、Pele bundle、goja runtime、SVG 提取、错误码映射、主题变量 |
| `internal/recovery/recovery.go` | `Store/Key/NewUntitledKey/IsUntitledKey/Entry(Name)`、`MaxUntitledBytes/ValidUntitledDraft`、`Stamp/Matches/Restore`、`Keeper/NewUntitledKeeper/NoteExistingCopy`（文件型与 Untitled 标签恢复副本与守护）；`recovery_import.go` 负责旧版副本一次性导入 |

### 19.2 关键常量速查

| 领域 | 常量值 | 来源 |
|---|---|---|
| 窗口默认尺寸 | 900×700 | `main.go` |
| 大纲 | 默认宽 220（可拖 140–480，窄窗保留 ≥160 编辑区、下限 140）；级别缩进步长 12；基础内边距 8 | `shell.go` |
| 正文字号 | `fontSize` 设置 10–32 DIP（默认 16）；主编辑器、标题、表格单元格、行内/显示公式（1.25×）、HTML/CSS 根字号、行内图片与脚本按比例缩放；`<sup>/<sub>` 0.72× 基准字号 | `shell.go` / `table.go` / `projection` |
| 标题字号 | H1–H6 = 32/28/24/21/18/16 DIP；字重 700 | `shell.go` |
| 引用条 | 边框宽 4 DIP；替换宽 19 DIP（15 内边距）；引用文本 `TokenComment` 变弱 | `shell.go` / `projection.go` |
| 任务框 | 复选框 14×14；占位 20 DIP；标签 `Done`/`Not done` | `shell.go` |
| 脚本 `<sup>/<sub>` | 字号 ×0.72（以正文 16 DIP 为基准）；上标基线 +0.30×字号；下标 −0.18×字号 | `shell.go` / `table.go` |
| 代码 token 缓存 | 64 项 / 32 MiB；key 语言+行前缀+内容 SHA-256 | `highlight.go` |
| 图片 | 最大显示宽 640 DIP；占位高 96；上下内边距 8；解码最长边 4096；源上限 16384/边、64 Mi 像素；重查冷却 2 秒；支持 PNG/JPEG/GIF/WebP/SVG；查看器缩放 0.5–4×（步进 1.25、双击 2×、键盘平移步长 40） | `images.go` / `image_viewer.go` |
| Mermaid | 最大显示宽 640；高 ≤ 视口 55%；占位高 96；错误卡 64；缓存 64 项/32 MiB；缩放 0.5–4，步进 1.25，双击切换 2×，键盘平移步长 40；内联放大增高、宽超列宽才横向裁切；全屏为左右分栏（左栏编辑共享源缓冲区的完整围栏源码，右栏预览铺满右侧舞台并作为 Fit 预算/测量画布，专用 loader 槽位 -1 合并排队请求，`mermaid-full-lead/tail` 替换标签跟踪可见窗口）；按缩放尺寸重新栅格化 SVG，单边 4096 设备像素封顶；源码 ≤ 100 KiB、边 ≤ 5000、SVG ≤ 4 MiB、≤ 16M 像素、超时 2s | `mermaid.go` / `engine.go` |
| 数学 | 缓存 128 项；占位块高 72；显示内边距 10；显示字号 20；行内字号 16；支持 `$$…$$`/`\[…\]` 与 `$…$`/`\(…\)`；字体 STIX Two Math | `math.go` / `math.go` (shell) |
| 表格 | 行最小高 28（随多行内容增长）；初始工具栏估算 38；默认网格视口最大高 280（可按表完全展开）；槽宽 18；默认最小列宽 88；最大拖拽列宽 1200；行拖拽按实际渲染行边界映射 | `table.go` |
| 设置与缩放 | 默认 fontSize 16、zoom 1、theme system；fontSize 10–32（负值夹到 10，0/NaN 回退 16）；zoom 0.5–3；档位 0.5/0.67/0.75/0.8/0.9/1/1.1/1.25/1.5/1.75/2/2.5/3；settings.json 文件 0600、目录 0700；`theme` 规范化；`sessionTabs` 去空/去重，`sessionActive` 夹到有效索引 | `settings.go` / `preferences.go` |
| 文件树 | 侧栏默认宽 220（可拖 140–480，持久化 `sidebarWidth`）；递归深度上限 32；仅显示 `.md/.markdown`；重名导入/资源命名唯一化；移动用 `UniquePath` 追加 ` 2`… 防覆盖；删除经确认移入系统回收站（MyGo `Shell.TrashItem`）；工作区监听防抖 150 ms/最大延迟 500 ms/轮询 2 s | `filetree.go` / `workspace.go` / `workbench.go` |
| 图片导入 | 最大 32 MiB（SVG 4 MiB）；单边 16384 px；总像素 64M；支持 PNG/JPEG/GIF/WebP/SVG；导入到 `<docDir>/assets/`，重名追加 `-2`…`-1000`；多图失败回滚本批新建文件（回滚错误追加到状态） | `assets.go` / `imageinsert.go` |
| 生命周期 | 单窗口标签工作台（自定义 File/View 菜单；标签切换/关闭提示保存/放弃/取消；会话恢复文件型标签与活动索引；Quick Open 工作区扫描上限 200；重开栈上限 20）；窗口 900×700；文件型与 Untitled 标签由 `internal/recovery` 保存恢复副本（Untitled 上限 1 MiB，key `untitled-<16 hex>`）；旧 recovery 副本启动时一次性导入 | `main.go` / `workbench.go` |

### 19.3 代码与术语表

| 术语 | 含义 |
|---|---|
| 源 / 缓冲区 | MyGo `editor.Buffer` 中的 Markdown 文本，唯一权威内容 |
| 节点 / Node | `internal/markdown` 对一个语法结构的记录（字节区间 + 类型 + 元数据） |
| 投影 / Projection | 从节点+选区计算“哪些源码区间被替换/隐藏、绘制什么”的纯函数结果 |
| 替换 / Replacement | 在编辑器里覆盖某段源码区间的显示文本或对象；底层源字节仍在缓冲区 |
| 块 / Block | 在行之间或行上方插入的原生元素（表格/分隔线/图片/Mermaid/数学块） |
| 揭示 / Reveal | 选区/光标触及结构时取消其隐藏，直接显示可编辑源码 |
| 稳定/稳定错误 | 由后端边界定义的错误码和位置，不包含渲染器内部异常字符串 |
| 快照 / Snapshot | MyGo 文档内容类型，当前是编辑器缓冲区的不可变 `editor.Snapshot`；保存/比较/恢复都围绕它，而不是第二个可编辑模型 |
| 文件宿主 / FileHost | shell 与 workbench 标签宿主之间的最小桥（`SetSnapshot`/`Save`/`State`）；生产为 `tabDocumentHost`，测试用 fake |
| 工作区宿主 / WorkspaceHost | 文件树所需的原生文件夹选择、删除确认与打开文件回调；主程序用 MyGo 实现 |
| 媒体宿主 / MediaHost | 图片选择回调（`PickImage`）；未绑定时 Insert Image 回退占位 |

### 19.4 ADR 索引

全部 54 篇已接受 ADR 位于 `docs/decisions/0001…0054`（编号 0001–0054 连续），主题摘要见第 3.14 节；ADR 0050 记录脚注、GitHub 提示块、front matter 与 `[TOC]` 扩展，ADR 0051 记录编辑器视图模式与打印预览回退，ADR 0052 记录 English/简体中文界面语言支持，ADR 0053 记录懒加载异步工作区文件树，ADR 0054 记录命名编码主题预设。新增/修改架构决策应写新 ADR 并在此文档同步；本手册不改变任何已接受 ADR。

### 19.5 文档可信度与已知过期内容

- **权威顺序**：源码 + 测试 > `docs/decisions/` ADR > `docs/PROJECT_STATE.md` / `docs/ROADMAP.md` / `docs/TESTING.md` > 根目录演示/历史文档。
- 本手册已按 2026-12-25 工作树更新：覆盖界面语言 English/简体中文、Settings Language 选择器与实时切换（ADR 0052）、Focus Mode（F8）/Typewriter Mode（F9）与打印预览回退 File > Print (PDF Preview)…（ADR 0051）、脚注、GitHub 提示块、front matter 与 `[TOC]` 扩展（ADR 0050，见 6.16、15.6/15.7 与 17.3），以及文件型标签会话恢复、Quick Open、Ctrl+Tab 文档切换与标签溢出/拖动/重开（ADR 0044，含 ADR 0042/0036/0041 修正）、本地诊断日志与 View 菜单 Open Log Folder / Copy Diagnostics（ADR 0045）、图片升级（ADR 0046：WebP/SVG 安全渲染、块级/浮动图片查看器、批次回滚与 Untitled Save As 插图）、独立 HTML 导出渲染一致性（ADR 0047）、设置对话框与外观主题/正文字号缩放（ADR 0048）、文件树工作区监听/上下文菜单/树内移动/系统回收站删除（ADR 0049）、Mermaid 全屏左右分栏源码编辑/实时预览（ADR 0024/0034 修正案）、单窗口文档标签（ADR 0042）、本地文件链接、链接标签蓝色、表格默认展开、右浮动 HTML 图片与标签图标对齐（ADR 0043），并保留既有 PDF/HTML 导出、工作区文件树与持久化偏好、图片渲染、HTML/CSS、表格选区、数学与 Mermaid 限制。
- `all-features.md` 同步更新为当前实现的特性演示与回归语料（新增桌面集成/交互自检，修正 Mermaid EOF、HTML/CSS、表格键盘与图片/文件能力描述）；用 `./paper all-features.md` 或 File > Open… 打开。它与 `docs/TESTING.md` 的人工矩阵配合使用。
- 历史 ADR 中仍保留的旧语料片段（例如 GPUI 链接示例、旧 Mermaid EOF 简述）只反映当时讨论，不代表当前实现；以 ADR 修正案/新 ADR 和源码为准。`docs/TESTING.md` 若仍含旧版单窗口/无 Ctrl+O 条目，以本手册、源码与 ADR 0035/0036/0037/0032/0030/0018 修正案为准（该文件由另一文档维护任务负责）。
- `docs/TESTING.md`、`docs/PROJECT_STATE.md` 中的基准数字带有机型条件，不是跨机器性能承诺。第 18.1 节的历史验证记录仅代表当时批次，当前包数/测试数应以实际命令输出为准。
- 真实窗口的人工验证矩阵（系统菜单/对话框、本地链接交给 OS opener、拖放、剪贴板图片、IME、标签点击/悬停、浮动图片渲染与版面）仍需按平台手测；无头测试只覆盖逻辑与渲染像素。
- 本手册由文档维护角色基于当前本地分支源码、测试与 ADR 整理；任何后续源码行为变化都应同步更新本手册对应章节。导出菜单文案、默认文件名与状态消息已按合并后的 ADR 0038 实现核对。

---

*文档版本：2027-01-02 · 对应工作树（ADR 0053 懒加载异步工作区文件树 + ADR 0054 命名编码主题预设 + ADR 0052 界面语言 English/简体中文 + ADR 0051 编辑器视图模式与打印预览回退 + ADR 0050 Markdown 扩展（脚注/GitHub 提示块/front matter/独立 [TOC]）+ ADR 0044 会话/标签恢复、Quick Open 与标签溢出/拖动/重开 + ADR 0045 本地诊断日志 + ADR 0046 图片升级（WebP/SVG/查看器/批次回滚/Untitled Save As 插图）+ ADR 0047 独立 HTML 导出渲染一致性 + ADR 0048 设置对话框/外观主题/正文字号缩放 + ADR 0049 文件树工作区监听/上下文菜单/树内移动/系统回收站删除 + ADR 0042 单窗口文档标签 + ADR 0043 本地链接/链接标签蓝色/表格默认展开/右浮动 HTML 图片 + ADR 0024/0034 修正案 Mermaid 全屏左右分栏源码编辑/实时预览）· 维护角色：Architect*