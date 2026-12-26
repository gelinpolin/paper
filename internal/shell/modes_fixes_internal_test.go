package shell

import (
	"image"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/markdown"
)

func modeMustRange(t *testing.T, rs []markdown.Range, off int) markdown.Range {
	t.Helper()
	for _, r := range rs {
		if r.Start <= off && off < r.End {
			return r
		}
	}
	t.Fatalf("offset %d not in active ranges %+v", off, rs)
	return markdown.Range{}
}

func modeDimTokensOver(tokens []editor.SemanticToken, start, end int) []editor.SemanticToken {
	var out []editor.SemanticToken
	for _, tok := range tokens {
		if tok.Kind == focusDimToken && tok.Start < end && tok.End > start {
			out = append(out, tok)
		}
	}
	return out
}

// Link reference definitions are consumed by the parser and have no leaf
// block. Focus Mode must still keep the definition line(s) at full contrast
// while editing them, including multi-line definitions and definitions-only
// documents, and dim them when the caret is in an adjacent paragraph.
func TestFocusDefinitionLinesStayActive(t *testing.T) {
	cases := []struct {
		name     string
		src      string
		at       string
		wantLast int // last line of the active definition, 0-based
	}{
		{"single line", "[ref]: https://example.com \"title\"\n\nParagraph body.\n", "https://example", 0},
		{"title next line", "[ref]: /url\n  \"title\"\n\nAfter.\n", "\"title\"", 1},
		{"destination next line", "[ref]:\n  /url\n  \"title\"\n\nAfter.\n", "/url", 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc := markdown.Parse(tc.src)
			off := strings.Index(tc.src, tc.at)
			if off < 0 {
				t.Fatalf("fixture missing %q", tc.at)
			}
			sel := []editor.Selection{{Anchor: off, Head: off}}
			active := focusActiveRanges(doc, sel)
			if len(active) != 1 {
				t.Fatalf("active = %+v, want one definition range", active)
			}
			line := doc.LineOf(off)
			// Every definition line from the first through the last active line
			// stays at full contrast, multi-line definitions included.
			if active[0].Start != doc.LineStart(0) {
				t.Fatalf("active start = %d, want definition line start %d", active[0].Start, doc.LineStart(0))
			}
			if last := doc.LineOf(active[0].End - 1); last != tc.wantLast {
				t.Fatalf("active range ends on line %d, want %d (caret line %d)", last, tc.wantLast, line)
			}
			textEnd := doc.LineTextEnd(line)
			if active[0].End < textEnd {
				t.Fatalf("active range %+v does not cover caret line text end %d", active[0], textEnd)
			}
			tokens := focusSemanticTokens(doc, sel, nil)
			if dims := modeDimTokensOver(tokens, doc.LineStart(line), textEnd); len(dims) > 0 {
				t.Fatalf("definition line dimmed: %+v", dims)
			}
			// The paragraph after the definition stays dimmed.
			if para := strings.Index(tc.src, "Paragraph body."); para >= 0 {
				if dims := modeDimTokensOver(tokens, para, para+len("Paragraph body.")); len(dims) == 0 {
					t.Fatalf("paragraph not dimmed: %+v", tokens)
				}
			}
			if after := strings.Index(tc.src, "After."); after >= 0 {
				if dims := modeDimTokensOver(tokens, after, after+len("After.")); len(dims) == 0 {
					t.Fatalf("After paragraph not dimmed: %+v", tokens)
				}
			}
		})
	}

	// Definitions-only document: the edited line stays full contrast and the
	// other definition line is dimmed.
	const defsSrc = "[a]: /a\n[b]: /b\n"
	defsDoc := markdown.Parse(defsSrc)
	aAt := strings.Index(defsSrc, "/a")
	bAt := strings.Index(defsSrc, "/b")
	activeA := focusActiveRanges(defsDoc, []editor.Selection{{Anchor: aAt, Head: aAt}})
	if len(activeA) != 1 || activeA[0].Start != 0 || activeA[0].End < len("[a]: /a") {
		t.Fatalf("definitions-only active A = %+v", activeA)
	}
	toksA := focusSemanticTokens(defsDoc, []editor.Selection{{Anchor: aAt, Head: aAt}}, nil)
	if dims := modeDimTokensOver(toksA, 0, len("[a]: /a")); len(dims) > 0 {
		t.Fatalf("active definition A dimmed: %+v", dims)
	}
	lineBStart := strings.Index(defsSrc, "[b]:")
	if dims := modeDimTokensOver(toksA, lineBStart, len(defsSrc)); len(dims) == 0 {
		t.Fatalf("other definition B not dimmed: %+v", toksA)
	}
	activeB := focusActiveRanges(defsDoc, []editor.Selection{{Anchor: bAt, Head: bAt}})
	if len(activeB) != 1 || activeB[0].Start != lineBStart {
		t.Fatalf("definitions-only active B = %+v, want start %d", activeB, lineBStart)
	}
	toksB := focusSemanticTokens(defsDoc, []editor.Selection{{Anchor: bAt, Head: bAt}}, nil)
	lineBEnd := lineBStart + len("[b]: /b")
	if dims := modeDimTokensOver(toksB, lineBStart, lineBEnd); len(dims) > 0 {
		t.Fatalf("active definition B dimmed: %+v", dims)
	}
	if dims := modeDimTokensOver(toksB, 0, len("[a]: /a")); len(dims) == 0 {
		t.Fatalf("other definition A not dimmed: %+v", toksB)
	}

	// Caret in an adjacent paragraph dims the definition line.
	const mixed = "Before.\n\n[ref]: /url\n\nAfter.\n"
	mixedDoc := markdown.Parse(mixed)
	beforeAt := strings.Index(mixed, "Before.")
	defAt := strings.Index(mixed, "[ref]:")
	paraActive := focusActiveRanges(mixedDoc, []editor.Selection{{Anchor: beforeAt, Head: beforeAt}})
	if len(paraActive) != 1 || paraActive[0].Start != 0 || paraActive[0].End < len("Before.") {
		t.Fatalf("paragraph active = %+v", paraActive)
	}
	paraTokens := focusSemanticTokens(mixedDoc, []editor.Selection{{Anchor: beforeAt, Head: beforeAt}}, nil)
	if dims := modeDimTokensOver(paraTokens, defAt, defAt+len("[ref]: /url")); len(dims) == 0 {
		t.Fatalf("definition line not dimmed while caret in paragraph: %+v", paraTokens)
	}

	// Blank-line fallback still works with definitions among the candidates:
	// a tie prefers the earlier paragraph.
	const blankTie = "Para.\n\n[ref]: /url\n"
	tieDoc := markdown.Parse(blankTie)
	blankAt := strings.Index(blankTie, "\n\n") + 1
	tieActive := focusActiveRanges(tieDoc, []editor.Selection{{Anchor: blankAt, Head: blankAt}})
	if len(tieActive) != 1 || tieActive[0].Start != 0 || tieActive[0].End < len("Para.") {
		t.Fatalf("blank-line tie active = %+v", tieActive)
	}

	// A footnote definition's inner paragraph stays active on its whole line,
	// marker included after whole-line expansion.
	const foot = "Text[^1]\n\n[^1]: Footnote body\n\nMore.\n"
	footDoc := markdown.Parse(foot)
	footAt := strings.Index(foot, "Footnote body")
	footActive := focusActiveRanges(footDoc, []editor.Selection{{Anchor: footAt, Head: footAt}})
	if len(footActive) != 1 {
		t.Fatalf("footnote active = %+v", footActive)
	}
	if got := foot[footActive[0].Start:footActive[0].End]; got != "[^1]: Footnote body" {
		t.Fatalf("footnote active source = %q, want whole marked line", got)
	}
	footTokens := focusSemanticTokens(footDoc, []editor.Selection{{Anchor: footAt, Head: footAt}}, nil)
	textAt := strings.Index(foot, "Text[^1]")
	if dims := modeDimTokensOver(footTokens, textAt, textAt+len("Text[^1]")); len(dims) == 0 {
		t.Fatalf("text paragraph not dimmed while editing footnote: %+v", footTokens)
	}
}

