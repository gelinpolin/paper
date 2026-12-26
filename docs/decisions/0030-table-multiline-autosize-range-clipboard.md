# ADR 0030: Multi-line Wrapping Table Cells, Auto Heights and TSV Range Clipboard

- Status: Accepted
- Date: 2026-12-20
- Related: ADR 0001 (source is authoritative), ADR 0019 (interactive table editing), ADR 0020
  (active cell embedded editor), ADR 0023/0025 (table scroll, drag, resize),
  owner request: tables must display two lines and table functionality must be comprehensive.

## Context

The interactive grid rendered every inactive cell with ui.RichText(..., SingleLine(true)) and
took only the first local line from the projection. Canonical <br> tags written by Shift+Enter
or paste were visible as literal text and clipped to one line. Rows were fixed at 28 DIP and the
table editor block had a fixed Height(tableBlockHeight(t)); even an active cell whose embedded
editor grew to several lines left the block clipped and the paragraph below the table in the
wrong place. Row reorder drags divided dy by the fixed 28 DIP. Multi-cell selections could only
be cleared; copy/paste and Cut had no TSV range path.

## Decision

1. **Inactive cells render all local lines and wrap.** cellSpansWithDefs first decodes canonical
   <br> tags outside code spans using the same decodeCellText rule as the active cell editor,
   then projects the decoded local text through the existing cellProjectionWithDefs path and
   emits styled spans per local line separated by newline spans. Projection replacements are
   clamped to each line so markers never bleed across a break. Inactive cells drop SingleLine
   and use Width(Fill), so long CJK/English content soft-wraps inside the derived column width.
   Non-canonical spellings (<br/>, <BR>, <br />), code-span <br> and source bytes are untouched.
   The cell's accessible label is the displayed span text (including line breaks), so it no
   longer reads literal <br>.

2. **Rows and the table block size from content.** Each table row keeps a 28 DIP minimum but its
   height is its tallest child: inactive RichText wraps/breaks naturally and the active cell is
   the existing embedded projection editor. The grid scroll box uses MaxHeight(tableMaxGridHeight)
   with auto height instead of Height(Fill) inside a fixed block; the table block element is
   left unconstrained so MyGo's editor measures the block content and moves the lines after it.
   Block.Height passed to editor.Block remains the pre-layout estimate (rows*28 + 38, clamped)
   only until measurement. Column width changes (bumpTableLayout) and active-cell syncs call
   editor.Relayout() so the editor remeasures block content while staying focused; active cell
   edits still rebuild blocks only when leaving the cell.

3. **Row drags resolve targets from rendered rows.** tableRowAtY maps the pointer's window Y to
   the body row whose laid-out cell bounds contain it (nearest center outside; clamped to body
   rows), replacing dy/28 rounding. The row handle stretches with its variable-height row.

4. **Multi-cell selection uses TSV on the clipboard.** Copy/Cut (Cmd/Ctrl+C/X, menu Copy/Cut)
   writes the selected rectangle as tab-separated rows of the parser's trimmed cell source
   text (same spelling as a whole-table rendered copy), leaving source untouched. Paste
   (Cmd/Ctrl+V, Paste Plain, menu Paste) into a multi-cell selection starts at the selection's
   top-left: a single clipboard value fills the selection rectangle; a rectangular grid pastes
   cell by cell, sanitizing each cell with editing.SanitizeCellText (pipes become \|, line
   breaks become <br>). A larger grid appends missing columns to every existing row (and adds
   default-aligned delimiter columns) and inserts missing rows at the end using the table's
   container prefix and outer-pipe style; cells outside the pasted rectangle keep their exact
   source spelling. Pasted cells become one source transaction and one undo step. Active-cell
   paste keeps its existing behavior (line breaks stay in one cell as <br>).

5. **Menu/keyboard routing follows the selection.** While a table selection exists and no cell
   is active, the editor context menu's Cut/Copy/Paste act on the selection rectangle instead
   of the hidden main-editor selection, and then append the normal table commands. Cmd/Ctrl+X
   cuts selected cells as one undo step; Esc/Delete behavior is unchanged.

## Consequences

