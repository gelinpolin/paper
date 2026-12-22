package export

import (
	"bytes"
	_ "embed"
	"fmt"
	"math"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/go-pdf/fpdf"
	"golang.org/x/image/font/sfnt"
)

//go:embed fonts/DroidSans.ttf
var pdfLatinFontData []byte

//go:embed fonts/DroidSans-Bold.ttf
var pdfLatinBoldFontData []byte

//go:embed fonts/DroidSansFallbackFull.ttf
var pdfFontData []byte

//go:embed fonts/LiberationMono-Regular.ttf
var pdfMonoFontData []byte

// PDFImage is one rendered diagram for PDF output. Data holds PNG, JPEG or
// GIF bytes; Width and Height are its natural display size in DIPs (CSS
// pixels). The PDF renderer scales it to fit the page while keeping the whole
// diagram visible.
type PDFImage struct {
	Data          []byte
	Width, Height float32
}

// PDFCodeTone is the print-safe colour category of a highlighted code span.
type PDFCodeTone uint8

const (
	PDFCodeText PDFCodeTone = iota
	PDFCodeKeyword
	PDFCodeType
	PDFCodeFunction
	PDFCodeProperty
	PDFCodeString
	PDFCodeRegexp
	PDFCodeHeading
	PDFCodeComment
	PDFCodeDeleted
)

// PDFCodeToken is one highlighted span of a code line; Start and End are byte
// offsets within that line.
type PDFCodeToken struct {
	Start, End int
	Tone       PDFCodeTone
}

// PDFCodeHighlighter tokenizes one code block. The returned slice has one entry
// per line of code (split by '\n', matching the line count). Returning nil
// leaves the code uncoloured (plain monospace).
type PDFCodeHighlighter func(lang, code string) [][]PDFCodeToken

// PDFOptions controls PDF output. BaseDir resolves relative Markdown image
// paths (usually the document's folder); empty leaves relative images as
// alt-text placeholders. Mermaid, when set, renders a Mermaid fence to a
// full diagram image; nil or an error falls back to a readable code block.
// Code, when set, supplies syntax-highlight spans for fenced code blocks;
// nil renders plain monospace text.
type PDFOptions struct {
	Title   string
	BaseDir string
	Mermaid func(source string) (PDFImage, error)
	Code    PDFCodeHighlighter
}

const (
	pdfFontLatin     = "paper"
	pdfFontLatinBold = "paperb"
	pdfFontCJK       = "papercjk"
	pdfFontMono      = "papermono"
	pdfBodyPt        = 10.5
	pdfTablePt       = 9.5
	pdfCodePt        = 8.8
	pdfFooterPt      = 8.0
	pdfPageW         = 210.0
	pdfPageH         = 297.0
	pdfMarginL       = 16.0
	pdfMarginR       = 16.0
	pdfMarginTop     = 16.0
	pdfMarginBottom  = 16.0
	pdfLineFactor    = 1.5
	pdfCodeLineFact  = 1.42
	pdfTablePadX     = 1.6
	pdfTablePadY     = 1.4
	pdfCodePadX      = 2.2
	pdfCodePadY      = 2.0
	pdfMaxImageBytes = 64 << 20
)

func ptToMM(pt float64) float64 { return pt * 25.4 / 72.0 }

func pdfLineHeight(pt float64) float64 { return ptToMM(pt) * pdfLineFactor }

type pdfColor struct{ r, g, b int }

var (
	pdfColorBody   = pdfColor{31, 35, 40}
	pdfColorMuted  = pdfColor{98, 106, 115}
	pdfColorLink   = pdfColor{9, 105, 218}
	pdfColorCode   = pdfColor{55, 61, 68}
	pdfColorBorder = pdfColor{208, 215, 222}
	pdfColorCodeBg = pdfColor{243, 245, 247}
	pdfColorHeadBg = pdfColor{243, 245, 247}
	pdfColorQuote  = pdfColor{205, 210, 216}
)

