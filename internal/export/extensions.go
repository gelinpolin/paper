package export

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/gelinpolin/paper/internal/markdown"
)

// footnoteCollector numbers footnotes in order of first reference across the
// whole document, including references rendered inside quotes, lists and
// alerts, and records the anchor ids of each reference for backlinks.
type footnoteCollector struct {
	order []string // normalized labels in first-reference order
	nums  map[string]int
	refs  map[int][]string
}

func (st *renderState) footnotesState() *footnoteCollector {
	if st.footnotes == nil {
		st.footnotes = &footnoteCollector{nums: make(map[string]int), refs: make(map[int][]string)}
	}
	if st.footnotes.nums == nil {
		st.footnotes.nums = make(map[string]int)
	}
	if st.footnotes.refs == nil {
		st.footnotes.refs = make(map[int][]string)
	}
	return st.footnotes
}

// footnoteNumber returns the 1-based number of label, numbering it at its
// first reference.
func (r *renderer) footnoteNumber(label string) int {
	st := r.state.footnotesState()
	key := markdown.NormalizeLabel(label)
	if num, ok := st.nums[key]; ok {
		return num
	}
	num := len(st.order) + 1
	st.order = append(st.order, key)
	st.nums[key] = num
	return num
}

// footnoteRefID returns the unique anchor id of one reference to num.
func (r *renderer) footnoteRefID(num int) string {
	st := r.state.footnotesState()
	id := "fnref-" + strconv.Itoa(num)
	if n := len(st.refs[num]); n > 0 {
		id = fmt.Sprintf("fnref-%d-%d", num, n+1)
	}
	st.refs[num] = append(st.refs[num], id)
	return id
}

// alertInLines reports whether the quote lines first..last (source line
// indices, last exclusive) belong to a GitHub alert the parser classified as
// one. It returns the lowercase kind and the marker line's index relative to
// first, or "", -1. Using the parser's Quote.Alert keeps lone markers,
// indented-code markers and nested/list quotes as regular quotes exactly as
// the editor does.
func (r *renderer) alertInLines(first, last int) (string, int) {
	if !r.rootDoc {
		return "", -1
	}
	for line := first; line < last; line++ {
		if n, ok := r.alertByLine[line]; ok {
			return n.Alert, line - first
		}
	}
	return "", -1
}

// childRenderer renders a nested source (quote, list item, alert body, footnote
// content) sharing the document's state. Root footnote definitions are
// appended to the parse source only, never to the rendered lines, so a
// reference inside a container resolves with the same labels as the document.
func (r *renderer) childRenderer(src string) *renderer {
	child := newRendererWithState(src, r.state)
	child.inFootnote = r.inFootnote
	if r.doc != nil {
		if defs := r.doc.FootnotesText(); defs != "" {
			combined := src
			if combined != "" && !strings.HasSuffix(combined, "\n") {
				combined += "\n"
			}
			combined += "\n" + defs
			child.doc = markdown.ParseFragment(combined)
			child.doc.ApplyFootnoteNumbersFrom(r.doc)
			child.indexNodes()
		}
	}
	return child
}

// tocSlugs computes the heading anchors a TOC links to, in document outline
// order, with the same slug and duplicate-suffix rules the heading renderer
// uses. A fresh used map keeps TOC precomputation from consuming slugs the
// headings themselves will use.
func tocSlugs(entries []markdown.OutlineEntry) []string {
	used := make(map[string]bool, len(entries))
	out := make([]string, len(entries))
	for i, e := range entries {
		out[i] = uniqueSlug(slugify(e.Text), used)
	}
	return out
}

func tocLevelClass(level int) string {
	if level < 1 {
		level = 1
	}
	if level > 6 {
		level = 6
	}
	return "toc-level-" + strconv.Itoa(level)
}

