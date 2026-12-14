package shell

import (
	"fmt"
	"sort"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/editing"
	"github.com/gelinpolin/paper/internal/markdown"
)

// tableCursor names a cell being edited: the table's index among the parsed
// tables, its row (0 is the header) and its column.
type tableCursor struct {
	table, row, col int
}

var (
	tableWrap    = s.Of(s.Width(s.Fill), s.Direction(s.Vertical))
	tableToolbar = s.Of(s.Direction(s.Horizontal), s.Gap(4), s.Padding(2, 0), s.Align(s.Center))
	tableTool    = s.Of(s.FontSize(11), s.Padding(2, 6), s.Radius(4), s.Cursor(s.CursorPointer),
		s.TextColor(s.Palette.TextMuted), s.Background(s.Palette.Background),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)))
	tableToolMuted = s.Of(tableTool, s.Opacity(0.4))
	tableGrid      = s.Of(s.Width(s.Fill), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Radius(6), s.Background(s.Palette.Background))
	tableRow = s.Of(s.Direction(s.Horizontal), s.Width(s.Fill), s.Align(s.Stretch),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border))
	tableHeaderRow = s.Of(tableRow, s.Background(s.Palette.Surface))
	tableCellStyle = s.Of(s.Grow(1), s.MinWidth(0), s.Padding(5, 9), s.FontSize(13),
		s.Align(s.Center), s.Justify(s.Start))
)

// drawTable draws one table block. Inactive cells show their inline Markdown
// rendered; the active cell holds a one-line input editing its source, so
// clicking a cell never turns the whole table back into source.
func (a *App) drawTable(e ui.Element, t markdown.Table, index int, active *tableCursor, seq uint64) {
	e.Style(s.Padding(6, 0)).Children(func() {
		ui.Column().Style(tableWrap).Children(func() {
			a.drawTableToolbar(t, index, active)
			ui.Column().Style(tableGrid).Role(ui.RoleTable).Label("Table").Children(func() {
				for r, cells := range t.Rows {
					lineStyle := tableRow
					if r == 0 && t.Header {
						lineStyle = tableHeaderRow
					}
					ui.Row().Style(lineStyle).Role(ui.RoleRow).Children(func() {
						for c := range cells {
							style := tableCellStyle
							if c == t.Columns()-1 {
								style = s.Of(style, s.BorderWidth(0))
							} else {
								style = s.Of(style, s.BorderWidth(0, 1, 0, 0), s.BorderColor(s.Palette.Border))
							}
							if r == 0 && t.Header {
								style = s.Of(style, s.FontWeight(s.Bold))
							}
							style = s.Of(style, cellAlign(t, c))
							cur := tableCursor{table: index, row: r, col: c}
							if active != nil && *active == cur {
								a.drawTableCellInput(style, t, cur, seq)
								continue
							}
							display := ""
							if cl, ok := t.Cell(r, c); ok {
								display = cellDisplay(a.parsed, a.doc.Src(), cl)
							}
							role := ui.RoleCell
							if r == 0 && t.Header {
								role = ui.RoleColumnHeader
							}
							label := display
							if label == "" {
								label = "Empty cell"
							}
							ui.Box().Style(style).Role(role).Label(label).KeepFocus().
								OnClick(func() { a.beginCell(cur) }).
								OnHover(func(in bool) { a.cellHover(cur, in) }).
								ContextMenu(func(m *ui.Menu) { a.tableMenu(m, cur) }).Children(func() {
								ui.Text(display).Style(s.FontSize(13), s.SingleLine(true))
							})
						}
					})
				}
			})
		})
	})
}

// cellDisplay shows an inactive cell as the preview renders it: inline
// Markdown markers hidden, entities decoded, and the cell's escaped pipe
// shown as the pipe it stands for.
func cellDisplay(doc *markdown.Doc, src string, cell markdown.Cell) string {
	text := editing.RenderedText(doc, src, cell.Start, cell.End)
	return strings.ReplaceAll(text, `\|`, "|")
}

