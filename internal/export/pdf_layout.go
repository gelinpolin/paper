package export

import (
	"strings"
	"unicode"

	"github.com/go-pdf/fpdf"

	"github.com/gelinpolin/paper/internal/htmlcss"
)

type pdfEngine struct {
	f             *fpdf.Fpdf
	cov           *pdfFonts
	title         string
	opts          PDFOptions
	pageW         float64
	pageH         float64
	marginL       float64
	marginR       float64
	marginTop     float64
	marginBottom  float64
	contentW      float64
	contentBottom float64
	y             float64
	imageSeq      int
	diagramCache  map[string]pdfDiagramResult
	math          *pdfMathState
	htmlRules     []htmlcss.Rule
	htmlStyles    map[string]bool
	// PDF navigation: heading destinations become bookmarks and internal link
	// targets; anchorLabels is the document outline used to resolve #fragments.
	anchorLabels     []string
	headingTargets   []pdfHeadingTarget
	internalLinks    []pdfInternalLink
	bookmarksStarted bool
	bookmarkLevel    int
}

type pdfDiagramResult struct {
	img PDFImage
	err error
}

// pdfCtx is the horizontal layout context of a block (list/quote nesting).
// bars holds absolute x positions of quote bars to paint beside each line.
type pdfCtx struct {
	indent      float64
	bars        []float64
	barColor    pdfColor
	hasBarColor bool
}

func (c pdfCtx) withIndent(d float64) pdfCtx {
	c.indent += d
	return c
}

func (c pdfCtx) withBar(x float64) pdfCtx {
	bars := make([]float64, len(c.bars), len(c.bars)+1)
	copy(bars, c.bars)
	c.bars = append(bars, x)
	return c
}

// withBarColor colours the bars this context paints, as an alert callout's
// accent bar; a regular quote keeps the neutral quote colour.
func (c pdfCtx) withBarColor(col pdfColor) pdfCtx {
	c.barColor = col
	c.hasBarColor = true
	return c
}

func (p *pdfEngine) left(ctx pdfCtx) float64  { return p.marginL + ctx.indent }
func (p *pdfEngine) avail(ctx pdfCtx) float64 { return p.contentW - ctx.indent }

func (p *pdfEngine) newPage() {
	p.f.AddPage()
	p.y = p.marginTop
}

func (p *pdfEngine) ensureSpace(h float64) {
	if h <= 0 {
		return
	}
	if p.y+h > p.contentBottom && p.y > p.marginTop+0.01 {
		p.newPage()
	}
}

func (p *pdfEngine) gap(h float64) {
	if h <= 0 || p.y <= p.marginTop {
		return
	}
	p.y += h
}

func (p *pdfEngine) drawBars(ctx pdfCtx, y, h float64) {
	if len(ctx.bars) == 0 || h <= 0 {
		return
	}
	col := pdfColorQuote
	if ctx.hasBarColor {
		col = ctx.barColor
	}
	p.f.SetDrawColor(col.r, col.g, col.b)
	p.f.SetLineWidth(0.8)
	for _, x := range ctx.bars {
		p.f.Line(x, y, x, y+h)
	}
}

func (p *pdfEngine) measureText(text string, style pdfTextStyle, basePt float64) float64 {
	if text == "" {
		return 0
	}
	size := styleFontPt(basePt, style)
	total := 0.0
	for _, seg := range p.cov.segments(text, style) {
		p.f.SetFont(seg.family, "", size)
		total += p.f.GetStringWidth(seg.text)
	}
	return total
}

// drawFontText draws text at a baseline, switching between the embedded fonts
// by rune coverage, and returns the drawn width in mm. Latin bold uses the
// real bold cut; CJK/fallback bold and code bold are simulated with text
// rendering mode 2. Italic runs are sheared 12 degrees around their baseline
// so print output has true slanted glyphs without a separate italic cut.
func (p *pdfEngine) drawFontText(x, baseline float64, text string, style pdfTextStyle, basePt float64, color pdfColor, bold bool) float64 {
	if text == "" {
		return 0
	}
	size := styleFontPt(basePt, style)
	effStyle := style
	if bold {
		effStyle |= styleBold
	}
	italic := effStyle&styleItalic != 0
	total := 0.0
	lastMode := 0
	for _, seg := range p.cov.segments(text, effStyle) {
		xSeg := x + total
		segBold := bold && seg.family != pdfFontLatinBold
		if segBold != (lastMode == 2) {
			if segBold {
				p.f.SetTextRenderingMode(2)
			} else {
				p.f.SetTextRenderingMode(0)
			}
			lastMode = 0
			if segBold {
				lastMode = 2
			}
		}
		if segBold {
			p.f.SetDrawColor(color.r, color.g, color.b)
			lw := 0.018
			if size > 13 {
				lw = 0.028
			}
			p.f.SetLineWidth(lw)
		}
		if italic {
			p.f.TransformBegin()
			p.f.TransformSkewX(12, xSeg, baseline)
		}
		p.f.SetFont(seg.family, "", size)
		p.f.SetTextColor(color.r, color.g, color.b)
		w := p.f.GetStringWidth(seg.text)
		p.f.Text(xSeg, baseline, seg.text)
		if italic {
			p.f.TransformEnd()
		}
		total += w
	}
	if lastMode != 0 {
		p.f.SetTextRenderingMode(0)
	}
	return total
}

