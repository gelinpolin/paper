package shell

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/editing"
)

// onInput takes Enter and Tab on a list item's line, and leaves every other
// input to the editor: a paragraph's Enter, a selection's Tab, IME input and
// pointer events all pass through untouched.
func (a *App) onInput(ev editor.InputEvent) bool {
	if ev.Kind != editor.InputKeyDown {
		return false
	}
	switch ev.Key {
	case ui.KeyEnter:
		if ev.Mods == 0 {
			return a.continueList()
		}
	case ui.KeyTab:
		switch ev.Mods {
		case 0:
			return a.indentList(1)
		case ui.Shift:
			return a.indentList(-1)
		}
	}
	return false
}

// continueList starts the next item when the caret is in a list item with no
// selection, and ends the list when the item is empty. It reports whether it
// took the key.
func (a *App) continueList() bool {
	sel := a.st.Selection()
	if !sel.Empty() || a.parsed == nil {
		return false
	}
	it, ok := a.parsed.ItemAt(a.st.CursorPos().Line)
	if !ok || sel.Head < it.ContentStart {
		return false
	}
	if it.Empty {
		a.st.SetSelections(editing.EndItem(a.doc.Buffer(), it))
		return true
	}
	a.st.SetSelections(editing.ContinueItem(a.doc.Buffer(), sel, it))
	return true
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
