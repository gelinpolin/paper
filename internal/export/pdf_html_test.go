package export

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gelinpolin/paper/internal/htmlcss"
)

func nearf(a, b, tol float64) bool {
	d := a - b
	if d < 0 {
		d = -d
	}
	return d <= tol
}

// testHTMLLayout computes and lays out one raw HTML block with the same entry
// point renderHTMLBlock uses, returning the computed tree and layout.
func testHTMLLayout(t *testing.T, p *pdfEngine, raw string) (*htmlcss.Node, *htmlLayout) {
	t.Helper()
	root := htmlcss.ParseFragment(raw)
	p.addHTMLRules(root)
	rootFontPx := float32(pdfBodyPt * 96.0 / 72.0)
	htmlcss.Compute(root, p.htmlRules, rootFontPx)
	base := htmlTextStyle{sizePt: pdfBodyPt, color: htmlDefaultCol(pdfColorBody)}
	state := &htmlLayoutState{p: p, out: &htmlLayout{}, base: base, baseFontPx: float64(rootFontPx)}
	ctx := htmlStyleCtx{base: base, baseFontPx: float64(rootFontPx), align: root.Style.TextAlign}
	h := state.layoutBlockChildren(root, 0, 0, p.contentW, ctx)
	state.out.width = p.contentW
	state.out.height = h
	return root, state.out
}

func htmlLayoutLinesText(l *htmlLayout) []string {
	if l == nil {
		return nil
	}
	out := make([]string, 0, len(l.lines))
	for _, line := range l.lines {
		var b strings.Builder
		for _, r := range line.runs {
			b.WriteString(r.text)
		}
		out = append(out, b.String())
	}
	return out
}

func htmlLayoutAllText(l *htmlLayout) string {
	if l == nil {
		return ""
	}
	var b strings.Builder
	for _, line := range l.lines {
		for _, r := range line.runs {
			b.WriteString(r.text)
		}
		for _, a := range line.atoms {
			if a.layout != nil {
				b.WriteString(htmlLayoutAllText(a.layout))
			}
			if a.hasImage {
				b.WriteString("[img]")
			}
		}
	}
	return b.String()
}

func htmlLayoutAllRuns(l *htmlLayout) []htmlTextRunDraw {
	if l == nil {
		return nil
	}
	var out []htmlTextRunDraw
	for _, line := range l.lines {
		out = append(out, line.runs...)
		for _, a := range line.atoms {
			if a != nil && a.layout != nil {
				out = append(out, htmlLayoutAllRuns(a.layout)...)
			}
		}
	}
	return out
}

func findRunExact(l *htmlLayout, want string) (htmlTextRunDraw, bool) {
	for _, line := range l.lines {
		for _, r := range line.runs {
			if r.text == want {
				return r, true
			}
		}
	}
	return htmlTextRunDraw{}, false
}

func findHTMLBoxWhere(l *htmlLayout, match func(htmlBoxDraw) bool) (htmlBoxDraw, bool) {
	for _, b := range l.boxes {
		if match(b) {
			return b, true
		}
	}
	return htmlBoxDraw{}, false
}

