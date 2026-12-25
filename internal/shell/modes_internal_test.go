package shell

import (
	"image"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/markdown"
)

// modeCaretDistance is how far the caret's row center is from the editor
// viewport center, in DIPs.
func modeCaretDistance(st *editor.State, off int) float32 {
	r, ok := st.Rect(off)
	if !ok {
		return 1e9
	}
	center := float32(st.ViewportHeight()) / 2
	return float32(math.Abs(float64(r.Y + r.H/2 - center)))
}

func modeAssertCentered(t *testing.T, st *editor.State, off int, tol float32) {
	t.Helper()
	if d := modeCaretDistance(st, off); d > tol {
		t.Fatalf("caret %d is %.1f DIPs from viewport center (tol %.1f), scrollY=%.1f viewport=%.1f",
			off, d, tol, st.ScrollY(), st.ViewportHeight())
	}
}

// Typewriter Mode keeps the caret line near the viewport center while moving,
// typing, composing and undoing; it never changes source, selection, version
// or the undo history beyond the user's own edit.
func TestTypewriterAnchorsCaretAcrossMoveTypeUndoAndIME(t *testing.T) {
	src, _, _ := motionTallDoc()
	a, tr := motionApp(t, src)
	st := a.State()
	st.Select(0, 0)
	a.Apply()
	tr.Frame()
	if a.Typewriter() {
		t.Fatal("Typewriter defaults on")
	}

	a.SetTypewriter(true)
	if !a.Typewriter() {
		t.Fatal("SetTypewriter(true) did not enable the mode")
	}
	tr.Frame()
	tr.Advance(400 * time.Millisecond)
	tr.Frame()

	deep := strings.Index(src, "Deep")
	if deep <= 0 {
		t.Fatal("fixture missing Deep")
	}
	st.Select(deep, deep)
	tr.Frame()
	tr.Advance(400 * time.Millisecond)
	tr.Frame()
	if st.ScrollY() <= 0 {
		t.Fatalf("typewriter did not scroll to the caret: %.1f", st.ScrollY())
	}
	modeAssertCentered(t, st, deep, 20)
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("moving the caret changed source: %q", got)
	}
	if got := st.Selection(); got != (editor.Selection{Anchor: deep, Head: deep}) {
		t.Fatalf("selection after move = %+v", got)
	}

	// Typing keeps the new caret centered and leaves one undo step.
	tr.Type("X")
	tr.Advance(400 * time.Millisecond)
	tr.Frame()
	typed := src[:deep] + "X" + src[deep:]
	if got := a.Document().Buffer().String(); got != typed {
		t.Fatalf("typing in Typewriter Mode = %q, want %q", got[:deep+10], typed[:deep+10])
	}
	afterType := st.Selection().Head
	modeAssertCentered(t, st, afterType, 20)

	// One undo restores the source and recenters the restored caret, with no
	// extra undo steps created by the viewport motion.
	st.Run(editor.Undo)
	tr.Frame()
	tr.Advance(400 * time.Millisecond)
	tr.Frame()
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("undo after typewriter edit = %q", got)
	}
	if st.Buffer.CanUndo() {
		t.Fatal("Typewriter Mode added an undo step")
	}
	modeAssertCentered(t, st, st.Selection().Head, 20)
	st.Run(editor.Redo)
	tr.Frame()
	tr.Advance(400 * time.Millisecond)
	if got := a.Document().Buffer().String(); got != typed {
		t.Fatalf("redo after typewriter edit = %q", got)
	}
	st.Run(editor.Undo)
	tr.Frame()
	tr.Advance(400 * time.Millisecond)
	tr.Frame()

	// IME: composition does not move the viewport; committing the CJK text
	// recenters the caret and is one undo step.
	st.Select(deep, deep)
	tr.Frame()
	tr.Advance(400 * time.Millisecond)
	tr.Frame()
	center := st.ScrollY()
	off := max(0, center-120)
	st.SetScrollY(off)
	tr.Frame()
	tr.Compose("中文", 2)
	tr.Frame()
	if !st.Composing() {
		t.Fatal("test did not enter IME composition")
	}
	if got := st.ScrollY(); math.Abs(got-off) > 0.5 {
		t.Fatalf("IME composition moved the viewport: %.1f -> %.1f (off %.1f)", off, got, off)
	}
	tr.Type("中文")
	tr.Frame()
	tr.Advance(400 * time.Millisecond)
	tr.Frame()
	wantIME := src[:deep] + "中文" + src[deep:]
	if got := a.Document().Buffer().String(); got != wantIME {
		t.Fatalf("IME commit in typewriter mode = %q, want %q", got, wantIME)
	}
	modeAssertCentered(t, st, st.Selection().Head, 20)
	st.Run(editor.Undo)
	tr.Frame()
	tr.Advance(400 * time.Millisecond)
	tr.Frame()
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("one undo after IME commit = %q", got)
	}
	if st.Buffer.CanUndo() {
		t.Fatal("IME/typewriter added an undo step")
	}
}

