# Paper 用户操作说明书与内核设计（100% 当前实现版）

> 适用基线：本地 `main` 分支（2026-12-20 工作树，含 MyGo `v1.0.0-beta.14` 升级、
> 完整行内格式（粗体/斜体/删除线/行内代码及 15 种组合、`<u>/<ins>` 下划线）、
> Typora 官方对齐快捷键、段落/格式编辑命令与 Source Code Mode），
> Go 1.27.3，MyGo `v1.0.0-beta.14`，Untie `v0.5.1`，Pele `1.13.0`（goja）。
> 本文档只描述**已经实现并有源码/测试证据**的行为；未实现、受限或仅计划中的能力会在“已知限制”
> 与各节“限制”中明确标出。因此“100%”指覆盖当前实现提供的全部用户可见功能与全部主要内核逻辑，
> 不是宣称已达到 Typora 功能对等。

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
15. [文件保存、退出与崩溃恢复](#15-文件保存退出与崩溃恢复)
16. [状态消息与故障排查](#16-状态消息与故障排查)
17. [已知限制清单](#17-已知限制清单)
18. [测试、验收与开发验证命令](#18-测试验收与开发验证命令)
19. [附录：包地图、常量、ADR 索引与文档可信度](#19-附录包地图常量adr-索引与文档可信度)

---

## 1. 一分钟速查

```text
启动：          go run . 文档.md       或   ./paper 文档.md
无参数启动：    ./paper                打开一个无路径的 Untitled 缓冲区（不能保存）
保存：          Ctrl/Cmd + S
粗体/斜体/下划线：Ctrl/Cmd + B / I / U
行内代码切换：  Ctrl/Cmd + Shift + `    （macOS 同；空光标成对插入并停在中间）
删除线切换：    Alt+Shift+5            （macOS：Ctrl+Shift+`）
链接/图片：     Ctrl/Cmd + K / Ctrl/Cmd+Shift+I（macOS 图片：Cmd+Ctrl+I）
清除格式：      Ctrl/Cmd + \           移除粗体/斜体/删除线/代码/链接/<u> 标记
标题 1-6 / 段落：Ctrl/Cmd + 1…6 / 0
提升/降低标题： Ctrl/Cmd + = / -
引用：          Ctrl+Shift+Q           （macOS：Cmd+Alt+Q）
有序/无序列表： Ctrl+Shift+[ / ]       （macOS：Cmd+Alt+O / Cmd+Alt+U）
代码围栏/数学块：Ctrl+Shift+K / M       （macOS：Cmd+Alt+C / Cmd+Alt+B）
插入表格：      Ctrl+T                 （macOS：Cmd+Alt+T）
Source Code Mode：Ctrl/Cmd + /
大纲开关：      Ctrl+Shift+1（macOS Cmd+Ctrl+1）或 Ctrl/Cmd+Shift+L；也可点 Outline 按钮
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
打开链接：      Ctrl/Cmd + 单击        http/https/mailto；#锚点滚动到标题
当前链接定义：  F12                    打开光标处链接目标
```

---

## 2. 快速开始：构建、启动与窗口

### 2.1 环境与构建

- 语言与工具链：Go。`go.mod` 声明 `go 1.27.3`。
- 直接依赖（`go.mod`）：
  - `github.com/egoist/mygo v1.0.0-beta.14`：原生 UI 与编辑器。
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

命令行规则（`main.go` 的 `open`）：

- 0 个参数：`document.New("", "")`，创建空的无路径缓冲区。
- 1 个参数：`document.Open(path)`，即 `os.ReadFile(path)`；文件不存在或不可读会直接报错退出。
- 2 个及以上参数：打印 `usage: paper [file.md]` 并以错误退出。
- 不存在“新建文件路径”的对话框：若要创建新文件，请先在外部创建空 `.md` 文件并用 `./paper 新文件.md` 启动。

### 2.2 窗口布局

窗口默认 `900 × 700`（`main.go` 的 `mygo.NewWindow`）。

```text
┌──────────────┬────────────────────────────────────────────┐
│  大纲侧栏     │  编辑器（单文档、软换行、无行号）               │
│  (220 DIP)   │                                            │
│  默认隐藏     ├────────────────────────────────────────────┤
│              │  状态栏：文件名•修改点 | Ln x, Col y | 提示 | Outline │
└──────────────┴────────────────────────────────────────────┘
```

- **标题栏**：启动时设为文件路径；无路径时为 `Untitled — Paper`。标题不会在保存时动态改写。
- **大纲侧栏**：位于编辑器左侧，宽 220 DIP，默认隐藏；标题按级别缩进（每级 12 DIP），点击、键盘浏览规则见第 12 节。
- **编辑器**：软换行开启、行号关闭；`Markdown` 语言标记驱动列表续行、围栏判断与 token 着色。
- **状态栏**（`internal/shell/shell.go` 的 `statusBar`）：
  1. 左侧：文件路径；空路径显示 `Untitled`；有未保存修改时末尾显示 ` •`。
  2. 位置：`Ln 行, Col 列`，均为 1 基显示（内部为 0 基行号/列偏移）。
  3. 提示/状态：鼠标悬停链接时显示链接目标；否则显示最近状态消息（见第 16 节）。
  4. 右侧：`Outline` 按钮（按下态表示侧栏显示；`KeepFocus`，点击不会抢走编辑器键盘焦点）。

### 2.3 单文档模型

一个进程、一个窗口、一个文档。没有标签页、分屏、多窗口、最近文件列表、设置面板、主题切换面板或应用内“打开/另存为”对话框。文件路径只来自启动参数。主题/调色板来自 MyGo 当前窗口主题；应用没有主题切换 UI，当 MyGo 窗口主题变化时，图表与公式会按新调色板重绘。

---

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
main.go
  └─ 打开文件、创建窗口、启动恢复 keeper、正常退出时保存并丢弃恢复副本

internal/document      文件与唯一缓冲区、逐行行尾、原子保存、外部修改保护、导入/导出快照
internal/markdown      MyGo 解析器的唯一使用处；输出只含本地类型（Kind/Node/Doc/Table/Item…）与字节区间
internal/projection   纯函数 Build(doc, selections, mode) → 隐藏范围、引用条、任务框、标题行、face run、表格/图片/图表/公式描述符
internal/editing       源码级编辑命令：加粗切换、列表缩进、块拆分、表格结构编辑、渲染文本复制、emoji 短代码
internal/math          Untie 后端中立边界（Engine/Request/Result）；内嵌 STIX Two Math 字体；唯一导入 Untie 的包
internal/mermaid       Pele + goja 后端中立边界；输出 SVG 字节与稳定错误码；唯一导入 goja 的包
internal/recovery      未保存编辑的旁路副本：Store、Keeper、Restore/Match
internal/shell         唯一导入 MyGo ui/style/editor.View 的包：挂载编辑器、执行投影、快捷键、表格/图片/图表/公式/大纲/查找等交互
internal/boundary      边界测试：阻止 ui/style/editor.View、goja、Untie 越界泄漏
internal/markdowntest  测试/语料辅助（不参与生产运行时）
```

强制的架构边界（`internal/boundary` 测试守护）：

- 只有 `internal/shell` 可以导入 `github.com/egoist/mygo/ui`、`ui/style`、`ui/editor` 的视图类型。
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
- `parsed *markdown.Doc`、`parsedVersion/parsedValid`、`runs`、`codeTokens/codeCache`、`defsText`、`quoteLines`、`markRanges` 等派生缓存；`sourceMode bool` 是 Source Code Mode 的纯派生 UI 状态（不改源）；进入源码模式会清空/失效表格多单元格选区，源码模式下的复制/剪切/粘贴/删除与菜单都作用于可见源码编辑器。
- 查找、大纲、链接悬停、表格单元格、图片/图表/数学加载器、滚动状态、尺寸效应等交互状态。

`App.Mount` 做这些事：

1. 注册编辑器语言 `Markdown`（`editor.Language` + `HighlighterFunc` 返回 `faces` tokenizer）。
2. 图片/Mermaid/数学加载器完成时通过 `ctx.Post` 回调 `Apply + Relayout`（只做一次合并刷新）。
3. 注册 Typora 对齐快捷键（格式/段落/编辑/视图，详见 14.3），并通过 `ui.Shortcut` 提供编辑器外焦点回退；`App.handleShortcutKey` 在 `onInput` 与 `cellInput` 最前面拦截与 MyGo 默认键位冲突的 Typora 键位并消费事件。
4. 建立两个 `ui.Effect`：一个跟踪活动单元格编辑器；一个跟踪主编辑器 `Version/Selections` 并调用 `Apply`（单元格激活期间仅重解析派生数据）。
5. 布局：`Column(workspace Row[outline (可显隐), editorCol Column[editor, statusBar]])`；设置 `OnInput`、`OnDefinition`、`NoDefinitionLink`、右键菜单和焦点。
6. 监听窗口尺寸变化：编辑器高度/宽度变化时重建投影并 `Relayout`（单元格激活时暂缓重建，避免丢焦点）；图表主题签名变化时重绘。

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
| emoji 短代码 | 在正文输入 `:name:` 结束时替换为 emoji，见第 4.5 节 | 两步（先撤 emoji，再撤输入） |
| 任务勾选 | 点击复选框，把 `[ ]`↔`[x]`（`[X]` 也视为勾选） | 一步 |
| 表格结构操作 | 增删行列、移动行列、对齐、删除表、清空多选单元格、单元格文字写回 | 一步（每动作） |
| 链接打开 | 不修改源码 | — |

表格激活单元格是一个独立的小 `editor.State`（`editor.NewBuffer(local)`），它：

- 显示已解码的单元格文本（仅规范 `<br>` 在代码 span 外解码为本地换行）；非活动单元格也按同一规则把规范 `<br>` 显示为换行，并按列宽自动软换行（ADR 0030）；
- 本地输入通过 `SanitizeCellText` 写回（`|`→`\|`、换行→`<br>` 等，保持 GFM 合法）；
- 立即用 `doc.Replace` 写回单元格的源字节区间，保持主缓冲区为唯一历史；
- 主缓冲区被其它途径修改（如菜单撤销）时，从源重建单元格编辑器（`resyncCellFromSource`）。

### 3.9 持久化（`internal/document`）

- 打开：`os.ReadFile` 后 `editor.NewBuffer(string(data))`；记录打开时的文件大小与修改时间（`fileState`）。
- 保存（`Save`）：先 `CanSave`，再走**同目录临时文件 + 写 + Sync + Close + 保留权限 + Rename** 的原子替换；只有 rename 成功后才 `MarkSaved` 并刷新记录的 stat。失败不会截断原文件，也不会丢弃内存编辑。
- `CanSave` 的保护：
  - 无路径（Untitled）→ 拒绝（`the document has no path`）；
  - 打开/上次保存后文件被删除 → 拒绝（`the file was removed`）；
  - 文件大小或修改时间改变 → 拒绝（`ErrChangedOnDisk: the file changed on disk`）。
- `Reload()` 实现了“重新从磁盘读取并重置缓冲区”，但**当前 UI 没有绑定任何重新加载入口/快捷键**（按所有者要求移除 Ctrl+Shift+R 与“Opening …”提示）。外部改动 + 本地改动冲突时没有应用内解决对话框，保存会被拒绝，两边都保留。
- `Modified()` 来自 `buf.Modified()`；保存成功后状态栏的 ` •` 消失。
- **正常退出自动保存**：`main.finish` 在窗口正常关闭后，如果 `doc.Modified()` 则调用 `doc.Save()`；若保存被拒绝（例如外部修改），只记录 `not saved on exit: ...`，恢复副本保留。崩溃/强杀不会执行 `finish`，因此不会自动写 `.md`。
- 没有“退出前确认”对话框；没有“保存副本/另存为”。

### 3.10 崩溃恢复（`internal/recovery`）

设计目标：崩溃时保住未保存编辑，但绝不覆盖用户文件。

- **存储位置**：MyGo 用户数据目录下的 `recovery/`（`mygo.App.Path(mygo.PathUserData)`）。目录权限 `0700`；每个副本文件 `0600`。
- **副本文件名**：`sha256(绝对路径)` 前 8 字节的十六进制（16 个字符）+ `.json`。
- **记录内容**（JSON）：`path`、`size`、`mod`（UnixNano）、`savedAt`、`text`（未保存缓冲区全文）。
- **Keeper（写副本的后台协程）**：
  - 默认节拍 `tick=200ms`、静默期 `quiet=1s`、最长等待 `maxWait=5s`：缓冲区脏且在静默期后写副本；持续输入最多每 5 秒落一次。
  - 写副本是原子写（临时文件 + Sync + Rename）。
  - `Discard()`（保存成功后/正常退出后调用）与在途写互斥，保证删除后不会又被写入；`Stop()` 在退出时等待协程结束，可重复调用。
  - 写失败通过 `OnError` 回调，经 `Window.Update` 反映为状态栏 `Recovery failed: ...`。
- **启动恢复**：`main.startRecovery` 在窗口就绪后调用 `recovery.Restore(store, key, buf, path)`：只有当副本存在**且文件当前的 size+mtime 与副本记录的 size+mod 完全一致**时才载入；载入后缓冲区内容作为未保存修改（文件本身不变），状态栏显示 `Restored unsaved changes`。
- **副本生命周期**：
  - 保存成功（`App.Save` 的 `onSaved`）→ `Discard()` 删除副本。
  - 正常退出且保存成功 → `Discard()`。
  - 崩溃/强杀 → 副本留在磁盘，下次打开同一文件时恢复。
  - 正常退出但保存被拒绝 → 副本保留供下次启动；`.md` 未被覆盖。
- 没有文件路径的 Untitled 文档不启动恢复（`startRecovery` 在 path 为空时返回 nil），因为只保存空内容且不会自动写入 `.md`。
- 恢复副本的检测是“启动时一次”；不监听外部文件变化。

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

- **排版**：默认正文字号 16 DIP（`shell.documentFontSize`，主编辑器、表格单元格、行内公式共用）；标题 H1–H6 行内字号 `32/28/24/21/18/16` DIP、字重 700（`shell.headingSize`）；`<sup>/<sub>` 与表格单元格脚本按正文 0.72× 缩放。
- **行内 face**：`Strong/Emphasis/Strikethrough/Code/Underline` 通过每行 `projection.Run` 的 `Style` 位掩码转为 token；`resolveRuns` 合并所有覆盖同一区间的 face，粗体/斜体/删除线/行内代码可任意组合（15 种非下划线组合分别占用 `TokenStrong`、`TokenEmphasis`、`TokenVariable`、`TokenPunctuation`、`TokenConstant`、`TokenNumber`、`TokenString`、`TokenCode`、`TokenEscape`、`TokenOperator`、`TokenTag`、`TokenAttribute`、`TokenMeta`、`TokenLink`、`TokenInserted`；主题模板用 `Palette.Text` 或行内代码色并打开对应 Bold/Italic/Strikethrough/Font 设置）。`TokenDeleted` 恢复 MyGo 默认 diff 红色；围栏代码高亮在 `codeTokenKind` 中把语法 token 归并到保留默认颜色的类别槽（Text/Keyword/Type/Function/Property/Code/Regexp/Comment/Heading/Deleted/Strong/Emphasis），避免与组合 face 冲突。`<u>/<ins>` 下划线节点使用唯一备用槽 `TokenInvalid`（主题为 `Palette.Text` + Underline）；由于 MyGo 只有 25 个 `TokenKind`，下划线与其它 face 的组合无法全部同时呈现（详见 17.3 与 ADR 0005/0029 修订）。`<mark>` 用文本背景色 `rgba(255,214,0,0.35)` 自绘，链接悬停高亮用 `Palette.Accent` 18% alpha。Source Code Mode 时 `Apply` 清空 replacements/blocks/行样式/背景/runs/token，不改源码。
- **引用**：引用前缀 `>` 隐藏，换成左侧 4 DIP 边框 + 15 DIP 内边距（总替换宽 19 DIP），逐层嵌套逐条绘制；引用内普通文本使用 `TokenComment` 基础 face 变弱（代码行/围栏/缩进代码除外）。
- **列表**：无序列表 marker 隐藏并显示 `• `；有序列表数字保留源码原样（不自动重排编号）；嵌套缩进保留；任务列表 marker 换成 14×14 复选框（20 DIP 占位），可点击切换源。
- **分隔线**：`***`/`---`/`___` 整行替换为 17 DIP 高的线条块。
- **代码**：围栏行隐藏，内容行等宽字体 + `Palette.Surface` 背景；语法 token 颜色来自 MyGo 默认编辑器主题 token 颜色；Mermaid 围栏不画普通代码底色，而是图表块。
- **表格**：整块替换为原生网格块（块高由实际内容测量；默认网格视口最高 280 DIP，超过后内部滚动，可用工具栏/右键菜单的 `Expand table` 完全展开全部行（`Collapse table` 收起）；行最小高 28 DIP、随多行内容自动增长），单元格支持行内 Markdown 多行渲染、列宽内软换行与就地编辑（第 7 节，ADR 0030）；多单元格选区支持 TSV 复制/剪切/粘贴、ragged/显式空语义、短行物化与自动扩行列，raw 收尾安全修复/紧凑无外管行与任务列表前缀支持、失效选区落回文档编辑器、清空/剪切/右键菜单路由到选区（ADR 0030/0031 及 2026-12-21 修正案）。
- **图片**：独占一行的图片整行替换为居中位图块（不超过 640 DIP 或编辑器列宽），不可交互的图片点击后回到源行编辑。
- **数学**：显示公式块画在首行上方（`Block.Above`），居中、按列宽折行；行内公式在就绪后作为测量过的替换对象画在文本基线上；失败时去掉块/替换，露出可编辑源码。
- **Mermaid**：整段围栏（开围栏到闭围栏，含结尾换行）隐藏，图表位于块上方；就绪图表在光标/选区进入块内时就地显示围栏源码并隐藏预览块（Typora 风格），离开后恢复预览；加载/错误卡片仍显示卡片与下方源码；控制按钮、缩放/平移和全屏对话框均为派生 UI 状态，不写源。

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
| 0029 | Typora 对齐快捷键、编辑命令与 Source Code Mode |
| 0030 | 表格多行/自动换行/自适应行高与块高、TSV 多选剪贴板 |
| 0031 | 表格行/列移动保留原始空格、管道形状与行尾 |

---
## 4. 编辑基础操作

### 4.1 编辑模型

- 打开文档后，编辑器获得键盘焦点。整个文档就是一个 Markdown 文本缓冲区；所见即源码（隐藏只是视觉投影）。
- 编辑器基于 MyGo `ui/editor`：支持选区、软换行、IME、撤销/重做、多选区基础能力、查找替换条、转到行、右键菜单。应用层只补充 Markdown 专用命令。
- 主光标/选区以字节偏移保存；状态栏显示 1 基行列。
- **多光标/多选区**：MyGo 编辑器仍支持 `Ctrl/Cmd+Alt+↑/↓`（上/下加光标）以及右键菜单 Selection 子项（Select Next Occurrence / Select All Occurrences / Expand Selection）；原 MyGo 默认 `Ctrl/Cmd+D` 与 `Ctrl/Cmd+Shift+L` 已分别改绑 Typora 的 Select Word 与 Toggle Sidebar，因此这两个快捷键不再触发多选区。注意：应用级 Markdown 命令（格式/段落命令、`Ctrl/Cmd+Enter`、emoji 短代码）以主选区/单光标为准；`Ctrl/Cmd+Enter` 要求恰好一个空选区，emoji 转换要求恰好一个空选区。

### 4.2 光标、选区、输入法与撤销

- 点击定位光标；拖拽选择；`Shift+方向键/Home/End/PageUp/PageDown` 扩展选区；平台修饰键按词/按文档边界移动（见第 14 节）。
- **隐藏标记上的光标移动**：MyGo 编辑器把替换区间当作一个对象字符，方向键一次跨过整个隐藏标记；空替换（如隐藏的 `**`）不占一步；点击/选区映射由编辑器处理，不需要应用转换。
- **IME（中文/日文等）**：输入法组合过程由 MyGo 编辑器内部管理；应用不拦截组合按键。提交后的文字进入缓冲区并触发重解析/重投影。仓库已有人工验证过的 CJK IME 基本路径；表格单元格内 IME、Mermaid 揭示块内 IME 仍列在人工验证矩阵中。
- **撤销/重做**：使用 `Buffer` 的统一历史。应用每条命令使用一步事务；表格单元格输入与表格结构操作共用主缓冲区历史。菜单撤销（`Editor` 菜单命令）若在单元格激活时触发，会同步重置单元格字段。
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
- 匹配成功时：先把本次输入文本写入缓冲区，再把完整 `:name:` 替换为对应 emoji；因此 `Ctrl/Cmd+Z` 第一次恢复 `:name:` 文本，第二次删除刚输入的文本。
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

一步撤销。活动表格单元格内由 `toggleCellStrikethrough` 作用于单元格小编辑器；主编辑器与单元格右键菜单都提供 `Strikethrough` 项（菜单显示当前平台的 Typora 键位）。

### 4.9 其它 Typora 对齐格式与段落命令

- **行内**（主编辑器与活动单元格小编辑器均可用）：`Ctrl/Cmd+I` 斜体（`*`）；`Ctrl/Cmd+U` 下划线（`<u>…</u>`，支持成对插入/删除）；``Ctrl/Cmd+Shift+` `` 行内代码（自动选择比内容更长的反引号定界符，空光标插入成对反引号并停在中间）；`Ctrl/Cmd+K` 链接（空光标 `[]()`，选区包成 `[text]()` 并把光标放到目标括号；整段 `[text](dest)` 选区再次触发会移除链接语法）；图片（Windows/Linux `Ctrl+Shift+I`，macOS `Cmd+Ctrl+I`）；`Ctrl/Cmd+\` 清除格式（移除与选区重叠的粗体/斜体/删除线/代码/链接以及成对 `<u>`/`<ins>` 标记；空光标先自动选中所在词；嵌套标记的删除区间会合并，一步撤销）。
- **块级**（仅主文档；活动单元格激活时块级快捷键忽略）：`Ctrl/Cmd+1…6` 设置 ATX 标题、`Ctrl/Cmd+0` 转回段落（保留最多 3 个前导空格与 `>` 引用容器前缀）；`Ctrl/Cmd+=` / `Ctrl/Cmd+-` 提升/降低标题级别（段落 → H1、H3 → H2、H1 保持；降低 H1 → H2 … H6 → 段落）；`Ctrl+Shift+Q`（macOS `Cmd+Alt+Q`）引用；`Ctrl+Shift+[` / `]`（macOS `Cmd+Alt+O/U`）有序/无序列表（转换已有列表并保留引用容器前缀，逐行编号）；`Ctrl+Shift+K`（macOS `Cmd+Alt+C`）代码围栏；`Ctrl+Shift+M`（macOS `Cmd+Alt+B`）数学块围栏；`Ctrl+T`（macOS `Cmd+Alt+T`）在独立行插入 2×2 表格模板（替换选区、行中插入会先断行）。围栏/数学块命令在对应围栏内部再次触发会移除围栏行。
- **编辑与视图**（主编辑器）：`Ctrl/Cmd+D` 选中光标所在词（Unicode 字母/数字/组合标记/下划线，含 CJK）；`Ctrl/Cmd+Shift+D` 删除选区或光标所在词；`Ctrl/Cmd+E` 选中当前活动单元格全部或当前行文本；`Ctrl/Cmd+J` 把光标行滚动到视口中央；`Ctrl/Cmd+Shift+V` 粘贴纯文本（活动单元格内走单元格粘贴路径）；`Ctrl/Cmd+[` / `]` 缩进/反缩进列表项（否则执行编辑器 Indent/Outdent）；`Ctrl/Cmd+/` 切换 Source Code Mode；`Ctrl/Cmd+L` 使用 MyGo 默认 `SelectLine`（与 Typora 的 Select Line/Sentence 对应）。
- **表格单元格内**：`Shift+Enter` 仍由单元格路径处理为本地换行并写回 `<br>`（不是文档硬换行）；`Ctrl/Cmd+Shift+Backspace` 删除当前数据行；`Ctrl/Cmd+B` 等行内快捷键作用于单元格小编辑器。
- **硬换行**：主文档（非源码模式、非代码/数学节点内）按 `Shift+Enter` 在选区处插入 `\`+换行的 Markdown 硬换行标记，一步撤销；代码块、行内代码、数学与 Source Code Mode 内回退为编辑器普通换行，避免把反斜杠写成代码内容。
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
- 字号（`shell.headingSize`）：H1 `32`、H2 `28`、H3 `24`、H4 `21`、H5 `18`、H6 `16` DIP；字重 700；正文字号为 16 DIP。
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
- 平时只显示链接文字（括号、目标、标题、引用标记隐藏）；光标进入链接 span 时显示完整源码。
- **引用定义行**（`[ref]: ...`）作为定义节点隐藏（多行定义完整处理）；`DefinitionsText()` 把文档中的定义文本提供给表格等局部解析上下文，使单元格内引用链接仍可解析。
- **悬停**：鼠标停在链接文字上时，状态栏显示目标 URL（`hint`）；按住 `Ctrl/Cmd` 悬停时，链接范围叠加 `Palette.Accent` 18% alpha 背景高亮。
- **打开**：`Ctrl/Cmd+单击`（`input.go` 的 `clickLink`）或 `F12`（`OnDefinition` → `openLink`）打开链接：
  - `http://`、`https://`、`mailto:` → 交给系统 `OpenURL`；
  - `#fragment` → 在当前文档中按 GitHub 风格标题 slug 查找标题并滚动到该行（`AnchorLine`；大写转小写、空格转 `-`，重名标题追加序号；中文/百分号标签有支持）；找不到不动作；
  - 其他 scheme 或相对文件路径 → **不打开**（无文件管理器/应用内文件跳转）。
- 链接打开不改变光标/选区（点击链接会消费该次点击，避免同时放置光标）。“复制”默认带渲染过滤（见第 13 节）。
- 测试：`TestCtrlClickOpensLink`、`TestCtrlClickOpensEveryLinkInFixture`、`TestSection10LinksOpen`、`TestHoverNamesTheLinkInStatus`、`TestCtrlHoverHighlightsTheLink`、`TestAnchorLinksScrollToHeadings`、`TestMissingAnchorDoesNothing`、`TestCopyDefinitionLine`。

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
- 平时整个表格源块隐藏，显示原生网格块；详细交互见第 7 节。
- 表格内公式保持原始源码；表格单元格的局部 Markdown 渲染支持强调/粗体/删除线及组合/下划线（`<u>/<ins>` 纯文本）/行内代码及组合/实体/`<sup>/<sub>` 等，引用定义从文档 `DefinitionsText` 注入。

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

- 只有**一行段落中唯一内容且位于容器前缀之后**的 Markdown 图片（或只包着该图片的链接）才成为块级图片。混在文字中的行内图片、标题中的图片、表格单元格中的图片保持源码。
- 引用式图片与内联图片一样可成为块图片；单独一行的 raw HTML `<img ...>` 块也会被解析成块级图片。
- 平时整行隐藏，显示居中图片（不放大，最大 640 DIP 或窗口变窄后的编辑器内容宽）；加载中/失败/缺失/远程/无文档路径显示含 alt 的占位卡片（高 96 DIP）。
- 光标位于源行时显示 Markdown 源码（点击未链接的图片/占位可进入源码行）；带链接的图片点击会打开链接（见第 9 节）。
- 图片格式：PNG、JPEG（按 EXIF 方向旋转）、GIF（首帧）；支持相对路径（相对文档目录）、绝对路径、百分号编码路径、`data:` base64（仅 base64）；不访问网络（`http(s)`、`//` 等显示占位）。
- 细节见第 9 节。

### 6.12 行内 HTML、注释、实体、硬换行

```markdown
行内 <kbd>Ctrl</kbd> + <b>粗体</b> 与 <mark>高亮</mark>
<sup>上标</sup> / <sub>下标</sub>
<!-- 行内或块注释 -->
&amp; &lt; &gt; &copy; &#x4E2D;
```

- **普通行内 HTML 标签**（`kbd`、`b`、`i`、`em`、`strong`、`mark`、`span`、`a`、`sup`、`sub` 等）：平时标签本身隐藏，只显示内部文字/文本；光标触及标签区间时显示原始标签。
- **保留为源码的标签**（`htmlSourceTags`）：`img`、`br`、`hr`、`input`、`button`、`select`、`textarea`、`audio`、`video`、`svg`、`picture`、`object`、`style`、`script`、`iframe`、`canvas`、`math`、`template` 等无法用当前预览正确绘制效果的标签，其开/闭标签及内部内容保持源码。遇到这些标签进入“source-only context”，直到匹配的关闭标签前都不隐藏；HTML void 标签不推入上下文。
- **raw HTML 块**（如 `<div>…</div>`、`<details>…</details>`）：整块保持源码，无居中/折叠；唯一例外是注释块与单独一行 `<img>`。
- **注释**：行内 `<!-- ... -->` 隐藏；独占行的块注释整块隐藏，光标在块内任意行时显示源码。列表/任务/引用前缀后的注释保留块级 marker 规则。注释复制时保持行结构（见第 13 节限制）。
- **实体**：解析器解码的字符平时显示为字符（`&amp;`→`&`）；光标触及时显示 `&amp;` 源码。自动链接标签里的 `&amp;` 不解码（保持与 URL 一致）；转义的 `\&amp;`、或解码为换行的实体保持源码。
- **`<mark>`**：标签元素被隐藏，内部文本获得黄色背景高亮 `rgba(255,214,0,0.35)`；与 Ctrl/Cmd 悬停链接高亮可叠加（`refreshTextBackgrounds`）。
- **简单 `<sup>/<sub>`**：成对且内部只有纯文本（无嵌套标签/实体/换行）时隐藏整个源 span，显示 0.72× 字号、基线偏移（上标 +0.30×，下标 −0.18×）的原生文本对象；光标触及 span 时回退为普通行内 HTML 源码/文本行为。复杂/嵌套/实体/多行/不匹配的对不成为对象，按普通行内 HTML 规则处理或保持源码。
- **硬换行**：见 6.2。
- 限制：无完整 HTML/CSS 渲染器；`div` 居中、`details` 折叠、行内 `br/hr/input`、媒体、SVG 等都不实现；可选结束标签可能让源码上下文延续比预期更久；表格单元格内的实体在非活动状态保持源码。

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
- 平时显示图表；光标/选区进入块内任意行时，就绪图表的预览块隐藏，源码围栏就地显示供编辑（Typora 风格，ADR 0034）；离开后恢复预览；一次点击图表可把光标放到块起始并就地揭示源码。加载/错误卡片保留卡片与下方源码。
- 图表右上角覆盖缩放控件（`Fit` 重置、全屏等）；内联放大增高不纵向裁切，完整手势与全屏交互见第 11 节。
- 语法错误或不支持图表显示紧凑错误卡片（可点击揭示源码）；其他渲染失败/引擎失败则直接在卡片下方露出可编辑源码。

### 6.15 解析器支持但无专属预览的语法

MyGo `parser.Default` 还启用脚注（`[^1]` 与定义）、GitHub 告警（`> [!NOTE]`）、提及（`@user`）、议题引用（`#123` 等），以及 `ExtDollarMath`（本应用额外开启）。

- 这些语法**没有**应用级专门渲染器/交互（例如没有脚注跳转、没有告警配色卡片、没有提及补全）。
- 它们按解析结果以普通可编辑源码或普通文本呈现；应用不会为了展示而重写它们。
- 前置元数据（YAML front matter）没有开启 `ExtFrontmatter`，不会成为特殊块；按普通 Markdown 文本解析。
- 缩进代码块（4 空格）没有成为 `CodeBlock` 节点，保持源码（无围栏隐藏/高亮/底色）。

---
## 7. 表格完全操作指南

表格是交互最密集的部分：源字节永远是 GFM 表格，界面是在网格与内嵌单元格编辑器之间的局部投影。

### 7.1 结构识别与显示

- 识别条件：MyGo GFM 表格解析器；通常至少需要表头行、分隔行（`|:---|:---:|`）和任意数据行。无外框管道的表格也可识别（`a | b` 形式），行列数由解析器决定。
- 平时整个源块隐藏，替换为一个 `editor.Block`，内部是原生网格：
  - 行最小高 28 DIP，行高随该行最高单元格的实际内容增长；表头行（`t.Header`）加粗、底色 `Palette.Surface`；
  - 工具栏位于网格上方，**始终可见**且不随网格滚动（初始块高估算为行数×28 + 38 DIP，首帧测量后使用实际内容高度）；
  - 默认网格视口最高 280 DIP（约 10 个单行行高），更多内容在块内垂直滚动；每张表可通过工具栏 `Expand`（无障碍标签 `Expand table`）或右键菜单 `Expand table` 完全展开为全部行高度（按钮变为 `Collapse` / `Collapse table` 收起），此状态是会话级 UI 派生状态、不写源码；多行行高按实际像素累计；
  - 左侧有 18 DIP 的行拖拽装订槽，手柄随所在行高度拉伸；
  - 列宽是派生的（默认把编辑器内容宽度减去 18 DIP 槽后平分，最小 88 DIP；所以列多时会横向溢出并可滚动，而不是把列压扁）。
- 非活动单元格用 `ui.RichText` 显示行内渲染结果（粗体/斜体/删除线/下划线/行内代码及可叠加组合/实体/`<sup>/<sub>` 等；表格单元格投影不渲染数学公式，保持源码）；单元格内容超过列宽时自动软换行，规范 `<br>`（代码 span 外）显示为换行、连续 `<br><br>` 显示为空行（与活动单元格解码规则一致，源拼写不变）；非规范拼写 `<br/>`/`<BR>`/`<br />` 与代码 span 内 `<br>` 保持源码文本显示。空单元格的无障碍标签为 `Empty cell`。
- 表格区域带无障碍语义：`RoleTable`（标签 `Table`）、`RoleRow`、`RoleColumnHeader`/`RoleCell`（标签为单元格显示文本，含换行，或 `Empty cell`）。

### 7.2 编辑一个单元格

1. **单击任意单元格**：该单元格进入活动编辑状态，原网格保留，只有这个单元格被一个内嵌 MyGo 编辑器字段替代；光标落在单元格文本末尾。
2. **输入/删除/选区/IME**：全部由内嵌小编辑器处理；每次变化（UI effect 同步或立即命令）通过 `SanitizeCellText` 写回主缓冲区对应字节区间：
   - `|` → `\|`（反斜杠转义，保持 GFM 列结构）；
   - 换行 → `<br>`；
   - 其它字节（CJK、emoji 等）按原样 UTF-8 保留；
   - 已存在的转义、`<br>` 其它拼写、代码 span 内在未编辑处保持原拼写（只有规范 `<br>` 在代码 span 外被本地解码为换行）。
3. **活动单元格的行内渲染**：小编辑器同样应用局部投影：外部隐藏强调/代码等 marker 并用 face 显示，光标进入某个行内结构时显示其源码；引用定义由文档的 `DefinitionsText` 注入解析上下文。
4. **离开单元格**：按 `Esc`、点击其它单元格、点击文档其它位置/编辑器、或键盘焦点回到主编辑器；离开前 `flushCell()` 会把尚未提交的字段文本写回源（保存前也会先 flush）。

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
| `Esc` | 结束单元格编辑，焦点回到主编辑器 |
| `Ctrl/Cmd+Z` / `Ctrl/Cmd+Shift+Z` | 主缓冲区撤销/重做，然后按新源重建活动单元格字段（共用一份历史） |
| `Ctrl/Cmd+B/I/U` / `Ctrl/Cmd+Shift+反引号` / `Alt+Shift+5`（macOS `Ctrl+Shift+反引号`） | 在单元格选区上切换粗体/斜体/下划线/行内代码/删除线（空光标成对插入并置中） |
| `Ctrl/Cmd+K` / `Ctrl/Cmd+\` | 单元格内切换链接 / 清除选区重叠的行内标记（marker 与 `<u>/<ins>` 标签） |
| `Ctrl/Cmd+C` / `X` / `V` | 单元格级复制/剪切/粘贴（见下） |
| `Ctrl/Cmd+A` | 选中该单元格全部文本 |
| `Delete` / `Backspace` | 单元格内正常删除（有选区时先删选区；无选区时走编辑器删除命令）；注意表格**多单元格选区**存在且无活动单元格时，这两个键改为清空选中单元格（7.7） |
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
| `Expand` / `Collapse`（标签 `Expand table` / `Collapse table`） | 总是可用 | 在该表的默认 280 DIP 内部滚动视口与完全展开（显示全部行）之间切换；不修改源码/撤销历史，展开时保留横向内部滚动，垂直滚轮交回文档滚动；状态按表首行行号记录在会话内 |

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
- `Expand table` / `Collapse table`（切换该表完全展开/收起视图状态；不写源码）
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

- **垂直滚动**：默认（收起）状态下网格内容总高度超过 280 DIP 时视口夹在 280 DIP，内部滚动；多行单元格使行高增长后按实际高度累计。工具栏固定在块顶部不随网格滚走；最后几行可通过滚动到达并点击。点击工具栏或菜单 `Expand table` 后完全展开取消垂直夹取，块高随全部行内容增长；`Collapse table` 恢复 280 DIP 视口并重置内部垂直偏移。
- **水平滚动**：列宽合计 + 18 DIP 槽超过可用宽度时，网格横向可滚动。
- **滚轮路由**（`tableScrollWheel`）：
  - 鼠标悬停在表格某个单元格上且当前不在编辑单元格时，滚轮事件先由表格消费：收起表格的垂直滚轮滚动内部 Y；`Shift+滚轮` 或水平滚轮增量滚动内部 X；完全展开的表格不消费垂直滚轮（交回文档滚动），仍可横向/`Shift+滚轮` 滚动宽表；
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
- 限制：尚无键盘驱动（Shift+方向键）的网格内选区模式；只支持指针框选/Shift 单击；单元格内容含制表符时 TSV 分隔有歧义；空剪贴板/仅换行粘贴为 no-op 并保留选区，单个空值无法通过剪贴板文本表达（需要清空时用 Delete/Cut）；表格选区 TSV 复制仍是 LF 归一化文本（不重写源）；选区清空只清内容，不删行/列；被 `finalizeRawTableRow` 补齐管道或反斜杠安全空格的行属于最小修复，不保证反向操作逐字节还原。

### 7.8 表格源码回退与数据一致性

- 如果主编辑器选区与表格块范围发生非零重叠（例如用主编辑器选中了表格源码区间），投影会按普通规则回退显示原始 Markdown 表格供直接编辑；这是表格交互之外的兜底路径。
- 在表格块起始/结束边界放置光标（如文档开头就是表格、或从单元格按 Esc）不会把表格变成源码；在边界键入字符会通过 `renderedTableAt` 定位到对应单元格并进入单元格编辑（在开头输入落第一格，在末尾输入落最后一格）。
- 在表格紧邻的上一行按 `Down` 或下一行按 `Up`（无选区、无修饰键）会直接进入表格第一行/最后一行第一列（`onInput` 箭头入口）。
- 表格末尾没有尾随换行符时同样可用；最后一个单元格仍可编辑。
- 单元格输入不会写隐藏的表格源码行；若外部动作（菜单撤销/缓冲区变更）改了源，字段按源重建；按需 flush 保证保存包含最后输入。
- 已知限制：单元格局部解析是孤立解析（不加载文档级原始 HTML 块等），仅通过 `DefinitionsText` 注入文档引用定义；活动单元格内 `<sup>/<sub>` 显示为普通基线文本；列宽自定义不跨会话；没有表格内公式排版；仅规范 `<br>` 在代码 span 外显示为换行，单元格内数学/图片保持源码；`InsertTableRow`、`DeleteTableColumn`、`SetTableColumnAlign` 仍生成规范行/分隔行内容语法（保留前缀/外管与行尾），`InsertTableColumn` 在 raw 可恢复时会保留已有行与分隔行拼写；`PasteTableCells`/`ClearTableCells` 的规范化回退仅用于异常/无法匹配或紧凑无外管短行；被 `finalizeRawTableRow` 补齐管道或反斜杠安全空格的行不保证逐字节反向还原。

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

支持的语法族由 MyGo 决定，常见包括：Go、Rust、Python、JavaScript/TypeScript、JSON、TOML、YAML、Shell、SQL、HTML/XML、CSS、C/C++、Java、C#、Kotlin、Scala、Swift、Dart、Ruby、PHP、Lua、R、Diff、Dockerfile、Makefile、Markdown、Protobuf、GraphQL、Zig、Nix、HCL、ERB、Jinja、Svelte 等。颜色仅来自 MyGo 默认编辑器主题的 `TokenKind` 配色；不能配置自定义语言或自定义高亮配色。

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

- 与文字混排的行内图片保持源码；
- 多行段落里独占一行的图片保持源码；
- 标题里、表格单元格里的图片保持源码；
- 引用、列表项、任务项（作为唯一内容）的图片可作为块级图片；
- 引用式图片 `![alt][id]` 与内联图片一样可成为块级图片；
- 单独一行、内容恰好一个 `<img ...>` 标签的 raw HTML 块也会被解析为块级图片（读取 `src`/`alt`/`title`，支持引号/无引号值与实体解码；无有效 `src`/有多余内容/跨行则保持源码）。

### 9.2 渲染与布局

- 显示宽度：位图像素尺寸按 1 px = 1 DIP 使用，按比例缩小到不超过 `min(640, 编辑器内容宽度)` DIP，不放大；垂直方向随之缩放。
- 居中在文本列，行块高 = 显示高 + 上下各 8 DIP 内边距；占位状态固定高 96 DIP。
- 块标签使用去掉首尾空白的 `alt`（空时 `Image`），无障碍可读到；有 `title` 时图片外框设置原生 tooltip。
- 图块本身在**没有链接**时是非交互的：点击/指针事件穿透到编辑器，使光标进入该源行，源码显示出来供修改。
- **带链接的图片**（外层链接目标非空）：块为交互式，指针形状变为手型，点击图片调用系统打开链接目标（http/https/mailto 等可打开地址；不写源、不移动选区、不揭示源码）。

### 9.3 加载、解码与刷新

- 加载完全在专用后台 worker 中进行：UI 帧只查缓存并读取快照，不在 UI 线程 stat/read/decode。
- 支持的本地格式：PNG、JPEG（解码时按 EXIF 方向旋转）、GIF（首帧）。不支持 WebP/BMP/TIFF/SVG 作为 Markdown 图片（会显示占位）。
- 源尺寸保护：解码前检查图像头部尺寸，单边超过 **16384 px** 或总像素超过 **64 Mi px** 拒绝解码并显示占位；解码时最长边缩小到 **4096 px** 以内。
- 路径解析（`imageTarget`）：
  - 去掉目标首尾空白；
  - `data:` URL：仅支持包含 `;base64` 的 base64 数据（标准或原始编码）；非 base64 的 data URL 视为不可用；
  - 带 scheme 的远程地址（`http:`、`https:`、`file:`、`//…` 等）**不读取、不联网**，显示占位；Windows 盘符（`C:\…`）不被误判为 scheme；
  - 本地路径做百分号解码（`%20` 等）；相对路径相对**当前文档所在目录**解析；绝对路径直接使用；无路径的 Untitled 文档无法解析相对路径；
  - 路径/`data:` 转为缓存 key（`file:<clean path>` 或 `data:<sha256>`）。
- 读取/解码失败（不存在、无权限、不是图片、格式不支持）会缓存失败状态并显示带 alt 的占位卡片；不会循环重试。
- 文件变化刷新（ADR 0026）：
  - worker 在读取时 stat 文件；文件存在性/大小/修改时间变化（或缺失→重新出现）会重新读取/解码；
  - 对于“同尺寸、同修改时间”的重写，经过 `recheckEvery`（默认 2 秒冷却）后的后续请求会重新读文件并 SHA-256 比对字节；内容变了才重新解码，字节相同只更新元数据不重绘；
  - 重查是**请求驱动**的：没有文件监听器/定时轮询，空闲窗口不会主动重查；`data:` 图片不重查；
  - 每个条目有 generation，旧异步结果不能覆盖新条目的状态；只有状态或位图指针实际变化才发一次合并刷新，纯 stamp 更新不会触发布局循环。
- 缓存是进程生命周期，按解析后的路径/data 摘要；文件被删/改写/移动可在后续请求中反映，但“同尺寸同 mtime 重写”需要等到冷却时间后的请求。
- 窗口尺寸变化时（非活动表格单元格状态下）重新按新列宽适配图片并重建布局；表格单元格激活期间宽度重排暂缓。
- 旧版/已知限制：被覆盖的文件刷新依赖上述重查机制；非常大的图片在 worker 上可能较慢，但不会阻塞编辑；没有剪贴板粘贴图片自动落盘功能。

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
  - 字号按显示模式 20 DIP，居中对齐；布局宽度为编辑器内容列宽，超宽公式自动折行；窗口宽度变化时以新 `MaxWidth` 重新请求排版并重排；
  - 就绪时用 MyGo `Painter`/`Path` 直接绘制扁平的绝对路径/线段命令，不经过 SVG 中转；
  - 编辑/移动公式时，在异步新结果到达前保留该行/该源码的上一次渲染高度，页面不塌陷；
  - 光标/选区进入块内任意行：公式块仍显示，其下方显示精确的 TeX 源码行；一个透明 shield 覆盖公式块吸收按压，防止点击公式把光标移入源码内部；
  - 排版失败或引擎初始化失败：移除该块和整块替换，直接露出可编辑源码；没有错误卡片/原始错误文本。
- 行内公式：
  - 在公式就绪前保持源码可见（不隐藏）；就绪后用一个带测量宽度和无障碍标签的 `editor.Replacement` 对象替换整个 `$…$`/`\(…\)` 区间，绘制在编辑器的文本基线上（字号 16 DIP，与正文一致）；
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
- 空内容（仅空白）不绘制，保持源码；若围栏最后一行没有行尾（例如闭合围栏正好是文件最后一个字节且无换行），MyGo 无法隐藏未终止的最后一行，整块保持源码（应用不会为渲染往源里补换行）。未闭合的围栏若最后内容行以换行结尾且占据到文件末尾，可作为开放块渲染（逻辑同 `diagramBlock`）。
- 平时整段围栏（从开围栏行到闭围栏行及其结尾换行）被隐藏，图表块位于其上方（`Block.Above`，`Line` 为开围栏行）；块标签含图表类型，如 `Mermaid flowchart diagram`。
- 光标/选区进入围栏内任意行：就绪图表的预览块停止绘制，原围栏和代码在图表的位置就地显示（源码可编辑，围栏内的容器前缀按原样出现，与 Typora 一致）；离开后重新隐藏源码并恢复图表预览。加载/错误卡片不在此列：它们仍保留诊断卡片并在其下方显示源码。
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
- **全屏对话框**：
  - 点击 `⤢` 打开一个模态 `DialogBase`，面板占窗口宽 96%、高 94%，背景为 55% 黑色遮罩；
  - 标题栏左侧显示图表类型标签（或 `Mermaid diagram`），右侧有全屏缩放控件（`Zoom out full-screen Mermaid diagram`、百分比、`Zoom in full-screen Mermaid diagram`、`Fit`（辅助标签 `Reset full-screen Mermaid diagram zoom`））与 `Close full-screen Mermaid diagram`（`Close`）；
  - **图片视口铺满整个舞台**：全屏打开时按可用舞台重新适配（小图可放大）并居中；放大后图像在完整舞台内平移，不再被限制在适配尺寸的小窗口中；
  - 全屏手势：拖动平移；普通滚轮上下平移、Shift+滚轮左右平移（不改变缩放）；Ctrl/Cmd+滚轮或捏合按指针位置缩放；双击在适配与 2× 间切换；
  - 全屏键盘：`+`（或 Shift+=）放大、`-` 缩小、`0` 适配；方向键按 40 DIP 步长平移；
  - `Fit` 会按当前舞台重新计算适配尺寸（窗口缩放后可完整显示整张图）；缩放比例以适配尺寸为 100%；
  - 关闭：Close 按钮、Esc、点击遮罩（由 MyGo Dialog 行为处理）；关闭后焦点回到编辑器；
  - 全屏期间不改源码、不改光标/选区；底下的文档仍保持原样。
- 缩放/平移/全屏状态是**派生的会话内 UI 状态**：按图表源码内容哈希（`diagramStates[code]`）保存，进程退出即丢；不写 Markdown、不纳入撤销历史。主题切换/内容修改后会保留同一图表运动状态并按新渲染重算边界；编辑源码期间就绪预览块不显示，离开块后按最新渲染恢复。

### 11.4 错误与回退

| 情况 | 显示 | 源码 |
|---|---|---|
| 加载中 | `Rendering Mermaid diagram…` 占位卡（96 DIP，标签 `Mermaid diagram rendering`） | 隐藏（除非选区在块内） |
| 就绪图表揭示中 | 预览块隐藏，源码就地显示（Typora 风格） | 显示 |
| 语法错误 `CodeSyntax`、不支持图表 `CodeUnsupportedDiagram` | 紧凑错误卡（64 DIP，标签 `Mermaid diagram error`）：`Mermaid syntax error at 行:列` / 位置，或 `Unsupported Mermaid diagram …`，并提示 `Press the diagram to edit the source` | 保持隐藏；点击图表一次即可揭示源码 |
| 超时 `CodeTimeout` | 卡片 `Diagram took too long to render` | 直接露出可编辑源码（不等点击） |
| 过大 `CodeTooLarge` | 卡片 `Diagram is too large to render` | 直接露出可编辑源码 |
| MyGo 无法解析的 SVG（`unsupported-svg`） | 卡片 `Diagram uses elements the preview cannot draw` | 直接露出可编辑源码 |
| 其它内部渲染失败 | 卡片 `Diagram could not be rendered` | 直接露出可编辑源码 |

- 错误卡只显示稳定错误码对应的句子与渲染器给出的行列号，**不会**显示 goja/Pele 的原始异常字符串。
- 空 Mermaid 块、未终止的最后围栏（无尾随换行）保持普通源码，不进入图表块。

### 11.5 复制、IME 与限制

- **复制渲染文本**（Ctrl/Cmd+C）：整段 Mermaid 块按完整围栏源文本复制（含开/闭围栏与引用/列表容器前缀），这样粘贴到另一个支持 Mermaid 的编辑器仍是一个图表；Ctrl/Cmd+Shift+C 复制精确字节。
- **IME**：Mermaid 围栏被揭示后，可以在源码中正常使用 CJK IME 编辑标签；重新渲染在后台进行；已知人工检查项包括 CJK label 与 IME 组合（见第 18 节人工矩阵）。
- **限制**：图表节点不可点击跳转（无 clickable nodes）；没有 Mermaid.js 像素级一致保证（Pele 目标 Mermaid 12.1.0）；EOF 无换行闭合围栏保持源码；渲染是异步即时刷新，无防抖；同步关闭窗口会取消在途渲染但不 join 渲染线程（引擎关闭可能等待其自有截止时间）；缓存当前帧固定可能超过计数上限。

---
## 12. 查找替换、跳转与大纲

### 12.1 查找与替换（MyGo 编辑器查找栏）

#### 打开

- 查找：`Ctrl/Cmd+F`。
- 替换：Typora 键位 `Ctrl+H`（macOS `Cmd+H`，本应用在 macOS 额外注册；Linux/Windows 由编辑器默认 `Ctrl+H` 提供）；同时保留应用额外注册的 `Ctrl/Cmd+Alt+F`（全平台）及 MyGo 默认的 macOS `Option+Cmd+F` / `Cmd+Shift+H`。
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
  - 快捷键 `Ctrl+Shift+1`（macOS `Cmd+Ctrl+1`）或 `Ctrl/Cmd+Shift+L`（Toggle Sidebar，本应用映射到同一个大纲侧栏）；
  - 状态栏右侧 `Outline` 按钮（`RoleButton`，带按下态 `Checked`）。
- 默认隐藏；显示状态与所选行只属于当前会话（不写偏好、不跨启动保存）。
- **内容**：每个 ATX/Setext 标题一行（含引用/列表容器里的标题），按文档顺序列出；行首内边距按级别加深：`8 + (level-1)*12` DIP（1 级 8，6 级 68）；无障碍读取为平坦列表但保留 `Level` 1–6；文档没有标题时显示 `No headings`。
- 标签由解析结果构造：去掉 ATX 的 `#`/闭合 `#`、Setext 下划线、强调/粗体/删除线/行内代码分隔符、链接的括号与目标、HTML 标签/注释；图片用 alt 文本；实体用解码字符；空白折叠；空标题显示 `(empty heading)`。
- **交互**：
  - 鼠标点击标题行：滚动文档使该标题出现在顶部附近；高亮该行；不移动主编辑器光标/选区、不修改缓冲区；鼠标点击选中的行后把键盘焦点还给编辑器（可以继续输入）；
  - 键盘/辅助技术选择：焦点留在大纲（方向键、Home/End、首字母等在列表中浏览）；不会把焦点抢到编辑器；
  - 再次点击已选中且经过手动滚动的同一行：直接调用 `ScrollTo` 再次滚动（不依赖信号变化）；
  - 隐藏大纲时若焦点在侧栏，焦点回到编辑器；同时清空选中项，再次打开后点击同一标题仍是一次新选择并滚动；
  - 侧栏行按标题所在行号标识；结构性编辑（增删行）可能移动已选中的行号（限制）；
  - 大纲更新在同一帧由 `Apply` 的 `ensureParsed` 写入 `outline` 信号，因此输入标题时实时刷新。

### 12.4 链接导航与锚点

- 悬停链接：状态栏显示目标地址；按住 `Ctrl/Cmd` 悬停高亮链接范围。
- `Ctrl/Cmd+单击` 或 `F12`：打开光标/指针处的链接（http/https/mailto 交给系统；`#fragment` 滚动到匹配标题；其它不动作）。
- 锚点匹配按 GitHub 风格 slug：小写、空格转 `-`、保留/百分号编码 CJK 等、重名追加唯一后缀；与大纲标签共享标题文本派生。

---

## 13. 剪贴板与复制语义

应用区分两条复制路径（ADR 0007）：

| 操作 | 路径 | 结果 |
|---|---|---|
| `Ctrl/Cmd+C` | 渲染复制（过滤） | 选区中**完整包含**的结构的标记被替换/移除，贴近预览文本；存在多单元格表格选区时改为复制选区 TSV |
| `Ctrl/Cmd+Shift+C` | 源码复制（不过滤） | 复制选区的 Markdown 源文本（使用 LF 缓冲区快照） |
| 菜单 `Copy` | 与 `Ctrl/Cmd+C` 相同的过滤路径 | 同上（`InputCommand` 的 `copy` 分支） |
| `Ctrl/Cmd+X` / 菜单 `Cut` | 编辑器默认剪切 | 复制源文本并删除选区（不经过渲染过滤） |
| `Ctrl/Cmd+V` / `Paste` | 编辑器默认粘贴（纯文本） | 插入剪贴板文本；活动单元格见 7.3；多单元格表格选区从左上角粘贴 TSV 并可按需扩行列（7.7） |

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
- 没有从剪贴板直接粘贴图片为 Markdown 图片的功能；没有剪贴板链接粘贴自动转 Markdown 的功能（由编辑器普通粘贴决定）。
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

### 14.3 快捷键总表（对齐 Typora 官方表）

权威来源：Typora 官方快捷键表（<https://support.typora.io/Shortcut-Keys/>，2026-12-20 读取）。下表列出**本应用已实现并可用**的键位；`ui.Cmd` 在 macOS 指 Command，在 Linux/Windows 指 Ctrl。平台专有键位按 Typora 官方表分列。

#### 已实现（Typora 键位）

| 类别 | 操作 | macOS | Linux / Windows |
|---|---|---|---|
| 格式 | 粗体 Strong | `Cmd+B` | `Ctrl+B` |
| 格式 | 斜体 Emphasis | `Cmd+I` | `Ctrl+I` |
| 格式 | 下划线 Underline（`<u>…</u>`） | `Cmd+U` | `Ctrl+U` |
| 格式 | 行内代码 Code | ``Cmd+Shift+` `` | ``Ctrl+Shift+` `` |
| 格式 | 删除线 Strike | ``Ctrl+Shift+` `` | `Alt+Shift+5` |
| 格式 | 链接 Hyperlink | `Cmd+K` | `Ctrl+K` |
| 格式 | 图片 Image | `Cmd+Ctrl+I` | `Ctrl+Shift+I` |
| 格式 | 清除格式 Clear Format | `Cmd+\` | `Ctrl+\` |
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
| 编辑 | 全选 | `Cmd+A` | `Ctrl+A` |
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
| 视图 | Toggle Sidebar（本应用仅大纲侧栏） | `Cmd+Shift+L` | `Ctrl+Shift+L` |
| 视图 | Outline | `Cmd+Ctrl+1` | `Ctrl+Shift+1` |
| 视图 | Source Code Mode | `Cmd+/` | `Ctrl+/` |
| 应用 | 保存 | `Cmd+S` | `Ctrl+S` |
| 应用 | 块内拆分（段落/标题/列表/引用/围栏） | `Cmd+Enter` | `Ctrl+Enter` |
| 应用 | 打开链接 / 定义 | `Cmd+单击` 或 `F12` | `Ctrl+单击` 或 `F12` |
| 应用 | 正常退出自动保存有路径的修改 | 关闭窗口 | 关闭窗口 |

表格活动单元格模式下的覆盖键位：`Tab`/`Shift+Tab` 切格、`Enter` 下一行、`Ctrl/Cmd+Enter` 加行、`Shift+Enter` 单元格换行（写回 `<br>`）、`Ctrl/Cmd+Shift+Backspace` 删行、`Ctrl/Cmd+B/I/U`/行内代码/删除线/链接/清除格式作用于单元格缓冲区、`Ctrl/Cmd+Z/Shift+Z` 缓冲区撤销/重做、`Esc` 退出单元格；块级快捷键在单元格激活时忽略。详见 7.3。

MyGo 编辑器继承且不冲突的默认键位（未列出者仍可在上下文菜单查看）：撤销/重做、剪切/复制/粘贴、按词移动/选择、行首/行尾、上/下翻页、复制/移动当前行（`Alt+↑/↓`、`Alt+Shift+↑/↓`）、多光标 `Ctrl/Cmd+Alt+↑/↓`、折叠/展开等；没有用户可编辑的快捷键配置界面。`Toggle Comment` 仍在编辑器右键菜单中，但不再占用 `Ctrl/Cmd+/`（已改为 Source Code Mode）。

#### 未实现的 Typora 快捷键（本应用无对应功能）

- **File**：New `Ctrl/Cmd+N`、New Window `Ctrl/Cmd+Shift+N`、New Tab `Cmd+T`（macOS）、Open `Ctrl/Cmd+O`、Open Quickly `Ctrl/Cmd+P`（macOS `Cmd+Shift+O`）、Reopen Closed File `Ctrl/Cmd+Shift+T`、Save As `Ctrl/Cmd+Shift+S`、Preference `Ctrl/Cmd+,`、Close `Ctrl/Cmd+W`。本应用单进程单窗口单文档，文件路径只由启动参数传入；仅 `Save` 已实现。
- **View**：Articles `Ctrl+Shift+2`（macOS `Cmd+Ctrl+2`）、File Tree `Ctrl+Shift+3`（macOS `Cmd+Ctrl+3`）、Focus Mode `F8`、Typewriter Mode `F9`、Toggle Fullscreen `F11`（macOS `Cmd+Opt+F`）、Actual Size `Ctrl+Shift+0`、Zoom In `Ctrl+Shift+=`、Zoom Out `Ctrl+Shift+-`、Switch Between Opened Documents `Ctrl+Tab`（macOS ``Cmd+` ``）、Toggle DevTools `Shift+F12`。本应用没有 Articles/File Tree 面板、专注/打字机模式、缩放、全屏或 DevTools 集成。
- 这些未实现项没有注册空快捷键，也没有用同名近似的空动作假装支持；需要时直接在源码中编辑 Markdown。

实现说明：由于 MyGo 编辑器默认键位在 `ui.Shortcut` 之前处理冲突按键，应用在 `App.handleShortcutKey`（主编辑器 `onInput` 与活动单元格 `cellInput` 的最前面）统一拦截 Typora 键位并消费事件；`ui.Shortcut` 仍注册同名键位以便编辑器外获得焦点时也能工作。测试见 `internal/shell/shortcuts_test.go`。
---

## 15. 文件保存、退出与崩溃恢复

### 15.1 打开文件

- 只在启动时通过命令行参数打开：`paper path.md`；没有应用内“打开文件”或最近文件列表。
- 文件以原始字节读入 `Buffer`；没有编码转换、BOM 剥离或换行规范化；显示的状态栏列号来自编辑器缓冲区。
- 文件的权限位在保存时沿用原文件权限（原文件不存在时默认 `0644`）。

### 15.2 保存

- 快捷键 `Ctrl/Cmd+S`；没有自动后台保存（除了正常退出时的保存，见 15.3）。
- 保存前：`flushCell()` 把活动表格单元格尚未同步的输入写入缓冲区。
- `CanSave` 检查失败时：
  - 无路径（Untitled）→ 状态栏 `Not saved: the document has no path`；
  - 文件被删除 → `Not saved: the file was removed`；
  - 大小或 mtime 与打开/上次保存时不同 → `Not saved: the file changed on disk`；不覆盖他人写入。
- 写入失败（磁盘满、权限、目录不可写、rename 失败等）→ `Save failed: <底层错误文本>`；原文件保持不变（临时文件方案），内存编辑不丢。
- 成功 → 状态栏 `Saved`；标题栏/状态栏的文件名 ` •` 修改标记更新；调用 `onSaved` 丢弃恢复副本。
- 保存不改变 Markdown 内容：不补末尾换行、不统一行尾、不重新排序标记、不规范化引用/表格。
- 保存原子性：同目录创建临时文件 `.paper-*` → 写入 → `fsync` → 关闭 → 保持原权限 → `rename` 覆盖目标。

### 15.3 退出

- 正常关闭窗口：`mygo.App.Run()` 返回后：`keeper.Stop()` 等待恢复协程结束；`finish(doc, keeper)`：
  1. 若 `doc.Modified()` 则调用 `doc.Save()`；
  2. 保存成功（或文档本来未修改）→ `keeper.Discard()` 删除恢复副本；
  3. 保存被拒绝/失败 → `finish` 返回错误，`main` 通过 `log.Printf("not saved on exit: %v", err)` 写到进程日志；恢复副本**保留**供下次启动；
  4. 关闭前没有确认提示框（没有“是否保存”对话框）。
- 异常退出（崩溃、杀进程、断电）：不会运行 `finish`；恢复副本保留（如果崩溃前已写入静默期的副本）；`.md` 保持不变。

### 15.4 崩溃恢复的操作步骤

1. 正常编辑，等待约 1 秒静默后（或持续编辑最多 5 秒内），`Keeper` 会在 MyGo 用户数据目录的 `recovery/` 下写 `<16位hex>.json` 副本；
2. 进程崩溃/被强制终止；
3. 再次用**同一路径**启动 `paper`：
   - 程序读取 `.md` 原文件；
   - 查找对应副本并比较原文件当前 size 与 mtime 是否与副本记录完全一致；
   - 一致：把副本文本载入缓冲区（作为未保存修改），状态栏 `Restored unsaved changes`；`.md` 文件尚未被写；此时界面文件名旁显示 ` •`；
   - 不一致（文件被其它程序改过/删除）：不恢复旧副本，避免覆盖新内容；`.md` 照常打开；
4. 用户检查恢复内容后按 `Ctrl/Cmd+S` 保存；保存成功会删除副本。

补充：

- 正常退出时自动保存意味着“关闭窗口”通常不会遗留副本；只有崩溃或退出保存被拒绝才保留。
- 恢复加载不改磁盘文件，仅改内存缓冲区；若用户随后不保存直接正常退出，`finish` 会再尝试保存（如果文件未变化会成功，从而把恢复内容写入；若仍冲突则保留副本）。
- Untitled 无路径文档不启用恢复。
- `recovery/` 不可创建/写入时启动会显示 `Recovery unavailable: ...`；运行中写失败显示 `Recovery failed: ...`。

### 15.5 外部文件变化的处理

- 本应用只做“保存前检查”，不监听磁盘、不自动重新加载。
- 如果外部程序修改了文件：`Ctrl/Cmd+S` 会被拒绝并显示 `Not saved: the file changed on disk`；用户可以先把当前内容通过复制（注意 LF 规范化）备份或手动另存，再决定是否重启打开外部版本；应用不会悄悄覆盖。
- 没有“强制保存/覆盖”按钮，也没有冲突合并对话框。

---
## 16. 状态消息与故障排查

### 16.1 状态栏消息

| 消息 | 触发位置 | 含义 / 处理 |
|---|---|---|
| `Saved` | 状态栏 | 保存成功，恢复副本已丢弃 |
| `Not saved: the document has no path` | 状态栏 | 当前是无路径 Untitled；无法保存。请以带路径文件启动编辑 |
| `Not saved: the file was removed` | 状态栏 | 打开/上次保存后磁盘文件被删；应用拒绝重新创建覆盖，先确认文件去向 |
| `Not saved: the file changed on disk` | 状态栏 | 文件大小或 mtime 被外部程序改变；应用拒绝覆盖。备份你的修改后与外部版本协调 |
| `Save failed: <错误>` | 状态栏 | 临时文件/写/sync/rename 失败；原文件未动，内存编辑保留；检查磁盘/权限后重试 |
| `Copied` | 状态栏 | 渲染复制成功 |
| `Restored unsaved changes` | 状态栏 | 启动时成功从恢复副本载入未保存编辑（`.md` 尚未更改） |
| `Recovery unavailable: <错误>` | 状态栏 | 启动时无法创建/读取用户数据目录下的 `recovery/`；恢复功能停用，正常编辑保存仍可用 |
| `Recovery failed: <错误>` | 状态栏 | 运行后台写恢复副本失败；当前编辑不受影响，但崩溃可能丢未保存修改 |
| `not saved on exit: <错误>` | 进程日志（stderr/log），不是状态栏 | 正常退出时自动保存失败；恢复副本保留供下次启动 |
| 链接目标 URL | 状态栏（悬停时替换消息） | 鼠标所在链接的目标；移开后恢复原状态消息 |
| 无消息（空） | 状态栏 | 初始/无待显示消息 |

注意：早期的 `Opening …` 状态和 `Ctrl+Shift+R` 重载快捷键已按所有者要求移除，不存在这些功能。

### 16.2 常见场景排查

| 现象 | 可能原因 | 处理 / 说明 |
|---|---|---|
| 按保存没反应/显示无路径 | 以 `./paper` 无参数启动，文档是 Untitled | 用 `./paper 文件.md` 重新打开一个实际文件 |
| 保存被拒绝提示 changed on disk | 外部编辑器改了文件/改了 mtime | 应用不覆盖；复制备份当前修改后自行协调或用外部版本重启打开（无应用内冲突合并） |
| 误删/崩溃后修改不见 | 没等恢复副本写入（静默 1s/最长 5s）或恢复条件不匹配 | 重启同一路径检查是否出现 `Restored unsaved changes`；若外部文件也变了，副本不会恢复 |
| 图片只显示 alt 占位 | 文件不存在/路径相对错误/无文档路径/远程 URL/格式不支持（非 PNG/JPEG/GIF）或超出尺寸限制 | 检查相对文档目录的路径；不要用 http；把图片转成 PNG/JPEG/GIF；注意 `data:` 必须 base64 |
| 图片更新了却还显示旧图 | 请求驱动的重查：同尺寸同 mtime 需 2s 冷却后由新请求触发；或缓存命中未到窗口重绘 | 触发一次重绘/切换（如移动光标/缩放窗口/离开再回来）后等待；新会话重启最稳 |
| 表格看起来变回 Markdown 源码 | 主编辑器选区/光标与表格块重叠（非边界规则）或按 Esc 后选区边界、或直接编辑源码 | 点击单元格回到网格编辑；普通选区严格落入表格内部是源码回退路径 |
| 表格右键没有表格项 | 右键不在渲染表格上（或单元格已切换/表格无） | 在单元格上右键；悬停单元格或进入单元格编辑后右键 |
| 表格删除行/列按钮不可用 | 没有活动单元格、选中表头行、表体只剩一行、或只剩一列 | 先单击数据行单元格；表头不可删/至少保留一行一列 |
| Tab 没缩进列表 | 光标不在列表项行、或存在非空选区 | 清空选区并把光标放在列表项行（含 marker 的同一行） |
| 有序列表编号没自动重排 | 设计如此：编号是源文字 | 增删后按需要手动调整编号；Enter 续行会增加新编号 |
| 中文粗体/斜体不显示 | 字体缺少独立字面/主题字体限制（MyGo/系统字体） | 更换带 Regular/Bold/Italic 独立字面的字体；应用不提供字体设置 UI |
| 代码块没颜色 | 语言未知/空/写错别名/缩进代码/Mermaid/含填充制表符 | 用已知语言名（如 `go`、`rust`、`python`、`js`、`ts`、`json`）；未知语言仍有底色 |
| 引用换行第二行没有左边框 | MyGo beta.14 软换行限制 | 已知上游限制；未 fork MyGo |
| `<div>`/`<details>`/非表格行内 `<br>` 不渲染 | HTML 块和不可绘制标签保持源码 | 设计限制；表格单元格内规范 `<br>` 作为换行显示（非规范拼写仍源码）；其它只有简单行内标签、注释、实体、`<mark>`、简单 `<sup>/<sub>`、单行 `<img>` 块有处理 |
| 公式不渲染 | 表格单元格内/空块/未闭合/结尾无换行/非法 TeX/加载中/排版失败 | 看是否显示为源码；表格内永远源码；非法/失败回退源码；`\text{中文}` 用 Untie 恢复诊断 |
| 公式/图表揭示后点击没反应 | 揭示状态有 shield 保护，避免光标跳进隐藏结构 | 要移动光标请点源码区/用键盘；shield 只在揭示时覆盖图表/公式本体 |
| Mermaid 显示错误卡 | 语法错误/不支持类型/超时/过大/含 MyGo 不支持 SVG 元素 | 看卡片文案；语法/不支持类型点击图表揭示源码；其它类型直接露出源码；修正围栏内容 |
| Mermaid 最后一个围栏没渲染 | 关闭围栏是文件最后字节且无尾随换行 | 在文件末尾加一个换行（应用不会自动改源） |
| 找不到替换入口 | 平台快捷键不同 | Typora 键位 `Ctrl+H`（macOS `Cmd+H`）已接入；另有通用 `Ctrl/Cmd+Alt+F`；macOS 也可 `Option+Cmd+F` 或 `Cmd+Shift+H` |
| 查找结果包含看不到的标记 | 查找在源缓冲区文本上执行，隐藏标记也是缓冲区内容 | 这是预期行为；搜索会在定位时通过选择/揭示显示对应源码 |
| 找不到“打开文件/另存为/设置/主题” | 当前没有这些 UI | 文件通过启动参数打开；主题跟随 MyGo；无设置面板 |

---

## 17. 已知限制清单

> 这些限制是当前代码与决策的既定边界，不是文档遗漏。部分在对应章节已述，此处按类别汇总。

### 17.1 应用与文件

- 单进程单窗口单文档；无标签页、分屏、多窗口管理、最近文件、打开/另存为对话框、设置/偏好保存、主题切换界面、快捷键自定义。
- 无路径 Untitled 文档不能保存；正常退出会自动尝试保存有路径且修改过的文档，但没有“是否保存”确认框。
- 无应用内 Reload/刷新快捷键或按钮（`Document.Reload()` 仅存在 API，未被 UI 绑定）；外部修改冲突只能靠保存拒绝保护，没有强制覆盖/合并 UI。
- 应用级复制使用 LF 快照，CRLF/CR 文件的复制文本被规范化为 LF；保存则保持逐行原行尾。
- 不做 BOM/编码转换：文件按字节读取为 UTF-8 字符串；非 UTF-8 文件不保证正常显示（解析器对无效 UTF-8 有健壮性，但不转码）。

### 17.2 解析与性能

- 每次源变化完整重新解析（无状态增量解析，ADR 0016 推迟）；1 MB 文档解析约 86 MB 分配，大文档可能每次编辑停顿数十毫秒级。
- 仅在源版本不变时复用解析结果与派生缓存（选区/光标移动不重新解析）。
- 解析器为 MyGo 内置实现，本应用不是 CommonMark 一致性认证；模糊测试验证的是本应用不变量（区间、顺序、重叠、投影不变量），不是语法符合度。
- 代码高亮首次构建在 UI 线程同步执行；超大代码块可能瞬时卡顿。

### 17.3 预览与语法

- 揭示粒度为 span 级；没有行级/块级揭示模式选项（代码保留但未暴露）。
- 粗体/斜体/删除线/行内代码 15 种组合完整支持；没有自定义主题、颜色、字体设置；行内 face 使用 token 默认颜色（正文 `Palette.Text`，代码组合用代码色 + 等宽）。
- 下划线（`<u>/<ins>`）只支持简单纯文本 inner；与粗体/斜体/删除线/行内代码的组合受 MyGo 25 个 `TokenKind` 限制无法同时渲染（15 个组合槽 + 8 个代码高亮类别 + `TokenText` + 备用 `TokenInvalid` 已满），编辑器显示下划线时其它面丢失；非活动表格单元格由 RichText 可叠加，活动单元格受同一限制。
- Source Code Mode 清空全部投影、替换、块、行样式、行背景、文本背景与 token face，因此显示纯源码，不做 Markdown/代码语法着色，也不保留标题字号或引用条；切换不改源码，切换时先退出活动表格单元格并清空表格多单元格选区。源码模式下 `tableSelectionValid` 为 false，Cmd+C/X/V、Backspace/Delete、Paste Plain、InputCommand 与菜单/上下文菜单全部走源码编辑器；退出后不恢复旧选区，需要重新选择。
- 引用块的软换行左边框仅画在源行第一视觉行（MyGo `wrapIndent` 限制）；懒续行、列表内四空格字面 `>`、引用内分隔线、任务开头引用的续行无正确边框/对齐；引用文字弱化已实现。
- 列表项首块为围栏/表格时，整行替换优先可能吞掉 bullet/任务复选框；`- [ ]` 在行尾未完成（如无尾随空格）可能保持源码；任务名相同且状态相同时无障碍标签重复。
- 无序列表 bullet 渲染为 `• `，不保留原始字符外观（隐藏），但源字节不变；有序列表编号保持源文字且不自动重排。
- Setext 多行标题只能在最后一行行尾/下划线行尾打开新块；不支持在结构 marker 内部用 `Ctrl/Cmd+Enter` 拆分。
- 脚注、告警（`[!NOTE]`）、提及、议题引用等 MyGo Default 扩展没有专属预览/交互，按普通文本或源码呈现；没有 front matter 特殊解析（未开启 ExtFrontmatter）。
- 缩进代码块（4 空格）保持源码，没有围栏隐藏/等高亮/底色。
- 数学扩展 `ExtDollarMath` 作用于整个文档：某些单美元成对文本在 MyGo 货币启发式下可能被解释为公式；转义/代码 span 可避免。

### 17.4 HTML、实体、硬换行

- 没有通用 HTML 渲染器：`div`/`details`/`summary` 等 raw HTML 块保持源码，无居中/折叠；内联 `br`/`hr`/`input`/媒体/`svg`/`picture`/`object`/`script`/`style` 等保持源码并可能把 source-only 上下文延续到匹配关闭标签（可选结束标签行为不完美）。
- 行内普通标签只隐藏标签本身，不执行 HTML 属性/样式；`<a>` 等不产生可点击元素（链接仍靠 Markdown 链接点击/F12）。
- `<mark>` 只用固定黄色背景；`<sup>/<sub>` 仅简单纯文本配对生效，嵌套/实体/换行/不匹配的对按普通行内 HTML/源码处理，活动表格单元格里显示普通基线文本。
- 表格单元格内实体在非活动状态保持源码。
- 仅单个独占行的 raw HTML `<img>` 块被提升为图片；行内 HTML 图片/混合内容保持源码。

### 17.5 图片

- 仅独占一行段落的图片或单图片链接成为块图；混排行内、标题内、表格单元格内的图片保持源码。
- 格式仅 PNG/JPEG/GIF（首帧）；不支持 WebP/SVG/BMP 等；不联网，远程 URL 显示占位；`data:` 仅 base64。
- 源尺寸上限 16384 px/边、64 Mi 像素；解码最长边 4096 px；超限/坏图显示占位。
- 图片缓存是进程生命周期；文件变化依赖请求驱动的 stamp 检查（同尺寸同 mtime 需 2 秒冷却后的后续请求做 SHA-256 校验）；无文件系统 watcher，空闲窗口不轮询；`data:` 不重查。
- 带链接图片点击打开链接而不是揭示源码；无链接图片点击才进入源码编辑。
- 不提供图片粘贴/拖放保存、附件管理、相对路径自动重写、图片尺寸/对齐语法（Markdown 无宽度语法，界面固定居中/限宽）。
- 窗口很窄时图片按编辑器列宽适配（单元格编辑期间暂缓重排）；没有自定义缩放/查看器。

### 17.6 数学

- 表格单元格内公式保持源码。
- 内嵌 STIX Two Math 无 CJK 字形，`\text{中文}` 等走 Untie 可见恢复/诊断，不自动回退系统中文字体。
- 行内高公式只占一行高度不扩行盒；显示块无高度夹取/内部滚动；加载中行内公式保持源码可见；失败无错误卡片直接回退源码。
- 开放/空/闭合行在 EOF 无尾随换行的显示块保持源码；行内 `$$...$$` 解析为 display 标志的内联对象但仍按行内绘制。
- 缓存按条目数 128 限制（非字节），当前帧固定项可能让同屏很多公式暂时超界；关闭窗口取消 worker 但不 join；无跨启动缓存。
- 仅 TeX 方言（Untie 支持范围）；无公式源码映射/光标内定位编辑、无交互式选择子表达式、无公式编号/引用、无持久公式设置。

### 17.7 Mermaid

- 后端声明 33 种类型，自动化集成测试覆盖 12 种常见类型；其余取决于 Pele/MyGo SVG 支持，失败走卡片/源码回退。
- 不支持可点击图表节点/链接；点击图表只用于揭示源码或缩放平移交互。
- 闭合围栏位于文件末尾且无换行时整块保持源码（MyGo 无法隐藏未终止末行，应用不补换行）；空块保持源码。
- 不保证 Mermaid.js 像素级一致（Pele 目标 Mermaid 12.1.0）；MyGo 不支持的 SVG 特性整体视为失败，不部分绘制。
- 图表最大显示宽 640 或编辑器列宽，高最多视口 55%；没有内部滚动/导出 PNG/SVG 菜单（PNG 后端格式在接口中保留但未实现）；渲染立即异步刷新、无防抖。就绪图表编辑时只显示源码（Typora 风格）；加载/错误卡片保留卡片与下方源码。
- 缩放/平移/全屏状态按源码内容在会话内保存，不持久化；内联放大可暂时超过视口高度（随文档滚动，Fit 恢复）；全屏视口铺满舞台、支持指针锚定滚轮/捏合缩放、滚轮平移、双击切换与键盘操作；当前帧固定缓存条目可能超过 64 项/32 MiB 上限；关闭窗口不 join 渲染线程（可能等到渲染自身超时释放）。

### 17.8 表格

- 表格必须在源码中保持 GFM 语法；自定义列宽只是会话 UI 状态，不写入 Markdown。
- 列宽/滚动/拖拽手柄仅指针操作；没有键盘网格范围选择模式（Shift+方向键选择单元格）；多单元格选区支持 TSV 复制/剪切/粘贴与清空（Delete/Backspace），但没有整块删除行列或合并单元格。
- 行/列拖拽重排仅表体行与列，表头固定不可拖；活动表头单元格不显示拖拽/调整手柄；自定义列宽按表首行行号记录，行移动或列数改变后重置；拖拽不跨表。
- 表格块高由内容自动测量，默认网格视口最高 280 DIP（约 10 个单行行高）；每张表可在会话内用 `Expand table` 完全展开（取消垂直夹取，显示全部行，仍保留横向内部滚动）/`Collapse table` 收起，状态按表首行行号记录，首行行号改变或重启后重置；行最小高 28 DIP、多行/换行时自动增长。非活动与活动单元格都显示规范 `<br>` 换行与软换行；但 `<br/>`/`<BR>`/`<br />` 等其它拼写以及代码 span 内 `<br>` 仍按源文本显示，只有规范 `<br>`（代码 span 外）被解码；单元格内联 HTML 图片/数学公式仍保持源码。
- 单元格局部解析隔离：文档级原始 HTML/某些上下文不进入单元格；数学在单元格内不渲染；活动单元格内 `<sup>/<sub>` 不偏移；定义仅通过 `DefinitionsText` 注入。
- 工具栏始终显示，不提供隐藏；单元格内容含制表符时 TSV 剪贴板分隔存在歧义；粘贴/插入列扩展保留现有前缀、外管与可恢复的分隔行拼写。任务列表前缀表格受支持；失效选区会被丢弃并让命令落回文档编辑器；无 UI 上下文时复制/剪切/粘贴报告 `Copy failed: clipboard unavailable` / `Paste failed: clipboard unavailable` 且不改状态；空/仅换行剪贴板粘贴为 no-op 并保留选区。
- 行/列移动保持原始空格、管道、每行外框写法、分隔行 token、引用/列表/任务列表前缀与位置性行尾（ADR 0031）；只有短行必须新生成中间/前导单元格时，该行新增位置使用标准单空格填充，只在已有槽位间移动时 padding 不动（紧凑短行可逐字节往返）。`finalizeRawTableRow` 为紧凑/无外管/紧邻管道内容补齐必需外管或反斜杠安全空格，这类最小修复后反向移动保持结构与值但不保证字节还原。`InsertTableColumn` 现按 raw 槽位保留已有行/分隔行拼写（可恢复时）；`InsertTableRow`、`DeleteTableColumn`、`SetTableColumnAlign` 仍生成规范行/分隔行内容语法（保留前缀/外管与行尾）。
- Source Code Mode 下多单元格表格选区失效并被清空，复制/剪切/粘贴/删除/菜单都作用于可见源码编辑器；退出源码模式不会恢复旧选区。EOF 无尾换行时删除最后一个表体行或表尾表格会连同前一行完整 LF/CRLF/CR 行尾移除并保留前一行文本，不留孤立 CR/LF；表格位于文档首行时删除到 EOF。
- 主编辑器选区与表格重叠时回退为源码视图，可能与网格编辑状态切换；无独立的表格属性面板/合并单元格等扩展（GFM 本身无合并单元格）。

### 17.9 代码高亮、查找、大纲、无障碍与平台

- 代码高亮语言/颜色由 MyGo 决定；未知语言仅底色；未识别/含填充制表符/缩进代码保持普通等宽；无自定义语言/颜色。
- 查找/替换的正则方言、Unicode 大小写等细节以 MyGo 编辑器实现为准；查找作用于源缓冲区（隐藏标记也参与），不是渲染文本搜索。
- 大纲可见性/选择是会话级；行号作为键，结构性编辑可能使已选大纲项偏移；侧栏视觉缩进而非无障碍树层级（行带级别信息）；极窄窗口下状态栏文件名/行列可能被省略到不可见。
- 表情短代码仅在正文/单个空选区触发，名称表固定，最多 32 字节；代码内保持字面；表格单元格内不触发（由单元格编辑器输入）。
- 真实窗口人工验证矩阵（各平台 IME、系统剪贴板、真实 Ctrl/Cmd+click、辅助技术朗读、崩溃杀进程恢复、明暗主题视觉）仍需人工执行；CI 的无头 `ui.Tester` 不能替代真实桌面/无障碍验证。
- 本次交付环境为 Linux；macOS/Windows 的 UI 行为由同一 Go/MyGo 代码与平台键位表推导，未在本机真实窗口逐项验证。

---

## 18. 测试、验收与开发验证命令

### 18.1 本次会话实际执行的验证

2026-12-20 表格多行/自适应高度/TSV 多选剪贴板会话（ADR 0030），以下命令在仓库根目录 `/home/nikki/Documents/go/paper`、`main` 分支执行，实际输出摘要：

```sh
gofmt -l .                                                  # 无输出，退出码 0
env -u DISPLAY -u WAYLAND_DISPLAY go build ./...            # 退出码 0
env -u DISPLAY -u WAYLAND_DISPLAY go vet ./...              # 退出码 0
env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...    # 全部 11 个包 ok，退出码 0
env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./internal/editing ./internal/shell
                                                            # 两个包 ok，退出码 0
go mod tidy -diff                                           # 无差异，退出码 0
git diff --check                                            # 无输出，退出码 0
```

`go test -count=1 ./...` 实际输出（11 个测试包；无 DISPLAY 的无头 UI 测试）：

```text
ok  github.com/gelinpolin/paper                       0.017s
ok  github.com/gelinpolin/paper/internal/boundary     0.010s
ok  github.com/gelinpolin/paper/internal/document     0.017s
ok  github.com/gelinpolin/paper/internal/editing      0.039s
ok  github.com/gelinpolin/paper/internal/markdown     0.087s
ok  github.com/gelinpolin/paper/internal/markdowntest 0.019s
ok  github.com/gelinpolin/paper/internal/math         0.324s
ok  github.com/gelinpolin/paper/internal/mermaid      0.585s
ok  github.com/gelinpolin/paper/internal/projection   0.787s
ok  github.com/gelinpolin/paper/internal/recovery     0.587s
ok  github.com/gelinpolin/paper/internal/shell        2.772s
```

本次新增/更新的回归测试：

- `internal/shell/table_test.go`：`TestTableInactiveCellsRenderLineBreaksAndWrapCJK`（`<br><br>` 多行、CJK 软换行、代码 span 内 `<br>` 字面、源字节不变、点击激活）、`TestTableActiveCellGrowthLiveUpdatesBlock`（活动单元格换行/Shift+Enter 实时撑高行与块并下移后文）、`TestTableColumnResizeReflowsWrappedRows`（列宽拖拽触发换行重排）、`TestTableTallMultiLineRowsScroll`（多行行高下的 280 DIP 视口内部滚动与固定工具栏）、`TestTableMultiCellSelectionCopyPasteTSV`、`TestTableTSVPasteFillAndExtend`、`TestTableSelectionContextMenuCutCopyPaste`。
- `internal/shell/table_internal_test.go`：`TestCellSpansRenderLineBreaksAndInlineStyles`。
- `internal/shell/table_drag_internal_test.go`：`TestTableRowDragUsesRenderedRowHeights`。
- `internal/editing/table_test.go`：`TestPasteTableCellsPreservesUntouchedCellsAndSanitizes`、`TestPasteTableCellsEmptyCell`、`TestPasteTableCellsExtendsQuotedTable`、`TestPasteTableCellsRefusesInvalidTargets`。

无头视觉证据：`docs/images/table-multiline.png`（MyGo `ui.Tester` 900×700 渲染，展示 `<br><br>` 三行、空行、CJK 软换行、行内粗体/代码与下方段落位置）。

未执行（不能声称通过）：真实窗口/真实剪贴板手动复测、`PAPER_SCREENSHOT=1` 自动截图、GitHub Actions 远端运行、macOS/Windows 真机检查、物理 OS IME。

**行/列移动源码保真补充（ADR 0031，同日）**：`gofmt -l .`（无输出）、`go build ./...`、`go vet ./...`、`env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...`（11 包全部 ok：editing 0.034s、shell 2.179s）、`env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./internal/editing ./internal/shell`（editing 1.096s、shell 11.749s，均 ok）、`go mod tidy -diff` 与 `git diff --check` 干净。新增测试：`internal/editing/table_move_test.go` 的 `TestMoveTableColumnPreservesSourceSpacing`（填充 CJK、分隔行破折号/空格、混合外框管道、宽空单元格、转义管道、引用/列表/有序列表/嵌套前缀、制表符、CRLF/CR/EOF 无换行、短行、表外多余单元格及往返逐字节一致）、`TestMoveTableColumnShortRowExtension`、`TestMoveTableRowPreservesSpacingAndLineEndings`；`internal/shell/table_test.go` 的 `TestTableColumnMovePreservesPaddedSpacing` 与 `internal/shell/table_drag_internal_test.go` 的 `TestTableColumnDragPreservesPaddedSpacing`。

### 18.2 常用开发验证命令

```sh
# 纯包快速测试（无需显示环境）
go test -count=1 ./internal/markdown ./internal/projection ./internal/editing ./internal/document ./internal/recovery ./internal/boundary ./internal/math ./internal/mermaid

# 无头 UI shell 测试（Linux 用 env -u DISPLAY）
env -u DISPLAY go test -count=1 ./internal/shell

# 竞态检测（重点包）
go test -race -count=1 ./internal/shell ./internal/markdown ./internal/projection ./internal/editing ./internal/document ./internal/math ./internal/mermaid ./internal/recovery

# 截图/视觉证据（按需开启；会改变测试产物）
PAPER_SCREENSHOT=1 go test -count=1 ./internal/shell -run TestMathScreenshot -v

# 构建
go build -o paper . && ./paper all-features.md
```

测试辅助（`docs/TESTING.md`）：CI 在 `.github/workflows/ci.yml` 中于 Ubuntu/macOS/Windows 跑纯包、gofmt/build/vet，Linux 跑竞态；另有无头 UI job 跑 shell/mermaid/math/boundary 无头套件。工作流未在本次会话于 GitHub 上实际运行。

### 18.3 测试包覆盖地图（证据索引）

| 包 | 代表测试/验证内容 |
|---|---|
| `internal/markdown` | 解析 span 精度（分隔符包含）、行/字节范围、ATX/Setext、引用/列表/任务、围栏与语言、表格、图片/Alt、HTML/注释/实体/硬换行、数学节点/定界/货币启发式、定义/大纲/锚点、CRLF/CR/无末尾换行/CJK/emoji/无效 UTF-8、语料与模糊种子（`fuzz_test.go`、`fuzz_regression_test.go`、`corpus_test.go`） |
| `internal/projection` | `Build` 纯函数/确定性、三种揭示模式比较、span 揭示、替换排序与不重叠、描述符过滤、引用条/任务框/表格/图片/图表/公式/脚本、空引用/嵌套、模糊与恢复、大文档不变量 |
| `internal/editing` | `ToggleEmphasis`、`IndentItem`、`SplitBlock`（段落/标题/列表/引用/围栏/拒绝结构）、`RenderedText` 复制过滤/TSV、`InsertEmojiForInput`、表格增删改/移动/清空/对齐/单元格转义与 TSV 范围粘贴（`table_test.go`、`table_move_test.go` 等；移动保留空白/管道/行尾，ADR 0031）、`commands.go` 的 SetHeading/AdjustHeading/ToggleQuote/ToggleList/ToggleFence/ToggleWrap/ToggleCode/ToggleLink/InsertImage/ToggleUnderline/SelectWord/DeleteWord/ClearInlineFormat/InsertTable/InsertHardBreak |
| `internal/document` | 新建/打开/保存、行尾逐字节保留（LF/CRLF/CR/无末尾）、原子保存、外部修改/删除拒绝、`Reload`、快照版本缓存 |
| `internal/recovery` | Store 原子写/权限、Key/Stamp/Matches、Keeper 写入/清除/竞态、Restore 匹配/拒绝、故障注入（坏副本/写失败）、生命周期 |
| `internal/math` | 真实 Untie 集成、行内/显示、Unicode/CJK、非法公式诊断、MaxWidth 折行/对齐、Engine 边界、Key 区分请求 |
| `internal/mermaid` | 12 类图族渲染、CJK 流图度量、主题/字体注入、畸形源码/不支持类型错误码、资源限制、超时恢复、并发/重复渲染、Close、bundle 摘要 |
| `internal/shell` | 无头 `ui.Tester` 集成：Live Preview 揭示与编辑、IME 语义相关输入、复制过滤、emoji、查找/替换/撤销、大纲/锚点/无障碍、代码高亮与缓存、HTML/实体/硬换行/`<sup>/<sub>`/`<u>/<ins>` 下划线、图片加载/缓存/重验证/异步、数学加载/缓存/揭示/回退/表格源码、Mermaid 交互/全屏/缩放/错误/缓存/主题、表格全部交互/拖拽/滚动/选区/撤销、Typora 对齐快捷键（格式/段落/编辑/视图/硬换行/源码模式）/焦点/保存 flush、截图测试 |
| `internal/boundary` | 导入边界守护：ui/style/editor.View 只允许 shell；goja 只允许 mermaid；Untie 只允许 math；markdown/projection 等不引入 UI |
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
| 保存/重开后的源码保真如何测试？ | `document` 的逐字节保存/加载测试覆盖 LF/CRLF/CR/混合/无末尾/CJK/emoji/组合字符；表格/编辑操作的源拼写往返测试；`all-features.md` 语料不变量测试 |

### 18.5 人工验证矩阵（仍需真实窗口）

按 `docs/TESTING.md` 的 Manual UI matrix 执行；重点尚未自动化/需真实桌面的项目：

1. 真实 IME：正文、表格活动单元格、Mermaid 揭示块内 CJK IME 组合；
2. 真实系统剪贴板（含表格粘贴换行、系统菜单 Copy/Cut/Paste）；
3. 真实 OS Ctrl/Cmd+单击打开浏览器/邮件客户端；
4. 屏幕阅读器：大纲层级、任务框/图片/图表/公式/查找栏/状态栏按钮名称与状态；
5. 强杀进程恢复：未保存编辑恢复、`.md` 未被改变、保存拒绝时副本保留；
6. 明暗主题切换与窗口缩放/极窄窗口：文本、引用、代码高亮、Mermaid、数学、表格、图片；
7. Linux/macOS/Windows 各自的键盘修饰键与菜单行为。

---

## 19. 附录：包地图、常量、ADR 索引与文档可信度

### 19.1 源码文件与关键符号

| 路径 | 关键内容 |
|---|---|
| `main.go` | `open(args)`、`startRecovery`、`finish`、窗口创建（900×700）、退出保存/恢复协作者 |
| `internal/document/document.go` | `Document`、`New/Open/Path/Buffer/Version/Src/SrcVersion/Bytes/Ending/Modified/Replace/CanSave/Reload/Save` |
| `internal/markdown/markdown.go` | `Kind` 枚举（含 `Strikethrough`/`Underline`）、`Node/Doc`、`Parse`、`LineOf/LineStart/LineEnd/LineTextEnd`、`LinkAt/LinkRangeAt`、`DefinitionsText`、`Outline`（`outline.go`）、`AnchorLine`、表格/引用/列表/任务/代码/HTML/图片/数学节点构建；`html.go` 配对 `<sup>/<sub>` 与 `<u>/<ins>` |
| `internal/projection/projection.go` | `Mode`、`Selection`、各类描述符、`Result`、`Build`、`revealed/lineRevealed/linesRevealed`、`resolveRuns`、`filterDescriptors`、`diagramBlock/mathBlock/quoteBars` |
| `internal/editing/emphasis.go` | `ToggleEmphasis` |
| `internal/editing/list.go` | `IndentItem` |
| `internal/editing/split.go` | `SplitBlock` 及围栏/Setext/容器前缀处理 |
| `internal/editing/copy.go` | `RenderedText`、`renderedFill`、`tableText` |
| `internal/editing/emoji.go` | `EmojiShortcode`、`InsertEmojiForInput`、短代码表 |
| `internal/editing/commands.go` | `SetHeading`、`AdjustHeading`、`ToggleQuote`、`ToggleList`、`ToggleFence`、`ToggleWrap`、`ToggleCode`、`ToggleLink`、`InsertImage`、`ToggleUnderline`、`SelectWord`、`DeleteWord`、`ClearInlineFormat`、`InsertTable`、`InsertHardBreak`、`applyEdits` |
| `internal/editing/table.go` | `SanitizeCellText`、`Insert/Delete/MoveTableRow/Column`、`SetTableColumnAlign`、`ClearTableCells`、`TableRowStyle` |
| `internal/shell/shell.go` | `App` 状态、`New/Mount/Apply/ensureParsed/handleShortcutKey/applyInlineEdit/applyBlockEdit/全部 Toggle*/SetHeading/AdjustHeading/Insert*/Select*/Delete*/Clear*/Indent/Outdent/JumpToSelection/PastePlain/ToggleSourceMode/Save/openLink/ToggleOutline/drawTaskBox/toggleTask/scriptReplacement/tokenKind/editorTheme/faces` |
| `internal/shell/input.go` | `onInput`、`inCodeRange`、`hover/highlight/refreshTextBackgrounds`、`clickLink`、`copySelection`、`indentList` |
| `internal/shell/table.go` | `tableCursor/tableSelection`、表格网格/工具栏绘制、`beginCell/activateCursor/endCell/flushCell`、`cellInput`、`tableOp/tableMenu`、拖拽/滚动/多选/清空 |
| `internal/shell/images.go` | `imageLoader`、`imageTarget`、`decodeDataURL`、`imageFit/imageFitTo`、`imageBlock`、缓存/重验证 |
| `internal/shell/mermaid.go` | `diagramLoader`、`diagramFitTo/diagramFitFull`、`diagramMotion`、`diagramBlock/drawDiagram/diagramViewport/diagramControls`、全屏、错误文案、主题映射 |
| `internal/shell/math.go` | `mathLoader`、`mathView`、`mathInlineReplacement`、`mathBlockFor`、`drawMathResult`、`mathLabel`、缓存/关闭 |
| `internal/shell/highlight.go` | `codeTokenCache`、`tokenizeCodeBlock`、`codeBlockKey`、`codeTokenKind`（代码语法 token 类别归并） |
| `internal/shell/outline_test.go` 等 | 交互与截图测试，见 `docs/TESTING.md` |
| `internal/math/math.go` | `Version`、`Mode/Align/PaintRole/Engine/Request/Result`、`Key`、内嵌字体、Untie 适配 |
| `internal/mermaid/engine.go`、`mermaid.go`、`theme.go` | `Engine/Render/Request/Result/Limits/Theme`、Pele bundle、goja runtime、SVG 提取、错误码映射、主题变量 |
| `internal/recovery/recovery.go` | `Store/Key/Entry/Stamp/Matches/Restore/Keeper` |

### 19.2 关键常量速查

| 领域 | 常量值 | 来源 |
|---|---|---|
| 窗口默认尺寸 | 900×700 | `main.go` |
| 大纲 | 宽 220；级别缩进步长 12；基础内边距 8 | `shell.go` |
| 正文字号 | 主编辑器、表格单元格、行内公式默认 16 DIP；`<sup>/<sub>` 0.72× 基准字号 | `shell.go` / `table.go` |
| 标题字号 | H1–H6 = 32/28/24/21/18/16 DIP；字重 700 | `shell.go` |
| 引用条 | 边框宽 4 DIP；替换宽 19 DIP（15 内边距）；引用文本 `TokenComment` 变弱 | `shell.go` / `projection.go` |
| 任务框 | 复选框 14×14；占位 20 DIP；标签 `Done`/`Not done` | `shell.go` |
| 脚本 `<sup>/<sub>` | 字号 ×0.72（以正文 16 DIP 为基准）；上标基线 +0.30×字号；下标 −0.18×字号 | `shell.go` / `table.go` |
| 代码 token 缓存 | 64 项 / 32 MiB；key 语言+行前缀+内容 SHA-256 | `highlight.go` |
| 图片 | 最大显示宽 640 DIP；占位高 96；上下内边距 8；解码最长边 4096；源上限 16384/边、64 Mi 像素；重查冷却 2 秒；支持 PNG/JPEG/GIF | `images.go` |
| Mermaid | 最大显示宽 640；高 ≤ 视口 55%；占位高 96；错误卡 64；缓存 64 项/32 MiB；缩放 0.5–4，步进 1.25，双击切换 2×，键盘平移步长 40；内联放大增高、宽超列宽才横向裁切；全屏视口铺满舞台；按缩放尺寸重新栅格化 SVG，单边 4096 设备像素封顶；源码 ≤ 100 KiB、边 ≤ 5000、SVG ≤ 4 MiB、≤ 16M 像素、超时 2s | `mermaid.go` / `engine.go` |
| 数学 | 缓存 128 项；占位块高 72；显示内边距 10；显示字号 20；行内字号 16；支持 `$$…$$`/`\[…\]` 与 `$…$`/`\(…\)`；字体 STIX Two Math | `math.go` / `math.go` (shell) |
| 表格 | 行最小高 28（随多行内容增长）；初始工具栏估算 38；默认网格视口最大高 280（可按表完全展开）；槽宽 18；默认最小列宽 88；最大拖拽列宽 1200；行拖拽按实际渲染行边界映射 | `table.go` |
| 恢复 | tick 200ms；静默 1s；最长 5s；目录 0700、文件 0600；key=sha256(abs path)[:8] hex | `recovery.go` |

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

### 19.4 ADR 索引

全部 31 篇 ADR 位于 `docs/decisions/0001…0031`，主题摘要见第 3.14 节。新增/修改架构决策应写新 ADR 并在此文档同步；本手册不改变任何已接受 ADR。

### 19.5 文档可信度与已知过期内容

- **权威顺序**：源码 + 测试 > `docs/decisions/` ADR > `docs/PROJECT_STATE.md` / `docs/ROADMAP.md` / `docs/TESTING.md` > 根目录演示/历史文档。
- `all-features.md` 已在 2026-12-20 更新为当前实现的特性演示与回归语料：用 `./paper all-features.md` 打开，覆盖标题、段落/硬换行、行内样式、列表/任务/引用、分隔线、代码高亮、Mermaid（12 类常见图）、表格、真实图片（`docs/images/`）、链接、HTML、实体、数学公式与编辑自检。它与 `docs/TESTING.md` 的人工矩阵配合使用。历史 ADR 中仍保留的旧语料片段（例如 GPUI 链接示例）只反映当时的讨论，不代表当前实现。
- `docs/TESTING.md` 的 Manual UI matrix 已按当前实现更正：打开文件通过启动参数 `./paper 文件.md`（没有 `Ctrl/Cmd+O`），`Ctrl/Cmd+C` 是渲染复制、`Ctrl/Cmd+Shift+C` 是源码复制（LF 快照）。
- `docs/TESTING.md`、`docs/PROJECT_STATE.md` 中的基准数字带有机型条件，不是跨机器性能承诺。
- 本手册由 architect 角色基于当前本地 `main` 源码、测试与文档整理；任何后续源码行为变化都应同步更新本手册对应章节。

---

*文档版本：2026-12-21 · 对应本地 `main`（完整内联格式、Typora 快捷键对齐、Source Code Mode 与表格批次最终修复之后）· 维护角色：Architect*