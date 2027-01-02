package shell

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"runtime/debug"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/markdown"
	"github.com/gelinpolin/paper/internal/mermaid"
	"github.com/gelinpolin/paper/internal/projection"
)

// A Mermaid preview is derived state, thrown away and rebuilt at will: the
// fenced block's bytes stay in the buffer, and the diagram is only its shadow.
// The loader keeps one engine and one worker off the UI thread, parses each
// SVG once per source/theme/font and posts one coalesced refresh per batch of
// finished renders, as the image loader does.

// diagramStatus is how far a block's render has got.
type diagramStatus uint8

const (
	// diagramLoading is asked for and not yet rendered.
	diagramLoading diagramStatus = iota
	// diagramReady holds a parsed SVG. The SVG is parsed once per cache key,
	// because a new *ui.SVG on every frame defeats MyGo's picture cache.
	diagramReady
	// diagramFailed is invalid source, a renderer failure or an SVG MyGo
	// cannot draw whole. The source stays editable below the card.
	diagramFailed
)

// diagramError is the stable failure the shell may show: a code from
// internal/mermaid, and a position when the renderer gives one. It never holds
// a goja value, a Pele type or a raw renderer string.
type diagramError struct {
	Code   string
	Line   int
	Column int
}

// diagramView is one render's state as the UI reads it. It is a value, so a
// frame never keeps a pointer into the cache.
type diagramView struct {
	status diagramStatus
	svg    *ui.SVG
	width  float32
	height float32
	kind   string
	err    *diagramError
	// bytes is the SVG's size, for the cache's memory budget.
	bytes int
}

// diagramEntry is the cache's record of one key.
type diagramEntry struct {
	status   diagramStatus
	view     diagramView
	renderer string // the engine's name@version that made or will make it
	bytes    int    // the SVG bytes, for the cache's memory budget
	used     uint64
	// lastFrame is the projection that last asked for this entry. The cache
	// pins the entries the current frame shows, so evicting one cannot make
	// the frame request it again and churn renders.
	lastFrame uint64
}

// diagramJob is one render asked of the worker.
type diagramJob struct {
	key    string
	source string
	theme  mermaid.Theme
	font   string
	width  int
	// slot is the block's opening fence line. A newer request for the same
	// slot replaces one still queued, so typing faster than the renderer
	// leaves at most one obsolete render running and one current one waiting.
	slot int
}

const (
	// diagramMaxWidth caps a diagram's display width, as a block image's max
	// keeps the text's margins.
	diagramMaxWidth = 640
	// diagramRenderWidth is the layout width given to the renderer. It is the
	// same cap, so a diagram wider than the column is scaled down instead of
	// laid out for a width it will never show.
	diagramRenderWidth = diagramMaxWidth
	// diagramViewportFraction bounds the preview's height: the revealed
	// source must fit under the diagram after a click, and a press does not
	// scroll, so a tall diagram could otherwise hide its own source.
	diagramViewportFraction = 0.55
	// diagramPlaceholderHeight is the block's height before its first render,
	// so scrolling stays settled while the engine loads.
	diagramPlaceholderHeight float32 = 96
	// diagramErrorHeight is the compact error card's height.
	diagramErrorHeight float32 = 64
	// diagramCacheEntries and diagramCacheBytes bound the process-lifetime
	// cache. A parsed SVG is much larger than its bytes, so the count is kept
	// small as well.
	diagramCacheEntries = 64
	diagramCacheBytes   = 32 << 20
	// diagramEngineIdle is how long the worker keeps a renderer engine after
	// the last render. Active editing keeps it warm; after an idle pause the
	// engine closes, and the last engine in the process releases the compiled
	// Pele bundle so the heap can reclaim it while cached SVG views stay ready.
	diagramEngineIdle = 5 * time.Second
	// Inline/full-screen zoom bounds. Zoom 1 is the fitted size; pan is only
	// meaningful above 1 and clamped so the picture stays over the viewport.
	diagramMinZoom  float32 = 0.5
	diagramMaxZoom  float32 = 4
	diagramZoomStep float32 = 1.25
	// diagramDoubleClickZoom is the step a double click toggles to.
	diagramDoubleClickZoom float32 = 2
	// diagramPanStep is one keyboard pan move in the full-screen viewer.
	diagramPanStep float32 = 40
	// diagramMaxRasterSide is MyGo's per-side pixel limit for an SVG picture.
	// The image element is laid out at the current zoom and re-rasterized
	// there so vector diagrams stay crisp; only past this device-pixel side
	// does a residual pose scale fall back to bitmap scaling.
	diagramMaxRasterSide = 4096
	diagramRasterMargin  = 8

	// diagramFullSlot is the full-screen viewer's render slot. Inline blocks
	// use their opening fence line, so this never coalesces with them.
	diagramFullSlot = -1
	// Labels tag the full-screen source editor's two hidden-edge
	// replacements. MyGo moves replacements through edits; the labels let the
	// viewer recover the visible source window after every edit.
	diagramFullLeadLabel = "mermaid-full-lead"
	diagramFullTailLabel = "mermaid-full-tail"
	// diagramFullFenceCode is a shell-local stable failure: the editable
	// window no longer parses as one closed Mermaid fenced block. It never
	// comes from goja or Pele and is mapped by diagramFailureText.
	diagramFullFenceCode = "mermaid-fence"
)

// diagramLoader renders Mermaid blocks off the UI thread and caches the parsed
// SVG. Frames read the cache and never wait for the engine.
type diagramLoader struct {
	mu     sync.Mutex
	cond   *sync.Cond
	ctx    context.Context
	cancel context.CancelFunc
	// entries maps a render key to its cache record.
	entries map[string]*diagramEntry
	queue   []diagramJob
	// inflight counts jobs the worker is running.
	inflight int
	wake     chan struct{}
	done     chan struct{}
	started  bool
	closed   bool
	posting  bool
	post     func()

	// engine is created lazily on the worker so a cold Pele load never blocks
	// the UI. Only the worker renders, so the engine needs no lock here.
	engine    mermaid.Engine
	engineErr error
	renderer  string
	newEngine func() (mermaid.Engine, error)

	clock uint64
	frame uint64
	// requesting is true between beginFrame and endFrame: eviction waits so a
	// worker finishing a render cannot drop an entry the frame has not asked
	// for yet.
	requesting bool
	maxEntries int
	maxBytes   int
	bytes      int
	idleAfter  time.Duration

	// parses counts ParseSVG calls, for the tests that prove one parse per
	// cache key.
	parses int
}

func newDiagramLoader() *diagramLoader {
	ctx, cancel := context.WithCancel(context.Background())
	l := &diagramLoader{
		ctx:     ctx,
		cancel:  cancel,
		entries: make(map[string]*diagramEntry),
		wake:    make(chan struct{}, 1),
		done:    make(chan struct{}),
		newEngine: func() (mermaid.Engine, error) {
			return mermaid.New()
		},
		maxEntries: diagramCacheEntries,
		maxBytes:   diagramCacheBytes,
		idleAfter:  diagramEngineIdle,
	}
	l.cond = sync.NewCond(&l.mu)
	return l
}

// setPost sets what a finished render runs on the UI thread.
func (l *diagramLoader) setPost(fn func()) {
	l.mu.Lock()
	l.post = fn
	l.mu.Unlock()
}

// setEngineFactory replaces how the worker makes its engine, before the first
// render. Tests use it so a suite does not pay Pele's load: the one integration
// test keeps the real one.
func (l *diagramLoader) setEngineFactory(fn func() (mermaid.Engine, error)) {
	l.mu.Lock()
	l.newEngine = fn
	l.mu.Unlock()
}

// setIdleAfter overrides the engine idle-unload delay; tests use a short
// delay to prove an idle engine closes and a later render loads a new one.
func (l *diagramLoader) setIdleAfter(d time.Duration) {
	l.mu.Lock()
	l.idleAfter = d
	l.mu.Unlock()
}

// request returns the cache's answer for one block, asking for a render the
// first time. It never blocks: a miss returns the loading state and the
// worker's post brings the frame back.
func (l *diagramLoader) request(source string, theme mermaid.Theme, font string, slot int) diagramView {
	key := diagramKey(source, theme, font)
	l.mu.Lock()
	if e := l.entries[key]; e != nil {
		if l.renderer == "" || e.renderer == "" || e.renderer == l.renderer {
			l.touch(e)
			e.lastFrame = l.frame
			view := e.view
			l.mu.Unlock()
			return view
		}
		// The entry came from another renderer; this loader serves one, so
		// that can only be a test's replaced engine. Render it again.
		delete(l.entries, key)
		l.bytes -= e.bytes
	}
	if l.closed || l.engineErr != nil {
		l.mu.Unlock()
		return diagramView{status: diagramFailed, err: &diagramError{Code: mermaid.CodeInternal}}
	}
	e := &diagramEntry{status: diagramLoading, renderer: l.renderer, lastFrame: l.frame}
	e.view = diagramView{status: diagramLoading}
	l.entries[key] = e
	l.touch(e)
	l.dropQueuedLocked(slot)
	l.queue = append(l.queue, diagramJob{
		key: key, source: source, theme: theme, font: font, width: diagramRenderWidth, slot: slot,
	})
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
	return diagramView{status: diagramLoading}
}

// dropQueuedLocked drops a queued job for the same block, and the entry that
// was waiting for it: a render that has not started is already obsolete. A
// job in flight cannot be stopped, and is simply ignored when it lands.
func (l *diagramLoader) dropQueuedLocked(slot int) {
	kept := l.queue[:0]
	for _, job := range l.queue {
		if job.slot == slot {
			if e := l.entries[job.key]; e != nil && e.status == diagramLoading {
				delete(l.entries, job.key)
				l.bytes -= e.bytes
			}
			continue
		}
		kept = append(kept, job)
	}
	l.queue = kept
}