// Typewriter Mode yields while a modal prompt, Mermaid full-screen viewer,
// table cell, grid selection or Quick Open palette is active, then resumes.
func TestTypewriterGuardsModalCellGridAndOverlay(t *testing.T) {
	src, _, _ := motionTallDoc()
	a, tr := motionApp(t, src)
	st := a.State()
	deep := strings.Index(src, "Deep")
	a.SetTypewriter(true)
	st.Select(deep, deep)
	tr.Frame()
	tr.Advance(400 * time.Millisecond)
	tr.Frame()
	center := st.ScrollY()
	if center <= 0 {
		t.Fatal("no initial typewriter scroll")
	}

	setOff := func() float64 {
		off := max(0, st.ScrollY()-120)
		st.SetScrollY(off)
		tr.Frame()
		return off
	}
	assertUnmoved := func(label string, off float64, before float64) {
		t.Helper()
		if math.Abs(st.ScrollY()-off) > 0.5 {
			t.Fatalf("%s moved the viewport from %.1f to %.1f (before guard %.1f)", label, off, st.ScrollY(), before)
		}
	}
	resume := func(label string) {
		t.Helper()
		line := st.Selection().Head
		if line == deep {
			line = deep + 1
		} else {
			line = deep
		}
		st.Select(line, line)
		tr.Frame()
		tr.Advance(400 * time.Millisecond)
		tr.Frame()
		modeAssertCentered(t, st, line, 20)
	}

	// Modal prompt.
	off := setOff()
	a.promptOpen.Set(true)
	tr.Frame()
	st.Select(deep+1, deep+1)
	tr.Frame()
	assertUnmoved("prompt modal", off, center)
	a.promptOpen.Set(false)
	tr.Frame()
	resume("after prompt modal")

	// Mermaid full-screen viewer modal flag.
	off = setOff()
	a.diagramFullOpen.Set(true)
	st.Select(deep+2, deep+2)
	tr.Frame()
	assertUnmoved("mermaid full screen", off, center)
	a.diagramFullOpen.Set(false)
	tr.Frame()
	resume("after mermaid full screen")

	// Window-level Quick Open overlay guard through DocumentCommands.
	overlay := false
	a.SetDocumentCommands(DocumentCommands{OverlayOpen: func() bool { return overlay }})
	off = setOff()
	overlay = true
	st.Select(deep+3, deep+3)
	tr.Frame()
	assertUnmoved("quick open overlay", off, center)
	overlay = false
	resume("after quick open overlay")

	// An active table cell owns the keyboard and viewport.
	tableSrc := "| A | B |\n| --- | --- |\n| 1 | 2 |\n\n" +
		strings.Repeat("paragraph text here\n\n", 40) + "tail\n"
	tbl := New(document.New("table.md", tableSrc))
	ttr := ui.NewTester(tbl.Mount, 900, 700)
	t.Cleanup(ttr.Close)
	tbl.Apply()
	ttr.Frame()
	tbl.SetTypewriter(true)
	tst := tbl.State()
	tailOff := strings.Index(tableSrc, "tail")
	tst.Select(tailOff, tailOff)
	ttr.Frame()
	ttr.Advance(400 * time.Millisecond)
	ttr.Frame()
	if tst.ScrollY() <= 0 {
		t.Fatal("table fixture did not scroll")
	}
	tbl.beginCell(tableCursor{table: 0, row: 1, col: 0})
	ttr.Frame()
	if tbl.cell == nil {
		t.Fatal("table cell did not open")
	}
	cellOff := max(0, tst.ScrollY()-100)
	tst.SetScrollY(cellOff)
	ttr.Frame()
	tst.Select(tailOff-5, tailOff-5)
	ttr.Frame()
	if math.Abs(tst.ScrollY()-cellOff) > 0.5 {
		t.Fatalf("active table cell moved viewport from %.1f to %.1f", cellOff, tst.ScrollY())
	}
	tbl.endCell(false)
	ttr.Frame()
	tst.Select(tailOff, tailOff)
	ttr.Frame()
	ttr.Advance(400 * time.Millisecond)
	ttr.Frame()
	modeAssertCentered(t, tst, tailOff, 20)
	if got := tbl.Document().Buffer().String(); got != tableSrc {
		t.Fatalf("cell guard test changed source: %q", got)
	}

	// A live grid selection owns arrow keys and suppresses centering too.
	gridSrc := "| A | B |\n| --- | --- |\n| 1 | 2 |\n\n" +
		strings.Repeat("grid paragraph text\n\n", 40) + "end\n"
	grid := New(document.New("grid.md", gridSrc))
	gtr := ui.NewTester(grid.Mount, 900, 700)
	t.Cleanup(gtr.Close)
	grid.Apply()
	gtr.Frame()
	grid.SetTypewriter(true)
	gst := grid.State()
	endOff := strings.Index(gridSrc, "end")
	gst.Select(endOff, endOff)
	gtr.Frame()
	gtr.Advance(400 * time.Millisecond)
	gtr.Frame()
	sel := &tableSelection{
		table:   0,
		anchor:  tableCursor{table: 0, row: 1, col: 0},
		focus:   tableCursor{table: 0, row: 1, col: 1},
		version: grid.doc.Version(),
	}
	grid.tableSel = sel
	if !grid.tableSelectionValid() {
		t.Fatal("test grid selection is invalid")
	}
	goff := max(0, gst.ScrollY()-100)
	gst.SetScrollY(goff)
	gtr.Frame()
	gst.Select(endOff-4, endOff-4)
	gtr.Frame()
	if math.Abs(gst.ScrollY()-goff) > 0.5 {
		t.Fatalf("table grid selection moved viewport from %.1f to %.1f", goff, gst.ScrollY())
	}
	grid.tableSel = nil
	gst.Select(endOff, endOff)
	gtr.Frame()
	gtr.Advance(400 * time.Millisecond)
	gtr.Frame()
	modeAssertCentered(t, gst, endOff, 20)
	if got := grid.Document().Buffer().String(); got != gridSrc {
		t.Fatalf("grid guard test changed source: %q", got)
	}
}

