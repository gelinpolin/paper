package mermaid

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/dop251/goja"
)

const (
	backendName    = "pele"
	backendVersion = "1.13.0"
)

// peleBundle is the pinned, minified Pele IIFE. It is generated from Pele
// 1.13.0 with esbuild 0.25.0; the exact command and digest are recorded in
// README.md and verified by TestBundleDigest.
//
//go:embed pele.min.iife.js
var peleBundle string

var backendKinds = []string{
	"flowchart",
	"sequence",
	"class",
	"state",
	"er",
	"pie",
	"gantt",
	"gitGraph",
	"mindmap",
	"timeline",
	"journey",
	"xychart",
	"quadrantChart",
	"requirement",
	"c4",
	"sankey",
	"block",
	"packet",
	"kanban",
	"architecture",
	"radar",
	"treemap",
	"info",
	"agentflow",
	"usecase",
	"railroad",
	"treeView",
	"venn",
	"cynefin",
	"wardley",
	"swimlane",
	"ishikawa",
	"eventmodeling",
}

var errWatchdogTimeout = errors.New("mermaid: render timeout")

// peleCache holds the pinned bundle compiled once while at least one engine
// is open. goja programs are runtime-independent, so a runtime discarded after
// a timeout only has to evaluate ~3 ms of precompiled code instead of
// recompiling the 730 KB bundle. When the last engine closes, the program is
// dropped so the Go heap can reclaim its compiled code.
var peleCache struct {
	mu      sync.Mutex
	program *goja.Program
	err     error
	refs    int
}

func acquirePeleProgram() (*goja.Program, error) {
	peleCache.mu.Lock()
	defer peleCache.mu.Unlock()
	if peleCache.program == nil && peleCache.err == nil {
		peleCache.program, peleCache.err = goja.Compile("pele.min.iife.js", peleBundle, false)
	}
	if peleCache.err != nil {
		return nil, peleCache.err
	}
	peleCache.refs++
	return peleCache.program, nil
}

func releasePeleProgram() {
	peleCache.mu.Lock()
	defer peleCache.mu.Unlock()
	if peleCache.refs > 0 {
		peleCache.refs--
	}
	if peleCache.refs == 0 {
		peleCache.program = nil
	}
}

// peleProgramRefs reports the open engines sharing the compiled bundle; tests
// use it to prove Close releases the program with the last engine.
func peleProgramRefs() int {
	peleCache.mu.Lock()
	defer peleCache.mu.Unlock()
	return peleCache.refs
}

// engine owns one goja runtime and serializes renders.
type engine struct {
	mu      sync.Mutex
	closed  bool
	rt      *goja.Runtime
	render  goja.Callable
	program *goja.Program
	limits  Limits
	caps    Capabilities
}

// New creates an Engine and loads the embedded Pele bundle once. Startup costs
// include JavaScript parsing and evaluation; subsequent renders reuse the
// loaded runtime.
func New(opts ...Option) (Engine, error) {
	var cfg options
	cfg.limits = defaultLimits
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	program, err := acquirePeleProgram()
	if err != nil {
		return nil, fmt.Errorf("mermaid: compile Pele %s: %w", backendVersion, err)
	}

	e := &engine{
		program: program,
		limits:  cfg.limits,
		caps: Capabilities{
			Name:    backendName,
			Version: backendVersion,
			Formats: []Format{SVG},
			Kinds:   append([]string(nil), backendKinds...),
		},
	}
	if err := e.loadRuntimeLocked(); err != nil {
		releasePeleProgram()
		return nil, fmt.Errorf("mermaid: load Pele %s: %w", backendVersion, err)
	}
	return e, nil
}

// Describe returns the backend capabilities.
func (e *engine) Describe() Capabilities {
	c := e.caps
	c.Formats = append([]Format(nil), c.Formats...)
	c.Kinds = append([]string(nil), c.Kinds...)
	return c
}