type pdfLine struct {
	runs       []pdfRun
	width      float64
	extraAbove float64
	extraBelow float64
}

type pdfTokenKind uint8

const (
	pdfTokWord pdfTokenKind = iota
	pdfTokWide
	pdfTokSpace
	pdfTokNewline
	pdfTokMath
	pdfTokAtom
)

type pdfToken struct {
	kind  pdfTokenKind
	text  string
	style pdfTextStyle
	link  string
	math  *pdfMathRun
	atom  *htmlAtomDraw
}

func isWideBreak(r rune) bool {
	if r < 0x2E80 {
		return false
	}
	return r <= 0xA4CF || r >= 0xAC00 && r <= 0xD7A3 || r >= 0xF900 && r <= 0xFAFF ||
		r >= 0xFE30 && r <= 0xFE4F || r >= 0xFF00 && r <= 0xFFEF || r >= 0x20000 && r <= 0x3FFFD
}

func (p *pdfEngine) tokenizeRuns(runs []pdfRun) []pdfToken {
	var tokens []pdfToken
	lastSpace := true
	for _, run := range runs {
		if run.Math != nil {
			tokens = append(tokens, pdfToken{kind: pdfTokMath, style: run.Style, link: run.Link, math: run.Math})
			lastSpace = false
			continue
		}
		if run.Atom != nil {
			tokens = append(tokens, pdfToken{kind: pdfTokAtom, style: run.Style, link: run.Link, atom: run.Atom})
			lastSpace = false
			continue
		}
		var word strings.Builder
		flushWord := func() {
			if word.Len() > 0 {
				tokens = append(tokens, pdfToken{kind: pdfTokWord, text: word.String(), style: run.Style, link: run.Link})
				word.Reset()
				lastSpace = false
			}
		}
		for _, r := range run.Text {
			switch {
			case r == '\n':
				flushWord()
				tokens = append(tokens, pdfToken{kind: pdfTokNewline, style: run.Style, link: run.Link})
				lastSpace = true
			case r == ' ' || r == '\t' || r == '\r' || unicode.IsSpace(r):
				flushWord()
				if !lastSpace {
					tokens = append(tokens, pdfToken{kind: pdfTokSpace, text: " ", style: run.Style, link: run.Link})
					lastSpace = true
				}
			case isWideBreak(r):
				flushWord()
				tokens = append(tokens, pdfToken{kind: pdfTokWide, text: string(r), style: run.Style, link: run.Link})
				lastSpace = false
			default:
				word.WriteRune(r)
				lastSpace = false
			}
		}
		flushWord()
	}
	return tokens
}

