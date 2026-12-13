package shell

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/editing"
	"github.com/gelinpolin/paper/internal/markdown"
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
		a.highlight(markdown.Range{})
		return
	}
	a.hint.Set(dest)
	if ev.Mods&ui.Cmd == 0 {
		a.highlight(markdown.Range{})
		return
	}
	off, ok := a.st.OffsetAt(ui.Point{X: ev.X, Y: ev.Y})
	if !ok || a.parsed == nil {
		a.highlight(markdown.Range{})
		return
	}
	r, _, ok := a.parsed.LinkRangeAt(off)
	if !ok {
		a.highlight(markdown.Range{})
		return
	}
	a.highlight(r)
}

// highlight fills the link's bytes while Cmd is held over it, and clears the
// fill when the pointer leaves it or the key is let go. The editor reads the
// fill from the state, so the state is refreshed to show it now.
func (a *App) highlight(r markdown.Range) {
	if r == a.hoverLink.Get() {
		return
	}
	a.hoverLink.Set(r)
	if r.End > r.Start {
		a.st.TextBackgrounds = []editor.TextBackground{{
			Start: r.Start, End: r.End,
			Color: s.Palette.Accent.Alpha(0.18),
		}}
	} else {
		a.st.TextBackgrounds = nil
	}
	a.st.Refresh()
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