// A resize recenters immediately (no centering glide) and turning Typewriter
// Mode off restores the editor's ordinary reveal scrolling.
func TestTypewriterResizeReducedMotionAndToggleOff(t *testing.T) {
	src, _, _ := motionTallDoc()
	a, tr := motionApp(t, src)
	st := a.State()
	deep := strings.Index(src, "Deep")
	a.SetTypewriter(true)
	st.Select(deep, deep)
	tr.Frame()
	tr.Advance(400 * time.Millisecond)
	tr.Frame()
	modeAssertCentered(t, st, deep, 20)

	tr.Resize(820, 480)
	tr.Frame()
	tr.Advance(400 * time.Millisecond)
	tr.Frame()
	if tr.Animating() {
		t.Fatal("resize left a typewriter glide animating")
	}
	modeAssertCentered(t, st, deep, 25)

	// Toggling off stops any centering glide in flight and restores normal
	// minimal reveal scrolling instead of forcing the caret to the center.
	st.Select(deep+1, deep+1)
	tr.Frame()
	if !tr.Animating() {
		// A move still animates when it changes scroll.
		st.SetScrollY(0)
		tr.Frame()
		st.Select(deep, deep)
		tr.Frame()
	}
	if tr.Animating() {
		a.SetTypewriter(false)
		tr.Frame()
		if tr.Animating() {
			t.Fatal("toggling Typewriter Mode off did not cancel the glide")
		}
	}
	if a.Typewriter() {
		t.Fatal("toggling off left Typewriter on")
	}
	st.SetScrollY(0)
	st.Select(deep, deep)
	tr.Frame()
	tr.Advance(400 * time.Millisecond)
	tr.Frame()
	if st.ScrollY() <= 0 {
		t.Fatal("normal reveal did not scroll to the caret after disabling Typewriter")
	}
	if d := modeCaretDistance(st, deep); d < 120 {
		t.Fatalf("Typewriter still centered the caret after disable: distance %.1f, scroll %.1f", d, st.ScrollY())
	}

	// Reduced motion jumps to the centered position with no glide frames.
	tr.SetReduceMotion(true)
	tr.Frame()
	a.SetTypewriter(true)
	tr.Frame()
	tr.Advance(400 * time.Millisecond)
	tr.Frame()
	reducedCaret := deep + 1
	st.SetScrollY(0)
	tr.Frame()
	st.Select(reducedCaret, reducedCaret)
	tr.Frame()
	if tr.Animating() {
		t.Fatal("reduced motion started a scroll glide")
	}
	modeAssertCentered(t, st, reducedCaret, 20)
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("resize/toggle typewriter changed source")
	}
}

