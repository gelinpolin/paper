package export

import (
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/gelinpolin/paper/internal/htmlcss"
	"github.com/gelinpolin/paper/internal/markdown"
)

// sourceLine is one normalized source line without its newline.
type sourceLine struct {
	text       string
	start, end int
}

type underlinePair struct {
	name                 string
	openEnd              int
	innerStart, innerEnd int
	closeEnd             int
}

// renderState is the document-scoped derived state shared by the root
// renderer and the child renderers used for quotes and list items: heading
// slugs, the collected raw HTML <style> rules, and the lazy math/Mermaid
// backends with their caches.
type renderState struct {
	slugs     map[string]bool
	htmlRules []htmlcss.Rule
	math      *htmlMathState
	mermaid   *htmlMermaidState
	footnotes *footnoteCollector
}

func (st *renderState) mathState() *htmlMathState {
	if st.math == nil {
		st.math = &htmlMathState{}
	}
	return st.math
}

func (st *renderState) mermaidState() *htmlMermaidState {
	if st == nil {
		return nil
	}
	if st.mermaid == nil {
		st.mermaid = &htmlMermaidState{}
	}
	return st.mermaid
}

type renderer struct {
	src   string
	doc   *markdown.Doc
	lines []sourceLine

	inlineNodes []markdown.Node
	pairs       map[int]underlinePair
	slugs       map[string]bool
	state       *renderState

	exportHTMLPairs map[int]htmlInlineTagPair

	htmlPairs      map[int]*htmlInlinePair
	htmlPairsBuilt bool

	headingsByLine    map[int]markdown.Node
	outlineByLine     map[int]string
	codeByLine        map[int]markdown.Node
	mathByLine        map[int]markdown.Node
	htmlByLine        map[int]markdown.Node
	commentByLine     map[int]markdown.Node
	defineByLine      map[int]markdown.Node
	rulesByLine       map[int]markdown.Node
	tablesByLine      map[int]markdown.Table
	indentedByLine    map[int]markdown.Range
	footnoteByLine    map[int]markdown.Node
	tocByLine         map[int]markdown.Node
	frontmatterByLine map[int]markdown.Node
	alertByLine       map[int]markdown.Node
	// rootDoc marks the renderer of the whole document; alerts, TOC and
	// front matter are document-level constructs that child renderers of
	// quotes, list items and footnote content must not promote.
	rootDoc bool
	// inFootnote marks a renderer (and its nested child renderers) for
	// footnote definition content. PDF bookmarks follow Doc.Outline, which
	// excludes headings inside footnote definitions, so these headings draw
	// without adding a bookmark or heading target.
	inFootnote bool
}

func newRenderer(src string, slugs map[string]bool) *renderer {
	if slugs == nil {
		slugs = make(map[string]bool)
	}
	return newRendererState(src, &renderState{slugs: slugs}, true)
}

func newRendererWithState(src string, st *renderState) *renderer {
	return newRendererState(src, st, false)
}

func newRendererState(src string, st *renderState, rootDoc bool) *renderer {
	if st == nil {
		st = &renderState{slugs: make(map[string]bool)}
	}
	if st.slugs == nil {
		st.slugs = make(map[string]bool)
	}
	r := &renderer{
		src:               src,
		doc:               markdown.Parse(src),
		slugs:             st.slugs,
		state:             st,
		pairs:             make(map[int]underlinePair),
		outlineByLine:     make(map[int]string),
		headingsByLine:    make(map[int]markdown.Node),
		codeByLine:        make(map[int]markdown.Node),
		mathByLine:        make(map[int]markdown.Node),
		htmlByLine:        make(map[int]markdown.Node),
		commentByLine:     make(map[int]markdown.Node),
		defineByLine:      make(map[int]markdown.Node),
		rulesByLine:       make(map[int]markdown.Node),
		tablesByLine:      make(map[int]markdown.Table),
		indentedByLine:    make(map[int]markdown.Range),
		footnoteByLine:    make(map[int]markdown.Node),
		tocByLine:         make(map[int]markdown.Node),
		frontmatterByLine: make(map[int]markdown.Node),
		alertByLine:       make(map[int]markdown.Node),
		rootDoc:           rootDoc,
	}
	r.buildLines()
	r.indexNodes()
	return r
}