// beginFrame starts one projection's requests. Entries asked for before
// endFrame are pinned: they belong to blocks the frame shows.
func (l *diagramLoader) beginFrame() {
	l.mu.Lock()
	l.frame++
	l.requesting = true
	l.mu.Unlock()
}

// endFrame evicts after the projection's requests, keeping every entry it
// still shows.
func (l *diagramLoader) endFrame() {
	l.mu.Lock()
	l.requesting = false
	l.evictLocked()
	l.mu.Unlock()
}

// touch marks an entry as the most recently used.
func (l *diagramLoader) touch(e *diagramEntry) {
	l.clock++
	e.used = l.clock
}

// postRefresh posts at most one refresh while one is waiting.
func (l *diagramLoader) postRefresh() {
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

// refreshPosted says the posted refresh ran, so the next finished render posts
// another.
func (l *diagramLoader) refreshPosted() {
	l.mu.Lock()
	l.posting = false
	l.mu.Unlock()
}

// run is the one worker. It creates the engine lazily, renders one job at a
// time, closes the engine after an idle period and stops when the loader
// closes.
func (l *diagramLoader) run() {
	l.mu.Lock()
	idleAfter := l.idleAfter
	l.mu.Unlock()
	var timer *time.Timer
	var timerC <-chan time.Time
	stopTimer := func() {
		if timer != nil {
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			timer = nil
			timerC = nil
		}
	}
	defer func() {
		stopTimer()
		l.closeEngine()
	}()
	for {
		select {
		case <-l.done:
			return
		case <-l.wake:
		case <-timerC:
			timer = nil
			timerC = nil
			l.unloadIdleEngine()
			continue
		}
		stopTimer()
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

			view := l.renderJob(job)

			l.mu.Lock()
			if e := l.entries[job.key]; e != nil {
				e.view = view
				e.status = view.status
				if view.status == diagramReady {
					e.bytes = view.bytes
					l.bytes += view.bytes
					e.renderer = l.renderer
				}
			}
			l.evictLocked()
			l.mu.Unlock()
			// Queue the refresh before waking WaitDiagrams, so a waiter's next
			// frame always runs it.
			l.postRefresh()
			l.mu.Lock()
			l.inflight--
			l.cond.Broadcast()
			l.mu.Unlock()
		}
		if idleAfter > 0 {
			timer = time.NewTimer(idleAfter)
			timerC = timer.C
		}
	}
}

// unloadIdleEngine closes the worker's engine after an idle period. Only the
// worker goroutine calls it, so no render can be using the engine; closing the
// last engine in the process also releases the shared compiled Pele program.
// Cached SVG views stay ready, and a later edit loads a fresh engine lazily.
func (l *diagramLoader) unloadIdleEngine() {
	if l.closeIdleEngine() {
		// Run outside closeIdleEngine so the closed engine and its program
		// are unreachable when the collection runs.
		debug.FreeOSMemory()
	}
}

func (l *diagramLoader) closeIdleEngine() bool {
	l.mu.Lock()
	if l.closed || l.inflight > 0 || len(l.queue) > 0 || l.engine == nil {
		l.mu.Unlock()
		return false
	}
	engine := l.engine
	l.engine = nil
	l.mu.Unlock()
	_ = engine.Close()
	return true
}

// renderJob creates the engine when needed and renders one block. Every
// failure is reduced to a stable diagramError here, so nothing from goja or
// Pele can reach a frame.
func (l *diagramLoader) renderJob(job diagramJob) diagramView {
	engine, derr := l.ensureEngine()
	if derr != nil {
		return diagramView{status: diagramFailed, err: derr}
	}
	result, err := engine.Render(l.ctx, mermaid.Request{
		Source:     job.source,
		Theme:      job.theme,
		FontFamily: job.font,
		MaxWidth:   job.width,
	})
	if err != nil {
		return diagramView{status: diagramFailed, err: stableDiagramError(err)}
	}
	svg, err := ui.ParseSVG(result.Data)
	l.mu.Lock()
	l.parses++
	l.mu.Unlock()
	if err != nil {
		return diagramView{status: diagramFailed, err: &diagramError{Code: mermaid.CodeInternal}}
	}
	if bad := svg.Unsupported(); len(bad) != 0 {
		// A partial drawing is a failure for this path, not a silent loss.
		return diagramView{status: diagramFailed, err: &diagramError{Code: "unsupported-svg"}}
	}
	width, height := result.Width, result.Height
	if width <= 0 || height <= 0 {
		width, height = svg.Size()
	}
	if width <= 0 || height <= 0 {
		return diagramView{status: diagramFailed, err: &diagramError{Code: mermaid.CodeInternal}}
	}
	return diagramView{
		status: diagramReady,
		svg:    svg,
		width:  width,
		height: height,
		kind:   result.Kind,
		bytes:  len(result.Data),
	}
}

// ensureEngine loads the engine once, on the worker. A failed load is
// remembered so frames do not retry it.
func (l *diagramLoader) ensureEngine() (mermaid.Engine, *diagramError) {
	l.mu.Lock()
	if l.closed {
		l.mu.Unlock()
		return nil, &diagramError{Code: mermaid.CodeInternal}
	}
	if l.engine != nil {
		engine := l.engine
		l.mu.Unlock()
		return engine, nil
	}
	if l.engineErr != nil {
		l.mu.Unlock()
		return nil, &diagramError{Code: mermaid.CodeInternal}
	}
	factory := l.newEngine
	l.mu.Unlock()

	engine, err := factory()

	l.mu.Lock()
	defer l.mu.Unlock()
	if err != nil {
		l.engineErr = err
		return nil, &diagramError{Code: mermaid.CodeInternal}
	}
	if l.closed {
		engine.Close()
		return nil, &diagramError{Code: mermaid.CodeInternal}
	}
	l.engine = engine
	caps := engine.Describe()
	l.renderer = caps.Name + "@" + caps.Version
	return engine, nil
}

// closeEngine drops the runtime after the worker stops.
func (l *diagramLoader) closeEngine() {
	l.mu.Lock()
	engine := l.engine
	l.engine = nil
	l.mu.Unlock()
	if engine != nil {
		engine.Close()
	}
}

// stableDiagramError reduces a renderer failure to its stable code and
// position. The renderer's own message, a goja value or a Pele string never
// survives this function.
func stableDiagramError(err error) *diagramError {
	var renderErr *mermaid.RenderError
	if errors.As(err, &renderErr) {
		return &diagramError{Code: renderErr.Code, Line: renderErr.Line, Column: renderErr.Column}
	}
	return &diagramError{Code: mermaid.CodeInternal}
}

// evictLocked drops the least recently used entries past the count or memory
// budget.
func (l *diagramLoader) evictLocked() {
	if l.requesting {
		return
	}
	for len(l.entries) > l.maxEntries || (l.bytes > l.maxBytes && len(l.entries) > 1) {
		var oldestKey string
		var oldest *diagramEntry
		for key, e := range l.entries {
			if e.status == diagramLoading {
				// A loading entry owns a queued or running render: dropping it
				// would lose the result and leave its block waiting for a
				// render nobody is doing.
				continue
			}
			if e.lastFrame == l.frame {
				// The current projection shows this diagram; evicting it would
				// make the next frame ask for it again.
				continue
			}
			if oldest == nil || e.used < oldest.used {
				oldest, oldestKey = e, key
			}
		}
		if oldest == nil {
			return
		}
		l.bytes -= oldest.bytes
		delete(l.entries, oldestKey)
	}
}

// wait blocks until every render asked for so far has landed. The UI never
// calls it; tests and shutdown do.
func (l *diagramLoader) wait() {
	l.mu.Lock()
	defer l.mu.Unlock()
	for !l.closed && (len(l.queue) > 0 || l.inflight > 0) {
		l.cond.Wait()
	}
}

// close ends the worker, drops what is queued and lets the worker drop the
// engine. Entries still loading become failures, so a frame after the window
// is gone draws a card, not a spinner forever.
func (l *diagramLoader) close() {
	l.mu.Lock()
	if l.closed {
		l.mu.Unlock()
		return
	}
	l.closed = true
	l.cancel()
	l.queue = nil
	for _, e := range l.entries {
		if e.status == diagramLoading {
			e.status = diagramFailed
			e.view = diagramView{status: diagramFailed, err: &diagramError{Code: mermaid.CodeInternal}}
		}
	}
	close(l.done)
	l.cond.Broadcast()
	l.mu.Unlock()
}

// diagramKey identifies one render: the source's digest, the theme and the
// font. One loader serves one engine, and each entry records that engine's
// name@version, so a renderer change re-renders instead of reusing its SVGs.
func diagramKey(source string, theme mermaid.Theme, font string) string {
	sum := sha256.Sum256([]byte(source))
	return hex.EncodeToString(sum[:]) + "\x00" + diagramThemeKey(theme) + "\x00" + font
}

// diagramThemeKey is the theme's part of the cache key: the dark flag and
// every palette color the renderer uses.
func diagramThemeKey(t mermaid.Theme) string {
	return fmt.Sprintf("%t/%s/%s/%s/%s/%s/%s/%s/%s", t.Dark,
		t.Background, t.Foreground, t.Muted, t.Line,
		t.Surface, t.SurfaceAlt, t.Border, t.Accent)
}

// diagramTheme maps the app's palette onto the renderer's theme boundary. No
// CSS variable name or Pele type is involved: only colors and a family cross.
// Apply and block drawing call it outside bindings, so the window theme read
// is explicitly untracked; the theme-change effect tracks ctx.Theme itself.
func (a *App) diagramTheme() mermaid.Theme {
	if a.ctx == nil {
		return mermaid.Theme{}
	}
	t := ui.Untrack(func() *ui.Theme { return a.ctx.Theme() })
	theme := mermaid.Theme{
		Dark:       t.Dark,
		FontFamily: t.Font,
	}
	theme.Background = hexColor(t.Resolve(s.Palette.Background))
	theme.Foreground = hexColor(t.Resolve(s.Palette.Text))
	theme.Muted = hexColor(t.Resolve(s.Palette.TextMuted))
	theme.Line = hexColor(t.Resolve(s.Palette.Text))
	theme.Surface = hexColor(t.Resolve(s.Palette.Surface))
	theme.SurfaceAlt = hexColor(t.Resolve(s.Palette.SurfaceHover))
	theme.Border = hexColor(t.Resolve(s.Palette.Border))
	theme.Accent = hexColor(t.Resolve(s.Palette.Accent))
	return theme
}