// Alert marker lines ("> [!KIND]") and marker-only footnote definition lines
// ("[^label]:") belong to container nodes excluded from LeafBlocks. Focus Mode
// must keep the caret's marker line at full contrast while the alert/footnote
// body and neighboring paragraphs dim, without making every marker active.
func TestFocusExtensionMarkerLinesStayActive(t *testing.T) {
	const alertSrc = "> [!NOTE]\n> Alert body.\n\nNext.\n"
	alertDoc := markdown.Parse(alertSrc)
	alertAt := strings.Index(alertSrc, "[!NOTE]")
	alertSel := []editor.Selection{{Anchor: alertAt, Head: alertAt}}
	alertLine := alertDoc.LineOf(alertAt)
	alertActive := focusActiveRanges(alertDoc, alertSel)
	if len(alertActive) != 1 || alertActive[0].Start != alertDoc.LineStart(alertLine) || alertActive[0].End < alertDoc.LineTextEnd(alertLine) {
		t.Fatalf("alert marker active = %+v, want line %d", alertActive, alertLine)
	}
	alertTokens := focusSemanticTokens(alertDoc, alertSel, nil)
	if dims := modeDimTokensOver(alertTokens, alertDoc.LineStart(alertLine), alertDoc.LineTextEnd(alertLine)); len(dims) > 0 {
		t.Fatalf("alert marker line dimmed while edited: %+v", dims)
	}
	bodyAt := strings.Index(alertSrc, "Alert body.")
	nextAt := strings.Index(alertSrc, "Next.")
	if dims := modeDimTokensOver(alertTokens, bodyAt, bodyAt+len("Alert body.")); len(dims) == 0 {
		t.Fatalf("alert body not dimmed while editing marker line: %+v", alertTokens)
	}
	if dims := modeDimTokensOver(alertTokens, nextAt, nextAt+len("Next.")); len(dims) == 0 {
		t.Fatalf("paragraph after alert not dimmed: %+v", alertTokens)
	}
	// Normal alert body editing stays active and dims the marker line.
	bodySel := []editor.Selection{{Anchor: bodyAt, Head: bodyAt}}
	bodyActive := focusActiveRanges(alertDoc, bodySel)
	if len(bodyActive) != 1 || bodyActive[0].Start > bodyAt || bodyActive[0].End < bodyAt+len("Alert body.") {
		t.Fatalf("alert body active = %+v", bodyActive)
	}
	bodyTokens := focusSemanticTokens(alertDoc, bodySel, nil)
	if dims := modeDimTokensOver(bodyTokens, bodyAt, bodyAt+len("Alert body.")); len(dims) > 0 {
		t.Fatalf("alert body dimmed while edited: %+v", dims)
	}
	if dims := modeDimTokensOver(bodyTokens, alertDoc.LineStart(alertLine), alertDoc.LineTextEnd(alertLine)); len(dims) == 0 {
		t.Fatalf("alert marker line not dimmed while editing body: %+v", bodyTokens)
	}

	const footSrc = "Text[^1]\n\n[^1]:\n    Body.\n\nMore.\n"
	footDoc := markdown.Parse(footSrc)
	markerAt := strings.Index(footSrc, "[^1]:")
	markerSel := []editor.Selection{{Anchor: markerAt, Head: markerAt}}
	markerLine := footDoc.LineOf(markerAt)
	markerActive := focusActiveRanges(footDoc, markerSel)
	if len(markerActive) != 1 || markerActive[0].Start != footDoc.LineStart(markerLine) || markerActive[0].End < footDoc.LineTextEnd(markerLine) {
		t.Fatalf("footnote marker active = %+v (%+v)", markerActive, footDoc.LineStart(markerLine))
	}
	if got := footSrc[markerActive[0].Start:markerActive[0].End]; got != "[^1]:" {
		t.Fatalf("footnote marker active source = %q, want %q", got, "[^1]:")
	}
	markerTokens := focusSemanticTokens(footDoc, markerSel, nil)
	if dims := modeDimTokensOver(markerTokens, footDoc.LineStart(markerLine), footDoc.LineTextEnd(markerLine)); len(dims) > 0 {
		t.Fatalf("footnote marker line dimmed while edited: %+v", dims)
	}
	footBodyAt := strings.Index(footSrc, "Body.")
	moreAt := strings.Index(footSrc, "More.")
	if dims := modeDimTokensOver(markerTokens, footBodyAt, footBodyAt+len("Body.")); len(dims) == 0 {
		t.Fatalf("footnote body not dimmed while editing marker line: %+v", markerTokens)
	}
	if dims := modeDimTokensOver(markerTokens, moreAt, moreAt+len("More.")); len(dims) == 0 {
		t.Fatalf("paragraph after footnote not dimmed: %+v", markerTokens)
	}
	// Footnote body editing stays active and dims the marker line.
	footBodySel := []editor.Selection{{Anchor: footBodyAt, Head: footBodyAt}}
	footBodyActive := focusActiveRanges(footDoc, footBodySel)
	footBodyLine := footDoc.LineOf(footBodyAt)
	if len(footBodyActive) != 1 || footBodyActive[0].Start != footDoc.LineStart(footBodyLine) || footBodyActive[0].End < footDoc.LineTextEnd(footBodyLine) {
		t.Fatalf("footnote body active = %+v", footBodyActive)
	}
	footBodyTokens := focusSemanticTokens(footDoc, footBodySel, nil)
	if dims := modeDimTokensOver(footBodyTokens, footBodyAt, footBodyAt+len("Body.")); len(dims) > 0 {
		t.Fatalf("footnote body dimmed while edited: %+v", dims)
	}
	if dims := modeDimTokensOver(footBodyTokens, footDoc.LineStart(markerLine), footDoc.LineTextEnd(markerLine)); len(dims) == 0 {
		t.Fatalf("footnote marker line not dimmed while editing body: %+v", footBodyTokens)
	}

	// A same-line definition keeps its whole line active, marker included.
	const sameSrc = "Text[^1]\n\n[^1]: Body\n\nMore.\n"
	sameDoc := markdown.Parse(sameSrc)
	sameAt := strings.Index(sameSrc, "[^1]:")
	sameSel := []editor.Selection{{Anchor: sameAt, Head: sameAt}}
	sameActive := focusActiveRanges(sameDoc, sameSel)
	if len(sameActive) != 1 || sameSrc[sameActive[0].Start:sameActive[0].End] != "[^1]: Body" {
		t.Fatalf("same-line footnote active = %+v", sameActive)
	}
	sameTokens := focusSemanticTokens(sameDoc, sameSel, nil)
	if dims := modeDimTokensOver(sameTokens, sameAt, sameAt+len("[^1]: Body")); len(dims) > 0 {
		t.Fatalf("same-line footnote line dimmed: %+v", dims)
	}
}

