package shell

import (
	"bytes"
	"encoding/base64"
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/document"
)

// testPNG is a solid w×h PNG, for the loader tests.
func testPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, color.RGBA{10, 20, 30, 255})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// The cache decodes one file once, however many blocks and frames ask for it.
func TestImageCacheDecodesOnce(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "pic.png"), testPNG(t, 80, 40), 0o644); err != nil {
		t.Fatal(err)
	}
	src := "![a](pic.png)\n\n![b](pic.png)\n"
	a := New(document.New(filepath.Join(dir, "note.md"), src))
	var decodes atomic.Int64
	a.images.decode = func(data []byte) (*ui.Bitmap, error) {
		decodes.Add(1)
		return ui.DecodeBitmap(data)
	}
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	a.State().Select(len(src), len(src))
	a.Apply()
	a.WaitImages()
	tr.Frame()
	if got := decodes.Load(); got != 1 {
		t.Fatalf("%d decodes after the first load, want 1", got)
	}
	if blocks := a.State().Blocks(); len(blocks) != 2 {
		t.Fatalf("%d blocks, want 2", len(blocks))
	}
	first := a.State().Blocks()
	for i := 0; i < 10; i++ {
		a.Apply()
		tr.Frame()
	}
	// Revealing the image and hiding it again draws it from the cache, not
	// from a second decode.
	a.State().Select(0, 0)
	a.Apply()
	tr.Frame()
	if blocks := a.State().Blocks(); len(blocks) != 1 || blocks[0].Line != 2 {
		t.Fatalf("revealing the first image left %+v, want only the second", blocks)
	}
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	if got := decodes.Load(); got != 1 {
		t.Fatalf("%d decodes after reveal and Apply, want 1", got)
	}
	second := a.State().Blocks()
	for i := range first {
		if first[i].Line != second[i].Line || first[i].Height != second[i].Height {
			t.Fatalf("block %d changed across Apply: %+v then %+v", i, first[i], second[i])
		}
	}
}

// The cache identity is the resolved path, not the destination spelling:
// blocks that write the same file differently decode it once.
func TestImageCacheKeyedByResolvedPath(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "pic.png"), testPNG(t, 80, 40), 0o644); err != nil {
		t.Fatal(err)
	}
	const src = "![a](pic.png)\n\n![b](./pic.png)\n\n![c](sub/../pic.png)\n"
	a := New(document.New(filepath.Join(dir, "note.md"), src))
	var decodes atomic.Int64
	a.images.decode = func(data []byte) (*ui.Bitmap, error) {
		decodes.Add(1)
		return ui.DecodeBitmap(data)
	}
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	a.State().Select(len(src), len(src))
	a.Apply()
	a.WaitImages()
	tr.Frame()
	if got := decodes.Load(); got != 1 {
		t.Fatalf("%d decodes for one resolved file, want 1", got)
	}
	if blocks := a.State().Blocks(); len(blocks) != 3 {
		t.Fatalf("%d blocks, want 3", len(blocks))
	}
}

// A frame never waits for a decode: while the worker is blocked, Apply and a
// frame return with the placeholder, and the picture appears after the post.
func TestImageLoadIsOffTheUICallPath(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "pic.png"), testPNG(t, 80, 40), 0o644); err != nil {
		t.Fatal(err)
	}
	const src = "text\n\n![a](pic.png)\n"
	a := New(document.New(filepath.Join(dir, "note.md"), src))
	started := make(chan struct{}, 1)
	release := make(chan struct{})
	var once atomic.Bool
	unblock := func() {
		if once.CompareAndSwap(false, true) {
			close(release)
		}
	}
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

	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("the decode never started")
	}

	// The worker is blocked in decode now. If Apply or a frame waited for it,
	// this would never finish.
	uiDone := make(chan struct{})
	go func() {
		a.Apply()
		tr.Frame()
		close(uiDone)
	}()
	select {
	case <-uiDone:
	case <-time.After(5 * time.Second):
		unblock()
		<-uiDone
		t.Fatal("Apply or Frame waited for the decode; loading is not off the UI path")
	}
	block := imageBlockFor(t, a, 2)
	if block.Height != imagePlaceholderHeight {
		t.Fatalf("block height %v while loading, want the placeholder %d", block.Height, imagePlaceholderHeight)
	}

	unblock()
	a.WaitImages()
	tr.Frame()
	loaded := imageBlockFor(t, a, 2)
	if want := float32(40 + 2*imagePadY); loaded.Height != want {
		t.Fatalf("block height %v after the load, want %v", loaded.Height, want)
	}
}

