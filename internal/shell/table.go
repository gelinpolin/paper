package shell

import (
	"math"
	"sort"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/editing"
	"github.com/gelinpolin/paper/internal/markdown"
	"github.com/gelinpolin/paper/internal/projection"
)

// tableCursor names a cell being edited: the table's index among the parsed
// tables, its row (0 is the header) and its column.
type tableCursor struct {
	table, row, col int
}

// tableSelection is an inclusive rectangle of table cells selected from a
// shift-click, a pointer drag or keyboard navigation. It is valid only for
// the source version it was made on and only while no cell is being edited.
// Selections started by the shell also track the main editor selection they
// were made beside, so moving the document selection drops the grid selection.
type tableSelection struct {
	table         int
	anchor, focus tableCursor
	version       uint64
	trackEditor   bool
	editorSel     editor.Selection
}

func (s *tableSelection) bounds() (r0, c0, r1, c1 int) {
	if s == nil {
		return 0, 0, -1, -1
	}
	r0, r1 = min(s.anchor.row, s.focus.row), max(s.anchor.row, s.focus.row)
	c0, c1 = min(s.anchor.col, s.focus.col), max(s.anchor.col, s.focus.col)
	return
}

const (
	// tableRowHeight, tableToolbarHeight and tableMaxGridHeight shape the
	// table block: the same row/toolbar estimate as before, with a tall grid
	// clamped to a scrolling viewport instead of growing without bound.
	tableRowHeight     = 28
	tableToolbarHeight = 38
	tableMaxGridHeight = 10 * tableRowHeight
	// The row-handle gutter keeps the reorder grip out of the first cell;
	// columns have a minimum width so a narrow window scrolls horizontally
	// instead of crushing every column, and a sane maximum for dragging.
	tableGutterWidth    float32 = 18
	tableMinColumnWidth float32 = 88
	tableMaxColumnWidth float32 = 1200
)

// tableBlockHeight returns the table block's initial height estimate: rows
// at tableRowHeight plus the fixed toolbar. A collapsed tall table clamps to
// the scrolling grid viewport; an expanded table keeps its full estimate and
// lets the editor measure the real content height.
func tableBlockHeight(t markdown.Table, expanded bool) float32 {
	grid := float32(len(t.Rows) * tableRowHeight)
	if !expanded && grid > tableMaxGridHeight {
		grid = tableMaxGridHeight
	}
	return grid + tableToolbarHeight
}

var (
	tableWrap    = s.Of(s.Width(s.Fill), s.Direction(s.Vertical))
	tableToolbar = s.Of(s.Direction(s.Horizontal), s.Gap(4), s.Padding(2, 0), s.Align(s.Center))
	tableTool    = s.Of(s.FontSize(11), s.Padding(2, 6), s.Radius(4), s.Cursor(s.CursorPointer),
		s.TextColor(s.Palette.TextMuted), s.Background(s.Palette.Background),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
		ui.Animate(quickTransition))
	tableToolMuted = s.Of(tableTool, s.Opacity(0.4))
	tableGrid      = s.Of(s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Radius(6), s.Background(s.Palette.Background))
	tableScrollBox = s.Of(s.Width(s.Fill), s.MaxHeight(tableMaxGridHeight), s.Direction(s.Vertical),
		s.Overflow(s.ScrollBoth))
	// tableScrollBoxExpanded drops the vertical clamp so every row shows and
	// the block grows with its content; a wide table still scrolls sideways.
	tableScrollBoxExpanded = s.Of(s.Width(s.Fill), s.Direction(s.Vertical), s.Overflow(s.ScrollX))
	tableRow               = s.Of(s.Direction(s.Horizontal), s.Align(s.Stretch), s.MinHeight(tableRowHeight),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border))
	tableHeaderRow = s.Of(tableRow, s.Background(s.Palette.Surface))
	tableCellStyle = s.Of(s.MinWidth(0), s.Padding(5, 9), s.FontSize(documentFontSize),
		s.Align(s.Center), s.Justify(s.Start))
	tableHeaderCellStyle = s.Of(tableCellStyle, s.Position(s.Relative), s.PaddingLeft(18))
	tableGutter          = s.Of(s.Width(tableGutterWidth), s.Height(s.Fill), s.AlignSelf(s.Stretch))
	tableRowGrip         = s.Of(tableGutter, s.Align(s.Center), s.Justify(s.Center),
		s.Cursor(s.CursorGrab), s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
		ui.Animate(quickTransition))
	tableColumnGrip = s.Of(s.Position(s.Absolute), s.Left(3), s.Top(0), s.Bottom(0), s.Width(12),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center),
		s.Cursor(s.CursorGrab), s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
		ui.Animate(quickTransition))
	tableColumnResize = s.Of(s.Position(s.Absolute), s.Right(0), s.Top(5), s.Bottom(5), s.Width(7),
		s.Cursor(s.CursorResizeEW), s.Background(s.Palette.Border), s.Hover(s.Background(s.Palette.Accent)),
		ui.Animate(quickTransition))
	tableGripText = s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
)

// tableCellStyleFor is the inactive table cell style at document body size
// base; headings, code and scripts inside cells scale from the same size.
func tableCellStyleFor(base float32) s.Attr {
	if base <= 0 {
		base = documentFontSize
	}
	return s.Of(tableCellStyle, s.FontSize(base))
}

// drawTable draws one table block. Inactive cells show their inline Markdown
// rendered, wrapping and honouring canonical <br> breaks; the active cell is
// an embedded projected editor, so clicking a cell never turns the whole table
// back into source. Rows grow with their tallest cell and the table block is
// measured from its content (up to tableMaxGridHeight, then the grid scrolls).
// Columns use derived widths so a narrow window scrolls inside the block and
// the header's drag handles reorder rows/columns or resize columns without
// rewriting the source for a resize.
func (a *App) drawTable(e ui.Element, t markdown.Table, index int, active *tableCursor, seq uint64) {
	bodySize := a.bodyFontSize()
	layout := a.tableLayoutFor(t)
	expanded := a.tableExpandedAt(t.First)
	gridWidth := func() float32 {
		a.tableLayoutEpoch.Get()
		return tableContentWidth(layout.widths)
	}
	cellWidth := func(col int) float32 {
		a.tableLayoutEpoch.Get()
		if col < 0 || col >= len(layout.widths) {
			return tableMinColumnWidth
		}
		return layout.widths[col]
	}
	e.Children(func() {
		ui.Column().Style(tableWrap).Children(func() {
			a.drawTableToolbar(t, index, active)
			drawGrid := func() {
				ui.Column().Style(s.Of(tableGrid, s.Width(gridWidth))).Role(ui.RoleTable).Label(a.t("Table")).Children(func() {
					for r, cells := range t.Rows {
						lineStyle := tableRow
						if r == 0 && t.Header {
							lineStyle = tableHeaderRow
						}
						row := r
						ui.Row().Style(s.Of(lineStyle, s.Width(gridWidth))).Role(ui.RoleRow).Children(func() {
							if row > 0 {
								a.drawTableRowHandle(index, row)
							} else {
								ui.Box().Style(tableGutter)
							}
							for c := range cells {
								col := c
								style := s.Of(tableCellStyleFor(bodySize),
									s.Width(func() float32 { return cellWidth(col) }), s.NoShrink(true))
								if col == t.Columns()-1 {
									style = s.Of(style, s.BorderWidth(0))
								} else {
									style = s.Of(style, s.BorderWidth(0, 1, 0, 0), s.BorderColor(s.Palette.Border))
								}
								headerCell := row == 0 && t.Header
								if headerCell {
									// tableHeaderCellStyle carries the default cell font
									// size, so restore the live body size after it.
									style = s.Of(style, s.FontWeight(s.Bold), tableHeaderCellStyle, s.FontSize(bodySize))
								}
								style = s.Of(style, cellAlign(t, col))
								cur := tableCursor{table: index, row: row, col: col}
								if active != nil && *active == cur {
									a.drawTableCellInput(style, cur)
									continue
								}
								var spans []ui.Span
								var pieces []cellPiece
								hasImageCell := false
								if cl, ok := t.Cell(row, col); ok {
									raw := a.doc.Src()[cl.Start:cl.End]
									if cellMayHaveImage(raw) {
										if ps, n := cellPiecesWithImagesColor(raw, a.defsText, bodySize, a.linkColor()); n > 0 {
											pieces, hasImageCell = ps, true
										}
									}
									if !hasImageCell {
										spans = cellSpansWithDefsColor(raw, a.defsText, bodySize, a.linkColor())
									}
								}
								display := spansDisplayText(spans)
								if hasImageCell {
									display = cellPiecesDisplayText(pieces)
								}
								role := ui.RoleCell
								if headerCell {
									role = ui.RoleColumnHeader
								}
								label := display
								if label == "" {
									label = a.t("Empty cell")
								}
								if a.cellInSelection(index, row, col) {
									style = s.Of(style, s.Background(s.Palette.SurfacePressed))
								}
								box := ui.Box().Style(style).Role(role).Label(label).KeepFocus().
									OnPointer(func(ev ui.PointerEvent) { a.cellPointer(cur, ev) }).
									OnClick(func() {
										if a.suppressCellClick {
											a.suppressCellClick = false
											return
										}
										a.tableSel = nil
										a.beginCell(cur)
									}).
									OnHover(func(in bool) { a.cellHover(cur, in) }).
									ContextMenu(func(m *ui.Menu) { menuMotion(m); a.tableMenu(m, cur) })
								box = box.Children(func() {
									if headerCell {
										a.drawTableColumnGrip(index, col)
									}
									if hasImageCell {
										maxWidth := func() float32 {
											return tableCellContentWidth(cellWidth(col), headerCell, col == t.Columns()-1)
										}
										a.drawCellPieces(pieces, maxWidth)
									} else if len(spans) == 0 {
										ui.Text(display).Style(s.FontSize(bodySize), s.Width(s.Fill))
									} else {
										ui.RichText(func() {
											ui.Spans(spans)
										}).Style(s.FontSize(bodySize), s.Width(s.Fill))
									}
									if headerCell {
										a.drawTableColumnResize(index, col)
									}
								})
								if a.tableCells == nil {
									a.tableCells = make(map[tableCursor]ui.Element)
								}
								a.tableCells[cur] = box
							}
						})
					}
				})
			}
			scroll := a.tableScrollFor(t.First)
			scrollStyle := tableScrollBox
			if expanded {
				scrollStyle = tableScrollBoxExpanded
			}
			view := ui.Box().TrackScroll(scroll).Role(ui.RoleScroll).Style(scrollStyle)
			view.Children(drawGrid)
			if a.tableViews == nil {
				a.tableViews = make(map[int]ui.Element)
			}
			a.tableViews[t.First] = view
		})
	})
}

