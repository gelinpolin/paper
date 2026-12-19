# Native math rendering with Untie

- Status: **Done — implemented on `feat/math-rendering`; merged into local `main` as merge
  commit recorded in `docs/PROJECT_STATE.md` and `docs/HANDOFF.md` (2026-12-20).** GitHub Issue
  not created (no owner approval for GitHub mutation).
- Milestone: post-M5 / M4 advanced math extension
- Type: feature
- Related: ADR 0028, ADR 0017, ADR 0018, ADR 0027,
  `docs/research/MATH_RENDERING_RESEARCH.md`, `docs/TESTING.md`.

## Context

Math stayed source because pinned MyGo `v1.0.0-beta.12` has no math renderer. The owner
selected Untie v0.5.1 after the research report and asked to start development. The source
buffer remains the only authoritative document; formulas are derived and never rewrite source
bytes.

## Scope

- Add an `internal/math` backend-neutral engine boundary over Untie v0.5.1 with an embedded,
  unmodified STIX Two Math font and its SIL OFL 1.1 license.
- Extend `internal/markdown` with `MathBlock`/`Math` nodes (including single-dollar math via
  MyGo `ExtDollarMath`) preserving byte-exact ranges and TeX bodies.
- Extend `internal/projection` with math descriptors, whole-block/span hiding, selection reveal
  and source-preserving edge cases; keep math inside tables as source.
- Add the shell math loader (worker, coalesced queue, bounded LRU cache, stale guard, cleanup)
  and native display-list rendering for display blocks and inline measured replacements, with
  failure fallback to source, accessibility labels, resize reflow and screenshots.
- Enforce the boundary in `internal/boundary`, add tests for Unicode/CJK, update CI, docs,
  ADR 0028 and issue 0015.

Out of scope: math source-map/caret editing, extra TeX dialects, CJK font fallback, table-cell
formula typesetting, display-block height clamp, persistent cross-launch cache, and GitHub
mutation.

## Acceptance checklist

| AC | Status |
|---|---|
| AC-1 Untie engine wrapper and embedded STIX font/license; only `internal/math` imports Untie; no MyGo types cross the boundary | done — `internal/math/math.go`, `fonts/STIXTwoMath-Regular.otf` (SHA-256 `3a5f3f26...7518e8c`), `fonts/STIX-OFL-1.1.txt`, `TestUntieImportedOnlyByMath`, `TestParserBoundary` |
| AC-2 Markdown math nodes for `$...$`, `$$...$$`, `\(...\)`, `\[...\]`; byte-exact ranges/TeX, currency/escape and CJK behavior; table cells parsed | done — `internal/markdown/math.go`, `math_test.go`, fuzz kind bound |
| AC-3 Projection hides complete display blocks and inline formulas, reveals exact source on selection, keeps open/empty/EOF-no-newline blocks source, and excludes table math | done — `internal/projection/projection.go`, `math_test.go` |
| AC-4 Display math block renders natively via Painter/Path from above its first line, centered at column width, with placeholder/kept height, reveal shield, resize reflow and source fallback on render failure | done — `internal/shell/math.go`, `shell.go`, `math_test.go` (`TestMathBlockPreview`, `TestMathClickRevealsSourceAndShield`, `TestMathPlaceholderAndHeightKept`, `TestMathBlockRerendersForColumnResize`, `TestMathFailureFallsBackToSource`) |
| AC-5 Inline math renders at the editor baseline as a measured replacement with alt label, stays source while loading/failed, reveals source when selected, and leaves other formulas rendered | done — `TestInlineMathRendersAndReveals`, `TestInlineMathLoadingShowsSource`, `TestMathFailureFallsBackToSource` |
| AC-6 Async loader uses one worker, lazy engine creation, coalesced slot queue/post refresh, 128-entry frame-pinned cache, stale generation guard and cleanup | done — `TestMathCoalescesEditsAndIgnoresStale`, `TestMathLoaderCacheBound`, `TestMathEngineFailureFallsBackToSource` |
| AC-7 Source buffer never rewritten; table-cell math remains editable source; currency stays text; real Untie integration and Unicode/CJK covered | done — buffer assertions throughout, `TestTableCellMathKeepsSource`, `TestMathUntieIntegration`, `TestUnicodeAndCJKFormula`, `TestMathCJKOffsets`, `TestInlineMathCJKReveal` |
| AC-8 Full gates, focused race, screenshot evidence and CI/docs updated | done — `gofmt -l .`, `go build ./...`, `go vet ./...`, `go mod tidy -diff`, `go test -count=1 ./...`, focused `go test -race`; screenshots `docs/images/math-rendering.png` and `math-revealed.png`; ADR 0028, PROJECT_STATE, ROADMAP, TESTING, HANDOFF, WORK_LOCK and CI updated |