// A decode failure is cached like a success: a frame does not retry the same
// broken picture over and over.
func TestImageFailureIsCached(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "bad.png"), []byte("not a picture"), 0o644); err != nil {
		t.Fatal(err)
	}
	const src = "![bad](bad.png)\n"
	a := New(document.New(filepath.Join(dir, "note.md"), src))
	var decodes atomic.Int64
	a.images.decode = func([]byte) (*ui.Bitmap, error) {
		decodes.Add(1)
		return nil, errors.New("broken")
	}
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	a.State().Select(len(src), len(src))
	a.Apply()
	a.WaitImages()
	tr.Frame()
	for i := 0; i < 10; i++ {
		a.Apply()
		tr.Frame()
	}
	if got := decodes.Load(); got != 1 {
		t.Fatalf("%d decodes for one broken file, want 1", got)
	}
	if block := imageBlockFor(t, a, 0); block.Height != imagePlaceholderHeight {
		t.Fatalf("placeholder height %v", block.Height)
	}
}

// One worker decodes images one at a time, never one goroutine per frame or
// per picture.
func TestImageDecodesOneAtATime(t *testing.T) {
	dir := t.TempDir()
	names := []string{"a.png", "b.png", "c.png", "d.png", "e.png"}
	var src strings.Builder
	for i, name := range names {
		if i > 0 {
			src.WriteString("\n")
		}
		if err := os.WriteFile(filepath.Join(dir, name), testPNG(t, 10+i, 10), 0o644); err != nil {
			t.Fatal(err)
		}
		src.WriteString("![x](" + name + ")\n")
	}
	a := New(document.New(filepath.Join(dir, "note.md"), src.String()))
	var active, peak atomic.Int64
	a.images.decode = func(data []byte) (*ui.Bitmap, error) {
		n := active.Add(1)
		for {
			p := peak.Load()
			if n <= p || peak.CompareAndSwap(p, n) {
				break
			}
		}
		time.Sleep(time.Millisecond)
		defer active.Add(-1)
		return ui.DecodeBitmap(data)
	}
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	a.State().Select(len(src.String()), len(src.String()))
	a.Apply()
	a.WaitImages()
	tr.Frame()
	if got := peak.Load(); got > 1 {
		t.Fatalf("%d decodes ran at once, want one worker", got)
	}
	if blocks := a.State().Blocks(); len(blocks) != len(names) {
		t.Fatalf("%d blocks, want %d", len(blocks), len(names))
	}
}

// imageBlockFor returns the block on line, for the loader tests.
func imageBlockFor(t *testing.T, a *App, line int) editor.Block {
	t.Helper()
	for _, b := range a.State().Blocks() {
		if b.Line == line {
			return b
		}
	}
	t.Fatalf("no block on line %d: %+v", line, a.State().Blocks())
	return editor.Block{}
}

// A destination resolves to the document's directory, or to the file system
// when it is absolute; remote and data: destinations take their own paths.
func TestImageTarget(t *testing.T) {
	dir := t.TempDir()
	doc := filepath.Join(dir, "sub", "note.md")
	abs := filepath.Join(dir, "abs.png")
	for _, tc := range []struct {
		name    string
		docPath string
		dest    string
		wantKey string
		ok      bool
	}{
		{"relative", doc, "pic.png", "file:" + filepath.Join(dir, "sub", "pic.png"), true},
		{"relative up", doc, "../up.png", "file:" + filepath.Join(dir, "up.png"), true},
		{"relative slash form", doc, "pics/one.png", "file:" + filepath.Join(dir, "sub", "pics", "one.png"), true},
		{"clean dots", doc, "./a/../pic.png", "file:" + filepath.Join(dir, "sub", "pic.png"), true},
		{"absolute", doc, abs, "file:" + filepath.Clean(abs), true},
		{"absolute without a document", "", abs, "file:" + filepath.Clean(abs), true},
		{"relative without a document", "", "pic.png", "", false},
		{"empty", doc, "", "", false},
		{"http", doc, "http://example.com/x.png", "", false},
		{"https", doc, "https://example.com/x.png", "", false},
		{"protocol relative", doc, "//example.com/x.png", "", false},
		{"ftp", doc, "ftp://example.com/x.png", "", false},
		{"mailto", doc, "mailto:a@example.com", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			key, _, ok := imageTarget(tc.docPath, tc.dest)
			if ok != tc.ok {
				t.Fatalf("ok=%v, want %v", ok, tc.ok)
			}
			if tc.ok && key != tc.wantKey {
				t.Fatalf("key %q, want %q", key, tc.wantKey)
			}
		})
	}
}

// A data: URL's key is its bytes' digest, and its read decodes the payload.
func TestImageTargetDataURL(t *testing.T) {
	payload := base64.StdEncoding.EncodeToString(testPNG(t, 3, 2))
	url := "data:image/png;base64," + payload
	key, read, ok := imageTarget("/any/doc.md", url)
	if !ok || !strings.HasPrefix(key, "data:") {
		t.Fatalf("key %q ok %v", key, ok)
	}
	other, _, _ := imageTarget("", url)
	if key != other {
		t.Fatal("a data URL's identity depends on the document's path")
	}
	data, err := read()
	if err != nil || len(data) == 0 {
		t.Fatalf("read: %d bytes, %v", len(data), err)
	}
	if _, err := ui.DecodeBitmap(data); err != nil {
		t.Fatalf("the payload does not decode: %v", err)
	}
}

