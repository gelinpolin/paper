---
title: "Markdown 特性演示 / 回归自检"
author: Paper
---

# Markdown 特性演示 / 回归自检

这份文档同时是**使用说明**和**渲染链路自检表**，对应当前本地 `main` 的 Source-First
Live Preview 实现（MyGo Native UI）。

> **怎么用**：在仓库根目录执行 `./paper all-features.md`（或 `go run . all-features.md`），也可以用 File > Open…、Open Recent 或文件树打开；
> 多个 `.md/.markdown` 文件可在同一窗口内分别打开为文档标签；无参数启动恢复上次会话的文件型标签（CLI 参数优先），编辑中的 Untitled 草稿可由 `internal/recovery` 在崩溃后恢复（≤1 MiB）。配套图片在 `docs/images/` 下，本文用**相对文档目录**的路径引用，顺便验证图片解析。
> 保存使用 `Ctrl/Cmd+S` / File > Save（无后台自动保存；关闭/退出对未保存修改弹保存/放弃/取消提示）；File > Save As… 可另存；`Ctrl/Cmd+P` Quick Open 过滤打开的标签与工作区文件；`Ctrl+Tab`/`Ctrl+Shift+Tab` 切换文档；`Ctrl/Cmd+Shift+T` 重开最近关闭的文件型标签；File > Export to HTML… 导出独立 HTML，File > Export to PDF… 导出 A4 PDF（均无快捷键）。
>
> 交互提示：本文的 Live Preview 没有独立的“渲染模式/编辑模式”切换；`Ctrl/Cmd+/` 可切换 Typora 的
> Source Code Mode（显示纯源码并临时清空投影，不改源）。点任意一段 → 光标落进去；
> 只有光标/选区触及的语法结构才会就地露出 Markdown 标记（span 级揭示），其余结构保持 Live Preview 样式。
>
> 操作细节见 `docs/USER_MANUAL.md`；本文件按“源码长什么样 / 应看到什么 / 限制”组织。

---

## 1. 标题

ATX 标题，六级：

# 一级标题 H1
## 二级标题 H2
### 三级标题 H3
#### 四级标题 H4
##### 五级标题 H5
###### 六级标题 H6

Setext 标题（下面的 `===` / `---` 是下划线行）：

一级 Setext
===

二级 Setext
---

**该看到**：标题行字重 700，默认字号依次为 32 / 28 / 24 / 21 / 18 / 16 DIP（按正文字号比例 2.0/1.75/1.5/1.3125/1.125/1.0 缩放，Settings 可将正文 10–32 DIP 实时放大/缩小）。
Setext H1/H2 与对应 ATX 标题视觉一致。
`#` 前缀、闭合 `#` 与 Setext 下划线平时隐藏；光标/选区进入标题结构时显示源码。
大纲（状态栏最左侧 `Sidebar` 图标按钮控制侧栏，侧栏内 `Outline`/`Files` 标签；`Ctrl+Shift+1`（macOS `Cmd+Ctrl+1`）或 `Ctrl/Cmd+Shift+L` 切到 Outline）按标题文本派生条目，字号与官方 Markdown 语法无关。

---

## 2. 段落与换行

这是一段普通正文。它会软换行成多行，但**仍然是一段**——普通换行不等于分段。

这一行的结尾我打了两个空格  
这一行紧跟上一行，渲染时另起一行（硬换行：两个及以上行尾空格）。

这一行的结尾我使用了反斜杠\
同样产生硬换行（反斜杠硬换行）。

段落之间用一个空行分隔；多个空行仍然只是分段，不会产生额外可见内容。

**该看到**：两处硬换行都在同一段内另起一行。行尾空格/反斜杠平时隐藏，光标停在该行时显示标记；
换行字节本身始终保留在源码中。

---

## 3. 行内样式

**加粗** · *斜体* · ***粗斜体*** · `行内代码` · ~~删除线~~ · **~~加粗删除线~~** · *~~斜体删除线~~* · ~~***三重组合***~~ · <u>下划线</u> · <ins>插入下划线</ins>

普通文字里的**加粗中文**、*斜体中文*、***粗斜体中文***、~~删除线中文~~、~~**粗体删除线**~~、<u>下划线中文</u> 与 `行内代码中文`。

组合起来：**加粗里有 `代码` 和 *斜体* 以及中文**；~~删除线里有 `代码`~~；*斜体里有 `代码`*；**~~粗体删除线里有 `代码`~~**。

转义字符：`\*不是斜体\*`、`\# 不是标题`、`1\. 不是有序列表`、`` 双反引号里的 ` 反引号 `` 。

**该看到**：粗体、斜体、粗斜体、删除线、加粗删除线、斜体删除线、三重组合和行内代码全部生效；分隔符平时隐藏，光标进入对应 span 时显示源码。

- 删除线使用 MyGo token 的删除线样式（ADR 0005 修订）：`~~x~~` / `~x~` 标记平时隐藏，文字带删除线，光标进入对应 span 时显示源码；表格内单元格同样渲染。
- 粗体、斜体、删除线和行内代码可以任意组合叠加（15 种组合，如 `***x***`、`~~**x**~~`、`**~~x~~**`、`~~*x*~~`、`~~***x***~~`、`**`+代码、`~~`+代码、`**~~`+代码），通过组合 token kind 与主题 flag 同时绘制多种 face；行内代码不再原子，组合时保持等宽与代码色并叠加对应粗体/斜体/删除线。
- 下划线通过行内 HTML `<u>…</u>` / `<ins>…</ins>` 支持（标签作为标记隐藏，内层纯文本渲染下划线；光标进入 span 时显示标签），`Ctrl/Cmd+U` 切换。当前只接受简单纯文本 inner（嵌套 Markdown 回退普通行内 HTML）；下划线与粗体/斜体/删除线/行内代码同时存在时，受 MyGo 25 个 TokenKind 限制编辑器只显示下划线（源码仍完整；表格非活动单元格可叠加显示）。
- 行内格式切换命令对齐 Typora：`Ctrl/Cmd+B` 粗体、`Ctrl/Cmd+I` 斜体、`Ctrl/Cmd+U` 下划线、``Ctrl/Cmd+Shift+` `` 行内代码、`Alt+Shift+5`（macOS ``Ctrl+Shift+` ``）删除线、`Ctrl/Cmd+K` 链接、`Ctrl/Cmd+Shift+I`（macOS `Cmd+Ctrl+I`）图片、`Ctrl/Cmd+\` 清除格式；空光标插入成对标记并停在中间，活动单元格内作用于单元格小编辑器，全部一步撤销。主编辑器与活动单元格右键菜单仍有 `Strikethrough` 项。
- 段落与视图快捷键同样对齐 Typora（标题 `Ctrl/Cmd+1…6`、段落 `Ctrl/Cmd+0`、提升/降低 `Ctrl/Cmd+=/-`、引用/列表/围栏/数学块/表格、Source Code Mode `Ctrl/Cmd+/`、选择/删除词、选择行/作用域、缩进/反缩进、粘贴纯文本、文档硬换行 `Shift+Enter`）；另有 Quick Open `Ctrl/Cmd+P`、文档切换 `Ctrl+Tab`/`Ctrl+Shift+Tab`、重开已关闭标签 `Ctrl/Cmd+Shift+T`、文件树 `Ctrl/Cmd+Shift+E`、大纲 `Ctrl/Cmd+Shift+L`、缩放 `Ctrl/Cmd+Shift+=/-/0`、全屏 `F11`（macOS `Ctrl+Cmd+F`）与 File 菜单的 New/Open/Quick Open/Reopen Closed Tab/Save As/Close/Settings…（`Ctrl/Cmd+,`）/Quit；完整表见 `docs/USER_MANUAL.md` 14.3 节。
- 支持中英文、CJK 与 emoji 混排；所有偏移按 UTF-8 字节计算。

---

## 4. 列表

### 无序列表

- 第一项
- 第二项
- 第三项

- 较长的项目写在一行里很长很长很长很长很长很长很长很长很长很长很长很长很长很长，用来验证软换行与项目符号的对齐关系。

  列表项内的续段

### 有序列表

1. 第一步
2. 第二步
3. 第三步

### 任务列表

- [ ] 未完成的任务
- [x] 已完成的任务
- [ ] 第三条没做完
1. [ ] 有序任务保留编号，只替换复选框

### 嵌套

- 外层 A
  - 内层 A1
  - 内层 A2
    - 内内层
- 外层 B

1. 有序外层
   1. 有序内层 1
   2. 有序内层 2

**该看到**：任务列表左边是真正的 14×14 原生复选框（占 20 DIP 宽）；点击整块 20 DIP 区域可切换
`[ ]` ↔ `[x]`（`[X]` 也按已勾选显示），并把修改写回源码，作为一步撤销。
嵌套列表逐层缩进；`1.` / `2.` / `3.` 的编号保留为源文字，增删项不会自动重排编号。

- 在列表项行按 `Enter`（光标无选区）：自动续出下一项；无序/引用前缀照抄，有序编号自动 +1，
  任务项重置为 `[ ]`；在空列表项上再按 `Enter` 结束列表。
- 光标单独位于列表项行时：`Tab` 在行首加 2 个空格缩进，`Shift+Tab` 删除行首最多 2 个空格反缩进。

---

## 5. 引用

> 一级引用。左侧是连续竖边框（4 DIP 边框 + 15 DIP 内边距，替换宽 19 DIP）。
>
> 引用里可以有多个段落 —— 中间只有 `>` 的行就是引用内分段。

>> 两级嵌套引用

> 引用里可以嵌套其它块：
>
> - 无序列表
> - 第二项
>
> ```go
> // 引用里的代码块
> x := 1
> ```

> 引用里的任务项：
> - [ ] 引用中的待办

**该看到**：每级引用一条左边框，嵌套引用两条；引用内普通文字使用弱化样式（代码块/围栏除外）。
光标/选区进入引用块时，`>` 前缀恢复为可编辑源码（引用块级揭示）。

限制：软换行的引用行，左边框只画在源码行的第一视觉行（MyGo beta.14 `wrapIndent` 不读取替换宽度）；
懒续行、列表项四空格后的字面 `>` 与引用内分隔线没有边框。

---

## 6. 分隔线

下面三条分隔线分别使用 `*`、`-`、`_`（中间可用空格/制表符）：

***

---

___

**该看到**：三条长度一致的 17 DIP 水平细线。它们源码不同但投影结果相同；
光标位于该行时显示原始字符。整行替换优先于同一行上的列表/任务/引用 marker。

---

## 7. 代码

### 行内

调用 `markdown.Parse(src)` 得到字节范围，`projection.Build(doc, selections, mode)` 计算隐藏区间。
变量名像 `x`、`y`、`i` 这样的短标识符在行内代码里保持等宽；分隔符在光标进入时显示。

### 围栏代码块（带语言）

围栏支持 `` ``` `` 与 `~~~`，语言取 info string 第一个词。已知语言由 MyGo `ui/syntax`
分词并着 token 颜色（注释、字符串、数字、关键字、类型、函数名、HTML 标签/属性等）；
未知语言、空语言、`mermaid` 围栏与含填充制表符的块保持普通等宽（仍有 `Palette.Surface` 背景）。
代码内容行使用等宽字体，开/闭围栏平时隐藏，光标进入代码块时显示源码。

```go
package main

import "fmt"

// 块拆分、投影与字节偏移：中文注释用于验证等宽字体对齐。
func main() {
    var count int = 42
    message := "你好，Paper"
    for i := 0; i < 3; i++ {
        fmt.Println(message, i, count)
    }
}
```

```python
def split_blocks(text: str) -> list[str]:
    """按空行切分顶层块。"""
    blocks = []
    for chunk in text.split("\n\n"):
        if chunk.strip():
            blocks.append(chunk)
    return blocks
```

```javascript
// JS：模板字符串、箭头函数、可选链
const pick = (o) => o?.blocks?.at(-1)?.source ?? '';
console.log(`块数：${pick(doc)}`);
```

```bash
# shell：构建与运行测试
go build ./...
go test ./internal/markdown -run TestCorpusAllFeatures
```

```sql
SELECT kind, count(*) AS n
FROM nodes
WHERE range_start < range_end
GROUP BY kind
ORDER BY n DESC;
```

```json
{ "kind": "Heading", "level": 2, "range": { "start": 0, "end": 12 } }
```

