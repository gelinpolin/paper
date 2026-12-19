package shell

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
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

// refreshSignals observes the refresh Mount installed: first is closed when
// the callback is first called, and calls counts every call. A channel alone
// cannot count, because a duplicate post would overwrite a buffered signal and
// look like one.
type refreshSignals struct {
	first <-chan struct{}
	calls *atomic.Int64
}

// signalledPost wraps the refresh Mount installed with a signal and a counter.
// It calls the real callback through: tests exercise the window's own wiring,
// not a copy of it.
func signalledPost(t *testing.T, a *App) refreshSignals {
	t.Helper()
	a.images.mu.Lock()
	real := a.images.post
	a.images.mu.Unlock()
	if real == nil {
		t.Fatal("Mount installed no refresh post")
	}
	first := make(chan struct{})
	var once sync.Once
	calls := new(atomic.Int64)
	a.images.setPost(func() {
		calls.Add(1)
		real()
		once.Do(func() { close(first) })
	})
	return refreshSignals{first: first, calls: calls}
}

// refreshPending reports whether a posted refresh is waiting, read under the
// loader's lock so the check races nothing.
func refreshPending(a *App) bool {
	a.images.mu.Lock()
	defer a.images.mu.Unlock()
	return a.images.posting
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
	posted := signalledPost(t, a)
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
	case <-posted.first:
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
	posted := signalledPost(t, a)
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
	case <-posted.first:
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
	posted := signalledPost(t, a)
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
	case <-posted.first:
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

// Several decodes that finish before the posted refresh runs share one post
// through the callback Mount itself installed, and that refresh reads the
// source as it is now: one frame after the batch shows every picture on its
// current line.
func TestImageDecodeCoalescesOneRefresh(t *testing.T) {
	dir := t.TempDir()
	for _, img := range []struct {
		name string
		w, h int
	}{{"a.png", 40, 20}, {"b.png", 80, 40}, {"c.png", 120, 60}} {
		if err := os.WriteFile(filepath.Join(dir, img.name), testPNG(t, img.w, img.h), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	const src = "intro\n\n![a](a.png)\n\n![b](b.png)\n\n![c](c.png)\n"
	a := New(document.New(filepath.Join(dir, "note.md"), src))

	// Hold every decode until the test has armed the post signal, so the
	// batch lands after Mount rather than during the first frame.
	gate := newDecodeGate()
	var mu sync.Mutex
	decoded := 0
	allDecoded := make(chan struct{})
	a.images.decode = func(data []byte) (*ui.Bitmap, error) {
		select {
		case gate.started <- struct{}{}:
		default:
		}
		<-gate.release
		bitmap, err := ui.DecodeBitmap(data)
		mu.Lock()
		decoded++
		if decoded == 3 {
			close(allDecoded)
		}
		mu.Unlock()
		return bitmap, err
	}
	t.Cleanup(gate.open)
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	posted := signalledPost(t, a)

	select {
	case <-gate.started:
	case <-time.After(5 * time.Second):
		t.Fatal("the first decode never started")
	}
	gate.open()
	select {
	case <-allDecoded:
	case <-time.After(5 * time.Second):
		t.Fatal("the three decodes never finished")
	}
	a.WaitImages()

	select {
	case <-posted.first:
	case <-time.After(5 * time.Second):
		t.Fatal("the finished decodes never posted a refresh")
	}
	// Every decode has landed and the refresh is still pending. One call is
	// the coalescing proof: remove the loader's posting guard and each decode
	// calls the callback, so this reads 3 and the test fails.
	if got := posted.calls.Load(); got != 1 {
		t.Fatalf("the batch posted %d refreshes, want 1 (one per decode when the coalescing guard is missing)", got)
	}
	if !refreshPending(a) {
		t.Fatal("no refresh is pending after the decodes")
	}

	// The pending refresh must read the source as it is now, not the
	// projection the decodes started from.
	a.doc.Replace(0, 0, "new\n")
	latest := a.doc.Src()
	a.State().Select(len(latest), len(latest))
	tr.Frame()

	// One frame ran the real posted callback: each picture is on its current
	// line at its decoded size.
	for _, want := range []struct {
		line   int
		height float32
	}{{3, 20 + 2*imagePadY}, {5, 40 + 2*imagePadY}, {7, 60 + 2*imagePadY}} {
		if block := imageBlockFor(t, a, want.line); block.Height != want.height {
			t.Fatalf("line %d block height %v, want %v", want.line, block.Height, want.height)
		}
	}
	if got := a.doc.Src(); got != latest {
		t.Fatalf("the refresh changed the source to %q", got)
	}
}

// A local image's stat runs on the worker, never on the UI thread: Apply
// returns while the worker is held in stat, and the picture appears once it
// resumes.
func TestImageStatRunsOffTheUICallPath(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "pic.png"), testPNG(t, 80, 40), 0o644); err != nil {
		t.Fatal(err)
	}
	const src = "text\n\n![a](pic.png)\n"
	a := New(document.New(filepath.Join(dir, "note.md"), src))
	started := make(chan struct{}, 1)
	release := make(chan struct{})
	var once sync.Once
	unblock := func() {
		once.Do(func() { close(release) })
	}
	t.Cleanup(unblock)
	a.images.stat = func(path string) fileStamp {
		select {
		case started <- struct{}{}:
		default:
		}
		<-release
		return statFile(path)
	}
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	uiDone := make(chan struct{})
	go func() {
		a.State().Select(len(src), len(src))
		a.Apply()
		close(uiDone)
	}()
	select {
	case <-uiDone:
	case <-time.After(5 * time.Second):
		unblock()
		<-uiDone
		t.Fatal("Apply blocked on a file stat on the UI thread")
	}
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("the worker never stat-ed the image")
	}
	if block := imageBlockFor(t, a, 2); block.Height != imagePlaceholderHeight {
		t.Fatalf("block height %v while stat is held, want placeholder %d", block.Height, imagePlaceholderHeight)
	}
	unblock()
	a.WaitImages()
	tr.Frame()
	loaded := imageBlockFor(t, a, 2)
	if want := float32(40 + 2*imagePadY); loaded.Height != want {
		t.Fatalf("loaded block height %v, want %v", loaded.Height, want)
	}
}
