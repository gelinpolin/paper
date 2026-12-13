package markdown_test

import (
	"reflect"
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
)

// A setext heading hides its underline line, newline included; a selection on
// the title or the underline reaches the heading block and shows it again.
func TestSetextHeading(t *testing.T) {
	for _, tc := range []struct {
		name  string
		src   string
		level int
		want  markdown.Range
	}{
		{"equals", "Title\n===\n", 1, markdown.Range{Start: 6, End: 10}},
		{"dashes", "Title\n---\n", 2, markdown.Range{Start: 6, End: 10}},
		{"two title lines", "Title\ncontinues\n===\n", 1, markdown.Range{Start: 16, End: 20}},
		{"no final newline", "Title\n===", 1, markdown.Range{Start: 6, End: 9}},
		{"cjk", "标题\n===\n", 1, markdown.Range{Start: 7, End: 11}},
		{"inside a quote", "> Title\n> ---\n", 2, markdown.Range{Start: 8, End: 14}},
		{"inside a list item", "- Title\n  ---\n", 2, markdown.Range{Start: 8, End: 14}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := markdown.Parse(tc.src)
			var h *markdown.Node
			for i := range d.Nodes() {
				if d.Nodes()[i].Kind == markdown.Heading {
					h = &d.Nodes()[i]
				}
			}
			if h == nil {
				t.Fatal("no heading")
			}
			if !h.Setext || h.Level != tc.level {
				t.Fatalf("heading setext=%v level=%d", h.Setext, h.Level)
			}
			if len(h.Markers) != 1 {
				t.Fatalf("markers %+v", h.Markers)
			}
			m := h.Markers[0]
			if m != tc.want {
				t.Fatalf("marker %+v, want %+v", m, tc.want)
			}
			if m.End > len(tc.src) || m.Start >= m.End {
				t.Fatalf("marker %+v outside %q", m, tc.src)
			}
			if h.End < m.End-1 || h.BlockEnd < m.End-1 {
				t.Fatalf("heading end %d block end %d do not reach the underline", h.End, h.BlockEnd)
			}
		})
	}
}

// A thematic break is never mistaken for a setext underline, and an underline
// is never a thematic break.
func TestSetextAndThematicBreakAreDistinct(t *testing.T) {
	setext := markdown.Parse("Title\n---\n")
	if got := summariesOf(setext, markdown.ThematicBreak); len(got) != 0 {
		t.Fatalf("a setext underline became a rule: %v", got)
	}
	rule := markdown.Parse("---\n")
	if got := summariesOf(rule, markdown.ThematicBreak); !reflect.DeepEqual(got, []string{"0:[0:4]"}) {
		t.Fatalf("rule markers %v", got)
	}
	for _, n := range rule.Nodes() {
		if n.Kind == markdown.Heading {
			t.Fatal("a lead-in rule became a heading")
		}
	}
	after := markdown.Parse("text\n\n---\n")
	if got := summariesOf(after, markdown.ThematicBreak); len(got) != 1 {
		t.Fatalf("a rule after a blank line is not a rule: %v", got)
	}
}
