# Latest Session Handoff

## Session

- Date/time: 2026-12-21 (Asia/Shanghai)
- Agent role: Architect/review + multi-subagent orchestration (final documentation sync after serial multi-subagent fixes: multiple editing-layer rounds, multiple shell-layer rounds and multiple read-only review rounds; this docs pass was the sole writer and modified documentation files only, while a read-only verifier reviewed code concurrently)
- Workspace / repository path: /home/nikki/Documents/go/paper
- Branch: main (all changes **uncommitted** in working tree; no commit, push, merge or PR)
- Related ADRs: `docs/decisions/0030-table-multiline-autosize-range-clipboard.md`,
  `docs/decisions/0031-table-move-source-preservation.md`

## Typography follow-up (late 2026-12-21)

- Owner request: "默认字体大小太小了，先调大一些".
- Changes: added shared `documentFontSize float32 = 16` plus script ratio constants in
  `internal/shell/shell.go`; main editor `State.Font.Size` is 16 DIP; heading sizes are
  32/28/24/21/18/16; inactive and active table cell fonts are 16 DIP; table `<sup>/<sub>` spans
  and `scriptReplacement` use the body font ratios (0.72×, baseline +0.30×/−0.18×); inline math
  size is 16 DIP; `TestDocumentTypographyDefaults` covers editor/table/active-cell/heading/script/
  math defaults; the tall-table scroll test scrolls far enough for the taller rows.
- Verification (executed after the change, all exit 0):
  `gofmt -l .` (no output), `go build ./...`, `go vet ./...`, `git diff --check` (no output),
  `go mod tidy -diff` (no diff), `go test -count=1 ./...` (all 11 packages ok: shell 2.202s),
  `go test -race -count=1 ./internal/editing ./internal/shell` (editing 1.113s, shell 12.312s).
  New regression: `internal/shell/typography_internal_test.go`
  `TestDocumentTypographyDefaults`. No commit/push; existing uncommitted table work remains.
- Limit: UI chrome (status bar/outline/toolbar) font sizes were left unchanged; only document
  content typography was raised.

## Table expand option follow-up (late 2026-12-21)

- Owner request: "表格支持完全展开的选项".
- Changes: added `App.tableExpanded map[int]bool` (session-only per table, keyed by the first
  line); `toggleTableExpanded` resets inner vertical scroll, calls `Apply` and
  `bumpTableLayout`/`Relayout`; `tableScrollBoxExpanded` drops the 280 DIP `MaxHeight` clamp
  while keeping `Overflow(ScrollX)`; `tableBlockHeight(t, expanded)` keeps the full row
  estimate when expanded; toolbar shows `Expand`/`Expand table` ↔ `Collapse`/`Collapse table`;
  context menu exposes `Expand table`/`Collapse table`; `tableScrollWheel` leaves vertical wheel
  to the document when expanded while horizontal/Shift+wheel still pans. No source bytes or undo
  history change. New regression tests: `TestTableExpandCollapseOption` (toolbar + context menu
  + last-row click + vertical wheel + source unchanged),
  `TestTableExpandKeepsHorizontalScroll` (wide table horizontal scroll after expand).
- Verification (executed after the change, all exit 0): `gofmt -l .` (no output),
  `go build ./...`, `go vet ./...`, `git diff --check` (no output), `go mod tidy -diff`
  (no diff), `go test -count=1 ./...` (all 11 packages ok; shell 2.163s),
  `go test -race -count=1 ./internal/editing ./internal/shell` (editing 1.116s, shell 12.158s).
- Limits: expansion is per-table session state keyed by the first line and resets on line shifts
  or restart; no global Expand All setting/shortcut.

## Binding-read warning fix (late 2026-12-21)

- Owner report: after startup and dragging downward, MyGo logged warnings that
  `mermaid.go` (`diagramTheme` `ctx.Theme()`), `shell.go` (editor height/width initial values) and
  `table.go` (`editorContentWidth`) read signals outside bindings.
