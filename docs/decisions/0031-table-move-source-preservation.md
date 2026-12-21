# ADR 0031: Table Row/Column Moves Preserve Source Spacing, Pipe Style and Line Endings

- Status: Accepted
- Date: 2026-12-20
- Related: ADR 0001 (source is authoritative), ADR 0019/0025 (table editing/drag),
  ADR 0030 (table multi-line/auto-height/TSV clipboard), owner report: moving table rows or
  columns changed source spacing (missing or extra spaces), requested normalization.

## Context

Row moves (`editing.MoveTableRow`) already reordered whole source lines, but its validation
counted only LF newlines and its replacement joined lines with `"\n"`, so CRLF/CR/mixed endings
could be normalized or the move refused. Column moves (`editing.MoveTableColumn`) rebuilt every
row and the delimiter row with `formatRow`/`formatDelimiter`: extra padding spaces, wide empty
cells, per-row outer-pipe variants, non-three-dash alignment tokens and delimiter spacing were
all canonicalized. A table inside a list could also lose its list-marker prefix because the
header row was reformatted from a prefix found by whitespace/quote scanning alone.

## Decision

1. **Column moves permute cell content inside positional slots.** A raw row scanner mirrors
   MyGo's `splitRow` rule (unescaped pipes only, spaces/tabs trimmed, optional leading and
   trailing pipes, trailing pipe plus trailing whitespace as outer syntax). It splits each row
   line into container prefix, leading outer pipe, raw cell slots and trailing suffix. Each
   slot records its original left padding, trimmed content and right padding. A column move
   computes `newToOld` order; at each output position the position's original left/right padding
   stays fixed and only the moved cell's trimmed content changes. Every pipe, space, tab, dash
   count/alignment token and empty-cell padding stays at its byte position; for already valid
   rows moving back restores the source byte-for-byte (see the 2026-12-21 amendments for the
   exception when `finalizeRawTableRow` must add a required pipe or backslash safe space).
   Delimiter rows use the same slot movement, so alignment tokens move with their columns without
   reformatting delimiter syntax.
2. **Prefix recovery uses parser cell ranges.** For header/body rows the scanner tries candidate
   prefixes after indentation, blockquote and list markers (bullet or ordered), splits the
   remaining body and picks the candidate whose trimmed cell ranges exactly match
   `markdown.Table.Cells`. This preserves list/quote container prefixes and supports rows that
   have extra cells beyond the table's column count (the parser only records the first columns,
   and extra raw slots are preserved in place). Delimiter rows use the indentation/quote prefix
   scanner. Rows that are shorter than the column count keep raw positioning when their present
   cells still land in existing positions; extending a short outer-pipe row materializes missing
   slots with standard single-space padding for that row only.
3. **Row moves keep line text and positional line-ending bytes.** `MoveTableRow` extracts each
   moved row's text, records the exact bytes between consecutive row lines (LF, CRLF, CR, mixed),
   reorders only the text, and re-emits lines separated by those original positional endings.
   The range still ends before the final moved line's ending, so CRLF/CR files and an
   unterminated EOF final line remain exact. Non-contiguous rows are refused without edits.
4. **Scope.** Inserting/deleting rows or columns and changing alignment generate structural
   delimiter/row syntax where needed; `InsertTableColumn` was later amended to raw-slot insertion
   preserving recoverable row/delimiter spelling (see the second/third-round amendment). This
   decision covers row/column position moves and their UI paths (context `Move` and drag
   handles). Paste/overwrite operations remain governed by ADR 0030 and preserve untouched cells'
   raw spelling.

## Consequences

- Moving rows or columns is a source-preserving reorder for valid rows: no missing/extra spaces,
  no collapsed empty-cell padding, no changed delimiter dash/space spelling, no added/removed
  per-row outer pipes, no lost list/quote/task prefixes, and no line-ending normalization.
  Exception: when `finalizeRawTableRow` must add a required leading/trailing pipe or backslash
  safe space (compact/pipeless empty edge cell or a backslash immediately before a structural
  pipe), that row receives the minimal valid structural repair; reverse moves preserve table
  structure and cell values, not necessarily bytes.
- Reordering a column twice restores the original source bytes when no finalize repair was needed
  (already valid/padded/outer-pipe rows, moves among existing slots and the compact short-row
  cases); rows repaired by `finalizeRawTableRow` keep structure/values but not necessarily bytes.
  Row moves preserve file line ending style and EOF no-final-newline state.