没有语言标记的围栏（保持普通等宽 + 底色）：

```
plain fence, no language
  缩进也保留
```

用 `~~~` 的等价围栏：

~~~text
tilde fence works too
~~~

**围栏代码块交互**：

- 光标进入代码块（包括围栏行）时显示精确源码，着色保持；离开后重新隐藏围栏。
- `Ctrl/Cmd+Enter` 在内容行中间拆分：先闭合旧围栏，再用相同围栏字符/长度和 info string 重开新围栏，一步撤销。
- 在开/闭围栏行或最后内容行行尾按 `Ctrl/Cmd+Enter`：在整块后打开一个空段落（未闭合围栏会先补闭围栏）。
- 代码块内 `Enter` 只是普通换行，不触发列表/引用续行；也不解析行内 Markdown 或 emoji 短代码。
- 首次遇到新代码块时在 UI 线程同步分词；相同内容/前缀/语言命中 64 项 / 32 MiB LRU 缓存后复用。

### 缩进代码块（四个空格）

    这是缩进代码块。
    缩进代码块没有 CodeBlock 节点，保持普通 Markdown 源码。

**该看到**：以上四空格缩进内容保持源码文本，不隐藏围栏、不切换等宽行样式、不应用语法高亮或代码背景。

### Mermaid 图表

```mermaid
flowchart TD
  A[开始] --> B{判断}
  B -->|是| C[结束]
  B -->|否| D[重试]
  D --> B
  subgraph 子系统
    D --> E[日志]
  end
```

```mermaid
sequenceDiagram
  participant 客户端
  participant 服务端
  客户端->>服务端: 请求
  activate 服务端
  服务端-->>客户端: 响应
  deactivate 服务端
  loop 重试
    客户端->>服务端: 再试一次
  end
  Note over 客户端,服务端: 注意这条备注
```

```mermaid
classDiagram
  class 动物 {
    +String 名字
    +叫()
  }
  class 猫 {
    +抓老鼠()
  }
  动物 <|-- 猫
```

```mermaid
erDiagram
  用户 ||--o{ 订单 : 下单
  订单 ||--|{ 商品 : 包含
```

```mermaid
stateDiagram-v2
  [*] --> 待机
  待机 --> 运行 : 启动
  运行 --> 待机 : 停止
  运行 --> [*] : 关闭
```

```mermaid
pie title 宠物
  "狗" : 386
  "猫" : 85
```

```mermaid
gantt
  title 项目排期
  dateFormat YYYY-MM-DD
  section 第一阶段
  需求 :a1, 2026-01-01, 10d
  设计 :a2, after a1, 7d
```

```mermaid
mindmap
  root((编辑器))
    渲染
      Markdown
      Mermaid
    编辑
      Enter 续标记
      撤销栈
```

```mermaid
timeline
  title 版本演进
  0.1 : 块模型
  0.5 : 撤销栈
  0.9 : 原生公式与图表
```

```mermaid
gitGraph
  commit id: "initial"
  branch develop
  checkout develop
  commit id: "feature"
  checkout main
  merge develop
```

```mermaid
journey
  title 一天
  section 工作
    写文档: 5: 我
    运行测试: 4: 我
```

```mermaid
quadrantChart
  title 范围与把握
  x-axis Low Reach --> High Reach
  y-axis Low Engagement --> High Engagement
  quadrant-1 继续推进
  quadrant-2 需要推广
  quadrant-3 重新评估
  quadrant-4 可以改进
  Campaign A: [0.3, 0.6]
  Campaign B: [0.45, 0.23]
```

**该看到**：以上 `mermaid` 围栏都渲染为原生 SVG 图表（不是代码块）。后端是 Pele 1.13.0
在嵌入式 goja 中渲染，由 MyGo 原生解析 SVG 并绘制；不启动浏览器/外部进程，不访问网络或 DOM。
当前后端声明 33 种图表类型，仓库自动化集成测试覆盖其中 12 种常见类型（正是上面列出的这些）。

- 平时整个围栏块（开围栏到闭围栏）隐藏，图表显示在块上方；标签含类型名（如 `Mermaid flowchart diagram`）。
- 光标/选区进入围栏内任意行：就绪图表的预览块隐藏，原始围栏源码在图表的位置就地显示（与 Typora 一致）；
  离开后重新隐藏源码并恢复图表预览。加载/错误卡片仍保留卡片，并在卡片下方显示可编辑源码。
- 未揭示时点击一次图表：光标落到块起始并就地揭示源码；再次离开块区域后恢复图表。
- 右上角覆盖控件：`−`、当前百分比、`+`、`Fit`（重置为适配尺寸，辅助标签 `Reset … zoom`）、`⤢` 全屏；
  缩放范围 50%–400%，步进 1.25 倍。百分比以“适配尺寸”为 100%。
- 内联放大时块高度随缩放增高（图表不会被固定高度裁切）；宽度最多扩展到编辑器列宽，超出部分可左右拖动平移。
  `Ctrl/Cmd+滚轮` 按指针位置缩放悬停图表；普通滚轮仍滚动文档；双指捏合也可缩放。
- 全屏对话框为左右分栏：左侧 `Mermaid source` 可编辑完整围栏源码（含开闭围栏/列表引用容器前缀），直接写入文档源缓冲区并共享撤销/重做与 IME；
  右侧实时预览走现有异步加载器（专用槽位合并排队请求，拒绝过期结果；从完整文档解析并选取完整行落在可见窗口内的闭合非空 Mermaid 块，保留列表/引用上下文）；加载新源码时保留上一张有效预览并在标题栏显示 `Rendering…`，
  无有效预览时显示加载卡，语法/渲染失败用稳定错误卡替换旧预览（不泄漏 goja/Pele 原文），围栏改名/删除/未闭合/空块显示
  `Mermaid preview unavailable — keep one complete fenced mermaid block`；修正/恢复后重新显示。
- 打开全屏聚焦左栏源码编辑器：在其中输入 `+`/`-`/`0`/`=` 与方向键只编辑/移动源码，不触发缩放/平移（源码 OnInput 不吞掉字符键，macOS/Windows 平台文本输入不被抑制）；单击右侧预览（聚焦带名称的 RoleImage）
  后由预览视口自己的 OnKey 处理 `+`/Shift+=、`-`/`0` 缩放/适配、方向键平移；`Ctrl/Cmd+A` 只选中可见围栏源码，所有选区夹在可见边界内（隐藏尾行前最大光标 `end-1`），
  Copy/Cut/DeleteLine/DeleteToLineStart/DeleteToLineEnd/MoveLines/JoinLines/按词删除等边缘键位不会复制/删除隐藏文本，隐藏边缘 Backspace/Delete 为无操作，点击空白处不泄漏光标；
  可见窗口被删空但前后仍有隐藏行时（隐藏尾行、EOF 隐藏前缀/单换行前缀及 CRLF/混合行尾），除文字输入/IME、粘贴、撤销/重做、导航/选择与 Esc/关闭外的编辑键、InputCommand（`copy`/`cut`/`delete` 等）与左栏上下文菜单 Cut/Copy 都被拦截；左栏上下文菜单替换 MyGo 默认菜单，只提供经守卫的 Cut/Copy/Paste/Select All；输入/粘贴/撤销恢复可见窗口与预览；
  `Esc`/Close 关闭并恢复正文焦点；仅打开/关闭/缩放/平移/Fit 等查看操作不改源码/正文光标选区/撤销历史，关闭保留编辑与共享撤销历史。
- 左栏可访问 `Value` 只报告当前可见窗口源码（随编辑/撤销/重做更新）并报告多行状态与窗口内选区（`SelStart`/`SelEnd` 为相对 Value 的 rune 偏移，含 CJK/反向选区）；不报告 `LineBoxes`，MyGo `TextInputClient.TextForRange` 仍读完整共享缓冲区（上游限制）。
- 右栏图片视口铺满右侧预览舞台：`Fit` 只按右栏舞台重新适配（窗口缩放后仍能完整显示），放大后可拖动、
  普通滚轮上下平移（Shift+滚轮左右平移）、`Ctrl/Cmd+滚轮` 或捏合缩放、双击在适配与 2× 间切换；这些交互都不修改 Markdown 源。
- 图表最大显示宽 640 DIP 或编辑器列宽，高最多为编辑器视口 55%；重渲染前保持上一高度，页面不跳。
- 限制：空 Mermaid 块保持源码；闭合围栏位于文件末尾且无尾随换行时整块保持源码——解析器虽识别闭合 `CodeBlock`，但 MyGo beta.14 的 `replacedLines` 无法隐藏未终止的最后一行，投影因此回退源码（ADR 0018 修正案）；在文件末尾补一个换行即可预览，应用不会自动改源。全屏左栏同样受未终止末行限制：最后一行内容由单行替换隐藏，底部可能留下一个空白行（隐藏字节不显示/不被默认键位的 Copy/Cut/行命令编辑，选区夹在可见窗口 `end-1` 内）；可见窗口为空且前后仍有隐藏行时所有非插入编辑/剪贴板/行命令、InputCommand 与上下文菜单 Cut/Copy 被拦截（输入/粘贴/撤销恢复窗口与预览）；全屏左栏只支持通过该编辑窗口进行的源码修改，直接 `State.Run` 或自定义绑定绕过 OnInput 边缘守卫不属于支持路径；左栏上下文菜单只提供经守卫的 Cut/Copy/Paste/Select All；左栏可访问 `Value` 仅报告可见窗口但不提供 `LineBoxes`，MyGo `TextForRange` 仍读全缓冲区（上游限制）。不支持可点击节点；不做 Mermaid.js 像素级一致保证；错误卡片不会显示 goja/Pele 原始内部异常。

---
## 8. 表格

| 模块| 职责 | 关键约束 |
| :--- | :---: | ---: |
| `markdown`| 把 MyGo 解析结果转成字节区间节点 | 不导出 MyGo 类型 |
| `projection`| 纯函数计算隐藏、替换与描述符 | 从不改写源 |
| `internal/shell`| 唯一导入 MyGo UI 的包<br><br>两行 | 负责挂载与交互 |

对齐方式：第一列默认左对齐，第二列居中（`:---:`），第三列右对齐（`---:`）；
表头行加粗并带 `Palette.Surface` 底色，单元格之间有边框。

单元格里的转义竖线：`a \| b` 显示为 `a | b` 而不是分列；
非活动单元格内支持行内样式：`**粗体**`、`*斜体*`、`~~删除线~~` 及其组合（`~~**粗体和删除线**~~`）、`` `行内代码` ``、实体与简单 `<sup>/<sub>`；
链接写法在单元格里以文本/代码形式展示（当前示例不放置可点击链接节点）。

**多行与自动换行**：单元格支持多行显示。规范 `<br>`（代码 span 外）在非活动与活动单元格里都显示为换行，
连续两个 `<br><br>` 形成空行；内容长度超过列宽时自动软换行。行高按该行最高单元格计算，
表格块高度随内容自动测量（短表按内容、超过约 10 行视口高度 280 DIP 后网格内部滚动），
文末段落跟随表格底部移动；源字节始终保留原来的 `<br>` 拼写。
其它 `<br/>`/`<BR>`/`<br />` 拼写与代码 span 内的 `<br>` 保持源码文本。

**编辑方式**：单击单元格就在原位编辑该格，整张表保持网格而不会整体变成源码。
未选中的单元格继续用行内渲染样式显示（多行与换行后仍保留）；活动单元格是内嵌小编辑器，同样按 span 揭示源码。