// hexColor writes a resolved palette color as the renderer's CSS wants it.
func hexColor(c s.Color) string {
	return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
}

// diagramThemeSignature identifies the palette and font a render was drawn
// for. The cache key carries the same parts; a signature change means every
// parsed SVG belongs to another look and must be rendered again.
func (a *App) diagramThemeSignature() string {
	t := a.diagramTheme()
	return diagramThemeKey(t) + "\x00" + t.FontFamily
}

// diagramViewportHeight is the editor's height, which the clamp budgets from.
// The editor's laid-out size is current in the frame a resize lands; the
// document state's viewport height is the fallback before the first layout.
func (a *App) diagramViewportHeight() float64 {
	if height := a.editor.Size().Peek().Height; height > 0 {
		return float64(height)
	}
	return a.st.ViewportHeight()
}

// diagramFit scales a rendered diagram to the text column's cap and keeps it
// inside the viewport's height budget, preserving its aspect ratio.
func diagramFit(width, height float32, viewport float64) (float32, float32) {
	return diagramFitTo(width, height, viewport, diagramMaxWidth)
}

// diagramFitTo is diagramFit with the current column width as an extra cap:
// a narrow window fits the diagram to its editor width instead of clipping it.
func diagramFitTo(width, height float32, viewport float64, maxWidth float32) (float32, float32) {
	if width <= 0 || height <= 0 {
		return 0, 0
	}
	if maxWidth <= 0 || maxWidth > diagramMaxWidth {
		maxWidth = diagramMaxWidth
	}
	w := width
	if w > maxWidth {
		w = maxWidth
	}
	h := height * w / width
	if viewport > 0 {
		maxH := float32(viewport * diagramViewportFraction)
		if h > maxH {
			w = w * maxH / h
			h = maxH
		}
	}
	return w, h
}

// diagramFitFull fits a diagram into a full-screen budget, enlarging it when
// there is room so a small graph uses the viewer.
func diagramFitFull(width, height, maxW, maxH float32) (float32, float32) {
	if width <= 0 || height <= 0 || maxW <= 0 || maxH <= 0 {
		return 0, 0
	}
	scale := maxW / width
	if sy := maxH / height; sy < scale {
		scale = sy
	}
	if scale <= 0 {
		return 0, 0
	}
	return width * scale, height * scale
}

// diagramColumnWidth is the widest a diagram may show in the editor now:
// diagramMaxWidth, or the editor width when the window is narrower.
func (a *App) diagramColumnWidth() float32 {
	if width := a.editorContentWidth(); width > 0 && width < diagramMaxWidth {
		return width
	}
	return diagramMaxWidth
}

// diagramMotion is one viewer's derived zoom and pan. Zoom 1 is the fitted
// size; pan offsets are DIPs from the centered scaled image and are clamped so
// the viewport shows no empty strip while the zoomed image covers it. iw/ih is
// the fitted image's base size and vw/vh the visible clip window: the inline
// viewer grows its window with the zoom, while the full-screen viewer fills
// its whole stage and pans the enlarged image inside it.
type diagramMotion struct {
	zoom, panX, panY float32
	vw, vh           float32
	iw, ih           float32
	// viewport is the last drawn picture surface, so an inline wheel zoom
	// can anchor at the pointer over it.
	viewport ui.Element
}

func newDiagramMotion() diagramMotion { return diagramMotion{zoom: 1} }

func (m *diagramMotion) clamp() {
	if m.zoom < diagramMinZoom {
		m.zoom = diagramMinZoom
	}
	if m.zoom > diagramMaxZoom {
		m.zoom = diagramMaxZoom
	}
	if m.iw <= 0 {
		m.iw = m.vw
	}
	if m.ih <= 0 {
		m.ih = m.vh
	}
	maxX := (m.iw*m.zoom - m.vw) / 2
	maxY := (m.ih*m.zoom - m.vh) / 2
	if maxX < 0 {
		maxX = 0
	}
	if maxY < 0 {
		maxY = 0
	}
	if m.panX > maxX {
		m.panX = maxX
	} else if m.panX < -maxX {
		m.panX = -maxX
	}
	if m.panY > maxY {
		m.panY = maxY
	} else if m.panY < -maxY {
		m.panY = -maxY
	}
}

// zoomAt scales the image around the local viewport point x, y, keeping the
// image point under it in place (the usual map/image-viewer zoom anchor).
func (m *diagramMotion) zoomAt(factor, x, y float32) {
	if factor <= 0 {
		return
	}
	z := m.zoom * factor
	if z < diagramMinZoom {
		z = diagramMinZoom
	}
	if z > diagramMaxZoom {
		z = diagramMaxZoom
	}
	if z == m.zoom {
		return
	}
	if m.zoom > 0 && m.vw > 0 && m.vh > 0 {
		ratio := z / m.zoom
		cx, cy := x-m.vw/2, y-m.vh/2
		m.panX = cx - ratio*(cx-m.panX)
		m.panY = cy - ratio*(cy-m.panY)
	}
	m.zoom = z
	m.clamp()
}

func (m *diagramMotion) zoomBy(factor float32) {
	m.zoomAt(factor, m.vw/2, m.vh/2)
}

// panBy moves the image by dx, dy DIPs and reports whether the clamped pan
// actually changed.
func (m *diagramMotion) panBy(dx, dy float32) bool {
	bx, by := m.panX, m.panY
	m.panX += dx
	m.panY += dy
	m.clamp()
	return m.panX != bx || m.panY != by
}

// diagramImageRaster returns the SVG image element's layout size and the
// residual pose scale for a zoom. MyGo rasterizes an SVG at the element's
// laid-out size (times device pixels) and then transforms that bitmap, so
// scaling the pose alone makes zoomed text and lines blurry. Laying the
// element out at the zoomed size re-rasterizes the vector at that size; only
// when that would exceed MyGo's 4096-pixel picture side do we cap the layout
// and apply the remaining factor as a pose scale.
func diagramImageRaster(zoom, baseW, baseH, pixelScale float32) (width, height, poseScale float32) {
	if zoom <= 0 {
		zoom = 1
	}
	if baseW <= 0 || baseH <= 0 {
		return baseW, baseH, 1
	}
	if pixelScale <= 0 {
		pixelScale = 1
	}
	q := zoom
	if maxSide := float32(diagramMaxRasterSide-diagramRasterMargin) / pixelScale; maxSide > 0 {
		if q*baseW > maxSide {
			q = maxSide / baseW
		}
		if q*baseH > maxSide {
			q = maxSide / baseH
		}
	}
	if q <= 0 || q >= zoom {
		return baseW * zoom, baseH * zoom, 1
	}
	return baseW * q, baseH * q, zoom / q
}

// diagramRasterScale is the device pixels per DIP of content, used to keep
// the SVG picture inside MyGo's raster limit. It is read untracked because
// diagram style bindings already re-run from diagramEpoch.
func (a *App) diagramRasterScale() float32 {
	if a.ctx == nil {
		return 1
	}
	scale := ui.Untrack(func() float32 {
		s := a.ctx.Scale().Peek()
		if z := a.ctx.Zoom(); z > 0 {
			s *= z
		}
		return s
	})
	if scale <= 0 {
		return 1
	}
	return scale
}

type diagramFullState struct {
	code, label string
	view        diagramView
	motion      diagramMotion
	// stage is the right preview pane's canvas, measured while it is open.
	stage ui.Element
	// source is the left editor: a second State over the document's one
	// buffer, so editing writes the real Markdown source and shares its undo
	// history while keeping its own selections and scroll.
	source *editor.State
	// preview bumps when the displayed view, label or loading state changes,
	// rebuilding only the right pane (never the source editor or pane layout).
	preview *ui.Signal[uint64]
	// loading is true while a newer source is rendering. A ready view stays
	// visible with a Rendering indicator; otherwise a loading card shows.
	loading bool
}

// diagramStateFor returns the persistent inline viewer motion for a diagram
// source, creating it at fit zoom.
func (a *App) diagramStateFor(code string) *diagramMotion {
	if a.diagramStates == nil {
		a.diagramStates = make(map[string]*diagramMotion)
	}
	m := a.diagramStates[code]
	if m == nil {
		m = &diagramMotion{zoom: 1}
		a.diagramStates[code] = m
	}
	return m
}

func (a *App) bumpDiagram() {
	if a.diagramEpoch != nil {
		a.diagramEpoch.Set(a.diagramEpoch.Peek() + 1)
	}
}

// isFullDiagramMotion reports whether m is the open full-screen viewer's
// motion rather than an inline diagram's.
func (a *App) isFullDiagramMotion(m *diagramMotion) bool {
	return m != nil && a.diagramFullOpen != nil && a.diagramFullOpen.Peek() && m == &a.diagramFull.motion
}

// measureFullStage updates a full-screen motion's viewport from the stage's
// laid-out box. A stage that has not been laid out yet keeps its initial
// window-derived budget.
func (a *App) measureFullStage(m *diagramMotion) {
	if !a.isFullDiagramMotion(m) {
		return
	}
	if b := a.diagramFull.stage.Bounds(); b.W > 0 && b.H > 0 {
		if m.vw != b.W || m.vh != b.H {
			m.vw, m.vh = b.W, b.H
			// The right pane is the fit canvas, so a first layout or a
			// resize re-fits the base size to it (zoom stays relative).
			a.refitFullDiagram(m)
		}
		m.clamp()
	}
}

