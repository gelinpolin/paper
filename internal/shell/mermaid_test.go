package shell

import (
	"context"
	"errors"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/mermaid"
)

// fakeDiagramEngine is a renderer the tests control: it counts renders,
// records each request and can be held or made to fail. The real engine loads
// once for the one integration test, not for every case.
type fakeDiagramEngine struct {
	mu       sync.Mutex
	calls    int
	requests []mermaid.Request
	closed   bool
	render   func(mermaid.Request) (mermaid.Result, error)
}

func (f *fakeDiagramEngine) Describe() mermaid.Capabilities {
	return mermaid.Capabilities{
		Name:    "fake",
		Version: "1.0",
		Formats: []mermaid.Format{mermaid.SVG},
		Kinds:   []string{"flowchart", "sequence"},
	}
}

func (f *fakeDiagramEngine) Render(_ context.Context, req mermaid.Request) (mermaid.Result, error) {
	f.mu.Lock()
	f.calls++
	f.requests = append(f.requests, req)
	render := f.render
	f.mu.Unlock()
	if render != nil {
		return render(req)
	}
	return fakeDiagramResult(200, 100, "flowchart"), nil
}

func (f *fakeDiagramEngine) Close() error {
	f.mu.Lock()
	f.closed = true
	f.mu.Unlock()
	return nil
}

func (f *fakeDiagramEngine) snapshot() (calls int, requests []mermaid.Request, closed bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls, append([]mermaid.Request(nil), f.requests...), f.closed
}

// fakeDiagramResult is a parseable SVG of the given display size.
func fakeDiagramResult(width, height float32, kind string) mermaid.Result {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100" viewBox="0 0 200 100">` +
		`<rect x="0" y="0" width="200" height="100" fill="#eeeeee"/>` +
		`<path d="M10 50 L190 50" stroke="#333333"/></svg>`
	return mermaid.Result{Format: mermaid.SVG, Data: []byte(svg), Width: width, Height: height, Kind: kind}
}

// renderGate holds every render until open, so a test can edit or delete the
// block while a render is in flight without sleeping.
type renderGate struct {
	started chan struct{}
	release chan struct{}
	once    sync.Once
}

func newRenderGate() *renderGate {
	return &renderGate{started: make(chan struct{}, 8), release: make(chan struct{})}
}

func (g *renderGate) wait(req mermaid.Request) (mermaid.Result, error) {
	select {
	case g.started <- struct{}{}:
	default:
	}
	<-g.release
	return fakeDiagramResult(200, 100, "flowchart"), nil
}

func (g *renderGate) open() { g.once.Do(func() { close(g.release) }) }

// gatedEngine is a fake whose renders wait on a gate.
func gatedEngine() (*fakeDiagramEngine, *renderGate) {
	f := &fakeDiagramEngine{}
	g := newRenderGate()
	f.render = g.wait
	return f, g
}

// newDiagramApp mounts an app whose Mermaid loader uses the fake engine.
func newDiagramApp(t *testing.T, src string, f *fakeDiagramEngine) (*App, *ui.Tester) {
	t.Helper()
	a := New(document.New("t.md", src))
	a.mermaid.setEngineFactory(func() (mermaid.Engine, error) { return f, nil })
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	return a, tr
}

// settle waits for the render and for the posted refresh to run.
func settle(a *App, tr *ui.Tester) {
	a.WaitDiagrams()
	tr.Frame()
	tr.Frame()
}

// mermaidBlock returns the app's one Mermaid block.
func mermaidBlock(t *testing.T, a *App) (blockIndex int) {
	t.Helper()
	for i, b := range a.State().Blocks() {
		if strings.HasPrefix(b.Label, "Mermaid") {
			return i
		}
	}
	t.Fatalf("no Mermaid block: %+v", a.State().Blocks())
	return -1
}

// A fenced Mermaid block becomes one block Above its opening fence, hides its
// whole source while the caret is outside, and leaves the bytes alone.
func TestMermaidPreviewBlock(t *testing.T) {
	const src = "```mermaid\ngraph TD\n  A-->B\n```\n\nx\n"
	f := &fakeDiagramEngine{}
	a, tr := newDiagramApp(t, src, f)
	settle(a, tr)

	blocks := a.State().Blocks()
	if len(blocks) != 1 {
		t.Fatalf("%d blocks, want one: %+v", len(blocks), blocks)
	}
	b := blocks[0]
	if b.Line != 0 || !b.Above || !b.Interactive {
		t.Fatalf("block %+v, want Above line 0 and interactive for controls", b)
	}
	if b.Height != 100 {
		t.Fatalf("block height %v, want the 200x100 SVG scaled to 100 DIP", b.Height)
	}
	if b.Label != "Mermaid flowchart diagram" {
		t.Fatalf("label %q", b.Label)
	}
	rs := a.State().Replacements()
	if len(rs) != 1 || rs[0].Start != 0 || rs[0].End != len("```mermaid\ngraph TD\n  A-->B\n```\n") {
		t.Fatalf("replacements %+v, want one over the whole block", rs)
	}
	info, ok := tr.AccessByRole(ui.RoleImage, "Mermaid flowchart diagram")
	if !ok || info.Bounds.W == 0 || info.Bounds.H == 0 {
		t.Fatalf("the diagram is not named for assistive technology: %+v (%v)", info, ok)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("source changed to %q", got)
	}
	if calls, reqs, _ := f.snapshot(); calls != 1 || reqs[0].Source != "graph TD\n  A-->B\n" {
		t.Fatalf("renders %d requests %+v", calls, reqs)
	}
}

