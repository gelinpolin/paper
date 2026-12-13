package projection_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
	"github.com/gelinpolin/paper/internal/projection"
)

func texts(rs []projection.Replacement) string {
	parts := make([]string, 0, len(rs))
	for _, r := range rs {
		parts = append(parts, r.Text)
	}
	return strings.Join(parts, "|")
}

// A quote is one block construct, so a caret anywhere in it reveals every one
// of its line prefixes, as ADR 0004 does for a block. Outside the quote they
// all hide.
func TestQuoteReveal(t *testing.T) {
	const src = "> one\n> > two\n\nx\n"
	d := markdown.Parse(src)
	all := "0:2 6:8 8:10"
	for _, tc := range []struct {
		name string
		sels []projection.Selection
		want string
	}{
		{"no caret", nil, all},
		{"in the first line", []projection.Selection{{Anchor: 0, Head: 0}}, "8:10"},
		{"in the nested line", []projection.Selection{{Anchor: 9, Head: 9}}, ""},
		{"after the quote", []projection.Selection{{Anchor: 16, Head: 16}}, all},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := projection.Build(d, tc.sels, projection.RevealSpan)
			if got := ranges(res.Replacements); got != tc.want {
				t.Fatalf("hidden %q, want %q", got, tc.want)
			}
			if got := texts(res.Replacements); got != repeatBar(len(res.Replacements)) {
				t.Fatalf("texts %q", got)
			}
		})
	}
}

func repeatBar(n int) string {
	out := ""
	for i := 0; i < n; i++ {
		if i > 0 {
			out += "|"
		}
		out += "│ "
	}
	return out
}

// A task item's box draws while the item is not being edited, and the source
// marker comes back when the caret is in it.
func TestTaskBoxes(t *testing.T) {
	const src = "- [ ] a\n- [x] b\n- [X] c\n"
	d := markdown.Parse(src)
	res := projection.Build(d, nil, projection.RevealSpan)
	if got := ranges(res.Replacements); got != "0:6 8:14 16:22" {
		t.Fatalf("hidden %q", got)
	}
	if got := texts(res.Replacements); got != "☐ |☑ |☑ " {
		t.Fatalf("boxes %q", got)
	}
	on := projection.Build(d, []projection.Selection{{Anchor: 2, Head: 2}}, projection.RevealSpan)
	if got := ranges(on.Replacements); got != "8:14 16:22" {
		t.Fatalf("caret in the first item hid %q", got)
	}
}

// A task nested in another item still draws its own box at its own indentation.
func TestNestedTask(t *testing.T) {
	const src = "- a\n  - [ ] b\n"
	res := projection.Build(markdown.Parse(src), nil, projection.RevealSpan)
	if got := ranges(res.Replacements); got != "0:2 6:12" {
		t.Fatalf("hidden %q", got)
	}
	if got := texts(res.Replacements); got != "• |☐ " {
		t.Fatalf("marks %q", got)
	}
}

// The underline of a setext heading hides while the caret is outside the
// heading block and shows when it is on the title or the underline.
func TestSetextUnderline(t *testing.T) {
	const src = "Title\n===\n\ntext\n"
	d := markdown.Parse(src)
	if res := projection.Build(d, nil, projection.RevealSpan); ranges(res.Replacements) != "6:10" {
		t.Fatalf("underline hidden %q", ranges(res.Replacements))
	}
	for _, caret := range []int{2, 7} {
		res := projection.Build(d, []projection.Selection{{Anchor: caret, Head: caret}}, projection.RevealSpan)
		if len(res.Replacements) != 0 {
			t.Fatalf("caret %d left %q", caret, ranges(res.Replacements))
		}
	}
	res := projection.Build(d, []projection.Selection{{Anchor: 10, Head: 10}}, projection.RevealSpan)
	if got := ranges(res.Replacements); got != "6:10" {
		t.Fatalf("caret on the next line left %q", got)
	}
	if len(res.Headings) != 1 || res.Headings[0] != (projection.Heading{Line: 0, Level: 1}) {
		t.Fatalf("headings %+v", res.Headings)
	}
}

// Inside a quote, the underline line hides whole and no quote bar is drawn on
// it, so the two replacements never overlap.
func TestSetextInsideQuote(t *testing.T) {
	const src = "> Title\n> ---\n> next\n"
	res := projection.Build(markdown.Parse(src), nil, projection.RevealSpan)
	if got := ranges(res.Replacements); got != "0:2 8:14 14:16" {
		t.Fatalf("hidden %q", got)
	}
	for i := 1; i < len(res.Replacements); i++ {
		if res.Replacements[i].Start < res.Replacements[i-1].End {
			t.Fatalf("replacements overlap: %+v", res.Replacements)
		}
	}
}

