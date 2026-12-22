# Testing

The source buffer is authoritative; every test that renders must also prove the
bytes were not rewritten. The automated suite is the gate; the UI matrix below
covers what a headless Go test cannot (a real display, the OS clipboard, IME,
Ctrl+click and a process crash).

## Automated

```sh
gofmt -l .
go build ./...
go vet ./...
go mod tidy -diff
go test -count=1 ./...
go test -race -count=1 ./...
```

Focused and exploratory runs:

```sh
go test -count=5 ./internal/markdown ./internal/projection ./internal/shell ./internal/editing
go test ./internal/markdown -run '^$' -bench 'BenchmarkParse|BenchmarkMyGoParseAndEdit' -benchmem
go test ./internal/projection -run '^$' -bench BenchmarkProjectionBuild -benchmem
go test ./internal/markdown -run '^$' -fuzz FuzzParse -fuzztime=30s
go test ./internal/projection -run '^$' -fuzz FuzzProjection -fuzztime=30s
go test ./internal/shell -run 'Mermaid|Diagram' -v
go test ./internal/markdown ./internal/shell -run 'TestCode|TestFenced'
go test ./internal/shell -run '^$' -bench BenchmarkCodeLineTokens1MB -benchmem
go test ./internal/shell -run '^$' -bench 'BenchmarkCodeLineTokens1MB|BenchmarkCodeTokenCacheReuse1MB' -benchmem
go test ./internal/editing ./internal/shell -run 'SplitBlock|CtrlEnter'
go test ./internal/shell -run 'TableMove|TableMultiCell|TableDrag|TableRowDrag|TableColumnDrag|TableColumnResize|TableHorizontal|TableCustomWidth|TableWindowResize|TallTable|RawHTMLImage|ApplyReusesParsed|SourceVersion|TableInactive|TableActiveCellGrowth|TableColumnResizeReflows|TableTallMultiLine|TableMultiCellSelectionCopy|TableTSVPaste|TableSelectionContextMenu|TableColumnMovePreservesPaddedSpacing|TableColumnDragPreservesPaddedSpacing|TableRaggedAndExplicitEmptyPaste|TableClipboardLineEndingsAndEmptyNoOp|TableSingleValueFillAndTabDoesNotFill|TableShortRowPasteFromMissingCells|TableSelectionPlatformCutDeleteAndUndo|TableSelectionMenuOnUnselectedCellCopiesTSV|TableSelectionContextMenuNoHoverHasNoTrailingSeparator|ToggleSourceModeClearsTableSelection|SourceModeRoutesActOnSourceNotTableSelection|ParseTableClipboardRaggedAndLineEndings|PasteTableSelectionWithoutContextKeepsState|PasteTableSelectionEmptyClipboardKeepsSelection|ClearTableSelectionEmptyCellsIsHandled|DeleteKeyOnEmptySelectionDoesNotEditDocument|CopyAndCutTableSelectionWithoutContext|StaleTableSelection|EditingDocumentWhileTableSelectedDropsStaleSelection|TableExpandCollapseOption|TableExpandKeepsHorizontalScroll|DocumentTypographyDefaults' -v
go test ./internal/editing -run 'PasteTableCells|ClearTableCells|InsertTableRow|InsertTableColumn|MoveTable|TaskListTablePrefix|SanitizeCellText|DeleteTable(Row)?EOF' -v
go test ./internal/shell -run 'Mermaid(Inline|FullScreen|Narrow|FullScreenFit)' -v
go test ./internal/shell -run 'Image(FileChange|CacheRevalidates|Recheck|Stat|Load|Failure|Cache)' -v
go test ./internal/markdown ./internal/projection -run 'Script|SupSub' -v
go test ./internal/shell -run 'SupSub|TableCellSupSub' -v
go test ./internal/math -run 'Untie|Unicode|CJK|Display|Invalid|Empty|Key' -v
go test ./internal/markdown ./internal/projection -run 'Math|CJK' -v
go test ./internal/shell -run 'Math|TableCellMath' -v
go test ./internal/shell -run '^$' -bench 'BenchmarkEnsureParsedUnchanged1MB' -benchmem
PAPER_SCREENSHOT=1 go test ./internal/shell -run 'TestCodeSyntaxHighlightScreenshot|TestTableInteractionScreenshot|TestMermaidScreenshot|TestMathScreenshot'
go test -race ./internal/shell ./internal/projection ./internal/mermaid ./internal/math
```

Latest recorded run (2026-12-21, repo root, after the typography and table expand-option follow-ups):
`gofmt -l .` no output; `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...`, `go vet ./...`,
`go mod tidy -diff` (no diff) and `git diff --check` exit 0; `env -u DISPLAY -u
WAYLAND_DISPLAY go test -count=1 ./...` all 11 packages ok (editing 0.030s, shell 2.163s);
`env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./internal/editing ./internal/shell`
editing 1.116s, shell 12.158s, exit 0. No test failure occurred in that run.

The code highlighting tests cover `Node.CodeLines` offsets, language and alias token kinds across
Go/Rust/Python/JavaScript/TypeScript/JSON/HTML/CSS/SQL/YAML/TOML/Bash, multi-line tokenizer state,
container prefixes and CJK/emoji byte offsets, CRLF/CR normalized snapshots, malformed bytes,
open fences, reveal, language edit/undo, source fidelity and headless colored rendering. The
benchmark records synchronous tokenization cost (`BenchmarkCodeLineTokens1MB`); it runs only on
request.