func (r *renderer) buildLines() {
	start := 0
	for {
		nl := strings.IndexByte(r.src[start:], '\n')
		if nl < 0 {
			r.lines = append(r.lines, sourceLine{text: r.src[start:], start: start, end: len(r.src)})
			break
		}
		end := start + nl
		r.lines = append(r.lines, sourceLine{text: r.src[start:end], start: start, end: end})
		start = end + 1
		if start > len(r.src) {
			break
		}
	}
	if len(r.lines) == 0 {
		r.lines = append(r.lines, sourceLine{})
	}
}

// lineHasNewline reports whether source line idx ended with a line ending in
// the original normalized source. Child renderers use it to preserve whether
// their final line was terminated, so EOF-without-newline fallbacks (Mermaid,
// math) behave the same inside quotes/lists as at the top level.
func (r *renderer) lineHasNewline(idx int) bool {
	if idx < 0 || idx >= len(r.lines) {
		return false
	}
	return r.lines[idx].end < len(r.src)
}

func (r *renderer) lineOfDoc(off int) int {
	if off < 0 {
		return 0
	}
	line := r.doc.LineOf(off)
	if line >= len(r.lines) {
		line = len(r.lines) - 1
	}
	if line < 0 {
		line = 0
	}
	return line
}

func (r *renderer) nodeLastLine(n markdown.Node) int {
	end := n.End
	for _, m := range n.Markers {
		if m.End > end {
			end = m.End
		}
	}
	off := end - 1
	if off < n.Start {
		off = n.Start
	}
	return r.lineOfDoc(off)
}

func isInlineKind(k markdown.Kind) bool {
	switch k {
	case markdown.Strong, markdown.Emphasis, markdown.Strikethrough, markdown.Underline,
		markdown.Code, markdown.Link, markdown.Image, markdown.HardBreak, markdown.Entity,
		markdown.InlineHTML, markdown.HTMLComment, markdown.Script, markdown.Math,
		markdown.FootnoteRef:
		return true
	}
	return false
}

