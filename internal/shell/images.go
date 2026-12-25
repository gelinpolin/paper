package shell

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	_ "golang.org/x/image/webp"

	"github.com/gelinpolin/paper/internal/assets"
	"github.com/gelinpolin/paper/internal/projection"
)

// imageMedia is a ready picture's decoded source: a raster bitmap or a parsed
// SVG document. Both are drawn by ui.Image; only their natural sizes differ.
type imageMedia struct {
	bitmap *ui.Bitmap
	svg    *ui.SVG
}

// ready reports whether the media holds a drawable picture.
func (m imageMedia) ready() bool { return m.bitmap != nil || m.svg != nil }

// size returns the picture's natural size in DIPs (pixels for bitmaps).
func (m imageMedia) size() (float32, float32) {
	if m.bitmap != nil {
		w, h := m.bitmap.Size()
		return float32(w), float32(h)
	}
	if m.svg != nil {
		return m.svg.Size()
	}
	return 0, 0
}

// element returns the MyGo image element for the media, or nil when empty.
func (m imageMedia) element() *ui.ImageElement {
	switch {
	case m.bitmap != nil:
		return ui.Image(m.bitmap)
	case m.svg != nil:
		return ui.Image(m.svg)
	}
	return nil
}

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
// local file, stamp is the stat the entry was last validated against and
// digest is the SHA-256 of the bytes that produced the bitmap. A different
// stamp reloads immediately; a same-size/same-mtime rewrite is caught when
// the periodic content check re-reads the digest. All file I/O runs on the
// worker, never on the UI thread.
type imageEntry struct {
	state     imageStatus
	bitmap    *ui.Bitmap
	svg       *ui.SVG
	stamp     fileStamp
	digest    [32]byte
	hasDigest bool
	// hashedAt is when the file bytes were last read and hashed; the
	// recheck interval schedules a content check after it elapses.
	hashedAt time.Time
	// checking is true while a recheck job is queued or running for this
	// entry, so multiple frames do not pile up duplicate file checks.
	checking bool
	gen      uint64
}

// imageJob is one read-and-decode asked of the worker. Results are applied
// only when the entry still carries gen, so a late read of an overwritten
// file cannot replace the newer picture.
type imageJob struct {
	key  string
	read func() ([]byte, error)
	gen  uint64
	// Recheck jobs validate an existing entry instead of loading a new one.
	// oldStamp/oldDigest describe what the entry held when the job was queued;
	// checkContent makes the worker re-read and hash even when stamp matches.
	recheck      bool
	oldStamp     fileStamp
	oldDigest    [32]byte
	hasDigest    bool
	checkContent bool
}