// A data URL that is not base64 is refused instead of guessed at.
func TestDecodeDataURL(t *testing.T) {
	data := testPNG(t, 2, 2)
	std := "data:image/png;base64," + base64.StdEncoding.EncodeToString(data)
	if got, err := decodeDataURL(std); err != nil || len(got) != len(data) {
		t.Fatalf("base64: %d bytes, %v", len(got), err)
	}
	raw := "data:image/png;base64," + base64.RawStdEncoding.EncodeToString(data)
	if got, err := decodeDataURL(raw); err != nil || len(got) != len(data) {
		t.Fatalf("raw base64: %d bytes, %v", len(got), err)
	}
	for _, bad := range []string{"data:image/png,abc", "data:image/png;base64", "data:;base64,%%%"} {
		if _, err := decodeDataURL(bad); err == nil {
			t.Fatalf("%q decoded without an error", bad)
		}
	}
}

// A picture never widens past the editor's column, and never changes shape.
func TestImageFit(t *testing.T) {
	for _, tc := range []struct {
		name   string
		w, h   int
		dw, dh float32
	}{
		{"small landscape", 80, 40, 80, 40},
		{"small portrait", 40, 80, 40, 80},
		{"4x2", 4, 2, 4, 2},
		{"2x4", 2, 4, 2, 4},
		{"too wide", 1280, 640, imageMaxWidth, 320},
		{"tall and narrow", 10, 2000, 10, 2000},
		{"square at the limit", imageMaxWidth, imageMaxWidth, imageMaxWidth, imageMaxWidth},
		{"zero", 0, 10, 0, 0},
		{"negative", -1, 10, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w, h := imageFit(tc.w, tc.h)
			if w != tc.dw || h != tc.dh {
				t.Fatalf("fit %dx%d = %vx%v, want %vx%v", tc.w, tc.h, w, h, tc.dw, tc.dh)
			}
			if tc.w > 0 && tc.h > 0 && w > 0 && h > 0 {
				if r := w / h; r != float32(tc.w)/float32(tc.h) {
					t.Fatalf("aspect ratio %v, want %v", r, float32(tc.w)/float32(tc.h))
				}
			}
		})
	}
}

// A closed loader refuses new work and lets a waiter go, so a closed window
// leaves no worker to decode for it.
func TestImageLoaderClose(t *testing.T) {
	l := newImageLoader()
	l.close()
	l.close() // idempotent
	if _, state := l.bitmap(t.TempDir(), "x.png"); state != imageFailed {
		t.Fatalf("state %v after close, want failed", state)
	}
	done := make(chan struct{})
	go func() {
		l.wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("wait does not return after close")
	}
}

