# ADR 0019: Interactive Table Cells, Toolbar and Context Menu

- Status: Accepted (partly superseded by ADR 0020: the active cell is now an embedded projected editor, not a one-line TextInput)
- Date: 2026-12-15
- Related: ADR 0001 (source is authoritative), ADR 0004 (live preview reveal),
  ADR 0007 (copy filter), owner request: make table interaction usable and intuitive.
- Reference behavior (recorded 2026-12-15): in-place cell editing, keyboard table navigation,
toolbar/context menus and column alignment controls.

## Context

Tables were rendered as one non-interactive block (`projection.TableBlock`). A click fell
through the block to the hidden source lines, the selection touched the table's source range,
and the projection revealed the entire table as Markdown source. The only way to edit a cell was
to edit the raw table text, which made table editing cumbersome.

The intended interaction was: clicking a cell edits that cell in the rendered table; `Tab` /
`Shift+Tab` move between cells and `Tab` on the last cell adds a row; `Enter` moves to the cell
below and `Shift+Enter` inserts a line break; hover handles, a table menu and the context menu
insert/delete rows and columns and set a column's alignment (default/left/center/right). The
project fixture `all-features.md` also expects a toolbar above the table with add/delete row and
column commands, aligned columns, and inline rendering inside cells.

The pinned MyGo editor (`v1.0.0-beta.12`) offers no rich table editor. Its `SetBlocks` drops the
block's elements whenever blocks are installed again, so rebuilding the table block on every
keystroke would destroy the focused cell field and its IME composition. A cell field is a
MyGo `ui.TextInput` with its own text editing and IME, not a second document model.

## Decision

1. **One cell is edited in place while the grid stays.** Clicking a rendered cell activates that
   cell with a one-line `ui.TextInput` in its grid cell; the table block stays installed and the
   main editor selection stays outside the table, so the whole table never turns into source.
   Inactive cells render their inline Markdown through the existing
   `editing.RenderedText`; ADR 0020 replaces the plain field with an embedded MyGo editor view
   and inline projection, so the active cell also renders while it is edited.
2. **Source edits are the only edits.** The active field edits `ui.Signal[string]`. A UI effect
   writes that text to the cell's tracked UTF-8 byte range in the authoritative `editor.Buffer`
   through `document.Replace`; `editing.SanitizeCellText` escapes unescaped `|` as `\|` and turns
   line breaks into `<br>`, keeping the table valid GFM. Empty cells start their range in the
   middle of the cell's padding rather than at its closing pipe, so typed text keeps the cell
   spaced normally. No rich cell model exists; the parse, outline and projected runs are derived
   from the buffer.
3. **While a cell is active, buffer-version updates rebuild the parse and outline but not the
   editor's blocks/replacements** (they would drop the focused field). Switching cells, leaving
   the table and structural commands install the block again once. Structural commands are
   multiple source edits applied in one `Buffer.Transact` step, using the pure edit builders in
   `internal/editing/table.go` (insert/delete row, insert/delete column, set column alignment,
   delete table). Generated rows reuse the table's container prefix; an empty generated row
   always uses outer pipes, since a pipe-less all-empty line is not a GFM table row.
4. **Keys.** `Tab`/`Shift+Tab` move between cells; `Tab` on the last cell appends a row to the
   first cell of the new row. `Enter` moves to the cell below and appends a row when on the last
   row. `Cmd/Ctrl+Enter` inserts a row below the current cell, `Shift+Enter` inserts `<br>` at
   the cell caret, `Cmd/Ctrl+Shift+Backspace` deletes the current body row, `Escape` leaves the
   cell and returns the keyboard to the editor. `Cmd/Ctrl+Z` and `Shift+Cmd/Ctrl+Z` in a cell
   run the authoritative buffer's undo/redo and rebuild the field from the resulting source.
   Buffer changes made elsewhere while a cell is active (for example an editor-menu undo) are
   detected by comparing the tracked source range and resync the field.
5. **Commands and alignment.** A compact toolbar above the table always shows add/delete row and
   column buttons (delete buttons are disabled until a cell is active and deletion would keep a
   valid table). Right-clicking a cell adds the same commands plus insert-above/left and a
   default/left/center/right alignment submenu to the editor's context menu (MyGo routes
   right-clicks on editor content through the editor's context menu). Changing alignment rewrites
   only the delimiter row; rendered columns use `TextAlign` from the delimiter row. Deleting a
   table also takes the blank separator line after it.
6. **Table boundary reveal.** Under `RevealSpan`, a caret resting exactly at a table block's start
   or end (the initial caret of a document beginning with a table, or the caret after leaving a
   cell) no longer reveals the table as source. A selection strictly inside the table still
   reveals the source as the fallback for direct Markdown editing. Typing at a rendered table's
   hidden boundary opens that cell instead of editing hidden bytes, and Up/Down on the line
   directly beside a table enter its first/last row.
7. **Coordinates and accessibility.** Cell ranges are UTF-8 byte offsets from the parser's
   source-preserving table metadata (`markdown.Table.Cells`); the app still owns no second
   coordinate system. The grid uses `RoleTable`/`RoleRow`/`RoleCell`/`RoleColumnHeader`; cells
   are named by their rendered text, toolbar buttons by their action, and the active field by
   its row and column.

## Consequences

- Cell typing is an ordinary sequence of buffer edits and appears in save, undo/redo, recovery
  and rendered copy. Switching cells or a structural edit is one buffer transaction and one undo
  step.
- Source fidelity: clicking, rendering, alignment display and typing never rewrite untouched
  rows or cells; only explicit structural commands generate rows/delimiter tokens. A trailing
  cell's surrounding spaces are preserved.
- The active cell now renders inline Markdown through its own embedded MyGo editor view
  (ADR 0020); inactive cells render through `editing.RenderedText`. Inline markers reveal around
  a caret or selection inside a construct, matching the main editor's span reveal.
- No drag-to-move rows/columns, drag resize, multi-cell selection deletion, or inner scrolling of
  a tall table were implemented; the toolbar is always visible rather than hover-only handles.
  These remain follow-ups, not requirements of this decision.
- Tests: `internal/editing/table_test.go` (pure edits, sanitize, CJK/escaped pipes, alignment),
  `internal/markdown/table_test.go` (cell ranges, local alignment, boundary reveal),
  `internal/shell/table_test.go` (click, typing, Tab/Enter/Shift+Tab, Shift+Enter, toolbar,
  context menu, undo, Escape, outside click, hidden-boundary and end-boundary typing, arrow entry,
  modifier keys, Cmd+B, stale hover, outline focus, paste breaks, inline cell rendering),
  `internal/shell/table_internal_test.go` (save flushes the field, active cell inline projection
  and faces) and the gated screenshot `docs/images/table-interaction.png`.

## Amendment (ADR 0023, 2026-12-19)

The interactive table now also supports row/column moves through the context menu's "Move"
submenu (source-preserving line/column rewrites, active cell follows, one undo step), bounded
inner scrolling for tall tables (280 DIP grid viewport with shell wheel handling over the table),
and Shift+click / pointer-drag multi-cell selection cleared with Delete/Backspace as one undo
step (`editing.ClearTableCells`). Drag handles for reorder/resize, horizontal inner scroll and
a main-editor selection strictly inside a table still reveal source.
