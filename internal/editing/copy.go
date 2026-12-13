package editing

import (
	"sort"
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
	var cuts []cut
	for _, n := range doc.Nodes() {
		if n.Start < start || n.End > end {
			continue // the selection cuts through the construct
		}
		fill := renderedFill(doc, src, n)
		for _, m := range n.Markers {
			if m.Start < start || m.End > end {
				continue // the selection cuts through this marker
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
	case markdown.TableBlock:
		return tableText(doc, src, n)
	}
	return ""
}

// tableText is a whole table's cell text as TSV: one line per row, cells
// separated by tabs, each cell as the source writes it. Rows use the table's
// own line ending, and the last one stays, so a whole-block copy separates
// from what follows as the source does. A table the parse did not record
// falls back to no text.
func tableText(doc *markdown.Doc, src string, n markdown.Node) string {
	for _, t := range doc.Tables() {
		if t.Start != n.BlockStart {
			continue
		}
		ending := ""
		if n.End > n.Start && src[n.End-1] == '\n' {
			if n.End-2 >= n.Start && src[n.End-2] == '\r' {
				ending = "\r\n"
			} else {
				ending = "\n"
			}
		}
		separator := ending
		if separator == "" {
			// A table with no final newline still separates its rows.
			separator = "\n"
		}
		var b strings.Builder
		for i, row := range t.Rows {
			if i > 0 {
				b.WriteString(separator)
			}
			b.WriteString(strings.Join(row, "\t"))
		}
		b.WriteString(ending)
		return b.String()
	}
	return ""
}
