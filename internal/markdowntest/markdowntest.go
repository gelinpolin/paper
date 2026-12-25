// Package markdowntest supplies deterministic Markdown sources and awkward
// constructs to the parser and projection tests.
//
// It is test support only: production code does not import it. Source builds
// a document of roughly a requested size for benchmarks and the large-document
// test, and Seeds is the fuzz seed table shared by both packages, so a
// construct that breaks the parser is also tried against the projection.
package markdowntest

import (
	"fmt"
	"strings"
)

// Seed is one named source for a fuzz corpus.
type Seed struct {
	Name string
	Src  string
}

// Size names one benchmark document size.
type Size struct {
	Name  string
	Bytes int
}

// Sizes are the benchmark document sizes: about 1 KB, 100 KB and 1 MB.
var Sizes = []Size{
	{Name: "1KB", Bytes: 1 << 10},
	{Name: "100KB", Bytes: 100 << 10},
	{Name: "1MB", Bytes: 1 << 20},
}

// Seeds returns the awkward constructs the fuzz targets start from. They are
// spelled the way source reaches the parser: invalid UTF-8, NUL and lone CR
// included, because a file opened on disk is only a byte string.
func Seeds() []Seed {
	return []Seed{
		{Name: "empty", Src: ""},
		{Name: "just-newline", Src: "\n"},
		{Name: "just-crlf", Src: "\r\n"},
		{Name: "lone-cr", Src: "a\rb\rc\r"},
		{Name: "mixed-endings", Src: "# H\r\n\r\npara\rnext\nlast\n"},
		{Name: "invalid-utf8", Src: "a\xff\xfe b\n\n- \x80 item\n\n# \xc3\n"},
		{Name: "nul", Src: "a\x00b\n\n# \x00 heading\n\n- [ ] \x00\n"},
		{Name: "atx-heading", Src: "# One\n\n## Two ##\n\n###### Six ######\n\n####### seven\n"},
		{Name: "atx-closing", Src: "## Title ###\n\n### ###\n\n###not\n"},
		{Name: "setext", Src: "Title\n=====\n\nSub\n---\n\n> quoted\n> ---\n"},
		{Name: "thematic-break", Src: "***\n\n- - -\n\n___\n\n- ***\n\n> ***\n"},
		{Name: "fence", Src: "```go\nfmt.Println(\"hi\")\n```\n\n~~~~\nunclosed\n"},
		{Name: "fence-nested", Src: "> ```\n> code\n> ```\n\n- ```\n  x\n  ```\n"},
		{Name: "fence-crlf", Src: "```\r\nline\r\n```\r\n"},
		{Name: "fence-marker-in-body", Src: "```\n``` not a close\n```\n"},
		{Name: "indented-code", Src: "    code\n    more\n\ntext\n"},
		{Name: "table", Src: "| a | b |\n| --- | ---: |\n| 1 | 2 |\n\nPara\n| no | table |\n"},
		{Name: "table-escaped", Src: "| a \\| b | `c|d` |\n| :--- | ---: |\n| x | y |\n"},
		{Name: "table-crlf", Src: "| a | b |\r\n| --- | --- |\r\n| 1 | 2 |\r\n"},
		{Name: "quote", Src: "> one\n> two\n>\n> > nested\n\nlazy\n> lazy cont\n"},
		{Name: "quote-in-list", Src: "- > q\n  > cont\n\n1. > q2\n   > ---\n"},
		{Name: "quote-deep", Src: ">>> deep\n\n   > indented\n\n> - [ ] task in quote\n"},
		{Name: "bare-quote", Src: ">"},
		{Name: "bare-quote-newline", Src: ">\n"},
		{Name: "lone-cr-quote", Src: ">\r\r>0"},
		{Name: "setext-heading-starts-with-hash", Src: "#\xe4\n\xb8\r-"},
		{Name: "setext-literal-hash", Src: "#a\n-\n"},
		{Name: "lists", Src: "- one\n* two\n+ three\n\n1. a\n2) b\n\n- outer\n  - inner\n    - deepest\n"},
		{Name: "list-tabs", Src: "-\tone\n\t- two\n\n1.\tordered\n"},
		{Name: "task", Src: "- [ ] open\n- [x] done\n- [X] upper\n1. [ ] ordered\n- [ ]\n"},
		{Name: "task-edge", Src: "- [ ]no-space\n- [y] not a task\n- [ ]  two spaces\n- [ ]\ttab\n"},
		{Name: "images", Src: "![alt](pic.png)\n\n![alt](pic.png \"title\")\n\n[![alt](pic.png)](https://x)\n\nA ![inline](p.png) image.\n"},
		{Name: "image-crlf", Src: "![alt](pic.png)\r\n\r\ntext\r\n"},
		{Name: "image-weird", Src: "![cjk 图](图.png \"标题\")\n\n![](empty.png)\n\n![a](<with space.png>)\n"},
		{Name: "inline-html", Src: "a <kbd>Ctrl</kbd> b <abbr title=\"x\">A</abbr> <sup>1</sup> and <b>bold</b>\n"},
		{Name: "html-source-only", Src: "<svg><text>hi</text></svg> after **b**\n\n<img src=\"x\">\n\n<br>\n\n<video><source src=\"v\"></video>\n"},
		{Name: "html-blocks", Src: "<div>\nraw\n</div>\n\n<details><summary>s</summary>\nbody\n</details>\n"},
		{Name: "comments", Src: "a <!-- inline --> b\n\n<!-- block\ncomment -->\n\n- <!-- after item -->\n\n> <!-- in quote -->\n"},
		{Name: "hard-breaks", Src: "two spaces  \nnext\n\nbackslash\\\nnext\n\n> quote  \n> next\n\nend  "},
		{Name: "entities", Src: "&amp; &lt; &gt; &copy; &#38; &#x26; &bogus; &amp;amp;\n\n[&amp;](https://x?a=1&amp;b=2)\n"},
		{Name: "entity-escape", Src: "\\&amp; and `&amp;` and [&amp;](https://x)\n\n<https://x?a=1&amp;b=2>\n"},
		{Name: "links", Src: "[a](https://x) [b](<https://x y>) [c](/rel \"t\") [d][ref]\n\n[ref]: /dest\n\n<https://x> <a@b.c> https://bare.example www.example.com a@b.co\n"},
		{Name: "links-broken", Src: "[open]( \n\n[open][missing]\n\n[text] (not)\n\n[unclosed\n"},
		{Name: "definition", Src: "[a]: /one\n[b]: /two \"title\"\n\n> [c]: /three\n\n- [d]: /four\n"},
		{Name: "definition-edge", Src: "[a]: /one\n[a]: /two\n\n```\n[b]: /fenced\n```\n"},
		{Name: "cjk", Src: "# 标题\n\n**粗体**和*斜体*，中文标点。\n\n- 项目一\n- 项目二\n\n> 引用\n"},
		{Name: "emoji", Src: "emoji 👩🏽‍💻 and © and combining e\u0301\n\n- 👨‍👩‍👧‍👦 family\n"},
		{Name: "escapes", Src: "\\*not italic\\* \\# heading \\[x\\] \\`code\\` \\\\ backslash\n\n`\\*` and `` ` ``\n"},
		{Name: "emphasis", Src: "**bold *nested* bold** _it_ ***both*** ****x**** a_b * * *\n\n**unclosed\n"},
		{Name: "deep-nesting", Src: strings.Repeat(">", 40) + " deep\n\n" + strings.Repeat("- ", 20) + "x\n"},
		{Name: "long-line", Src: strings.Repeat("word **bold** 中文 [link](https://x)  \n", 200)},
		{Name: "footnote-empty", Src: "x[^a]\n\n[^a]:\n\n> y[^b]\n\n[^b]:   \n"},
		{Name: "footnote-tabs", Src: "x[^a]\n\n[^a]: line\n\tcont\n  \tcont2\n\t\tmore\n"},
		{Name: "footnote-nested", Src: "x[^a]\n\n[^a]: see[^b]\n\n[^b]: B\n"},
		{Name: "alert-lone", Src: "> [!NOTE]\n\n> [!NOTE]\n>\n\n>     [!NOTE]\n> body\n"},
		{Name: "frontmatter-ext", Src: "---\ntitle: \"Foo\" # c\n---\n\n# H\n"},
		{Name: "toc-ext", Src: "[TOC]\n\n# Title[^a]\n\n[^a]: note\n"},
	}
}