// An empty-line caret's nearest-candidate tie must prefer the earlier source
// candidate even when it is a Definition node collected after LeafBlocks.
func TestFocusBlankLineTieUsesSourceOrder(t *testing.T) {
	const src = "[ref]: /url\n\nPara.\n"
	doc := markdown.Parse(src)
	blank := strings.Index(src, "\n\n") + 1
	sel := []editor.Selection{{Anchor: blank, Head: blank}}
	rs := focusActiveRanges(doc, sel)
	if len(rs) != 1 {
		t.Fatalf("blank-line active = %+v, want one range", rs)
	}
	if got := src[rs[0].Start:rs[0].End]; got != "[ref]: /url" {
		t.Fatalf("blank-line active source = %q, want earlier definition line", got)
	}
	toks := focusSemanticTokens(doc, sel, nil)
	if dims := modeDimTokensOver(toks, 0, len("[ref]: /url")); len(dims) > 0 {
		t.Fatalf("earlier definition line dimmed: %+v", dims)
	}
	paraAt := strings.Index(src, "Para.")
	if dims := modeDimTokensOver(toks, paraAt, paraAt+len("Para.")); len(dims) == 0 {
		t.Fatalf("later paragraph not dimmed: %+v", toks)
	}
}

// Focus Mode follows UTF-8 byte offsets for CJK/emoji text and CRLF line
// endings: the active CJK paragraph keeps full contrast while adjacent CJK
// paragraphs dim, both in SemanticTokens and in the rendered pixels.
func TestFocusCJKUnicodeCRLFByteOffsetsAndDimming(t *testing.T) {
	const src = "第一段中文\r\n\r\n激活中文😀段落\r\n\r\n第三段中文\r\n"
	doc := markdown.Parse(src)
	activeText := "激活中文😀段落"
	activeAt := strings.Index(src, activeText)
	if activeAt < 0 || !strings.Contains(src[:activeAt], "中文") {
		t.Fatal("CJK fixture missing")
	}
	caret := activeAt + len("激活")
	sel := []editor.Selection{{Anchor: caret, Head: caret}}
	active := focusActiveRanges(doc, sel)
	if len(active) != 1 {
		t.Fatalf("CJK active ranges = %+v", active)
	}
	line := doc.LineOf(activeAt)
	if active[0].Start != doc.LineStart(line) {
		t.Fatalf("active start %d, want line start %d", active[0].Start, doc.LineStart(line))
	}
	if active[0].End < activeAt+len(activeText) || active[0].End > doc.LineEnd(line) {
		t.Fatalf("active range %+v does not match CRLF line [%d..%d]", active[0], activeAt, activeAt+len(activeText))
	}
	tokens := focusSemanticTokens(doc, sel, nil)
	if dims := modeDimTokensOver(tokens, activeAt, activeAt+len(activeText)); len(dims) > 0 {
		t.Fatalf("active CJK text dimmed: %+v", dims)
	}
	prevAt := strings.Index(src, "第一段中文")
	nextAt := strings.Index(src, "第三段中文")
	if dims := modeDimTokensOver(tokens, prevAt, prevAt+len("第一段中文")); len(dims) == 0 {
		t.Fatalf("previous CJK paragraph not dimmed: %+v", tokens)
	}
	if dims := modeDimTokensOver(tokens, nextAt, nextAt+len("第三段中文")); len(dims) == 0 {
		t.Fatalf("next CJK paragraph not dimmed: %+v", tokens)
	}
	// A mixed selection spanning all three CJK paragraphs keeps all of them
	// active (ranges are per non-adjacent line group).
	selBoth := []editor.Selection{{Anchor: prevAt + 3, Head: nextAt + 3}}
	both := focusActiveRanges(doc, selBoth)
	if len(both) != 3 {
		t.Fatalf("cross-CJK-paragraph selection active = %+v, want 3 paragraph ranges", both)
	}
	for _, at := range []int{prevAt, activeAt, nextAt} {
		modeMustRange(t, both, at)
	}
	if toks := focusSemanticTokens(doc, selBoth, nil); len(modeDimTokensOver(toks, prevAt, nextAt+len("第三段中文"))) != 3 {
		// Only the blank/CRLF gaps between active ranges are dimmed; the three
		// paragraph texts themselves are active.
		for _, at := range []int{prevAt, activeAt, nextAt} {
			if dims := modeDimTokensOver(toks, at, at+len("中文")); len(dims) > 0 {
				t.Fatalf("selection dimmed CJK text at %d: %+v", at, dims)
			}
		}
	}

	// Rendered CJK contrast (light theme): active CJK line full contrast, next
	// CJK line muted.
	const pixelSrc = "第一段中文\r\n\r\n激活中文😀段落\r\n\r\n第三段中文\r\n"
	a := New(document.New("cjk.md", pixelSrc))
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	a.Apply()
	tr.Frame()
	tr.Frame()
	st := a.State()
	field, ok := tr.AccessByRole(ui.RoleTextField, "Code editor")
	if !ok {
		t.Fatalf("editor field missing: %v", tr.Texts())
	}
	activeStart := strings.Index(pixelSrc, "激活中文😀段落")
	activeEnd := activeStart + len("激活中文😀段落")
	dimStart := strings.Index(pixelSrc, "第三段中文")
	dimEnd := dimStart + len("第三段中文")
	st.Select(activeStart+len("激活"), activeStart+len("激活"))
	a.Apply()
	tr.Frame()
	a.SetFocusMode(true)
	tr.Frame()
	tr.Frame()
	activeMin, _ := modeLumaRange(tr.Image(), modeLineRegion(t, st, field.Bounds, activeStart, activeEnd))
	dimMin, _ := modeLumaRange(tr.Image(), modeLineRegion(t, st, field.Bounds, dimStart, dimEnd))
	// Headless CI images may lack a CJK font; then neither line draws ink and
	// the pixel contrast comparison is meaningless. Keep the semantic
	// assertions above and only check pixels when the active line rendered.
	if activeMin >= 200 && dimMin >= 200 {
		t.Logf("CJK glyphs not rendered by host fonts (active min=%d dim min=%d); skipping pixel contrast check", activeMin, dimMin)
	} else if activeMin > 100 || dimMin <= activeMin+40 {
		t.Fatalf("CJK focus contrast: active min=%d dim min=%d", activeMin, dimMin)
	}
	if got := string(a.Document().Bytes()); got != pixelSrc {
		t.Fatalf("CJK focus pixel test changed CRLF source: %q", got)
	}
}