func TestPDFHTMLBlockLayout(t *testing.T) {
	p := testPDFEngine(t)
	t.Cleanup(p.closeMath)
	const raw = "<style>\n" +
		".note { background-color: #f5f5f5; padding: 12px; border: 2px solid #333; border-radius: 8px; }\n" +
		".flexrow { display: flex; justify-content: space-between; align-items: center; gap: 10px; border: 1px solid #ccc; padding: 4px; }\n" +
		".centerbox { width: 50%; margin: 0 auto; text-align: center; background-color: #eef; border: 1px solid #06c; padding: 4px; }\n" +
		".rightbox { width: 90px; text-align: right; background-color: #efe; border: 1px solid #3a3; }\n" +
		"</style>\n" +
		"<div class=\"note\">\n  <strong>Important</strong>\n  <p>Notice content.</p>\n</div>\n" +
		"<div class=\"flexrow\"><div style=\"width: 80px;\">LEFT</div><div style=\"width: 90px; color: #06c;\">RIGHT</div></div>\n" +
		"<div class=\"centerbox\">CENTER</div>\n" +
		"<div class=\"rightbox\">RIGHTALIGN</div>\n" +
		"<div style=\"display: none\">HIDDEN</div>\n" +
		"<pre>\n  a   b\n    c\n</pre>\n" +
		"<hr>\n"
	_, layout := testHTMLLayout(t, p, raw)
	if layout.height <= 0 {
		t.Fatalf("layout height = %v", layout.height)
	}
	allText := htmlLayoutAllText(layout)
	for _, want := range []string{"Important", "Notice content.", "LEFT", "RIGHT", "CENTER", "RIGHTALIGN", "  a   b", "    c"} {
		if !strings.Contains(allText, want) {
			t.Errorf("layout text missing %q; got %q", want, allText)
		}
	}
	if strings.Contains(allText, "HIDDEN") {
		t.Errorf("display:none content leaked into layout: %q", allText)
	}

	// Class rule box: background, padding, solid border and radius.
	note, ok := findHTMLBoxWhere(layout, func(b htmlBoxDraw) bool {
		return b.hasBg && b.bg.r == 245 && b.bg.g == 245 && b.bg.b == 245
	})
	if !ok {
		t.Fatalf("note box not found in %+v", layout.boxes)
	}
	if !note.hasBorder || !nearf(note.borderW, 2*htmlCssPxMM, 0.01) || note.borderCol.r != 0x33 || note.borderCol.g != 0x33 {
		t.Errorf("note border = has=%v w=%v col=%+v", note.hasBorder, note.borderW, note.borderCol)
	}
	if !nearf(note.radius, 8*htmlCssPxMM, 0.01) || !nearf(note.w, p.contentW, 0.05) || note.h <= 10 {
		t.Errorf("note geometry w=%v h=%v radius=%v, want w=%v h>10 radius=%v", note.w, note.h, note.radius, p.contentW, 8*htmlCssPxMM)
	}
	introRun, ok := findRunExact(layout, "Important")
	if !ok || introRun.style&styleBold == 0 {
		t.Errorf("strong run = %+v ok=%v, want bold", introRun, ok)
	}

	// Flex row: gap plus justify-content space-between places items at the
	// content edges; the second item's fixed width controls its text start.
	flexBox, ok := findHTMLBoxWhere(layout, func(b htmlBoxDraw) bool {
		return b.hasBorder && b.borderCol.r == 0xcc && b.borderCol.g == 0xcc && b.borderCol.b == 0xcc
	})
	if !ok {
		t.Fatal("flex container border box not found")
	}
	leftRun, okL := findRunExact(layout, "LEFT")
	rightRun, okR := findRunExact(layout, "RIGHT")
	if !okL || !okR {
		t.Fatalf("flex runs missing: left=%v right=%v", okL, okR)
	}
	contentX := 1*htmlCssPxMM + 4*htmlCssPxMM
	contentW := flexBox.w - 2*1*htmlCssPxMM - 2*4*htmlCssPxMM
	if !nearf(leftRun.x, contentX, 0.3) {
		t.Errorf("LEFT x = %v, want ~%v", leftRun.x, contentX)
	}
	wantRightX := contentX + contentW - 90*htmlCssPxMM
	if !nearf(rightRun.x, wantRightX, 0.3) {
		t.Errorf("RIGHT x = %v, want ~%v", rightRun.x, wantRightX)
	}
	if rightRun.color.r != 0 || rightRun.color.g != 0x66 || rightRun.color.b != 0xcc {
		t.Errorf("RIGHT color = %+v, want #06c", rightRun.color)
	}

	// width: 50%; margin: 0 auto centers the box horizontally.
	centerBox, ok := findHTMLBoxWhere(layout, func(b htmlBoxDraw) bool {
		return b.hasBorder && b.borderCol.r == 0 && b.borderCol.g == 0x66 && b.borderCol.b == 0xcc
	})
	if !ok {
		t.Fatal("centered box not found")
	}
	wantW := p.contentW * 0.5
	if !nearf(centerBox.w, wantW, 0.2) || !nearf(centerBox.x, (p.contentW-wantW)/2, 0.2) {
		t.Errorf("centered box x=%v w=%v, want x=%v w=%v", centerBox.x, centerBox.w, (p.contentW-wantW)/2, wantW)
	}

	// text-align: right aligns the line to the inner right edge of the box.
	rightBox, ok := findHTMLBoxWhere(layout, func(b htmlBoxDraw) bool {
		return b.hasBorder && b.borderCol.r == 0x33 && b.borderCol.g == 0xaa && b.borderCol.b == 0x33
	})
	if !ok {
		t.Fatal("right-aligned box not found")
	}
	alignRun, ok := findRunExact(layout, "RIGHTALIGN")
	if !ok {
		t.Fatal("right-aligned run not found")
	}
	wantRight := rightBox.x + rightBox.w - 1*htmlCssPxMM
	if !nearf(alignRun.x+alignRun.width, wantRight, 0.3) {
		t.Errorf("right-aligned run right edge = %v, want ~%v", alignRun.x+alignRun.width, wantRight)
	}

	// <pre> preserves spaces/newlines and ignores one leading newline only.
	lines := htmlLayoutLinesText(layout)
	lineIdx := func(want string) int {
		for i, s := range lines {
			if s == want {
				return i
			}
		}
		return -1
	}
	aIdx, cIdx := lineIdx("  a   b"), lineIdx("    c")
	if aIdx < 0 || cIdx < 0 {
		t.Fatalf("pre lines missing in %q", lines)
	}
	if aIdx > 0 && lines[aIdx-1] == "" {
		t.Errorf("pre produced a leading empty line before %q: %q", "  a   b", lines)
	}
	if cIdx != aIdx+1 {
		t.Errorf("pre lines not consecutive: a=%d c=%d (%q)", aIdx, cIdx, lines)
	}

	// <hr> paints a thin rule box.
	hrOK := false
	for _, b := range layout.boxes {
		if b.hasBg && b.bg.r == pdfColorBorder.r && b.bg.g == pdfColorBorder.g && b.bg.b == pdfColorBorder.b && nearf(b.h, htmlCssPxMM, 0.02) {
			hrOK = true
			break
		}
	}
	if !hrOK {
		t.Errorf("hr rule box not found in %+v", layout.boxes)
	}
}