- `Tab` / `Shift+Tab` 切换单元格；在最后一格按 `Tab` 在表尾追加一行。
- `Enter` 跳到同列下一行；已在最后一行时在下方追加一行并进入新行同列。
- `Shift+Enter` 在单元格内插入本地换行，写回源时成为 `<br>`；`|` 写回时转义为 `\|`。
- `Ctrl/Cmd+Enter` 在当前行下方插入一行；`Ctrl/Cmd+Shift+Backspace` 删除当前数据行（表头不可删，至少保留一行）。
- `Esc` 结束单元格编辑并把焦点还给主编辑器；`Ctrl/Cmd+B/I/U`、行内代码/删除线/链接/清除格式快捷键作用于活动单元格（块级快捷键在单元格激活时忽略）。
- `Ctrl/Cmd+Z` / `Ctrl/Cmd+Shift+Z` 使用主缓冲区统一撤销/重做，并把活动单元格从源重建。
- 表格工具栏（始终显示）：`+ Row` / `+ Column` / `Delete row` / `Delete column`。
- 单元格右键菜单：`Cut` / `Copy` / `Paste` / `Select All` 加表格菜单（上/下插行、左/右插列、删除行/列/表格、`Move` 行列、`Alignment` 对齐）。
- 拖拽：数据行左侧装订槽的手柄移动行；表头左侧手柄移动列；表头右边缘手柄拖拽调列宽（88–1200 DIP，只改派生布局，不改源）。
- 移动保真：行移动保留整行原文与位置性行尾（LF/CRLF/CR/混合、EOF 无尾换行）；列移动只在每个位置的原始槽内交换去首尾空白后的内容，保留左右空格/制表符、空单元格填充、每行各自外框管道、分隔行破折号/对齐拼写与引用/列表前缀，移回原位可逐字节恢复（ADR 0031）。
- 滚动：网格总高度超过 280 DIP 时内部垂直滚动（多行行高按实际高度累计，工具栏固定）；列太宽时用水平滚轮或 `Shift+滚轮` 横向滚动，边界处交还文档滚动。
- 多单元格选区：`Shift+单击` 或按下拖动选择矩形区域；在活动单元格按 `Esc` 也会留下单格网格选区。存在有效网格选区时：方向键移动焦点、`Shift+方向键` 扩展矩形、`Tab/Shift+Tab` 在当前行有界移列（不换行）、`Home/End` 首末列（Shift 扩展）、`Ctrl/Cmd+A` 仅选整表、`Enter` 打开焦点单元格、`Esc` 清除并把焦点还给编辑器、`Delete/Backspace` 清空选中单元格（一步撤销）；`Ctrl/Cmd+C/X/V` 继续走 TSV 复制/剪切/粘贴。主编辑器选区移动、源版本改变、进入 Source Code Mode 或出现活动单元格都会使网格选区失效并回落文档路径；选区开始/移动时状态栏显示 `Table selection: arrows move, Shift+arrows extend, Enter edit, Esc clear`。
- 选区剪贴板（超出 Typora 的表格能力）：`Ctrl/Cmd+C` 或右键 `Copy` 把矩形选区复制为 TSV（每行制表符分隔、行间换行，单元格用源拼写）；`Ctrl/Cmd+X`/`Cut` 复制并清空（一步撤销）；`Ctrl/Cmd+V` 或右键 `Paste` 从选区左上角粘贴：单个值填满整个选区，较大 TSV 网格逐格写入，超出时自动追加所需列与行，未涉及单元格源码保持原样，整次粘贴一步撤销。
- 主编辑器选区与表格块重叠时回退为原始 Markdown 表格源码，可直接编辑；普通点击边界不会把表格变成源码。
- 自定义列宽仅当前会话有效，按表格首行行号记录；行号移动或列数变化时重置。

**该看到**：表头有底色、列对齐生效、`<br>` 显示为真正的多行且长内容在列宽内换行、行高与表格块高度自动增长、
编辑格时 Markdown 竖线不会出现在网格中；离开单元格后粗体/斜体/行内代码等行内样式仍保留；
多选复制粘贴保持 TSV 与源拼写；整个操作过程中落盘的 Markdown 仍是普通 GFM 表格。

---

## 9. 图片

以下路径都相对**本文档所在目录**（仓库根目录）解析；示例图片位于 `docs/images/`（最后一张 `no-such-file.png` 故意不存在，用于验证占位）。
只有独占一个单行段落、且内容只有一张图片（或被一个链接包住的图片）才会成为块级图片；
平时整行隐藏并居中显示图片，光标位于该行时显示 Markdown 源码。

![块级图片示例：内核图片渲染](docs/images/k2-image.png)

带标题的图片（鼠标悬停显示标题 tooltip）：

![带标题的图片](docs/images/m1a-faces.png "悬停显示图片标题")

带链接的图片（点击图片打开外链，不移动光标/不揭示源码）：

