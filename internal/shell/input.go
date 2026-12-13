package shell

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/editing"
)

// onInput takes Tab on a list item's line, so the item moves instead of a tab
// being typed at the caret. Enter is left to the editor, whose Markdown newline
// already continues lists and clears an empty item, and so is every other key.
func (a *App) onInput(ev editor.InputEvent) bool {
	if ev.Kind != editor.InputKeyDown || ev.Key != ui.KeyTab {
		return false
	}
	switch ev.Mods {
	case 0:
		return a.indentList(1)
	case ui.Shift:
		return a.indentList(-1)
	}
	return false
}

// indentList moves the item's line one level in or out, when the caret is on
// the marker's line and nothing is selected.
func (a *App) indentList(delta int) bool {
	if a.parsed == nil {
		return false
	}
	sel := a.st.Selection()
	if !sel.Empty() {
		return false
	}
	it, ok := a.parsed.ItemAt(a.st.CursorPos().Line)
	if !ok {
		return false
	}
	a.st.SetSelections(editing.IndentItem(a.doc.Buffer(), sel, it, delta))
	return true
}
