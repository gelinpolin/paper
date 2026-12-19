package projection_test

import (
	"strings"
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
	"github.com/gelinpolin/paper/internal/projection"
)

// Display math hides its whole source block while no selection touches it and
// shows the exact source below the block when the caret enters any line.
func TestMathBlockHidesAndReveals(t *testing.T) {
	const src = "intro\n\n$$\nE = mc^2\n$$\n\ntail\n"
	d := markdown.Parse(src)
	start := strings.Index(src, "$$")
	end := start + len("$$\nE = mc^2\n$$\n")
	build := func(sels ...projection.Selection) projection.Result {
		return projection.Build(d, sels, projection.RevealSpan)
	}
	res := build(at(0)...)
	if len(res.MathBlocks) != 1 {
		t.Fatalf("math blocks = %+v", res.MathBlocks)
	}
	mb := res.MathBlocks[0]
	if mb.Line != 2 || mb.First != 2 || mb.Last != 4 || mb.Start != start || mb.End != end {
		t.Fatalf("math block = %+v, want lines 2..4 range %d..%d", mb, start, end)
	}
	if mb.Code != "E = mc^2" {
		t.Fatalf("code = %q", mb.Code)
	}
	if mb.Revealed {
		t.Fatal("math block revealed from outside")
	}
	if got, want := ranges(res.Replacements), itoa(start)+":"+itoa(end); got != want {
		t.Fatalf("replacements %q, want %q", got, want)
	}
	for _, off := range []int{start, strings.Index(src, "E = mc"), start + len("$$\nE = mc^2\n$$") - 1, end - 1} {
		res := build(at(off)...)
		if len(res.MathBlocks) != 1 || !res.MathBlocks[0].Revealed {
			t.Fatalf("caret %d did not reveal the math block: %+v", off, res.MathBlocks)
		}
		for _, r := range res.Replacements {
			if r.Start < mb.End && r.End > mb.Start {
				t.Fatalf("caret %d left a replacement over the math block: %+v", off, r)
			}
		}
	}
	if got := d.Src(); got != src {
		t.Fatalf("projection changed the source to %q", got)
	}
}

// A single-line display formula and a \[ \] block both hide; unclosed, empty,
// and EOF-without-newline blocks stay source because MyGo cannot hide an
// unterminated final line and the source must not be rewritten.
func TestMathBlockEdgeCases(t *testing.T) {
	single := "$$ x + y $$\n"
	res := project(single)
	if len(res.MathBlocks) != 1 || res.MathBlocks[0].Code != "x + y" {
		t.Fatalf("single-line math block = %+v", res.MathBlocks)
	}
	if got := ranges(res.Replacements); got != "0:"+itoa(len(single)) {
		t.Fatalf("single-line replacements %q", got)
	}
	bracket := "before\n\n\\[\na_1\n\\]\nafter\n"
	res = project(bracket)
	if len(res.MathBlocks) != 1 || res.MathBlocks[0].Code != "a_1" || res.MathBlocks[0].Line != 2 {
		t.Fatalf("bracket math block = %+v", res.MathBlocks)
	}
	for _, bad := range []string{
		"$$\nx\n",         // unclosed
		"$$\n$$\n",        // empty
		"$$\nx\n$$",       // closing line at EOF without newline
		"before\n$$\nx\n", // unclosed with prefix
	} {
		res := project(bad)
		if len(res.MathBlocks) != 0 {
			t.Fatalf("%q produced a math block: %+v", bad, res.MathBlocks)
		}
		if len(res.Replacements) != 0 {
			t.Fatalf("%q hid source: %+v", bad, res.Replacements)
		}
	}
}

