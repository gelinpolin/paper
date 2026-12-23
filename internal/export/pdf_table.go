package export

import (
	"strings"

	"github.com/gelinpolin/paper/internal/markdown"
)

type pdfTableRow struct {
	cells     [][]pdfLine
	maxLines  int
	lineAbove []float64 // tallest inline atom ascent beyond the base line, per line
	lineBelow []float64 // tallest inline atom descent beyond the base line, per line
}

// lineHeightAt returns the visual height of visual line i including any
// inline atom (image or styled HTML box) that extends above or below it.
func (r pdfTableRow) lineHeightAt(i int, baseH float64) float64 {
	h := baseH
	if i < len(r.lineAbove) {
		h += r.lineAbove[i]
	}
	if i < len(r.lineBelow) {
		h += r.lineBelow[i]
	}
	return h
}

// chunkHeight returns the painted height of lines [start,end) plus vertical
// cell padding.
func (r pdfTableRow) chunkHeight(start, end int, baseH, padY float64) float64 {
	h := 2 * padY
	if start < 0 {
		start = 0
	}
	if end > r.maxLines {
		end = r.maxLines
	}
	for i := start; i < end; i++ {
		h += r.lineHeightAt(i, baseH)
	}
	return h
}

// fitLines returns how many lines starting at start fit in avail height.
func (r pdfTableRow) fitLines(start int, avail, baseH, padY float64) int {
	h := 2 * padY
	n := 0
	for i := start; i < r.maxLines; i++ {
		lh := r.lineHeightAt(i, baseH)
		if h+lh > avail+0.01 {
			break
		}
		h += lh
		n++
	}
	return n
}

func (p *pdfEngine) tableColumnCount(t markdown.Table) int {
	cols := len(t.Align)
	for _, row := range t.Rows {
		if len(row) > cols {
			cols = len(row)
		}
	}
	for _, row := range t.Cells {
		if len(row) > cols {
			cols = len(row)
		}
	}
	return cols
}

func (p *pdfEngine) tableCellRuns(r *renderer, t markdown.Table, row, col int, header bool) []pdfRun {
	style := pdfTextStyle(0)
	if header {
		style |= styleBold
	}
	if c, ok := t.Cell(row, col); ok {
		var runs []pdfRun
		p.collectInline(r, c.Start, c.End, style, "", pdfTablePt, &runs)
		return runs
	}
	text := ""
	if row < len(t.Rows) && col < len(t.Rows[row]) {
		text = strings.TrimSpace(t.Rows[row][col])
	}
	if text == "" {
		return nil
	}
	return p.plainRuns(text, style)
}

func tableAlignments(t markdown.Table, cols int) []string {
	align := make([]string, cols)
	for c := 0; c < cols; c++ {
		if c >= len(t.Align) {
			align[c] = "L"
			continue
		}
		switch t.Align[c] {
		case markdown.AlignCenter:
			align[c] = "C"
		case markdown.AlignRight:
			align[c] = "R"
		default:
			align[c] = "L"
		}
	}
	return align
}

func fitPDFColumnWidths(nat []float64, avail, minCol float64) []float64 {
	n := len(nat)
	if n == 0 {
		return nil
	}
	widths := make([]float64, n)
	sum := 0.0
	for i, w := range nat {
		if w < minCol {
			w = minCol
		}
		nat[i] = w
		sum += w
	}
	if sum <= avail {
		copy(widths, nat)
		return widths
	}
	if minCol*float64(n) >= avail {
		minCol = avail / float64(n)
	}
	lo, hi := 0.0, 1.0
	for iter := 0; iter < 60; iter++ {
		mid := (lo + hi) / 2
		total := 0.0
		for _, w := range nat {
			if w*mid < minCol {
				total += minCol
			} else {
				total += w * mid
			}
		}
		if total > avail {
			hi = mid
		} else {
			lo = mid
		}
	}
	total := 0.0
	for i, w := range nat {
		widths[i] = w * lo
		if widths[i] < minCol {
			widths[i] = minCol
		}
		total += widths[i]
	}
	if total > avail && total > 0 {
		scale := avail / total
		for i := range widths {
			widths[i] *= scale
		}
	}
	return widths
}

