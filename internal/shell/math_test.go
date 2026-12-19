package shell

import (
	"context"
	"errors"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/math"
)

// fakeMathEngine is a renderer the tests control: it counts renders, records
// each request and can be held or made to fail. The real Untie engine loads
// once for the integration and screenshot tests, not for every case.
type fakeMathEngine struct {
	mu        sync.Mutex
	calls     int
	requests  []math.Request
	closed    bool
	closedCh  chan struct{}
	closeOnce sync.Once
	render    func(context.Context, math.Request) (*math.Result, error)
}

func (f *fakeMathEngine) Describe() math.Info {
	return math.Info{Name: "fake", Version: "1.0"}
}

func (f *fakeMathEngine) Render(ctx context.Context, req math.Request) (*math.Result, error) {
	f.mu.Lock()
	f.calls++
	f.requests = append(f.requests, req)
	render := f.render
	f.mu.Unlock()
	if render != nil {
		return render(ctx, req)
	}
	return fakeMathResult(req), nil
}

func (f *fakeMathEngine) Close() error {
	f.mu.Lock()
	f.closed = true
	ch := f.closedCh
	f.mu.Unlock()
	if ch != nil {
		f.closeOnce.Do(func() { close(ch) })
	}
	return nil
}

func (f *fakeMathEngine) snapshot() (calls int, requests []math.Request, closed bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls, append([]math.Request(nil), f.requests...), f.closed
}

// fakeMathResult is a stable laid-out formula: one rule and one path, a
// display width that fills MaxWidth and an inline width that follows the
// source length.
func fakeMathResult(req math.Request) *math.Result {
	w := float32(24 + len([]rune(req.Source))*4)
	if req.Mode == math.Display && req.MaxWidth > 0 {
		w = req.MaxWidth
	}
	return &math.Result{
		Version: math.Version,
		Width:   w,
		Ascent:  10,
		Descent: 4,
		Bounds:  math.Rect{X: 0, Y: -10, Width: w, Height: 14},
		Commands: []math.Command{
			{Kind: math.CommandRule, Paint: math.Paint{Role: math.PaintInk},
				Rect: math.Rect{X: 0, Y: -1, Width: w, Height: 1}},
			{Kind: math.CommandPath, Paint: math.Paint{Role: math.PaintInk},
				Path: []math.Segment{
					{Op: math.SegMoveTo, Points: [3]math.Point{{X: 1, Y: 0}}},
					{Op: math.SegLineTo, Points: [3]math.Point{{X: w - 1, Y: 0}}},
				}},
		},
		AltSpeech: "fake math: " + req.Source,
		AltText:   "fake math text: " + req.Source,
	}
}

func fakeMathResultHeight(req math.Request, ascent, descent float32) *math.Result {
	res := fakeMathResult(req)
	res.Ascent, res.Descent = ascent, descent
	res.Bounds = math.Rect{X: 0, Y: -ascent, Width: res.Width, Height: ascent + descent}
	return res
}

// mathGate holds renders until open, so tests can edit or delete a formula
// while its render is in flight without sleeping.
type mathGate struct {
	started chan struct{}
	release chan struct{}
	once    sync.Once
	result  func(math.Request) *math.Result
}

func newMathGate(result func(math.Request) *math.Result) *mathGate {
	return &mathGate{
		started: make(chan struct{}, 8),
		release: make(chan struct{}),
		result:  result,
	}
}

