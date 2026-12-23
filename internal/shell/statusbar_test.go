package shell_test

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/shell"
)

// The status row puts the Outline switch at the left where the filename used
// to sit, moves the filename to the far right, and styles the sidebar switches
// as visible button chips distinct from the plain status texts.
func TestStatusBarOutlineFirstFilenameLastAndButtonStyled(t *testing.T) {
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
	outlineBtn, ok := tr.AccessByRole(ui.RoleButton, "Outline")
	if !ok {
		t.Fatal("no Outline status button")
	}
	filesBtn, ok := tr.AccessByRole(ui.RoleButton, "Files")
	if !ok {
		t.Fatal("no Files status button")
	}
	name, ok := tr.Find("outline.md")
	if !ok {
		t.Fatal("no filename in the status row")
	}
	if outlineBtn.Bounds.X > editor.Bounds.X+60 {
		t.Fatalf("Outline button x=%.1f is not at the left of the status row (editor starts %.1f)", outlineBtn.Bounds.X, editor.Bounds.X)
	}
	if outlineBtn.Bounds.X >= name.X {
		t.Fatalf("Outline button x=%.1f should be left of filename x=%.1f", outlineBtn.Bounds.X, name.X)
	}
	if filesBtn.Bounds.X >= name.X {
		t.Fatalf("filename x=%.1f should follow Files button x=%.1f", name.X, filesBtn.Bounds.X)
	}
	if name.X < editor.Bounds.X+editor.Bounds.W*0.5 {
		t.Fatalf("filename x=%.1f is not at the right of the status row (editor %.1f..%.1f)", name.X, editor.Bounds.X, editor.Bounds.X+editor.Bounds.W)
	}

	img := tr.Image()
	sample := func(r ui.Rect, dx float32) color.RGBA {
		return img.RGBAAt(int(r.X+dx), int(r.Y+r.H/2))
	}
	rowBg := sample(editor.Bounds, 2)
	outlineBg := sample(outlineBtn.Bounds, 4)
	if outlineBg == rowBg {
		t.Fatalf("Outline button background %v matches the plain status row background %v", outlineBg, rowBg)
	}
	filesBg := sample(filesBtn.Bounds, 4)
	if filesBg == rowBg {
		t.Fatalf("Files button background %v matches the plain status row background %v", filesBg, rowBg)
	}

	// Checking the switch paints a distinct checked state.
	tr.ClickAt(ui.Point{X: outlineBtn.Bounds.X + outlineBtn.Bounds.W/2, Y: outlineBtn.Bounds.Y + outlineBtn.Bounds.H/2})
	tr.Frame()
	settleMotion(tr)
	checked, ok := tr.AccessByRole(ui.RoleButton, "Outline")
	if !ok {
		t.Fatal("Outline button missing after toggle")
	}
	img = tr.Image()
	checkedBg := img.RGBAAt(int(checked.Bounds.X+4), int(checked.Bounds.Y+checked.Bounds.H/2))
	if checkedBg == outlineBg {
		t.Fatalf("checked Outline background %v did not change from unchecked %v", checkedBg, outlineBg)
	}
}
