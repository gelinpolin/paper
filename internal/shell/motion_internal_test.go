package shell

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/document"
)

func motionTallDoc() (string, int, int) {
	var b strings.Builder
	b.WriteString("# Top\n\n## Second\n\n")
	for i := 0; i < 60; i++ {
		fmt.Fprintf(&b, "paragraph %d\n\n", i)
	}
	b.WriteString("## Deep\n\ntail\n")
	src := b.String()
	deep := strings.Index(src, "Deep")
	return src, deep, strings.Count(src[:deep], "\n")
}

func motionStatsClear(t *testing.T, before, after ui.Stats) {
	t.Helper()
	if after.Bindings != before.Bindings || after.Measured != before.Measured ||
		after.Arranged != before.Arranged || after.Shaped != before.Shaped {
		t.Fatalf("motion ran bindings=%d measured=%d arranged=%d shaped=%d",
			after.Bindings-before.Bindings, after.Measured-before.Measured,
			after.Arranged-before.Arranged, after.Shaped-before.Shaped)
	}
}

func motionInvariants(t *testing.T, a *App, src string, ver uint64, sel editor.Selection) {
	t.Helper()
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("motion changed source to %q", got)
	}
	if got := a.Document().Version(); got != ver {
		t.Fatalf("motion changed buffer version to %d, want %d", got, ver)
	}
	if got := a.State().Selection(); got != sel {
		t.Fatalf("motion changed selection to %+v, want %+v", got, sel)
	}
}

func motionApp(t *testing.T, src string) (*App, *ui.Tester) {
	t.Helper()
	a := New(document.New("motion.md", src))
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	a.Apply()
	tr.Frame()
	tr.Frame()
	return a, tr
}

// Hover feedback eases between colours, settles, and runs no bindings or
// layout while painting; it never touches the source.
func TestMotionHoverTransition(t *testing.T) {
	const src = "# One\n\nbody\n"
	a, tr := motionApp(t, src)
	btn, ok := tr.AccessByRole(ui.RoleButton, "Outline")
	if !ok {
		t.Fatal("no Outline switch")
	}
	sample := ui.Point{X: btn.Bounds.X + 4, Y: btn.Bounds.Y + btn.Bounds.H/2}
	before := tr.Image().RGBAAt(int(sample.X), int(sample.Y))
	ver, sel := a.Document().Version(), a.State().Selection()

	tr.MoveTo(btn.Bounds.Center())
	if !tr.Animating() {
		tr.Frame()
	}
	if !tr.Animating() {
		t.Fatal("hover did not start a transition")
	}
	stats := tr.Stats()
	tr.Advance(time.Millisecond)
	mid := tr.Image().RGBAAt(int(sample.X), int(sample.Y))
	tr.Advance(time.Second)
	after := tr.Image().RGBAAt(int(sample.X), int(sample.Y))
	if before == after {
		t.Fatalf("hover did not change the control colour: %v", before)
	}
	if mid == before || mid == after {
		t.Fatalf("hover did not ease between colours: before=%v mid=%v after=%v", before, mid, after)
	}
	if tr.Animating() || tr.FrameRequested() {
		t.Fatal("hover transition did not settle to rest")
	}
	motionStatsClear(t, stats, tr.Stats())

	tr.MoveTo(ui.Point{X: 450, Y: 600})
	if !tr.Animating() {
		tr.Frame()
	}
	if !tr.Animating() {
		t.Fatal("leaving the control did not start a transition back")
	}
	tr.Advance(time.Second)
	back := tr.Image().RGBAAt(int(sample.X), int(sample.Y))
	if back != before {
		t.Fatalf("hover did not return to its resting colour: back=%v want=%v", back, before)
	}
	if tr.Animating() || tr.FrameRequested() {
		t.Fatal("hover-out transition did not settle")
	}
	motionInvariants(t, a, src, ver, sel)
}

// A diagram's inline control uses the same hover transition and settles with
// the source and caret unchanged.
func TestMotionDiagramControlHover(t *testing.T) {
	const src = "```mermaid\ngraph TD\nA-->B\n```\n\ntail\n"
	a, tr := newDiagramApp(t, src, &fakeDiagramEngine{})
	settle(a, tr)
	btn, ok := tr.AccessByRole(ui.RoleButton, "Zoom in Mermaid diagram")
	if !ok {
		t.Fatal("no diagram zoom button")
	}
	ver, sel := a.Document().Version(), a.State().Selection()
	tr.MoveTo(btn.Bounds.Center())
	if !tr.Animating() {
		tr.Frame()
	}
	if !tr.Animating() {
		t.Fatal("diagram control hover did not start a transition")
	}
	tr.MoveTo(ui.Point{X: 450, Y: 650})
	tr.Advance(time.Second)
	if tr.Animating() || tr.FrameRequested() {
		t.Fatal("diagram control hover did not settle")
	}
	motionInvariants(t, a, src, ver, sel)
}