// Source returns deterministic, realistic Markdown of at least size bytes. It
// cycles through headings, paragraphs, lists, tasks, quotes, fenced code,
// tables, block images and rules, so a benchmark measures the mix a document
// actually has rather than one repeated construct. Blocks are appended whole,
// so the result can exceed size by the length of the last block.
func Source(size int) string {
	if size < 0 {
		size = 0
	}
	var b strings.Builder
	b.Grow(size + 1024)
	for i := 0; b.Len() < size; i++ {
		switch i % 7 {
		case 0:
			fmt.Fprintf(&b, "## Section %d\n\n", i+1)
			fmt.Fprintf(&b, "A paragraph with **bold**, *italic*, `code`, and a [link](https://example.com/%d).\n", i+1)
			fmt.Fprintf(&b, "A second line with CJK 中文测试, an entity &amp;, and an inline <kbd>tag</kbd>.  \n")
			fmt.Fprintf(&b, "A hard break ends this paragraph.\n\n")
		case 1:
			fmt.Fprintf(&b, "- bullet one, item %d\n- bullet two with **bold**\n  - nested item\n", i+1)
			fmt.Fprintf(&b, "- [ ] open task %d\n- [x] done task\n\n", i+1)
			fmt.Fprintf(&b, "1. ordered one\n2. ordered two\n\n")
		case 2:
			fmt.Fprintf(&b, "> A quote line %d\n> another quote line\n>\n> > nested quote\n\n", i+1)
			fmt.Fprintf(&b, "Text after the quote with a [reference][ref%d] and a bare https://example.com/%d.\n\n", i+1, i+1)
			fmt.Fprintf(&b, "[ref%d]: /dest/%d\n\n", i+1, i+1)
		case 3:
			fmt.Fprintf(&b, "```go\nfunc f%d() int { return %d }\n```\n\n", i+1, i+1)
			fmt.Fprintf(&b, "~~~\nplain fence %d\n~~~\n\n", i+1)
		case 4:
			fmt.Fprintf(&b, "| Name | Value | Note |\n| --- | ---: | :--- |\n")
			fmt.Fprintf(&b, "| alpha | %d | first |\n| beta | %d | second |\n\n", i+1, i+2)
		case 5:
			fmt.Fprintf(&b, "![diagram](images/diagram-%d.png \"diagram\")\n\n", i+1)
			fmt.Fprintf(&b, "---\n\n")
		case 6:
			fmt.Fprintf(&b, "### Sub %d\n\n", i+1)
			fmt.Fprintf(&b, "A last paragraph with _emphasis_, ***both***, an <!-- comment -->, and a hard\\\nbreak.\n\n")
		}
	}
	return b.String()
}