func (p *pdfEngine) layoutTableRow(cellRuns [][]pdfRun, widths []float64) pdfTableRow {
	lineH := pdfLineHeight(pdfTablePt)
	row := pdfTableRow{cells: make([][]pdfLine, len(widths)), maxLines: 1}
	for c, w := range widths {
		maxW := w - 2*pdfTablePadX
		if maxW < 1 {
			maxW = 1
		}
		var runs []pdfRun
		if c < len(cellRuns) {
			runs = cellRuns[c]
		}
		lines := p.wrapRuns(runs, maxW, pdfTablePt)
		if len(lines) == 0 {
			lines = []pdfLine{{}}
		}
		row.cells[c] = lines
		if len(lines) > row.maxLines {
			row.maxLines = len(lines)
		}
	}
	row.lineAbove = make([]float64, row.maxLines)
	row.lineBelow = make([]float64, row.maxLines)
	for _, lines := range row.cells {
		for i, line := range lines {
			if i >= row.maxLines {
				break
			}
			if line.extraAbove > row.lineAbove[i] {
				row.lineAbove[i] = line.extraAbove
			}
			if line.extraBelow > row.lineBelow[i] {
				row.lineBelow[i] = line.extraBelow
			}
		}
	}
	_ = lineH
	return row
}

func sumWidths(widths []float64) float64 {
	total := 0.0
	for _, w := range widths {
		total += w
	}
	return total
}

// renderTable lays out every row of a GFM table in full. No editor collapse
// or scroll clamp applies: cells wrap to column widths, wide tables scale to
// the content width, tall tables split across pages with the header row
// repeated, and a single oversized row continues on the next page rather than
// being truncated.
func (p *pdfEngine) renderTable(r *renderer, t markdown.Table, ctx pdfCtx) {
	cols := p.tableColumnCount(t)
	if cols == 0 || len(t.Rows) == 0 {
		return
	}
	align := tableAlignments(t, cols)
	rowRuns := make([][][]pdfRun, len(t.Rows))
	nat := make([]float64, cols)
	for c := range nat {
		nat[c] = 2*pdfTablePadX + 4
	}
	for row := 0; row < len(t.Rows); row++ {
		header := t.Header && row == 0
		rowRuns[row] = make([][]pdfRun, cols)
		for c := 0; c < cols; c++ {
			runs := p.tableCellRuns(r, t, row, c, header)
			rowRuns[row][c] = runs
			for _, seg := range splitRunsAtNewlines(runs) {
				w := 0.0
				for _, run := range seg {
					if run.Atom != nil {
						w += run.Atom.width
					} else if run.Math != nil {
						w += run.Math.widthMM
					} else {
						w += p.measureText(run.Text, run.Style, pdfTablePt)
					}
				}
				if w+2*pdfTablePadX > nat[c] {
					nat[c] = w + 2*pdfTablePadX
				}
			}
		}
	}
	widths := fitPDFColumnWidths(nat, p.avail(ctx), 9.0)
	rows := make([]pdfTableRow, len(rowRuns))
	for i := range rowRuns {
		rows[i] = p.layoutTableRow(rowRuns[i], widths)
	}
	x := p.left(ctx)
	tableW := sumWidths(widths)
	lineH := pdfLineHeight(pdfTablePt)

	headerIndex := -1
	if t.Header && len(rows) > 0 {
		headerIndex = 0
	}
	var header *pdfTableRow
	if headerIndex >= 0 {
		h := rows[headerIndex]
		header = &h
	}
	if p.y > p.marginTop+0.01 {
		p.gap(1.2)
	}
	// Keep the header with at least two data lines when a table starts near
	// the bottom of a page.
	if headerIndex >= 0 && p.y > p.marginTop+0.5 {
		minH := rows[headerIndex].chunkHeight(0, rows[headerIndex].maxLines, lineH, pdfTablePadY)
		if len(rows) > 1 {
			need := rows[1].maxLines
			if need > 2 {
				need = 2
			}
			minH += rows[1].chunkHeight(0, need, lineH, pdfTablePadY)
		}
		if p.y+minH > p.contentBottom {
			p.newPage()
		}
	}
	if headerIndex >= 0 {
		p.drawTableRowPaged(ctx, x, widths, align, rows[0], true, nil, tableW)
	}
	for row := 0; row < len(rows); row++ {
		if row == headerIndex {
			continue
		}
		p.drawTableRowPaged(ctx, x, widths, align, rows[row], false, header, tableW)
	}
	p.gap(2.5)
}

