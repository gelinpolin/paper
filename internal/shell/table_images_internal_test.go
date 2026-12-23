package shell

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/document"
)

func tableImageCellBox(t *testing.T, tr *ui.Tester, label string) ui.Rect {
	t.Helper()
	info, ok := tr.AccessByRole(ui.RoleCell, label)
	if !ok {
		t.Fatalf("missing image cell %q among %v", label, tr.Texts())
	}
	return info.Bounds
}

func tableImageRect(t *testing.T, a *App, needle string) ui.Rect {
	t.Helper()
	off := strings.Index(a.Document().Buffer().String(), needle)
	if off < 0 {
		t.Fatalf("missing %q", needle)
	}
	r, ok := a.State().Rect(off)
	if !ok {
		t.Fatalf("no rect for %q", needle)
	}
	return ui.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}

// While a cell image decode is blocked the row shows its compact placeholder;
// when the bitmap lands the row, the table block and lines below grow, with
// the source byte-identical.
func TestTableImageRowGrowsWhenDecodeLands(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "tall.png"), testPNG(t, 100, 80), 0o644); err != nil {
		t.Fatal(err)
	}
	const src = "| pic | note |\n| --- | --- |\n| ![tall](tall.png) | x |\n\nend\n"
	a := New(document.New(filepath.Join(dir, "note.md"), src))
	started := make(chan struct{}, 1)
	release := make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	t.Cleanup(unblock)
	a.images.decode = func(data []byte) (*ui.Bitmap, error) {
		select {
		case started <- struct{}{}:
		default:
		}
		<-release
		return ui.DecodeBitmap(data)
	}
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	a.State().Select(len(src), len(src))
	a.Apply()
	for i := 0; i < 3; i++ {
		a.Apply()
		tr.Frame()
	}
	a.Apply()
	tr.Frame()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("cell image decode did not start")
	}
	before := tableImageCellBox(t, tr, "tall")
	beforeEnd := tableImageRect(t, a, "end")
	if tr.HasText("![tall]") {
		t.Fatalf("loading cell shows raw source: %v", tr.Texts())
	}
	if before.H >= 60 {
		t.Fatalf("placeholder row height %v already as tall as the image", before.H)
	}
	unblock()
	a.WaitImages()
	for i := 0; i < 4; i++ {
		a.Apply()
		tr.Frame()
	}
	a.Apply()
	tr.Frame()
	after := tableImageCellBox(t, tr, "tall")
	afterEnd := tableImageRect(t, a, "end")
	if after.H <= before.H+40 {
		t.Fatalf("image row height %v did not grow from placeholder %v", after.H, before.H)
	}
	if afterEnd.Y <= beforeEnd.Y+30 {
		t.Fatalf("paragraph below did not move for the loaded image: %v -> %v", beforeEnd.Y, afterEnd.Y)
	}
	if afterEnd.Y+4 < after.Y+after.H {
		t.Fatalf("paragraph at %+v overlaps the image row bottom %v", afterEnd, after.Y+after.H)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("async image load changed source: %q", got)
	}
}