// Focus Mode dims every block except the one holding the caret through
// SemanticTokens and a muted theme slot; source, selection, version and undo
// stay untouched, and moving the caret moves the active block.
func TestFocusModeSemanticTokensAndInvariants(t *testing.T) {
	src := "# Heading\n\nFirst [active link](https://example.com/a) paragraph.\n\n" +
		"Second [far link](https://example.com/b) paragraph.\n\n" +
		"> quoted block\n\n```go\nfmt.Println(1)\n```\n\n" +
		"| A | B |\n| --- | --- |\n| 1 | 2 |\n"
	a := New(document.New("focus.md", src))
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	a.Apply()
	tr.Frame()
	tr.Frame()
	st := a.State()
	ver := a.Document().Version()
	if a.FocusMode() {
		t.Fatal("Focus Mode defaults on")
	}
	first := strings.Index(src, "First")
	st.Select(first, first)
	a.Apply()
	tr.Frame()
	tr.Frame()
	ver = a.Document().Version()

	a.SetFocusMode(true)
	if !a.FocusMode() {
		t.Fatal("SetFocusMode(true) did not enable Focus Mode")
	}
	tr.Frame()
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("enabling Focus Mode changed source")
	}
	if a.Document().Version() != ver {
		t.Fatalf("enabling Focus Mode changed version")
	}
	if got := st.Selection(); got != (editor.Selection{Anchor: first, Head: first}) {
		t.Fatalf("enabling Focus Mode changed selection: %+v", got)
	}
	if a.Document().Buffer().CanUndo() || a.Document().Modified() {
		t.Fatal("enabling Focus Mode touched undo/modified state")
	}
	if st.Theme == nil {
		t.Fatal("Focus Mode theme missing")
	}
	if c := st.Theme.Tokens[focusDimToken].Color; c.A == 0 || c.A >= 200 {
		t.Fatalf("focus dim token alpha = %d, want a muted alpha", c.A)
	}
	active := focusActiveRanges(a.parsed, []editor.Selection{{Anchor: first, Head: first}})
	if len(active) != 1 || first < active[0].Start || first >= active[0].End {
		t.Fatalf("active range = %+v, caret %d", active, first)
	}
	aStart, aEnd := active[0].Start, active[0].End
	var dimBefore, dimAfter bool
	for _, tok := range st.SemanticTokens {
		if tok.End <= tok.Start {
			t.Fatalf("empty semantic token %+v", tok)
		}
		if tok.Kind == focusDimToken {
			if tok.Start < aEnd && tok.End > aStart {
				t.Fatalf("dim token %+v overlaps active range %d..%d", tok, aStart, aEnd)
			}
			if tok.End <= aStart {
				dimBefore = true
			}
			if tok.Start >= aEnd {
				dimAfter = true
			}
		}
	}
	if !dimBefore || !dimAfter {
		t.Fatalf("dim around active block missing: before=%v after=%v tokens=%+v", dimBefore, dimAfter, st.SemanticTokens)
	}
	// The active paragraph's link keeps its link semantic colour; the far
	// paragraph's link is dimmed instead of painted as a link.
	var activeLink, farLink bool
	near := strings.Index(src, "active link")
	far := strings.Index(src, "far link")
	for _, tok := range st.SemanticTokens {
		if tok.Kind == linkSemanticKind {
			if tok.Start <= near && tok.End >= near+len("active link") {
				activeLink = true
			}
			if tok.Start <= far && tok.End >= far+len("far link") {
				farLink = true
			}
		}
	}
	if !activeLink || farLink {
		t.Fatalf("link overlays active=%v far=%v tokens=%+v", activeLink, farLink, st.SemanticTokens)
	}

	// Moving the caret to the second paragraph moves the active block: the
	// second paragraph keeps normal text, the first dims.
	second := strings.Index(src, "Second")
	st.Select(second, second)
	tr.Frame()
	tr.Frame()
	if got := a.Document().Buffer().String(); got != src {
		t.Fatal("caret move in Focus Mode changed source")
	}
	active2 := focusActiveRanges(a.parsed, []editor.Selection{{Anchor: second, Head: second}})
	if len(active2) != 1 || second < active2[0].Start || second >= active2[0].End {
		t.Fatalf("second active range = %+v", active2)
	}
	if active2[0].Start == aStart {
		t.Fatalf("active range did not move with the caret: %+v", active2)
	}

	// An edit in Focus Mode is one ordinary undo step; turning Focus Mode off
	// restores the normal theme and leaves no dim semantic tokens.
	tr.Type("Z")
	tr.Frame()
	edited := src[:second] + "Z" + src[second:]
	if got := a.Document().Buffer().String(); got != edited {
		t.Fatalf("typing in Focus Mode = %q", got)
	}
	st.Run(editor.Undo)
	tr.Frame()
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("undo in Focus Mode = %q", got)
	}
	a.SetFocusMode(false)
	tr.Frame()
	if a.FocusMode() {
		t.Fatal("SetFocusMode(false) left Focus Mode on")
	}
	if c := st.Theme.Tokens[focusDimToken].Color; c.A != 0 {
		t.Fatalf("normal theme kept focus dim colour alpha=%d", c.A)
	}
	for _, tok := range st.SemanticTokens {
		if tok.Kind == focusDimToken {
			t.Fatalf("Focus Mode off left a dim semantic token: %+v", tok)
		}
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatal("disabling Focus Mode changed source")
	}
}

