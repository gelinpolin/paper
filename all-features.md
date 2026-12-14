# Markdown 特性演示 / 回归自检

这份文档同时是**使用说明**和**渲染链路自检表**。
每一节都写清楚了「源码长什么样 / 渲染出来该是什么 / 出问题说明什么」，
所以 debug 时不用来回对照 —— 直接照着期望值核对即可。

> **怎么用**：`Ctrl+O` 打开 `examples/all-features.md`（就是这份文件）。
> 配套的图片在同目录的 `examples/` 下，用的是**相对路径**引用，
> 正好顺便验证图片解析。
>
> 交互提示：点任意一段 → 光标落进去，行内样式保持渲染态；
> 光标进入某个粗体 / 斜体 / 行内代码 / 链接时，它的 Markdown 标记才会原地出现。

---

## 1. 标题

ATX 标题，六级：

# 一级标题 H1
## 二级标题 H2
### 三级标题 H3
#### 四级标题 H4
##### 五级标题 H5
###### 六级标题 H6

Setext 标题（下面两行是 `===` 和 `---`）：

一级 Setext
===

二级 Setext
---

**该看到**：字重加粗、字号依次 28 / 21 / 17.5 / 15.75 / 14 / 14 px。
Setext 的 H1 和上面的 ATX H1 视觉上应当一致。
**注意**：H5/H6 和正文都是 14px，只靠字号区分不出来 —— 这是 gpui-base 的固定表
（`text/node.rs` 里 `rems(x).to_pixels(px(14.))`），不是设置没生效。

---

## 2. 段落与换行

这是一段普通正文。它会软换行成多行，但**渲染出来仍是一段** ——
换行不等于分段。

这一行的结尾我打了两个空格  
这一行紧跟上一行，渲染时应当另起一行（硬换行）。

段落之间用一个空行分隔。空行数量不敏感：一个空行、两个空行、
三个空行，效果都一样。

**该看到**：第 2 段内部有一个真正的换行；第 1、3 段各自是完整的一段。

---

## 3. 行内样式

**加粗** · *斜体* · ***粗斜体*** · ~~删除线~~ · `行内代码`
普通文字里的**加粗中文**和*斜体中文* —— 这一行专门用来测中文的字体与斜体。

组合起来：**加粗里有 `代码` 和*斜体***。

转义字符：`\*不是斜体\*`、`\# 不是标题`、`1\. 不是有序列表`。

**该看到**：五种植入样式各自生效。

**粗体 / 斜体到底能不能显示（实测结论）**：只看正文字体**有没有独立字面的字体文件**
—— gpui **既不做合成粗体，也不做合成斜体**：

- 每个字面一个文件（`X-Regular.ttf` / `X-Bold.ttf` / `X-Italic.ttf`）→ 正常生效。
  本机现成可用的：`Carlito`、`DejaVu Sans`、`Caladea`、`C059`。
- 字面全塞在一个**可变字体集合**（`.ttc` / variable font）里 → **粗体等于没设**。
  `Noto Sans CJK SC` 正是这种（`NotoSansCJK-VF.ttc`），所以拿它当正文时
  连**拉丁文**的粗体都不生效（实测：`**ABC**` 与 `ABC` 渲染逐像素相同）。
- 中文字体同理，而且更麻烦：系统自带的中文包（`Noto Sans CJK` 全系列）都是
  **可变 `.ttc`** —— 所有字面塞在一个文件里，粗体挑不出来；斜体更是根本没有
  （`fc-list :lang=zh | grep -i italic` 输出为空）。现在装的是**更纱黑体 SC**
  （`~/.local/share/fonts/sarasa-gothic-sc/`，Regular / Bold / Italic / BoldItalic
  四个字面**各自一个 `.ttf`**），正文设成 `Sarasa Gothic SC` 之后
  **中文粗体和斜体都生效**，拉丁文用的是它内置的 Inter。

**emoji / 缺字形**：正文没有的字形靠 `theme::text_fallbacks()` 的回退链兜住
（`Noto Color Emoji Bitmap` → `Noto Color Emoji` → `Noto Sans CJK SC` → `DejaVu Sans`）。
gpui **不会**自动去系统里找能画这个字的字体，不列回退链就是一片空白
—— emoji 之前整行渲染不出来、连宽度都没有，就是这个原因。

