package export

import (
	"fmt"
	"math"
	"strings"

	"github.com/gelinpolin/paper/internal/markdown"
)

// renderBlocks walks one parsed source layer (the document, a quote's inner
// source, or a list item's inner source) and draws every block. It mirrors
// the HTML exporter's block boundaries so PDF and HTML agree on structure.
func (p *pdfEngine) renderBlocks(r *renderer, ctx pdfCtx) {
	for i := 0; i < len(r.lines); {
		text := r.lines[i].text
		if isBlank(text) {
			i++
			continue
		}
		if n, ok := r.frontmatterByLine[i]; ok {
			i = r.nodeLastLine(n) + 1
			continue
		}
		if n, ok := r.tocByLine[i]; ok {
			i = p.renderTOC(r, n, ctx)
			continue
		}
		if _, ok := r.rulesByLine[i]; ok || isThematicBreakLine(text) {
			p.renderRule(ctx)
			i++
			continue
		}
		if _, ok := stripQuotePrefix(text); ok {
			i = p.renderQuote(r, i, ctx)
			continue
		}
		if _, ok := parseListMarker(text); ok {
			i = p.renderList(r, i, ctx)
			continue
		}
		if n, ok := r.headingsByLine[i]; ok {
			i = p.renderHeading(r, n, ctx)
			continue
		}
		if n, ok := r.codeByLine[i]; ok {
			i = p.renderCodeBlock(r, n, ctx)
			continue
		}
		if rng, ok := r.indentedByLine[i]; ok {
			i = p.renderIndented(r, rng, ctx)
			continue
		}
		if t, ok := r.tablesByLine[i]; ok {
			p.renderTable(r, t, ctx)
			i = t.Last + 1
			continue
		}
		if n, ok := r.mathByLine[i]; ok {
			i = p.renderMathBlock(r, n, ctx)
			continue
		}
		if n, ok := r.htmlByLine[i]; ok {
			i = p.renderHTMLBlock(r, n, ctx)
			continue
		}
		if n, ok := r.commentByLine[i]; ok {
			i = r.nodeLastLine(n) + 1
			continue
		}
		if n, ok := r.footnoteByLine[i]; ok {
			i = r.nodeLastLine(n) + 1
			continue
		}
		if n, ok := r.defineByLine[i]; ok {
			i = r.nodeLastLine(n) + 1
			continue
		}
		i = p.renderParagraph(r, i, ctx)
	}
}

func (r *renderer) singleImage(start, end int) (markdown.Node, bool) {
	var img markdown.Node
	found := false
	for _, n := range r.inlineRange(start, end) {
		if n.Kind != markdown.Image {
			continue
		}
		if found {
			return markdown.Node{}, false
		}
		if strings.TrimSpace(r.src[start:n.Start]) != "" || strings.TrimSpace(r.src[n.End:end]) != "" {
			return markdown.Node{}, false
		}
		found = true
		img = n
	}
	return img, found
}

func hasVisibleRuns(runs []pdfRun) bool {
	for _, run := range runs {
		if run.Atom != nil || run.Math != nil || strings.TrimSpace(run.Text) != "" {
			return true
		}
	}
	return false
}

func (p *pdfEngine) renderParagraph(r *renderer, i int, ctx pdfCtx) int {
	start := r.lines[i].start
	j := i + 1
	for j < len(r.lines) && !r.startsBlockAt(j) {
		j++
	}
	end := r.lines[j-1].end
	if img, ok := r.singleImage(start, end); ok {
		p.renderImageBlock(img, ctx)
		p.gap(2.6)
		return j
	}
	var runs []pdfRun
	p.collectInline(r, start, end, 0, "", pdfBodyPt, &runs)
	if hasVisibleRuns(runs) {
		p.renderRuns(runs, ctx, pdfBodyPt, "L", pdfColorBody, false)
		p.gap(2.4)
	}
	return j
}

func headingPt(level int) float64 {
	switch level {
	case 1:
		return 21
	case 2:
		return 17
	case 3:
		return 14
	case 4:
		return 12.5
	case 5:
		return 11.5
	default:
		return 10.5
	}
}