// The file cache validates a local image off the UI thread: a same-size,
// same-mtime rewrite is caught after the recheck interval elapses and the
// content digest changes; an unchanged-content touch does not decode again.
func TestImageCacheRevalidatesSameSizeSameMtime(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "pic.png")
	dataA := testPNG(t, 30, 10)
	if err := os.WriteFile(path, dataA, 0o644); err != nil {
		t.Fatal(err)
	}
	fixed := time.Unix(1700000000, 0)
	if err := os.Chtimes(path, fixed, fixed); err != nil {
		t.Fatal(err)
	}
	var dataB []byte
	for _, c := range []color.RGBA{{200, 30, 40, 255}, {1, 2, 3, 255}, {30, 200, 40, 255}, {250, 250, 250, 255}} {
		img := image.NewRGBA(image.Rect(0, 0, 30, 10))
		for y := 0; y < 10; y++ {
			for x := 0; x < 30; x++ {
				img.SetRGBA(x, y, c)
			}
		}
		var b bytes.Buffer
		if err := png.Encode(&b, img); err != nil {
			t.Fatal(err)
		}
		if b.Len() == len(dataA) && !bytes.Equal(b.Bytes(), dataA) {
			dataB = b.Bytes()
			break
		}
	}
	if dataB == nil {
		t.Skip("could not build a different PNG of the same byte size")
	}
	const src = "![pic](pic.png)\n"
	a := New(document.New(filepath.Join(dir, "note.md"), src))
	now := time.Unix(1700000100, 0)
	a.images.now = func() time.Time { return now }
	var decodes atomic.Int64
	orig := a.images.decode
	a.images.decode = func(data []byte) (*ui.Bitmap, error) {
		decodes.Add(1)
		return orig(data)
	}
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	a.State().Select(len(src), len(src))
	a.Apply()
	a.WaitImages()
	tr.Frame()
	tr.Frame()
	// Those frames queue background rechecks; drain them before touching the
	// file so no worker stats the write/truncate window.
	a.WaitImages()
	if decodes.Load() != 1 {
		t.Fatalf("initial decode count %d, want 1", decodes.Load())
	}
	if err := os.WriteFile(path, dataB, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, fixed, fixed); err != nil {
		t.Fatal(err)
	}
	// Within the recheck interval the cached bitmap is returned; the worker
	// stats without decoding again.
	a.Apply()
	tr.Frame()
	a.WaitImages()
	tr.Frame()
	a.WaitImages()
	if decodes.Load() != 1 {
		t.Fatalf("same-size same-mtime rewrite reloaded before recheck: %d decodes", decodes.Load())
	}
	// After the recheck interval the content is hashed on the worker, the
	// different digest is decoded and the picture reloads.
	now = now.Add(3 * time.Second)
	a.Apply()
	tr.Frame()
	a.WaitImages()
	tr.Frame()
	tr.Frame()
	a.WaitImages()
	if decodes.Load() != 2 {
		t.Fatalf("same-size same-mtime rewrite did not revalidate: %d decodes, want 2", decodes.Load())
	}
	// Touching only the mtime with identical bytes updates the stamp without
	// decoding the same content again.
	later := fixed.Add(time.Second)
	if err := os.Chtimes(path, later, later); err != nil {
		t.Fatal(err)
	}
	now = now.Add(3 * time.Second)
	a.Apply()
	tr.Frame()
	a.WaitImages()
	tr.Frame()
	a.WaitImages()
	if decodes.Load() != 2 {
		t.Fatalf("unchanged content with a new mtime re-decoded: %d decodes, want 2", decodes.Load())
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("reload changed source to %q", got)
	}
}

// A direct loader check proves a request returns the cached bitmap at once
// while the worker revalidates a changed same-size/same-mtime file.
func TestImageRecheckSwapsBitmapAfterContentChange(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "pic.png")
	dataA := testPNG(t, 12, 8)
	if err := os.WriteFile(path, dataA, 0o644); err != nil {
		t.Fatal(err)
	}
	fixed := time.Unix(1700000000, 0)
	if err := os.Chtimes(path, fixed, fixed); err != nil {
		t.Fatal(err)
	}
	var dataB []byte
	for _, c := range []color.RGBA{{220, 20, 20, 255}, {20, 220, 20, 255}, {20, 20, 220, 255}} {
		img := image.NewRGBA(image.Rect(0, 0, 12, 8))
		for y := 0; y < 8; y++ {
			for x := 0; x < 12; x++ {
				img.SetRGBA(x, y, c)
			}
		}
		var b bytes.Buffer
		if err := png.Encode(&b, img); err != nil {
			t.Fatal(err)
		}
		if b.Len() == len(dataA) && !bytes.Equal(b.Bytes(), dataA) {
			dataB = b.Bytes()
			break
		}
	}
	if dataB == nil {
		t.Skip("could not build a different PNG of the same byte size")
	}
	l := newImageLoader()
	defer l.close()
	now := time.Unix(1700000100, 0)
	l.now = func() time.Time { return now }
	var decodes atomic.Int64
	orig := l.decode
	l.decode = func(data []byte) (*ui.Bitmap, error) {
		decodes.Add(1)
		return orig(data)
	}
	doc := filepath.Join(dir, "note.md")
	key := "file:" + path
	l.bitmap(doc, "pic.png")
	l.wait()
	first, st := cachedImage(l, key)
	if st != imageReady || first == nil || decodes.Load() != 1 {
		t.Fatalf("initial load state=%v bitmap=%v decodes=%d", st, first, decodes.Load())
	}
	if err := os.WriteFile(path, dataB, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, fixed, fixed); err != nil {
		t.Fatal(err)
	}
	now = now.Add(3 * time.Second)
	got, st := l.bitmap(doc, "pic.png")
	if st != imageReady || got != first {
		t.Fatalf("request during recheck = %v, %v; want cached first bitmap", got, st)
	}
	l.wait()
	second, st := cachedImage(l, key)
	if st != imageReady || second == nil || second == first || decodes.Load() != 2 {
		t.Fatalf("after recheck state=%v sameBitmap=%v decodes=%d", st, second == first, decodes.Load())
	}
	// A further recheck with the same content keeps the bitmap without a
	// third decode.
	now = now.Add(3 * time.Second)
	l.bitmap(doc, "pic.png")
	l.wait()
	third, st := cachedImage(l, key)
	if st != imageReady || third != second || decodes.Load() != 2 {
		t.Fatalf("unchanged content recheck state=%v sameBitmap=%v decodes=%d", st, third == second, decodes.Load())
	}
}
