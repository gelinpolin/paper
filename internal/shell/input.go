package shell

import (
	"strings"
	"unicode/utf8"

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
	// Any user input cancels a programmatic scroll glide so the user's
	// wheel, pointer or keyboard always wins.
	switch ev.Kind {
	case editor.InputScroll, editor.InputKeyDown, editor.InputText, editor.InputCommand, editor.InputPointerDown:
		a.cancelScrollMotion()
	}
	if a.handleShortcutKey(ev) {
		return true
	}
	// A live table selection owns grid navigation and cell-selection keys
	// while no cell is being edited; a stale selection is dropped first and
	// the event falls through to the normal document path.
	if a.cell == nil && a.tableSel != nil &&
		(ev.Kind == editor.InputKeyDown || ev.Kind == editor.InputCommand) {
		a.dropStaleTableSelection()
		if a.tableSelectionValid() && a.handleTableSelectionKey(ev) {
			return true
		}
	}
	// A pointer press in the editor means the keyboard left a table cell:
	// leave the cell so the editor's own edit path applies. Do not leave on
	// key events: modifier key-downs (Shift, Ctrl) and chords reach the
	// editor even while the cell field owns the keyboard, and ending the cell
	// there makes Shift+symbol impossible.
	if a.cell != nil {
		switch ev.Kind {
		case editor.InputPointerDown:
			a.endCell(false)
		case editor.InputKeyDown, editor.InputText, editor.InputCommand:
			// Modifier-only key-downs can reach the editor while the cell
			// field owns the keyboard; only an event the editor itself owns
			// (its focus is set) leaves the cell.
			if a.st.Focused() {
				a.endCell(false)
			}
		}
	}
	// Do not edit hidden table bytes when the editor caret rests on a
	// rendered table's boundary line: open the cell under it instead, and
	// let typing go into that cell. Arrow keys from the line beside a table
	// enter its first or last row, as a table navigation does.
	if a.cell == nil && a.parsed != nil {
		off := a.st.Cursor()
		if ev.Kind == editor.InputKeyDown && ev.Mods == 0 &&
			(ev.Key == ui.KeyUp || ev.Key == ui.KeyDown) && a.st.Selection().Empty() {
			line := a.st.CursorPos().Line
			for idx, t := range a.parsed.Tables() {
				if ev.Key == ui.KeyDown && line+1 == t.First && len(t.Rows) > 0 && t.Columns() > 0 {
					a.beginCell(tableCursor{table: idx, row: 0, col: 0})
					return true
				}
				if ev.Key == ui.KeyUp && line-1 == t.Last && len(t.Rows) > 0 && t.Columns() > 0 {
					a.beginCell(tableCursor{table: idx, row: len(t.Rows) - 1, col: 0})
					return true
				}
			}
		}
		if cur, cellStart, ok := a.renderedTableAt(off); ok {
			switch ev.Kind {
			case editor.InputText:
				a.beginCell(cur)
				if a.cellState == nil {
					return false
				}
				n := a.cellState.Buffer.Len()
				if off <= cellStart {
					a.cellState.Select(0, 0)
				} else {
					a.cellState.Select(n, n)
				}
				a.cellState.Insert(ev.Text)
				return true
			case editor.InputKeyDown:
				switch ev.Key {
				case ui.KeyBackspace, ui.KeyDelete, ui.KeyEnter:
					a.beginCell(cur)
					return true
				}
			}
		}
	}
	switch ev.Kind {
	case editor.InputText:
		if strings.HasSuffix(ev.Text, ":") && a.cell == nil && a.parsed != nil &&
			len(a.st.Selections()) == 1 && !a.inCodeRange(a.st.Cursor()) {
			if sel, ok := editing.InsertEmojiForInput(a.doc.Buffer(), a.st.Selection(), ev.Text); ok {
				a.st.SetSelections(sel)
				return true
			}
		}
	case editor.InputCommand:
		// The edit menu's Copy/Cut/Paste/Delete, as opposed to the Cmd
		// shortcuts. A stale selection is dropped first so the command acts
		// on the document; a live table selection consumes it instead.
		a.dropStaleTableSelection()
		switch ev.Text {
		case "copy":
			return a.copySelection(true)
		case "cut":
			if a.tableSelectionValid() {
				return a.cutTableSelection()
			}
		case "delete":
			if a.tableSelectionValid() {
				a.clearTableSelection()
				return true
			}
		case "paste", "pasteAndMatchStyle":
			if a.tableSelectionValid() {
				return a.pasteTableSelection()
			}
			if a.cell == nil && a.pasteClipboardImage() {
				return true
			}
		}
		return false
	case editor.InputScroll:
		if a.tableScrollWheel(ev.DX, ev.DY, ev.Mods&ui.Shift != 0) {
			return true
		}
		if a.hoverDiagram != nil && a.hoverDiagram != &a.diagramFull.motion && ev.Mods&(ui.Ctrl|ui.Cmd) != 0 && ev.DY != 0 {
			m := a.hoverDiagram
			x, y := m.vw/2, m.vh/2
			if vp := m.viewport.Bounds(); vp.W > 0 && vp.H > 0 {
				ed := a.editor.Bounds()
				x, y = ed.X+ev.X-vp.X, ed.Y+ev.Y-vp.Y
				if x < 0 {
					x = 0
				} else if x > m.vw {
					x = m.vw
				}
				if y < 0 {
					y = 0
				} else if y > m.vh {
					y = m.vh
				}
			}
			if ev.DY < 0 {
				a.zoomDiagramMotionAt(m, diagramZoomStep, x, y)
			} else {
				a.zoomDiagramMotionAt(m, 1/diagramZoomStep, x, y)
			}
			return true
		}
		return false
	case editor.InputPointerMove:
		a.hover(ev)
		return false
	case editor.InputPointerDown:
		// A press in the document outside a rendered table cell clears a
		// table selection; cell presses are handled by the cell itself.
		a.dropStaleTableSelection()
		if a.tableSelectionValid() {
			a.tableSel = nil
			a.Apply()
			a.wakeTypewriter()
		}
		return a.clickLink(ev)
	case editor.InputKeyDown:
		if a.cell == nil && ev.Mods == ui.Cmd && ev.Key == ui.KeyV && a.pasteClipboardImage() {
			return true
		}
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
		case ui.KeyBackspace:
			if ev.Mods == 0 && a.backspaceHeadingPrefix() {
				return true
			}
		case ui.KeyEnter:
			if ev.Mods == ui.Cmd && a.cell == nil && len(a.st.Selections()) == 1 {
				doc := a.ensureParsed()
				edits, next, ok := editing.SplitBlock(doc, a.st.Selection())
				if ok && len(edits) > 0 {
					a.doc.Buffer().Transact(func() {
						for _, e := range edits {
							a.doc.Buffer().Edit(e)
						}
					})
					a.st.SetSelections(next)
				}
				// A refused split (empty line, hidden block, structural
				// marker) must not fall through to the editor's newline.
				return true
			}
		}
	}
	return false
}