Kernel-completion tests cover the bounded code-token cache (reuse, invalidation, entry/byte
bounds, single over-budget block, LRU order), safe Cmd/Ctrl+Enter splitting (paragraphs, quotes,
lists/tasks/ordered items, ATX/setext headings, nested containers, open fences closing before
paragraphs, refused structural markers, shell consumption of refused keys), emoji shortcode
boundaries around code spans/fences, heading anchors and slug collisions, outline repeat click,
block image percent paths/narrow fit/linked open/title tooltip/overwrite reload and same-size
same-mtime cache boundary, active-cell resize deferral, multi-line/list definitions, cached
definitions text in table cells, cross-block `<mark>` pairing, quote muting excluding code,
code backgrounds, nested empty quote reveal and prefixed comment copy.

Table drag/scroll tests cover row and column drag reorder with one undo (including a row
index beyond the column count and a drag while a cell is active), custom widths following a
moved column and resetting on column add/delete, derived column resize clamping to 88–1200
DIPs with unchanged source/height, narrow-window default refit vs custom widths, horizontal
wheel and Shift+wheel scrolling with end clamping and far-cell clicks, and custom-width
overflow creating a horizontal scroll. Headless screenshots are `docs/images/table-interaction.png`
and `docs/images/table-horizontal-scroll.png`.

Table multi-line/TSV tests (ADR 0030) cover canonical `<br>`/`<br><br>` line breaks in inactive
cells with inline styles across lines, soft wrapping of long CJK content inside derived column
widths, non-canonical `<br/>` and code-span `<br>` staying literal source, source round-trip and
accessible labels with newlines, live row/block growth and paragraph movement while typing in
the active cell, column resize causing wrapped-height reflow without source edits, tall tables
with mixed multi-line rows clamped to the 280 DIP viewport and scrolled to the far cell with a
fixed toolbar, variable-row-height drag reorder from rendered cell bounds with one undo,
rectangular cell selection Copy/Cut/Paste TSV (including CJK and Markdown cell spelling),
single-value fill, larger-grid row/column extension with untouched cells/alignment preserved and
one undo, selection context-menu Cut/Copy/Paste, and `PasteTableCells` unit cases (empty cells,
escaped pipes/line breaks, quoted table extension, invalid targets). Per-table Expand/Collapse
tests cover toolbar and context-menu toggling, full-height rendering with the last row directly
clickable, unchanged source, vertical wheel falling through to the document, Collapse restoring
the clamped viewport, and horizontal scroll preserved on expanded wide tables
(`TestTableExpandCollapseOption`, `TestTableExpandKeepsHorizontalScroll`). Headless screenshot:
`docs/images/table-multiline.png`.

Table move source-fidelity tests (ADR 0031) cover raw positional slot permutation for columns with
padded CJK cells, extra spaces/tabs, wide empty cells, non-three-dash/alignment delimiter
spelling, per-row mixed outer-pipe styles, escaped pipes, quoted/list/ordered-list/nested
container prefixes, CRLF/CR/mixed line endings and EOF without newline, short rows, extra cells
beyond table width, and byte-exact round trips. Row-move tests cover padded row text and
positional LF/CRLF/CR/mixed line endings with an unterminated EOF line. Shell tests cover
context-menu move and drag-handle reorder of padded tables plus undo, and the existing move
tests’ canonical outputs still pass.

Table ragged-TSV/EOL/selection-routing tests (ADR 0030/0031 amendments, 2026-12-21) cover:
`PasteTableCells` ragged grids (missing trailing elements leave existing source cells untouched,
explicit `""` clears/writes preserving padding), widest-row column extension aligning multi-column
values, short-row missing-source-cell (`Cell{-1,-1}`) materialization and intermediate
single-space padding, extra source cells beyond table width, header/delimiter/outer-pipe/prefix
spelling preservation on extension, quoted/list-prefixed short rows, LF/CRLF/CR and
EOF-without-newline paste/insert-row/insert-column endings, and parser-structure assertions
(`TestPasteTableCellsShortRows`, `TestPasteTableCellsColumnExtensionAlignsValues`,
`TestPasteTableCellsRaggedGrid`, `TestPasteTableCellsExtraSourceCellsPreserved`,
`TestPasteTableCellsPreservesDelimiterAndHeaderSpelling`,
`TestPasteTableCellsQuotedAndListShortRows`, `TestPasteTableCellsLineEndings`,
`TestInsertTableRowLineEndings`, `TestInsertTableColumnLineEndings`, with strengthened parse
assertions in `internal/editing/table_move_test.go`). Shell tests cover TSV clipboard parsing of
ragged rows/explicit empty/CRLF/CR/one-trailing-newline/empty-or-newline-only nil
(`TestParseTableClipboardRaggedAndLineEndings`), paste with no UI context reporting
`Paste failed: clipboard unavailable` and leaving source/selection unchanged
(`TestPasteTableSelectionWithoutContextKeepsState`), clear handling of all-empty, missing-source,
stale-version and invalid-table selections (`TestClearTableSelectionEmptyCellsIsHandled`),
Delete/Backspace on an empty table selection not editing the document or changing the main
editor selection (`TestDeleteKeyOnEmptySelectionDoesNotEditDocument`), UI ragged/explicit-empty
paste with undo (`TestTableRaggedAndExplicitEmptyPaste`), CRLF/CR/LF clipboard paste and
empty/newline-only no-op (`TestTableClipboardLineEndingsAndEmptyNoOp`), exact-1x1 fill vs
`"X\t"` 1x2 not filling (`TestTableSingleValueFillAndTabDoesNotFill`), short-row missing-cell
paste and column extension (`TestTableShortRowPasteFromMissingCells`), platform cut/delete on
table selection leaving the main editor selection/body alone with one undo
(`TestTableSelectionPlatformCutDeleteAndUndo`), and context-menu Copy on an unselected same-table
cell while a selection exists (`TestTableSelectionMenuOnUnselectedCellCopiesTSV`).