// A click on the hidden diagram reaches the source in one click: the caret
// lands at the block's start and the source replaces the diagram in place,
// as in Typora (no diagram-plus-source stack).
func TestMermaidClickReachesSource(t *testing.T) {
	const src = "```mermaid\ngraph TD\n  A-->B\n```\n\ntail\n"
	a, tr := newDiagramApp(t, src, &fakeDiagramEngine{})
	settle(a, tr)

	info, ok := tr.AccessByRole(ui.RoleImage, "Mermaid flowchart diagram")
	if !ok {
		t.Fatal("no diagram to click")
	}
	tr.ClickAt(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
	tr.Frame()
	tr.Frame()

	if got := a.State().Cursor(); got != 0 {
		t.Fatalf("clicking the diagram put the caret at %d, want the block start 0", got)
	}
	if blocks := a.State().Blocks(); len(blocks) != 0 {
		t.Fatalf("editing source left diagram blocks in place: %+v", blocks)
	}
	for _, r := range a.State().Replacements() {
		if r.Start == 0 && r.End > 0 {
			t.Fatalf("the revealed block is still hidden: %+v", r)
		}
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("the click changed the source to %q", got)
	}
}

// Putting the caret inside the block shows only its source in place (the
// ready diagram block is not drawn), and leaving the block brings the
// diagram back with the source unchanged.
func TestMermaidRevealReplacesDiagram(t *testing.T) {
	const src = "```mermaid\ngraph TD\n  A-->B\n```\n\ntail\n"
	a, tr := newDiagramApp(t, src, &fakeDiagramEngine{})
	settle(a, tr)

	// Put the caret inside the block's code.
	inside := strings.Index(src, "graph")
	a.State().Select(inside, inside)
	a.Apply()
	tr.Frame()
	if hiddenAtStart(a) {
		t.Fatalf("revealed block source is still hidden: %+v", a.State().Replacements())
	}
	if blocks := a.State().Blocks(); len(blocks) != 0 {
		t.Fatalf("revealed ready diagram still drew a block: %+v", blocks)
	}
	if _, ok := tr.AccessByRole(ui.RoleGroup, "Mermaid flowchart diagram"); ok {
		t.Fatalf("revealed ready diagram still shows its preview")
	}

	// Leaving the block restores the preview and hides its source again.
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	tr.Frame()
	if b := a.State().Blocks()[mermaidBlock(t, a)]; b.Height != 100 {
		t.Fatalf("leaving the block restored height %v, want 100", b.Height)
	}
	if !hiddenAtStart(a) {
		t.Fatalf("leaving the block left its source visible: %+v", a.State().Replacements())
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("reveal cycle changed the source to %q", got)
	}
}

// Before the first render the block is a stable placeholder; an edit or a
// theme change keeps the last ready height instead of collapsing the page.
func TestMermaidPlaceholderAndHeightKept(t *testing.T) {
	const src = "```mermaid\ngraph TD\n  A-->B\n```\n\ntail\n"
	gate1, gate2 := newRenderGate(), newRenderGate()
	f := &fakeDiagramEngine{}
	calls := 0
	f.render = func(req mermaid.Request) (mermaid.Result, error) {
		calls++
		switch calls {
		case 1:
			return gate1.wait(req)
		case 2:
			return gate2.wait(req)
		}
		return fakeDiagramResult(200, 100, "flowchart"), nil
	}
	a, tr := newDiagramApp(t, src, f)
	t.Cleanup(gate1.open)
	t.Cleanup(gate2.open)

	select {
	case <-gate1.started:
	case <-time.After(5 * time.Second):
		t.Fatal("the render never started")
	}
	b := a.State().Blocks()[mermaidBlock(t, a)]
	if b.Height != diagramPlaceholderHeight || b.Label != "Mermaid diagram" {
		t.Fatalf("loading block %+v, want a %v DIP placeholder", b, diagramPlaceholderHeight)
	}
	if !strings.Contains(strings.Join(tr.Texts(), "\n"), "Rendering Mermaid diagram") {
		t.Fatalf("no loading text: %q", tr.Texts())
	}
	if info, ok := tr.AccessByRole(ui.RoleGroup, "Mermaid diagram rendering"); !ok || info.Bounds.W == 0 {
		t.Fatalf("the loading card is not a named group: %+v (%v)", info, ok)
	}

	gate1.open()
	settle(a, tr)
	if b := a.State().Blocks()[mermaidBlock(t, a)]; b.Height != 100 {
		t.Fatalf("ready height %v, want 100", b.Height)
	}

	// Edit the code: the render is a new key, and the block keeps 100 DIP
	// until the new SVG is ready.
	a.doc.Replace(strings.Index(src, "A-->B"), strings.Index(src, "A-->B")+5, "A-->C")
	tr.Frame()
	if b := a.State().Blocks()[mermaidBlock(t, a)]; b.Height != 100 {
		t.Fatalf("height %v during a re-render, want the previous 100", b.Height)
	}
	gate2.open()
	settle(a, tr)
	if got := a.Document().Buffer().String(); got != strings.Replace(src, "A-->B", "A-->C", 1) {
		t.Fatalf("source %q", got)
	}
}

// Invalid Mermaid shows a compact card with its position, never a raw
// renderer string, and the source is one press away.
func TestMermaidErrorCard(t *testing.T) {
	const src = "```mermaid\nnot a diagram\n```\n\ntail\n"
	f := &fakeDiagramEngine{render: func(mermaid.Request) (mermaid.Result, error) {
		return mermaid.Result{}, &mermaid.RenderError{
			Code: mermaid.CodeSyntax, Line: 2, Column: 5, Message: "invalid Mermaid syntax",
		}
	}}
	a, tr := newDiagramApp(t, src, f)
	settle(a, tr)

	b := a.State().Blocks()[mermaidBlock(t, a)]
	if b.Height != diagramErrorHeight {
		t.Fatalf("error height %v, want %v", b.Height, diagramErrorHeight)
	}
	if b.Label != "Mermaid diagram" {
		t.Fatalf("error label %q", b.Label)
	}
	texts := strings.Join(tr.Texts(), "\n")
	if !strings.Contains(texts, "Mermaid syntax error at 2:5") {
		t.Fatalf("error card text %q", texts)
	}
	if !strings.Contains(texts, "Press the diagram to edit the source") {
		t.Fatalf("error card has no one-click hint: %q", texts)
	}
	// A syntax error keeps the source one press away rather than showing it
	// below the card.
	if b := a.State().Blocks()[mermaidBlock(t, a)]; b.Interactive {
		t.Fatalf("a syntax error's block revealed its source unasked: %+v", b)
	}
	if !hiddenAtStart(a) {
		t.Fatalf("a syntax error left its source showing: %+v", a.State().Replacements())
	}

	info, ok := tr.AccessByRole(ui.RoleGroup, "Mermaid diagram error")
	if !ok {
		t.Fatal("no error card to press")
	}
	tr.ClickAt(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
	tr.Frame()
	tr.Frame()
	if got := a.State().Cursor(); got != 0 {
		t.Fatalf("pressing the error card put the caret at %d, want 0", got)
	}
	if b := a.State().Blocks()[mermaidBlock(t, a)]; !b.Interactive {
		t.Fatalf("the block did not reveal its source: %+v", b)
	}
}

// A renderer failure that is not a RenderError keeps its raw text out of the
// frame, and a renderer that returns a broken SVG falls back to source.
func TestMermaidRawErrorsDoNotLeak(t *testing.T) {
	const src = "```mermaid\ngraph TD\nA-->B\n```\n\ntail\n"
	for _, tc := range []struct {
		name string
		re   func(mermaid.Request) (mermaid.Result, error)
	}{
		{"goja error", func(mermaid.Request) (mermaid.Result, error) {
			return mermaid.Result{}, errors.New("goja: PeleExplosion raw secret")
		}},
		{"unparseable svg", func(mermaid.Request) (mermaid.Result, error) {
			return mermaid.Result{Format: mermaid.SVG, Data: []byte("not an svg"), Width: 10, Height: 10, Kind: "flowchart"}, nil
		}},
		{"unsupported svg", func(mermaid.Request) (mermaid.Result, error) {
			svg := `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20"><rect width="5" height="5" filter="url(#f)"/></svg>`
			return mermaid.Result{Format: mermaid.SVG, Data: []byte(svg), Width: 20, Height: 20, Kind: "flowchart"}, nil
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, tr := newDiagramApp(t, src, &fakeDiagramEngine{render: tc.re})
			settle(a, tr)
			if b := a.State().Blocks()[mermaidBlock(t, a)]; b.Height != diagramErrorHeight {
				t.Fatalf("height %v, want the %v DIP error card", b.Height, diagramErrorHeight)
			}
			texts := strings.Join(tr.Texts(), "\n")
			if strings.Contains(texts, "PeleExplosion") || strings.Contains(texts, "raw secret") ||
				strings.Contains(texts, "not an svg") {
				t.Fatalf("raw renderer text leaked: %q", texts)
			}
			// Any failure other than a syntax error falls back to editable
			// source below the card, so the block is never blank.
			if b := a.State().Blocks()[mermaidBlock(t, a)]; !b.Interactive {
				t.Fatalf("a renderer failure did not reveal its source: %+v", b)
			}
			if hiddenAtStart(a) {
				t.Fatalf("a renderer failure hid its source: %+v", a.State().Replacements())
			}
			if got := a.Document().Buffer().String(); got != src {
				t.Fatalf("source changed to %q", got)
			}
		})
	}
}

// hiddenAtStart reports whether the block at the start of the document is
// hidden by one whole-block replacement.
func hiddenAtStart(a *App) bool {
	for _, r := range a.State().Replacements() {
		if r.Start == 0 && r.End > 0 {
			return true
		}
	}
	return false
}

// A tall diagram is clamped to a fraction of the viewport and keeps its
// aspect ratio; a small one is not widened or enlarged.
func TestMermaidHeightClamp(t *testing.T) {
	for _, tc := range []struct {
		name         string
		w, h         float32
		viewport     float64
		wantW, wantH float32
	}{
		{"small", 200, 100, 671, 200, 100},
		{"wide", 1280, 640, 671, 640, 320},
		{"tall", 1000, 2000, 671, 184.5, 369.05},
		{"panel", 1000, 2000, 0, 640, 1280}, // unit-only: no viewport, so no clamp
	} {
		t.Run(tc.name, func(t *testing.T) {
			w, h := diagramFit(tc.w, tc.h, tc.viewport)
			if !closeEnough(w, tc.wantW) || !closeEnough(h, tc.wantH) {
				t.Fatalf("fit(%v,%v,%v) = %vx%v, want %vx%v", tc.w, tc.h, tc.viewport, w, h, tc.wantW, tc.wantH)
			}
			if tc.wantW > 0 && tc.wantH > 0 && !closeEnough(w/h, tc.w/tc.h) {
				t.Fatalf("aspect %v, want %v", w/h, tc.w/tc.h)
			}
			if tc.wantW > diagramMaxWidth {
				t.Fatalf("fit widened past %v: %v", diagramMaxWidth, w)
			}
		})
	}

	// The app's block uses the same fit, at its real viewport.
	const src = "```mermaid\ngraph TD\nA-->B\n```\n\ntail\n"
	a, tr := newDiagramApp(t, src, &fakeDiagramEngine{render: func(mermaid.Request) (mermaid.Result, error) {
		return fakeDiagramResult(1000, 2000, "flowchart"), nil
	}})
	settle(a, tr)
	viewport := float32(a.State().ViewportHeight())
	if viewport <= 0 {
		t.Fatal("the editor has no viewport height")
	}
	b := a.State().Blocks()[mermaidBlock(t, a)]
	if !closeEnough(b.Height, viewport*diagramViewportFraction) {
		t.Fatalf("block height %v, want %v", b.Height, viewport*diagramViewportFraction)
	}
}

func closeEnough(a, b float32) bool {
	d := a - b
	if d < 0 {
		d = -d
	}
	return d < 0.1
}

// One cache key renders and parses once, however many frames and blocks ask
// for it; identical source in two blocks shares the parsed SVG.
func TestMermaidCacheOneRenderOneParse(t *testing.T) {
	const block = "```mermaid\ngraph TD\nA-->B\n```\n"
	const src = block + "\ntext\n\n" + block
	f := &fakeDiagramEngine{}
	a, tr := newDiagramApp(t, src, f)
	settle(a, tr)
	if blocks := a.State().Blocks(); len(blocks) != 2 {
		t.Fatalf("%d blocks, want 2", len(blocks))
	}
	if calls, _, _ := f.snapshot(); calls != 1 {
		t.Fatalf("%d renders for one cache key, want 1", calls)
	}
	if got := a.mermaidParses(); got != 1 {
		t.Fatalf("%d parses, want 1", got)
	}
	for i := 0; i < 5; i++ {
		a.Apply()
		tr.Frame()
	}
	if calls, _, _ := f.snapshot(); calls != 1 {
		t.Fatalf("%d renders after repeated Apply, want 1", calls)
	}
	if got := a.mermaidParses(); got != 1 {
		t.Fatalf("%d parses after repeated Apply, want 1", got)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("source changed to %q", got)
	}

	// A different source is a different key.
	a.doc.Replace(strings.Index(src, "A-->B"), strings.Index(src, "A-->B")+5, "A-->C")
	tr.Frame()
	settle(a, tr)
	if calls, _, _ := f.snapshot(); calls != 2 {
		t.Fatalf("%d renders after an edit, want 2", calls)
	}
}

// mermaidParses reads the loader's parse count under its lock.
func (a *App) mermaidParses() int {
	a.mermaid.mu.Lock()
	defer a.mermaid.mu.Unlock()
	return a.mermaid.parses
}

// Edits faster than the renderer coalesce: a queued render for a block the
// user has already changed again is dropped, so the preview catches up in at
// most one extra render instead of replaying every keystroke.
func TestMermaidEditsCoalesceQueuedRenders(t *testing.T) {
	const src = "```mermaid\ngraph TD\nA-->B\n```\n\ntail\n"
	f, gate := gatedEngine()
	a, tr := newDiagramApp(t, src, f)
	t.Cleanup(gate.open)
	select {
	case <-gate.started:
	case <-time.After(5 * time.Second):
		t.Fatal("the render never started")
	}
	for _, code := range []string{"A-->C", "A-->D"} {
		start := strings.Index(a.doc.Src(), "A-->")
		a.doc.Replace(start, start+5, code)
		latest := a.doc.Src()
		a.State().Select(len(latest), len(latest))
		a.Apply()
	}
	gate.open()
	settle(a, tr)
	if calls, _, _ := f.snapshot(); calls != 2 {
		t.Fatalf("%d renders for two edits during one render, want 2 (the running one and the last)", calls)
	}
	if b := a.State().Blocks()[mermaidBlock(t, a)]; b.Height != 100 {
		t.Fatalf("height %v, want the last render's 100", b.Height)
	}
	if got := a.doc.Src(); got != "```mermaid\ngraph TD\nA-->D\n```\n\ntail\n" {
		t.Fatalf("source %q", got)
	}
}

// A render that lands after the block moved draws on the current line; one
// that lands after the block was deleted cannot put it back.
func TestMermaidStaleRenderCannotResurrect(t *testing.T) {
	const src = "```mermaid\ngraph TD\nA-->B\n```\n\ntail\n"
	t.Run("moved", func(t *testing.T) {
		f, gate := gatedEngine()
		a, tr := newDiagramApp(t, src, f)
		t.Cleanup(gate.open)
		select {
		case <-gate.started:
		case <-time.After(5 * time.Second):
			t.Fatal("the render never started")
		}
		a.doc.Replace(0, 0, "new\n")
		latest := a.doc.Src()
		a.State().Select(len(latest), len(latest))
		a.Apply()
		gate.open()
		settle(a, tr)
		b := a.State().Blocks()[mermaidBlock(t, a)]
		if b.Line != 1 {
			t.Fatalf("the block landed on line %d, want 1", b.Line)
		}
		if b.Height != 100 {
			t.Fatalf("block height %v, want the finished render's 100", b.Height)
		}
		for _, b := range a.State().Blocks() {
			if b.Line == 0 {
				t.Fatalf("a stale block stayed on line 0: %+v", a.State().Blocks())
			}
		}
		if got := a.doc.Src(); got != latest {
			t.Fatalf("the late render changed the source to %q", got)
		}
	})

	t.Run("deleted", func(t *testing.T) {
		f, gate := gatedEngine()
		a, tr := newDiagramApp(t, src, f)
		t.Cleanup(gate.open)
		select {
		case <-gate.started:
		case <-time.After(5 * time.Second):
			t.Fatal("the render never started")
		}
		blockEnd := len("```mermaid\ngraph TD\nA-->B\n```\n")
		a.doc.Replace(0, blockEnd, "")
		latest := a.doc.Src()
		a.State().Select(len(latest), len(latest))
		a.Apply()
		if blocks := a.State().Blocks(); len(blocks) != 0 {
			t.Fatalf("a block survived the deletion: %+v", blocks)
		}
		gate.open()
		settle(a, tr)
		if blocks := a.State().Blocks(); len(blocks) != 0 {
			t.Fatalf("the late render put a block back: %+v", blocks)
		}
		if got := a.doc.Src(); got != latest {
			t.Fatalf("the late render changed the source to %q", got)
		}
	})

	t.Run("source changed", func(t *testing.T) {
		f, gate := gatedEngine()
		a, tr := newDiagramApp(t, src, f)
		t.Cleanup(gate.open)
		select {
		case <-gate.started:
		case <-time.After(5 * time.Second):
			t.Fatal("the render never started")
		}
		a.doc.Replace(strings.Index(src, "A-->B"), strings.Index(src, "A-->B")+5, "A-->C")
		latest := a.doc.Src()
		a.State().Select(len(latest), len(latest))
		a.Apply()
		gate.open()
		settle(a, tr)
		if calls, _, _ := f.snapshot(); calls != 2 {
			t.Fatalf("%d renders, want one per source", calls)
		}
		if b := a.State().Blocks()[mermaidBlock(t, a)]; b.Height != 100 {
			t.Fatalf("height %v, want the latest render's 100", b.Height)
		}
		if got := a.doc.Src(); got != latest {
			t.Fatalf("the render changed the source to %q", got)
		}
	})
}

// A theme change rerenders under a new key with the new palette, and the block
// keeps its height across the swap.
func TestMermaidThemeChangeRendersAgain(t *testing.T) {
	const src = "```mermaid\ngraph TD\nA-->B\n```\n\ntail\n"
	f := &fakeDiagramEngine{}
	a, tr := newDiagramApp(t, src, f)
	settle(a, tr)
	if calls, _, _ := f.snapshot(); calls != 1 {
		t.Fatalf("%d renders, want 1", calls)
	}
	tr.SetDark(true)
	tr.Frame()
	settle(a, tr)
	tr.Frame()
	calls, reqs, _ := f.snapshot()
	if calls != 2 {
		t.Fatalf("%d renders after the theme change, want 2", calls)
	}
	if !reqs[1].Theme.Dark {
		t.Fatalf("the second render's theme is not dark: %+v", reqs[1].Theme)
	}
	if reqs[1].Theme.Background == reqs[0].Theme.Background {
		t.Fatalf("the dark render kept the light background %q", reqs[1].Theme.Background)
	}
	if b := a.State().Blocks()[mermaidBlock(t, a)]; b.Height != 100 {
		t.Fatalf("height %v after the theme change, want 100", b.Height)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("the theme change changed the source to %q", got)
	}
}

// The cache is bounded by entry count and SVG bytes, dropping the least
// recently used first.
func TestMermaidCacheEviction(t *testing.T) {
	l := newDiagramLoader()
	l.frame = 1
	l.maxEntries = 2
	l.maxBytes = 1000
	for _, key := range []string{"a", "b", "c"} {
		e := &diagramEntry{status: diagramReady, view: diagramView{status: diagramReady, bytes: 100}}
		e.bytes = 100
		l.entries[key] = e
		l.bytes += 100
		l.touch(e)
	}
	l.evictLocked()
	if len(l.entries) != 2 {
		t.Fatalf("%d entries after eviction, want 2", len(l.entries))
	}
	if _, ok := l.entries["a"]; ok {
		t.Fatalf("the least recently used entry survived: %+v", l.entries)
	}
	// A byte budget evicts before the count is reached.
	l = newDiagramLoader()
	l.frame = 1
	l.maxEntries = 10
	l.maxBytes = 250
	for _, key := range []string{"a", "b", "c"} {
		e := &diagramEntry{status: diagramReady, bytes: 100}
		l.entries[key] = e
		l.bytes += 100
		l.touch(e)
	}
	l.evictLocked()
	if len(l.entries) != 2 {
		t.Fatalf("%d entries after byte eviction, want 2", len(l.entries))
	}
	if _, ok := l.entries["a"]; ok {
		t.Fatalf("the least recently used entry survived the byte budget: %+v", l.entries)
	}
}

// The cache key covers the source, theme and font; the renderer's identity is
// recorded with each entry, and an entry from another renderer is not reused.
func TestDiagramKey(t *testing.T) {
	light := mermaid.Theme{Background: "#ffffff"}
	dark := mermaid.Theme{Dark: true, Background: "#1b1b1f"}
	if diagramKey("a", light, "") == diagramKey("b", light, "") {
		t.Fatal("the source is not in the key")
	}
	if diagramKey("a", light, "") == diagramKey("a", dark, "") {
		t.Fatal("the theme is not in the key")
	}
	if diagramKey("a", light, "Sans") == diagramKey("a", light, "Serif") {
		t.Fatal("the font is not in the key")
	}
	if diagramKey("a", light, "Sans") != diagramKey("a", light, "Sans") {
		t.Fatal("the same render has two keys")
	}

	l := newDiagramLoader()
	l.closed = true
	l.renderer = "fake@1.0"
	key := diagramKey("x", light, "")
	l.entries[key] = &diagramEntry{status: diagramReady, renderer: "other@1"}
	view := l.request("x", light, "", 0)
	if view.status == diagramReady {
		t.Fatalf("an entry from another renderer was reused: %+v", view)
	}
	if _, ok := l.entries[key]; ok {
		t.Fatal("the stale renderer's entry stayed cached")
	}
}

// The real renderer draws a diagram MyGo parses whole, and the app shows it
// through the same block path. This is the one test that pays the engine load.
func TestMermaidRealRendererIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("the real Pele engine load is skipped in -short")
	}
	engine, err := mermaid.New()
	if err != nil {
		t.Fatal(err)
	}
	defer engine.Close()
	result, err := engine.Render(context.Background(), mermaid.Request{
		Source: "graph TD\n  A[Start] --> B[Done]\n", MaxWidth: 480,
	})
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	svg, err := ui.ParseSVG(result.Data)
	if err != nil {
		t.Fatalf("parse the real SVG: %v", err)
	}
	if bad := svg.Unsupported(); len(bad) != 0 {
		t.Fatalf("MyGo leaves out %v of the real diagram", bad)
	}

	const src = "```mermaid\ngraph TD\n  A --> B\n```\n\ntail\n"
	a := New(document.New("t.md", src))
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	a.WaitDiagrams()
	tr.Frame()
	tr.Frame()
	b := a.State().Blocks()[mermaidBlock(t, a)]
	if b.Height <= 0 || b.Height > diagramMaxWidth {
		t.Fatalf("real diagram block height %v", b.Height)
	}
	if b.Label != "Mermaid flowchart diagram" {
		t.Fatalf("real diagram label %q", b.Label)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("the real render changed the source to %q", got)
	}
}