func cellAlign(t markdown.Table, col int) s.Attr {
	align := s.Start
	if col < len(t.Align) {
		switch t.Align[col] {
		case markdown.AlignCenter:
			align = s.Center
		case markdown.AlignRight:
			align = s.End
		}
	}
	return s.TextAlign(align)
}

// drawTableCellInput puts the active cell's one-line field in the grid. It
// edits the cell's source range through cellText; the grid itself stays.
func (a *App) drawTableCellInput(style s.Attr, t markdown.Table, cur tableCursor, seq uint64) {
	in := ui.TextInputBase(a.cellText)
	in.Element = in.Style(s.Of(style, s.Cursor(s.CursorText), s.MinHeight(0)))
	in.Element = in.Label(fmt.Sprintf("Row %d, column %d", cur.row+1, cur.col+1))
	in.OnTextKey(func(k ui.TextKey) bool { return a.cellKey(k, cur, seq) })
	in.OnPaste(func(text string) bool {
		if !strings.ContainsAny(text, "\r\n") {
			return false
		}
		text = strings.ReplaceAll(text, "\r\n", "\n")
		text = strings.ReplaceAll(text, "\r", "\n")
		text = strings.ReplaceAll(text, "\n", "<br>")
		a.replaceCellSelection(text)
		return true
	})
	in.Element = in.ContextMenu(func(m *ui.Menu) {
		m.EditItems()
		m.Separator()
		a.tableMenu(m, cur)
	}).OnHover(func(in bool) { a.cellHover(cur, in) })
	if a.mounted {
		in.Focus()
	}
	a.cellInput = in
}

// drawTableToolbar shows the table's commands above its header: the ones
// that need a current cell are disabled until one is chosen.
func (a *App) drawTableToolbar(t markdown.Table, index int, active *tableCursor) {
	ui.Row().Style(tableToolbar).Children(func() {
		hasCell := active != nil && active.table == index
		canDeleteRow := hasCell && active.row > 0 && len(t.Rows) > 2
		canDeleteCol := hasCell && t.Columns() > 1
		target := tableCursor{table: index, row: -1, col: -1}
		if hasCell {
			target = *active
		}
		tableToolButton(ui.Box(), "Add row", "+ Row", true, func() {
			a.tableOp(target, opAddRowBelow)
		})
		tableToolButton(ui.Box(), "Add column", "+ Column", true, func() {
			a.tableOp(target, opAddColumnRight)
		})
		tableToolButton(ui.Box(), "Delete row", "Delete row", canDeleteRow, func() {
			a.tableOp(target, opDeleteRow)
		})
		tableToolButton(ui.Box(), "Delete column", "Delete column", canDeleteCol, func() {
			a.tableOp(target, opDeleteColumn)
		})
	})
}

func tableToolButton(base ui.Element, name, label string, enabled bool, fn func()) {
	style := tableTool
	if !enabled {
		style = tableToolMuted
	}
	el := base.Style(style).Role(ui.RoleButton).Label(name).KeepFocus()
	if enabled {
		el = el.OnClick(fn)
	} else {
		el = el.Disabled(true)
	}
	el.Children(func() { ui.Text(label).Style(s.FontSize(11)) })
}

// cellKey handles the keys that move through the table or change it before
// the cell's field takes them. Typed text and ordinary caret keys stay in
// the field.
func (a *App) cellKey(k ui.TextKey, cur tableCursor, seq uint64) bool {
	if a.cell == nil || a.cellSeq != seq || *a.cell != cur {
		return false
	}
	switch k.Key {
	case ui.KeyTab:
		if k.Mods == 0 {
			a.tableTab(cur, 1)
			return true
		}
		if k.Mods == ui.Shift {
			a.tableTab(cur, -1)
			return true
		}
	case ui.KeyEnter:
		switch k.Mods {
		case 0:
			a.tableEnter(cur)
			return true
		case ui.Cmd:
			a.tableOp(cur, opAddRowBelow)
			return true
		case ui.Shift:
			a.insertCellBreak()
			return true
		}
	case ui.KeyEscape:
		if k.Mods == 0 {
			a.endCell(true)
			return true
		}
	case ui.KeyBackspace:
		if k.Mods == ui.Cmd|ui.Shift || k.Mods == ui.Ctrl|ui.Shift {
			a.tableOp(cur, opDeleteRow)
			return true
		}
	case ui.KeyZ:
		switch k.Mods {
		case ui.Cmd:
			a.tableUndo(false)
			return true
		case ui.Cmd | ui.Shift:
			a.tableUndo(true)
			return true
		}
	}
	return false
}

