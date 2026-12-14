package shell

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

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
// time and stops when the loader closes.
func (l *diagramLoader) run() {
	defer l.closeEngine()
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
			l.inflight--
			l.evictLocked()
			l.cond.Broadcast()
			l.mu.Unlock()
			l.postRefresh()
		}
	}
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
func (a *App) diagramTheme() mermaid.Theme {
	if a.ctx == nil {
		return mermaid.Theme{}
	}
	t := a.ctx.Theme()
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
	if height := a.editor.Size().Get().Height; height > 0 {
		return float64(height)
	}
	return a.st.ViewportHeight()
}

// diagramFit scales a rendered diagram to the text column's cap and keeps it
// inside the viewport's height budget, preserving its aspect ratio.
func diagramFit(width, height float32, viewport float64) (float32, float32) {
	if width <= 0 || height <= 0 {
		return 0, 0
	}
	w := width
	if w > diagramMaxWidth {
		w = diagramMaxWidth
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

// diagramBlock builds the preview block for one descriptor. The block sits
// Above the opening fence line: the spike measured that Below splits the fence
// from its body when the source shows. While hidden it is not interactive, so
// a press falls through to the text at the block's start; while revealed it is
// interactive and carries a shield, so a press on the diagram does not put the
// caret into the fence's info string.
func (a *App) diagramBlock(d projection.Diagram, view diagramView,
	heights map[int]float32, codeHeights map[string]float32) editor.Block {
	width, height := float32(0), float32(0)
	if view.status == diagramReady {
		width, height = diagramFit(view.width, view.height, a.diagramViewportHeight())
	}
	label := "Mermaid diagram"
	if view.status == diagramReady && strings.TrimSpace(view.kind) != "" {
		label = "Mermaid " + strings.TrimSpace(view.kind) + " diagram"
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
		errText = diagramFailureText(view.err)
		cardName = "Mermaid diagram error"
		if !d.Revealed {
			hint = "Press the diagram to edit the source"
		}
	}
	if view.status == diagramLoading {
		cardName = "Mermaid diagram rendering"
	}
	revealed := d.Revealed
	return editor.Block{
		Line:        d.Line,
		Above:       true,
		Height:      blockHeight,
		Label:       label,
		Interactive: revealed,
		Content: func(e ui.Element, _ editor.Block) {
			a.drawDiagram(e, view, revealed, width, height, errText, hint, cardName)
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
	width, height float32, errText, hint, cardName string) {
	// The editor names a labeled block as an image. A loading placeholder or
	// an error card is not a picture, so its element becomes a named group;
	// the ready SVG keeps the editor's image role, or its group role while
	// revealed.
	if cardName != "" {
		e.Role(ui.RoleGroup).Label(cardName)
	}
	e.Style(diagramRow).Children(func() {
		if revealed {
			ui.Box().Style(diagramShield).OnPointer(func(ui.PointerEvent) {})
		}
		switch view.status {
		case diagramReady:
			if view.svg != nil && width > 0 && height > 0 {
				ui.Image(view.svg).Style(s.Of(s.Width(width), s.Height(height)))
				return
			}
			ui.Box().Style(diagramPlaceholderCard).Children(func() {
				ui.Text("Rendering Mermaid diagram…").Style(diagramMutedText)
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
				ui.Text("Rendering Mermaid diagram…").Style(diagramMutedText)
			})
		}
	})
}

// diagramErrorText is the stable sentence a failure shows: a code and its
// line/column, never a renderer message.
func diagramFailureText(err *diagramError) string {
	code := ""
	line, column := 0, 0
	if err != nil {
		code, line, column = err.Code, err.Line, err.Column
	}
	switch code {
	case mermaid.CodeSyntax:
		return "Mermaid syntax error" + diagramPosition(line, column)
	case mermaid.CodeUnsupportedDiagram:
		return "Unsupported Mermaid diagram" + diagramPosition(line, column)
	case mermaid.CodeTimeout:
		return "Diagram took too long to render"
	case mermaid.CodeTooLarge:
		return "Diagram is too large to render"
	case "unsupported-svg":
		return "Diagram uses elements the preview cannot draw"
	default:
		return "Diagram could not be rendered"
	}
}

// diagramPosition writes " at 2:5" or " at line 2" when the renderer gives a
// position.
func diagramPosition(line, column int) string {
	if line > 0 && column > 0 {
		return fmt.Sprintf(" at %d:%d", line, column)
	}
	if line > 0 {
		return fmt.Sprintf(" at line %d", line)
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
)