func TestPDFHTMLInlineCSSAndNestedMarkdown(t *testing.T) {
	p := testPDFEngine(t)
	t.Cleanup(p.closeMath)
	p.htmlRules = htmlcss.ParseStylesheet(".cls { color: #008000; font-weight: 700; }")
	src := "前 <span>PLAIN</span> 与 <span style=\"color: red; background-color: #ff0; padding: 2px;\">**BOLD** *ITAL* \x60CODE\x60 [LINK](https://example.com)</span> 与 <mark>MARK</mark> 与 <kbd>KBD</kbd> 与 <span class=\"cls\">CLASS</span> 后"
	r := newRenderer(src, make(map[string]bool))
	var runs []pdfRun
	p.collectInline(r, 0, len(src), 0, "", pdfBodyPt, &runs)
	var visible strings.Builder
	var atoms []*htmlAtomDraw
	for _, run := range runs {
		if run.Atom != nil {
			atoms = append(atoms, run.Atom)
			continue
		}
		visible.WriteString(run.Text)
	}
	vis := visible.String()
	if !strings.Contains(vis, "PLAIN") || !strings.Contains(vis, "前") || !strings.Contains(vis, "后") {
		t.Errorf("visible text = %q, want plain inner text and surrounding text", vis)
	}
	for _, bad := range []string{"<span", "</span>", "<mark>", "<kbd>", "<u>", "</u>"} {
		if strings.Contains(vis, bad) {
			t.Errorf("raw tag %q leaked into visible text %q", bad, vis)
		}
	}
	if len(atoms) != 4 {
		t.Fatalf("got %d inline HTML atoms, want 4 (styled span, mark, kbd, cls)", len(atoms))
	}
	findAtom := func(needle string) *htmlAtomDraw {
		for _, a := range atoms {
			if strings.Contains(htmlLayoutAllText(a.layout), needle) {
				return a
			}
		}
		return nil
	}
	styled := findAtom("BOLD")
	if styled == nil {
		t.Fatalf("styled span atom missing (texts: %q)", func() string {
			var b strings.Builder
			for _, a := range atoms {
				b.WriteString(htmlLayoutAllText(a.layout))
				b.WriteByte('|')
			}
			return b.String()
		}())
	}
	styledText := htmlLayoutAllText(styled.layout)
	if strings.Contains(styledText, "**") || strings.Contains(styledText, "](http") || strings.Contains(styledText, "\x60") {
		t.Errorf("Markdown markers leaked inside styled span: %q", styledText)
	}
	if !strings.Contains(styledText, "BOLD") || !strings.Contains(styledText, "ITAL") || !strings.Contains(styledText, "CODE") || !strings.Contains(styledText, "LINK") {
		t.Errorf("styled span text = %q", styledText)
	}
	styledRuns := htmlLayoutAllRuns(styled.layout)
	checkStyle := func(text string, style pdfTextStyle, link string) {
		for _, rr := range styledRuns {
			if rr.text == text {
				if style != 0 && rr.style&style == 0 {
					t.Errorf("%q style = %v, want bit %v", text, rr.style, style)
				}
				if link != "" && rr.link != link {
					t.Errorf("%q link = %q, want %q", text, rr.link, link)
				}
				if rr.color.r != 255 || rr.color.g != 0 || rr.color.b != 0 {
					t.Errorf("%q color = %+v, want red", text, rr.color)
				}
				return
			}
		}
		t.Errorf("style run %q not found in %+v", text, styledRuns)
	}
	checkStyle("BOLD", styleBold, "")
	checkStyle("ITAL", styleItalic, "")
	checkStyle("CODE", styleMono, "")
	checkStyle("LINK", 0, "https://example.com")
	// The styled span's background/padding becomes a painted inline box.
	bgOK := false
	for _, b := range styled.layout.boxes {
		if b.hasBg && b.bg.r == 255 && b.bg.g == 255 && b.bg.b == 0 {
			bgOK = true
		}
	}
	if !bgOK {
		t.Errorf("styled span background box missing: %+v", styled.layout.boxes)
	}

	mark := findAtom("MARK")
	if mark == nil {
		t.Fatal("mark atom missing")
	}
	markBoxOK := false
	for _, b := range mark.layout.boxes {
		if b.hasBg && b.bg.r == 255 && b.bg.g == 245 && b.bg.b == 157 {
			markBoxOK = true
		}
	}
	if !markBoxOK {
		t.Errorf("mark background box missing: %+v", mark.layout.boxes)
	}

	kbd := findAtom("KBD")
	if kbd == nil {
		t.Fatal("kbd atom missing")
	}
	kbdMono := false
	for _, rr := range htmlLayoutAllRuns(kbd.layout) {
		if rr.text == "KBD" && rr.style&styleMono != 0 {
			kbdMono = true
		}
	}
	if !kbdMono {
		t.Errorf("kbd did not render monospace: %+v", htmlLayoutAllRuns(kbd.layout))
	}

	cls := findAtom("CLASS")
	if cls == nil {
		t.Fatal("class styled span atom missing")
	}
	clsOK := false
	for _, rr := range htmlLayoutAllRuns(cls.layout) {
		if rr.text == "CLASS" && rr.style&styleBold != 0 && rr.color.g == 0x80 && rr.color.r == 0 && rr.color.b == 0 {
			clsOK = true
		}
	}
	if !clsOK {
		t.Errorf("class span style not applied: %+v", htmlLayoutAllRuns(cls.layout))
	}
}