// imageJobResult is what the worker found for one job. keep means the bytes
// are the same as the cached entry's, so the old bitmap/status stay and only
// the validation timestamps change.
type imageJobResult struct {
	status    imageStatus
	bitmap    *ui.Bitmap
	svg       *ui.SVG
	stamp     fileStamp
	digest    [32]byte
	hasDigest bool
	hashed    bool
	keep      bool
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
	// decode turns a raster image's bytes into a bitmap: ui.DecodeBitmapScaled
	// in the app, and a test's own function to count or hold decodes.
	decode func([]byte) (*ui.Bitmap, error)
	// parseSVG turns SVG bytes into a parsed vector image.
	parseSVG func([]byte) (*ui.SVG, error)
	gen      uint64 // the last generation handed to an entry or job
	// recheckEvery is how often a ready file image's bytes are re-read and
	// hashed even when size and mtime did not change (default 2s). now is
	// injectable so tests can advance the validation clock without sleeping.
	recheckEvery time.Duration
	now          func() time.Time
	// stat reads a file's stamp on the worker; injectable to prove the UI
	// path never stats a file.
	stat func(string) fileStamp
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
		parseSVG: func(data []byte) (*ui.SVG, error) {
			return ui.ParseSVG(data)
		},
		recheckEvery: 2 * time.Second,
		now:          time.Now,
		stat:         statFile,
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

// bitmap returns the cache's raster bitmap for a destination, or nil for an
// SVG, a loading or failed entry. Existing callers and tests that deal only
// in raster pictures keep this narrower view; new renderers use media.
func (l *imageLoader) bitmap(docPath, dest string) (*ui.Bitmap, imageStatus) {
	m, status := l.media(docPath, dest)
	return m.bitmap, status
}

// media returns the cache's answer for a destination, asking for it the first
// time. The request never blocks and never touches the filesystem: a frame
// reading a loading image draws the placeholder, and an existing entry returns
// its cached picture while a background recheck validates the file. The
// worker's post brings a changed picture back on the next frame.
func (l *imageLoader) media(docPath, dest string) (imageMedia, imageStatus) {
	dest = strings.TrimSpace(dest)
	target := l.target(docPath, dest)
	if !target.ok {
		return imageMedia{}, imageUnsupported
	}
	key, read := target.key, target.read
	l.mu.Lock()
	if e, ok := l.entries[key]; ok {
		media, state := imageMedia{bitmap: e.bitmap, svg: e.svg}, e.state
		enqueue := false
		if e.state != imageLoading && !e.checking && !l.closed && strings.HasPrefix(key, "file:") {
			now := l.now()
			checkContent := l.recheckEvery <= 0 || now.Sub(e.hashedAt) >= l.recheckEvery
			e.checking = true
			hasDigest := e.state == imageReady && e.hasDigest
			var oldDigest [32]byte
			if hasDigest {
				oldDigest = e.digest
			}
			l.queue = append(l.queue, imageJob{
				key: key, read: read, gen: e.gen, recheck: true,
				oldStamp: e.stamp, oldDigest: oldDigest, hasDigest: hasDigest,
				checkContent: checkContent,
			})
			enqueue = true
		}
		start := enqueue && !l.started
		if start {
			l.started = true
		}
		l.mu.Unlock()
		if enqueue {
			if start {
				go l.run()
			}
			select {
			case l.wake <- struct{}{}:
			default:
			}
		}
		return media, state
	}
	if l.closed {
		l.mu.Unlock()
		return imageMedia{}, imageFailed
	}
	l.gen++
	l.entries[key] = &imageEntry{state: imageLoading, gen: l.gen}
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
	return imageMedia{}, imageLoading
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

			res := l.processJob(job)

			l.mu.Lock()
			changed := false
			if e := l.entries[job.key]; e != nil && e.gen == job.gen {
				e.checking = false
				if res.keep {
					if res.hashed {
						e.stamp, e.digest, e.hasDigest = res.stamp, res.digest, true
						e.hashedAt = l.now()
					}
				} else {
					oldState, oldBitmap, oldSVG := e.state, e.bitmap, e.svg
					e.state, e.bitmap, e.svg = res.status, res.bitmap, res.svg
					e.stamp = res.stamp
					e.digest, e.hasDigest = res.digest, res.hasDigest
					if res.hashed {
						e.hashedAt = l.now()
					}
					changed = oldState != e.state || oldBitmap != e.bitmap || oldSVG != e.svg
				}
			}
			l.mu.Unlock()
			// Post the refresh before waking WaitImages: a waiter that returns
			// must see the UI refresh already queued for its next frame.
			if changed {
				l.postRefresh()
			}
			l.mu.Lock()
			l.inflight--
			l.cond.Broadcast()
			l.mu.Unlock()
		}
	}
}

// processJob does all file I/O and hashing on the worker. For local files it
// stats first, skips reading when the stamp matches and no content check is
// due, and otherwise reads and hashes the bytes: a same-size/same-mtime
// rewrite changes the digest and is decoded again. Source dimensions beyond
// the limits are refused from the header before a full decode, and the default
// decoder scales the bitmap to imageDecodeMaxSide so a very large picture does
// not retain full-size pixels.
func (l *imageLoader) processJob(job imageJob) imageJobResult {
	if strings.HasPrefix(job.key, "file:") {
		path := strings.TrimPrefix(job.key, "file:")
		stamp := l.stat(path)
		if !stamp.exists {
			return imageJobResult{status: imageFailed, stamp: stamp}
		}
		if job.recheck && stamp == job.oldStamp && !job.checkContent {
			return imageJobResult{keep: true}
		}
		data, err := job.read()
		if err != nil {
			return imageJobResult{status: imageFailed, stamp: stamp}
		}
		digest := sha256.Sum256(data)
		if job.recheck && job.hasDigest && digest == job.oldDigest {
			return imageJobResult{status: imageReady, stamp: stamp, digest: digest, hasDigest: true, hashed: true, keep: true}
		}
		bitmap, svg, err := decodeImageAsset(l.decode, l.parseSVG, data)
		if err != nil {
			return imageJobResult{status: imageFailed, stamp: stamp, digest: digest, hasDigest: true, hashed: true}
		}
		return imageJobResult{status: imageReady, bitmap: bitmap, svg: svg, stamp: stamp, digest: digest, hasDigest: true, hashed: true}
	}
	data, err := job.read()
	if err != nil {
		return imageJobResult{status: imageFailed}
	}
	bitmap, svg, err := decodeImageAsset(l.decode, l.parseSVG, data)
	if err != nil {
		return imageJobResult{status: imageFailed}
	}
	return imageJobResult{status: imageReady, bitmap: bitmap, svg: svg}
}

// decodeImageAsset turns image bytes into a bitmap or a parsed SVG. Raster
// headers are checked against the source size limits before the configured
// decoder runs; SVG documents are parsed by MyGo and refused when they use
// features MyGo cannot draw or have no usable size.
func decodeImageAsset(decode func([]byte) (*ui.Bitmap, error), parseSVG func([]byte) (*ui.SVG, error), data []byte) (*ui.Bitmap, *ui.SVG, error) {
	if isSVGData(data) {
		svg, err := parseSVGData(parseSVG, data)
		if err != nil {
			return nil, nil, err
		}
		return nil, svg, nil
	}
	if cfg, _, err := image.DecodeConfig(bytes.NewReader(data)); err == nil && !imageSourceSizeAllowed(cfg.Width, cfg.Height) {
		return nil, nil, errors.New("image source dimensions exceed limits")
	}
	bitmap, err := decode(data)
	if err != nil {
		return nil, nil, err
	}
	return bitmap, nil, nil
}

