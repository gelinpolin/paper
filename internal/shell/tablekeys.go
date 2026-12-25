package shell

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/markdown"
)

const tableSelectionHint = "Table selection: arrows move, Shift+arrows extend, Enter edit, Esc clear"

// newTableSelection starts a live, version-bound grid selection and records
// the main editor selection it was made beside. Moving the document selection
// afterwards makes the grid selection stale so unstyled document navigation
// does not leave a hidden table selection intercepting keys.
func (a *App) newTableSelection(table int, anchor, focus tableCursor) *tableSelection {
	sel := &tableSelection{
		table:       table,
		anchor:      anchor,
		focus:       focus,
		version:     a.doc.Version(),
		trackEditor: true,
		editorSel:   a.st.Selection(),
	}
	a.status.Set(a.t(tableSelectionHint))
	return sel
}

// exitCellToTableSelection leaves the active cell and keeps a one-cell grid
// selection on it. This gives the keyboard a grid navigation start point:
// Escape in an editing cell selects that cell, arrows move the selection,
// and a second Escape clears it for the document editor.
func (a *App) exitCellToTableSelection(cur tableCursor) {
	a.endCell(true)
	if a.parsed == nil || cur.table < 0 || cur.table >= len(a.parsed.Tables()) {
		return
	}
	t := a.parsed.Tables()[cur.table]
	if cur.row < 0 || cur.row >= len(t.Rows) || cur.col < 0 || cur.col >= t.Columns() {
		return
	}
	cell := tableCursor{table: cur.table, row: cur.row, col: cur.col}
	a.tableSel = a.newTableSelection(cur.table, cell, cell)
	a.Apply()
	if a.mounted {
		a.editor.Focus()
	}
}

// handleTableSelectionKey routes grid navigation and selection commands while
// a live table selection exists and no cell is active. Keys outside this set
// return false so the document editor and existing routes keep their behavior.
func (a *App) handleTableSelectionKey(ev editor.InputEvent) bool {
	switch ev.Kind {
	case editor.InputCommand:
		if ev.Text == "selectAll" {
			return a.selectAllTableSelection()
		}
	case editor.InputKeyDown:
		mods := ev.Mods
		shift := mods&ui.Shift != 0
		base := mods &^ ui.Shift
		switch ev.Key {
		case ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown:
			if base != 0 {
				return false
			}
			var dr, dc int
			switch ev.Key {
			case ui.KeyLeft:
				dc = -1
			case ui.KeyRight:
				dc = 1
			case ui.KeyUp:
				dr = -1
			case ui.KeyDown:
				dr = 1
			}
			return a.moveTableSelection(dr, dc, shift)
		case ui.KeyTab:
			switch ev.Mods {
			case 0:
				return a.moveTableSelection(0, 1, false)
			case ui.Shift:
				return a.moveTableSelection(0, -1, false)
			}
		case ui.KeyHome, ui.KeyEnd:
			if base != 0 {
				return false
			}
			return a.moveTableSelectionEdge(ev.Key == ui.KeyHome, shift)
		case ui.KeyEnter:
			if ev.Mods == 0 {
				return a.activateTableSelectionFocus()
			}
		case ui.KeyEscape:
			if ev.Mods == 0 {
				return a.clearTableSelectionKeyboard()
			}
		case ui.KeyBackspace, ui.KeyDelete:
			if ev.Mods == 0 {
				return a.clearTableSelection()
			}
		case ui.KeyX:
			if ev.Mods == ui.Cmd {
				return a.cutTableSelection()
			}
		case ui.KeyV:
			if ev.Mods == ui.Cmd {
				return a.pasteTableSelection()
			}
		case ui.KeyA:
			if ev.Mods == ui.Cmd {
				return a.selectAllTableSelection()
			}
		}
	}
	return false
}

func clampTableCursor(cur tableCursor, table, rows, cols int) tableCursor {
	cur.table = table
	if cur.row < 0 {
		cur.row = 0
	} else if cur.row >= rows {
		cur.row = rows - 1
	}
	if cur.col < 0 {
		cur.col = 0
	} else if cur.col >= cols {
		cur.col = cols - 1
	}
	return cur
}

// moveTableSelection moves the focus one cell by (dr, dc), clamped to the
// table. Shift extends from the existing anchor; without Shift the selection
// collapses to the moved focus cell.
func (a *App) moveTableSelection(dr, dc int, extend bool) bool {
	if !a.tableSelectionValid() {
		return false
	}
	s := a.tableSel
	t := a.parsed.Tables()[s.table]
	rows, cols := len(t.Rows), t.Columns()
	if rows == 0 || cols == 0 {
		return false
	}
	focus := clampTableCursor(s.focus, s.table, rows, cols)
	next := focus
	next.row = min(max(focus.row+dr, 0), rows-1)
	next.col = min(max(focus.col+dc, 0), cols-1)
	return a.setTableSelectionFocus(next, extend)
}