func (r *renderer) indexNodes() {
	for _, o := range r.doc.Outline() {
		if o.Line < len(r.lines) {
			r.outlineByLine[o.Line] = o.Text
		}
	}
	htmlByStart := make(map[int]markdown.Node)
	htmlByEnd := make(map[int]markdown.Node)
	for _, n := range r.doc.Nodes() {
		// A child renderer may parse with synthetic definitions appended
		// past its own source so footnote references resolve; nodes beyond
		// the fragment's bytes belong to that parse-only suffix and must
		// not map onto the fragment's lines.
		if n.Start < 0 || n.Start >= len(r.src) {
			continue
		}
		if r.lineOfDoc(n.Start) >= len(r.lines) {
			continue
		}
		switch n.Kind {
		case markdown.CodeBlock:
			r.codeByLine[r.lineOfDoc(n.Start)] = n
		case markdown.MathBlock:
			r.mathByLine[r.lineOfDoc(n.Start)] = n
		case markdown.Heading:
			r.headingsByLine[r.lineOfDoc(n.Start)] = n
		case markdown.HTMLBlock:
			r.htmlByLine[r.lineOfDoc(n.Start)] = n
		case markdown.HTMLComment:
			if n.Block {
				r.commentByLine[r.lineOfDoc(n.Start)] = n
			} else {
				r.inlineNodes = append(r.inlineNodes, n)
			}
		case markdown.Definition:
			r.defineByLine[r.lineOfDoc(n.Start)] = n
		case markdown.ThematicBreak:
			r.rulesByLine[r.lineOfDoc(n.Start)] = n
		case markdown.TableBlock:
			// Tables are indexed from Doc.Tables below.
		case markdown.FootnoteDefinition:
			// Only a definition starting at its line's content (after
			// indentation) is skipped at this renderer's level; a definition
			// nested in a quote or list is handled by that container's child
			// renderer after its prefix is stripped.
			if line := r.lineOfDoc(n.Start); line >= 0 && line < len(r.lines) {
				lineStart := r.lines[line].start
				if n.Start >= lineStart && n.Start <= len(r.src) &&
					strings.TrimSpace(r.src[lineStart:n.Start]) == "" {
					r.footnoteByLine[line] = n
				}
			}
		case markdown.TOC:
			if r.rootDoc && r.lineOfDoc(n.Start) < len(r.lines) && n.Start < len(r.src) {
				r.tocByLine[r.lineOfDoc(n.Start)] = n
			}
		case markdown.Frontmatter:
			if r.rootDoc {
				r.frontmatterByLine[r.lineOfDoc(n.Start)] = n
			}
		case markdown.Quote:
			if r.rootDoc && n.Alert != "" && n.AlertLine >= 0 && n.AlertLine < len(r.lines) {
				r.alertByLine[n.AlertLine] = n
			}
		default:
			if isInlineKind(n.Kind) && (n.Kind != markdown.HTMLComment || !n.Block) {
				r.inlineNodes = append(r.inlineNodes, n)
				if n.Kind == markdown.InlineHTML {
					htmlByStart[n.Start] = n
					htmlByEnd[n.End] = n
				}
			}
		}
	}
	for _, t := range r.doc.Tables() {
		if t.Start >= 0 && t.Start < len(r.src) && t.First < len(r.lines) {
			r.tablesByLine[t.First] = t
		}
	}
	for _, rng := range r.doc.IndentedCodeRanges() {
		if rng.Start >= 0 && rng.Start < len(r.src) && r.lineOfDoc(rng.Start) < len(r.lines) {
			r.indentedByLine[r.lineOfDoc(rng.Start)] = rng
		}
	}
	sort.SliceStable(r.inlineNodes, func(i, j int) bool {
		a, b := r.inlineNodes[i], r.inlineNodes[j]
		if a.Start != b.Start {
			return a.Start < b.Start
		}
		return a.End > b.End
	})
	// Pair the editor's simple <u>/<ins> spans so those two safe tags are
	// rendered semantically instead of escaped.
	for _, n := range r.inlineNodes {
		if n.Kind != markdown.Underline {
			continue
		}
		open, okOpen := htmlByEnd[n.Start]
		close, okClose := htmlByStart[n.End]
		if !okOpen || !okClose {
			continue
		}
		oname, oclosing, ook := rawTagInfo(open.Text)
		cname, cclosing, cok := rawTagInfo(close.Text)
		if !ook || !cok || oclosing || !cclosing || oname != cname || (oname != "u" && oname != "ins") {
			continue
		}
		r.pairs[open.Start] = underlinePair{
			name:       oname,
			openEnd:    open.End,
			innerStart: n.Start,
			innerEnd:   n.End,
			closeEnd:   close.End,
		}
	}
	r.buildExportHTMLPairs()
}

// renderBlocks renders the renderer's source as block-level HTML. tight
// omits paragraph wrappers for the top-level paragraphs of a tight list item.
func (r *renderer) renderBlocks(out *strings.Builder, tight bool) {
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
			i = r.renderTOC(n, out)
			continue
		}
		if n, ok := r.footnoteByLine[i]; ok {
			i = r.nodeLastLine(n) + 1
			continue
		}
		if _, ok := r.rulesByLine[i]; ok || isThematicBreakLine(text) {
			out.WriteString("<hr>\n")
			i++
			continue
		}
		if _, ok := stripQuotePrefix(text); ok {
			i = r.renderQuote(i, out)
			continue
		}
		if _, ok := parseListMarker(text); ok {
			i = r.renderList(i, out)
			continue
		}
		if n, ok := r.headingsByLine[i]; ok {
			i = r.renderHeading(n, out)
			continue
		}
		if n, ok := r.codeByLine[i]; ok {
			i = r.renderCodeBlock(n, out)
			continue
		}
		if rng, ok := r.indentedByLine[i]; ok {
			i = r.renderIndented(rng, out)
			continue
		}
		if t, ok := r.tablesByLine[i]; ok {
			r.renderTable(t, out)
			i = t.Last + 1
			continue
		}
		if n, ok := r.mathByLine[i]; ok {
			i = r.renderMathBlock(n, out)
			continue
		}
		if n, ok := r.htmlByLine[i]; ok {
			i = r.renderHTMLBlock(n, out)
			continue
		}
		if n, ok := r.commentByLine[i]; ok {
			i = r.nodeLastLine(n) + 1
			continue
		}
		if n, ok := r.defineByLine[i]; ok {
			i = r.nodeLastLine(n) + 1
			continue
		}
		i = r.renderParagraph(i, out, tight)
	}
}