Table raw-safety and stale-selection tests (ADR 0030/0031 second/third editing round and second
shell round, 2026-12-21) cover: `SanitizeCellText` trailing-backslash safe space and raw-slot
finalization for compact/pipeless rows (`TestSanitizeCellText`,
`TestPasteTableCellsClearsCompactPipelessCells`, `TestPasteTableCellsTrailingBackslash`,
`TestPasteTableCellsAppendsTrailingBackslashRows`), compact/pipeless `ClearTableCells` keeping
table shape and returning false with no actual edit (`TestClearTableCellsCompactPipeless`,
`TestClearTableCellsNoEditReturnsFalse`, `TestClearTableCellsTrailingBackslashNeighbor`), mixed
LF/CRLF/CR and EOF-above insert/paste endings
(`TestPasteTableCellsMixedLineEndings`, `TestInsertTableRowMixedAndEOFAboveLineEndings`,
`TestInsertTableColumnMixedLineEndings`), raw-slot `InsertTableColumn` for pipeless left/middle/
right insertion and existing delimiter spelling (`TestInsertTableColumnPipeless`), container
prefix preservation across quote/list/task-list prefixes
(`TestInsertTableRowAndColumnPreserveContainerPrefix`, `TestTaskListTablePrefixPreserved`),
and compact column moves/trailing backslashes with explicit byte-roundtrip exceptions
(`TestMoveTableColumnCompactEmptyCells`, `TestMoveTableColumnTrailingBackslash`,
`TestMoveTableColumnCompactShortRowRoundtrip`).

Shell tests cover unavailable clipboard for copy/cut without panic and with state preserved
(`TestCopyAndCutTableSelectionWithoutContext`), stale table selection dropped with Cmd+X/V/C,
Backspace/Delete, PastePlain, and InputCommand copy/cut/delete/paste falling through to the
document editor (`TestStaleTableSelectionCommandsFallThrough`,
`TestStaleTableSelectionPlatformCommandsFallThrough`), Apply dropping a selection after a
document edit (`TestEditingDocumentWhileTableSelectedDropsStaleSelection`), empty/newline-only
clipboard paste keeping the same selection reference/rectangle without Apply/status changes
(`TestPasteTableSelectionEmptyClipboardKeepsSelection`), and the editor context menu with a table
selection and no hovered cell having no trailing separator
(`TestTableSelectionContextMenuNoHoverHasNoTrailingSeparator`).

Final-round tests (2026-12-21) cover Source Code Mode invalidating and clearing a live table
selection without touching source, restoring live preview on exit and allowing a fresh selection
(`TestToggleSourceModeClearsTableSelectionAndRestoresPreview`), and an injected version-matching
table selection being ignored in Source Code Mode so Cmd+C/X/V, PastePlain, Delete/Backspace and
InputCommand copy/cut/paste act on the visible raw source editor rather than table TSV/hidden
cells (`TestSourceModeRoutesActOnSourceNotTableSelection`). EOF-without-trailing-newline deletion
tests cover `DeleteTableRow` and `DeleteTable` for LF/CRLF/CR, preceding content, preceding blank
line and document-start boundaries with no orphan `\r`/`\n`
(`TestDeleteTableRowEOFNoTrailingNewline`, `TestDeleteTableEOFNoTrailingNewline`).

Inline HTML script tests cover paired `<sup>/<sub>` parsing with nested/entity/multiline/broken
fallbacks, projection descriptors and whole-span replacement with caret/tag reveal, shell
measured object width/labels and source-preserving reveal, and table-cell inner-text projection
plus inactive-cell shifted RichText spans. Screenshot evidence `docs/images/k2b-html.png` shows
raised superscript and lowered subscript text.

Inline-face and formatting tests cover `~~x~~` / `~x~` parsing and exact tilde markers (nesting,
CJK, incomplete input), `<u>/<ins>` pairing (plain text, attributes, CJK, uppercase, nested/markup
and newline fallbacks), composable projection `Style` masks for all 15 non-underline combinations
of bold/italic/strikethrough/code plus underline (`***x***`, `~~**x**~~`, `**~~x~~**`, `~~*x*~~`,
`~~***x***~~`, code combinations; fuzz invariants), rendered-copy marker stripping with
partial-selection source preservation, outline label masking, all prose token-kind/theme
combinations (prose text colour, code colour/monospace, Bold/Italic/Strikethrough flags, underline),
fenced-code token remapping categories, restored `TokenDeleted` default, active and inactive
combined table-cell styling, headless pixel checks that strike/bold/code/underline paint and that
combined faces paint together, `ToggleStrikethrough` as one undo step, Typora Strike shortcuts in
the editor and active cell, and the fixture corpus node.
`internal/editing/commands_test.go` covers SetHeading/AdjustHeading, ToggleQuote/ToggleList with
quote prefixes, ToggleFence (code + math, CRLF-preserving line endings), ToggleCode (multiple
spans, padded spans, whole-span unwrap), ToggleLink/InsertImage, ToggleWrap/ToggleUnderline,
SelectWord/DeleteWord (CJK), ClearInlineFormat (nested markers and `<u>/<ins>` pairs), InsertTable
(standalone lines, selection replacement, CRLF), InsertHardBreak, and one-undo assertions.
`internal/shell/shortcuts_test.go` covers Typora format/paragraph/editing/view chords, hard break
with code/source-mode fallback, source mode clearing/restoring projection without source edits,
and cell routing. Real-window light-theme screenshots (900×700, XWayland):
`docs/images/strikethrough-rendered.png`, `docs/images/strikethrough-revealed.png`,
`docs/images/strikethrough-active-cell.png`, `docs/images/strikethrough-command.png`, and
`docs/images/source-mode.png` (raw Source Code Mode).

Image revalidation tests cover off-UI file stat (blocking stat hook), cached-snapshot while
rechecking, size/mtime/existence reload, delete/recreate ready->failed->ready, same-size
same-mtime content revalidation after the injected cooldown (digest change decodes, identical
digest/touch does not), coalesced rechecks, and no decode duplication on repeated Apply.

