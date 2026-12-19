# Latest Session Handoff

> Replace this template at the end of a work session. Keep only the latest handoff here; older
> handoffs can be moved to `docs/handoffs/` if useful.

## Session

- Date/time: 2026-12-19 (Asia/Shanghai)
- Agent role: lead following the repository's team workflow — local issue draft, Architect ADR,
  Developer implementation/tests, verification and local merge
- Workspace / repository path: `/home/nikki/Documents/go/paper`
- Branch: `feat/table-drag-scroll` (from `main` `a89ed5b`, merged into local `main`)
- Related Issue / PR: `docs/issues/0011-table-drag-scroll.md` (local; GitHub Issue not
  created), ADR 0025; no PR, no push

## Outcome

Table drag handles, column resize and horizontal inner scrolling are implemented, tested and
merged into local `main` as merge commit `3737770` (feature commit `dc37e44`). Markdown source
remains the sole authoritative document.

- **Row drag reorder:** body rows get a left-gutter handle (`Move row N`); dragging maps
  `round(dy / 28)` to a clamped body-row index and commits `editing.MoveTableRow` as one
  buffer transaction / undo step. Header and delimiter stay fixed; works while a cell is active.
- **Column drag reorder:** header cells get a grip (`Move column N`); dragging maps the moved
  column centre to the nearest column centre and commits `editing.MoveTableColumn` (cells,
  alignment and custom column widths rotate together) as one undo step.
- **Derived column resize:** header border handles (`Resize column N`) live-update derived
  widths clamped to 88–1200 DIPs through a reactive `tableLayoutEpoch`; no source edit, no
  undo entry, block height unchanged. Widths default to equal shares of the editor content
  width (less the 18 DIP gutter, minimum 88 DIPs) and re-fit on window resize until a user
  resize pins `custom` widths; adding/removing a column resets them.
- **Horizontal inner scroll:** every table grid sits in a `RoleScroll` `Overflow(ScrollBoth)`
  box tracked by the existing per-table `ScrollState`. Shell `InputScroll` maps horizontal wheel
  dx or Shift+wheel to X, vertical wheel to Y, clamps both and yields at the ends. Narrow
  windows with many columns scroll to far cells instead of crushing or clipping them.
- **Shared content width:** `App.editorContentWidth` mirrors MyGo block width (`editorWidth −
  TextX − 10 DIP scrollbar track − 4 DIP inset`) and is used by tables, images and Mermaid fit;
  this fixed a 38 DIP overshoot that produced a spurious horizontal table bar at 900 DIPs.
- **Tests/evidence:** `table_drag_internal_test.go` covers row/column drag + undo, active-cell
  drags, tall row indices, resize bounds/source/height, custom width rotation and reset,
  narrow-window refit vs custom widths, horizontal wheel/Shift+wheel clamping and far-cell
  clicks, and custom-width overflow. Screenshots: updated `docs/images/table-interaction.png`
  and new `docs/images/table-horizontal-scroll.png`. Headless-only; real-window manual matrix
  remains unverified.
- **Docs:** ADR 0025, issue 0011 done, PROJECT_STATE / ROADMAP / TESTING / HANDOFF / WORK_LOCK.

## Evidence

Commands executed after all code changes on `feat/table-drag-scroll`:

- `gofmt -l .` -> no output
- `go build ./...` -> ok
- `go vet ./...` -> ok
- `go mod tidy -diff` -> no output
- `go test -count=1 ./...` -> all 10 packages ok
- `go test -race -count=1 ./internal/shell ./internal/editing ./internal/markdown ./internal/projection ./internal/document` -> all ok
- `PAPER_SCREENSHOT=1 go test -count=1 ./internal/shell -run TestTableInteractionScreenshot` -> pass
- `go test -count=1 ./internal/shell` -> ok

## Working Tree

- Branch `feat/table-drag-scroll`: commit `dc37e44`, merged into local `main` with
  `--no-ff` as merge commit `3737770`, followed by this docs commit. Working tree clean; built
  `paper` ignored. Nothing pushed; no remote mutation.
- `docs/WORK_LOCK.md` released (FREE).

## Decisions and Risks

- ADR 0025: derived per-table column widths keyed by first line; shared editor content width;
  always-scrollable table grid with one dual-axis ScrollState; interactive gutter/header drag
  handles; source edit only on reorder release; MyGo overlay scrollbars.
- Risks/limits: custom widths are session-only and reset on table line shift or column-count
  change; header drag/resize handles are omitted while that header cell is active; a wide tall
  table's overlay horizontal scrollbar can sit over the bottom row; the content-width helper
  mirrors pinned MyGo's default 10 DIP scrollbar track.
- Remaining deferred items: Math, raw HTML `details/div/sup-sub`, Mermaid clickable nodes and
  EOF closing fence, image same-size+mtime/content revalidation and UI-thread stat, MyGo
  soft-wrap quote border, full-UI CI runner, real-window manual matrix.

## Exact Next Action

Table drag/scroll is merged into local `main` and automated gates are clean. Continue deferred
cleanup batch 2 on a fresh branch (image revalidation/off-UI stat, Mermaid clickable nodes/EOF
fence, raw HTML details/div/sup-sub depending priority), then run and record the
owner-approved real-window manual matrix. GitHub #10–#13 remain open in the tracker; no GitHub
mutation without owner approval.

## Work Lock

- Owner: none
- Issue: none
- Branch/worktree: `main` / `/home/nikki/Documents/go/paper`
- Lock released? Yes (FREE)
