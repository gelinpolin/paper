package shell_test

import (
	"image/color"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

func viewerPictureAndButton(t *testing.T, tr *ui.Tester, alt string) (ui.AccessInfo, ui.AccessInfo) {
	t.Helper()
	btn, ok := tr.AccessByRole(ui.RoleButton, "Open image viewer: "+alt)
	if !ok {
		t.Fatalf("viewer button for %q missing: %v", alt, tr.Texts())
	}
	img, ok := tr.AccessByRole(ui.RoleImage, alt)
	if !ok {
		t.Fatalf("picture role/name %q missing: %v", alt, tr.Texts())
	}
	return img, btn
}

func assertButtonAtPictureCorner(t *testing.T, tr *ui.Tester, alt string) (ui.AccessInfo, ui.AccessInfo) {
	t.Helper()
	img, btn := viewerPictureAndButton(t, tr, alt)
	if !btn.Focusable {
		t.Fatalf("viewer button %q is not focusable/AT-activatable: %+v", alt, btn)
	}
	if img.Bounds.W <= 0 || img.Bounds.H <= 0 || btn.Bounds.W <= 0 || btn.Bounds.H <= 0 {
		t.Fatalf("picture/button bounds missing: img=%+v btn=%+v", img.Bounds, btn.Bounds)
	}
	imgRight := img.Bounds.X + img.Bounds.W
	imgBottom := img.Bounds.Y + img.Bounds.H
	btnRight := btn.Bounds.X + btn.Bounds.W
	btnBottom := btn.Bounds.Y + btn.Bounds.H
	rightGap := imgRight - btnRight
	topGap := btn.Bounds.Y - img.Bounds.Y
	if rightGap < -2 || rightGap > 8 {
		t.Fatalf("viewer button right edge gap = %.1f, want at picture top-right (img %+v btn %+v)", rightGap, img.Bounds, btn.Bounds)
	}
	if topGap < -2 || topGap > 8 {
		t.Fatalf("viewer button top gap = %.1f, want at picture top-right (img %+v btn %+v)", topGap, img.Bounds, btn.Bounds)
	}
	if btn.Bounds.X < img.Bounds.X-2 || btnBottom > imgBottom+2 {
		t.Fatalf("viewer button %+v is outside picture %+v", btn.Bounds, img.Bounds)
	}
	return img, btn
}

// Markdown (center) and standalone raw HTML (left/center/right) block images
// anchor the viewer button at the picture's own top-right corner; the button
// moves with the picture rather than staying at the editor column's far right.
func TestBlockImageViewerButtonTracksPictureCorner(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "pic.png", 160, 100, color.RGBA{220, 40, 40, 255})
	cases := []struct {
		name string
		src  string
		alt  string
	}{
		{"center markdown", "x\n\n![居中](pic.png)\n", "居中"},
		{"left html", "<img src=\"pic.png\" width=\"160\" alt=\"左图\" align=\"left\">\n", "左图"},
		{"center html", "<img src=\"pic.png\" width=\"160\" alt=\"中图\" align=\"center\">\n", "中图"},
		{"right html", "<img src=\"pic.png\" width=\"160\" alt=\"右图\" align=\"right\">\n", "右图"},
	}
	xBy := map[string]float32{}
	btnXBy := map[string]float32{}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, tr := imageApp(t, filepath.Join(dir, tc.name+".md"), tc.src)
			img, btn := assertButtonAtPictureCorner(t, tr, tc.alt)
			xBy[tc.name] = img.Bounds.X
			btnXBy[tc.name] = btn.Bounds.X
			if got := tr.Image().Bounds().Dx(); got != 900 {
				t.Fatalf("frame width %d", got)
			}
			if got := tr.Texts(); len(got) == 0 {
				t.Fatal("empty frame")
			}
		})
	}
	if !(xBy["left html"] < xBy["center html"] && xBy["center html"] < xBy["right html"]) {
		t.Fatalf("image x positions = %v, want left < center < right", xBy)
	}
	if !(btnXBy["left html"] < btnXBy["center html"] && btnXBy["center html"] < btnXBy["right html"]) {
		t.Fatalf("button x positions = %v, want left < center < right (tracks picture)", btnXBy)
	}
	// A left-aligned picture's button stays near the picture, not the far
	// right of the 900-wide editor column.
	if btnXBy["left html"] > 450 {
		t.Fatalf("left-aligned button sits at far right x=%.1f", btnXBy["left html"])
	}
}