// A CJK inline formula hides and reveals by UTF-8 byte range without changing
// the multibyte source bytes.
func TestInlineMathCJKReveal(t *testing.T) {
	const src = "前言 $x^2 + 中文$ 后记\n"
	d := markdown.Parse(src)
	start := strings.Index(src, "$")
	end := start + len("$x^2 + 中文$")
	res := projection.Build(d, at(0), projection.RevealSpan)
	if len(res.MathInline) != 1 {
		t.Fatalf("CJK inline math = %+v", res.MathInline)
	}
	m := res.MathInline[0]
	if m.Start != start || m.End != end || m.Code != "x^2 + 中文" {
		t.Fatalf("CJK inline descriptor %+v, want %d..%d", m, start, end)
	}
	inside := strings.Index(src, "中文") + 1
	reveal := projection.Build(d, at(inside), projection.RevealSpan)
	if len(reveal.MathInline) != 0 {
		t.Fatalf("CJK formula revealed: %+v", reveal.MathInline)
	}
	for _, r := range reveal.Replacements {
		if r.Start < end && r.End > start {
			t.Fatalf("revealed CJK formula left a replacement: %+v", r)
		}
	}
	if got := d.Src(); got != src {
		t.Fatalf("source changed to %q", got)
	}
}

// Math inside a table stays table source: the table block owns the cell
// bytes, so the main projection emits neither a formula nor a replacement.
func TestMathInTableStaysSource(t *testing.T) {
	const src = "| h |\n| --- |\n| $x^2$ |\n\ntail\n"
	d := markdown.Parse(src)
	res := projection.Build(d, at(len(src)), projection.RevealSpan)
	if len(res.Tables) != 1 {
		t.Fatalf("table hidden: %+v", res.Tables)
	}
	if len(res.MathInline) != 0 || len(res.MathBlocks) != 0 {
		t.Fatalf("table math leaked into descriptors: inline %+v blocks %+v", res.MathInline, res.MathBlocks)
	}
	if len(res.Replacements) != 1 || res.Replacements[0].Start != 0 || res.Replacements[0].End != len(src)-len("\ntail\n") {
		t.Fatalf("replacements %+v, want only the whole table", res.Replacements)
	}
	reveal := projection.Build(d, at(2), projection.RevealSpan)
	if len(reveal.MathInline) != 0 || len(reveal.MathBlocks) != 0 {
		t.Fatalf("revealed table math leaked into descriptors: inline %+v blocks %+v", reveal.MathInline, reveal.MathBlocks)
	}
	if len(reveal.Replacements) != 0 {
		t.Fatalf("revealed table left replacements: %+v", reveal.Replacements)
	}
}

// Inline math is one hidden span with a descriptor while the caret is away;
// touching the span reveals its exact source and plain editable text.
func TestInlineMathHidesAndReveals(t *testing.T) {
	const src = "a $x^2$ b and \\(a+b\\) and $$c$$ here\n"
	d := markdown.Parse(src)
	res := projection.Build(d, at(0), projection.RevealSpan)
	if len(res.MathInline) != 3 {
		t.Fatalf("inline math = %+v", res.MathInline)
	}
	paren := strings.Index(src, "\\(")
	display := strings.Index(src, "$$c$$")
	want := []projection.MathInline{
		{Start: 2, End: 7, Code: "x^2", Display: false},
		{Start: paren, End: paren + 7, Code: "a+b", Display: false},
		{Start: display, End: display + 5, Code: "c", Display: true},
	}
	for i, w := range want {
		if res.MathInline[i] != w {
			t.Fatalf("inline[%d] = %+v, want %+v", i, res.MathInline[i], w)
		}
	}
	for _, m := range res.MathInline {
		found := false
		for _, r := range res.Replacements {
			if r.Start == m.Start && r.End == m.End {
				found = true
			}
		}
		if !found {
			t.Fatalf("inline math %d..%d not hidden: %+v", m.Start, m.End, res.Replacements)
		}
	}
	inside := strings.Index(src, "x^2") + 1
	res2 := projection.Build(d, at(inside), projection.RevealSpan)
	if len(res2.MathInline) != 2 {
		t.Fatalf("math with caret inside = %+v", res2.MathInline)
	}
	if res2.MathInline[0].Code != "a+b" {
		t.Fatalf("revealed wrong formula: %+v", res2.MathInline)
	}
	for _, r := range res2.Replacements {
		if r.Start <= inside && r.End > inside {
			t.Fatalf("caret inside formula left a replacement: %+v", r)
		}
	}
	if got := d.Src(); got != src {
		t.Fatalf("projection changed source to %q", got)
	}
}
