package export

import (
	"context"
	"errors"
	"fmt"
	stdmath "math"
	"strings"
	"time"

	"github.com/gelinpolin/paper/internal/markdown"
	pmath "github.com/gelinpolin/paper/internal/math"
)

const (
	// dipMM converts a CSS/editor DIP (1/96 in) into PDF millimetres.
	dipMM = 25.4 / 96.0
	// pdfMathDisplaySize mirrors the editor's display formula size in DIPs.
	pdfMathDisplaySize = 20.0
	// pdfMathPadY is the vertical breathing room around display formulas.
	pdfMathPadY = 2.2
)

type pdfMathEntry struct {
	res *pmath.Result
	err error
}

type pdfMathState struct {
	engine pmath.Engine
	cache  map[string]pdfMathEntry
}

func (p *pdfEngine) closeMath() {
	if p.math == nil || p.math.engine == nil {
		return
	}
	_ = p.math.engine.Close()
	p.math.engine = nil
}

func (p *pdfEngine) mathEngine() (*pdfMathState, error) {
	if p.math != nil && p.math.engine != nil {
		return p.math, nil
	}
	eng, err := pmath.NewUntie()
	if err != nil {
		return nil, fmt.Errorf("export: PDF math: %w", err)
	}
	p.math = &pdfMathState{engine: eng, cache: make(map[string]pdfMathEntry)}
	return p.math, nil
}

func (p *pdfEngine) mathResult(source string, mode pmath.Mode, sizeDIP, maxWidthDIP float32, align pmath.Align) (*pmath.Result, error) {
	if strings.TrimSpace(source) == "" {
		return nil, errors.New("export: empty math formula")
	}
	st, err := p.mathEngine()
	if err != nil {
		return nil, err
	}
	req := pmath.Request{
		Source:   source,
		Mode:     mode,
		Size:     sizeDIP,
		MaxWidth: maxWidthDIP,
		Align:    align,
	}
	key := pmath.Key(req)
	if e, ok := st.cache[key]; ok {
		return e.res, e.err
	}
	// The embedded STIX font is pure Go; a short timeout bounds pathological
	// formulas without stalling a PDF export indefinitely.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	res, err := st.engine.Render(ctx, req)
	st.cache[key] = pdfMathEntry{res: res, err: err}
	return res, err
}

// pdfMathRun is one typeset inline formula placed in a text line. WidthMM is
// the horizontal advance (including any ink overflow) at the current scale.
type pdfMathRun struct {
	res     *pmath.Result
	widthMM float64
	scale   float64
}

func (m *pdfMathRun) scaledTo(maxW float64) *pdfMathRun {
	if m == nil {
		return nil
	}
	scale := m.scale
	if scale <= 0 {
		scale = 1
	}
	if m.widthMM <= 0 || m.widthMM <= maxW {
		return m
	}
	scale *= maxW / m.widthMM
	return &pdfMathRun{res: m.res, widthMM: maxW, scale: scale}
}

// inlineMathRun typesets an inline formula at the surrounding text size.
func (p *pdfEngine) inlineMathRun(source string, basePt float64) (*pdfMathRun, error) {
	sizeDIP := float32(basePt * 96.0 / 72.0)
	res, err := p.mathResult(source, pmath.Inline, sizeDIP, 0, pmath.AlignStart)
	if err != nil {
		return nil, err
	}
	if res == nil || (res.Width <= 0 && res.Bounds.Width <= 0) {
		return nil, errors.New("export: empty math layout")
	}
	left := stdmath.Min(0, float64(res.Bounds.X))
	right := stdmath.Max(float64(res.Width), float64(res.Bounds.X+res.Bounds.Width))
	w := right - left
	if w <= 0 {
		return nil, errors.New("export: math width is invalid")
	}
	return &pdfMathRun{res: res, widthMM: w * dipMM, scale: 1}, nil
}

func (p *pdfEngine) mathColor(paint pmath.Paint, base pdfColor) pdfColor {
	if paint.HasExplicit {
		return pdfColor{int(paint.Explicit.R), int(paint.Explicit.G), int(paint.Explicit.B)}
	}
	switch paint.Role {
	case pmath.PaintError:
		return pdfColor{185, 28, 28}
	case pmath.PaintPlaceholder:
		return pdfColorMuted
	default:
		return base
	}
}

