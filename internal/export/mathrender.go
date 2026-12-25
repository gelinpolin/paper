package export

import (
	"context"
	"errors"
	"math"
	"strconv"
	"strings"
	"time"

	pmath "github.com/gelinpolin/paper/internal/math"
)

// Math layout constants for standalone HTML: inline formulas match the
// document body size and display formulas use the editor's display size.
const (
	htmlMathInlineSize  float32 = 16
	htmlMathDisplaySize float32 = 20
	htmlMathMaxWidth    float32 = 760
	htmlMathTimeout             = 5 * time.Second
)

// newMathEngine is pmath.NewUntie, replaceable in tests to exercise the
// escaped-TeX fallback when the engine cannot load.
var newMathEngine = pmath.NewUntie

type htmlMathCacheEntry struct {
	res *pmath.Result
	err error
}

type htmlMathState struct {
	engine *pmath.UntieEngine
	cache  map[string]htmlMathCacheEntry
}

// renderMathSVG typesets source through internal/math and converts its display
// list into a static, script-free inline SVG. It returns the SVG markup and
// true on success; any layout or validation failure reports false so the
// caller can fall back to escaped TeX source.
func (r *renderer) renderMathSVG(source string, display, block bool) (string, bool) {
	if strings.TrimSpace(source) == "" {
		return "", false
	}
	state := r.state.mathState()
	mode := pmath.Inline
	size := htmlMathInlineSize
	maxWidth := float32(0)
	align := pmath.AlignStart
	if display {
		mode = pmath.Display
		size = htmlMathDisplaySize
		if block {
			maxWidth = htmlMathMaxWidth
			align = pmath.AlignCenter
		}
	}
	res, err := state.result(pmath.Request{
		Source:   source,
		Mode:     mode,
		Size:     size,
		MaxWidth: maxWidth,
		Align:    align,
	})
	if err != nil || res == nil {
		return "", false
	}
	label := strings.TrimSpace(res.AltSpeech)
	if label == "" {
		label = strings.TrimSpace(res.AltText)
	}
	if label == "" {
		label = "Math formula: " + strings.TrimSpace(source)
	}
	label = clampRunes(label, 400)
	return mathResultSVG(res, label, display, block)
}

func (st *htmlMathState) result(req pmath.Request) (*pmath.Result, error) {
	if st == nil {
		return nil, errors.New("export: no math state")
	}
	if st.cache == nil {
		st.cache = make(map[string]htmlMathCacheEntry)
	}
	key := pmath.Key(req)
	if e, ok := st.cache[key]; ok {
		return e.res, e.err
	}
	if st.engine == nil {
		engine, err := newMathEngine()
		if err != nil {
			st.cache[key] = htmlMathCacheEntry{err: err}
			return nil, err
		}
		st.engine = engine
	}
	ctx, cancel := context.WithTimeout(context.Background(), htmlMathTimeout)
	defer cancel()
	res, err := st.engine.Render(ctx, req)
	st.cache[key] = htmlMathCacheEntry{res: res, err: err}
	return res, err
}

// mathResultSVG emits the finished display list as a self-contained SVG. Only
// path/rect geometry, numeric coordinates and escaped accessibility text are
// written: no scripts, links, external references or user-authored markup.
func mathResultSVG(res *pmath.Result, label string, display, block bool) (string, bool) {
	if res == nil || len(res.Commands) == 0 {
		return "", false
	}
	if !finite32(res.Width) || !finite32(res.Ascent) || !finite32(res.Descent) {
		return "", false
	}
	if !finite32(res.Bounds.X) || !finite32(res.Bounds.Y) ||
		!finite32(res.Bounds.Width) || !finite32(res.Bounds.Height) {
		return "", false
	}
	b := res.Bounds
	x0 := math.Min(0, float64(b.X))
	x1 := math.Max(float64(res.Width), float64(b.X+b.Width))
	y0 := math.Min(float64(-res.Ascent), float64(b.Y))
	y1 := math.Max(float64(res.Descent), float64(b.Y+b.Height))
	if x1 <= x0 || y1 <= y0 {
		return "", false
	}
	w := x1 - x0
	h := y1 - y0

	var out strings.Builder
	class := "math math-inline math-svg"
	if display {
		class = "math math-display math-svg"
	}
	out.WriteString("<svg class=\"")
	out.WriteString(class)
	out.WriteString("\" width=\"")
	out.WriteString(fmtFloat(w))
	out.WriteString("\" height=\"")
	out.WriteString(fmtFloat(h))
	out.WriteString("\" viewBox=\"")
	out.WriteString(fmtFloat(x0))
	out.WriteByte(' ')
	out.WriteString(fmtFloat(y0))
	out.WriteByte(' ')
	out.WriteString(fmtFloat(w))
	out.WriteByte(' ')
	out.WriteString(fmtFloat(h))
	out.WriteString("\" role=\"img\" aria-label=\"")
	out.WriteString(escapeAttr(label))
	out.WriteString("\"")
	if !block {
		var styles []string
		if display {
			styles = append(styles, "display: inline")
		}
		if y1 > 0 {
			styles = append(styles, "vertical-align: -"+fmtFloat(y1)+"px")
		}
		if len(styles) > 0 {
			out.WriteString(" style=\"")
			out.WriteString(strings.Join(styles, "; "))
			out.WriteByte('"')
		}
	}
	out.WriteString(">")
	out.WriteString("<title>")
	out.WriteString(escapeText(label))
	out.WriteString("</title>")
	for _, cmd := range res.Commands {
		fill, opacity, ok := mathPaintAttr(cmd.Paint)
		if !ok {
			continue
		}
		switch cmd.Kind {
		case pmath.CommandRule:
			rect := cmd.Rect
			if !finite32(rect.X) || !finite32(rect.Y) || !finite32(rect.Width) || !finite32(rect.Height) ||
				rect.Width <= 0 || rect.Height <= 0 {
				continue
			}
			out.WriteString("<rect x=\"")
			out.WriteString(fmtFloat(float64(rect.X)))
			out.WriteString("\" y=\"")
			out.WriteString(fmtFloat(float64(rect.Y)))
			out.WriteString("\" width=\"")
			out.WriteString(fmtFloat(float64(rect.Width)))
			out.WriteString("\" height=\"")
			out.WriteString(fmtFloat(float64(rect.Height)))
			out.WriteString("\"")
			writeFill(&out, fill, opacity)
			out.WriteString("/>")
		case pmath.CommandPath:
			if len(cmd.Path) == 0 {
				continue
			}
			d, ok := mathPathData(cmd.Path)
			if !ok || d == "" {
				continue
			}
			out.WriteString("<path d=\"")
			out.WriteString(d)
			out.WriteString("\"")
			writeFill(&out, fill, opacity)
			out.WriteString("/>")
		}
	}
	out.WriteString("</svg>")
	return out.String(), true
}