- Source remains the sole authoritative document; wrapping, heights, scroll clamping, active
  cell growth and selection highlighting are derived from source and layout. Rendering never
  rewrites source; only edits, structural commands and paste replace exact cell ranges or append
  generated rows/columns.
- Tests: internal/shell/table_test.go (multi-line <br> and CJK wrap, source round-trip, active
  cell growth moving the paragraph below, resize reflow, tall multi-line scrolling, TSV range
  copy/paste/fill/extension/undo, selection context menu Cut/Copy/Paste), table_internal_test.go
  (line breaks with inline styles and code literal), table_drag_internal_test.go (variable-row
  height drag reorder), internal/editing/table_test.go (PasteTableCells preserving untouched
  cells, sanitize, empty cell insertion, quoted table extension, invalid targets).
- Known limits: only canonical <br> outside code spans is a display break (other HTML spellings
  stay source, matching active-cell source fidelity); inline math/images in cells remain source;
  tab characters inside a cell make TSV ambiguous; custom column widths remain session-only;
  there is still no keyboard-only grid selection mode (Shift+arrow) or merged cells; paste
  expands columns only with the table's existing outer-pipe/prefix style and skips rows with no
  source cell ranges beyond appending.

## Amendment (2026-12-21): Ragged TSV, Source-Preserving Paste Extension and Selection Routing

This amendment records behavior added after the original decision; the Decision and original
Consequences above remain the accepted historical record.

### Ragged grids and missing cells

- `editing.PasteTableCells` accepts a ragged grid: a missing trailing element in a grid row means
  "not provided", so the existing source cell in that column stays untouched. An explicit `""` is
  a provided empty value that clears/writes the cell (existing padding around its content slot is
  preserved; a whitespace-only slot splits its padding evenly).
- Column extension width is `max(len(grid[i]))`. A short source row whose displayed cell has no
  source range (`Cell{-1,-1}`) is materialized when a provided grid element targets that column,
  filling intermediate missing cells with standard single-space padding on that row only. Pasted
  values therefore land in their intended target columns instead of silently no-oping or shifting.
- Existing raw spelling stays: container prefixes (indent/blockquote/list markers), each row's
  outer-pipe style, existing pipes/padding/escaped pipes, and all untouched cell bytes. Extra
  source cells beyond the table's column count are preserved.
- Header and delimiter column extension keep existing raw dash/alignment/spacing/prefix spelling
  and append only the new columns (default `AlignNone` `---`, standard single-space padding).
  When a table without outer pipes gets a newly appended row whose first or last cell is empty,
  the generated row falls back to full outer pipes so it remains valid GFM.
- If raw row scanning is unavailable for an abnormal/unmatchable row, `PasteTableCells` keeps the
  canonical fallback path (limited to that row/line; untouched rows keep their exact bytes).

### Line-ending preservation

- `internal/editing/table.go` uses EOL-aware insertion helpers (`lineEndingAt`,
  `lineEndingStyle`, `insertBeforeLine`, `insertAfterLine`, `insertLinesAfter`). LF, CRLF, CR and
  an EOF line without a trailing newline are preserved from the anchor line or nearest preceding
  line.
- `PasteTableCells` appends rows with the table's detected line ending. `InsertTableRow` and
  `InsertTableColumn` preserve the file's line-ending style. `InsertTableRow` still generates a
  canonical empty row; `InsertTableColumn` now rewrites rows through raw slots and preserves the
  existing delimiter spelling when recoverable, falling back to generated delimiter syntax only
  when raw recovery fails (see the second/third-round amendment below).

### Shell clipboard and selection contract

- `parseTableClipboard` keeps ragged rows without padding. It normalizes CRLF/CR to LF, drops
  exactly one trailing newline, and returns `nil` for `""`, `"\n"`, `"\r"` or `"\r\n"`. Examples:
  `"X\t"` -> `[["X",""]]`; `"\n\n"` -> `[[""],[""]]`; `"X\n\n"` -> `[["X"],[""]]`.
- `pasteTableSelection`: when `ctx == nil`, it sets status
  `"Paste failed: clipboard unavailable"`, consumes the event and returns `true`, leaving source
  and selection unchanged. Only an exact 1x1 grid expands to fill a multi-cell selection; a 1x2
  grid such as `"X\t"` does not expand. An empty/newline-only clipboard is a no-op that consumes
  the paste and leaves the selection unchanged.
