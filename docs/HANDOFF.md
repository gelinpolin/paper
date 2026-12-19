# Latest Session Handoff

> Replace this template at the end of a work session. Keep only the latest handoff here; older
> handoffs can be moved to `docs/handoffs/` if useful.

## Session

- Date/time: 2026-12-16 02:05 (Asia/Shanghai)
- Agent role: lead (owner request); GitHub issues #11 (table interaction), #12 (modifier-key
  regression) and #13 (active cell raw Markdown) created after the owner authorized issue
  creation and autonomous workflow
- Workspace / repository path: `/home/nikki/Documents/go/paper`
- Branch: `feat/table-interaction` (created from `main` at `bca80a2`)
- Related Issue / PR: [#11](https://github.com/gelinpolin/paper/issues/11),
  [#12](https://github.com/gelinpolin/paper/issues/12),
  [#13](https://github.com/gelinpolin/paper/issues/13); no PR, no push, no merge

## Outcome

Implemented Typora-like in-place table editing on the existing source-first architecture. Clicking a
rendered table cell now keeps the grid and activates that one cell; the active cell is a small
embedded MyGo `editor.State`/`editor.View` whose inline projection hides markers and styles
bold/italic/code, and whose text is written to the cell's source byte range through the
authoritative buffer (ADR 0020, issue #13). The table no longer turns into whole-source on click
and the active cell no longer shows raw Markdown.

- `internal/markdown/table.go`: `Table` now exposes each cell's trimmed byte range (`Cells`,
  `RowLines`, `Cell`) and local `Align` constants (no parser type leak).
- `internal/editing/table.go`: pure edit builders for insert/delete row, insert/delete column,
  delete table, column alignment; `SanitizeCellText` escapes unescaped `|` as `\|` and line breaks
  as `<br>`; generated rows preserve header prefix/outer pipes.
- `internal/shell/table.go` + `shell.go` + `input.go`: interactive grid with `RoleTable`/`Row`/`Cell`,
  inline-rendered inactive cells (entities and escaped pipes decoded), projected active cell
  (ADR 0020), active-cell source sync, toolbar (`+ Row`, `+ Column`, `Delete row`, `Delete column`),
  editor-context-menu table commands (insert above/below/left/right, delete, alignment submenu,
  delete table), keyboard navigation and guards.
- Keys: Tab/Shift+Tab; Tab on the last cell appends a row; Enter moves down / appends a row on the
  last row; Shift+Enter inserts `<br>`; Cmd/Ctrl+Enter inserts a row below; Cmd/Ctrl+Shift+Backspace
  deletes the current body row; Escape returns to the editor; Cmd/Ctrl+Z / Shift+Cmd/Ctrl+Z use the
  buffer and rebuild the field. Up/Down from the line beside a table enters its first/last row.
  Typing at a rendered table boundary opens that cell instead of editing hidden bytes.
- `internal/projection/projection.go`: under `RevealSpan`, a caret exactly at a table block's start
  or end no longer reveals the whole table; a selection strictly inside still reveals source as the
  direct-editing fallback.
- Follow-up fix for #12: pressing/holding Shift or Ctrl (or Shift+symbol) in a cell no longer
  leaves the cell. `onInput` now ends cell editing only on an editor pointer press; key events do
  not leave it because modifier key-downs reach the editor while the cell field owns the keyboard.
  Regression test: `TestTableModifierKeysStayInCell` (Shift/Ctrl/Cmd/Alt alone, Shift+1, then a
  Shift-produced symbol reaches the cell source).
- Independent review (agent-1) found two High and three Medium/Low issues; fixed them:
  - cell focus now also ends when the editor itself regains focus and receives a key;
  - Cmd/Ctrl+B edits the focused cell instead of the hidden editor selection;
  - stale hover no longer offers table commands on plain text after a table is deleted;
  - `activateCursor` flushes the old field before resolving the next cell's offsets;
  - end-boundary typing targets the last cell; quoted pipe-less row prefixes are preserved;
  - `Save` flushes the active cell; pasted line breaks become `<br>`.
  New tests cover each; the independent reviewer then found and confirmed the fix for one
  remaining pipe-less table issue: generated empty rows now always use outer pipes so a
  pipe-less table can still add a valid row. Re-review approved.
- Issue #13 follow-up: the active cell now uses an embedded MyGo editor view with the same
  inline projection as the document (`cellProjection` parses every local line with a word-boundary
  prefix so headings/lists/quotes/rules/fences/tables after `<br>` stay inline, hides markers at
  the cell-boundary caret, reveals around an interior caret/selection, and styles runs). Source
  spelling is preserved: only canonical `<br>` outside code spans becomes a local line break;
  `\|`, `\\|`, longer backslash runs, alternate `<br>` spellings and code-span bytes are left
  byte-for-byte intact on unrelated edits. Undo/redo and Cmd+B route to the authoritative buffer.
  The screenshot shows an active cell with bold and code rendered.
- Follow-up from owner feedback ("formatting disappears when the pointer leaves"): inactive cells
  previously used a plain `ui.Text`, so hiding markers was not enough—bold/italic/code styling
  vanished outside the active cell. Inactive cells now render `ui.RichText` spans from the same
  `cellProjection` (`cellSpans`), keeping bold/italic/code/entity text rendered while leaving a
  cell. Test: `TestCellSpansRenderInlineStyles`; screenshot refreshed. Follow-up review by
  agent-1 approved (no blocking regression); its non-blocking note is that spans are recomputed
  for every inactive cell on each Apply, a candidate for source-keyed caching if large tables
  become a hotspot.
- Independent reviewer found four blockers in the embedded-editor follow-up; all fixed:
  - active-cell pointer menu: the main editor root now dispatches a cell menu for presses inside
    the active cell (Cut/Copy/Paste/Select All act on the cell, plus table commands); a press
    outside ends the cell with focus returned to the document editor and uses the document menu,
    preserving a hovered other-table-cell target so its table commands remain;
  - platform Edit-menu commands (`copy/cut/paste/pasteAndMatchStyle/selectAll/delete`) are
    handled explicitly and immediately sync the cell buffer to the authoritative buffer (MyGo's
    `editor.Command(run=true)` skips its input notification path);
  - multi-line cells no longer parse block constructs after `<br>`;
  - `SanitizeCellText` preserves any existing backslash run before a pipe (the table parser treats
    a pipe after any backslash as escaped), instead of adding another backslash for even runs.
  Regressions: `TestTableActiveCellContextMenuActsOnCell`,
  `TestTableRightClickOutsideActiveCellUsesDocumentMenu`,
  `TestTableRightClickAnotherCellKeepsTableMenu`, `TestTablePlatformEditCommandsSyncCell`,
  `TestDocumentContextMenuStillCopiesSelection`, `TestCellProjectionKeepsBlockLikeLinesInline`,
  `TestCellSourceSpellingRoundTrip`, `TestActiveCellKeepsSourceSpelling`,
  `TestCellProjectionHidesEscapedPipeBackslash`, updated `TestSanitizeCellText`. Final
  independent re-review approved with no remaining blockers.
- Docs: ADR 0019 and ADR 0020, updated `all-features.md` table section, `docs/TESTING.md` manual
  matrix, `docs/ROADMAP.md`, `docs/PROJECT_STATE.md`; screenshot
  `docs/images/table-interaction.png`.
- Tests: `internal/editing/table_test.go`, `internal/shell/table_test.go`,
  `internal/markdown/table_test.go` additions, `internal/shell/table_internal_test.go`
  (active projection/faces, source spelling, save flush), gated
  `internal/shell/table_screenshot_test.go`.

## Evidence

- Commands executed and results (all clean):
  - `gofmt -l .` → no output
  - `go build ./...` → ok
  - `go vet ./...` → ok
  - `go test -count=1 ./...` → all 9 packages ok
  - `go test -race -count=1 ./...` → all 9 packages ok
  - `go test -count=5 ./internal/editing ./internal/shell ./internal/markdown ./internal/projection`
    → all ok
  - after the #12 fix: `go test -count=1 ./...` → all 9 packages ok; focused
    `go test ./internal/shell -run 'TestTable' -count=1` → ok
  - final after all #13 review fixes: `gofmt -l .` clean; `go build ./...`; `go vet ./...`;
    `go test -count=1 ./...` and `go test -race -count=1 ./...` → all 9 packages ok
  - independent reviewer re-ran focused table/cell tests and `go vet ./...`, and approved with
    no remaining blockers
  - `PAPER_SCREENSHOT=1 go test ./internal/shell -run TestTableInteractionScreenshot -count=1`
    → wrote `docs/images/table-interaction.png` (inspected: toolbar, aligned headers/cells, active
    cell with bold `Textarea` + code rendered and no raw markers)
- No new dependency; no MyGo pin change; `main.go` unchanged.

## Working Tree

- Branch `feat/table-interaction`; prior fixes are at `ae6d97a`; active-cell rendering and its
  review fixes are committed with this handoff (see branch head).
- The built `paper` binary is ignored; rebuild with `go build -o paper .` if needed.
- M5 worktrees (`feat/mermaid-core`, `spike/mermaid-block`, `feat/mermaid-preview`) were not
  touched.

## Decisions and Risks

- ADR 0019 + ADR 0020: one-cell in-place editing; the active cell is a derived embedded MyGo
  editor view with inline projection (markers hidden, bold/italic/code styled; interior reveal),
  synced to the authoritative buffer; inactive cells render inline text; table boundary reveal
  rule; structural edits in one buffer transaction; toolbar always visible; no hover handles or
  drag reorder/resize.
- MyGo `SetBlocks` drops elements on every installation, so during cell typing the editor's
  blocks/replacements are intentionally not reinstalled; only parse/outline are rebuilt. Switching
  cells or structural commands reinstall the block once. A buffer change from outside the field is
  detected by comparing the tracked cell range and resyncs the field.
- Known limits: the cell projection parses a cell in isolation, so document-level reference-link
  definitions are not resolved while editing that cell; no drag reorder, drag resize, multi-cell
  selection deletion, or inner table scroll; toolbar is always visible; a selection strictly
  inside a table still reveals source as an escape hatch. The cell editor's own local undo stack
  is bypassed in favor of the main buffer's. The main editor context menu is a local mirror of the
  pinned MyGo `v1.0.0-beta.12` menu (`mainEditorContextMenu`) so active-cell dispatch can replace
  it; recheck labels/commands/shortcuts on a MyGo bump.
- Manual real-window IME check inside a table cell is still worth doing (headless Tester covers
  keyboard/undo/click paths but not a system IME). `all-features.md` described Shift+Enter as "up";
  it now follows the current Typora docs (line break) and the fixture text was updated.

## Exact Next Action

Review the local commit on `feat/table-interaction`. Pushing/opening a PR/merging still needs the
owner's explicit approval. Optionally run the real-window IME check from `docs/TESTING.md` on
Linux/macOS/Windows.

## Work Lock

- Owner: none
- Issue: none
- Branch/worktree: `feat/table-interaction` / `/home/nikki/Documents/go/paper`
- Lock released? Yes (free)
