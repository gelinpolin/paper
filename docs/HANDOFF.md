# Latest Session Handoff

> Replace this template at the end of a work session. Keep only the latest handoff here; older
> handoffs can be moved to `docs/handoffs/` if useful.

## Session

- Date/time: 2026-12-14 00:35 (Asia/Shanghai)
- Agent role: Developer subagent; Typora-aligned quote and task rendering pass, after the lead's
  review requested changes
- Workspace / repository path: `/tmp/paper-typora-quote-task` (isolated worktree)
- Branch: `main` (the `feat/typora-quote-task` branch merged as `324b901`, based on `562ab7f`)
- Related Issue / PR: no GitHub issue; the owner's request and the lead's review are the contract

## Outcome

- Completed:
  - **Continuous quote border.** Hidden `>` prefixes are `projection.QuoteBar` descriptors; the
    shell draws a row-filling replacement with a 4 DIP `s.Palette.Border` left border and 19 DIPs
    total from border to text. Adjacent rows join into one border. Clicking it falls through to the
    text.
  - **Quote-in-list alignment.** All bars of one quote start at the quote's leftmost prefix column.
    A quote that starts a list item pads its continuation lines with an inkless text replacement
    of the item marker's displayed width, so bullet and continuation lines share one bar x and one
    text indent. Two-space, three-space, ordered, nested and blank quote lines are covered; a
    four-space line is a parser-level lazy continuation whose `>` is literal content and keeps no
    bar.
  - **Interactive task check box.** A 20 DIP `Interactive` cell holds a 14×14 `RoleCheckBox`; the
    whole cell toggles, and a click edits the byte between the brackets through `Buffer.Edit` as one
    undo step. `[X]` counts as checked; ordered and CRLF tasks are covered; the caret, focus and
    hidden marker are preserved. The inner box is the only named accessible control.
  - **Soft-wrap limit documented and pinned.** MyGo 1.0's `wrapIndent` reads leading spaces of the
    displayed text; a replacement displays an object character, so wrapped quote rows start at the
    bar's column and only the source line's first row paints the border. No public API drives the
    indent from a replacement's width; `TestSoftWrappedQuoteBorderPinsMyGoLimit` pins the current
    rows.
  - ADR 0011 (border, canonical column, pads, soft-wrap, lazy line) and ADR 0012 (cell click,
    rebuild-on-Apply state, non-focusable accessible control) updated.
  - `docs/PROJECT_STATE.md` and this handoff no longer describe text bars or glyph boxes.
- Not started: kernel K2 (images, HTML, hard breaks), M2 find/replace and outline.

## Evidence

- Commits on `feat/typora-quote-task`:
  - `d3506e3` feat: draw quote borders and interactive task check boxes
  - `50ddcbd` docs: record the border quote and interactive task checkbox
  - `0f0dda6` fix: align quotes in lists and make the whole task cell toggle
  - `8895f97` docs: record quote alignment, checkbox cells and the soft-wrap limit
  - `8b12319` refactor: describe the inkless quote pad accurately
  - `5d28d27` docs: point the handoff at the branch head
  - `e8755b3` test: require the checkbox redraw one frame after Cmd+Z
- Files changed this pass:
  - `internal/projection/projection.go`, `internal/projection/blocks_test.go`
  - `internal/shell/shell.go`, `internal/shell/blocks_test.go`, `internal/shell/typora_test.go`
  - `docs/decisions/0011-block-quote-reveal.md`, `docs/decisions/0012-interactive-task-checkbox.md`
  - `docs/PROJECT_STATE.md`, `docs/HANDOFF.md`, `docs/images/typora-quote-task.png`
- Commands run (results):
  - `gofmt -l .` → clean
  - `go build ./...` → clean
  - `go vet ./...` → clean
  - `go test -count=1 ./...` → all 8 packages ok
  - `go test -race -count=1 ./...` → all 8 packages ok
  - `go test -count=5 ./internal/markdown ./internal/projection ./internal/shell` → ok
  - `PAPER_SCREENSHOT=1 go test -run TestTyporaScreenshot ./internal/shell` → wrote
    `docs/images/typora-quote-task.png` (900×700, 0644, temp file then rename)
- Visual evidence: `/tmp/paper-typora-quote-task/docs/images/typora-quote-task.png` shows the
  continuous border, nested quote, both check box states and an aligned list quote. Pixel tests
  assert one border colour across adjacent/blank/nested/task rows, equal text x for list quotes,
  and no second bullet on the continuation line.

## Working Tree

- `git status --short --branch`: `## main` plus the owner's pre-existing `M all-features.md`.
- Pushed: yes (`324b901`); merged: yes. The owner's `all-features.md` edit was preserved.
- Untracked files: none.

## Decisions and Risks

- **Deferred MyGo visual gaps** (owner-marked 2026-12-14, not blocking K2): soft-wrap quote indent
  and quote text color; both need a MyGo change/fork, recorded in ROADMAP and ADR 0011.
- ADR 0011: the bar is a continuous border; bars share one column; list continuations use an
  inkless pad; soft-wrapped quote rows are the remaining Typora gap; a four-space list line is
  literal content.
- ADR 0012: the whole 20 DIP cell toggles; the inner box is the only named accessible control and
  is not keyboard-focusable; `SetReplacements` rebuilds the cell on every Apply, so no state
  binding is used; one click is one undo step.
- Known limitations: quote text cannot be muted (`editor.Font` has no colour); soft-wrapped quote
  lines break the border after the first row; a quote starting a task item is not width-padded on
  its continuation lines; lazy lines and rules inside quotes have no bar.
- Risks: the inkless pad is background-coloured text, safe only while the quote is hidden; the
  projection reveals a touched quote, so the pad is never under a selection. A future MyGo
  `wrapIndent` API should replace the pinned soft-wrap behavior.

## Exact Next Action

Kernel K2 (inline/media): project images (`![alt](src)`), add the image block (relative path
resolved against the document directory, decoded off the main thread and cached by path), then
HTML block/inline and hard breaks; extend the `all-features.md` corpus. After K2, M2 find/replace
and outline.

## Work Lock

- Owner: none
- Issue: none
- Branch/worktree: `main` (released after this handoff)
- Lock released? Yes (free)