func writeFill(b *strings.Builder, fill string, opacity float64) {
	b.WriteString(" fill=\"")
	b.WriteString(fill)
	b.WriteByte('"')
	if opacity >= 0 && opacity < 1 {
		b.WriteString(" fill-opacity=\"")
		b.WriteString(fmtFloat(opacity))
		b.WriteByte('"')
	}
}

// mathPaintAttr maps a display-list paint to a safe SVG fill. Semantic roles
// use the document's CSS custom properties so formulas follow light/dark mode;
// explicit authored colors remain literal (hex/rgba values only).
func mathPaintAttr(p pmath.Paint) (fill string, opacity float64, ok bool) {
	if p.HasExplicit {
		c := p.Explicit
		fill = "#" + hex2(c.R) + hex2(c.G) + hex2(c.B)
		return fill, float64(c.A) / 255, true
	}
	switch p.Role {
	case pmath.PaintError:
		return "var(--danger)", -1, true
	case pmath.PaintPlaceholder:
		return "var(--muted)", -1, true
	default:
		return "currentColor", -1, true
	}
}

func mathPathData(segs []pmath.Segment) (string, bool) {
	var b strings.Builder
	for _, seg := range segs {
		switch seg.Op {
		case pmath.SegMoveTo:
			if !finitePoint(seg.Points[0]) {
				return "", false
			}
			b.WriteString("M")
			writePoint(&b, seg.Points[0])
		case pmath.SegLineTo:
			if !finitePoint(seg.Points[0]) {
				return "", false
			}
			b.WriteString("L")
			writePoint(&b, seg.Points[0])
		case pmath.SegQuadTo:
			if !finitePoint(seg.Points[0]) || !finitePoint(seg.Points[1]) {
				return "", false
			}
			b.WriteString("Q")
			writePoint(&b, seg.Points[0])
			b.WriteByte(' ')
			writePoint(&b, seg.Points[1])
		case pmath.SegCubeTo:
			if !finitePoint(seg.Points[0]) || !finitePoint(seg.Points[1]) || !finitePoint(seg.Points[2]) {
				return "", false
			}
			b.WriteString("C")
			writePoint(&b, seg.Points[0])
			b.WriteByte(' ')
			writePoint(&b, seg.Points[1])
			b.WriteByte(' ')
			writePoint(&b, seg.Points[2])
		case pmath.SegClose:
			b.WriteString("Z")
		}
	}
	return b.String(), true
}

func writePoint(b *strings.Builder, p pmath.Point) {
	b.WriteString(fmtFloat(float64(p.X)))
	b.WriteByte(' ')
	b.WriteString(fmtFloat(float64(p.Y)))
}

func finitePoint(p pmath.Point) bool { return finite32(p.X) && finite32(p.Y) }

func finite32(v float32) bool { return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0) }

func fmtFloat(v float64) string {
	if v == 0 {
		return "0"
	}
	s := strconv.FormatFloat(v, 'g', -1, 32)
	if s == "-0" {
		return "0"
	}
	return s
}

func hex2(v uint8) string {
	const digits = "0123456789abcdef"
	return string([]byte{digits[v>>4], digits[v&0x0f]})
}

// clampRunes bounds an accessibility label to max runes on a UTF-8 boundary.
func clampRunes(s string, max int) string {
	if max <= 0 || len(s) <= max {
		return s
	}
	n := 0
	for i := range s {
		if n == max {
			return s[:i]
		}
		n++
	}
	return s
}