// F8 and F9 toggle Focus Mode and Typewriter Mode through the UI shortcuts
// and report the new preference state.
func TestEditorModeShortcutsToggleAndReportPreferences(t *testing.T) {
	src, _, _ := motionTallDoc()
	a, tr := motionApp(t, src)
	var changes []Preferences
	a.OnPreferencesChanged(func(p Preferences) { changes = append(changes, p) })
	tr.Key(0, ui.KeyF8)
	tr.Frame()
	if !a.FocusMode() || len(changes) == 0 || !changes[len(changes)-1].FocusMode {
		t.Fatalf("F8 Focus Mode on=%v changes=%+v", a.FocusMode(), changes)
	}
	tr.Key(0, ui.KeyF9)
	tr.Frame()
	if !a.Typewriter() || len(changes) == 0 || !changes[len(changes)-1].Typewriter || !changes[len(changes)-1].FocusMode {
		t.Fatalf("F9 Typewriter on=%v changes=%+v", a.Typewriter(), changes)
	}
	tr.Key(0, ui.KeyF8)
	tr.Frame()
	if a.FocusMode() || !a.Typewriter() {
		t.Fatalf("F8 did not disable Focus Mode independently: focus=%v typewriter=%v", a.FocusMode(), a.Typewriter())
	}
	tr.Key(0, ui.KeyF9)
	tr.Frame()
	if a.Typewriter() {
		t.Fatal("F9 did not disable Typewriter Mode")
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatal("mode shortcuts changed the source")
	}
	if a.Document().Buffer().CanUndo() {
		t.Fatal("mode shortcuts added an undo step")
	}
	last := changes[len(changes)-1]
	if last.FocusMode || last.Typewriter {
		t.Fatalf("last reported preferences = %+v, want both off", last)
	}
}

