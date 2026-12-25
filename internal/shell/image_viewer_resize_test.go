package shell_test

import (
	"image"
	"image/color"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/shell"
)

func assertRedFitsWindow(t *testing.T, tr *ui.Tester, w, h int) image.Rectangle {
	t.Helper()
	box, ok := pictureBox(tr.Image(), redMatch)
	if !ok {
		t.Fatal("red picture was not painted")
	}
	win := image.Rect(0, 0, w, h)
	if !box.In(win) {
		t.Fatalf("picture %v is not fully inside %dx%d window", box, w, h)
	}
	ratio := float64(box.Dx()) / float64(max(box.Dy(), 1))
	if ratio < 1.8 || ratio > 2.2 {
		t.Fatalf("fitted picture %v has ratio %.2f, want about 2:1", box, ratio)
	}
	return box
}

// Resizing the window while the viewer is open re-measures the stage and
// re-fits at zoom 1 without waiting for a gesture or Fit click; shrinking and
// growing both keep the whole picture inside the window.
func TestImageViewerRefitsOnWindowResize(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "pic.png", 200, 100, color.RGBA{220, 40, 40, 255})
	const src = "x\n\n![图](pic.png)\n"
	a, tr := imageApp(t, filepath.Join(dir, "note.md"), src)
	before := string(a.Document().Bytes())
	if err := tr.Click("Open image viewer: 图"); err != nil {
		t.Fatalf("open: %v", err)
	}
	tr.Frame()
	tr.Frame()
	tr.Advance(time.Second)
	tr.Frame()
	box0 := assertRedFitsWindow(t, tr, 900, 700)
	if box0.Dx() <= 210 {
		t.Fatalf("initial viewer fit %v did not use the stage", box0)
	}

	tr.Resize(500, 360)
	tr.Frame()
	tr.Frame()
	tr.Frame()
	box1 := assertRedFitsWindow(t, tr, 500, 360)
	if box1.Dx() >= box0.Dx() {
		t.Fatalf("shrink resize did not re-fit: %v -> %v", box0, box1)
	}
	if _, ok := tr.AccessByRole(ui.RoleDialog, "Image viewer"); !ok {
		t.Fatalf("viewer closed on resize: %v", tr.Texts())
	}
	if got := string(a.Document().Bytes()); got != before {
		t.Fatalf("resize changed source to %q", got)
	}

	tr.Resize(1100, 800)
	tr.Frame()
	tr.Frame()
	tr.Frame()
	box2 := assertRedFitsWindow(t, tr, 1100, 800)
	if box2.Dx() <= box1.Dx() {
		t.Fatalf("grow resize did not re-fit: %v -> %v", box1, box2)
	}
	if got := string(a.Document().Bytes()); got != before {
		t.Fatalf("grow resize changed source to %q", got)
	}
}

// Opening the viewer in a small window and then enlarging the window also
// re-fits the picture to the new stage.
func TestImageViewerSmallOpenRefitsLarger(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "pic.png", 80, 40, color.RGBA{220, 40, 40, 255})
	const src = "x\n\n![图](pic.png)\n"
	a := shell.New(document.New(filepath.Join(dir, "note.md"), src))
	tr := ui.NewTester(a.Mount, 420, 320)
	t.Cleanup(tr.Close)
	tr.Frame()
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	a.WaitImages()
	tr.Frame()
	tr.Frame()
	if err := tr.Click("Open image viewer: 图"); err != nil {
		t.Fatalf("open in small window: %v", err)
	}
	tr.Frame()
	tr.Frame()
	tr.Advance(time.Second)
	tr.Frame()
	box0 := assertRedFitsWindow(t, tr, 420, 320)
	tr.Resize(900, 700)
	tr.Frame()
	tr.Frame()
	tr.Frame()
	box1 := assertRedFitsWindow(t, tr, 900, 700)
	if box1.Dx() <= box0.Dx() {
		t.Fatalf("small-open grow did not re-fit: %v -> %v", box0, box1)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("resize changed source to %q", got)
	}
}

// Zoom is clamped to the documented 0.5–4x range.
func TestImageViewerZoomClamps(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "pic.png", 80, 40, color.RGBA{220, 40, 40, 255})
	_, tr := imageApp(t, filepath.Join(dir, "note.md"), "x\n\n![图](pic.png)\n")
	if err := tr.Click("Open image viewer: 图"); err != nil {
		t.Fatalf("open: %v", err)
	}
	tr.Frame()
	for i := 0; i < 12; i++ {
		if err := tr.Click("Zoom out image"); err != nil {
			t.Fatalf("zoom out %d: %v", i, err)
		}
		tr.Frame()
	}
	if !tr.HasText("50%") {
		t.Fatalf("zoom out did not clamp at 50%%: %v", tr.Texts())
	}
	if strings.Contains(strings.Join(tr.Texts(), " "), "49%") {
		t.Fatalf("zoom went below 50%%: %v", tr.Texts())
	}
	for i := 0; i < 20; i++ {
		if err := tr.Click("Zoom in image"); err != nil {
			t.Fatalf("zoom in %d: %v", i, err)
		}
		tr.Frame()
	}
	if !tr.HasText("400%") {
		t.Fatalf("zoom in did not clamp at 400%%: %v", tr.Texts())
	}
	if err := tr.Click("Reset image zoom to fit"); err != nil {
		t.Fatalf("fit: %v", err)
	}
	tr.Frame()
	if !tr.HasText("100%") {
		t.Fatalf("fit did not restore 100%%: %v", tr.Texts())
	}
}
