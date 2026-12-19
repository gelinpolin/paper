package editing

import (
	"strings"

	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/markdown"
)

// SanitizeCellText makes user input safe inside a GFM table cell: a pipe
// that is not already escaped becomes \|, and a line break becomes <br>, so
// the table keeps its rows and columns and the source stays valid Markdown.
func SanitizeCellText(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	var b strings.Builder
	b.Grow(len(text))
	slashes := 0
	for i := 0; i < len(text); i++ {
		c := text[i]
		switch c {
		case '\n':
			b.WriteString("<br>")
			slashes = 0
		case '|':
			// The table parser treats a pipe immediately after any backslash
			// as escaped, whatever precedes that backslash. Preserve an
			// existing run; only a bare pipe needs an escape added.
			if slashes == 0 {
				b.WriteByte('\\')
			}
			b.WriteByte(c)
			slashes = 0
		case '\\':
			b.WriteByte(c)
			slashes++
		default:
			b.WriteByte(c)
			slashes = 0
		}
	}
	return b.String()
}

// CellText returns a cell's source text, trimmed as the parser gives it.
func CellText(src string, t markdown.Table, row, col int) (string, bool) {
	c, ok := t.Cell(row, col)
	if !ok || c.Start < 0 || c.Start > c.End || c.End > len(src) {
		return "", false
	}
	return src[c.Start:c.End], true
}

// TableRowStyle returns the prefix and whether rows use outer pipes, from the
// table's header line, so a generated row fits a table in a quote or indented
// like the one it joins.
func TableRowStyle(doc *markdown.Doc, t markdown.Table) (prefix string, outer bool) {
	src := doc.Src()
	if t.First < 0 {
		return "", true
	}
	line := src[doc.LineStart(t.First):doc.LineTextEnd(t.First)]
	return tableLineStyle(line)
}

// tableLineStyle splits a table line into its container prefix (indentation
// and blockquote markers) and whether its rows have outer pipes, so a
// generated row keeps a table inside a quote or an indented context.
func tableLineStyle(line string) (prefix string, outer bool) {
	i := 0
	for i < len(line) {
		j := i
		for j < len(line) && (line[j] == ' ' || line[j] == '\t') {
			j++
		}
		if j < len(line) && line[j] == '>' {
			j++
			if j < len(line) && line[j] == ' ' {
				j++
			}
			i = j
			continue
		}
		i = j
		break
	}
	return line[:i], strings.HasPrefix(line[i:], "|")
}

func formatRow(prefix string, outer bool, cells []string) string {
	if outer {
		return prefix + "| " + strings.Join(cells, " | ") + " |"
	}
	return prefix + strings.Join(cells, " | ")
}

func alignToken(a markdown.Align) string {
	switch a {
	case markdown.AlignLeft:
		return ":---"
	case markdown.AlignCenter:
		return ":---:"
	case markdown.AlignRight:
		return "---:"
	}
	return "---"
}

func formatDelimiter(prefix string, outer bool, aligns []markdown.Align) string {
	cells := make([]string, len(aligns))
	for i, a := range aligns {
		cells[i] = alignToken(a)
	}
	return formatRow(prefix, outer, cells)
}

// emptyRow formats a generated row. It always uses outer pipes: an all-empty
// row written without them would begin with a pipe after its leading spaces,
// which GFM reads as an empty line rather than a table row.
func emptyRow(cols int, prefix string) string {
	if cols < 1 {
		cols = 1
	}
	cells := make([]string, cols)
	return formatRow(prefix, true, cells)
}

// insertBeforeLine inserts a line's text before the line, with its newline.
func insertBeforeLine(doc *markdown.Doc, line int, text string) editor.Edit {
	at := doc.LineStart(line)
	return editor.Edit{Start: at, End: at, Text: text + "\n"}
}

// insertAfterLine inserts a line's text after the line, with the newline the
// last line lacks.
func insertAfterLine(doc *markdown.Doc, line int, text string) editor.Edit {
	src := doc.Src()
	end := doc.LineEnd(line)
	if end < len(src) {
		at := end + 1
		return editor.Edit{Start: at, End: at, Text: text + "\n"}
	}
	at := len(src)
	return editor.Edit{Start: at, End: at, Text: "\n" + text}
}