func (r *renderer) startsBlockAt(i int) bool {
	if i < 0 || i >= len(r.lines) {
		return false
	}
	text := r.lines[i].text
	if isBlank(text) {
		return true
	}
	if _, ok := r.frontmatterByLine[i]; ok {
		return true
	}
	if _, ok := r.tocByLine[i]; ok {
		return true
	}
	if _, ok := r.rulesByLine[i]; ok || isThematicBreakLine(text) {
		return true
	}
	if _, ok := stripQuotePrefix(text); ok {
		return true
	}
	if _, ok := parseListMarker(text); ok {
		return true
	}
	if _, ok := r.headingsByLine[i]; ok {
		return true
	}
	if _, ok := r.codeByLine[i]; ok {
		return true
	}
	if _, ok := r.tablesByLine[i]; ok {
		return true
	}
	if _, ok := r.mathByLine[i]; ok {
		return true
	}
	if _, ok := r.htmlByLine[i]; ok {
		return true
	}
	if _, ok := r.commentByLine[i]; ok {
		return true
	}
	if _, ok := r.footnoteByLine[i]; ok {
		return true
	}
	if _, ok := r.defineByLine[i]; ok {
		return true
	}
	if _, ok := r.indentedByLine[i]; ok {
		return true
	}
	return false
}

func (r *renderer) renderParagraph(i int, out *strings.Builder, tight bool) int {
	start := r.lines[i].start
	j := i + 1
	for j < len(r.lines) && !r.startsBlockAt(j) {
		j++
	}
	end := r.lines[j-1].end
	html := r.renderInline(start, end)
	if tight {
		out.WriteString(html)
	} else {
		out.WriteString("<p>")
		out.WriteString(html)
		out.WriteString("</p>\n")
	}
	return j
}

func (r *renderer) renderHeading(n markdown.Node, out *strings.Builder) int {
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
	plain, ok := r.outlineByLine[n.Line]
	if !ok {
		plain = collapseSpace(r.src[start:end])
	}
	id := uniqueSlug(slugify(plain), r.slugs)

	out.WriteString("<h")
	out.WriteString(strconv.Itoa(level))
	if id != "" {
		out.WriteString(" id=\"")
		out.WriteString(escapeAttr(id))
		out.WriteString("\"")
	}
	out.WriteString(">")
	out.WriteString(r.renderInline(start, end))
	out.WriteString("</h")
	out.WriteString(strconv.Itoa(level))
	out.WriteString(">\n")

	last := r.nodeLastLine(n)
	if !n.Setext {
		last = r.lineOfDoc(n.Start)
	}
	return last + 1
}

// mermaidFenceRenderable reports whether a Mermaid fence is closed, has
// content and ends with a line ending. An open fence or a closing fence at EOF
// without a trailing newline stays as escaped fenced code, matching the
// editor/projection fallback and avoiding an unterminated final line.
func (r *renderer) mermaidFenceRenderable(n markdown.Node) bool {
	if !n.IsMermaid() || n.Open || strings.TrimSpace(n.Code) == "" {
		return false
	}
	// A closing fence at EOF without a trailing newline is not rendered: the
	// source is normalized, so a closed fence with a line ending has a newline
	// (possibly after trailing spaces) following the node's end offset.
	if n.End <= 0 || n.End >= len(r.src) {
		return false
	}
	for i := n.End; i < len(r.src); i++ {
		switch r.src[i] {
		case ' ', '\t':
			continue
		case '\n':
			return true
		default:
			return false
		}
	}
	return false
}

