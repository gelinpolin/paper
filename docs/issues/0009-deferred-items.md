# Deferred items — incremental parse reuse, table interactions, raw HTML images

- Status: **In Progress — implementation on `feat/deferred-items` (2026-12-19).**
  GitHub Issue not created (needs owner approval).
- Milestone: post-kernel deferred cleanup (M3/M5/M4 follow-ups)
- Type: Feature + performance
- Decision: ADR 0023 (to be written)
- Related: ADR 0016 (M3 incremental parsing deferred), ADR 0019/0020 (table limits),
  ADR 0013/0014 (image/HTML limits), ADR 0022 (kernel completion), `docs/PROJECT_STATE.md`.

## Context

Kernel completion merged the core Markdown fixes and left documented deferred limits:
M3 incremental parsing/parse reuse, table drag/reorder/resize, multi-cell selection deletion,
inner table scrolling, raw HTML blocks (`details` folding, HTML `img`, centered `div`),
`<sup>/<sub>` baseline, Math, MyGo soft-wrap quote border, image file cache revalidation on the
UI thread, Mermaid last-line/zoom/pan/clickable nodes, full-UI CI, and the real-window manual
matrix. This issue starts removing those deferrals in verified batches.

## Batch 1 scope

1. **Parse reuse / conservative incremental parse (M3).**
   - Cache `document.Src()` by buffer version so every `Apply` does not copy the snapshot.
   - Expose `Document.Version()` and cache the parsed `markdown.Doc` plus derived outline,
     definitions text, quote lines, mark ranges and code tokens in the shell for an unchanged
     buffer; source edits fall back to a full parse (conservative). Tests prove selection/caret
     `Apply` reuses the Doc and an edit reparses; benchmarks record the reuse.
2. **Table deferred interactions.**
   - Row and column move commands (menu/toolbar) with source-preserving edits and tests.
   - Inner scrolling for tall tables so the grid no longer grows unbounded in the document.
   - Multi-cell selection (Shift+click / drag) and Delete/Backspace clearing selected cells
     while keeping valid GFM table structure; one undo step.
3. **Raw HTML standalone image block.**
   - A standalone `<img src="..." alt="..." title="...">` raw HTML block renders through the
     existing block image pipeline (percent paths, reload, tooltip, link wrapping when simple),
     revealing source on the line; mixed/inline HTML images stay source.

Out of scope for this batch and still tracked as deferred: Math, `<sup>/<sub>` baseline,
`<details>/<summary>` folding and `<div align=center>`, table drag resize, Mermaid zoom/pan/
full-screen/clickable nodes and EOF fence, image content hashing on UI, full-UI CI, real-window
manual matrix.

## Acceptance Criteria

- [ ] AC-1 Document source snapshot cache and version; shell parse/derived reuse for unchanged
      source; full parse fallback on any edit; tests and benchmark.
- [ ] AC-2 Table row/column move commands produce valid source and one undo step; tests.
- [ ] AC-3 Tall table scrolls inside its block; normal table layout unchanged; tests.
- [ ] AC-4 Multi-cell selection clearing keeps table structure, one undo step, works with
      mouse drag/shift and keyboard; tests.
- [ ] AC-5 Standalone raw HTML `<img>` block renders with alt/title/percent/reload and source
      reveal; inline/mixed HTML images stay source; tests.
- [ ] AC-6 Full gates: `gofmt -l .`, `go build ./...`, `go vet ./...`, `go mod tidy -diff`,
      `go test -count=1 ./...`, focused `-race`; docs ADR/state/roadmap/testing/handoff.