// SetPreferences applies saved modes without echoing a user change.
func TestSetPreferencesAppliesModesSilently(t *testing.T) {
	src := "# One\n\nTwo\n"
	a := New(document.New("prefs.md", src))
	calls := 0
	a.OnPreferencesChanged(func(Preferences) { calls++ })
	a.SetPreferences(Preferences{Typewriter: true, FocusMode: true, Zoom: 1})
	if !a.Typewriter() || !a.FocusMode() {
		t.Fatalf("SetPreferences modes = typewriter:%v focus:%v", a.Typewriter(), a.FocusMode())
	}
	if calls != 0 {
		t.Fatalf("SetPreferences reported %d preference changes", calls)
	}
	p := a.Preferences()
	if !p.Typewriter || !p.FocusMode {
		t.Fatalf("Preferences() = %+v", p)
	}
	if a.State().Theme.Tokens[focusDimToken].Color.A == 0 {
		t.Fatal("saved Focus Mode did not select the focus theme before mount")
	}
}

// Focus Mode's active block is the leaf block under the caret expanded to
// whole source lines, covering headings, paragraphs, quotes, list items, code
// fences, tables, math and images; blank lines fall back to the nearest block
// and multiple carets keep each selected block active.
func TestFocusActiveRangesForBlockKinds(t *testing.T) {
	cases := []struct {
		name string
		src  string
		at   string
		want string
	}{
		{"heading", "# Title\n\nBody.\n", "Title", "# Title"},
		{"paragraph", "# Title\n\nBody text.\n", "Body", "Body text."},
		{"quote marker included", "> quoted line\n\nnext\n", "quoted", "> quoted line"},
		{"list marker included", "- item one\n- item two\n\nend\n", "item one", "- item one"},
		{"fenced code", "```go\nfmt.Println()\n```\n\nend\n", "Println", "```go\nfmt.Println()\n```"},
		{"table", "| A | B |\n| --- | --- |\n| 1 | 2 |\n\nend\n", "| 1 |", "| A | B |\n| --- | --- |\n| 1 | 2 |"},
		{"math block", "$$\nx^2\n$$\n\nend\n", "x^2", "$$\nx^2\n$$"},
		{"image line", "![alt](a.png)\n\nend\n", "alt", "![alt](a.png)"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc := markdown.Parse(tc.src)
			off := strings.Index(tc.src, tc.at)
			if off < 0 {
				t.Fatalf("fixture missing %q", tc.at)
			}
			rs := focusActiveRanges(doc, []editor.Selection{{Anchor: off, Head: off}})
			if len(rs) != 1 {
				t.Fatalf("active ranges = %+v, want one", rs)
			}
			got := tc.src[rs[0].Start:rs[0].End]
			if got != tc.want {
				t.Fatalf("active source = %q, want %q", got, tc.want)
			}
			// The complement outside the active range is dimmed; the active
			// range itself has no dim token.
			toks := focusSemanticTokens(doc, []editor.Selection{{Anchor: off, Head: off}}, nil)
			covered := 0
			for _, tok := range toks {
				if tok.Kind != focusDimToken {
					t.Fatalf("unexpected semantic kind %v", tok.Kind)
				}
				if tok.Start < rs[0].End && tok.End > rs[0].Start {
					t.Fatalf("dim token %+v overlaps active %+v", tok, rs[0])
				}
				covered += tok.End - tok.Start
			}
			if covered != len(tc.src)-(rs[0].End-rs[0].Start) {
				t.Fatalf("dim coverage = %d, want complement %d", covered, len(tc.src)-(rs[0].End-rs[0].Start))
			}
		})
	}

	// A caret on the blank line between two paragraphs picks the nearest block,
	// preferring the earlier one on a tie; leading/trailing blank lines pick the
	// only/nearest block.
	doc := markdown.Parse("First.\n\nSecond.\n")
	blank := strings.Index("First.\n\nSecond.\n", "\n\n") + 1
	rs := focusActiveRanges(doc, []editor.Selection{{Anchor: blank, Head: blank}})
	if len(rs) != 1 || "First.\n\nSecond.\n"[rs[0].Start:rs[0].End] != "First." {
		t.Fatalf("blank line active = %+v (%q)", rs, "First.\n\nSecond.\n"[rs[0].Start:rs[0].End])
	}
	eof := len("First.\n\nSecond.\n")
	rs = focusActiveRanges(doc, []editor.Selection{{Anchor: eof, Head: eof}})
	if len(rs) != 1 || "First.\n\nSecond.\n"[rs[0].Start:rs[0].End] != "Second." {
		t.Fatalf("EOF active = %+v", rs)
	}
	leading := markdown.Parse("\n\nOnly.\n")
	rs = focusActiveRanges(leading, []editor.Selection{{Anchor: 0, Head: 0}})
	if len(rs) != 1 || "\n\nOnly.\n"[rs[0].Start:rs[0].End] != "Only." {
		t.Fatalf("leading blank active = %+v", rs)
	}

	// Two carets keep both paragraphs active and dim the middle one.
	src3 := "A.\n\nB.\n\nC.\n"
	doc3 := markdown.Parse(src3)
	offA, offC := strings.Index(src3, "A."), strings.Index(src3, "C.")
	rs = focusActiveRanges(doc3, []editor.Selection{{Anchor: offA, Head: offA}, {Anchor: offC, Head: offC}})
	if len(rs) != 2 {
		t.Fatalf("multi-caret active = %+v, want 2 ranges", rs)
	}
	midB := strings.Index(src3, "B.")
	if rs[0].Start <= midB && midB < rs[0].End || rs[1].Start <= midB && midB < rs[1].End {
		t.Fatalf("middle paragraph stayed active: %+v", rs)
	}
	var dimB bool
	for _, tok := range focusSemanticTokens(doc3, []editor.Selection{{Anchor: offA, Head: offA}, {Anchor: offC, Head: offC}}, nil) {
		if tok.Kind == focusDimToken && tok.Start <= midB && midB < tok.End {
			dimB = true
		}
	}
	if !dimB {
		t.Fatal("middle paragraph not dimmed with two carets")
	}
}

