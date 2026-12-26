package shell

import (
	"context"
	"runtime/debug"
	"strings"
	"sync"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/math"
	"github.com/gelinpolin/paper/internal/projection"
)

// Math previews are derived state: the TeX bytes stay in the Markdown buffer
// and every laid-out formula can be discarded and rebuilt. One worker renders
// formulas off the UI thread; frames read the cache and never wait.

type mathStatus uint8

const (
	mathLoading mathStatus = iota
	mathReady
	mathFailed
)

const (
	mathCacheEntries              = 128
	mathDisplayPadY               = 10
	mathPlaceholderHeight float32 = 72
	mathInlineSize        float32 = documentFontSize
	mathDisplaySize       float32 = 20
	mathDisplayScale              = mathDisplaySize / documentFontSize
	// mathEngineIdle is how long the worker keeps the Untie engine (with its
	// embedded math fonts) after the last layout. Active math editing keeps it
	// warm; after an idle pause it closes and a later layout loads it lazily.
	mathEngineIdle = 5 * time.Second
)

// mathInlineSizeFor is the inline formula size at the document body size
// body: inline math matches body text so formulas sit on its baseline.
func mathInlineSizeFor(body float32) float32 {
	if body <= 0 {
		return mathInlineSize
	}
	return body
}

// mathDisplaySizeFor scales display formula geometry from the body size.
func mathDisplaySizeFor(body float32) float32 {
	if body <= 0 {
		body = documentFontSize
	}
	return body * mathDisplayScale
}

type mathView struct {
	status mathStatus
	result *math.Result
}

type mathEntry struct {
	status    mathStatus
	view      mathView
	renderer  string
	used      uint64
	lastFrame uint64
	gen       uint64
}

type mathJob struct {
	key  string
	req  math.Request
	slot int
	gen  uint64
}

type mathLoader struct {
	mu         sync.Mutex
	cond       *sync.Cond
	ctx        context.Context
	cancel     context.CancelFunc
	entries    map[string]*mathEntry
	queue      []mathJob
	inflight   int
	wake       chan struct{}
	done       chan struct{}
	started    bool
	closed     bool
	posting    bool
	post       func()
	engine     math.Engine
	engineErr  error
	renderer   string
	newEngine  func() (math.Engine, error)
	clock      uint64
	frame      uint64
	requesting bool
	maxEntries int
	gen        uint64
	idleAfter  time.Duration
}

func newMathLoader() *mathLoader {
	ctx, cancel := context.WithCancel(context.Background())
	l := &mathLoader{
		ctx:        ctx,
		cancel:     cancel,
		entries:    make(map[string]*mathEntry),
		wake:       make(chan struct{}, 1),
		done:       make(chan struct{}),
		newEngine:  func() (math.Engine, error) { return math.NewUntie() },
		maxEntries: mathCacheEntries,
		idleAfter:  mathEngineIdle,
	}
	l.cond = sync.NewCond(&l.mu)
	return l
}

func (l *mathLoader) setPost(fn func()) {
	l.mu.Lock()
	l.post = fn
	l.mu.Unlock()
}

func (l *mathLoader) setEngineFactory(fn func() (math.Engine, error)) {
	l.mu.Lock()
	l.newEngine = fn
	l.mu.Unlock()
}

// setIdleAfter overrides the engine idle-unload delay; tests use a short
// delay to prove an idle engine closes and a later layout loads a new one.
func (l *mathLoader) setIdleAfter(d time.Duration) {
	l.mu.Lock()
	l.idleAfter = d
	l.mu.Unlock()
}

func (l *mathLoader) request(req math.Request, slot int) mathView {
	key := math.Key(req)
	l.mu.Lock()
	if e, ok := l.entries[key]; ok {
		if l.renderer == "" || e.renderer == "" || e.renderer == l.renderer {
			l.touchLocked(e)
			e.lastFrame = l.frame
			view := e.view
			l.mu.Unlock()
			return view
		}
		delete(l.entries, key)
	}
	if l.closed || l.engineErr != nil {
		l.mu.Unlock()
		return mathView{status: mathFailed}
	}
	l.gen++
	e := &mathEntry{
		status:    mathLoading,
		view:      mathView{status: mathLoading},
		renderer:  l.renderer,
		lastFrame: l.frame,
		gen:       l.gen,
	}
	l.touchLocked(e)
	l.entries[key] = e
	l.dropQueuedLocked(slot)
	l.queue = append(l.queue, mathJob{key: key, req: req, slot: slot, gen: l.gen})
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
	return mathView{status: mathLoading}
}

func (l *mathLoader) dropQueuedLocked(slot int) {
	kept := l.queue[:0]
	for _, job := range l.queue {
		if job.slot == slot {
			if e := l.entries[job.key]; e != nil && e.status == mathLoading && e.gen == job.gen {
				delete(l.entries, job.key)
			}
			continue
		}
		kept = append(kept, job)
	}
	l.queue = kept
}