回退链里踩过的两条 gpui 内部规则（都在 `gpui-pre-wgpu/cosmic_text_system.rs`）：

- **字体映射不出 `m` 就被整个丢掉**（`load_family` 里的「坏字体」启发式）。
  纯符号、纯位图字体都中招，所以 `Noto Sans Symbols 2` 这类列了也没用。
- **彩色只支持 COLRv0 和 CBDT/CBLC 位图，不支持 COLRv1**；而且只有
  PostScript 名恰好是 `NotoColorEmoji` 的字体才会被要彩色字形。系统自带的
  `Noto-COLRv1.ttf` 两条都不满足，于是大部分 emoji 是空框、少数只剩单色轮廓。
  用 `bash tools/install-color-emoji.sh` 装一份位图版并补上 `m` 映射，
  重启应用就能看到**彩色** emoji。

---

## 4. 列表

### 无序列表

- 第一项
- 第二项
- 第三项

  段落之间要空两行才能在同一个列表项里续段

- 较长的项目写在一行里很长很长很长很长很长很长很长很长很长很长很长很长很长很长，用来验证软换行与项目符号的对齐关系是否正确。

### 有序列表

1. 第一步
2. 第二步
3. 第三步

### 任务列表

- [ ] 未完成的任务
- [x] 已完成的任务
- [ ] 第三条没做完

### 嵌套

- 外层 A
  - 内层 A1
  - 内层 A2
    - 内内层
- 外层 B

1. 有序外层
   1. 有序内层 1
   2. 有序内层 2

**该看到**：任务列表有真正的复选框（左边约 1.25 em 处）；
嵌套列表逐层缩进；`1.` / `2.` / `3.` 的编号存在（有序列表的编号是**文字**，
不是自动生成的，所以增删项时编号不会自己重排 —— 这是 Markdown 的既定行为）。

---

## 5. 引用

> 一级引用。上面这一行是左边框 + 竖线。
>
> 引用里可以有多个段落 —— 中间那个只有一个 `>` 的行就是引用内的分段。

>> 两级引用

> 引用里可以嵌套其它块：
>
> - 无序列表
> - 第二项
>
> ```rust
> // 甚至可以放代码块
> let x = 1;
> ```

**该看到**：左边框 + 16px 内边距（合计约 1.2 em，估算点击落点时按这个算）；
嵌套引用左边框变两层。

---

## 6. 分隔线

上面这一行下面应该有三条分隔线，分别用不同写法：

***

---

___

**该看到**：三条**长度一致**的细线。它们源码不同（`*` / `-` / `_`），
但渲染结果必须一致 —— 如果长度不一样，说明解析器把 `_` 当成了下划线。

---

## 7. 代码

### 行内

调用 `markdown::split_blocks()` 切分文档，返回 `Vec<Block>`。
变量名像 `x` `y` `i` 这样的短标识符在行内代码里应该等宽。

### 围栏代码块（带语言）

> **渲染态有语法高亮了**（0.7 起）：rgba 注释 / 字符串 / 数字 / 关键字 / 类型 /
> 函数名，以及 HTML 的标签名与属性名。支持 rust、python、js/ts、json、toml、
> yaml、sh、sql、html/xml、css 等；认不出的语言只保留底色，不会乱涂。
> 规则在 `src/highlight.rs`（纯函数，有单测）。

```rust
use std::collections::HashMap;

#[derive(Debug, Clone)]
pub struct Block {
    pub kind: BlockKind,
    pub range: std::ops::Range<usize>,
    pub source: String,
}

fn main() {
    let mut map: HashMap<String, usize> = HashMap::new();
    map.insert("块".to_string(), 42);
    // 中文注释：验证等宽字体里中文字符的宽度处理
    println!("{map:?}");
}
```

```python
def split_blocks(text: str) -> list[Block]:
    """按空行切分顶层块。"""
    blocks = []
    for chunk in text.split("\n\n"):
        if chunk.strip():
            blocks.append(Block(source=chunk))
    return blocks
```