// Focus Mode still applies in Source Code Mode and a selection spanning blocks
// keeps every touched block readable.
func TestFocusSourceModeAndMultiBlockSelection(t *testing.T) {
	src := "One paragraph.\n\nTwo paragraph.\n\nThree paragraph.\n"
	a := New(document.New("source.md", src))
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	a.Apply()
	tr.Frame()
	a.SetFocusMode(true)
	a.ToggleSourceMode()
	tr.Frame()
	st := a.State()
	two := strings.Index(src, "Two")
	st.Select(two, two)
	tr.Frame()
	tr.Frame()
	var dimBefore, dimAfter bool
	for _, tok := range st.SemanticTokens {
		if tok.Kind == focusDimToken {
			if tok.End <= two {
				dimBefore = true
			}
			if tok.Start > two {
				dimAfter = true
			}
		}
	}
	if !dimBefore || !dimAfter {
		t.Fatalf("source mode focus tokens = %+v", st.SemanticTokens)
	}
	// Leave source mode, then select from the first through the third
	// paragraph: all touched blocks stay active, none is dimmed internally.
	a.ToggleSourceMode()
	tr.Frame()
	start := strings.Index(src, "One")
	end := strings.Index(src, "Three") + len("Three paragraph.")
	st.SetSelections(editor.Selection{Anchor: start, Head: end})
	tr.Frame()
	tr.Frame()
	active := focusActiveRanges(a.parsed, st.Selections())
	if len(active) != 3 {
		t.Fatalf("spanning selection active ranges = %+v, want 3", active)
	}
	for _, tok := range st.SemanticTokens {
		if tok.Kind == focusDimToken {
			for _, r := range active {
				if tok.Start < r.End && tok.End > r.Start {
					t.Fatalf("selection-spanning dim %+v overlaps active %+v", tok, r)
				}
			}
		}
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatal("focus selection test changed source")
	}
}