[![带链接的图片](docs/images/m2b-table.png)](https://example.com)

另一张单行块级图片（居中、按比例缩放、最大宽 640 DIP 或编辑器列宽）：

![居中显示的第二张图片](docs/images/markdown-kernel-k1.png)

内嵌图片（`data:` URL，仅支持 base64；不依赖外部文件）：

![内嵌图片](data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==)

找不到的图片（文件不存在时显示带 alt 的占位卡片，不崩溃、不阻塞其它内容）：

![这张图不存在](docs/images/no-such-file.png)

单行原始 HTML `<img>` 块（支持 `src` / `alt` / `title`、`width`/`height` 属性、内联 `style` 宽高/百分比/`max-width` 以及 `align` 左/中/右；不支持的属性忽略）：

<img src="docs/images/code-syntax-highlighting.png" width="200" alt="指定宽度的 HTML 图片">

**该看到**：四张本地 Markdown 块图、一张 HTML `<img>` 块图和一张 `data:` 内嵌图正常显示并保持宽高比；第二张带标题 tooltip；第三张点击打开外链；
缺失图片显示占位；HTML `<img>` 块按 `width=200` 缩放显示（高度按原比例适配，默认居中）；
就绪块级图片在**图片自身右上角**显示紧凑 `⤢` 查看器按钮（随左/中/右对齐移动；仅指针点击或 AT press 激活，无专用快捷键；Tab/Enter 仍作用于编辑器；显示尺寸任一边 <20 DIP 的极小图片隐藏按钮；点击图片本身仍揭示源码/打开链接，点击按钮打开图片查看器）。

**插入、粘贴与拖放**：`Ctrl/Cmd+Shift+I`（macOS `Cmd+Ctrl+I`）打开原生图片选择器（PNG/JPEG/GIF/WebP/SVG，单选），文档目录内的图片就地相对引用，目录外复制到 `<文档目录>/assets/` 并追加唯一后缀；插入 `![词干](相对路径)`，一步撤销。`Ctrl/Cmd+V` 粘贴剪贴板 PNG（同时有 PNG 与文本时优先 PNG，导入 `assets/pasted image.png`，alt 为 `pasted image`）；活动表格单元格仍走单元格粘贴，表格网格选区仍走 TSV 粘贴，不会触发图片粘贴。把 PNG/JPEG/GIF/WebP/SVG 拖到窗口会按当前选区插入（多图合为一步撤销），拖入 `.md/.markdown` 会打开/聚焦文档；缺失/目录/不支持类型报状态。绑定工作台的 Untitled 文档在插入/粘贴/拖放前先走 Save As 流程（取消或保存失败不改源、不打开选择器；无宿主仍报 save-first 提示）；多图批次部分失败会回滚本批新复制的 `assets/` 文件，原地引用和用户已有文件不受影响；回滚错误会追加在原始 `Insert image failed` 状态之后；撤销/重做保留已复制文件（保证 redo 可用）。

限制：支持本地 PNG / JPEG（按 EXIF 方向）/ GIF（首帧）/ WebP 与 SVG；不访问网络，远程 URL 显示占位；
源图单边超过 16384 px 或超过 64 Mi 像素会被拒绝，解码最长边限制 4096 px；导入上限 32 MiB（SVG 4 MiB）；
SVG 由 MyGo 原生解析并绘制，导入与加载仅接受 UTF-8，拒绝 script/foreignObject/事件属性/尾随内容与第二个根；URL/样式检查仅作用于 `<style>` 文本、`style`、`href`/`src` 与绘制/引用属性（fill/stroke/clip-path/mask/filter/marker*/cursor 等），拒绝外部 URL、@import、javascript:/vbscript:/expression( 与非片段 `url(...)`；普通文本 `url(foo)` 与 `id="data:x"` 可正常渲染；嵌套 `data:image/svg+xml` 递归校验（深度 4、共享 4 MiB），MyGo 报告不支持的特性（如 filter/pattern/外部 image）回退 alt；
与文字混排的行内图片、标题/列表/引用/强调/链接内图片以及单行 raw HTML `<img>` 渲染为受单行高度限制的内联图片对象（远程/缺失/不安全/不支持显示 alt 占位）；
非活动表格单元格渲染 Markdown/引用式/链接包裹/独立 HTML 图片，活动单元格保持源码；独立 raw HTML 块 `<img>` 支持尺寸/对齐，右对齐且后接单个顶层段落时左文右图浮动。文件刷新为请求驱动（默认 2 秒冷却）。
就绪块级与右浮动块图片在图片自身右上角提供紧凑 `⤢` 查看器按钮（随左/中/右对齐移动；仅指针点击或 AT press 激活，无专用快捷键，Tab/Enter 仍作用于编辑器；显示尺寸任一边 <20 DIP 的极小图片隐藏按钮；图片中心点击仍揭示源码/打开链接），打开原生图片查看器：放大/缩小（0.5–4×）、Fit/重置、拖拽平移、Ctrl/Cmd+滚轮与捏合缩放、双击 2×/适配、聚焦视口后 +/−/0/方向键，Esc/Close/背景关闭并恢复正文焦点；查看器打开时窗口缩放且处于 Fit 会自动重新测量并适配；查看操作不修改源码、选区或撤销历史。
没有远程下载、图片缩放/裁剪/字幕 UI、按落点拖放定位、资源管理或自动孤儿清理（仅多图部分失败回滚本批新复制文件，回滚错误追加到状态）；查看器不覆盖行内/表格/HTML 块内图片；PDF 导出嵌入 WebP（栅格图统一受 16384 px/边与 64M 像素上限约束，超限回退 alt），SVG 回退 alt；导入后 Save As 只影响后续插入。

---

## 10. 链接

行内链接：[CommonMark 规范](https://spec.commonmark.org/)。

带标题的链接：[MyGo Native UI](https://github.com/egoist/mygo "Go 原生 UI 框架")。

原始 HTML 锚点与链接：<a href="#11-html-与基础-css">跳到 HTML 与基础 CSS</a>，以及 <a href="https://example.com/html?x=1&amp;y=2">HTML 外部链接</a>。

引用式链接（引用定义在下面）：[MyGo 仓库][mygo]。

自动链接：<https://github.com/egoist/mygo> 和 <someone@example.com>。

裸 URL（GFM 自动链接）：https://example.com/a/b?c=d&e=f

[mygo]: https://github.com/egoist/mygo "MyGo 的 GitHub 仓库"

**该看到**：链接文字平时显示，方括号/目标/标题/引用定义行隐藏；光标进入链接 span 时显示完整源码。
鼠标悬停时状态栏显示目标地址；按住 `Ctrl/Cmd` 悬停会高亮链接范围。
`Ctrl/Cmd+单击` 或 `F12` 打开链接：`http` / `https` / `mailto` 交给系统；
以 `#` 开头的锚点链接滚动到对应标题（源码写法示例：`[跳到标题](#1-标题)`）；
原始 HTML `<a href>` 同样可悬停/打开（`href` 属性实体解码；`#标题` 跳到对应标题，http/https/mailto 交给系统）；无 `href`、未闭合、源码保留标签（如 SVG 内）和相对文件路径不产生链接。引用定义行平时隐藏，但解析器仍用它解析引用链接与块（含表格单元格）中的引用。

---

## 11. HTML 与基础 CSS

行内 HTML 标签：<kbd>Ctrl</kbd> + <kbd>Alt</kbd> + <kbd>B</kbd>、<abbr title="HyperText Markup Language">HTML</abbr>、<sup>上标</sup>、<sub>下标</sub>、<mark>高亮</mark>。

带样式的行内 HTML（光标不在 span 内时按 CSS 渲染，光标进入后显示源码）：
这是 <span style="color: #d33; font-weight: bold;">红色粗体</span>，以及 <span class="html-chip">类名样式</span>。

<style>
.html-note {
    background-color: #f5f5f5;
    padding: 12px;
    border-radius: 8px;
}
.html-note strong {
    color: #d33;
}
.html-chip {
    color: #06c;
    background-color: #eef;
    padding: 0 4px;
    border-radius: 4px;
}
.html-flex {
    display: flex;
    flex-direction: row;
    justify-content: space-between;
    align-items: center;
    gap: 12px;
    border: 1px solid #ccc;
    padding: 8px;
}
</style>

块级 HTML（`.html-note` 使用上面的 `<style>` 规则）：

<div class="html-note">
  <strong>Important</strong>
  <p>Notice content.</p>
</div>

内联 style 的块与 flex 布局：

<div style="padding: 12px; background-color: #f5f5f5; border-radius: 8px;">
  <div style="color: #333;">父级颜色继承，<strong style="color: red;">子级覆盖为红色粗体</strong>。</div>
</div>

<div class="html-flex">
  <span>左侧</span>
  <span style="color: #06c;">右侧</span>
</div>

`<pre>` 保留重复空格和换行：

<pre>
  a   b
    c
</pre>

<details>
<summary>details 块按原生块渲染（不支持交互折叠）</summary>
details 内容也会作为原生块显示。
</details>

<!-- 这是一段块 HTML 注释，光标不在其中时整块隐藏；光标进入块内时显示源码。 -->

**该看到**：

- 普通行内标签（`kbd`、`abbr`、`sup`、`sub`、`mark` 等）标签本身隐藏，只显示内部文字；光标触及标签/内容时显示源码。
- `<mark>` 用固定黄色背景 `rgba(255,214,0,0.35)` 高亮，行内 `<mark>` 仍不解析 `color`/`style` 属性。
- 简单成对 `<sup>/<sub>`（内部只有纯文本）缩小到 0.72× 并作基线偏移（上标 +0.30×字号，下标 −0.18×字号）；
  嵌套、实体、多行或不匹配的对回退为普通行内 HTML/源码行为。
- 带 `style` 或命中 `<style>` 规则的成对行内 HTML 元素，在光标不在 span 内时按计算后的 CSS 渲染为原生行内对象
  （颜色、字号/字重/斜体/装饰、行内背景/内边距/圆角等）；光标进入 span 后恢复普通行内 HTML/源码行为。
- `<style>` 规则只参与样式计算，不渲染为正文；支持标签、类、ID、复合、后代、子代、相邻兄弟 `+`、通用兄弟 `~` 和逗号列表，以及属性选择器 `[attr]`、`[attr=value]`、`~=`、`|=`、`^=`、`$=`、`*=`（可选 `i`）、结构伪类 `:first-child`/`:last-child`/`:only-child`/`:nth-child(an+b)` 与受限 `:not(simple-selector)`。
- 级联顺序：普通样式表规则（特异性/顺序） < 普通内联声明 < `!important` 样式表规则 < `!important` 内联声明；属性选择器和结构伪类按类特异性计数，`:not()` 计入参数特异性；常见文本属性继承，`font-family` 只取首个字体族并继承（未知字体回退主题字体），行内样式根元素的边框（实线/虚线）与圆角按测量宽度绘制。
- 仍不支持 `:hover` 等状态伪类、伪元素、媒体查询、外部 CSS、完整 grid/flex、行内 width/height/flex 或自动换行、嵌套行内边框以及属性选择器 `s` 标志；不支持的规则被忽略且不使其它声明失效。
- 块级 HTML（`div` / `p` / `details` / `pre` 等）在光标不在块内时按原生块渲染并应用 CSS
  （背景、padding、margin、border、border-radius、width/height、flex 布局等）；
  光标进入块内时只显示源码，不显示原生块（与围栏代码块一致）；`<style>` 块隐藏，光标进入时显示源码。
- `<pre>` 保留重复空格和换行。
- `<script>` 不执行；`javascript:` URL、事件处理器、`expression()`、`url()`、`@import` 被忽略；
  不加载外部 CSS；`<details>` 不实现交互折叠，`align="center"` 等 HTML 布局属性不作为 CSS 使用。
- `br`、`hr`、`input`、`audio`、`video`、`svg`、`picture`、`object`、`script`、`style` 等行内标签仍属于“保持源码”集合，
  并会让其后子树的标签保持源码直到匹配的关闭标签（可选结束标签可能延长上下文）。`<img>` 是例外：非 source-only 容器内 `src` 非空且单行的完整 `<img ...>` 走行内图片路径（见第 9 节）；空 `src`、跨行或 source-only 容器内仍保持源码。
- 块 HTML 注释整块隐藏；上面示例是本节唯一的块注释。行内注释同样隐藏（写法如 `<!-- 行内注释 -->`）。
- 单独一行的完整 `<img ...>` 原始 HTML 块也是特例：会作为块级图片渲染，支持 `width`/`height`/`align`/`style` 尺寸与对齐属性（见第 9 节）。

---

## 12. 特殊字符与转义

需要反斜杠转义的字符：

```
\* # + - . ! [ ] ( ) { } | < > & _
```

反引号本身：`` 用双反引号包住 ` 反引号 ``

转义的行内码：`\*` 放在行内代码里原样显示。

实体：&amp; → & · &lt; → < · &gt; → > · &copy; → © · &hellip; → …

Emoji 与多语言/稀有字符：😀 🎉 🚀 ❤️ 👍🏽 👨‍👩‍👧‍👦 🇨🇳 ✅ → 𝕏 ⤢ Ⱥ 龘 䶮 ไทย 한국어 العربية हिन्दी ქართული Հայերեն עברית ቀጠ

**该看到**：以上字符在编辑器中不出现缺字形方块；PDF 导出时 emoji 以单色矢量字形显示（ZWJ/家庭/国旗/肤色序列按组件字形呈现，不做 GSUB 整形或双向重排），𝕏 ⤢ Ⱥ 龘 䶮 与各语言文字均可输出，未内嵌字体覆盖的字符（如大部分 CJK 扩展 B 区）才显示 `?`。

**该看到**：上面无语言围栏里的符号全部原样显示（不会变成 Markdown 语法）；
双反引号里能正常显示单个反引号；实体平时显示解码后的字符，光标触及时显示 `&amp;` 等源码拼写。
转义的 `\&amp;` 与解码为换行的实体保持源码拼写。

---
## 13. 长文本与边界情况

这是一段很长的中文，用来验证**软换行、点击落点定位与选区**在多行场景下是否准确。
编辑器始终显示 Markdown 源码经过投影后的 Live Preview：看起来是排版文本，但缓冲区里仍是普通 Markdown。
长段落必须能正确折行，点击时落点应落在你点的字附近，而不是被夹到行尾。

English mixed with 中文 and some verylongunbreakablewordthatcantwrapatall plus 数字 1234567890.
这里也混了 `行内代码` 和 **加粗**（链接写法在本段仅以代码形式示意：`[链接](#13-长文本与边界情况)`）。

段落末尾紧跟没有空行的下一行 —— 这两行属于**同一个块**：
第一行
第二行

**该看到**：第一段按编辑器宽度软换行；混合中英文与超长单词不崩溃；
同一块的软换行不会产生新段落；点击各行都映射到正确的源字节偏移。

---

## 14. 编辑链路与交互自检

这一节不是新的 Markdown 语法，而是逐条验证当前实现的编辑体验：

1. 点上面任意一段：整段**不会**变成源码；未触及的粗体/斜体/行内代码仍保持样式显示。
2. 只有光标或选区触及的行内元素才露出 `**` / `*` / `` ` `` / 链接目标等标记。
3. 点击定位应落在所点位置附近；隐藏标记跨越时按一个对象字符移动，空替换不占光标步数。
4. 改动文字后把光标移出该结构（或点击其它段落）：标记重新隐藏；文本改动立即生效。
   除 `Ctrl/Cmd+/` 的 Source Code Mode（纯源码，不改源）外没有独立“渲染态/编辑态”模式；`Esc` 只用于关闭查找栏、取消选区或退出活动表格单元格。
5. 在段落/引用/列表项/ATX 标题/Setext 标题/围栏代码块内容中间按 `Ctrl/Cmd+Enter`：
   块被拆成两半并尽量保持原类型（引用/列表/标题前缀重复、有序编号 +1、围栏关闭后用相同 info string 重开）。
6. 在围栏代码块的开/闭围栏行或最后内容行行尾按 `Ctrl/Cmd+Enter`：在整块之后打开新空段落
   （未闭合围栏会先补上闭围栏）；在结构 marker 内或隐藏块上拆分会被拒绝而不损坏源码。
7. 在列表项末尾按 `Enter`：续出下一项（无序/引用前缀照抄、有序编号 +1、任务框重置为 `[ ]`、
   缩进与引用层保留）；在空列表项上再按 `Enter` 结束列表；在引用内按 `Enter` 延续引用前缀；
   代码块内按 `Enter` 只是普通换行。
8. 光标单独位于列表项行时：`Tab` 增加 2 个空格缩进，`Shift+Tab` 移除行首最多 2 个空格；
   段落里 `Tab` 走编辑器默认行为，不改写列表结构。
9. Typora 对齐行内快捷键：`Ctrl/Cmd+B`/`I`/`U` 切换粗体/斜体/下划线（`<u>…</u>`）、``Ctrl/Cmd+Shift+` `` 行内代码、`Alt+Shift+5`（macOS ``Ctrl+Shift+` ``）删除线、`Ctrl/Cmd+K` 链接、`Ctrl/Cmd+Shift+I`（macOS `Cmd+Ctrl+I`）图片、`Ctrl/Cmd+\` 清除格式；选区两侧插入或移除对应标记，空光标插入成对标记并停在中间；
   在活动表格单元格内只修改该单元格，不会误改主编辑器隐藏选区。`Shift+Enter` 在文档中插入 `\`+换行硬换行（代码/数学/源码模式与活动单元格保持普通换行/`<br>`）。
10. emoji 短代码：在正文（非代码）输入 `:name:` 的结束冒号时，若名称已知且为单个空光标，
    会就地替换为 emoji。撤销需要两步：第一次恢复 `:name:` 文本，第二次移除刚才输入的文本；
    未知名称、代码 span/围栏内或带选区时不转换。
11. 复制：`Ctrl/Cmd+C` 复制渲染文本（仅去掉选区完整包含的结构的标记；表格整表为 TSV；
    Mermaid 保留完整围栏源）；`Ctrl/Cmd+Shift+C` 复制选区源文本（使用 LF 快照；
    CRLF/CR 文件的复制换行会规范化为 LF）。应用内复制成功后状态栏显示 `Copied`。
12. 查找替换：`Ctrl/Cmd+F` 查找，`Ctrl+H`（macOS `Cmd+H`）替换，另有 `Ctrl/Cmd+Alt+F`（以及 MyGo 平台默认的 macOS `Option+Cmd+F`/`Cmd+Shift+H`）；查询框 `Enter`/`Shift+Enter` 跳匹配，
    `Alt+Enter` 选中全部匹配；替换框 `Enter` 替换一个、`Ctrl/Cmd+Enter` 全部替换（一步撤销）；`Esc` 关闭。
13. 标签式侧栏（Outline / Files）：状态栏最左侧只有一个带底色/边框/悬停/选中态的 `Sidebar` 按钮（区别于普通状态文本；显示时强调色），文件名显示在最右端；侧栏顶部用 MyGo `ui.Tabs` 分出 `Outline` 与 `Files` 标签（`RoleTabList`/`RoleTab`/`RoleTabPanel`，点击或方向键/Home/End 切换）。点 `Sidebar` 显示/隐藏整个侧栏并记住当前标签；`Ctrl/Cmd+Shift+L`（另 `Ctrl+Shift+1` / macOS `Cmd+Ctrl+1`）与 `Ctrl/Cmd+Shift+E` 分别显示/切换 Outline 与 Files 标签（已显示该标签时隐藏侧栏）；View 菜单另有无快捷键的 Toggle Sidebar。Files 的 Open Folder…/New File…/New Folder…/Rename…/Move to…/Delete…/Refresh 全部位于顶层 `Workspace` 菜单，侧栏内不再有操作按钮。点大纲标题只滚动视口并高亮该行，不改光标/选区/源码；隐藏侧栏或切到 Files 标签时清空大纲选中行并（隐藏时）把焦点还给编辑器。`settings.json` 持久化 `sidebarVisible` 与 `sidebarTab`（`outline`/`files`；旧 `outlineVisible`/`fileTreeVisible` 读取迁移，同时为 true 时 files 优先并清除），所选大纲行仍是会话级。文件树另有行/背景右键与菜单键上下文菜单（Open、New File…、New Folder…、Rename…、Move to…、Delete…、Copy Path、Reveal in File Manager、Refresh、Open Folder…，不可用项带说明禁用）、树内拖动文件/文件夹到文件夹/根行以及 Move to… 提示（唯一名称防覆盖、路径/符号链接/自身后代守卫）、Delete 确认后移入系统回收站；视图挂载且配置工作区时以 150–500 ms 防抖自动刷新树并保留展开/选中/当前高亮（忽略隐藏/.git/node_modules/非 Markdown，失败可手动 Refresh），外部 OS 拖放行为不变；`fontSize`（10–32 DIP）与 `theme`（`system`/`light`/`dark`，旧文件默认 `system`）随视图偏好持久化，`File > Settings…`（`Ctrl/Cmd+,`）打开原生模态设置对话框（外观、正文字号、缩放、侧栏、工作区/会话摘要）。
14. 任务复选框、图片、Mermaid、数学公式：点击任务框切换源码 `[ ]`↔`[x]`；
    点击未链接图片行可进入源码编辑；点击 Mermaid 图表一次揭示其围栏源码；
    光标进入数学公式块时公式保持可见且下方显示 TeX 源码。
15. 保存与文档生命周期：`Ctrl/Cmd+S` 或 File > Save 写回逐行原行尾、不补末尾换行、不规范化 Markdown；没有后台自动保存，暂停编辑或窗口失焦不会写盘。单窗口文档标签工作台（ADR 0042/0044）：关闭已编辑标签或退出应用时逐个标签弹出原生保存/放弃/取消提示；Untitled 选择保存时弹原生 Save As 对话框；取消会中止关闭/退出并保留所有标签，最后一个标签关闭即关闭窗口。File 菜单提供 New/Open/Open Recent/Quick Open…/Save/Save As…/Revert/Export to HTML…/Export to PDF…/Close Tab/Reopen Closed Tab/Quit（任何平台都没有 Duplicate/Rename/Move To 文档角色）；Save As 与文件树文件重命名强制 `.md/.markdown`（无扩展名补 `.md`，其它扩展名拒绝），Save As 拒绝已被另一标签打开的路径。标签后的 ` •` 表示未保存修改；外部修改/删除/只读通过状态栏通知与保存提示处理（见 `docs/USER_MANUAL.md` 第 15 节）。崩溃/强杀后 `internal/recovery` 恢复副本在下次启动重新打开文件型标签（原文件戳需匹配、内容与磁盘不同）与已编辑的 Untitled 草稿（恢复为已编辑 `Untitled`/`Untitled N`；空/未修改不写；非法 UTF-8/NUL/超 1 MiB 不存，且草稿变为不可存储时在下一次 keeper tick（≤200 ms）移除旧副本以防恢复过期内容）；保存/另存/放弃/关闭/Revert 清除或迁移副本。无参数启动还会恢复 `settings.json` 中仍存在的文件型标签会话（顺序/活动标签；CLI 参数优先）；Untitled 不进入会话也不能重开。
16. 表格完整交互（单击编辑、Tab/Enter、加删行列、拖拽排序/调宽、内部滚动、多选清空、
    撤销与外部变更回退）见第 8 节；数学公式见第 16 节；Mermaid 见第 7 节。
17. 段落/格式快捷键：`Ctrl/Cmd+1…6`/`0` 设置标题/段落，`Ctrl/Cmd+=`/`-` 提升/降低标题级别，`Ctrl+Shift+Q`（macOS `Cmd+Alt+Q`）引用，`Ctrl+Shift+[`/`]`（macOS `Cmd+Alt+O/U`）列表，`Ctrl+Shift+K`/`M`（macOS `Cmd+Alt+C`/`B`）代码围栏/数学块，`Ctrl+T`（macOS `Cmd+Alt+T`）插入表格；`Ctrl/Cmd+/` 切换 Source Code Mode。
18. Mermaid 全屏左右分栏：点击 `⤢` 后左侧完整围栏源码聚焦、右侧实时预览；左栏输入 `+`/`-`/`0`/`=`/方向键只编辑源码（macOS/Windows 真实键盘不得吞字符键），单击预览后查看器快捷键生效；`Ctrl/Cmd+A` 只选中可见围栏源；编辑/删除/恢复围栏、多行编辑、CJK IME、撤销/重做与关闭保留修改均不破坏围栏外字节与 CRLF/混合行尾/缺失末尾换行；隐藏尾行边缘的 Copy/Cut/DeleteLine/DeleteToLineStart-End/MoveLines/JoinLines/按词删除、多光标选择与点击空白处均不碰隐藏字节；把可见窗口删空（隐藏尾行、EOF 隐藏前缀/单换行前缀及 CRLF/混合行尾）后所有非插入编辑/剪贴板/行命令、InputCommand 与上下文菜单 Cut/Copy 均不碰隐藏字节，输入/粘贴/撤销/重做恢复窗口与预览，上下文菜单只显示经守卫项且 Esc 仍关闭；4/6 空格嵌套列表与引用+列表围栏编辑后正常预览；左栏可访问 `Value` 仅含可见窗口且 `SelStart`/`SelEnd` 为 Value 的 rune 偏移（含 CJK/反向选区；不含 `LineBoxes`，`TextForRange` 仍为上游全缓冲区）；错误卡/不可用卡/加载中保留预览与恢复路径清晰；Esc/Close 恢复正文焦点；仅打开/关闭/缩放/平移/Fit 不改源码/正文选区/撤销历史。
19. 设置与外观：`File > Settings…` 或 `Ctrl/Cmd+,` 打开原生模态 `ui.Dialog`（无障碍 RoleDialog `Settings`）；包含 Appearance 选择器（System/Light/Dark）、Body font size 文本+`Decrease/Increase body font size` 步进按钮（校验 10–32，越界显示错误并保持最后有效值）、Zoom 文本+步进按钮（校验 0.5–3）、`Show sidebar` 开关、Workspace/Session 只读摘要与 Language 选择器（跟随系统/English/简体中文，位于 Session 之后，持久化 `language`，ADR 0052）；表单可滚动且标题/Close 页脚固定，2×/3× 缩放与 500×450 窗口仍可键盘到达/点击；Tab 在对话框内循环，Esc/背景点击/Close 关闭并恢复编辑器焦点（打开前先 flush 并结束活动表格单元格）。修改立即持久化到 `settings.json` 并广播到所有打开标签：正文字号实时缩放主编辑器、标题、行内代码/code、表格单元格与活动单元格编辑器、脚本、行内/显示公式（1.25× 正文）、行内图片行高/alt chip、浮动图片段落高度、HTML/CSS 根字号与表格几何，并使表格/编辑器重新测量不裁切；主题实时切换 MyGo 窗口/菜单/对话框/控件、编辑器字符颜色与 Mermaid 重新渲染（缓存 key 改变）；界面语言实时重建菜单、标签栏、侧栏/大纲、状态栏、Settings 表单、Quick Open 与文档视图（Language 选择器保持焦点，关闭 Settings/Quick Open 后焦点回编辑器；未命名标签显示名本地化、内部 key 保持 Untitled；MyGo 原生控件 `SetLocale` 跟随）；任何设置/语言变化都不修改源码、选区、撤销历史或脏状态。
19. 图片查看器（块级 Markdown/独立 raw HTML/右浮动块图片）：图片自身右上角有紧凑 `⤢` 按钮（左/中/右对齐时随图片移动；仅指针点击或 AT press 激活，无专用快捷键，Tab/Enter/Space 仍作用于编辑器而不是按钮；显示尺寸任一边 <20 DIP 的极小图片隐藏按钮且中心点击仍揭示源码/打开链接）；点击打开带名称的模态框，焦点落在图片视口；`+`/`−`/Fit 按钮、视图内 +/−/0/方向键、拖拽平移、Ctrl/Cmd+滚轮与捏合缩放、双击在适配/2× 间切换、百分比显示随缩放更新并钳制 0.5–4×；窗口缩放时 Fit 视图自动重新适配并完整显示在窗口内（含小窗口打开后放大）；Esc/Close/背景点击关闭并恢复正文焦点；打开/缩放/平移/Fit/关闭都不改源码、正文选区与撤销历史，也不产生撤销条目；图片中心点击仍进入源码编辑/打开链接；SVG 块图同样可用；查看器不覆盖行内/表格/HTML 块内图片。

---

## 15. 已知不支持与限制

列在这里是为了避免把既定限制误判成 bug（完整清单见 `docs/USER_MANUAL.md` 第 17 节）：

| 写法或功能 | 当前行为 | 原因 / 说明 |
| --- | --- | --- |
| 提及 `@user`、issue 引用 `#123` | 没有专属预览/交互 | 解析器扩展不自动等于渲染特性，按普通文本或源码显示；脚注、GitHub 提示块、front matter 与 `[TOC]` 见第 18 节与 ADR 0050 |
| 脚注/提示块/front matter/TOC 限制 | 见第 18 节 | 脚注标签不能含空白、重复定义取首条、未引用定义不导出、PDF 脚注引用不可点击/无回链；front matter 仅解析单行顶层 `title`、编辑器最多显示 20 行元数据；`[TOC]` 仅顶层独立段落且 HTML 为扁平列表；表格单元格内脚注引用保持源码 |
| 原始 HTML 块（`details` / `div` / `pre` 等） | 原生渲染 + 基础 CSS；编辑时只显示源码 | 支持简单选择器与基础属性；无完整 HTML/CSS 引擎，`details` 不折叠、无 JS/事件处理器；HTML 导出复用同一子集但只输出白名单标签/属性与计算后内联样式（不输出用户 `<style>` 文本，不支持/活动标签回退转义源码，`mark`/`sup`/`sub`/`u`/`ins` 不应用计算样式，Mermaid 固定浅色主题并经严格 SVG 白名单清洗，数学可恢复诊断显示错误/占位字形，空显示公式输出空 `code` 的 `math-error` 回退，未闭合/末尾无换行显示公式保持转义源码，`data:` URL 仍拒绝） |
| HTML 内联/块 CSS | 原生渲染 + CSS 子集 | 支持标签/类/ID/复合/后代/子/兄弟/逗号、属性选择器（可选 i）、结构伪类与受限 :not()、!important 级联、首字体族继承、行内根边框/圆角；不支持 :hover 等状态伪类、伪元素、媒体查询、外部 CSS、完整 grid/flex、行内 width/height/flex 或换行、嵌套行内边框与属性 s 标志 |
| 行内 `br` / `hr` / `input` / 媒体 / `svg` 等（`<img>` 例外，见下一行） | 保持源码并可能延续子树的源码上下文 | 可见效果无法用当前原生预览正确绘制 |
| `<mark>` 颜色属性 | 固定黄色背景 | 入口只用固定背景色；`color`/`style` 属性不解析 |
| 表格单元格内数学公式 | 保持 `$...$` 源码 | 主投影与单元格投影都跳过表格内数学 |
| 缩进代码块（4 空格） | 普通 Markdown 源码 | 没有 `CodeBlock` 节点、围栏隐藏、底色或高亮 |
| 混排/标题/列表/引用/强调/链接包裹的行内图片与单行 HTML `<img>` | 以单行高内联图片绘制（受 MyGo 单行高限制） | 活动表格单元格保持源码，非活动单元格渲染 Markdown/HTML 图片；远程/缺失/不安全/不支持图片显示 alt 占位；支持本地 SVG/WebP（SVG 仅 UTF-8，拒绝非片段 `url(...)`/外部引用/尾随内容并递归校验嵌套 SVG data URL，MyGo 不支持特性回退 alt） |
| 远程图片 URL | 显示带 alt 的占位 | 不联网；只读取本地文件与 `data:` base64 |
| Mermaid 空块或末尾闭合围栏无换行 | 保持源码 | 空块无可绘制内容；末尾无换行闭合围栏是已验证 MyGo beta.14 上游限制（replacedLines 无法隐藏未终止末行），补一个换行即可预览；应用不会为渲染改源 |
| Mermaid 节点点击/跳转 | 不支持 | 图表块只支持揭示、缩放、平移、全屏 |
| 数学 `\text{中文}` 等 CJK 字形 | Untie 的可见恢复/诊断提示 | 内嵌 STIX Two Math 无 CJK 字形，不做系统中文字体回退 |
| 高行内数学公式 | 仍占单行高度 | 不扩展行盒高度，可能上下溢出 |
| 表格自定义列宽 | 会话内派生布局状态 | 不写入 Markdown；行移动/列数变化后重置 |
| 未知代码语言或含填充制表符的围栏 | 普通等宽字体 + 底色 | 无语法 token 颜色 |
| 引用软换行的第二视觉行 | 左边框只画在源码行第一视觉行 | MyGo beta.14 `wrapIndent` 不读取替换宽度 |
| 应用内打开/另存/设置/主题切换/多标签 | 单窗口文档标签（顶部标签栏横向滚动 +`All Tabs` 溢出菜单、拖动重排/View > Move Tab Left/Right、关闭 `×` 与新建 `+` 按钮）；启动会话恢复文件型标签与活动标签；Quick Open（`Ctrl/Cmd+P`，打开标签 + 最多 200 个工作区 Markdown 文件，编辑标签带 ` •`）；`Ctrl+Tab`/`Ctrl+Shift+Tab` 文档切换；`Ctrl/Cmd+Shift+T` 重开最近关闭的文件型标签（20 条栈）；自定义跨平台 File/View 菜单（Quick Open…/Reopen Closed Tab/Next Tab/Previous Tab/Move Tab Left/Right 等；任何平台都不提供 Duplicate/Rename/Move To 文档角色，需要新路径用 Save As，文件树操作负责重命名/移动/删除文件（含 Move to…、上下文菜单与系统回收站））；Save As/文件树文件重命名强制 `.md/.markdown` 且 Save As 拒绝已打开路径；`File > Settings…`（`Cmd/Ctrl+,`）原生设置对话框（Appearance system/light/dark、Body font size 10–32 DIP、Zoom、Sidebar 开关、Workspace/Session 摘要；滚动表单/固定 Close 页脚、校验与无障碍名称；Esc/背景/Close 关闭恢复焦点；打开前结束活动单元格），字号/主题/语言实时应用到所有标签并写入 `settings.json`（含 `theme`/`fontSize`/`language`/`sessionTabs`/`sessionActive`）；界面语言支持 English 与简体中文（`zh-Hans`，中文变体归一简体，其他系统语言回退 English；菜单/对话框/窗口/文件树/表格/查看器/诊断/导出/Quick Open 文案本地化，CLI 用法/错误、日志、导出文档正文/标题/脚注与部分底层 OS/工作区错误详情保持英文） | 无通用分屏（仅 Mermaid 全屏左右源码/预览分栏）、自定义配色/字体族/快捷键编辑器；主题限于 MyGo LightTheme/DarkTheme/跟随系统；仅支持 English/简体中文（无 RTL/复数/区域格式），真实窗口中文菜单/控件/IME/AT 待人工验证；会话不保存未保存缓冲区文本、Untitled 标签不进入会话/不可重开（编辑中的 Untitled 草稿由 `internal/recovery` 崩溃恢复，≤1 MiB）；CLI 参数优先覆盖会话；Quick Open 无自定义拼音排序（工作区候选缓存由工作区 watcher/编辑失效）；拖动无拖影或落点线 |
| 换行保真与复制 | 保存逐字节保留行尾；复制使用 LF 快照 | CRLF/CR 文件复制结果会被规范化为 LF |

已经实现且在本文件覆盖的能力：源码唯一权威的 Live Preview、span 级揭示、粗体/斜体/删除线及任意组合/行内代码、
完整 CommonMark/GFM 列表/任务/引用/表格、块级图片与异步加载缓存、图片选择/剪贴板 PNG 粘贴/文件拖放、
行内/块级 HTML 与扩展 CSS（属性选择器、结构伪类、兄弟组合器、!important、首字体族、行内根边框）、实体、
代码语法高亮与 token 缓存、Mermaid（Pele/goja + MyGo SVG）、Untie 数学排版（显示块/行内）、
交互式表格（单元格编辑、拖拽、滚动、指针与键盘网格选区、TSV）、标签式侧栏（Outline/Files）、Workspace/上下文菜单文件操作、树内拖动/Move to…、工作区监听自动刷新、系统回收站删除、原生设置对话框（外观主题/正文字号/缩放/侧栏/工作区与会话摘要）、持久化视图偏好/缩放/主题/字号/全屏、
单窗口文档标签与 File/View 文档工作流（会话恢复、Quick Open、文档切换、标签溢出/拖动/重开、显式保存、关闭/退出提示、文件型与 Untitled 恢复副本）、独立 HTML 与 A4 PDF 导出（表格全量分页、Mermaid 整图、向量数学、等宽高亮代码、后台导出）、查找替换与锚点、
emoji 短代码、源码/渲染两种复制路径。

---

## 16. 数学公式

行内公式：$E = mc^2$ 与 \(a^2 + b^2 = c^2\) 应渲染在文本基线上。

货币与转义：$5 and $10 保持普通文本；转义 \$5 也保持字面（受 MyGo `ExtDollarMath` 启发式约束）。

显示公式块（`$$` 写法）：

$$
\int_0^1 x^2 \, dx = \frac{1}{3}
$$

显示公式块（`\[` / `\]` 写法）：

\[
\sum_{i=1}^{n} i = \frac{n(n+1)}{2}
\]

**该看到**：公式由 Untie v0.5.1 排版，使用内嵌未修改的 STIX Two Math 字体（SIL OFL 1.1）；
通过 MyGo `Painter`/`Path` 直接绘制显示列表，不经过 SVG，也不访问系统字体回退链。

- 显示块：居中显示在首行上方，按编辑器列宽自动折行；块高 = 排版高度 + 上下各 10 DIP；
  就绪前用 72 DIP 占位；编辑时保留上一次就绪高度，避免页面塌陷；窗口宽度变化会重新排版。
- 光标/选区进入显示块任意行：公式保持显示，精确 TeX 源码在下方展开；已揭示时公式上有 shield，
  按公式本体不会把光标移入源码。
- 行内公式：排版就绪前保持源码可见；就绪后作为按测量宽度绘制的替换对象显示在文本基线上，
  光标进入时恢复源定界符 + TeX；相邻公式保持显示。
- 表格单元格里的数学公式保持原始源码（见第 8 节）。
- 未闭合、空公式、闭合行位于 EOF 且无尾随换行的显示块保持源码；非法公式或排版失败回退为可编辑源码。
- 缓存按请求 key 保留最多 128 项（当前帧条目固定，可能暂时超界）；无跨启动缓存。
- 限制：无 CJK 字体回退；行内高公式不扩行高；无公式源码映射/光标内子表达式编辑；仅 Untie 支持的 TeX 方言。

---

---

## 17. 桌面应用与新增交互自检

这一节核对 MyGo 桌面集成与最近批次新增的用户可见行为（实现细节见 `docs/USER_MANUAL.md` 与 ADR 0030/0032/0035/0036/0037/0038/0039/0041/0018 修正案）。

- **CLI、会话与单窗口标签**：`./paper -h/--help`、`-v/--version` 输出用法/版本；未知选项退出码 2；缺失文件、目录、非 `.md/.markdown` 在启动前报错（退出码 1）；`./paper a.md b.md` 在同一窗口内打开两个文档标签（已打开文件聚焦现有标签）；CLI 文件参数优先覆盖旧会话。无参数启动恢复 `settings.json` 的 `sessionTabs`/`sessionActive` 中仍存在的文件型标签（缺失/非法路径跳过并在状态栏计数），没有可用标签时打开 Untitled；编辑中的 Untitled 草稿崩溃/强杀后由 `internal/recovery` 恢复（上限 1 MiB；不进入会话/不可重开）。标签栏横向滚动 + `All Tabs` 溢出菜单可达每个标签并保持活动标签可见；拖动标签或 View > Move Tab Left/Right 只改会话顺序不改源码；`Ctrl/Cmd+P` Quick Open 过滤打开标签与工作区文件（工作区扫描上限 200 并显示禁用提示，编辑标签带 ` •`），`Ctrl+Tab`/`Ctrl+Shift+Tab` 切文档，`Ctrl/Cmd+Shift+T` 从有界 20 条栈重开最近关闭的文件型标签（Untitled 不记录/不可重开）。
- **File/Edit/View/Workspace/Window 菜单**：File 为 Paper 自定义跨平台菜单：New、Open…（原生多选 `.md/.markdown`）、Open Recent（含 Clear Recent）、Quick Open…（`Ctrl/Cmd+P`）、Save、Save As…、Revert、Export to HTML…、Export to PDF…、Print (PDF Preview)…（`Ctrl/Cmd+Shift+P`）、Close Tab、Reopen Closed Tab（`Ctrl/Cmd+Shift+T`）、Settings…（`Ctrl/Cmd+,`）、Quit（任何平台都不提供 Duplicate/Rename/Move To 文档角色；需要新路径用 Save As，文件树操作用于重命名/移动/删除）；Edit 为 MyGo 默认角色并接入表格/单元格路由；View 为 Next Tab（`Ctrl+Tab`）、Previous Tab（`Ctrl+Shift+Tab`）、Move Tab Left/Right（无快捷键）、Focus Mode（勾选项，`F8`）、Typewriter Mode（勾选项，`F9`）、Toggle Sidebar（无快捷键）、Toggle Outline（`Ctrl/Cmd+Shift+L`）、Toggle Files（`Ctrl/Cmd+Shift+E`）、Zoom In（`Ctrl/Cmd+Shift+=`）、Zoom Out（`Ctrl/Cmd+Shift+-`）、Actual Size（`Ctrl/Cmd+Shift+0`）、Toggle Full Screen（Linux/Windows `F11`，macOS `Ctrl+Cmd+F`）；Workspace 为 Open Folder…、New File…、New Folder…、Rename…、Move to…、Delete…、Refresh（均无快捷键；Delete 确认后移入系统回收站，Move to… 打开工作区相对目标文件夹提示）。
- **保存与退出提示**：仅显式 `Ctrl/Cmd+S` / File > Save 或关闭/退出提示中选择保存才写盘；停止编辑或失焦不会自动保存。关闭已编辑标签或退出应用时 `workbench` 对每个已编辑标签逐个弹原生提示（保存/放弃/取消）；Untitled 选择保存时弹 Save As 对话框；取消中止关闭/退出并保留所有标签与恢复副本。外部修改/删除/只读分别显示 `File changed on disk — Save asks or use File > Revert`、`File deleted on disk — Save writes it again`、`Read-only file — Save asks for another file`；File > Revert 确认后重新读取磁盘、重置缓冲区和撤销历史并清空表格临时状态；崩溃/强杀后文件型与已编辑 Untitled 草稿由 `internal/recovery` 恢复副本在下次启动重新打开（文件型原文件戳需匹配、内容与磁盘不同；Untitled 恢复非空、合法 UTF-8、无 NUL、≤1 MiB 的已编辑标签；空/未修改不写；不可存储草稿在下一次 keeper tick（≤200 ms）移除旧副本；保存/另存/放弃/关闭/Revert 清除或迁移）。普通关窗/退出保留当前文件型标签会话；显式关闭标签从会话移除，显式关闭最后一个标签并在确认关窗后清空会话；会话不保存未保存缓冲区文本。
- **文件树**：单一 220 DIP 侧栏内用标签区分 `Outline` / `Files`，状态栏只有一个 `Sidebar` 开关（记住当前标签）；Files 标签内只显示工作区基名、空/错误提示与 `Files` 树（无操作按钮）。未选工作区显示 `Open a folder to browse files`；缺失/错误工作区显示对应提示；Workspace 菜单提供 `Open Folder…`、`New File…`、`New Folder…`、`Rename…`、`Move to…`、`Delete…`、`Refresh`（按窗口在 UI 线程派发；Open Folder 选中文件夹后/其它操作在有工作区时显示 Files 标签，取消保持原状态；无工作区或未选条目保留状态提示）。只显示非隐藏 `.md/.markdown` 与目录，跳过隐藏项、符号链接目录、`.git`/`node_modules`，深度上限 32。行与面板背景有 MyGo `ContextMenu`（右键/菜单键/Shift+F10）：Open（文件）、New File…/New Folder…（目录/根）、Rename…、Delete…、Move to…、Copy Path、Reveal in File Manager、Refresh、Open Folder…；不可用项禁用并带 tooltip（无工作区/无选中/根行/宿主无回收站或剪贴板或文件管理器）。`Move to Folder` 面板与树内拖动（文件/文件夹行拖到文件夹或根行，目标行高亮）共用 `workspace.MoveInto`：单次重命名、`UniquePath` 同名追加 ` 2`… 不覆盖、拒绝根/越界/`..`/符号链接/自身后代/非 Markdown、移动到当前目录 no-op；成功后回调重映射打开标签/恢复副本/会话/重开栈并刷新其它标签；移动/重命名保留打开标签未解决的 `Conflict`/`Deleted` 状态与移动前保存基线戳（Save 仍弹覆盖确认，恢复副本迁移写入失败时保留旧 sidecar 并记录日志）。Delete 弹出确认（Cancel / Move to Trash）后经 MyGo `Shell.TrashItem` 移入系统回收站/废纸篓（无应用内回收站/撤销，失败保持原状，不支持时禁用/拒绝，不回退永久删除；根/越界/符号链接拒绝）。工作区监听在视图挂载且配置工作区时用 `mygo.WatchFiles` 递归监听（150 ms 防抖/500 ms 最大延迟，忽略隐藏/.git/非 Markdown/node_modules 子项，符号链接不跟随，不支持时回退轮询；`node_modules` 目录行本身仍被监听且名称大小写不敏感，新增/删除该行会刷新树但不展开子项），外部创建/重命名/删除/修改后刷新所有标签树并保留展开/选中/当前文档高亮，不改状态/标签/文档源，文件型标签冲突/重载监听不变；超大目录/初始化监听失败仅记录日志并保留手动 Refresh；运行时 `Next` 错误在上下文未取消时记录日志，已结束监听（如根目录被删除）视为未运行，重建根后经手动 Refresh/同根偏好更新/新标签/重新挂载重启。New File/Rename 用窗口内输入面板（Enter 提交、Esc 取消），名称校验与工作区包含检查；文件树操作不改文档源/选区/撤销；绑定文档高亮并展开祖先目录。
- **视图偏好与缩放**：缩放范围 0.5–3，档位 0.5/0.67/0.75/0.8/0.9/1/1.1/1.25/1.5/1.75/2/2.5/3，Actual Size 为 1；写入 MyGo 用户数据目录的 `settings.json`（`workspace`、`sidebarVisible`、`sidebarTab`（`outline`/`files`）、`zoom`、`fontSize`（10–32 DIP，默认 16）、`theme`（`system`/`light`/`dark`，旧文件/未知值按 `system`）、`typewriter`/`focusMode`（默认 false，省略不写）、`sessionTabs`/`sessionActive`）；旧 `outlineVisible`/`fileTreeVisible` 仅在加载时迁移（任一为 true 则侧栏显示并选择对应标签，两者同时为 true 时 files 优先）且保存时清除旧字段；会话路径规范化时去空/去重并把活动索引夹在有效范围。缺失文件用默认值，损坏 JSON 记录日志并回退默认但不阻止启动；保存为原子替换（0600 文件/0700 目录），保存失败保留旧文件并清理临时文件；变化实时广播到所有打开标签。`File > Settings…`（`Ctrl/Cmd+,`）打开原生设置对话框（外观/正文字号/缩放/侧栏/工作区与会话摘要）；没有自定义主题色板、字体族、快捷键编辑器或每窗口偏好窗口。
- **图片选择/粘贴/拖放**：Insert Image（`Ctrl/Cmd+Shift+I`；macOS `Cmd+Ctrl+I`）打开 PNG/JPEG/GIF/WebP/SVG 单选原生对话框；文档目录内相对引用，目录外复制到 `<文档目录>/assets/`（重名 `-2`…；扩展名规范）；成功 `Image inserted`、失败 `Insert image failed: <错误>`、取消静默。绑定工作台的 Untitled 文档会先走 Save As（取消/保存失败不改源；无宿主仍报 `Save the document before inserting images`/`...pasting images`）；粘贴优先 PNG 于文本，成功 `Image pasted`；活动表格单元格/网格选区保持自己的粘贴路由。拖入图片按当前选区插入（多图 `N images inserted`、一步撤销），拖入 `.md/.markdown` 打开/聚焦，缺失/目录/不支持分别报告；导入上限 32 MiB、SVG 4 MiB、单边 16384 px、64M 像素；多图部分失败回滚本批新复制文件，原地引用与已有文件不受影响；撤销/重做保留已复制文件。
- **表格键盘网格选区**：活动单元格按 Esc 留下单格选区；方向键移动（钳制）、Shift+方向键扩展、Tab/Shift+Tab 行内有界移列、Home/End 首末列（Shift 扩展）、Ctrl/Cmd+A 仅选整表、Enter 打开焦点单元格、Esc 清除回文档、Delete/Backspace 清空、Ctrl/Cmd+C/X/V TSV；状态提示 `Table selection: arrows move, Shift+arrows extend, Enter edit, Esc clear`；源/版本/主选区/活动单元格/源码模式变化会使选区失效并回落；不跨表、无键盘调宽/移动列/行快捷键、Tab 不换行、无展开快捷键。
- **HTML/CSS**：块级与带样式行内 HTML 原生渲染，光标进入显示源码；支持属性选择器（`[attr]`、`=`、`~=`、`|=`、`^=`、`$=`、`*=`，可选 `i`）、结构伪类（`:first-child/:last-child/:only-child/:nth-child(an+b)`、受限 `:not()`）、`+`/`~` 兄弟组合器、`!important` 级联顺序、首字体族继承与行内根边框/圆角；仍不支持 `:hover`/伪元素/媒体查询/外部 CSS/完整 grid/flex/行内宽高 flex/换行/嵌套行内边框/属性 `s` 标志。
- **导出 HTML**：File > Export to HTML…（无快捷键）经原生 Save 对话框，默认 `<文档名>.html` 同目录或 `Untitled.html`；原子写入，成功 `Exported to <文件名>`、失败 `Export failed: <错误>`；输出独立离线 HTML（内嵌 CSS、无 JS、`<html lang>` 默认 `en`，API 可用 `Options.Lang` 指定 BCP 47 标签），源文件不被修改（ADR 0047）；导出先经 `ExportSource` 取快照：无活动表格单元格时只读，若活动表格单元格有挂起文本则先按 Save 语义提交为普通可撤销编辑再取快照（主选区不变）。**原始 HTML/CSS**：复用 `internal/htmlcss` 按文档顺序收集全部 `<style>` 规则（保留重复样式表以维持与编辑器一致的级联顺序）并计算样式，块级 HTML 输出白名单标签/属性与计算后内联 `style`（不输出用户 `<style>` 文本；事件处理器/`class`/原始 `style` 丢弃；仅含 `<style>` 的块静默消费，仅含 `<script>`/元数据或不支持/活动标签的块回退转义 `pre.raw-html`）；成对行内 HTML 带样式/命中规则时输出包装元素（内层 Markdown 继续渲染），但 `mark`/`sup`/`sub`/`u`/`ins` 与编辑器投影一致不应用计算样式；无样式语义标签输出语义元素，其余隐藏标记；未配对/source-only 标签保持转义文本；行内 raw `<img>` 走同一安全 URL 策略与计算样式，显式 `align` 映射为有效块对齐（`display:block` + auto margins）；HTML 注释丢弃。**数学**：行内/显示公式经 `internal/math` 输出静态无脚本内联 SVG（`role="img"`、`aria-label`、`<title>`，语义颜色跟随明暗 CSS 变量），可恢复诊断显示错误/占位字形，引擎/排版失败回退转义 TeX（`math-error`）；未闭合或末尾无换行的显示公式保持转义源码（空公式输出空 `code` 回退）。**Mermaid**：闭合、非空且闭围栏后带换行的围栏经 `internal/mermaid` 输出静态内联 SVG（`div.mermaid-diagram` + `<title>`/`aria-label`，固定浅色主题），失败/不支持/超时/超限/末尾无换行（含引用/列表内）回退转义 `language-mermaid` 围栏源码。**代码高亮**：围栏代码用 MyGo 纯 Go `ui/syntax` 分词器输出 `hl-*` 类（明暗配色与编辑器默认色一致），未知语言纯转义文本。**安全**：URL 仅允许相对与 http/https/mailto/tel/ftp（`javascript:`/`vbscript:`/`data:` 等去掉 href/src）；Mermaid SVG 经严格 XML 解析后按 SVG 元素/属性白名单重建（拒绝脚本/嵌入/HTML/MathML 集成元素、非 SVG 命名空间、`href` 非本地 `#id`、`on*`/`srcset`/`action`/`ping`/`content` 等属性、外部/相对 URL、CSS 转义/控制字符、非本地 `url()`/`expression()`/`@import` 等不安全样式；注释/PI 丢弃，CDATA/doctype 拒绝，默认 `xmlns` 剥离）；数学 SVG 只含数字坐标路径与转义文本；不加载外部 CSS/字体/图片；没有原生打印/图片导出。
- **图片渲染与查看器**：本地 PNG/JPEG/GIF/WebP 与 SVG（MyGo 原生矢量解析；仅 UTF-8，拒绝 script/foreignObject/事件属性/尾随内容并递归校验嵌套 SVG data URL，URL 检查仅限 style/URL/绘制引用属性且允许普通 `url(foo)` 文本与 `id="data:x"`，不支持特性回退 alt，SVG ≤ 4 MiB）经共享异步 loader 在块级、行内、非活动表格单元格与 HTML 块内绘制；就绪块级与右浮动块图片在图片自身右上角有紧凑 `⤢` 查看器按钮（随对齐移动；仅指针/AT press 激活，无专用快捷键，Tab/Enter 仍属编辑器；<20 DIP 极小图片隐藏按钮，不改变图片点击揭示源码/打开链接），原生模态查看器支持缩放（0.5–4×）/Fit/拖拽平移/滚轮/捏合/双击/键盘，窗口缩放时 Fit 自动重新适配，Esc/Close/背景关闭并恢复正文焦点，查看操作不改源码/选区/撤销历史。
- **导出 PDF**：紧邻 HTML 项的 File > Export to PDF…（无快捷键）经原生 Save 对话框，默认 `<文档名>.pdf` 同目录或 `Untitled.pdf`；fpdf 生成 A4 多页 PDF，页脚 `<标题> · <页> / <总页>`；保存后渲染与写盘在后台 goroutine 执行，完成后经 UI 线程更新状态栏，不阻塞窗口。内嵌字体回退栈：Droid Sans 常规/粗体与 Fallback（拉丁/CJK）、Liberation Mono（代码）、DejaVu Sans、Noto Sans Symbols 与 Symbols 2、Noto Emoji（单色矢量）、Thai/Devanagari/Hebrew/Armenian/Georgian/Tamil/Ethiopic 与 NanumGothic（韩文）；非 BMP 码点经 BMP 私用区重映射绕开 fpdf 限制，未覆盖字符（如大部分 CJK 扩展 B 区）才替换 `?`，零宽/变体选择符丢弃；不做 GSUB/GPOS 整形或双向重排（阿拉伯/印度等复杂文字不连写且从右向左文字不重排，emoji ZWJ/家庭/国旗/肤色序列按组件字形显示），重映射字符复制/抽取为 PUA。**PDF 大纲与跳转**：每个 Markdown 标题生成 PDF 书签/大纲条目（按级别嵌套，含引用/列表内标题，空标题显示 `(empty heading)`，标题目标记录所在页与顶部位置；脚注定义内标题不进入大纲/TOC/PDF 书签）；`#标题` 链接（Markdown、行内/块级 HTML `<a href>`、表格单元格；支持 CJK、百分号编码、大小写与重名 `-1` 后缀）生成可点击的内部跳转注释并跳到同一书签目的地，缺失锚点不产生注释；外部 http/https/mailto/ftp 链接保持 URI 注释。**HTML/CSS 排版**复用 `internal/htmlcss`：块级 HTML 按计算样式布局（背景/透明度、padding/margin/auto 居中、宽高、solid/dashed 边框、圆角、flex 行列/reverse/justify/align/gap、文本样式与对齐、`pre` 保白并忽略首换行、`br`/`hr`、`img`、`display:none` 跳过、style-only 跳过、不可渲染块回退代码面板，长盒按页切片分页）；行内 HTML 配对隐藏无样式标签、按样式/类/语义标签渲染为行内原子盒（含内层 Markdown 粗体/斜体/代码/链接/图片转换），不支持的标签保持源码；行内 Markdown 图片与 HTML `<img>`（本地/`data:`，CSS/属性宽高、等比适配）嵌入并计入 Markdown/表格行高，缺失回退 `[image: alt]`。表格不受编辑器折叠限制，全部行列与多行 `<br>` 完整排版并自动分页、每页重复表头，超高行跨页续排（含行内原子盒行高）；Mermaid 经 Pele + MyGo SVG 8× 栅格化（每边≤3600 px，307+ DPI）后按页面可用宽高整图缩放居中（不裁剪），渲染失败回退代码块；相对路径本地 PNG/JPEG/GIF/WebP（GIF 首帧与 WebP 解码后转 PNG，≤64 MiB，统一先检查单边 ≤16384 px/总像素 ≤64M）与 base64 `data:image/png|jpeg|gif|webp` 完整缩放嵌入，SVG 不嵌入、缺失/远程/畸形/超限回退 `[image: alt]`；标题/段落/真实拉丁粗体与 12° 剪切斜体（非拉丁粗体描边）/删除线/下划线/链接注释/行内代码/引用/列表/任务/围栏代码（等宽 + MyGo 分词器语法高亮，自动折行分页）/缩进代码/向量数学（Untie display list 绘制块级与行内，失败回退代码）。不联网、不嵌入远程图片。
- **编辑器视图模式**：View > Focus Mode（`F8`）与 View > Typewriter Mode（`F9`）为勾选项，默认关闭，写入 `settings.json` 的 `focusMode`/`typewriter`，重启恢复并广播到所有标签；键盘切换同步更新菜单勾选状态。**Focus Mode** 只通过 MyGo `SemanticTokens` 弱化当前选区/光标所在叶块扩展到整行之外的**编辑器文本**（复用 `TokenDeleted` 槽，Focus 主题中为 `Palette.Text` 的 38% 不透明度，随明暗主题解析）：活动块内链接保持链接蓝色，块外链接语义色被弱化覆盖；链接引用定义行（含多行 title/destination 续行、仅定义文档）、告警标记行与脚注定义标记行（含 marker-only 定义）以及脚注正文按整行保持活动；空行取最近候选（候选按源行排序，同距取源位置较早者）；多光标保留各自块；跨块选区保留所有触及块；Source Code Mode 只输出弱化补集；标题/引用/列表项/围栏代码/数学/图片行都按整行活动。不改源码、选区、版本、撤销、复制/查找或 IME。**限制**：只改变编辑器字形——表格与原生 HTML 块由 `editor.Blocks` 绘制，和图片、Mermaid/数学块、任务框等嵌入控件一样保持完整对比度、不压暗（像素探针锁定）；活动块内 fenced diff 删除行共用 `TokenDeleted` 槽而变弱；固定透明度，无句子级聚焦。**Typewriter Mode** 在移动/输入/粘贴/撤销/重做/IME 提交后把光标行平滑（或减少动态效果时立即）居中；resize 立即居中；活动表格单元格/网格选区、IME 组合中、Mermaid 全屏/图片查看器/设置/窗口提示弹窗与 Quick Open 打开时暂停；结束单元格、清除网格选区或关闭这些弹窗/Quick Open/设置后通过唤醒信号在下一帧自动恢复居中（无需下一次输入/选区变化）；关闭模式停止居中动画并恢复普通最小揭示滚动；不改源码/选区/撤销。限制：受滚动边界夹取，光标在文档首尾可能无法居中。
- **打印预览回退（File > Print (PDF Preview)…，`Cmd/Ctrl+Shift+P`）**：MyGo beta.14 只有 WebView 的 `Page.Print`，原生编辑器没有打印 API/原生打印对话框，因此该菜单项在后台用现有纯 Go A4 PDF 管线把当前源快照写入 `os.TempDir()/paper-print-*/preview.pdf`（`0700` 临时目录）后经 `mygo.Shell.OpenPath` 在系统 PDF 查看器打开，用户在查看器里打印——**不是原生打印对话框**，无应用内预览窗格/纸张/方向/份数选项，输出继承 PDF 导出全部限制。快照用 `ExportSource` 在 UI 线程读取：无活动单元格时只读（不改源码/版本/脏标记/撤销）；有带挂起文本的活动表格单元格时先把该单元格文本提交为一个普通可撤销编辑（与 Save/PDF 导出相同，缓冲区/版本/撤销条目随之变化，主选区不变），快照包含提交后的文本。渲染/写盘/打开在后台执行并通过 `Window.Update` 更新状态：成功 `Print preview PDF opened: preview.pdf (print from the system PDF viewer)`，失败 `Print preview failed: <错误>`。失败（含空路径/opener 不可用）立即删除临时目录；成功文件保留供查看器读取，之后成功打印按 24 小时/最多 8 份清理 `paper-print-*` 且不触碰其他临时目录。无网络/WebView/JS。
- **Mermaid EOF 限制**：闭合围栏位于文件最后字节且无尾随换行时，解析器识别为闭合 `CodeBlock`，但 MyGo beta.14 编辑器 `replacedLines` 无法隐藏未终止最后一行，投影回退为普通源码并保留回归测试（`internal/markdown`、`internal/projection`、`internal/shell`）；加一个末尾换行即可启用预览，应用不会自动改写源。全屏左栏在无末尾换行时可能留下一个空白底行，隐藏文本不被默认键位、空窗口守卫或守卫后的上下文菜单编辑（直接 `State.Run`/自定义绑定仍绕过 OnInput）；左栏可访问 `Value` 只含可见窗口、`SelStart`/`SelEnd` 为相对 Value 的 rune 偏移，但 `LineBoxes` 不提供且 `TextForRange` 仍读全缓冲区。
- **仍需真实桌面手测**：原生菜单/对话框各平台行为、View/Workspace 菜单与侧栏标签切换/状态栏 Sidebar 按钮、关闭/退出保存提示/恢复副本（含物理强杀后文件型与 Untitled 草稿重开及清理）、冲突/Revert、文件树右键/键盘上下文菜单、树内拖动/移动提示、系统回收站删除与恢复、文件管理器显示/复制路径、工作区监听自动刷新（node_modules 行增删刷新但不展开子项、根目录删除后手动 Refresh 重启监听、超大目录回退与真实指针/拖放共存）、移动/重命名保留冲突/删除状态与覆盖确认、恢复副本迁移失败保留旧 sidecar、图片选择/剪贴板/拖放、全屏、主题切换、Mermaid 全屏左右分栏源码编辑/IME/焦点/错误恢复（含 macOS/Windows 真实键盘输入 `+ - 0 =` 不在源码中被吞、Linux 真实 AT-SPI 核对左栏可见 Value 与 LineBoxes/TextForRange 上游限制）、物理 IME、屏幕阅读器辅助技术，ADR 0038/0039 导出菜单（HTML/PDF）的实际保存/错误路径；本轮新增的 Focus Mode/Typewriter Mode（原生 View 菜单勾选同步、F8/F9 物理键、明暗主题与定义行/脚注/代码/引用/图片块的弱化视觉、表格与 HTML 块保持完整对比度、物理 IME 候选窗口不被居中打断、指针滚动与 resize、文档首尾夹取、活动单元格/网格选区暂停与结束后自动恢复居中、图片查看器/设置/Quick Open 关闭后自动恢复）与 File > Print (PDF Preview)…（系统 PDF 查看器实际打开、查看器打印对话框、无活动单元格只读与活动单元格挂起文本提交后的快照、opener 不可用/失败清理、临时目录保留与后续清理、无原生打印对话框的文案一致性）；本轮新增的会话恢复、Quick Open（物理 Ctrl/Cmd+P 与输入法组合）、`Ctrl+Tab`/`Ctrl+Shift+Tab`、`Ctrl/Cmd+Shift+T`、标签溢出滚动/All Tabs 菜单、指针拖动重排、工作区监听/上下文菜单/拖动移动/回收站与实机辅助技术朗读也需在 Linux/macOS/Windows 真实窗口复验。

---

## 18. Markdown 扩展：脚注、GitHub 提示块、Front Matter 与目录

本节是 P1 扩展语法的回归夹具（实现与限制见 ADR 0050）。文档开头的 `---` 块是 YAML front matter：
它保持可编辑源码，Live Preview 显示为独立元数据卡片，导出 HTML/PDF 时用于文档标题（不进入正文；标题解析仅支持单行顶层 `title`，忽略尾随注释，三引号/块标量/未闭合引号不解析）。

### 脚注

正文引用[^note]与[^中文]以及再次引用[^note]；未定义引用[^missing]保持源码。

[^note]: 第一条脚注，支持 **粗体** 与 `code`。
    缩进续行仍属于同一条脚注。

[^中文]: 中文脚注，支持 CJK 标签与 **粗体**。

**该看到**：引用显示为可点击的上标数字链接（编号与导出渲染顺序一致：先按源码顺序编号正文引用，再按已编号标签顺序处理其首个定义内容中的引用并动态追加新标签；重复引用同号；未引用/重复定义及其内部引用保持未编号，编辑器显示 `*`/`•`，导出省略），点击后光标跳到定义行并露出源码；
定义行有独立背景与编号徽标，光标/选区进入定义行时徽标隐藏并显示精确的 `[^label]: ` 源码。
未定义引用、代码围栏/行内代码中的 `[^x]` 保持普通文本；表格单元格中的引用保持源码。
复制渲染文本时引用变为 `[n]`、定义前缀变为 `n. `（未引用/重复定义为 `• `，未编号引用变为 `*`）；复制源码保持逐字节一致。
导出 HTML 生成 `section.footnotes` 列表、编号链接与回链；PDF 生成上标编号并在文末列出脚注（可跨页，无回链/点击跳转）。
缩进续行支持空格/Tab（按 4 列制表位剥离，超出 4 列保留）；空定义 `[^empty]:` 仍解析引用并生成空脚注项；脚注内容中的嵌套引用会继续编号并渲染（循环引用复用编号）；标题内脚注引用以编号进入大纲/TOC/标题，脚注定义内标题不进入大纲/TOC/PDF 书签；多级容器（引用/列表/脚注内容内嵌套）标题的编号/slug 与根编号一致。
限制：标签不能含空白（MyGo 解析器规则）；重复定义只渲染第一条；未引用定义不进入导出脚注列表；PDF 脚注引用不可点击。

### GitHub 提示块

> [!NOTE]
> 提示块正文支持 **粗体**、`code` 与 [链接](https://example.com)。

> [!TIP]
> 小技巧。

> [!IMPORTANT]
> 重要信息。

> [!WARNING]
> 警告内容。

> [!CAUTION]
> 危险操作。

> [!UNKNOWN]
> 未知标记保持普通引用块。

**该看到**：五种提示块显示彩色左边框、图标与标题（Note/Tip/Important/Warning/Caution），正文继续按 Markdown 渲染；
光标/选区进入引用块时恢复精确的 `> [!KIND]` 源码与普通引用前缀。未知标记、嵌套引用、列表内引用、仅标记无正文（`> [!NOTE]`）、缩进代码标记（`>     [!NOTE]`）与代码围栏内标记保持普通引用/源码。
复制渲染文本时标记行变为 `│ Note` 等标题；复制源码保持原样。HTML 导出为 `div.markdown-alert.markdown-alert-<kind>` 与标题段落；PDF 绘制同色左边框与标题。

### 目录

[TOC]

**该看到**：独立成段的 `[TOC]`/`[toc]` 在 Live Preview 中就地显示由当前标题派生的目录（按级别缩进，空标题显示 `(empty heading)`，无标题显示 `No headings`）；
点击条目只滚动到对应标题，不移动选区、不改源码；标题变化后下一次投影自动更新；光标/选区进入该行时露出 `[TOC]` 源码。
代码围栏、引用块、列表项内的 `[TOC]` 不解析。复制渲染文本保留 `[TOC]` 源码。
标题内脚注引用以编号显示在目录标签中；脚注定义内标题不进入目录；重名标题与脚注内标题的 slug 顺序与渲染顺序一致。HTML 导出为 `nav.table-of-contents` 内部 `#anchor` 链接（与标题 id 及重名 `-1` 后缀一致）；PDF 导出为可点击的内部跳转条目（空标题锚点不可解析，仅显示文本）。

### 代码围栏内不解析

```markdown
> [!NOTE]
> 围栏内不是提示块。
[^note]: 围栏内不是脚注定义。
[TOC]
```

---

*该文件由当前实现同步维护（2026-12-25，含 ADR 0050/0051）；与 `docs/USER_MANUAL.md`、`docs/TESTING.md` 及各 ADR 一起作为回归语料与人工自检清单。*
