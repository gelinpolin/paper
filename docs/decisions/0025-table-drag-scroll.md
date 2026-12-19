# ADR 0025: Table Drag Handles, Derived Column Widths and Horizontal Inner Scroll

- Status: Accepted
- Date: 2026-12-19
- Related: ADR 0019 (table editing), ADR 0020 (active-cell editor), ADR 0023 (table moves and
  tall-table inner scroll), ADR 0024 (Mermaid interaction), `docs/issues/0011-table-drag-scroll.md`

## Context

Deferred cleanup batch 1 added table row/column moves through the context menu, vertical inner
scrolling for tall tables and multi-cell selection clearing. It left three interaction gaps:

- reordering rows/columns required the context menu, with no drag handles;
- a narrow window squeezed every column to an unreadable width and clipped wide tables;
- column widths could not be adjusted, and the Markdown table syntax has no width field.

The Markdown source remains the single authoritative document. A table reorder must therefore be
a normal source edit (one undo step), while a column resize has no Markdown syntax to represent
it and must remain derived UI state that never changes the source bytes.

## Decision

1. **Columns have derived widths in DIPs, tracked per table.** `tableColumnLayout` stores
   `widths []float32` and a `custom bool` keyed by the table's first source line, alongside
   the existing per-line scroll state. Until the user resizes a column, the layout recomputes
   equal default widths on every rebuild from the editor content width (less the row-handle
   gutter), with a minimum of 88 DIPs. A table wider than the column therefore grows past it
   and scrolls horizontally instead of crushing columns. Once a border is resized, `custom`
   pins the widths across window resizes until the column count changes.

2. **Editor content width is computed once and shared.** `App.editorContentWidth` mirrors
   MyGo's block width (`editorWidth - TextX - scrollbar track - 4`), using the state's
   `TextX()` and the pinned MyGo default 10 DIP track (0 when scrollbars are disabled). It is
   used by tables, block images and Mermaid's narrow-window fit, fixing a 38 DIP overshoot that
   otherwise produced a spurious horizontal table scrollbar on a 900 DIP window.

3. **A table block always sits in a bidirectional scroll box.** The grid is wrapped in a
   `RoleScroll` box with `Overflow(ScrollBoth)`, `TrackScroll(a.tableScrollFor(t.First))`,
   and `Height(Fill)`; the grid and every row use the reactive content width
   (`gutter + Σ widths`). A single `ScrollState` tracks both the tall-table vertical offset
   (clamped to the 10-row viewport) and horizontal offset. Wheel handling stays in shell
   `InputScroll`: `tableScrollWheel(dx, dy, shift)` maps a horizontal delta or Shift+wheel
   to X, a vertical delta to Y, clamps each axis, and returns false at the ends or when the
   table cannot scroll so the editor scrolls the document.

4. **Drag handles are interactive children, not overlay widgets.**
   - Each body row gets a grip in an 18 DIP left gutter (`Move row N`); the header row keeps
     an empty gutter. Dragging vertically computes the target body row by `round(dy / 28)`,
     clamped to body rows (header and delimiter stay fixed).
   - Each header cell gets a left grip (`Move column N`). Dragging maps the dragged column's
     centre plus dx to the nearest column centre; on release the column moves.
   - Each non-active header cell gets a 7 DIP right-edge handle (`Resize column N`). Dragging
     changes that column's derived width live (clamped to 88–1200 DIPs) through a reactive
     `tableLayoutEpoch` signal without rebuilding the block or touching the source.
   - Handles are `RoleButton` nodes with labels and tooltips. Because MyGo clicks fire on the
     pressed element rather than bubbling to the cell, pressing a handle never starts cell
     editing; children are absolutely positioned (or in the gutter) so cell layout and text are
     unchanged apart from the header's left padding.

5. **Reorder drags edit the source once on release.** Row drags call
   `editing.MoveTableRow`; column drags call `editing.MoveTableColumn`. Edits are sorted
   descending and applied in one `Buffer.Transact` + `reparseDerived` + `Apply` (one undo
   step). An active cell is ended first; the drag also clears any multi-cell selection and
   returns focus to the editor. Custom column widths rotate with a moved column; adding or
   deleting a column resets the layout to defaults because the column count changes. Resize
   drags never enter the undo history.

6. **A wide table's horizontal scrollbar follows MyGo's overlay scrollbars.** The grid keeps a
   fixed block height; the horizontal bar overlays the scroll box's bottom edge only while the
   pointer is over or scrolling, like the editor's own bars. Tests use the headless `ui.Tester`
   to assert wheel and Shift+wheel scrolling, clamping, far-cell reachability and resize
   overflow; `docs/images/table-horizontal-scroll.png` is the visual evidence.

## Consequences

- Table resizes are session-only derived state keyed by the table's first source line; an edit
  that moves the table or changes its column count resets them to the fit defaults.
- The MyGo content-width formula depends on the pinned default scrollbar track (10 DIPs); a
  future MyGo change or custom `State.Scrollbar.TrackWidth` would need this helper revisited.
  The app does not set a custom track width.
- Source bytes change only for row/column reorder drags, which are ordinary table edits with
  one undo step. Resize, wheel and hover never edit the source.
- The drag handles add accessibility buttons inside table cells and a gutter column; existing
  headless table tests all still pass.
- Remaining deferred table work: horizontal scrollbar inset/height reservation for very tall
  wide tables if visual overlap becomes objectionable, and drag handles for the active header
  cell (currently omitted while that header cell is being edited). Math, raw HTML details/div/
  sup-sub, Mermaid clickable nodes/EOF fence, image revalidation and the real-window manual
  matrix remain out of scope.