func (p *pdfEngine) renderHeading(r *renderer, n markdown.Node, ctx pdfCtx) int {
	start, end := n.Start, n.End
	if n.Setext {
		if len(n.Markers) > 0 {
			end = n.Markers[len(n.Markers)-1].Start
		} else if n.Line < len(r.lines) {
			end = r.lines[n.Line].end
		}
	} else {
		if len(n.Markers) > 0 && n.Markers[0].Start == n.Start {
			start = n.Markers[0].End
		}
		if len(n.Markers) > 1 && n.Markers[1].Start >= start {
			end = n.Markers[1].Start
		}
	}
	if start < 0 {
		start = 0
	}
	if end > len(r.src) {
		end = len(r.src)
	}
	for n.Setext && end > start && (r.src[end-1] == '\n' || r.src[end-1] == '\r') {
		end--
	}
	if end < start {
		end = start
	}
	level := n.Level
	if level < 1 {
		level = 1
	}
	if level > 6 {
		level = 6
	}
	pt := headingPt(level)
	headingLabel := ""
	if r.outlineByLine != nil {
		headingLabel = r.outlineByLine[n.Line]
	}
	var runs []pdfRun
	p.collectInline(r, start, end, styleBold, "", pt, &runs)
	if hasVisibleRuns(runs) {
		if p.y > p.marginTop+0.01 {
			p.gap(2.4)
		}
		p.ensureSpace(pdfLineHeight(pt)*1.8 + 2)
		p.addHeadingAnchor(headingLabel, level, p.y)
		p.renderRuns(runs, ctx, pt, "L", pdfColorBody, true)
		if level <= 2 {
			p.ensureSpace(1.5)
			x := p.left(ctx)
			p.f.SetDrawColor(pdfColorBorder.r, pdfColorBorder.g, pdfColorBorder.b)
			p.f.SetLineWidth(0.25)
			p.f.Line(x, p.y+0.5, x+p.avail(ctx), p.y+0.5)
			p.y += 1.1
		}
		p.gap(2.2)
	} else {
		p.addHeadingAnchor(headingLabel, level, p.y)
	}
	last := r.nodeLastLine(n)
	if !n.Setext {
		last = r.lineOfDoc(n.Start)
	}
	return last + 1
}

func codeBlockText(r *renderer, n markdown.Node) string {
	code := ""
	if n.InnerStart >= 0 && n.InnerEnd >= n.InnerStart && n.InnerEnd <= len(r.src) {
		code = r.src[n.InnerStart:n.InnerEnd]
	} else if n.Start >= 0 && n.End <= len(r.src) && n.End >= n.Start {
		code = r.src[n.Start:n.End]
	}
	return strings.TrimSuffix(code, "\n")
}

func (p *pdfEngine) renderCodeBlock(r *renderer, n markdown.Node, ctx pdfCtx) int {
	code := codeBlockText(r, n)
	lang := strings.ToLower(strings.TrimSpace(n.Lang))
	if lang == "mermaid" {
		p.renderMermaid(code, ctx)
	} else {
		p.renderCodeTextStyled(code, n.Lang, ctx)
	}
	p.gap(2.5)
	return r.nodeLastLine(n) + 1
}

func (p *pdfEngine) renderIndented(r *renderer, rng markdown.Range, ctx pdfCtx) int {
	first := r.lineOfDoc(rng.Start)
	last := r.lineOfDoc(maxInt(rng.Start, rng.End-1))
	var lines []string
	for i := first; i <= last && i < len(r.lines); i++ {
		lines = append(lines, stripIndent(r.lines[i].text, 4))
	}
	p.renderCodeText(strings.Join(lines, "\n"), ctx)
	p.gap(2.5)
	if last < first {
		last = first
	}
	return last + 1
}