- Tests: `internal/editing/table_move_test.go`
  (`TestMoveTableColumnPreservesSourceSpacing` cases for padded CJK cells, delimiter variants,
  mixed pipes, wide empty cells, escaped pipes, quoted/list/ordered-list/nested-prefix tables,
  tabs, CRLF/CR endings and EOF-no-newline, short rows, extra cells; round-trip identity;
  `TestMoveTableColumnShortRowExtension`; `TestMoveTableRowPreservesSpacingAndLineEndings`
  for padded cells, CRLF/CR/mixed endings and EOF no-newline).
  `internal/shell/table_test.go` `TestTableColumnMovePreservesPaddedSpacing` and
  `internal/shell/table_drag_internal_test.go` `TestTableColumnDragPreservesPaddedSpacing`
  cover context-menu and drag UI paths plus undo.
- Limits: a short row that requires a newly created middle/leading slot cannot exist without
  generating that row's structural padding (standard single spaces); extra cells beyond the
  table width remain untouched rather than participating in table columns; no other structural
  table command is reformatted by this decision.

## Amendment (2026-12-21): Generated-Line EOL Preservation and Paste Extension Scope

- EOL-aware line insertion (`lineEndingAt`, `lineEndingStyle`, `insertBeforeLine`,
  `insertAfterLine`, `insertLinesAfter`) now also applies to `InsertTableRow`,
  `InsertTableColumn` and rows appended by `PasteTableCells`: LF/CRLF/CR and EOF without a
  trailing newline are preserved from the anchor or nearest preceding line.
- `PasteTableCells` column extension now uses the same raw-slot reconstruction as column moves:
  existing header/delimiter/cell spelling (dash counts, alignment tokens, spacing, prefixes,
  per-row outer-pipe styles, escaped pipes, untouched cells) is kept and only new columns are
  appended (default `AlignNone` `---`, standard single-space padding). A pipeless newly appended
  row with an empty first/last cell falls back to full outer pipes for valid GFM; extra source
  cells beyond the table width remain untouched.
- Scope clarification: this decision covers row/column position moves and the existing structural
  extension performed by paste. `InsertTableRow` generates a canonical empty row;
  `DeleteTableColumn` and `SetTableColumnAlign` generate canonical delimiter content tokens
  (keeping prefix/outer-pipe style); `InsertTableColumn` was changed in the second/third editing
  round to raw-slot insertion and preserves existing delimiter spelling when raw-recoverable (see
  the next amendment).
- Regression coverage: `TestInsertTableRowLineEndings`, `TestInsertTableColumnLineEndings`,
  `TestPasteTableCellsLineEndings`, `TestPasteTableCellsPreservesDelimiterAndHeaderSpelling`
  (plus the ragged/short-row editing tests listed in the ADR 0030 amendment).

## Amendment (2026-12-21, second/third editing round): Raw-Row Finalization, Backslash Safety, Compact/Pipeless Rows and Task Prefixes

This amendment records the raw-row hardening follow-up and supersedes the byte-exact round-trip
wording in Decision 1 and Consequences for rows that require a structural repair.

