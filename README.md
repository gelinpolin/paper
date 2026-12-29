# Paper

**原生、源码优先的 Markdown 编辑器** · Go + [MyGo Native UI](https://github.com/egoist/mygo) · 源码范围揭示的 Live Preview

[![CI](https://github.com/gelinpolin/paper/actions/workflows/ci.yml/badge.svg)](https://github.com/gelinpolin/paper/actions/workflows/ci.yml)
[![Release](https://github.com/gelinpolin/paper/actions/workflows/release.yml/badge.svg)](https://github.com/gelinpolin/paper/actions/workflows/release.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

<img src="docs/images/readme-editor.png" alt="Paper 编辑器：在原生窗口中编辑 Markdown，实时预览标题、格式化文本与任务列表" width="100%">

Paper 是一个用 Go 和 MyGo Native UI 编写的桌面 Markdown 编辑器。它不是 Electron 或 WebView 包装器：编辑区、表格、图片、数学公式、Mermaid 图表、文件树和界面控件全部由原生 UI 绘制，不需要浏览器、Node.js 或 JavaScript 编辑器内核。

编辑体验采用 Live Preview：标题、强调、链接、代码、公式、图表和表格在光标离开时显示为排版后的预览，在光标进入时按源码范围精确揭示对应的 Markdown。**Markdown 源码是唯一事实来源**：解析树、语法节点、投影、装饰、布局缓存和渲染控件都是可丢弃、可从源码重建的派生状态；渲染不会悄悄改写文件，保存时逐行保留原有换行符与语法拼写。

[English](README.en.md) · [安装与构建](docs/INSTALL.md) · [用户手册](docs/USER_MANUAL.md) · [贡献指南](CONTRIBUTING.md) · [更新日志](CHANGELOG.md)

## 为什么选择 Paper

- **真正原生，不背浏览器**：纯 Go + MyGo Native UI，无需 cgo、Bun、Node.js、WebKitGTK 或 WebView2。不加载 Chromium 或 WebView 运行时；Mermaid/math 渲染引擎空闲 5 秒后会自动卸载以回收内存。
- **源码优先，不破坏 Markdown**：所有格式与结构命令都直接修改源缓冲区；撤销/重做作用于源码；LF/CRLF/CR、缺失末尾换行、空格和语法拼写原样保留。
- **精确的 Live Preview**：按 UTF-8 源码范围揭示标记，支持 CJK、emoji 与 IME；复制时可以得到渲染文本或原始源码。
- **完整的 Markdown 工具箱**：表格、代码高亮、数学公式、Mermaid、原生 HTML/CSS 子集、脚注、GitHub 提示块、front matter 与 `[TOC]` 全部内置，无需外部 LaTeX 或浏览器。
- **像桌面应用一样工作**：单窗口多标签、工作区文件树与目录监听、Quick Open、查找替换、大纲、原生打开/保存对话框、会话恢复、崩溃恢复副本、独立 HTML 导出、A4 PDF 导出与打印预览。
- **中英文界面**：English / 简体中文，可跟随系统并实时切换，不修改文档源码、选区或撤销历史。
- **可审计的工程基础**：源码优先架构与 ADR、无头 UI 测试、race detector、模糊/属性测试、基准烟测；CI 覆盖 Linux、macOS 与 Windows。
- **多平台原生打包与应用内更新**：MyGo 生成 Linux `.deb`/`.rpm`/AppImage/tar.gz、macOS universal `.dmg` 与 Windows NSIS 安装程序，并按平台/发行版分组发布资产，附带签名更新归档、更新 Manifest 与 `SHA256SUMS`；应用内置 MyGo Updater（`File > Check for Updates…`），使用 Ed25519 更新签名验证下载与安装。项目不购买付费代码签名证书：macOS 为 Ad-hoc 未公证、Windows 未签名、Linux 不做 GPG 软件包签名。

## 截图

| 工作区与文件树 | 深色主题 |
|---|---|
| ![工作区](docs/images/readme-workspace.png) | ![深色主题](docs/images/readme-dark.png) |

| 设置对话框 | 表格交互 |
|---|---|
| ![设置](docs/images/readme-settings.png) | ![表格](docs/images/table-interaction.png) |

| 代码高亮 | 数学公式 |
|---|---|
| ![代码高亮](docs/images/code-syntax-highlighting.png) | ![数学公式](docs/images/math-rendering.png) |

| Mermaid 图表 | 原生 HTML/CSS |
|---|---|
| ![Mermaid](docs/images/m5-mermaid-block.png) | ![HTML/CSS](docs/images/k2b-html.png) |

更多截图（大纲、图片、表格交互、Mermaid 缩放与全屏、Source Code Mode 等）见 [`docs/images/`](docs/images/)。

## 功能一览

### 写作与渲染

- **Live Preview**：标题、粗体/斜体/删除线/下划线/行内代码、链接、引用、列表、任务列表、表格、围栏代码、图片、HTML/CSS、数学公式和 Mermaid 在编辑区按需渲染；光标进入时揭示精确源码，离开后恢复预览。
- **Markdown 扩展**：脚注（`[^label]` 引用与定义，含缩进续行与 CJK 标签、HTML 脚注列表与回链、PDF 文末脚注）、GitHub 提示块（`> [!NOTE|TIP|IMPORTANT|WARNING|CAUTION]`）、文档开头 YAML/TOML front matter（元数据卡片、导出标题回退）、独立 `[TOC]`/`[toc]` 目录；源码始终逐字节保留。
- **代码高亮**：围栏代码通过 MyGo 纯 Go 分词器进行语法高亮。
- **数学公式**：行内与显示公式使用 Untie TeX 排版内核和内嵌 STIX Two Math 字体，纯 Go 渲染，不依赖外部 LaTeX。
- **Mermaid 图表**：内嵌 goja 运行 Pele 渲染 SVG；支持缩放、平移、全屏查看与在位源码编辑。全屏查看器左右分栏：左侧编辑完整围栏源码（与文档共享缓冲区和撤销历史），右侧实时预览；不访问浏览器 DOM 或网络。
- **原生 HTML/CSS 子集**：受支持的 raw HTML 块和行内标签由原生控件绘制基础 CSS（颜色、字号、字重/样式、文本装饰、背景、尺寸、margin/padding、边框、圆角、flex 子集等）；`<style>` 只影响显示，不执行脚本、不加载外部资源。
- **图片**：本地 PNG/JPEG/GIF/WebP/SVG 异步加载；支持块级、行内、非活动表格单元格与 raw HTML `<img>`（含右对齐浮动绕排），以及带缩放、平移、Fit 的图片查看器。图片选择器、PNG 剪贴板粘贴和文件拖放会生成普通 Markdown 图片语法，必要时自动复制到文档旁的 `assets/`。
- **交互式表格**：直接编辑单元格、工具栏/右键菜单、行列增删、拖拽重排、列宽调整、多行 `<br>` 与 CJK 软换行、多单元格矩形选区与 TSV 复制/剪切/粘贴、展开/收起，以及键盘网格范围选择。
- **查找、替换与大纲**：查找/替换、跳转行、大纲侧栏；本地链接与 `#标题` 锚点跳转。

### 编辑与导航

- **文档标签**：单窗口多标签，独立源码缓冲区与撤销历史；标签拖拽重排、横向滚动、`All Tabs` 菜单、关闭/重开标签与文件型标签会话恢复。
- **Quick Open**：`Ctrl/Cmd+P` 过滤打开的标签与工作区 Markdown 文件。
- **Source Code Mode**：`Ctrl/Cmd+/` 在渲染视图与完整 Markdown 源码编辑之间切换。
- **Focus Mode（`F8`）与 Typewriter Mode（`F9`）**：聚焦当前块的对比度，或让光标行保持在视口中央；两者只改变视图，持久化到 `settings.json`。
- **常用快捷键**：标题、引用、列表、代码围栏、数学块、表格、链接、图片、行内格式等常用操作均有快捷键。
- **设置对话框**：外观主题（跟随系统/浅色/深色）、正文字号、缩放、侧栏、界面语言；另有可拖动调整宽度的侧栏（Outline / Files）。

### 文件、工作区与导出

- **原生文件工作流**：原生打开/保存对话框、最近文件、仅显式保存（无后台自动保存）、关闭/退出时保存/放弃/取消提示、外部修改/文件删除/只读提示，以及文件型标签与未命名草稿的崩溃恢复副本。
- **工作区**：Workspace 菜单与文件树支持打开文件夹、新建文件/文件夹、重命名、移动、移入系统回收站、刷新；目录监听自动刷新树，支持树内拖动移动与右键菜单。
- **独立 HTML 导出**：`File > Export to HTML…` 输出带内嵌 CSS 的离线 HTML；无 JavaScript，数学公式与 Mermaid 输出静态 SVG，代码保留高亮。
- **PDF 导出**：`File > Export to PDF…` 输出 A4 多页 PDF，内嵌字体回退栈支持中文、emoji、稀有符号、代码高亮、矢量数学、Mermaid、原生 HTML/CSS 排版、表格分页、标题书签与内部 `#anchor` 跳转；后台渲染，不阻塞窗口。
- **打印预览**：`File > Print (PDF Preview)…` 生成临时 A4 PDF 并交给系统 PDF 查看器打开打印（不是 OS 原生打印对话框）。
- **本地诊断**：日志写入用户数据目录的 `logs/paper.log`（1 MiB 轮转，仅本机、无遥测/网络）；`View > Open Log Folder` 与 `Copy Diagnostics` 便于排查问题。

## 安装

### 下载预编译包

在 [GitHub Releases](https://github.com/gelinpolin/paper/releases) 下载对应平台产物（每个 Release 附带 `SHA256SUMS`）：

| 平台 | 架构 | 产物 |
|---|---|---|
| Linux | amd64 / arm64 | `paper-<version>-linux-deb-<arch>.deb`、`paper-<version>-linux-rpm-<rpm_arch>.rpm`、`paper-<version>-linux-appimage-<appimage_arch>.AppImage`、`paper-<version>-linux-tar-<arch>.tar.gz` |
| macOS | universal（Intel + Apple Silicon） | `paper-<version>-macos-universal.dmg`（内含 `Paper.app`） |
| Windows | amd64 / arm64 | `paper-<version>-windows-installer-<arch>.exe`（NSIS 安装程序） |

每个 Release 还包含各平台更新归档（`paper-<version>-linux-tar-<arch>.tar.gz`、`paper-<version>-macos-universal.tar.gz`、`paper-<version>-windows-update-<arch>.tar.gz`）、`update-<target>.json` 更新 Manifest 与 `SHA256SUMS`；完整清单见 [docs/RELEASE.md](docs/RELEASE.md)。Release 资产按平台/发行版分组命名，只发布安装包、更新文件与校验和，不再附带 `install.sh`/`install.ps1` 安装脚本；请直接按下面说明安装。

安装示例（以 `0.1.0` 为例，请替换为实际下载的版本）：

```sh
# Linux：Debian / Ubuntu
sudo apt install ./paper-0.1.0-linux-deb-amd64.deb
# Linux：Fedora / RHEL
sudo dnf install ./paper-0.1.0-linux-rpm-x86_64.rpm
# Linux：AppImage（需要 FUSE；无 FUSE 可用 --appimage-extract-and-run）
chmod +x paper-0.1.0-linux-appimage-x86_64.AppImage && ./paper-0.1.0-linux-appimage-x86_64.AppImage
# Linux：tar.gz（解压后运行 ./paper）
mkdir paper-0.1.0 && tar -xzf paper-0.1.0-linux-tar-amd64.tar.gz -C paper-0.1.0 && ./paper-0.1.0/paper README.md

# macOS：打开 paper-0.1.0-macos-universal.dmg，将 Paper 拖入 Applications
# Windows：运行 paper-0.1.0-windows-installer-amd64.exe（当前用户安装）

# 校验下载文件
sha256sum -c SHA256SUMS
```

卸载：`sudo apt remove paper` / `sudo dnf remove paper`；AppImage 或 tar.gz 删除对应文件；macOS 将 `Paper` 从 `Applications` 移到废纸篓；Windows 在「设置 → 应用」或开始菜单卸载 `Paper`。DEB/RPM 由 APT/DNF 更新；AppImage、macOS 应用包与 Windows 当前用户安装可在应用内检查更新。

系统要求：Linux 需要 GTK 4.14 或更高版本（deb/rpm 会声明依赖，AppImage 与 tar.gz 需要系统已有 GTK 4.14+）；macOS 13 或更高版本；Windows 10/11。

> **签名与更新说明**：本项目不购买付费代码签名证书。macOS 产物为 MyGo 默认 Ad-hoc 签名且未公证，首次打开可能触发 Gatekeeper 提示，可在 Finder 中右键选择「打开」，或执行 `xattr -dr com.apple.quarantine /Applications/Paper.app`；Windows 产物未签名，可能触发 SmartScreen 提示；Linux 包不做 GPG 签名，请用 `SHA256SUMS` 校验完整性。应用内更新使用 MyGo Updater 的 Ed25519 签名：AppImage、可写的 macOS 应用包和 Windows 当前用户安装可通过 `File > Check for Updates…` 检查、下载、安装并重启；DEB/RPM 由 APT/DNF 管理更新，不自我更新。详见 [docs/RELEASE.md](docs/RELEASE.md) 与 [docs/INSTALL.md](docs/INSTALL.md)。

### 从源码构建

需要 Go `1.27.3` 或更高版本（见 `go.mod`）；不需要 cgo、Node.js、Bun 或 WebView 工具链。Linux 运行时需要 GTK 4.14+。

```sh
git clone https://github.com/gelinpolin/paper.git
cd paper

go build -o paper .
./paper README.md

# 注入版本号（--version 输出使用）
go build -trimpath -ldflags "-s -w -X main.version=0.1.0" -o paper .

# 或使用 Makefile（自动从 git describe 生成版本）
make build
```

### 使用 MyGo 原生打包

仓库根目录的 [`mygo.json`](mygo.json) 声明了应用标识、图标、文件关联（`.md`/`.markdown`）与各平台打包格式。使用 MyGo CLI 构建原生包：

```sh
MYGO_UPDATER_PRIVATE_KEY="$(cat path/to/mygo-update.key)" \
  MYGO_LDFLAGS="-X main.version=0.1.0" \
  go tool mygo build -platform linux/amd64,linux/arm64 -version 0.1.0
```

MyGo CLI 版本由 `go.mod` 的 `tool github.com/egoist/mygo/cmd/mygo` 固定（`v1.0.0-beta.16`）。产物写入 `build/<goos>-<arch>/`；提供更新私钥时同时生成签名更新归档与 `update-<target>.json`。macOS 的 DMG 需要在 macOS 上构建；Windows 安装程序需要 NSIS（在 Windows 上 MyGo 会自动下载）。完整的平台矩阵、更新签名与发布流程见 [docs/INSTALL.md](docs/INSTALL.md) 和 [docs/RELEASE.md](docs/RELEASE.md)。

## 快捷键（节选）

| 操作 | 快捷键 |
|---|---|
| Quick Open | `Ctrl/Cmd+P` |
| 新建 / 打开 / 保存 / 另存为 | `Ctrl/Cmd+N` / `Ctrl/Cmd+O` / `Ctrl/Cmd+S` / `Ctrl/Cmd+Shift+S` |
| 下一个 / 上一个标签 | `Ctrl+Tab` / `Ctrl+Shift+Tab` |
| 重开已关闭标签 | `Ctrl/Cmd+Shift+T` |
| 查找 / 替换 | `Ctrl/Cmd+F` / `Ctrl+H`（macOS `Cmd+H`） |
| Source Code Mode | `Ctrl/Cmd+/` |
| Focus Mode / Typewriter Mode | `F8` / `F9` |
| 设置 | `Ctrl/Cmd+,` |
| 打印预览（生成 PDF 并打开系统查看器） | `Ctrl/Cmd+Shift+P` |
| 切换 Outline / Files 侧栏 | `Ctrl/Cmd+Shift+L` / `Ctrl/Cmd+Shift+E` |
| 缩放 In / Out / Actual Size | `Ctrl/Cmd+Shift+=` / `-` / `0` |

完整快捷键与菜单表见 [用户手册第 14 节](docs/USER_MANUAL.md#14-右键菜单工具栏与快捷键总表)。

## 开发

项目采用 Go 模块 `github.com/gelinpolin/paper`，核心约束是 **Markdown 源码优先**：解析、投影、布局与渲染都是派生状态。修改前请先阅读 [AGENTS.md](AGENTS.md)、[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) 与相关 ADR（`docs/decisions/`）。

```text
internal/document    源缓冲区与文档生命周期
internal/markdown    Markdown 解析与语法树（独立于 MyGo UI）
internal/projection  Markdown 语法 → 视觉替换、块与装饰
internal/editing     编辑命令（所有命令修改源缓冲区）
internal/shell       唯一导入 MyGo ui/editor.View 的包：编辑器、投影应用、交互与生命周期桥接
internal/export      HTML / PDF 导出
internal/htmlcss     原生 HTML/CSS 子集解析与样式计算
internal/math        Untie 数学排版
internal/mermaid     Pele/goja Mermaid SVG 渲染
internal/workspace、recovery、settings、i18n、diag  工作区、恢复、设置、界面语言、诊断
```

常用检查：

```sh
gofmt -l .                                             # 必须无输出
go mod tidy -diff                                      # 必须无差异
env -u DISPLAY -u WAYLAND_DISPLAY go build ./...
env -u DISPLAY -u WAYLAND_DISPLAY go vet ./...
env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...
env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...
```

有桌面的开发环境可以省略 `env -u DISPLAY -u WAYLAND_DISPLAY`。测试与人工验证矩阵见 [docs/TESTING.md](docs/TESTING.md)；CI 配置见 [`.github/workflows/ci.yml`](.github/workflows/ci.yml)，发布流程见 [`.github/workflows/release.yml`](.github/workflows/release.yml)。

欢迎提交 Issue 和 Pull Request！提交前请阅读 [CONTRIBUTING.md](CONTRIBUTING.md)；安全问题请按 [SECURITY.md](SECURITY.md) 私下报告，不要公开提交漏洞细节。

## 文档

| 文档 | 内容 |
|---|---|
| [docs/USER_MANUAL.md](docs/USER_MANUAL.md) | 用户手册：语法逐项指南、表格、公式、Mermaid、HTML/CSS、快捷键、文件工作流与已知限制 |
| [docs/INSTALL.md](docs/INSTALL.md) | 平台安装、构建、MyGo 原生打包、文件关联与故障排查 |
| [docs/RELEASE.md](docs/RELEASE.md) | 发布流程、无付费签名策略、MyGo Updater 更新签名与产物清单 |
| [docs/TESTING.md](docs/TESTING.md) | 自动化测试、截图、性能与人工验证矩阵 |
| [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) | 源码优先架构基线与数据流 |
| [docs/PRODUCT.md](docs/PRODUCT.md) · [docs/ROADMAP.md](docs/ROADMAP.md) | 产品定位与里程碑 |
| [docs/decisions/](docs/decisions/) | 架构决策记录（ADR） |
| [CONTRIBUTING.md](CONTRIBUTING.md) · [SECURITY.md](SECURITY.md) | 贡献指南与安全策略 |
| [CHANGELOG.md](CHANGELOG.md) · [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) | 变更记录与第三方许可声明 |

## 已知限制

- Markdown 解析器为 MyGo 内置实现，不是 CommonMark 一致性认证；每次源码变化会完整解析，超大文档可能停顿。
- HTML/CSS 是安全的原生子集：不执行脚本、不加载外部资源，不支持媒体查询、完整 grid/flex 等；PDF 导出仅支持 A4，且不做复杂文字整形或双向重排。
- 不下载远程图片；只加载本地 PNG/JPEG/GIF/WebP/SVG。
- 没有通用分屏、OS 原生打印对话框、主题配色/字体族/快捷键自定义；Focus Mode 与 Typewriter Mode 的作用范围见用户手册。
- 界面语言仅支持 English 与简体中文；CLI 用法/错误、日志和部分底层错误仍为英文。
- 各平台真实窗口的 IME、系统剪贴板、辅助技术等人工验证矩阵仍部分待补充（见 [docs/TESTING.md](docs/TESTING.md)）；发布包采用无付费签名策略（macOS Ad-hoc/未公证、Windows 未签名、Linux 无 GPG 签名），应用内从 GitHub 获取更新要求仓库公开。

完整清单见 [用户手册第 17 节](docs/USER_MANUAL.md#17-已知限制清单)。

## 许可证

Paper 以 [MIT License](LICENSE) 发布，Copyright (c) 2026 mew。

第三方依赖与内嵌字体（STIX Two Math，SIL OFL 1.1；Droid Sans 家族与脚本字体，Apache-2.0；Liberation Mono、Noto Sans Symbols/Symbols 2、Noto Emoji、NanumGothic，SIL OFL 1.1；DejaVu Sans，Bitstream Vera/Arev）的声明见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。