- `cutTableSelection` copies then clears; a copy failure is still handled and leaves source and
  selection unchanged (see the second/third-round amendment below).
- `clearTableSelection` reports whether an existing selection was handled: no selection returns
  `false`; a direct call on a stale-version, invalid-table, all-empty or missing-source-cell
  selection still clears the selection, calls `Apply` and returns `true` without editing source.
  A normal clear remains one transaction/undo and returns `true`. Delete/Backspace with a live
  table selection (and no active cell) clear it and consume the key instead of falling through to
  the hidden main editor; UI routes first drop stale selections so stale keys fall through to the
  document (see the second/third-round amendment below).
- With a table selection and no active cell, `InputCommand` `"copy"`, `"cut"`, `"delete"`,
  `"paste"` and `"pasteAndMatchStyle"` act on the table selection; `cut`/`delete` do not fall
  back to the hidden main editor.
- `mainEditorContextMenu`: whenever a table selection exists, no cell is active and the selection
  version matches the document, menu Cut/Copy/Paste act on the selection rectangle, including
  right-clicking an unselected cell in the same table; `editorContextMenu` still appends the table
  commands according to `hoverCellSet`.

### Updated known limits

- The canonical raw fallback path only covers abnormal/unmatchable rows; normal rows stay
  source-preserving.
- Tab characters inside cell content still make TSV ambiguous. Empty or newline-only clipboard
  paste is a no-op; a single empty value cannot be represented through clipboard text (use
  Delete/Cut to clear cells).
- Table-selection TSV copy uses LF-normalized cell text (source is never rewritten). There is
  still no keyboard grid range-selection mode; inline math/images in cells stay source; only
  canonical `<br>` outside code spans is a display line break.
- Structural commands still generate canonical content syntax where noted: `InsertTableColumn`
  now uses raw rows and raw delimiter insertion when recoverable (see the second/third-round
  amendment below), while `DeleteTableColumn`, `SetTableColumnAlign` and the generated
  `InsertTableRow` row remain canonical; source-preserving delimiter extension also applies to
  `PasteTableCells` and row/column moves.
- Real-window and physical-platform manual matrices were not rerun for this amendment.

### Tests (amendment)

- `internal/editing/table_test.go`: `TestPasteTableCellsShortRows`,
  `TestPasteTableCellsColumnExtensionAlignsValues`, `TestPasteTableCellsRaggedGrid`,
  `TestPasteTableCellsExtraSourceCellsPreserved`,
  `TestPasteTableCellsPreservesDelimiterAndHeaderSpelling`,
  `TestPasteTableCellsQuotedAndListShortRows`, `TestPasteTableCellsLineEndings`,
  `TestInsertTableRowLineEndings`, `TestInsertTableColumnLineEndings`; parser-structure assertions
  also strengthened in `internal/editing/table_move_test.go`.
- `internal/shell/table_internal_test.go`: `TestParseTableClipboardRaggedAndLineEndings`,
  `TestPasteTableSelectionWithoutContextKeepsState`, `TestClearTableSelectionEmptyCellsIsHandled`,
  `TestDeleteKeyOnEmptySelectionDoesNotEditDocument`.
- `internal/shell/table_test.go`: `TestTableRaggedAndExplicitEmptyPaste`,
  `TestTableClipboardLineEndingsAndEmptyNoOp`, `TestTableSingleValueFillAndTabDoesNotFill`,
  `TestTableShortRowPasteFromMissingCells`, `TestTableSelectionPlatformCutDeleteAndUndo`,
  `TestTableSelectionMenuOnUnselectedCellCopiesTSV`.

## Amendment (2026-12-21, second/third editing round and second shell round): Raw-Row Finalization, Compact/Pipeless Safety and Stale Selection Policy

This amendment supersedes the earlier statements above that `InsertTableColumn` always generates
canonical delimiter/row syntax and that stale table selections are absorbed by table routing.

### Raw-row safety finalization and sanitization