func modeCloneImage(src *image.RGBA) *image.RGBA {
	dst := image.NewRGBA(src.Bounds())
	copy(dst.Pix, src.Pix)
	return dst
}

func modeAccessRegion(t *testing.T, tr *ui.Tester, name string) image.Rectangle {
	t.Helper()
	var best image.Rectangle
	for _, info := range tr.AccessAll() {
		if info.Name != name || info.Bounds.W <= 0 || info.Bounds.H <= 0 {
			continue
		}
		r := image.Rect(
			int(info.Bounds.X)-1, int(info.Bounds.Y)-1,
			int(info.Bounds.X+info.Bounds.W)+1, int(info.Bounds.Y+info.Bounds.H)+1,
		)
		if best.Empty() || r.Dx()*r.Dy() < best.Dx()*best.Dy() {
			best = r
		}
	}
	if best.Empty() {
		t.Fatalf("no accessible bounds for %q", name)
	}
	return best
}

func modeRegionDiff(a, b *image.RGBA, r image.Rectangle) int {
	r = r.Intersect(a.Bounds()).Intersect(b.Bounds())
	if r.Empty() {
		return 0
	}
	n := 0
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
				n++
			}
		}
	}
	return n
}

// Focus Mode dims editor glyphs only. Table and raw HTML block widgets are
// rendered by editor.Blocks, not SemanticTokens, so they keep full contrast
// pixel-for-pixel while an inactive editor paragraph is visibly dimmed.
func TestFocusBlockWidgetsStayFullContrast(t *testing.T) {
	const src = "Active paragraph words here.\n\n| A1 | B1 |\n| --- | --- |\n| C1 | D1 |\n\n<div>HTMLBLOCK</div>\n\nEnd paragraph.\n"
	a := New(document.New("blocks.md", src))
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	a.Apply()
	tr.Frame()
	tr.Frame()
	st := a.State()
	field, ok := tr.AccessByRole(ui.RoleTextField, "Code editor")
	if !ok {
		t.Fatalf("editor field missing: %v", tr.Texts())
	}
	activeAt := strings.Index(src, "Active paragraph words here.")
	activeEnd := activeAt + len("Active paragraph words here.")
	endAt := strings.Index(src, "End paragraph.")
	endEnd := endAt + len("End paragraph.")
	st.Select(activeAt, activeAt)
	a.Apply()
	tr.Frame()
	tr.Frame()
	before := modeCloneImage(tr.Image())

	a.SetFocusMode(true)
	tr.Frame()
	tr.Frame()
	after := tr.Image()

	// Table cell text, table grid and raw HTML block remain full contrast.
	htmlRegion := modeAccessRegion(t, tr, "HTMLBLOCK")
	for _, c := range []struct {
		name string
		r    image.Rectangle
	}{{"table cell A1", modeAccessRegion(t, tr, "A1")}, {"table cell C1", modeAccessRegion(t, tr, "C1")}, {"HTML block", htmlRegion}} {
		if diff := modeRegionDiff(before, after, c.r); diff != 0 {
			t.Fatalf("%s changed under Focus Mode (%d pixels differ): block widgets must stay full contrast", c.name, diff)
		}
	}
	// Sanity: the probe sees dimming of editor text outside the active block.
	activeRegion := modeLineRegion(t, st, field.Bounds, activeAt, activeEnd)
	inactiveRegion := modeLineRegion(t, st, field.Bounds, endAt, endEnd)
	if diff := modeRegionDiff(before, after, activeRegion); diff != 0 {
		t.Fatalf("active paragraph pixels changed (%d)", diff)
	}
	if diff := modeRegionDiff(before, after, inactiveRegion); diff < 20 {
		t.Fatalf("inactive paragraph was not visibly dimmed: %d pixels changed", diff)
	}
	if len(modeDimTokensOver(st.SemanticTokens, endAt, endEnd)) == 0 {
		t.Fatal("inactive paragraph has no dim semantic token")
	}
	if len(modeDimTokensOver(st.SemanticTokens, activeAt, activeEnd)) != 0 {
		t.Fatal("active paragraph has a dim semantic token")
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("Focus block widget test changed source: %q", got)
	}
}

