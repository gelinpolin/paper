package shell_test

import (
	"image/color"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/shell"
)

// The status row puts the single Sidebar switch at the left as a plain icon
// with no fill or border, moves the filename to the far right, and has no
// separate Files/Outline switches.
func TestStatusBarSidebarFirstFilenameLastAndButtonStyled(t *testing.T) {
	const src = "# Top\n\ntext\n"
	a := shell.New(document.New("outline.md", src))
	tr := ui.NewTester(a.Mount, 900, 700)
	defer tr.Close()
	a.Apply()
	tr.Frame()
	tr.Frame()

	editor, ok := tr.AccessByRole(ui.RoleTextField, "Code editor")
	if !ok {
		t.Fatal("no editor field")
	}
	sidebarBtn, ok := tr.AccessByRole(ui.RoleButton, "Sidebar")
	if !ok {
		t.Fatal("no Sidebar status button")
	}
	for _, label := range []string{"Outline", "Files"} {
		if _, ok := tr.AccessByRole(ui.RoleButton, label); ok {
			t.Fatalf("status bar still has a separate %q switch", label)
		}
	}
	if sidebarBtn.Bounds.W > 34 {
		t.Fatalf("Sidebar switch width = %.1f, want an icon-only control", sidebarBtn.Bounds.W)
	}
	name, ok := tr.Find("outline.md")
	if !ok {
		t.Fatal("no filename in the status row")
	}
	if sidebarBtn.Bounds.X > editor.Bounds.X+60 {
		t.Fatalf("Sidebar button x=%.1f is not at the left of the status row (editor starts %.1f)", sidebarBtn.Bounds.X, editor.Bounds.X)
	}
	if sidebarBtn.Bounds.X >= name.X {
		t.Fatalf("Sidebar button x=%.1f should be left of filename x=%.1f", sidebarBtn.Bounds.X, name.X)
	}
	if name.X < editor.Bounds.X+editor.Bounds.W*0.5 {
		t.Fatalf("filename x=%.1f is not at the right of the status row (editor %.1f..%.1f)", name.X, editor.Bounds.X, editor.Bounds.X+editor.Bounds.W)
	}

	img := tr.Image()
	sample := func(r ui.Rect, dx float32) color.RGBA {
		return img.RGBAAt(int(r.X+dx), int(r.Y+r.H/2))
	}
	rowBg := sample(editor.Bounds, 2)
	// The switch has no filled background or border: its edge pixels match
	// the plain status row.
	for _, dx := range []float32{1, sidebarBtn.Bounds.W - 1} {
		if got := sample(sidebarBtn.Bounds, dx); got != rowBg {
			t.Fatalf("Sidebar switch background at x+%.0f = %v, want plain row background %v", dx, got, rowBg)
		}
	}
	// The icon itself paints some pixels distinct from the row background.
	iconPixels := 0
	for y := int(sidebarBtn.Bounds.Y); y < int(sidebarBtn.Bounds.Y+sidebarBtn.Bounds.H); y++ {
		for x := int(sidebarBtn.Bounds.X); x < int(sidebarBtn.Bounds.X+sidebarBtn.Bounds.W); x++ {
			if img.RGBAAt(x, y) != rowBg {
				iconPixels++
			}
		}
	}
	if iconPixels == 0 {
		t.Fatal("Sidebar switch icon painted nothing")
	}

	// Toggling shows the sidebar; the icon changes to the checked colour
	// without filling the button background.
	tr.ClickAt(sidebarBtn.Bounds.Center())
	tr.Frame()
	settleMotion(tr)
	checked, ok := tr.AccessByRole(ui.RoleButton, "Sidebar")
	if !ok {
		t.Fatal("Sidebar button missing after toggle")
	}
	if !checked.Checked {
		t.Fatal("Sidebar switch is not checked while the sidebar shows")
	}
	img = tr.Image()
	checkedBg := img.RGBAAt(int(checked.Bounds.X+1), int(checked.Bounds.Y+checked.Bounds.H/2))
	if checkedBg != rowBg {
		t.Fatalf("checked Sidebar background %v != plain row background %v", checkedBg, rowBg)
	}
	checkedPixels := 0
	for y := int(checked.Bounds.Y); y < int(checked.Bounds.Y+checked.Bounds.H); y++ {
		for x := int(checked.Bounds.X); x < int(checked.Bounds.X+checked.Bounds.W); x++ {
			if img.RGBAAt(x, y) != rowBg {
				checkedPixels++
			}
		}
	}
	if checkedPixels == 0 {
		t.Fatal("checked Sidebar icon painted nothing")
	}
	if _, ok := tr.AccessByRole(ui.RoleTree, "Outline"); !ok {
		t.Fatal("showing the sidebar did not default to the Outline tab")
	}
	if _, ok := tr.AccessByRole(ui.RoleTabList, "Sidebar"); !ok {
		t.Fatal("sidebar tab list missing after showing")
	}

	// Pressing the switch again hides the sidebar and clears checked.
	tr.ClickAt(checked.Bounds.Center())
	tr.Frame()
	settleMotion(tr)
	if hidden, _ := tr.AccessByRole(ui.RoleButton, "Sidebar"); hidden.Checked {
		t.Fatal("Sidebar switch stayed checked after hiding the sidebar")
	}
}

// A document opened outside the configured workspace keeps a persistent
// notice in the status bar while it is active.
func TestStatusBarShowsOutsideWorkspaceNotice(t *testing.T) {
	base := filepath.Join(t.TempDir(), "ws")
	writeWorkspaceFile(t, filepath.Join(base, "inside.md"), "in")
	outside := filepath.Join(t.TempDir(), "outside.md")
	writeWorkspaceFile(t, outside, "out")

	doc := document.New(outside, "out")
	app := shell.New(doc)
	app.Bind(&fakeHost{state: shell.FileState{Name: "outside.md", Path: outside}})
	app.SetPreferences(shell.Preferences{Workspace: base, SidebarVisible: false, SidebarTab: shell.SidebarTabFiles, Zoom: 1})
	tr := ui.NewTester(app.Mount, 900, 700)
	defer tr.Close()
	app.Apply()
	tr.Frame()
	tr.Frame()
	if !tr.HasText("Not in workspace") {
		t.Fatalf("outside-workspace notice missing: %q", tr.Texts())
	}

	// Switching the active file into the workspace clears the notice.
	app.UpdateFileState(shell.FileState{Name: "inside.md", Path: filepath.Join(base, "inside.md")})
	tr.Frame()
	tr.Frame()
	if tr.HasText("Not in workspace") {
		t.Fatalf("outside-workspace notice stayed for a file inside the workspace: %q", tr.Texts())
	}

	// Switching back outside shows it again.
	app.UpdateFileState(shell.FileState{Name: "outside.md", Path: outside})
	tr.Frame()
	tr.Frame()
	if !tr.HasText("Not in workspace") {
		t.Fatalf("outside-workspace notice missing after returning outside: %q", tr.Texts())
	}
}