```javascript
// JS：模板字符串、箭头函数、可选链
const pick = (o) => o?.blocks?.at(-1)?.source ?? '';
console.log(`块数：${pick(doc)}`);
```

```bash
# shell
cargo build --release 2>&1 | tail -80
ls -la src/*.rs | awk '{print $5, $9}'
```

```sql
SELECT block_kind, count(*) AS n
FROM blocks
WHERE range.start < range.end
GROUP BY block_kind
ORDER BY n DESC;
```

```json
{ "kind": "Heading", "level": 2, "range": { "start": 0, "end": 12 } }
```

没有语言标记的围栏：

```
plain fence, no language
  缩进也保留
```

用 `~~~` 而不是反引号的围栏（等价写法）：

~~~text
tilde fence works too
~~~

### 图表：```mermaid

**该看到**：下面各段都**不是代码块，是画出来的图**（纯 Rust 渲染，零 JS/Node）——
只有最后那段 `gantt` 是刻意的例外（上游没实现，按设计回退成代码块）。

**flowchart（流程图）** —— 13 种节点形状、边上标签、子图、样式类：

```mermaid
graph TD
  A[开始] --> B{判断}
  B -->|是| C[结束]
  B -->|否| D[重试]
  D --> B
  subgraph 子系统
    D --> E[日志]
  end
```

**sequence（时序图）** —— 参与者、消息、激活、loop / alt、notes：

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

**class（类图）** —— 属性、方法、继承、组合：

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

**ER（实体关系图）** —— 实体、属性、基数：

```mermaid
erDiagram
  用户 ||--o{ 订单 : 下单
  订单 ||--|{ 商品 : 包含
```

**state（状态图）** —— 状态、迁移、复合状态、fork/join：

```mermaid
stateDiagram-v2
  [*] --> 待机
  待机 --> 运行 : 启动
  运行 --> 待机 : 停止
  运行 --> [*] : 关闭
```

**写不出来会怎样** —— 下面这段是 `gantt`：

```mermaid
gantt
  title 项目排期
  dateFormat YYYY-MM-DD
  section 第一阶段
  需求 :a1, 2026-01-01, 10d
  设计 :a2, after a1, 7d
```

**该看到**：这一段**保持代码块的样子**，没有变成图。这不是 bug，是设计：
上游 `mermaid-render` 的 README 写着支持 10 种图，但它的解析器**实际只派发了
7 种**（flowchart / sequence / class / state / ER / timeline / mindmap）——
`gantt`、`pie`、`gitgraph` 的枚举变体在源码里存在，却从来没有分支去构造它们
（实测报 `unrecognized Mermaid diagram type 'gantt'`）。渲染失败时回退成代码块，
你至少看得到内容、能改。

**mindmap（思维导图）** —— 树形、不同形状的节点：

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

**timeline（时间线）**：

```mermaid
timeline
  title 版本演进
  0.1 : 块模型
  0.5 : 撤销栈
  0.7 : 字体与图表
```

**这一节的实现与边界**：

- 实现：`src/mermaid.rs` —— 上游 `render_diagram` 产出的是 SVG **片段**
  （没有根 `<svg>` / `xmlns` / `viewBox`），而 gpui 的 `ImageFormat::Svg` 走
  resvg、需要完整文档，所以这里补外壳；渲染结果按「源码 + 明暗」缓存，
  失败也缓存（`None`），免得每帧重算。
- **渲染不出来时回退成普通代码块**（语法不完整等），让你看得到源码去改 ——
  在编辑器里，源码永远比错误图有用。点图会进编辑态，改完 `Esc` 回到图。
- 配色跟着主题走（明暗自动换，背景透明），标签字体优先用正文字体族。
- **实测可用的 7 种**是 flowchart / sequence / class / ER / state / mindmap /
  timeline（每一种在本节里都有一张能跑的例子）。本节所有 mermaid 块都能重新
  渲一遍自检：`cd logic-tests && cargo run --example mermaid_doc_check`。