// InsertTableRow inserts an empty body row above or below row, row 0 being
// the header. It returns the edits and the new row's index. A row cannot be
// inserted above the header, which GFM requires to stay first.
func InsertTableRow(doc *markdown.Doc, t markdown.Table, row int, below bool) ([]editor.Edit, int, bool) {
	if row < 0 || row >= len(t.Rows) {
		return nil, 0, false
	}
	prefix, _ := TableRowStyle(doc, t)
	newRow := emptyRow(t.Columns(), prefix)
	if below {
		if row == 0 {
			if len(t.Rows) > 1 {
				return []editor.Edit{insertBeforeLine(doc, t.RowLines[1], newRow)}, 1, true
			}
			line := min(t.First+1, t.Last)
			return []editor.Edit{insertAfterLine(doc, line, newRow)}, 1, true
		}
		return []editor.Edit{insertAfterLine(doc, t.RowLines[row], newRow)}, row + 1, true
	}
	if row == 0 {
		return nil, 0, false
	}
	return []editor.Edit{insertBeforeLine(doc, t.RowLines[row], newRow)}, row, true
}

// DeleteTableRow deletes a body row, keeping the header and at least one
// body row, as a GFM table needs.
func DeleteTableRow(doc *markdown.Doc, t markdown.Table, row int) ([]editor.Edit, bool) {
	if row <= 0 || row >= len(t.Rows) || len(t.Rows) <= 2 {
		return nil, false
	}
	line := t.RowLines[row]
	start, end := doc.LineStart(line), doc.LineEnd(line)
	src := doc.Src()
	if end < len(src) {
		end++
	} else if start > 0 {
		start--
	}
	return []editor.Edit{{Start: start, End: end, Text: ""}}, true
}

// DeleteTable deletes every line of the table.
func DeleteTable(doc *markdown.Doc, t markdown.Table) ([]editor.Edit, bool) {
	if t.Last < t.First {
		return nil, false
	}
	start, end := doc.LineStart(t.First), doc.LineEnd(t.Last)
	src := doc.Src()
	if end < len(src) {
		end++
		// Take the blank line that separated the table from what follows, so
		// deleting a table between paragraphs leaves one blank line, not two.
		if next := t.Last + 1; doc.LineStart(next) == end && next < doc.LineOf(len(src)) &&
			doc.LineStart(next) == doc.LineTextEnd(next) {
			end = min(doc.LineEnd(next)+1, len(src))
		}
	} else if start > 0 {
		start--
	}
	return []editor.Edit{{Start: start, End: end, Text: ""}}, true
}

func validCell(c markdown.Cell) bool { return c.Start >= 0 && c.End >= c.Start }

// InsertTableColumn inserts an empty column to the left or right of col and
// returns the new column's index. The delimiter row gains a default-aligned
// column; every row with a source cell for the position gains a new cell.
func InsertTableColumn(doc *markdown.Doc, t markdown.Table, col int, right bool) ([]editor.Edit, int, bool) {
	cols := t.Columns()
	if cols == 0 || col < 0 || col >= cols {
		return nil, 0, false
	}
	newCol := col
	if right {
		newCol = col + 1
	}
	var edits []editor.Edit
	prefix, outer := TableRowStyle(doc, t)
	// The delimiter row is generated whole: it is syntax, not content.
	aligns := make([]markdown.Align, 0, cols+1)
	aligns = append(aligns, t.Align[:newCol]...)
	aligns = append(aligns, markdown.AlignNone)
	aligns = append(aligns, t.Align[newCol:]...)
	delim := min(t.First+1, t.Last)
	edits = append(edits, editor.Edit{
		Start: doc.LineStart(delim), End: doc.LineTextEnd(delim),
		Text: formatDelimiter(prefix, outer, aligns),
	})
	for _, cells := range t.Cells {
		at, ok := columnInsertOffset(cells, newCol)
		if !ok {
			continue
		}
		edits = append(edits, editor.Edit{Start: at, End: at, Text: " | "})
	}
	return edits, newCol, true
}