// A thematic break hides its line and asks for a rule in its place; the
// source comes back when the caret is on the line.
func TestThematicBreak(t *testing.T) {
	const src = "***\n\ntext\n"
	d := markdown.Parse(src)
	res := projection.Build(d, nil, projection.RevealSpan)
	if got := ranges(res.Replacements); got != "0:4" {
		t.Fatalf("hidden %q", got)
	}
	if !reflect.DeepEqual(res.Rules, []projection.Rule{{Line: 0}}) {
		t.Fatalf("rules %+v", res.Rules)
	}
	on := projection.Build(d, []projection.Selection{{Anchor: 1, Head: 1}}, projection.RevealSpan)
	if len(on.Replacements) != 0 || len(on.Rules) != 0 {
		t.Fatalf("caret on the rule left %q %+v", ranges(on.Replacements), on.Rules)
	}
}

// A rule's whole-line marker wins over the bullet, task box or quote bar it
// contains: the editor would otherwise keep the small marker and drop the
// rule, leaving "• ***" visible.
func TestRuleWinsOverItemMarkers(t *testing.T) {
	for _, tc := range []struct {
		name string
		src  string
		end  int
	}{
		{"bullet", "- ***\n\ntext\n", 6},
		{"task", "- [ ] ***\n\ntext\n", 10},
		{"quote", "> ***\n\ntext\n", 6},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := projection.Build(markdown.Parse(tc.src), nil, projection.RevealSpan)
			if len(res.Replacements) != 1 {
				t.Fatalf("replacements %+v", res.Replacements)
			}
			if r := res.Replacements[0]; r.Start != 0 || r.End != tc.end || r.Text != "" {
				t.Fatalf("replacement %+v, want 0:%d hidden", r, tc.end)
			}
			if !reflect.DeepEqual(res.Rules, []projection.Rule{{Line: 0}}) {
				t.Fatalf("rules %+v", res.Rules)
			}
			if got := markdown.Parse(tc.src).Src(); got != tc.src {
				t.Fatalf("source changed to %q", got)
			}
		})
	}
}

// An ordered task keeps its number: only the check box hides.
func TestOrderedTaskKeepsItsNumber(t *testing.T) {
	const src = "1. [ ] x\n"
	res := projection.Build(markdown.Parse(src), nil, projection.RevealSpan)
	if len(res.Replacements) != 1 || res.Replacements[0] != (projection.Replacement{Start: 3, End: 7, Text: "☐ "}) {
		t.Fatalf("replacements %+v", res.Replacements)
	}
}

// The caret on a task's continuation line reveals the marker on its first
// line: the item is one construct.
func TestTaskContinuationReveal(t *testing.T) {
	const src = "- [ ] task\n  continued\n\nx\n"
	d := markdown.Parse(src)
	res := projection.Build(d, []projection.Selection{{Anchor: 15, Head: 15}}, projection.RevealSpan)
	if len(res.Replacements) != 0 {
		t.Fatalf("caret on the continuation left %+v", res.Replacements)
	}
	outside := projection.Build(d, []projection.Selection{{Anchor: len(src), Head: len(src)}}, projection.RevealSpan)
	if got := ranges(outside.Replacements); got != "0:6" {
		t.Fatalf("caret after the item left %q", got)
	}
}

// No replacement of a mixed document overlaps another, which the editor would
// otherwise silently drop.
func TestBlockReplacementsDoNotOverlap(t *testing.T) {
	const src = "> - [x] task\n> ---\n>\n> ***\n\nTitle\n---\n\n```\ncode\n```\n"
	res := projection.Build(markdown.Parse(src), nil, projection.RevealSpan)
	for i := 1; i < len(res.Replacements); i++ {
		if res.Replacements[i].Start < res.Replacements[i-1].End {
			t.Fatalf("replacements %d and %d overlap: %+v", i-1, i, res.Replacements)
		}
	}
	for _, r := range res.Replacements {
		if r.Start < 0 || r.End > len(src) || r.Start >= r.End {
			t.Fatalf("replacement %+v outside the source", r)
		}
	}
	for _, r := range res.Rules {
		if r.Line < 0 {
			t.Fatalf("rule %+v", r)
		}
	}
}

// Incomplete or malformed constructs never panic, and no projection points
// outside the source, whatever the caret position.
func TestMalformedBlocksDoNotPanic(t *testing.T) {
	for _, src := range []string{
		">",
		"> ",
		"> unclosed",
		">> 引用",
		"> >",
		"> one\ntwo\n",
		"- [ ]",
		"- [x]",
		"- [ ] ",
		"---",
		"Title\n---",
		"> ---\n",
		"***\n> ***",
	} {
		t.Run(src, func(t *testing.T) {
			d := markdown.Parse(src)
			for caret := 0; caret <= len(src); caret++ {
				res := projection.Build(d, []projection.Selection{{Anchor: caret, Head: caret}}, projection.RevealSpan)
				for _, r := range res.Replacements {
					if r.Start < 0 || r.End > len(src) || r.Start > r.End {
						t.Fatalf("caret %d: replacement %+v outside %q", caret, r, src)
					}
				}
				for _, rule := range res.Rules {
					if rule.Line < 0 || rule.Line > d.LineOf(len(src)) {
						t.Fatalf("caret %d: rule %+v", caret, rule)
					}
				}
			}
		})
	}
}
