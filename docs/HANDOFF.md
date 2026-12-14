# Latest Session Handoff

> Replace this template at the end of a work session. Keep only the latest handoff here; older
> handoffs can be moved to `docs/handoffs/` if useful.

## Session

- Date/time: 2026-12-15 03:20 (Asia/Shanghai)
- Agent role: lead (owner request); GitHub issues #11 (table interaction) and #12 (modifier-key
  regression) created after the owner authorized issue creation and autonomous workflow
- Workspace / repository path: `/home/nikki/Documents/go/paper`
- Branch: `feat/table-interaction` (created from `main` at `bca80a2`)
- Related Issue / PR: [#11](https://github.com/gelinpolin/paper/issues/11),
  [#12](https://github.com/gelinpolin/paper/issues/12); no PR, no push, no merge

## Outcome

Implemented Typora-like in-place table editing on the existing source-first architecture. Clicking a
rendered table cell now keeps the grid, activates that one cell with a one-line MyGo `TextInput`, and
writes the field's text to the cell's source byte range through the authoritative buffer. The table
no longer turns into whole-source on click.

- `internal/markdown/table.go`: `Table` now exposes each cell's trimmed byte range (`Cells`,
  `RowLines`, `Cell`) and local `Align` constants (no parser type leak).
- `internal/editing/table.go`: pure edit builders for insert/delete row, insert/delete column,
  delete table, column alignment; `SanitizeCellText` escapes unescaped `|` as `\|` and line breaks
  as `<br>`; generated rows preserve header prefix/outer pipes.
- `internal/shell/table.go` + `shell.go` + `input.go`: interactive grid with `RoleTable`/`Row`/`Cell`,
  inline-rendered inactive cells (entities and escaped pipes decoded), raw-source active cell,
  active-cell signal → source sync, toolbar (`+ Row`, `+ Column`, `Delete row`, `Delete column`),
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
- Docs: ADR 0019, updated `all-features.md` table section, `docs/TESTING.md` manual matrix,
  `docs/ROADMAP.md`, `docs/PROJECT_STATE.md`; screenshot `docs/images/table-interaction.png`.
- Tests: `internal/editing/table_test.go`, `internal/shell/table_test.go`,
  `internal/markdown/table_test.go` additions, gated `internal/shell/table_screenshot_test.go`.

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
  - final after review fixes: `gofmt -l .` clean; `go build ./...`; `go vet ./...`;
    `go test -count=1 ./...` and `go test -race -count=1 ./...` → all 9 packages ok
  - independent reviewer re-ran `go test ./... -count=1` and `go vet ./...`, and confirmed the
    remaining pipe-less-table blocker closed
  - `PAPER_SCREENSHOT=1 go test ./internal/shell -run TestTableInteractionScreenshot -count=1`
    → wrote `docs/images/table-interaction.png` (inspected: toolbar, aligned headers/cells, inline
    rendered cells, active cell caret)
- No new dependency; no MyGo pin change; `main.go` unchanged.

## Working Tree

- Branch `feat/table-interaction`; all changes are committed in this session (see branch head).
- The built `paper` binary is ignored; rebuild with `go build -o paper .` if needed.
- M5 worktrees (`feat/mermaid-core`, `spike/mermaid-block`, `feat/mermaid-preview`) were not
  touched.

## Decisions and Risks

- ADR 0019: one-cell in-place editing; active field shows raw Markdown source (not rich/inline live
  preview inside the cell); inactive cells render inline text; table boundary reveal rule; structural
  edits in one buffer transaction; toolbar always visible; no hover handles or drag reorder/resize.
- MyGo `SetBlocks` drops elements on every installation, so during cell typing the editor's
  blocks/replacements are intentionally not reinstalled; only parse/outline are rebuilt. Switching
  cells or structural commands reinstall the block once. A buffer change from outside the field is
  detected by comparing the tracked cell range and resyncs the field.
- Known limits: active cell shows raw markers (`**bold**`, `` `code` ``) rather than span reveal;
  no drag reorder, drag resize, multi-cell selection deletion, or inner table scroll; toolbar is
  always visible; a selection strictly inside a table still reveals source as an escape hatch.
- Manual real-window IME check inside a table cell is still worth doing (headless Tester covers
  keyboard/undo/click paths but not a system IME). `all-features.md` described Shift+Enter as "up";
  it now follows the current Typora docs (line break) and the fixture text was updated.

## Exact Next Action

Review the local commit on `feat/table-interaction`. Pushing/opening a PR/merging still needs the
owner's explicit approval. Optionally run the real-window IME check from `docs/TESTING.md` on
Linux/macOS/Windows.

## Work Lock

- Owner: none
- Issue: none (owner request, branch scope)
- Branch/worktree: `feat/table-interaction` / `/home/nikki/Documents/go/paper`
- Lock released? Yes (free)
