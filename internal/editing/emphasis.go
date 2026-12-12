// Package editing holds the editor commands that change Markdown source.
//
// Every command is a source edit: none of them touches anything but the
// buffer, so undo sees one step and the file on disk stays ordinary Markdown.
package editing

import (
	"strings"

	"github.com/egoist/mygo/ui/editor"
)

// ToggleEmphasis wraps sel in marker, or unwraps it when it is already
// wrapped, as one undo step. It returns the selection to show afterwards:
// inside the markers when it wrapped them, and over the same text when it
// removed them.
//
// The markers are inserted and removed as separate edits at the selection's
// edges rather than as one replacement of the whole selection: an edit that
// replaces the selection collapses the selection when it is undone, while
// insertions at the edges map it back exactly.
func ToggleEmphasis(buf *editor.Buffer, sel editor.Selection, marker string) editor.Selection {
	n := len(marker)
	a, b := sel.Start(), sel.End()
	if n == 0 {
		return sel
	}
	// The markers just outside the selection, or on both sides of the caret:
	// the common case after wrapping.
	if a >= n && b+n <= buf.Len() &&
		buf.Slice(a-n, a) == marker && buf.Slice(b, b+n) == marker {
		buf.Transact(func() {
			// Later edit first, so the offsets before it stay as they were.
			buf.Edit(editor.Edit{Start: b, End: b + n, Text: ""})
			buf.Edit(editor.Edit{Start: a - n, End: a, Text: ""})
		})
		return editor.Selection{Anchor: a - n, Head: b - n}
	}
	if a == b {
		buf.Transact(func() {
			buf.Edit(editor.Edit{Start: a, End: b, Text: marker + marker})
		})
		return editor.Selection{Anchor: a + n, Head: a + n}
	}
	text := buf.Slice(a, b)
	// The selection itself holds the markers.
	if len(text) >= 2*n && strings.HasPrefix(text, marker) && strings.HasSuffix(text, marker) {
		buf.Transact(func() {
			buf.Edit(editor.Edit{Start: b - n, End: b, Text: ""})
			buf.Edit(editor.Edit{Start: a, End: a + n, Text: ""})
		})
		return editor.Selection{Anchor: a, Head: b - 2*n}
	}
	buf.Transact(func() {
		buf.Edit(editor.Edit{Start: a, End: a, Text: marker})
		buf.Edit(editor.Edit{Start: b + n, End: b + n, Text: marker})
	})
	return editor.Selection{Anchor: a + n, Head: b + n}
}