// wrapRuns lays out mixed-style inline runs into lines no wider than maxW.
// CJK glyphs and long unbreakable words break cleanly; explicit newlines
// start a new line.
func (p *pdfEngine) wrapRuns(runs []pdfRun, maxW, basePt float64) []pdfLine {
	if maxW < 1 {
		maxW = 1
	}
	var lines []pdfLine
	var cur []pdfRun
	curW := 0.0
	curAbove, curBelow := 0.0, 0.0
	baseAscent := ptToMM(basePt) * 1.03
	baseDescent := ptToMM(basePt) * (pdfLineFactor - 1.03)
	addExtra := func(ascent, descent float64) {
		if d := ascent - baseAscent; d > curAbove {
			curAbove = d
		}
		if d := descent - baseDescent; d > curBelow {
			curBelow = d
		}
	}

	addPiece := func(text string, style pdfTextStyle, link string) {
		if text == "" {
			return
		}
		if n := len(cur); n > 0 && cur[n-1].Math == nil && cur[n-1].Atom == nil && !cur[n-1].HasColor && cur[n-1].Style == style && cur[n-1].Link == link {
			cur[n-1].Text += text
		} else {
			cur = append(cur, pdfRun{Text: text, Style: style, Link: link})
		}
		curW += p.measureText(text, style, basePt)
	}
	trimTrailing := func() {
		for len(cur) > 0 {
			last := &cur[len(cur)-1]
			if last.Math != nil || last.Atom != nil {
				break
			}
			trimmed := strings.TrimRight(last.Text, " ")
			if trimmed == last.Text {
				break
			}
			oldW := p.measureText(last.Text, last.Style, basePt)
			last.Text = trimmed
			newW := p.measureText(trimmed, last.Style, basePt)
			curW -= oldW - newW
			if last.Text == "" {
				cur = cur[:len(cur)-1]
				continue
			}
			break
		}
	}
	flush := func(force bool) {
		if len(cur) == 0 && !force {
			return
		}
		trimTrailing()
		lines = append(lines, pdfLine{runs: cur, width: curW, extraAbove: curAbove, extraBelow: curBelow})
		cur = nil
		curW = 0
		curAbove, curBelow = 0, 0
	}

	for _, tok := range p.tokenizeRuns(runs) {
		switch tok.kind {
		case pdfTokAtom:
			a := tok.atom
			if a == nil || a.width <= 0 {
				continue
			}
			if a.refit != nil && (a.fitWidth || a.width > maxW+0.01) {
				if na := a.refit(maxW); na != nil {
					a = na
				}
			}
			if curW+a.width > maxW && len(cur) > 0 {
				flush(true)
			}
			cur = append(cur, pdfRun{Style: tok.style, Link: tok.link, Atom: a})
			curW += a.width
			addExtra(a.baseline, a.height-a.baseline)
		case pdfTokMath:
			if tok.math == nil || tok.math.widthMM <= 0 {
				continue
			}
			mr := tok.math
			if curW+mr.widthMM > maxW && len(cur) > 0 {
				flush(true)
			}
			if mr.widthMM > maxW {
				mr = mr.scaledTo(maxW)
			}
			cur = append(cur, pdfRun{Style: tok.style, Link: tok.link, Math: mr})
			curW += mr.widthMM
			if mr.res != nil {
				sc := mr.scale
				if sc <= 0 {
					sc = 1
				}
				asc := 0.0
				if mr.res.Bounds.Y < 0 {
					asc = -float64(mr.res.Bounds.Y) * dipMM * sc
				}
				desc := float64(mr.res.Bounds.Y+mr.res.Bounds.Height) * dipMM * sc
				if desc < 0 {
					desc = 0
				}
				addExtra(asc, desc)
			}
		case pdfTokNewline:
			flush(true)
		case pdfTokSpace:
			if len(cur) == 0 {
				continue
			}
			spW := p.measureText(" ", tok.style, basePt)
			if curW+spW > maxW {
				flush(false)
				continue
			}
			addPiece(" ", tok.style, tok.link)
		case pdfTokWide, pdfTokWord:
			tw := p.measureText(tok.text, tok.style, basePt)
			if curW+tw <= maxW {
				addPiece(tok.text, tok.style, tok.link)
				continue
			}
			if len(cur) > 0 {
				flush(true)
			}
			if tw <= maxW {
				addPiece(tok.text, tok.style, tok.link)
				continue
			}
			var chunk strings.Builder
			chunkW := 0.0
			for _, r := range tok.text {
				part := string(r)
				rw := p.measureText(part, tok.style, basePt)
				if rw > maxW && chunk.Len() == 0 {
					if len(cur) > 0 {
						flush(true)
					}
					addPiece(part, tok.style, tok.link)
					flush(true)
					continue
				}
				if chunkW+rw > maxW && chunk.Len() > 0 {
					addPiece(chunk.String(), tok.style, tok.link)
					flush(true)
					chunk.Reset()
					chunkW = 0
				}
				chunk.WriteRune(r)
				chunkW += rw
			}
			if chunk.Len() > 0 {
				addPiece(chunk.String(), tok.style, tok.link)
			}
		}
	}
	if len(cur) > 0 || len(lines) == 0 {
		flush(true)
	}
	return lines
}

func linkablePDFURL(link string) bool {
	l := strings.ToLower(strings.TrimSpace(link))
	return strings.HasPrefix(l, "http://") || strings.HasPrefix(l, "https://") || strings.HasPrefix(l, "mailto:") || strings.HasPrefix(l, "ftp://")
}