Deferred-cleanup batch 1 tests cover document source-version caching and shell parse reuse on
selection-only Apply (edit fallback reparses; code tokens are not rebuilt), table row/column
moves with active-cell follow and one undo, tall-table clamped height and inner wheel scrolling,
Shift+click/drag multi-cell clearing and its undo, and standalone raw HTML `<img>` parsing,
projection, height, tooltip and line reveal. `BenchmarkEnsureParsedUnchanged1MB` records the
unchanged-source parse reuse cost (~360 ns/op, 0 allocs).

The Mermaid preview tests use a fake engine for the cache/async/error cases, so a suite run pays
the real Pele load once per real-renderer test: `TestMermaidRealRendererIntegration`,
`TestMermaidFamiliesParseWhole` and the whole-fixture link test. The review-fix tests cover a
revealed container's parent markers, a real `Tester.Resize`, loader/engine close, a palette-only
theme change, eviction with more diagrams than the cache bound, two diagrams, a CRLF document and
timeout/too-large cards. Mermaid interaction tests cover responsive/narrow fit and full-screen
fit (`TestMermaidNarrowWindowFit`, `TestMermaidFullScreenFit`), inline accessible controls with
zoom clamping, percentage label, reset, drag-pan clamping, Ctrl/Cmd+wheel vs plain wheel and
unchanged block height/source (`TestMermaidInlineZoomPanAndReset`), and the full-screen modal
open/zoom/drag/Ctrl/wheel/Close/Escape with unchanged caret and source
(`TestMermaidFullScreenViewer`). `go test -short ./...` skips those
dedicated real-engine tests and the screenshot; the fake-engine tests and the fixture link test
still run. Headless visual evidence is written only on request:

```sh
PAPER_SCREENSHOT=1 go test ./internal/shell -run TestMermaidScreenshot
```

Math rendering tests cover the `internal/math` Untie wrapper (inline/display/matrix/chem,
Unicode and CJK source, invalid-formula diagnostics, display wrapping, cache-key fields and
closed/empty engines), Markdown math nodes (multiline/single-line `$$`, `\[...\]`, CRLF,
open EOF, inline `$...$`/`\(...\)`/`$$...$$`, currency and escaped dollars, CJK byte ranges,
table cells), projection descriptors (block/inline hide, selection reveal, edge cases staying
source, table math excluded, CJK reveal), and shell behavior (display block height/placeholder/
previous-height retention, click reveal and shield, inline measured width/label and reveal,
loading source visibility, failure fallback for renders and engine init, coalesced queued edits
and stale results, cache bound and engine close, resize column reflow and real Untie integration).
The real Untie font load runs in `TestMathUntieIntegration` and the screenshot test, both skipped
in `-short`; the fake-engine tests cover the rest. Headless visual evidence is written only on
request:

```sh
PAPER_SCREENSHOT=1 go test ./internal/shell -run TestMathScreenshot
```

## Interaction motion (ADR 0033)

Phase 1 motion runs natively through MyGo's `ui.Transition`, `ui.Animation`,
`ui.Animated`, `ui.Menu.Style` and `ui.DialogBase`; tokens live in
`internal/shell/motion.go`. Headless tests cover hover easing/rest without
bindings or layout, table and diagram control hover, outline Enter/Exit, the
full-screen Mermaid modal Enter/Exit and reduced-motion scale, programmatic
scroll animation/landing/wheel cancel/retarget/reduced-motion jump/IME
cancellation, `JumpToSelection` glide, immediate menu edits, and unchanged
source/version/selection:

```sh
go test ./internal/shell -run 'TestMotion' -v
```

The shell tests use MyGo's headless `ui.Tester`; they exercise the real editor,
projection and image loader without a window. A caught fuzz crasher is replayed
by the ordinary seed test and kept in `internal/*/testdata/fuzz/`.

## What CI covers

`.github/workflows/ci.yml` runs the pure packages
(`markdown`, `projection`, `editing`, `document`, `recovery`, `boundary`,
`markdowntest`, `math`) on Ubuntu, macOS and Windows, with gofmt/vet and a Linux race
run. A Linux `ui` job additionally runs gofmt over the whole tree, `go build
./...`, `go vet ./...`, the headless `ui.Tester` shell/mermaid/math/boundary suites
(`go test ./internal/shell ./internal/mermaid ./internal/math ./internal/boundary`) and
focused `-race` tests; the same commands pass locally with `DISPLAY` unset.
Real-window rendering, OS clipboard, IME, real Ctrl/Cmd+click and
assistive-technology checks still need a desktop and stay in the manual matrix
below rather than pretending a headless runner is a desktop.

## Manual UI matrix

Use `all-features.md` (launch it with `./paper all-features.md`) as the document. Opening a
file is a launch argument only — there is no in-app open command or `Ctrl/Cmd+O` shortcut.
Run the same checklist on Linux, macOS and Windows when changing the shell, MyGo pin or
platform code.