// renderTOC renders a standalone [TOC] as a derived navigation list of links
// to the document's heading anchors. It never changes the source.
func (r *renderer) renderTOC(n markdown.Node, out *strings.Builder) int {
	entries := r.doc.Outline()
	out.WriteString("<nav class=\"table-of-contents\" aria-label=\"Table of contents\">\n")
	if len(entries) == 0 {
		out.WriteString("<p class=\"toc-empty\">No headings</p>\n")
	} else {
		slugs := tocSlugs(entries)
		out.WriteString("<ul class=\"toc-list\">\n")
		for i, e := range entries {
			text := e.Text
			if strings.TrimSpace(text) == "" {
				text = "(empty heading)"
			}
			out.WriteString("<li class=\"toc-item " + tocLevelClass(e.Level) + "\"><a href=\"#")
			out.WriteString(escapeAttr(slugs[i]))
			out.WriteString("\">")
			out.WriteString(escapeText(text))
			out.WriteString("</a></li>\n")
		}
		out.WriteString("</ul>\n")
	}
	out.WriteString("</nav>\n")
	return r.nodeLastLine(n) + 1
}

// renderFootnotes appends the document's footnote section in reference order.
// Only referenced labels are listed; the first definition of a label wins and
// later duplicates stay source in the editor but are not rendered again.
func (r *renderer) renderFootnotes(out *strings.Builder) {
	st := r.state.footnotes
	if st == nil || len(st.order) == 0 {
		return
	}
	defs := make(map[string]markdown.Node)
	for _, n := range r.doc.Nodes() {
		if n.Kind != markdown.FootnoteDefinition || n.Start >= len(r.src) {
			continue
		}
		key := markdown.NormalizeLabel(n.Label)
		if _, seen := defs[key]; !seen {
			defs[key] = n
		}
	}
	// Render bodies first, iterating over st.order dynamically: a footnote's
	// content may reference another footnote, which appends a new label and
	// must be rendered too. Cycles (self or mutual references) reuse the
	// existing number and do not grow the order. Backlinks are emitted after
	// all bodies so references from later footnotes are included.
	type footnoteBody struct {
		num  int
		body string
	}
	var bodies []footnoteBody
	for i := 0; i < len(st.order); i++ {
		key := st.order[i]
		num := i + 1
		var body strings.Builder
		if def, ok := defs[key]; ok {
			content := r.doc.FootnoteContent(def)
			if content != "" {
				if !strings.HasSuffix(content, "\n") {
					content += "\n"
				}
				child := r.childRenderer(content)
				child.inFootnote = true
				child.renderBlocks(&body, false)
			}
		}
		bodies = append(bodies, footnoteBody{num: num, body: body.String()})
	}
	out.WriteString("<section class=\"footnotes\" data-footnotes>\n<ol>\n")
	for _, fb := range bodies {
		out.WriteString("<li id=\"fn-" + strconv.Itoa(fb.num) + "\">\n")
		out.WriteString(fb.body)
		refs := st.refs[fb.num]
		if len(refs) == 0 {
			refs = []string{"fnref-" + strconv.Itoa(fb.num)}
		}
		for k, id := range refs {
			label := "↩"
			if k > 0 {
				label = "↩" + strconv.Itoa(k+1)
			}
			out.WriteString("<a href=\"#" + escapeAttr(id) + "\" class=\"footnote-backref\">" + label + "</a>\n")
		}
		out.WriteString("</li>\n")
	}
	out.WriteString("</ol>\n</section>\n")
}

// docTitle picks the document title: the caller's explicit title first, then
// front matter's minimal title value, then the first heading, then "Untitled".
func docTitle(doc *markdown.Doc, explicit string) string {
	if title := strings.TrimSpace(explicit); title != "" {
		return title
	}
	if fm, ok := doc.FrontMatter(); ok {
		if title := strings.TrimSpace(fm.Title); title != "" {
			return title
		}
	}
	if outline := doc.Outline(); len(outline) > 0 {
		if title := strings.TrimSpace(outline[0].Text); title != "" {
			return title
		}
	}
	return "Untitled"
}