// Every diagram family the backend claims parses whole in MyGo. A backend
// whose SVG has unsupported elements is a failure for this path, not a silent
// partial drawing (ADR 0018 point 4).
func TestMermaidFamiliesParseWhole(t *testing.T) {
	if testing.Short() {
		t.Skip("the real Pele engine load is skipped in -short")
	}
	engine, err := mermaid.New()
	if err != nil {
		t.Fatal(err)
	}
	defer engine.Close()
	for _, fx := range []struct {
		name   string
		source string
	}{
		{"flowchart", "flowchart LR\n  用户[用户] -->|提交| 网关[API 网关]\n  网关 --> 数据库[(数据库)]"},
		{"sequence", "sequenceDiagram\n  Alice->>John: Hello John\n  John-->>Alice: Great!"},
		{"class", "classDiagram\n  Animal <|-- Duck\n  Animal : +int age\n  class Duck{\n    +swim()\n  }"},
		{"state", "stateDiagram-v2\n  [*] --> Still\n  Still --> Moving\n  Moving --> [*]"},
		{"er", "erDiagram\n  CUSTOMER ||--o{ ORDER : places\n  ORDER ||--|{ LINE-ITEM : contains"},
		{"pie", "pie title Pets\n  \"Dogs\" : 386\n  \"Cats\" : 85"},
		{"gantt", "gantt\n  title A plan\n  dateFormat YYYY-MM-DD\n  section One\n  Task :a1, 2024-01-01, 30d"},
		{"mindmap", "mindmap\n  root((mindmap))\n    Origins\n      Long history"},
		{"journey", "journey\n  title My day\n  section Work\n    Make tea: 5: Me"},
		{"gitGraph", "gitGraph\n  commit\n  branch develop\n  checkout develop\n  commit"},
		{"timeline", "timeline\n  title History\n  2002 : LinkedIn\n  2004 : Facebook"},
		{"quadrant", "quadrantChart\n  title Reach\n  x-axis Low --> High\n  y-axis Low --> High\n  Campaign A: [0.3, 0.6]"},
	} {
		t.Run(fx.name, func(t *testing.T) {
			result, err := engine.Render(context.Background(), mermaid.Request{Source: fx.source, MaxWidth: 480})
			if err != nil {
				t.Fatalf("render: %v", err)
			}
			svg, err := ui.ParseSVG(result.Data)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			if bad := svg.Unsupported(); len(bad) != 0 {
				t.Fatalf("MyGo leaves out %v of a %s diagram", bad, fx.name)
			}
		})
	}
}

