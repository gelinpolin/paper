# Table drag handles, column resize and horizontal inner scroll

- Status: **Done — implemented, tested and merged into local `main` as merge commit `3737770`
  (2026-12-19, feature commit `dc37e44` on `feat/table-drag-scroll`).** GitHub Issue not created
  (no owner approval for GitHub mutation).
- Milestone: post-M5 deferred cleanup batch 2
- Type: Feature / interaction
- Decision: ADR 0025
- Related: ADR 0019, ADR 0020, ADR 0023, ADR 0024, `docs/PROJECT_STATE.md`.

## Context

Deferred cleanup batch 1 added table row/column moves through the context menu, tall-table
vertical inner scrolling and multi-cell selection clearing. It left drag handles for row/column
reorder and column resize, plus horizontal inner scrolling, still deferred. A narrow window with
many columns currently squeezes or clips cells.

Source stays the single authority: reorder drags edit the Markdown table (one undo step) and
column resizing is derived UI state only, never written to the document.

## Scope

- Draggable row handles in a narrow table gutter reorder body rows (header/delimiter stay fixed)
  as one source edit and one undo step.
- Draggable column handles in the header reorder columns (cells, delimiter alignment and any
  custom column widths move together) as one source edit and one undo step.
- Draggable resize handles on header column borders adjust derived column widths in DIPs;
  widths clamp to sane bounds and never touch the source. Widths recompute to fit when the
  window is resized until the user resizes a column.
- Horizontal inner scrolling when the table's columns are wider than the editor column; the
  existing vertical tall-table scroll state tracks both axes, and wheel over a hovered table
  scrolls horizontally with horizontal wheel delta or Shift+wheel, yielding at the ends.
- Tests: drag row/column reorder and undo, resize width/source unchanged/min clamp, narrow window
  refit vs custom widths with horizontal wheel scroll and a reachable far cell, existing table
  scroll/selection tests still passing; headless screenshot evidence.
- Docs: ADR 0025, state/roadmap/testing/handoff/work lock.

Out of scope: Math, raw HTML details/div/sup-sub, image revalidation, Mermaid clickable nodes
and EOF fence, MyGo soft-wrap quote border, real-window manual matrix.

## Acceptance

| Check | Status |
|---|---|
| row drag reorder + one undo | done — gutter grip, target `round(dy/28)` clamped to body rows; `TestTableRowDragReorderAndUndo`, `TestTableRowDragTallIndexAndResizeActiveCell` |
| column drag reorder + one undo | done — header grip, nearest-centre target, widths rotate; `TestTableColumnDragReorderAndUndo`, `TestTableCustomWidthsFollowColumnMove` |
| column resize derived + bounds | done — live 88–1200 DIP clamp via `tableLayoutEpoch`, source/height/undo untouched; `TestTableColumnResizeIsDerivedAndBounded`, active-cell resize test |
| narrow fit + horizontal scroll | done — derived default widths fit content width; minimum widths scroll sideways with wheel/Shift+wheel and clamp at ends; far cell clickable; `TestTableHorizontalScrollAndNarrowFit`, `TestTableCustomWidthOverflowScrolls`, `TestTableWindowResizeRefitsUnlessCustom` |
| content-width fix | done — shared `editorContentWidth` used by table/image/diagram fit; full shell tests and Mermaid tests pass |
| screenshot evidence | done — updated `docs/images/table-interaction.png`, added `docs/images/table-horizontal-scroll.png` |
| gates | done — gofmt/build/vet/tidy/full test/focused race clean (2026-12-19) |