// PDF renders src as a paginated A4 PDF. Markdown source is only read; every
// table row is rendered in full (no editor collapse/clipping), and Mermaid
// fences use opts.Mermaid to draw the complete diagram scaled to fit the page
// (falling back to code on failure). The document remains readable without
// scripts or external resources.
func PDF(src string, opts PDFOptions) ([]byte, error) {
	src = normalizeSource(src)
	cov, err := newPDFFonts(pdfLatinFontData, pdfLatinBoldFontData, pdfFontData, pdfMonoFontData)
	if err != nil {
		return nil, fmt.Errorf("export: PDF font: %w", err)
	}
	root := newRenderer(src, make(map[string]bool))
	title := strings.TrimSpace(opts.Title)
	if title == "" {
		if outline := root.doc.Outline(); len(outline) > 0 {
			title = strings.TrimSpace(outline[0].Text)
		}
	}
	if title == "" {
		title = "Untitled"
	}
	p := &pdfEngine{
		f:            fpdf.New("P", "mm", "A4", ""),
		cov:          cov,
		title:        cov.sanitize(title),
		opts:         opts,
		pageW:        pdfPageW,
		pageH:        pdfPageH,
		marginL:      pdfMarginL,
		marginR:      pdfMarginR,
		marginTop:    pdfMarginTop,
		marginBottom: pdfMarginBottom,
		diagramCache: make(map[string]pdfDiagramResult),
	}
	p.contentW = p.pageW - p.marginL - p.marginR
	p.contentBottom = p.pageH - p.marginBottom
	defer p.closeMath()
	f := p.f
	f.SetMargins(p.marginL, p.marginTop, p.marginR)
	f.SetAutoPageBreak(false, 0)
	f.SetTitle(p.title, true)
	f.SetAuthor("Paper", true)
	f.SetCreator("Paper", true)
	f.SetSubject(p.title, true)
	f.AddUTF8FontFromBytes(pdfFontLatin, "", pdfLatinFontData)
	f.AddUTF8FontFromBytes(pdfFontLatinBold, "", pdfLatinBoldFontData)
	f.AddUTF8FontFromBytes(pdfFontCJK, "", pdfFontData)
	f.AddUTF8FontFromBytes(pdfFontMono, "", pdfMonoFontData)
	if err := f.Error(); err != nil {
		return nil, fmt.Errorf("export: PDF font: %w", err)
	}
	f.SetFont(pdfFontLatin, "", pdfBodyPt)
	f.AliasNbPages("")
	f.SetFooterFunc(func() {
		text := p.cov.sanitize(fmt.Sprintf("%s · %d / {nb}", p.title, f.PageNo()))
		w := p.measureText(text, 0, pdfFooterPt)
		x := p.marginL + (p.contentW-w)/2
		if x < p.marginL {
			x = p.marginL
		}
		p.drawFontText(x, p.pageH-7, text, 0, pdfFooterPt, pdfColorMuted, false)
	})
	f.AddPage()
	p.y = p.marginTop
	p.renderBlocks(root, pdfCtx{})
	if err := f.Error(); err != nil {
		return nil, fmt.Errorf("export: PDF: %w", err)
	}
	var buf bytes.Buffer
	if err := f.Output(&buf); err != nil {
		return nil, fmt.Errorf("export: PDF output: %w", err)
	}
	return buf.Bytes(), nil
}

// pdfFontCoverage answers whether one embedded font has a glyph for a rune.
type pdfFontCoverage struct {
	font *sfnt.Font
	buf  sfnt.Buffer
	have map[rune]bool
}

func newPDFFontCoverage(data []byte) (*pdfFontCoverage, error) {
	f, err := sfnt.Parse(data)
	if err != nil {
		return nil, err
	}
	return &pdfFontCoverage{font: f, have: make(map[rune]bool, 4096)}, nil
}

func (c *pdfFontCoverage) has(r rune) bool {
	if v, ok := c.have[r]; ok {
		return v
	}
	gi, err := c.font.GlyphIndex(&c.buf, r)
	ok := err == nil && gi != 0
	c.have[r] = ok
	return ok
}