// A table toolbar button uses the same hover transition and settles without
// touching source or selection.
func TestMotionTableControlHover(t *testing.T) {
	const src = "| a | b |\n| --- | --- |\n| 1 | 2 |\n"
	a, tr := motionApp(t, src)
	btn, ok := tr.AccessByRole(ui.RoleButton, "Add row")
	if !ok {
		t.Fatal("no table Add row button")
	}
	ver, sel := a.Document().Version(), a.State().Selection()
	tr.MoveTo(btn.Bounds.Center())
	if !tr.Animating() {
		tr.Frame()
	}
	if !tr.Animating() {
		t.Fatal("table control hover did not start a transition")
	}
	tr.MoveTo(ui.Point{X: 450, Y: 600})
	tr.Advance(time.Second)
	if tr.Animating() || tr.FrameRequested() {
		t.Fatal("table control hover did not settle")
	}
	motionInvariants(t, a, src, ver, sel)
}

// The outline enters and exits through its motion and settles idle; focus,
// geometry and source remain as before.
func TestMotionOutlineEnterExit(t *testing.T) {
	const src = "# One\n\nbody\n"
	a, tr := motionApp(t, src)
	ver, sel := a.Document().Version(), a.State().Selection()
	a.ToggleOutline()
	tr.Frame()
	if !tr.Animating() {
		t.Fatal("outline did not enter with motion")
	}
	tr.Advance(60 * time.Millisecond)
	if !tr.Animating() {
		t.Fatal("outline enter settled before its duration")
	}
	tr.Advance(time.Second)
	if tr.Animating() || tr.FrameRequested() {
		t.Fatal("outline enter did not settle")
	}
	tree, ok := tr.AccessByRole(ui.RoleTree, "Outline")
	if !ok || tree.Bounds.W != 220 {
		t.Fatalf("settled outline = %+v (found %v), want width 220", tree.Bounds, ok)
	}
	motionInvariants(t, a, src, ver, sel)

	a.ToggleOutline()
	tr.Frame()
	if !tr.Animating() {
		t.Fatal("outline did not exit with motion")
	}
	tr.Advance(60 * time.Millisecond)
	if !tr.Animating() {
		t.Fatal("outline exit settled before its duration")
	}
	tr.Advance(time.Second)
	if tr.Animating() || tr.FrameRequested() {
		t.Fatal("outline exit did not settle")
	}
	if _, ok := tr.AccessByRole(ui.RoleTree, "Outline"); ok {
		t.Fatal("outline remained after its exit")
	}
	if !a.State().Focused() {
		t.Fatal("hiding the outline stranded the keyboard")
	}
	motionInvariants(t, a, src, ver, sel)
}