func (g *mathGate) wait(ctx context.Context, req math.Request) (*math.Result, error) {
	select {
	case g.started <- struct{}{}:
	default:
	}
	select {
	case <-g.release:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if g.result != nil {
		return g.result(req), nil
	}
	return fakeMathResult(req), nil
}

func (g *mathGate) open() { g.once.Do(func() { close(g.release) }) }

func waitMathGate(t *testing.T, g *mathGate) {
	t.Helper()
	select {
	case <-g.started:
	case <-time.After(5 * time.Second):
		t.Fatal("math render did not start")
	}
}

// newMathApp mounts an app whose math loader uses the fake engine.
func newMathApp(t *testing.T, src string, f *fakeMathEngine) (*App, *ui.Tester) {
	t.Helper()
	a := New(document.New("t.md", src))
	a.math.setEngineFactory(func() (math.Engine, error) { return f, nil })
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	return a, tr
}

// settleMath waits for the render and for the posted refresh to run.
func settleMath(a *App, tr *ui.Tester) {
	a.WaitMath()
	tr.Frame()
	tr.Frame()
}

// A display formula becomes one block Above its first line, hides its whole
// source while the caret is outside, and leaves the Markdown bytes alone.
func TestMathBlockPreview(t *testing.T) {
	const src = "intro\n\n$$\nE = mc^2\n$$\n\ntail\n"
	f := &fakeMathEngine{}
	a, tr := newMathApp(t, src, f)
	settleMath(a, tr)

	blocks := a.State().Blocks()
	if len(blocks) != 1 {
		t.Fatalf("%d blocks, want one math block: %+v", len(blocks), blocks)
	}
	b := blocks[0]
	if b.Line != 2 || !b.Above || b.Interactive {
		t.Fatalf("block %+v, want hidden Above line 2", b)
	}
	if b.Height != 34 {
		t.Fatalf("block height %v, want bounds 14 plus two 10 DIP pads", b.Height)
	}
	if b.Label != "fake math: E = mc^2" {
		t.Fatalf("block label %q", b.Label)
	}
	start := strings.Index(src, "$$")
	end := start + len("$$\nE = mc^2\n$$\n")
	rs := a.State().Replacements()
	if len(rs) != 1 || rs[0].Start != start || rs[0].End != end {
		t.Fatalf("replacements %+v, want one empty replacement over %d..%d", rs, start, end)
	}
	if rs[0].Text != "" || rs[0].Content != nil {
		t.Fatalf("replacement %+v should hide the whole block with no content", rs[0])
	}
	if info, ok := tr.AccessByRole(ui.RoleImage, "fake math: E = mc^2"); !ok || info.Bounds.W <= 0 || info.Bounds.H <= 0 {
		t.Fatalf("the formula is not named for assistive technology: %+v (%v)", info, ok)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("source changed to %q", got)
	}
	calls, reqs, _ := f.snapshot()
	if calls != 1 || len(reqs) != 1 {
		t.Fatalf("renders %d requests %+v", calls, reqs)
	}
	req := reqs[0]
	if req.Mode != math.Display || req.Source != "E = mc^2" || req.Size != mathDisplaySize ||
		req.Align != math.AlignCenter || req.MaxWidth <= 0 {
		t.Fatalf("display request %+v", req)
	}
}

// One press on the hidden formula reaches its source; while the source is
// revealed a shield keeps a press on the formula from moving the caret.
func TestMathClickRevealsSourceAndShield(t *testing.T) {
	const src = "$$\nE = mc^2\n$$\n\ntail\n"
	a, tr := newMathApp(t, src, &fakeMathEngine{})
	settleMath(a, tr)

	info, ok := tr.AccessByRole(ui.RoleImage, "fake math: E = mc^2")
	if !ok {
		t.Fatal("no hidden formula to click")
	}
	tr.ClickAt(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
	tr.Frame()
	tr.Frame()
	if got := a.State().Cursor(); got != 0 {
		t.Fatalf("clicking the formula put the caret at %d, want the block start 0", got)
	}
	b := a.State().Blocks()[0]
	if !b.Interactive {
		t.Fatalf("block %+v is not interactive while the source shows", b)
	}
	for _, r := range a.State().Replacements() {
		if r.Start == 0 && r.End > 0 {
			t.Fatalf("the revealed formula is still hidden: %+v", r)
		}
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("the click changed the source to %q", got)
	}

	inside := strings.Index(src, "E =")
	a.State().Select(inside, inside)
	a.Apply()
	tr.Frame()
	group, ok := tr.AccessByRole(ui.RoleGroup, "fake math: E = mc^2")
	if !ok {
		t.Fatalf("no revealed formula group: %v", tr.Texts())
	}
	tr.ClickAt(ui.Point{X: group.Bounds.X + group.Bounds.W/2, Y: group.Bounds.Y + group.Bounds.H/2})
	tr.Frame()
	if got := a.State().Cursor(); got != inside {
		t.Fatalf("a press on the revealed formula moved the caret to %d, want %d", got, inside)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("the shielded press changed the source to %q", got)
	}
}

// Before the first layout the block is a stable placeholder; after a ready
// render an edit keeps the previous height until the new layout arrives.
func TestMathPlaceholderAndHeightKept(t *testing.T) {
	const src = "$$\nx^2\n$$\n\ntail\n"
	gate1 := newMathGate(func(req math.Request) *math.Result { return fakeMathResultHeight(req, 60, 20) })
	gate2 := newMathGate(func(req math.Request) *math.Result { return fakeMathResultHeight(req, 30, 10) })
	t.Cleanup(gate1.open)
	t.Cleanup(gate2.open)
	f := &fakeMathEngine{}
	f.render = func(ctx context.Context, req math.Request) (*math.Result, error) {
		if req.Source == "x^2" {
			return gate1.wait(ctx, req)
		}
		return gate2.wait(ctx, req)
	}
	a, tr := newMathApp(t, src, f)
	waitMathGate(t, gate1)
	if blocks := a.State().Blocks(); len(blocks) != 1 {
		t.Fatalf("loading blocks %+v", blocks)
	}
	b := a.State().Blocks()[0]
	if b.Height != mathPlaceholderHeight || b.Label != "Math formula: x^2" {
		t.Fatalf("loading block %+v, want a %v DIP placeholder", b, mathPlaceholderHeight)
	}
	if !strings.Contains(strings.Join(tr.Texts(), "\n"), "Rendering formula\u2026") {
		t.Fatalf("no loading text: %q", tr.Texts())
	}
	if info, ok := tr.AccessByRole(ui.RoleImage, "Math formula: x^2"); !ok || info.Bounds.W == 0 {
		t.Fatalf("the loading block is not named: %+v (%v)", info, ok)
	}
	gate1.open()
	settleMath(a, tr)
	b = a.State().Blocks()[0]
	if b.Height != 100 || b.Label != "fake math: x^2" {
		t.Fatalf("ready block %+v, want height 100 and alt label", b)
	}

	start := strings.Index(src, "x^2")
	a.doc.Replace(start, start+3, "y^2")
	a.State().Select(a.doc.Buffer().Len(), a.doc.Buffer().Len())
	a.Apply()
	tr.Frame()
	waitMathGate(t, gate2)
	b = a.State().Blocks()[0]
	if b.Height != 100 || b.Label != "Math formula: y^2" {
		t.Fatalf("loading block %+v, want the previous 100 kept", b)
	}
	gate2.open()
	settleMath(a, tr)
	b = a.State().Blocks()[0]
	if b.Height != 60 || b.Label != "fake math: y^2" {
		t.Fatalf("ready block %+v, want height 60", b)
	}
	if got := a.Document().Buffer().String(); got != strings.Replace(src, "x^2", "y^2", 1) {
		t.Fatalf("source %q", got)
	}
}

// A render failure leaves the Markdown source visible for both display and
// inline math instead of a blank slot or an error card.
func TestMathFailureFallsBackToSource(t *testing.T) {
	renderErr := func(context.Context, math.Request) (*math.Result, error) {
		return nil, errors.New("render failed")
	}
	inline := "a $x^2$ b\n"
	inlineStart := strings.Index(inline, "$x^2$")
	for _, tc := range []struct {
		name       string
		src        string
		start, end int
	}{
		{"display", "$$\nx^2\n$$\n\ntail\n", 0, len("$$\nx^2\n$$\n")},
		{"inline", inline, inlineStart, inlineStart + len("$x^2$")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := &fakeMathEngine{render: renderErr}
			a, tr := newMathApp(t, tc.src, f)
			settleMath(a, tr)
			if blocks := a.State().Blocks(); len(blocks) != 0 {
				t.Fatalf("failed math kept a block: %+v", blocks)
			}
			for _, r := range a.State().Replacements() {
				if r.Start < tc.end && r.End > tc.start {
					t.Fatalf("failed math left a replacement over source: %+v", r)
				}
			}
			if got := a.Document().Buffer().String(); got != tc.src {
				t.Fatalf("source changed to %q", got)
			}
			if strings.Contains(strings.Join(tr.Texts(), "\n"), "Rendering formula\u2026") {
				t.Fatalf("failed math still shows a loading card: %q", tr.Texts())
			}
		})
	}
}

// An engine that cannot load reports failure immediately, so its source shows
// without waiting on any formula layout.
func TestMathEngineFailureFallsBackToSource(t *testing.T) {
	const src = "$$\nx^2\n$$\n"
	a := New(document.New("t.md", src))
	a.math.setEngineFactory(func() (math.Engine, error) { return nil, errors.New("no font") })
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	a.WaitMath()
	tr.Frame()
	tr.Frame()
	if blocks := a.State().Blocks(); len(blocks) != 0 {
		t.Fatalf("failed engine kept a block: %+v", blocks)
	}
	for _, r := range a.State().Replacements() {
		if r.Start == 0 && r.End > 0 {
			t.Fatalf("failed engine hid the source: %+v", r)
		}
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("source changed to %q", got)
	}
}

// Inline formulas become measured objects; moving the caret inside one reveals
// its exact source while other formulas stay rendered.
func TestInlineMathRendersAndReveals(t *testing.T) {
	const src = "a $x^2$ b and $y$ c\n"
	f := &fakeMathEngine{}
	a, tr := newMathApp(t, src, f)
	settleMath(a, tr)
	xStart := strings.Index(src, "$x^2$")
	xEnd := xStart + len("$x^2$")
	yStart := strings.Index(src, "$y$")
	yEnd := yStart + len("$y$")
	rs := a.State().Replacements()
	if len(rs) != 2 {
		t.Fatalf("%d replacements, want two inline formulas: %+v", len(rs), rs)
	}
	if rs[0].Start != xStart || rs[0].End != xEnd || rs[0].Width != 36 ||
		rs[0].Label != "fake math: x^2" || rs[0].Content == nil {
		t.Fatalf("first inline replacement %+v", rs[0])
	}
	if rs[1].Start != yStart || rs[1].End != yEnd || rs[1].Width != 28 ||
		rs[1].Label != "fake math: y" || rs[1].Content == nil {
		t.Fatalf("second inline replacement %+v", rs[1])
	}
	if info, ok := tr.AccessByRole(ui.RoleImage, "fake math: x^2"); !ok || info.Bounds.W <= 0 {
		t.Fatalf("inline formula is not named: %+v (%v)", info, ok)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("source changed to %q", got)
	}
	calls, reqs, _ := f.snapshot()
	if calls != 2 || len(reqs) != 2 {
		t.Fatalf("renders %d requests %+v", calls, reqs)
	}
	for _, req := range reqs {
		if req.Mode != math.Inline || req.Size != mathInlineSize || req.MaxWidth != 0 {
			t.Fatalf("inline request %+v", req)
		}
	}

	inside := xStart + 2
	a.State().Select(inside, inside)
	a.Apply()
	tr.Frame()
	rs = a.State().Replacements()
	if len(rs) != 1 || rs[0].Start != yStart || rs[0].End != yEnd {
		t.Fatalf("revealing one inline formula left %+v", rs)
	}
	for _, r := range rs {
		if r.Start < xEnd && r.End > xStart {
			t.Fatalf("revealed inline formula is still hidden: %+v", r)
		}
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("source changed to %q", got)
	}
}

// An inline formula stays as its editable source until its real width is
// known; the ready object then takes the measured width and alt text.
func TestInlineMathLoadingShowsSource(t *testing.T) {
	const src = "a $x^2$ b\n"
	gate := newMathGate(nil)
	t.Cleanup(gate.open)
	f := &fakeMathEngine{}
	f.render = func(ctx context.Context, req math.Request) (*math.Result, error) {
		return gate.wait(ctx, req)
	}
	a, tr := newMathApp(t, src, f)
	waitMathGate(t, gate)
	if rs := a.State().Replacements(); len(rs) != 0 {
		t.Fatalf("loading inline formula hid its source: %+v", rs)
	}
	gate.open()
	settleMath(a, tr)
	start := strings.Index(src, "$x^2$")
	rs := a.State().Replacements()
	if len(rs) != 1 || rs[0].Start != start || rs[0].End != start+len("$x^2$") ||
		rs[0].Width != 36 || rs[0].Label != "fake math: x^2" || rs[0].Content == nil {
		t.Fatalf("ready inline replacement %+v", rs)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("source changed to %q", got)
	}
}

// Formula bytes inside a table stay table source: cell projection does not
// hide them and the main projection never requests a formula for them.
func TestTableCellMathKeepsSource(t *testing.T) {
	if rs, _, _ := cellProjectionWithDefs("$x^2$", "", nil); len(rs) != 0 {
		t.Fatalf("cell projection hid math: %+v", rs)
	}
	var cellText strings.Builder
	for _, span := range cellSpansWithDefs("$x^2$", "") {
		cellText.WriteString(span.Text)
	}
	if got := cellText.String(); got != "$x^2$" {
		t.Fatalf("cell spans %q, want the raw formula source", got)
	}

	const src = "| formula |\n| --- |\n| $x^2$ |\n\nplain\n"
	f := &fakeMathEngine{}
	a, tr := newMathApp(t, src, f)
	settleMath(a, tr)
	if calls, _, _ := f.snapshot(); calls != 0 {
		t.Fatalf("table math was rendered in the main editor: %d renders", calls)
	}
	if len(a.State().Blocks()) != 1 {
		t.Fatalf("table block missing: %+v", a.State().Blocks())
	}
	if !tr.HasText("$x^2$") {
		t.Fatalf("table cell is not showing its source: %q", tr.Texts())
	}
	mathStart := strings.Index(src, "$x^2$")
	a.State().Select(2, 2)
	a.Apply()
	tr.Frame()
	if len(a.State().Blocks()) != 0 {
		t.Fatalf("revealed table kept its grid: %+v", a.State().Blocks())
	}
	for _, r := range a.State().Replacements() {
		if r.Start <= mathStart && r.End > mathStart {
			t.Fatalf("revealed table source hid the formula: %+v", r)
		}
	}
	if calls, _, _ := f.snapshot(); calls != 0 {
		t.Fatalf("revealing a table triggered %d formula renders", calls)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("source changed to %q", got)
	}
}

// A render that is already in flight becomes stale when the block is edited:
// the queued middle edit is dropped and the old result never replaces the
// loading state of the final source.
func TestMathCoalescesEditsAndIgnoresStale(t *testing.T) {
	const src = "$$\na\n$$\n\nx\n"
	gate1 := newMathGate(nil)
	gate2 := newMathGate(func(req math.Request) *math.Result { return fakeMathResultHeight(req, 30, 10) })
	t.Cleanup(gate1.open)
	t.Cleanup(gate2.open)
	f := &fakeMathEngine{}
	f.render = func(ctx context.Context, req math.Request) (*math.Result, error) {
		switch req.Source {
		case "a":
			return gate1.wait(ctx, req)
		case "ccc":
			return gate2.wait(ctx, req)
		default:
			return fakeMathResult(req), nil
		}
	}
	a, tr := newMathApp(t, src, f)
	waitMathGate(t, gate1)
	start := strings.Index(src, "$$\na\n$$") + len("$$\n")
	edit := func(oldLen int, text string) {
		a.doc.Replace(start, start+oldLen, text)
		a.State().Select(a.doc.Buffer().Len(), a.doc.Buffer().Len())
		a.Apply()
		tr.Frame()
	}
	edit(1, "bb")
	edit(2, "ccc")
	if blocks := a.State().Blocks(); len(blocks) != 1 || blocks[0].Height != mathPlaceholderHeight {
		t.Fatalf("loading blocks %+v", blocks)
	}
	gate1.open()
	waitMathGate(t, gate2)
	tr.Frame()
	tr.Frame()
	b := a.State().Blocks()[0]
	if b.Height != mathPlaceholderHeight || b.Label != "Math formula: ccc" {
		t.Fatalf("stale result reached the block: %+v", b)
	}
	gate2.open()
	settleMath(a, tr)
	b = a.State().Blocks()[0]
	if b.Height != 60 || b.Label != "fake math: ccc" {
		t.Fatalf("final block %+v, want the ccc render", b)
	}
	calls, reqs, _ := f.snapshot()
	if calls != 2 || len(reqs) != 2 {
		t.Fatalf("renders %d requests %+v, want only a and ccc", calls, reqs)
	}
	want := []string{"a", "ccc"}
	for i, source := range want {
		if reqs[i].Source != source {
			t.Fatalf("request[%d] source %q, want %q", i, reqs[i].Source, source)
		}
	}
	if got := a.Document().Buffer().String(); got != strings.Replace(src, "$$\na\n$$", "$$\nccc\n$$", 1) {
		t.Fatalf("source %q", got)
	}
}

// The cache holds at most maxEntries formulas, evicting the least recently
// used entry that the current frame does not need.
func TestMathLoaderCacheBound(t *testing.T) {
	f := &fakeMathEngine{closedCh: make(chan struct{})}
	l := newMathLoader()
	l.setEngineFactory(func() (math.Engine, error) { return f, nil })
	l.maxEntries = 2
	reqs := []math.Request{
		{Source: "a", Mode: math.Inline, Size: mathInlineSize},
		{Source: "b", Mode: math.Inline, Size: mathInlineSize},
		{Source: "c", Mode: math.Inline, Size: mathInlineSize},
	}
	for i, req := range reqs {
		l.beginFrame()
		if view := l.request(req, i); view.status != mathLoading {
			t.Fatalf("request %d status %v, want loading", i, view.status)
		}
		l.endFrame()
		l.wait()
		l.beginFrame()
		if view := l.request(req, i); view.status != mathReady {
			t.Fatalf("ready request %d status %v", i, view.status)
		}
		l.endFrame()
	}
	l.mu.Lock()
	n := len(l.entries)
	l.mu.Unlock()
	if n != 2 {
		t.Fatalf("cache entries = %d, want 2", n)
	}
	if calls, _, _ := f.snapshot(); calls != 3 {
		t.Fatalf("renders = %d, want 3", calls)
	}
	l.close()
	select {
	case <-f.closedCh:
	case <-time.After(5 * time.Second):
		t.Fatal("math worker did not close its engine")
	}
}

// A window resize changes the column width a display formula wraps to, so the
// loader asks for a new layout while the block keeps its place.
func TestMathBlockRerendersForColumnResize(t *testing.T) {
	const src = "$$\nx^2\n$$\n\ntail\n"
	f := &fakeMathEngine{}
	a, tr := newMathApp(t, src, f)
	settleMath(a, tr)
	_, before, _ := f.snapshot()
	if len(before) != 1 {
		t.Fatalf("renders before resize %+v", before)
	}
	tr.Resize(420, 700)
	tr.Frame()
	tr.Frame()
	settleMath(a, tr)
	calls, after, _ := f.snapshot()
	if calls != 2 || len(after) != 2 {
		t.Fatalf("renders after resize: calls %d requests %+v", calls, after)
	}
	if after[1].Mode != math.Display || after[1].MaxWidth >= before[0].MaxWidth {
		t.Fatalf("resize request %+v, before %+v", after[1], before[0])
	}
	if got := a.State().Blocks(); len(got) != 1 || got[0].Height <= 0 {
		t.Fatalf("resize lost the display block: %+v", got)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("source changed to %q", got)
	}
}

// The real Untie engine lays out an inline formula and a display block through
// the shell loader without changing the source.
func TestMathUntieIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("the real Untie font load is skipped in -short")
	}
	const src = "Inline $a^2 + b^2 = c^2$ costs $5.\n\n$$\n\\int_0^1 x^2 \\, dx = \\frac{1}{3}\n$$\n\nAfter.\n"
	a := New(document.New("math.md", src))
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	a.WaitMath()
	tr.Frame()
	tr.Frame()

	blocks := a.State().Blocks()
	if len(blocks) != 1 {
		t.Fatalf("%d blocks, want one display formula: %+v", len(blocks), blocks)
	}
	b := blocks[0]
	if b.Height <= 2*mathDisplayPadY || b.Label == "" {
		t.Fatalf("display block %+v has no measured height or label", b)
	}
	start := strings.Index(src, "$a^2")
	end := start + len("$a^2 + b^2 = c^2$")
	found := false
	for _, r := range a.State().Replacements() {
		if r.Start == start && r.End == end {
			found = true
			if r.Width <= 0 || r.Label == "" || r.Content == nil {
				t.Fatalf("inline formula replacement %+v has no measured width or label", r)
			}
		}
	}
	if !found {
		t.Fatalf("inline formula was not replaced: %+v", a.State().Replacements())
	}
	cost := strings.Index(src, "$5")
	for _, r := range a.State().Replacements() {
		if r.Start < cost+2 && r.End > cost {
			t.Fatalf("currency was parsed as math: %+v", r)
		}
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("source changed to %q", got)
	}

	inside := strings.Index(src, "\\int")
	a.State().Select(inside, inside)
	a.Apply()
	tr.Frame()
	if got := a.State().Blocks(); len(got) != 1 || !got[0].Interactive {
		t.Fatalf("revealed display formula blocks %+v", got)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("revealing changed the source to %q", got)
	}
}

