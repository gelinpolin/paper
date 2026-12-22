# Paper

> 原生 Markdown WYSIWYG 编辑器 · Go + MyGo Native UI · 遵循 Typora Live Preview 体验

<img src="assets/icon.png" width="128" alt="Paper 图标" align="right">

Paper 是一个用 Go 和 [MyGo](https://github.com/egoist/mygo) Native UI 编写的桌面 Markdown 编辑器。它不是 WebView 包装器：编辑区、表格、图片、数学公式、Mermaid 图表和界面控件全部由原生 UI 绘制。编辑体验对齐 Typora Live Preview：语法标记在光标离开时隐藏，在光标进入时按源码范围揭示。

**Markdown 源码是唯一事实来源。** 缓冲区里的普通 Markdown 文本就是文档本身；解析树、语法节点、投影、装饰、布局缓存和渲染控件都是派生状态，可以随时丢弃并从源码重建。渲染和编辑命令不会悄悄改写源码；保存时逐行保留原有行尾和拼写。

[English summary](#english-summary) · [安装与构建](docs/INSTALL.md) · [用户手册](docs/USER_MANUAL.md) · [许可证](#许可证)

## 截图

| 表格编辑 | 代码高亮 |
|---|---|
| ![表格编辑](docs/images/m2b-table.png) | ![代码高亮](docs/images/code-syntax-highlighting.png) |
| **数学公式** | **Mermaid 图表** |
| ![数学公式](docs/images/math-rendering.png) | ![Mermaid 图表](docs/images/m5-mermaid-block.png) |

更多截图（大纲、图片、HTML/CSS、表格交互、Mermaid 缩放与全屏、Source Code Mode 等）见 [`docs/images/`](docs/images/)。

## 核心特性

- **Live Preview**：标题、粗体/斜体/删除线/下划线/行内代码、链接、引用、列表、任务列表、表格、围栏代码、图片、行内 HTML、数学公式和 Mermaid 图表在编辑区按需渲染；光标进入时揭示精确源码，离开后恢复预览。
- **源码唯一事实来源**：所有格式和结构命令都转换为源缓冲区编辑；撤销/重做作用于源码；保存保持原始行尾、空格和语法拼写。
- **完整编辑能力**：标题 1–6 与段落命令、引用、有序/无序列表、任务列表、围栏代码块、表格、图片、链接、行内代码、`<u>/<ins>` 下划线、删除线、清除格式、块内拆分、emoji 短代码、查找替换、跳转行、大纲侧栏、Source Code Mode。
- **表格交互**：单元格直接编辑、工具栏/右键菜单、行列增删、拖拽重排、列宽调整、多行 `<br>` 与 CJK 软换行、多单元格选区与 TSV 复制/剪切/粘贴、展开/收起。
- **数学公式**：内联/显示公式，使用 Untie TeX 排版内核和嵌入式 STIX Two Math 字体，纯 Go 渲染，不依赖外部 LaTeX。
- **Mermaid 图表**：内嵌 goja 运行 Pele 渲染 SVG，支持缩放、平移、全屏查看和在位源码编辑；不访问浏览器 DOM 或网络。
- **原生 UI**：复用 MyGo `ui/editor` 的缓冲区、选区、撤销/重做、IME 和布局；没有 WebView、HTML 或 JavaScript 作为主编辑器。
- **文件可靠性**：原子保存、外部修改保护（拒绝覆盖其他写入者的修改）和未保存编辑的崩溃恢复侧车副本。
- **Typora 对齐快捷键**：macOS 使用 `Cmd`，Linux/Windows 使用 `Ctrl`；完整列表见用户手册。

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
| `make fmt` / `make fmt-check` | 格式化 / 检查全部 Go 文件（`gofmt`） |
| `make install` | 安装到 `$(DESTDIR)$(PREFIX)/bin`（默认 `/usr/local/bin`，可用 `PREFIX=$HOME/.local`） |
| `make dist` | 交叉构建发布归档与校验和到 `dist/` |

更多平台说明、交叉编译、校验和验证和安装细节见 [docs/INSTALL.md](docs/INSTALL.md)。

## 命令行

合入生命周期改造后的目标 CLI：

```text
paper [--help] [--version] [file.md ...]
```

- `paper`：打开一个无路径的 `Untitled` 空缓冲区（无路径文档不能保存）。
- `paper file.md`：打开已有 Markdown 文件；文件不存在或不可读时报错退出。
- `paper a.md b.md ...`：为每个文件分别打开窗口。
- `--help`：打印用法和全部标志说明。
- `--version`：打印构建版本（由 `-ldflags "-X main.version=..."` 注入）。

> 说明：生命周期改造合入前的旧版 `main.go` 只接受 0 或 1 个文件参数且没有标志。实际可用标志以当前构建的 `paper --help` 输出为准。

## 快捷键摘要

macOS 使用 `Cmd`，Linux/Windows 使用 `Ctrl`。完整表格（包括表格活动单元格覆盖键位和未实现的 Typora 快捷键）见 [用户手册第 14.3 节](docs/USER_MANUAL.md#14-右键菜单工具栏与快捷键总表)。

| 操作 | macOS | Linux / Windows |
|---|---|---|
| 保存 | `Cmd+S` | `Ctrl+S` |
| 粗体 / 斜体 / 下划线 | `Cmd+B` / `Cmd+I` / `Cmd+U` | `Ctrl+B` / `Ctrl+I` / `Ctrl+U` |
| 行内代码 | ``Cmd+Shift+` `` | ``Ctrl+Shift+` `` |
| 删除线 | ``Ctrl+Shift+` `` | `Alt+Shift+5` |
| 链接 / 图片 | `Cmd+K` / `Cmd+Ctrl+I` | `Ctrl+K` / `Ctrl+Shift+I` |
| 清除格式 | `Cmd+\` | `Ctrl+\` |
| 标题 1–6 / 段落 | `Cmd+1…6` / `Cmd+0` | `Ctrl+1…6` / `Ctrl+0` |
| 引用 / 表格 | `Cmd+Alt+Q` / `Cmd+Alt+T` | `Ctrl+Shift+Q` / `Ctrl+T` |
| 有序 / 无序列表 | `Cmd+Alt+O` / `Cmd+Alt+U` | `Ctrl+Shift+[` / `Ctrl+Shift+]` |
| 代码围栏 / 数学块 | `Cmd+Alt+C` / `Cmd+Alt+B` | `Ctrl+Shift+K` / `Ctrl+Shift+M` |
| 查找 / 替换 | `Cmd+F` / `Cmd+H` | `Ctrl+F` / `Ctrl+H` |
| Source Code Mode | `Cmd+/` | `Ctrl+/` |
| 大纲侧栏 | `Cmd+Ctrl+1` 或 `Cmd+Shift+L` | `Ctrl+Shift+1` 或 `Ctrl+Shift+L` |
| 复制渲染文本 / 复制源码 | `Cmd+C` / `Cmd+Shift+C` | `Ctrl+C` / `Ctrl+Shift+C` |
| 粘贴纯文本 | `Cmd+Shift+V` | `Ctrl+Shift+V` |
| 块内拆分 | `Cmd+Enter` | `Ctrl+Enter` |
| 打开链接 / 链接定义 | `Cmd+单击` 或 `F12` | `Ctrl+单击` 或 `F12` |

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

- [`.github/workflows/ci.yml`](.github/workflows/ci.yml)：Ubuntu 运行完整构建、vet、测试和 race；macOS/Windows 运行纯 Go 包测试（自动排除 `internal/shell`，避免漏掉新包）。
- [`.github/workflows/release.yml`](.github/workflows/release.yml)：推送 `v*` 标签或手动 `workflow_dispatch` 时，交叉构建 `linux`、`darwin`、`windows` 的 `amd64`/`arm64` 归档（`paper-<version>-<os>-<arch>.tar.gz`）和 `checksums.txt`，上传到 GitHub Release。

当前发布归档是**普通 Go 可执行文件**的 tar.gz，不包含 macOS `.app`/`.dmg`、Windows NSIS 安装程序、Linux `.deb`/`.rpm`/桌面条目或 `install.sh`，也没有代码签名或 Apple 公证。仓库提供了 [`mygo.json`](mygo.json) 打包元数据（名称、标识符、版本、MIT 许可证、图标），供以后接入 MyGo CLI 时使用；当前模块没有把 MyGo CLI 固定为 `go tool`，发布流程使用可验证的纯 Go 构建。详见 [docs/INSTALL.md](docs/INSTALL.md)。

## 文档索引

| 文档 | 内容 |
|---|---|
| [docs/USER_MANUAL.md](docs/USER_MANUAL.md) | 用户操作手册与内核设计：语法逐项指南、表格、公式、Mermaid、查找/大纲、快捷键、保存与恢复、已知限制、测试命令 |
| [docs/INSTALL.md](docs/INSTALL.md) | 平台构建/运行、Makefile、交叉编译与发布、可选 MyGo 打包、安装与故障排查 |
| [docs/TESTING.md](docs/TESTING.md) | 自动化测试、截图、性能与人工验证矩阵 |
| [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) | 源码优先架构基线和数据流 |
| [docs/PRODUCT.md](docs/PRODUCT.md) | 产品定位、体验目标和范围 |
| [docs/ROADMAP.md](docs/ROADMAP.md) | 里程碑和实现状态 |
| [docs/PROJECT_STATE.md](docs/PROJECT_STATE.md) | 当前项目快照 |
| [docs/decisions/](docs/decisions/) | 架构决策记录（ADR） |
| [docs/HANDOFF.md](docs/HANDOFF.md) | 最近一次会话交接 |
| [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) | 直接/间接依赖、许可证和嵌入式字体声明 |

## 已知限制

完整清单见 [用户手册第 17 节](docs/USER_MANUAL.md#17-已知限制清单)。以下是影响日常使用的主要边界：

- 没有标签页、分屏、最近文件列表、打开/另存为对话框、设置/偏好面板、主题切换界面或快捷键自定义；文件路径来自启动参数，无路径的 `Untitled` 文档不能保存。
- 没有通用 HTML/CSS 渲染器：raw HTML 块（`div`、`details` 等）保持源码，仅支持有限的 `<mark>`、`<sup>/<sub>`、`<u>/<ins>` 和独立 `<img>` 块。
- 图片仅支持 PNG/JPEG/GIF，不联网，远程 URL 显示占位；不支持粘贴/拖放保存图片、附件管理或自动重写相对路径。
- Markdown 解析器是 MyGo 内置实现，不是 CommonMark 一致性认证；每次源变化完整解析，大文档可能停顿；代码高亮首次分词在 UI 线程同步执行。
- 数学公式只支持 Untie 的 TeX 方言，内嵌 STIX 字体没有 CJK 字形；表格单元格内公式和 Mermaid 保持源码；Mermaid 不保证与 Mermaid.js 像素级一致，部分图表类型会回退到源码/错误卡片。
- 表格必须是 GFM 语法；自定义列宽、展开/收起状态是会话内 UI 状态，不写入 Markdown；没有键盘网格范围选择、合并单元格或导出 PNG/SVG 菜单。
- 发布产物未签名/未公证：macOS 可能触发 Gatekeeper 提示；Windows 纯 Go 构建不嵌入图标/版本资源和清单；Linux 需要系统已有 GTK 4。真实窗口的 IME、系统剪贴板、辅助技术和各平台视觉验证仍需人工执行（详见 [docs/TESTING.md](docs/TESTING.md) 与手册 17.9）。

## 许可证

Paper 以 [MIT License](LICENSE) 发布，Copyright (c) 2026 mew。

第三方依赖和嵌入式 STIX Two Math 字体（SIL Open Font License 1.1）的声明见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。

---

## English summary

**Paper** is a native desktop Markdown WYSIWYG editor written in Go with [MyGo](https://github.com/egoist/mygo) Native UI, following the Typora Live Preview experience. The editor surface, tables, images, math and Mermaid diagrams are drawn by the native toolkit — there is no WebView or browser-based editor.

**Source-first by design:** the Markdown buffer is the single source of truth. The syntax tree, projections, decorations, layout caches and rendered widgets are derived and disposable; rendering never silently rewrites source; every formatting command edits the source buffer; save preserves line endings and spelling.

**Highlights:** Live Preview with caret-range reveal; headings, inline styles, links, quotes, lists, tasks, tables, fenced code with syntax highlighting, images, inline HTML/CSS subset, math via Untie + embedded STIX Two Math, and Mermaid via Pele + embedded goja; interactive table editing with TSV multi-cell clipboard, drag reorder and column resize; find/replace, outline and Source Code Mode; atomic save, external-change protection and crash recovery; Typora-aligned shortcuts.

**Requirements:** Go 1.27.3+ to build (no cgo, no Bun/Node, no WebView toolchain); runtime needs GTK 4 on Linux (Vulkan when available), macOS 13+, or Windows 10/11.

**Build and run:**

```sh
go build -o paper .
./paper README.md
# or: make build && ./paper README.md
```

**CLI (after lifecycle integration):** `paper [--help] [--version] [file.md ...]` — each file opens in its own window; `--help` and `--version` print usage/version. See `paper --help` for the authoritative flags. Older checkouts before that integration accept only zero or one file argument.

**Test:** `make test`, `make race`, `make vet`, `make fmt-check`, or `go test -count=1 ./...`. On headless Linux, unset `DISPLAY` and `WAYLAND_DISPLAY`.

**Release:** `.github/workflows/release.yml` runs on `v*` tags or `workflow_dispatch`, cross-builds plain Go binaries for linux/darwin/windows on amd64/arm64, packs `paper-<version>-<os>-<arch>.tar.gz` with `README.md`, `LICENSE` and `THIRD_PARTY_NOTICES.md`, writes `checksums.txt`, and uploads them to a GitHub Release. Artifacts are unsigned and not notarized; macOS `.app`/`.dmg`, Windows installers and Linux packages are not produced by this workflow. `mygo.json` is provided as verified MyGo packaging metadata for future MyGo CLI packaging.

**Docs:** [User manual](docs/USER_MANUAL.md) · [Install/build guide](docs/INSTALL.md) · [Testing](docs/TESTING.md) · [Architecture](docs/ARCHITECTURE.md) · [Roadmap](docs/ROADMAP.md) · [Third-party notices](THIRD_PARTY_NOTICES.md).

**Known limitations:** no tabs/splits/recent files/open-or-save dialogs/settings or theme UI; raw HTML blocks stay source; images limited to PNG/JPEG/GIF without remote loading; parser is MyGo's built-in implementation (not CommonMark-certified); math and Mermaid have documented dialect/rendering limits; release artifacts are unsigned plain executables. See [User manual section 17](docs/USER_MANUAL.md#17-已知限制清单) for the complete list.

**License:** MIT (Copyright (c) 2026 mew); third-party dependencies and the embedded STIX font (SIL OFL 1.1) are listed in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