// fullDiagramBudget is the canvas a full-screen fit may use: the measured
// right preview pane while the dialog is laid out, else a conservative window
// budget for one half of the split that leaves room for the panel padding,
// header and divider.
func (a *App) fullDiagramBudget() (float32, float32) {
	if b := a.diagramFull.stage.Bounds(); b.W >= 120 && b.H >= 80 {
		return b.W, b.H
	}
	maxW, maxH := float32(0), float32(0)
	if a.ctx != nil {
		size := a.ctx.Size().Peek()
		maxW = (size.Width*0.96-24-8)/2 - 8
		maxH = size.Height*0.94 - 96
	}
	if maxW < 120 || maxH < 80 {
		size := a.editor.Size().Peek()
		maxW, maxH = size.Width/2-48, size.Height-96
	}
	if maxW < 120 {
		maxW = 120
	}
	if maxH < 80 {
		maxH = 80
	}
	return maxW, maxH
}

// refitFullDiagram recomputes the full-screen viewer's fitted base size from
// the current stage, so Fit after a resize lands on the whole canvas.
func (a *App) refitFullDiagram(m *diagramMotion) {
	if !a.isFullDiagramMotion(m) || a.diagramFull.view.status != diagramReady {
		return
	}
	maxW, maxH := a.fullDiagramBudget()
	if w, h := diagramFitFull(a.diagramFull.view.width, a.diagramFull.view.height, maxW, maxH); w > 0 && h > 0 {
		m.iw, m.ih = w, h
	}
}

func (a *App) zoomDiagramMotion(m *diagramMotion, factor float32) {
	a.measureFullStage(m)
	m.zoomBy(factor)
	a.diagramMotionChanged(m)
}

// zoomDiagramMotionAt zooms around a local viewport point, used by wheel and
// pinch gestures over the picture.
func (a *App) zoomDiagramMotionAt(m *diagramMotion, factor, x, y float32) {
	a.measureFullStage(m)
	m.zoomAt(factor, x, y)
	a.diagramMotionChanged(m)
}

func (a *App) panDiagramMotion(m *diagramMotion, dx, dy float32) {
	a.measureFullStage(m)
	if m.panBy(dx, dy) {
		a.bumpDiagram()
	}
}

// diagramMotionChanged applies a zoom/pan change. The full-screen viewer only
// re-renders its derived transform; an inline zoom also changes the block's
// visible height, which Apply rebuilds without touching source, selection or
// undo history.
func (a *App) diagramMotionChanged(m *diagramMotion) {
	if a.isFullDiagramMotion(m) {
		a.bumpDiagram()
		return
	}
	a.Apply()
	a.bumpDiagram()
}

func (a *App) resetDiagramMotion(m *diagramMotion) {
	if a.isFullDiagramMotion(m) {
		a.measureFullStage(m)
		a.refitFullDiagram(m)
	}
	m.zoom = 1
	m.panX, m.panY = 0, 0
	a.diagramMotionChanged(m)
}

// toggleFullDiagramZoom swaps between the fitted view and a 2x zoom at the
// double-clicked point.
func (a *App) toggleFullDiagramZoom(m *diagramMotion, x, y float32) {
	if !a.isFullDiagramMotion(m) {
		return
	}
	a.measureFullStage(m)
	if m.zoom > 1.001 {
		a.resetDiagramMotion(m)
		return
	}
	a.zoomDiagramMotionAt(m, diagramDoubleClickZoom, x, y)
}

func zoomPercent(zoom float32) string {
	return fmt.Sprintf("%d%%", int(zoom*100+0.5))
}

// revealDiagramAt puts the caret at the hidden block's start, revealing its
// source below the still-visible preview.
func (a *App) revealDiagramAt(offset int) {
	a.st.SetSelections(editor.Selection{Anchor: offset, Head: offset})
	a.Apply()
	if a.mounted {
		a.editor.Focus()
	}
}

// openDiagramFullscreenBlock captures the current ready view into the modal
// split viewer with a fresh fit zoom. The left editor is a second MyGo State
// over the document's one Buffer, with replacements hiding every line outside
// the fenced block, so edits land in the real Markdown source and share its
// undo history without a second document model. The right preview uses the
// existing asynchronous loader under its own slot.
func (a *App) openDiagramFullscreenBlock(d projection.Diagram, label string, view diagramView) {
	a.diagramFull = diagramFullState{}
	st := &a.diagramFull
	snap := a.doc.Buffer().Snapshot()
	st.preview = ui.NewSignal[uint64](0)
	st.code, st.label, st.view = d.Code, label, view
	st.source = &editor.State{
		Buffer:         a.doc.Buffer(),
		Font:           editor.Font{Size: 13},
		SoftWrap:       true,
		LineNumbers:    editor.LineNumbersOff,
		NoFolding:      true,
		NoStickyScroll: true,
		Label:          a.t("Mermaid source"),
		Theme:          a.editorTheme(),
		// Match the main editor's pre-upgrade invisible-character display and
		// smooth caret (MyGo snaps the caret under Reduce Motion).
		NoInvisibleCharacters: true,
		SmoothCaret:           true,
	}
	st.source.OnInput = func(ev editor.InputEvent) bool { return a.diagramFullSourceInput(ev) }
	st.source.SetReplacements(diagramFullSourceReplacements(d.Start, d.End, snap))
	start := max(0, min(d.Start, snap.Len()))
	st.source.SetSelections(editor.Selection{Anchor: start, Head: start})
	maxW, maxH := a.fullDiagramBudget()
	m := newDiagramMotion()
	m.iw, m.ih = diagramFitFull(view.width, view.height, maxW, maxH)
	m.vw, m.vh = maxW, maxH
	st.motion = m
	a.bumpDiagram()
	if a.diagramFullOpen != nil {
		a.diagramFullOpen.Set(true)
	}
}

// diagramFullSourceInput guards the source pane's window edges without
// consuming typing keys. Returning true for a typing key would tell the
// platform the key was handled and suppress text input on macOS/Windows, so
// only selection scoping and boundary-crossing commands are intercepted here.
func (a *App) diagramFullSourceInput(ev editor.InputEvent) bool {
	st := &a.diagramFull
	if st.source == nil {
		return false
	}
	switch ev.Kind {
	case editor.InputCommand:
		a.clampDiagramFullSelections(st)
		if ev.Text == "selectAll" {
			a.selectDiagramFullWindow(st)
			return true
		}
		if a.diagramFullEmptyHidden(st) {
			// Once the visible window is empty, every ordinary command
			// would act on the hidden line next to the collapsed caret;
			// only insertion and history commands stay safe.
			return !diagramFullEmptyHiddenCommandAllowed(ev.Text)
		}
		if ev.Text == "delete" {
			// The Edit menu's delete is a Backspace: block it at the hidden
			// leading edge, where it would consume a hidden newline.
			return a.diagramFullAtHiddenStart(st)
		}
		return false
	case editor.InputKeyDown:
		a.clampDiagramFullSelections(st)
		if ev.Key == ui.KeyA && ev.Mods == ui.Cmd {
			a.selectDiagramFullWindow(st)
			return true
		}
		if a.diagramFullEmptyHidden(st) {
			return !diagramFullEmptyHiddenKeyAllowed(ev)
		}
	default:
		return false
	}
	return a.diagramFullEdgeCommand(st, ev)
}

// diagramFullEdgeCommand blocks the ordinary key chords of edge commands that
// MyGo implements over full buffer lines and would otherwise cross from the
// visible window into a hidden leading/trailing line (deleting the separator,
// joining or moving with a hidden line). It never consumes plain typing keys.
func (a *App) diagramFullEdgeCommand(st *diagramFullState, ev editor.InputEvent) bool {
	snap := a.doc.Buffer().Snapshot()
	w := diagramFullWindowOf(st.source, snap)
	sels := st.source.Selections()
	if len(sels) == 0 {
		return false
	}
	emptyAt := func(pos int, start bool) bool {
		for _, s := range sels {
			if !s.Empty() {
				continue
			}
			if start && s.Head <= pos || !start && s.Head >= pos {
				return true
			}
		}
		return false
	}
	touchesLine := func(line int) bool {
		for _, s := range sels {
			a, h := snap.LineOf(s.Start()), snap.LineOf(s.End())
			if min(a, h) <= line && line <= max(a, h) {
				return true
			}
		}
		return false
	}
	windowsVisible := w.end > w.start
	firstLine, lastLine := -1, -1
	if windowsVisible {
		firstLine, lastLine = snap.LineOf(w.start), snap.LineOf(w.end-1)
	}
	isMac := ui.Cmd == ui.Super
	switch ev.Key {
	case ui.KeyBackspace:
		// Every Backspace chord in the default bindings deletes backward.
		return emptyAt(w.minCaret, true)
	case ui.KeyDelete:
		// Shift+Delete is Cut on PC; the other Delete chords delete forward.
		if ev.Mods == ui.Shift && !isMac {
			return false
		}
		return emptyAt(w.maxCaret, false)
	case ui.KeyH:
		if isMac && ev.Mods == ui.Ctrl {
			return emptyAt(w.minCaret, true)
		}
	case ui.KeyW:
		if isMac && ev.Mods == ui.Ctrl {
			return emptyAt(w.minCaret, true)
		}
	case ui.KeyK:
		if isMac && ev.Mods == ui.Ctrl {
			return emptyAt(w.maxCaret, false)
		}
	case ui.KeyUp:
		return windowsVisible && ev.Mods == ui.Alt && w.hasLead && touchesLine(firstLine)
	case ui.KeyDown:
		return windowsVisible && ev.Mods == ui.Alt && w.hasTail && touchesLine(lastLine)
	case ui.KeyJ:
		return windowsVisible && ev.Mods == ui.Ctrl && w.hasTail && touchesLine(lastLine)
	}
	return false
}

