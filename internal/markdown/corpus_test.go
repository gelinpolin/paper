package markdown_test

import (
	"os"
	"strings"
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
	"github.com/gelinpolin/paper/internal/projection"
)

// The repository's all-features.md is the kernel's regression net: every block
// construct K1 adds must be found in it, every marker must stay inside the
// source, and projecting it must never change a byte.
func TestCorpusAllFeatures(t *testing.T) {
	raw, err := os.ReadFile("../../all-features.md")
	if err != nil {
		t.Fatalf("the fixture is missing: %v", err)
	}
	src := string(raw)

	d := markdown.Parse(src)
	if d.Src() != src {
		t.Fatal("the parsed document does not hold the source")
	}

	counts := make(map[markdown.Kind]int)
	for _, n := range d.Nodes() {
		counts[n.Kind]++
		if n.Start < 0 || n.End > len(src) || n.Start > n.End {
			t.Fatalf("%s node outside the source: %d..%d", n.Kind, n.Start, n.End)
		}
		for _, m := range n.Markers {
			if m.Start < 0 || m.End > len(src) || m.Start > m.End {
				t.Fatalf("%s marker outside the source: %+v", n.Kind, m)
			}
		}
	}

	if counts[markdown.Quote] < 3 {
		t.Fatalf("%d quotes, want at least 3: %v", counts[markdown.Quote], counts)
	}
	if counts[markdown.Task] < 3 {
		t.Fatalf("%d task items, want at least 3: %v", counts[markdown.Task], counts)
	}
	if counts[markdown.ThematicBreak] < 3 {
		t.Fatalf("%d thematic breaks, want at least 3: %v", counts[markdown.ThematicBreak], counts)
	}
	if counts[markdown.InlineHTML] < 10 {
		t.Fatalf("%d inline HTML tags, want at least 10: %v", counts[markdown.InlineHTML], counts)
	}
	if counts[markdown.HTMLComment] < 1 {
		t.Fatalf("%d HTML comments, want at least 1: %v", counts[markdown.HTMLComment], counts)
	}
	if counts[markdown.HTMLBlock] < 3 {
		t.Fatalf("%d raw HTML blocks, want at least 3: %v", counts[markdown.HTMLBlock], counts)
	}
	if counts[markdown.HardBreak] < 1 {
		t.Fatalf("%d hard breaks, want at least 1: %v", counts[markdown.HardBreak], counts)
	}
	if counts[markdown.Strikethrough] < 1 {
		t.Fatalf("%d strikethrough spans, want at least 1: %v", counts[markdown.Strikethrough], counts)
	}
	if counts[markdown.FootnoteRef] < 3 || counts[markdown.FootnoteDefinition] < 2 {
		t.Fatalf("footnotes missing from the fixture: %v", counts)
	}
	if counts[markdown.Frontmatter] != 1 || counts[markdown.TOC] < 1 {
		t.Fatalf("front matter or TOC missing from the fixture: %v", counts)
	}
	alerts := 0
	for _, n := range d.Nodes() {
		if n.Kind == markdown.Quote && n.Alert != "" {
			alerts++
		}
	}
	if alerts < 5 {
		t.Fatalf("%d alert quotes, want at least 5", alerts)
	}
	for _, o := range d.Outline() {
		if strings.Contains(o.Text, "该文件由当前实现") {
			t.Fatalf("footer became a heading: %+v", o)
		}
	}

	var setext1, setext2, unchecked, checked, section5, section6 bool
	section6At := strings.Index(src, "## 6. 分隔线")
	for _, n := range d.Nodes() {
		switch n.Kind {
		case markdown.Quote:
			if strings.Contains(src[n.Start:min(n.End, n.Start+64)], "一级引用") {
				section5 = true
			}
		case markdown.Task:
			if n.Checked {
				checked = true
			} else {
				unchecked = true
			}
		case markdown.Heading:
			if !n.Setext {
				continue
			}
			if n.Level == 1 {
				setext1 = true
			}
			if n.Level == 2 {
				setext2 = true
			}
		case markdown.ThematicBreak:
			if section6At >= 0 && n.Start > section6At {
				section6 = true
			}
		}
	}
	for name, ok := range map[string]bool{
		"section 5 quote":          section5,
		"section 1 setext H1":      setext1,
		"section 1 setext H2":      setext2,
		"section 4 unchecked task": unchecked,
		"section 4 checked task":   checked,
		"section 6 rule":           section6,
	} {
		if !ok {
			t.Fatalf("%s is missing from the fixture", name)
		}
	}

	// Section 11 is the K2b corpus: every inline tag form, one comment block
	// and the raw blocks that stay source. Section 2 holds the two-space hard
	// break. The markers must cover exactly those bytes, and a raw block must
	// have none at all.
	section11 := strings.Index(src, "## 11. HTML")
	section12 := strings.Index(src, "## 12. 特殊字符与转义")
	section2 := strings.Index(src, "## 2. 段落与换行")
	section3 := strings.Index(src, "## 3. 行内样式")
	if section2 < 0 || section3 < 0 || section11 < 0 || section12 < 0 {
		t.Fatal("the fixture's section boundaries are missing")
	}
	tags := make(map[string]int)
	var commentBlock, rawBlock, hardBreak bool
	for _, n := range d.Nodes() {
		switch n.Kind {
		case markdown.InlineHTML:
			if n.Start >= section11 && n.End <= section12 {
				tags[n.Text]++
				if len(n.Markers) != 1 || n.Markers[0] != (markdown.Range{Start: n.Start, End: n.End}) {
					t.Fatalf("section 11 tag %q is not hidden as one range: %+v", n.Text, n.Markers)
				}
			}
		case markdown.HTMLComment:
			if n.Start >= section11 && n.End <= section12 {
				commentBlock = n.Block && len(n.Markers) == 1
			}
		case markdown.HTMLBlock:
			if n.Start >= section11 && n.End <= section12 {
				rawBlock = len(n.Markers) == 0
			}
		case markdown.HardBreak:
			if n.Start >= section2 && n.End <= section3 {
				m := n.Markers[0]
				if src[m.Start:m.End] == "  " {
					hardBreak = true
				}
			}
		}
	}
	for _, tag := range []string{"<kbd>", "</kbd>", `<abbr title="HyperText Markup Language">`, "</abbr>",
		"<sup>", "</sup>", "<sub>", "</sub>", "<mark>", "</mark>"} {
		if tags[tag] == 0 {
			t.Fatalf("section 11 is missing %q: %v", tag, tags)
		}
	}
	for name, ok := range map[string]bool{
		"section 11 comment block":  commentBlock,
		"section 11 raw HTML block": rawBlock,
		"section 2 hard break":      hardBreak,
	} {
		if !ok {
			t.Fatalf("%s is missing from the fixture", name)
		}
	}

	res := projection.Build(d, nil, projection.RevealSpan)
	if len(res.Replacements) == 0 {
		t.Fatal("the fixture projects no replacements")
	}
	for _, r := range res.Replacements {
		if r.Start < 0 || r.End > len(src) || r.Start >= r.End {
			t.Fatalf("replacement %+v outside the source", r)
		}
		switch r.Text {
		case "│ ", "☐ ", "☑ ":
			t.Fatalf("replacement %+v is still a glyph, not a control or border", r)
		}
	}
	for i := 1; i < len(res.Replacements); i++ {
		if res.Replacements[i].Start < res.Replacements[i-1].End {
			t.Fatalf("replacements %d and %d overlap", i-1, i)
		}
	}
	if len(res.QuoteBars) == 0 {
		t.Fatal("section 5's quotes project no bars")
	}
	if len(res.TaskBoxes) == 0 {
		t.Fatal("section 4's tasks project no boxes")
	}
	for _, b := range res.QuoteBars {
		if b.Start < 0 || b.End > len(src) || b.Start >= b.End {
			t.Fatalf("quote bar %+v outside the source", b)
		}
	}
	for _, b := range res.TaskBoxes {
		if b.Start < 0 || b.End > len(src) || b.Start+3 > b.End {
			t.Fatalf("task box %+v outside the source", b)
		}
		if box := src[b.Start:b.End]; box[0] != '[' || box[2] != ']' {
			t.Fatalf("task box bytes %q", box)
		}
	}
	spans := make([]markdown.Range, 0, len(res.Replacements)+len(res.QuoteBars)+len(res.TaskBoxes))
	for _, r := range res.Replacements {
		spans = append(spans, markdown.Range{Start: r.Start, End: r.End})
	}
	for _, b := range res.QuoteBars {
		spans = append(spans, markdown.Range{Start: b.Start, End: b.End})
	}
	for _, b := range res.TaskBoxes {
		spans = append(spans, markdown.Range{Start: b.Start, End: b.End})
	}
	for i := 0; i < len(spans); i++ {
		for j := i + 1; j < len(spans); j++ {
			if spans[i].Start < spans[j].End && spans[j].Start < spans[i].End {
				t.Fatalf("projected spans %+v and %+v overlap", spans[i], spans[j])
			}
		}
	}
	for _, rule := range res.Rules {
		if rule.Line < 0 || rule.Line > d.LineOf(len(src)) {
			t.Fatalf("rule on line %d outside the document", rule.Line)
		}
	}

	// Reveal each block construct in turn: projecting the whole corpus with a
	// caret in it must stay correct and must not panic.
	for _, n := range d.Nodes() {
		switch n.Kind {
		case markdown.Quote, markdown.Task, markdown.ThematicBreak, markdown.Heading,
			markdown.InlineHTML, markdown.HTMLComment, markdown.HTMLBlock,
			markdown.HardBreak, markdown.Entity:
			caret := n.Start
			projection.Build(d, []projection.Selection{{Anchor: caret, Head: caret}}, projection.RevealSpan)
		}
	}

	if string(raw) != src {
		t.Fatal("the source bytes changed")
	}
}