// Typewriter Mode re-checks and recenters immediately when a guard ends (table
// cell ended, table grid selection cleared) without any source or selection
// change, including under reduced motion.
func TestTypewriterResumesAfterGuardReleaseWithoutSelectionChange(t *testing.T) {
	src := "| A | B |\n| --- | --- |\n| 1 | 2 |\n\n" +
		strings.Repeat("paragraph text here\n\n", 40) + "tail\n"
	a := New(document.New("resume.md", src))
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	a.Apply()
	tr.Frame()
	tr.Frame()
	st := a.State()
	tailOff := strings.Index(src, "tail")
	a.SetTypewriter(true)
	st.Select(tailOff, tailOff)
	tr.Frame()
	tr.Advance(400 * time.Millisecond)
	tr.Frame()
	modeAssertCentered(t, st, tailOff, 20)
	sel := st.Selection()
	ver := a.Document().Version()

	// Active table cell: guard holds; ending the cell without moving the
	// selection or editing text resumes centering on its own.
	a.beginCell(tableCursor{table: 0, row: 1, col: 0})
	tr.Frame()
	if a.cell == nil {
		t.Fatal("table cell did not open")
	}
	off := max(0, st.ScrollY()-100)
	st.SetScrollY(off)
	tr.Frame()
	tr.Advance(400 * time.Millisecond)
	tr.Frame()
	if math.Abs(st.ScrollY()-off) > 0.5 {
		t.Fatalf("active cell moved viewport despite guard: %.1f -> %.1f", off, st.ScrollY())
	}
	a.endCell(false)
	tr.Frame()
	tr.Advance(400 * time.Millisecond)
	tr.Frame()
	modeAssertCentered(t, st, tailOff, 20)
	if got := st.Selection(); got != sel {
		t.Fatalf("endCell changed selection: %+v -> %+v", sel, got)
	}
	if got := a.Document().Buffer().String(); got != src || a.Document().Version() != ver || a.Document().Buffer().CanUndo() {
		t.Fatal("endCell guard test mutated document/undo")
	}

	// Table grid selection: guard holds; clearing the selection restores
	// centering without any selection change.
	a.tableSel = &tableSelection{
		table:   0,
		anchor:  tableCursor{table: 0, row: 1, col: 0},
		focus:   tableCursor{table: 0, row: 1, col: 1},
		version: a.doc.Version(),
	}
	if !a.tableSelectionValid() {
		t.Fatal("test grid selection invalid")
	}
	off = max(0, st.ScrollY()-100)
	st.SetScrollY(off)
	tr.Frame()
	tr.Advance(400 * time.Millisecond)
	tr.Frame()
	if math.Abs(st.ScrollY()-off) > 0.5 {
		t.Fatalf("grid selection guard moved viewport: %.1f -> %.1f", off, st.ScrollY())
	}
	a.clearTableSelectionKeyboard()
	tr.Frame()
	tr.Advance(400 * time.Millisecond)
	tr.Frame()
	modeAssertCentered(t, st, tailOff, 20)
	if a.tableSel != nil {
		t.Fatal("grid selection remained active")
	}
	if got := st.Selection(); got != sel {
		t.Fatalf("grid release changed selection: %+v -> %+v", sel, got)
	}
	if got := a.Document().Buffer().String(); got != src || a.Document().Version() != ver || a.Document().Buffer().CanUndo() {
		t.Fatal("grid release guard test mutated document/undo")
	}

	// Image viewer modal: guard holds; closing it recenters via the tracked
	// signal without any selection change.
	off = max(0, st.ScrollY()-100)
	st.SetScrollY(off)
	a.imageViewerOpen.Set(true)
	tr.Frame()
	tr.Advance(400 * time.Millisecond)
	tr.Frame()
	if math.Abs(st.ScrollY()-off) > 0.5 {
		t.Fatalf("image viewer guard moved viewport: %.1f -> %.1f", off, st.ScrollY())
	}
	a.imageViewerOpen.Set(false)
	tr.Frame()
	tr.Advance(400 * time.Millisecond)
	tr.Frame()
	modeAssertCentered(t, st, tailOff, 20)

	// Reduced motion: ending a cell jumps immediately with no glide.
	tr.SetReduceMotion(true)
	tr.Frame()
	a.beginCell(tableCursor{table: 0, row: 1, col: 0})
	tr.Frame()
	off = max(0, st.ScrollY()-100)
	st.SetScrollY(off)
	tr.Frame()
	a.endCell(false)
	tr.Frame()
	if tr.Animating() {
		t.Fatal("reduced-motion guard release started a glide")
	}
	modeAssertCentered(t, st, tailOff, 20)
	if got := st.Selection(); got != sel {
		t.Fatalf("reduced-motion endCell changed selection: %+v -> %+v", sel, got)
	}
}

