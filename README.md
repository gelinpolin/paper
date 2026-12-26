# Paper

> 原生 Markdown WYSIWYG 编辑器 · Go + MyGo Native UI · 遵循 Typora Live Preview 体验

<img src="assets/icon.png" width="128" alt="Paper 图标" align="right">

Paper 是一个用 Go 和 [MyGo](https://github.com/egoist/mygo) Native UI 编写的桌面 Markdown 编辑器。它不是 WebView 包装器：编辑区、表格、图片、数学公式、Mermaid 图表、文件树和界面控件全部由原生 UI 绘制。编辑体验对齐 Typora Live Preview：语法标记在光标离开时隐藏，在光标进入时按源码范围揭示。

**Markdown 源码是唯一事实来源。** 缓冲区里的普通 Markdown 文本就是文档本身；解析树、语法节点、投影、装饰、布局缓存和渲染控件都是派生状态，可以随时丢弃并从源码重建。渲染和编辑命令不会悄悄改写源码；保存时逐行保留原有行尾和拼写。

[English summary](#english-summary) · [安装与构建](docs/INSTALL.md) · [用户手册](docs/USER_MANUAL.md) · [许可证](#许可证)

## 截图

| 表格编辑 | 代码高亮 |
|---|---|
| ![表格编辑](docs/images/m2b-table.png) | ![代码高亮](docs/images/code-syntax-highlighting.png) |
| **数学公式** | **Mermaid 图表** |
| ![数学公式](docs/images/math-rendering.png) | ![Mermaid 图表](docs/images/m5-mermaid-block.png) |

更多截图（大纲、图片、表格交互、Mermaid 缩放与全屏、Source Code Mode 等）见 [`docs/images/`](docs/images/)。HTML/CSS、文件树与 HTML/PDF 导出菜单目前以无头测试和人工矩阵条目覆盖，没有新增真实窗口截图。

## 核心特性

- **Live Preview**：标题、粗体/斜体/删除线/下划线/行内代码、链接、引用、列表、任务列表、表格、围栏代码、图片、HTML/CSS、数学公式和 Mermaid 图表在编辑区按需渲染；光标进入时揭示精确源码，离开后恢复预览。
- **Markdown 扩展**：脚注（`[^label]` 引用与 `[^label]:` 定义，支持缩进续行与 CJK 标签；上标编号链接、定义徽标/背景、点击跳转、HTML 脚注列表/回链与 PDF 文末脚注）、GitHub 提示块（`> [!NOTE|TIP|IMPORTANT|WARNING|CAUTION]` 彩色左边框/图标/标题，未知标记保持普通引用）、文档开头 YAML/TOML front matter（独立元数据卡片、导出标题回退、不误判为分隔线/Setext 标题）、独立 `[TOC]`/`[toc]`（就地派生目录、点击滚动、HTML/PDF 内部链接）；源码始终逐字节保留，光标/选区揭示精确源码（ADR 0050）。
- **源码唯一事实来源**：所有格式和结构命令都转换为源缓冲区编辑；撤销/重做作用于源码；保存保持原始行尾、空格和语法拼写。
- **完整编辑能力**：标题 1–6 与段落命令、引用、有序/无序列表、任务列表、围栏代码块、表格、图片、链接与锚点跳转（含原始 HTML `<a href>`；链接标签以链接蓝色显示，按住 Ctrl/Cmd 悬停链接显示手型指针并为整条链接标签加链接色下划线；本地 Markdown 文件链接打开/聚焦标签并可跳到 `#标题`，其他本地文件/目录交给系统打开）、行内代码、`<u>/<ins>` 下划线、删除线、清除格式、块内拆分、emoji 短代码、查找替换、跳转行、大纲侧栏、Source Code Mode。
- **编辑器视图模式与打印预览**：View > Focus Mode（`F8`）只保持当前块/段落及选区触及块的正常对比度；其余**编辑器文本**通过 MyGo `SemanticTokens` 弱化到 38% 不透明度，链接引用定义行（含仅定义文档）、多行定义、告警标记行与脚注定义标记行在编辑时同样保持正常。表格、原生 HTML 块、图片、Mermaid、数学块、任务复选框等 `editor.Block` 控件不参与弱化、保持完整对比度；Source Code Mode 同样只弱化文本。View > Typewriter Mode（`F9`）在移动、输入、粘贴、撤销/重做与 IME 提交后把光标行保持在视口中央（活动表格单元格/网格选区、IME 组合期间、Mermaid 全屏/图片查看器/设置/窗口提示弹窗与 Quick Open 打开时暂停；结束单元格、清除网格选区或关闭这些弹窗/Quick Open/设置后无需下一次输入即恢复居中；resize 立即居中；减少动态效果时直接跳转）。两者默认关闭，写入 `settings.json` 的 `typewriter`/`focusMode`，重启恢复并跨标签广播，不改源码、选区或撤销历史。File > Print (PDF Preview)…（`CmdOrCtrl+Shift+P`；`CmdOrCtrl+P` 已用于 Quick Open）用现有纯 Go A4 PDF 管线在后台生成临时 `preview.pdf`，再交给系统 PDF 查看器打开并打印——这是 PDF 预览/打开回退，**不是 OS 原生打印对话框**（MyGo beta.16 的 `Page.Print` 仅支持 WebView）；无活动单元格时源快照只读，若有活动表格单元格挂起文本则与 Save/PDF 导出一样先把该单元格文本提交为一个普通可撤销编辑再取只读快照；失败会删除临时目录，成功文件保留供查看器读取，之后每次成功打印按 24 小时/最多 8 份清理 `paper-print-*` 临时目录（其他临时目录不动）。
- **原生文件工作流**：单窗口文档标签页（标签显示文档名/修改标记，关闭 `×` 与新建 `+` 图标固定居中按钮，标签栏可横向滚动并用 `All Tabs` 菜单到达任何标签，支持拖动重排/视图菜单左右移动）、File 菜单（New / Open / Open Recent / Quick Open… / Reopen Closed Tab / Save / Save As / Revert / Export to HTML / Export to PDF / Settings…（`CmdOrCtrl+,`） / Close Tab / Quit）、View 菜单的 Next/Previous Tab、原生打开/保存对话框、最近文件、仅显式保存（无后台自动保存）、关闭/退出时对未保存修改弹保存/放弃/取消提示、未保存/只读/外部修改/文件被删除时的提示与恢复副本（含 1 MiB 上限内、编辑中的 Untitled 草稿快照）。启动时无 CLI 文件参数会从 `settings.json` 恢复上次打开的文件型标签（顺序与活动标签；缺失/非法路径跳过；CLI 参数优先覆盖）；`Ctrl/Cmd+P` 打开 Quick Open（过滤打开的标签与工作区 Markdown 文件），`Ctrl+Tab`/`Ctrl+Shift+Tab` 切换文档，`Cmd/Ctrl+Shift+T` 从有界栈重开已关闭的文件型标签（Untitled 标签不进入会话且不可重开；编辑中的 Untitled 草稿由 `internal/recovery` 在崩溃后恢复）。Save As 与文件树文件重命名强制 Markdown 扩展名（无扩展名补 `.md`，其它扩展名明确拒绝），Save As 还会拒绝已被另一标签打开的路径，避免重启时静默丢失标签。每个标签保留独立源码缓冲区、撤销历史和视图状态；不做通用分屏（仅 Mermaid 全屏查看器为左右源码/预览分栏）。
- **界面语言（i18n，ADR 0052）**：Settings 新增 Language 选择器（跟随系统 / English / 简体中文，持久化为 `settings.json` 的 `language`，旧文件默认 `system`）。界面文案覆盖菜单、对话框/提示/状态、标签栏/侧栏/大纲/状态栏、文件树与工作区操作、表格、图片查看器、数学/HTML/Mermaid 标签、诊断、导出/PDF/打印预览对话框和 Quick Open；切换语言实时重建界面并更新 MyGo 原生控件 locale，不修改 Markdown 源码、选区、版本或撤销历史。未命名标签的显示名本地化为“未命名/未命名 2…”而内部会话/恢复 key 保持 `Untitled`；CLI 用法/错误、日志、导出文档正文/标题/脚注与部分底层 OS/工作区错误详情仍为英文；仅支持 English 与简体中文（`zh-Hans`）。
- **标签式侧栏与持久化设置**：状态栏最左侧只有一个带底色/边框/悬停/选中态的 `Sidebar` 按钮（文件名在最右端），控制同一默认 220 DIP、右边界可拖动调整宽度（140–480 DIP，双击重置，键盘方向键/Home/End 微调，持久化 `sidebarWidth`）的侧栏；窄窗口自动收窄布局宽度以保留至少 160 DIP 编辑区并保持手柄可达；侧栏顶部用 MyGo `ui.Tabs` 区分 `Outline` 与 `Files` 标签。Files 操作位于顶层 `Workspace` 菜单（`Open Folder…`、`New File…`、`New Folder…`、`Rename…`、`Move to…`、`Delete…`、`Refresh`）与行/面板右键及菜单键上下文菜单，侧栏内不再有操作按钮；选择工作区后可浏览目录、打开 Markdown、新建文件/文件夹、重命名/移动（打开中的标签、恢复副本与会话路径跟随，移动/重命名保留未解决的 Conflict/Deleted 状态与保存基线）、带确认移入系统回收站和刷新；文件树在视图挂载且配置工作区时由 MyGo 目录监听防抖（150–500 ms）自动刷新（忽略隐藏项、.git、node_modules 子项与非 Markdown 文件，但 node_modules 目录行本身的新增/删除仍刷新且不展开其子项；监听失败或超大目录仍可手动 Refresh；根目录删除后可通过手动 Refresh 等同步点重启监听），并保留展开、选中与当前文档高亮；行/面板右键及菜单键提供 Open、New File…、New Folder…、Rename…、Delete…、Move to…、Copy Path、Reveal in File Manager、Refresh、Open Folder…（不可用项带说明禁用），支持树内拖动文件/文件夹到文件夹或根行（UniquePath 防覆盖、路径/符号链接/自身/后代守卫）以及键盘替代 Move to…，外部 OS 拖放行为不变；工作区路径、侧栏可见性/当前标签/宽度（`sidebarWidth`，140–480 DIP）、窗口缩放、正文字号（10–32 DIP）、外观主题（`system`/`light`/`dark`）、`typewriter`/`focusMode` 与文件型标签会话（`sessionTabs`/`sessionActive`）持久化到用户数据目录的 `settings.json`；`File > Settings…`（`CmdOrCtrl+,`）打开原生模态设置对话框（外观、正文字号步进/文本校验、缩放、侧栏开关，以及工作区/会话只读摘要；Tab 循环/Esc/点击外部关闭并恢复编辑器焦点），字号与主题实时应用到所有标签和预览而不改源码/选区/撤销。删除移入系统回收站/废纸篓（无应用内回收站或撤销，恢复通过系统回收站）。
- **本地诊断日志**：标准错误/日志同时写入 `<用户数据目录>/logs/paper.log`（每个文件上限 1 MiB，轮转保留 `paper.log.1`，POSIX 下目录 `0700`、文件 `0600`；目录或文件不可写时自动回退为仅 stderr，不阻塞启动）；日志仅保存在本机（无遥测、无网络），不记录文档内容、剪贴板内容或密钥。View 菜单提供 `Open Log Folder` 与 `Copy Diagnostics`（均无快捷键；后者仅复制版本、OS、架构与日志路径/状态）。Windows `-H=windowsgui` 隐藏 stderr 时仍可在日志文件中查看失败原因。
- **图片插入、粘贴与拖放**：原生图片选择器（PNG/JPEG/GIF/WebP/SVG）、系统剪贴板 PNG 粘贴和文件拖放都会生成普通 Markdown 图片语法；位于文档目录内的图片原地引用，其他图片复制到文档旁的 `assets/` 并自动去重命名；单次操作一个撤销步骤，活动表格单元格同样可用。绑定工作台的 Untitled 文档会先走 Save As 再导入（取消/保存失败不改源、不调用选择器）；多图拖放部分失败会删除本批新复制的文件，原地引用与用户已有文件不受影响，回滚错误追加到状态；撤销/重做不删除已复制资产（保证 redo 可用，自动孤儿清理不在本版范围）。
- **图片渲染**：独占一行的块级图片居中按比例适配编辑器列宽（最大 640 DIP）；本地 PNG/JPEG/GIF/WebP 与 SVG（MyGo 原生矢量解析，仅 UTF-8，拒绝 script/foreignObject/事件属性/尾随内容与第二个根；URL 检查仅作用于 `<style>` 文本、`style`、`href`/`src` 与绘制/引用属性，拒绝外部 URL、@import、script/expression 与非片段 `url(...)`；普通文本 `url(foo)` 与 `id="data:x"` 可正常渲染；嵌套 `data:image/svg+xml` 递归校验，不支持特性回退 alt）共用异步加载器；raw HTML `<img>` 支持 `width`/`height`/`align`/内联 `style`/`max-width`，可渲染 HTML 块内部的 `<img>` 走同一异步加载器；右对齐的独立 raw HTML `<img>` 后紧跟一个顶层段落时采用 GitHub 风格左文右图绕排（段落为派生只读显示，点击/触碰一起揭示图片行和整段源码；仅支持该情形）；正文、标题、列表、引用、强调和链接中的非块级 Markdown 图片与单行 HTML `<img>` 以行内图片绘制（受 MyGo 单行高限制）；非活动表格单元格内 Markdown/引用式/链接包裹/独立 HTML 图片原生显示并随异步加载、列宽调整与展开/收起重排，活动单元格仍编辑源码；远程/缺失/坏图显示 alt 回退。就绪块级图片（Markdown、独立 raw HTML `<img>` 及右浮动 HTML 图片）在**图片自身右上角**显示紧凑的显式 `⤢` 按钮（随左/中/右对齐移动；仅指针点击或辅助技术 press 操作激活，没有专用快捷键，Tab/Enter 仍由编辑器处理而不是按钮键盘激活路径；显示尺寸任一边 <20 DIP 的极小图片——如 16×16 图标——隐藏按钮，点击图片中心仍揭示源码/打开链接）打开原生图片查看器：支持放大/缩小（0.5–4×）、Fit/重置、拖拽平移、Ctrl/Cmd+滚轮/捏合缩放、双击 2×/适配、聚焦视口后 +/−/0/方向键，以及 Esc/Close/背景关闭；窗口缩放时 Fit 视图自动重新适配，查看操作不修改源码、选区或撤销历史。
- **HTML/CSS 原生渲染**：受支持的 raw HTML 块和行内标签使用原生控件绘制基本 CSS（颜色、字号、字重/样式、文本装饰、背景、宽高、margin/padding、边框、圆角、display/flex 子集、gap，以及属性/结构选择器、兄弟选择器、`!important` 和首个 `font-family`）；`<style>` 规则只影响显示，光标进入时揭示源码，不执行脚本、不加载外部资源。
- **表格交互**：单元格直接编辑、工具栏/右键菜单、行列增删、拖拽重排、列宽调整、多行 `<br>` 与 CJK 软换行、多单元格矩形选区与 TSV 复制/剪切/粘贴、展开/收起（默认完全展开显示全部行，可折叠为 280 DIP 内部滚动视口），以及键盘网格范围选择（方向键移动、`Shift`+方向键扩展、`Tab`/`Home`/`End`、`Enter` 编辑、`Esc` 清除、`Ctrl/Cmd+A` 选中整表）。
- **数学公式**：内联/显示公式，使用 Untie TeX 排版内核和嵌入式 STIX Two Math 字体，纯 Go 渲染，不依赖外部 LaTeX。
- **Mermaid 图表**：内嵌 goja 运行 Pele 渲染 SVG，支持缩放、平移、全屏查看和在位源码编辑；全屏查看器为左右分栏——左侧直接编辑该围栏块的完整 Markdown 源码（含开闭 fence，走文档源缓冲区与共享撤销历史），右侧通过现有异步加载器实时预览并显示错误/加载状态；不访问浏览器 DOM 或网络。
- **独立 HTML 导出**：菜单提供 `File > Export to HTML…`，经原生保存对话框输出带内嵌 CSS 的独立离线 HTML 文档；复用 `internal/htmlcss` 渲染受支持的 raw HTML/CSS 块与成对行内 HTML（白名单标签/属性 + 计算后内联样式，样式块只参与计算不输出），数学公式经 `internal/math` 输出静态无脚本 SVG，闭合 Mermaid 围栏经 `internal/mermaid` 输出静态 SVG（严格 SVG 白名单重建/清洗，失败/不支持/末尾无换行回退转义围栏源码），围栏代码使用 MyGo 纯 Go 分词器高亮；输出不含 JavaScript、不内嵌或主动加载外部 CSS/字体/图片（链接/图片 URL 按既有策略保留），脚本/事件处理器/危险 URL 不会写入，源文件不被修改（ADR 0047）；导出先经 `ExportSource` 取快照：无活动表格单元格时只读，若活动表格单元格有挂起文本则先按 Save 语义提交为普通可撤销编辑再取快照（主选区不变）；脚注/提示块/TOC 与 front matter 标题映射见 ADR 0050。
- **PDF 导出**：`File > Export to PDF…` 经原生保存对话框输出 A4 多页 PDF（保存后后台渲染，不阻塞窗口）；内嵌 Droid Sans 常规/粗体/CJK/多语脚本、DejaVu Sans、Noto Sans Symbols/Symbols 2、Noto Emoji（单色矢量）与 Liberation Mono 字体回退栈，非 BMP 字符经 PUA 重映射，支持中英文、emoji、稀有符号与多语言、真倾斜斜体与拉丁粗体、等宽语法高亮代码；块级与行内 HTML/CSS 复用 `internal/htmlcss` 原生排版（背景、边框、圆角、flex、pre、链接、图片、行内样式/语义标签与内嵌 Markdown），数学公式以向量排版（块级与行内），表格完整展开并跨页重复表头，Mermaid 以 8× 高分辨率整图缩放居中，本地及 `data:` 图片完整嵌入（PNG/JPEG/GIF/WebP，含行内 Markdown 图片与 HTML `<img>`；SVG 回退 alt；栅格图统一受 16384 px/边与 64M 像素上限约束）；每个渲染的 Markdown 标题生成 PDF 书签/大纲（脚注定义内的标题不进入大纲/TOC/PDF 书签）并支持 `#标题` 内部链接跳转（含 Markdown、HTML `<a href>`、表格单元格与重复/CJK 锚点）。
- **原生 UI**：复用 MyGo `ui/editor` 的缓冲区、选区、撤销/重做、IME 和布局；没有 WebView、HTML 或 JavaScript 作为主编辑器。
- **编辑与视图快捷键**：保留 Typora 对齐的格式快捷键，并新增 View 菜单的文档标签切换/移动、侧栏/大纲/文件树、缩放、全屏命令与 Workspace 菜单的文件操作；Quick Open `Ctrl/Cmd+P`、重开已关闭标签 `Ctrl/Cmd+Shift+T`、切换标签 `Ctrl+Tab`/`Ctrl+Shift+Tab`；macOS 使用 `Cmd`（`Ctrl+Tab` 用 Control），Linux/Windows 使用 `Ctrl`。

## 环境要求

- **Go**：`go.mod` 声明 `go 1.27.3`，请使用 Go 1.27.3 或更高版本。
- **构建依赖**：只需要 Go 工具链；不需要 cgo，不需要 Bun、Node.js 或 WebView 工具链。首次构建需要能获取 `go.mod` 中的模块。
- **运行时**：
  - **Linux**：GTK 4（MyGo Native UI 运行时依赖）；有驱动时使用 Vulkan。
  - **macOS**：macOS 13 或更高版本（Go 1.27 链接器的最低系统版本，也是 MyGo 的默认最低版本）。
  - **Windows**：Windows 10/11；原生 UI 不需要 WebView2。
- **可选**：`make` 用于快捷构建/测试/打包；MyGo CLI 仅在选择 MyGo 原生打包时可选，不是普通 `go build` 的必需项（见 [docs/INSTALL.md](docs/INSTALL.md)）。

## 快速开始

```sh
# 直接构建并运行
go build -o paper .
./paper README.md

# 开发期直接运行
go run . README.md

# 或使用 Makefile（自动从 git describe 注入版本号）
make build
./paper README.md
```

`make` 还提供：

| 目标 | 作用 |
|---|---|
| `make test` | `go test -count=1 ./...` |
| `make race` | `go test -race -count=1 ./...` |
| `make vet` | `go vet ./...` |
| `make fmt` / `make fmt-check` | `go fmt ./...` / 检查 `gofmt -l .` 是否为空 |
| `make tidy-check` | `go mod tidy -diff` |
| `make bench-smoke` / `make fuzz-smoke` | 固定 1 次迭代的运行基准 / 10 秒有界模糊测试 |
| `make install` | 安装到 `$(DESTDIR)$(PREFIX)/bin`（默认 `/usr/local/bin`，可用 `PREFIX=$HOME/.local`） |
| `make dist` | 交叉构建发布归档与校验和到 `dist/` |

更多平台说明、交叉编译、校验和验证和安装细节见 [docs/INSTALL.md](docs/INSTALL.md)。

## 命令行

```text
paper [--help] [--version] [file.md ...]
```

- `paper`：恢复上次会话中仍存在的文件型文档标签（顺序与活动标签）；没有可用会话标签或全部缺失/非法时打开一个无路径的 `Untitled` 空缓冲区（可 `File > Save` / Save As 保存）。编辑中的 Untitled 草稿由 `internal/recovery` sidecar 在崩溃/强杀后恢复为已编辑的 `Untitled`/`Untitled N` 标签（不写任何 `.md`，上限 1 MiB）；Untitled 标签不进入 `sessionTabs`，也不能通过 Reopen Closed Tab 重开。
- `paper file.md`：打开已有 Markdown 文件；文件不存在、目录或非 `.md`/`.markdown` 时报错退出（退出码 1）。CLI 文件参数优先于上次会话，不恢复旧会话标签并以本次打开的文件覆盖会话。
- `paper a.md b.md ...`：在同一窗口内为每个文件打开文档标签；通过菜单、本地链接或拖放打开已存在的文档会聚焦现有标签。
- `-h` / `--help`：打印用法和全部标志说明。
- `-v` / `--version`：打印构建版本（由 `-ldflags "-X main.version=..."` 注入）。
- `--`：结束标志解析，之后以 `-` 开头的文件名按文件路径处理；未知标志以退出码 2 拒绝。

系统文件管理器的“打开方式”/打开文件事件由 `main.go` 注册的 MyGo `App.OnOpenFiles` 回调交给 workbench：同一打开事件的多条路径在一次窗口更新内按顺序打开/聚焦对应文档标签（重复路径聚焦已有标签，无法读取的路径跳过且不阻断后续路径）。`mygo.json` 为 `.md`/`.markdown` 声明了 `fileAssociations`，经 MyGo CLI 打包后系统可在 Finder/资源管理器/桌面条目中提供 Paper；普通 `go build` 二进制不会自行注册系统文件关联，但仍会处理系统/命令行交给进程的打开事件。

## 菜单与视图

File 菜单由 Paper 自定义并在各平台保持一致；Edit 使用 MyGo 默认编辑角色；View、Workspace 与 macOS Window 菜单由 Paper 安装：

- **File**：New、Open、Open Recent、Quick Open…（`CmdOrCtrl+P`）、Save、Save As…、Revert、Export to HTML…、Export to PDF…、Print (PDF Preview)…（`CmdOrCtrl+Shift+P`，生成临时 A4 PDF 后用系统 PDF 查看器打开打印，非原生打印对话框）、Close Tab、Reopen Closed Tab（`CmdOrCtrl+Shift+T`）、Settings…（`CmdOrCtrl+,`）、Quit；任何平台都没有 Duplicate/Rename/Move To 文档角色，需要新路径时使用 Save As（文件树操作负责重命名/删除文件）。
- **Edit**：系统/MyGo 默认编辑菜单（Cut/Copy/Paste/Select All/Undo/Redo 等），与编辑器、活动单元格和表格选区路由集成。
- **View**：Next Tab（`Ctrl+Tab`）、Previous Tab（`Ctrl+Shift+Tab`）、Move Tab Left / Move Tab Right（无快捷键，拖动重排的键盘替代）、Focus Mode（勾选项，`F8`）、Typewriter Mode（勾选项，`F9`）、Toggle Sidebar（无快捷键，保留当前侧栏标签）、Toggle Outline（`CmdOrCtrl+Shift+L`）、Toggle Files（`CmdOrCtrl+Shift+E`）、Zoom In（`CmdOrCtrl+Shift+=`）、Zoom Out（`CmdOrCtrl+Shift+-`）、Actual Size（`CmdOrCtrl+Shift+0`）、Toggle Full Screen（原生窗口角色）、分隔线后 `Open Log Folder` 与 `Copy Diagnostics`（诊断入口，均无快捷键）。
- **Workspace**：Open Folder…、New File…、New Folder…、Rename…、Move to…、Delete…、Refresh（均无快捷键）；这些是原 Files 侧栏操作，菜单动作按当前窗口在 UI 线程执行；Delete… 经确认后移入系统回收站，Move to… 打开工作区相对目标文件夹提示（与树内拖动等价）。
- 侧栏使用 `Outline`/`Files` 标签并记住当前标签；状态栏单一 `Sidebar` 按钮控制显示/隐藏；拖动侧栏右边界可调整宽度（默认 220 DIP，140–480，双击恢复默认），宽度随 `settings.json` 持久化。
- 缩放按固定档位在 0.5–3 倍间切换并持久化，所有文档标签共享；`File > Settings…`（`CmdOrCtrl+,`）提供外观主题（跟随系统/浅色/深色）、正文字号 10–32 DIP、缩放、侧栏开关和界面语言（跟随系统 / English / 简体中文），并实时应用到所有标签；主题/字号/缩放/语言随 `settings.json` 持久化。

## 快捷键摘要

macOS 使用 `Cmd`，Linux/Windows 使用 `Ctrl`。File 菜单的文档快捷键由原生菜单和平台约定提供；完整表格（包括表格活动单元格覆盖键位和未实现的 Typora 快捷键）见 [用户手册第 14.3 节](docs/USER_MANUAL.md#14-右键菜单工具栏与快捷键总表)。

| 操作 | macOS | Linux / Windows |
|---|---|---|
| 保存 | `Cmd+S` | `Ctrl+S` |
| 新建 / 打开 | `Cmd+N` / `Cmd+O` | `Ctrl+N` / `Ctrl+O` |
| 粗体 / 斜体 / 下划线 | `Cmd+B` / `Cmd+I` / `Cmd+U` | `Ctrl+B` / `Ctrl+I` / `Ctrl+U` |
| 行内代码 | `` `Cmd+Shift+` `` | `` `Ctrl+Shift+` `` |
| 删除线 | ``Ctrl+Shift+``` | `Alt+Shift+5` |
| 链接 / 图片 | `Cmd+K` / `Cmd+Ctrl+I` | `Ctrl+K` / `Ctrl+Shift+I` |
| 清除格式 | `Cmd+\` | `Ctrl+\` |
| 标题 1–6 / 段落 | `Cmd+1…6` / `Cmd+0` | `Ctrl+1…6` / `Ctrl+0` |
| 引用 / 表格 | `Cmd+Alt+Q` / `Cmd+Alt+T` | `Ctrl+Shift+Q` / `Ctrl+T` |
| 有序 / 无序列表 | `Cmd+Alt+O` / `Cmd+Alt+U` | `Ctrl+Shift+[` / `Ctrl+Shift+]` |
| 代码围栏 / 数学块 | `Cmd+Alt+C` / `Cmd+Alt+B` | `Ctrl+Shift+K` / `Ctrl+Shift+M` |
| 查找 / 替换 | `Cmd+F` / `Cmd+H` | `Ctrl+F` / `Ctrl+H` |
| Source Code Mode | `Cmd+/` | `Ctrl+/` |
| Focus Mode / Typewriter Mode | `F8` / `F9` | `F8` / `F9` |
| Print (PDF Preview)… | `Cmd+Shift+P` | `Ctrl+Shift+P` |
| 侧栏开关（当前标签） | 状态栏 `Sidebar` 按钮 / View > Toggle Sidebar | 同 |
| Files 侧栏标签 | `Cmd+Shift+E` | `Ctrl+Shift+E` |
| Outline 侧栏标签 | `Cmd+Ctrl+1` 或 `Cmd+Shift+L` | `Ctrl+Shift+1` 或 `Ctrl+Shift+L` |
| 放大 / 缩小 / 实际大小 | `Cmd+Shift+=` / `Cmd+Shift+-` / `Cmd+Shift+0` | `Ctrl+Shift+=` / `Ctrl+Shift+-` / `Ctrl+Shift+0` |
| 复制渲染文本 / 复制源码 | `Cmd+C` / `Cmd+Shift+C` | `Ctrl+C` / `Ctrl+Shift+C` |
| 粘贴纯文本 | `Cmd+Shift+V` | `Ctrl+Shift+V` |
| 块内拆分 | `Cmd+Enter` | `Ctrl+Enter` |
| 打开链接 / 链接定义 | `Cmd+单击` 或 `F12` | `Ctrl+单击` 或 `F12` |
| Quick Open | `Cmd+P` | `Ctrl+P` |
| 上一 / 下一文档标签 | `Ctrl+Shift+Tab` / `Ctrl+Tab` | `Ctrl+Shift+Tab` / `Ctrl+Tab` |
| 重开已关闭标签 | `Cmd+Shift+T` | `Ctrl+Shift+T` |
| 设置 | `Cmd+,` | `Ctrl+,` |

## 测试与发布

```sh
gofmt -l .
go build ./...
go vet ./...
go test -count=1 ./...
go test -race -count=1 ./...
```

Linux 无显示环境可运行 `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...`。测试覆盖说明、人工验证矩阵和性能记录见 [docs/TESTING.md](docs/TESTING.md)。

GitHub Actions：

- [`.github/workflows/ci.yml`](.github/workflows/ci.yml)：Ubuntu 运行 gofmt、`go mod tidy -diff`、完整构建、vet、全部 18 个包的测试和 race，并运行有界性能基准烟测（`-benchtime=1x`）与模糊测试烟测（`-fuzztime=10s`）；macOS/Windows 构建全部包，并对其余纯 Go 包运行 vet 与测试（动态列出包，新增包不会遗漏）。
- [`.github/workflows/release.yml`](.github/workflows/release.yml)：推送 `v*` 标签或手动 `workflow_dispatch` 时，运行 gofmt、`go mod tidy -diff`、构建、vet、完整测试与 race，交叉构建 `linux`、`darwin`、`windows` 的 `amd64`/`arm64` 归档（`paper-<version>-<os>-<arch>.tar.gz`）和 `checksums.txt`，上传到 GitHub Release。

当前发布归档是**普通 Go 可执行文件**的 tar.gz，不包含 macOS `.app`/`.dmg`、Windows NSIS 安装程序、Linux `.deb`/`.rpm`/桌面条目或 `install.sh`，也没有代码签名或 Apple 公证。仓库提供了 [`mygo.json`](mygo.json) 打包元数据（名称、标识符、版本、MIT 许可证、图标和 `.md`/`.markdown` 文件关联），供以后接入 MyGo CLI 时使用；当前模块没有把 MyGo CLI 固定为 `go tool`，发布流程使用可验证的纯 Go 构建。详见 [docs/INSTALL.md](docs/INSTALL.md)。

## 文档索引

| 文档 | 内容 |
|---|---|
| [docs/USER_MANUAL.md](docs/USER_MANUAL.md) | 用户操作手册与内核设计：语法逐项指南、表格、公式、Mermaid、HTML/CSS、查找/大纲、快捷键、文件工作流、已知限制、测试命令 |
| [docs/INSTALL.md](docs/INSTALL.md) | 平台构建/运行、Makefile、交叉编译与发布、可选 MyGo 打包、文件关联、安装与故障排查 |
| [docs/TESTING.md](docs/TESTING.md) | 自动化测试、截图、性能与人工验证矩阵 |
| [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) | 源码优先架构基线和数据流 |
| [docs/PRODUCT.md](docs/PRODUCT.md) | 产品定位、体验目标和范围 |
| [docs/ROADMAP.md](docs/ROADMAP.md) | 里程碑和实现状态 |
| [docs/PROJECT_STATE.md](docs/PROJECT_STATE.md) | 当前项目快照 |
| [docs/decisions/](docs/decisions/) | 架构决策记录（ADR） |
| [docs/HANDOFF.md](docs/HANDOFF.md) | 最近一次会话交接 |
| [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) | 直接/间接依赖、许可证和嵌入式字体声明 |
| [CONTRIBUTING.md](CONTRIBUTING.md) | 贡献流程、源码优先约束、构建/测试命令与依赖策略 |
| [SECURITY.md](SECURITY.md) | 漏洞报告流程、支持版本与依赖安全更新 |
| [CHANGELOG.md](CHANGELOG.md) | 基于 Git 历史整理的变更记录 |

## 已知限制

完整清单见 [用户手册第 17 节](docs/USER_MANUAL.md#17-已知限制清单)。以下是影响日常使用的主要边界：

- 界面语言仅支持 English 与简体中文（`zh-Hans`，所有中文变体归一为简体，其余系统首选语言回退 English；无 RTL/复数/区域数字格式）；CLI 用法/错误、日志、导出文档正文/标题/脚注/元数据和部分底层 OS/工作区错误详情未本地化；语言切换的实时界面重建依赖 MyGo `DynamicOn`/`Watch`，真实窗口中的原生菜单/对话框/控件/IME/辅助技术中文显示仍待人工验证（ADR 0052）。
- 没有通用分屏（仅 Mermaid 全屏查看器为左右源码/预览分栏；通用分屏需要双视图协调器、活动窗格路由与会话/恢复改造，评估见 ADR 0051）、OS 原生打印对话框或主题配色/字体族/快捷键自定义（侧栏的 Outline/Files 标签是侧栏面板；顶栏文档标签是单窗口内标签，不是分屏）；Focus Mode 与 Typewriter Mode 已实现（`F8`/`F9`，ADR 0051）：Focus Mode 仅弱化**编辑器文本**颜色（图片、表格、原生 HTML 块、Mermaid/数学块、任务框等 `editor.Block` 控件保持完整对比度；活动块内 fenced diff 删除行共用弱化 token 槽；固定 38% 透明度，无句子级聚焦），Typewriter Mode 受滚动边界夹取，在活动表格单元格/网格选区、IME 组合期间、Mermaid 全屏/图片查看器/设置/窗口提示弹窗与 Quick Open 打开时暂停居中，并在这些守卫解除后自动恢复；File > Print (PDF Preview)… 只是后台生成临时 A4 PDF 并交给系统 PDF 查看器打印（不是原生打印对话框，无应用内预览窗格/打印选项，输出继承 PDF 导出全部限制；无活动单元格时快照只读，有活动单元格挂起文本时先按 Save/PDF 导出的语义提交为普通可撤销编辑，后续成功打印按 24 小时/最多 8 份清理临时快照，外部查看器需在该窗口内读取文件）；一次只编辑一个窗口中的当前标签文档，设置持久化工作区、侧栏可见性/当前标签、缩放、字号/主题、`typewriter`/`focusMode` 和文件型标签会话。会话只保存文件路径（不保存未保存缓冲区文本，Untitled 标签不进入会话/不可重开，编辑中的 Untitled 草稿由 `internal/recovery` 崩溃恢复，≤1 MiB）；CLI 参数优先且覆盖旧会话；Save As/Files 文件重命名仅接受 `.md/.markdown`（无扩展名补 `.md`，其它扩展名拒绝）且 Save As 拒绝已打开路径冲突；Quick Open 每次最多扫描 200 个工作区文件；标签拖动无拖影/落点线（可用 View > Move Tab Left/Right），重开栈最多 20 条且不跨启动保留。
- 工作区文件树由 workbench 监听自动刷新（MyGo `WatchFiles`，150 ms 防抖/500 ms 最大延迟，忽略隐藏项、`.git`、`node_modules` 子项与非 Markdown 文件；`node_modules` 目录行本身仍被监听，因此新增/删除该行会刷新，但其子项不监听、不展开，名称过滤大小写不敏感）；监听只在视图挂载且配置工作区时运行，工作区切换/清空/关窗会停止并等待 goroutine 退出；超出 MyGo 条目上限或系统监听不可用（轮询回退也失败）时只记录日志并仍需手动 Refresh；运行时监听结束（如工作区根被删除）记录日志并视为已停止，重建根后通过手动 Refresh（触发树编辑同步）、偏好更新、新标签或重新挂载即可在同一根上重启；监听只刷新树，不触碰文档缓冲区，文件型标签的冲突/重载仍由原有文件监听处理。移动/重命名打开中的标签/文件夹不会清除 `Conflict`/`Deleted` 标记或保存时刻的基线戳，`Save` 仍会弹出 `File changed on disk` 的 Cancel/Overwrite 确认（取消不写盘），被外部删除的文件仍保持删除提示；恢复副本迁移写入失败时保留旧 sidecar 并记录日志。
- 文件树操作仍为单行操作：无多选/批量移动或删除，无应用内回收站/撤销；Delete 通过原生确认后调用 MyGo `Shell.TrashItem` 移入系统回收站/废纸篓（删除失败保持原状并显示 `Delete failed: ...`），恢复需使用系统回收站，宿主不支持回收站时菜单禁用且不永久删除；工作区根目录、越界路径、符号链接条目和符号链接目标均被拒绝。树内拖动为指针拖动（行副本跟随、目标文件夹悬停高亮），键盘/菜单替代为 Workspace/上下文菜单 `Move to…`（工作区相对路径提示）；移动只允许 Markdown 文件和文件夹，同名冲突用 `UniquePath` 追加 ` 2`… 而不覆盖，文件夹移入自身/后代被拒绝；外部 OS 文件拖放仍走原有 Markdown 打开/图片插入路径。
- 外部修改/删除/只读文件由 workbench 的文件监听、状态栏通知和保存提示处理；崩溃恢复副本由 `internal/recovery` 为文件型标签与已编辑 Untitled 草稿保存（Untitled 上限 1 MiB；空/未修改不写；非法 UTF-8/NUL/超大草稿不存，且草稿变为不可存储时下一次 keeper tick（≤200 ms）会移除旧副本；更大的草稿需先 Save As；物理强杀恢复待人工验证）。原生菜单、对话框、关闭/退出保存提示、冲突与恢复、平台快捷键、系统拖放以及本轮新增的会话恢复/Quick Open/标签拖动与溢出在实际 Linux/macOS/Windows 窗口中的行为尚未完成人工验证（见 [docs/TESTING.md](docs/TESTING.md)）。
- HTML/CSS 只支持文档中列出的原生子集：没有通用浏览器/CSS 引擎，不支持媒体查询、外部样式表、伪元素/状态伪类（如 `:hover`）、完整 grid/flex 或嵌套行内盒模型；不支持的值被忽略，`<script>` 不执行。独立 HTML 导出复用同一子集但只输出白名单标签/属性与计算后的内联样式（不输出用户 `<style>` 文本，不支持/活动标签回退转义源码）；Mermaid 导出为固定浅色主题静态 SVG（不随暗色模式切换；严格 SVG 白名单会拒绝白名单外的后端输出并回退转义围栏源码），数学可恢复诊断显示为错误/占位字形而非回退 TeX，空显示公式输出空 `code` 的 `math-error` 回退，未闭合/末尾无换行的显示公式保持转义源码，`mark`/`sup`/`sub`/`u`/`ins` 行内标签不应用计算样式（与编辑器投影一致），`data:` URL 仍按既有策略拒绝，HTML 导出不自动检测 `lang`（默认 `en`，可用 `Options.Lang` 指定）。
- PDF 导出只生成 A4 文档（无打印对话框/页面尺寸选项；File > Print (PDF Preview)… 复用同一 A4 管线生成临时 PDF 交给系统查看器，不提供原生打印对话框）；HTML/CSS 只覆盖编辑器的原生子集（无完整 CSS grid/absolute 定位/`flex-wrap`、HTML 表格按块流、脚本不执行）；不嵌入远程图片（支持本地 PNG/JPEG/GIF/WebP 与 `data:` base64；SVG 回退 `[image: alt]`；栅格源上限 16384 px/边与 64M 像素）；字体不做 GSUB/GPOS 整形或双向重排，阿拉伯/印度等复杂文字不连写、从右向左文字不重排，emoji ZWJ/家庭/国旗/肤色序列按组件字形显示（ZWJ/变体选择符丢弃），emoji 为单色矢量而非彩色位图，PUA 重映射字符复制/抽取文本时为 PUA；未覆盖字符（如大部分 CJK 扩展 B 区）仍显示 `?`；PDF 大纲只覆盖 Markdown 标题（HTML 标题与脚注定义内标题不生成书签）且没有印刷目录页，缺失 `#锚点` 不产生跳转；超过一页高的单个行内样式盒不跨页拆分；CJK 粗体为描边模拟、斜体为倾斜变换、代码高亮依赖 MyGo 内置语言分词；Mermaid 以 8× 高分辨率栅格图嵌入（失败回退源码）；导出在后台执行但对话框仍在 UI 线程。Markdown 扩展限制：脚注标签不能含空白、重复定义仅首条生效、未引用定义不导出、PDF 脚注引用不可点击且无回链；脚注编号与导出渲染顺序一致（先按源码顺序编号正文引用，再按已编号标签处理首个定义内容；未引用/重复定义及其内部引用保持未编号且不影响其它编号），脚注内容中的嵌套引用会继续编号并渲染（循环引用复用编号），标题内脚注引用以编号进入大纲/TOC/标题，脚注定义内标题不进入大纲/TOC/PDF 书签；未编号引用渲染复制为 `*`；front matter 仅解析单行顶层 `title`（无 YAML/TOML 依赖；三引号/块标量/未闭合引号不解析，尾随注释忽略），编辑器最多显示 20 行元数据卡片；`[TOC]` 仅顶层独立段落生效，PDF 空标题目录项不可点击；表格单元格内脚注引用保持源码（导出仍渲染）；仅标记无正文或缩进代码标记的引用块保持普通引用。
- 图片支持本地 PNG/JPEG/GIF/WebP 与 SVG（不联网、不下载远程图片，显示 alt/占位回退）；SVG 仅接受 UTF-8，导入/加载拒绝 script/foreignObject/事件属性/尾随内容与第二个根；URL/样式检查仅作用于 `<style>` 文本、`style`、`href`/`src` 与绘制/引用属性，拒绝外部 URL/@import/script/expression 与非片段 `url(...)`，普通文本 `url(foo)` 与 `id="data:x"` 可正常渲染；递归校验嵌套 `data:image/svg+xml`（深度 4、共享 4 MiB 预算），MyGo 不支持的 SVG 特性回退 alt；行内/表格/HTML 块内 SVG 与位图走同一路径；行内图片受 MyGo 行内对象单行高度限制（正文 24 DIP、标题按级别），高图等比缩小、不扩行高；只有右对齐的独立 raw HTML `<img>` 且其后紧跟（仅隔空行）一个顶层段落时才浮动绕排，左/居中对齐、标题/列表/引用/表格/代码块/HTML 块、多个段落或后续块图不浮动，HTML 块内图片仍不支持浮动/文字环绕或点击打开链接；浮动段落是派生只读预览（内部链接保持蓝色但揭示源码后才可点击），点击或选区触及会一起揭示图片行和整段源码；剪贴板仅读取 PNG 表示；图片查看器仅覆盖块级与右浮动图片，不含行内、表格单元格或 HTML 块内图片；极小图片（任一边 <20 DIP）不显示查看器按钮，无 `⤢` 键盘 Tab/Enter 激活路径或全局快捷键；撤销/重做保留已复制 `assets/` 文件，仅多图部分失败会回滚本批新复制文件（回滚错误追加到状态），不清理撤销后的孤儿资产；Untitled 需经 Save As 获得路径（绑定工作台时自动先走保存流程），无宿主仍报 save-first。
- Markdown 解析器是 MyGo 内置实现，不是 CommonMark 一致性认证；每次源变化完整解析，大文档可能停顿；代码高亮首次分词在 UI 线程同步执行。
- 数学公式只支持 Untie 的 TeX 方言，内嵌 STIX 字体没有 CJK 字形；表格单元格内公式和 Mermaid 保持源码；Mermaid 不保证与 Mermaid.js 像素级一致，部分图表类型会回退到源码/错误卡片，闭合围栏位于文件末尾且没有换行时保持源码。
- 表格必须是 GFM 语法；单元格内 `<br/>` 等非规范拼写、代码 span 内 `<br>`、行内公式保持源码，非活动单元格内的 Markdown/引用式/链接包裹/独立 HTML 图片原生渲染（活动单元格仍编辑源码）；表格默认完全展开（长表初始高度较大），工具栏/右键可折叠为 280 DIP 内部滚动视口；自定义列宽与折叠/展开状态是会话内 UI 状态，不写入 Markdown；没有合并单元格、跨表键盘导航或列宽/行列重排键盘快捷键；TSV 制表符歧义、纯空值无法通过剪贴板表达等限制仍然存在。
- 本地文件链接只处理已存在路径：`.md`/`.markdown` 在应用内打开/聚焦标签并可跳转 `#标题`，目录和其它文件交给系统 opener；Untitled 文档的相对链接、缺失路径、不可用系统 opener 或打开失败会显示 `Open failed: <原因>`；`?query` 被忽略，远程/未知 scheme 不动作；链接标签蓝色仅用于编辑预览（活动单元格和 Source Code Mode 仍显示源码），不改变 HTML/PDF 导出的链接颜色；按住 Ctrl/Cmd 悬停会为整条链接标签绘制连续的链接色下划线（含空格/多词/格式化标签/raw HTML 锚点/CJK；Source Code Mode 覆盖整段链接源码），手型指针仍按 MyGo 定义链接词判定（仅链接词/CJK 字符显示手型，标签内空格/标点保持 I-beam；非活动表格单元格与浮动派生段落不显示）。
- 发布产物未签名/未公证：macOS 可能触发 Gatekeeper 提示；Windows 纯 Go 构建不嵌入图标/版本资源和清单；Linux 需要系统已有 GTK 4。真实窗口的 IME、系统剪贴板、辅助技术和各平台视觉验证仍需人工执行（详见 [docs/TESTING.md](docs/TESTING.md) 与用户手册第 17 节）。

## 许可证

Paper 以 [MIT License](LICENSE) 发布，Copyright (c) 2026 mew。

第三方依赖与嵌入式字体（STIX Two Math，SIL OFL 1.1；Droid Sans 家族与脚本字体，Apache-2.0；Liberation Mono、Noto Sans Symbols/Symbols 2、Noto Emoji、NanumGothic，SIL OFL 1.1；DejaVu Sans，Bitstream Vera/Arev 许可）的声明与重映射副本说明见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。

---

## English summary

**Paper** is a native desktop Markdown WYSIWYG editor written in Go with [MyGo](https://github.com/egoist/mygo) Native UI, following the Typora Live Preview experience. The editor surface, tables, images, math, HTML/CSS and Mermaid diagrams are drawn by the native toolkit — there is no WebView or browser-based editor.

**Source-first by design:** the Markdown buffer is the single source of truth. The syntax tree, projections, decorations, layout caches and rendered widgets are derived and disposable; rendering never silently rewrites source; every formatting command edits the source buffer; save preserves line endings and spelling.

**Highlights:** Live Preview with caret-range reveal; headings, inline styles, blue-coloured link labels (hand pointer and a whole-label underline while holding Ctrl/Cmd), local file links (Markdown targets open/focus tabs and jump to `#headings`; other existing files/directories go to the system opener), quotes, lists, tasks, default-expanded tables, fenced code with syntax highlighting, images (local PNG/JPEG/GIF/WebP/SVG, GitHub-style right-floated standalone raw HTML `<img align="right">` beside its following paragraph, and a native block/float-image viewer opened from a compact picture-corner button (pointer click or AT press only; no Tab/Enter keyboard path or global shortcut; hidden for pictures under 20 DIP) with zoom/pan/Fit/Close and resize re-fit), native HTML/CSS subset, math via Untie + embedded STIX Two Math, and Mermaid via Pele + embedded goja (the full-screen viewer splits editable fenced source on the left and live preview on the right); interactive table editing with TSV clipboard, drag reorder, column resize, collapse/expand (expanded by default) and keyboard grid range selection; find/replace, outline and Source Code Mode; a single-window document tab strip with aligned close/new icons, horizontal overflow plus an All Tabs menu, drag reorder (and Move Tab Left/Right), per-tab source/undo state, session restore of file-backed tabs and active tab, Quick Open over open tabs and capped workspace files, Ctrl+Tab/Ctrl+Shift+Tab document switching, Cmd/Ctrl+Shift+T reopen of closed file-backed tabs, custom File/Edit/View/Workspace menus, explicit-save-only editing (no background autosave), Save/Discard/Cancel prompts on close or quit, Save As/Revert/Close Tab/Quit, conflict/deleted/read-only prompts and crash-recovery copies (file-backed tabs and edited untitled drafts up to 1 MiB), Open Recent; a tabbed workspace sidebar (Outline and Files panels) controlled by one Sidebar status switch, with workspace file operations in the Workspace menu and row context menus (open folder, new file/folder, rename, Move to…, guarded in-tree drag/drop moves, delete to the system Trash after confirmation, refresh) plus a debounced workspace watcher and persisted workspace/sidebar visibility, active tab, zoom, body font size and light/dark/system appearance with a native Settings dialog; local-only diagnostic logging to `<userData>/logs/paper.log` (1 MiB per-file cap with a single `.1` backup, stderr mirror, graceful stderr fallback, no document/clipboard contents) with View > Open Log Folder and Copy Diagnostics; native image picker (PNG/JPEG/GIF/WebP/SVG), PNG clipboard paste and file drop importing relative Markdown images into `assets/` (Untitled tabs prompt Save As first; partial failed multi-image batches roll back newly copied files); standalone HTML export via `File > Export to HTML…` with embedded CSS, no script output, safe raw HTML/CSS subset rendering, static SVG math and Mermaid, and syntax-highlighted code; A4 PDF export via `File > Export to PDF…` with an embedded font fallback stack (Droid Sans family and scripts, DejaVu Sans, Noto Sans Symbols/Symbols 2, monochrome vector Noto Emoji, Liberation Mono) and BMP PUA remapping for non-BMP glyphs, reusable `internal/htmlcss` block/inline HTML/CSS layout (boxes, borders, radius, flex, pre, links, styled spans with nested Markdown, inline images and HTML `<img>`), vector-typeset math, monospace syntax-highlighted code, full expanded tables paged with repeated headers (atom-aware row heights), whole Mermaid diagrams rasterized at 8× to fit the page, local PNG/JPEG/GIF/WebP and `data:` image embedding (SVG falls back to alt; raster sources capped at 16384 px/side and 64M pixels), PDF bookmark outlines for rendered Markdown headings (headings inside footnote definitions are excluded from outline/TOC/PDF bookmarks) and clickable `#heading` internal jumps (Markdown, raw HTML anchors and table cells, shared anchor-slug rules), raw HTML `<a href>` navigation in the editor, and non-blocking background rendering; Focus Mode (F8) dims out-of-focus editor text through semantic tokens while the active block/selection and reference-definition lines keep normal contrast (table, raw HTML, image, math, Mermaid and task block widgets stay full contrast), and Typewriter Mode (F9) anchors the caret row on moves, edits, undo and IME commits, pausing and auto-resuming around table cells/grid selections, modals/overlays; both are view-only, persist in settings.json and broadcast across tabs; File > Print (PDF Preview)… (Cmd/Ctrl+Shift+P) renders a temporary A4 PDF in the background with the same export pipeline and opens it in the system PDF viewer for printing — a generated PDF preview/open fallback, not an OS-native print dialog, with bounded temp-snapshot retention and failure cleanup (a pending active table cell is flushed as an ordinary undoable edit before the read-only snapshot, same as Save/PDF export); Typora-aligned shortcuts.

**Requirements:** Go 1.27.3+ to build (no cgo, no Bun/Node, no WebView toolchain); runtime needs GTK 4 on Linux (Vulkan when available), macOS 13+, or Windows 10/11.

**Build and run:**

```sh
go build -o paper .
./paper README.md
# or: make build && ./paper README.md
```

**CLI:** `paper [--help] [--version] [file.md ...]` — each file opens as a document tab in the single window; with no arguments Paper restores the last session's existing file-backed tabs (an untitled tab opens only when none are available, savable via Save/Save As; edited untitled drafts crash-recover separately up to 1 MiB); `--` ends flags; unknown flags exit with code 2; `--help` and `--version` print usage/version.

**Test:** `make test`, `make race`, `make vet`, `make fmt-check`, or `go test -count=1 ./...`. On headless Linux, unset `DISPLAY` and `WAYLAND_DISPLAY`.

**Release:** `.github/workflows/release.yml` runs on `v*` tags or `workflow_dispatch`, runs gofmt, `go mod tidy -diff`, build, vet, full tests and race checks, then cross-builds plain Go binaries for linux/darwin/windows on amd64/arm64, packs `paper-<version>-<os>-<arch>.tar.gz` with `README.md`, `LICENSE` and `THIRD_PARTY_NOTICES.md`, writes `checksums.txt`, and uploads them to a GitHub Release. Artifacts are unsigned and not notarized; macOS `.app`/`.dmg`, Windows installers and Linux packages are not produced by this workflow. `mygo.json` declares MyGo packaging metadata including `.md`/`.markdown` `fileAssociations` for future MyGo CLI packaging; plain `go build` binaries do not register associations with the OS.

**Docs:** [User manual](docs/USER_MANUAL.md) · [Install/build guide](docs/INSTALL.md) · [Testing](docs/TESTING.md) · [Architecture](docs/ARCHITECTURE.md) · [Roadmap](docs/ROADMAP.md) · [Third-party notices](THIRD_PARTY_NOTICES.md).

**Known limitations:** no general document split view (the Mermaid full-screen viewer is split source/preview; a general split needs a two-pane coordinator, focus routing and session changes — see ADR 0051), native OS print dialog, or custom theme palette/font-family/shortcut editing (the native Settings dialog covers light/dark/system appearance, body font size 10–32 DIPs, zoom and sidebar, and settings.json also persists focusMode/typewriter; Focus Mode F8 dims only editor glyphs, so table/raw HTML/image/math/Mermaid/task block widgets stay full contrast and fenced diff deletion lines share the muted token slot; Typewriter Mode F9 is clamped by scroll bounds, pauses in active table cells or grid selections, during IME composition, and in the Mermaid/image-viewer/prompt/settings modals or Quick Open, resuming automatically when those guards end; print is the File > Print (PDF Preview)… fallback that renders a temporary A4 PDF and opens it with the system PDF viewer instead of showing an OS print dialog, inherits every PDF export limit, commits a pending active table cell as an ordinary undoable edit before the snapshot, and prunes successful snapshots (24 h / 8 newest) on later prints; single-window document tabs, session restore of file-backed tabs, Quick Open, document switching, tab overflow/drag and reopen exist; session stores paths only, untitled tabs are not in the session or reopenable while edited untitled drafts crash-recover separately up to 1 MiB, CLI files override the session, Save As/Files file rename enforce .md/.markdown and Save As rejects a path already open in another tab, Quick Open caps workspace files at 200 and reopen history is a 20-entry session stack); the File menu is Paper's tabbed menu (no platform provides Duplicate/Rename/Move To document roles; use Save As or file-tree operations); PDF export is A4-only with the documented HTML/CSS subset (no full CSS grid/absolute positioning/flex-wrap; scripts never run), no remote images, no GSUB/GPOS shaping or bidi reordering (Arabic/Indic and right-to-left text stay unshaped/unreordered; emoji ZWJ/flag/skin-tone sequences show component glyphs; monochrome vector emoji), PUA text extraction for remapped non-BMP glyphs, `?` only for code points outside all embedded fonts (e.g. most CJK Extension B), simulated CJK bold, transform italics, tokenizer-based code highlighting, PDF bookmarks limited to rendered Markdown headings (no HTML heading bookmarks or printed TOC page; headings inside footnote definitions are excluded from outline/TOC/PDF bookmarks; missing anchors add no link annotation), and Mermaid embedded as an 8× raster PNG; the workspace file tree refreshes through a debounced watcher while the workbench is mounted and a workspace is configured (hidden names, .git, non-Markdown files, symlink targets and node_modules children are ignored, while creating/removing a node_modules row itself refreshes the tree; very large trees can exceed MyGo's watch entry limit and fall back to manual Refresh; a removed root is logged and a recreated root resumes watching after a same-root resync such as manual Refresh), moves/renames use guarded single-row in-tree drag/drop plus a Move to… keyboard/menu prompt (no batch move, pointer drag has no custom drop animation beyond folder-row hover) and preserve unresolved open-tab Conflict/Deleted state and save baselines so Save still prompts, and Delete moves to the system Trash/Recycle Bin after confirmation with no in-app trash/undo; local file links only open existing paths (Markdown tabs with `#heading` jumps, other files/directories through the system opener; missing paths/Untitled relative links report `Open failed: ...`, queries are ignored), link-label blue is preview-only, and while holding Ctrl/Cmd the whole link label is underlined (formatted runs merged; Source Code Mode underlines the link syntax) while the hand cursor remains word-based over link words/CJK characters (spaces/punctuation keep the I-beam); HTML/CSS is a limited native subset with no script execution or external resources (standalone HTML export emits a safe whitelist with computed inline styles, static light-theme Mermaid SVG, static SVG math, and keeps the existing no-`data:` URL policy); images are local PNG/JPEG/GIF/WebP/SVG only (remote/missing/unsafe/unsupported show alt fallbacks; SVG must be UTF-8 and is rejected for scripts, foreignObject, event attributes, trailing content or unsafe nested SVG data URLs, URL checks are scoped to style/URL-bearing attributes so harmless text url(foo) and id="data:x" render, and in PDF export SVG falls back to alt; PDF raster image sources are capped at 16384 px/side and 64M pixels), the image viewer covers block and floated images only, opens from a compact picture-corner button via pointer click or AT press only (Tab/Enter remain editor keys, no global shortcut, and pictures under 20 DIP hide the button), tracks window resize at Fit, and leaves undo/source untouched, imported assets are not deleted on undo (only newly copied files from a partially failed multi-image batch are rolled back, with rollback errors appended to the status), inline images are capped to the editor row height, only right-aligned standalone raw HTML images followed by one top-level paragraph float beside that derived read-only paragraph (links inside are not clickable until source is revealed; headings/lists/quotes/tables/fences/HTML blocks and left/centre images do not float), inactive table cells render Markdown/HTML images while active cells edit source, math in table cells stays source, and default-expanded tables can be collapsed to the 280 DIP scrolling viewport; parser is MyGo's built-in implementation (not CommonMark-certified) with full parse on each edit; math and Mermaid have documented dialect/rendering limits (including Mermaid fences ending at EOF without a newline); untitled draft crash recovery is capped at 1 MiB (empty/unchanged drafts are skipped, unstorable invalid/NUL/oversized drafts lose their earlier sidecar on the next keeper tick (≤200 ms), and larger drafts require Save As), with physical kill/restart checks still pending; local diagnostic logs are plain text with one rotated backup and no in-app viewer or log-level UI; interface language support covers English and Simplified Chinese only (all Chinese variants normalize to zh-Hans; other preferred languages fall back to English; no RTL/pluralization/regional number formatting), while CLI usage/errors, logs, exported document content/titles/footnotes/metadata and some lower-level OS/workspace error details remain English, and real-window Chinese/English menu/dialog/control/IME/AT checks remain pending (ADR 0052); release artifacts are unsigned plain executables; real-window native menu/dialog/drop/clipboard/IME verification is a pending per-platform manual matrix. See [User manual section 17](docs/USER_MANUAL.md#17-已知限制清单) and [docs/TESTING.md](docs/TESTING.md) for the complete list.

**License:** MIT (Copyright (c) 2026 mew); third-party dependencies and the embedded STIX (SIL OFL 1.1), Droid Sans family/scripts (Apache-2.0), Liberation Mono, Noto Sans Symbols/Symbols 2, Noto Emoji, NanumGothic (SIL OFL 1.1) and DejaVu Sans (Bitstream Vera/Arev) fonts are listed in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