- Changes: `shell.go` editor height/width initial reads use `Size().Peek()`;
  `scriptReplacement` reads `ctx.Theme().Font` through `ui.Untrack`; `table.go`
  `editorContentWidth` uses `Size().Peek()`; `mermaid.go` `diagramTheme` reads
  `ctx.Theme()` through `ui.Untrack`, and `diagramViewportHeight` / fullscreen size fallbacks use
  `Peek()`; the shell theme-change `ui.Effect` explicitly calls `a.ctx.Theme()` first so theme
  and font changes remain tracked and still trigger Mermaid re-render/Apply. This is an intentional
  untracked-read cleanup; no source/projection behavior changed.
- Verification (executed, all exit 0): `gofmt -l .` (no output), `go build ./...`, `go vet ./...`,
  `git diff --check` (no output), `go mod tidy -diff` (no diff), `go test -count=1 ./...`
  (all 11 packages ok; shell 2.274s), `go test -race -count=1 ./internal/editing ./internal/shell`
  (editing 1.113s, shell 12.737s). Existing Mermaid theme-change/palette tests verify reactivity.
- Limit: real-window warning reproduction was not rerun in this headless session; the reported
  call sites and all other non-test `Size()/ctx.Theme()` reads were normalized.

## CI flake fix (2026-12-22)

- Owner report: GitHub CI often fails; `gh auth status` showed the saved token expired
  (HTTP 401, API 404), so the workflow logs could not be fetched through `gh` in this session.
- Reproduced the Linux `ci.yml` steps locally and caught `TestImageCacheRevalidatesSameSizeSameMtime`
  failing intermittently: `tr.Frame()` queues background image rechecks, and the test rewrote
  the image file while an earlier recheck could still stat the write/truncate window (size 0 /
  current mtime), decoding the new bytes before the recheck interval.
- Fixed the test to drain `a.WaitImages()` after frames that queue rechecks and before touching
  the file. Also fixed the shared loader/wait race: `imageLoader`, `diagramLoader` and
  `mathLoader` woke `WaitImages`/`WaitDiagrams`/`WaitMath` before calling `postRefresh()`, so
  a returned waiter's single `Frame()` could miss the posted refresh. Each `run()` now queues
  the refresh before decrementing `inflight` and broadcasting, making the next frame see it.
- Verification: exact `ci.yml` Linux steps (pure gofmt/vet/test/race + full gofmt/build/vet/
  headless UI/race) pass; `TestImageLoadIsOffTheUICallPath` and
  `TestImageCacheRevalidatesSameSizeSameMtime` passed 100 consecutive runs; `internal/shell`
  passed 3 consecutive full runs; `gofmt -l .` and `git diff --check` clean.

## Outcome

