package shell

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"image"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/projection"
)

// imageStatus is how far a block image's source has got in the loader.
type imageStatus uint8

const (
	// imageLoading is asked for and not yet read and decoded.
	imageLoading imageStatus = iota
	// imageReady holds a bitmap.
	imageReady
	// imageFailed is missing, unreadable or not a picture. The failure is
	// cached with the rest, so a frame does not read the file again.
	imageFailed
	// imageUnsupported is a destination K2a does not load: a remote URL, a
	// document with no directory, or an empty destination.
	imageUnsupported
)

// fileStamp is the file metadata that tells a changed picture from the one
// cached: existence, size and modification time as Unix nanoseconds.
type fileStamp struct {
	exists bool
	size   int64
	mod    int64
}

func statFile(path string) fileStamp {
	info, err := os.Stat(path)
	if err != nil {
		return fileStamp{}
	}
	return fileStamp{exists: true, size: info.Size(), mod: info.ModTime().UnixNano()}
}

// imageEntry is the loader's cache entry for one resolved identity. For a
// local file, stamp is the stat of the file the entry was made from; a
// different stamp means the file was rewritten and the entry is stale.
type imageEntry struct {
	state  imageStatus
	bitmap *ui.Bitmap
	stamp  fileStamp
	gen    uint64
}

// imageJob is one read-and-decode asked of the worker. Results are applied
// only when the entry still carries gen, so a late read of an overwritten
// file cannot replace the newer picture.
type imageJob struct {
	key  string
	read func() ([]byte, error)
	gen  uint64
}

// imageTargetRef is one destination resolved once: its cache identity and the
// read the worker runs. A frame does not resolve a destination again, so a
// large data URL is hashed once, not on every Apply.
type imageTargetRef struct {
	key  string
	read func() ([]byte, error)
	ok   bool
}

// imageLoader reads and decodes block images one at a time off the UI thread,
// and caches the result by the image's resolved identity: a cleaned file path
// or a data URL's digest. Frames and scrolls read the cache and never wait.
//
// One worker goroutine serves every request; requests queue under a mutex, so
// a frame costs a map lookup and never a decode. A finished job posts one
// refresh to the window, through Context.Post, so the picture replaces its
// placeholder on the next frame.
type imageLoader struct {
	mu       sync.Mutex
	cond     *sync.Cond
	entries  map[string]*imageEntry
	targets  map[string]imageTargetRef
	queue    []imageJob
	inflight int
	wake     chan struct{}
	done     chan struct{}
	started  bool
	closed   bool
	posting  bool   // a refresh is posted and has not run yet
	post     func() // set by the App once the window is mounted
	// decode turns an image's bytes into a bitmap: ui.DecodeBitmap in the
	// app, and a test's own function to count or hold decodes.
	decode func([]byte) (*ui.Bitmap, error)
	gen    uint64 // the last generation handed to an entry or job
}

func newImageLoader() *imageLoader {
	l := &imageLoader{
		entries: make(map[string]*imageEntry),
		targets: make(map[string]imageTargetRef),
		wake:    make(chan struct{}, 1),
		done:    make(chan struct{}),
		decode: func(data []byte) (*ui.Bitmap, error) {
			return ui.DecodeBitmapScaled(data, imageDecodeMaxSide)
		},
	}
	l.cond = sync.NewCond(&l.mu)
	return l
}

// setPost sets what a finished job runs on the UI thread. It is set once, as
// the window is mounted, and nil while none is.
func (l *imageLoader) setPost(fn func()) {
	l.mu.Lock()
	l.post = fn
	l.mu.Unlock()
}

