# ADR 0020: Active Table Cell Uses an Embedded Projected Editor View

- Status: Accepted
- Date: 2026-12-15
- Related: ADR 0019 (interactive table editing), ADR 0001 (source is authoritative),
  ADR 0004 (live preview reveal), issue #13 (active cell showed raw Markdown),
  owner request: active cell text must render inline Markdown while editing.
- Reference (inspected 2026-12-15): pinned MyGo `v1.0.0-beta.12` `ui/editor` view,
  projection, state, selection and IME APIs.

## Context

ADR 0019 used a one-line `ui.TextInput` for the active cell. `TextInput` renders a single
plain string: it has no per-run faces and no replacement/projection pass. As a result the cell
being edited showed the raw source (`**bold**`, `` `code` ``, `` `Textarea` ``), while inactive
cells showed rendered inline Markdown. The owner reproduced this from the headless screenshot
and reported it as a regression of the table experience.

The MyGo editor already provides source-edit semantics, selection, IME, layout, ctx-menu and a
projection/replacement pipeline. Duplicating a rich-text cell model would violate the
source-first invariant; the active cell needs only a small projected editor attached to the
existing authoritative buffer.

## Decision

1. **The active cell is a small MyGo `editor.State` plus `editor.View` placed in the rendered
   grid cell.** Its buffer is derived from the cell's source range and is disposable; the main
   `editor.Buffer` remains the sole authoritative document. A `ui.Effect` watches the cell
   state's version and selections, writes text changes to the main buffer's tracked cell range
   through `document.Replace`, and recomputes the cell's projection. `Save` flushes the cell
   state before reading the buffer.
2. **The cell renders inline through the existing projection.** Every local line of cell text is
   prefixed with a word-boundary marker (`"x "`) in a synthetic source, so GFM block constructs
   (heading, list, quote, rule, fence, table) cannot take over the cell even after a `<br>` line
   break; inline strong, emphasis, code, links, entities and inline HTML still parse, then
   `projection.Build` runs with `RevealSpan`. Offsets are mapped back to local text and runs are
   split per line and turned into editor tokens with the same `tokenRuns`/`faces` mechanism as
   the main editor. Markers hide outside the caret. A caret resting at the cell's start or end
   maps to a prefix boundary that touches no inline construct, so an entirely bold/code cell
   still renders when it is first activated; a selection strictly inside a construct reveals
   its markers as in the main editor. Escaped source pipes are shown by hiding the last
   backslash of the run before the pipe in the projection, not by rewriting the local text.
   That matches the parser's rule that a pipe immediately after any backslash is escaped.
3. **Untouched source spelling is preserved.** The cell editor's local buffer keeps the source
   spelling of escaped pipes (`\|`), non-canonical `<br/>`/`<BR>`/`<br />` tags and every byte
   inside inline code spans. Only a canonical `<br>` outside a code span is decoded to a local
   line break for display; `cellProjection` gives every local line the inline-only prefix so
   that break cannot start a block. On sync `editing.SanitizeCellText` escapes a raw `|` and
   turns an actual local line break into `<br>`; its backslash-run handling leaves existing
   `\|`, `\\|` and longer spellings intact (the parser's split rule escapes a pipe after any
   backslash, not only an odd run), so a bare pipe gains one backslash and an existing run is
   never lengthened. This is a per-cell derived representation, not a second document model.
   The cell editor may hold multiple local lines for canonical `<br>`; the row grows with the
   projected content. Editing one character must not rewrite an earlier untouched byte.
4. **Keys, commands and undo stay source-first.** `Tab`, `Enter`, `Shift+Enter`, `Cmd+Enter`,
   `Cmd+Shift+Backspace`, `Escape`, paste, undo/redo and the table context commands are handled
   in the cell editor's `OnInput` before MyGo's defaults; ordinary typing, selection, caret
   movement and IME are MyGo editor events. `Cmd/Ctrl+Z` and redo are routed to the main
   buffer's undo stack, and the cell's local history is discarded/rebuilt after that operation.
   `Cmd/Ctrl+B` edits the focused cell through the shared `editing.ToggleEmphasis`.
   `Cmd/Ctrl+V` and the paste command read clipboard text and insert it with line breaks kept as
   local lines, which encode as `<br>`. Platform Edit-menu commands (`copy`, `cut`, `paste`,
   `pasteAndMatchStyle`, `selectAll`, `delete`) are handled explicitly in `cellInput`; because
   `editor.Command(run=true)` does not run MyGo's input notification path, every cell mutation
   or selection change made by these commands calls `syncCellEditor` immediately rather than
   relying on the state effect. `cut` and selection deletion edit the cell buffer directly
   (`State.Insert("")` is a no-op).