// columnInsertOffset is where the new cell's separator goes in a row: at
// the content start of the cell now at index, or after the last source cell
// when the new column is appended.
func columnInsertOffset(cells []markdown.Cell, index int) (int, bool) {
	if index < len(cells) && validCell(cells[index]) {
		return cells[index].Start, true
	}
	for i := len(cells) - 1; i >= 0; i-- {
		if validCell(cells[i]) {
			return cells[i].End, true
		}
	}
	return 0, false
}

// DeleteTableColumn deletes a column from the delimiter row and every row
// that has a source cell for it, keeping at least one column.
func DeleteTableColumn(doc *markdown.Doc, t markdown.Table, col int) ([]editor.Edit, bool) {
	cols := t.Columns()
	if cols <= 1 || col < 0 || col >= cols {
		return nil, false
	}
	var edits []editor.Edit
	prefix, outer := TableRowStyle(doc, t)
	aligns := make([]markdown.Align, 0, cols-1)
	aligns = append(aligns, t.Align[:col]...)
	aligns = append(aligns, t.Align[col+1:]...)
	delim := min(t.First+1, t.Last)
	edits = append(edits, editor.Edit{
		Start: doc.LineStart(delim), End: doc.LineTextEnd(delim),
		Text: formatDelimiter(prefix, outer, aligns),
	})
	for _, cells := range t.Cells {
		if col >= len(cells) || !validCell(cells[col]) {
			continue
		}
		if col == 0 {
			if len(cells) > 1 && validCell(cells[1]) {
				edits = append(edits, editor.Edit{Start: cells[0].Start, End: cells[1].Start})
			} else {
				edits = append(edits, editor.Edit{Start: cells[0].Start, End: cells[0].End})
			}
			continue
		}
		if !validCell(cells[col-1]) {
			continue
		}
		edits = append(edits, editor.Edit{Start: cells[col-1].End, End: cells[col].End})
	}
	return edits, true
}

// SetTableColumnAlign sets one column's alignment by rewriting its token in
// the delimiter row. It returns false when the alignment is already that.
func SetTableColumnAlign(doc *markdown.Doc, t markdown.Table, col int, align markdown.Align) ([]editor.Edit, bool) {
	if col < 0 || col >= t.Columns() || t.Align[col] == align {
		return nil, false
	}
	prefix, outer := TableRowStyle(doc, t)
	aligns := append([]markdown.Align(nil), t.Align...)
	aligns[col] = align
	delim := min(t.First+1, t.Last)
	return []editor.Edit{{
		Start: doc.LineStart(delim), End: doc.LineTextEnd(delim),
		Text: formatDelimiter(prefix, outer, aligns),
	}}, true
}

// tableLineAt returns a row line's container prefix and outer-pipe style, so
// a rewritten row keeps the quote/indent context and pipe shape it had.
func tableLineAt(doc *markdown.Doc, line int) (string, bool) {
	src := doc.Src()
	if line < 0 {
		return "", false
	}
	start, end := doc.LineStart(line), doc.LineTextEnd(line)
	if start < 0 || end < start || end > len(src) {
		return "", false
	}
	return tableLineStyle(src[start:end])
}