// insertCellBreak inserts a <br> at the active cell's caret, Typora's line
// break in a table cell.
func (a *App) insertCellBreak() { a.replaceCellSelection("<br>") }

// cellField returns the active field's text and selection in runes,.
func (a *App) cellField() (text string, start, end int, ok bool) {
	if a.cell == nil || a.cellInput == nil {
		return "", 0, 0, false
	}
	text = a.cellText.Peek()
	start, end = a.cellInput.TextSelection()
	n := len([]rune(text))
	start, end = max(0, min(start, n)), max(0, min(end, n))
	if end < start {
		start, end = end, start
	}
	return text, start, end, true
}

// setCellField sets the field's text and restores its caret after the
// TextInput has loaded the app-set value.
func (a *App) setCellField(text string, start, end int) {
	if a.cell == nil {
		return
	}
	seq := a.cellSeq
	a.cellText.Set(text)
	if a.ctx == nil {
		return
	}
	a.ctx.Post(func() {
		if a.cellSeq != seq || a.cell == nil || a.cellInput == nil {
			return
		}
		a.cellInput.SetTextSelection(start, end)
	})
}

// replaceCellSelection puts s in place of the active field's selection,
// leaving the caret after it.
func (a *App) replaceCellSelection(s string) {
	text, start, end, ok := a.cellField()
	if !ok {
		return
	}
	runes := []rune(text)
	out := string(runes[:start]) + s + string(runes[end:])
	pos := start + len([]rune(s))
	a.setCellField(out, pos, pos)
}

// toggleCellBold wraps or unwraps the active cell's selection in "**",
// matching ToggleBold for the editor. A bare caret gets an empty pair with
// the caret between it, as typing bold text does.
func (a *App) toggleCellBold() {
	text, start, end, ok := a.cellField()
	if !ok {
		return
	}
	runes := []rune(text)
	if start == end {
		out := string(runes[:start]) + "****" + string(runes[end:])
		a.setCellField(out, start+2, start+2)
		return
	}
	if start >= 2 && end+2 <= len(runes) &&
		string(runes[start-2:start]) == "**" && string(runes[end:end+2]) == "**" {
		out := string(runes[:start-2]) + string(runes[start:end]) + string(runes[end+2:])
		a.setCellField(out, start-2, end-2)
		return
	}
	if end-start >= 4 && string(runes[start:start+2]) == "**" && string(runes[end-2:end]) == "**" {
		out := string(runes[:start]) + string(runes[start+2:end-2]) + string(runes[end:])
		a.setCellField(out, start, end-4)
		return
	}
	out := string(runes[:start]) + "**" + string(runes[start:end]) + "**" + string(runes[end:])
	a.setCellField(out, start+2, end+2)
}

func (a *App) cellHover(cur tableCursor, in bool) {
	if in {
		a.hoverCell = cur
		a.hoverCellSet = true
		return
	}
	if a.hoverCellSet && a.hoverCell == cur {
		a.hoverCellSet = false
	}
}

// editorContextMenu adds the table's commands to the editor's context menu
// when the pointer is over a cell (or a cell is active). The editor owns the
// context menu of its content, blocks included.
func (a *App) editorContextMenu(m *ui.Menu) {
	var cur tableCursor
	switch {
	case a.hoverCellSet:
		cur = a.hoverCell
	case a.cell != nil:
		cur = *a.cell
	default:
		return
	}
	tables := a.parsed.Tables()
	if cur.table < 0 || cur.table >= len(tables) {
		return
	}
	m.Separator()
	a.tableMenu(m, cur)
}