func (r *renderer) renderCodeBlock(n markdown.Node, out *strings.Builder) int {
	code := ""
	if n.InnerStart >= 0 && n.InnerEnd >= n.InnerStart && n.InnerEnd <= len(r.src) {
		code = r.src[n.InnerStart:n.InnerEnd]
	}
	if r.mermaidFenceRenderable(n) {
		if svg, ok := r.renderMermaidSVG(n.Code); ok {
			out.WriteString("<div class=\"mermaid-diagram\">")
			out.WriteString(svg)
			out.WriteString("</div>\n")
			return r.nodeLastLine(n) + 1
		}
	}
	lang := sanitizeLanguage(n.Lang)
	out.WriteString("<pre><code")
	if lang != "" {
		out.WriteString(" class=\"language-")
		out.WriteString(escapeAttr(lang))
		out.WriteString("\"")
	}
	out.WriteString(">")
	if highlighted, ok := highlightCode(lang, code); ok {
		out.WriteString(highlighted)
	} else {
		out.WriteString(escapeText(code))
	}
	out.WriteString("</code></pre>\n")
	return r.nodeLastLine(n) + 1
}

func (r *renderer) renderIndented(rng markdown.Range, out *strings.Builder) int {
	first := r.lineOfDoc(rng.Start)
	last := r.lineOfDoc(maxInt(rng.Start, rng.End-1))
	var lines []string
	for i := first; i <= last && i < len(r.lines); i++ {
		lines = append(lines, stripIndent(r.lines[i].text, 4))
	}
	out.WriteString("<pre><code>")
	out.WriteString(escapeText(strings.Join(lines, "\n")))
	out.WriteString("</code></pre>\n")
	if last < first {
		last = first
	}
	return last + 1
}

// mathBlockClosedAtLineEnd reports whether a display math block is closed
// and its closing line has a line ending. Open blocks and blocks ending at EOF
// without a trailing newline stay ordinary source, matching ADR 0028 and the
// editor projection.
func (r *renderer) mathBlockClosedAtLineEnd(n markdown.Node) bool {
	if n.Open {
		return false
	}
	last := r.lineOfDoc(maxInt(n.Start, n.End-1))
	if last < 0 || last >= len(r.lines) {
		return false
	}
	return n.End > r.lines[last].end
}

// mathBlockRawSource returns the block's exact source lines (including its
// delimiters) for the ordinary-source fallback.
func (r *renderer) mathBlockRawSource(n markdown.Node) string {
	first := r.lineOfDoc(n.Start)
	last := r.nodeLastLine(n)
	var raw []string
	for i := first; i <= last && i < len(r.lines); i++ {
		raw = append(raw, r.lines[i].text)
	}
	return strings.Join(raw, "\n")
}

func (r *renderer) renderMathBlock(n markdown.Node, out *strings.Builder) int {
	code := strings.TrimRight(n.Code, "\n")
	if n.Open || !r.mathBlockClosedAtLineEnd(n) {
		out.WriteString("<pre class=\"math math-display math-error\"><code>")
		out.WriteString(escapeText(r.mathBlockRawSource(n)))
		out.WriteString("</code></pre>\n")
		return r.nodeLastLine(n) + 1
	}
	if strings.TrimSpace(code) == "" {
		// An empty display formula is not typeset (Untie would draw recovery
		// glyphs for the raw fence lines); emit the documented escaped-TeX
		// fallback instead.
		out.WriteString("<pre class=\"math math-display math-error\"><code></code></pre>\n")
		return r.nodeLastLine(n) + 1
	}
	if svg, ok := r.renderMathSVG(code, true, true); ok {
		out.WriteString(svg)
		out.WriteString("\n")
		return r.nodeLastLine(n) + 1
	}
	out.WriteString("<pre class=\"math math-display math-error\"><code>")
	out.WriteString(escapeText(code))
	out.WriteString("</code></pre>\n")
	return r.nodeLastLine(n) + 1
}