1. **Editing layer, multiple rounds — raw-row safety and source fidelity.**
   - `finalizeRawTableRow` is shared after `MoveTableColumn`, `PasteTableCells`,
     `ClearTableCells` and `InsertTableColumn`: already valid full rows stay byte-for-byte
     untouched; an empty first slot without a leading pipe gets one leading `|`; an empty last
     slot without a trailing pipe gets one trailing `|`; a slot ending in `\` with no right
     padding immediately before a structural pipe gets one parser-trimmed safe space. This fixes
     compact/pipeless edge clearing, moving and insertion that previously dropped columns or let
     a backslash escape a pipe.
   - `SanitizeCellText` appends a safe trailing space when its result ends with `\`; raw-slot
     paths use `sanitizeCellTextBody` plus `finalizeRawTableRow` so the space appears only when
     a structural pipe follows. Appended `PasteTableCells` rows cover trailing-backslash values.
   - `ClearTableCells` rewrites affected rows through raw slots and finalizes them, preserving
     padding, container prefix and line endings; it returns false when nothing changes. Clearing
     first/last/all cells of compact pipeless rows keeps valid GFM.
   - `InsertTableColumn` inserts a raw slot (`insertRawTableSlot`) in every row: pipeless
     left/middle/right insertion is valid GFM and preserves existing slot bytes and
     container/quote/list/task prefixes; a raw-recoverable delimiter row inserts a default `---`
     slot while keeping existing dash/alignment/spacing/prefix/outer-pipe spelling, with
     `formatDelimiter` only as fallback. `DeleteTableColumn` and `SetTableColumnAlign` keep
     prefix/outer-pipe style but still generate canonical delimiter content tokens;
     `InsertTableRow` generates a canonical empty row with the continuation prefix.
   - Raw prefix recovery recognizes GFM task-list markers (`[ ]`, `[x]`, `[X]`) per MyGo's
     `taskMarker` rule; `rawTableRowFor` returns false on cell-range mismatch so callers use the
     safe canonical fallback instead of unvalidated slots.
   - `moveRawTableRow` adds right padding only when a new separator is materialized after the
     formerly last cell; moves among existing slots keep padding untouched (compact short rows
     `|1|2` / `|1|2|` round-trip byte-exact).
   - Byte-roundtrip exception: when `finalizeRawTableRow` must add a required leading/trailing
     pipe or backslash safe space, the result is the minimal valid structural repair; reverse
     moves preserve table structure and cell values, not necessarily original bytes. ADR 0031's
     original Decision/Consequences now explicitly reference this exception; exact round-trip
     remains for valid/padded/outer-pipe rows and moves among existing slots.
   - EOF-without-trailing-newline deletion fixed: `DeleteTableRow` at EOF now sets the edit start
     to `LineTextEnd(line-1)`, removing the previous line's complete LF/CRLF/CR ending plus the
     target row through EOF; `DeleteTable` at EOF sets start to `LineTextEnd(t.First-1)` when
     the table is not at byte 0 (start 0 at document start). Preceding text stays intact with no
     orphan `\r`/`\n`; non-EOF deletion is unchanged.
   - Mixed LF/CRLF/CR and EOF-above insert/paste cases and list/quote/task-list prefixes are
     covered.

2. **Shell layer, multiple rounds — stale selection, unavailable clipboard, Source Code Mode and menus.**
   - `tableSelectionValid()` requires `tableSel != nil`, no active cell, source-version match,
     valid parsed table index and **not** `sourceMode`. `dropStaleTableSelection()` clears invalid
     selections and calls `Apply`; `Apply()` itself drops invalid selections.
   - All table-selection routes first drop stale selection (`InputCommand`
     copy/cut/delete/paste/pasteAndMatchStyle, Cmd+X/V/C, Backspace/Delete, InputPointerDown,
     `PastePlain`, `copySelection`, menu callbacks). Stale/invalid selections fall through to the
     normal document editor instead of being swallowed.
   - Entering Source Code Mode (`ToggleSourceMode`) explicitly clears `a.tableSel` and ends an
     active cell if present; `sourceMode` makes `tableSelectionValid` false. Old table selections
     therefore cannot copy TSV or edit hidden table cells in Source Code Mode, and exiting does not
     revive them (the user reselects in the restored live preview).
   - `copySelection()` in Source Code Mode copies visible raw source bytes instead of
     RenderedText filtering or table TSV; all Cmd+C/X/V, Backspace/Delete, InputCommand
     copy/cut/delete/paste/pasteAndMatchStyle, PastePlain and menu/context-menu routes act on the
     source editor in Source Code Mode.
   - `copyTableSelection` without a UI context (`ctx == nil`) sets `Copy failed: clipboard
     unavailable` and returns handled without panicking or changing source/selection/editor
     selection. `cutTableSelection` on copy failure returns handled and keeps selection/source.
     Paste without a context keeps `Paste failed: clipboard unavailable`.
   - Empty or newline-only clipboard paste is a no-op that consumes the paste and keeps the live
     `tableSel` reference/rectangle unchanged, without `Apply`, status changes or editor
     selection changes.
   - `mainEditorContextMenu` adds selection Cut/Copy/Paste without an internal trailing
     separator; `editorContextMenu` adds exactly one separator + table menu only when a cell is
     hovered, none without hover.

3. **Documentation synced to final code.** ADR 0030 gained the second/third-round and final
   Source Code Mode amendments; ADR 0031 gained the raw-row finalization and final EOF-deletion
   amendments plus corrected unconditional byte-roundtrip wording and scope wording.
   `PROJECT_STATE.md`, `HANDOFF.md`, `TESTING.md`, `USER_MANUAL.md` (3.4, 3.7, 3.12,
   7.3, 7.4, 7.5, 7.7, 7.8, 13.2, 13.3, 14.1, 17.3, 17.8 and version footer),
   `ROADMAP.md` and `WORK_LOCK.md` record all fixes, limits and final gates. No Go code, test
   or `all-features.md` changes were made by this docs pass.

## Evidence

Commands actually run in the repo root after the final documentation edits:

```sh
gofmt -l .                                                          # no output, exit 0
env -u DISPLAY -u WAYLAND_DISPLAY go build ./...                    # exit 0
env -u DISPLAY -u WAYLAND_DISPLAY go vet ./...                      # exit 0
go mod tidy -diff                                                   # no diff, exit 0
git diff --check                                                    # no output, exit 0
env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...            # all 11 packages ok, exit 0
env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./internal/editing ./internal/shell
                                                                    # editing 1.121s, shell 13.154s, exit 0