- **Shared safety finalizer.** `finalizeRawTableRow` is applied after `MoveTableColumn`,
  `PasteTableCells`, `ClearTableCells` and `InsertTableColumn` raw-slot edits. Already valid
  full rows are not rewritten. It adds a leading `|` when the first slot is empty and the row has
  no leading outer pipe, a trailing `|` when the last slot is empty and the row has no trailing
  pipe, and one safe padding space when a slot ends with `\` with no right padding immediately
  before a structural pipe (slot separator or trailing pipe; the parser trims the space from cell
  text). This prevents compact/pipeless row clearing, moving or insertion from dropping a column
  or letting a backslash escape the next pipe.
- **Backslash sanitization.** `SanitizeCellText` appends a trailing space when its result ends
  with `\`. Raw-slot paths use `sanitizeCellTextBody` and rely on `finalizeRawTableRow` to add
  that space only when a structural pipe actually follows; appended rows with trailing-backslash
  values are covered too.
- **Compact/pipeless clear.** `ClearTableCells` rewrites each affected row through raw slots and
  finalizes it, preserving existing padding, container prefixes and line endings; it returns
  false when there is no actual source edit. Clearing leading/trailing/all cells of a pipeless
  compact row leaves a valid table with the same cell shape.
- **InsertTableColumn is now raw-preserving.** `insertRawTableSlot` inserts a standard
  single-space-padded empty slot into each raw row; pipeless left/middle/right insertion produces
  valid GFM (empty edge cells gain required leading/trailing outer pipes), existing slot bytes and
  container/quote/list/task prefixes stay exact. If `rawDelimiterRow` recovers the delimiter row,
  a default `---` slot is inserted while preserving existing dash, alignment, spacing, prefix and
  outer-pipe spelling; `formatDelimiter` is only the fallback when recovery fails.
- **Task-list prefixes.** `rawTablePrefixCandidates` recognizes GFM task markers `[ ]`, `[x]` and
  `[X]` following MyGo's `taskMarker` rule (four-byte advance, followed by non-empty text after
  whitespace), so Paste/Clear/Move/Insert preserve task-list header and continuation prefixes.
  `rawTableRowFor` returns false when parser cell ranges exist but no candidate prefix matches,
  letting callers take the safe canonical fallback instead of using unvalidated slots.
- **Short-row move padding.** `moveRawTableRow` adds a right padding space to the formerly last
  cell only when the move creates a new separator after it. Moves confined to existing slots keep
  every padding byte untouched, so compact short rows such as `|1|2` / `|1|2|` round-trip
  byte-for-byte.
- **Round-trip exception.** When `finalizeRawTableRow` must add a leading/trailing pipe or a
  backslash safe space, the resulting source is the minimal valid repair: reversing the move
  restores the table structure and cell values, but not necessarily the original bytes (for
  example a pipeless trailing empty cell moved to leading, a no-trailing-pipe empty last cell, or
  a trailing-backslash cell moved into a compact slot before a pipe). Byte-identical round trips
  remain guaranteed for already valid/padded/outer-pipe rows, moves among existing slots, and the
  compact short-row cases above; rows requiring a newly materialized slot use the generated
  fallback with standard single-space padding for that row only.
- **Scope clarity.** `InsertTableColumn` is now source-preserving for recoverable rows and
  delimiter rows. `InsertTableRow` still generates a canonical empty row,
  `DeleteTableColumn` / `SetTableColumnAlign` still generate canonical delimiter tokens (with
  preserved prefix/outer-pipe style), and extra cells beyond the table width remain untouched.
- **Regression coverage:** `internal/editing/table_move_test.go`
  (`TestMoveTableColumnCompactEmptyCells`, `TestMoveTableColumnTrailingBackslash`,
  `TestClearTableCellsTrailingBackslashNeighbor`,
  `TestMoveTableColumnCompactShortRowRoundtrip`, `TestMoveTableColumnShortRowExtension`) and
  `internal/editing/table_test.go`
  (`TestPasteTableCellsClearsCompactPipelessCells`, `TestPasteTableCellsTrailingBackslash`,
  `TestClearTableCellsCompactPipeless`, `TestClearTableCellsNoEditReturnsFalse`,
  `TestInsertTableColumnPipeless`, `TestTaskListTablePrefixPreserved`,
  `TestInsertTableRowAndColumnPreserveContainerPrefix`,
  `TestPasteTableCellsAppendsTrailingBackslashRows`,
  `TestInsertTableRowMixedAndEOFAboveLineEndings`, `TestInsertTableColumnMixedLineEndings`,
  `TestPasteTableCellsMixedLineEndings`).

## Amendment (2026-12-21, final): EOF-Without-Trailing-Newline Row and Table Deletion

- When the final body row is at EOF without a trailing line ending (LF/CRLF/CR),
  `DeleteTableRow` moves the edit start to the previous line's text end
  (`LineTextEnd(line-1)`), removing the previous line's complete ending together with the target
  row through EOF. The previous line text remains intact and unterminated, with no orphan `\r`
  or `\n`; non-EOF row deletion keeps its existing behavior.
- `DeleteTable` at EOF without a trailing line ending similarly moves its start to
  `LineTextEnd(t.First-1)` when the table does not begin at byte 0; a table at document start
  keeps start 0 and deletes through EOF. Preceding content stays intact (a preceding blank line
  leaves the earlier separator as expected), LF/CRLF/CR leave no stray line-ending bytes, and
  non-EOF deletion still takes the trailing blank separator as before.
- Tests: `TestDeleteTableRowEOFNoTrailingNewline` and `TestDeleteTableEOFNoTrailingNewline`
  (`internal/editing/table_test.go`, covering LF/CRLF/CR, preceding content, preceding blank
  line and document-start boundaries).