func TestPDFHTMLImagesAndPlaceholders(t *testing.T) {
	p := testPDFEngine(t)
	t.Cleanup(p.closeMath)
	dir := t.TempDir()
	p.opts.BaseDir = dir
	if err := os.WriteFile(filepath.Join(dir, "pic.png"), testPNG(t, 40, 30), 0o644); err != nil {
		t.Fatal(err)
	}
	src := "前 ![本地](pic.png) 与 <img src=\"pic.png\" alt=\"HTML 图\" style=\"width: 32px; height: 24px;\"> 和 ![缺](missing.png) 与 <img src=\"missing.png\" alt=\"缺失图\"> 后"
	r := newRenderer(src, make(map[string]bool))
	var runs []pdfRun
	p.collectInline(r, 0, len(src), 0, "", pdfBodyPt, &runs)
	var text strings.Builder
	var atoms []*htmlAtomDraw
	for _, run := range runs {
		if run.Atom != nil {
			atoms = append(atoms, run.Atom)
			continue
		}
		text.WriteString(run.Text)
	}
	if len(atoms) != 2 {
		t.Fatalf("got %d image atoms, want 2; text=%q", len(atoms), text.String())
	}
	for i, a := range atoms {
		if !a.hasImage || len(a.image) == 0 || a.imgW <= 0 || a.imgH <= 0 {
			t.Errorf("atom %d has no embedded image: has=%v bytes=%d w=%v h=%v", i, a.hasImage, len(a.image), a.imgW, a.imgH)
		}
	}
	if !nearf(atoms[0].imgW, 40*htmlCssPxMM, 0.05) || !nearf(atoms[0].imgH, 30*htmlCssPxMM, 0.05) {
		t.Errorf("Markdown image size = %v x %v, want natural 40x30 px", atoms[0].imgW, atoms[0].imgH)
	}
	if !nearf(atoms[1].imgW, 32*htmlCssPxMM, 0.05) || !nearf(atoms[1].imgH, 24*htmlCssPxMM, 0.05) {
		t.Errorf("HTML image size = %v x %v, want 32x24 px", atoms[1].imgW, atoms[1].imgH)
	}
	gotText := text.String()
	for _, want := range []string{"[image: 缺]", "[image: 缺失图]"} {
		if !strings.Contains(gotText, want) {
			t.Errorf("missing placeholder %q in %q", want, gotText)
		}
	}
	if strings.Contains(gotText, "<img") {
		t.Errorf("raw img tag leaked into text: %q", gotText)
	}

	// A data URL image also works inside HTML and Markdown images.
	dataURL := "data:image/png;base64," + base64.StdEncoding.EncodeToString(testPNG(t, 16, 12))
	for _, source := range []string{
		"<div style=\"padding: 4px;\">图 <img src=\"" + dataURL + "\" alt=\"d\"></div>\n",
		"![d](" + dataURL + ")\n",
	} {
		out, err := PDF(source, PDFOptions{})
		if err != nil || !bytes.HasPrefix(out, []byte("%PDF-")) || !bytes.Contains(out, []byte("/Subtype /Image")) {
			t.Errorf("data image PDF err=%v image=%v", err, bytes.Contains(out, []byte("/Subtype /Image")))
		}
	}

	// A paragraph whose only visible content is an atom/math run must not be
	// dropped by hasVisibleRuns.
	if !hasVisibleRuns([]pdfRun{{Atom: atoms[0]}}) {
		t.Error("hasVisibleRuns dropped atom-only runs")
	}
	if !hasVisibleRuns([]pdfRun{{Math: &pdfMathRun{}}}) {
		t.Error("hasVisibleRuns dropped math runs")
	}
	out, err := PDF("$a^2+b^2=c^2$\n", PDFOptions{})
	if err != nil || !bytes.HasPrefix(out, []byte("%PDF-")) {
		t.Fatalf("math-only PDF err=%v", err)
	}
	out, err = PDF("前 ![本地](pic.png)\n", PDFOptions{BaseDir: dir})
	if err != nil || !bytes.HasPrefix(out, []byte("%PDF-")) {
		t.Fatalf("image PDF err=%v", err)
	}
}