- `internal/editing/table.go` centralizes `finalizeRawTableRow` for `MoveTableColumn`,
  `PasteTableCells`, `ClearTableCells` and `InsertTableColumn`. An already valid full row is left
  byte-for-byte untouched. If an edit leaves an empty first slot without a leading outer pipe, one
  leading `|` is added; an empty last slot without a trailing pipe gains one trailing `|`. If a
  slot's content ends with `\` and has no right padding immediately before a structural pipe (a
  slot separator or trailing pipe), one safe space is added (the parser trims it from cell text).
  This keeps compact/pipeless rows parseable when clearing, moving or inserting cells instead of
  dropping columns or letting the backslash escape a pipe.
- `SanitizeCellText` appends one trailing space when its result ends with `\`; raw-slot paths use
  `sanitizeCellTextBody` plus `finalizeRawTableRow` so the safe space appears only when a structural
  pipe follows. Appended rows in `PasteTableCells` also cover trailing-backslash cell values.
- `ClearTableCells` rewrites each affected row through raw slots and finalizes it, preserving
  padding, container prefix and line endings; it returns false when no source cell changes
  (including all-empty or source-less rectangles). Clearing first/last/all cells of a pipeless
  compact row keeps the table parseable.
- `InsertTableColumn` inserts a raw slot (`insertRawTableSlot`) in every row: pipeless left,
  middle and right insertion all yield valid GFM (empty edge cells gain required outer pipes),
  existing slot bytes and container/quote/list/task prefixes stay exact. When the delimiter row
  is raw-recoverable, `rawDelimiterRow` inserts a default `---` slot while keeping existing dash,
  alignment, spacing, prefix and outer-pipe spelling; `formatDelimiter` is only the fallback.
- The raw-row prefix scanner recognizes GFM task-list markers (`[ ]`, `[x]`, `[X]`) with MyGo's
  `taskMarker` rule, so Paste/Clear/Move/Insert keep a task-prefixed table's container and
  continuation prefixes. `rawTableRowFor` returns false when parser cell ranges exist but no
  candidate prefix matches, so callers take the safe canonical fallback instead of receiving
  unvalidated slots.

### Shell stale-selection and clipboard policy

- `tableSelectionValid()` defines a live selection: `tableSel != nil`, no active cell, source
  version match, parsed document present and table index valid. `dropStaleTableSelection()` clears
  an invalid selection and calls `Apply`; `Apply()` itself drops an invalid `tableSel`.
- All table-selection routes call `dropStaleTableSelection()` first (`InputCommand`
  copy/cut/delete/paste/pasteAndMatchStyle, Cmd+X/V/C, Backspace/Delete, InputPointerDown,
  `PastePlain`, `copySelection`, and menu callbacks via the validity check). A stale or invalid
  selection is cleared and the event returns false / proceeds through the normal document editor
  path instead of being swallowed.
- `copyTableSelection` without a UI context (`ctx == nil`) sets status
  `Copy failed: clipboard unavailable` and returns handled without panicking or changing source,
  selection or the hidden editor selection. `cutTableSelection` on a copy failure returns
  handled, keeping the selection and source unchanged. `pasteTableSelection` without a context
  keeps status `Paste failed: clipboard unavailable` (above).
- An empty or newline-only clipboard paste remains a no-op that consumes the paste and keeps the
  live `tableSel` reference/rectangle unchanged, without calling `Apply`, changing status or
  touching the editor selection (explicitly tested).
- `mainEditorContextMenu` adds selection Cut/Copy/Paste without an internal trailing separator;
  `editorContextMenu` appends one separator plus table commands only when a cell is hovered, so
  the menu has exactly one separator with hover and no trailing separator without hover.

### Updated known limits (second/third round)

- `InsertTableColumn` now preserves existing delimiter spelling when raw recovery succeeds;
  `DeleteTableColumn` and `SetTableColumnAlign` preserve container/quote/list/task prefix and
  outer-pipe style via generated syntax, but still canonicalize the delimiter content tokens.
  `InsertTableRow` generates a canonical empty row with the delimiter continuation prefix.
- Task-list table prefixes are supported. Compact pipeless short rows and abnormal/unmatchable
  raw rows fall back safely; a row finalized with an added pipe or backslash safe space receives
  the minimal structural repair and is not byte-identical to its pre-edit form (see ADR 0031).
- All prior clipboard/TSV limits remain (tab ambiguity, single empty value not expressible via
  clipboard text, LF-normalized TSV copy, no keyboard grid range selection, inline math/images
  stay source, only canonical `<br>` outside code spans, real-window/physical-platform manual
  matrix not rerun).

### Tests (second/third round)

- `internal/editing/table_test.go`: `TestSanitizeCellText`,
  `TestPasteTableCellsClearsCompactPipelessCells`, `TestPasteTableCellsTrailingBackslash`,
  `TestClearTableCellsCompactPipeless`, `TestClearTableCellsNoEditReturnsFalse`,
  `TestPasteTableCellsMixedLineEndings`, `TestInsertTableRowMixedAndEOFAboveLineEndings`,
  `TestInsertTableColumnMixedLineEndings`, `TestInsertTableRowAndColumnPreserveContainerPrefix`,
  `TestInsertTableColumnPipeless`, `TestTaskListTablePrefixPreserved`,
  `TestPasteTableCellsAppendsTrailingBackslashRows`.
- `internal/editing/table_move_test.go`: `TestMoveTableColumnCompactEmptyCells`,
  `TestMoveTableColumnTrailingBackslash`, `TestClearTableCellsTrailingBackslashNeighbor`,
  `TestMoveTableColumnCompactShortRowRoundtrip`, plus `TestMoveTableColumnShortRowExtension`.
- `internal/shell/table_internal_test.go`: `TestCopyAndCutTableSelectionWithoutContext`,
  `TestStaleTableSelectionCommandsFallThrough`,
  `TestStaleTableSelectionPlatformCommandsFallThrough`,
  `TestEditingDocumentWhileTableSelectedDropsStaleSelection`,
  `TestPasteTableSelectionEmptyClipboardKeepsSelection`.
- `internal/shell/table_test.go`:
  `TestTableSelectionContextMenuNoHoverHasNoTrailingSeparator`.

## Amendment (2026-12-21, final): Source Code Mode Invalidates Table Selections

- `tableSelectionValid()` returns false while `sourceMode` is true (in addition to nil
  selection, active cell, source-version mismatch and missing/invalid parsed table).
  `ToggleSourceMode()` explicitly clears `a.tableSel` (and ends an active cell if present) when
  switching modes, and `Apply()` drops any invalid `tableSel`. Entering Source Code Mode
  therefore immediately invalidates and clears a rendered-grid selection: old selections cannot
  copy TSV or edit hidden table cells while the source is visible, and leaving Source Code Mode
  does not revive the old selection (the user reselects cells in the restored live preview).
- `copySelection()` in Source Code Mode copies the visible raw source bytes instead of the
  filtered RenderedText or table-selection path (`filtered && !a.sourceMode`). All Cmd+C/X/V,
  Backspace/Delete, `InputCommand` copy/cut/delete/paste/pasteAndMatchStyle, `PastePlain` and
  menu/context-menu routes act on the source editor in Source Code Mode; table selection state is
  dropped/ignored, and toggling back restores live-preview decorations without changing source.
- Tests: `TestToggleSourceModeClearsTableSelectionAndRestoresPreview` and
  `TestSourceModeRoutesActOnSourceNotTableSelection` (`internal/shell/table_internal_test.go`).
- Updated limit: multi-cell table selection Copy/Cut/Paste and cell edits are unavailable in
  Source Code Mode; exiting requires a fresh selection. All prior clipboard/TSV limits remain.

## Amendment (2026-12-21, table expand option)

- Each table has a session-only expanded flag (`App.tableExpanded`, keyed by the table's first
  line, like scroll offsets and custom column widths); the source never changes. The default
  collapsed view keeps the 280 DIP `tableMaxGridHeight` clamp with inner vertical scrolling.
- Expanding uses `tableScrollBoxExpanded` (`Width(Fill)`, `Direction(Vertical)`,
  `Overflow(ScrollX)`, no `MaxHeight`): every row renders and the block height is measured from
  content, while wide tables keep horizontal inner scrolling. `tableBlockHeight(table, expanded)`
  estimates full row height for expanded blocks, and toggling resets the inner vertical offset,
  calls `Apply()` and `bumpTableLayout()`/`Relayout()` so lines below move with the block.
- The toolbar shows `Expand` (accessible label `Expand table`) or `Collapse`
  (`Collapse table`); the table context menu exposes the same `Expand table`/`Collapse table`
  item. Toggling does not edit source bytes or undo history.
- `tableScrollWheel` leaves vertical wheel events unconsumed when the table is expanded (the
  document scrolls), while horizontal wheel and Shift+wheel still pan the grid.
- Tests: `TestTableExpandCollapseOption` and `TestTableExpandKeepsHorizontalScroll` in
  `internal/shell/table_internal_test.go`.
- Limits: expansion is per-table session UI state keyed by the first line and resets if that line
  changes (same as custom widths); there is no global Expand All setting or shortcut.

## Amendment (2026-12-22): Keyboard Grid Range Selection

- A live rendered-grid selection (no active cell, matching source version and table, not in Source
  Code Mode) now owns grid navigation keys: Left/Right/Up/Down move focus by one cell clamped to the
  table edges; Shift+arrows extend a rectangular range from the existing anchor; unmodified arrows
  collapse the selection to the moved focus cell. Tab/Shift+Tab move focus one column right/left
  within the current row (bounded, no row wrap), and Home/End move focus to the first/last column
  (with Shift they extend from the anchor). Ctrl/Cmd+A and the platform `selectAll` command select
  the whole table only while a live grid selection exists; otherwise the document editor keeps
  select-all.
- Enter on a live grid selection opens the focused cell for editing through the existing
  `beginCell` path and clears the grid selection. Escape clears a live grid selection and returns
  keyboard focus to the document editor. Delete/Backspace, Cmd/Ctrl+X/V and Cmd/Ctrl+C keep their
  existing table-selection semantics on keyboard-selected ranges.
- Keyboard start paths: Shift+click / pointer drag still starts a grid selection, and Escape from
  an active cell now leaves a one-cell grid selection on that cell (second Escape clears it for
  the document). Starting a selection shows a short status hint
  (`Table selection: arrows move, Shift+arrows extend, Enter edit, Esc clear`). A shell-created
  selection also records the main editor selection it was made beside and becomes stale when that
  document selection moves, on top of the existing version, active-cell, source-mode and
  valid-table checks; stale key routes drop the selection and fall through.
- Moving focus scrolls the focused cell into the grid viewport through the table's existing
  persistent `ScrollState` and the rendered scroll-box/cell bounds, without editing Markdown source
  or moving the document viewport. Navigation calls `Apply` and leaves source, version, undo
  history and modified state untouched; the main editor selection is not moved by grid navigation.
- Tests: `internal/shell/tablekeys_test.go` (`TestTableKeyboardArrowNavigation`,
  `TestTableKeyboardShiftExtendAndClamp`, `TestTableKeyboardTabHomeEndAndSelectAll`,
  `TestTableKeyboardEnterOpensCellAndEscapeClears`, `TestTableKeyboardCopyDeleteAndUndo`,
  `TestTableKeyboardStaleSelectionAndDocumentArrows`, `TestTableKeyboardScrollsFocusIntoView`).
- Remaining limits: navigation does not cross between tables; no keyboard column resize or
  row/column reorder shortcut; Tab does not wrap to the next row (bounded within the row); no
  keyboard shortcut for table expand/collapse; the status hint is terse rather than a full help
  overlay; Cmd/Ctrl+Arrow chords remain with the editor/host. Existing merged-cell, inline
  math/image and TSV tab limits remain.

## Amendment (2026-12-24): Images in Inactive Table Cells (issue #19)

The earlier "inline math/images in cells remain source" limit applied before cell images were
implemented. Inactive cells now render images as native inline objects while active cells keep
their existing raw-source editing.

- **Detection and source ranges.** For an inactive cell's decoded local text, the existing
  synthetic cell parse (with document `DefinitionsText`) records `markdown.Image` nodes
  (inline, reference-style resolved through definitions, and link-wrapped) and standalone
  inline raw HTML `<img ...>` tags with a non-empty decoded `src`. Code spans, empty-src tags,
  tags inside source-only HTML containers and nodes spanning a decoded `<br>` line break stay
  source. Only the image's local byte range is cut out of the projected text pieces; hidden
  markers, emphasis/strong runs, entities, code spans and canonical `<br>` line breaks around
  it keep their existing projection and styles. Links enclosing an image (Markdown or raw HTML
  anchor) become the image's open destination; their hidden markers stay out of the display.
- **Native rendering.** Text runs and images are emitted into one `ui.RichText` paragraph, so
  text, multiple images, linked images and CJK content flow, wrap and follow column alignment
  together. Images use the existing async `imageLoader` with the same resolution rules as block
  images (document-relative, absolute, percent-decoded, base64 `data:`; PNG/JPEG/GIF; no
  network). While loading or for missing/unreadable/remote/unsupported destinations the cell
  shows an alt-text placeholder chip (empty alt falls back to `Image`); raw source is never
  shown and no UI-thread file I/O is added. Loader completion still uses the existing merged
  post -> `Apply` + `Relayout` path.
- **Sizing.** A loaded image uses its bitmap's pixel size in DIPs, never enlarged, narrowed to
  the cell content width (column width less cell padding and right border) with aspect ratio
  kept. Raw HTML `width`/`height` attributes are read as DIPs or percentages (percent width
  resolves against the cell content width); inline-style `width`/`height` override the
  attributes (`px` and percent width; percent height is ignored because a cell has no definite
  content height). With one explicit dimension the other is derived from the bitmap aspect
  ratio; with both explicit the box honors both (clamped to cell width). Width/height styles
  follow the table layout epoch, so column resizes re-fit images live.
- **Layout and accessibility.** Rows, the table grid and block height are measured from the
  actual `ui.RichText` content, so rows grow/shrink after async loads and column resizes;
  the collapsed 280 DIP viewport, inner scroll, expanded/collapsed table state, drag/resize
  handles and TSV selection/copy/cut/paste behavior are unchanged. The cell accessible label is
  the text pieces with each image named by its alt (or `Image`); image elements carry the same
  alt label and optional title tooltip. Active cell editing still edits the raw Markdown
  source; leaving the cell re-renders the image, and all rendering leaves source bytes
  byte-identical.
- **Tests.** `internal/shell/table_images_test.go` (Markdown image rendering/pixels, cell width
  fit/aspect, references, raw HTML attribute/style/percent-width sizing/percent-decoded path,
  mixed text/multiple images/CJK, links, placeholders, data URL, code-span source, active cell
  edit/leave, multi-line cells, column resize reflow, tall scroll, expanded/collapsed table
  source fidelity) and `internal/shell/table_images_internal_test.go` (blocked decode proves
  placeholder -> loaded row/block growth moves following text).
- **Remaining limits.** Active cell editors still show image Markdown as source (no inline
  image object in the cell editor); mixed inline images outside tables, headings and
  source-only HTML containers remain source; raw HTML img percent height, CSS `em`-based
  intrinsic sizing beyond `htmlcss` inline resolution, SVG/WebP and remote fetches remain
  unsupported; cell images have no separate resize/alt editor UI (HTML width/height/style are
  honored). Existing inline math, TSV tab and merged-cell limits remain.

- **Alt source clipping (#21).** Plain and styled projected pieces whose local source range
  intersects an image range are clipped or dropped, so entities, emphasis, code spans and
  escaped pipes in image alt text no longer leak fragments of the image's raw Markdown into
  the cell's visible or accessible text. Images still emit once at their exact source
  position and source bytes stay unchanged. Evidence:
  `TestTableImageAltSyntaxDoesNotLeakSource`.

- **Default expanded (ADR 0043, 2026-12-24).** Tables now start fully expanded at measured
  content height; the `tableExpanded` session map records only tables explicitly collapsed
  to the 280 DIP inner-scroll viewport. The toolbar/context toggle shows `Collapse table`
  first; collapsing resets inner scroll, expanding restores full height, and `Reload`
  clears the presentation state. Markdown source is untouched. Regression tests cover the
  expand/collapse option, tall-table inner scrolling, horizontal scroll preservation and
  table-cell image layouts.