// A standalone raw HTML block image also carries the viewer control and opens
// the modal without touching source bytes.
func TestRawHTMLBlockImageViewerButton(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "pic.png", 120, 80, color.RGBA{220, 40, 40, 255})
	const src = "<img src=\"pic.png\" width=\"120\" alt=\"HTML图\">\n"
	a, tr := imageApp(t, filepath.Join(dir, "note.md"), src)
	assertButtonAtPictureCorner(t, tr, "HTML图")
	if err := tr.Click("Open image viewer: HTML图"); err != nil {
		t.Fatalf("open HTML block viewer: %v", err)
	}
	tr.Frame()
	tr.Frame()
	if _, ok := tr.AccessByRole(ui.RoleDialog, "Image viewer"); !ok {
		t.Fatalf("HTML block viewer dialog missing: %v", tr.Texts())
	}
	tr.Key(0, ui.KeyEscape)
	tr.Frame()
	tr.Frame()
	if _, ok := tr.AccessByRole(ui.RoleDialog, "Image viewer"); ok {
		t.Fatal("Escape left HTML block viewer open")
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("HTML block viewer changed source to %q", got)
	}
}

// A right-floated HTML image has the same explicit viewer button anchored at
// the right-side picture's top-right corner; it opens the viewer without
// revealing the float source.
func TestFloatImageViewerButton(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "pic.png", 140, 100, color.RGBA{220, 40, 40, 255})
	const src = "<img src=\"pic.png\" width=\"140\" alt=\"浮动图\" align=\"right\">\n\n" +
		"Paragraph beside the floating picture wraps over enough words to stay left of it.\n\nEnd.\n"
	a, tr := imageApp(t, filepath.Join(dir, "note.md"), src)
	if blocks := a.State().Blocks(); len(blocks) != 1 {
		t.Fatalf("float blocks = %+v, want one", blocks)
	}
	img, _ := assertButtonAtPictureCorner(t, tr, "浮动图")
	if img.Bounds.X < 300 {
		t.Fatalf("float picture is not on the right: %+v", img.Bounds)
	}
	if err := tr.Click("Open image viewer: 浮动图"); err != nil {
		t.Fatalf("open float viewer: %v", err)
	}
	tr.Frame()
	tr.Frame()
	if _, ok := tr.AccessByRole(ui.RoleDialog, "Image viewer"); !ok {
		t.Fatalf("float viewer dialog missing: %v", tr.Texts())
	}
	tr.Key(0, ui.KeyEscape)
	tr.Frame()
	tr.Frame()
	if blocks := a.State().Blocks(); len(blocks) != 1 || blocks[0].Line != 0 {
		t.Fatalf("closing float viewer changed block: %+v", blocks)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("float viewer changed source to %q", got)
	}
}

// A linked block image keeps opening its link when the picture (not the small
// corner button) is pressed; the button opens the viewer without firing the
// link, and closing restores the editor.
func TestLinkedImageViewerButtonAndPictureClick(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "pic.png", 100, 70, color.RGBA{220, 40, 40, 255})
	const src = "[![徽章](pic.png)](local.md)\n"
	a, tr := imageApp(t, filepath.Join(dir, "note.md"), src)
	opened := 0
	a.SetLocalLinkOpener(func(path, fragment string) error {
		opened++
		return nil
	})
	box, ok := pictureBox(tr.Image(), redMatch)
	if !ok {
		t.Fatal("linked picture was not painted")
	}
	tr.ClickAt(ui.Point{X: float32(box.Min.X + box.Dx()/2), Y: float32(box.Min.Y + box.Dy()/2)})
	tr.Frame()
	tr.Frame()
	if opened != 1 {
		t.Fatalf("picture click opened link %d times, want 1", opened)
	}
	if _, ok := tr.AccessByRole(ui.RoleDialog, "Image viewer"); ok {
		t.Fatal("picture click opened the viewer instead of the link")
	}
	if err := tr.Click("Open image viewer: 徽章"); err != nil {
		t.Fatalf("click corner viewer button: %v", err)
	}
	tr.Frame()
	tr.Frame()
	if _, ok := tr.AccessByRole(ui.RoleDialog, "Image viewer"); !ok {
		t.Fatalf("corner button did not open viewer: %v", tr.Texts())
	}
	if opened != 1 {
		t.Fatalf("viewer button also opened link: calls=%d", opened)
	}
	tr.Key(0, ui.KeyEscape)
	tr.Frame()
	tr.Frame()
	if opened != 1 {
		t.Fatalf("closing viewer opened link: calls=%d", opened)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("linked viewer interaction changed source to %q", got)
	}
}
