package shell_test

import (
	"image/color"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

// SVG text/title content and non-URL attributes may contain strings like
// "url(foo)" or "data:x" without being rejected; the SVG still renders.
func TestSVGAllowsHarmlessTextAndNonURIAttributes(t *testing.T) {
	dir := t.TempDir()
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20" viewBox="0 0 40 20">` +
		`<rect id="data:x" data-note="data:y" aria-label="url(foo) https://example.com" width="40" height="20" fill="#ff0000"/>` +
		`<text x="0" y="12">url(foo)</text><title>@import url(http://example.com)</title></svg>`
	writeImageBytes(t, dir, "safe.svg", []byte(svg))
	const src = "x\n\n![无害文本](safe.svg)\n"
	a, tr := imageApp(t, filepath.Join(dir, "note.md"), src)
	block := imageBlockOf(t, a.State(), 2)
	if block.Height != 20+2*8 {
		t.Fatalf("block height %v, want rendered 20px picture (not alt placeholder)", block.Height)
	}
	red, ok := pictureBox(tr.Image(), redMatch)
	if !ok {
		t.Fatal("safe SVG with url(foo) text and id=data:x was not painted")
	}
	if w, h := red.Dx(), red.Dy(); w < 38 || w > 42 || h < 18 || h > 22 {
		t.Fatalf("safe SVG painted %dx%d, want 40x20", w, h)
	}
	if _, ok := tr.AccessByRole(ui.RoleButton, "Open image viewer: 无害文本"); !ok {
		t.Fatalf("viewer button missing for 40x20 SVG: %v", tr.Texts())
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("rendering changed source to %q", got)
	}
}

// Tiny pictures (<20 DIP on either display side) hide the overlay viewer
// button so center clicks keep revealing source or opening links; the
// threshold is pinned at 20 DIP.
func TestTinyBlockImageHasNoViewerButton(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "tiny.png", 16, 16, color.RGBA{220, 40, 40, 255})
	writePNG(t, dir, "edge.png", 20, 20, color.RGBA{220, 40, 40, 255})

	t.Run("markdown 16x16 center reveals source", func(t *testing.T) {
		const src = "x\n\n![微小](tiny.png)\n"
		a, tr := imageApp(t, filepath.Join(dir, "tiny.md"), src)
		if _, ok := tr.AccessByRole(ui.RoleButton, "Open image viewer: 微小"); ok {
			t.Fatalf("tiny Markdown picture should not show a viewer button: %v", tr.Texts())
		}
		box, ok := pictureBox(tr.Image(), redMatch)
		if !ok {
			t.Fatal("tiny picture was not painted")
		}
		tr.ClickAt(ui.Point{X: float32(box.Min.X + box.Dx()/2), Y: float32(box.Min.Y + box.Dy()/2)})
		tr.Frame()
		tr.Frame()
		if _, ok := tr.AccessByRole(ui.RoleDialog, "Image viewer"); ok {
			t.Fatal("center click on tiny picture opened the viewer")
		}
		if blocks := a.State().Blocks(); len(blocks) != 0 {
			t.Fatalf("center click on tiny picture did not reveal source: %+v", blocks)
		}
		if got := a.State().CursorPos().Line; got != 2 {
			t.Fatalf("tiny picture center click put caret on line %d, want image line 2", got)
		}
		if got := a.Document().Buffer().String(); got != src {
			t.Fatalf("tiny picture click changed source to %q", got)
		}
	})

	t.Run("linked 16x16 center opens link", func(t *testing.T) {
		const src = "[![小图](tiny.png)](local.md)\n"
		a, tr := imageApp(t, filepath.Join(dir, "linked.md"), src)
		if _, ok := tr.AccessByRole(ui.RoleButton, "Open image viewer: 小图"); ok {
			t.Fatalf("tiny linked picture should not show a viewer button: %v", tr.Texts())
		}
		opened := 0
		a.SetLocalLinkOpener(func(path, fragment string) error {
			opened++
			return nil
		})
		box, ok := pictureBox(tr.Image(), redMatch)
		if !ok {
			t.Fatal("tiny linked picture was not painted")
		}
		tr.ClickAt(ui.Point{X: float32(box.Min.X + box.Dx()/2), Y: float32(box.Min.Y + box.Dy()/2)})
		tr.Frame()
		tr.Frame()
		if opened != 1 {
			t.Fatalf("tiny linked picture center click opened link %d times, want 1", opened)
		}
		if _, ok := tr.AccessByRole(ui.RoleDialog, "Image viewer"); ok {
			t.Fatal("tiny linked picture center click opened viewer instead of link")
		}
		if got := a.Document().Buffer().String(); got != src {
			t.Fatalf("tiny linked picture click changed source to %q", got)
		}
	})

	t.Run("20x20 threshold shows button", func(t *testing.T) {
		_, tr := imageApp(t, filepath.Join(dir, "edge.md"), "x\n\n![边界](edge.png)\n")
		if _, ok := tr.AccessByRole(ui.RoleButton, "Open image viewer: 边界"); !ok {
			t.Fatalf("20x20 picture should show a viewer button: %v", tr.Texts())
		}
	})
}

