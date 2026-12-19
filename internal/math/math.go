// Package math wraps the Untie math typesetter behind a small,
// backend-neutral contract. Parsing and layout are pure derived state: the
// Markdown source is never changed here, and no MyGo type crosses the
// boundary.
package math

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	stdmath "math"

	"github.com/caelyreth/untie"
	"github.com/caelyreth/untie/display"
	"github.com/caelyreth/untie/geometry"
	"github.com/caelyreth/untie/render"
)

// Version identifies the pinned renderer, layout contract and font asset in
// cache keys and user-visible diagnostics.
const Version = "untie@v0.5.1/stix-two-math@2.13b171"

//go:embed fonts/STIXTwoMath-Regular.otf
var assets embed.FS

// Mode is how a formula is laid out: inline in text or display on its own.
type Mode uint8

const (
	Inline Mode = iota + 1
	Display
)

// Align is the horizontal placement of a display formula within MaxWidth.
type Align uint8

const (
	AlignStart Align = iota
	AlignCenter
	AlignEnd
)

// PaintRole is a semantic paint resolved by the host at draw time.
type PaintRole uint8

const (
	PaintInk PaintRole = iota
	PaintError
	PaintPlaceholder
)

// RGBA is an explicit authored color.
type RGBA struct {
	R, G, B, A uint8
}

// Paint is either a semantic role or an explicit authored color.
type Paint struct {
	Role        PaintRole
	Explicit    RGBA
	HasExplicit bool
}

// Point is a point in box coordinates, relative to the formula's baseline
// origin, with y increasing downward.
type Point struct {
	X, Y float32
}

// Rect is a rectangle in box coordinates.
type Rect struct {
	X, Y, Width, Height float32
}

// SegmentOp is one path operation.
type SegmentOp uint8

const (
	SegMoveTo SegmentOp = iota
	SegLineTo
	SegQuadTo
	SegCubeTo
	SegClose
)

// Segment is one absolute path command in box coordinates.
type Segment struct {
	Op     SegmentOp
	Points [3]Point
}

// CommandKind is what one draw command fills.
type CommandKind uint8

const (
	CommandPath CommandKind = iota
	CommandRule
)

// Command is one ready-to-draw vector operation in box coordinates.
type Command struct {
	Kind  CommandKind
	Paint Paint
	Path  []Segment
	Rect  Rect
}

// Diagnostic describes a recoverable problem in the formula source. Start and
// End are UTF-8 byte offsets into the formula source passed to Render.
type Diagnostic struct {
	Code     string
	Severity uint8
	Start    int
	End      int
	Message  string
}

const (
	SeverityError uint8 = iota
	SeverityWarning
	SeverityInfo
)

// Result is one laid-out formula. Commands are in box coordinates: origin at
// the formula baseline start, y down; Bounds includes certified ink overflow.
type Result struct {
	Version     string
	Width       float32
	Ascent      float32
	Descent     float32
	Italic      float32
	Overflow    float32
	Bounds      Rect
	Commands    []Command
	Diagnostics []Diagnostic
	AltSpeech   string
	AltText     string
}

// Request is one formula to render. Size is the font size in DIPs; MaxWidth
// applies only to Display mode and enables line breaking.
type Request struct {
	Source   string
	Mode     Mode
	Size     float32
	MaxWidth float32
	Align    Align
}

// Info describes the active backend.
type Info struct {
	Name    string
	Version string
}

// Engine is the backend-neutral typesetting contract.
type Engine interface {
	Describe() Info
	Render(ctx context.Context, req Request) (*Result, error)
	Close() error
}

// ErrEmpty reports a blank formula source.
var ErrEmpty = errors.New("math: empty formula")

// UntieEngine is the Untie-backed implementation of Engine.
type UntieEngine struct {
	renderer *untie.Renderer
}

// NewUntie loads the embedded math font and prepares an Untie renderer. It
// performs the font load on the caller's goroutine, so callers that render off
// the UI thread should create the engine there.
func NewUntie() (*UntieEngine, error) {
	fontBytes, err := assets.ReadFile("fonts/STIXTwoMath-Regular.otf")
	if err != nil {
		return nil, fmt.Errorf("math: read embedded font: %w", err)
	}
	fonts, err := untie.LoadMathFont(fontBytes)
	if err != nil {
		return nil, fmt.Errorf("math: load font: %w", err)
	}
	r, err := untie.NewRenderer(fonts, untie.RendererOptions{
		DefaultStyle: display.Style{Size: 16},
		CacheEntries: 128,
		Recovery:     untie.RecoveryVisible,
	})
	if err != nil {
		return nil, fmt.Errorf("math: new renderer: %w", err)
	}
	return &UntieEngine{renderer: r}, nil
}

// Describe returns the backend identity.
func (e *UntieEngine) Describe() Info {
	return Info{Name: "untie", Version: Version}
}

// Close releases the engine reference. Untie keeps a process-owned prepared
// layout cache, so there is no dedicated teardown call here.
func (e *UntieEngine) Close() error {
	e.renderer = nil
	return nil
}