func TestPDFHTMLBoundsPaginationAndFallbacks(t *testing.T) {
	p := testPDFEngine(t)
	t.Cleanup(p.closeMath)
	// Style-only blocks are skipped and non-style non-renderable blocks fall
	// back to a code panel.
	styleRoot := htmlcss.ParseFragment("<style>.x { color: red; }</style>")
	if htmlRenderableHTML(styleRoot) || !htmlStyleOnly(styleRoot) {
		t.Error("style-only block classification is wrong")
	}
	scriptRoot := htmlcss.ParseFragment("<script>alert(1)</script>")
	if htmlRenderableHTML(scriptRoot) || htmlStyleOnly(scriptRoot) {
		t.Error("script block classification is wrong")
	}
	visibleRoot := htmlcss.ParseFragment("<div style=\"color: red\">x</div>")
	if !htmlRenderableHTML(visibleRoot) {
		t.Error("visible div classified as non-renderable")
	}

	// A single styled box taller than several pages is split by drawHTMLLayout
	// without dropping text or overflowing into one page.
	var sb strings.Builder
	sb.WriteString("# 长 HTML 盒子\n\n<div style=\"background-color: #f5f5f5; border: 1px solid #333; padding: 8px;\">\n")
	for i := 0; i < 200; i++ {
		fmt.Fprintf(&sb, "<p>段落 %03d：用于验证 HTML 盒子背景、边框与文本跨页切分及分页。</p>\n", i)
	}
	sb.WriteString("</div>\n")
	out, err := PDF(sb.String(), PDFOptions{Title: "长 HTML"})
	if err != nil {
		t.Fatalf("long HTML PDF: %v", err)
	}
	if !bytes.HasPrefix(out, []byte("%PDF-")) || !bytes.Contains(out, []byte("%%EOF")) {
		t.Fatal("long HTML PDF is incomplete")
	}
	if pages := strings.Count(string(out), "/Type /Page"); pages < 3 {
		t.Fatalf("long HTML box only produced %d pages", pages)
	}

	// CSS declared inside a blockquote still registers and does not abort.
	quoted := "> <style>.q { color: #d33; }</style>\n>\n> <div class=\"q\">引用内样式</div>\n"
	qout, err := PDF(quoted, PDFOptions{})
	if err != nil || !bytes.HasPrefix(qout, []byte("%PDF-")) {
		t.Fatalf("quoted HTML PDF err=%v", err)
	}
	r := newRenderer(quoted, make(map[string]bool))
	p.renderBlocks(r, pdfCtx{})
	root := htmlcss.ParseFragment("<div class=\"q\">x</div>")
	if len(p.htmlRules) == 0 || len(htmlcss.MatchRules(root, p.htmlRules)) == 0 {
		t.Errorf("style inside blockquote was not registered: %+v", p.htmlRules)
	}
}

