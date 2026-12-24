package shell

import (
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/mermaid"
)

// openMermaidFullScreen opens the split viewer from the inline full-screen
// button and waits for its first layout and focus.
func openMermaidFullScreen(t *testing.T, a *App, tr *ui.Tester) {
	t.Helper()
	settle(a, tr)
	if err := tr.Click("Open Mermaid diagram full screen"); err != nil {
		t.Fatalf("open full screen: %v", err)
	}
	tr.Frame()
	tr.Frame()
	tr.Advance(time.Second)
	tr.Frame()
}

// fullSourceEdit replaces the bytes start..end in the full-screen left editor
// through its State, as a focused selection and typing would.
func fullSourceEdit(t *testing.T, a *App, tr *ui.Tester, start, end int, text string) {
	t.Helper()
	src := a.diagramFull.source
	if src == nil {
		t.Fatal("full-screen source editor is not open")
	}
	src.Select(start, end)
	tr.Frame()
	if text == "" && start == end {
		return
	}
	if text == "" {
		if !src.Focused() {
			if err := tr.Focus("Mermaid source"); err != nil {
				t.Fatal(err)
			}
		}
		tr.Key(0, ui.KeyDelete)
	} else {
		tr.Type(text)
	}
	tr.Frame()
	tr.Frame()
}

// fullScreenFakeEngine lets a test control individual renders by code.
func fullScreenFakeEngine(render func(mermaid.Request) (mermaid.Result, error)) *fakeDiagramEngine {
	return &fakeDiagramEngine{render: render}
}

func waitFullscreenSignal(t *testing.T, ch <-chan string, what string) string {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(5 * time.Second):
		t.Fatalf("timed out waiting for %s", what)
		return ""
	}
}

// The full-screen Mermaid viewer opens as a left/right split: the left pane
// is a focused text field over the fenced block's full Markdown source (with
// surrounding document lines hidden), the right pane is the preview, and
// typing writes the document's one source buffer.
func TestMermaidFullScreenSplitSourceEditing(t *testing.T) {
	const src = "intro\n\n```mermaid\ngraph TD\n  A-->B\n```\n\nTAIL\n"
	f := &fakeDiagramEngine{}
	a, tr := newDiagramApp(t, src, f)
	beforeSel := a.State().Selection()
	openMermaidFullScreen(t, a, tr)

	if _, ok := tr.AccessByRole(ui.RoleDialog, "Mermaid diagram full screen"); !ok {
		t.Fatalf("full-screen dialog missing from accessibility: %v", tr.Texts())
	}
	if _, ok := tr.AccessByRole(ui.RoleGroup, "Mermaid source pane"); !ok {
		t.Fatal("source pane is not named for assistive technology")
	}
	if _, ok := tr.AccessByRole(ui.RoleGroup, "Mermaid preview pane"); !ok {
		t.Fatal("preview pane is not named for assistive technology")
	}
	if _, ok := tr.AccessByRole(ui.RoleTextField, "Mermaid source"); !ok {
		t.Fatalf("source editor role/name missing: %v", tr.Texts())
	}
	if _, ok := tr.AccessByRole(ui.RoleImage, "Mermaid flowchart diagram"); !ok {
		t.Fatalf("preview image role/name missing: %v", tr.Texts())
	}
	st := &a.diagramFull
	if st.source == nil || st.source.Buffer != a.Document().Buffer() {
		t.Fatal("full-screen source editor does not share the document buffer")
	}
	if !st.source.Focused() || !tr.Focused("Mermaid source") {
		t.Fatal("opening the viewer did not focus the source editor")
	}
	srcLf := a.doc.Src()
	blockStart := strings.Index(srcLf, "```mermaid")
	blockEnd := blockStart + len("```mermaid\ngraph TD\n  A-->B\n```\n")
	snap := a.doc.Buffer().Snapshot()
	start, end := diagramFullWindowRange(st.source, snap)
	if start != blockStart || end != blockEnd {
		t.Fatalf("visible source window = %d..%d, want the whole fence %d..%d", start, end, blockStart, blockEnd)
	}
	if got := st.source.Cursor(); got != blockStart {
		t.Fatalf("opening source caret = %d, want block start %d", got, blockStart)
	}
	// Surrounding document lines are hidden, not copied into the pane.
	hasLead, hasTail := false, false
	for _, r := range st.source.Replacements() {
		switch r.Label {
		case diagramFullLeadLabel:
			hasLead = r.Start == 0 && r.End == blockStart
		case diagramFullTailLabel:
			hasTail = hasTail || r.Start == blockEnd
		}
	}
	if !hasLead || !hasTail {
		t.Fatalf("hidden-edge replacements missing: lead=%v tail=%v reps=%+v", hasLead, hasTail, st.source.Replacements())
	}

	// Typing into the left pane edits the real document source.
	off := strings.Index(srcLf, "A-->B")
	fullSourceEdit(t, a, tr, off+4, off+5, "C")
	want := strings.Replace(src, "A-->B", "A-->C", 1)
	if got := a.Document().Buffer().String(); got != want {
		t.Fatalf("source after full-screen edit = %q, want %q", got, want)
	}
	if !a.Document().Modified() {
		t.Fatal("editing in the viewer did not mark the document modified")
	}
	if got := a.State().Selection(); got != beforeSel {
		t.Fatalf("same-length full-screen edit moved the main selection to %+v, want %+v", got, beforeSel)
	}
	settle(a, tr)
	if calls, reqs, _ := f.snapshot(); calls < 2 {
		t.Fatalf("live preview did not request the changed code: calls=%d reqs=%+v", calls, reqs)
	} else if last := reqs[len(reqs)-1].Source; !strings.Contains(last, "A-->C") {
		t.Fatalf("last render source = %q, want the edited code", last)
	}
	if got := a.Document().Buffer().String(); got != want {
		t.Fatalf("live preview changed the source to %q", got)
	}
	// The window still tracks exactly the fenced block after the edit.
	start, end = diagramFullWindowRange(st.source, a.doc.Buffer().Snapshot())
	if start != blockStart || end != blockEnd {
		t.Fatalf("window after edit = %d..%d, want %d..%d", start, end, blockStart, blockEnd)
	}
}