// beginCell starts editing the clicked cell: the grid stays, the cell's
// source range is tracked, and a field replaces that one cell until the user
// leaves it.
func (a *App) beginCell(cur tableCursor) {
	tables := a.parsed.Tables()
	if cur.table < 0 || cur.table >= len(tables) {
		return
	}
	t := tables[cur.table]
	if cur.row < 0 || cur.row >= len(t.Rows) || cur.col < 0 || cur.col >= t.Columns() {
		return
	}
	if _, ok := t.Cell(cur.row, cur.col); !ok {
		return
	}
	a.activateCursor(cur)
}

func (a *App) activateCursor(cur tableCursor) {
	// The old field may still have text the UI effect has not committed;
	// write it and rebuild the parse before resolving the next cell's range.
	a.flushCell()
	tables := a.parsed.Tables()
	if cur.table < 0 || cur.table >= len(tables) {
		a.endCell(false)
		return
	}
	t := tables[cur.table]
	if cur.row < 0 || cur.row >= len(t.Rows) || cur.col < 0 || cur.col >= t.Columns() {
		a.endCell(false)
		return
	}
	cell, ok := t.Cell(cur.row, cur.col)
	if !ok {
		a.endCell(false)
		return
	}
	src := a.doc.Src()
	if cell.Start < 0 || cell.End < cell.Start || cell.End > len(src) {
		a.endCell(false)
		return
	}
	text := src[cell.Start:cell.End]
	start, end := cell.Start, cell.End
	if start == end && start > 0 && (src[start-1] == ' ' || src[start-1] == '\t') {
		// An empty cell's range sits at its closing pipe; typing at the
		// middle of the padding keeps the cell's spacing balanced.
		start, end = start-1, start-1
	}
	a.cell = &cur
	a.cellStart, a.cellEnd = start, end
	a.cellWritten = text
	a.cellSeq++
	a.cellText.Set(text)
	a.Apply()
}

// endCell leaves the active cell. focusEditor gives the keyboard back to
// the editor at the selection it had before the table was entered.
func (a *App) endCell(focusEditor bool) {
	if a.cell == nil {
		if focusEditor && a.mounted {
			a.editor.Focus()
		}
		return
	}
	a.flushCell()
	a.cell = nil
	a.cellInput = nil
	a.cellSeq++
	a.cellWritten = ""
	a.Apply()
	if focusEditor && a.mounted {
		a.editor.Focus()
	}
}

// flushCell writes any text the field has not yet committed to the source.
func (a *App) flushCell() {
	if a.cell == nil {
		return
	}
	text := a.cellText.Peek()
	if text == a.cellWritten {
		return
	}
	a.writeCellRange(text)
}

func (a *App) writeCellRange(text string) {
	start, end := a.cellStart, a.cellEnd
	if start < 0 || end < start || end > a.doc.Buffer().Len() {
		return
	}
	written := editing.SanitizeCellText(text)
	a.doc.Replace(start, end, written)
	a.cellStart, a.cellEnd = start, start+len(written)
	a.cellWritten = text
	a.reparseDerived()
}

// cellSourceMatches reports whether the source range the field owns still
// holds what the field last wrote. Any other buffer change shifts or rewrites
// it, and the field must be rebuilt from the source.
func (a *App) cellSourceMatches() bool {
	if a.cell == nil {
		return true
	}
	buf := a.doc.Buffer()
	if a.cellStart < 0 || a.cellEnd < a.cellStart || a.cellEnd > buf.Len() {
		return false
	}
	return buf.Slice(a.cellStart, a.cellEnd) == editing.SanitizeCellText(a.cellWritten)
}

// resyncCellFromSource rebuilds the active cell's field after something
// other than the cell itself changed the buffer, as an undo on the editor's
// menu does.
func (a *App) resyncCellFromSource() {
	if a.cell == nil {
		return
	}
	cur := *a.cell
	tables := a.parsed.Tables()
	if cur.table < 0 || cur.table >= len(tables) {
		a.endCell(false)
		return
	}
	t := tables[cur.table]
	if cur.row < 0 || cur.row >= len(t.Rows) || cur.col < 0 || cur.col >= t.Columns() {
		a.endCell(false)
		return
	}
	a.cell = nil
	a.cellInput = nil
	a.cellSeq++
	a.cellWritten = ""
	a.activateCursor(cur)
}