// tableColumnLayout is one table's derived column widths. custom records
// whether the user dragged a column border: until then the widths follow the
// editor column width on every rebuild, and after that they stay as set.
type tableColumnLayout struct {
	custom bool
	widths []float32
}

type tableDragKind uint8

const (
	tableDragNone tableDragKind = iota
	tableDragRow
	tableDragColumn
	tableDragResize
)

// tableDragState is the active pointer gesture on a table handle. It never
// lives across a frame rebuild: the drag's press and release stay on the same
// handle element, and column resizing bumps tableLayoutEpoch reactively.
type tableDragState struct {
	kind       tableDragKind
	table      int
	from       int
	target     int
	start      ui.Point
	startWidth float32
	layout     *tableColumnLayout
}

// editorContentWidth is the width MyGo lays blocks out in: the editor box
// less the text origin, the scrollbar track (10 DIPs unless hidden) and the
// 4 DIP trailing inset of the editor's textWidth.
func (a *App) editorContentWidth() float32 {
	w := a.editor.Size().Peek().Width
	if w <= 0 {
		return 0
	}
	track := float32(10)
	if a.st.NoScrollbars {
		track = 0
	}
	if cw := w - a.st.TextX() - track - 4; cw > 0 {
		return cw
	}
	return 0
}

// tableAvailableWidth is the editor column width, with a stable fallback
// before the first layout.
func (a *App) tableAvailableWidth() float32 {
	if w := a.editorContentWidth(); w > 0 {
		return w
	}
	return 600
}

// tableDefaultWidths divides the editor column (less the row-handle gutter)
// equally, never below tableMinColumnWidth: a table with more columns than
// fit therefore grows past the column and scrolls horizontally.
func (a *App) tableDefaultWidths(cols int) []float32 {
	if cols <= 0 {
		return nil
	}
	inner := a.tableAvailableWidth() - tableGutterWidth
	if inner < 1 {
		inner = 1
	}
	w := inner / float32(cols)
	if w < tableMinColumnWidth {
		w = tableMinColumnWidth
	}
	out := make([]float32, cols)
	for i := range out {
		out[i] = w
	}
	return out
}

// tableLayoutFor returns a table's derived layout, creating or auto-fitting
// the default equal widths until a user resize pins custom ones.
func (a *App) tableLayoutFor(t markdown.Table) *tableColumnLayout {
	cols := t.Columns()
	if a.tableWidths == nil {
		a.tableWidths = make(map[int]*tableColumnLayout)
	}
	l := a.tableWidths[t.First]
	if l == nil || len(l.widths) != cols {
		l = &tableColumnLayout{widths: a.tableDefaultWidths(cols)}
		a.tableWidths[t.First] = l
		return l
	}
	if !l.custom {
		want := a.tableDefaultWidths(cols)
		for i := range want {
			l.widths[i] = want[i]
		}
	}
	return l
}

func tableContentWidth(widths []float32) float32 {
	total := tableGutterWidth
	for _, w := range widths {
		total += w
	}
	return total
}

func (a *App) bumpTableLayout() {
	if a.tableLayoutEpoch != nil {
		a.tableLayoutEpoch.Set(a.tableLayoutEpoch.Peek() + 1)
	}
	if a.mounted {
		// Wrapped cell heights change with the widths; let the editor measure
		// the block's new content height and move the lines below it.
		a.editor.Relayout()
	}
}

// drawTableRowHandle puts the row-reorder grip in the header-less gutter of
// each body row. It takes the press itself, so the cell beside it never
// begins editing.
func (a *App) drawTableRowHandle(tableIndex, row int) {
	cur := tableCursor{table: tableIndex, row: row}
	ui.Box().Style(tableRowGrip).Role(ui.RoleButton).
		Label(a.tf("Move row %d", row+1)).
		Tooltip(a.tf("Drag to move row %d", row+1)).
		OnHover(func(in bool) { a.cellHover(cur, in) }).
		OnPointer(func(ev ui.PointerEvent) { a.tableDragPointer(ev, tableDragRow, tableIndex, row) }).
		Children(func() { ui.Text("⋮").Style(tableGripText) })
}

// drawTableColumnGrip is the header grip that drags a column to a new index.
func (a *App) drawTableColumnGrip(tableIndex, col int) {
	cur := tableCursor{table: tableIndex, row: 0, col: col}
	ui.Box().Style(tableColumnGrip).Role(ui.RoleButton).
		Label(a.tf("Move column %d", col+1)).
		Tooltip(a.tf("Drag to move column %d", col+1)).
		OnHover(func(in bool) { a.cellHover(cur, in) }).
		OnPointer(func(ev ui.PointerEvent) { a.tableDragPointer(ev, tableDragColumn, tableIndex, col) }).
		Children(func() { ui.Text("⋮").Style(tableGripText) })
}

// drawTableColumnResize is the header border grip that changes a column's
// derived width without touching the Markdown source.
func (a *App) drawTableColumnResize(tableIndex, col int) {
	cur := tableCursor{table: tableIndex, row: 0, col: col}
	ui.Box().Style(tableColumnResize).Role(ui.RoleButton).
		Label(a.tf("Resize column %d", col+1)).
		Tooltip(a.tf("Drag to resize column %d", col+1)).
		OnHover(func(in bool) { a.cellHover(cur, in) }).
		OnPointer(func(ev ui.PointerEvent) { a.tableDragPointer(ev, tableDragResize, tableIndex, col) })
}

// tableDragPointer handles a row/column reorder or column resize gesture.
// Reorder edits the source only on release, as one undo step; resize updates
// the derived layout reactively while dragging and never edits the source.
func (a *App) tableDragPointer(ev ui.PointerEvent, kind tableDragKind, tableIndex, index int) {
	if ev.Button != 0 {
		return
	}
	switch ev.Kind {
	case ui.PointerPress:
		if a.parsed == nil || tableIndex < 0 || tableIndex >= len(a.parsed.Tables()) {
			return
		}
		t := a.parsed.Tables()[tableIndex]
		layout := a.tableLayoutFor(t)
		if index < 0 {
			return
		}
		startWidth := float32(0)
		switch kind {
		case tableDragRow:
			if index < 1 || index >= len(t.Rows) {
				return
			}
		case tableDragColumn, tableDragResize:
			if index >= t.Columns() || index >= len(layout.widths) {
				return
			}
			startWidth = layout.widths[index]
		default:
			return
		}
		a.tableDrag = tableDragState{
			kind: kind, table: tableIndex, from: index, target: index,
			start: ev.Window, startWidth: startWidth, layout: layout,
		}
	case ui.PointerMove:
		d := &a.tableDrag
		if d.kind == tableDragNone || d.table != tableIndex || d.from != index || a.parsed == nil {
			return
		}
		if tableIndex >= len(a.parsed.Tables()) {
			return
		}
		t := a.parsed.Tables()[tableIndex]
		dx := ev.Window.X - d.start.X
		switch d.kind {
		case tableDragRow:
			if len(t.Rows) <= 2 {
				return
			}
			target, ok := a.tableRowAtY(tableIndex, ev.Window.Y)
			if !ok {
				return
			}
			d.target = min(max(target, 1), len(t.Rows)-1)
		case tableDragColumn:
			if d.layout == nil || len(d.layout.widths) <= 1 {
				return
			}
			d.target = tableColumnDropIndex(d.layout.widths, d.from, dx)
		case tableDragResize:
			if d.layout == nil || d.from >= len(d.layout.widths) {
				return
			}
			w := d.startWidth + dx
			if w < tableMinColumnWidth {
				w = tableMinColumnWidth
			}
			if w > tableMaxColumnWidth {
				w = tableMaxColumnWidth
			}
			if w != d.layout.widths[d.from] {
				d.layout.widths[d.from] = w
				d.layout.custom = true
				a.bumpTableLayout()
			}
		}
	case ui.PointerRelease:
		d := a.tableDrag
		if d.kind == tableDragNone || d.table != tableIndex || d.from != index {
			return
		}
		a.tableDrag = tableDragState{}
		switch d.kind {
		case tableDragRow, tableDragColumn:
			if d.target != d.from {
				a.applyTableDragMove(d)
			}
		case tableDragResize:
			if d.layout != nil {
				d.layout.custom = true
			}
		}
	case ui.PointerCancel:
		d := a.tableDrag
		a.tableDrag = tableDragState{}
		if d.kind == tableDragResize && d.layout != nil && d.from < len(d.layout.widths) &&
			d.layout.widths[d.from] != d.startWidth {
			d.layout.widths[d.from] = d.startWidth
			a.bumpTableLayout()
		}
	}
}