func (r *renderer) renderTable(t markdown.Table, out *strings.Builder) {
	out.WriteString("<table>\n")
	rows := t.Rows
	startRow := 0
	if t.Header && len(rows) > 0 {
		out.WriteString("<thead>\n<tr>\n")
		for c := range rows[0] {
			out.WriteString("<th")
			out.WriteString(alignStyle(t.Align, c))
			out.WriteString(">")
			out.WriteString(r.tableCell(t, 0, c, rows[0][c]))
			out.WriteString("</th>\n")
		}
		out.WriteString("</tr>\n</thead>\n")
		startRow = 1
	}
	if len(rows) > startRow {
		out.WriteString("<tbody>\n")
		for row := startRow; row < len(rows); row++ {
			out.WriteString("<tr>\n")
			for c := range rows[row] {
				out.WriteString("<td")
				out.WriteString(alignStyle(t.Align, c))
				out.WriteString(">")
				out.WriteString(r.tableCell(t, row, c, rows[row][c]))
				out.WriteString("</td>\n")
			}
			out.WriteString("</tr>\n")
		}
		out.WriteString("</tbody>\n")
	}
	out.WriteString("</table>\n")
}

func alignStyle(aligns []markdown.Align, col int) string {
	if col < 0 || col >= len(aligns) {
		return ""
	}
	switch aligns[col] {
	case markdown.AlignLeft:
		return " style=\"text-align: left\""
	case markdown.AlignCenter:
		return " style=\"text-align: center\""
	case markdown.AlignRight:
		return " style=\"text-align: right\""
	}
	return ""
}

func (r *renderer) tableCell(t markdown.Table, row, col int, text string) string {
	if c, ok := t.Cell(row, col); ok {
		return r.renderInline(c.Start, c.End)
	}
	return escapeText(strings.TrimSpace(text))
}

func (r *renderer) renderQuote(i int, out *strings.Builder) int {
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
		// A lazily continued paragraph line stays in the quote while it is
		// not the start of a new block.
		if len(lines) > 0 && !isBlank(lines[len(lines)-1]) && !looksLikeBlockStart(text) {
			lines = append(lines, text)
			j++
			continue
		}
		break
	}
	kind, markerIndex := r.alertInLines(i, j)
	if markerIndex >= 0 {
		lines = append(lines[:markerIndex], lines[markerIndex+1:]...)
	}
	childSrc := strings.Join(lines, "\n")
	if len(lines) > 0 && r.lineHasNewline(j-1) {
		childSrc += "\n"
	}
	child := r.childRenderer(childSrc)
	var body strings.Builder
	child.renderBlocks(&body, false)
	if kind != "" {
		title := markdown.AlertTitle(kind)
		out.WriteString("<div class=\"markdown-alert markdown-alert-" + kind + "\">\n")
		out.WriteString("<p class=\"markdown-alert-title\">" + escapeText(title) + "</p>\n")
		out.WriteString(body.String())
		out.WriteString("</div>\n")
		return j
	}
	out.WriteString("<blockquote>\n")
	out.WriteString(body.String())
	out.WriteString("</blockquote>\n")
	return j
}

type taskState struct {
	task    bool
	checked bool
}