// renderedTableAt reports the table cell whose rendered grid covers the
// editor offset's line, when that table is shown as a block now. The editor
// caret can sit at a hidden table's boundary (a document starting with a
// table, or the caret after Escape): typing there edits the visible cell
// instead of hidden source bytes.
func (a *App) renderedTableAt(off int) (tableCursor, int, bool) {
	if a.parsed == nil {
		return tableCursor{}, 0, false
	}
	line := a.parsed.LineOf(off)
	blocks := a.st.Blocks()
	for idx, t := range a.parsed.Tables() {
		if t.First < 0 || t.Last < t.First || line < t.First || line > t.Last {
			continue
		}
		shown := false
		for _, b := range blocks {
			if b.Line == t.First && b.Label == "Table" {
				shown = true
				break
			}
		}
		if !shown {
			continue
		}
		row := 0
		for r, l := range t.RowLines {
			if l == line {
				row = r
				break
			}
		}
		col, start, ok := tableCellAtOffset(t, row, off)
		if !ok {
			continue
		}
		return tableCursor{table: idx, row: row, col: col}, start, true
	}
	return tableCursor{}, 0, false
}

// tableCellAtOffset picks the cell of row nearest off: the cell containing
// it, the first cell when off is before the row, or the last cell when off is
// after it. It also returns that cell's content start, for deciding whether
// typing goes at its start or its end.
func tableCellAtOffset(t markdown.Table, row, off int) (col, start int, ok bool) {
	for c := 0; c < t.Columns(); c++ {
		cell, valid := t.Cell(row, c)
		if !valid {
			continue
		}
		if !ok {
			col, start, ok = c, cell.Start, true
		}
		if off <= cell.Start || off <= cell.End {
			return c, cell.Start, true
		}
		col, start = c, cell.Start
	}
	return col, start, ok
}

// reparseDerived rebuilds the parse and outline from the buffer without
// touching the editor's installations. It is what an edit inside a table
// cell uses while the grid stays on screen.
func (a *App) reparseDerived() {
	doc := markdown.Parse(a.doc.Src())
	a.parsed = doc
	a.outline.Set(doc.Outline())
}

// cellSync is the effect that turns the field's signal into source edits. It
// runs on the UI thread.
func (a *App) cellSync(text string) {
	if a.cell == nil || text == a.cellWritten {
		return
	}
	// The field keeps the text the user typed, caret and all; the source
	// gets its safe cell spelling (\| and <br>) through writeCellRange.
	a.writeCellRange(text)
}

// tableTab moves to the next or previous cell, wrapping across rows. Tab on
// the last cell appends a row, as Typora's newer versions do.
func (a *App) tableTab(cur tableCursor, delta int) {
	a.flushCell()
	tables := a.parsed.Tables()
	if cur.table < 0 || cur.table >= len(tables) {
		return
	}
	t := tables[cur.table]
	cols := t.Columns()
	rows := len(t.Rows)
	if cols == 0 || rows == 0 {
		return
	}
	linear := cur.row*cols + cur.col + delta
	if linear < 0 {
		linear = 0
	}
	if linear >= rows*cols {
		a.tableOp(cur, opAddRowEnd)
		return
	}
	next := tableCursor{table: cur.table, row: linear / cols, col: linear % cols}
	a.activateCursor(next)
}

// tableEnter moves to the cell below in the same column, adding a row when
// on the last row, as Typora's Enter does.
func (a *App) tableEnter(cur tableCursor) {
	a.flushCell()
	tables := a.parsed.Tables()
	if cur.table < 0 || cur.table >= len(tables) {
		return
	}
	t := tables[cur.table]
	if cur.row+1 >= len(t.Rows) {
		a.tableOp(cur, opAddRowBelowAndMove)
		return
	}
	next := tableCursor{table: cur.table, row: cur.row + 1, col: cur.col}
	a.activateCursor(next)
}

// Table operations requested by the toolbar, the context menu and keys.
const (
	opAddRowBelow uint8 = iota
	opAddRowAbove
	opAddRowEnd
	opAddRowBelowAndMove
	opAddColumnLeft
	opAddColumnRight
	opDeleteRow
	opDeleteColumn
	opDeleteTable
	opAlignNone
	opAlignLeft
	opAlignCenter
	opAlignRight
)