// pdfFonts pairs the Latin/symbol fonts (regular and bold) with the CJK
// fallback, a monospace face for code and the bold composer. Each text run is
// split by rune coverage at measurement and drawing time so English and
// Chinese can share one line, code uses real monospace glyphs, and Latin bold
// uses real bold outlines (CJK bold is still simulated with text rendering
// mode 2 because the fallback face has no bold cut).
type pdfFonts struct {
	latin *pdfFontCoverage
	bold  *pdfFontCoverage
	cjk   *pdfFontCoverage
	mono  *pdfFontCoverage
}

func newPDFFonts(latinData, boldData, cjkData, monoData []byte) (*pdfFonts, error) {
	latin, err := newPDFFontCoverage(latinData)
	if err != nil {
		return nil, err
	}
	bold, err := newPDFFontCoverage(boldData)
	if err != nil {
		return nil, err
	}
	cjk, err := newPDFFontCoverage(cjkData)
	if err != nil {
		return nil, err
	}
	mono, err := newPDFFontCoverage(monoData)
	if err != nil {
		return nil, err
	}
	return &pdfFonts{latin: latin, bold: bold, cjk: cjk, mono: mono}, nil
}

type pdfFontSegment struct {
	family string
	text   string
}

func (f *pdfFonts) familyFor(r rune, style pdfTextStyle) string {
	if style&styleCode != 0 {
		if f.mono.has(r) {
			return pdfFontMono
		}
		if f.cjk.has(r) {
			return pdfFontCJK
		}
		if f.latin.has(r) {
			return pdfFontLatin
		}
		return pdfFontLatin
	}
	if style&styleBold != 0 {
		if f.bold.has(r) {
			return pdfFontLatinBold
		}
		if f.cjk.has(r) {
			return pdfFontCJK
		}
		if f.latin.has(r) {
			return pdfFontLatin
		}
		return pdfFontLatin
	}
	if f.latin.has(r) {
		return pdfFontLatin
	}
	if f.cjk.has(r) {
		return pdfFontCJK
	}
	return pdfFontLatin
}

func (f *pdfFonts) segments(s string, style pdfTextStyle) []pdfFontSegment {
	if s == "" {
		return nil
	}
	var out []pdfFontSegment
	var b strings.Builder
	fam := ""
	for _, r := range s {
		rf := f.familyFor(r, style)
		if fam != "" && rf != fam {
			out = append(out, pdfFontSegment{family: fam, text: b.String()})
			b.Reset()
		}
		fam = rf
		b.WriteRune(r)
	}
	if b.Len() > 0 {
		out = append(out, pdfFontSegment{family: fam, text: b.String()})
	}
	return out
}

// sanitize replaces runes neither embedded font can draw with '?' and removes
// invisible format characters (variation selectors, ZWJ). Newlines survive so
// the layout can break lines; other control characters become spaces.
func (c *pdfFonts) sanitize(s string) string {
	if s == "" {
		return s
	}
	ascii := true
	for i := 0; i < len(s); i++ {
		if (s[i] < 0x20 && s[i] != '\n') || s[i] >= 0x7f {
			ascii = false
			break
		}
	}
	if ascii {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch {
		case r == '\n':
			b.WriteByte('\n')
		case r == '\t':
			b.WriteByte(' ')
		case r < 0x20 || r == 0x7f:
			b.WriteByte(' ')
		case r == '\u00a0':
			b.WriteByte(' ')
		case r == '\u200b' || r == '\u200c' || r == '\u200d' || r == '\u2060' || r == '\ufeff':
			// invisible format characters
		case r >= 0xFE00 && r <= 0xFE0F:
			// variation selectors
		case r == utf8.RuneError:
			b.WriteByte('?')
		case unicode.Is(unicode.Cf, r):
			// other invisible format characters
		case c.latin.has(r) || c.bold.has(r) || c.cjk.has(r) || c.mono.has(r):
			b.WriteRune(r)
		default:
			b.WriteByte('?')
		}
	}
	return b.String()
}

func clamp64(v, lo, hi float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