// diagramFullEmptyHidden reports whether the visible source window is empty
// while hidden prefix or tail bytes still surround it. In that state MyGo's
// ordinary clipboard and line commands would act on the hidden line next to
// the collapsed caret, so the handler blocks all non-insertion commands until
// typing, paste or undo restores visible bytes.
func (a *App) diagramFullEmptyHidden(st *diagramFullState) bool {
	if st.source == nil {
		return false
	}
	w := diagramFullWindowOf(st.source, a.doc.Buffer().Snapshot())
	return w.start == w.end && (w.hasLead || w.hasTail)
}

// diagramFullEmptyHiddenKeyAllowed lists the source-editor key chords that are
// safe while the visible window is empty with hidden neighbors: typing keys
// (the platform delivers the character as text input), navigation, paste,
// undo/redo, plain newline/tab insertion and Escape/close. Everything else,
// especially copy/cut/delete and line commands, is consumed (blocked).
func diagramFullEmptyHiddenKeyAllowed(ev editor.InputEvent) bool {
	if diagramFullTypingKey(ev) {
		return true
	}
	isMac := ui.Cmd == ui.Super
	switch ev.Key {
	case ui.KeyLeft, ui.KeyRight, ui.KeyHome, ui.KeyEnd, ui.KeyPageUp, ui.KeyPageDown:
		return true
	case ui.KeyUp, ui.KeyDown:
		// Alt+Up/Down are MoveLines/DuplicateLines in the default keymap.
		return ev.Mods&ui.Alt == 0
	case ui.KeyEscape:
		return true
	case ui.KeyEnter:
		return ev.Mods == 0 || ev.Mods == ui.Shift
	case ui.KeyTab:
		return ev.Mods == 0
	case ui.KeyZ:
		return ev.Mods == ui.Cmd || ev.Mods == (ui.Cmd|ui.Shift)
	case ui.KeyY:
		return !isMac && ev.Mods == ui.Cmd
	case ui.KeyV:
		return ev.Mods == ui.Cmd
	case ui.KeyInsert:
		return !isMac && ev.Mods == ui.Shift
	}
	return false
}

// diagramFullTypingKey mirrors MyGo's engine typingKey classification: a key
// that types a character with at most Shift/Alt held. Letting these through
// keeps platform text insertion working on macOS and Windows.
func diagramFullTypingKey(ev editor.InputEvent) bool {
	if ev.Mods&^(ui.Shift|ui.Alt) != 0 {
		return false
	}
	switch ev.Key {
	case ui.KeyUnknown, ui.KeySpace, ui.KeyMinus, ui.KeyEqual, ui.KeyComma, ui.KeyPeriod, ui.KeySlash,
		ui.KeySemicolon, ui.KeyQuote, ui.KeyBracketLeft, ui.KeyBracketRight, ui.KeyBackslash, ui.KeyBackquote:
		return true
	}
	return ev.Key >= ui.Key0 && ev.Key <= ui.Key9 || ev.Key >= ui.KeyA && ev.Key <= ui.KeyZ
}

func diagramFullEmptyHiddenCommandAllowed(name string) bool {
	switch name {
	case "paste", "pasteAndMatchStyle", "undo", "redo":
		return true
	}
	return false
}

func (a *App) diagramFullAtHiddenStart(st *diagramFullState) bool {
	snap := a.doc.Buffer().Snapshot()
	w := diagramFullWindowOf(st.source, snap)
	for _, s := range st.source.Selections() {
		if s.Empty() && s.Head <= w.minCaret {
			return true
		}
	}
	return false
}

// selectDiagramFullWindow selects only the visible fenced block bytes inside
// the editable bounds, so Select All cannot copy or delete hidden text.
func (a *App) selectDiagramFullWindow(st *diagramFullState) {
	snap := a.doc.Buffer().Snapshot()
	w := diagramFullWindowOf(st.source, snap)
	st.source.SetSelections(editor.Selection{Anchor: w.start, Head: w.maxCaret})
}

// diagramFullSourceReplacements hides all source outside [start, end) with
// empty full-line replacements labelled so sync can recover the window after
// edits. A final line without a newline cannot be hidden whole by MyGo's
// replacedLines; its content is hidden with a single-line replacement, leaving
// at most one blank row at the bottom of the source pane (see ADR 0024).
func diagramFullSourceReplacements(start, end int, snap editor.Snapshot) []editor.Replacement {
	n := snap.Len()
	start = max(0, min(start, n))
	end = max(start, min(end, n))
	reps := make([]editor.Replacement, 0, 3)
	if start > 0 {
		reps = append(reps, editor.Replacement{Start: 0, End: start, Label: diagramFullLeadLabel})
	}
	if end < n {
		last := snap.LineCount() - 1
		lastStart := snap.LineStart(last)
		hide := end
		if lastStart > hide {
			reps = append(reps, editor.Replacement{Start: hide, End: lastStart, Label: diagramFullTailLabel})
			hide = lastStart
		}
		if n > hide {
			reps = append(reps, editor.Replacement{Start: hide, End: n, Label: diagramFullTailLabel})
		}
	}
	return reps
}

// diagramFullWindow is the visible source window recovered from the moved
// labelled replacements: bytes [start, end) show, carets/selections are
// clamped to [minCaret, maxCaret]. When a hidden trailing line follows the
// window's newline, maxCaret is end-1 (the last visible line's end before its
// newline), so no caret can sit on the hidden line start; at EOF maxCaret is
// the buffer length.
type diagramFullWindow struct {
	start, end         int
	minCaret, maxCaret int
	hasLead, hasTail   bool
}

func diagramFullWindowOf(source *editor.State, snap editor.Snapshot) diagramFullWindow {
	start, end := 0, snap.Len()
	lead, tail := false, false
	for _, r := range source.Replacements() {
		switch r.Label {
		case diagramFullLeadLabel:
			if !lead || r.End > start {
				start = r.End
			}
			lead = true
		case diagramFullTailLabel:
			if !tail || r.Start < end {
				end = r.Start
			}
			tail = true
		}
	}
	if !lead {
		start = 0
	}
	if !tail {
		end = snap.Len()
	}
	start = max(0, min(start, snap.Len()))
	end = max(start, min(end, snap.Len()))
	w := diagramFullWindow{
		start: start, end: end, minCaret: start, maxCaret: end,
		hasLead: lead, hasTail: tail,
	}
	if tail && end > start && snap.Slice(end-1, end) == "\n" {
		w.maxCaret = end - 1
	}
	if w.maxCaret < w.minCaret {
		w.maxCaret = w.minCaret
	}
	return w
}

func diagramFullWindowRange(source *editor.State, snap editor.Snapshot) (start, end int) {
	w := diagramFullWindowOf(source, snap)
	return w.start, w.end
}

// clampDiagramFullSelections keeps every selection (primary and additional
// carets) inside the editable window bounds. It is used after editor
// selection changes and before commands that copy or delete bytes.
func (a *App) clampDiagramFullSelections(st *diagramFullState) {
	if st.source == nil {
		return
	}
	snap := a.doc.Buffer().Snapshot()
	w := diagramFullWindowOf(st.source, snap)
	sels := st.source.Selections()
	if len(sels) == 0 {
		return
	}
	out := make([]editor.Selection, len(sels))
	changed := false
	for i, s := range sels {
		anchor := max(w.minCaret, min(s.Anchor, w.maxCaret))
		head := max(w.minCaret, min(s.Head, w.maxCaret))
		out[i] = editor.Selection{Anchor: anchor, Head: head}
		if anchor != s.Anchor || head != s.Head {
			changed = true
		}
	}
	if changed {
		st.source.SetSelections(out...)
	}
}

func diagramFullSelectionsEqual(a, b []editor.Selection) bool {
	return slices.Equal(a, b)
}

// diagramFullCodeForWindow inspects the parsed whole document (preserving
// list/quote container context that a standalone window slice would lose)
// and returns a closed, non-empty Mermaid block whose complete source lines
// lie inside [start, end). Broken, renamed, open or empty fences and blocks
// extending into hidden text stay unavailable; the source is never rewritten.
func diagramFullCodeForWindow(doc *markdown.Doc, start, end int) (string, *diagramError) {
	src := doc.Src()
	for _, n := range doc.Nodes() {
		if n.Kind != markdown.CodeBlock || !n.IsMermaid() || n.Open || strings.TrimSpace(n.Code) == "" {
			continue
		}
		first := doc.LineOf(n.Start)
		last := doc.LineOf(max(n.Start, n.End-1))
		lineStart := doc.LineStart(first)
		lineEnd := min(doc.LineEnd(last)+1, len(src))
		if lineStart >= start && lineEnd <= end {
			return n.Code, nil
		}
	}
	return "", &diagramError{Code: diagramFullFenceCode}
}

// diagramFullLabel names a ready diagram for assistive technology.
func (a *App) diagramFullLabel(view diagramView) string {
	if kind := strings.TrimSpace(view.kind); kind != "" {
		return a.tf("Mermaid %s diagram", kind)
	}
	return a.t("Mermaid diagram")
}

func diagramFullViewEqual(a, b diagramView) bool {
	if a.status != b.status || a.svg != b.svg || a.width != b.width || a.height != b.height ||
		a.kind != b.kind || a.bytes != b.bytes {
		return false
	}
	if a.err == nil || b.err == nil {
		return a.err == nil && b.err == nil
	}
	return *a.err == *b.err
}

func (a *App) setDiagramFullPreview(st *diagramFullState, view diagramView, label string, loading bool) {
	changed := !diagramFullViewEqual(st.view, view) || st.label != label || st.loading != loading
	st.view, st.label, st.loading = view, label, loading
	if changed && st.preview != nil {
		st.preview.Set(st.preview.Peek() + 1)
	}
}

