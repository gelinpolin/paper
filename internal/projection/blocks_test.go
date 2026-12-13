package projection_test

import (
	"fmt"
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

func bars(bs []projection.QuoteBar) string {
	parts := make([]string, 0, len(bs))
	for _, b := range bs {
		parts = append(parts, fmt.Sprintf("%d:%d", b.Start, b.End))
	}
	return strings.Join(parts, " ")
}

func boxes(bs []projection.TaskBox) string {
	parts := make([]string, 0, len(bs))
	for _, b := range bs {
		parts = append(parts, fmt.Sprintf("%d:%d:%v", b.Start, b.End, b.Checked))
	}
	return strings.Join(parts, " ")
}

type span struct{ start, end int }

// allSpans is every range the shell hands the editor: hidden text, quote bars
// and task boxes.
func allSpans(res projection.Result) []span {
	out := make([]span, 0, len(res.Replacements)+len(res.QuoteBars)+len(res.TaskBoxes))
	for _, r := range res.Replacements {
		out = append(out, span{r.Start, r.End})
	}
	for _, b := range res.QuoteBars {
		out = append(out, span{b.Start, b.End})
	}
	for _, b := range res.TaskBoxes {
		out = append(out, span{b.Start, b.End})
	}
	return out
}

func assertApart(t *testing.T, res projection.Result) {
	t.Helper()
	spans := allSpans(res)
	for i := 0; i < len(spans); i++ {
		if spans[i].start < 0 || spans[i].end <= spans[i].start {
			t.Fatalf("span %+v is empty or outside the source", spans[i])
		}
		for j := i + 1; j < len(spans); j++ {
			if spans[i].start < spans[j].end && spans[j].start < spans[i].end {
				t.Fatalf("spans %+v and %+v overlap", spans[i], spans[j])
			}
		}
	}
}

// A quote is one block construct, so a caret anywhere in it reveals every one
// of its line prefixes, as ADR 0004 does for a block. Outside the quote they
// all hide, and each hidden prefix is a bar, never a "│ " text run.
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
			if len(res.Replacements) != 0 {
				t.Fatalf("the quote hid text: %q", ranges(res.Replacements))
			}
			if got := bars(res.QuoteBars); got != tc.want {
				t.Fatalf("bars %q, want %q", got, tc.want)
			}
		})
	}
}

// A task item's box draws while the item is not being edited, and the source
// marker comes back when the caret is in it: an unordered item hides its
// bullet with an empty replacement and starts the box where its text does.
func TestTaskBoxes(t *testing.T) {
	const src = "- [ ] a\n- [x] b\n- [X] c\n"
	d := markdown.Parse(src)
	res := projection.Build(d, nil, projection.RevealSpan)
	if got := ranges(res.Replacements); got != "0:2 8:10 16:18" {
		t.Fatalf("hidden %q", got)
	}
	if got := texts(res.Replacements); got != "||" {
		t.Fatalf("replacement texts %q, want empty bullet prefixes", got)
	}
	if got := boxes(res.TaskBoxes); got != "2:6:false 10:14:true 18:22:true" {
		t.Fatalf("boxes %q", got)
	}
	on := projection.Build(d, []projection.Selection{{Anchor: 2, Head: 2}}, projection.RevealSpan)
	if got := ranges(on.Replacements); got != "8:10 16:18" {
		t.Fatalf("caret in the first item hid %q", got)
	}
	if got := boxes(on.TaskBoxes); got != "10:14:true 18:22:true" {
		t.Fatalf("caret in the first item left boxes %q", got)
	}
}

// A task nested in another item still draws its own box at its own indentation.
func TestNestedTask(t *testing.T) {
	const src = "- a\n  - [ ] b\n"
	res := projection.Build(markdown.Parse(src), nil, projection.RevealSpan)
	if got := ranges(res.Replacements); got != "0:2 6:8" {
		t.Fatalf("hidden %q", got)
	}
	if got := texts(res.Replacements); got != "• |" {
		t.Fatalf("marks %q", got)
	}
	if got := boxes(res.TaskBoxes); got != "8:12:false" {
		t.Fatalf("boxes %q", got)
	}
}

// A blank quote line still draws its bar, and nesting draws one bar per level:
// the shell can then fill each row and join them into one border.
func TestQuoteBarsOnBlankAndNestedLines(t *testing.T) {
	const src = "> a\n>\n> > b\n"
	res := projection.Build(markdown.Parse(src), nil, projection.RevealSpan)
	if len(res.Replacements) != 0 {
		t.Fatalf("quote hid text %q", ranges(res.Replacements))
	}
	if got := bars(res.QuoteBars); got != "0:2 4:5 6:8 8:10" {
		t.Fatalf("bars %q", got)
	}
	assertApart(t, res)
}