// Focus Mode visibly lowers out-of-focus text contrast in light and dark
// themes while the active paragraph keeps its normal contrast, and follows the
// caret to the next paragraph.
func TestFocusModeRenderedDimmingLightAndDark(t *testing.T) {
	const src = "Active paragraph words here.\n\nDimmed paragraph words here.\n"
	for _, dark := range []bool{false, true} {
		name := "light"
		if dark {
			name = "dark"
		}
		t.Run(name, func(t *testing.T) {
			a := New(document.New("pixels.md", src))
			tr := ui.NewTester(a.Mount, 900, 700)
			t.Cleanup(tr.Close)
			if dark {
				tr.SetDark(true)
			}
			a.Apply()
			tr.Frame()
			tr.Frame()
			st := a.State()
			field, ok := tr.AccessByRole(ui.RoleTextField, "Code editor")
			if !ok {
				t.Fatalf("editor field missing: %v", tr.Texts())
			}
			activeStart := strings.Index(src, "Active")
			dimStart := strings.Index(src, "Dimmed")
			activeEnd := strings.Index(src, "\n\n")
			dimEnd := len(src) - 1
			activeRegion := modeLineRegion(t, st, field.Bounds, activeStart, activeEnd)
			dimRegion := modeLineRegion(t, st, field.Bounds, dimStart, dimEnd)

			// Caret in the active paragraph.
			st.Select(activeStart, activeStart)
			a.Apply()
			tr.Frame()
			a.SetFocusMode(true)
			tr.Frame()
			tr.Frame()

			activeMin, activeMax := modeLumaRange(tr.Image(), activeRegion)
			dimMin, dimMax := modeLumaRange(tr.Image(), dimRegion)
			if !dark {
				if activeMin > 100 || dimMin <= activeMin+40 {
					t.Fatalf("light focus contrast: active min=%d dim min=%d (regions %v %v)", activeMin, dimMin, activeRegion, dimRegion)
				}
			} else {
				if activeMax < 170 || dimMax >= activeMax-40 {
					t.Fatalf("dark focus contrast: active max=%d dim max=%d (regions %v %v)", activeMax, dimMax, activeRegion, dimRegion)
				}
			}

			// Move the caret to the second paragraph: contrast swaps.
			st.Select(dimStart, dimStart)
			tr.Frame()
			tr.Frame()
			activeMin2, activeMax2 := modeLumaRange(tr.Image(), dimRegion)
			dimMin2, dimMax2 := modeLumaRange(tr.Image(), activeRegion)
			if !dark {
				if activeMin2 > 100 || dimMin2 <= activeMin2+40 {
					t.Fatalf("light focus after move: new active min=%d old active dim min=%d", activeMin2, dimMin2)
				}
			} else {
				if activeMax2 < 170 || dimMax2 >= activeMax2-40 {
					t.Fatalf("dark focus after move: new active max=%d old active dim max=%d", activeMax2, dimMax2)
				}
			}
			if got := a.Document().Buffer().String(); got != src {
				t.Fatal("Focus Mode pixel test changed source")
			}
		})
	}
}

func modeLineRegion(t *testing.T, st *editor.State, field ui.Rect, start, end int) image.Rectangle {
	t.Helper()
	r0, ok := st.Rect(start)
	if !ok {
		t.Fatalf("no rect for %d", start)
	}
	r1, ok := st.Rect(end)
	if !ok {
		t.Fatalf("no rect for %d", end)
	}
	minX := min(r0.X, r1.X)
	maxX := max(r0.X, r1.X)
	if maxX <= minX {
		maxX = minX + 40
	}
	y0 := min(r0.Y, r1.Y) - 2
	y1 := max(r0.Y+r0.H, r1.Y+r1.H) + 2
	return image.Rect(
		int(field.X+minX)-2, int(field.Y+y0),
		int(field.X+maxX)+2, int(field.Y+y1),
	)
}

func modeLumaRange(img *image.RGBA, r image.Rectangle) (uint8, uint8) {
	r = r.Intersect(img.Bounds())
	if r.Empty() {
		return 255, 0
	}
	lo, hi := uint8(255), uint8(0)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			c := img.RGBAAt(x, y)
			l := uint8((299*int(c.R) + 587*int(c.G) + 114*int(c.B)) / 1000)
			if l < lo {
				lo = l
			}
			if l > hi {
				hi = l
			}
		}
	}
	return lo, hi
}