// Percentage width and max-width on an inline raw HTML image resolve against
// the laid-out paragraph width, matching block HTML image sizing.
func TestPDFInlineRawHTMLImagePercentSizing(t *testing.T) {
	p := testPDFEngine(t)
	t.Cleanup(p.closeMath)
	if !nearf(p.contentW, 178, 0.5) {
		t.Fatalf("test page content width = %vmm, want 178mm", p.contentW)
	}
	dir := t.TempDir()
	p.opts.BaseDir = dir
	if err := os.WriteFile(filepath.Join(dir, "pic.png"), testPNG(t, 400, 200), 0o644); err != nil {
		t.Fatal(err)
	}
	findAtom := func(src string) *htmlAtomDraw {
		t.Helper()
		r := newRenderer(src, make(map[string]bool))
		var runs []pdfRun
		p.collectInline(r, 0, len(src), 0, "", pdfBodyPt, &runs)
		lines := p.wrapRuns(runs, p.contentW, pdfBodyPt)
		for _, line := range lines {
			for _, run := range line.runs {
				if run.Atom != nil && run.Atom.hasImage {
					return run.Atom
				}
			}
		}
		t.Fatalf("inline image atom missing for %q", src)
		return nil
	}
	wantW := p.contentW / 2
	wantH := wantW / 2
	for _, raw := range []string{
		"x <img src=\"pic.png\" style=\"width: 50%\" alt=\"a\"> y",
		"x <img src=\"pic.png\" style=\"max-width: 50%\" alt=\"a\"> y",
	} {
		atom := findAtom(raw)
		if !nearf(atom.imgW, wantW, 0.05) || !nearf(atom.imgH, wantH, 0.05) {
			t.Fatalf("%q image size = %vx%v, want %vx%v", raw, atom.imgW, atom.imgH, wantW, wantH)
		}
	}
	natural := findAtom("x <img src=\"pic.png\" alt=\"a\"> y")
	if !nearf(natural.imgW, 400*htmlCssPxMM, 0.05) || !nearf(natural.imgH, 200*htmlCssPxMM, 0.05) {
		t.Fatalf("unstyled inline image = %vx%v, want natural 400x200px", natural.imgW, natural.imgH)
	}
}