func pdfCodeToneColor(tone PDFCodeTone) pdfColor {
	switch tone {
	case PDFCodeKeyword:
		return pdfColor{176, 55, 20}
	case PDFCodeType:
		return pdfColor{153, 84, 0}
	case PDFCodeFunction:
		return pdfColor{111, 45, 168}
	case PDFCodeProperty:
		return pdfColor{29, 78, 216}
	case PDFCodeString:
		return pdfColor{14, 116, 144}
	case PDFCodeRegexp:
		return pdfColor{21, 128, 61}
	case PDFCodeHeading:
		return pdfColor{29, 78, 216}
	case PDFCodeComment:
		return pdfColor{107, 114, 128}
	case PDFCodeDeleted:
		return pdfColor{185, 28, 28}
	default:
		return pdfColorCode
	}
}

func (p *pdfEngine) appendCodeRun(out *[]pdfRun, text string, tone PDFCodeTone) {
	if text == "" {
		return
	}
	text = strings.ReplaceAll(text, "\t", "    ")
	text = p.cov.sanitize(text)
	if text == "" {
		return
	}
	color := pdfCodeToneColor(tone)
	if n := len(*out); n > 0 {
		last := &(*out)[n-1]
		if last.Math == nil && last.HasColor && last.Color == color && last.Style == styleCode && last.Link == "" {
			last.Text += text
			return
		}
	}
	*out = append(*out, pdfRun{Text: text, Style: styleCode, HasColor: true, Color: color})
}

// codeLineRuns turns one source line plus optional highlight spans into styled
// runs using the monospace face (CJK falls back to the CJK font). Token offsets
// are byte offsets into line, so tabs are expanded only after slicing spans.
func (p *pdfEngine) codeLineRuns(line string, toks []PDFCodeToken) []pdfRun {
	var runs []pdfRun
	if len(toks) == 0 {
		p.appendCodeRun(&runs, line, PDFCodeText)
		return runs
	}
	pos := 0
	for _, t := range toks {
		s, e := t.Start, t.End
		if s < pos {
			s = pos
		}
		if e > len(line) {
			e = len(line)
		}
		if e <= s || e <= pos {
			continue
		}
		if s > pos {
			p.appendCodeRun(&runs, line[pos:s], PDFCodeText)
		}
		p.appendCodeRun(&runs, line[s:e], t.Tone)
		pos = e
	}
	if pos < len(line) {
		p.appendCodeRun(&runs, line[pos:], PDFCodeText)
	}
	return runs
}

// wrapCodeRuns wraps styled code runs by rune while preserving every space.
func (p *pdfEngine) wrapCodeRuns(runs []pdfRun, maxW float64) [][]pdfRun {
	if maxW < 1 {
		maxW = 1
	}
	if len(runs) == 0 {
		return [][]pdfRun{{}}
	}
	var out [][]pdfRun
	var cur []pdfRun
	curW := 0.0
	flush := func() {
		out = append(out, cur)
		cur = nil
		curW = 0
	}
	appendRune := func(r rune, style pdfTextStyle, hasColor bool, color pdfColor) {
		if n := len(cur); n > 0 {
			last := &cur[n-1]
			if last.Math == nil && last.Style == style && last.HasColor == hasColor && last.Color == color && last.Link == "" {
				last.Text += string(r)
				return
			}
		}
		cur = append(cur, pdfRun{Text: string(r), Style: style, HasColor: hasColor, Color: color})
	}
	for _, run := range runs {
		for _, r := range run.Text {
			rw := p.measureText(string(r), styleCode, pdfCodePt)
			if curW+rw > maxW && len(cur) > 0 {
				flush()
			}
			appendRune(r, styleCode, run.HasColor, run.Color)
			curW += rw
			if rw > maxW && curW > 0 {
				flush()
			}
		}
	}
	if len(cur) > 0 || len(out) == 0 {
		flush()
	}
	return out
}

// renderCodeText draws a shaded code panel (used for indented code, math and
// raw-HTML fallbacks) with plain monospace text.
func (p *pdfEngine) renderCodeText(code string, ctx pdfCtx) {
	p.renderCodeTextStyled(code, "", ctx)
}