// syncDiagramFullPreview reads the left editor's current visible window,
// updates its hidden-edge replacements, extracts the Mermaid code and asks the
// shared loader for its render. A cached ready result shows immediately; while
// a new code renders, the last ready preview stays visible with a Rendering
// indicator; a failure replaces it with a stable error card. Results belong to
// the code requested now, so stale async renders are never shown.
func (a *App) syncDiagramFullPreview() {
	if !a.mounted || a.diagramFullOpen == nil || !a.diagramFullOpen.Peek() {
		return
	}
	st := &a.diagramFull
	if st.source == nil || st.preview == nil {
		return
	}
	snap := a.doc.Buffer().Snapshot()
	w := diagramFullWindowOf(st.source, snap)
	st.source.SetReplacements(diagramFullSourceReplacements(w.start, w.end, snap))
	a.clampDiagramFullSelections(st)
	code, derr := diagramFullCodeForWindow(a.ensureParsed(), w.start, w.end)
	if derr != nil {
		a.setDiagramFullPreview(st, diagramView{status: diagramFailed, err: derr}, a.t("Mermaid diagram"), false)
		return
	}
	theme := a.diagramTheme()
	view := a.mermaid.request(code, theme, theme.FontFamily, diagramFullSlot)
	switch view.status {
	case diagramReady:
		st.code = code
		maxW, maxH := a.fullDiagramBudget()
		if w, h := diagramFitFull(view.width, view.height, maxW, maxH); w > 0 && h > 0 {
			st.motion.iw, st.motion.ih = w, h
			st.motion.clamp()
		}
		a.setDiagramFullPreview(st, view, a.diagramFullLabel(view), false)
	case diagramLoading:
		if st.view.status == diagramReady {
			// Keep the last valid picture, marked as stale by the header's
			// Rendering indicator, until the latest render lands.
			a.setDiagramFullPreview(st, st.view, st.label, true)
		} else {
			a.setDiagramFullPreview(st, view, st.label, true)
		}
	case diagramFailed:
		a.setDiagramFullPreview(st, view, a.t("Mermaid diagram"), false)
	}
}

// diagramBlock builds the preview block for one descriptor. The block sits
// Above the opening fence line: the spike measured that Below splits the fence
// from its body when the source shows. While hidden it is not interactive, so
// a press falls through to the text at the block's start; while revealed it is
// interactive and carries a shield, so a press on the diagram does not put the
// caret into the fence's info string.
func (a *App) diagramBlock(d projection.Diagram, view diagramView,
	heights map[int]float32, codeHeights map[string]float32) editor.Block {
	width, height := float32(0), float32(0)
	baseW, baseH := float32(0), float32(0)
	if view.status == diagramReady {
		baseW, baseH = diagramFitTo(view.width, view.height, a.diagramViewportHeight(), a.diagramColumnWidth())
		motion := a.diagramStateFor(d.Code)
		motion.iw, motion.ih = baseW, baseH
		motion.clamp()
		column := a.diagramColumnWidth()
		// Inline zoom grows the block height instead of cropping the diagram
		// inside a fixed-height keyhole. Only a zoomed diagram wider than the
		// editor column is clipped sideways, where it can be dragged to pan.
		width, height = baseW*motion.zoom, baseH*motion.zoom
		if width > column {
			width = column
		}
		motion.vw, motion.vh = width, height
		motion.clamp()
	}
	label := a.t("Mermaid diagram")
	if view.status == diagramReady && strings.TrimSpace(view.kind) != "" {
		label = a.tf("Mermaid %s diagram", strings.TrimSpace(view.kind))
	}
	blockHeight := diagramPlaceholderHeight
	switch view.status {
	case diagramReady:
		blockHeight = height
		if blockHeight <= 0 {
			blockHeight = diagramPlaceholderHeight
		}
		heights[d.Line], codeHeights[d.Code] = blockHeight, blockHeight
	case diagramFailed:
		blockHeight = diagramErrorHeight
	default:
		// Keep the previous render's height until the new one is ready, so
		// typing under a visible diagram does not collapse the page. The line
		// finds it after an edit; the code finds it after a move.
		previous, ok := a.diagramHeights[d.Line]
		if !ok {
			previous, ok = a.diagramCodeHeights[d.Code]
		}
		if ok && previous > 0 {
			blockHeight = previous
			heights[d.Line], codeHeights[d.Code] = previous, previous
		}
	}
	errText, hint, cardName := "", "", ""
	if view.status == diagramFailed {
		errText = a.diagramFailureText(view.err)
		cardName = a.t("Mermaid diagram error")
		if !d.Revealed {
			hint = a.t("Press the diagram to edit the source")
		}
	}
	if view.status == diagramLoading {
		cardName = a.t("Mermaid diagram rendering")
	}
	revealed := d.Revealed
	// A ready diagram is interactive even while its source is hidden so its
	// zoom/pan/full-screen controls work; a press on the picture itself still
	// reveals the source in one click. Loading/error cards keep the old
	// fall-through behavior until revealed.
	interactive := revealed || view.status == diagramReady
	return editor.Block{
		Line:        d.Line,
		Above:       true,
		Height:      blockHeight,
		Label:       label,
		Interactive: interactive,
		Content: func(e ui.Element, _ editor.Block) {
			a.drawDiagram(e, view, revealed, baseW, baseH, width, height, errText, hint, cardName, d, label)
		},
	}
}

// diagramFailureKeepsSourceHidden reports whether a failure is one the card
// explains while the source stays one press away: a syntax error or a diagram
// the renderer does not support. Any other failure falls back to showing the
// source below the card, so the block is editable at once and never blank.
func diagramFailureKeepsSourceHidden(err *diagramError) bool {
	if err == nil {
		return false
	}
	switch err.Code {
	case mermaid.CodeSyntax, mermaid.CodeUnsupportedDiagram:
		return true
	}
	return false
}

// revealFailedSources drops the whole-block replacement of a diagram whose
// renderer failed in a way a card cannot explain, so the source shows below
// the card. It returns the replacements without that block's range.
func revealFailedSources(res *projection.Result, revealed []bool) {
	if len(revealed) == 0 {
		return
	}
	kept := res.Replacements[:0]
	for _, r := range res.Replacements {
		drop := false
		for i, d := range res.Diagrams {
			if revealed[i] && r.Start == d.Start && r.End == d.End {
				drop = true
				break
			}
		}
		if !drop {
			kept = append(kept, r)
		}
	}
	res.Replacements = kept
}

// drawDiagram draws the block's face: the parsed SVG, a stable placeholder or
// a compact error card, and, only while the source is revealed, a shield that
// keeps a press on the diagram from moving the caret into the fence line.
// Content runs on every SetBlocks, so it allocates elements only: it never
// renders or parses.
func (a *App) drawDiagram(e ui.Element, view diagramView, revealed bool,
	baseW, baseH, width, height float32, errText, hint, cardName string, d projection.Diagram, label string) {
	if cardName != "" {
		e.Role(ui.RoleGroup).Label(cardName)
	} else if view.status == diagramReady {
		// The outer block is a named group so its zoom/full-screen buttons
		// stay in the accessibility tree; the picture itself is a named
		// image inside it.
		e.Role(ui.RoleGroup).Label(label)
	}
	e.Style(diagramRow).Children(func() {
		if view.status == diagramReady && view.svg != nil && width > 0 && height > 0 {
			// The stage spans the text column so the controls sit in its corner
			// instead of covering a narrow, tall diagram; its height stays the
			// fitted diagram height.
			motion := a.diagramStateFor(d.Code)
			ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(height), s.Position(s.Relative), s.Overflow(s.Clip))).Children(func() {
				ui.Row().Style(diagramInlineStage).Children(func() {
					a.diagramViewport(view, motion, baseW, baseH, width, height, false, d.Start, label)
				})
				a.diagramControls(motion, a.t("Mermaid diagram"), diagramControlsOverlay, func() {
					a.openDiagramFullscreenBlock(d, label, view)
				})
			})
			return
		}
		if revealed {
			ui.Box().Style(diagramShield).OnPointer(func(ui.PointerEvent) {})
		}
		switch view.status {
		case diagramReady:
			ui.Box().Style(diagramPlaceholderCard).Children(func() {
				ui.Text(a.t("Rendering Mermaid diagram…")).Style(diagramMutedText)
			})
		case diagramFailed:
			ui.Box().Style(diagramErrorCard).Children(func() {
				ui.Text(errText).Style(diagramErrorText)
				if hint != "" {
					ui.Text(hint).Style(diagramMutedText)
				}
			})
		default:
			ui.Box().Style(diagramPlaceholderCard).Children(func() {
				ui.Text(a.t("Rendering Mermaid diagram…")).Style(diagramMutedText)
			})
		}
	})
}

// diagramFullViewportKey runs the viewer's keyboard gestures only while the
// preview viewport itself has the keyboard focus (clicking it focuses it), so
// the source editor keeps all typing keys, including +, -, 0 and =.
func (a *App) diagramFullViewportKey(m *diagramMotion, k ui.KeyEvent) bool {
	switch {
	case k.Key == ui.KeyEqual && (k.Mods == 0 || k.Mods == ui.Shift):
		a.zoomDiagramMotion(m, diagramZoomStep)
	case k.Key == ui.KeyMinus && k.Mods == 0:
		a.zoomDiagramMotion(m, 1/diagramZoomStep)
	case k.Key == ui.Key0 && k.Mods == 0:
		a.resetDiagramMotion(m)
	case k.Key == ui.KeyLeft && k.Mods == 0:
		a.panDiagramMotion(m, diagramPanStep, 0)
	case k.Key == ui.KeyRight && k.Mods == 0:
		a.panDiagramMotion(m, -diagramPanStep, 0)
	case k.Key == ui.KeyUp && k.Mods == 0:
		a.panDiagramMotion(m, 0, diagramPanStep)
	case k.Key == ui.KeyDown && k.Mods == 0:
		a.panDiagramMotion(m, 0, -diagramPanStep)
	default:
		return false
	}
	return true
}