// Source fidelity: CJK IME commits, CRLF/mixed line endings and a missing final
// newline keep every untouched byte and line-ending code exactly as written,
// undo/redo is the document's shared history, and closing retains edits.
func TestMermaidFullScreenSourceFidelityUndoAndClose(t *testing.T) {
	const src = "top\r\n\r\n```mermaid\r\ngraph TD\r\n  开始 --> 结束\r\n```\n\nTAIL\r\nend"
	f := &fakeDiagramEngine{render: func(req mermaid.Request) (mermaid.Result, error) {
		if strings.Contains(req.Source, "中文") {
			return fakeDiagramResult(300, 150, "sequence"), nil
		}
		return fakeDiagramResult(200, 100, "flowchart"), nil
	}}
	a, tr := newDiagramApp(t, src, f)
	openMermaidFullScreen(t, a, tr)
	srcLf := a.Document().Src()
	off := strings.Index(srcLf, "开始")
	a.diagramFull.source.Select(off, off)
	tr.Frame()
	tr.Compose("中文", 2)
	tr.Type("中文")
	tr.Frame()
	tr.Frame()
	wantRaw := strings.Replace(src, "开始", "中文开始", 1)
	if got := string(a.Document().Bytes()); got != wantRaw {
		t.Fatalf("bytes after CJK IME in full screen:\ngot  %q\nwant %q", got, wantRaw)
	}
	settle(a, tr)
	if st := &a.diagramFull; st.view.status != diagramReady || st.label != "Mermaid sequence diagram" {
		t.Fatalf("live preview after CJK edit = %+v label %q", st.view, st.label)
	}
	// IME commit is one shared undo step, then redo restores it.
	tr.Key(ui.Cmd, ui.KeyZ)
	tr.Frame()
	tr.Frame()
	if got := string(a.Document().Bytes()); got != src {
		t.Fatalf("one undo after CJK IME commit = %q, want %q", got, src)
	}
	tr.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	tr.Frame()
	tr.Frame()
	if got := string(a.Document().Bytes()); got != wantRaw {
		t.Fatalf("redo after CJK IME commit = %q, want %q", got, wantRaw)
	}
	// Closing keeps the edit and the document's dirty/undo state.
	if err := tr.Click("Close full-screen Mermaid diagram"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	tr.Frame()
	if a.diagramFullOpen.Peek() {
		t.Fatal("Close left the full-screen dialog open")
	}
	if got := string(a.Document().Bytes()); got != wantRaw {
		t.Fatalf("closing changed the source to %q", got)
	}
	if !a.Document().Modified() {
		t.Fatal("closing lost the document's modified state")
	}
	if !a.State().Focused() {
		t.Fatal("closing did not restore focus to the main document editor")
	}
	// The main editor shares the same undo history.
	a.State().Run(editor.Undo)
	a.Apply()
	tr.Frame()
	if got := string(a.Document().Bytes()); got != src {
		t.Fatalf("main undo after close = %q, want %q", got, src)
	}
	a.State().Run(editor.Redo)
	a.Apply()
	tr.Frame()
	if got := string(a.Document().Bytes()); got != wantRaw {
		t.Fatalf("main redo after close = %q, want %q", got, wantRaw)
	}
	// Reopening reflects the retained edit on the left and in the preview.
	if err := tr.Click("Open Mermaid diagram full screen"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	tr.Frame()
	tr.Advance(time.Second)
	st := &a.diagramFull
	if st.source == nil {
		t.Fatal("reopened full-screen source editor is missing")
	}
	snap := a.doc.Buffer().Snapshot()
	start, end := diagramFullWindowRange(st.source, snap)
	if !strings.Contains(snap.Slice(start, end), "中文开始") {
		t.Fatalf("reopened full-screen source window %q does not reflect the edit", snap.Slice(start, end))
	}
	if st.label != "Mermaid sequence diagram" {
		t.Fatalf("reopened preview label = %q", st.label)
	}
}

// Multi-line edits inside the fence grow/shrink the visible window while the
// document tail stays hidden and untouched; missing final newline is preserved.
func TestMermaidFullScreenWindowTracksLineEdits(t *testing.T) {
	const src = "before\n\n```mermaid\ngraph TD\nA-->B\n```\n\nTAIL"
	f := &fakeDiagramEngine{}
	a, tr := newDiagramApp(t, src, f)
	openMermaidFullScreen(t, a, tr)
	st := &a.diagramFull
	srcLf := a.doc.Src()
	off := strings.Index(srcLf, "A-->B")
	a.diagramFull.source.Select(off, off)
	tr.Frame()
	tr.Type("X\nY\n")
	tr.Frame()
	tr.Frame()
	want := "before\n\n```mermaid\ngraph TD\nX\nY\nA-->B\n```\n\nTAIL"
	if got := a.Document().Buffer().String(); got != want {
		t.Fatalf("source after multi-line edit = %q, want %q", got, want)
	}
	if got := string(a.Document().Bytes()); got != want {
		t.Fatalf("missing final newline was not preserved: %q", got)
	}
	blockStart := strings.Index(want, "```mermaid")
	blockEnd := blockStart + len("```mermaid\ngraph TD\nX\nY\nA-->B\n```\n")
	start, end := diagramFullWindowRange(st.source, a.doc.Buffer().Snapshot())
	if start != blockStart || end != blockEnd {
		t.Fatalf("window after adding lines = %d..%d, want %d..%d", start, end, blockStart, blockEnd)
	}
	// The hidden tail is still hidden after the window grew.
	if got := st.source.Replacements(); len(got) == 0 {
		t.Fatal("hidden tail replacement disappeared")
	} else {
		tailStart := -1
		for _, r := range got {
			if r.Label == diagramFullTailLabel && (tailStart < 0 || r.Start < tailStart) {
				tailStart = r.Start
			}
		}
		if tailStart != blockEnd {
			t.Fatalf("tail replacement starts at %d, want %d: %+v", tailStart, blockEnd, got)
		}
	}
	settle(a, tr)
	if calls, reqs, _ := f.snapshot(); calls < 2 || !strings.Contains(reqs[len(reqs)-1].Source, "X\nY\n") {
		t.Fatalf("live preview did not render the added lines: calls=%d reqs=%+v", calls, reqs)
	}
}

// Live preview: while a render is in flight the last ready picture stays
// visible with a Rendering indicator; a stale result for an older edit can
// never replace the latest source's preview.
func TestMermaidFullScreenLivePreviewStaleAndLoading(t *testing.T) {
	const src = "```mermaid\ngraph TD\nA-->B\n```\n\ntail\n"
	started := make(chan string, 8)
	releaseC := make(chan struct{})
	releaseD := make(chan struct{})
	var onceC, onceD sync.Once
	closeC := func() { onceC.Do(func() { close(releaseC) }) }
	closeD := func() { onceD.Do(func() { close(releaseD) }) }
	t.Cleanup(func() { closeC(); closeD() })
	f := fullScreenFakeEngine(func(req mermaid.Request) (mermaid.Result, error) {
		switch {
		case strings.Contains(req.Source, "A-->C"):
			started <- req.Source
			<-releaseC
			return fakeDiagramResult(300, 150, "sequence"), nil
		case strings.Contains(req.Source, "A-->D"):
			started <- req.Source
			<-releaseD
			return fakeDiagramResult(400, 200, "sequence"), nil
		default:
			return fakeDiagramResult(200, 100, "flowchart"), nil
		}
	})
	a, tr := newDiagramApp(t, src, f)
	openMermaidFullScreen(t, a, tr)
	st := &a.diagramFull

	off := strings.Index(a.doc.Src(), "A-->B")
	fullSourceEdit(t, a, tr, off+4, off+5, "C")
	if got := waitFullscreenSignal(t, started, "render C"); !strings.Contains(got, "A-->C") {
		t.Fatalf("first live render source = %q", got)
	}
	tr.Frame()
	if !st.loading {
		t.Fatal("a pending newer render did not set the loading state")
	}
	if st.view.status != diagramReady || st.view.width != 200 || st.label != "Mermaid flowchart diagram" {
		t.Fatalf("loading replaced the last ready preview: view=%+v label=%q", st.view, st.label)
	}
	if texts := strings.Join(tr.Texts(), " "); !strings.Contains(texts, "Rendering…") {
		t.Fatalf("loading indicator missing while retaining the preview: %v", tr.Texts())
	}
	if _, ok := tr.AccessByRole(ui.RoleImage, "Mermaid flowchart diagram"); !ok {
		t.Fatalf("last ready preview disappeared while loading: %v", tr.Texts())
	}

	// Change the code again while the C render is still in flight.
	off = strings.Index(a.doc.Src(), "A-->C")
	fullSourceEdit(t, a, tr, off+4, off+5, "D")
	closeC()
	if got := waitFullscreenSignal(t, started, "render D"); !strings.Contains(got, "A-->D") {
		t.Fatalf("second live render source = %q", got)
	}
	// The stale C result has landed by now; frames run its refresh while the
	// current source is D, so C must never replace the retained B preview.
	tr.Frame()
	tr.Frame()
	if !st.loading {
		t.Fatal("loading cleared before the latest D render landed")
	}
	if st.view.status != diagramReady || st.view.width != 200 || st.label != "Mermaid flowchart diagram" {
		t.Fatalf("stale C render was shown: view=%+v label=%q", st.view, st.label)
	}

	closeD()
	a.WaitDiagrams()
	tr.Frame()
	tr.Frame()
	tr.Frame()
	if st.loading {
		t.Fatal("loading stayed true after the latest render landed")
	}
	if st.view.status != diagramReady || st.view.width != 400 || st.label != "Mermaid sequence diagram" {
		t.Fatalf("latest D preview = %+v label %q", st.view, st.label)
	}
	if texts := strings.Join(tr.Texts(), " "); strings.Contains(texts, "Rendering…") {
		t.Fatalf("Rendering indicator stayed after the render landed: %v", tr.Texts())
	}
	if got := a.Document().Buffer().String(); got != "```mermaid\ngraph TD\nA-->D\n```\n\ntail\n" {
		t.Fatalf("live preview changed the source to %q", got)
	}
}

// Broken, renamed or deleted fences show a stable unavailable card without
// touching the source, make no renderer request, and recover when restored. A
// stale render that lands while the fence is broken cannot override the error.
func TestMermaidFullScreenFenceErrorsAndStaleResult(t *testing.T) {
	const src = "```mermaid\ngraph TD\nA-->B\n```\n\ntail\n"
	started := make(chan string, 4)
	release := make(chan struct{})
	var once sync.Once
	closeGate := func() { once.Do(func() { close(release) }) }
	t.Cleanup(closeGate)
	f := fullScreenFakeEngine(func(req mermaid.Request) (mermaid.Result, error) {
		if strings.Contains(req.Source, "A-->C") {
			started <- req.Source
			<-release
			return fakeDiagramResult(300, 150, "sequence"), nil
		}
		return fakeDiagramResult(200, 100, "flowchart"), nil
	})
	a, tr := newDiagramApp(t, src, f)
	openMermaidFullScreen(t, a, tr)
	st := &a.diagramFull
	calls, _, _ := f.snapshot()

	// Change the fence language to something that is not Mermaid.
	lang := strings.Index(a.doc.Src(), "mermaid")
	fullSourceEdit(t, a, tr, lang, lang+len("mermaid"), "meraid")
	tr.Frame()
	texts := strings.Join(tr.Texts(), "\n")
	if !strings.Contains(texts, "Mermaid preview unavailable") {
		t.Fatalf("broken fence did not show unavailable card: %v", tr.Texts())
	}
	if _, ok := tr.AccessByRole(ui.RoleGroup, "Mermaid diagram error"); !ok {
		t.Fatalf("broken fence error group missing: %v", tr.Texts())
	}
	if _, ok := tr.AccessByRole(ui.RoleImage, "Mermaid flowchart diagram"); ok {
		t.Fatal("broken fence kept showing the old preview")
	}
	if got := a.doc.Src(); got != strings.Replace(src, "```mermaid", "```meraid", 1) {
		t.Fatalf("fence error changed the source to %q", got)
	}
	if after, _, _ := f.snapshot(); after != calls {
		t.Fatalf("invalid fence requested %d renders, want %d", after-calls, 0)
	}

	// Restoring the language brings the preview back from cache.
	lang = strings.Index(a.doc.Src(), "meraid")
	fullSourceEdit(t, a, tr, lang, lang+len("meraid"), "mermaid")
	settle(a, tr)
	if _, ok := tr.AccessByRole(ui.RoleImage, "Mermaid flowchart diagram"); !ok {
		t.Fatalf("restoring the fence did not restore the preview: %v", tr.Texts())
	}
	if got := a.doc.Src(); got != src {
		t.Fatalf("restoring the fence changed the source to %q", got)
	}

	// Start a render for C, then delete the closing fence while it is running.
	off := strings.Index(a.doc.Src(), "A-->B")
	fullSourceEdit(t, a, tr, off+4, off+5, "C")
	if got := waitFullscreenSignal(t, started, "render C"); !strings.Contains(got, "A-->C") {
		t.Fatalf("gated render source = %q", got)
	}
	wantC := strings.Replace(src, "A-->B", "A-->C", 1)
	closeStart := strings.LastIndex(a.doc.Src(), "```\n")
	if closeStart < 0 {
		t.Fatal("no closing fence to delete")
	}
	fullSourceEdit(t, a, tr, closeStart, closeStart+len("```\n"), "")
	texts = strings.Join(tr.Texts(), "\n")
	if !strings.Contains(texts, "Mermaid preview unavailable") {
		t.Fatalf("deleted closing fence did not show unavailable card: %v", tr.Texts())
	}
	if _, ok := tr.AccessByRole(ui.RoleImage, "Mermaid sequence diagram"); ok {
		t.Fatal("deleted fence kept showing a preview")
	}
	// Release the stale C result while the fence is still broken.
	closeGate()
	a.WaitDiagrams()
	tr.Frame()
	tr.Frame()
	tr.Frame()
	texts = strings.Join(tr.Texts(), "\n")
	if !strings.Contains(texts, "Mermaid preview unavailable") {
		t.Fatalf("stale render overrode the broken-fence error: %v", tr.Texts())
	}
	if _, ok := tr.AccessByRole(ui.RoleImage, "Mermaid sequence diagram"); ok {
		t.Fatal("stale render drew over the broken-fence error")
	}
	// Restore the closing fence on a new visible line; the cached C render
	// reappears.
	snap := a.doc.Buffer().Snapshot()
	win := diagramFullWindowOf(st.source, snap)
	st.source.Select(win.maxCaret, win.maxCaret)
	tr.Frame()
	// Deleting the closing fence leaves its still-visible line empty; typing
	// the fence back on that line restores the block.
	tr.Type("```")
	tr.Frame()
	tr.Frame()
	if got := a.doc.Src(); got != wantC {
		t.Fatalf("restored closing fence source = %q, want %q", got, wantC)
	}
	settle(a, tr)
	if st.view.status != diagramReady || st.label != "Mermaid sequence diagram" {
		t.Fatalf("restored fence preview = %+v label %q", st.view, st.label)
	}
}

// Syntax errors and renderer failures show clear stable diagnostics with no
// renderer/goja/Pele text, replace the stale preview, never alter the source,
// and recover; loading from an error state shows a loading card.
func TestMermaidFullScreenErrorCardsAndRecovery(t *testing.T) {
	const src = "```mermaid\ngraph TD\nA-->B\n```\n\ntail\n"
	started := make(chan string, 4)
	release := make(chan struct{})
	var once sync.Once
	closeGate := func() { once.Do(func() { close(release) }) }
	t.Cleanup(closeGate)
	f := fullScreenFakeEngine(func(req mermaid.Request) (mermaid.Result, error) {
		switch {
		case strings.Contains(req.Source, "bad"):
			return mermaid.Result{}, &mermaid.RenderError{Code: mermaid.CodeSyntax, Line: 2, Column: 5, Message: "goja Pele raw secret"}
		case strings.Contains(req.Source, "boom"):
			return mermaid.Result{}, &mermaid.RenderError{Code: mermaid.CodeTooLarge, Message: "raw Pele limit detail"}
		case strings.Contains(req.Source, "later"):
			started <- req.Source
			<-release
			return fakeDiagramResult(260, 130, "sequence"), nil
		default:
			return fakeDiagramResult(200, 100, "flowchart"), nil
		}
	})
	a, tr := newDiagramApp(t, src, f)
	openMermaidFullScreen(t, a, tr)
	st := &a.diagramFull

	off := strings.Index(a.doc.Src(), "A-->B")
	fullSourceEdit(t, a, tr, off, off+5, "bad")
	settle(a, tr)
	texts := strings.Join(tr.Texts(), "\n")
	if !strings.Contains(texts, "Mermaid syntax error at 2:5") {
		t.Fatalf("syntax error diagnostic missing: %v", tr.Texts())
	}
	for _, leak := range []string{"goja", "Pele", "raw secret"} {
		if strings.Contains(texts, leak) {
			t.Fatalf("error card leaked %q: %v", leak, tr.Texts())
		}
	}
	if _, ok := tr.AccessByRole(ui.RoleGroup, "Mermaid diagram error"); !ok {
		t.Fatalf("error card role/name missing: %v", tr.Texts())
	}
	if _, ok := tr.AccessByRole(ui.RoleImage, "Mermaid flowchart diagram"); ok {
		t.Fatal("failed render kept the old preview instead of an error card")
	}
	wantBad := strings.Replace(src, "A-->B", "bad", 1)
	if got := a.doc.Src(); got != wantBad {
		t.Fatalf("syntax error path changed the source to %q", got)
	}
	// Undo returns to valid source and the preview recovers.
	tr.Key(ui.Cmd, ui.KeyZ)
	tr.Frame()
	tr.Frame()
	settle(a, tr)
	if got := a.doc.Src(); got != src {
		t.Fatalf("undo after syntax error = %q", got)
	}
	if _, ok := tr.AccessByRole(ui.RoleImage, "Mermaid flowchart diagram"); !ok {
		t.Fatalf("preview did not recover after undo: %v", tr.Texts())
	}

	// A second renderer failure uses its stable sentence and leaks nothing.
	off = strings.Index(a.doc.Src(), "A-->B")
	fullSourceEdit(t, a, tr, off, off+5, "boom")
	settle(a, tr)
	texts = strings.Join(tr.Texts(), "\n")
	if !strings.Contains(texts, "Diagram is too large to render") {
		t.Fatalf("renderer failure sentence missing: %v", tr.Texts())
	}
	for _, leak := range []string{"goja", "Pele", "raw Pele"} {
		if strings.Contains(texts, leak) {
			t.Fatalf("renderer failure leaked %q: %v", leak, tr.Texts())
		}
	}
	if _, ok := tr.AccessByRole(ui.RoleImage, "Mermaid flowchart diagram"); ok {
		t.Fatal("renderer failure kept the old preview")
	}

	// Editing from an error to a pending valid render shows a loading card,
	// not the stale error or preview.
	off = strings.Index(a.doc.Src(), "boom")
	fullSourceEdit(t, a, tr, off, off+4, "later")
	if got := waitFullscreenSignal(t, started, "render later"); !strings.Contains(got, "later") {
		t.Fatalf("pending render source = %q", got)
	}
	tr.Frame()
	if !st.loading {
		t.Fatal("pending render after error did not set loading")
	}
	if _, ok := tr.AccessByRole(ui.RoleGroup, "Mermaid diagram rendering"); !ok {
		t.Fatalf("loading card missing after error edit: %v", tr.Texts())
	}
	if _, ok := tr.AccessByRole(ui.RoleGroup, "Mermaid diagram error"); ok {
		t.Fatal("error card stayed while the new render was loading")
	}
	closeGate()
	a.WaitDiagrams()
	tr.Frame()
	tr.Frame()
	tr.Frame()
	if st.loading || st.view.status != diagramReady || st.label != "Mermaid sequence diagram" {
		t.Fatalf("recovered preview = %+v label %q loading=%v", st.view, st.label, st.loading)
	}
	if _, ok := tr.AccessByRole(ui.RoleImage, "Mermaid sequence diagram"); !ok {
		t.Fatalf("recovered preview image missing: %v", tr.Texts())
	}
}

// Opening, closing, zooming, panning, Fit and wheel/pinch gestures leave the
// document source, main caret/selection and undo history untouched.
func TestMermaidFullScreenViewOpsLeaveDocumentUntouched(t *testing.T) {
	const src = "before\n\n```mermaid\ngraph TD\nA-->B\n```\n\nTAIL\n"
	f := &fakeDiagramEngine{}
	a, tr := newDiagramApp(t, src, f)
	settle(a, tr)
	tail := strings.Index(src, "TAIL")
	a.doc.Replace(tail, tail+4, "TAIZ")
	edited := strings.Replace(src, "TAIL", "TAIZ", 1)
	a.State().Select(2, 5)
	a.Apply()
	tr.Frame()
	tr.Frame()
	settle(a, tr)
	beforeRaw := string(a.Document().Bytes())
	beforeVersion := a.Document().Version()
	beforeSel := a.State().Selection()
	if beforeRaw != edited {
		t.Fatalf("fixture edit = %q, want %q", beforeRaw, edited)
	}
	if !a.doc.Buffer().CanUndo() {
		t.Fatal("fixture edit left no undo history")
	}

	openMermaidFullScreen(t, a, tr)
	if got := a.Document().Version(); got != beforeVersion {
		t.Fatalf("opening the viewer changed the buffer version to %d, want %d", got, beforeVersion)
	}
	if err := tr.Click("Zoom in full-screen Mermaid diagram"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	if err := tr.Click("Reset full-screen Mermaid diagram zoom"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	info, ok := tr.AccessByRole(ui.RoleImage, "Mermaid flowchart diagram")
	if !ok {
		t.Fatalf("no preview pane for gestures: %v", tr.Texts())
	}
	center := ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2}
	tr.ClickAt(center)
	tr.Frame()
	tr.Key(0, ui.KeyEqual)
	tr.Frame()
	tr.Key(0, ui.KeyLeft)
	tr.Frame()
	tr.Drag(center, ui.Point{X: center.X + 30, Y: center.Y + 20})
	tr.Frame()
	tr.HoldModifiers(ui.Ctrl)
	tr.Scroll(center, 0, -30)
	tr.HoldModifiers(0)
	tr.Frame()
	tr.Pinch(center, 1.2)
	tr.Frame()
	tr.Key(0, ui.Key0)
	tr.Frame()
	if err := tr.Click("Reset full-screen Mermaid diagram zoom"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	tr.Key(0, ui.KeyEscape)
	tr.Frame()
	tr.Frame()
	if a.diagramFullOpen.Peek() {
		t.Fatal("Escape left the full-screen viewer open")
	}
	if !a.State().Focused() {
		t.Fatal("closing the viewer did not restore the main editor focus")
	}
	if got := string(a.Document().Bytes()); got != beforeRaw {
		t.Fatalf("viewer operations changed source bytes to %q, want %q", got, beforeRaw)
	}
	if got := a.Document().Version(); got != beforeVersion {
		t.Fatalf("viewer operations changed buffer version to %d, want %d", got, beforeVersion)
	}
	if got := a.State().Selection(); got != beforeSel {
		t.Fatalf("viewer operations moved main selection to %+v, want %+v", got, beforeSel)
	}
	if !a.doc.Buffer().CanUndo() {
		t.Fatal("viewer operations consumed the prior undo history")
	}
	// One undo returns to the text before the fixture edit, proving the
	// viewer added no undo entry of its own.
	a.State().Run(editor.Undo)
	a.Apply()
	tr.Frame()
	if got := string(a.Document().Bytes()); got != src {
		t.Fatalf("first undo after viewer operations = %q, want %q", got, src)
	}
	if a.doc.Buffer().CanUndo() {
		t.Fatal("viewer operations created an undo entry")
	}
}

// With no prior edits, opening and closing the viewer plus fit/zoom gestures
// leaves no undo entry and no source change.
func TestMermaidFullScreenViewOpsCreateNoUndoEntries(t *testing.T) {
	const src = "```mermaid\ngraph TD\nA-->B\n```\n\ntail\n"
	a, tr := newDiagramApp(t, src, &fakeDiagramEngine{})
	settle(a, tr)
	mainSel := a.State().Selection()
	openMermaidFullScreen(t, a, tr)
	if err := tr.Click("Zoom in full-screen Mermaid diagram"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	if err := tr.Click("Reset full-screen Mermaid diagram zoom"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	tr.Key(0, ui.KeyEscape)
	tr.Frame()
	tr.Frame()
	if a.doc.Buffer().CanUndo() {
		t.Fatal("open/close/zoom/fit created an undo entry")
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("viewer operations changed source to %q", got)
	}
	if got := a.State().Selection(); got != mainSel {
		t.Fatalf("viewer operations moved main selection to %+v, want %+v", got, mainSel)
	}
}

// Keyboard routing and focus model: opening focuses the left source editor,
// typing + - 0 and arrows edits/moves there without triggering viewer zoom or
// pan, clicking the preview focuses it where + - 0 and arrows operate the
// viewer, Escape/Close restore the main editor, and window-level app shortcuts
// stay held by the modal.
func TestMermaidFullScreenKeyboardRoutingAndFocusModel(t *testing.T) {
	const src = "```mermaid\ngraph TD\nA-->B\n```\n\ntail\n"
	a, tr := newDiagramApp(t, src, &fakeDiagramEngine{})
	openMermaidFullScreen(t, a, tr)
	st := &a.diagramFull
	if !st.source.Focused() {
		t.Fatal("source editor is not focused after open")
	}
	// App-level Cmd+B is held by DialogBase: it must not bold the document.
	mainSel := a.State().Selection()
	tr.Key(ui.Cmd, ui.KeyB)
	tr.Frame()
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("window shortcut ran behind the modal: source=%q", got)
	}
	if got := a.State().Selection(); got != mainSel {
		t.Fatalf("window shortcut moved the main selection to %+v, want %+v", got, mainSel)
	}

	codeOff := strings.Index(a.doc.Src(), "graph TD")
	st.source.Select(codeOff+len("graph TD"), codeOff+len("graph TD"))
	tr.Frame()
	zoom, panX, panY := st.motion.zoom, st.motion.panX, st.motion.panY
	for _, tc := range []struct {
		mods ui.Modifiers
		key  ui.Key
	}{
		{0, ui.KeyEqual},
		{ui.Shift, ui.KeyEqual},
		{0, ui.KeyMinus},
		{0, ui.Key0},
	} {
		tr.Key(tc.mods, tc.key)
		tr.Frame()
		if st.motion.zoom != zoom || st.motion.panX != panX || st.motion.panY != panY {
			t.Fatalf("viewer shortcut %+v fired while typing in source: motion=%+v", tc, st.motion)
		}
	}
	// Typing keys must not be consumed by OnInput: on macOS/Windows a
	// handled key suppresses text insertion. Typed characters arrive and
	// insert normally, including + - 0 =.
	for _, key := range []struct {
		mods ui.Modifiers
		key  ui.Key
	}{
		{0, ui.KeyEqual},
		{ui.Shift, ui.KeyEqual},
		{0, ui.KeyMinus},
		{0, ui.Key0},
		{0, ui.KeyLeft},
		{0, ui.KeyRight},
	} {
		if st.source.OnInput(editor.InputEvent{Kind: editor.InputKeyDown, Key: key.key, Mods: key.mods}) {
			t.Fatalf("source editor consumed typing key %+v", key)
		}
	}
	for _, s := range []string{"+", "-", "0", "="} {
		tr.Type(s)
		tr.Frame()
	}
	if got := a.doc.Src(); !strings.Contains(got, "graph TD+-0=") {
		t.Fatalf("typing +-0= in the source editor produced %q", got)
	}
	if st.motion.zoom != zoom || st.motion.panX != panX || st.motion.panY != panY {
		t.Fatalf("typing +/-/0 triggered viewer motion: %+v", st.motion)
	}
	// Arrows move the source caret, never the viewer.
	selOff := strings.Index(a.doc.Src(), "A-->B")
	st.source.Select(selOff+2, selOff+2)
	tr.Frame()
	mainSel = a.State().Selection()
	beforeCur := st.source.Cursor()
	tr.Key(0, ui.KeyRight)
	tr.Frame()
	if st.source.Cursor() == beforeCur {
		t.Fatal("Right arrow did not move the source caret")
	}
	for _, k := range []ui.Key{ui.KeyLeft, ui.KeyUp, ui.KeyDown} {
		tr.Key(0, k)
		tr.Frame()
	}
	if st.motion.zoom != zoom || st.motion.panX != panX || st.motion.panY != panY {
		t.Fatalf("arrow keys triggered viewer pan: %+v", st.motion)
	}
	if got := a.State().Selection(); got != mainSel {
		t.Fatalf("typing/arrows in the modal moved the main selection to %+v, want %+v", got, mainSel)
	}

	// Click the preview to focus it; viewer keyboard gestures now work.
	settle(a, tr)
	info, ok := tr.AccessByRole(ui.RoleImage, "Mermaid flowchart diagram")
	if !ok {
		t.Fatalf("no preview to focus: %v", tr.Texts())
	}
	center := ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2}
	tr.ClickAt(center)
	tr.Frame()
	if !tr.Focused("Mermaid flowchart diagram") {
		t.Fatal("clicking the preview did not focus it")
	}
	if st.source.Focused() {
		t.Fatal("source editor kept focus after clicking the preview")
	}
	beforeZoom, beforePanX := st.motion.zoom, st.motion.panX
	bufBefore := a.Document().Buffer().String()
	mainSel = a.State().Selection()
	modalSel := st.source.Selection()
	tr.Key(0, ui.KeyEqual)
	tr.Frame()
	if !closeEnough(st.motion.zoom, beforeZoom*diagramZoomStep) {
		t.Fatalf("preview + zoom = %v, want %v", st.motion.zoom, beforeZoom*diagramZoomStep)
	}
	tr.Key(0, ui.KeyLeft)
	tr.Frame()
	if st.motion.panX == beforePanX && st.motion.zoom > 1 {
		// Pan can already be clamped only if there is no horizontal overflow;
		// zoom higher to ensure overflow before requiring a pan change.
		tr.Key(0, ui.KeyEqual)
		tr.Frame()
		tr.Key(0, ui.KeyLeft)
		tr.Frame()
	}
	if st.motion.zoom <= 1 || st.motion.panX == beforePanX {
		t.Fatalf("preview arrow did not pan a zoomed picture: %+v", st.motion)
	}
	tr.Key(0, ui.KeyMinus)
	tr.Frame()
	if st.motion.zoom >= beforeZoom*diagramZoomStep {
		t.Fatalf("preview - did not zoom out: %v", st.motion.zoom)
	}
	tr.Key(0, ui.Key0)
	tr.Frame()
	if st.motion.zoom != 1 || st.motion.panX != 0 || st.motion.panY != 0 {
		t.Fatalf("preview 0 did not fit: %+v", st.motion)
	}
	if got := a.Document().Buffer().String(); got != bufBefore {
		t.Fatalf("viewer keyboard gestures changed the source to %q", got)
	}
	if got := a.State().Selection(); got != mainSel {
		t.Fatalf("viewer keyboard gestures moved the main selection to %+v, want %+v", got, mainSel)
	}
	if got := st.source.Selection(); got != modalSel {
		t.Fatalf("viewer keyboard gestures moved the source selection to %+v, want %+v", got, modalSel)
	}

	// Escape closes from the focused preview and restores the main editor.
	tr.Key(0, ui.KeyEscape)
	tr.Frame()
	tr.Frame()
	if a.diagramFullOpen.Peek() || !a.State().Focused() {
		t.Fatal("Escape from preview did not close and restore main focus")
	}
	// Escape closes from the focused source editor too.
	if err := tr.Click("Open Mermaid diagram full screen"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	tr.Frame()
	tr.Advance(time.Second)
	if !a.diagramFull.source.Focused() {
		t.Fatal("reopening did not focus the source editor")
	}
	tr.Key(0, ui.KeyEscape)
	tr.Frame()
	tr.Frame()
	if a.diagramFullOpen.Peek() || !a.State().Focused() {
		t.Fatal("Escape from source editor did not close and restore main focus")
	}
	// Close restores focus as well.
	if err := tr.Click("Open Mermaid diagram full screen"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	tr.Frame()
	tr.Advance(time.Second)
	if err := tr.Click("Close full-screen Mermaid diagram"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	tr.Frame()
	if a.diagramFullOpen.Peek() || !a.State().Focused() {
		t.Fatal("Close did not close and restore main focus")
	}
}

// Select All is scoped to the visible block, hidden-edge Backspace/Delete are
// no-ops, and clicking blank space in the source pane neither edits nor leaks
// the caret into hidden document text.
func TestMermaidFullScreenSelectionBoundariesAndClickOutside(t *testing.T) {
	const src = "PREFIX_SECRET\n\n```mermaid\ngraph TD\nA-->B\n```\n\nTAIL_SECRET"
	a, tr := newDiagramApp(t, src, &fakeDiagramEngine{})
	openMermaidFullScreen(t, a, tr)
	st := &a.diagramFull
	srcLf := a.doc.Src()
	blockStart := strings.Index(srcLf, "```mermaid")
	blockEnd := blockStart + len("```mermaid\ngraph TD\nA-->B\n```\n")
	block := srcLf[blockStart:blockEnd]
	// With hidden trailing lines the last visible line ends at end-1 (before
	// its newline), so Select All selects visible bytes within that bound.
	wantSelected := block[:len(block)-1]

	tr.Key(ui.Cmd, ui.KeyA)
	tr.Frame()
	if got := st.source.SelectedText(); got != wantSelected {
		t.Fatalf("Select All in viewer = %q, want only the visible fenced block %q", got, wantSelected)
	}
	// Backspace at the hidden leading edge does not touch the prefix.
	fullSourceEdit(t, a, tr, blockStart, blockStart, "")
	tr.Key(0, ui.KeyBackspace)
	tr.Frame()
	if got := a.doc.Src(); got != srcLf {
		t.Fatalf("Backspace at the hidden leading edge changed source to %q", got)
	}
	// Delete at the hidden trailing edge does not touch the suffix.
	st.source.Select(blockEnd, blockEnd)
	tr.Frame()
	tr.Key(0, ui.KeyDelete)
	tr.Frame()
	if got := a.doc.Src(); got != srcLf {
		t.Fatalf("Delete at the hidden trailing edge changed source to %q", got)
	}
	// Click blank space below the lines in the left pane.
	info, ok := tr.AccessByRole(ui.RoleTextField, "Mermaid source")
	if !ok || info.Bounds.W == 0 || info.Bounds.H == 0 {
		t.Fatalf("no source editor bounds: %+v (%v)", info, ok)
	}
	mainSel := a.State().Selection()
	click := ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H - 8}
	tr.ClickAt(click)
	tr.Frame()
	tr.Frame()
	if got := a.doc.Src(); got != srcLf {
		t.Fatalf("clicking blank source-pane space changed source to %q", got)
	}
	if got := a.State().Selection(); got != mainSel {
		t.Fatalf("clicking the source pane moved the main selection to %+v, want %+v", got, mainSel)
	}
	snap := a.doc.Buffer().Snapshot()
	win := diagramFullWindowOf(st.source, snap)
	if win.start != blockStart || win.end != blockEnd {
		t.Fatalf("click outside changed the source window to %d..%d, want %d..%d", win.start, win.end, blockStart, blockEnd)
	}
	if sel := st.source.Selection(); sel.Head < win.minCaret || sel.Head > win.maxCaret || sel.Anchor < win.minCaret || sel.Anchor > win.maxCaret {
		t.Fatalf("click outside leaked the source caret to %+v outside editable bounds %d..%d", sel, win.minCaret, win.maxCaret)
	}
	texts := strings.Join(tr.Texts(), "\n")
	if strings.Contains(texts, "PREFIX_SECRET") || strings.Contains(texts, "TAIL_SECRET") {
		t.Fatalf("hidden document text appeared in the viewer: %v", tr.Texts())
	}
}

// A Mermaid fence inside a block quote keeps its full source with container
// prefixes in the left pane while the live preview renders the stripped code.
func TestMermaidFullScreenQuotedBlock(t *testing.T) {
	const src = "> ```mermaid\n> graph TD\n> A-->B\n> ```\n\ntail\n"
	f := &fakeDiagramEngine{}
	a, tr := newDiagramApp(t, src, f)
	openMermaidFullScreen(t, a, tr)
	st := &a.diagramFull
	srcLf := a.doc.Src()
	blockStart := strings.Index(srcLf, "> ```mermaid")
	blockEnd := strings.Index(srcLf, "\n\ntail") + 1
	start, end := diagramFullWindowRange(st.source, a.doc.Buffer().Snapshot())
	if start != blockStart || end != blockEnd {
		t.Fatalf("quoted source window = %d..%d, want %d..%d", start, end, blockStart, blockEnd)
	}
	off := strings.Index(srcLf, "A-->B")
	fullSourceEdit(t, a, tr, off+4, off+5, "C")
	want := strings.Replace(src, "A-->B", "A-->C", 1)
	if got := a.Document().Buffer().String(); got != want {
		t.Fatalf("quoted block edit changed source to %q, want %q", got, want)
	}
	settle(a, tr)
	calls, reqs, _ := f.snapshot()
	if calls < 2 || reqs[len(reqs)-1].Source != "graph TD\nA-->C\n" {
		t.Fatalf("quoted preview request = %d %+v, want stripped edited code", calls, reqs)
	}
	if _, ok := tr.AccessByRole(ui.RoleImage, "Mermaid flowchart diagram"); !ok {
		t.Fatalf("quoted block preview missing: %v", tr.Texts())
	}
}

const fullscreenTailSrc = "PREFIX_SECRET\n\n```mermaid\ngraph TD\nA-->B\n```\nTAIL_SECRET\nAFTER_SECRET\n"

func newFullscreenTailApp(t *testing.T) (*App, *ui.Tester, diagramFullWindow) {
	t.Helper()
	a, tr := newDiagramApp(t, fullscreenTailSrc, &fakeDiagramEngine{})
	openMermaidFullScreen(t, a, tr)
	w := diagramFullWindowOf(a.diagramFull.source, a.doc.Buffer().Snapshot())
	if w.hasLead != true || w.hasTail != true || w.end <= w.start {
		t.Fatalf("fixture window = %+v, want hidden lead and tail", w)
	}
	return a, tr, w
}

func assertNoHiddenSecrets(t *testing.T, where, text string) {
	t.Helper()
	for _, secret := range []string{"PREFIX_SECRET", "TAIL_SECRET", "AFTER_SECRET"} {
		if strings.Contains(text, secret) {
			t.Fatalf("%s leaked hidden bytes %q: %q", where, secret, text)
		}
	}
}

func assertSelectionsInWindow(t *testing.T, st *diagramFullState, w diagramFullWindow) []editor.Selection {
	t.Helper()
	sels := st.source.Selections()
	if len(sels) == 0 {
		t.Fatal("no selections")
	}
	for i, s := range sels {
		if s.Anchor < w.minCaret || s.Anchor > w.maxCaret || s.Head < w.minCaret || s.Head > w.maxCaret {
			t.Fatalf("selection %d = %+v outside editable bounds %d..%d", i, s, w.minCaret, w.maxCaret)
		}
	}
	return sels
}

// Blocker 1 regression: a caret at the visible end (before the hidden trailing
// line) must not copy, cut or delete hidden bytes with any ordinary line
// command or key chord, and multi-cursor selections are all clamped.
func TestMermaidFullScreenHiddenTailCommands(t *testing.T) {
	t.Run("copy at document end", func(t *testing.T) {
		a, tr, w := newFullscreenTailApp(t)
		tr.Key(ui.Cmd, ui.KeyEnd)
		tr.Frame()
		sels := assertSelectionsInWindow(t, &a.diagramFull, w)
		if len(sels) != 1 || sels[0].Head != w.maxCaret {
			t.Fatalf("Ctrl/Cmd+End selection = %+v, want caret at maxCaret %d", sels, w.maxCaret)
		}
		tr.SetClipboard("SENTINEL")
		tr.Key(ui.Cmd, ui.KeyC)
		tr.Frame()
		clip := tr.Clipboard()
		assertNoHiddenSecrets(t, "clipboard after copy at end", clip)
		if clip != "```\n" {
			t.Fatalf("copy at edge clipboard = %q, want the visible closing fence line", clip)
		}
	})

	t.Run("cut at document end", func(t *testing.T) {
		a, tr, w := newFullscreenTailApp(t)
		tr.Key(ui.Cmd, ui.KeyEnd)
		tr.Frame()
		assertSelectionsInWindow(t, &a.diagramFull, w)
		tr.SetClipboard("SENTINEL")
		tr.Key(ui.Cmd, ui.KeyX)
		tr.Frame()
		clip := tr.Clipboard()
		assertNoHiddenSecrets(t, "clipboard after cut at end", clip)
		want := "PREFIX_SECRET\n\n```mermaid\ngraph TD\nA-->B\nTAIL_SECRET\nAFTER_SECRET\n"
		if got := a.doc.Src(); got != want {
			t.Fatalf("cut at edge source = %q, want %q", got, want)
		}
		// Undo/redo reflect only the visible line edit.
		tr.Key(ui.Cmd, ui.KeyZ)
		tr.Frame()
		tr.Frame()
		if got := a.doc.Src(); got != fullscreenTailSrc {
			t.Fatalf("undo after edge cut = %q", got)
		}
		tr.Key(ui.Cmd|ui.Shift, ui.KeyZ)
		tr.Frame()
		tr.Frame()
		if got := a.doc.Src(); got != want {
			t.Fatalf("redo after edge cut = %q, want %q", got, want)
		}
	})

	t.Run("delete line at document end", func(t *testing.T) {
		a, tr, w := newFullscreenTailApp(t)
		tr.Key(ui.Cmd, ui.KeyEnd)
		tr.Frame()
		assertSelectionsInWindow(t, &a.diagramFull, w)
		tr.Key(ui.Cmd|ui.Shift, ui.KeyK)
		tr.Frame()
		got := a.doc.Src()
		want := "PREFIX_SECRET\n\n```mermaid\ngraph TD\nA-->B\nTAIL_SECRET\nAFTER_SECRET\n"
		if got != want {
			t.Fatalf("delete line at edge source = %q, want %q", got, want)
		}
		tr.Key(ui.Cmd, ui.KeyZ)
		tr.Frame()
		tr.Frame()
		if got := a.doc.Src(); got != fullscreenTailSrc {
			t.Fatalf("undo after DeleteLine = %q", got)
		}
	})

	t.Run("delete to line start and end", func(t *testing.T) {
		a, tr, w := newFullscreenTailApp(t)
		tr.Key(ui.Cmd, ui.KeyEnd)
		tr.Frame()
		assertSelectionsInWindow(t, &a.diagramFull, w)
		tr.Key(ui.Cmd|ui.Shift, ui.KeyDelete)
		tr.Frame()
		if got := a.doc.Src(); got != fullscreenTailSrc {
			t.Fatalf("DeleteToLineEnd at the hidden edge changed source to %q", got)
		}
		tr.Key(ui.Cmd, ui.KeyHome)
		tr.Frame()
		assertSelectionsInWindow(t, &a.diagramFull, w)
		tr.Key(ui.Cmd|ui.Shift, ui.KeyBackspace)
		tr.Frame()
		if got := a.doc.Src(); got != fullscreenTailSrc {
			t.Fatalf("DeleteToLineStart at the hidden edge changed source to %q", got)
		}
		// Word deletions at the hidden edges are no-ops too.
		tr.Key(ui.Ctrl, ui.KeyBackspace)
		tr.Frame()
		tr.Key(ui.Alt, ui.KeyBackspace)
		tr.Frame()
		if got := a.doc.Src(); got != fullscreenTailSrc {
			t.Fatalf("word delete at hidden start changed source to %q", got)
		}
		tr.Key(ui.Cmd, ui.KeyEnd)
		tr.Frame()
		tr.Key(ui.Ctrl, ui.KeyDelete)
		tr.Frame()
		tr.Key(ui.Alt, ui.KeyDelete)
		tr.Frame()
		if got := a.doc.Src(); got != fullscreenTailSrc {
			t.Fatalf("word delete at hidden end changed source to %q", got)
		}
		// Inside the last visible line it still deletes visible bytes only.
		a.diagramFull.source.Select(w.maxCaret-1, w.maxCaret-1)
		tr.Frame()
		tr.Key(ui.Cmd|ui.Shift, ui.KeyDelete)
		tr.Frame()
		got := a.doc.Src()
		if !strings.HasPrefix(got, "PREFIX_SECRET\n\n```mermaid\ngraph TD\nA-->B\n``\nTAIL_SECRET\nAFTER_SECRET\n") {
			t.Fatalf("visible DeleteToLineEnd source = %q", got)
		}
		tr.Key(ui.Cmd, ui.KeyZ)
		tr.Frame()
		tr.Frame()
		if got := a.doc.Src(); got != fullscreenTailSrc {
			t.Fatalf("undo after visible DeleteToLineEnd = %q", got)
		}
	})

	t.Run("select line and cut selection", func(t *testing.T) {
		a, tr, w := newFullscreenTailApp(t)
		tr.Key(ui.Cmd, ui.KeyEnd)
		tr.Frame()
		tr.Key(ui.Cmd, ui.KeyL)
		tr.Frame()
		sels := assertSelectionsInWindow(t, &a.diagramFull, w)
		if len(sels) != 1 || sels[0].Head > w.maxCaret {
			t.Fatalf("SelectLine selection = %+v, want within %d..%d", sels, w.minCaret, w.maxCaret)
		}
		tr.SetClipboard("SENTINEL")
		tr.Key(ui.Cmd, ui.KeyC)
		tr.Frame()
		clip := tr.Clipboard()
		assertNoHiddenSecrets(t, "clipboard after SelectLine copy", clip)
		if clip != "```" {
			t.Fatalf("SelectLine copy = %q, want visible fence text only", clip)
		}
		tr.Key(ui.Cmd, ui.KeyX)
		tr.Frame()
		assertNoHiddenSecrets(t, "clipboard after SelectLine cut", tr.Clipboard())
		if got := a.doc.Src(); got != "PREFIX_SECRET\n\n```mermaid\ngraph TD\nA-->B\n\nTAIL_SECRET\nAFTER_SECRET\n" {
			t.Fatalf("SelectLine cut source = %q", got)
		}
		tr.Key(ui.Cmd, ui.KeyZ)
		tr.Frame()
		tr.Frame()
		if got := a.doc.Src(); got != fullscreenTailSrc {
			t.Fatalf("undo after SelectLine cut = %q", got)
		}
	})

	t.Run("move join duplicate edges", func(t *testing.T) {
		a, tr, w := newFullscreenTailApp(t)
		tr.Key(ui.Cmd, ui.KeyEnd)
		tr.Frame()
		tr.Key(ui.Alt, ui.KeyDown)
		tr.Frame()
		tr.Key(ui.Ctrl, ui.KeyJ)
		tr.Frame()
		if got := a.doc.Src(); got != fullscreenTailSrc {
			t.Fatalf("MoveLinesDown/JoinLines at hidden edge changed source to %q", got)
		}
		tr.Key(ui.Cmd, ui.KeyHome)
		tr.Frame()
		tr.Key(ui.Alt, ui.KeyUp)
		tr.Frame()
		if got := a.doc.Src(); got != fullscreenTailSrc {
			t.Fatalf("MoveLinesUp at hidden edge changed source to %q", got)
		}
		// DuplicateLinesDown works on the visible line only.
		tr.Key(ui.Cmd, ui.KeyEnd)
		tr.Frame()
		tr.Key(ui.Alt|ui.Shift, ui.KeyDown)
		tr.Frame()
		got := a.doc.Src()
		if strings.Contains(got[:strings.LastIndex(got, "```")+3], "TAIL_SECRET") {
			t.Fatalf("duplicate moved hidden bytes into the window: %q", got)
		}
		if !strings.HasPrefix(got, "PREFIX_SECRET\n\n```mermaid\ngraph TD\nA-->B\n```\n```\nTAIL_SECRET\nAFTER_SECRET\n") {
			t.Fatalf("duplicate at edge source = %q", got)
		}
		tr.Key(ui.Cmd, ui.KeyZ)
		tr.Frame()
		tr.Frame()
		if got := a.doc.Src(); got != fullscreenTailSrc {
			t.Fatalf("undo after duplicate = %q", got)
		}
		_ = w
	})

	t.Run("multi cursor clamp copy and cut", func(t *testing.T) {
		a, tr, w := newFullscreenTailApp(t)
		st := &a.diagramFull
		st.source.SetSelections(
			editor.Selection{Anchor: w.end, Head: w.end},
			editor.Selection{Anchor: 0, Head: w.end - 2},
		)
		tr.SetClipboard("SENTINEL")
		// Copy immediately, before a frame's watcher runs: OnInput must clamp
		// every selection first.
		tr.Key(ui.Cmd, ui.KeyC)
		tr.Frame()
		tr.Frame()
		sels := assertSelectionsInWindow(t, st, w)
		if len(sels) != 2 {
			t.Fatalf("multi selections = %+v, want 2", sels)
		}
		clip := tr.Clipboard()
		assertNoHiddenSecrets(t, "multi-cursor copy", clip)
		// Multi-cursor cut at the two window edges deletes only visible lines.
		st.source.SetSelections(
			editor.Selection{Anchor: 0, Head: 0},
			editor.Selection{Anchor: w.end, Head: w.end},
		)
		tr.Key(ui.Cmd, ui.KeyX)
		tr.Frame()
		tr.Frame()
		sels = assertSelectionsInWindow(t, st, w)
		if len(sels) != 2 {
			t.Fatalf("multi cut selections = %+v, want 2 carets", sels)
		}
		assertNoHiddenSecrets(t, "multi-cursor cut clipboard", tr.Clipboard())
		if got := a.doc.Src(); !strings.HasPrefix(got, "PREFIX_SECRET\n\n") || !strings.HasSuffix(got, "TAIL_SECRET\nAFTER_SECRET\n") {
			t.Fatalf("multi-cursor cut corrupted hidden bytes: %q", got)
		}
		tr.Key(ui.Cmd, ui.KeyZ)
		tr.Frame()
		tr.Frame()
		if got := a.doc.Src(); got != fullscreenTailSrc {
			t.Fatalf("undo after multi-cursor cut = %q", got)
		}
	})
}

// emptyFullscreenWindow deletes the visible block and, when the closing fence
// newline remains, cuts that visible line so the visible window is empty while
// hidden prefix/tail bytes still surround the caret.
func emptyFullscreenWindow(t *testing.T, a *App, tr *ui.Tester) diagramFullWindow {
	t.Helper()
	st := &a.diagramFull
	tr.Key(ui.Cmd, ui.KeyA)
	tr.Frame()
	tr.Key(0, ui.KeyBackspace)
	tr.Frame()
	tr.Frame()
	snap := a.doc.Buffer().Snapshot()
	w := diagramFullWindowOf(st.source, snap)
	if w.start != w.end && w.end-w.start <= 2 && strings.Trim(snap.Slice(w.start, w.end), "\r\n") == "" {
		tr.Key(ui.Cmd, ui.KeyX)
		tr.Frame()
		tr.Frame()
		w = diagramFullWindowOf(st.source, a.doc.Buffer().Snapshot())
	}
	if w.start != w.end {
		t.Fatalf("fixture window not emptied: %+v source=%q", w, a.doc.Src())
	}
	if !w.hasLead && !w.hasTail {
		t.Fatalf("fixture emptied window without hidden neighbors: %+v", w)
	}
	return w
}

// hiddenTailEmptySrc is the source left when fullscreenTailSrc's visible block
// is deleted: hidden prefix and tail lines remain without visible bytes.
func hiddenTailEmptySrc() string {
	return "PREFIX_SECRET\n\n" + "TAIL_SECRET\nAFTER_SECRET\n"
}

// emptyWindowRiskyKeys are the ordinary clipboard/delete/line/transform key
// chords that must never touch hidden bytes while the visible window is empty.
var emptyWindowRiskyKeys = []struct {
	name string
	mods ui.Modifiers
	key  ui.Key
}{
	{"backspace", 0, ui.KeyBackspace},
	{"delete", 0, ui.KeyDelete},
	{"shift backspace", ui.Shift, ui.KeyBackspace},
	{"shift delete", ui.Shift, ui.KeyDelete},
	{"alt backspace", ui.Alt, ui.KeyBackspace},
	{"alt delete", ui.Alt, ui.KeyDelete},
	{"ctrl backspace", ui.Ctrl, ui.KeyBackspace},
	{"ctrl delete", ui.Ctrl, ui.KeyDelete},
	{"cmd backspace", ui.Cmd, ui.KeyBackspace},
	{"cmd delete", ui.Cmd, ui.KeyDelete},
	{"delete line", ui.Cmd | ui.Shift, ui.KeyK},
	{"cut", ui.Cmd, ui.KeyX},
	{"copy", ui.Cmd, ui.KeyC},
	{"paste plain ctrl-alt", ui.Ctrl | ui.Alt, ui.KeyV},
	{"select line", ui.Cmd, ui.KeyL},
	{"select all matches", ui.Cmd | ui.Shift, ui.KeyL},
	{"move line up", ui.Alt, ui.KeyUp},
	{"move line down", ui.Alt, ui.KeyDown},
	{"duplicate line up", ui.Alt | ui.Shift, ui.KeyUp},
	{"duplicate line down", ui.Alt | ui.Shift, ui.KeyDown},
	{"join lines", ui.Ctrl, ui.KeyJ},
	{"transpose", ui.Ctrl, ui.KeyT},
	{"toggle comment", ui.Cmd, ui.KeySlash},
	{"indent", ui.Cmd, ui.KeyBracketRight},
	{"outdent", ui.Cmd, ui.KeyBracketLeft},
	{"backtab", ui.Shift, ui.KeyTab},
	{"newline below", ui.Cmd, ui.KeyEnter},
	{"newline above", ui.Cmd | ui.Shift, ui.KeyEnter},
	{"undo selection", ui.Cmd, ui.KeyU},
	{"copy line end", ui.Ctrl, ui.KeyK},
	{"pc copy insert", ui.Ctrl, ui.KeyInsert},
	{"add cursor above", ui.Cmd | ui.Alt, ui.KeyUp},
	{"add cursor below", ui.Cmd | ui.Alt, ui.KeyDown},
}

func assertEmptyWindowIntact(t *testing.T, where string, a *App, tr *ui.Tester, want string, w diagramFullWindow) {
	t.Helper()
	if got := string(a.doc.Bytes()); got != want {
		t.Fatalf("%s changed source to %q, want hidden bytes preserved %q", where, got, want)
	}
	if clip := tr.Clipboard(); clip != "SENTINEL" {
		t.Fatalf("%s changed clipboard to %q, want SENTINEL", where, clip)
	}
	now := diagramFullWindowOf(a.diagramFull.source, a.doc.Buffer().Snapshot())
	if now.start != now.end {
		t.Fatalf("%s made the visible window non-empty: %+v", where, now)
	}
	if got := a.diagramFull.source.SelectedText(); got != "" {
		t.Fatalf("%s selected hidden text %q", where, got)
	}
	_ = w
}

// Blocker regression: once the visible window is empty while hidden prefix or
// tail lines remain, every non-insertion key and InputCommand must be blocked
// so hidden bytes cannot be copied, cut, deleted, reordered or joined. Typing,
// paste, undo/redo, navigation and Escape remain usable and recover the pane.
func TestMermaidFullScreenEmptyWindowGuards(t *testing.T) {
	t.Run("hidden tail", func(t *testing.T) {
		a, tr, _ := newFullscreenTailApp(t)
		_ = emptyFullscreenWindow(t, a, tr)
		emptySrc := hiddenTailEmptySrc()
		if got := string(a.doc.Bytes()); got != emptySrc {
			t.Fatalf("empty tail fixture source = %q, want %q", got, emptySrc)
		}
		tr.SetClipboard("SENTINEL")
		for _, tc := range emptyWindowRiskyKeys {
			tr.Key(tc.mods, tc.key)
			tr.Frame()
			w := diagramFullWindowOf(a.diagramFull.source, a.doc.Buffer().Snapshot())
			assertEmptyWindowIntact(t, "key "+tc.name, a, tr, emptySrc, w)
		}
		for _, name := range []string{"copy", "cut", "delete"} {
			tr.Command(name)
			tr.Frame()
			w := diagramFullWindowOf(a.diagramFull.source, a.doc.Buffer().Snapshot())
			assertEmptyWindowIntact(t, "InputCommand "+name, a, tr, emptySrc, w)
		}
		// The source pane's context menu uses the guarded items only: it
		// must not offer MyGo's default line/transform commands and its
		// Cut/Copy entries must be no-ops while the window is empty.
		info, ok := tr.AccessByRole(ui.RoleTextField, "Mermaid source")
		if !ok || info.Bounds.W == 0 || info.Bounds.H == 0 {
			t.Fatalf("no source editor bounds for context menu: %+v (%v)", info, ok)
		}
		menuPoint := ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2}
		for _, want := range []string{"Cut", "Copy"} {
			tr.RightClickAt(menuPoint)
			menu := strings.Join(tr.Menu(), "|")
			if !strings.Contains(menu, want) {
				tr.CloseMenu()
				t.Fatalf("source context menu missing %q: %s", want, menu)
			}
			for _, bad := range []string{"Join Lines", "Transform", "Uppercase", "Toggle Comment"} {
				if strings.Contains(menu, bad) {
					tr.CloseMenu()
					t.Fatalf("source context menu offered unsafe %q: %s", bad, menu)
				}
			}
			if err := tr.ChooseMenuItem(want); err != nil {
				t.Fatalf("choose context menu %q: %v", want, err)
			}
			tr.Frame()
			w := diagramFullWindowOf(a.diagramFull.source, a.doc.Buffer().Snapshot())
			assertEmptyWindowIntact(t, "context menu "+want, a, tr, emptySrc, w)
		}
		// Navigation stays clamped at the empty window and changes nothing.
		for _, tc := range []struct {
			mods ui.Modifiers
			key  ui.Key
		}{
			{0, ui.KeyLeft}, {0, ui.KeyRight}, {0, ui.KeyUp}, {0, ui.KeyDown},
			{ui.Shift, ui.KeyLeft}, {ui.Cmd, ui.KeyHome}, {ui.Cmd, ui.KeyEnd},
			{0, ui.KeyPageUp}, {0, ui.KeyPageDown},
		} {
			tr.Key(tc.mods, tc.key)
			tr.Frame()
			w := diagramFullWindowOf(a.diagramFull.source, a.doc.Buffer().Snapshot())
			assertEmptyWindowIntact(t, "navigation", a, tr, emptySrc, w)
		}
		// Select All on the empty window selects nothing hidden.
		tr.Key(ui.Cmd, ui.KeyA)
		tr.Frame()
		w := diagramFullWindowOf(a.diagramFull.source, a.doc.Buffer().Snapshot())
		assertEmptyWindowIntact(t, "select all empty", a, tr, emptySrc, w)

		// Typing a complete fence recovers a visible window, preserves hidden
		// bytes and renders.
		const fullFence = "```mermaid\ngraph TD\nA-->B\n```\n"
		tr.Type(fullFence)
		tr.Frame()
		tr.Frame()
		typed := "PREFIX_SECRET\n\n" + fullFence + "TAIL_SECRET\nAFTER_SECRET\n"
		if got := string(a.doc.Bytes()); got != typed {
			t.Fatalf("typing after empty window source = %q, want %q", got, typed)
		}
		w = diagramFullWindowOf(a.diagramFull.source, a.doc.Buffer().Snapshot())
		if got := a.doc.Buffer().Snapshot().Slice(w.start, w.end); got != fullFence {
			t.Fatalf("window after typing = %q, want inserted fence", got)
		}
		settle(a, tr)
		if st := &a.diagramFull; st.view.status != diagramReady || st.label != "Mermaid flowchart diagram" {
			t.Fatalf("preview after typing recovery = %+v label %q", st.view, st.label)
		}
		// Undo/redo are allowed from the empty window and preserve hidden bytes.
		tr.Key(ui.Cmd, ui.KeyZ)
		tr.Frame()
		tr.Frame()
		if got := string(a.doc.Bytes()); got != emptySrc {
			t.Fatalf("undo typed recovery source = %q, want %q", got, emptySrc)
		}
		w = diagramFullWindowOf(a.diagramFull.source, a.doc.Buffer().Snapshot())
		if w.start != w.end {
			t.Fatalf("undo typed recovery did not restore empty window: %+v", w)
		}
		tr.Key(ui.Cmd|ui.Shift, ui.KeyZ)
		tr.Frame()
		tr.Frame()
		if got := string(a.doc.Bytes()); got != typed {
			t.Fatalf("redo typed recovery source = %q, want %q", got, typed)
		}
		tr.Key(ui.Cmd, ui.KeyZ)
		tr.Frame()
		tr.Frame()
		if got := string(a.doc.Bytes()); got != emptySrc {
			t.Fatalf("second undo source = %q, want %q", got, emptySrc)
		}

		// InputCommand paste of a complete fence is allowed and recovers.
		const pasteFence = "```mermaid\ngraph TD\nC-->D\n```\n"
		tr.SetClipboard(pasteFence)
		if !tr.Command("paste") {
			t.Fatal("paste InputCommand not taken at empty window")
		}
		tr.Frame()
		tr.Frame()
		pasted := "PREFIX_SECRET\n\n" + pasteFence + "TAIL_SECRET\nAFTER_SECRET\n"
		if got := string(a.doc.Bytes()); got != pasted {
			t.Fatalf("paste InputCommand source = %q, want %q", got, pasted)
		}
		settle(a, tr)
		if st := &a.diagramFull; st.view.status != diagramReady || st.label != "Mermaid flowchart diagram" {
			t.Fatalf("preview after paste recovery = %+v label %q", st.view, st.label)
		}
		tr.Key(ui.Cmd, ui.KeyZ)
		tr.Frame()
		tr.Frame()
		if got := string(a.doc.Bytes()); got != emptySrc {
			t.Fatalf("undo paste recovery source = %q, want %q", got, emptySrc)
		}

		// Paste via the platform key chord (Cmd+V, or Shift+Insert on PC).
		const keyFence = "```mermaid\ngraph TD\nE-->F\n```\n"
		tr.SetClipboard(keyFence)
		if ui.Cmd == ui.Super {
			tr.Key(ui.Cmd, ui.KeyV)
		} else {
			tr.Key(ui.Shift, ui.KeyInsert)
		}
		tr.Frame()
		tr.Frame()
		pastedKey := "PREFIX_SECRET\n\n" + keyFence + "TAIL_SECRET\nAFTER_SECRET\n"
		if got := string(a.doc.Bytes()); got != pastedKey {
			t.Fatalf("paste key source = %q, want %q", got, pastedKey)
		}
		tr.Key(ui.Cmd, ui.KeyZ)
		tr.Frame()
		tr.Frame()
		if got := string(a.doc.Bytes()); got != emptySrc {
			t.Fatalf("undo paste key source = %q, want %q", got, emptySrc)
		}

		// The guarded context-menu Paste also recovers a visible window.
		tr.SetClipboard(keyFence)
		tr.RightClickAt(menuPoint)
		if err := tr.ChooseMenuItem("Paste"); err != nil {
			t.Fatalf("choose context menu Paste: %v", err)
		}
		tr.Frame()
		tr.Frame()
		if got := string(a.doc.Bytes()); got != pastedKey {
			t.Fatalf("context menu paste source = %q, want %q", got, pastedKey)
		}
		tr.Key(ui.Cmd, ui.KeyZ)
		tr.Frame()
		tr.Frame()
		if got := string(a.doc.Bytes()); got != emptySrc {
			t.Fatalf("undo context menu paste source = %q, want %q", got, emptySrc)
		}

		// Escape still closes the modal and restores the main editor focus.
		tr.Key(0, ui.KeyEscape)
		tr.Frame()
		tr.Frame()
		if a.diagramFullOpen.Peek() || !a.State().Focused() {
			t.Fatal("Escape from an empty source window did not close and restore main focus")
		}
		if got := string(a.doc.Bytes()); got != emptySrc {
			t.Fatalf("closing from empty window changed source to %q", got)
		}
	})

	for _, tc := range []struct {
		name string
		src  string
		want string
	}{
		{
			name: "eof blank line prefix",
			src:  "PREFIX_SECRET\n\n```mermaid\ngraph TD\nA-->B\n```\n",
			want: "PREFIX_SECRET\n\n",
		},
		{
			name: "eof single newline prefix",
			src:  "\n```mermaid\ngraph TD\nA-->B\n```\n",
			want: "\n",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, tr := newDiagramApp(t, tc.src, &fakeDiagramEngine{})
			openMermaidFullScreen(t, a, tr)
			w := emptyFullscreenWindow(t, a, tr)
			if !w.hasLead || w.hasTail {
				t.Fatalf("EOF window = %+v, want hidden leading prefix only", w)
			}
			if got := string(a.doc.Bytes()); got != tc.want {
				t.Fatalf("EOF empty source = %q, want hidden prefix %q", got, tc.want)
			}
			tr.SetClipboard("SENTINEL")
			for _, rk := range emptyWindowRiskyKeys {
				tr.Key(rk.mods, rk.key)
				tr.Frame()
				now := diagramFullWindowOf(a.diagramFull.source, a.doc.Buffer().Snapshot())
				assertEmptyWindowIntact(t, "EOF key "+rk.name, a, tr, tc.want, now)
			}
			for _, name := range []string{"copy", "cut", "delete"} {
				tr.Command(name)
				tr.Frame()
				now := diagramFullWindowOf(a.diagramFull.source, a.doc.Buffer().Snapshot())
				assertEmptyWindowIntact(t, "EOF InputCommand "+name, a, tr, tc.want, now)
			}
			const eofFence = "```mermaid\ngraph TD\nA-->B\n```\n"
			tr.Type(eofFence)
			tr.Frame()
			tr.Frame()
			typed := tc.want + eofFence
			if got := string(a.doc.Bytes()); got != typed {
				t.Fatalf("EOF typing source = %q, want %q", got, typed)
			}
			settle(a, tr)
			if st := &a.diagramFull; st.view.status != diagramReady {
				t.Fatalf("EOF preview after typing = %+v", st.view)
			}
		})
	}

	t.Run("crlf and mixed endings", func(t *testing.T) {
		const src = "top\r\n\r\n```mermaid\r\ngraph TD\r\nA-->B\r\n```\n\nTAIL\r\nend"
		a, tr := newDiagramApp(t, src, &fakeDiagramEngine{})
		openMermaidFullScreen(t, a, tr)
		_ = emptyFullscreenWindow(t, a, tr)
		emptySrc := "top\r\n\r\n" + "\nTAIL\r\nend"
		if got := string(a.doc.Bytes()); got != emptySrc {
			t.Fatalf("mixed-ending empty source = %q, want %q", got, emptySrc)
		}
		tr.SetClipboard("SENTINEL")
		for _, tc := range emptyWindowRiskyKeys {
			tr.Key(tc.mods, tc.key)
			tr.Frame()
			w := diagramFullWindowOf(a.diagramFull.source, a.doc.Buffer().Snapshot())
			assertEmptyWindowIntact(t, "mixed key "+tc.name, a, tr, emptySrc, w)
		}
		const mixedFence = "```mermaid\ngraph TD\nA-->B\n```\n"
		tr.Type(mixedFence)
		tr.Frame()
		tr.Frame()
		typed := "top\r\n\r\n" + mixedFence + "\nTAIL\r\nend"
		if got := string(a.doc.Bytes()); got != typed {
			t.Fatalf("mixed-ending typing source = %q, want %q", got, typed)
		}
		settle(a, tr)
		if st := &a.diagramFull; st.view.status != diagramReady {
			t.Fatalf("mixed-ending preview after typing = %+v", st.view)
		}
	})
}

// fullscreenSourceAccessNode returns the raw accessible value and selection
// offsets of the full-screen source field. Tester.AccessInfo omits SelStart and
// SelEnd, so the test reads the platform access node through Tester.Access.
func fullscreenSourceAccessNode(t *testing.T, tr *ui.Tester) (value string, selStart, selEnd int) {
	t.Helper()
	tree := tr.Access()
	if tree == nil {
		t.Fatal("no accessibility tree")
	}
	for i := range tree.Nodes {
		n := &tree.Nodes[i]
		if n.Role == ui.RoleTextField && n.Label == "Mermaid source" {
			return n.Value, n.SelStart, n.SelEnd
		}
	}
	t.Fatalf("Mermaid source field missing from accessibility tree: %v", tr.Texts())
	return "", 0, 0
}

// Major 2 regression: the accessible value of the source editor reports only
// the visible window and follows edits and undo, not the hidden document text.
func TestMermaidFullScreenAccessibleValueExcludesHiddenText(t *testing.T) {
	const src = "PREFIX_SECRET\n\n```mermaid\ngraph TD\nA-->B\n```\n\nTAIL_SECRET\n"
	a, tr := newDiagramApp(t, src, &fakeDiagramEngine{})
	openMermaidFullScreen(t, a, tr)
	st := &a.diagramFull
	checkSelection := func(t *testing.T, src string) {
		t.Helper()
		snap := a.doc.Buffer().Snapshot()
		w := diagramFullWindowOf(st.source, snap)
		value := snap.Slice(w.start, w.end)
		sel := st.source.Selection()
		a0 := max(0, min(sel.Start(), w.end)-w.start)
		a1 := max(a0, min(sel.End(), w.end)-w.start)
		a0 = min(a0, len(value))
		a1 = min(a1, len(value))
		wantStart := utf8.RuneCountInString(value[:a0])
		wantEnd := utf8.RuneCountInString(value[:a1])
		gotValue, gotStart, gotEnd := fullscreenSourceAccessNode(t, tr)
		if gotValue != value {
			t.Fatalf("%s raw accessible value = %q, want %q", src, gotValue, value)
		}
		if gotStart != wantStart || gotEnd != wantEnd {
			t.Fatalf("%s accessible selection = %d..%d, want rune-relative %d..%d (value=%q sel=%+v window=%d..%d)",
				src, gotStart, gotEnd, wantStart, wantEnd, value, sel, w.start, w.end)
		}
	}

	info, ok := tr.AccessByRole(ui.RoleTextField, "Mermaid source")
	if !ok {
		t.Fatalf("source text field missing: %v", tr.Texts())
	}
	snap := a.doc.Buffer().Snapshot()
	w := diagramFullWindowOf(st.source, snap)
	want := snap.Slice(w.start, w.end)
	if info.Value != want {
		t.Fatalf("accessible value = %q, want visible window %q", info.Value, want)
	}
	if !info.Multiline {
		t.Fatal("source field is not reported as multiline")
	}
	assertNoHiddenSecrets(t, "accessible value", info.Value)
	checkSelection(t, "after open")

	off := strings.Index(a.doc.Src(), "A-->B")
	fullSourceEdit(t, a, tr, off+4, off+5, "C")
	tr.Frame()
	tr.Frame()
	info, ok = tr.AccessByRole(ui.RoleTextField, "Mermaid source")
	if !ok {
		t.Fatal("source text field disappeared after edit")
	}
	snap = a.doc.Buffer().Snapshot()
	w = diagramFullWindowOf(st.source, snap)
	want = snap.Slice(w.start, w.end)
	if info.Value != want || !strings.Contains(info.Value, "A-->C") {
		t.Fatalf("accessible value after edit = %q, want %q", info.Value, want)
	}
	assertNoHiddenSecrets(t, "accessible value after edit", info.Value)
	checkSelection(t, "after edit")

	tr.Key(ui.Cmd, ui.KeyZ)
	tr.Frame()
	tr.Frame()
	info, ok = tr.AccessByRole(ui.RoleTextField, "Mermaid source")
	if !ok {
		t.Fatal("source text field disappeared after undo")
	}
	snap = a.doc.Buffer().Snapshot()
	w = diagramFullWindowOf(st.source, snap)
	want = snap.Slice(w.start, w.end)
	if info.Value != want || !strings.Contains(info.Value, "A-->B") {
		t.Fatalf("accessible value after undo = %q, want %q", info.Value, want)
	}
	assertNoHiddenSecrets(t, "accessible value after undo", info.Value)
	checkSelection(t, "after undo")

	tr.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	tr.Frame()
	tr.Frame()
	info, ok = tr.AccessByRole(ui.RoleTextField, "Mermaid source")
	if !ok {
		t.Fatal("source text field disappeared after redo")
	}
	snap = a.doc.Buffer().Snapshot()
	w = diagramFullWindowOf(st.source, snap)
	want = snap.Slice(w.start, w.end)
	if info.Value != want || !strings.Contains(info.Value, "A-->C") {
		t.Fatalf("accessible value after redo = %q, want %q", info.Value, want)
	}
	assertNoHiddenSecrets(t, "accessible value after redo", info.Value)
	checkSelection(t, "after redo")

	// Reversed selection over CJK text reports rune offsets relative to the
	// visible window value, never byte offsets or hidden-prefix offsets.
	const cjkSrc = "前\r\n\r\n```mermaid\r\ngraph TD\r\n开始-->结束\r\n```\r\n尾\r\n"
	ca, ctr := newDiagramApp(t, cjkSrc, &fakeDiagramEngine{})
	openMermaidFullScreen(t, ca, ctr)
	cst := &ca.diagramFull
	cinfo, ok := ctr.AccessByRole(ui.RoleTextField, "Mermaid source")
	if !ok {
		t.Fatalf("CJK source text field missing: %v", ctr.Texts())
	}
	csnap := ca.doc.Buffer().Snapshot()
	cw := diagramFullWindowOf(cst.source, csnap)
	cvalue := csnap.Slice(cw.start, cw.end)
	if cinfo.Value != cvalue {
		t.Fatalf("CJK accessible value = %q, want %q", cinfo.Value, cvalue)
	}
	if strings.Contains(cinfo.Value, "前") || strings.Contains(cinfo.Value, "尾") {
		t.Fatalf("CJK accessible value leaked hidden text: %q", cinfo.Value)
	}
	startByte := strings.Index(ca.doc.Src(), "开始")
	if startByte < 0 {
		t.Fatal("CJK fixture has no 开始 text")
	}
	cst.source.SetSelections(editor.Selection{Anchor: startByte + len("开始"), Head: startByte})
	ctr.Frame()
	ctr.Frame()
	cinfo, ok = ctr.AccessByRole(ui.RoleTextField, "Mermaid source")
	if !ok {
		t.Fatalf("CJK source text field missing after selection: %v", ctr.Texts())
	}
	cwantStart := utf8.RuneCountInString(cvalue[:startByte-cw.start])
	cvalueRaw, cgotStart, cgotEnd := fullscreenSourceAccessNode(t, ctr)
	if cvalueRaw != cvalue {
		t.Fatalf("CJK raw accessible value = %q, want %q", cvalueRaw, cvalue)
	}
	if cgotStart != cwantStart || cgotEnd != cwantStart+2 {
		t.Fatalf("CJK reversed selection = %d..%d, want rune-relative %d..%d (value=%q)",
			cgotStart, cgotEnd, cwantStart, cwantStart+2, cvalue)
	}
}

// Major 1 regression: valid Mermaid fences indented inside lists or quote+list
// containers open in the split viewer and keep rendering live while editing,
// preserving container context during extraction.
func TestMermaidFullScreenIndentedContainerFences(t *testing.T) {
	for _, tc := range []struct {
		name string
		src  string
	}{
		{
			name: "list four spaces",
			src:  "- outer\n\n    ```mermaid\n    graph TD\n    A-->B\n    ```\n\nTAIL\n",
		},
		{
			name: "nested list six spaces",
			src:  "- outer\n  - inner\n\n      ```mermaid\n      graph TD\n      A-->B\n      ```\n\nTAIL\n",
		},
		{
			name: "quote and list",
			src:  "> - outer\n>\n>     ```mermaid\n>     graph TD\n>     A-->B\n>     ```\n>\n> TAIL\n",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := &fakeDiagramEngine{}
			a, tr := newDiagramApp(t, tc.src, f)
			settle(a, tr)
			blocks := a.State().Blocks()
			if len(blocks) != 1 || blocks[0].Label != "Mermaid flowchart diagram" {
				t.Fatalf("fixture did not render an inline diagram block: %+v", blocks)
			}
			openMermaidFullScreen(t, a, tr)
			st := &a.diagramFull
			off := strings.Index(a.doc.Src(), "A-->B")
			if off < 0 {
				t.Fatal("fixture has no code line to edit")
			}
			fullSourceEdit(t, a, tr, off+4, off+5, "C")
			want := strings.Replace(tc.src, "A-->B", "A-->C", 1)
			if got := a.doc.Src(); got != want {
				t.Fatalf("container edit source = %q, want %q", got, want)
			}
			settle(a, tr)
			if st.view.status != diagramReady || st.label != "Mermaid flowchart diagram" {
				t.Fatalf("container preview after edit = %+v label %q texts=%v", st.view, st.label, tr.Texts())
			}
			if _, ok := tr.AccessByRole(ui.RoleImage, "Mermaid flowchart diagram"); !ok {
				t.Fatalf("container preview image missing: %v", tr.Texts())
			}
			calls, reqs, _ := f.snapshot()
			if calls < 2 || reqs[len(reqs)-1].Source != "graph TD\nA-->C\n" {
				t.Fatalf("container preview request = %d %+v, want code with container prefixes stripped", calls, reqs)
			}
			if got := a.doc.Src(); got != want {
				t.Fatalf("live preview changed container source to %q", got)
			}
		})
	}
}