// renderCodeTextStyled draws a shaded code panel using the monospace face and
// optional syntax-highlight spans. Long lines wrap by rune and the panel
// splits across pages without losing lines.
func (p *pdfEngine) renderCodeTextStyled(code, lang string, ctx pdfCtx) {
	code = strings.ReplaceAll(code, "\r\n", "\n")
	code = strings.ReplaceAll(code, "\r", "\n")
	lines := strings.Split(code, "\n")
	var highlights [][]PDFCodeToken
	if p.opts.Code != nil && lang != "" {
		highlights = p.opts.Code(lang, code)
		if len(highlights) != len(lines) {
			highlights = nil
		}
	}
	avail := p.avail(ctx) - 2*pdfCodePadX
	if avail < 5 {
		avail = 5
	}
	lineH := ptToMM(pdfCodePt) * pdfCodeLineFact
	var rawLines [][]pdfRun
	for i, line := range lines {
		var spans []PDFCodeToken
		if i < len(highlights) {
			spans = highlights[i]
		}
		runs := p.codeLineRuns(line, spans)
		rawLines = append(rawLines, p.wrapCodeRuns(runs, avail)...)
	}
	if len(rawLines) == 0 {
		rawLines = [][]pdfRun{{}}
	}
	x := p.left(ctx)
	w := p.avail(ctx)
	lineBase := ptToMM(pdfCodePt) * 0.82
	idx := 0
	for idx < len(rawLines) {
		if p.y+2*pdfCodePadY+lineH > p.contentBottom {
			p.newPage()
		}
		availH := p.contentBottom - p.y
		maxLines := int(math.Floor((availH - 2*pdfCodePadY) / lineH))
		if maxLines < 1 {
			p.newPage()
			continue
		}
		take := len(rawLines) - idx
		if take > maxLines {
			take = maxLines
		}
		chunkTop := p.y
		chunkH := float64(take)*lineH + 2*pdfCodePadY
		p.f.SetFillColor(pdfColorCodeBg.r, pdfColorCodeBg.g, pdfColorCodeBg.b)
		p.f.Rect(x, chunkTop, w, chunkH, "F")
		p.drawBars(ctx, chunkTop, chunkH)
		for k := 0; k < take; k++ {
			baseline := chunkTop + pdfCodePadY + float64(k)*lineH + lineBase
			cx := x + pdfCodePadX
			for _, run := range rawLines[idx+k] {
				if run.Text == "" {
					continue
				}
				cx += p.drawFontText(cx, baseline, run.Text, styleCode, pdfCodePt, run.Color, false)
			}
		}
		p.y = chunkTop + chunkH
		idx += take
		if idx < len(rawLines) {
			p.newPage()
		}
	}
}

func (p *pdfEngine) renderQuote(r *renderer, i int, ctx pdfCtx) int {
	var lines []string
	j := i
	for j < len(r.lines) {
		text := r.lines[j].text
		if content, ok := stripQuotePrefix(text); ok {
			lines = append(lines, content)
			j++
			continue
		}
		if isBlank(text) {
			break
		}
		if len(lines) > 0 && !isBlank(lines[len(lines)-1]) && !looksLikeBlockStart(text) {
			lines = append(lines, text)
			j++
			continue
		}
		break
	}
	if len(lines) == 0 {
		return j
	}
	kind, markerIndex := "", -1
	if r.rootDoc {
		kind, markerIndex = alertMarkerLine(lines)
	}
	if markerIndex >= 0 {
		lines = append(lines[:markerIndex], lines[markerIndex+1:]...)
	}
	left0 := p.left(ctx)
	childSrc := strings.Join(lines, "\n")
	child := r.childRenderer(childSrc)
	ctx2 := ctx.withIndent(4.5).withBar(left0 + 0.9)
	if kind != "" {
		accent := pdfAlertColor(kind)
		ctx2 = ctx2.withBarColor(accent)
		if p.y > p.marginTop+0.01 {
			p.gap(1.0)
		}
		title := markdown.AlertTitle(kind)
		p.renderRuns([]pdfRun{{Text: title, Style: styleBold}}, ctx2, pdfBodyPt, "L", accent, true)
		if strings.TrimSpace(childSrc) != "" {
			p.renderBlocks(child, ctx2)
		}
		if p.y > p.marginTop+0.01 {
			p.gap(1.0)
		}
		return j
	}
	if p.y > p.marginTop+0.01 {
		p.gap(1.0)
	}
	p.renderBlocks(child, ctx2)
	if p.y > p.marginTop+0.01 {
		p.gap(1.0)
	}
	return j
}