// isSVGData reports whether image bytes begin with markup carrying an SVG
// root, after an optional UTF-8 BOM and whitespace. SVG parsing itself decides
// whether the document is valid.
func isSVGData(data []byte) bool {
	d := bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	d = bytes.TrimSpace(d)
	if len(d) == 0 || d[0] != '<' {
		return false
	}
	limit := len(d)
	if limit > 64<<10 {
		limit = 64 << 10
	}
	return bytes.Contains(bytes.ToLower(d[:limit]), []byte("<svg"))
}

// parseSVGData parses an SVG document and accepts it only when MyGo can draw
// all of it and its natural size fits the renderer's limits.
func parseSVGData(parse func([]byte) (*ui.SVG, error), data []byte) (*ui.SVG, error) {
	if err := assets.ValidateSVG(data); err != nil {
		return nil, err
	}
	svg, err := parse(data)
	if err != nil {
		return nil, err
	}
	if svg == nil {
		return nil, errors.New("empty SVG")
	}
	if missing := svg.Unsupported(); len(missing) > 0 {
		return nil, fmt.Errorf("SVG uses unsupported features: %s", strings.Join(missing, ", "))
	}
	w, h := svg.Size()
	if !(w > 0) || !(h > 0) {
		return nil, errors.New("SVG has no size")
	}
	if w > float32(imageMaxSourceSide)+0.5 || h > float32(imageMaxSourceSide)+0.5 ||
		float64(w)*float64(h) > float64(imageMaxSourcePixels) {
		return nil, errors.New("SVG dimensions exceed limits")
	}
	return svg, nil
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
		e.checking = false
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

// imageColumnWidth is the widest a natural-size block picture may show in
// the current window: imageMaxWidth, or the editor's width when the window is
// narrower.
func (a *App) imageColumnWidth() float32 {
	maxWidth := float32(imageMaxWidth)
	if width := a.editorContentWidth(); width > 0 && width < maxWidth {
		maxWidth = width
	}
	return maxWidth
}

// imageMaxColumn is the editor column width that explicit HTML image sizes
// clamp to, falling back to imageMaxWidth before the first layout.
func (a *App) imageMaxColumn() float32 {
	if width := a.editorContentWidth(); width > 0 {
		return width
	}
	return imageMaxWidth
}

// imageBlock draws a block image's picture in place of its hidden source line,
// or a placeholder naming the alt text while it loads or when it cannot be
// read. The height is the picture's, so it never measures thrash, and the
// block is not interactive: a press falls through to the text and the caret
// can enter the line to edit the source.
func (a *App) imageBlock(img projection.Image) editor.Block {
	if img.Float && img.TextEnd > img.TextStart {
		return a.floatImageBlock(img)
	}
	docPath := a.doc.Path()
	media, status := a.images.media(docPath, img.Src)
	rawAlt := strings.TrimSpace(img.Alt)
	alt := rawAlt
	if alt == "" {
		alt = a.t("Image")
	}
	if status == imageReady && media.ready() {
		if w, h := media.size(); w > 0 && h > 0 {
			dw, dh := imageDisplaySize(w, h,
				img.Width, img.Height, img.MaxWidth, a.imageMaxColumn(), imageMaxWidth)
			if dw <= 0 || dh <= 0 {
				dw, dh = imageFitTo(int(math.Round(float64(w))), int(math.Round(float64(h))), a.imageColumnWidth())
			}
			if dw > 0 && dh > 0 {
				link := strings.TrimSpace(img.Link)
				title := strings.TrimSpace(img.Title)
				rowStyle := imageRowStyle(img.Align)
				return editor.Block{
					Line:        img.Line,
					Height:      dh + 2*imagePadY,
					Label:       alt,
					Interactive: link != "",
					Content: func(e ui.Element, _ editor.Block) {
						// A named group keeps the viewer button reachable to
						// assistive technology; the labeled image exposes alt.
						e.Role(ui.RoleGroup).Label(alt)
						e.Style(rowStyle).Children(func() {
							// The picture-sized frame anchors the viewer button
							// at the picture's own top-right corner, following
							// left/center/right alignment.
							frame := ui.Box().Style(s.Of(s.Width(dw), s.Height(dh),
								s.Position(s.Relative), s.NoShrink(true)))
							frame.Children(func() {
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
									media.element().Fit(ui.FillBox).Label(alt).Style(s.Of(s.Width(dw), s.Height(dh)))
								})
								a.imageViewerControl(docPath, img.Src, rawAlt, title, media, dw, dh)
							})
						})
					},
				}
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
	// imagePlaceholderRow centers a placeholder in the text column, with a
	// little air above and below it.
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