```

`go test -count=1 ./...` output:

```text
ok  github.com/gelinpolin/paper                       0.007s
ok  github.com/gelinpolin/paper/internal/boundary     0.015s
ok  github.com/gelinpolin/paper/internal/document     0.011s
ok  github.com/gelinpolin/paper/internal/editing      0.041s
ok  github.com/gelinpolin/paper/internal/markdown     0.062s
ok  github.com/gelinpolin/paper/internal/markdowntest 0.011s
ok  github.com/gelinpolin/paper/internal/math         0.223s
ok  github.com/gelinpolin/paper/internal/mermaid      0.460s
ok  github.com/gelinpolin/paper/internal/projection   0.580s
ok  github.com/gelinpolin/paper/internal/recovery     0.590s
ok  github.com/gelinpolin/paper/internal/shell        2.321s
```

Focused race output:

```text
ok  github.com/gelinpolin/paper/internal/editing      1.121s
ok  github.com/gelinpolin/paper/internal/shell        13.154s
```

No test failure occurred in this run (`TestImageLoadIsOffTheUICallPath` passed). Not run / not
claimed: `PAPER_SCREENSHOT=1` screenshot tests, real-window manual matrix, physical OS
clipboard/CJK IME on a desktop, GitHub CI, macOS/Windows real windows.

New/updated tests verified in source and listed in `docs/TESTING.md`:

- `internal/editing/table_test.go`: final `TestDeleteTableRowEOFNoTrailingNewline` and
  `TestDeleteTableEOFNoTrailingNewline`; earlier `TestSanitizeCellText`,
  `TestPasteTableCellsClearsCompactPipelessCells`, `TestPasteTableCellsTrailingBackslash`,
  `TestClearTableCellsCompactPipeless`, `TestClearTableCellsNoEditReturnsFalse`,
  `TestPasteTableCellsMixedLineEndings`, `TestInsertTableRowMixedAndEOFAboveLineEndings`,
  `TestInsertTableColumnMixedLineEndings`, `TestInsertTableRowAndColumnPreserveContainerPrefix`,
  `TestInsertTableColumnPipeless`, `TestTaskListTablePrefixPreserved`,
  `TestPasteTableCellsAppendsTrailingBackslashRows` and ragged/short-row/EOL paste tests.
- `internal/editing/table_move_test.go`: `TestMoveTableColumnCompactEmptyCells`,
  `TestMoveTableColumnTrailingBackslash`, `TestClearTableCellsTrailingBackslashNeighbor`,
  `TestMoveTableColumnCompactShortRowRoundtrip`, `TestMoveTableColumnShortRowExtension`, plus
  source-spacing and row line-ending move tests.
- `internal/shell/table_internal_test.go`: final
  `TestToggleSourceModeClearsTableSelectionAndRestoresPreview` and
  `TestSourceModeRoutesActOnSourceNotTableSelection`; earlier
  `TestCopyAndCutTableSelectionWithoutContext`, `TestStaleTableSelectionCommandsFallThrough`,
  `TestStaleTableSelectionPlatformCommandsFallThrough`,
  `TestEditingDocumentWhileTableSelectedDropsStaleSelection`,
  `TestPasteTableSelectionEmptyClipboardKeepsSelection`,
  `TestParseTableClipboardRaggedAndLineEndings`,
  `TestPasteTableSelectionWithoutContextKeepsState`,
  `TestClearTableSelectionEmptyCellsIsHandled`, `TestDeleteKeyOnEmptySelectionDoesNotEditDocument`.
- `internal/shell/table_test.go`:
  `TestTableSelectionContextMenuNoHoverHasNoTrailingSeparator`, plus earlier ragged/CLI
  selection/context-menu and move regression tests.

## Changed Files

This docs pass (docs only):

- `docs/decisions/0030-table-multiline-autosize-range-clipboard.md` (final Source Code Mode amendment)
- `docs/decisions/0031-table-move-source-preservation.md` (final EOF-deletion amendment + corrected byte-roundtrip/scope wording)
- `docs/PROJECT_STATE.md`
- `docs/HANDOFF.md`
- `docs/TESTING.md`
- `docs/USER_MANUAL.md`
- `docs/ROADMAP.md`
- `docs/WORK_LOCK.md`
- `docs/decisions/0020-active-cell-embedded-editor.md` and `docs/decisions/0027-inline-html-script.md`
  (typography follow-up amendments)

Pre-existing uncommitted working-tree files from the code batch (not modified by this docs pass):

- `internal/editing/{table.go,table_test.go,table_move_test.go}`
- `internal/shell/{table.go,table_test.go,table_internal_test.go,table_drag_internal_test.go,input.go,shell.go,math.go,typography_internal_test.go}` (typography follow-up: `shell.go`, `table.go`, `math.go`, `table_internal_test.go`, `typography_internal_test.go`)
- `all-features.md` (owner's `<br><br>` edit and section-8 updates; do not overwrite)
- `docs/images/table-multiline.png` (untracked)

## Decisions and Risks

- `finalizeRawTableRow` repair scope: only required leading/trailing pipes and a
  parser-trimmed safe space. Valid rows stay byte-exact; repaired rows keep structure/cell values
  on reverse moves, not necessarily bytes.
- `InsertTableColumn` is raw-preserving when rows/delimiter are recoverable; `InsertTableRow`,
  `DeleteTableColumn` and `SetTableColumnAlign` still generate canonical content syntax while
  preserving prefix/outer-pipe and line-ending style.
- Task-list table prefixes are supported; raw prefix mismatch falls back safely.
- Source Code Mode invalidates/clears table selections; all source-mode editing/clipboard/menu
  routes act on visible source (copy raw source, no RenderedText filtering or table TSV), and
  exiting requires a fresh selection.
- Stale table selections in live preview are dropped by `Apply` and every input route and fall
  through to the normal document editor. Unavailable-clipboard copy/cut/paste report
  `Copy failed: clipboard unavailable` / `Paste failed: clipboard unavailable` without panic and
  keep state; empty/newline-only paste preserves the live selection.
- Known limits: tabs inside cell content make TSV ambiguous; table-selection TSV copy is
  LF-normalized (source never rewritten); a single empty value cannot be represented via clipboard
  text (Delete/Cut clears); no keyboard grid range selection or merged cells; inline math/images
  in cells stay source; only canonical `<br>` outside code spans is a display break;
  compact/pipeless/abnormal raw rows safely fall back; real-window and physical-platform manual
  matrices were not rerun for the final round.
- No new dependencies; `go.mod`/`go.sum` unchanged. No commit or push was made.

## Working Tree

Dirty/uncommitted on `main` with the ADR 0030/0031 code batch and all related docs. `paper`
binary is ignored; rebuild with `go build -o paper .` after review. Do not overwrite the owner's
`<br><br>` edit in `all-features.md`.

## Exact Next Action

Review the uncommitted diff and commit locally if approved (no push/merge without approval).
Then continue optional deferred items / per-platform manual matrix in `docs/PROJECT_STATE.md`.

## Work Lock

- Status: FREE
- Owner: none
- Issue: none (owner requests; ADR 0030/0031)
- Branch/worktree: `main` / `/home/nikki/Documents/go/paper`
- Lock released? Yes