// diagramViewport builds the clipped, pannable picture surface. baseW/baseH
// is the fitted image size at zoom 1; viewW/viewH is the visible inline
// window, while full fills the modal stage and pans inside it. It consumes a
// drag to pan, Ctrl/Cmd+wheel (or pinch) to zoom around the pointer, and a
// plain release as the one-click source reveal when revealAt is non-negative.
func (a *App) diagramViewport(view diagramView, motion *diagramMotion, baseW, baseH, viewW, viewH float32,
	full bool, revealAt int, label string) ui.Element {
	if !full {
		motion.vw, motion.vh = viewW, viewH
		motion.clamp()
	}
	var viewport ui.Element
	if full {
		viewport = ui.Box().Style(diagramFullViewport)
	} else {
		viewport = ui.Box().Style(s.Of(diagramViewport, s.Width(viewW), s.Height(viewH)))
	}
	if label != "" {
		viewport = viewport.Role(ui.RoleImage).Label(label)
	}
	if full {
		// The preview takes focus on a press, and its OnKey handles viewer
		// shortcuts there; no modal-wide overlay consumes typing keys.
		viewport = viewport.Focusable().OnKey(func(k ui.KeyEvent) bool {
			return a.diagramFullViewportKey(motion, k)
		})
	}
	motion.viewport = viewport
	var dragging, moved bool
	var start ui.Point
	var startPanX, startPanY float32
	var clicks int
	viewport.OnPointer(func(ev ui.PointerEvent) {
		if full {
			a.measureFullStage(motion)
		}
		if ev.Button != 0 {
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			dragging, moved = true, false
			clicks = ev.Clicks
			start = ev.Window
			startPanX, startPanY = motion.panX, motion.panY
		case ui.PointerMove:
			if !dragging {
				return
			}
			dx, dy := ev.Window.X-start.X, ev.Window.Y-start.Y
			if !moved && dx*dx+dy*dy > 9 {
				moved = true
			}
			if !moved {
				return
			}
			bx, by := motion.panX, motion.panY
			motion.panX, motion.panY = startPanX+dx, startPanY+dy
			motion.clamp()
			if motion.panX != bx || motion.panY != by {
				a.bumpDiagram()
			}
		case ui.PointerRelease:
			if !dragging {
				return
			}
			dragging = false
			if !moved {
				if full && clicks >= 2 {
					a.toggleFullDiagramZoom(motion, ev.X, ev.Y)
				} else if revealAt >= 0 {
					a.revealDiagramAt(revealAt)
				}
			}
			moved = false
			clicks = 0
		case ui.PointerCancel:
			dragging, moved = false, false
			clicks = 0
		}
	})
	viewport.OnScroll(func(ev ui.ScrollEvent) bool {
		dx, dy := ev.Distance()
		if full {
			a.measureFullStage(motion)
			if ev.Mods&(ui.Ctrl|ui.Cmd) != 0 {
				if dy == 0 {
					return true
				}
				if dy < 0 {
					a.zoomDiagramMotionAt(motion, diagramZoomStep, ev.X, ev.Y)
				} else {
					a.zoomDiagramMotionAt(motion, 1/diagramZoomStep, ev.X, ev.Y)
				}
				return true
			}
			if ev.Mods&ui.Shift != 0 && dx == 0 {
				dx, dy = dy, 0
			}
			if dx != 0 || dy != 0 {
				a.panDiagramMotion(motion, -dx, -dy)
			}
			return true
		}
		if ev.Mods&(ui.Ctrl|ui.Cmd) == 0 {
			return false
		}
		if dy == 0 {
			return false
		}
		if dy < 0 {
			a.zoomDiagramMotionAt(motion, diagramZoomStep, ev.X, ev.Y)
		} else {
			a.zoomDiagramMotionAt(motion, 1/diagramZoomStep, ev.X, ev.Y)
		}
		return true
	})
	viewport.OnPinch(func(pn ui.Pinch) {
		if pn.Scale == 0 || pn.Scale == 1 {
			return
		}
		a.zoomDiagramMotionAt(motion, pn.Scale, pn.X, pn.Y)
	})
	viewport.OnHover(func(in bool) {
		if in {
			a.hoverDiagram = motion
		} else if a.hoverDiagram == motion {
			a.hoverDiagram = nil
		}
	})
	viewport.Children(func() {
		ui.Image(view.svg).Style(s.Of(
			s.Width(func() float32 {
				a.diagramEpoch.Get()
				w, _, _ := diagramImageRaster(motion.zoom, baseW, baseH, a.diagramRasterScale())
				return w
			}),
			s.Height(func() float32 {
				a.diagramEpoch.Get()
				_, h, _ := diagramImageRaster(motion.zoom, baseW, baseH, a.diagramRasterScale())
				return h
			}),
			s.Pose(func() s.Transform {
				a.diagramEpoch.Get()
				_, _, residual := diagramImageRaster(motion.zoom, baseW, baseH, a.diagramRasterScale())
				return s.Transform{X: motion.panX, Y: motion.panY, Scale: residual}
			}),
		))
	})
	return viewport
}

// diagramControls overlays the inline zoom controls or fills a full-screen
// header. fullscreen is nil in the modal, where the caller adds its own Close
// button.
func (a *App) diagramControls(motion *diagramMotion, scope string, style s.Attr, fullscreen func()) {
	ui.Row().Style(style).Children(func() {
		a.diagramControlButton(a.tf("Zoom out %s", scope), "−", func() {
			a.zoomDiagramMotion(motion, 1/diagramZoomStep)
		})
		ui.Text(func() string {
			a.diagramEpoch.Get()
			return zoomPercent(motion.zoom)
		}).Style(diagramControlText)
		a.diagramControlButton(a.tf("Zoom in %s", scope), "+", func() {
			a.zoomDiagramMotion(motion, diagramZoomStep)
		})
		a.diagramControlButton(a.tf("Reset %s zoom", scope), a.t("Fit"), func() {
			a.resetDiagramMotion(motion)
		})
		if fullscreen != nil {
			a.diagramControlButton(a.tf("Open %s full screen", scope), "⤢", fullscreen)
		}
	})
}

func (a *App) diagramControlButton(name, text string, fn func()) {
	ui.Box().Style(diagramControlButtonStyle).Role(ui.RoleButton).Label(name).
		Tooltip(name).KeepFocus().OnClick(fn).Children(func() {
		ui.Text(text).Style(diagramControlText)
	})
}

// diagramFullSourceMenu is the full-screen source pane's context menu. It
// offers only the guarded editing items, routed through the same clamping and
// empty-window boundaries as the key chords; Cut/Copy become no-ops when the
// visible window is empty over hidden neighbors, and line/transform commands
// that MyGo runs over full buffer lines are not offered.
func (a *App) diagramFullSourceMenu(m *ui.Menu) {
	st := &a.diagramFull
	if st.source == nil {
		return
	}
	run := func(cmd editor.Command) func() {
		return func() {
			ui.Untrack(func() struct{} {
				a.clampDiagramFullSelections(st)
				if (cmd == editor.Cut || cmd == editor.Copy) && a.diagramFullEmptyHidden(st) {
					return struct{}{}
				}
				st.source.Run(cmd)
				return struct{}{}
			})
		}
	}
	m.Item(a.t("Cut")).Shortcut(ui.Cmd, ui.KeyX).OnClick(run(editor.Cut))
	m.Item(a.t("Copy")).Shortcut(ui.Cmd, ui.KeyC).OnClick(run(editor.Copy))
	m.Item(a.t("Paste")).Shortcut(ui.Cmd, ui.KeyV).OnClick(run(editor.Paste))
	m.Separator()
	m.Item(a.t("Select All")).Shortcut(ui.Cmd, ui.KeyA).OnClick(func() {
		ui.Untrack(func() struct{} {
			a.selectDiagramFullWindow(st)
			return struct{}{}
		})
	})
}

// setDiagramFullSourceAccess installs a beta.16 AccessText callback on the
// source editor root that reports only the visible window and its selection
// as the accessible value. AccessText takes the place of the editor's own
// text input access info, and its callback runs when assistive technology
// reads the window, so a Value binding alone cannot exclude hidden bytes.
// The callback keeps the element's placeholder, converts the byte selection
// to rune offsets of the visible window, and clears Runs/Lines so no stale
// line layout from the full buffer is exposed.
func (a *App) setDiagramFullSourceAccess(el ui.Element, st *diagramFullState) {
	el.AccessText(func(t *ui.AccessText) {
		if st.source == nil {
			return
		}
		snap := a.doc.Buffer().Snapshot()
		win := diagramFullWindowOf(st.source, snap)
		value := snap.Slice(win.start, win.end)
		sel := st.source.Selection()
		start := max(0, min(sel.Start(), win.end)-win.start)
		end := max(start, min(sel.End(), win.end)-win.start)
		start = min(start, len(value))
		end = min(end, len(value))
		t.Value = value
		t.SelStart = utf8.RuneCountInString(value[:start])
		t.SelEnd = utf8.RuneCountInString(value[:end])
		t.Runs = nil
		t.Lines = nil
	})
}