// TestMathScreenshot keeps headless visual evidence of inline formulas, two
// display blocks and a revealed block; PAPER_SCREENSHOT=1 writes the images.
func TestMathScreenshot(t *testing.T) {
	if os.Getenv("PAPER_SCREENSHOT") != "1" {
		t.Skip("set PAPER_SCREENSHOT=1 to write docs/images/math-*.png")
	}
	if testing.Short() {
		t.Skip("the real Untie font load is skipped in -short")
	}
	const src = "# Math preview\n\n" +
		"Inline math $a^2 + b^2 = c^2$ sits in a paragraph, and $5 stays currency.\n\n" +
		"$$\n\\int_0^1 x^2 \\, dx = \\frac{1}{3}\n$$\n\n" +
		"A matrix:\n\n$$\n\\begin{pmatrix} a & b \\\\ c & d \\end{pmatrix}\n$$\n\n" +
		"After the formulas.\n"
	a := New(document.New("math.md", src))
	tr := ui.NewTester(a.Mount, 900, 900)
	t.Cleanup(tr.Close)
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	a.WaitMath()
	tr.Frame()
	tr.Frame()
	writeScreenshot(t, tr, "math-rendering.png")

	inside := strings.Index(src, "\\int")
	a.State().Select(inside, inside)
	a.Apply()
	tr.Frame()
	tr.Frame()
	writeScreenshot(t, tr, "math-revealed.png")
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("the screenshot run changed the source to %q", got)
	}
}
