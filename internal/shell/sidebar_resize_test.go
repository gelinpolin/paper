package shell_test

import (
	"math"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/shell"
)

// The divider handle on the sidebar's right edge resizes with the mouse,
// clamps to its range, resets on double click, browses with the keyboard,
// follows the width after hide/show and reports one preference change per
// completed gesture (never one per pointer move). It never edits the source.
func TestSidebarResizeHandleDragsClampsResetsAndRemembersWidth(t *testing.T) {
	base := filepath.Join(t.TempDir(), "ws")
	writeWorkspaceFile(t, filepath.Join(base, "note.md"), "note")
	const src = "# One\n\n## Two\n\nbody\n"
	a := shell.New(document.New(filepath.Join(base, "note.md"), src))
	a.SetWorkspaceHost(&fakeWorkspaceHost{})
	a.SetPreferences(shell.Preferences{
		Workspace: base, SidebarVisible: true, SidebarTab: shell.SidebarTabOutline, Zoom: 1,
	})
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.SetDark(false)
	tr.Frame()
	a.Apply()
	tr.Frame()
	settleMotion(tr)
	tr.Frame()

	var changes []shell.Preferences
	a.OnPreferencesChanged(func(p shell.Preferences) { changes = append(changes, p) })

	tree, ok := tr.AccessByRole(ui.RoleTree, "Outline")
	if !ok || tree.Bounds.W != 220 {
		t.Fatalf("initial outline = %+v found=%v, want width 220", tree.Bounds, ok)
	}
	field, ok := tr.AccessByRole(ui.RoleTextField, "Code editor")
	if !ok || field.Bounds.X != 220 {
		t.Fatalf("editor = %+v found=%v, want x 220", field.Bounds, ok)
	}
	splitter, ok := tr.AccessByRole(ui.RoleSplitter, "Resize sidebar")
	if !ok {
		t.Fatalf("sidebar resize splitter missing: %v", tr.AccessAll())
	}
	if splitter.Min != 140 || splitter.Max != 480 || splitter.Now != 220 || splitter.Step != 10 {
		t.Fatalf("splitter range = min %.0f max %.0f now %.0f step %.0f, want 140/480/220/10",
			splitter.Min, splitter.Max, splitter.Now, splitter.Step)
	}
	if splitter.Bounds.W != 6 || splitter.Bounds.Center().X != 220 {
		t.Fatalf("splitter bounds = %+v, want 6 DIP centered on the 220 boundary", splitter.Bounds)
	}

	rawBefore := string(a.Document().Bytes())
	versionBefore := a.Document().Version()
	selBefore := a.State().Selection()

	// Drag right 80 DIPs across two moves: width and editor edge follow live,
	// while the preference is reported once on release (not per pointer move).
	from := splitter.Bounds.Center()
	tr.PressButton(from, 0, 1)
	tr.MoveTo(ui.Point{X: from.X + 30, Y: from.Y})
	if got := a.SidebarWidth(); got != 250 {
		t.Fatalf("SidebarWidth during drag = %.0f, want live 250", got)
	}
	tr.MoveTo(ui.Point{X: from.X + 80, Y: from.Y})
	if got := a.SidebarWidth(); got != 300 {
		t.Fatalf("SidebarWidth at drag end = %.0f, want live 300", got)
	}
	if len(changes) != 0 {
		t.Fatalf("drag reported %d preference changes before release, want 0", len(changes))
	}
	tr.ReleaseButton(ui.Point{X: from.X + 80, Y: from.Y}, 0)
	tr.Frame()
	tr.Frame()
	if got := a.SidebarWidth(); got != 300 {
		t.Fatalf("SidebarWidth after drag = %.0f, want 300", got)
	}
	if got := a.Preferences().SidebarWidth; got != 300 {
		t.Fatalf("Preferences().SidebarWidth = %.0f, want 300", got)
	}
	if tree, ok = tr.AccessByRole(ui.RoleTree, "Outline"); !ok || tree.Bounds.W != 300 {
		t.Fatalf("outline after drag = %+v found=%v, want width 300", tree.Bounds, ok)
	}
	if field, ok = tr.AccessByRole(ui.RoleTextField, "Code editor"); !ok || field.Bounds.X != 300 {
		t.Fatalf("editor after drag = %+v found=%v, want x 300", field.Bounds, ok)
	}
	if len(changes) != 1 || changes[0].SidebarWidth != 300 {
		t.Fatalf("drag preference changes = %+v, want exactly one with width 300", changes)
	}
	if string(a.Document().Bytes()) != rawBefore || a.Document().Version() != versionBefore || a.State().Selection() != selBefore {
		t.Fatal("sidebar resize changed document source, version or selection")
	}

	// The handle slides with the divider; drag far right clamps to max.
	splitter, ok = tr.AccessByRole(ui.RoleSplitter, "Resize sidebar")
	if !ok {
		t.Fatal("splitter missing after drag")
	}
	if c := splitter.Bounds.Center().X; c != 300 {
		t.Fatalf("splitter center x = %.1f, want 300", c)
	}
	tr.Advance(500 * time.Millisecond)
	from = splitter.Bounds.Center()
	tr.Drag(from, ui.Point{X: 890, Y: from.Y})
	tr.Frame()
	if got := a.SidebarWidth(); got != 480 {
		t.Fatalf("SidebarWidth after far-right drag = %.0f, want clamp 480", got)
	}
	// Drag far left to window x=0 clamps to min 140 DIP: zero is a drag
	// result, not the "unset default 220" preference sentinel.
	tr.Advance(500 * time.Millisecond)
	splitter, _ = tr.AccessByRole(ui.RoleSplitter, "Resize sidebar")
	from = splitter.Bounds.Center()
	tr.Drag(from, ui.Point{X: 0, Y: from.Y})
	tr.Frame()
	if got := a.SidebarWidth(); got != 140 {
		t.Fatalf("SidebarWidth after drag to x=0 = %.0f, want clamp 140", got)
	}
	if len(changes) != 3 {
		t.Fatalf("preference changes after three drags = %d, want 3", len(changes))
	}
	// Already at minimum, dragging to the left edge stays at minimum and does
	// not report another change.
	tr.Advance(500 * time.Millisecond)
	splitter, _ = tr.AccessByRole(ui.RoleSplitter, "Resize sidebar")
	from = splitter.Bounds.Center()
	tr.Drag(from, ui.Point{X: 0, Y: from.Y})
	tr.Frame()
	if got := a.SidebarWidth(); got != 140 {
		t.Fatalf("minimum sidebar after drag to x=0 = %.0f, want 140", got)
	}
	if len(changes) != 3 {
		t.Fatalf("no-op min drag reported a change: %+v", changes)
	}
	tr.Advance(500 * time.Millisecond)

	// A real two-press double click resets to the default 220 DIP.
	splitter, _ = tr.AccessByRole(ui.RoleSplitter, "Resize sidebar")
	p := splitter.Bounds.Center()
	tr.PressButton(p, 0, 1)
	tr.ReleaseButton(p, 0)
	tr.PressButton(p, 0, 2)
	tr.ReleaseButton(p, 0)
	tr.Frame()
	tr.Frame()
	if got := a.SidebarWidth(); got != 220 {
		t.Fatalf("SidebarWidth after double-click = %.0f, want reset 220", got)
	}
	if len(changes) != 4 || changes[3].SidebarWidth != 220 {
		t.Fatalf("double-click changes = %+v, want reset report at 220", changes)
	}

	// Losing the window focus mid-drag cancels the gesture and restores the
	// width that was stored at press, with no preference report.
	tr.Advance(500 * time.Millisecond)
	splitter, _ = tr.AccessByRole(ui.RoleSplitter, "Resize sidebar")
	p = splitter.Bounds.Center()
	tr.PressButton(p, 0, 1)
	tr.MoveTo(ui.Point{X: p.X + 50, Y: p.Y})
	if got := a.SidebarWidth(); got != 270 {
		t.Fatalf("SidebarWidth before cancel = %.0f, want live 270", got)
	}
	tr.SetFocused(false)
	tr.Frame()
	if got := a.SidebarWidth(); got != 220 {
		t.Fatalf("SidebarWidth after pointer cancel = %.0f, want restored 220", got)
	}
	if len(changes) != 4 {
		t.Fatalf("pointer cancel reported a preference change: %+v", changes)
	}
	tr.SetFocused(true)
	tr.Frame()
	tr.Advance(500 * time.Millisecond)

	// A single press focuses the handle; arrows move by 10 and Home/End bound.
	splitter, _ = tr.AccessByRole(ui.RoleSplitter, "Resize sidebar")
	tr.ClickAt(splitter.Bounds.Center())
	tr.Frame()
	if !tr.Focused("Resize sidebar") {
		t.Fatalf("splitter did not take focus: %v", tr.AccessAll())
	}
	tr.Key(0, ui.KeyRight)
	tr.Frame()
	if got := a.SidebarWidth(); got != 230 {
		t.Fatalf("Right = %.0f, want 230", got)
	}
	tr.Key(0, ui.KeyLeft)
	tr.Frame()
	if got := a.SidebarWidth(); got != 220 {
		t.Fatalf("Left = %.0f, want 220", got)
	}
	tr.Key(0, ui.KeyHome)
	tr.Frame()
	if got := a.SidebarWidth(); got != 140 {
		t.Fatalf("Home = %.0f, want 140", got)
	}
	tr.Key(0, ui.KeyEnd)
	tr.Frame()
	if got := a.SidebarWidth(); got != 480 {
		t.Fatalf("End = %.0f, want 480", got)
	}

	// A window narrower than the stored width keeps at least 160 DIPs for the
	// editor and keeps the splitter inside the window; the stored width is not
	// rewritten, so widening restores 480.
	tr.Resize(400, 600)
	tr.Frame()
	tr.Frame()
	if tree, ok = tr.AccessByRole(ui.RoleTree, "Outline"); !ok || tree.Bounds.W != 240 {
		t.Fatalf("narrow outline = %+v found=%v, want clamped width 240", tree.Bounds, ok)
	}
	if field, ok = tr.AccessByRole(ui.RoleTextField, "Code editor"); !ok || field.Bounds.X != 240 || field.Bounds.W != 160 {
		t.Fatalf("narrow editor = %+v found=%v, want x 240 width 160", field.Bounds, ok)
	}
	splitter, ok = tr.AccessByRole(ui.RoleSplitter, "Resize sidebar")
	if !ok || splitter.Offscreen || splitter.Bounds.Center().X != 240 {
		t.Fatalf("narrow splitter = %+v offscreen=%v found=%v, want reachable at 240", splitter.Bounds, splitter.Offscreen, ok)
	}
	if got := a.SidebarWidth(); got != 480 {
		t.Fatalf("narrow window rewrote stored width to %.0f, want 480", got)
	}
	tr.Resize(900, 700)
	tr.Frame()
	tr.Frame()
	if tree, ok = tr.AccessByRole(ui.RoleTree, "Outline"); !ok || tree.Bounds.W != 480 {
		t.Fatalf("widened outline = %+v found=%v, want restored 480", tree.Bounds, ok)
	}
	if field, ok = tr.AccessByRole(ui.RoleTextField, "Code editor"); !ok || field.Bounds.X != 480 {
		t.Fatalf("widened editor = %+v found=%v, want x 480", field.Bounds, ok)
	}

	// Hiding the sidebar hides the handle; reopening remembers the width.
	sidebar, ok := tr.AccessByRole(ui.RoleButton, "Sidebar")
	if !ok {
		t.Fatal("status Sidebar switch missing")
	}
	tr.ClickAt(sidebar.Bounds.Center())
	tr.Frame()
	settleMotion(tr)
	if _, ok := tr.AccessByRole(ui.RoleSplitter, "Resize sidebar"); ok {
		t.Fatal("hidden sidebar kept its resize handle")
	}
	if a.SidebarWidth() != 480 {
		t.Fatalf("hiding changed width to %.0f, want 480", a.SidebarWidth())
	}
	sidebar, _ = tr.AccessByRole(ui.RoleButton, "Sidebar")
	tr.ClickAt(sidebar.Bounds.Center())
	tr.Frame()
	settleMotion(tr)
	tr.Frame()
	splitter, ok = tr.AccessByRole(ui.RoleSplitter, "Resize sidebar")
	if !ok || splitter.Bounds.Center().X != 480 {
		t.Fatalf("reopened splitter = %+v found=%v, want center 480", splitter.Bounds, ok)
	}
	if tree, ok = tr.AccessByRole(ui.RoleTree, "Outline"); !ok || tree.Bounds.W != 480 {
		t.Fatalf("reopened outline = %+v found=%v, want width 480", tree.Bounds, ok)
	}

	// Dragging inside a narrow window uses the visible (room-clamped) width as
	// its start and stops at the room limit; widening keeps the new stored width.
	tr.Resize(400, 600)
	tr.Frame()
	tr.Frame()
	splitter, ok = tr.AccessByRole(ui.RoleSplitter, "Resize sidebar")
	if !ok || splitter.Bounds.Center().X != 240 {
		t.Fatalf("narrow splitter before drag = %+v found=%v, want 240", splitter.Bounds, ok)
	}
	from = splitter.Bounds.Center()
	tr.Drag(from, ui.Point{X: 200, Y: from.Y})
	tr.Frame()
	if got := a.SidebarWidth(); got != 200 {
		t.Fatalf("SidebarWidth after narrow drag = %.0f, want 200", got)
	}
	// Even below min sidebar+min editor (300 DIP room), the sidebar keeps its
	// 140 DIP minimum (leaving less editor) so the divider range stays valid
	// and the handle reachable.
	tr.Resize(250, 600)
	tr.Frame()
	tr.Frame()
	if tree, ok = tr.AccessByRole(ui.RoleTree, "Outline"); !ok || tree.Bounds.W != 140 {
		t.Fatalf("250-wide outline = %+v found=%v, want min 140", tree.Bounds, ok)
	}
	splitter, ok = tr.AccessByRole(ui.RoleSplitter, "Resize sidebar")
	if !ok || splitter.Offscreen || splitter.Bounds.Center().X != 140 {
		t.Fatalf("250-wide splitter = %+v offscreen=%v found=%v, want reachable 140", splitter.Bounds, splitter.Offscreen, ok)
	}
	tr.Resize(900, 700)
	tr.Frame()
	tr.Frame()
	if tree, ok = tr.AccessByRole(ui.RoleTree, "Outline"); !ok || tree.Bounds.W != 200 {
		t.Fatalf("widened after narrow drag outline = %+v found=%v, want 200", tree.Bounds, ok)
	}
	if string(a.Document().Bytes()) != rawBefore || a.Document().Version() != versionBefore || a.State().Selection() != selBefore {
		t.Fatal("resize/hide/show changed document source, version or selection")
	}
	if w := tr.OwnedWrites(); len(w) != 0 {
		t.Fatalf("sidebar resize wrote signals in owned binding/effect scopes: %v", w)
	}
}