// drawLine draws one already-wrapped line at x/yTop within maxW using the
// requested alignment (L/C/R).
func (p *pdfEngine) drawLine(line pdfLine, x, yTop, maxW, basePt float64, align string, color pdfColor, forceBold bool) {
	if len(line.runs) == 0 {
		return
	}
	offset := 0.0
	if align == "C" {
		offset = (maxW - line.width) / 2
	} else if align == "R" {
		offset = maxW - line.width
	}
	if offset < 0 {
		offset = 0
	}
	cx := x + offset
	lineH := pdfLineHeight(basePt)
	for _, run := range line.runs {
		cx += p.drawRun(cx, yTop, lineH, run, basePt, color, forceBold)
	}
}

// drawRun paints one inline run and returns its advance width.
func (p *pdfEngine) drawRun(x, yTop, lineH float64, run pdfRun, basePt float64, baseColor pdfColor, forceBold bool) float64 {
	if run.Math != nil {
		baseline := yTop + ptToMM(basePt)*1.03
		return p.drawMathRun(run.Math, x, baseline, baseColor)
	}
	if run.Atom != nil {
		baseline := yTop + ptToMM(basePt)*1.03
		top := baseline - run.Atom.baseline
		p.drawHTMLAtom(run.Atom, x, top)
		return run.Atom.width
	}
	text := run.Text
	if text == "" {
		return 0
	}
	size := styleFontPt(basePt, run.Style)
	w := p.measureText(text, run.Style, basePt)
	color := baseColor
	if run.HasColor {
		color = run.Color
	} else {
		switch {
		case run.Style&styleLink != 0:
			color = pdfColorLink
		case run.Style&styleCode != 0:
			color = pdfColorCode
		case run.Style&styleMuted != 0:
			color = pdfColorMuted
		}
	}
	if run.Style&styleCode != 0 {
		p.f.SetFillColor(pdfColorCodeBg.r, pdfColorCodeBg.g, pdfColorCodeBg.b)
		p.f.Rect(x-0.25, yTop+0.25, w+0.5, lineH-0.5, "F")
	}
	bold := forceBold || run.Style&styleBold != 0
	baseShift := 0.0
	if run.Style&styleSup != 0 {
		baseShift = -ptToMM(size) * 0.32
	} else if run.Style&styleSub != 0 {
		baseShift = ptToMM(size) * 0.22
	}
	baseline := yTop + ptToMM(basePt)*1.03 + baseShift
	p.drawFontText(x, baseline, text, run.Style, basePt, color, bold)
	if run.Style&(styleUnderline|styleLink) != 0 {
		p.f.SetDrawColor(color.r, color.g, color.b)
		p.f.SetLineWidth(0.16)
		ulY := baseline + ptToMM(basePt)*0.16
		p.f.Line(x, ulY, x+w, ulY)
	}
	if run.Style&styleStrike != 0 {
		p.f.SetDrawColor(color.r, color.g, color.b)
		p.f.SetLineWidth(0.16)
		sy := baseline - ptToMM(size)*0.28
		p.f.Line(x, sy, x+w, sy)
	}
	p.addLinkRect(run.Link, x, yTop, w, lineH)
	return w
}

// renderRuns wraps and draws runs within the context's available width and
// advances p.y. It returns the number of lines drawn.
func (p *pdfEngine) renderRuns(runs []pdfRun, ctx pdfCtx, basePt float64, align string, color pdfColor, forceBold bool) int {
	if len(runs) == 0 {
		return 0
	}
	lines := p.wrapRuns(runs, p.avail(ctx), basePt)
	lineH := pdfLineHeight(basePt)
	x := p.left(ctx)
	maxW := p.avail(ctx)
	for _, line := range lines {
		lh := lineH + line.extraAbove + line.extraBelow
		if p.y+lh > p.contentBottom {
			p.newPage()
		}
		p.drawBars(ctx, p.y, lh)
		p.drawLine(line, x, p.y+line.extraAbove, maxW, basePt, align, color, forceBold)
		p.y += lh
	}
	return len(lines)
}

func (p *pdfEngine) renderRule(ctx pdfCtx) {
	if p.y > p.marginTop+0.01 {
		p.gap(1.5)
	}
	p.ensureSpace(4)
	x := p.left(ctx)
	w := p.avail(ctx)
	p.drawBars(ctx, p.y, 3.2)
	p.f.SetDrawColor(pdfColorBorder.r, pdfColorBorder.g, pdfColorBorder.b)
	p.f.SetLineWidth(0.3)
	p.f.Line(x, p.y+1.6, x+w, p.y+1.6)
	p.y += 3.2
	p.gap(2.0)
}
