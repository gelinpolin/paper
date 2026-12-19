package shell

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestImageFitToNarrowWidth(t *testing.T) {
	for _, tc := range []struct {
		w, h   int
		maxW   float32
		dw, dh float32
	}{
		{1000, 200, 400, 400, 80},
		{100, 50, 400, 100, 50},
		{2000, 1000, 300, 300, 150},
		{2000, 1000, 0, imageMaxWidth, 320},
		{2000, 1000, 2000, imageMaxWidth, 320},
	} {
		w, h := imageFitTo(tc.w, tc.h, tc.maxW)
		if w != tc.dw || h != tc.dh {
			t.Errorf("imageFitTo(%d,%d,%v) = %vx%v, want %vx%v", tc.w, tc.h, tc.maxW, w, h, tc.dw, tc.dh)
		}
	}
}

func TestImageTargetPercentDecodesPath(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a b.png")
	if err := os.WriteFile(path, []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	key, read, ok := imageTarget(filepath.Join(dir, "note.md"), "a%20b.png")
	if !ok {
		t.Fatal("percent-encoded relative path rejected")
	}
	if !strings.HasSuffix(key, "a b.png") {
		t.Fatalf("cache key %q does not use decoded path", key)
	}
	data, err := read()
	if err != nil || string(data) != "secret" {
		t.Fatalf("read(%q) = %q, %v", key, data, err)
	}
	// An invalid escape stays literal rather than being rejected.
	if _, _, ok := imageTarget(filepath.Join(dir, "note.md"), "bad%zz.png"); !ok {
		t.Fatal("invalid percent escape rejected instead of kept literal")
	}
}

// cachedImage reads a loader entry directly, without scheduling a recheck.
func cachedImage(l *imageLoader, key string) (*ui.Bitmap, imageStatus) {
	l.mu.Lock()
	defer l.mu.Unlock()
	e := l.entries[key]
	if e == nil {
		return nil, imageUnsupported
	}
	return e.bitmap, e.state
}

// A changed file is noticed by the off-UI worker: a request returns the
// cached picture at once and queues a recheck, whose result replaces the
// entry; deleting and recreating flips ready -> failed -> ready.
func TestImageFileChangeReloads(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "pic.png")
	if err := os.WriteFile(path, testPNG(t, 3, 2), 0o644); err != nil {
		t.Fatal(err)
	}
	l := newImageLoader()
	defer l.close()
	doc := filepath.Join(dir, "note.md")
	key := "file:" + path
	if b, st := l.bitmap(doc, "pic.png"); st != imageLoading || b != nil {
		t.Fatalf("first request = %v, %v; want loading", b, st)
	}
	l.wait()
	b, st := cachedImage(l, key)
	if st != imageReady || b == nil {
		t.Fatalf("first load = %v, %v; want ready", b, st)
	}
	if w, h := b.Size(); w != 3 || h != 2 {
		t.Fatalf("first size %dx%d, want 3x2", w, h)
	}

	// Overwriting the file with a different media image returns the cached
	// bitmap immediately and queues a background recheck.
	if err := os.WriteFile(path, testPNG(t, 6, 4), 0o644); err != nil {
		t.Fatal(err)
	}
	if b, st := l.bitmap(doc, "pic.png"); st != imageReady || b == nil {
		t.Fatalf("during recheck = %v, %v; want cached ready", b, st)
	}
	l.wait()
	b, st = cachedImage(l, key)
	if st != imageReady || b == nil {
		t.Fatalf("second load = %v, %v; want ready", b, st)
	}
	if w, h := b.Size(); w != 6 || h != 4 {
		t.Fatalf("second size %dx%d, want 6x4", w, h)
	}

	// Deleting and recreating flips through failed back to ready.
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	l.bitmap(doc, "pic.png")
	l.wait()
	if _, st := cachedImage(l, key); st != imageFailed {
		t.Fatalf("deleted file state %v, want failed", st)
	}
	if err := os.WriteFile(path, testPNG(t, 5, 5), 0o644); err != nil {
		t.Fatal(err)
	}
	if b, st := l.bitmap(doc, "pic.png"); st != imageFailed || b != nil {
		t.Fatalf("recreated file snapshot = %v, %v; want cached failed", b, st)
	}
	l.wait()
	b, st = cachedImage(l, key)
	if st != imageReady || b == nil {
		t.Fatalf("recreated file state %v, %v; want ready", st, b)
	}
	if w, h := b.Size(); w != 5 || h != 5 {
		t.Fatalf("recreated size %dx%d, want 5x5", w, h)
	}
}

func TestImageSourceSizeAllowed(t *testing.T) {
	for _, tc := range []struct {
		w, h int
		ok   bool
	}{
		{0, 0, true},
		{640, 480, true},
		{imageMaxSourceSide, 100, true},
		{imageMaxSourceSide + 1, 100, false},
		{100, imageMaxSourceSide + 1, false},
		{10000, 10000, false}, // pixels over the limit
	} {
		if got := imageSourceSizeAllowed(tc.w, tc.h); got != tc.ok {
			t.Errorf("imageSourceSizeAllowed(%d,%d) = %v, want %v", tc.w, tc.h, got, tc.ok)
		}
	}
}

func TestImageDecodeScalesLargeBitmap(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "wide.png")
	if err := os.WriteFile(path, testPNG(t, 5000, 2), 0o644); err != nil {
		t.Fatal(err)
	}
	l := newImageLoader()
	defer l.close()
	doc := filepath.Join(dir, "note.md")
	if _, st := l.bitmap(doc, "wide.png"); st != imageLoading {
		t.Fatalf("state %v, want loading", st)
	}
	l.wait()
	b, st := l.bitmap(doc, "wide.png")
	if st != imageReady || b == nil {
		t.Fatalf("state %v bitmap %v, want ready", st, b)
	}
	w, h := b.Size()
	if w != imageDecodeMaxSide || h != 1 {
		t.Fatalf("scaled bitmap %dx%d, want %dx1", w, h, imageDecodeMaxSide)
	}
}