// drawDiagramFullscreen builds the modal full-screen viewer each time it
// opens: a header with zoom controls and Close, then a left/right split whose
// left pane edits the fenced block's source in the document buffer and whose
// right pane renders it live. The preview is rebuilt by a preview signal while
// the source editor and pane layout stay mounted. Keyboard +/-/0 and arrows
// operate the preview while the preview viewport itself has focus; the source
// editor keeps all typing keys, including +, -, 0 and =.
func (a *App) drawDiagramFullscreen(backdrop, panel ui.Element) {
	st := &a.diagramFull
	if st.source == nil || st.preview == nil {
		return
	}
	m := &st.motion
	m.clamp()
	backdrop.Style(s.Of(
		s.Background(s.RGBA(0, 0, 0, 0.55)),
		ui.Animate(overlayTransition),
		s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)),
	))
	panel.Style(s.Of(
		diagramFullPanel,
		ui.Animate(overlayTransition),
		s.Enter(s.Opacity(0), s.Scale(0.98)),
		s.Exit(s.Opacity(0), s.Scale(0.98)),
	)).Label(a.t("Mermaid diagram full screen"))
	panel.Children(func() {
		ui.Row().Style(diagramFullHeader).Children(func() {
			ui.Text(func() string {
				st.preview.Get()
				return st.label
			}).Style(diagramFullTitle)
			ui.Box().Style(s.Of(s.Grow(1)))
			ui.Text(func() string {
				st.preview.Get()
				if st.loading {
					return a.t("Rendering…")
				}
				return ""
			}).Style(diagramHeaderStatus)
			a.diagramControls(m, a.t("full-screen Mermaid diagram"), diagramHeaderControls, nil)
			a.diagramControlButton(a.t("Close full-screen Mermaid diagram"), a.t("Close"), func() {
				a.diagramFullOpen.Set(false)
			})
		})
		ui.Row().Style(diagramFullSplit).Children(func() {
			ui.Column().Style(diagramFullSourcePane).Role(ui.RoleGroup).Label(a.t("Mermaid source pane")).Children(func() {
				srcView := editor.View(st.source).Style(diagramFullSourceEditor).AutoFocus().Multiline(true)
				// Replace MyGo's default menu, whose Cut/Copy/line items call
				// ed.run directly and would bypass the window-edge guards.
				srcView.ContextMenu(func(m *ui.Menu) { a.diagramFullSourceMenu(m) })
				a.setDiagramFullSourceAccess(srcView, st)
			})
			ui.Column().Style(diagramFullPreviewPane).Role(ui.RoleGroup).Label(a.t("Mermaid preview pane")).Children(func() {
				stage := ui.Box().Style(diagramFullStage)
				st.stage = stage
				stage.Children(func() {
					a.measureFullStage(m)
					ui.DynamicOn(func() uint64 { return st.preview.Get() }, func(_ uint64) {
						a.drawDiagramFullPreview(st)
					})
				})
			})
		})
	})
	// The left editor follows the shared buffer; each buffer version change
	// refreshes the hidden-edge window, extracted code and live preview.
	ui.Watch(func() uint64 { return st.source.Version() }, func(_, _ uint64) {
		ui.Untrack(func() struct{} {
			if a.diagramFullOpen.Peek() && &a.diagramFull == st {
				a.syncDiagramFullPreview()
			}
			return struct{}{}
		})
	})
	// A press below the source rows or a multi-cursor command would
	// otherwise place a caret/selection on a hidden line or its boundary;
	// keep every selection inside the visible window's editable bounds.
	ui.WatchFunc(func() []editor.Selection { return st.source.Selections() }, func(_, _ []editor.Selection) {
		ui.Untrack(func() struct{} {
			if a.diagramFullOpen.Peek() && &a.diagramFull == st {
				a.clampDiagramFullSelections(st)
			}
			return struct{}{}
		})
	}, diagramFullSelectionsEqual)
}

// drawDiagramFullPreview builds the right pane for the current preview state:
// the clipped, pannable picture, a stable loading card, or a clear error card
// with position diagnostics. The source is never edited here.
func (a *App) drawDiagramFullPreview(st *diagramFullState) {
	m := &st.motion
	view := st.view
	switch view.status {
	case diagramReady:
		if view.svg != nil && m.iw > 0 && m.ih > 0 {
			a.diagramViewport(view, m, m.iw, m.ih, 0, 0, true, -1, st.label)
			return
		}
		a.drawDiagramFullCard(a.t("Rendering Mermaid diagram…"), a.t("Mermaid diagram rendering"), false, "")
	case diagramFailed:
		a.drawDiagramFullCard(a.diagramFailureText(view.err), a.t("Mermaid diagram error"), true,
			a.t("Fix the source on the left to preview it again"))
	default:
		a.drawDiagramFullCard(a.t("Rendering Mermaid diagram…"), a.t("Mermaid diagram rendering"), false, "")
	}
}

func (a *App) drawDiagramFullCard(text, name string, failed bool, hint string) {
	style := diagramFullLoadingCard
	textStyle := diagramMutedText
	if failed {
		style = diagramFullErrorCard
		textStyle = diagramErrorText
	}
	ui.Box().Style(style).Role(ui.RoleGroup).Label(name).Children(func() {
		ui.Text(text).Style(textStyle)
		if hint != "" {
			ui.Text(hint).Style(diagramMutedText)
		}
	})
}

// diagramErrorText is the stable sentence a failure shows: a code and its
// line/column, never a renderer message.
func (a *App) diagramFailureText(err *diagramError) string {
	code := ""
	line, column := 0, 0
	if err != nil {
		code, line, column = err.Code, err.Line, err.Column
	}
	switch code {
	case mermaid.CodeSyntax:
		return a.t("Mermaid syntax error") + a.diagramPosition(line, column)
	case mermaid.CodeUnsupportedDiagram:
		return a.t("Unsupported Mermaid diagram") + a.diagramPosition(line, column)
	case mermaid.CodeTimeout:
		return a.t("Diagram took too long to render")
	case mermaid.CodeTooLarge:
		return a.t("Diagram is too large to render")
	case "unsupported-svg":
		return a.t("Diagram uses elements the preview cannot draw")
	case diagramFullFenceCode:
		return a.t("Mermaid preview unavailable — keep one complete fenced mermaid block")
	default:
		return a.t("Diagram could not be rendered")
	}
}

// diagramPosition writes a localized " at 2:5" or " at line 2" when the
// renderer gives a position.
func (a *App) diagramPosition(line, column int) string {
	if line > 0 && column > 0 {
		return a.tf(" at %d:%d", line, column)
	}
	if line > 0 {
		return a.tf(" at line %d", line)
	}
	return ""
}

var (
	// diagramRow centers the diagram in the text column; the shield lies over
	// it only while the source is revealed.
	diagramRow = s.Of(s.Width(s.Fill), s.Direction(s.Horizontal),
		s.Align(s.Center), s.Justify(s.Center))
	// diagramShield fills the block's box without taking room in its layout:
	// it absorbs the press so the caret stays where it was, and has no role
	// or name of its own, so it is not a focus trap.
	diagramShield = s.Of(s.Position(s.Absolute), s.Insets(0),
		s.Cursor(s.CursorDefault))
	diagramPlaceholderCard = s.Of(s.Width(s.Fill), s.Height(diagramPlaceholderHeight),
		s.Padding(0, 12), s.Direction(s.Horizontal),
		s.Align(s.Center), s.Justify(s.Center), s.Background(s.Palette.Surface),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(6))
	diagramErrorCard = s.Of(s.Width(s.Fill), s.Height(diagramErrorHeight),
		s.Padding(4, 12), s.Direction(s.Vertical), s.Gap(2),
		s.Align(s.Center), s.Justify(s.Center), s.Background(s.Palette.Surface),
		s.BorderWidth(1), s.BorderColor(s.Palette.Danger), s.Radius(6))
	diagramMutedText = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	diagramErrorText = s.Of(s.FontSize(13), s.TextColor(s.Palette.Danger))
	diagramViewport  = s.Of(s.Position(s.Relative), s.Overflow(s.Clip), s.Direction(s.Horizontal),
		s.Align(s.Center), s.Justify(s.Center))
	diagramFullViewport = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Position(s.Relative),
		s.Overflow(s.Clip), s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center),
		s.Cursor(s.CursorGrab))
	diagramInlineStage = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Direction(s.Horizontal),
		s.Align(s.Center), s.Justify(s.Center))
	diagramControlsOverlay = s.Of(s.Position(s.Absolute), s.Right(4), s.Top(4),
		s.Direction(s.Horizontal), s.Gap(3), s.Padding(2, 4), s.Align(s.Center),
		s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(6))
	diagramHeaderControls     = s.Of(s.Direction(s.Horizontal), s.Gap(3), s.Align(s.Center))
	diagramControlButtonStyle = s.Of(s.FontSize(11), s.Padding(1, 5), s.Radius(4),
		s.Cursor(s.CursorPointer), s.TextColor(s.Palette.Text), s.Background(s.Palette.Surface),
		s.Hover(s.Background(s.Palette.SurfaceHover)), ui.Animate(quickTransition))
	diagramControlText = s.Of(s.FontSize(11), s.TextColor(s.Palette.Text))
	diagramFullPanel   = s.Of(s.Width(s.Percent(96)), s.Height(s.Percent(94)), s.Padding(12),
		s.Direction(s.Vertical), s.Gap(8), s.Background(s.Palette.Background),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(10))
	diagramFullHeader   = s.Of(s.Width(s.Fill), s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6))
	diagramFullTitle    = s.Of(s.FontSize(13), s.FontWeight(s.Bold), s.SingleLine(true))
	diagramHeaderStatus = s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
	// The split fills the modal below the header: equal panes, source editable
	// on the left, live preview on the right.
	diagramFullSplit = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0),
		s.Direction(s.Horizontal), s.Gap(8))
	diagramFullSourcePane = s.Of(s.Grow(1), s.Width(0), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0),
		s.Direction(s.Vertical), s.Background(s.Palette.Background),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(6), s.Overflow(s.Clip))
	diagramFullPreviewPane = s.Of(s.Grow(1), s.Width(0), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0),
		s.Direction(s.Vertical))
	diagramFullSourceEditor = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0))
	diagramFullStage        = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Grow(1),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.Overflow(s.Clip),
		s.Background(s.Palette.Surface), s.Radius(6))
	diagramFullLoadingCard = s.Of(s.Width(s.Percent(82)), s.Padding(16, 20), s.Direction(s.Vertical),
		s.Gap(6), s.Align(s.Center), s.Justify(s.Center), s.Background(s.Palette.Background),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(8))
	diagramFullErrorCard = s.Of(s.Width(s.Percent(82)), s.Padding(16, 20), s.Direction(s.Vertical),
		s.Gap(6), s.Align(s.Center), s.Justify(s.Center), s.Background(s.Palette.Background),
		s.BorderWidth(1), s.BorderColor(s.Palette.Danger), s.Radius(8))
)