5. **The active cell's pointer context menu belongs to the cell.** MyGo paints editor blocks
   under its full-size overlay, so a pointer right-click inside a block resolves to the main
   editor root's menu. The app therefore installs its own menu builder on the main editor root
   (`mainEditorContextMenu`, mirroring the pinned editor's default items). An `OnMenuPress` hook
   records the secondary-press point and ends the cell first (returning keyboard focus to the
   document editor) when it lies outside the active cell view; `editorContextMenu` then uses
   `cellContextMenu` only for a press inside that view: Cut/Copy/Paste/Select All act on the
   embedded cell state, followed by the table commands. A press outside the cell restores the
   document menu and leaves the cell; if the press hovered another table cell, its hover target
   is kept so that cell's table commands survive the rebuild. The cell editor's own
   keyboard menu remains MyGo's editor menu with the table hook. This replaces the editor root's
   menu while keeping normal document right-click behavior and existing table menu items.
6. **Structural changes still rebuild the grid once.** While a cell is active, main-buffer
   version updates still rebuild the parse/outline without reinstalling editor blocks. Cell
   activation, switching, leaving, structural commands and outside-buffer undo rebuild the
   grid; the new active cell gets a fresh small editor state. The toolbar and table-command
   behavior of ADR 0019 is unchanged.

## Consequences

- The active cell now renders inline Markdown while it is edited, including fully bold/code
  cells on activation; the raw-source view is gone. Inline markers still reveal around a caret
  or selection inside a construct, matching the main editor's span reveal.
- CJK/IME, selection, caret layout, paste, undo/redo and keyboard navigation reuse MyGo rather
  than a custom text engine. The cell's local buffer is derived, not authoritative; its own
  undo stack is intentionally bypassed in favor of the main buffer's.
- The cell projection parses the cell text in isolation. Document-level reference-link
  definitions are not available while editing an individual cell; such syntax may stay source
  in the active cell until the cell is left. Link rendering, entities and inline HTML follow
  the same projection as the main editor.
- The active cell uses a `system-ui` 13 DIP font to match adjacent rendered cells; code token
  styling follows the editor theme. The cell's local projection and token runs are recomputed
  on each cell edit/selection change, not globally. Inactive cell spans are recomputed from
  `cellProjection` on each `Apply`; this can be cached by cell source if large tables become a
  hotspot.
- Mirroring the pinned editor's default context menu in `mainEditorContextMenu` is code tied to
  MyGo `v1.0.0-beta.12`; a MyGo bump should recheck the menu labels, commands and shortcuts. The
  copy filter (ADR 0007) remains on key/command paths as before; menu items use `State.Run` and
  then rebuild the app projection.
- No drag reorder/resize, multi-cell selection, inner scrolling or hover-only toolbar is added;
  those ADR 0019 limits remain.

## Verification

- `internal/shell/table_internal_test.go`: `TestCellSpansRenderInlineStyles` (inactive
  cells keep bold/italic/code and entity text), `TestActiveCellShowsInlineProjection` (markers
  hidden and strong/code runs for an active bold/code cell), `TestSaveFlushesActiveCell`,
  `TestCellProjectionKeepsBlockLikeLinesInline`, `TestCellSourceSpellingRoundTrip`
  (canonical and alternate `<br>`, code spans, one/two/three backslashes before a pipe),
  `TestActiveCellKeepsSourceSpelling`, `TestCellProjectionHidesEscapedPipeBackslash`.
- `internal/shell/table_test.go`: `TestTableActiveCellContextMenuActsOnCell`,
  `TestTableRightClickOutsideActiveCellUsesDocumentMenu`,
  `TestTableRightClickAnotherCellKeepsTableMenu`, `TestTablePlatformEditCommandsSyncCell`,
  `TestDocumentContextMenuStillCopiesSelection`.
- `internal/editing/table_test.go`: updated `TestSanitizeCellText` to require existing one-,
  two- and three-backslash runs before a pipe to stay unchanged.
- Existing `internal/shell/table_test.go` suite (navigation, toolbar/context menu, undo,
  modifier keys, Cmd+B, stale hover, outline focus, paste, boundaries) and the gated screenshot
  `docs/images/table-interaction.png` (now shows an active cell with bold and code rendered).
- `internal/editing`/`projection`/`markdown` table tests remain unchanged and passing.

## Amendment (2026-12-21)

The active cell's `system-ui` font size is now the shared `documentFontSize` 16 DIP (was
13 DIP), matching the inactive table cells and the main editor, which both use 16 DIP body
text.