| Area | Check |
|---|---|
| open/save | launch `./paper all-features.md` (opening is a launch argument; no in-app open dialog or `Ctrl/Cmd+O`); edit; Ctrl/Cmd+S writes; status shows `Saved` and the modified dot clears; no source normalization; a file changed/removed on disk refuses to save with `Not saved: …` |
| rendering | headings, quotes (continuous bar), nested lists, tasks, setext, rules, code, tables, images (relative, missing, data), inline HTML/comments (simple `<sup>/<sub>` raised/lowered and smaller; `<u>/<ins>` plain-text underline; entering the span reveals source), hard breaks, entities, links |
| strikethrough/inline faces | **Checked 2026-12-20, Linux light theme, real 900×700 window**: `~~x~~`/`~x~` render struck in ordinary text colour with tildes hidden; bold/italic/strikethrough/code compose across the 15 non-underline combinations (`***Bold Italic***`, `~~**Bold Strike**~~`, `**~~Strike Bold~~**`, `~~*Italic Strike*~~`, `~~***All Three***`, bold/italic/strike + code, CJK forms) in document and table cells; `<u>under</u>` renders underlined with tags hidden; clicking inside `~~**粗体删除线**~~` reveals its `**~~…~~**` markers while neighbours stay rendered; clicking the combined table cell activates it and keeps bold+strike with markers hidden; a 5-row table shows its last row after removing the extra vertical padding; real `Alt+Shift+5` on caret 0 inserts `~~~~`, typing `strike` yields source `~~strike~~abc def`, and `Ctrl+S` saves those exact bytes (shown rendered once the caret leaves the span). Screenshots: `docs/images/strikethrough-rendered.png`, `docs/images/strikethrough-revealed.png`, `docs/images/strikethrough-active-cell.png`, `docs/images/strikethrough-command.png`; underline compositions, dark theme and other platforms remain unchecked manually |
| code highlighting | recognized fenced-language blocks color comments/strings/numbers/keywords/types/functions and HTML tags/attributes in light and dark themes; unknown/no-language/Mermaid/indented fences stay plain monospace; entering the fence still reveals source with no byte changes |
| editing | typing, IME CJK, undo/redo (Cmd/Ctrl+Z, Shift), Typora format shortcuts (B/I/U/code/strike/link/image/clear), heading/paragraph/quote/list/fence/math/table commands, select/delete word, select scope, indent/outdent, paste plain, Shift+Enter hard break, Source Code Mode toggle without source edits, list continuation, Tab/Shift+Tab, task toggle as one undo, image click reveals its line |
| source mode | **Checked 2026-12-20, Linux light theme, real window**: Ctrl/Cmd+/ turns the rendered document into raw source (headings, markers, `<u>` tags, table pipes all visible, plain text without projection) without changing bytes; Ctrl/Cmd+/ again restores the preview; screenshot `docs/images/source-mode.png`. With a live table selection, entering Source Code Mode clears the selection (including highlight), Cmd+C/X/V, Delete/Backspace, Paste Plain and menu commands copy/cut/paste/delete the visible raw source instead of old TSV, and exiting does not revive the selection (a fresh live-preview selection works) |
| tables | click a cell edits it in place while the grid stays; both inactive and active cells show inline rendered text and styles (bold/italic/code remain after leaving a cell; the active cell hides markers at its boundaries, reveals them around a caret inside a construct, and keeps its inspected source spelling); canonical `<br>`/`<br><br>` show as real line breaks/blank lines and long CJK/English cell content wraps inside the column width, with row height, table block height and text below growing/moving live; `<br/>`/`<BR>`/`<br />` and code-span `<br>` stay literal; Tab/Shift+Tab move cells, Tab on the last cell adds a row; Enter goes down / adds a row at the end; Shift+Enter inserts `<br>`; Cmd/Ctrl+Enter adds a row; Cmd/Ctrl+Shift+Backspace deletes a row; toolbar add/delete row/column (inserted rows/columns and paste-appended rows keep LF/CRLF/CR/EOF-no-newline line endings; inserting a column preserves raw row/delimiter spelling when recoverable; compact/pipeless edge clears stay valid GFM; task-list-prefixed tables keep their prefixes); context menu "Move" moves rows/columns with the active cell following; right-click on the active cell offers cell Cut/Copy/Paste/Select All plus inserts rows/columns, deletes the table and sets alignment, while a right-click outside leaves the cell for the document menu; Escape returns to the editor; Shift+click / drag selects multiple cells, Delete/Backspace clears them as one undo (an all-empty or missing-source selection is still cleared and consumed without editing document text), Ctrl/Cmd+C/X or context Cut/Copy copies/cuts the rectangle as TSV (parser-trimmed cell source, LF-normalized rows; source not rewritten), platform cut/delete act on the table selection without touching the main editor selection/body, and Ctrl/Cmd+V / Paste Plain / context Paste pastes TSV from the selection top-left (missing ragged elements leave source cells untouched, explicit empty fields clear cells, short-row missing cells materialize with single-space padding, only an exact 1x1 value fills the selection, `"X\t"` is 1x2 and does not fill, larger TSV extends rows/columns with untouched cells/header/delimiter spelling preserved, CRLF/CR/LF clipboard rows paste alike, empty or newline-only clipboard is a no-op, one undo); right-clicking any cell in the table while a selection exists (even an unselected cell) offers selection Cut/Copy/Paste (exactly one separator before table commands when hovering a cell, none without hover); editing the document or another action invalidates/stales the selection, after which Cmd+X/V/C, Backspace/Delete, Paste Plain and platform copy/cut/delete/paste fall through to the normal document editor; copy/cut without a UI context report `Copy failed: clipboard unavailable` without panic and keep source/selection; empty/newline-only paste keeps the selection unchanged; Source Code Mode clears/invalidates table selection and routes all clipboard/delete/menu commands to visible raw source (no TSV copy or hidden-cell edits; exiting requires a fresh selection); EOF-without-newline last-row/table deletion removes the preceding LF/CRLF/CR ending cleanly with no stray newline bytes; drag a row gutter handle to reorder body rows (one undo, header fixed, variable row heights respected); drag a header grip to reorder a column (one undo, alignment follows); drag a header border to resize that column without changing the source, clamped to 88–1200 DIPs, reflowing wrapped rows and moving the content below; in a narrow window with many columns the table scrolls sideways with horizontal wheel or Shift+wheel (clamped, yielding at ends) and far cells remain clickable; tall tables (including multi-line rows) scroll inside their 280 DIP viewport while the toolbar stays fixed, and toolbar/context-menu Expand table reveals every row at full block height without changing source, turns the button into Collapse, leaves vertical wheel to the document, preserves horizontal scroll, and Collapse restores the 280 DIP viewport; undo/redo inside and outside the cell; holding Shift/Ctrl and Cmd/Ctrl+B stay in the cell; pasted line breaks become `<br>`; save includes the active field; typing `|`, CJK and pasted newlines keep valid GFM |
| reveal | caret in a heading/quote/list/task/rule/image/HTML line shows the exact source; leaving hides it; a table boundary caret keeps the grid, a selection strictly inside a table falls back to its source |
| find/replace | Cmd/Ctrl+F, Ctrl/Cmd+H (macOS Cmd+H), Cmd/Ctrl+Alt+F, next/previous, one replace, Replace All, Escape, one undo |
| outline | Ctrl+Shift+1 / macOS Cmd+Ctrl+1, Cmd/Ctrl+Shift+L and the status switch; headings list; click scrolls and keeps the caret; keyboard browse; hide returns typing |
| interaction motion | normal motion: hover outline switch/table toolbar/diagram controls eases colours (~90 ms); in-window menus and the full-screen Mermaid viewer enter/exit with short fade/slide/scale; the outline sidebar fades/slides in and out; outline click and anchor links glide the viewport (~180 ms) and wheel/pointer/key input cancels the glide mid-flight; switching the desktop's Reduce Motion preference makes scroll and modal scale jump at once while colour/opacity fades continue; source bytes, caret, selection and undo remain unchanged. Automated: `go test ./internal/shell -run 'TestMotion' -v`. **Not yet checked in a real window.** |
| clipboard | Cmd/Ctrl+C copies rendered text (complete constructs lose markers; whole table as TSV; Mermaid keeps fenced source); with a multi-cell table selection Cmd/Ctrl+C/X and context Copy/Cut write/cut the rectangle as TSV, and Cmd/Ctrl+V or context Paste fills/extends cells from the top-left as one undo; Cmd/Ctrl+Shift+C copies the source selection (LF-normalized snapshot for CRLF/CR files); link/HTML/image lines behave as documented; Ctrl/Cmd+V pastes plain text; active table cells use their own cell Cut/Copy/Paste |
| links | real OS Ctrl/Cmd+click a web/mail link opens it; F12; a relative path is left alone |
| Mermaid | **Headless verified 2026-12-22; Linux real-window recheck pending**: a tall CJK flowchart renders as native SVG under its heading; the whole fence is hidden; pressing the diagram reveals the exact source **in place** while the ready preview block stops drawing (Typora style; `docs/images/m5-mermaid-revealed.png`) with the caret at the block start; leaving the block restores the preview; wheel scrolling moves the document. Loading/error cards keep their diagnostic card and show source below it. Headless tests `TestMermaidPreviewBlock`, `TestMermaidClickReachesSource`, `TestMermaidRevealReplacesDiagram`, `TestMermaidKeyboardEntry`, `TestMermaidBlockInteractiveFollowsReveal` |
| Mermaid zoom/full screen | **Headless verified 2026-12-22; Linux real-window recheck pending**: inline controls sit at the text-column top-right with visible `Fit`; inline zoom grows the block height (no vertical crop; wider than the column clips sideways and drags) and shrinks back on `Fit` (`docs/images/m5-mermaid-inline-zoom.png`); full screen opens the `Mermaid flowchart diagram` modal whose picture viewport fills the whole stage; `Fit` re-fits after resize, zoomed images pan across the whole stage with drag/plain wheel/Shift+wheel/arrows, Ctrl/Cmd+wheel and pinch zoom around the pointer, double click toggles fit/2x and +/-/0/arrows operate it; Escape/Close/backdrop close (`docs/images/m5-mermaid-fullscreen.png`, `m5-mermaid-fullscreen-zoom.png`); zoomed SVG re-rasterizes at the zoomed layout size so paths/text stay sharp (`TestDiagramImageRaster`, `TestMermaidZoomRasterizesVectorAtZoomedSize`); headless tests `TestMermaidInlineZoomPanAndReset`, `TestMermaidFullScreenViewer`, `TestMermaidFullScreenUsesWholeStage`, `TestMermaidFullScreenPanZoomGestures`, `TestMermaidFullScreenFitAfterResize`, `TestMermaidFullScreenFit`, `TestDiagramMotionZoomAtAnchor`; Markdown bytes and caret unchanged throughout |
| Mermaid containers | a `mermaid` fence in a quote, nested quote, list, nested list, task or quote+list: clicking it reveals the exact source with no `│`, `•` or check box drawn over the fence; the buffer bytes do not change |
| Mermaid resize | with a tall diagram, resize the window shorter and taller: the diagram keeps its aspect at about 55% of the editor height, the revealed source stays on screen, and switching light/dark or editing keeps the previous height until the new render lands; narrowing the window re-fits the diagram to the editor column width without clipping or covering it with controls |
| Mermaid errors | **Checked 2026-12-20, Linux light real window**: an unsupported diagram shows the compact `Unsupported Mermaid diagram` / `Press the diagram to edit the source` card (`docs/images/m5d-mermaid-error.png`); pressing the card reveals the exact fenced source below it (`docs/images/m5d-mermaid-error-revealed.png`); headless tests cover syntax/line-position cards, timeout/too-large and raw-error non-leak (`TestMermaidErrorCard`, `TestMermaidRawErrorsDoNotLeak`, `TestMermaidTimeoutAndTooLargeCards`); no blank block or raw goja/Pele text |
| Mermaid theme/height | **Checked 2026-12-20, Linux real window**: light (`docs/images/m5d-mermaid-light.png`) and dark via a private settings portal (`docs/images/m5d-mermaid-dark.png`) both draw legible CJK diagrams in their palette with readable controls; a tall diagram is clamped to about 55% of the editor viewport with source reachable; resizing to 480×700, 900×400, 900×700 and 1280×800 re-fits the diagram to the editor column and keeps controls reachable (`docs/images/m5d-mermaid-narrow.png`, `m5d-mermaid-large.png`); `TestMermaidHeightClamp`, `TestMermaidHeightFollowsResize`, `TestMermaidNarrowWindowFit`, `TestMermaidThemeChangeRendersAgain`, `TestMermaidPaletteOnlyThemeRendersAgain` |
| Mermaid CJK/IME | CJK labels render and edit in the revealed source; headless IME composition commit (`Tester.Compose` + `Type`) inside a revealed block inserts `中文` at the caret, keeps the fence source byte-exact and undoes in one step (`TestMermaidCJKIMECompositionInRevealedBlock`); a physical OS input method inside the revealed block remains a per-platform manual pass |
| Mermaid copy | Cmd/Ctrl+C over a whole Mermaid block copies the full fenced source (fences and any quote/list prefix); Cmd/Ctrl+Shift+C copies the selected bytes; paste into another Mermaid-aware editor renders |
| Mermaid accessibility | **Checked 2026-12-20, real AT-SPI tree on Linux**: application `paper` exposes `grouping`/`image` named `Mermaid flowchart diagram`, buttons `Zoom out Mermaid diagram`, `Zoom in Mermaid diagram`, `Reset Mermaid diagram zoom`, `Open Mermaid diagram full screen`, label `100%`, and the error/loading cards as named groups; modal opens and Escape restores focus (real window check); audible VoiceOver/Narrator speech and macOS/Windows AT checks remain platform manual passes; headless tests cover the same roles/names and no focus trap |
| Math | `$$...$$` and `\[...\]` blocks render centered as native formulas with no syntax visible; move the caret into any line and the exact TeX source appears below the still-drawn formula, leave and it hides; click the hidden formula once reaches the source and pressing the revealed formula does not move the caret; narrow/wide window resize re-wraps long display formulas and centers them; inline `$...$`/`\(...\)` render on the text baseline with readable spacing and source reveal on caret entry while neighboring formulas stay drawn; unclosed/empty/EOF-no-newline blocks stay source; table-cell math stays raw `$...$` text; `$5 and $10`/escaped `\$5` stay currency text; invalid formulas fall back to editable source; light/dark switch keeps the formula colors legible (theme semantic ink, danger and placeholder); copy from a rendered block/line follows source semantics; VoiceOver/Narrator names formulas from Untie alt text (or `Math formula: …`) |
| Math CJK/resize | put CJK near/inside math: source bytes stay unchanged and reveal works; `\text{中文}` shows Untie's visible recovery placeholder (no CJK font fallback) without corrupting the source; switch light/dark and resize while a formula is loading; a tall display formula is not clipped by a fixed block and a revealed source remains reachable |
| recovery | kill the process with unsaved edits, reopen: the draft returns and the `.md` is unchanged; normal close saves and drops the draft; a refused save keeps it |
| accessibility | VoiceOver/Narrator: outline tree named with levels, task names/states, image alts, find bar fields, status Outline switch |
| narrow window | status row stays one line/elides; Outline switch remains reachable; a wide image re-fits or clips without breaking layout; Mermaid re-fits to the narrower editor column with reachable controls; a multi-column table re-fits its default column widths and scrolls horizontally with wheel/Shift+wheel |