// Render renders one diagram. It serializes on the engine mutex: one render at
// a time, and a concurrent call waits rather than sharing the runtime.
//
// The per-render timeout and context cover bundle evaluation after a discard as
// well as the render call itself. A watchdog is started before a runtime is
// loaded, so a post-timeout render with a tiny budget cannot spend an unbounded
// amount of time reloading the bundle.
func (e *engine) Render(ctx context.Context, req Request) (Result, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	if e.closed {
		return Result{}, ErrClosed
	}
	switch req.Format {
	case SVG:
		// Supported.
	case PNG:
		return Result{}, &RenderError{
			Code:    CodeUnsupportedFormat,
			Message: "PNG output is not supported by this backend",
		}
	default:
		return Result{}, &RenderError{
			Code:    CodeUnsupportedFormat,
			Message: "unknown output format",
		}
	}

	limits := mergeLimits(e.limits, req.Limits)
	if len(req.Source) > limits.MaxSourceBytes {
		return Result{}, &RenderError{
			Code:    CodeTooLarge,
			Message: "source exceeds the configured size limit",
		}
	}
	if err := ctx.Err(); err != nil {
		return Result{}, timeoutError()
	}

	// A bare runtime is installed before the watchdog starts so bundle
	// evaluation itself can be interrupted. e.render is set only after the
	// bundle evaluates successfully.
	rt := e.rt
	if rt == nil {
		rt = goja.New()
		e.rt = rt
		e.render = nil
	}
	watchdog := startWatchdog(rt, ctx, limits.Timeout)
	stopped := false
	defer func() {
		// If a panic unwinds before the explicit stop, still end the
		// watchdog goroutine; a fired watchdog means the runtime is unsafe.
		if !stopped && watchdog.stop() {
			e.discardRuntimeLocked()
		}
	}()

	if e.render == nil {
		if err := e.installBundleLocked(rt); err != nil {
			timedOut := watchdog.stop()
			stopped = true
			e.discardRuntimeLocked()
			if timedOut {
				return Result{}, timeoutError()
			}
			return Result{}, internalError("renderer runtime is unavailable")
		}
	}

	font := effectiveFont(req)
	maxWidth := effectiveMaxWidth(req.MaxWidth)
	options, err := e.optionsObject(font, maxWidth, limits)
	if err != nil {
		timedOut := watchdog.stop()
		stopped = true
		e.discardRuntimeLocked()
		if timedOut {
			return Result{}, timeoutError()
		}
		return Result{}, internalError("renderer options could not be prepared")
	}

	value, callErr := e.render(goja.Undefined(), rt.ToValue(req.Source), options)
	timedOut := watchdog.stop()
	stopped = true

	if timedOut {
		// An interrupted runtime cannot be trusted for another render.
		// Drop it; the next Render loads a fresh one lazily.
		e.discardRuntimeLocked()
		return Result{}, timeoutError()
	}
	if callErr != nil {
		return Result{}, mapRenderError(callErr)
	}
	return e.resultFromValue(value, req.Theme, font, limits)
}

// Close drops the runtime and its reference to the shared compiled bundle.
// When the last engine closes, the bundle is dropped too so the heap can
// reclaim it. It is safe to call more than once; Render fails with ErrClosed
// afterwards.
func (e *engine) Close() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return nil
	}
	e.closed = true
	e.rt = nil
	e.render = nil
	if e.program != nil {
		e.program = nil
		releasePeleProgram()
	}
	return nil
}

// loadRuntimeLocked evaluates the bundle for a new Engine. Render does not use
// this path: it installs a bare runtime first so the watchdog can cover the
// bundle evaluation. New has no render deadline; a load failure is a
// constructor error.
func (e *engine) loadRuntimeLocked() error {
	e.discardRuntimeLocked()
	rt := goja.New()
	e.rt = rt
	if err := e.installBundleLocked(rt); err != nil {
		e.discardRuntimeLocked()
		return err
	}
	return nil
}

// installBundleLocked evaluates the pinned bundle in rt and resolves
// Pele.render. The caller must hold e.mu; rt must already be e.rt.
func (e *engine) installBundleLocked(rt *goja.Runtime) error {
	if _, err := rt.RunProgram(e.program); err != nil {
		return err
	}
	peleValue := rt.Get("Pele")
	if isNilValue(peleValue) {
		return errors.New("bundle did not define Pele")
	}
	obj, ok := peleValue.(*goja.Object)
	if !ok {
		return errors.New("Pele is not an object")
	}
	renderValue := obj.Get("render")
	if isNilValue(renderValue) {
		return errors.New("Pele.render is missing")
	}
	render, ok := goja.AssertFunction(renderValue)
	if !ok {
		return errors.New("Pele.render is not callable")
	}
	e.render = render
	return nil
}

func (e *engine) discardRuntimeLocked() {
	e.rt = nil
	e.render = nil
}

func (e *engine) optionsObject(font string, maxWidth int, limits Limits) (*goja.Object, error) {
	opts := e.rt.NewObject()
	values := map[string]any{
		"fontFamily":  font,
		"maxWidth":    maxWidth,
		"links":       false,
		"images":      false,
		"limit":       limits.MaxSourceBytes,
		"maxEdges":    limits.MaxEdges,
		"outputLimit": limits.MaxOutputBytes,
	}
	for name, value := range values {
		if err := opts.Set(name, value); err != nil {
			return nil, err
		}
	}
	return opts, nil
}