// bitmap returns the cache's answer for a destination, asking for it the first
// time. The request never blocks: a frame reading a loading image draws the
// placeholder and the worker's post brings it back when the bitmap is ready.
func (l *imageLoader) bitmap(docPath, dest string) (*ui.Bitmap, imageStatus) {
	dest = strings.TrimSpace(dest)
	target := l.target(docPath, dest)
	if !target.ok {
		return nil, imageUnsupported
	}
	key, read := target.key, target.read
	file := ""
	var stamp fileStamp
	if strings.HasPrefix(key, "file:") {
		file = strings.TrimPrefix(key, "file:")
		stamp = statFile(file)
	}
	l.mu.Lock()
	if e, ok := l.entries[key]; ok && (file == "" || e.stamp == stamp) {
		bitmap, state := e.bitmap, e.state
		l.mu.Unlock()
		return bitmap, state
	}
	if l.closed {
		l.mu.Unlock()
		return nil, imageFailed
	}
	l.gen++
	l.entries[key] = &imageEntry{state: imageLoading, stamp: stamp, gen: l.gen}
	l.queue = append(l.queue, imageJob{key: key, read: read, gen: l.gen})
	start := !l.started
	l.started = true
	l.mu.Unlock()
	if start {
		go l.run()
	}
	select {
	case l.wake <- struct{}{}:
	default:
	}
	return nil, imageLoading
}

// target resolves a destination once and remembers how, so a frame costs a map
// lookup, not another resolution.
func (l *imageLoader) target(docPath, dest string) imageTargetRef {
	l.mu.Lock()
	if ref, ok := l.targets[dest]; ok {
		l.mu.Unlock()
		return ref
	}
	l.mu.Unlock()
	key, read, ok := imageTarget(docPath, dest)
	ref := imageTargetRef{key: key, read: read, ok: ok}
	l.mu.Lock()
	if prior, seen := l.targets[dest]; seen {
		ref = prior
	} else {
		l.targets[dest] = ref
	}
	l.mu.Unlock()
	return ref
}

// postRefresh posts at most one refresh while one is waiting: decodes that
// land together are drawn in one frame, not one frame each.
func (l *imageLoader) postRefresh() {
	l.mu.Lock()
	if l.closed || l.post == nil || l.posting {
		l.mu.Unlock()
		return
	}
	l.posting = true
	post := l.post
	l.mu.Unlock()
	post()
}

// refreshPosted says the posted refresh ran, so the next finished decode posts
// another.
func (l *imageLoader) refreshPosted() {
	l.mu.Lock()
	l.posting = false
	l.mu.Unlock()
}

// run is the one worker: it takes jobs in order until the queue is empty, and
// waits for more. A closed loader ends it.
func (l *imageLoader) run() {
	for {
		select {
		case <-l.done:
			return
		case <-l.wake:
		}
		for {
			l.mu.Lock()
			if l.closed || len(l.queue) == 0 {
				l.mu.Unlock()
				break
			}
			job := l.queue[0]
			l.queue = l.queue[1:]
			l.inflight++
			l.mu.Unlock()

			bitmap, err := l.decodeJob(job)

			l.mu.Lock()
			if e := l.entries[job.key]; e != nil && e.gen == job.gen {
				if err == nil && bitmap != nil {
					e.state, e.bitmap = imageReady, bitmap
				} else {
					e.state = imageFailed
				}
			}
			l.inflight--
			l.cond.Broadcast()
			l.mu.Unlock()
			l.postRefresh()
		}
	}
}

// decodeJob reads the image's bytes and decodes them off the UI thread.
// Source dimensions beyond the limits are refused from the header before a
// full decode, and the default decoder scales the bitmap to imageDecodeMaxSide
// so a very large picture does not retain full-size pixels.
func (l *imageLoader) decodeJob(job imageJob) (*ui.Bitmap, error) {
	data, err := job.read()
	if err != nil {
		return nil, err
	}
	if cfg, _, err := image.DecodeConfig(bytes.NewReader(data)); err == nil && !imageSourceSizeAllowed(cfg.Width, cfg.Height) {
		return nil, errors.New("image source dimensions exceed limits")
	}
	return l.decode(data)
}

// wait blocks until every image asked for so far has landed, successfully or
// not. The UI never calls it; tests and shutdown do.
func (l *imageLoader) wait() {
	l.mu.Lock()
	defer l.mu.Unlock()
	for !l.closed && (len(l.queue) > 0 || l.inflight > 0) {
		l.cond.Wait()
	}
}

// close ends the worker and drops what is queued. Results already in flight
// are kept in the cache but no refresh is posted after the window is gone.
func (l *imageLoader) close() {
	l.mu.Lock()
	if l.closed {
		l.mu.Unlock()
		return
	}
	l.closed = true
	l.queue = nil
	for _, e := range l.entries {
		if e.state == imageLoading {
			e.state = imageFailed
		}
	}
	close(l.done)
	l.cond.Broadcast()
	l.mu.Unlock()
}