// SetSidebarWidth/SetPreferences treat zero/non-finite as the default 220 and
// clamp finite negatives/oversized values to 140..480, matching settings.
func TestSidebarWidthNormalizationMatchesSettings(t *testing.T) {
	a := shell.New(document.New("t.md", "body\n"))
	if got := a.SidebarWidth(); got != 220 {
		t.Fatalf("default SidebarWidth = %.0f, want 220", got)
	}
	a.SetSidebarWidth(0)
	if got := a.SidebarWidth(); got != 220 {
		t.Fatalf("SetSidebarWidth(0) = %.0f, want default 220", got)
	}
	a.SetSidebarWidth(-4)
	if got := a.SidebarWidth(); got != 140 {
		t.Fatalf("SetSidebarWidth(-4) = %.0f, want clamp 140", got)
	}
	a.SetSidebarWidth(9999)
	if got := a.SidebarWidth(); got != 480 {
		t.Fatalf("SetSidebarWidth(9999) = %.0f, want clamp 480", got)
	}
	a.SetSidebarWidth(300.6)
	if got := a.SidebarWidth(); got != 301 {
		t.Fatalf("SetSidebarWidth(300.6) = %.0f, want rounded 301", got)
	}
	a.SetSidebarWidth(float32(math.NaN()))
	if got := a.SidebarWidth(); got != 220 {
		t.Fatalf("SetSidebarWidth(NaN) = %.0f, want default 220", got)
	}
	a.SetSidebarWidth(float32(math.Inf(1)))
	if got := a.SidebarWidth(); got != 220 {
		t.Fatalf("SetSidebarWidth(+Inf) = %.0f, want default 220", got)
	}
	a.SetSidebarWidth(float32(math.Inf(-1)))
	if got := a.SidebarWidth(); got != 220 {
		t.Fatalf("SetSidebarWidth(-Inf) = %.0f, want default 220", got)
	}
	a.SetPreferences(shell.Preferences{SidebarWidth: -4})
	if got := a.Preferences().SidebarWidth; got != 140 {
		t.Fatalf("SetPreferences(SidebarWidth=-4) = %.0f, want 140", got)
	}
	a.SetPreferences(shell.Preferences{})
	if got := a.Preferences().SidebarWidth; got != 220 {
		t.Fatalf("SetPreferences(zero width) = %.0f, want default 220", got)
	}
}