func (r *renderer) renderList(i int, out *strings.Builder) int {
	first, ok := parseListMarker(r.lines[i].text)
	if !ok {
		// Defensive fallback: escape the line as a paragraph.
		return r.renderParagraph(i, out, false)
	}
	baseIndent := first.indent
	ordered := first.ordered
	startNum := first.number

	var itemLines [][]string
	var itemNL []bool
	var tasks []taskState
	loose := false
	anyTask := false
	j := i
	listEnded := false
	for j < len(r.lines) && !listEnded {
		m, ok := parseListMarker(r.lines[j].text)
		if !ok || m.indent != baseIndent || m.ordered != ordered {
			break
		}
		firstText := r.lines[j].text[m.contentStart:]
		task, checked, rest := splitTask(firstText)
		if task {
			anyTask = true
		}
		cur := []string{rest}
		curNL := []bool{r.lineHasNewline(j)}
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
					curNL = append(curNL, r.lineHasNewline(j))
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
				curNL = append(curNL, r.lineHasNewline(j))
				j++
				continue
			}
			if !looksLikeBlockStart(text) {
				cur = append(cur, text)
				curNL = append(curNL, r.lineHasNewline(j))
				j++
				continue
			}
			done = true
			listEnded = true
		}

		for len(cur) > 0 && isBlank(cur[len(cur)-1]) {
			cur = cur[:len(cur)-1]
			if len(curNL) > 0 {
				curNL = curNL[:len(curNL)-1]
			}
		}
		itemLines = append(itemLines, cur)
		lastNL := len(curNL) > 0 && curNL[len(curNL)-1]
		itemNL = append(itemNL, lastNL)
		tasks = append(tasks, taskState{task: task, checked: checked})
	}

	if ordered {
		out.WriteString("<ol")
		if startNum != 1 && startNum > 0 {
			out.WriteString(" start=\"")
			out.WriteString(strconv.Itoa(startNum))
			out.WriteString("\"")
		}
		if anyTask {
			out.WriteString(" class=\"task-list\"")
		}
		out.WriteString(">\n")
	} else {
		out.WriteString("<ul")
		if anyTask {
			out.WriteString(" class=\"task-list\"")
		}
		out.WriteString(">\n")
	}

	for idx, lines := range itemLines {
		bodyText := strings.Join(lines, "\n")
		if idx < len(itemNL) && itemNL[idx] {
			bodyText += "\n"
		}
		child := r.childRenderer(bodyText)
		var body strings.Builder
		child.renderBlocks(&body, !loose)
		html := strings.TrimRight(body.String(), "\n")
		st := tasks[idx]
		out.WriteString("<li")
		if st.task {
			out.WriteString(" class=\"task-list-item\"")
		}
		out.WriteString(">")
		if st.task {
			box := "<input type=\"checkbox\" disabled"
			if st.checked {
				box += " checked"
			}
			box += ">"
			if strings.HasPrefix(html, "<p>") {
				html = "<p>" + box + " " + html[len("<p>"):]
			} else {
				html = box + " " + html
			}
		}
		out.WriteString(html)
		out.WriteString("</li>\n")
	}
	if ordered {
		out.WriteString("</ol>\n")
	} else {
		out.WriteString("</ul>\n")
	}
	return j
}

// splitTask recognizes a GFM task marker at the start of a list item's
// content and returns the remaining content without the marker's space.
func splitTask(s string) (task, checked bool, rest string) {
	if len(s) < 3 || s[0] != '[' || s[2] != ']' {
		return false, false, s
	}
	if s[1] != ' ' && s[1] != 'x' && s[1] != 'X' {
		return false, false, s
	}
	if len(s) > 3 && s[3] != ' ' && s[3] != '\t' {
		return false, false, s
	}
	rest = s[3:]
	if len(rest) > 0 && (rest[0] == ' ' || rest[0] == '\t') {
		rest = rest[1:]
	}
	return true, s[1] == 'x' || s[1] == 'X', rest
}

type listMarker struct {
	indent        int
	ordered       bool
	number        int
	delim         byte
	bullet        byte
	markerEnd     int // byte index after the marker character(s)
	contentStart  int // byte index of content after following spaces/tabs
	contentIndent int // column where content starts
}

func parseListMarker(text string) (listMarker, bool) {
	idx, cols := leadingIndent(text)
	if cols > 3 || idx >= len(text) {
		return listMarker{}, false
	}
	m := listMarker{indent: cols}
	i := idx
	if text[i] == '-' || text[i] == '*' || text[i] == '+' {
		m.bullet = text[i]
		m.markerEnd = i + 1
	} else if text[i] >= '0' && text[i] <= '9' {
		j := i
		for j < len(text) && j-i < 9 && text[j] >= '0' && text[j] <= '9' {
			j++
		}
		if j >= len(text) || (text[j] != '.' && text[j] != ')') {
			return listMarker{}, false
		}
		num, err := strconv.Atoi(text[i:j])
		if err != nil {
			return listMarker{}, false
		}
		m.ordered = true
		m.number = num
		m.delim = text[j]
		m.markerEnd = j + 1
	} else {
		return listMarker{}, false
	}
	if m.markerEnd < len(text) && text[m.markerEnd] != ' ' && text[m.markerEnd] != '\t' {
		return listMarker{}, false
	}
	j := m.markerEnd
	col := m.indent + (m.markerEnd - idx)
	for j < len(text) && (text[j] == ' ' || text[j] == '\t') {
		if text[j] == ' ' {
			col++
		} else {
			col += 4 - col%4
		}
		j++
	}
	m.contentStart = j
	m.contentIndent = col
	if j >= len(text) || col <= m.indent+(m.markerEnd-idx) {
		m.contentIndent = m.indent + (m.markerEnd - idx) + 1
	}
	return m, true
}