// Closing window-level overlays (Quick Open and Settings) wakes Typewriter
// Mode immediately even without a selection change; reduced motion jumps.
func TestTypewriterResumesAfterWindowOverlayClose(t *testing.T) {
	src := strings.Repeat("overflow paragraph text\n\n", 40) + "tail\n"
	app := New(document.New("overlay.md", src))
	app.SetViewReusable(true)
	win := NewDocumentWindow(nil, nil, nil)
	win.Register(1, app)
	win.SetTabs([]TabInfo{{ID: 1, Title: "overlay.md"}}, 1)
	win.SetQuickOpen(func() []QuickOpenItem { return nil }, func(string) {})
	win.SetSettings(func() SettingsValues {
		return SettingsValues{FontSize: 16, Theme: ThemeSystem, Zoom: 1}
	}, func(SettingsValues) {})
	app.SetDocumentCommands(DocumentCommands{OverlayOpen: func() bool {
		return win.QuickOpenVisible() || win.SettingsVisible()
	}})
	tr := ui.NewTester(win.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	tr.Frame()
	app.Apply()
	tr.Frame()
	st := app.State()
	tailOff := strings.Index(src, "tail")
	app.SetTypewriter(true)
	st.Select(tailOff, tailOff)
	tr.Frame()
	tr.Advance(400 * time.Millisecond)
	tr.Frame()
	modeAssertCentered(t, st, tailOff, 20)
	sel := st.Selection()
	ver := app.Document().Version()

	// Quick Open holds the guard; closing it recenters without selection change.
	win.OpenQuickOpen()
	tr.Frame()
	if !win.QuickOpenVisible() {
		t.Fatal("Quick Open did not open")
	}
	off := max(0, st.ScrollY()-90)
	st.SetScrollY(off)
	tr.Frame()
	tr.Advance(400 * time.Millisecond)
	tr.Frame()
	if math.Abs(st.ScrollY()-off) > 0.5 {
		t.Fatalf("Quick Open guard moved viewport: %.1f -> %.1f", off, st.ScrollY())
	}
	win.quick.Open.Set(false)
	tr.Frame()
	tr.Advance(400 * time.Millisecond)
	tr.Frame()
	modeAssertCentered(t, st, tailOff, 20)
	if got := st.Selection(); got != sel {
		t.Fatalf("Quick Open close changed selection: %+v -> %+v", sel, got)
	}

	// Settings modal holds the guard; closing it under reduced motion jumps
	// immediately to the anchored caret.
	win.OpenSettings()
	tr.Frame()
	if !win.SettingsVisible() {
		t.Fatal("Settings did not open")
	}
	off = max(0, st.ScrollY()-90)
	st.SetScrollY(off)
	tr.Frame()
	tr.Advance(400 * time.Millisecond)
	tr.Frame()
	if math.Abs(st.ScrollY()-off) > 0.5 {
		t.Fatalf("Settings guard moved viewport: %.1f -> %.1f", off, st.ScrollY())
	}
	tr.SetReduceMotion(true)
	tr.Frame()
	win.settingsOpen.Set(false)
	tr.Frame()
	if tr.Animating() {
		t.Fatal("reduced-motion Settings close started a glide")
	}
	modeAssertCentered(t, st, tailOff, 20)
	if got := st.Selection(); got != sel {
		t.Fatalf("Settings close changed selection: %+v -> %+v", sel, got)
	}
	if got := app.Document().Buffer().String(); got != src || app.Document().Version() != ver || app.Document().Buffer().CanUndo() {
		t.Fatal("overlay guard test mutated document/undo")
	}
}

// Print preview snapshots use App.ExportSource: with a pending active table
// cell, that commits the cell text as an ordinary undoable edit before the
// read-only snapshot (same as Save/PDF export), so the snapshot includes it.
// Without an active cell, sampling is read-only (covered by other tests).
func TestPrintPreviewSnapshotFlushesActiveCell(t *testing.T) {
	const src = "| a | b |\n| --- | --- |\n| 1 | 2 |\n\nend\n"
	a := New(document.New("", src))
	host := &exportHost{state: FileState{Name: "表格.md"}}
	a.Bind(host)
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	a.Apply()
	tr.Frame()
	if err := tr.Click("1"); err != nil {
		t.Fatalf("click cell: %v", err)
	}
	tr.Frame()
	if a.cellState == nil {
		t.Fatal("no active cell editor")
	}
	a.cellState.Buffer.Set("12")
	verBefore := a.Document().Version()
	selBefore := a.State().Selection()
	got := a.ExportSource() // the source callback print preview uses
	if !strings.Contains(got.Source, "| 12 | 2 |") {
		t.Fatalf("print snapshot omitted pending active cell text:\n%s", got.Source)
	}
	if got.Title != "表格" {
		t.Fatalf("title = %q, want 表格", got.Title)
	}
	if a.Document().Version() == verBefore {
		t.Fatal("active-cell flush did not commit the pending text")
	}
	if !strings.Contains(a.Document().Buffer().String(), "| 12 | 2 |") {
		t.Fatalf("buffer lacks committed cell text: %q", a.Document().Buffer().String())
	}
	if !a.Document().Buffer().CanUndo() {
		t.Fatal("active-cell flush did not create an undo step")
	}
	if a.State().Selection() != selBefore {
		t.Fatalf("flush changed main selection: %+v -> %+v", selBefore, a.State().Selection())
	}
	if len(host.snaps) != 1 {
		t.Fatalf("flush pushed %d snapshots, want 1", len(host.snaps))
	}
	// A second snapshot is read-only and identical.
	ver2 := a.Document().Version()
	if again := a.ExportSource(); again.Source != got.Source || a.Document().Version() != ver2 || len(host.snaps) != 1 {
		t.Fatal("second print snapshot mutated document")
	}
	a.Document().Buffer().Undo()
	if undone := a.Document().Buffer().String(); !strings.Contains(undone, "| 1 | 2 |") {
		t.Fatalf("undo after print snapshot did not restore cell: %q", undone)
	}
}