// MoveTableRow moves a body row to another body-row index, keeping the header
// and delimiter row in place. The affected source lines are reordered whole,
// so each row keeps its own spelling and formatting; it returns false when the
// source is not one contiguous row block or either row is the header.
func MoveTableRow(doc *markdown.Doc, t markdown.Table, row, target int) ([]editor.Edit, bool) {
	rows := len(t.Rows)
	if rows < 3 || row <= 0 || target <= 0 || row >= rows || target >= rows || row == target ||
		len(t.RowLines) < rows {
		return nil, false
	}
	lo, hi := min(row, target), max(row, target)
	firstLine, lastLine := t.RowLines[lo], t.RowLines[hi]
	if firstLine < 0 || lastLine < firstLine {
		return nil, false
	}
	src := doc.Src()
	lines := make([]string, hi-lo+1)
	for i := lo; i <= hi; i++ {
		line := t.RowLines[i]
		start, end := doc.LineStart(line), doc.LineTextEnd(line)
		if start < 0 || end < start || end > len(src) {
			return nil, false
		}
		lines[i-lo] = src[start:end]
	}
	start, end := doc.LineStart(firstLine), doc.LineTextEnd(lastLine)
	if start < 0 || end < start || end > len(src) || strings.Count(src[start:end], "\n") != hi-lo {
		return nil, false
	}
	moved := lines[row-lo]
	if target < row {
		copy(lines[target-lo+1:row-lo+1], lines[target-lo:row-lo])
		lines[target-lo] = moved
	} else {
		copy(lines[row-lo:target-lo], lines[row-lo+1:target-lo+1])
		lines[target-lo] = moved
	}
	return []editor.Edit{{Start: start, End: end, Text: strings.Join(lines, "\n")}}, true
}

// moveColumn moves one entry of a slice while keeping every other entry in
// its relative order.
func moveColumn[S any](items []S, from, to int) []S {
	out := append([]S(nil), items...)
	moved := out[from]
	if to < from {
		copy(out[to+1:from+1], out[to:from])
		out[to] = moved
	} else {
		copy(out[from:to], out[from+1:to+1])
		out[to] = moved
	}
	return out
}

// MoveTableColumn moves a column to another index: each row's cell text and
// the delimiter row's alignment move together, preserving the table's prefix,
// outer pipes and valid GFM shape. It returns false for the same column or an
// out-of-range index.
func MoveTableColumn(doc *markdown.Doc, t markdown.Table, col, target int) ([]editor.Edit, bool) {
	cols := t.Columns()
	if cols <= 1 || col < 0 || target < 0 || col >= cols || target >= cols || col == target ||
		len(t.RowLines) < len(t.Rows) {
		return nil, false
	}
	src := doc.Src()
	var edits []editor.Edit
	for r := range t.Rows {
		cells := make([]string, cols)
		for c := 0; c < cols; c++ {
			cells[c], _ = CellText(src, t, r, c)
		}
		cells = moveColumn(cells, col, target)
		line := t.RowLines[r]
		prefix, outer := tableLineAt(doc, line)
		edits = append(edits, editor.Edit{
			Start: doc.LineStart(line), End: doc.LineTextEnd(line),
			Text: formatRow(prefix, outer, cells),
		})
	}
	aligns := moveColumn(t.Align, col, target)
	delim := min(t.First+1, t.Last)
	dprefix, douter := tableLineAt(doc, delim)
	edits = append(edits, editor.Edit{
		Start: doc.LineStart(delim), End: doc.LineTextEnd(delim),
		Text: formatDelimiter(dprefix, douter, aligns),
	})
	return edits, true
}

// ClearTableCells empties every valid source cell in the inclusive rectangle
// of rows and columns, leaving pipes, alignment and table structure intact.
// It returns false when the rectangle is invalid or has no source cell.
func ClearTableCells(doc *markdown.Doc, t markdown.Table, row0, col0, row1, col1 int) ([]editor.Edit, bool) {
	rows, cols := len(t.Rows), t.Columns()
	if rows == 0 || cols == 0 {
		return nil, false
	}
	r0, r1 := min(row0, row1), max(row0, row1)
	c0, c1 := min(col0, col1), max(col0, col1)
	r0, c0 = max(r0, 0), max(c0, 0)
	r1, c1 = min(r1, rows-1), min(c1, cols-1)
	if r0 > r1 || c0 > c1 {
		return nil, false
	}
	var edits []editor.Edit
	for r := r0; r <= r1; r++ {
		for c := c0; c <= c1; c++ {
			cell, ok := t.Cell(r, c)
			if !ok || cell.Start < 0 || cell.End < cell.Start || cell.End > len(doc.Src()) || cell.Start == cell.End {
				continue
			}
			edits = append(edits, editor.Edit{Start: cell.Start, End: cell.End, Text: ""})
		}
	}
	if len(edits) == 0 {
		return nil, false
	}
	return edits, true
}
