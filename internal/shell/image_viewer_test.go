package shell_test

import (
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// The viewer opens from an explicit overlay button (the picture itself still
// reveals source), exposes named zoom/Fit/Close controls and a focused image
// viewport, and all view gestures leave source, selection and undo untouched.
func TestImageViewerControlsAndInvariants(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "pic.png", 80, 40, color.RGBA{R: 220, G: 40, B: 40, A: 255})
	const src = "before\n\n![图](pic.png)\n\nTAIL\n"
	a, tr := imageApp(t, filepath.Join(dir, "note.md"), src)
	tail := strings.Index(src, "TAIL")
	a.Document().Replace(tail, tail+4, "TAIZ")
	edited := strings.Replace(src, "TAIL", "TAIZ", 1)
	a.State().Select(2, 5)
	a.Apply()
	tr.Frame()
	tr.Frame()
	beforeRaw := string(a.Document().Bytes())
	beforeVersion := a.Document().Version()
	beforeSel := a.State().Selection()
	if beforeRaw != edited {
		t.Fatalf("fixture edit = %q, want %q", beforeRaw, edited)
	}
	if !a.Document().Buffer().CanUndo() {
		t.Fatal("fixture edit left no undo history")
	}
	if _, ok := tr.AccessByRole(ui.RoleButton, "Open image viewer: 图"); !ok {
		t.Fatalf("block image viewer button missing from accessibility: %v", tr.Texts())
	}
	if err := tr.Click("Open image viewer: 图"); err != nil {
		t.Fatalf("open viewer: %v", err)
	}
	tr.Frame()
	tr.Frame()
	if _, ok := tr.AccessByRole(ui.RoleDialog, "Image viewer"); !ok {
		t.Fatalf("image viewer dialog missing: %v", tr.Texts())
	}
	if _, ok := tr.AccessByRole(ui.RoleImage, "图"); !ok {
		t.Fatalf("viewer picture role/name missing: %v", tr.Texts())
	}
	for _, name := range []string{"Zoom out image", "Zoom in image", "Reset image zoom to fit", "Close image viewer"} {
		if _, ok := tr.AccessByRole(ui.RoleButton, name); !ok {
			t.Fatalf("viewer button %q missing: %v", name, tr.Texts())
		}
	}
	if !tr.Focused("图") {
		t.Fatalf("opening the viewer did not focus the picture viewport: %v", tr.Texts())
	}
	if got := string(a.Document().Bytes()); got != beforeRaw {
		t.Fatalf("opening viewer changed source to %q", got)
	}
	if got := a.Document().Version(); got != beforeVersion {
		t.Fatalf("opening viewer changed version to %d, want %d", got, beforeVersion)
	}
	if got := a.State().Selection(); got != beforeSel {
		t.Fatalf("opening viewer moved selection to %+v, want %+v", got, beforeSel)
	}

	if err := tr.Click("Zoom in image"); err != nil {
		t.Fatalf("zoom in: %v", err)
	}
	tr.Frame()
	if !tr.HasText("125%") {
		t.Fatalf("zoom in did not reach 125%%: %v", tr.Texts())
	}
	if err := tr.Click("Reset image zoom to fit"); err != nil {
		t.Fatalf("fit: %v", err)
	}
	tr.Frame()
	if !tr.HasText("100%") {
		t.Fatalf("Fit did not reset zoom: %v", tr.Texts())
	}
	info, ok := tr.AccessByRole(ui.RoleImage, "图")
	if !ok || info.Bounds.W <= 0 || info.Bounds.H <= 0 {
		t.Fatalf("viewer picture has no bounds: %+v", info)
	}
	center := ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2}
	// Keyboard zoom/pan and wheel/pinch/drag gestures all operate on derived
	// view state. Focus the viewport first in case a button held it.
	tr.ClickAt(center)
	tr.Frame()
	tr.Key(0, ui.KeyEqual)
	tr.Frame()
	if !tr.HasText("125%") {
		t.Fatalf("keyboard + did not zoom: %v", tr.Texts())
	}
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
	if !tr.HasText("100%") {
		t.Fatalf("keyboard 0 did not reset zoom: %v", tr.Texts())
	}
	// Double-click toggles fit/2x around the pointer.
	tr.ClickCount(center, 2)
	tr.Frame()
	if !tr.HasText("200%") {
		t.Fatalf("double-click did not zoom to 200%%: %v", tr.Texts())
	}
	tr.ClickCount(center, 2)
	tr.Frame()
	if !tr.HasText("100%") {
		t.Fatalf("second double-click did not return to fit: %v", tr.Texts())
	}
	out, err := os.ReadFile(filepath.Join(dir, "note.md"))
	if err == nil && string(out) != edited {
		t.Fatalf("viewer wrote the file: %q", out)
	}
	// Escape closes and returns focus to the editor.
	tr.Key(0, ui.KeyEscape)
	tr.Frame()
	tr.Frame()
	if _, ok := tr.AccessByRole(ui.RoleDialog, "Image viewer"); ok {
		t.Fatal("Escape left the image viewer open")
	}
	if !a.State().Focused() {
		t.Fatal("closing the viewer did not restore the main editor focus")
	}
	if blocks := a.State().Blocks(); len(blocks) != 1 || blocks[0].Label != "图" {
		t.Fatalf("closing the viewer changed the block image: %+v", blocks)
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
	if !a.Document().Buffer().CanUndo() {
		t.Fatal("viewer operations consumed the prior undo history")
	}
	// One undo returns to the source before the fixture edit, proving viewer
	// operations added no undo entry.
	a.State().Run(editor.Undo)
	a.Apply()
	tr.Frame()
	if got := string(a.Document().Bytes()); got != src {
		t.Fatalf("first undo after viewer operations = %q, want %q", got, src)
	}
	if a.Document().Buffer().CanUndo() {
		t.Fatal("viewer operations created an undo entry")
	}
}