// The keyboard enters the block in one step, as the spike measured: moving up
// from the line after the fence skips the hidden lines and lands on the block
// start, which reveals the source below the diagram.
func TestMermaidKeyboardEntry(t *testing.T) {
	const src = "```mermaid\ngraph TD\nA-->B\n```\n\ntail"
	a, tr := newDiagramApp(t, src, &fakeDiagramEngine{})
	settle(a, tr)
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	if b := a.State().Blocks()[mermaidBlock(t, a)]; !b.Interactive {
		t.Fatalf("the ready block is not interactive while hidden: %+v", b)
	}
	for i := 0; i < 3; i++ {
		a.State().Run(editor.MoveUp)
		a.Apply()
		tr.Frame()
		if got := a.State().Cursor(); got == 0 {
			break
		}
	}
	if got := a.State().Cursor(); got != 0 {
		t.Fatalf("moving up left the caret at %d, want the block start 0", got)
	}
	if blocks := a.State().Blocks(); len(blocks) != 0 {
		t.Fatalf("keyboard entry left the diagram preview over its source: %+v", blocks)
	}
	for _, r := range a.State().Replacements() {
		if r.Start == 0 && r.End > 0 {
			t.Fatalf("keyboard entry kept the source hidden: %+v", r)
		}
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("keyboard entry changed the source to %q", got)
	}
}

// A CJK IME composition inside a revealed Mermaid block commits through the
// focused editor like ordinary input, keeps the fence source byte-exact around
// it, and undoes in one step.
func TestMermaidCJKIMECompositionInRevealedBlock(t *testing.T) {
	const src = "```mermaid\ngraph TD\n  开始 --> 结束\n```\n\ntail\n"
	a, tr := newDiagramApp(t, src, &fakeDiagramEngine{})
	settle(a, tr)
	pos := strings.Index(src, "开始")
	a.State().Select(pos, pos)
	a.Apply()
	tr.Frame()
	tr.Compose("中文", 2)
	tr.Type("中文")
	tr.Frame()
	want := "```mermaid\ngraph TD\n  中文开始 --> 结束\n```\n\ntail\n"
	if got := a.Document().Buffer().String(); got != want {
		t.Fatalf("CJK IME commit inside revealed Mermaid:\ngot  %q\nwant %q", got, want)
	}
	// The source remains one editable Mermaid block; leaving it hides source again.
	a.State().Run(editor.Undo)
	a.Apply()
	tr.Frame()
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("one undo after IME commit left %q, want %q", got, src)
	}
}

// A ready diagram is interactive both hidden (for its controls) and revealed
// (for the shield); a hidden error card still falls through to reveal.
func TestMermaidBlockInteractiveFollowsReveal(t *testing.T) {
	const src = "```mermaid\ngraph TD\nA-->B\n```\n\ntail\n"
	a, tr := newDiagramApp(t, src, &fakeDiagramEngine{})
	settle(a, tr)
	if b := a.State().Blocks()[mermaidBlock(t, a)]; !b.Interactive {
		t.Fatalf("a hidden ready block is not interactive: %+v", b)
	}
	a.State().Select(strings.Index(src, "graph"), strings.Index(src, "graph"))
	a.Apply()
	tr.Frame()
	if blocks := a.State().Blocks(); len(blocks) != 0 {
		t.Fatalf("a revealed ready diagram still drew a block: %+v", blocks)
	}
	// No descriptor on an empty block: it stays ordinary fenced source.
	const emptySrc = "```mermaid\n```\n"
	empty := New(document.New("t.md", emptySrc))
	tr2 := ui.NewTester(empty.Mount, 900, 700)
	t.Cleanup(tr2.Close)
	empty.State().Select(len(emptySrc), len(emptySrc))
	empty.Apply()
	tr2.Frame()
	for _, b := range empty.State().Blocks() {
		if strings.HasPrefix(b.Label, "Mermaid") {
			t.Fatalf("an empty Mermaid block got a preview: %+v", b)
		}
	}
	if len(empty.State().Replacements()) != 2 {
		t.Fatalf("an empty Mermaid block did not stay ordinary fenced source: %+v", empty.State().Replacements())
	}
}

// TestMermaidScreenshot keeps headless evidence of the preview: one image
// with the source hidden behind the diagram, one with the source shown in
// place while editing. It runs only when asked for, so an ordinary test
// writes nothing.
func TestMermaidScreenshot(t *testing.T) {
	if os.Getenv("PAPER_SCREENSHOT") != "1" {
		t.Skip("set PAPER_SCREENSHOT=1 to write docs/images/m5-mermaid-*.png")
	}
	const src = "# Mermaid preview\n\n" +
		"Outside the block the diagram stands in for its source:\n\n" +
		"```mermaid\ngraph TD\n  A[开始] --> B{判断}\n  B -->|是| C[结束]\n  B -->|否| D[重试]\n  D --> B\n```\n\n" +
		"Inside it the exact source shows below the diagram.\n"
	if testing.Short() {
		t.Skip("the real Pele engine load is skipped in -short")
	}
	a := New(document.New("mermaid.md", src))
	tr := ui.NewTester(a.Mount, 900, 900)
	t.Cleanup(tr.Close)
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	a.WaitDiagrams()
	tr.Frame()
	tr.Frame()
	if blocks := a.State().Blocks(); len(blocks) != 1 {
		t.Fatalf("%d blocks in the screenshot, want 1: %+v", len(blocks), blocks)
	}
	writeScreenshot(t, tr, "m5-mermaid-block.png")
	for i := 0; i < 2; i++ {
		if err := tr.Click("Zoom in Mermaid diagram"); err != nil {
			t.Fatalf("zoom inline for screenshot: %v", err)
		}
	}
	tr.Frame()
	writeScreenshot(t, tr, "m5-mermaid-inline-zoom.png")
	if err := tr.Click("Reset Mermaid diagram zoom"); err != nil {
		t.Fatalf("reset inline for screenshot: %v", err)
	}
	tr.Frame()

	// The full-screen viewer opens from the inline control and closes back to
	// the same block and source.
	if err := tr.Click("Open Mermaid diagram full screen"); err != nil {
		t.Fatalf("open full screen for screenshot: %v", err)
	}
	tr.Frame()
	tr.Advance(time.Second)
	writeScreenshot(t, tr, "m5-mermaid-fullscreen.png")
	for i := 0; i < 4; i++ {
		if err := tr.Click("Zoom in full-screen Mermaid diagram"); err != nil {
			t.Fatalf("zoom full screen for screenshot: %v", err)
		}
	}
	tr.Frame()
	writeScreenshot(t, tr, "m5-mermaid-fullscreen-zoom.png")
	if err := tr.Click("Close full-screen Mermaid diagram"); err != nil {
		t.Fatalf("close full screen for screenshot: %v", err)
	}
	tr.Frame()
	tr.Frame()

	// The dark palette is baked into a fresh render; the block keeps its
	// height but not its SVG.
	tr.SetDark(true)
	tr.Frame()
	a.WaitDiagrams()
	tr.Frame()
	tr.Frame()
	writeScreenshot(t, tr, "m5-mermaid-dark.png")
	tr.SetDark(false)
	tr.Frame()
	a.WaitDiagrams()
	tr.Frame()

	inside := strings.Index(src, "graph TD")
	a.State().Select(inside, inside)
	a.Apply()
	tr.Frame()
	tr.Frame()
	if blocks := a.State().Blocks(); len(blocks) != 0 {
		t.Fatalf("the revealed diagram still drew a preview block: %+v", blocks)
	}
	writeScreenshot(t, tr, "m5-mermaid-revealed.png")
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("the screenshot run changed the source to %q", got)
	}
}