// drawMathResult paints an Untie display list in PDF vector paths. ox/oy is the
// formula origin (baseline start) in mm; y grows downward in both Untie and
// fpdf coordinates. Commands are scaled uniformly by scale.
func (p *pdfEngine) drawMathResult(res *pmath.Result, ox, oy, scale float64, base pdfColor) {
	if res == nil || len(res.Commands) == 0 {
		return
	}
	if scale <= 0 {
		scale = 1
	}
	conv := func(x, y float32) (float64, float64) {
		return ox + float64(x)*dipMM*scale, oy + float64(y)*dipMM*scale
	}
	for _, cmd := range res.Commands {
		color := p.mathColor(cmd.Paint, base)
		switch cmd.Kind {
		case pmath.CommandRule:
			x0, y0 := conv(cmd.Rect.X, cmd.Rect.Y)
			w := float64(cmd.Rect.Width) * dipMM * scale
			h := float64(cmd.Rect.Height) * dipMM * scale
			if w <= 0 || h <= 0 {
				continue
			}
			p.f.SetFillColor(color.r, color.g, color.b)
			p.f.Rect(x0, y0, w, h, "F")
		case pmath.CommandPath:
			if len(cmd.Path) == 0 {
				continue
			}
			p.f.SetFillColor(color.r, color.g, color.b)
			var curX, curY float64
			haveCur := false
			for _, seg := range cmd.Path {
				switch seg.Op {
				case pmath.SegMoveTo:
					x, y := conv(seg.Points[0].X, seg.Points[0].Y)
					p.f.MoveTo(x, y)
					curX, curY, haveCur = x, y, true
				case pmath.SegLineTo:
					x, y := conv(seg.Points[0].X, seg.Points[0].Y)
					p.f.LineTo(x, y)
					curX, curY, haveCur = x, y, true
				case pmath.SegQuadTo:
					if !haveCur {
						continue
					}
					cx, cy := conv(seg.Points[0].X, seg.Points[0].Y)
					x, y := conv(seg.Points[1].X, seg.Points[1].Y)
					// Convert the quadratic P0-C-P2 into a cubic by placing
					// controls 2/3 of the way toward the quadratic control.
					c1x := curX + 2.0/3.0*(cx-curX)
					c1y := curY + 2.0/3.0*(cy-curY)
					c2x := x + 2.0/3.0*(cx-x)
					c2y := y + 2.0/3.0*(cy-y)
					p.f.CurveBezierCubicTo(c1x, c1y, c2x, c2y, x, y)
					curX, curY = x, y
				case pmath.SegCubeTo:
					c1x, c1y := conv(seg.Points[0].X, seg.Points[0].Y)
					c2x, c2y := conv(seg.Points[1].X, seg.Points[1].Y)
					x, y := conv(seg.Points[2].X, seg.Points[2].Y)
					p.f.CurveBezierCubicTo(c1x, c1y, c2x, c2y, x, y)
					curX, curY, haveCur = x, y, true
				case pmath.SegClose:
					p.f.ClosePath()
				}
			}
			p.f.DrawPath("F")
		}
	}
}

func (p *pdfEngine) drawMathRun(run *pdfMathRun, x, baseline float64, base pdfColor) float64 {
	if run == nil || run.res == nil {
		return 0
	}
	scale := run.scale
	if scale <= 0 {
		scale = 1
	}
	left := stdmath.Min(0, float64(run.res.Bounds.X))
	ox := x - left*dipMM*scale
	p.drawMathResult(run.res, ox, baseline, scale, base)
	return run.widthMM
}

// mathBlockCode extracts the TeX source of a display math node, falling back
// to its raw lines when the parser kept an empty code span.
func mathBlockCode(r *renderer, n markdown.Node) string {
	code := strings.TrimRight(n.Code, "\n")
	if strings.TrimSpace(code) != "" {
		return code
	}
	first := r.lineOfDoc(n.Start)
	last := r.nodeLastLine(n)
	var raw []string
	for i := first; i <= last && i < len(r.lines); i++ {
		raw = append(raw, r.lines[i].text)
	}
	return strings.Join(raw, "\n")
}

func (p *pdfEngine) renderMathBlock(r *renderer, n markdown.Node, ctx pdfCtx) int {
	code := mathBlockCode(r, n)
	avail := p.avail(ctx)
	availDIP := float32(avail / dipMM)
	res, err := p.mathResult(code, pmath.Display, pdfMathDisplaySize, availDIP, pmath.AlignCenter)
	if err != nil || res == nil || res.Bounds.Width <= 0 || res.Bounds.Height <= 0 {
		p.renderCodeText(code, ctx)
		p.gap(2.5)
		return r.nodeLastLine(n) + 1
	}
	bw := float64(res.Bounds.Width) * dipMM
	bh := float64(res.Bounds.Height) * dipMM
	scale := 1.0
	if bw > avail && bw > 0 {
		scale = avail / bw
		bw = avail
		bh *= scale
	}
	blockH := bh + 2*pdfMathPadY
	maxH := p.contentBottom - p.marginTop
	if blockH > maxH && maxH > 0 {
		// A page-taller formula falls back to readable source rather than
		// disappearing off the page edge.
		p.renderCodeText(code, ctx)
		p.gap(2.5)
		return r.nodeLastLine(n) + 1
	}
	p.ensureSpace(blockH + 2)
	if p.y+blockH > p.contentBottom {
		p.newPage()
	}
	top := p.y
	if top > p.marginTop+0.01 {
		top += 1.0
		p.y = top
	}
	if top+blockH > p.contentBottom {
		top = p.marginTop
		p.y = top
	}
	p.drawBars(ctx, top, blockH)
	ox := p.left(ctx) + (avail-bw)/2 - float64(res.Bounds.X)*dipMM*scale
	oy := top + pdfMathPadY - float64(res.Bounds.Y)*dipMM*scale
	p.drawMathResult(res, ox, oy, scale, pdfColorBody)
	p.y = top + blockH
	p.gap(2.4)
	return r.nodeLastLine(n) + 1
}