func (l *mathLoader) touchLocked(e *mathEntry) {
	l.clock++
	e.used = l.clock
}

func (l *mathLoader) beginFrame() {
	l.mu.Lock()
	l.frame++
	l.requesting = true
	l.mu.Unlock()
}

func (l *mathLoader) endFrame() {
	l.mu.Lock()
	l.requesting = false
	l.evictLocked()
	l.mu.Unlock()
}

func (l *mathLoader) postRefresh() {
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

func (l *mathLoader) refreshPosted() {
	l.mu.Lock()
	l.posting = false
	l.mu.Unlock()
}

func (l *mathLoader) run() {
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
			if e := l.entries[job.key]; e != nil && e.gen == job.gen {
				e.view = view
				e.status = view.status
				if view.status == mathReady {
					e.renderer = l.renderer
				}
			}
			l.evictLocked()
			l.mu.Unlock()
			// Queue the refresh before waking WaitMath, so a waiter's next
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

// unloadIdleEngine closes the worker's math engine after an idle period. Only
// the worker goroutine calls it, so no layout is using the engine. Cached
// formula views stay ready, and a later layout loads a fresh engine lazily.
func (l *mathLoader) unloadIdleEngine() {
	if l.closeIdleEngine() {
		// Run outside closeIdleEngine so the closed engine is unreachable
		// when the collection runs.
		debug.FreeOSMemory()
	}
}

func (l *mathLoader) closeIdleEngine() bool {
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

func (l *mathLoader) renderJob(job mathJob) mathView {
	engine, err := l.ensureEngine()
	if err != nil {
		return mathView{status: mathFailed}
	}
	result, err := engine.Render(l.ctx, job.req)
	if err != nil || result == nil {
		return mathView{status: mathFailed}
	}
	return mathView{status: mathReady, result: result}
}

func (l *mathLoader) ensureEngine() (math.Engine, error) {
	l.mu.Lock()
	if l.closed {
		l.mu.Unlock()
		return nil, context.Canceled
	}
	if l.engine != nil {
		engine := l.engine
		l.mu.Unlock()
		return engine, nil
	}
	if l.engineErr != nil {
		err := l.engineErr
		l.mu.Unlock()
		return nil, err
	}
	factory := l.newEngine
	l.mu.Unlock()

	engine, err := factory()

	l.mu.Lock()
	defer l.mu.Unlock()
	if err != nil {
		l.engineErr = err
		return nil, err
	}
	if l.closed {
		engine.Close()
		return nil, context.Canceled
	}
	l.engine = engine
	info := engine.Describe()
	l.renderer = info.Name + "@" + info.Version
	return engine, nil
}

func (l *mathLoader) closeEngine() {
	l.mu.Lock()
	engine := l.engine
	l.engine = nil
	l.mu.Unlock()
	if engine != nil {
		engine.Close()
	}
}

func (l *mathLoader) evictLocked() {
	if l.requesting {
		return
	}
	for len(l.entries) > l.maxEntries {
		var oldestKey string
		var oldest *mathEntry
		for key, e := range l.entries {
			if e.status == mathLoading || e.lastFrame == l.frame {
				continue
			}
			if oldest == nil || e.used < oldest.used {
				oldest, oldestKey = e, key
			}
		}
		if oldest == nil {
			return
		}
		delete(l.entries, oldestKey)
	}
}

func (l *mathLoader) wait() {
	l.mu.Lock()
	defer l.mu.Unlock()
	for !l.closed && (len(l.queue) > 0 || l.inflight > 0) {
		l.cond.Wait()
	}
}

func (l *mathLoader) close() {
	l.mu.Lock()
	if l.closed {
		l.mu.Unlock()
		return
	}
	l.closed = true
	l.cancel()
	l.queue = nil
	for _, e := range l.entries {
		if e.status == mathLoading {
			e.status = mathFailed
			e.view = mathView{status: mathFailed}
		}
	}
	close(l.done)
	l.cond.Broadcast()
	l.mu.Unlock()
}

// WaitMath waits until every formula render asked for so far has landed.
func (a *App) WaitMath() { a.math.wait() }

func (a *App) refreshMath() {
	if !a.mounted {
		return
	}
	a.Apply()
	a.editor.Relayout()
}

// mathLabel builds the accessible name for a formula: the renderer's spoken
// description when ready, otherwise the source as written.
func (a *App) mathLabel(view mathView, source string) string {
	if view.status == mathReady && view.result != nil {
		if v := strings.TrimSpace(view.result.AltSpeech); v != "" {
			return v
		}
		if v := strings.TrimSpace(view.result.AltText); v != "" {
			return v
		}
	}
	if src := strings.TrimSpace(source); src != "" {
		return a.tf("Math formula: %s", src)
	}
	return a.t("Math formula")
}

// mathInlineReplacement builds the measured object for a ready inline
// formula. Loading and failed formulas are left as their source text: adding
// the object only once its real width is known is also what makes MyGo repaint
// the row, since a width-only replacement change keeps the row's paint key.
func (a *App) mathInlineReplacement(mi projection.MathInline, view mathView) editor.Replacement {
	result := view.result
	width := float32(8)
	if result != nil && result.Width > 0 {
		width = result.Width
	}
	label := a.mathLabel(view, mi.Code)
	return editor.Replacement{
		Start: mi.Start, End: mi.End, Width: width, Label: label,
		Content: func(e ui.Element, _ editor.Replacement) {
			if result == nil {
				return
			}
			size := a.bodyFontSize()
			e.Draw(func(p *ui.Painter, r ui.Rect) {
				baseline := r.Y + mathInlineBaselineFor(r.H, size)
				a.drawMathResult(p, result, r.X, baseline)
			})
		},
	}
}

// mathInlineBaseline is the surrounding editor text's baseline within a row
// of rowH DIPs at the default body size.
func mathInlineBaseline(rowH float32) float32 {
	return mathInlineBaselineFor(rowH, mathInlineSize)
}

// mathInlineBaselineFor is the editor text's baseline within a row of rowH
// DIPs for body-size text. The editor uses body-size text and the default 1.5
// line height; ui.Font.Metrics gives the same ascent/descent it uses.
func mathInlineBaselineFor(rowH, body float32) float32 {
	size := mathInlineSizeFor(body)
	m := (ui.Font{Family: "monospace", Size: size}).Metrics()
	return (rowH-(m.Ascent+m.Descent))/2 + m.Ascent
}

func (a *App) mathBlockFor(mb projection.MathBlock, view mathView, height float32) editor.Block {
	label := a.mathLabel(view, mb.Code)
	revealed := mb.Revealed
	return editor.Block{
		Line:        mb.First,
		Above:       true,
		Height:      height,
		Label:       label,
		Interactive: revealed,
		Content: func(e ui.Element, _ editor.Block) {
			e.Style(s.Of(s.Width(s.Fill), s.Height(height), s.Position(s.Relative))).Children(func() {
				if view.status == mathReady && view.result != nil {
					result := view.result
					ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill))).Draw(func(p *ui.Painter, r ui.Rect) {
						ox := r.X + (r.W-result.Bounds.Width)/2 - result.Bounds.X
						oy := r.Y + mathDisplayPadY - result.Bounds.Y
						a.drawMathResult(p, result, ox, oy)
					})
				} else {
					ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Direction(s.Horizontal),
						s.Align(s.Center), s.Justify(s.Center))).Children(func() {
						ui.Text(a.t("Rendering formula…")).Style(s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted)))
					})
				}
				if revealed {
					ui.Box().Style(mathShield).OnPointer(func(ui.PointerEvent) {})
				}
			})
		},
	}
}

