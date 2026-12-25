package editing

import (
	"sort"
	"strconv"
	"strings"

	"github.com/gelinpolin/paper/internal/markdown"
)

// RenderedText returns the part of src between start and end as the preview
// shows it: a construct wholly inside the range loses its markers, a list
// item's marker becomes its bullet or check box, a quote's prefix becomes its
// bar, and a table becomes its cell text. A construct the range cuts through
// keeps its syntax, so a partial selection is copied as it is.
func RenderedText(doc *markdown.Doc, src string, start, end int) string {
	if start >= end || start < 0 || end > len(src) {
		return ""
	}
	type cut struct {
		start, end int
		text       string
	}
	// A Mermaid block is copied as its fenced source, container prefixes
	// included, so a rendered copy pasted into another Mermaid-aware editor
	// keeps the diagram's own syntax. Markers on its lines (a quote's bars, a
	// list item's bullet) stay as they are written for the same reason.
	var mermaid []markdown.Range
	for _, n := range doc.Nodes() {
		if n.IsMermaid() {
			mermaid = append(mermaid, markdown.Range{
				Start: doc.LineStart(n.Line),
				End:   n.End,
			})
		}
	}
	var cuts []cut
	for _, n := range doc.Nodes() {
		if n.Start < start || n.End > end {
			continue // the selection cuts through the construct
		}
		if n.IsMermaid() {
			continue
		}
		if n.Kind == markdown.Quote && n.Alert != "" &&
			n.AlertTextStart >= start && n.AlertTextEnd <= end &&
			n.AlertTextEnd > n.AlertTextStart {
			// A rendered alert shows its callout title in place of the
			// "[!KIND]" marker; the quote prefixes keep their bar fill.
			cuts = append(cuts, cut{start: n.AlertTextStart, end: n.AlertTextEnd, text: markdown.AlertTitle(n.Alert)})
		}
		fill := renderedFill(doc, src, n)
		if n.Kind == markdown.HTMLComment && n.Block && len(src) > 0 {
			// A block comment after a list or quote prefix hides from the
			// prefix to the line's newline; keep that newline so the
			// rendered prefix does not join the next line into one.
			lineStart := doc.LineStart(doc.LineOf(n.Start))
			if n.Start > lineStart && n.End > 0 && (src[n.End-1] == '\n' || src[n.End-1] == '\r') {
				fill = "\n"
			}
		}
		for _, m := range n.Markers {
			if m.Start < start || m.End > end {
				continue // the selection cuts through this marker
			}
			if insideRanges(mermaid, m) {
				continue
			}
			cuts = append(cuts, cut{start: m.Start, end: m.End, text: fill})
		}
	}
	sort.Slice(cuts, func(i, j int) bool {
		if cuts[i].start != cuts[j].start {
			return cuts[i].start < cuts[j].start
		}
		// A whole-line marker wins over the item marker it contains, as the
		// projection's replacements do.
		return cuts[i].end > cuts[j].end
	})

	var b strings.Builder
	at := start
	for _, c := range cuts {
		if c.start < at {
			continue // nested or overlapping marker already passed
		}
		b.WriteString(src[at:c.start])
		b.WriteString(c.text)
		at = c.end
	}
	if at > end {
		// A marker reaching past the selection would leave the slice
		// below backwards; keep the source instead of panicking.
		at = end
	}
	b.WriteString(src[at:end])
	return b.String()
}

// insideRanges reports whether r lies within any of the ranges.
func insideRanges(ranges []markdown.Range, r markdown.Range) bool {
	for _, x := range ranges {
		if r.Start >= x.Start && r.End <= x.End {
			return true
		}
	}
	return false
}

// renderedFill is the text that stands in for a construct's markers when the
// rendered document is copied.
func renderedFill(doc *markdown.Doc, src string, n markdown.Node) string {
	switch n.Kind {
	case markdown.Bullet:
		return "• "
	case markdown.Task:
		if n.Checked {
			return "☑ "
		}
		return "☐ "
	case markdown.Quote:
		return "│ "
	case markdown.Entity:
		return n.Text
	case markdown.FootnoteRef:
		if n.Index > 0 {
			return "[" + strconv.Itoa(n.Index) + "]"
		}
		// Unnumbered references (inside unreferenced or duplicate
		// definitions) show as "*" in the preview; rendered copy matches.
		return "*"
	case markdown.FootnoteDefinition:
		if n.Index > 0 {
			return strconv.Itoa(n.Index) + ". "
		}
		return "• "
	case markdown.TableBlock:
		return tableText(doc, src, n)
	}
	return ""
}

// tableText is a whole table's cell text as TSV: one line per row, cells
// separated by tabs, each cell as the source writes it. Every row uses the
// table's own first line ending, so a CRLF or CR table stays consistent even
// when it ends at the end of the source, and the last line ending stays when
// the table has one. A table the parse did not record falls back to no text.
func tableText(doc *markdown.Doc, src string, n markdown.Node) string {
	for _, t := range doc.Tables() {
		if t.Start != n.BlockStart {
			continue
		}
		separator := tableLineEnding(doc, src, t.First)
		if separator == "" {
			// A table with no recorded line ending still separates its rows.
			separator = "\n"
		}
		var b strings.Builder
		for i, row := range t.Rows {
			if i > 0 {
				b.WriteString(separator)
			}
			b.WriteString(strings.Join(row, "\t"))
		}
		b.WriteString(tableLineEnding(doc, src, t.Last))
		return b.String()
	}
	return ""
}

// tableLineEnding is the line ending after line: CRLF, LF, CR, or none at the
// end of the source.
func tableLineEnding(doc *markdown.Doc, src string, line int) string {
	end := doc.LineEnd(line)
	if end >= len(src) {
		return ""
	}
	switch src[end] {
	case '\n':
		if end > doc.LineStart(line) && src[end-1] == '\r' {
			return "\r\n"
		}
		return "\n"
	case '\r':
		return "\r"
	}
	return ""
}
