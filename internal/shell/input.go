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
	switch ev.Kind {
	case editor.InputCommand:
		// The edit menu's Copy, as opposed to the Cmd+C key.
		if ev.Text == "copy" {
			return a.copySelection(true)
		}
		return false
	case editor.InputPointerMove:
		a.hover(ev)
		return false
	case editor.InputPointerDown:
		return a.clickLink(ev)
	case editor.InputKeyDown:
		switch ev.Key {
		case ui.KeyC:
			switch ev.Mods {
			case ui.Cmd:
				return a.copySelection(true)
			case ui.Cmd | ui.Shift:
				return a.copySelection(false)
			}
		case ui.KeyTab:
			switch ev.Mods {
			case 0:
				return a.indentList(1)
			case ui.Shift:
				return a.indentList(-1)
			}
		}
	}
	return false
}

// hover shows a link's destination in the status bar while the pointer is on
// it, so the affordance does not depend on a tooltip.
func (a *App) hover(ev editor.InputEvent) {
	dest, ok := a.linkAtPoint(ev.X, ev.Y)
	if !ok {
		a.hint.Set("")
		return
	}
	a.hint.Set(dest)
}

// clickLink opens the link under a Ctrl+click. It takes the press so the same
// click cannot also place a caret, and so opening does not depend on the
// editor's own definition click.
func (a *App) clickLink(ev editor.InputEvent) bool {
	if ev.Mods != ui.Cmd || ev.Clicks != 1 {
		return false
	}
	dest, ok := a.linkAtPoint(ev.X, ev.Y)
	if !ok {
		return false
	}
	a.openURL(dest)
	return true
}

func (a *App) linkAtPoint(x, y float32) (string, bool) {
	if a.parsed == nil {
		return "", false
	}
	off, ok := a.st.OffsetAt(ui.Point{X: x, Y: y})
	if !ok {
		return "", false
	}
	return a.linkAt(off)
}

// copySelection puts the selection on the clipboard. Filtered, it is the text
// as the preview shows it, without the markers of constructs wholly inside the
// selection; otherwise it is the source bytes. It reports whether it copied:
// an empty selection is left to the editor, which copies whole lines.
func (a *App) copySelection(filtered bool) bool {
	sel := a.st.Selection()
	start, end := sel.Start(), sel.End()
	if start >= end {
		return false
	}
	src := a.doc.Src()
	text := src[start:end]
	if filtered && a.parsed != nil {
		text = editing.RenderedText(a.parsed, src, start, end)
	}
	ui.Current().WriteClipboard(text)
	a.status.Set("Copied")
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
