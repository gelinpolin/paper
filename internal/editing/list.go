package editing

import (
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/markdown"
)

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