// Every bar of a quote inside a list item starts at the quote's leftmost
// column, and the item's continuation lines pad the spaces before the bar to
// the width of its marker, so all lines share one bar x and one text indent.
func TestQuoteInListSharesOneBarColumn(t *testing.T) {
	for _, tc := range []struct {
		name    string
		src     string
		repls   string
		bars    string
		padText string
	}{
		{"two spaces", "- > quote\n  > more\n", "0:2 10:12", "2:4 12:14", "• "},
		{"three spaces", "- > quote\n   > more\n", "0:2 10:12", "2:4 12:15", "• "},
		{"ordered", "1. > quote\n   > more\n", "11:14", "3:5 14:16", "1. "},
		// Four spaces is a lazy continuation, not a quote prefix: its ">" is
		// literal paragraph content, so it keeps no bar.
		{"four-space lazy line", "- > quote\n    > more\n", "0:2", "2:4", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := projection.Build(markdown.Parse(tc.src), nil, projection.RevealSpan)
			if got := ranges(res.Replacements); got != tc.repls {
				t.Fatalf("replacements %q, want %q", got, tc.repls)
			}
			if got := bars(res.QuoteBars); got != tc.bars {
				t.Fatalf("bars %q, want %q", got, tc.bars)
			}
			for _, r := range res.Replacements {
				if r.Invisible && r.Text != tc.padText {
					t.Fatalf("pad %+v, want text %q", r, tc.padText)
				}
			}
			if tc.padText == "" {
				for _, r := range res.Replacements {
					if r.Invisible {
						t.Fatalf("unexpected pad %+v", r)
					}
				}
			}
			assertApart(t, res)
		})
	}
}

// CJK text keeps byte ranges exact across quote levels and a task box.
func TestQuoteAndTaskCJK(t *testing.T) {
	const src = "> 引用\n> > 嵌套\n- [ ] 任务\n"
	res := projection.Build(markdown.Parse(src), nil, projection.RevealSpan)
	if got := bars(res.QuoteBars); got != "0:2 9:11 11:13" {
		t.Fatalf("bars %q", got)
	}
	if got := ranges(res.Replacements); got != "20:22" {
		t.Fatalf("hidden %q", got)
	}
	if got := boxes(res.TaskBoxes); got != "22:26:false" {
		t.Fatalf("boxes %q", got)
	}
	if got := src[res.TaskBoxes[0].Start:res.TaskBoxes[0].End]; got != "[ ] " {
		t.Fatalf("box bytes %q", got)
	}
	assertApart(t, res)
}

// A table or a fence inside a quote keeps its stand-in: no bar is left
// overlapping the hidden lines, the fence's code line still gets its bar, and
// the source does not change.
func TestQuoteTableAndFenceKeepTheirStandIns(t *testing.T) {
	for _, tc := range []struct {
		name     string
		src      string
		hidden   string
		wantBars string
	}{
		{"table", "> | a | b |\n> |---|---|\n> | 1 | 2 |\n\nx\n", "0:36", ""},
		{"fence", "> ```\n> code\n> ```\n\nx\n", "0:6 13:19", "6:8"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := projection.Build(markdown.Parse(tc.src), nil, projection.RevealSpan)
			assertApart(t, res)
			if got := ranges(res.Replacements); got != tc.hidden {
				t.Fatalf("hidden %q, want %q", got, tc.hidden)
			}
			if got := bars(res.QuoteBars); got != tc.wantBars {
				t.Fatalf("bars %q, want %q", got, tc.wantBars)
			}
			if got := markdown.Parse(tc.src).Src(); got != tc.src {
				t.Fatalf("source changed to %q", got)
			}
		})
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
	if got := ranges(res.Replacements); got != "8:14" {
		t.Fatalf("hidden %q", got)
	}
	// The underline line hides whole, prefix included, so it draws no bar;
	// the title and the line after it do.
	if got := bars(res.QuoteBars); got != "0:2 14:16" {
		t.Fatalf("bars %q", got)
	}
	assertApart(t, res)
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
			if len(res.QuoteBars) != 0 || len(res.TaskBoxes) != 0 {
				t.Fatalf("the rule lost to a quote bar or task box: %+v %+v",
					res.QuoteBars, res.TaskBoxes)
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
	if len(res.Replacements) != 0 {
		t.Fatalf("replacements %+v", res.Replacements)
	}
	if got := boxes(res.TaskBoxes); got != "3:7:false" {
		t.Fatalf("boxes %q", got)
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
	if got := ranges(outside.Replacements); got != "0:2" {
		t.Fatalf("caret after the item left %q", got)
	}
	if got := boxes(outside.TaskBoxes); got != "2:6:false" {
		t.Fatalf("caret after the item left boxes %q", got)
	}
}

// No replacement of a mixed document overlaps another, which the editor would
// otherwise silently drop.
func TestBlockReplacementsDoNotOverlap(t *testing.T) {
	const src = "> - [x] task\n> ---\n>\n> ***\n\nTitle\n---\n\n```\ncode\n```\n"
	res := projection.Build(markdown.Parse(src), nil, projection.RevealSpan)
	assertApart(t, res)
	for _, s := range allSpans(res) {
		if s.start < 0 || s.end > len(src) {
			t.Fatalf("span %+v outside the source", s)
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
				for _, b := range res.QuoteBars {
					if b.Start < 0 || b.End > len(src) || b.Start >= b.End {
						t.Fatalf("caret %d: quote bar %+v outside %q", caret, b, src)
					}
				}
				for _, b := range res.TaskBoxes {
					if b.Start < 0 || b.End > len(src) || b.Start >= b.End {
						t.Fatalf("caret %d: task box %+v outside %q", caret, b, src)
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