func listMarkerText(ordered bool, startNum, idx int, task taskState) string {
	if task.task {
		if task.checked {
			return "[x]"
		}
		return "[ ]"
	}
	if ordered {
		n := startNum + idx
		if startNum <= 0 {
			n = idx + 1
		}
		return fmt.Sprintf("%d.", n)
	}
	return "•"
}

func (p *pdfEngine) renderList(r *renderer, i int, ctx pdfCtx) int {
	first, ok := parseListMarker(r.lines[i].text)
	if !ok {
		return p.renderParagraph(r, i, ctx)
	}
	baseIndent := first.indent
	ordered := first.ordered
	startNum := first.number

	var itemLines [][]string
	var tasks []taskState
	loose := false
	j := i
	listEnded := false
	for j < len(r.lines) && !listEnded {
		m, ok := parseListMarker(r.lines[j].text)
		if !ok || m.indent != baseIndent || m.ordered != ordered {
			break
		}
		firstText := r.lines[j].text[m.contentStart:]
		task, checked, rest := splitTask(firstText)
		cur := []string{rest}
		j++
		done := false
		for j < len(r.lines) && !done {
			text := r.lines[j].text
			if isBlank(text) {
				k := j + 1
				for k < len(r.lines) && isBlank(r.lines[k].text) {
					k++
				}
				if k >= len(r.lines) {
					j = k
					done = true
					listEnded = true
					continue
				}
				nm, nok := parseListMarker(r.lines[k].text)
				if nok && nm.indent == baseIndent && nm.ordered == ordered {
					loose = true
					j = k
					done = true
					continue
				}
				_, ncols := leadingIndent(r.lines[k].text)
				if ncols >= m.contentIndent {
					loose = true
					cur = append(cur, "")
					j = k
					continue
				}
				j = k
				done = true
				listEnded = true
				continue
			}
			if nm, ok := parseListMarker(text); ok && nm.indent == baseIndent {
				if nm.ordered == ordered {
					done = true
					continue
				}
				done = true
				listEnded = true
				continue
			}
			_, cols := leadingIndent(text)
			if cols >= m.contentIndent {
				cur = append(cur, stripIndent(text, m.contentIndent))
				j++
				continue
			}
			if !looksLikeBlockStart(text) {
				cur = append(cur, text)
				j++
				continue
			}
			done = true
			listEnded = true
		}
		for len(cur) > 0 && isBlank(cur[len(cur)-1]) {
			cur = cur[:len(cur)-1]
		}
		itemLines = append(itemLines, cur)
		tasks = append(tasks, taskState{task: task, checked: checked})
	}

	lineH := pdfLineHeight(pdfBodyPt)
	markerX := p.left(ctx) + 0.6
	itemCtx := ctx.withIndent(6.8)
	for idx, lines := range itemLines {
		if p.y+lineH > p.contentBottom {
			p.newPage()
		}
		marker := listMarkerText(ordered, startNum, idx, tasks[idx])
		p.drawBars(ctx, p.y, lineH)
		p.drawRun(markerX, p.y, lineH, pdfRun{Text: marker, Style: styleBold}, pdfBodyPt, pdfColorBody, true)
		bodyText := strings.Join(lines, "\n")
		child := r.childRenderer(bodyText)
		if strings.TrimSpace(bodyText) == "" {
			p.y += lineH
		} else {
			p.renderBlocks(child, itemCtx)
		}
		if loose {
			p.gap(0.8)
		}
	}
	if !loose {
		p.gap(1.2)
	}
	return j
}
