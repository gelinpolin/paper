package editing

import (
	"sort"
	"strings"

	"github.com/gelinpolin/paper/internal/markdown"
)

// RenderedText returns the part of src between start and end as the preview
// shows it: a construct wholly inside the range loses its markers, a list
// item's marker becomes its bullet or check box, and a quote's prefix becomes
// its bar. A construct the range cuts through keeps its syntax, so a partial
// selection is copied as it is.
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
		fill := renderedFill(n)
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
func renderedFill(n markdown.Node) string {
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
	}
	return ""
}
