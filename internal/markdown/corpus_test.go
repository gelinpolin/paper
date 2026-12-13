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
		case markdown.Quote, markdown.Task, markdown.ThematicBreak, markdown.Heading:
			caret := n.Start
			projection.Build(d, []projection.Selection{{Anchor: caret, Head: caret}}, projection.RevealSpan)
		}
	}

	if string(raw) != src {
		t.Fatal("the source bytes changed")
	}
}