// writeScreenshot writes a headless window image into docs/images.
func writeScreenshot(t *testing.T, tr *ui.Tester, name string) {
	t.Helper()
	out := filepath.Join("..", "..", "docs", "images")
	f, err := os.CreateTemp(out, "."+name+"-*.png")
	if err != nil {
		t.Fatal(err)
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if err := png.Encode(f, tr.Image()); err != nil {
		f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(tmp, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(tmp, filepath.Join(out, name)); err != nil {
		t.Fatal(err)
	}
}

// A window resize re-fits the diagram: the 55% clamp follows the viewport, so
// the revealed source stays reachable, and resizing back restores the height.
func TestMermaidHeightFollowsResize(t *testing.T) {
	const src = "```mermaid\ngraph TD\nA-->B\n```\n\ntail\n"
	a, tr := newDiagramApp(t, src, &fakeDiagramEngine{render: func(mermaid.Request) (mermaid.Result, error) {
		return fakeDiagramResult(1000, 2000, "flowchart"), nil
	}})
	settle(a, tr)
	b := a.State().Blocks()[mermaidBlock(t, a)]
	wide := b.Height
	viewport := float32(a.State().ViewportHeight())
	if viewport <= 0 || !closeEnough(wide, viewport*diagramViewportFraction) {
		t.Fatalf("900x700 block height %v, viewport %v", wide, viewport)
	}

	tr.Resize(900, 400)
	tr.Frame()
	tr.Frame()
	short := a.State().Blocks()[mermaidBlock(t, a)].Height
	shortViewport := float32(a.State().ViewportHeight())
	if shortViewport >= viewport {
		t.Fatalf("viewport %v after shrinking, want less than %v", shortViewport, viewport)
	}
	if !closeEnough(short, shortViewport*diagramViewportFraction) {
		t.Fatalf("400-tall block height %v, want %v", short, shortViewport*diagramViewportFraction)
	}
	if short >= wide {
		t.Fatalf("height %v did not shrink from %v", short, wide)
	}
	if short >= shortViewport {
		t.Fatalf("the %v DIP diagram fills the %v DIP editor, leaving no room for its source", short, shortViewport)
	}

	tr.Resize(900, 700)
	tr.Frame()
	tr.Frame()
	if got := a.State().Blocks()[mermaidBlock(t, a)].Height; !closeEnough(got, wide) {
		t.Fatalf("height %v after resizing back, want %v", got, wide)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("resizing changed the source to %q", got)
	}
}

// contextEngine is a renderer whose Render returns only when the loader's
// context is canceled, and whose Close is observable: a shutdown that never
// cancels would leave it blocked and the engine open.
type contextEngine struct {
	started  chan struct{}
	closed   chan struct{}
	start    sync.Once
	closeOne sync.Once
}

func newContextEngine() *contextEngine {
	return &contextEngine{started: make(chan struct{}), closed: make(chan struct{})}
}

func (e *contextEngine) Describe() mermaid.Capabilities {
	return mermaid.Capabilities{Name: "context", Version: "1", Formats: []mermaid.Format{mermaid.SVG}}
}

func (e *contextEngine) Render(ctx context.Context, _ mermaid.Request) (mermaid.Result, error) {
	e.start.Do(func() { close(e.started) })
	<-ctx.Done()
	return mermaid.Result{}, ctx.Err()
}

func (e *contextEngine) Close() error {
	e.closeOne.Do(func() { close(e.closed) })
	return nil
}

// Closing the loader cancels the in-flight render and ends the engine; it does
// not wait for the renderer's own deadline on the UI thread.
func TestDiagramLoaderCloseCancelsRender(t *testing.T) {
	l := newDiagramLoader()
	engine := newContextEngine()
	l.setEngineFactory(func() (mermaid.Engine, error) { return engine, nil })
	l.setPost(func() {})
	if view := l.request("graph TD\nA-->B\n", mermaid.Theme{}, "", 0); view.status != diagramLoading {
		t.Fatalf("first request is %+v, want loading", view)
	}
	select {
	case <-engine.started:
	case <-time.After(5 * time.Second):
		t.Fatal("the render never started")
	}
	l.close()
	select {
	case <-engine.closed:
	case <-time.After(2 * time.Second):
		t.Fatal("the engine did not close after the loader closed")
	}
	if view := l.request("graph TD\nA-->B\n", mermaid.Theme{}, "", 0); view.status != diagramFailed {
		t.Fatalf("a request after close is %+v, want failed", view)
	}
}

// The window's cleanup reaches the loader: Tester.Close cancels the render and
// closes the engine, so no runtime outlives its window.
func TestMermaidEngineClosesWithWindow(t *testing.T) {
	const src = "```mermaid\ngraph TD\nA-->B\n```\n\ntail\n"
	a := New(document.New("t.md", src))
	engine := newContextEngine()
	a.mermaid.setEngineFactory(func() (mermaid.Engine, error) { return engine, nil })
	tr := ui.NewTester(a.Mount, 900, 700)
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	select {
	case <-engine.started:
	case <-time.After(5 * time.Second):
		tr.Close()
		t.Fatal("the render never started")
	}
	tr.Close()
	select {
	case <-engine.closed:
	case <-time.After(2 * time.Second):
		t.Fatal("closing the window left the engine open")
	}
}

// A palette-only theme change (same light/dark mode, different colors) still
// invalidates the diagram and renders again under the new colors.
func TestMermaidPaletteOnlyThemeRendersAgain(t *testing.T) {
	const src = "```mermaid\ngraph TD\nA-->B\n```\n\ntail\n"
	f := &fakeDiagramEngine{}
	a, tr := newDiagramApp(t, src, f)
	settle(a, tr)
	if calls, _, _ := f.snapshot(); calls != 1 {
		t.Fatalf("%d renders, want 1", calls)
	}
	theme := *ui.LightTheme()
	theme.Background = s.Hex("#fafafa")
	a.ctx.SetTheme(&theme)
	tr.Frame()
	settle(a, tr)
	calls, reqs, _ := f.snapshot()
	if calls != 2 {
		t.Fatalf("%d renders after a palette-only change, want 2", calls)
	}
	if reqs[1].Theme.Dark || reqs[1].Theme.Background != "#fafafa" {
		t.Fatalf("the second render's theme %+v, want the new light palette", reqs[1].Theme)
	}
	if b := a.State().Blocks()[mermaidBlock(t, a)]; b.Height != 100 {
		t.Fatalf("height %v across the palette change, want 100", b.Height)
	}
}

// The cache never drops a loading entry, whose queued or running render would
// then have nowhere to land: with more diagrams than cache entries, each
// diagram's first render still completes.
func TestMermaidCacheKeepsLoadingEntries(t *testing.T) {
	// More diagrams than the cache's entry bound, so an eviction that is not
	// careful would drop a block whose render is still queued.
	const count = 70
	var src strings.Builder
	for i := 0; i < count; i++ {
		fmt.Fprintf(&src, "```mermaid\ngraph TD\nA%d-->B\n```\n\n", i)
	}
	f := &fakeDiagramEngine{}
	a := New(document.New("t.md", src.String()))
	a.mermaid.setEngineFactory(func() (mermaid.Engine, error) { return f, nil })
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	a.State().Select(len(src.String()), len(src.String()))
	a.Apply()
	tr.Frame()
	// Wait without frames: no posted Apply may re-request an evicted key, so
	// the cache state after the first round is what the assertion sees.
	a.WaitDiagrams()
	if calls, _, _ := f.snapshot(); calls != count {
		t.Fatalf("%d renders for %d blocks, want one each (a loading entry was dropped)", calls, count)
	}
	a.mermaid.mu.Lock()
	loading := 0
	for _, e := range a.mermaid.entries {
		if e.status == diagramLoading {
			loading++
		}
	}
	a.mermaid.mu.Unlock()
	if loading != 0 {
		t.Fatalf("%d entries still loading after the renders", loading)
	}
	// Every entry belongs to the current projection, so the cache pins them
	// past its count bound: the next frames reuse the SVGs instead of
	// rendering them again forever.
	for i := 0; i < 3; i++ {
		tr.Frame()
		a.WaitDiagrams()
	}
	tr.Frame()
	if calls, _, _ := f.snapshot(); calls != count {
		t.Fatalf("%d renders after the frames, want the first %d only", calls, count)
	}
	labels := 0
	for _, b := range a.State().Blocks() {
		if b.Label == "Mermaid flowchart diagram" {
			labels++
		}
	}
	if labels != count {
		t.Fatalf("%d ready diagrams in the frame, want %d", labels, count)
	}
}

// Two different Mermaid blocks in one document render separately, keep their
// own kinds and sit on their own fence lines.
func TestMermaidTwoDiagrams(t *testing.T) {
	const src = "```mermaid\ngraph TD\nA-->B\n```\n\nbetween\n\n```mermaid\nsequenceDiagram\nA->>B: hi\n```\n"
	f := &fakeDiagramEngine{render: func(req mermaid.Request) (mermaid.Result, error) {
		if strings.Contains(req.Source, "sequenceDiagram") {
			return fakeDiagramResult(300, 120, "sequence"), nil
		}
		return fakeDiagramResult(200, 100, "flowchart"), nil
	}}
	a, tr := newDiagramApp(t, src, f)
	settle(a, tr)
	blocks := a.State().Blocks()
	if len(blocks) != 2 {
		t.Fatalf("%d blocks, want 2: %+v", len(blocks), blocks)
	}
	if blocks[0].Line != 0 || blocks[0].Label != "Mermaid flowchart diagram" || blocks[0].Height != 100 {
		t.Fatalf("first block %+v", blocks[0])
	}
	secondFence := strings.LastIndex(src, "```mermaid")
	line := strings.Count(src[:secondFence], "\n")
	if blocks[1].Line != line || blocks[1].Label != "Mermaid sequence diagram" || blocks[1].Height != 120 {
		t.Fatalf("second block %+v, want line %d", blocks[1], line)
	}
	if calls, _, _ := f.snapshot(); calls != 2 {
		t.Fatalf("%d renders for two different diagrams, want 2", calls)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("source changed to %q", got)
	}
}

// A CRLF document previews and reveals exactly like an LF one, with the line
// endings covered by the hidden range and the source untouched.
func TestMermaidCRLFDocument(t *testing.T) {
	const src = "intro\r\n\r\n```mermaid\r\ngraph TD\r\nA-->B\r\n```\r\n\r\ntail\r\n"
	// The editor's snapshot is LF (the per-line endings live beside it), so
	// the projection's ranges address the LF view while saving keeps CRLF.
	lf := strings.ReplaceAll(src, "\r\n", "\n")
	a, tr := newDiagramApp(t, src, &fakeDiagramEngine{})
	a.State().Select(len(a.Document().Src()), len(a.Document().Src()))
	a.Apply()
	settle(a, tr)
	b := a.State().Blocks()[mermaidBlock(t, a)]
	if b.Height != 100 || b.Label != "Mermaid flowchart diagram" {
		t.Fatalf("block %+v", b)
	}
	start := strings.Index(lf, "```mermaid")
	end := start + len("```mermaid\ngraph TD\nA-->B\n```\n")
	found := false
	for _, r := range a.State().Replacements() {
		if r.Start == start && r.End == end {
			found = true
		}
	}
	if !found {
		t.Fatalf("no whole-block replacement over %d..%d: %+v", start, end, a.State().Replacements())
	}
	inside := start + len("```mermaid\r\n")
	a.State().Select(inside, inside)
	a.Apply()
	tr.Frame()
	for _, r := range a.State().Replacements() {
		if r.Start < end && r.End > start {
			t.Fatalf("the revealed CRLF block is still hidden: %+v", r)
		}
	}
	if got := a.Document().Src(); got != lf {
		t.Fatalf("the snapshot changed to %q", got)
	}
	if got := string(a.Document().Bytes()); got != src {
		t.Fatalf("saving no longer writes the CRLF source: %q", got)
	}
}

// Timeout and too-large failures are cards too, with their stable sentences,
// and they fall back to editable source because a card cannot explain them.
func TestMermaidTimeoutAndTooLargeCards(t *testing.T) {
	const src = "```mermaid\ngraph TD\nA-->B\n```\n\ntail\n"
	for _, tc := range []struct {
		code string
		text string
	}{
		{mermaid.CodeTimeout, "Diagram took too long to render"},
		{mermaid.CodeTooLarge, "Diagram is too large to render"},
	} {
		t.Run(tc.code, func(t *testing.T) {
			f := &fakeDiagramEngine{render: func(mermaid.Request) (mermaid.Result, error) {
				return mermaid.Result{}, &mermaid.RenderError{Code: tc.code, Message: "raw renderer text"}
			}}
			a, tr := newDiagramApp(t, src, f)
			settle(a, tr)
			if b := a.State().Blocks()[mermaidBlock(t, a)]; b.Height != diagramErrorHeight {
				t.Fatalf("height %v, want %v", b.Height, diagramErrorHeight)
			}
			if texts := strings.Join(tr.Texts(), "\n"); !strings.Contains(texts, tc.text) {
				t.Fatalf("card text %q, want %q", texts, tc.text)
			}
			if hiddenAtStart(a) {
				t.Fatalf("a %s failure kept its source hidden: %+v", tc.code, a.State().Replacements())
			}
			if got := a.Document().Buffer().String(); got != src {
				t.Fatalf("source changed to %q", got)
			}
		})
	}
}

// Zoom controls live on the hidden ready diagram; zoom grows the block so the
// diagram is never cropped vertically (only a width wider than the column is
// clipped sideways and pannable); zoom percentage, clamping, drag pan and
// Ctrl+wheel zoom update derived motion state; Fit returns to the fitted size.
func TestMermaidInlineZoomPanAndReset(t *testing.T) {
	const src = "```mermaid\ngraph TD\nA-->B\n```\n\ntail\n"
	a, tr := newDiagramApp(t, src, &fakeDiagramEngine{})
	settle(a, tr)
	code := "graph TD\nA-->B\n"
	if _, ok := tr.AccessByRole(ui.RoleButton, "Zoom in Mermaid diagram"); !ok {
		t.Fatalf("zoom in button missing: %v", tr.Texts())
	}
	if err := tr.Click("Zoom in Mermaid diagram"); err != nil {
		t.Fatalf("zoom in click: %v", err)
	}
	tr.Frame()
	m := a.diagramStates[code]
	if m == nil || !closeEnough(m.zoom, diagramZoomStep) {
		t.Fatalf("zoom after + = %+v, want %v", m, diagramZoomStep)
	}
	if b := a.State().Blocks()[mermaidBlock(t, a)]; !closeEnough(b.Height, 125) {
		t.Fatalf("zoom did not grow the block to 125: %v", b.Height)
	}
	if !closeEnough(m.vw, 250) || !closeEnough(m.vh, 125) || !closeEnough(m.iw, 200) || !closeEnough(m.ih, 100) {
		t.Fatalf("inline viewport grew wrongly: %+v", m)
	}
	texts := strings.Join(tr.Texts(), "|")
	if !strings.Contains(texts, "125%") || !strings.Contains(texts, "Fit") {
		t.Fatalf("zoom percentage or Fit control not shown: %v", tr.Texts())
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("zoom changed source to %q", got)
	}
	for i := 0; i < 12; i++ {
		if err := tr.Click("Zoom in Mermaid diagram"); err != nil {
			t.Fatalf("zoom in repeated: %v", err)
		}
	}
	tr.Frame()
	m = a.diagramStates[code]
	if !closeEnough(m.zoom, diagramMaxZoom) {
		t.Fatalf("zoom did not clamp at %v: %v", diagramMaxZoom, m.zoom)
	}
	if b := a.State().Blocks()[mermaidBlock(t, a)]; !closeEnough(b.Height, 400) {
		t.Fatalf("max zoom block height %v, want 400", b.Height)
	}
	if err := tr.Click("Reset Mermaid diagram zoom"); err != nil {
		t.Fatalf("reset click: %v", err)
	}
	tr.Frame()
	m = a.diagramStates[code]
	if !closeEnough(m.zoom, 1) || m.panX != 0 || m.panY != 0 {
		t.Fatalf("reset motion %+v", m)
	}
	if b := a.State().Blocks()[mermaidBlock(t, a)]; !closeEnough(b.Height, 100) {
		t.Fatalf("reset block height %v, want 100", b.Height)
	}

	// At max zoom the 200 DIP diagram is wider than the editor column, so
	// horizontal drag pans while the block height still shows it whole.
	for i := 0; i < 12; i++ {
		if err := tr.Click("Zoom in Mermaid diagram"); err != nil {
			t.Fatal(err)
		}
	}
	tr.Frame()
	m = a.diagramStates[code]
	if m.iw*m.zoom <= m.vw {
		t.Fatalf("expected horizontal overflow at max zoom: %+v", m)
	}
	info, ok := tr.AccessByRole(ui.RoleImage, "Mermaid flowchart diagram")
	if !ok {
		t.Fatal("no diagram image for drag")
	}
	center := ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2}
	tr.Drag(center, ui.Point{X: center.X + 30, Y: center.Y + 12})
	tr.Frame()
	m = a.diagramStates[code]
	if m.panX <= 0 {
		t.Fatalf("drag did not pan sideways: %+v", m)
	}
	if m.panY != 0 {
		t.Fatalf("vertical pan appeared although the whole height is visible: %+v", m)
	}
	tr.Drag(center, ui.Point{X: center.X + 2000, Y: center.Y + 2000})
	tr.Frame()
	m = a.diagramStates[code]
	maxX := (m.iw*m.zoom - m.vw) / 2
	maxY := (m.ih*m.zoom - m.vh) / 2
	if m.panX > maxX+0.01 || m.panX < -maxX-0.01 || m.panY > maxY+0.01 || m.panY < -maxY-0.01 {
		t.Fatalf("pan escaped bounds %+v max %v,%v", m, maxX, maxY)
	}
	if maxY != 0 {
		t.Fatalf("inline max zoom left the height cropped: maxY=%v motion=%+v", maxY, m)
	}

	// Ctrl+wheel zooms out around the pointer; plain wheel still scrolls the
	// document and leaves the zoom alone.
	before := m.zoom
	tr.HoldModifiers(ui.Ctrl)
	tr.Scroll(center, 0, 30)
	tr.HoldModifiers(0)
	tr.Frame()
	m = a.diagramStates[code]
	if m.zoom >= before {
		t.Fatalf("Ctrl+wheel did not zoom out: %v -> %v", before, m.zoom)
	}
	before = m.zoom
	tr.Scroll(center, 0, 30)
	tr.Frame()
	if a.diagramStates[code].zoom != before {
		t.Fatalf("plain wheel changed zoom: %v -> %v", before, a.diagramStates[code].zoom)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("interaction changed source to %q", got)
	}
}

// Full screen opens a modal viewer from the inline control, zooms and pans
// independently, closes by its Close button or Escape, and leaves source and
// caret untouched.
func TestMermaidFullScreenViewer(t *testing.T) {
	const src = "```mermaid\ngraph TD\nA-->B\n```\n\ntail\n"
	a, tr := newDiagramApp(t, src, &fakeDiagramEngine{})
	settle(a, tr)
	before := a.State().Cursor()
	if err := tr.Click("Open Mermaid diagram full screen"); err != nil {
		t.Fatalf("open full screen: %v", err)
	}
	tr.Frame()
	tr.Frame()
	if !a.diagramFullOpen.Peek() {
		t.Fatal("full-screen dialog did not open")
	}
	if _, ok := tr.AccessByRole(ui.RoleDialog, "Mermaid diagram full screen"); !ok {
		t.Fatalf("full-screen dialog missing from accessibility: %v", tr.Texts())
	}
	if err := tr.Click("Zoom in full-screen Mermaid diagram"); err != nil {
		t.Fatalf("full-screen zoom: %v", err)
	}
	tr.Frame()
	if !closeEnough(a.diagramFull.motion.zoom, diagramZoomStep) {
		t.Fatalf("full-screen zoom %v", a.diagramFull.motion.zoom)
	}
	// The preview pane on the right is the drag/wheel surface.
	info, ok := tr.AccessByRole(ui.RoleImage, "Mermaid flowchart diagram")
	if !ok || info.Bounds.W == 0 || info.Bounds.H == 0 {
		t.Fatalf("no full-screen preview pane: %+v (%v)", info, ok)
	}
	center := ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2}
	tr.Drag(center, ui.Point{X: center.X + 30, Y: center.Y + 12})
	tr.Frame()
	if a.diagramFull.motion.panX <= 0 {
		t.Fatalf("full-screen drag did not pan: %+v", a.diagramFull.motion)
	}
	// Ctrl+wheel zooms the full-screen viewer; plain wheel does not.
	beforeZoom := a.diagramFull.motion.zoom
	tr.HoldModifiers(ui.Ctrl)
	tr.Scroll(center, 0, -30)
	tr.HoldModifiers(0)
	tr.Frame()
	if a.diagramFull.motion.zoom <= beforeZoom {
		t.Fatalf("full-screen Ctrl+wheel did not zoom in: %v -> %v", beforeZoom, a.diagramFull.motion.zoom)
	}
	beforeZoom = a.diagramFull.motion.zoom
	tr.Scroll(center, 0, 30)
	tr.Frame()
	if a.diagramFull.motion.zoom != beforeZoom {
		t.Fatalf("full-screen plain wheel changed zoom: %v -> %v", beforeZoom, a.diagramFull.motion.zoom)
	}
	if err := tr.Click("Close full-screen Mermaid diagram"); err != nil {
		t.Fatalf("close full screen: %v", err)
	}
	tr.Frame()
	tr.Frame()
	if a.diagramFullOpen.Peek() {
		t.Fatal("Close left the full-screen dialog open")
	}
	// Open again and close with Escape.
	if err := tr.Click("Open Mermaid diagram full screen"); err != nil {
		t.Fatalf("reopen full screen: %v", err)
	}
	tr.Frame()
	tr.Frame()
	tr.Key(0, ui.KeyEscape)
	tr.Frame()
	tr.Frame()
	if a.diagramFullOpen.Peek() {
		t.Fatal("Escape left the full-screen dialog open")
	}
	if got := a.State().Cursor(); got != before {
		t.Fatalf("full-screen interaction moved the caret to %d, want %d", got, before)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("full-screen interaction changed source to %q", got)
	}
}

// A narrow window fits the diagram to the editor width and preserves its
// aspect ratio; widening restores the fitted size.
func TestMermaidNarrowWindowFit(t *testing.T) {
	w, h := diagramFitTo(1000, 400, 671, 300)
	if !closeEnough(w, 300) || !closeEnough(h, 120) {
		t.Fatalf("diagramFitTo narrow = %vx%v, want 300x120", w, h)
	}
	const src = "```mermaid\ngraph TD\nA-->B\n```\n\ntail\n"
	a, tr := newDiagramApp(t, src, &fakeDiagramEngine{render: func(mermaid.Request) (mermaid.Result, error) {
		return fakeDiagramResult(1000, 400, "flowchart"), nil
	}})
	settle(a, tr)
	wide := a.State().Blocks()[mermaidBlock(t, a)].Height
	if wide <= 0 || wide > diagramMaxWidth {
		t.Fatalf("wide diagram block height %v", wide)
	}
	tr.Resize(360, 700)
	tr.Frame()
	tr.Frame()
	if got := len(a.State().Blocks()); got != 1 {
		t.Fatalf("narrow resize lost the diagram block: %d", got)
	}
	// A resize rebuilds the fit; the block height follows the narrower column.
	narrow := a.State().Blocks()[mermaidBlock(t, a)].Height
	if narrow >= wide || narrow <= 0 {
		t.Fatalf("narrow diagram height %v did not shrink from %v", narrow, wide)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("narrow resize changed source to %q", got)
	}
}

// The full screen viewer shares the same ready view, but uses its own fit.
func TestMermaidFullScreenFit(t *testing.T) {
	w, h := diagramFitFull(1000, 400, 600, 300)
	if !closeEnough(w, 600) || !closeEnough(h, 240) {
		t.Fatalf("diagramFitFull = %vx%v, want 600x240", w, h)
	}
	sw, sh := diagramFitFull(100, 50, 600, 300)
	if !closeEnough(sw, 600) || !closeEnough(sh, 300) {
		t.Fatalf("diagramFitFull small = %vx%v, want 600x300", sw, sh)
	}
}

// diagramImageRaster lays the SVG image out at the zoomed size so MyGo
// re-rasterizes the vector sharp there; only the 4096-pixel MyGo picture cap
// falls back to a residual pose scale, keeping the visual size exact.
func TestDiagramImageRaster(t *testing.T) {
	w, h, pose := diagramImageRaster(4, 200, 100, 1)
	if !closeEnough(w, 800) || !closeEnough(h, 400) || pose != 1 {
		t.Fatalf("4x raster = %vx%v pose %v, want 800x400 pose 1", w, h, pose)
	}
	w, h, pose = diagramImageRaster(2, 200, 100, 2)
	if !closeEnough(w, 400) || !closeEnough(h, 200) || pose != 1 {
		t.Fatalf("2x at device scale 2 = %vx%v pose %v, want 400x200 pose 1", w, h, pose)
	}
	w, h, pose = diagramImageRaster(4, 1000, 500, 4)
	if w > (diagramMaxRasterSide-diagramRasterMargin)/4+0.2 {
		t.Fatalf("capped raster width %v exceeds the MyGo picture cap", w)
	}
	if pose <= 1 {
		t.Fatalf("past the picture cap pose scale = %v, want a residual scale", pose)
	}
	if !closeEnough(w*pose, 4000) || !closeEnough(h*pose, 2000) {
		t.Fatalf("capped visual size = %vx%v, want 4000x2000", w*pose, h*pose)
	}
	w, h, pose = diagramImageRaster(0.5, 200, 100, 1)
	if !closeEnough(w, 100) || !closeEnough(h, 50) || pose != 1 {
		t.Fatalf("0.5x raster = %vx%v pose %v, want 100x50 pose 1", w, h, pose)
	}
}

// A zoomed Mermaid SVG is rasterized at its zoomed layout size, so the
// rendered edge stays as crisp as the vector instead of blurring across the
// old bitmap upscale.
func TestMermaidZoomRasterizesVectorAtZoomedSize(t *testing.T) {
	const src = "```mermaid\ngraph TD\nA-->B\n```\n\ntail\n"
	const sharpSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100" viewBox="0 0 100 100">` +
		`<rect width="100" height="100" fill="#ffffff"/>` +
		`<rect x="40" y="0" width="20" height="100" fill="#000000"/></svg>`
	f := &fakeDiagramEngine{render: func(mermaid.Request) (mermaid.Result, error) {
		return mermaid.Result{Format: mermaid.SVG, Data: []byte(sharpSVG), Width: 100, Height: 100, Kind: "flowchart"}, nil
	}}
	a, tr := newDiagramApp(t, src, f)
	settle(a, tr)
	for i := 0; i < 12; i++ {
		if err := tr.Click("Zoom in Mermaid diagram"); err != nil {
			t.Fatal(err)
		}
	}
	tr.Frame()
	info, ok := tr.AccessByRole(ui.RoleImage, "Mermaid flowchart diagram")
	if !ok {
		t.Fatal("no zoomed diagram image")
	}
	if !closeEnough(info.Bounds.W, 400) || !closeEnough(info.Bounds.H, 400) {
		t.Fatalf("zoom 4 image bounds = %+v, want 400x400", info.Bounds)
	}
	img := tr.Image()
	y := int(info.Bounds.Y + info.Bounds.H/2)
	edge := int(info.Bounds.X + info.Bounds.W*0.4)
	mixed := 0
	for x := edge - 8; x <= edge+8; x++ {
		r, g, b, _ := img.RGBAAt(x, y).RGBA()
		lum := int((r + g + b) / 3 >> 8)
		if lum > 24 && lum < 231 {
			mixed++
		}
	}
	if mixed > 2 {
		t.Fatalf("zoomed vector edge has %d intermediate pixels, want a crisp edge", mixed)
	}
}

// zoomAt keeps the image point under the pointer anchored and clamps pan to
// the scaled image's overflow.
func TestDiagramMotionZoomAtAnchor(t *testing.T) {
	m := diagramMotion{zoom: 1, iw: 400, ih: 300, vw: 400, vh: 300}
	m.clamp()
	m.zoomAt(2, 300, 150)
	if !closeEnough(m.zoom, 2) || !closeEnough(m.panX, -100) || m.panY != 0 {
		t.Fatalf("zoomAt 2x = %+v, want zoom 2 pan -100,0", m)
	}
	m.zoomAt(0.5, 300, 150)
	if !closeEnough(m.zoom, 1) || m.panX != 0 || m.panY != 0 {
		t.Fatalf("zoomAt back to fit = %+v, want zoom 1 no pan", m)
	}
}

// The full-screen stage is the whole visible clip window, not a fitted-size
// keyhole: the picture viewport fills the stage and panning is bounded by the
// whole stage, so zooming in never leaves the diagram stuck in a small center
// crop.
func TestMermaidFullScreenUsesWholeStage(t *testing.T) {
	const src = "```mermaid\ngraph TD\nA-->B\n```\n\ntail\n"
	a, tr := newDiagramApp(t, src, &fakeDiagramEngine{render: func(mermaid.Request) (mermaid.Result, error) {
		return fakeDiagramResult(100, 200, "flowchart"), nil
	}})
	settle(a, tr)
	if err := tr.Click("Open Mermaid diagram full screen"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	tr.Advance(time.Second)
	st := a.diagramFull.stage.Bounds()
	if st.W <= 0 || st.H <= 0 {
		t.Fatalf("full-screen stage has no box: %+v", st)
	}
	info, ok := tr.AccessByRole(ui.RoleImage, "Mermaid flowchart diagram")
	if !ok {
		t.Fatalf("no full-screen picture viewport: %v", tr.Texts())
	}
	if !closeEnough(info.Bounds.W, st.W) || !closeEnough(info.Bounds.H, st.H) {
		t.Fatalf("picture viewport %+v does not fill stage %+v", info.Bounds, st)
	}
	m := &a.diagramFull.motion
	if m.iw > st.W+0.1 || m.ih > st.H+0.1 {
		t.Fatalf("fitted image %vx%v exceeds stage %vx%v", m.iw, m.ih, st.W, st.H)
	}
	if err := tr.Click("Zoom in full-screen Mermaid diagram"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	if !closeEnough(m.vw, st.W) || !closeEnough(m.vh, st.H) {
		t.Fatalf("measured viewport %vx%v, want stage %vx%v", m.vw, m.vh, st.W, st.H)
	}
	for i := 0; i < 12; i++ {
		if err := tr.Click("Zoom in full-screen Mermaid diagram"); err != nil {
			t.Fatal(err)
		}
	}
	tr.Frame()
	if !closeEnough(m.zoom, diagramMaxZoom) {
		t.Fatalf("full-screen zoom did not clamp at %v: %v", diagramMaxZoom, m.zoom)
	}
	maxX := (m.iw*m.zoom - m.vw) / 2
	maxY := (m.ih*m.zoom - m.vh) / 2
	if maxX <= 0 || maxY <= 0 {
		t.Fatalf("max zoom should overflow both stage axes: motion=%+v max=%v,%v", m, maxX, maxY)
	}
	info2, _ := tr.AccessByRole(ui.RoleImage, "Mermaid flowchart diagram")
	if !closeEnough(info2.Bounds.W, st.W) || !closeEnough(info2.Bounds.H, st.H) {
		t.Fatalf("zoomed viewport shrank to %+v, want stage %+v", info2.Bounds, st)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("full-screen zoom changed source to %q", got)
	}
}

// Full-screen plain wheel pans the zoomed picture (Shift for horizontal),
// keyboard +/-/0/arrows operate it, a double click toggles fit and 2x, and a
// pinch zooms around the gesture.
func TestMermaidFullScreenPanZoomGestures(t *testing.T) {
	const src = "```mermaid\ngraph TD\nA-->B\n```\n\ntail\n"
	a, tr := newDiagramApp(t, src, &fakeDiagramEngine{render: func(mermaid.Request) (mermaid.Result, error) {
		return fakeDiagramResult(100, 200, "flowchart"), nil
	}})
	settle(a, tr)
	beforeCaret := a.State().Cursor()
	if err := tr.Click("Open Mermaid diagram full screen"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	tr.Advance(time.Second)
	m := &a.diagramFull.motion
	info, ok := tr.AccessByRole(ui.RoleImage, "Mermaid flowchart diagram")
	if !ok {
		t.Fatal("no full-screen picture viewport")
	}
	center := ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2}
	// Clicking the preview focuses it, where the viewer's keyboard gestures
	// operate; opening focuses the source editor instead.
	tr.ClickAt(center)
	tr.Frame()

	// Keyboard shortcuts: +, -, 0 and arrows.
	tr.Key(0, ui.KeyEqual)
	tr.Frame()
	if !closeEnough(m.zoom, diagramZoomStep) {
		t.Fatalf("keyboard + zoom = %v, want %v", m.zoom, diagramZoomStep)
	}
	tr.Key(0, ui.Key0)
	tr.Frame()
	if !closeEnough(m.zoom, 1) || m.panX != 0 || m.panY != 0 {
		t.Fatalf("keyboard 0 did not fit: %+v", m)
	}
	tr.Key(0, ui.KeyMinus)
	tr.Frame()
	if !closeEnough(m.zoom, 1/diagramZoomStep) {
		t.Fatalf("keyboard - zoom = %v, want %v", m.zoom, 1/diagramZoomStep)
	}
	tr.Key(0, ui.Key0)
	tr.Frame()

	// Double click toggles fit and 2x; double click again returns to fit.
	tr.ClickCount(center, 1)
	tr.ClickCount(center, 2)
	tr.Frame()
	if !closeEnough(m.zoom, diagramDoubleClickZoom) {
		t.Fatalf("double-click zoom = %v, want %v", m.zoom, diagramDoubleClickZoom)
	}
	tr.ClickCount(center, 1)
	tr.ClickCount(center, 2)
	tr.Frame()
	if !closeEnough(m.zoom, 1) || m.panX != 0 || m.panY != 0 {
		t.Fatalf("second double-click did not return to fit: %+v", m)
	}

	// Pinch zooms around the gesture point.
	tr.Pinch(center, 1.5)
	tr.Frame()
	if !closeEnough(m.zoom, 1.5) {
		t.Fatalf("pinch zoom = %v, want 1.5", m.zoom)
	}
	tr.Key(0, ui.Key0)
	tr.Frame()

	// Plain wheel pans the zoomed picture vertically; Shift+wheel sideways;
	// neither changes the zoom. Zoom to max first so both axes overflow.
	for i := 0; i < 12; i++ {
		if err := tr.Click("Zoom in full-screen Mermaid diagram"); err != nil {
			t.Fatal(err)
		}
	}
	tr.Frame()
	m.panX, m.panY = 0, 0
	tr.Scroll(center, 0, 40)
	tr.Frame()
	if closeEnough(m.zoom, 1) || m.panY >= 0 {
		t.Fatalf("plain wheel did not pan down: %+v", m)
	}
	zoomBefore := m.zoom
	tr.HoldModifiers(ui.Shift)
	tr.Scroll(center, 0, 40)
	tr.HoldModifiers(0)
	tr.Frame()
	if m.panX >= 0 {
		t.Fatalf("Shift+wheel did not pan sideways: %+v", m)
	}
	if m.zoom != zoomBefore {
		t.Fatalf("wheel panning changed zoom: %v -> %v", zoomBefore, m.zoom)
	}

	// Arrows pan by a step, clamped.
	panBefore := m.panX
	tr.Key(0, ui.KeyLeft)
	tr.Frame()
	if m.panX <= panBefore {
		t.Fatalf("Left arrow did not pan right: %v -> %v", panBefore, m.panX)
	}
	if got := a.State().Cursor(); got != beforeCaret {
		t.Fatalf("full-screen gestures moved caret to %d, want %d", got, beforeCaret)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("full-screen gestures changed source to %q", got)
	}
}

// Fit in the full-screen viewer recomputes the fitted base from the current
// stage after a window resize, leaving the whole diagram visible.
func TestMermaidFullScreenFitAfterResize(t *testing.T) {
	const src = "```mermaid\ngraph TD\nA-->B\n```\n\ntail\n"
	a, tr := newDiagramApp(t, src, &fakeDiagramEngine{render: func(mermaid.Request) (mermaid.Result, error) {
		return fakeDiagramResult(100, 200, "flowchart"), nil
	}})
	settle(a, tr)
	if err := tr.Click("Open Mermaid diagram full screen"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	tr.Advance(time.Second)
	if err := tr.Click("Zoom in full-screen Mermaid diagram"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	tr.Resize(640, 480)
	tr.Frame()
	tr.Frame()
	if err := tr.Click("Reset full-screen Mermaid diagram zoom"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	m := &a.diagramFull.motion
	st := a.diagramFull.stage.Bounds()
	if !closeEnough(m.zoom, 1) || m.panX != 0 || m.panY != 0 {
		t.Fatalf("fit after resize motion = %+v", m)
	}
	if m.iw > st.W+0.1 || m.ih > st.H+0.1 {
		t.Fatalf("fitted image %vx%v exceeds resized stage %vx%v", m.iw, m.ih, st.W, st.H)
	}
	if !closeEnough(m.vw, st.W) || !closeEnough(m.vh, st.H) {
		t.Fatalf("viewport %vx%v not measured from resized stage %vx%v", m.vw, m.vh, st.W, st.H)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("resize/fit changed source to %q", got)
	}
}

// A closing fence at EOF without a trailing newline stays ordinary source:
// no diagram block, no render request, the ordinary fence markers hide while
// the caret is outside, and entering the block reveals its source with the
// buffer bytes unchanged. Appending the missing newline (a user edit, never
// done by rendering) is what allows the preview to appear.
//
// MyGo v1.0.0-beta.14 ui/editor/replace.go replacedLines cannot hide the
// unterminated final line; see the projection test and ADR 0018 amendment.
func TestMermaidClosingFenceAtEOFWithoutNewlineStaysSource(t *testing.T) {
	const src = "intro\n\n```mermaid\ngraph TD\n```"
	f := &fakeDiagramEngine{}
	a, tr := newDiagramApp(t, src, f)
	a.State().Select(0, 0)
	a.Apply()
	tr.Frame()

	if blocks := a.State().Blocks(); len(blocks) != 0 {
		t.Fatalf("an EOF fence without a newline produced blocks: %+v", blocks)
	}
	if calls, reqs, _ := f.snapshot(); calls != 0 || len(reqs) != 0 {
		t.Fatalf("an EOF fence requested %d renders: %+v", calls, reqs)
	}
	start := strings.Index(src, "```mermaid")
	closeStart := strings.LastIndex(src, "```")
	rs := a.State().Replacements()
	if len(rs) != 2 {
		t.Fatalf("replacements %+v, want the two ordinary fence markers", rs)
	}
	if rs[0].Start != start || rs[0].End != start+len("```mermaid\n") || rs[1].Start != closeStart || rs[1].End != len(src) {
		t.Fatalf("replacements %+v, want fence markers %d..%d and %d..%d",
			rs, start, start+len("```mermaid\n"), closeStart, len(src))
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("rendering changed the EOF source to %q", got)
	}

	// The block is editable source: a caret inside shows both fences as
	// written, with nothing hidden over the block.
	inside := strings.Index(src, "graph TD")
	a.State().Select(inside, inside)
	a.Apply()
	tr.Frame()
	if got := a.State().Replacements(); len(got) != 0 {
		t.Fatalf("revealed EOF block still hides source: %+v", got)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("revealing the EOF block changed the source to %q", got)
	}

	// Only a user edit adding the missing newline enables the preview; the
	// render then reads the Mermaid code and leaves the buffer alone.
	a.doc.Replace(len(src), len(src), "\n")
	a.State().Select(0, 0)
	a.Apply()
	tr.Frame()
	settle(a, tr)
	want := src + "\n"
	if got := a.Document().Buffer().String(); got != want {
		t.Fatalf("after appending a newline the source is %q, want %q", got, want)
	}
	blocks := a.State().Blocks()
	if len(blocks) != 1 {
		t.Fatalf("after appending a newline there are %d blocks, want one: %+v", len(blocks), blocks)
	}
	b := blocks[mermaidBlock(t, a)]
	if b.Height != 100 || b.Label != "Mermaid flowchart diagram" {
		t.Fatalf("EOF-after-newline diagram block %+v", b)
	}
	if calls, reqs, _ := f.snapshot(); calls != 1 || reqs[0].Source != "graph TD\n" {
		t.Fatalf("renders %d requests %+v, want one \"graph TD\\n\"", calls, reqs)
	}
	if got := a.Document().Buffer().String(); got != want {
		t.Fatalf("the preview render changed the source to %q", got)
	}
}