func TestPDFTableAtomRowHeight(t *testing.T) {
	p := testPDFEngine(t)
	t.Cleanup(p.closeMath)
	data := testPNG(t, 80, 60)
	atom := p.buildMarkdownImageAtom(data, 80, 60, "", 0)
	if atom == nil {
		t.Fatal("failed to build image atom")
	}
	row := p.layoutTableRow([][]pdfRun{{{Atom: atom}}, {{Text: "说明", Style: 0}}}, []float64{45, 45})
	baseH := pdfLineHeight(pdfTablePt) + 2*pdfTablePadY
	if row.chunkHeight(0, row.maxLines, pdfLineHeight(pdfTablePt), pdfTablePadY) <= baseH+1 {
		t.Fatalf("row height did not grow for image atom: chunk=%v base=%v", row.chunkHeight(0, row.maxLines, pdfLineHeight(pdfTablePt), pdfTablePadY), baseH)
	}
	if len(row.lineAbove) == 0 || row.lineAbove[0] <= 0 {
		t.Fatalf("lineAbove = %v, want positive extra for image atom", row.lineAbove)
	}

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "pic.png"), testPNG(t, 40, 30), 0o644); err != nil {
		t.Fatal(err)
	}
	src := "| 图 | 说明 |\n| --- | --- |\n| ![p](pic.png) | 单元格图片 |\n"
	out, err := PDF(src, PDFOptions{BaseDir: dir})
	if err != nil || !bytes.HasPrefix(out, []byte("%PDF-")) || !bytes.Contains(out, []byte("/Subtype /Image")) {
		t.Fatalf("table image PDF err=%v image=%v", err, bytes.Contains(out, []byte("/Subtype /Image")))
	}
}

func TestPDFEmojiAndRareGlyphCoverage(t *testing.T) {
	cov, err := newPDFFonts()
	if err != nil {
		t.Fatal(err)
	}
	const sample = "😀𝕏⤢Ⱥ龘䶮ไทย한국어العربيةहिन्दीქართულიՀայերենעבריתቀጠ"
	got := cov.sanitize(sample)
	if strings.ContainsRune(got, '?') {
		t.Fatalf("sanitize turned supported glyphs into ?: %q", got)
	}
	for _, r := range sample {
		if !strings.ContainsRune(got, r) {
			t.Errorf("sanitize dropped supported rune %U: %q", r, got)
		}
		if !cov.supports(r) {
			t.Errorf("font stack does not support %U", r)
		}
	}
	stripped := cov.sanitize("😀\u200d\ufe0f\U0010FFFF")
	if strings.ContainsRune(stripped, '\u200d') || strings.ContainsRune(stripped, '\ufe0f') {
		t.Fatalf("format/variation characters survived sanitize: %q", stripped)
	}
	if !strings.ContainsRune(stripped, '😀') || !strings.ContainsRune(stripped, '?') {
		t.Fatalf("sanitize fallback = %q, want emoji kept and U+10FFFF replaced", stripped)
	}

	// Non-BMP glyphs must be remapped to BMP private-use codepoints before
	// reaching fpdf, which only supports BMP UTF-8 font maps.
	for _, tc := range []struct {
		r      rune
		family string
	}{
		{'😀', pdfFontEmoji},
		{'𝕏', pdfFontDejaVu},
		{'⤢', pdfFontSymbols1},
		{'龘', pdfFontCJK},
	} {
		segs := cov.segments(string(tc.r), 0)
		if len(segs) == 0 || segs[0].family != tc.family {
			t.Errorf("%U segments = %+v, want family %s", tc.r, segs, tc.family)
			continue
		}
		if tc.r > 0xFFFF {
			for _, rr := range segs[0].text {
				if rr < 0xE000 || rr > 0xF8FF {
					t.Errorf("%U mapped to non-PUA rune %U in %q", tc.r, rr, segs[0].text)
				}
			}
		} else if segs[0].text != string(tc.r) {
			t.Errorf("BMP rune %U modified to %q", tc.r, segs[0].text)
		}
	}
	// Fonts without a remap entry cannot accept non-BMP runes.
	if cov.fontHas(pdfFontLatin, cov.latin, '😀') {
		t.Error("Latin font claimed to cover an emoji rune")
	}

	out, err := PDF("# Emoji 与生僻字\n\n"+sample+"\n\n😀 𝕏 ⤢ Ⱥ 龘 䶮\n", PDFOptions{Title: "Emoji"})
	if err != nil {
		t.Fatalf("emoji PDF: %v", err)
	}
	if !bytes.HasPrefix(out, []byte("%PDF-")) || !bytes.Contains(out, []byte("%%EOF")) {
		t.Fatal("emoji PDF is incomplete")
	}
	if !bytes.Contains(out, []byte("/Type /Font")) {
		t.Fatal("emoji PDF has no font resources")
	}
}

