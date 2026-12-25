package export

import (
	"strconv"
	"strings"

	"github.com/gelinpolin/paper/internal/markdown"
)

// pdfAlertColor is a GitHub-style alert accent colour for PDF callouts.
func pdfAlertColor(kind string) pdfColor {
	switch kind {
	case "tip":
		return pdfColor{26, 127, 55}
	case "important":
		return pdfColor{130, 80, 223}
	case "warning":
		return pdfColor{154, 103, 0}
	case "caution":
		return pdfColor{207, 34, 46}
	}
	return pdfColor{9, 105, 218}
}

// renderTOC draws a standalone [TOC] as an indented list of internal links to
// the document's heading destinations. Link annotations are attached through
// the same anchor resolution as Markdown #fragment links; missing or empty
// heading anchors simply draw as text.
func (p *pdfEngine) renderTOC(r *renderer, n markdown.Node, ctx pdfCtx) int {
	entries := r.doc.Outline()
	if p.y > p.marginTop+0.01 {
		p.gap(1.0)
	}
	if len(entries) == 0 {
		p.renderRuns([]pdfRun{{Text: "No headings", Style: styleMuted}}, ctx, pdfBodyPt, "L", pdfColorMuted, false)
	} else {
		slugs := tocSlugs(entries)
		for i, e := range entries {
			text := strings.TrimSpace(e.Text)
			if text == "" {
				text = "(empty heading)"
			}
			level := max(1, min(e.Level, 6))
			ectx := ctx.withIndent(float64(level-1) * 4.0)
			p.ensureSpace(pdfLineHeight(pdfBodyPt) * 1.5)
			p.renderRuns([]pdfRun{{Text: text, Style: styleLink, Link: "#" + slugs[i]}},
				ectx, pdfBodyPt, "L", pdfColorLink, false)
		}
	}
	p.gap(1.4)
	return r.nodeLastLine(n) + 1
}

// renderFootnotes draws the referenced footnotes at the end of the PDF: a
// separator rule, then each note's superscript number and its rendered blocks.
// Content paginates through the normal PDF layout; a definition absent from
// the document still lists its number alone, and duplicate labels render the
// first definition once.
func (p *pdfEngine) renderFootnotes(r *renderer, ctx pdfCtx) {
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
	p.gap(2.5)
	p.ensureSpace(4)
	x0, w := p.left(ctx), p.avail(ctx)
	p.f.SetDrawColor(pdfColorBorder.r, pdfColorBorder.g, pdfColorBorder.b)
	p.f.SetLineWidth(0.25)
	p.f.Line(x0, p.y+0.6, x0+w, p.y+0.6)
	p.y += 2.2
	// Iterate dynamically: rendering a footnote's content may reference a
	// new footnote, which appends to st.order and must be listed too. Cycles
	// reuse the existing number and do not grow the order.
	for i := 0; i < len(st.order); i++ {
		key := st.order[i]
		num := i + 1
		content := ""
		if def, ok := defs[key]; ok {
			content = r.doc.FootnoteContent(def)
		}
		p.ensureSpace(pdfLineHeight(pdfBodyPt) * 1.4)
		p.renderRuns([]pdfRun{{Text: strconv.Itoa(num), Style: styleSup | styleBold}},
			ctx, pdfBodyPt, "L", pdfColorMuted, false)
		if strings.TrimSpace(content) != "" {
			if !strings.HasSuffix(content, "\n") {
				content += "\n"
			}
			child := r.childRenderer(content)
			child.inFootnote = true
			p.renderBlocks(child, ctx.withIndent(5.0))
		}
		p.gap(1.2)
	}
}