// The full-screen Mermaid viewer fades/scales in, settles, exits on Close,
// and leaves source, caret and version untouched.
func TestMotionFullScreenModalEnterExit(t *testing.T) {
	const src = "```mermaid\ngraph TD\nA-->B\n```\n\ntail\n"
	a, tr := newDiagramApp(t, src, &fakeDiagramEngine{})
	settle(a, tr)
	ver, sel := a.Document().Version(), a.State().Selection()
	bg := tr.Image().RGBAAt(5, 350)

	if err := tr.Click("Open Mermaid diagram full screen"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	if !a.diagramFullOpen.Peek() {
		t.Fatal("full-screen dialog did not open")
	}
	if !tr.Animating() {
		t.Fatal("full-screen dialog did not enter with motion")
	}
	tr.Advance(70 * time.Millisecond)
	mid := tr.Image().RGBAAt(5, 350)
	tr.Advance(time.Second)
	full := tr.Image().RGBAAt(5, 350)
	if tr.Animating() || tr.FrameRequested() {
		t.Fatal("full-screen dialog enter did not settle")
	}
	if bg == full {
		t.Fatalf("full-screen backdrop did not cover the window: %v", full)
	}
	if mid == bg || mid == full {
		t.Fatalf("full-screen backdrop did not fade: before=%v mid=%v full=%v", bg, mid, full)
	}
	motionInvariants(t, a, src, ver, sel)

	if err := tr.Click("Close full-screen Mermaid diagram"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	if a.diagramFullOpen.Peek() {
		t.Fatal("Close left the dialog open")
	}
	if !tr.Animating() {
		t.Fatal("full-screen dialog did not exit with motion")
	}
	tr.Advance(50 * time.Millisecond)
	if !tr.Animating() {
		t.Fatal("full-screen dialog exit settled before its duration")
	}
	tr.Advance(time.Second)
	if tr.Animating() || tr.FrameRequested() {
		t.Fatal("full-screen dialog exit did not settle")
	}
	if got := tr.Image().RGBAAt(5, 350); got != bg {
		t.Fatalf("backdrop remained after exit: %v, want %v", got, bg)
	}
	if _, ok := tr.AccessByRole(ui.RoleDialog, "Mermaid diagram full screen"); ok {
		t.Fatal("dialog remained after its exit")
	}
	motionInvariants(t, a, src, ver, sel)
}

// A programmatic scroll glides between start and target, settles exactly at
// the target, and leaves source, selection and version untouched.
func TestMotionProgrammaticScroll(t *testing.T) {
	src, deep, line := motionTallDoc()
	a, tr := motionApp(t, src)
	st := a.State()
	st.Select(0, 0)
	a.Apply()
	tr.Frame()
	ver, sel := a.Document().Version(), st.Selection()

	st.ScrollTo(line)
	target := st.ScrollY()
	st.SetScrollY(0)
	tr.Frame()
	if target <= 0 {
		t.Fatalf("no scroll target for line %d", line)
	}

	a.scrollToLine(line)
	tr.Frame()
	if !tr.Animating() {
		t.Fatal("programmatic scroll did not animate")
	}
	tr.Advance(60 * time.Millisecond)
	mid := st.ScrollY()
	if mid <= 0 || mid >= target {
		t.Fatalf("mid scroll %.1f not between 0 and target %.1f", mid, target)
	}
	tr.Advance(400 * time.Millisecond)
	if y := st.ScrollY(); math.Abs(y-target) > 1 {
		t.Fatalf("scroll settled at %.1f, want %.1f", y, target)
	}
	if tr.Animating() || tr.FrameRequested() {
		t.Fatal("scroll animation did not settle")
	}
	motionInvariants(t, a, src, ver, sel)
	if deep <= 0 {
		t.Fatal("fixture has no Deep heading")
	}
}

// User wheel input cancels an in-flight glide and keeps the user's position;
// a second jump retargets cleanly; reduced motion jumps at once.
func TestMotionScrollCancelRetargetReduced(t *testing.T) {
	src, _, line := motionTallDoc()
	a, tr := motionApp(t, src)
	st := a.State()
	st.Select(0, 0)
	a.Apply()
	tr.Frame()

	st.ScrollTo(line)
	target := st.ScrollY()
	st.SetScrollY(0)
	tr.Frame()

	// Wheel input wins and the glide never resumes.
	a.scrollToLine(line)
	tr.Frame()
	tr.Advance(60 * time.Millisecond)
	mid := st.ScrollY()
	if mid <= 0 || mid >= target {
		t.Fatalf("mid scroll %.1f not inside (0, %.1f)", mid, target)
	}
	tr.Scroll(ui.Point{X: 450, Y: 300}, 0, 40)
	if tr.Animating() {
		t.Fatal("wheel did not cancel the scroll glide")
	}
	afterWheel := st.ScrollY()
	tr.Advance(400 * time.Millisecond)
	if got := st.ScrollY(); math.Abs(got-afterWheel) > 0.5 {
		t.Fatalf("glide resumed after wheel: %.1f -> %.1f", afterWheel, got)
	}

	// Retarget from a mid-flight position back to the top.
	st.SetScrollY(0)
	tr.Frame()
	a.scrollToLine(line)
	tr.Frame()
	tr.Advance(60 * time.Millisecond)
	mid = st.ScrollY()
	if mid <= 0 || mid >= target {
		t.Fatalf("retarget start %.1f not inside (0, %.1f)", mid, target)
	}
	a.scrollToLine(0)
	tr.Frame()
	tr.Advance(50 * time.Millisecond)
	if got := st.ScrollY(); got >= mid {
		t.Fatalf("retarget did not head back: mid %.1f then %.1f", mid, got)
	}
	tr.Advance(400 * time.Millisecond)
	if got := st.ScrollY(); got != 0 {
		t.Fatalf("retarget settled at %.1f, want 0", got)
	}

	// Reduced motion lands on the target with no animation frames.
	tr.SetReduceMotion(true)
	tr.Frame()
	a.scrollToLine(line)
	tr.Frame()
	if got := st.ScrollY(); math.Abs(got-target) > 1 {
		t.Fatalf("reduced motion scroll landed at %.1f, want %.1f", got, target)
	}
	if tr.Animating() || tr.FrameRequested() {
		t.Fatal("reduced motion scroll still animating")
	}
}

// A composition started during a glide cancels it and commits normally.
func TestMotionScrollCancelsOnComposition(t *testing.T) {
	src, _, line := motionTallDoc()
	a, tr := motionApp(t, src)
	st := a.State()
	st.Select(0, 0)
	a.Apply()
	tr.Frame()

	a.scrollToLine(line)
	tr.Frame()
	tr.Advance(60 * time.Millisecond)
	if st.ScrollY() <= 0 {
		t.Fatal("scroll did not start moving")
	}
	tr.Compose("中文", 2)
	if tr.Animating() {
		t.Fatal("IME composition did not cancel the scroll glide")
	}
	tr.Type("中文")
	tr.Frame()
	tr.Advance(400 * time.Millisecond)
	if got := a.Document().Buffer().String(); got != "中文"+src {
		t.Fatalf("IME commit after cancelled glide wrote %q, want %q", got, "中文"+src)
	}
}

// JumpToSelection uses the same glide: it animates and leaves the caret
// visible in the viewport.
func TestMotionJumpToSelectionGlides(t *testing.T) {
	src, deep, _ := motionTallDoc()
	a, tr := motionApp(t, src)
	st := a.State()
	st.Select(deep, deep)
	a.Apply()
	tr.Frame()
	tr.Frame()

	a.JumpToSelection()
	tr.Frame()
	if !tr.Animating() {
		t.Fatal("JumpToSelection did not animate")
	}
	tr.Advance(400 * time.Millisecond)
	if tr.Animating() || tr.FrameRequested() {
		t.Fatal("JumpToSelection glide did not settle")
	}
	if st.ScrollY() <= 0 {
		t.Fatalf("JumpToSelection did not scroll: %v", st.ScrollY())
	}
	r, ok := st.Rect(deep)
	if !ok || r.Y < 0 || r.Y > 700 {
		t.Fatalf("caret after JumpToSelection is not visible: %+v (found %v)", r, ok)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("JumpToSelection changed source to %q", got)
	}
}

// Menu motion never delays an action: choosing an item edits the source
// synchronously, before any frame is drawn.
func TestMotionMenuActionsStayImmediate(t *testing.T) {
	const src = "| a | b |\n| --- | --- |\n| 1 | 2 |\n\nend\n"
	a, tr := motionApp(t, src)
	r, ok := tr.Find("2")
	if !ok {
		t.Fatal("no cell 2")
	}
	tr.RightClickAt(r.Center())
	if menu := strings.Join(tr.Menu(), "|"); !strings.Contains(menu, "Insert row below") {
		t.Fatalf("table context menu %v", menu)
	}
	if err := tr.ChooseMenuItem("Insert row below"); err != nil {
		t.Fatal(err)
	}
	want := "| a | b |\n| --- | --- |\n| 1 | 2 |\n|  |  |\n\nend\n"
	if got := a.Document().Buffer().String(); got != want {
		t.Fatalf("menu action was not immediate:\ngot  %q\nwant %q", got, want)
	}
	tr.Frame()
}

// With reduced motion the modal's scale pose lands at its final size while
// its fade still runs, as MyGo defines.
func TestMotionModalReducedMotionSkipsScale(t *testing.T) {
	const src = "```mermaid\ngraph TD\nA-->B\n```\n\ntail\n"
	a, tr := newDiagramApp(t, src, &fakeDiagramEngine{})
	settle(a, tr)
	if err := tr.Click("Open Mermaid diagram full screen"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	tr.Advance(time.Millisecond)
	mid, ok := tr.AccessByRole(ui.RoleDialog, "Mermaid diagram full screen")
	if !ok {
		t.Fatal("modal missing while entering")
	}
	tr.Advance(time.Second)
	full, ok := tr.AccessByRole(ui.RoleDialog, "Mermaid diagram full screen")
	if !ok {
		t.Fatal("modal missing after settling")
	}
	if !(mid.Bounds.W < full.Bounds.W) {
		t.Fatalf("modal scale was already final at mid-frame: mid %+v full %+v", mid.Bounds, full.Bounds)
	}

	a2, tr2 := newDiagramApp(t, src, &fakeDiagramEngine{})
	settle(a2, tr2)
	tr2.SetReduceMotion(true)
	tr2.Frame()
	if err := tr2.Click("Open Mermaid diagram full screen"); err != nil {
		t.Fatal(err)
	}
	tr2.Frame()
	got, ok := tr2.AccessByRole(ui.RoleDialog, "Mermaid diagram full screen")
	if !ok {
		t.Fatal("reduced-motion modal missing after the opening frame")
	}
	if got.Bounds != full.Bounds {
		t.Fatalf("reduced motion did not land the modal scale at once: %+v, want %+v", got.Bounds, full.Bounds)
	}
	tr2.Advance(time.Second)
}