// View ops create no undo entry when there was no prior edit; Close and
// backdrop clicks both dismiss the viewer and restore editor focus.
func TestImageViewerCloseButtonBackdropAndNoUndo(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "pic.png", 60, 30, color.RGBA{R: 220, G: 40, B: 40, A: 255})
	const src = "x\n\n![图](pic.png)\n"
	a, tr := imageApp(t, filepath.Join(dir, "note.md"), src)
	mainSel := a.State().Selection()
	if err := tr.Click("Open image viewer: 图"); err != nil {
		t.Fatalf("open: %v", err)
	}
	tr.Frame()
	if err := tr.Click("Zoom in image"); err != nil {
		t.Fatalf("zoom in: %v", err)
	}
	tr.Frame()
	if err := tr.Click("Close image viewer"); err != nil {
		t.Fatalf("close: %v", err)
	}
	tr.Frame()
	tr.Frame()
	if _, ok := tr.AccessByRole(ui.RoleDialog, "Image viewer"); ok {
		t.Fatal("Close button left the viewer open")
	}
	if !a.State().Focused() {
		t.Fatal("Close did not restore editor focus")
	}
	if a.Document().Buffer().CanUndo() {
		t.Fatal("open/zoom/close created an undo entry")
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("viewer changed source to %q", got)
	}
	if got := a.State().Selection(); got != mainSel {
		t.Fatalf("viewer moved selection to %+v, want %+v", got, mainSel)
	}
	// Backdrop click closes as DialogBase specifies.
	if err := tr.Click("Open image viewer: 图"); err != nil {
		t.Fatalf("reopen: %v", err)
	}
	tr.Frame()
	tr.Frame()
	tr.ClickAt(ui.Point{X: 4, Y: 4})
	tr.Frame()
	tr.Frame()
	if _, ok := tr.AccessByRole(ui.RoleDialog, "Image viewer"); ok {
		t.Fatal("backdrop click left the viewer open")
	}
	if !a.State().Focused() {
		t.Fatal("backdrop close did not restore editor focus")
	}
	if a.Document().Buffer().CanUndo() {
		t.Fatal("viewer interactions created an undo entry")
	}
}

// A viewer works for SVG block images too and never touches source.
func TestImageViewerSVGBlock(t *testing.T) {
	dir := t.TempDir()
	writeImageBytes(t, dir, "icon.svg", []byte(svgRect(120, 60, "#ff0000")))
	const src = "前\r\n\r\n![矢量图](icon.svg)\r\n"
	a, tr := imageApp(t, filepath.Join(dir, "note.md"), src)
	before := string(a.Document().Bytes())
	if err := tr.Click("Open image viewer: 矢量图"); err != nil {
		t.Fatalf("open SVG viewer: %v", err)
	}
	tr.Frame()
	if _, ok := tr.AccessByRole(ui.RoleDialog, "Image viewer"); !ok {
		t.Fatalf("SVG viewer dialog missing: %v", tr.Texts())
	}
	if err := tr.Click("Zoom in image"); err != nil {
		t.Fatalf("zoom: %v", err)
	}
	tr.Frame()
	tr.Key(0, ui.KeyEscape)
	tr.Frame()
	tr.Frame()
	if _, ok := tr.AccessByRole(ui.RoleDialog, "Image viewer"); ok {
		t.Fatal("Escape left the SVG viewer open")
	}
	if got := string(a.Document().Bytes()); got != before {
		t.Fatalf("SVG viewer changed source bytes to %q, want %q", got, before)
	}
}