// tableOp applies one structural table edit to the source, then puts the
// active cell or the grid back in step with the new source.
func (a *App) tableOp(target tableCursor, op uint8) {
	if a.cell != nil && target.table == a.cell.table {
		// The field's latest text is part of the source before any edit on
		// top of it is computed.
		a.flushCell()
	}
	tables := a.parsed.Tables()
	if target.table < 0 || target.table >= len(tables) {
		return
	}
	t := tables[target.table]
	if t.Columns() == 0 || len(t.Rows) == 0 {
		return
	}
	row, col := target.row, target.col
	if row < 0 {
		row = len(t.Rows) - 1
	}
	if col < 0 || col >= t.Columns() {
		col = t.Columns() - 1
	}
	wasActive := a.cell != nil && a.cell.table == target.table
	active := wasActive && target.row >= 0 && target.col >= 0
	var edits []editor.Edit
	next := tableCursor{table: target.table, row: row, col: col}
	keep := active
	moveTo := false
	switch op {
	case opAddRowBelow:
		var newRow int
		var ok bool
		edits, newRow, ok = editing.InsertTableRow(a.parsed, t, row, true)
		if !ok {
			return
		}
		if active {
			// The active cell's content stays where it is; the new row is
			// below it.
			next.row = row
		} else {
			next.row = newRow
		}
		next.col = col
		keep = active
	case opAddRowEnd:
		edits, next.row, _ = editing.InsertTableRow(a.parsed, t, len(t.Rows)-1, true)
		next.col = 0
		keep = true
		moveTo = true
	case opAddRowBelowAndMove:
		var newRow int
		var ok bool
		edits, newRow, ok = editing.InsertTableRow(a.parsed, t, row, true)
		if !ok {
			return
		}
		next.row = newRow
		next.col = col
		keep = true
		moveTo = true
	case opAddRowAbove:
		var newRow int
		var ok bool
		edits, newRow, ok = editing.InsertTableRow(a.parsed, t, row, false)
		if !ok {
			return
		}
		if active && newRow <= row {
			next.row = row + 1
		} else {
			next.row = newRow
		}
		next.col = col
		keep = active
	case opAddColumnLeft:
		var newCol int
		var ok bool
		edits, newCol, ok = editing.InsertTableColumn(a.parsed, t, col, false)
		if !ok {
			return
		}
		next.col = newCol
		if active && col >= newCol {
			next.col = col + 1
		}
		keep = active
	case opAddColumnRight:
		var newCol int
		var ok bool
		edits, newCol, ok = editing.InsertTableColumn(a.parsed, t, col, true)
		if !ok {
			return
		}
		next.col = newCol
		if active && col >= newCol {
			next.col = col
		}
		keep = active
	case opDeleteRow:
		var ok bool
		edits, ok = editing.DeleteTableRow(a.parsed, t, row)
		if !ok {
			return
		}
		if active {
			next.row = min(row, len(t.Rows)-2)
			next.col = col
		}
		keep = active
	case opDeleteColumn:
		var ok bool
		edits, ok = editing.DeleteTableColumn(a.parsed, t, col)
		if !ok {
			return
		}
		if active {
			next.col = min(col, t.Columns()-2)
			next.row = row
		}
		keep = active
	case opDeleteTable:
		var ok bool
		edits, ok = editing.DeleteTable(a.parsed, t)
		if !ok {
			return
		}
		keep = false
	case opAlignNone, opAlignLeft, opAlignCenter, opAlignRight:
		align := markdown.AlignNone
		switch op {
		case opAlignLeft:
			align = markdown.AlignLeft
		case opAlignCenter:
			align = markdown.AlignCenter
		case opAlignRight:
			align = markdown.AlignRight
		}
		var ok bool
		edits, ok = editing.SetTableColumnAlign(a.parsed, t, col, align)
		if !ok {
			return
		}
		keep = active
	default:
		return
	}
	if len(edits) == 0 {
		return
	}
	// Edits' offsets are in the source before any of them; applying the
	// later ones first keeps the earlier offsets valid.
	sort.SliceStable(edits, func(i, j int) bool { return edits[i].Start > edits[j].Start })
	a.doc.Buffer().Transact(func() {
		for _, e := range edits {
			a.doc.Replace(e.Start, e.End, e.Text)
		}
	})
	a.reparseDerived()
	if op == opDeleteTable || !keep {
		if a.cell != nil {
			a.cell = nil
			a.cellInput = nil
			a.cellSeq++
			a.cellWritten = ""
		}
		a.Apply()
		if moveTo {
			a.activateCursor(next)
		}
		return
	}
	if keep {
		a.activateCursor(next)
		return
	}
	a.Apply()
}

