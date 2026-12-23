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

//go:embed fonts/DejaVuSans.ttf
var pdfDejaVuFontData []byte

//go:embed fonts/NotoSansSymbols2-Regular.ttf
var pdfSymbols2FontData []byte

//go:embed fonts/NotoSansSymbols-Regular.ttf
var pdfSymbols1FontData []byte

//go:embed fonts/NotoEmoji.ttf
var pdfEmojiFontData []byte

//go:embed fonts/DroidSansThai.ttf
var pdfThaiFontData []byte

//go:embed fonts/DroidSansDevanagari-Regular.ttf
var pdfDevanagariFontData []byte

//go:embed fonts/DroidSansHebrew-Regular.ttf
var pdfHebrewFontData []byte

//go:embed fonts/DroidSansArmenian.ttf
var pdfArmenianFontData []byte

//go:embed fonts/DroidSansGeorgian.ttf
var pdfGeorgianFontData []byte

//go:embed fonts/DroidSansTamil-Regular.ttf
var pdfTamilFontData []byte

//go:embed fonts/NanumGothic-Regular.ttf
var pdfKoreanFontData []byte

//go:embed fonts/DroidSansEthiopic-Regular.ttf
var pdfEthiopicFontData []byte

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
	pdfFontLatin      = "paper"
	pdfFontLatinBold  = "paperb"
	pdfFontCJK        = "papercjk"
	pdfFontMono       = "papermono"
	pdfFontDejaVu     = "paperdv"
	pdfFontSymbols2   = "papersym2"
	pdfFontSymbols1   = "papersym1"
	pdfFontEmoji      = "paperemoji"
	pdfFontThai       = "paperthai"
	pdfFontDevanagari = "paperdeva"
	pdfFontHebrew     = "paperhebr"
	pdfFontArmenian   = "paperarmn"
	pdfFontGeorgian   = "papergeor"
	pdfFontTamil      = "papertaml"
	pdfFontKorean     = "paperkr"
	pdfFontEthiopic   = "paperethi"
	pdfBodyPt         = 10.5
	pdfTablePt        = 9.5
	pdfCodePt         = 8.8
	pdfFooterPt       = 8.0
	pdfPageW          = 210.0
	pdfPageH          = 297.0
	pdfMarginL        = 16.0
	pdfMarginR        = 16.0
	pdfMarginTop      = 16.0
	pdfMarginBottom   = 16.0
	pdfLineFactor     = 1.5
	pdfCodeLineFact   = 1.42
	pdfTablePadX      = 1.6
	pdfTablePadY      = 1.4
	pdfCodePadX       = 2.2
	pdfCodePadY       = 2.0
	pdfMaxImageBytes  = 64 << 20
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
	cov, err := newPDFFonts()
	if err != nil {
		return nil, fmt.Errorf("export: PDF font: %w", err)
	}
	root := newRenderer(src, make(map[string]bool))
	outline := root.doc.Outline()
	title := strings.TrimSpace(opts.Title)
	if title == "" {
		if len(outline) > 0 {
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
		anchorLabels: make([]string, len(outline)),
	}
	for i, o := range outline {
		p.anchorLabels[i] = o.Text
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
	registerPDFFonts(f)
	p.prepareHTML(root.doc)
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
	p.finishInternalLinks()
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

// pdfFontEntry is one fallback font family with its coverage map.
type pdfFontEntry struct {
	family string
	cov    *pdfFontCoverage
}

// pdfFonts pairs the Latin/symbol fonts (regular and bold) with the CJK
// fallback, a monospace face for code, a bold composer, and a stack of
// fallback fonts covering symbols, emoji and additional scripts. Each text
// run is split by rune coverage at measurement and drawing time so English,
// Chinese, emoji and rare characters can share one line; code uses real
// monospace glyphs; Latin bold uses real bold outlines (other bold faces are
// simulated with text rendering mode 2 when no bold cut exists).
type pdfFonts struct {
	latin  *pdfFontCoverage
	bold   *pdfFontCoverage
	cjk    *pdfFontCoverage
	mono   *pdfFontCoverage
	emoji  *pdfFontCoverage
	remaps map[string]map[rune]rune
	extra  []pdfFontEntry
}

func registerPDFFonts(f *fpdf.Fpdf) {
	f.AddUTF8FontFromBytes(pdfFontLatin, "", pdfLatinFontData)
	f.AddUTF8FontFromBytes(pdfFontLatinBold, "", pdfLatinBoldFontData)
	f.AddUTF8FontFromBytes(pdfFontCJK, "", pdfFontData)
	f.AddUTF8FontFromBytes(pdfFontMono, "", pdfMonoFontData)
	f.AddUTF8FontFromBytes(pdfFontDejaVu, "", pdfDejaVuFontData)
	f.AddUTF8FontFromBytes(pdfFontSymbols2, "", pdfSymbols2FontData)
	f.AddUTF8FontFromBytes(pdfFontSymbols1, "", pdfSymbols1FontData)
	f.AddUTF8FontFromBytes(pdfFontEmoji, "", pdfEmojiFontData)
	f.AddUTF8FontFromBytes(pdfFontThai, "", pdfThaiFontData)
	f.AddUTF8FontFromBytes(pdfFontDevanagari, "", pdfDevanagariFontData)
	f.AddUTF8FontFromBytes(pdfFontHebrew, "", pdfHebrewFontData)
	f.AddUTF8FontFromBytes(pdfFontArmenian, "", pdfArmenianFontData)
	f.AddUTF8FontFromBytes(pdfFontGeorgian, "", pdfGeorgianFontData)
	f.AddUTF8FontFromBytes(pdfFontTamil, "", pdfTamilFontData)
	f.AddUTF8FontFromBytes(pdfFontKorean, "", pdfKoreanFontData)
	f.AddUTF8FontFromBytes(pdfFontEthiopic, "", pdfEthiopicFontData)
}

func newPDFFonts() (*pdfFonts, error) {
	cov := func(data []byte) (*pdfFontCoverage, error) { return newPDFFontCoverage(data) }
	latin, err := cov(pdfLatinFontData)
	if err != nil {
		return nil, err
	}
	bold, err := cov(pdfLatinBoldFontData)
	if err != nil {
		return nil, err
	}
	cjk, err := cov(pdfFontData)
	if err != nil {
		return nil, err
	}
	mono, err := cov(pdfMonoFontData)
	if err != nil {
		return nil, err
	}
	emoji, err := cov(pdfEmojiFontData)
	if err != nil {
		return nil, err
	}
	extra := []pdfFontEntry{
		{family: pdfFontDejaVu, cov: nil},
		{family: pdfFontSymbols2, cov: nil},
		{family: pdfFontSymbols1, cov: nil},
		{family: pdfFontThai, cov: nil},
		{family: pdfFontDevanagari, cov: nil},
		{family: pdfFontHebrew, cov: nil},
		{family: pdfFontArmenian, cov: nil},
		{family: pdfFontGeorgian, cov: nil},
		{family: pdfFontTamil, cov: nil},
		{family: pdfFontKorean, cov: nil},
		{family: pdfFontEthiopic, cov: nil},
	}
	data := [][]byte{pdfDejaVuFontData, pdfSymbols2FontData, pdfSymbols1FontData, pdfThaiFontData, pdfDevanagariFontData, pdfHebrewFontData, pdfArmenianFontData, pdfGeorgianFontData, pdfTamilFontData, pdfKoreanFontData, pdfEthiopicFontData}
	for i := range extra {
		c, err := cov(data[i])
		if err != nil {
			return nil, err
		}
		extra[i].cov = c
	}
	return &pdfFonts{
		latin: latin, bold: bold, cjk: cjk, mono: mono, emoji: emoji, extra: extra,
		remaps: map[string]map[rune]rune{
			pdfFontCJK:      pdfRemapCJK,
			pdfFontDejaVu:   pdfRemapDejaVu,
			pdfFontSymbols2: pdfRemapSymbols2,
			pdfFontSymbols1: pdfRemapSymbols1,
			pdfFontEmoji:    pdfRemapEmoji,
		},
	}, nil
}

type pdfFontSegment struct {
	family string
	text   string
}

func (f *pdfFonts) fontHas(family string, cov *pdfFontCoverage, r rune) bool {
	if r <= 0xFFFF {
		return cov.has(r)
	}
	if m := f.remaps[family]; m != nil {
		if mapped, ok := m[r]; ok {
			return cov.has(mapped)
		}
	}
	return false
}

func (f *pdfFonts) mapRune(family string, r rune) rune {
	if r > 0xFFFF {
		if m := f.remaps[family]; m != nil {
			if mapped, ok := m[r]; ok {
				return mapped
			}
		}
	}
	return r
}

func (f *pdfFonts) extraFamily(r rune) string {
	// Prefer the dedicated emoji face for emoji code points so they all draw
	// from one consistent monochrome set before trying text/symbol fallbacks.
	if f.fontHas(pdfFontEmoji, f.emoji, r) {
		return pdfFontEmoji
	}
	for _, e := range f.extra {
		if f.fontHas(e.family, e.cov, r) {
			return e.family
		}
	}
	return ""
}

func (f *pdfFonts) familyFor(r rune, style pdfTextStyle) string {
	if style&(styleCode|styleMono) != 0 {
		if f.fontHas(pdfFontMono, f.mono, r) {
			return pdfFontMono
		}
		if f.fontHas(pdfFontCJK, f.cjk, r) {
			return pdfFontCJK
		}
		if f.fontHas(pdfFontLatin, f.latin, r) {
			return pdfFontLatin
		}
		if fam := f.extraFamily(r); fam != "" {
			return fam
		}
		return pdfFontMono
	}
	if style&styleBold != 0 {
		if f.fontHas(pdfFontLatinBold, f.bold, r) {
			return pdfFontLatinBold
		}
		if f.fontHas(pdfFontLatin, f.latin, r) {
			return pdfFontLatin
		}
		if f.fontHas(pdfFontCJK, f.cjk, r) {
			return pdfFontCJK
		}
		if fam := f.extraFamily(r); fam != "" {
			return fam
		}
		return pdfFontLatinBold
	}
	if f.fontHas(pdfFontLatin, f.latin, r) {
		return pdfFontLatin
	}
	if f.fontHas(pdfFontCJK, f.cjk, r) {
		return pdfFontCJK
	}
	if fam := f.extraFamily(r); fam != "" {
		return fam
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
		b.WriteRune(f.mapRune(rf, r))
	}
	if b.Len() > 0 {
		out = append(out, pdfFontSegment{family: fam, text: b.String()})
	}
	return out
}

// sanitize replaces runes neither embedded font can draw with '?' and removes
// invisible format characters (variation selectors, ZWJ). Newlines survive so
// the layout can break lines; other control characters become spaces.
func (c *pdfFonts) supports(r rune) bool {
	if c.fontHas(pdfFontLatin, c.latin, r) || c.fontHas(pdfFontLatinBold, c.bold, r) ||
		c.fontHas(pdfFontCJK, c.cjk, r) || c.fontHas(pdfFontMono, c.mono, r) ||
		c.fontHas(pdfFontEmoji, c.emoji, r) {
		return true
	}
	for _, e := range c.extra {
		if c.fontHas(e.family, e.cov, r) {
			return true
		}
	}
	return false
}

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
		case c.supports(r):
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