- ⚠️ **上游布局的两个已知瑕疵**（不是本项目的 bug，在我们这层改不动）：
  `mindmap` 的根节点会和子节点重叠；`timeline` 的标题会和节点标签叠在一起
  （实测标题 y=28、节点标签 y=30，同一行）。另外 mindmap 的文字会画到声明的
  画布之外 —— 这一条我们**已经在 `wrap_svg` 里撑开画布补掉了**（不然标签会被
  裁掉）。其余 5 种（flowchart / sequence / class / ER / state）观感正常。
- ⚠️ 用的是 [mermaid-render](https://crates.io/crates/mermaid-render) 0.10
  （2026-06 首发、纯 Rust 重写，dagre-rs 布局）。它比 mermaid.js 年轻得多，
  复杂图（大 flowchart、嵌套子图、甘特细节）可能不如官方好看；
  画不出来只会回退成代码块，不会丢内容。

### 缩进代码块（四个空格）

    这是缩进代码块。
    它和围栏的差别只在源码层面，渲染出来的观感应该一致。

**该看到**：代码块有独立的浅灰底色、等宽字体、13px；
**中文注释的字符宽度要对齐**（`的注释` 那行不能明显错位）；
`~~~` 和 `` ``` `` 等价。

**已知限制**：渲染态**没有逐 token 的语法配色**（见 README「已知限制」）。
纯黑白主题下这也是一种合理风格。

---

## 8. 表格

| 组件 | 用途 | 关键约束 |
| --- | :--- | ---: |
| `TextView` | 渲染态：只读的 Markdown 渲染器 | 没有 insert / 光标 API |
| `Textarea` | 编辑态：自动增高、软换行的真输入框 | 没有语法高亮 |
| `TitleBar` | 顶部标题栏，自带拖拽和窗口按钮 | 与侧栏开关分工 |

对齐方式一行一个：`:---` 左对齐、`---` 默认（左）、`---:` 右对齐、
`:---:` 居中。上面那张表第二列左对齐、第三列右对齐。

单元格里的转义竖线：`a \| b` 应该显示成 `a | b` 而不是分列。
单元格内可以放行内样式：`**粗**`、`*斜*`、`[链接](https://example.com)`。

**编辑方式**：点进单元格就在原位编辑该格，整张表不会变成源码——未选中的单元格仍显示行内渲染结果。
`Tab` / `Shift+Tab` 切换单元格，最后一格按 `Tab` 追加一行；
`Enter` 跳到下方同列单元格（最后一行时追加一行），`Shift+Enter` 在格内插入 `<br>` 换行；
`Cmd/Ctrl+Enter` 在当前行下方插入一行，`Cmd/Ctrl+Shift+Backspace` 删除当前行，`Escape` 返回编辑器。
表格上方有 `+ Row` / `+ Column` / `Delete row` / `Delete column`；右键单元格还有上/下插入行、
左/右插入列、删除表格以及列对齐（Default / Left / Center / Right）。

**该看到**：表头有底色、单元格之间有边框、第三列右对齐。
行数多时表格区域可滚动。编辑时 Markdown 竖线消失，单元格里仍然是行内渲染态。

---

## 9. 图片

这是相对路径的图片（`examples/4db7f48fdce6da65b6858badcf29b076612473703.jpg`），
路径是相对于**本文档所在目录**解析的：

![人物照片：好用才是硬道理](4db7f48fdce6da65b6858badcf29b076612473703.jpg)

带标题的图片（标题悬停时显示）：

![金色头发的卡通头像](HSte76faEAAygCb.jpg "金色头发的卡通头像：验证图片标题")

带链接的图片（点击会打开链接）：

[![黑发卡通头像](HSwIYRAakAAVLLq.jpg)](https://example.com)

图片独占一行时的样子（应该居中显示）：

![微笑的金发卡通头像](gradient-bar.jpg)

内嵌图片（`data:` URL，图片数据直接写在 Markdown 里，
不依赖任何外部文件 —— 用来验证「文档自带图片」的场景）：

![内嵌图片](data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==)

宽高可以被指定（HTML 形式，只认 `<img>` 标签）：

<img src="HSte76faEAAygCb.jpg" width="200" alt="指定宽度 200">

找不到的图片（文件不存在，**应该优雅地显示成占位而不是崩掉**）：

![这张图不存在](no-such-file.png)

**该看到**：前四张图真的显示出来，且**宽高比正确**（头像不能变成椭圆）；
`data:` 内嵌图是一个 1×1 的极小点；找不到的那张显示为占位或 alt 文本，
**不影响其它内容继续渲染**。

---

## 10. 链接

行内链接：[CommonMark 规范](https://spec.commonmark.org/)。

带标题的链接：[GitHub](https://github.com "一个代码托管站")。

引用式链接（引用定义在下面）：[GPUI].

自动链接：<https://gpui.rs> 和 <someone@example.com>。

裸 URL（GFM 扩展）：https://example.com/a/b?c=d&e=f

**该看到**：链接是**黑字 + 下划线**（不是蓝色 —— 黑白主题刻意去掉了彩色），
鼠标悬停有反馈。

[GPUI]: https://github.com/zed-industries/zed "Zed 的 GUI 框架"

---

## 11. HTML

行内 HTML：<kbd>Ctrl</kbd> + <kbd>Alt</kbd> + <kbd>B</kbd>、
<abbr title="HyperText Markup Language">HTML</abbr>、
<sup>上标</sup>、<sub>下标</sub>、<mark>高亮</mark>。

块级 HTML：

<details>
<summary>点我展开</summary>

里面的内容在 Markdown 解析后仍然可见。

</details>

<div align="center">
  这一行是居中的（如果渲染器支持 HTML 属性的话）
</div>

<!-- 这是一段 HTML 注释，应该完全不可见 -->

**该看到**（实测口径，别再照着「应该」猜）：

- **HTML 注释完全不显示** ✅（`<!-- … -->` 不出现哪怕一个字符）。
- 行内标签：`<mark>` **高亮生效**（还能用 `color=` / `style="background-color:…"` 改色）；
  其余 `<kbd>` / `<sup>` / `<sub>` / `<abbr>` 的**标签会被去掉、只留正文** ——
  gpui-base 的行内白名单只有 `b/strong/i/em/u/s/del/code/mark/a/img`，
  没有行内扩展点，本项目改不动。想要上下标得在上游加这两种 `TextMark`。
- 块级 `<div align="center">` **真的居中**：`align=` 与 `style="text-align:…"` 都认，
  由本项目在**块**这一层落成 `TextAlign`（`markdown::block_align`）。
  行内属性里 `color` / `background-color` 是 gpui-base 自己支持的。
- `<details>` / `<summary>` 只是普通段落，**不会折叠** —— 折叠需要交互状态，
  而渲染态的 `TextView` 是静态的。

---

## 12. 特殊字符与转义

需要反斜杠转义的字符：

```
\* # + - . ! [ ] ( ) { } | < > & _
```

反引号本身：`` 用双反引号包住 ` 反引号 ``

转义的行内码：`\*` 放在行内代码里会原样显示。

实体：`&amp;` → & · `&lt;` → < · `&gt;` → > · `&copy;` → © · `&hellip;` → …

**该看到**：上面代码块里的符号全部原样出现（不会变成 Markdown 语法）；
双反引号里能正常显示单个反引号；实体被替换成符号。

---

## 13. 长文本与边界情况

这是一段很长的中文，用来验证**软换行 + 点击落点估算**在多行场景下是否准确。
Typora 的核心体验是「看起来像 Word、存下来是 Markdown」，所以长段落必须能正确折行，
而且点击时落点要落在你点的那个字附近，而不是被夹到行尾。

English mixed with 中文 and some verylongunbreakablewordthatcantwrapatall plus 数字 1234567890.
这里也混了 `行内代码` 和 **加粗** 和 [链接](https://example.com)。

段落末尾紧跟一个没有空行的下一段 —— 这两行属于**同一个块**：

第一行
第二行

上面那个块内部是软换行，点击时两行都应该能正确定位。

---

## 14. 编辑链路自检

这一节不是 Markdown 特性，是用来验「点一块进编辑」那条链路的。

1. 点上面任意一段 → 那一段**不会整段变源码**；粗体/斜体/行内代码/链接继续按渲染态显示
2. 只有光标（或选区）所在的那个行内元素才露出 `**` / `*` / `` ` `` / `](url)` 标记
3. 光标应该落在**你点的位置附近**；进入块后再点，块内命中是精确的
4. 改两个字，按 `Esc` → 回到渲染态，改动生效
5. 在块**中间**按 `Ctrl+Enter` → 真的裂成两块，且第二块保持原类型：
   段落裂成两段、列表裂成两个列表、引用裂成两个引用、
   代码块**闭合旧围栏再重开**（info 串保留）变成两个代码块
6. 在块**末尾**、或光标停在 ``` 围栏行上时按 `Ctrl+Enter` → 后面新起一个空段落，光标进去
7. 在**列表项**末尾按 `Enter` → 自动续出下一个条目（符号照抄、编号 +1、任务重置、
   缩进与引用层保留）；在**空条目**上再按一次 `Enter` → 结束列表，光标落到新段落里
8. 在**引用**里按 `Enter` → 引用内的新段落（`>` 空行 + `> `），引用不被打断
9. 在**代码块**里按 `Enter` → 就是普通换行（不会往代码里塞任何标记）
10. 上面 5~9 的每一次操作，按**一次** `Ctrl+Z` 都应该完整退回去
   （回车产生的「换行 + 标记」是**一条**撤销记录，不是两条）
11. 选中几个字，点两次斜体按钮 → 应该是 `*x*` → `x`，不会越包越多
12. 在渲染态拖选几个字 → 能选中，`Ctrl+C` 能复制
13. 拖窗口边缘缩放、或拖标题栏移动窗口 → 正文里**不该**冒出选区
14. 点侧栏「大纲」里的任意一条 → 视口滚到那个标题，**且那一块不会变成源码**
15. 把文档滚到底 → 右侧应该有一条**常显**的灰色滚动条

---

## 15. 已知不支持

列在这里是为了避免误判成 bug：

| 写法 | 状态 | 为什么 |
| --- | --- | --- |
| 数学公式 `$…$` | 当普通文字渲染 | 要真正的公式排版得带一个 TeX 引擎（或把公式交给外部渲染成 SVG）。不是「顺手就能加」的量级 |
| 脚注 `[^1]` | 当普通文字渲染 | 引用在**行内**、定义在别的块里；而本项目拿不到行内扩展点（同第 11 节的上标问题） |
| 行内 HTML 的 `sup` / `sub` / `kbd` 样式 | 标签被丢掉，只留正文 | gpui-base 的行内白名单里没有它们，且没有行内扩展点 |
| `<details>` 折叠 | 只是普通段落 | 折叠要交互状态，渲染态 `TextView` 是静态的 |

已经补上的四项（曾经列在这张表里）：

- **渲染态代码高亮** —— `highlight` 模块按语言着色（注释 / 字符串 / 数字 / 关键字 /
  类型 / 函数名 / 标签属性），接在 `TextView::shared_code_block_highlighter` 上。
  是「扫一眼能看出结构」的级别，不是 IDE 级语义着色。
- **标题锚点跳转** —— 渲染态里点 `[文字](#锚点)` 会跳到那个标题（复用大纲的滚动链路），
  中文字面标题、英文 slug、percent 编码三种写法都认。
- **Mermaid 图表** —— ```mermaid 围栏会被渲染成真的图（见第 7 节）。
  之前判断「做不了」是因为只想到 mermaid.js；`mermaid-render` 是纯 Rust
  重写的解析 + dagre 布局 + SVG 渲染，才让这件事成立。
  代价是它很年轻（2026-06 首发），复杂图效果可能不如官方。
- **emoji 短代码** —— 编辑态里敲完 `:tada:` 的收尾冒号，源码里**就地**变成 🎉
  （约 150 个常见名字：`:smile:` `:heart:` `:thumbsup:` `:+1:` `:rocket:` `:cat:` …，
  大小写不敏感）。做的是**输入即替换**而不是渲染时替换：渲染时替换会让
  「渲染文本 ↔ 源码」的字节对应整体错位（点击落点、渲染态选区复制、撤销栈的
  绝对偏移都靠它）；输入即替换则源码真的变了，对应关系永远成立，而且和刚才敲的
  字符合并成**一次**撤销 —— 按一次 Ctrl+Z 退掉的是整个 `:tada:`。
  认不出来或 `12:30:` 这类冒号巧合一律原样保留，不会误替换。