// Keyboard Tab/Enter/Space remain editor input: the overlay button has no
// usable Tab/Enter activation path (only pointer click or AT press opens the
// viewer), and no global shortcut is claimed.
func TestImageViewerButtonHasNoKeyboardFocusActivation(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "pic.png", 80, 60, color.RGBA{220, 40, 40, 255})
	const src = "x\n\n![图](pic.png)\n"

	t.Run("Tab stays in editor", func(t *testing.T) {
		a, tr := imageApp(t, filepath.Join(dir, "tab.md"), src)
		before := a.Document().Buffer().String()
		tr.Key(0, ui.KeyTab)
		tr.Frame()
		tr.Frame()
		if _, ok := tr.AccessByRole(ui.RoleDialog, "Image viewer"); ok {
			t.Fatal("Tab opened the image viewer")
		}
		if got := a.Document().Buffer().String(); got == before {
			t.Fatalf("Tab did not stay editor input (source unchanged %q)", got)
		}
	})

	t.Run("Focus+Enter stays in editor", func(t *testing.T) {
		a, tr := imageApp(t, filepath.Join(dir, "enter.md"), src)
		before := a.Document().Buffer().String()
		if err := tr.Focus("Open image viewer: 图"); err != nil {
			t.Fatalf("Focus could not reach the editor ancestor: %v", err)
		}
		tr.Key(0, ui.KeyEnter)
		tr.Frame()
		tr.Frame()
		if _, ok := tr.AccessByRole(ui.RoleDialog, "Image viewer"); ok {
			t.Fatal("Enter on the focused viewer button opened the viewer; docs claim no keyboard path")
		}
		if got := a.Document().Buffer().String(); got != before+"\n" {
			t.Fatalf("Enter after Focus = %q, want editor newline append %q", got, before+"\n")
		}
	})

	t.Run("Space stays in editor", func(t *testing.T) {
		a, tr := imageApp(t, filepath.Join(dir, "space.md"), src)
		before := a.Document().Buffer().String()
		tr.Key(0, ui.KeySpace)
		tr.Frame()
		tr.Frame()
		if _, ok := tr.AccessByRole(ui.RoleDialog, "Image viewer"); ok {
			t.Fatal("Space opened the image viewer")
		}
		// Space does nothing here (the editor does not insert a literal space
		// for a bare KeySpace event); source stays exact.
		if got := a.Document().Buffer().String(); got != before {
			t.Fatalf("Space changed source to %q, want %q", got, before)
		}
	})

	t.Run("pointer click still opens viewer", func(t *testing.T) {
		_, tr := imageApp(t, filepath.Join(dir, "click.md"), src)
		if err := tr.Click("Open image viewer: 图"); err != nil {
			t.Fatalf("pointer/AT press activation failed: %v", err)
		}
		tr.Frame()
		tr.Frame()
		if _, ok := tr.AccessByRole(ui.RoleDialog, "Image viewer"); !ok {
			t.Fatalf("pointer/AT press did not open viewer: %v", tr.Texts())
		}
	})
}
