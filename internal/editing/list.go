package editing

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/markdown"
)

// ContinueItem starts the next item at the selection: the caret, at the end of
// a line or within it, becomes the first content byte of a new item with the
// same indentation and the next marker. It returns the selection to show.
func ContinueItem(buf *editor.Buffer, sel editor.Selection, it markdown.Item) editor.Selection {
	a, b := sel.Start(), sel.End()
	marker := it.Marker
	if it.Ordered {
		marker = strconv.Itoa(it.Number+1) + string(it.Delim) + " "
	}
	insert := "\n" + strings.Repeat(" ", it.Indent) + marker
	buf.Transact(func() {
		buf.Edit(editor.Edit{Start: a, End: b, Text: insert})
	})
	caret := a + len(insert)
	return editor.Selection{Anchor: caret, Head: caret}
}

// EndItem turns an empty item back into an empty line, which ends the list,
// and leaves the caret at the line's first byte.
func EndItem(buf *editor.Buffer, it markdown.Item) editor.Selection {
	start := it.LineStart()
	buf.Transact(func() {
		buf.Edit(editor.Edit{Start: start, End: it.LineEnd, Text: ""})
	})
	return editor.Selection{Anchor: start, Head: start}
}

// IndentItem adds or removes one level of two spaces before the item's line,
// never removing a space that is not there, and keeps the caret on its line.
func IndentItem(buf *editor.Buffer, sel editor.Selection, it markdown.Item, delta int) editor.Selection {
	start := it.LineStart()
	if delta > 0 {
		buf.Transact(func() {
			buf.Edit(editor.Edit{Start: start, End: start, Text: "  "})
		})
		a := sel.Start() + 2
		return editor.Selection{Anchor: a, Head: a}
	}
	spaces := 0
	for spaces < 2 && start+spaces < buf.Len() && buf.Slice(start+spaces, start+spaces+1) == " " {
		spaces++
	}
	if spaces == 0 {
		return sel
	}
	buf.Transact(func() {
		buf.Edit(editor.Edit{Start: start, End: start + spaces, Text: ""})
	})
	a := max(start, sel.Start()-spaces)
	return editor.Selection{Anchor: a, Head: a}
}
