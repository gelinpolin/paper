package shell_test

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/shell"
)

// The status row puts the single Sidebar switch at the left where the
// filename used to sit, moves the filename to the far right, styles the switch
// as a visible button chip distinct from the plain status texts, and has no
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
	sidebarBg := sample(sidebarBtn.Bounds, 4)
	if sidebarBg == rowBg {
		t.Fatalf("Sidebar button background %v matches the plain status row background %v", sidebarBg, rowBg)
	}

	// Toggling shows the sidebar; the switch paints a distinct checked state.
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
	checkedBg := img.RGBAAt(int(checked.Bounds.X+4), int(checked.Bounds.Y+checked.Bounds.H/2))
	if checkedBg == sidebarBg {
		t.Fatalf("checked Sidebar background %v did not change from unchecked %v", checkedBg, sidebarBg)
	}
	if _, ok := tr.AccessByRole(ui.RoleTree, "Outline"); !ok {
		t.Fatal("showing the sidebar did not default to the Outline tab")
	}

	// Pressing the switch again hides the sidebar and clears the checked look.
	tr.ClickAt(checked.Bounds.Center())
	tr.Frame()
	settleMotion(tr)
	if hidden, _ := tr.AccessByRole(ui.RoleButton, "Sidebar"); hidden.Checked {
		t.Fatal("Sidebar switch stayed checked after hiding the sidebar")
	}
}