// moveTableSelectionEdge moves focus to the first or last column of its row,
// keeping the row. Shift extends from the existing anchor.
func (a *App) moveTableSelectionEdge(home, extend bool) bool {
	if !a.tableSelectionValid() {
		return false
	}
	s := a.tableSel
	t := a.parsed.Tables()[s.table]
	rows, cols := len(t.Rows), t.Columns()
	if rows == 0 || cols == 0 {
		return false
	}
	next := clampTableCursor(s.focus, s.table, rows, cols)
	if home {
		next.col = 0
	} else {
		next.col = cols - 1
	}
	return a.setTableSelectionFocus(next, extend)
}

func (a *App) setTableSelectionFocus(next tableCursor, extend bool) bool {
	s := a.tableSel
	if s == nil || !a.tableSelectionValid() {
		return false
	}
	t := a.parsed.Tables()[s.table]
	rows, cols := len(t.Rows), t.Columns()
	if rows == 0 || cols == 0 {
		return false
	}
	next = clampTableCursor(next, s.table, rows, cols)
	if extend {
		s.anchor = clampTableCursor(s.anchor, s.table, rows, cols)
		s.focus = next
	} else {
		s.anchor = next
		s.focus = next
	}
	a.scrollTableFocusIntoView(t, next)
	a.applyTableSelection()
	return true
}

// selectAllTableSelection selects the whole rendered table rectangle while a
// live table selection exists. It is the table-scoped Ctrl/Cmd+A and Select
// All command; with no live selection the document editor's select-all runs.
func (a *App) selectAllTableSelection() bool {
	if !a.tableSelectionValid() {
		return false
	}
	s := a.tableSel
	t := a.parsed.Tables()[s.table]
	rows, cols := len(t.Rows), t.Columns()
	if rows == 0 || cols == 0 {
		return false
	}
	table := s.table
	s.anchor = tableCursor{table: table, row: 0, col: 0}
	s.focus = tableCursor{table: table, row: rows - 1, col: cols - 1}
	a.scrollTableFocusIntoView(t, s.focus)
	a.applyTableSelection()
	return true
}

// activateTableSelectionFocus opens the focused cell for editing and clears
// the grid selection, as existing cell activation does.
func (a *App) activateTableSelectionFocus() bool {
	if !a.tableSelectionValid() {
		return false
	}
	s := a.tableSel
	t := a.parsed.Tables()[s.table]
	rows, cols := len(t.Rows), t.Columns()
	if rows == 0 || cols == 0 {
		return false
	}
	cur := clampTableCursor(s.focus, s.table, rows, cols)
	a.tableSel = nil
	a.beginCell(cur)
	if a.cell == nil {
		a.Apply()
	}
	a.wakeTypewriter()
	return true
}

// clearTableSelectionKeyboard clears the grid selection and gives the
// keyboard back to the document editor.
func (a *App) clearTableSelectionKeyboard() bool {
	if a.tableSel == nil {
		return false
	}
	a.tableSel = nil
	a.Apply()
	if a.mounted {
		a.editor.Focus()
	}
	a.wakeTypewriter()
	return true
}

// scrollTableFocusIntoView asks the table's persistent scroll state to bring
// the focused cell inside the grid viewport. It reads the last laid-out cell
// and scroll box bounds and only adjusts derived scroll offsets; source and
// the main editor scroll are untouched.
func (a *App) scrollTableFocusIntoView(t markdown.Table, cur tableCursor) {
	scroll := a.tableScroll[t.First]
	view := a.tableViews[t.First]
	cell := a.tableCells[cur]
	if scroll == nil || !view.Valid() || !cell.Valid() {
		return
	}
	vb := view.Bounds()
	cb := cell.Bounds()
	if vb.W <= 0 || vb.H <= 0 || cb.W <= 0 || cb.H <= 0 {
		return
	}
	var dx, dy float32
	if cb.X < vb.X {
		dx = cb.X - vb.X
	} else if cb.X+cb.W > vb.X+vb.W {
		dx = cb.X + cb.W - (vb.X + vb.W)
	}
	if cb.Y < vb.Y {
		dy = cb.Y - vb.Y
	} else if cb.Y+cb.H > vb.Y+vb.H {
		dy = cb.Y + cb.H - (vb.Y + vb.H)
	}
	if dx == 0 && dy == 0 {
		return
	}
	x, y := scroll.X()+dx, scroll.Y()+dy
	if x < 0 {
		x = 0
	} else if maxX := scroll.MaxX(); x > maxX {
		x = maxX
	}
	if y < 0 {
		y = 0
	} else if maxY := scroll.MaxY(); y > maxY {
		y = maxY
	}
	if x != scroll.X() || y != scroll.Y() {
		scroll.ScrollTo(x, y)
	}
}
