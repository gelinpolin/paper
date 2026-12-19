// Package mermaid renders Mermaid diagram source to SVG without a browser,
// DOM, network, filesystem or external process.
//
// The renderer is backend-neutral: an Engine accepts a Request and returns a
// Result. Callers do not receive goja values, Pele types or Pele error strings
// as API values, and the Theme-to-CSS-variable mapping is private to this
// package. The rendered SVG payload still contains backend-internal names and
// callers must treat it as opaque. The current backend runs a pinned Pele
// 1.13.0 bundle in a pinned goja runtime. Only this package imports goja.
//
// An Engine owns one goja runtime. Render calls are safe to issue from
// multiple goroutines but are serialized by a mutex; rendering is not
// parallel. A render that exceeds its time limit interrupts goja, discards the
// runtime, and lazily loads a fresh one on the next call.
//
// Every render failure is a *RenderError. Lifecycle errors are the exceptions:
// New returns a constructor error when the pinned bundle cannot be compiled or
// loaded, and Render after Close returns ErrClosed.
package mermaid

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// effectiveMaxWidth returns the layout width sent to the renderer. The default
// matches the app shell's image column width (imageMaxWidth = 640).
func effectiveMaxWidth(width int) int {
	if width <= 0 {
		return defaultMaxWidth
	}
	return width
}

// Format is a rendered output format.
type Format uint8

const (
	// SVG is vector SVG text and the only format the Pele backend produces.
	SVG Format = iota
	// PNG is reserved for a future raster backend. The current backend
	// returns an error when it is requested.
	PNG
)

// String returns the format name.
func (f Format) String() string {
	switch f {
	case SVG:
		return "svg"
	case PNG:
		return "png"
	default:
		return fmt.Sprintf("Format(%d)", uint8(f))
	}
}

// Theme carries the palette a render should use. Empty fields fall back to a
// built-in light or dark palette, selected by Dark. The mapping to renderer
// CSS variables is private to this package.
type Theme struct {
	Dark       bool
	Background string
	Foreground string
	Muted      string
	Line       string
	Surface    string
	SurfaceAlt string
	Border     string
	Accent     string
	FontFamily string
}

// Limits bounds one render. A zero or negative field uses the engine's
// default.
type Limits struct {
	// MaxSourceBytes caps the Mermaid source length. Pele's own source limit
	// is also set from this value.
	MaxSourceBytes int
	// MaxEdges caps diagram edges through Pele's maxEdges option.
	MaxEdges int
	// MaxOutputBytes caps the emitted SVG size.
	MaxOutputBytes int
	// MaxPixels caps width*height as reported by the renderer.
	MaxPixels int
	// Timeout caps wall time for one render. On expiry the runtime is
	// interrupted and discarded.
	Timeout time.Duration
}

// Request is one diagram render.
type Request struct {
	Source string
	Theme  Theme
	// FontFamily overrides Theme.FontFamily. Empty means the theme's family,
	// or a generic sans-serif family.
	FontFamily string
	// MaxWidth is the layout width passed to the renderer. Zero means the
	// engine default (720).
	MaxWidth int
	Limits   Limits
	// Format selects the output. SVG is the zero value and the supported
	// format; PNG is reserved and currently returns an error.
	Format Format
}

// Result is a successful render.
type Result struct {
	Format Format
	Data   []byte
	// Width and Height are the renderer's unscaled display dimensions.
	Width, Height float32
	// Kind is the backend diagram kind, for example "flowchart" or
	// "sequence". It is non-empty for a successful render.
	Kind string
}

// RenderError is a stable rendering failure. Code is one of the Code*
// constants. Line and Column are one-based when known and zero otherwise.
// Message is a stable, human-readable description and never contains a goja
// value or a raw Pele error string.
type RenderError struct {
	Code    string
	Line    int
	Column  int
	Message string
}

// Error implements error.
func (e *RenderError) Error() string {
	if e == nil {
		return "<nil>"
	}
	message := e.Message
	if message == "" {
		message = "render failed"
	}
	if e.Line > 0 && e.Column > 0 {
		return fmt.Sprintf("mermaid: %s at %d:%d: %s", e.Code, e.Line, e.Column, message)
	}
	if e.Line > 0 {
		return fmt.Sprintf("mermaid: %s at line %d: %s", e.Code, e.Line, message)
	}
	return fmt.Sprintf("mermaid: %s: %s", e.Code, message)
}

// Stable RenderError codes.
const (
	CodeSyntax             = "syntax"
	CodeUnsupportedDiagram = "unsupported-diagram"
	CodeTimeout            = "timeout"
	CodeTooLarge           = "too-large"
	CodeInternal           = "internal"
	CodeUnsupportedFormat  = "unsupported-format"
)

// ErrClosed is returned by Render after Close.
var ErrClosed = errors.New("mermaid: engine is closed")

// Capabilities describes a backend. The values are stable for the lifetime of
// an Engine.
type Capabilities struct {
	Name    string
	Version string
	Formats []Format
	Kinds   []string
}

// Engine renders Mermaid source. Implementations serialize Render calls and
// must be safe for concurrent use.
type Engine interface {
	Describe() Capabilities
	Render(ctx context.Context, req Request) (Result, error)
	Close() error
}

// Default limits for one render. They are also the fallback when a Limits
// field is zero.
const (
	defaultMaxSourceBytes = 100 * 1024
	defaultMaxEdges       = 5000
	defaultMaxOutputBytes = 4 * 1024 * 1024
	defaultMaxPixels      = 16_000_000
	defaultTimeout        = 2 * time.Second
	defaultMaxWidth       = 640
)

var defaultLimits = Limits{
	MaxSourceBytes: defaultMaxSourceBytes,
	MaxEdges:       defaultMaxEdges,
	MaxOutputBytes: defaultMaxOutputBytes,
	MaxPixels:      defaultMaxPixels,
	Timeout:        defaultTimeout,
}

// Option configures an Engine.
type Option func(*options)

type options struct {
	limits Limits
}

// WithLimits overrides defaults for every Request. Zero fields in l keep their
// built-in default.
func WithLimits(l Limits) Option {
	return func(o *options) {
		o.limits = mergeLimits(o.limits, l)
	}
}

// WithTimeout overrides the default per-render timeout. A non-positive d keeps
// the default.
func WithTimeout(d time.Duration) Option {
	return func(o *options) {
		if d > 0 {
			o.limits.Timeout = d
		}
	}
}

func mergeLimits(base, override Limits) Limits {
	if override.MaxSourceBytes > 0 {
		base.MaxSourceBytes = override.MaxSourceBytes
	}
	if override.MaxEdges > 0 {
		base.MaxEdges = override.MaxEdges
	}
	if override.MaxOutputBytes > 0 {
		base.MaxOutputBytes = override.MaxOutputBytes
	}
	if override.MaxPixels > 0 {
		base.MaxPixels = override.MaxPixels
	}
	if override.Timeout > 0 {
		base.Timeout = override.Timeout
	}
	return base
}