// Render parses and lays out one formula.
func (e *UntieEngine) Render(ctx context.Context, req Request) (*Result, error) {
	if e == nil || e.renderer == nil {
		return nil, errors.New("math: engine is closed")
	}
	if ctx == nil {
		return nil, errors.New("math: nil context")
	}
	src := req.Source
	if len(src) == 0 {
		return nil, ErrEmpty
	}
	mode := untie.Inline
	style := display.Style{GenerateAlt: true}
	if req.Mode == Display {
		mode = untie.Display
		style.MaxWidth = req.MaxWidth
		switch req.Align {
		case AlignCenter:
			style.Align = untie.AlignCenter
		case AlignEnd:
			style.Align = untie.AlignEnd
		default:
			style.Align = untie.AlignStart
		}
	}
	size := req.Size
	if size <= 0 {
		size = 13
		if req.Mode == Display {
			size = 20
		}
	}
	style.Size = size
	rr, err := e.renderer.Render(ctx, src, untie.RenderRequest{
		Dialect: untie.TeX,
		Mode:    mode,
		Style:   style,
	})
	if err != nil {
		return nil, err
	}
	if rr == nil || rr.Box == nil {
		return nil, errors.New("math: renderer returned no box")
	}
	out := &Result{
		Version:     Version,
		Width:       rr.Box.Width,
		Ascent:      rr.Box.Ascent,
		Descent:     rr.Box.Descent,
		Italic:      rr.Box.Italic,
		Overflow:    rr.Box.Overflow,
		Commands:    make([]Command, 0, len(rr.Box.Items)),
		Diagnostics: convertDiagnostics(rr.Diagnostics),
		AltSpeech:   rr.Alt.Speech,
		AltText:     rr.Alt.Text,
	}
	if out.AltSpeech == "" {
		out.AltSpeech = rr.Box.Alt.Speech
	}
	if out.AltText == "" {
		out.AltText = rr.Box.Alt.Text
	}
	b := rr.Box.Bounds()
	out.Bounds = Rect{X: b.X, Y: b.Y, Width: b.Width, Height: b.Height}
	walkErr := render.Walk(rr.Box, func(cmd render.Command) error {
		switch cmd.Kind {
		case render.CommandRule:
			out.Commands = append(out.Commands, Command{
				Kind:  CommandRule,
				Paint: convertPaint(cmd.Paint),
				Rect: Rect{
					X: cmd.Rect.X, Y: cmd.Rect.Y,
					Width: cmd.Rect.Width, Height: cmd.Rect.Height,
				},
			})
		case render.CommandPath:
			segs := make([]Segment, 0, len(cmd.Path.Segments))
			for _, seg := range cmd.Path.Segments {
				var pts [3]Point
				n := pointCount(seg.Op)
				for i := 0; i < n; i++ {
					pts[i] = Point{
						X: cmd.At.X + seg.Points[i].X*cmd.Em,
						Y: cmd.At.Y + seg.Points[i].Y*cmd.Em,
					}
				}
				segs = append(segs, Segment{Op: mapSegOp(seg.Op), Points: pts})
			}
			out.Commands = append(out.Commands, Command{
				Kind:  CommandPath,
				Paint: convertPaint(cmd.Paint),
				Path:  segs,
			})
		}
		return nil
	})
	if walkErr != nil {
		return nil, walkErr
	}
	return out, nil
}

func pointCount(op geometry.SegOp) int {
	switch op {
	case geometry.SegMoveTo, geometry.SegLineTo:
		return 1
	case geometry.SegQuadTo:
		return 2
	case geometry.SegCubeTo:
		return 3
	default:
		return 0
	}
}

func mapSegOp(op geometry.SegOp) SegmentOp {
	switch op {
	case geometry.SegLineTo:
		return SegLineTo
	case geometry.SegQuadTo:
		return SegQuadTo
	case geometry.SegCubeTo:
		return SegCubeTo
	case geometry.SegClose:
		return SegClose
	default:
		return SegMoveTo
	}
}

func convertPaint(p display.Paint) Paint {
	if p.HasExplicit {
		return Paint{
			HasExplicit: true,
			Explicit: RGBA{
				R: p.Explicit.R, G: p.Explicit.G, B: p.Explicit.B, A: p.Explicit.A,
			},
		}
	}
	switch p.Role {
	case display.RoleError:
		return Paint{Role: PaintError}
	case display.RolePlaceholder:
		return Paint{Role: PaintPlaceholder}
	default:
		return Paint{Role: PaintInk}
	}
}

func convertDiagnostics(ds []untie.Diagnostic) []Diagnostic {
	if len(ds) == 0 {
		return nil
	}
	out := make([]Diagnostic, 0, len(ds))
	for _, d := range ds {
		sev := SeverityError
		switch d.Severity {
		case untie.SeverityWarning:
			sev = SeverityWarning
		case untie.SeverityInfo:
			sev = SeverityInfo
		}
		out = append(out, Diagnostic{
			Code:     string(d.Code),
			Severity: sev,
			Start:    d.Range.Start,
			End:      d.Range.End,
			Message:  d.Message,
		})
	}
	return out
}

// Key returns a stable cache key for a request: renderer/font version plus the
// exact source, mode, size, width and alignment.
func Key(req Request) string {
	h := sha256.New()
	var buf [8]byte
	writeStr := func(s string) {
		binary.LittleEndian.PutUint64(buf[:], uint64(len(s)))
		h.Write(buf[:])
		h.Write([]byte(s))
	}
	writeStr(Version)
	writeStr(req.Source)
	h.Write([]byte{byte(req.Mode), byte(req.Align)})
	binary.LittleEndian.PutUint32(buf[:4], stdmath.Float32bits(req.Size))
	binary.LittleEndian.PutUint32(buf[4:], stdmath.Float32bits(req.MaxWidth))
	h.Write(buf[:])
	return "math:" + hex.EncodeToString(h.Sum(nil))
}