The crash-recovery kill and the real OS Ctrl+click are manual by design; both
were checked by the owner (the #9 crash check is closed). The wider matrix stays
manual for each platform/MyGo pin. The M5d Mermaid rows and the table-cell CJK IME
row were checked on Linux real windows / AT-SPI and headless composition tests on
2026-12-20; audible OS speech, physical IMEs and macOS/Windows real windows remain
per-platform manual passes when those platforms are available.

## Known product limits

- Math previews natively through `internal/math` (Untie v0.5.1, embedded unmodified STIX Two
  Math SIL OFL 1.1; ADR 0028). Display blocks and measured inline formulas draw from Untie's
  display list through MyGo `Painter`/`Path`; selection reveal, failure fallback to source,
  loading inline source, column resize reflow and Unicode/CJK tests are included. Limits: math
  inside table cells stays raw source; no CJK font fallback (`\text{中文}` uses Untie's visible
  recovery diagnostics); tall inline formulas keep one editor row; display blocks have no height
  clamp; single-dollar math uses MyGo `ExtDollarMath` currency heuristics; the cache is bounded
  by entry count (128, current-frame pinned) and the worker is cancelled but not joined on close;
  `$$...$$` in inline text parses as a display-flagged inline formula; no math source-map/caret
  editing or persistent cross-launch cache. Mermaid previews through `internal/mermaid` (Pele
  1.13.0 in goja) as native SVG; see ADR 0018 and M5 below.
- A Mermaid fence whose closing fence is the file's last byte with no trailing newline stays
  source-only, because MyGo cannot hide an unterminated final line; the app never appends a newline
  to the source to make it hideable.
- Mermaid clickable nodes and the EOF closing-fence-without-newline case remain unimplemented;
  responsive fit caps diagrams at the editor column (≤640 DIP) and tall diagrams are scaled to
  55% of the viewport rather than scrolled inside; zoomed SVG is re-rasterized at the zoomed
  layout size (sharp) until MyGo's 4096-device-pixel per-side picture cap, beyond which a
  residual pose scale keeps it visible but softer; inline/full-screen zoom (0.5–4, double-click 2×)
  and pan are derived UI state keyed by diagram source for the session; inline zoom grows the block
  height and clips only width beyond the editor column; the full-screen viewport fills the stage
  with pointer-anchored wheel/pinch zoom, wheel/Shift+wheel pan, double-click toggle and keyboard
  +/-/0/arrows; ready-diagram editing shows source in place (Typora, ADR 0034) while loading/error
  cards keep their diagnostics; renders still update asynchronously with no debounce; Mermaid
  fidelity follows Pele's Mermaid 12.1.0 target, not Mermaid.js pixel-for-pixel; the parsed-SVG cache
  is process-lifetime and bounded to 64 entries / 32 MiB, but entries the current projection shows
  are pinned so a document with more simultaneous diagrams exceeds that bound until they leave it.
- Closing the window cancels an in-flight diagram render and the worker closes the engine; the UI
  does not join a render, so a renderer that ignored its context could delay that close by its own
  deadline (the real renderer honors it).
- Raw HTML blocks (`div`, `details`) stay source; inline HTML tags hide except tags whose effect
  cannot be drawn. A standalone single-line raw HTML `<img src alt title>` block renders as a
  native block image (ADR 0023); inline or mixed HTML images remain source. `<mark>` spans paint
  a background and quote text is muted (code lines excluded); simple inline `<sup>/<sub>` pairs
  render smaller and baseline-shifted via measured replacement objects (ADR 0027), while nested
  markup/entities/multiline pairs fall back to plain inline text and active table-cell editors
  show the inner text at normal baseline.
- A block image decodes percent paths, fits the editor content width (width refit deferred
  while a table cell is active), shows its title as a native tooltip, opens when linked, and
  reloads when file existence/size/mtime changes without touching the source. Validation runs
  off the UI thread: requests return the cached bitmap immediately while one coalesced recheck
  runs on the worker, and file bytes are re-read and SHA-256 hashed after a 2-second cooldown
  so a same-size/same-mtime rewrite is detected on a later request (identical bytes only update
  metadata). Limits: rechecks are request-driven (no filesystem watcher; an idle window does
  not poll), large visible images are re-read/hashed periodically on the worker, data URLs are
  not rechecked, source headers over 16384 px side / 64 Mi pixels placehold, and inline images
  mixed with text or in headings/table cells stay source while reference-style images are
  promoted.
- Kernel limits: Cmd/Ctrl+Enter is refused inside structural markers/hidden blocks; multi-line
  setext titles only open after the block; code tokenization is synchronous on a changed block
  (bounded LRU cache reuses unchanged blocks); heading slugs are lowercase/percent/duplicate
  mapped. Source snapshots and parsed docs/derived caches are reused while the source version is
  unchanged (~360 ns/op); any edit still falls back to a full parse (stateful incremental parser
  diffing deferred).
- Table limits: row/column drag reorder (`Move row N`/`Move column N` grips) and derived
  column resize (`Resize column N`, 88–1200 DIPs) are implemented, plus horizontal inner
  scrolling via wheel/Shift+wheel; custom widths are session-only, keyed by the table's first
  line and reset on column-count changes or line shifts; drag handles are omitted while that
  header cell is active; the horizontal scrollbar is MyGo's overlay bar. Cells render canonical
  `<br>` breaks and soft-wrap from content, rows grow automatically, the table block is measured
  from content, and the grid viewport is capped at 280 DIP (mixed single/multi-line rows scroll
  by actual pixel height) unless the table is expanded; each table has a session-only
  Expand/Collapse toggle (toolbar and context menu, keyed by first line like widths; resets on
  line shifts/restart) that removes the vertical clamp, keeps horizontal inner scroll and
  leaves vertical wheel to the document; row reorder maps pointer Y through rendered cell bounds. Multi-cell
  selection uses Shift+click or pointer drag with TSV Copy/Cut/Paste (single-value fill and
  automatic row/column extension, one undo) and Delete/Backspace clearing; an in-grid keyboard
  range-selection mode remains deferred. Row/column moves preserve spacing, per-row outer pipes,
  delimiter token spelling, task-list prefixes and positional line endings (ADR 0031); a short row
  that needs a newly materialized inner slot uses standard single-space padding for that row
  only; `finalizeRawTableRow` adds required leading/trailing pipes for empty edge cells and a
  parser-trimmed safe space for trailing backslashes before structural pipes, so repaired rows
  keep structure/values on reverse moves but not necessarily bytes. `InsertTableColumn` now
  preserves raw rows/delimiter spelling when recoverable; `InsertTableRow`, `DeleteTableColumn`
  and `SetTableColumnAlign` still generate canonical row/delimiter content syntax (prefix/outer-pipe
  and line-ending style preserved). `tableSelectionValid`/`dropStaleTableSelection` make `Apply`
  and all input routes drop stale selections and fall through to the document editor; copy/cut
  without a UI context report `Copy failed: clipboard unavailable` without panic and keep state;
  empty/newline-only paste keeps the live selection unchanged, and the context menu has exactly
  one separator with hover and no trailing separator without hover. Remaining limits: non-canonical
  `<br/>`/`<BR>`/`<br />` spellings and code-span `<br>` stay source text; inline math/images in
  cells stay source; tab characters inside cell content make TSV ambiguous; empty/newline-only
  clipboard paste is a no-op and a single empty value cannot be represented via clipboard text
  (Delete/Cut clears); TSV copy is LF-normalized; no merged cells or structural delete of
  selected rows/columns from the range selection; table selection/cell editing is unavailable in
  Source Code Mode (entering clears the selection; exiting requires reselecting); EOF-without-
  newline row/table deletion removes the preceding line ending cleanly; real-window/physical-
  platform manual matrix not rerun.
- Rendered copy through the app uses the LF buffer snapshot, so a CRLF/CR file's
  copy is LF-normalized; direct `editing` tests cover CRLF/CR preservation.
- The outline is session-only and its rows are visually indented; task names can
  repeat when two tasks share text and state.