// imageTarget resolves a destination to the cache identity and the read the
// worker runs. A relative destination resolves against the document's own
// directory, as Typora does; a document with no path has no base, so its
// relative images are unsupported. Only data: URLs (base64) and local files
// are read: K2a fetches nothing over the network.
func imageTarget(docPath, dest string) (key string, read func() ([]byte, error), ok bool) {
	dest = strings.TrimSpace(dest)
	if dest == "" {
		return "", nil, false
	}
	if strings.HasPrefix(dest, "data:") {
		sum := sha256.Sum256([]byte(dest))
		key = "data:" + hex.EncodeToString(sum[:])
		return key, func() ([]byte, error) { return decodeDataURL(dest) }, true
	}
	if remoteDest(dest) {
		return "", nil, false
	}
	if decoded, err := url.PathUnescape(dest); err == nil {
		dest = decoded
	}
	var path string
	switch {
	case filepath.IsAbs(dest):
		path = filepath.Clean(dest)
	case docPath == "":
		return "", nil, false
	default:
		path = filepath.Clean(filepath.Join(filepath.Dir(docPath), dest))
	}
	return "file:" + path, func() ([]byte, error) { return os.ReadFile(path) }, true
}

// remoteDest reports whether a destination is one the app must not read from
// disk: a URL, or a path with a scheme. A one-letter scheme is a Windows drive.
func remoteDest(dest string) bool {
	if strings.HasPrefix(dest, "//") {
		return true
	}
	i := strings.Index(dest, ":")
	if i <= 0 {
		return false
	}
	if i == 1 && ((dest[0] >= 'a' && dest[0] <= 'z') || (dest[0] >= 'A' && dest[0] <= 'Z')) &&
		i+1 < len(dest) && (dest[2] == '\\' || dest[2] == '/') {
		// A Windows drive path, as C:\pics\a.png; filepath.IsAbs decides
		// on Windows, and on other hosts the path is merely relative.
		return false
	}
	for k := 0; k < i; k++ {
		c := dest[k]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z':
		case c >= '0' && c <= '9', c == '+', c == '-', c == '.':
			if k == 0 {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// decodeDataURL reads the bytes of a base64 data URL. A data URL that is not
// base64 is unsupported, not guessed at.
func decodeDataURL(dest string) ([]byte, error) {
	comma := strings.IndexByte(dest, ',')
	if comma < 0 {
		return nil, errors.New("data URL has no data")
	}
	if !strings.Contains(dest[len("data:"):comma], ";base64") {
		return nil, errors.New("data URL is not base64")
	}
	payload := dest[comma+1:]
	if data, err := base64.StdEncoding.DecodeString(payload); err == nil {
		return data, nil
	}
	return base64.RawStdEncoding.DecodeString(payload)
}

// imageSourceSizeAllowed reports whether a source image's header dimensions
// fit the decode limits.
func imageSourceSizeAllowed(width, height int) bool {
	if width <= 0 || height <= 0 {
		return true // let the decoder report malformed dimensions
	}
	if width > imageMaxSourceSide || height > imageMaxSourceSide {
		return false
	}
	return int64(width)*int64(height) <= imageMaxSourcePixels
}

// imageFit is the size a picture shows at: its own pixels in DIPs, narrowed to
// imageMaxWidth but never widened, keeping its aspect ratio. A portrait stays
// a portrait.
func imageFit(width, height int) (float32, float32) {
	return imageFitTo(width, height, imageMaxWidth)
}

// imageFitTo is imageFit narrowed to maxWidth as well, so a picture in a
// narrow window scales down to the column instead of being clipped. A budget
// below zero or wider than imageMaxWidth is capped at imageMaxWidth.
func imageFitTo(width, height int, maxWidth float32) (float32, float32) {
	if width <= 0 || height <= 0 {
		return 0, 0
	}
	if maxWidth <= 0 || maxWidth > imageMaxWidth {
		maxWidth = imageMaxWidth
	}
	w, h := float32(width), float32(height)
	if w > maxWidth {
		h = h * maxWidth / w
		w = maxWidth
	}
	return w, h
}

// imageColumnWidth is the widest a block picture may show in the current
// window: imageMaxWidth, or the editor's width when the window is narrower.
func (a *App) imageColumnWidth() float32 {
	maxWidth := float32(imageMaxWidth)
	if width := a.editor.Size().Get().Width; width > 0 && width < maxWidth {
		maxWidth = width
	}
	return maxWidth
}

// imageBlock draws a block image's picture in place of its hidden source line,
// or a placeholder naming the alt text while it loads or when it cannot be
// read. The height is the picture's, so it never measures thrash, and the
// block is not interactive: a press falls through to the text and the caret
// can enter the line to edit the source.
func (a *App) imageBlock(img projection.Image) editor.Block {
	bitmap, status := a.images.bitmap(a.doc.Path(), img.Src)
	alt := strings.TrimSpace(img.Alt)
	if alt == "" {
		alt = "Image"
	}
	if status == imageReady && bitmap != nil {
		if w, h := bitmap.Size(); w > 0 && h > 0 {
			dw, dh := imageFitTo(w, h, a.imageColumnWidth())
			link := strings.TrimSpace(img.Link)
			title := strings.TrimSpace(img.Title)
			return editor.Block{
				Line:        img.Line,
				Height:      dh + 2*imagePadY,
				Label:       alt,
				Interactive: link != "",
				Content: func(e ui.Element, _ editor.Block) {
					e.Style(imageRow).Children(func() {
						boxStyle := s.Of(s.Width(dw), s.Height(dh))
						if link != "" {
							boxStyle = s.Of(boxStyle, s.Cursor(s.CursorPointer))
						}
						box := ui.Box().Style(boxStyle)
						if title != "" {
							box = box.Tooltip(title)
						}
						if link != "" {
							box = box.OnClick(func() { a.openURL(link) })
						}
						box.Children(func() {
							ui.Image(bitmap).Style(s.Of(s.Width(dw), s.Height(dh)))
						})
					})
				},
			}
		}
	}
	return editor.Block{
		Line:   img.Line,
		Height: imagePlaceholderHeight,
		Label:  alt,
		Content: func(e ui.Element, _ editor.Block) {
			drawImagePlaceholder(e, alt)
		},
	}
}

// drawImagePlaceholder draws the alt text where the picture is not ready: still
// loading, missing, unreadable, not a picture, or a remote URL K2a never
// fetches.
func drawImagePlaceholder(e ui.Element, alt string) {
	e.Style(imagePlaceholderRow).Children(func() {
		ui.Box().Style(imagePlaceholderCard).Children(func() {
			ui.Text(alt).Style(imagePlaceholderText)
		})
	})
}

var (
	// imageRow centers a picture in the text column, with a little air above
	// and below it.
	imageRow = s.Of(s.Width(s.Fill), s.Direction(s.Horizontal),
		s.Padding(imagePadY, 0), s.Align(s.Center), s.Justify(s.Center))
	imagePlaceholderRow = s.Of(s.Width(s.Fill), s.Height(imagePlaceholderHeight),
		s.Direction(s.Horizontal), s.Padding(imagePadY, 0),
		s.Align(s.Center), s.Justify(s.Center))
	imagePlaceholderCard = s.Of(s.Width(s.Fill), s.Height(imagePlaceholderHeight-2*imagePadY),
		s.Padding(0, 12), s.Direction(s.Horizontal),
		s.Align(s.Center), s.Justify(s.Center), s.Background(s.Palette.Surface),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(6))
	imagePlaceholderText = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
)

const (
	// imageDecodeMaxSide is the longest side of a decoded bitmap, pixels.
	imageDecodeMaxSide = 4096
	// imageMaxSourceSide and imageMaxSourcePixels bound the source header
	// before decoding; larger pictures show the alt placeholder instead.
	imageMaxSourceSide   = 16384
	imageMaxSourcePixels = 64 << 20
	// imageMaxWidth is the widest a block image shows, in DIPs: narrower than
	// Typora's page so a picture keeps the text's margins.
	imageMaxWidth = 640
	// imagePadY is the air above and below a picture, DIPs.
	imagePadY = 8
	// imagePlaceholderHeight is the height of the block before its bitmap is
	// known and when it cannot be read, so scrolling stays settled.
	imagePlaceholderHeight = 96
)