// The align presentation attribute now maps through htmlcss for HTML blocks
// in PDF export too: a right-aligned block lays its text out at the right
// edge, and an HTML image width attribute still sizes the embedded picture.
func TestPDFHTMLAlignAttributeAndImageAttrs(t *testing.T) {
	p := testPDFEngine(t)
	t.Cleanup(p.closeMath)
	findRun := func(raw, want string) (*htmlLayout, *htmlTextRunDraw) {
		t.Helper()
		_, layout := testHTMLLayout(t, p, raw)
		for i := range layout.lines {
			for j := range layout.lines[i].runs {
				if layout.lines[i].runs[j].text == want {
					return layout, &layout.lines[i].runs[j]
				}
			}
		}
		return layout, nil
	}
	_, left := findRun(`<div align="left">right</div>`, "right")
	_, right := findRun(`<div align="right">right</div>`, "right")
	if left == nil || right == nil {
		t.Fatalf("alignment runs missing: left=%+v right=%+v", left, right)
	}
	if right.x <= p.contentW/2 || right.x <= left.x+p.contentW/4 {
		t.Fatalf("right align x=%.1f left x=%.1f contentW=%.1f", right.x, left.x, p.contentW)
	}

	dir := t.TempDir()
	p.opts.BaseDir = dir
	if err := os.WriteFile(filepath.Join(dir, "pic.png"), testPNG(t, 40, 30), 0o644); err != nil {
		t.Fatal(err)
	}
	_, layout := testHTMLLayout(t, p, `<div><img src="pic.png" width="32" alt="x"></div>`)
	var atom *htmlAtomDraw
	for i := range layout.lines {
		if len(layout.lines[i].atoms) > 0 {
			atom = layout.lines[i].atoms[0]
			break
		}
	}
	if atom == nil || !atom.hasImage {
		t.Fatalf("HTML image atom missing: %+v", layout.lines)
	}
	if !nearf(atom.imgW, 32*htmlCssPxMM, 0.05) || !nearf(atom.imgH, 24*htmlCssPxMM, 0.05) {
		t.Fatalf("HTML image size = %vx%v, want 32x24 px (width attr, natural ratio)", atom.imgW, atom.imgH)
	}
}

// CSS max-width on an HTML image clamps the PDF atom's width and scales its
// height by the natural aspect ratio, matching the editor's image sizing.
func TestPDFHTMLImageMaxWidth(t *testing.T) {
	p := testPDFEngine(t)
	t.Cleanup(p.closeMath)
	dir := t.TempDir()
	p.opts.BaseDir = dir
	if err := os.WriteFile(filepath.Join(dir, "pic.png"), testPNG(t, 80, 40), 0o644); err != nil {
		t.Fatal(err)
	}
	findAtom := func(raw string) *htmlAtomDraw {
		t.Helper()
		_, layout := testHTMLLayout(t, p, raw)
		for i := range layout.lines {
			for _, a := range layout.lines[i].atoms {
				if a != nil && a.hasImage {
					return a
				}
			}
		}
		t.Fatalf("HTML image atom missing for %q: %+v", raw, layout.lines)
		return nil
	}
	wide := findAtom(`<div><img src="pic.png" style="width: 240px" alt="x"></div>`)
	if !nearf(wide.imgW, 240*htmlCssPxMM, 0.05) || !nearf(wide.imgH, 120*htmlCssPxMM, 0.05) {
		t.Fatalf("unclamped HTML image = %vx%v, want 240x120 px", wide.imgW, wide.imgH)
	}
	clamped := findAtom(`<div><img src="pic.png" style="width: 240px; max-width: 120px" alt="x"></div>`)
	if !nearf(clamped.imgW, 120*htmlCssPxMM, 0.05) || !nearf(clamped.imgH, 60*htmlCssPxMM, 0.05) {
		t.Fatalf("max-width HTML image = %vx%v, want 120x60 px", clamped.imgW, clamped.imgH)
	}
}