// tableRowAtY maps a window Y to the body row whose rendered box holds it,
// using the laid-out cell bounds so rows of different heights reorder
// predictably. A point above the body rows resolves to the first body row and
// one below them to the last.
func (a *App) tableRowAtY(tableIndex int, y float32) (int, bool) {
	type span struct{ top, bottom float32 }
	bounds := make(map[int]span)
	for cur, el := range a.tableCells {
		if cur.table != tableIndex || cur.row < 1 || !el.Valid() {
			continue
		}
		r := el.Bounds()
		if s, ok := bounds[cur.row]; ok {
			s.top, s.bottom = min(s.top, r.Y), max(s.bottom, r.Y+r.H)
			bounds[cur.row] = s
		} else {
			bounds[cur.row] = span{r.Y, r.Y + r.H}
		}
	}
	if len(bounds) == 0 {
		return 0, false
	}
	bestRow, bestDist := 0, float32(math.MaxFloat32)
	for row, s := range bounds {
		if y >= s.top && y < s.bottom {
			return row, true
		}
		center := (s.top + s.bottom) / 2
		dist := y - center
		if dist < 0 {
			dist = -dist
		}
		if dist < bestDist || (dist == bestDist && row < bestRow) {
			bestRow, bestDist = row, dist
		}
	}
	return bestRow, bestRow > 0
}

// tableColumnDropIndex maps the dragged column's centre, shifted by dx, to
// the nearest column centre in the current widths.
func tableColumnDropIndex(widths []float32, from int, dx float32) int {
	if len(widths) == 0 || from < 0 || from >= len(widths) {
		return from
	}
	centres := make([]float32, len(widths))
	acc := float32(0)
	for i, w := range widths {
		centres[i] = acc + w/2
		acc += w
	}
	want := centres[from] + dx
	best, bestDist := from, float32(math.MaxFloat32)
	for i, c := range centres {
		d := want - c
		if d < 0 {
			d = -d
		}
		if d < bestDist {
			best, bestDist = i, d
		}
	}
	return best
}

