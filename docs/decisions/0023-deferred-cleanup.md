# ADR 0023: Deferred Cleanup Batch 1 — Parse Reuse, Table Interactions and Raw HTML Images

- Status: Accepted 2026-12-19 for `feat/deferred-items` (`docs/issues/0009-deferred-items.md`);
  merged into local `main`. Real-window manual checks remain unverified.
- Date: 2026-12-19
- Related: ADR 0001 (source is authoritative), ADR 0013/0014 (images and raw HTML, amended
  here), ADR 0016 (M3 performance/limits, amended here), ADR 0019/0020 (interactive tables,
  extended here), ADR 0022 (kernel completion), `docs/issues/0009-deferred-items.md`.

## Context

Kernel completion (ADR 0022) left a list of deferred items. This batch starts removing them
without weakening the source-first model or introducing a new document model/dependency:

1. M3 deferred stateful incremental parsing; unchanged selection/caret `Apply` still reparsed
   the whole buffer and copied a new source string every time.
2. Table interaction limits: no row/column reordering, no inner scrolling for tall tables, and
   no multi-cell selection deletion.
3. Raw HTML blocks stayed source, including a standalone `<img src=...>` line even though the
   native block image path already handles Markdown images.

## Decision

1. **Source snapshot and parse reuse with conservative fallback.**
   - `document.Document` caches the normalized source string keyed by the editor buffer version
     (`SrcVersion` returns text and version from one snapshot; `Src` reuses it), and exposes
     `Version()`. Reading `Src` never changes the version.
   - `App.ensureParsed` caches the parsed `markdown.Doc` together with its outline,
     `DefinitionsText`, quote-line flags, mark ranges and code tokens for the source version.
     Selection/caret `Apply` on unchanged source reuses all of it; any edit (buffer version
     change, table operation, reload) falls back to a full parse and refreshes every derived
     value. `input.go` SplitBlock uses the same current parse helper.
   - This is a conservative incremental step: no stateful parser diff is trusted yet, so a
     source edit always parses the full new source. Measured `ensureParsed` on an unchanged
     1 MB source: ~360 ns/op, 0 allocs (the 10 MB case would otherwise reparse on every caret
     move).
2. **Table move commands, inner scrolling and multi-cell clearing.**
   - `editing.MoveTableRow` moves a body row to another body index by reordering the affected
     source lines whole (header and delimiter stay put; header moves refused). `MoveTableColumn`
     moves a column's cell text and alignment together, preserving each row's container prefix,
     outer-pipe style and valid GFM shape. Shell table ops `opMoveRowUp/Down` and
     `opMoveColumnLeft/Right` expose them in the cell context menu under "Move"; active-cell
     tabs follow the moved cell and each operation is one undo step.
   - `editing.ClearTableCells` replaces every valid source cell in an inclusive rectangle with
     empty text, preserving pipes/delimiter/header. Shift+click and pointer drag select an
     inclusive cell rectangle (highlighted with `Palette.SurfacePressed`); Delete/Backspace
     clears it as one undo step, Escape/outside press clears the selection. Selection state is
     keyed to the source version and discarded on edit.
   - Tall tables (more than 10 estimated rows) render the grid in a bounded `ui.ScrollView`
     (height 280 DIPs) inside a fixed block height; the shell's `onInput` handles `InputScroll`
     over a hovered tall table through a persistent `ui.ScrollState` (the editor root takes
     wheel events before plain ScrollView overflow handling), consuming it until the table
     reaches its top/bottom and then yielding to document scroll.
3. **Standalone raw HTML `<img>` blocks use the existing image pipeline.**
   - `markdown/html_image.go` parses a single-line HTML block that is exactly one `<img>`
     tag (case-insensitive name, quoted/unquoted attributes, `/` self-close, optional
     surrounding spaces), decoding `src`, `alt`, `title` with HTML character references and
     ignoring other attributes. It records a block `Image` node with the line range and decoded
     fields, so projection/shell reuse the existing block image loader, percent decoding,
     source-size limits, fit/tooltip/reload/reveal behavior and source bytes unchanged.
   - Inline HTML images mixed with text, empty-src tags, trailing text and multi-line tags stay
     source as before; `<details>`, `<div align=center>` and `<sup>/<sub>` remain deferred.

## Consequences

- Selection/caret `Apply` at 1 MB no longer reparses the document or builds derived caches; a
  source edit still pays the full parse (conservative fallback; stateful incremental parsing
  remains deferred).
- Table editing gains reversible row/column moves, bounded inner scrolling and rectangle
  clearing with one-step undo; drag reordering/resize by handles, inner horizontal scrolling and
  main-editor strict-inside-table selection fallback remain deferred.
- Standalone HTML `<img>` lines now render as native block images with title tooltips and
  reload behavior; inline/mixed HTML images still stay source. No new dependency, no MyGo fork,
  no second document model.

## Evidence

- `internal/document`: `TestSourceVersionCache` (version/cache behavior).
- `internal/shell/parse_cache_internal_test.go`: `TestApplyReusesParsedDocUntilSourceChanges`
  (selection Apply reuses Doc/code tokens; edit reparses) and
  `BenchmarkEnsureParsedUnchanged1MB` (~360 ns/op, 0 B/op, 0 allocs/op on Ryzen 5 5600).
- `internal/editing/table_move_test.go`, `internal/shell/table_test.go`: row/column move
  source edits, quoted/bare tables, active-cell follow, one undo, shift-click/drag multi-cell
  clearing.
- `internal/shell/table_internal_test.go`: tall table clamped height (318 DIPs), inner scroll
  keeps toolbar fixed in place and reaches the last cell.
- `internal/markdown/html_test.go`, `internal/markdown/image_test.go`,
  `internal/projection/html_test.go`, `internal/shell/images_kernel_test.go`: raw HTML img
  parsing/attributes, corpus count, projection descriptor/reveal, rendered height/tooltip/
  source preservation.
- Full gates on `feat/deferred-items`: `gofmt -l .`, `go build ./...`, `go vet ./...`,
  `go mod tidy -diff`, `go test -count=1 ./...`, and focused `-race` all pass.

## Amendment (#18, 2026-12-24)

The standalone raw HTML `<img>` parser now also records `width`, `height`, `align` and
`style`; `projection.Image` resolves them through `htmlcss` and the shell applies them
(prerelease behavior ignored these attributes). Inline/mixed HTML images in Markdown stay
source as before; images inside renderable raw HTML blocks are now native rendered (ADR 0032
amendment #18). Evidence: `internal/markdown/html_test.go`
(`TestHTMLImageBlockDisplayAttributes`), `internal/projection/html_test.go`
(`TestHTMLImageBlockDisplayAttrsProject`), `internal/shell/html_image_test.go`
(`TestHTMLImageBlockREADMEIcon`).
