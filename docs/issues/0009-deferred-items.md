# Deferred items — incremental parse reuse, table interactions, raw HTML images

- Status: **Done — Batch 1 implemented on `feat/deferred-items`, full gates/race pass, merged
  into local `main` (2026-12-19). Later batches remain tracked in PROJECT_STATE / ADR 0023.**
  GitHub Issue not created (no owner approval for GitHub mutation).
- Milestone: post-kernel deferred cleanup (M3/M5/M4 follow-ups)
- Type: Feature + performance
- Decision: ADR 0023
- Related: ADR 0013, 0014, 0016, 0019, 0020, 0022; `docs/PROJECT_STATE.md`.

## Context

Kernel completion merged core Markdown fixes (ADR 0022) and left documented deferred limits:
M3 incremental parsing/parse reuse, table drag/reorder/resize, multi-cell selection deletion,
inner table scrolling, raw HTML blocks (`details` folding, HTML `img`, centered `div`),
`<sup>/<sub>` baseline, Math, MyGo soft-wrap quote border, image file cache revalidation on the
UI thread, Mermaid last-line/zoom/pan/clickable nodes, full-UI CI, and the real-window manual
matrix. This issue starts removing those deferrals in verified batches.

## Batch 1 scope and outcome

1. **Parse reuse / conservative incremental parse (M3)** — done.
   `document.SrcVersion` caches the normalized source by buffer version; `App.ensureParsed`
   reuses the parsed Doc, outline, definitions text, quote lines, mark ranges and code tokens
   for unchanged source; any edit falls back to a full parse. `TestApplyReusesParsedDocUntilSourceChanges`
   and `BenchmarkEnsureParsedUnchanged1MB` (~360 ns/op, 0 allocs) added.
2. **Table deferred interactions** — row/column move commands done; inner scroll done;
   multi-cell selection/delete done.
   - Move row/column source edits (`editing.MoveTableRow/MoveTableColumn`), menu under
     "Move", active-cell follow and one undo.
   - Tall-table grid clamped to 280 DIPs with a ScrollState-driven inner wheel scroll; toolbar
     fixed and last cell reachable.
   - Shift+click/drag rectangle selection with `Palette.SurfacePressed` highlight and
     Delete/Backspace clearing via `editing.ClearTableCells` as one undo step.
3. **Raw HTML standalone image block** — done.
   Single-line `<img src=... alt=... title=...>` HTML block becomes a native block image through
   the existing image pipeline (percent paths, title tooltip, source reveal, reload); inline,
   empty-src, trailing-text and multi-line HTML images stay source.

Out of scope for this batch and still deferred: Math, `<sup>/<sub>` baseline,
`<details>/<summary>` folding and `<div align=center>`, table drag reorder/resize (handles),
Mermaid zoom/pan/full-screen/clickable nodes and EOF fence, image content hashing/UI-thread
stat, full-UI CI, real-window manual matrix.

## Acceptance Criteria

- [x] AC-1 Document source snapshot cache and version; shell parse/derived reuse for unchanged
      source; full parse fallback on any edit; tests and benchmark.
- [x] AC-2 Table row/column move commands produce valid source and one undo step; tests.
- [x] AC-3 Tall table scrolls inside its block; normal table layout unchanged; tests.
- [x] AC-4 Multi-cell selection clearing keeps table structure, one undo step, works with
      mouse drag/shift and keyboard; tests.
- [x] AC-5 Standalone raw HTML `<img>` block renders with alt/title/percent/reload and source
      reveal; inline/mixed HTML images stay source; tests.
- [x] AC-6 Full gates: `gofmt -l .`, `go build ./...`, `go vet ./...`, `go mod tidy -diff`,
      `go test -count=1 ./...`, focused `-race`; docs ADR/state/roadmap/testing/handoff.