func (a *App) drawMathResult(p *ui.Painter, res *math.Result, ox, oy float32) {
	if p == nil || res == nil {
		return
	}
	var path ui.Path
	for _, cmd := range res.Commands {
		color := mathPaintColor(p, cmd.Paint)
		switch cmd.Kind {
		case math.CommandRule:
			rect := cmd.Rect
			p.Fill(ui.Rect{X: ox + rect.X, Y: oy + rect.Y, W: rect.Width, H: rect.Height}, color, 0)
		case math.CommandPath:
			if len(cmd.Path) == 0 {
				continue
			}
			path.Reset()
			for _, seg := range cmd.Path {
				switch seg.Op {
				case math.SegMoveTo:
					path.MoveTo(ox+seg.Points[0].X, oy+seg.Points[0].Y)
				case math.SegLineTo:
					path.LineTo(ox+seg.Points[0].X, oy+seg.Points[0].Y)
				case math.SegQuadTo:
					path.QuadTo(ox+seg.Points[0].X, oy+seg.Points[0].Y,
						ox+seg.Points[1].X, oy+seg.Points[1].Y)
				case math.SegCubeTo:
					path.CubeTo(ox+seg.Points[0].X, oy+seg.Points[0].Y,
						ox+seg.Points[1].X, oy+seg.Points[1].Y,
						ox+seg.Points[2].X, oy+seg.Points[2].Y)
				case math.SegClose:
					path.Close()
				}
			}
			p.FillPath(&path, color)
		}
	}
}

func mathPaintColor(p *ui.Painter, paint math.Paint) s.Color {
	if paint.HasExplicit {
		return s.RGBA(paint.Explicit.R, paint.Explicit.G, paint.Explicit.B, float32(paint.Explicit.A)/255)
	}
	t := p.Theme()
	switch paint.Role {
	case math.PaintError:
		return t.Danger
	case math.PaintPlaceholder:
		return t.TextMuted
	default:
		return t.Text
	}
}

var mathShield = s.Of(s.Position(s.Absolute), s.Insets(0), s.Cursor(s.CursorDefault))