// applyTableDragMove commits a row or column reorder to the source as one
// buffer transaction (one undo step), keeping custom column widths attached
// to the moved column.
func (a *App) applyTableDragMove(d tableDragState) {
	if a.cell != nil {
		a.endCell(false)
	}
	if a.parsed == nil || d.table < 0 || d.table >= len(a.parsed.Tables()) {
		return
	}
	t := a.parsed.Tables()[d.table]
	var edits []editor.Edit
	var ok bool
	switch d.kind {
	case tableDragRow:
		edits, ok = editing.MoveTableRow(a.parsed, t, d.from, d.target)
	case tableDragColumn:
		edits, ok = editing.MoveTableColumn(a.parsed, t, d.from, d.target)
	default:
		return
	}
	if !ok || len(edits) == 0 {
		return
	}
	if d.kind == tableDragColumn && d.layout != nil && len(d.layout.widths) == t.Columns() {
		moved := append([]float32(nil), d.layout.widths...)
		w := moved[d.from]
		if d.target < d.from {
			copy(moved[d.target+1:d.from+1], moved[d.target:d.from])
		} else {
			copy(moved[d.from:d.target], moved[d.from+1:d.target+1])
		}
		moved[d.target] = w
		d.layout.widths = moved
	}
	sort.SliceStable(edits, func(i, j int) bool { return edits[i].Start > edits[j].Start })
	a.doc.Buffer().Transact(func() {
		for _, e := range edits {
			a.doc.Buffer().Edit(e)
		}
	})
	a.reparseDerived()
	a.tableSel = nil
	a.Apply()
	a.bumpTableLayout()
	if a.mounted {
		a.editor.Focus()
	}
	a.wakeTypewriter()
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

// drawTableCellInput places the active cell's small editor in the grid. The
// editor carries the same inline projection as the document: Markdown markers
// stay hidden outside the caret and styled runs show bold, italic and code,
// so the cell renders while it is edited.
func (a *App) drawTableCellInput(style s.Attr, cur tableCursor) {
	st := a.cellState
	if st == nil {
		return
	}
	view := editor.View(st)
	view.Style(s.Of(style, s.MinHeight(0)))
	view.OnHover(func(in bool) { a.cellHover(cur, in) })
	a.cellView = view
	if a.mounted && a.cellFocusPending {
		view.Focus()
		a.cellFocusPending = false
	}
}

// cellFaces styles the runs of an active cell's lines, through the same token
// pipeline the document editor uses.
type cellFaces struct{ a *App }

func (f *cellFaces) Edit(editor.Snapshot, editor.Snapshot, []editor.Change) {}

func (f *cellFaces) Highlight(int, time.Duration) bool { return true }

func (f *cellFaces) Tokens(i int, text string, dst []editor.Token) ([]editor.Token, bool) {
	if i < 0 || i >= len(f.a.cellRuns) {
		return dst[:0], true
	}
	return tokenRuns(dst[:0], text, f.a.cellRuns[i]), true
}

const cellPrefix = "x "

func cellLineStarts(text string) []int {
	starts := []int{0}
	for i := 0; i < len(text); i++ {
		if text[i] == '\n' {
			starts = append(starts, i+1)
		}
	}
	return starts
}

func cellLineEnd(text string, starts []int, line int) int {
	if line+1 < len(starts) {
		return starts[line+1] - 1
	}
	return len(text)
}

// cellSynthetic makes an inline-only source for a cell: every local line gets
// a word-boundary prefix, so lines after a <br> cannot start a heading, list,
// quote, rule, fence or table. It returns the synthetic text, local line
// starts and synthetic line starts, for mapping offsets back.
func cellSynthetic(text string) (string, []int, []int) {
	starts := cellLineStarts(text)
	synthStarts := make([]int, len(starts))
	var b strings.Builder
	for i, start := range starts {
		if i > 0 {
			b.WriteByte('\n')
		}
		synthStarts[i] = b.Len()
		b.WriteString(cellPrefix)
		b.WriteString(text[start:cellLineEnd(text, starts, i)])
	}
	return b.String(), starts, synthStarts
}

func cellToSynth(off int, text string, starts, synthStarts []int) int {
	off = max(0, min(off, len(text)))
	line := sort.Search(len(starts), func(i int) bool { return starts[i] > off }) - 1
	if line < 0 {
		line = 0
	}
	end := cellLineEnd(text, starts, line)
	if off > end {
		off = end
	}
	return synthStarts[line] + len(cellPrefix) + off - starts[line]
}

func cellToLocal(off int, text string, starts, synthStarts []int) int {
	if off <= 0 {
		return 0
	}
	line := sort.Search(len(synthStarts), func(i int) bool { return synthStarts[i] > off }) - 1
	if line < 0 {
		line = 0
	}
	end := cellLineEnd(text, starts, line)
	contentStart := synthStarts[line] + len(cellPrefix)
	contentEnd := contentStart + end - starts[line]
	switch {
	case off <= contentStart:
		return starts[line]
	case off >= contentEnd:
		return end
	default:
		return starts[line] + off - contentStart
	}
}

// cellEscapeReplacements hides the backslash of an odd run before a pipe, so
// a source-escaped `\|` displays as the pipe it stands for while the local
// text keeps the source spelling. The editor's own projection does not decode
// backslash escapes in table cells.
func cellEscapeReplacements(text string) []editor.Replacement {
	var out []editor.Replacement
	for i := 0; i < len(text); i++ {
		if text[i] != '|' {
			continue
		}
		slashes := 0
		for j := i - 1; j >= 0 && text[j] == '\\'; j-- {
			slashes++
		}
		if slashes > 0 {
			out = append(out, editor.Replacement{Start: i - 1, End: i})
		}
	}
	return out
}

// cellProjection projects a cell's inline text. Every local line is prefixed
// with a word boundary so GFM block constructs stay out of a cell even after
// a <br> line break, while inline strong, emphasis, code, links, entities and
// inline HTML parse as they do in a table cell. Offsets are mapped back to the
// local text and runs are split per line.
func cellProjection(text string, sels []projection.Selection) ([]editor.Replacement, [][]projection.Run) {
	rs, runs, _ := cellProjectionWithDefs(text, "", sels)
	return rs, runs
}

// cellProjectionWithDefs is cellProjection with the document's reference
// definitions appended past a blank line, so a [text][ref] in a cell resolves
// and renders as the main editor shows it. Definitions lie after the cell's
// lines; their ranges map past the end of the local text and are skipped.
func cellProjectionWithDefs(text, defs string, sels []projection.Selection) ([]editor.Replacement, [][]projection.Run, []projection.Script) {
	return cellProjectionWithDefsBase(text, defs, sels, documentFontSize)
}

func cellProjectionWithDefsBase(text, defs string, sels []projection.Selection, baseFontSize float32) ([]editor.Replacement, [][]projection.Run, []projection.Script) {
	synth, starts, synthStarts := cellSynthetic(text)
	parseSrc := synth
	if defs != "" {
		parseSrc += "\n\n" + defs
	}
	doc := markdown.ParseFragment(parseSrc)
	shifted := make([]projection.Selection, len(sels))
	for i, s := range sels {
		// A caret resting at the cell's start or end (where activation puts
		// it) touches no inline construct: keep its markers hidden so a cell
		// that is entirely bold or code still renders in its active editor.
		if s.Anchor == s.Head && (s.Anchor == 0 || s.Anchor == len(text)) {
			line := 0
			if s.Anchor == len(text) && len(synthStarts) > 0 {
				line = len(synthStarts) - 1
			}
			off := synthStarts[line] + len(cellPrefix) - 1
			shifted[i] = projection.Selection{Anchor: off, Head: off}
			continue
		}
		shifted[i] = projection.Selection{
			Anchor: cellToSynth(s.Anchor, text, starts, synthStarts),
			Head:   cellToSynth(s.Head, text, starts, synthStarts),
		}
	}
	res := projection.Build(doc, shifted, projection.RevealSpan, baseFontSize)
	mathText := make(map[markdown.Range]bool, len(res.MathInline))
	for _, mi := range res.MathInline {
		mathText[markdown.Range{Start: mi.Start, End: mi.End}] = true
	}
	// A cell has its own image rendering (inactive cells) and raw-source
	// editing (active cells): drop the inline image replacement so the syntax
	// stays visible and available to the cell pieces.
	imageText := make(map[markdown.Range]bool, len(res.ImageInlines))
	for _, ii := range res.ImageInlines {
		imageText[markdown.Range{Start: ii.Start, End: ii.End}] = true
	}
	scriptText := make(map[markdown.Range]bool, len(res.Scripts))
	var localScripts []projection.Script
	for _, sc := range res.Scripts {
		start, end := cellToLocal(sc.Start, text, starts, synthStarts), cellToLocal(sc.End, text, starts, synthStarts)
		if end <= start {
			continue
		}
		scriptText[markdown.Range{Start: sc.Start, End: sc.End}] = true
		localScripts = append(localScripts, projection.Script{
			Start: start, End: end, Text: sc.Text, Super: sc.Super,
		})
	}
	rs := make([]editor.Replacement, 0, len(res.Replacements)+4)
	for _, r := range res.Replacements {
		start, end := cellToLocal(r.Start, text, starts, synthStarts), cellToLocal(r.End, text, starts, synthStarts)
		if end <= start {
			continue
		}
		if mathText[markdown.Range{Start: r.Start, End: r.End}] {
			// A table cell has no formula typesetting of its own; its source
			// stays readable and editable as written.
			continue
		}
		if imageText[markdown.Range{Start: r.Start, End: r.End}] {
			// Active cells edit image syntax as raw source, and inactive
			// cells cut the image range out of these same pieces.
			continue
		}
		if scriptText[markdown.Range{Start: r.Start, End: r.End}] {
			// A cell's active field has no measured object placement; it shows
			// the inner text (tags hidden) and inactive cells style the script
			// baseline from localScripts below.
			if idx := scriptAt(localScripts, start, end); idx >= 0 {
				rs = append(rs, editor.Replacement{Start: start, End: end, Text: localScripts[idx].Text})
			}
			continue
		}
		rs = append(rs, editor.Replacement{Start: start, End: end, Text: r.Text})
	}
	rs = append(rs, cellEscapeReplacements(text)...)
	sort.SliceStable(rs, func(i, j int) bool {
		if rs[i].Start != rs[j].Start {
			return rs[i].Start < rs[j].Start
		}
		return rs[i].End > rs[j].End
	})
	localRuns := make([]projection.Run, 0, len(res.Runs))
	for _, r := range res.Runs {
		start, end := cellToLocal(r.Start, text, starts, synthStarts), cellToLocal(r.End, text, starts, synthStarts)
		if end <= start {
			continue
		}
		localRuns = append(localRuns, projection.Run{Start: start, End: end, Style: r.Style})
	}
	return rs, lineRuns(markdown.ParseFragment(text), localRuns), localScripts
}

func scriptAt(scripts []projection.Script, start, end int) int {
	for i, sc := range scripts {
		if sc.Start == start && sc.End == end {
			return i
		}
	}
	return -1
}

// syncCellEditor writes the cell editor's text to the authoritative buffer and
// recomputes the cell's inline projection and faces. It runs on the UI thread.
func (a *App) syncCellEditor(st *editor.State) {
	if a.cell == nil || st == nil || st != a.cellState {
		return
	}
	text := st.Buffer.String()
	if text != a.cellWritten {
		a.writeCellRange(text)
	}
	sels := st.Selections()
	ps := make([]projection.Selection, 0, len(sels))
	for _, sel := range sels {
		ps = append(ps, projection.Selection{Anchor: sel.Anchor, Head: sel.Head})
	}
	rs, runs, _ := cellProjectionWithDefsBase(text, a.defsText, ps, a.bodyFontSize())
	a.cellRuns = runs
	st.SetReplacements(rs)
	st.Refresh()
	if a.mounted {
		// The active cell's wrapped or broken lines change its row height;
		// remeasure the block so the document below it moves with the grid.
		a.editor.Relayout()
	}
}

// cellRunStyle is the style of an inline run in a rendered (inactive) cell,
// matching the document editor's token faces. The faces compose: a run can be
// bold, italic and struck at once.
func cellRunStyle(style projection.Style) s.Attr {
	return cellRunStyleColor(style, linkColor())
}

func cellRunStyleColor(style projection.Style, link s.Color) s.Attr {
	var attrs []s.Attr
	if style&projection.Code != 0 {
		attrs = append(attrs, s.Font("monospace"))
	}
	if style&projection.Bold != 0 {
		attrs = append(attrs, s.FontWeight(s.Bold))
	}
	if style&projection.Italic != 0 {
		attrs = append(attrs, s.Italic(true))
	}
	if style&projection.Strikethrough != 0 {
		attrs = append(attrs, s.Strikethrough(true))
	}
	if style&projection.Underline != 0 {
		attrs = append(attrs, s.Underline(true))
	}
	if style&projection.Link != 0 {
		attrs = append(attrs, s.TextColor(link))
	}
	return s.Of(attrs...)
}

// cellSpans renders a cell's inline Markdown as styled spans for the grid.
// Canonical <br> breaks outside code spans become line breaks; the source
// stays authoritative, projection replacements hide markers and resolve
// entities, and runs style bold, italic, strikethrough, underline and code.
func cellSpans(text string) []ui.Span {
	return cellSpansWithDefs(text, "")
}

func cellSpansWithDefs(text, defs string) []ui.Span {
	return cellSpansWithDefsBase(text, defs, documentFontSize)
}

func cellSpansWithDefsBase(text, defs string, baseFontSize float32) []ui.Span {
	return cellSpansWithDefsColor(text, defs, baseFontSize, linkColor())
}

func cellSpansWithDefsColor(text, defs string, baseFontSize float32, link s.Color) []ui.Span {
	if baseFontSize <= 0 {
		baseFontSize = documentFontSize
	}
	local := decodeCellText(text)
	rs, lines, scripts := cellProjectionWithDefsBase(local, defs, nil, baseFontSize)
	starts := cellLineStarts(local)
	var spans []ui.Span
	for i, runs := range lines {
		if i >= len(starts) {
			break
		}
		if i > 0 {
			spans = append(spans, ui.Span{Text: "\n"})
		}
		spans = appendCellLineSpansColor(spans, local, starts[i], cellLineEnd(local, starts, i), runs, rs, scripts, baseFontSize, link)
	}
	return spans
}

// appendCellLineSpans appends the styled spans of one local cell line,
// clamped to [lineStart, lineEnd) so a replacement never bleeds across a
// <br> line break. Runs are relative to the line's first byte.
func appendCellLineSpans(dst []ui.Span, text string, lineStart, lineEnd int, runs []projection.Run, rs []editor.Replacement, scripts []projection.Script) []ui.Span {
	return appendCellLineSpansBase(dst, text, lineStart, lineEnd, runs, rs, scripts, documentFontSize)
}

func appendCellLineSpansBase(dst []ui.Span, text string, lineStart, lineEnd int, runs []projection.Run, rs []editor.Replacement, scripts []projection.Script, baseFontSize float32) []ui.Span {
	return appendCellLineSpansColor(dst, text, lineStart, lineEnd, runs, rs, scripts, baseFontSize, linkColor())
}

func appendCellLineSpansColor(dst []ui.Span, text string, lineStart, lineEnd int, runs []projection.Run, rs []editor.Replacement, scripts []projection.Script, baseFontSize float32, link s.Color) []ui.Span {
	if lineEnd <= lineStart {
		return dst
	}
	if baseFontSize <= 0 {
		baseFontSize = documentFontSize
	}
	styleAt := func(pos int) s.Attr {
		rel := pos - lineStart
		for _, run := range runs {
			if run.Start <= rel && rel < run.End {
				return cellRunStyleColor(run.Style, link)
			}
		}
		return s.Attr{}
	}
	add := func(text string, style s.Attr) {
		if text != "" {
			dst = append(dst, ui.Span{Text: text, Style: style})
		}
	}
	emitPlain := func(from, to int) {
		for from < to {
			rel := from - lineStart
			limit := to - lineStart
			next, style := limit, projection.Style(0)
			for _, run := range runs {
				if run.End <= rel {
					continue
				}
				if run.Start >= limit {
					break
				}
				if run.Start > rel {
					next = min(next, run.Start)
					break
				}
				style = run.Style
				next = min(next, run.End)
				break
			}
			if next <= rel {
				next = limit
			}
			at := min(lineStart+next, to)
			add(text[from:at], cellRunStyleColor(style, link))
			from = at
		}
	}
	at := lineStart
	for _, r := range rs {
		if r.End <= lineStart || r.Start >= lineEnd {
			continue
		}
		start := max(r.Start, lineStart)
		end := min(max(r.End, start), lineEnd)
		if start < at {
			continue
		}
		if start > at {
			emitPlain(at, start)
		}
		if r.Text != "" {
			st := styleAt(start)
			if idx := scriptAt(scripts, r.Start, r.End); idx >= 0 {
				size := baseFontSize * scriptSizeScale
				if scripts[idx].Super {
					st = s.Of(st, s.FontSize(size), s.BaselineShift(baseFontSize*scriptSuperShift))
				} else {
					st = s.Of(st, s.FontSize(size), s.BaselineShift(baseFontSize*scriptSubShift))
				}
			}
			add(r.Text, st)
		}
		at = max(at, end)
		if at >= lineEnd {
			break
		}
	}
	if at < lineEnd {
		emitPlain(at, lineEnd)
	}
	return dst
}

// spansDisplayText is the plain text the spans show, including the line
// breaks from canonical <br> tags, for cell labels and accessible names.
func spansDisplayText(spans []ui.Span) string {
	var b strings.Builder
	for _, sp := range spans {
		b.WriteString(sp.Text)
	}
	return b.String()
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
		tableToolButton(ui.Box(), a.t("Add row"), a.t("+ Row"), true, func() {
			a.tableOp(target, opAddRowBelow)
		})
		tableToolButton(ui.Box(), a.t("Add column"), a.t("+ Column"), true, func() {
			a.tableOp(target, opAddColumnRight)
		})
		tableToolButton(ui.Box(), a.t("Delete row"), a.t("Delete row"), canDeleteRow, func() {
			a.tableOp(target, opDeleteRow)
		})
		tableToolButton(ui.Box(), a.t("Delete column"), a.t("Delete column"), canDeleteCol, func() {
			a.tableOp(target, opDeleteColumn)
		})
		if a.tableExpandedAt(t.First) {
			tableToolButton(ui.Box(), a.t("Collapse table"), a.t("Collapse"), true, func() {
				a.toggleTableExpanded(t.First)
			})
		} else {
			tableToolButton(ui.Box(), a.t("Expand table"), a.t("Expand"), true, func() {
				a.toggleTableExpanded(t.First)
			})
		}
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

// cellInput handles the keys that move through the table or change it before
// the cell editor takes them. Typed text, IME, selection and ordinary caret
// keys stay in the editor.
func (a *App) cellInput(ev editor.InputEvent, cur tableCursor, seq uint64) bool {
	if a.cell == nil || a.cellSeq != seq || *a.cell != cur {
		return false
	}
	a.cancelScrollMotion()
	if a.handleShortcutKey(ev) {
		return true
	}
	switch ev.Kind {
	case editor.InputCommand:
		switch ev.Text {
		case "undo":
			a.tableUndo(false)
			return true
		case "redo":
			a.tableUndo(true)
			return true
		case "paste", "pasteAndMatchStyle":
			return a.pasteCell()
		case "cut":
			return a.cutCell()
		case "copy":
			return a.copyCell()
		case "selectAll":
			a.selectAllCell()
			return true
		case "delete":
			return a.deleteCell()
		}
	case editor.InputKeyDown:
		switch ev.Key {
		case ui.KeyTab:
			switch ev.Mods {
			case 0:
				a.tableTab(cur, 1)
				return true
			case ui.Shift:
				a.tableTab(cur, -1)
				return true
			}
		case ui.KeyEnter:
			switch ev.Mods {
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
			if ev.Mods == 0 {
				a.exitCellToTableSelection(cur)
				return true
			}
		case ui.KeyBackspace:
			if ev.Mods == ui.Cmd|ui.Shift || ev.Mods == ui.Ctrl|ui.Shift {
				a.tableOp(cur, opDeleteRow)
				return true
			}
		case ui.KeyZ:
			switch ev.Mods {
			case ui.Cmd:
				a.tableUndo(false)
				return true
			case ui.Cmd | ui.Shift:
				a.tableUndo(true)
				return true
			}
		case ui.KeyV:
			if ev.Mods == ui.Cmd {
				return a.pasteCell()
			}
		}
	}
	return false
}

// insertCellBreak inserts a line break at the active cell's caret. The editor
// holds the local break; SanitizeCellText writes it to the source as <br>.
func (a *App) insertCellBreak() {
	if a.cellState == nil {
		return
	}
	a.cellState.Insert("\n")
	a.syncCellEditor(a.cellState)
}

// pasteCell pastes plain text into the active cell, keeping a pasted line
// break in the cell and writing it to the source as <br>.
func (a *App) pasteCell() bool {
	if a.cellState == nil || a.ctx == nil {
		return false
	}
	text := a.ctx.Clipboard().Text()
	if text == "" {
		return false
	}
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	a.cellState.Insert(text)
	a.syncCellEditor(a.cellState)
	return true
}

// parseTableClipboard reads TSV (or any tab-separated lines) into rows
// without padding short rows. A missing trailing element means the clipboard
// did not provide that cell, while an explicit empty field is "". Line endings
// are normalized to LF and exactly one trailing newline is dropped, as a
// copied table adds; empty or newline-only text returns nil.
func parseTableClipboard(text string) [][]string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	text = strings.TrimSuffix(text, "\n")
	if text == "" {
		return nil
	}
	lines := strings.Split(text, "\n")
	rows := make([][]string, len(lines))
	for i, line := range lines {
		rows[i] = strings.Split(line, "\t")
	}
	return rows
}

// tableSelectionTSV returns the selected cell rectangle as tab-separated
// rows, using the parser's trimmed source text for each cell. It is the
// same spelling a whole-table rendered copy uses, so pasting it back keeps
// inline Markdown, <br> breaks and escaped pipes intact.
func (a *App) tableSelectionTSV() (string, bool) {
	if !a.tableSelectionValid() {
		return "", false
	}
	s := a.tableSel
	t := a.parsed.Tables()[s.table]
	r0, c0, r1, c1 := s.bounds()
	r0, c0 = max(r0, 0), max(c0, 0)
	r1, c1 = min(r1, len(t.Rows)-1), min(c1, t.Columns()-1)
	if r0 > r1 || c0 > c1 {
		return "", false
	}
	rows := make([]string, 0, r1-r0+1)
	for r := r0; r <= r1; r++ {
		cells := make([]string, 0, c1-c0+1)
		for c := c0; c <= c1; c++ {
			cell := ""
			if r < len(t.Rows) && c < len(t.Rows[r]) {
				cell = t.Rows[r][c]
			}
			cells = append(cells, cell)
		}
		rows = append(rows, strings.Join(cells, "\t"))
	}
	return strings.Join(rows, "\n"), true
}

// tableSelectionValid reports whether tableSel is a live selection for the
// current source version and an existing parsed table, while no cell is
// active.
func (a *App) tableSelectionValid() bool {
	s := a.tableSel
	if a.sourceMode || s == nil || a.cell != nil || s.version != a.doc.Version() {
		return false
	}
	if s.trackEditor && s.editorSel != a.st.Selection() {
		return false
	}
	if a.parsed == nil || s.table < 0 || s.table >= len(a.parsed.Tables()) {
		return false
	}
	return true
}

// dropStaleTableSelection clears a table selection that no longer names a
// table at the current source version, refreshing the view so no stale
// highlight remains. It reports whether a stale selection was dropped.
func (a *App) dropStaleTableSelection() bool {
	if a.tableSel == nil || a.tableSelectionValid() {
		return false
	}
	a.tableSel = nil
	a.Apply()
	a.wakeTypewriter()
	return true
}

// copyTableSelectionText writes the selected rectangle to the clipboard and
// reports whether it copied. Without a UI context it sets a visible failure
// status and leaves the clipboard and selection alone.
func (a *App) copyTableSelectionText() bool {
	if a.ctx == nil {
		a.status.Set(a.t("Copy failed: clipboard unavailable"))
		return false
	}
	text, ok := a.tableSelectionTSV()
	if !ok {
		a.status.Set(a.t("Copy failed"))
		return false
	}
	a.ctx.Clipboard().SetText(text)
	a.status.Set(a.t("Copied"))
	return true
}

// copyTableSelection puts the selected cell rectangle on the clipboard as
// TSV. It reports whether a live table selection handled the copy; a visible
// clipboard failure is still consumed so the hidden document editor never
// copies instead.
func (a *App) copyTableSelection() bool {
	if !a.tableSelectionValid() {
		a.dropStaleTableSelection()
		return false
	}
	a.copyTableSelectionText()
	return true
}

// cutTableSelection copies the selected cell rectangle and clears it as one
// undo step. A copy failure leaves the selection and source intact; a live
// table selection is still handled so the cut never falls through.
func (a *App) cutTableSelection() bool {
	if !a.tableSelectionValid() {
		a.dropStaleTableSelection()
		return false
	}
	if !a.copyTableSelectionText() {
		return true
	}
	return a.clearTableSelection()
}

// pasteTableSelection pastes TSV cells at the top-left of the selected cell
// rectangle as one source transaction and one undo step. A single clipboard
// value fills every selected cell; a larger grid extends the table with new
// rows and columns. It reports whether a live table selection handled the
// paste; a stale selection is dropped and left to the normal paste path.
func (a *App) pasteTableSelection() bool {
	if a.tableSel == nil || a.cell != nil {
		return false
	}
	if !a.tableSelectionValid() {
		a.dropStaleTableSelection()
		return false
	}
	s := a.tableSel
	if a.ctx == nil {
		a.status.Set(a.t("Paste failed: clipboard unavailable"))
		return true
	}
	rows := parseTableClipboard(a.ctx.Clipboard().Text())
	if len(rows) == 0 {
		return true
	}
	r0, c0, r1, c1 := s.bounds()
	if len(rows) == 1 && len(rows[0]) == 1 && (r1 > r0 || c1 > c0) {
		val := rows[0][0]
		rows = make([][]string, r1-r0+1)
		for i := range rows {
			rows[i] = make([]string, c1-c0+1)
			for j := range rows[i] {
				rows[i][j] = val
			}
		}
	}
	t := a.parsed.Tables()[s.table]
	edits, ok := editing.PasteTableCells(a.parsed, t, r0, c0, rows)
	a.tableSel = nil
	a.wakeTypewriter()
	if !ok || len(edits) == 0 {
		a.Apply()
		return true
	}
	sort.SliceStable(edits, func(i, j int) bool { return edits[i].Start > edits[j].Start })
	a.doc.Buffer().Transact(func() {
		for _, e := range edits {
			a.doc.Replace(e.Start, e.End, e.Text)
		}
	})
	a.reparseDerived()
	a.Apply()
	if a.mounted {
		a.editor.Focus()
	}
	return true
}

// cellSelectedText is the active cell's selected local text, if any.
func (a *App) cellSelectedText() (string, bool) {
	if a.cellState == nil {
		return "", false
	}
	sel := a.cellState.Selection()
	start, end := sel.Start(), sel.End()
	if start >= end {
		return "", false
	}
	return a.cellState.Buffer.Slice(start, end), true
}

// copyCell copies the cell's selected text, or the whole cell when nothing is
// selected, without touching the main editor's selection.
func (a *App) copyCell() bool {
	if a.cellState == nil {
		return false
	}
	text, ok := a.cellSelectedText()
	if !ok {
		text = a.cellState.Buffer.String()
	}
	if text == "" {
		return true
	}
	a.ctx.Clipboard().SetText(text)
	return true
}

// cutCell copies and removes the active cell's selection.
func (a *App) cutCell() bool {
	if a.cellState == nil {
		return false
	}
	text, ok := a.cellSelectedText()
	if !ok {
		return true
	}
	a.ctx.Clipboard().SetText(text)
	a.deleteCellSelection()
	return true
}

// deleteCellSelection removes the active cell's selection and writes the
// result to the authoritative buffer at once.
func (a *App) deleteCellSelection() bool {
	if a.cellState == nil {
		return false
	}
	sel := a.cellState.Selection()
	start, end := sel.Start(), sel.End()
	if start >= end {
		return false
	}
	a.cellState.Buffer.Edit(editor.Edit{Start: start, End: end, Text: ""})
	a.cellState.Select(start, start)
	a.syncCellEditor(a.cellState)
	return true
}

// selectAllCell selects the active cell's local text.
func (a *App) selectAllCell() {
	if a.cellState == nil {
		return
	}
	a.cellState.SetSelections(editor.Selection{Anchor: 0, Head: a.cellState.Buffer.Len()})
	a.syncCellEditor(a.cellState)
}

// deleteCell runs the editor's delete command on the active cell and writes
// the result to the authoritative buffer at once.
func (a *App) deleteCell() bool {
	if a.cellState == nil {
		return false
	}
	if a.deleteCellSelection() {
		return true
	}
	a.cellState.Run(editor.Delete)
	a.syncCellEditor(a.cellState)
	return true
}

// toggleCellBold wraps or unwraps the active cell's selection in "**",
// matching ToggleBold for the editor. A bare caret gets an empty pair with
// the caret between it.
func (a *App) toggleCellBold() {
	a.toggleCellEmphasis("**")
}

// toggleCellStrikethrough wraps or unwraps the active cell's selection in
// "~~", matching ToggleStrikethrough for the document editor.
func (a *App) toggleCellStrikethrough() {
	a.toggleCellEmphasis("~~")
}

func (a *App) toggleCellEmphasis(marker string) {
	if a.cellState == nil {
		return
	}
	sel := editing.ToggleEmphasis(a.cellState.Buffer, a.cellState.Selection(), marker)
	a.cellState.SetSelections(sel)
	a.cellState.Refresh()
	a.syncCellEditor(a.cellState)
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

// editorMenuPress hears a secondary press inside the editor before its menu
// opens. A press outside the active cell leaves the cell first, so the
// document menu acts on the document selection rather than on the cell.
func (a *App) editorMenuPress(at ui.Point) {
	a.cancelScrollMotion()
	a.menuAt = at
	if a.cell == nil || a.cellState == nil {
		return
	}
	if a.cellView.Valid() && a.cellView.Bounds().Contains(at) {
		return
	}
	// A secondary press outside the cell leaves it like a primary press. End
	// with focus given back to the document editor, and keep a hovered cell
	// target (another table cell) so its table commands survive the Apply
	// that leaving performs.
	active := *a.cell
	hover, hasHover := a.hoverCell, a.hoverCellSet
	a.endCell(true)
	if hasHover && hover != active {
		a.hoverCell, a.hoverCellSet = hover, true
	}
}

// editorContextMenu is the main editor's context menu. The MyGo editor's
// blocks are painted under its full-size overlay, so pointer right-clicks in a
// block resolve to the main editor's menu. While a cell is active the menu is
// therefore the cell's own editing menu: its Cut/Copy/Paste/Select All act on
// the embedded cell editor, and the table commands target the active cell.
// Otherwise it mirrors the editor's normal menu and appends table commands
// when the pointer hovers a rendered cell.
func (a *App) editorContextMenu(m *ui.Menu) {
	menuMotion(m)
	if a.cell != nil && a.cellState != nil && a.cellView.Valid() && a.cellView.Bounds().Contains(a.menuAt) {
		a.cellContextMenu(m)
		return
	}
	a.mainEditorContextMenu(m)
	if a.hoverCellSet {
		tables := a.parsed.Tables()
		cur := a.hoverCell
		if cur.table >= 0 && cur.table < len(tables) {
			m.Separator()
			a.tableMenu(m, cur)
		}
	}
}

// cellContextMenu is the context menu of the active cell. Its editing items
// operate on the embedded cell state and sync the authoritative buffer at
// once; the table commands target the active cell.
func (a *App) cellContextMenu(m *ui.Menu) {
	_, has := a.cellSelectedText()
	m.Item(a.t("Cut")).Shortcut(ui.Cmd, ui.KeyX).Disabled(!has).OnClick(func() { a.cutCell() })
	m.Item(a.t("Copy")).Shortcut(ui.Cmd, ui.KeyC).OnClick(func() { a.copyCell() })
	m.Item(a.t("Paste")).Shortcut(ui.Cmd, ui.KeyV).OnClick(func() { a.pasteCell() })
	m.Separator()
	m.Item(a.t("Select All")).Shortcut(ui.Cmd, ui.KeyA).OnClick(func() { a.selectAllCell() })
	m.Separator()
	strikeMods, strikeKey := strikeShortcut()
	m.Item(a.t("Strikethrough")).Shortcut(strikeMods, strikeKey).OnClick(func() { a.toggleCellStrikethrough() })
	m.Separator()
	a.tableMenu(m, *a.cell)
}

// mainEditorContextMenu mirrors the pinned MyGo editor's default context
// menu. The app replaces the editor root's menu so the active-cell case above
// can take over; the normal items keep acting on the document editor.
func (a *App) mainEditorContextMenu(m *ui.Menu) {
	if a.tableSelectionValid() {
		m.Item(a.t("Cut")).Shortcut(ui.Cmd, ui.KeyX).OnClick(func() { a.cutTableSelection() })
		m.Item(a.t("Copy")).Shortcut(ui.Cmd, ui.KeyC).OnClick(func() { a.copyTableSelection() })
		m.Item(a.t("Paste")).Shortcut(ui.Cmd, ui.KeyV).OnClick(func() { a.pasteTableSelection() })
		return
	}
	st := a.st
	has := false
	for _, sel := range st.Selections() {
		if sel.Anchor != sel.Head {
			has = true
			break
		}
	}
	ro := st.ReadOnly
	run := func(cmd editor.Command) func() {
		return func() {
			st.Run(cmd)
			a.Apply()
			if a.mounted {
				a.editor.Relayout()
			}
		}
	}
	if st.OnDefinition != nil {
		m.Item(a.t("Go to Definition")).Shortcut(0, ui.KeyF12).OnClick(run(editor.GoToDefinition))
		m.Separator()
	}
	m.Item(a.t("Cut")).Shortcut(ui.Cmd, ui.KeyX).Disabled(ro).OnClick(run(editor.Cut))
	m.Item(a.t("Copy")).Shortcut(ui.Cmd, ui.KeyC).OnClick(run(editor.Copy))
	m.Item(a.t("Paste")).Shortcut(ui.Cmd, ui.KeyV).Disabled(ro).OnClick(run(editor.Paste))
	m.Separator()
	m.Item(a.t("Select All")).Shortcut(ui.Cmd, ui.KeyA).OnClick(run(editor.SelectAll))
	if !ro {
		strikeMods, strikeKey := strikeShortcut()
		m.Item(a.t("Strikethrough")).Shortcut(strikeMods, strikeKey).OnClick(func() {
			a.ToggleStrikethrough()
			if a.mounted {
				a.editor.Relayout()
			}
		})
		m.Item(a.t("Toggle Comment")).OnClick(run(editor.ToggleComment))
	}
	m.Submenu(a.t("Selection"), func(m *ui.Menu) {
		m.Item(a.t("Select Next Occurrence")).OnClick(run(editor.SelectNext))
		m.Item(a.t("Select All Occurrences")).OnClick(run(editor.SelectAllMatches))
		m.Item(a.t("Expand Selection")).OnClick(run(editor.SelectLarger))
		m.Item(a.t("Split Into Lines")).Disabled(!has).OnClick(run(editor.SplitSelectionIntoLines))
	})
	if !ro {
		m.Submenu(a.t("Transform"), func(m *ui.Menu) {
			for _, it := range []struct {
				label string
				cmd   editor.Command
			}{
				{"Uppercase", editor.Uppercase}, {"Lowercase", editor.Lowercase},
				{"Title Case", editor.TitleCase}, {"Snake Case", editor.SnakeCase},
				{"Kebab Case", editor.KebabCase}, {"Camel Case", editor.CamelCase},
				{"Pascal Case", editor.PascalCase},
			} {
				m.Item(a.t(it.label)).OnClick(run(it.cmd))
			}
			m.Separator()
			for _, it := range []struct {
				label string
				cmd   editor.Command
			}{
				{"Sort Lines", editor.SortLines}, {"Reverse Lines", editor.ReverseLines},
				{"Unique Lines", editor.UniqueLines}, {"Join Lines", editor.JoinLines},
				{"Trim Trailing Whitespace", editor.TrimTrailingWhitespace},
			} {
				m.Item(a.t(it.label)).OnClick(run(it.cmd))
			}
		})
	}
	if !st.NoFolding {
		m.Submenu(a.t("Folding"), func(m *ui.Menu) {
			m.Item(a.t("Fold")).OnClick(run(editor.Fold))
			m.Item(a.t("Unfold")).OnClick(run(editor.Unfold))
			m.Item(a.t("Fold All")).OnClick(run(editor.FoldAll))
			m.Item(a.t("Unfold All")).OnClick(run(editor.UnfoldAll))
		})
	}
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
	local := decodeCellText(src[cell.Start:cell.End])
	start, end := cell.Start, cell.End
	if start == end && start > 0 && (src[start-1] == ' ' || src[start-1] == '\t') {
		// An empty cell's range sits at its closing pipe; typing at the
		// middle of the padding keeps the cell's spacing balanced.
		start, end = start-1, start-1
	}
	seq := a.cellSeq + 1
	st := &editor.State{
		Buffer:       editor.NewBuffer(local),
		Font:         editor.Font{Family: "system-ui", Size: a.bodyFontSize()},
		SoftWrap:     true,
		LineNumbers:  editor.LineNumbersOff,
		FitContent:   true,
		NoScrollbars: true,
		NoFolding:    true,
		Label:        a.tf("Row %d, column %d", cur.row+1, cur.col+1),
		Theme:        a.editorTheme(),
		// Match the main editor: visible spacing controls are not shown and
		// the caret glides over short moves (snapping under Reduce Motion).
		NoInvisibleCharacters: true,
		SmoothCaret:           true,
	}
	st.Buffer.SetLanguage(&editor.Language{
		Name: "Markdown",
		Tokenizer: editor.HighlighterFunc(func(editor.Snapshot, func()) editor.Highlighter {
			return &cellFaces{a: a}
		}),
	})
	c := cur
	st.OnInput = func(ev editor.InputEvent) bool { return a.cellInput(ev, c, seq) }
	st.ContextMenu = func(m *ui.Menu) {
		menuMotion(m)
		m.Separator()
		a.tableMenu(m, c)
	}
	st.Select(len(local), len(local))
	a.cell = &cur
	a.cellState = st
	a.cellRuns = nil
	a.cellFocusPending = true
	a.cellStart, a.cellEnd = start, end
	a.cellWritten = local
	a.cellSeq = seq
	a.cellEpoch.Set(seq)
	a.syncCellEditor(st)
	a.Apply()
}

// decodeCellText turns the source spelling of a cell into the text its active
// editor shows. Only a canonical <br> outside a code span becomes a local line
// break; every other byte, including other <br> spellings, escaped pipes and
// code-span content, keeps its source spelling so an edit elsewhere never
// rewrites it.
func decodeCellText(source string) string {
	if !strings.Contains(source, "<br>") {
		return source
	}
	doc := markdown.ParseFragment(cellPrefix + source)
	type span struct{ start, end int }
	var code []span
	for _, n := range doc.Nodes() {
		if n.Kind != markdown.Code {
			continue
		}
		start, end := n.Start-len(cellPrefix), n.End-len(cellPrefix)
		start, end = max(0, start), min(len(source), end)
		if end > start {
			code = append(code, span{start, end})
		}
	}
	inCode := func(pos int) bool {
		for _, c := range code {
			if pos >= c.start && pos < c.end {
				return true
			}
		}
		return false
	}
	var b strings.Builder
	for i := 0; i < len(source); {
		if strings.HasPrefix(source[i:], "<br>") && !inCode(i) {
			b.WriteByte('\n')
			i += len("<br>")
			continue
		}
		b.WriteByte(source[i])
		i++
	}
	return b.String()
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
	a.cellState = nil
	a.cellRuns = nil
	a.cellView = ui.Element{}
	a.cellFocusPending = false
	a.cellSeq++
	a.cellWritten = ""
	a.cellEpoch.Set(a.cellSeq)
	a.Apply()
	if focusEditor && a.mounted {
		a.editor.Focus()
	}
	a.wakeTypewriter()
}

// flushCell writes any text the cell editor has not yet committed to the source.
func (a *App) flushCell() {
	if a.cell == nil || a.cellState == nil {
		return
	}
	text := a.cellState.Buffer.String()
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
	a.pushSnapshot()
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
	a.cellState = nil
	a.cellRuns = nil
	a.cellSeq++
	a.cellWritten = ""
	a.cellFocusPending = false
	a.cellEpoch.Set(a.cellSeq)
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
			if b.Line == t.First && b.Label == a.t("Table") {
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
	a.ensureParsed()
}

// tableTab moves to the next or previous cell, wrapping across rows. Tab on
// the last cell appends a row.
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
// on the last row.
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
	opMoveRowUp
	opMoveRowDown
	opMoveColumnLeft
	opMoveColumnRight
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
	case opMoveRowUp, opMoveRowDown:
		target := row - 1
		if op == opMoveRowDown {
			target = row + 1
		}
		var ok bool
		edits, ok = editing.MoveTableRow(a.parsed, t, row, target)
		if !ok {
			return
		}
		next.row = target
		next.col = col
		keep = active
	case opMoveColumnLeft, opMoveColumnRight:
		target := col - 1
		if op == opMoveColumnRight {
			target = col + 1
		}
		var ok bool
		edits, ok = editing.MoveTableColumn(a.parsed, t, col, target)
		if !ok {
			return
		}
		next.col = target
		next.row = row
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
		// A grid edit (no active cell) leaves the document editor focused.
		// Keep its caret at the edited table boundary (not revealed by the
		// projection, so the grid stays rendered): otherwise the stale caret
		// stays wherever it was, and undo/redo reveals it, jumping the
		// viewport to the top of the document.
		scrollY := float64(0)
		if a.st != nil {
			scrollY = a.st.ScrollY()
		}
		focusChanged := false
		if op == opDeleteTable {
			focusChanged = a.focusAfterTableOp(-1, t.Start)
		} else {
			focusChanged = a.focusAfterTableOp(target.table, t.Start)
		}
		if a.cell != nil {
			a.cell = nil
			a.cellState = nil
			a.cellRuns = nil
			a.cellFocusPending = false
			a.cellSeq++
			a.cellWritten = ""
			a.cellEpoch.Set(a.cellSeq)
		}
		a.Apply()
		if focusChanged && a.st != nil {
			// SetSelections/Apply may mark a reveal; keep the user's viewport
			// on the table they just edited.
			a.st.SetScrollY(scrollY)
		}
		if moveTo {
			a.activateCursor(next)
		}
		a.wakeTypewriter()
		return
	}
	if keep {
		a.activateCursor(next)
		return
	}
	a.Apply()
}

// focusAfterTableOp puts the document editor's caret at the edited table's
// start after a structural table edit from the rendered grid (fallback is the
// pre-edit table start, used when the table was deleted and no longer parses).
// The table boundary does not reveal the table source, so the grid stays
// rendered while undo/redo reveals the caret at the table instead of a stale
// position at the top of the document.
func (a *App) focusAfterTableOp(tableIndex int, fallback int) bool {
	if a.st == nil {
		return false
	}
	pos := fallback
	if tableIndex >= 0 && a.parsed != nil {
		if tables := a.parsed.Tables(); tableIndex < len(tables) {
			pos = tables[tableIndex].Start
		}
	}
	// One byte before the table start keeps the caret out of any edit the
	// table operation made at that start (column rewrites), so an editor
	// undo cannot map the caret back inside the table and reveal its source.
	if pos > 0 {
		pos--
	}
	if pos < 0 {
		pos = 0
	}
	if n := a.doc.Buffer().Len(); pos > n {
		pos = n
	}
	sel := editor.Selection{Anchor: pos, Head: pos}
	if a.st.Selection() == sel {
		return false
	}
	a.st.SetSelections(sel)
	return true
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
	a.cellState = nil
	a.cellRuns = nil
	a.cellSeq++
	a.cellWritten = ""
	a.cellFocusPending = false
	a.cellEpoch.Set(a.cellSeq)
	a.activateCursor(cur)
}

// tableMenu builds the context menu of a table cell: column, row,
// alignment and delete commands.
func (a *App) tableMenu(m *ui.Menu, cur tableCursor) {
	tables := a.parsed.Tables()
	if cur.table < 0 || cur.table >= len(tables) {
		return
	}
	t := tables[cur.table]
	rowOK := cur.row >= 0 && cur.row < len(t.Rows)
	colOK := cur.col >= 0 && cur.col < t.Columns()
	m.Item(a.t("Insert row above")).Disabled(!rowOK || cur.row == 0).OnClick(func() {
		a.tableOp(cur, opAddRowAbove)
	})
	m.Item(a.t("Insert row below")).Shortcut(ui.Cmd, ui.KeyEnter).Disabled(!rowOK).OnClick(func() {
		a.tableOp(cur, opAddRowBelow)
	})
	m.Item(a.t("Insert column left")).Disabled(!colOK).OnClick(func() {
		a.tableOp(cur, opAddColumnLeft)
	})
	m.Item(a.t("Insert column right")).Disabled(!colOK).OnClick(func() {
		a.tableOp(cur, opAddColumnRight)
	})
	m.Separator()
	m.Item(a.t("Delete row")).Shortcut(ui.Cmd|ui.Shift, ui.KeyBackspace).
		Disabled(cur.row <= 0 || len(t.Rows) <= 2).OnClick(func() {
		a.tableOp(cur, opDeleteRow)
	})
	m.Item(a.t("Delete column")).Disabled(t.Columns() <= 1 || !colOK).OnClick(func() {
		a.tableOp(cur, opDeleteColumn)
	})
	m.Submenu(a.t("Move"), func(sub *ui.Menu) {
		sub.Item(a.t("Row up")).Disabled(cur.row <= 1).OnClick(func() { a.tableOp(cur, opMoveRowUp) })
		sub.Item(a.t("Row down")).Disabled(cur.row < 1 || cur.row >= len(t.Rows)-1).OnClick(func() { a.tableOp(cur, opMoveRowDown) })
		sub.Item(a.t("Column left")).Disabled(cur.col <= 0).OnClick(func() { a.tableOp(cur, opMoveColumnLeft) })
		sub.Item(a.t("Column right")).Disabled(cur.col < 0 || cur.col >= t.Columns()-1).OnClick(func() { a.tableOp(cur, opMoveColumnRight) })
	})
	m.Separator()
	m.Submenu(a.t("Alignment"), func(sub *ui.Menu) {
		if !colOK {
			return
		}
		align := t.Align[cur.col]
		add := func(label string, want markdown.Align, op uint8) {
			sub.Item(a.t(label)).Radio(align == want).OnClick(func() { a.tableOp(cur, op) })
		}
		add("Default", markdown.AlignNone, opAlignNone)
		add("Left", markdown.AlignLeft, opAlignLeft)
		add("Center", markdown.AlignCenter, opAlignCenter)
		add("Right", markdown.AlignRight, opAlignRight)
	})
	m.Separator()
	if a.tableExpandedAt(t.First) {
		m.Item(a.t("Collapse table")).OnClick(func() {
			a.toggleTableExpanded(t.First)
		})
	} else {
		m.Item(a.t("Expand table")).OnClick(func() {
			a.toggleTableExpanded(t.First)
		})
	}
	m.Separator()
	m.Item(a.t("Delete table")).OnClick(func() {
		a.tableOp(cur, opDeleteTable)
	})
}

// tableExpandedAt reports whether the table starting at line is fully
// expanded. Tables start expanded so every row shows without an inner scroll
// viewport; the map records the tables the user explicitly collapsed.
func (a *App) tableExpandedAt(line int) bool {
	_, collapsed := a.tableExpanded[line]
	return !collapsed
}

// toggleTableExpanded switches one table between the default expanded height
// and the clamped scrolling grid. It resets the inner vertical scroll offset,
// then rebuilds the blocks and asks the editor to remeasure the changed block
// height; the document source is untouched.
func (a *App) toggleTableExpanded(line int) {
	if a.tableExpanded == nil {
		a.tableExpanded = make(map[int]bool)
	}
	if a.tableExpandedAt(line) {
		a.tableExpanded[line] = false
	} else {
		delete(a.tableExpanded, line)
	}
	if scroll := a.tableScroll[line]; scroll != nil {
		scroll.ScrollTo(scroll.X(), 0)
	}
	a.Apply()
	a.bumpTableLayout()
}

// tableScrollFor returns the persistent scroll state for the table starting at
// line, creating it the first time.
func (a *App) tableScrollFor(line int) *ui.ScrollState {
	if a.tableScroll == nil {
		a.tableScroll = make(map[int]*ui.ScrollState)
	}
	s := a.tableScroll[line]
	if s == nil {
		s = ui.NewScrollState()
		a.tableScroll[line] = s
	}
	return s
}

// tableScrollWheel handles the wheel over a table in the shell before the
// editor root scrolls the document: the pointer's last cell hover names the
// table, and its persistent ScrollState moves the inner viewport in either
// axis. Shift+wheel (or a horizontal wheel delta) scrolls sideways; it returns
// false at the ends or outside a scrollable table, letting the editor scroll.
func (a *App) tableScrollWheel(dx, dy float32, shift bool) bool {
	if shift && dx == 0 && dy != 0 {
		dx, dy = dy, 0
	}
	if (dx == 0 && dy == 0) || a.cell != nil || !a.hoverCellSet || a.parsed == nil {
		return false
	}
	tables := a.parsed.Tables()
	if a.hoverCell.table < 0 || a.hoverCell.table >= len(tables) {
		return false
	}
	t := tables[a.hoverCell.table]
	expanded := a.tableExpandedAt(t.First)
	if expanded && dx == 0 {
		// An expanded table has no inner vertical scroll: the wheel scrolls
		// the document, while horizontal/shift-wheel still pans the grid.
		return false
	}
	scroll := a.tableScrollFor(t.First)
	x, y := scroll.X(), scroll.Y()
	moved := false
	if dx != 0 && scroll.MaxX() > 0 {
		nx := x + dx
		if nx < 0 {
			nx = 0
		}
		if maxX := scroll.MaxX(); nx > maxX {
			nx = maxX
		}
		if nx != x {
			x, moved = nx, true
		}
	}
	if !expanded && dy != 0 && scroll.MaxY() > 0 {
		ny := y + dy
		if ny < 0 {
			ny = 0
		}
		if maxY := scroll.MaxY(); ny > maxY {
			ny = maxY
		}
		if ny != y {
			y, moved = ny, true
		}
	}
	if !moved {
		return false
	}
	scroll.ScrollTo(x, y)
	return true
}

// cellPointer handles a table cell's pointer events for multi-cell selection:
// Shift+press starts a selection, moving the pressed pointer over other cells
// extends it, and releasing applies the highlight without opening a cell.
func (a *App) cellPointer(cur tableCursor, ev ui.PointerEvent) {
	if ev.Button != 0 {
		return
	}
	switch ev.Kind {
	case ui.PointerPress:
		a.cancelScrollMotion()
		if ev.Mods&ui.Shift != 0 {
			if a.tableSel != nil && a.tableSel.table == cur.table && a.tableSel.version == a.doc.Version() {
				a.tableSel.focus = cur
			} else {
				a.tableSel = a.newTableSelection(cur.table, cur, cur)
			}
			a.tablePress = &cur
			a.tableGesture = true
			a.suppressCellClick = true
			return
		}
		a.suppressCellClick = false
		a.tablePress = &cur
		a.tableGesture = false
		a.tablePressWindow = ev.Window
	case ui.PointerMove:
		if a.tablePress == nil || a.cell != nil {
			return
		}
		if target, ok := a.tableCellAt(ev.Window); ok && target.table == a.tablePress.table {
			if a.tableSel == nil || a.tableSel.table != target.table || a.tableSel.anchor != *a.tablePress {
				a.tableSel = a.newTableSelection(target.table, *a.tablePress, *a.tablePress)
			}
			if target != a.tableSel.focus {
				a.tableSel.focus = target
				a.tableGesture = true
				a.suppressCellClick = true
			}
		}
	case ui.PointerRelease:
		if a.tablePress == nil {
			return
		}
		if a.tableGesture && a.tableSel != nil && a.tableSel.version == a.doc.Version() {
			if target, ok := a.tableCellAt(ev.Window); ok && target.table == a.tableSel.table {
				a.tableSel.focus = target
			}
			a.applyTableSelection()
		}
		a.tablePress = nil
		a.tableGesture = false
	case ui.PointerCancel:
		a.tablePress = nil
		a.tableGesture = false
	}
}

func (a *App) applyTableSelection() {
	a.Apply()
	if a.mounted {
		a.editor.Focus()
	}
}

// tableCellAt returns the rendered cell whose box holds a window point.
func (a *App) tableCellAt(p ui.Point) (tableCursor, bool) {
	for cur, el := range a.tableCells {
		if el.Valid() && el.Bounds().Contains(p) {
			return cur, true
		}
	}
	return tableCursor{}, false
}

// cellInSelection reports whether a cell belongs to the active selection.
func (a *App) cellInSelection(table, row, col int) bool {
	s := a.tableSel
	if s == nil || s.table != table || s.version != a.doc.Version() {
		return false
	}
	r0, c0, r1, c1 := s.bounds()
	return row >= r0 && row <= r1 && col >= c0 && col <= c1
}

// clearTableSelection empties every non-empty cell of the current selection
// as one undo step, keeping the table's structure (pipes, header and
// delimiter) valid. It reports whether a table selection existed and was
// handled: a stale or source-less selection is still cleared and consumed
// without changing the source.
func (a *App) clearTableSelection() bool {
	s := a.tableSel
	if s == nil {
		return false
	}
	// Any valid or stale grid selection is released by this call; let
	// Typewriter Mode re-check its guard on the next frame.
	defer a.wakeTypewriter()
	if s.version != a.doc.Version() {
		a.tableSel = nil
		a.Apply()
		return true
	}
	if a.parsed == nil || s.table < 0 || s.table >= len(a.parsed.Tables()) {
		a.tableSel = nil
		a.Apply()
		return true
	}
	t := a.parsed.Tables()[s.table]
	r0, c0, r1, c1 := s.bounds()
	edits, ok := editing.ClearTableCells(a.parsed, t, r0, c0, r1, c1)
	a.tableSel = nil
	if !ok || len(edits) == 0 {
		a.Apply()
		return true
	}
	sort.SliceStable(edits, func(i, j int) bool { return edits[i].Start > edits[j].Start })
	a.doc.Buffer().Transact(func() {
		for _, e := range edits {
			a.doc.Replace(e.Start, e.End, e.Text)
		}
	})
	a.reparseDerived()
	a.Apply()
	if a.mounted {
		a.editor.Focus()
	}
	return true
}
