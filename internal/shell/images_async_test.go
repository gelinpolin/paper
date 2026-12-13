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

// decodeGate holds every decode until open, so a test can change the source
// while a decode is in flight without sleeping or racing the worker.
type decodeGate struct {
	started chan struct{}
	release chan struct{}
	once    sync.Once
}

func newDecodeGate() *decodeGate {
	return &decodeGate{started: make(chan struct{}, 1), release: make(chan struct{})}
}

func (g *decodeGate) decode(data []byte) (*ui.Bitmap, error) {
	select {
	case g.started <- struct{}{}:
	default:
	}
	<-g.release
	return ui.DecodeBitmap(data)
}

func (g *decodeGate) open() { g.once.Do(func() { close(g.release) }) }

// signalledPost replaces the loader's posted refresh with the same work plus a
// signal, so a test waits for the refresh instead of guessing a frame count.
func signalledPost(a *App) <-chan struct{} {
	done := make(chan struct{}, 1)
	a.images.setPost(func() {
		a.ctx.Post(func() {
			a.images.refreshPosted()
			a.refreshImages()
		})
		select {
		case done <- struct{}{}:
		default:
		}
	})
	return done
}

// A decode that lands after the image line moved must refresh the latest
// source, not replay the projection it started from: the picture appears on
// the line the image is on now, and the source never changes.
func TestImageDecodeFollowsMovedLine(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "pic.png"), testPNG(t, 80, 40), 0o644); err != nil {
		t.Fatal(err)
	}
	const src = "intro\n\n![a](pic.png)\n"
	a := New(document.New(filepath.Join(dir, "note.md"), src))
	gate := newDecodeGate()
	a.images.decode = gate.decode
	t.Cleanup(gate.open)
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	posted := signalledPost(a)
	a.State().Select(len(src), len(src))
	a.Apply()

	select {
	case <-gate.started:
	case <-time.After(5 * time.Second):
		t.Fatal("the decode never started")
	}

	// Move the image down one line while its decode is held.
	a.doc.Replace(0, 0, "new\n")
	latest := a.doc.Src()
	if latest != "new\n"+src {
		t.Fatalf("the edit produced %q", latest)
	}
	// An Apply during the decode already draws the placeholder on the new
	// line: the block follows the latest projection, not the decode's.
	a.State().Select(len(latest), len(latest))
	a.Apply()
	if block := imageBlockFor(t, a, 3); block.Height != imagePlaceholderHeight {
		t.Fatalf("loading block height %v, want the placeholder %d", block.Height, imagePlaceholderHeight)
	}

	gate.open()
	a.WaitImages()
	select {
	case <-posted:
	case <-time.After(5 * time.Second):
		t.Fatal("the finished decode never posted its refresh")
	}
	tr.Frame()

	block := imageBlockFor(t, a, 3)
	if want := float32(40 + 2*imagePadY); block.Height != want {
		t.Fatalf("loaded block height %v, want %v", block.Height, want)
	}
	for _, b := range a.State().Blocks() {
		if b.Line == 2 {
			t.Fatalf("a stale image block landed on line 2: %+v", a.State().Blocks())
		}
	}
	if got := a.doc.Src(); got != latest {
		t.Fatalf("the late decode changed the source to %q", got)
	}
}

// A decode that lands after the image line was deleted must not put a block
// back: the cache entry may be ready, but the latest source has no image.
func TestImageDecodeDoesNotResurrectDeletedLine(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "pic.png"), testPNG(t, 80, 40), 0o644); err != nil {
		t.Fatal(err)
	}
	const src = "intro\n\n![a](pic.png)\n\noutro\n"
	a := New(document.New(filepath.Join(dir, "note.md"), src))
	gate := newDecodeGate()
	a.images.decode = gate.decode
	t.Cleanup(gate.open)
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	posted := signalledPost(a)
	a.State().Select(len(src), len(src))
	a.Apply()

	select {
	case <-gate.started:
	case <-time.After(5 * time.Second):
		t.Fatal("the decode never started")
	}

	start := strings.Index(src, "![a]")
	end := start + len("![a](pic.png)\n")
	a.doc.Replace(start, end, "")
	latest := a.doc.Src()
	a.State().Select(len(latest), len(latest))
	a.Apply()
	if blocks := a.State().Blocks(); len(blocks) != 0 {
		t.Fatalf("blocks while loading a deleted image: %+v", blocks)
	}

	gate.open()
	a.WaitImages()
	select {
	case <-posted:
	case <-time.After(5 * time.Second):
		t.Fatal("the finished decode never posted its refresh")
	}
	tr.Frame()

	if blocks := a.State().Blocks(); len(blocks) != 0 {
		t.Fatalf("the late decode put a block back: %+v", blocks)
	}
	if got := a.doc.Src(); got != latest {
		t.Fatalf("the late decode changed the source to %q", got)
	}
}

// Changing the destination while the first decode is held must draw the file
// the latest source names, not the one whose decode just finished.
func TestImageDecodeUsesLatestDestination(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "one.png"), testPNG(t, 40, 20), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "two.png"), testPNG(t, 80, 60), 0o644); err != nil {
		t.Fatal(err)
	}
	const src = "intro\n\n![a](one.png)\n"
	a := New(document.New(filepath.Join(dir, "note.md"), src))
	gate := newDecodeGate()
	a.images.decode = gate.decode
	t.Cleanup(gate.open)
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	posted := signalledPost(a)
	a.State().Select(len(src), len(src))
	a.Apply()

	select {
	case <-gate.started:
	case <-time.After(5 * time.Second):
		t.Fatal("the decode never started")
	}

	a.doc.Replace(strings.Index(src, "one.png"), strings.Index(src, "one.png")+len("one.png"), "two.png")
	latest := a.doc.Src()
	a.State().Select(len(latest), len(latest))
	a.Apply()

	gate.open()
	a.WaitImages()
	select {
	case <-posted:
	case <-time.After(5 * time.Second):
		t.Fatal("the finished decode never posted its refresh")
	}
	tr.Frame()

	block := imageBlockFor(t, a, 2)
	if want := float32(60 + 2*imagePadY); block.Height != want {
		t.Fatalf("block height %v, want the latest file's %v", block.Height, want)
	}
	if got := a.doc.Src(); got != latest {
		t.Fatalf("the late decode changed the source to %q", got)
	}
}
