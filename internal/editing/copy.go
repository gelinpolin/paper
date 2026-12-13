package editing

import (
	"sort"
	"strings"

	"github.com/gelinpolin/paper/internal/markdown"
)

// RenderedText returns the part of src between start and end as the preview
// shows it: a construct wholly inside the range loses its markers, and a list
// item's marker becomes its bullet. A construct the range cuts through keeps
// its syntax, so a partial selection is copied as it is.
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
		fill := ""
		if n.Kind == markdown.Bullet {
			fill = "• "
		}
		for _, m := range n.Markers {
			if m.Start < start || m.End > end {
				continue // the selection cuts through this marker
			}
			cuts = append(cuts, cut{start: m.Start, end: m.End, text: fill})
		}
	}
	sort.Slice(cuts, func(i, j int) bool { return cuts[i].start < cuts[j].start })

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