// leadingIndent returns the byte index after leading spaces/tabs and the
// indentation in columns (tabs advance to the next multiple of four).
func leadingIndent(s string) (bytes, cols int) {
	for bytes < len(s) {
		switch s[bytes] {
		case ' ':
			cols++
			bytes++
		case '\t':
			cols += 4 - cols%4
			bytes++
		default:
			return bytes, cols
		}
	}
	return bytes, cols
}

// stripIndent removes up to cols leading columns of spaces/tabs.
func stripIndent(s string, cols int) string {
	if cols <= 0 {
		return s
	}
	i, cur := 0, 0
	for i < len(s) && cur < cols {
		switch s[i] {
		case ' ':
			cur++
			i++
		case '\t':
			w := 4 - cur%4
			if cur+w > cols {
				return s[i+1:]
			}
			cur += w
			i++
		default:
			return s[i:]
		}
	}
	return s[i:]
}

func stripQuotePrefix(text string) (string, bool) {
	idx, cols := leadingIndent(text)
	if cols > 3 || idx >= len(text) || text[idx] != '>' {
		return "", false
	}
	i := idx + 1
	if i < len(text) && (text[i] == ' ' || text[i] == '\t') {
		i++
	}
	return text[i:], true
}

func isBlank(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] != ' ' && s[i] != '\t' {
			return false
		}
	}
	return true
}

func looksLikeBlockStart(text string) bool {
	if isBlank(text) {
		return true
	}
	if _, ok := stripQuotePrefix(text); ok {
		return true
	}
	if _, ok := parseListMarker(text); ok {
		return true
	}
	if isThematicBreakLine(text) {
		return true
	}
	_, cols := leadingIndent(text)
	rest := text
	if cols <= 3 {
		rest = strings.TrimLeft(text, " \t")
	}
	if strings.HasPrefix(rest, "```") || strings.HasPrefix(rest, "~~~") {
		return true
	}
	if len(rest) >= 2 && rest[0] == '#' {
		n := 0
		for n < len(rest) && rest[n] == '#' {
			n++
		}
		if n <= 6 && (n == len(rest) || rest[n] == ' ' || rest[n] == '\t') {
			return true
		}
	}
	return false
}

func isThematicBreakLine(text string) bool {
	idx, cols := leadingIndent(text)
	if cols > 3 || idx >= len(text) {
		return false
	}
	var marker byte
	n := 0
	for i := idx; i < len(text); i++ {
		c := text[i]
		if c == ' ' || c == '\t' {
			continue
		}
		if c != '*' && c != '-' && c != '_' {
			return false
		}
		if marker == 0 {
			marker = c
		} else if c != marker {
			return false
		}
		n++
	}
	return n >= 3
}

func sanitizeLanguage(lang string) string {
	lang = strings.TrimSpace(lang)
	var b strings.Builder
	for i := 0; i < len(lang); i++ {
		c := lang[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9',
			c == '_', c == '-', c == '+', c == '.', c == '#':
			b.WriteByte(c)
		case c == ' ' || c == '\t':
			return b.String()
		}
	}
	return b.String()
}

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	lastDash := false
	for _, r := range s {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '-':
			b.WriteRune(r)
			lastDash = r == '-'
		case unicode.IsSpace(r):
			if b.Len() > 0 && !lastDash {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}

func uniqueSlug(base string, used map[string]bool) string {
	if base == "" {
		base = "section"
	}
	slug := base
	for i := 1; used[slug]; i++ {
		slug = base + "-" + strconv.Itoa(i)
	}
	used[slug] = true
	return slug
}

func collapseSpace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
