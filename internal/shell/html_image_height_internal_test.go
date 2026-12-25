package shell

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/document"
)

// The HTML block's measured height accounts for the picture's dimensions and
// updates after the asynchronous decode lands. A decode gate keeps the first
// Apply deterministically on the placeholder even when the worker starts
// early, avoiding a scheduling race in the external test.
func TestHTMLBlockImageHeightUpdatesAfterLoad(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "pic.png"), testPNG(t, 80, 40), 0o644); err != nil {
		t.Fatal(err)
	}
	const src = "<div><img src=\"pic.png\" width=\"120\" alt=\"load\"></div>\n"
	a := New(document.New(filepath.Join(dir, "note.md"), src))
	gate := make(chan struct{})
	var once sync.Once
	open := func() { once.Do(func() { close(gate) }) }
	t.Cleanup(open)
	started := make(chan struct{}, 1)
	a.images.decode = func(data []byte) (*ui.Bitmap, error) {
		select {
		case started <- struct{}{}:
		default:
		}
		<-gate
		return ui.DecodeBitmap(data)
	}
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	a.State().Select(len(src), len(src))
	a.Apply()
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("image decode never started")
	}
	blocks := a.State().Blocks()
	if len(blocks) != 1 {
		t.Fatalf("blocks after first Apply = %+v", blocks)
	}
	before := blocks[0].Height
	if before != 96 {
		t.Fatalf("initial HTML image placeholder height %v, want 96", before)
	}
	open()
	a.WaitImages()
	tr.Frame()
	tr.Frame()
	after := a.State().Blocks()
	if len(after) != 1 {
		t.Fatalf("blocks after load = %+v", after)
	}
	if after[0].Height != 60 {
		t.Fatalf("HTML block height after load %v, want 60 (120x60 image)", after[0].Height)
	}
	if after[0].Height >= before {
		t.Fatalf("height did not update after async load: before %v after %v", before, after[0].Height)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("async load changed source to %q", got)
	}
}