func (p *pdfEngine) drawTableRowChunk(ctx pdfCtx, x float64, widths []float64, align []string, row pdfTableRow, start, end int, isHeader bool, tableW float64) {
	lineH := pdfLineHeight(pdfTablePt)
	h := row.chunkHeight(start, end, lineH, pdfTablePadY)
	yTop := p.y
	p.drawBars(ctx, yTop, h)
	if isHeader {
		p.f.SetFillColor(pdfColorHeadBg.r, pdfColorHeadBg.g, pdfColorHeadBg.b)
		p.f.Rect(x, yTop, tableW, h, "F")
	}
	p.f.SetDrawColor(pdfColorBorder.r, pdfColorBorder.g, pdfColorBorder.b)
	p.f.SetLineWidth(0.2)
	cx := x
	for c, w := range widths {
		if c > 0 {
			p.f.Line(cx, yTop, cx, yTop+h)
		}
		if c < len(row.cells) {
			cellLines := row.cells[c]
			curY := yTop + pdfTablePadY
			for li := start; li < end; li++ {
				lh := row.lineHeightAt(li, lineH)
				if li < len(cellLines) {
					line := cellLines[li]
					if len(line.runs) > 0 {
						lineTop := curY + line.extraAbove
						a := "L"
						if c < len(align) {
							a = align[c]
						}
						cellW := w - 2*pdfTablePadX
						if cellW < 0 {
							cellW = 0
						}
						p.drawLine(line, cx+pdfTablePadX, lineTop, cellW, pdfTablePt, a, pdfColorBody, false)
					}
				}
				curY += lh
			}
		}
		cx += w
	}
	p.f.SetDrawColor(pdfColorBorder.r, pdfColorBorder.g, pdfColorBorder.b)
	p.f.SetLineWidth(0.2)
	p.f.Rect(x, yTop, tableW, h, "D")
	p.y = yTop + h
}

// drawTableRowPaged paints a row chunk by chunk across pages. Every body row
// page after the first shows the header again, so long tables stay readable.
func (p *pdfEngine) drawTableRowPaged(ctx pdfCtx, x float64, widths []float64, align []string, row pdfTableRow, isHeader bool, header *pdfTableRow, tableW float64) {
	lineH := pdfLineHeight(pdfTablePt)
	headerH := 0.0
	if header != nil {
		headerH = header.chunkHeight(0, header.maxLines, lineH, pdfTablePadY)
	}
	headerFits := header != nil && headerH+lineH+2*pdfTablePadY <= p.contentBottom-p.marginTop
	drawHeader := func() {
		if !headerFits || isHeader {
			return
		}
		hStart := 0
		for hStart < header.maxLines {
			availH := p.contentBottom - p.y
			take := header.fitLines(hStart, availH, lineH, pdfTablePadY)
			if take > header.maxLines-hStart {
				take = header.maxLines - hStart
			}
			if take < 1 {
				if p.y > p.marginTop+0.01 {
					p.newPage()
					continue
				}
				take = 1 // a header line taller than the page: draw once, do not loop
			}
			p.drawTableRowChunk(ctx, x, widths, align, *header, hStart, hStart+take, true, tableW)
			hStart += take
			if hStart < header.maxLines {
				p.newPage()
			}
		}
	}
	lineStart := 0
	justPaged := false
	for lineStart < row.maxLines {
		if p.y+2*pdfTablePadY+row.lineHeightAt(lineStart, lineH) > p.contentBottom {
			p.newPage()
			drawHeader()
			justPaged = true
		}
		availH := p.contentBottom - p.y
		take := row.fitLines(lineStart, availH, lineH, pdfTablePadY)
		if take > row.maxLines-lineStart {
			take = row.maxLines - lineStart
		}
		if take < 1 {
			if p.y > p.marginTop+0.01 {
				p.newPage()
				drawHeader()
				justPaged = true
				continue
			}
			take = 1
		}
		// Do not leave just one line of a split row under its header unless
		// the page was just turned and the line is taller than the page.
		if lineStart == 0 && take < row.maxLines && take < 2 && !justPaged && p.y > p.marginTop+0.1 {
			p.newPage()
			drawHeader()
			justPaged = true
			continue
		}
		p.drawTableRowChunk(ctx, x, widths, align, row, lineStart, lineStart+take, isHeader, tableW)
		lineStart += take
		justPaged = false
		if lineStart < row.maxLines {
			p.newPage()
			drawHeader()
			justPaged = true
		}
	}
}