// tableUndo runs the buffer's undo or redo while a cell has the keyboard,
// keeping one undo history for table edits and typing alike.
func (a *App) tableUndo(redo bool) {
	a.flushCell()
	buf := a.doc.Buffer()
	if redo {
		buf.Redo()
	} else {
		buf.Undo()
	}
	a.reparseDerived()
	tables := a.parsed.Tables()
	if a.cell == nil || a.cell.table < 0 || a.cell.table >= len(tables) {
		a.endCell(false)
		return
	}
	t := tables[a.cell.table]
	if len(t.Rows) == 0 || t.Columns() == 0 {
		a.endCell(false)
		return
	}
	row := min(max(a.cell.row, 0), len(t.Rows)-1)
	col := min(max(a.cell.col, 0), t.Columns()-1)
	cur := tableCursor{table: a.cell.table, row: row, col: col}
	// The field's internal history is stale after a buffer undo; rebuild
	// the cell's field from the new source.
	a.cell = nil
	a.cellInput = nil
	a.cellSeq++
	a.cellWritten = ""
	a.activateCursor(cur)
}

// tableMenu builds the context menu of a table cell, Typora's column,
// row, alignment and delete commands.
func (a *App) tableMenu(m *ui.Menu, cur tableCursor) {
	tables := a.parsed.Tables()
	if cur.table < 0 || cur.table >= len(tables) {
		return
	}
	t := tables[cur.table]
	rowOK := cur.row >= 0 && cur.row < len(t.Rows)
	colOK := cur.col >= 0 && cur.col < t.Columns()
	m.Item("Insert row above").Disabled(!rowOK || cur.row == 0).OnClick(func() {
		a.tableOp(cur, opAddRowAbove)
	})
	m.Item("Insert row below").Shortcut(ui.Cmd, ui.KeyEnter).Disabled(!rowOK).OnClick(func() {
		a.tableOp(cur, opAddRowBelow)
	})
	m.Item("Insert column left").Disabled(!colOK).OnClick(func() {
		a.tableOp(cur, opAddColumnLeft)
	})
	m.Item("Insert column right").Disabled(!colOK).OnClick(func() {
		a.tableOp(cur, opAddColumnRight)
	})
	m.Separator()
	m.Item("Delete row").Shortcut(ui.Cmd|ui.Shift, ui.KeyBackspace).
		Disabled(cur.row <= 0 || len(t.Rows) <= 2).OnClick(func() {
		a.tableOp(cur, opDeleteRow)
	})
	m.Item("Delete column").Disabled(t.Columns() <= 1 || !colOK).OnClick(func() {
		a.tableOp(cur, opDeleteColumn)
	})
	m.Separator()
	m.Submenu("Alignment", func(sub *ui.Menu) {
		if !colOK {
			return
		}
		align := t.Align[cur.col]
		add := func(label string, want markdown.Align, op uint8) {
			sub.Item(label).Radio(align == want).OnClick(func() { a.tableOp(cur, op) })
		}
		add("Default", markdown.AlignNone, opAlignNone)
		add("Left", markdown.AlignLeft, opAlignLeft)
		add("Center", markdown.AlignCenter, opAlignCenter)
		add("Right", markdown.AlignRight, opAlignRight)
	})
	m.Separator()
	m.Item("Delete table").OnClick(func() {
		a.tableOp(cur, opDeleteTable)
	})
}