func (e *engine) resultFromValue(value goja.Value, theme Theme, font string, limits Limits) (Result, error) {
	if value == nil || isNilValue(value) {
		return Result{}, internalError("renderer returned no result")
	}
	obj, ok := value.(*goja.Object)
	if !ok {
		return Result{}, internalError("renderer returned an unexpected result")
	}

	svgValue := obj.Get("svg")
	if svgValue == nil || isNilValue(svgValue) {
		return Result{}, internalError("renderer returned no SVG")
	}
	svg := svgValue.String()
	if svg == "" {
		return Result{}, internalError("renderer returned empty SVG")
	}

	widthValue := obj.Get("width")
	heightValue := obj.Get("height")
	if isNilValue(widthValue) || isNilValue(heightValue) {
		return Result{}, internalError("renderer returned invalid dimensions")
	}
	width := widthValue.ToFloat()
	height := heightValue.ToFloat()
	if !validDimension(width) || !validDimension(height) {
		return Result{}, internalError("renderer returned invalid dimensions")
	}
	kindValue := obj.Get("type")
	if isNilValue(kindValue) {
		return Result{}, internalError("renderer returned no diagram kind")
	}
	kind := kindValue.String()
	if kind == "" {
		return Result{}, internalError("renderer returned no diagram kind")
	}

	themed, err := applyTheme(svg, theme, font)
	if err != nil {
		return Result{}, internalError("renderer returned an unusable SVG root")
	}
	if len(themed) > limits.MaxOutputBytes {
		return Result{}, &RenderError{
			Code:    CodeTooLarge,
			Message: "diagram output exceeds the configured size limit",
		}
	}
	if float64(width)*float64(height) > float64(limits.MaxPixels) {
		return Result{}, &RenderError{
			Code:    CodeTooLarge,
			Message: "diagram exceeds the configured pixel limit",
		}
	}

	return Result{
		Format: SVG,
		Data:   []byte(themed),
		Width:  float32(width),
		Height: float32(height),
		Kind:   kind,
	}, nil
}

func isNilValue(v goja.Value) bool {
	return v == nil || goja.IsUndefined(v) || goja.IsNull(v)
}

func validDimension(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && v > 0
}

func effectiveFont(req Request) string {
	if font := safeFontFamily(req.FontFamily); font != "" {
		return font
	}
	if font := safeFontFamily(req.Theme.FontFamily); font != "" {
		return font
	}
	return "sans-serif"
}

// watchdog interrupts the runtime at a deadline or context cancellation. stop
// waits for the watchdog goroutine, so fired is complete before Render reads it.
type watchdog struct {
	once   sync.Once
	mu     sync.Mutex
	fired  bool
	stopCh chan struct{}
	wg     sync.WaitGroup
}

func startWatchdog(rt *goja.Runtime, ctx context.Context, timeout time.Duration) *watchdog {
	w := &watchdog{stopCh: make(chan struct{})}
	w.wg.Add(1)
	go func() {
		defer w.wg.Done()
		timer := time.NewTimer(timeout)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			w.fire(rt, ctx.Err())
		case <-timer.C:
			w.fire(rt, errWatchdogTimeout)
		case <-w.stopCh:
		}
	}()
	return w
}

// fire records the deadline before interrupting. In the boundary case where the
// timer and stop are ready together, the interrupt can arrive after the VM call
// returned; Render sees fired and discards the runtime rather than reusing it.
func (w *watchdog) fire(rt *goja.Runtime, value any) {
	w.mu.Lock()
	w.fired = true
	w.mu.Unlock()
	rt.Interrupt(value)
}

// stop ends the watchdog and reports whether it interrupted the runtime. It is
// idempotent and may be called from both an explicit path and a defer.
func (w *watchdog) stop() bool {
	w.once.Do(func() {
		close(w.stopCh)
		w.wg.Wait()
	})
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.fired
}

func timeoutError() *RenderError {
	return &RenderError{
		Code:    CodeTimeout,
		Message: "rendering exceeded the time limit",
	}
}

func internalError(message string) *RenderError {
	return &RenderError{Code: CodeInternal, Message: message}
}

// mapRenderError converts a Pele/goja failure into a stable RenderError. Pele
// exceptions export a map with code, line, column and snippet; goja's own
// messages and stack coordinates are intentionally not exposed.
func mapRenderError(err error) *RenderError {
	var exception *goja.Exception
	if !errors.As(err, &exception) {
		return internalError("renderer failed")
	}
	value := exception.Value()
	if value == nil {
		return internalError("renderer failed")
	}
	fields, _ := value.Export().(map[string]any)

	code, _ := fields["code"].(string)
	line := intField(fields["line"])
	column := intField(fields["column"])

	switch code {
	case "syntax", "semantic":
		return &RenderError{
			Code:    CodeSyntax,
			Line:    line,
			Column:  column,
			Message: "invalid Mermaid syntax",
		}
	case "unsupported-diagram":
		return &RenderError{
			Code:    CodeUnsupportedDiagram,
			Message: "unsupported or unrecognized diagram",
		}
	case "limit":
		return &RenderError{
			Code:    CodeTooLarge,
			Message: "diagram exceeds the configured limits",
		}
	default:
		return internalError("renderer failed")
	}
}

func intField(value any) int {
	switch n := value.(type) {
	case int:
		return n
	case int32:
		return int(n)
	case int64:
		return int(n)
	case float64:
		return int(n)
	default:
		return 0
	}
}

// Compile-time check that the concrete engine satisfies the contract.
var _ Engine = (*engine)(nil)