// inCodeRange reports whether off lies inside a fenced code block or an
// inline code span, where emoji shortcodes stay literal source.
func (a *App) inCodeRange(off int) bool {
	if a.parsed == nil {
		return false
	}
	for _, n := range a.parsed.Nodes() {
		if (n.Kind == markdown.CodeBlock || n.Kind == markdown.Code) && off > n.Start && off < n.End {
			return true
		}
	}
	return false
}

// hover shows a link's destination in the status bar while the pointer is on
// it, so the affordance does not depend on a tooltip.
func (a *App) hover(ev editor.InputEvent) {
	dest, ok := a.linkAtPoint(ev.X, ev.Y)
	a.st.NoDefinitionLink = !ok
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

// trackLinkPointer runs before MyGo evaluates its pointer cursor and enables
// the editor's own definition-link cursor only over app links: Ctrl/Cmd+hover
// then shows a hand there while prose words keep the I-beam and no word is
// highlighted. MyGo's definition-link word detection itself stays off for
// non-links, as before.
func (a *App) trackLinkPointer(x, y float32) {
	_, ok := a.linkAtPoint(x, y)
	a.st.NoDefinitionLink = !ok
}

// highlight fills the link's bytes while Cmd is held over it, and clears the
// fill when the pointer leaves it or the key is let go. The editor reads the
// fill from the state, so the state is refreshed to show it now.
func (a *App) highlight(r markdown.Range) {
	if r == a.hoverLink.Get() {
		return
	}
	a.hoverLink.Set(r)
	a.refreshTextBackgrounds()
	a.editor.Repaint()
}

// refreshTextBackgrounds derives the state's text fills from the paired
// <mark> spans and the link under a held Cmd; a hover change never drops the
// marks, and leaving the link leaves the marks in place.
func (a *App) refreshTextBackgrounds() {
	if a.sourceMode {
		a.st.TextBackgrounds = nil
		return
	}
	var bgs []editor.TextBackground
	for _, r := range a.markRanges {
		if r.End > r.Start {
			bgs = append(bgs, editor.TextBackground{
				Start: r.Start, End: r.End,
				Color: s.RGBA(255, 214, 0, 0.35),
			})
		}
	}
	if r := a.hoverLink.Get(); r.End > r.Start {
		bgs = append(bgs, editor.TextBackground{
			Start: r.Start, End: r.End,
			Color: s.Palette.Accent.Alpha(0.18),
		})
	}
	a.st.TextBackgrounds = bgs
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

// linkUnderlineRects returns the 1 DIP underline rectangles for a visible
// link label in the editor's content coordinates. A single-row label uses
// the caret positions before its first and after its last byte, covering
// spaces and punctuation too; a wrapped label is split per rune/row.
func (a *App) linkUnderlineRects(label markdown.Range) []ui.Rect {
	src := a.doc.Src()
	start := max(0, min(label.Start, len(src)))
	end := max(0, min(label.End, len(src)))
	if end <= start {
		return nil
	}
	if r0, ok0 := a.st.Rect(start); ok0 {
		if r1, ok1 := a.st.Rect(end); ok1 && r0.Y == r1.Y && r1.X > r0.X {
			return []ui.Rect{{X: r0.X, Y: r0.Y + r0.H - 2, W: r1.X - r0.X, H: 1}}
		}
	}
	family := ""
	if a.ctx != nil {
		family = ui.Untrack(func() string { return a.ctx.Theme().Font })
	}
	var out []ui.Rect
	add := func(x0, x1, y float32) {
		if x1 <= x0 {
			return
		}
		if n := len(out); n > 0 {
			last := &out[n-1]
			if last.Y == y && x0 <= last.X+last.W+1 {
				if x1 > last.X+last.W {
					last.W = x1 - last.X
				}
				return
			}
		}
		out = append(out, ui.Rect{X: x0, Y: y, W: x1 - x0, H: 1})
	}
	for pos := start; pos < end; {
		r, size := utf8.DecodeRuneInString(src[pos:end])
		if size <= 0 {
			break
		}
		if r == '\n' || r == '\r' {
			pos += size
			continue
		}
		if cur, ok := a.st.Rect(pos); ok {
			nxt, okNext := a.st.Rect(pos + size)
			var x1 float32
			if okNext && nxt.Y == cur.Y {
				x1 = nxt.X
			} else {
				body := a.bodyFontSize()
				w := scriptTextWidth(src[pos:pos+size], family, body)
				if w <= 0 {
					w = body / 2
				}
				x1 = cur.X + w
			}
			add(cur.X, x1, cur.Y+cur.H-2)
		}
		pos += size
	}
	return out
}

// hoverLinkUnderlineRects merges the underline rectangles of every link-label
// run inside a link range, so a formatted label split into adjacent Link runs
// still paints as one continuous underline.
func (a *App) hoverLinkUnderlineRects(link markdown.Range) []ui.Rect {
	var out []ui.Rect
	for _, label := range a.linkLabels {
		if label.Start < link.Start || label.End > link.End || label.End <= label.Start {
			continue
		}
		for _, seg := range a.linkUnderlineRects(label) {
			merged := false
			for i := range out {
				last := &out[i]
				if last.Y == seg.Y && seg.X <= last.X+last.W+1 && seg.X+seg.W >= last.X-1 {
					left := min(last.X, seg.X)
					right := max(last.X+last.W, seg.X+seg.W)
					last.X, last.W = left, right-left
					merged = true
					break
				}
			}
			if !merged {
				out = append(out, seg)
			}
		}
	}
	return out
}

// drawLinkUnderline paints a single underline across the whole hovered link
// label when Ctrl/Cmd is held, replacing the word-only affordance of MyGo's
// definition link while keeping its hand cursor. Called through DrawOver.
func (a *App) drawLinkUnderline(p *ui.Painter, r ui.Rect) {
	if a.parsed == nil {
		return
	}
	link := a.hoverLink.Get()
	if link.End <= link.Start {
		return
	}
	segs := a.hoverLinkUnderlineRects(link)
	if a.sourceMode {
		// Source Code Mode shows the whole link syntax: underline that range.
		segs = a.linkUnderlineRects(link)
	}
	color := linkColor()
	for _, seg := range segs {
		fill := ui.Rect{X: r.X + seg.X, Y: r.Y + seg.Y, W: seg.W, H: seg.H}
		if fill.X < r.X {
			fill.W -= r.X - fill.X
			fill.X = r.X
		}
		if right := r.X + r.W; fill.X+fill.W > right {
			fill.W = right - fill.X
		}
		if fill.Y < r.Y || fill.Y >= r.Y+r.H || fill.W <= 0 {
			continue
		}
		p.Fill(fill, color, 0)
	}
}

// copySelection puts the selection on the clipboard. Filtered, it is the text
// as the preview shows it, without the markers of constructs wholly inside the
// selection; otherwise it is the source bytes. It reports whether it copied:
// an empty selection is left to the editor, which copies whole lines.
func (a *App) copySelection(filtered bool) bool {
	a.dropStaleTableSelection()
	if a.tableSelectionValid() {
		return a.copyTableSelection()
	}
	sel := a.st.Selection()
	start, end := sel.Start(), sel.End()
	if start >= end {
		return false
	}
	src := a.doc.Src()
	text := src[start:end]
	if filtered && !a.sourceMode && a.parsed != nil {
		text = editing.RenderedText(a.parsed, src, start, end)
	}
	ui.Current().WriteClipboard(text)
	a.status.Set(a.t("Copied"))
	return true
}

// backspaceHeadingPrefix removes an ATX heading's opening marker when the
// caret is at the start of its content, in the live preview only: after
// clearing an empty heading's text the hidden prefix cannot be reached by
// Backspace, and Typora-style Backspace clears all of its hashes at once.
func (a *App) backspaceHeadingPrefix() bool {
	if a.cell != nil || a.sourceMode || len(a.st.Selections()) != 1 {
		return false
	}
	sel := a.st.Selection()
	if !sel.Empty() {
		return false
	}
	next, ok := editing.BackspaceHeadingPrefix(a.doc.Buffer(), a.ensureParsed(), sel)
	if !ok {
		return false
	}
	a.st.SetSelections(next)
	a.Apply()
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
