# M5 — Mermaid Preview Through a Native SVG Block

- Status: **Approved 2026-12-14. M5a is `d25d0f2`; M5b/M5c are implemented on
  `feat/mermaid-preview` and awaiting review; M5d's real-window manual checks remain. Tracked as
  [gelinpolin/paper#10](https://github.com/gelinpolin/paper/issues/10).**
- Milestone: M5 (no GitHub milestone exists; tracked in `docs/ROADMAP.md`)
- Type: feature
- Decision: ADR 0018
- Evidence: `docs/research/MERMAID_RENDERING_RESEARCH.md`

## Context

ADR 0017 deferred Mermaid because the pinned MyGo had no diagram renderer. The Mermaid research
changes the facts: Pele 1.13.0 in goja produces plain SVG that MyGo parses with zero unsupported
items for the tested diagram families; the measured cost is ~273 ms one-time load, 1–3 ms per
render, ~17 MB binary and a 713 KB asset. merman WASM is not ready (27 MB, ~5.4 s startup,
class/state/ER defects).

The product invariant is unchanged: the Markdown buffer is the sole authoritative document.

## Desired outcome

A fenced `mermaid` block previews as a native SVG block when the caret is outside it, and reveals
the original source in place when the caret enters it. The preview is asynchronous, bounded,
themed, cached and replaceable. No WebView, DOM or second rich-text document is introduced.

## Acceptance criteria

- [x] AC-1 `internal/mermaid` exposes a backend-neutral `Engine` with `Describe`,
      `Render(ctx, Request) (Result, error)` and `Close`; `Request` carries source, theme, font,
      width and limits; `Result` carries format (SVG; PNG reserved), bytes, display size and kind;
      failures carry a stable `RenderError` with code/line/column/message. **M5a (`d25d0f2`).**
- [x] AC-2 Pele 1.13.0 + pinned goja render the supported fixture families to SVG; the bundle and
      licenses are vendored with the exact build command; only `internal/mermaid` imports goja
      (`TestGojaOnlyInMermaid`).
- [x] AC-3 `markdown`/`projection` never parse Mermaid semantics and never import `ui`, `style` or
      goja; `projection` emits a `Diagram` descriptor and hides/reveals the whole fenced block
      without touching source bytes (`internal/projection/diagram_test.go`, `internal/boundary`).
- [x] AC-4 The shell renders through a block, parses SVG once per cache key, displays it with
      `ui.Image`, and caches parsed `*ui.SVG` by source hash + theme + font within a loader bound to
      one renderer name@version (`TestMermaidCacheOneRenderOneParse`, `TestDiagramKey`).
- [x] AC-5 Rendering runs off the UI thread; typing never blocks; results coalesce and stale results
      are rejected by source hash. Moved/deleted blocks cannot resurrect a preview
      (`TestMermaidStaleRenderCannotResurrect`, `TestMermaidEditsCoalesceQueuedRenders`).
- [x] AC-6 Loading uses a stable placeholder; invalid syntax shows a compact error card with
      line/column and one-click source; renderer failure falls back to editable source, never a
      blank block. Limits cover source bytes, edges, output bytes, pixels and wall time (M5a
      limits; `TestMermaidPlaceholderAndHeightKept`, `TestMermaidErrorCard`,
      `TestMermaidRawErrorsDoNotLeak`).
- [x] AC-7 Theme uses the app palette through the renderer boundary; light/dark diagrams are
      legible; Pele CSS variable names do not leak into the shell (`TestMermaidThemeChangeRendersAgain`,
      `docs/images/m5-mermaid-block.png`, `docs/images/m5-mermaid-dark.png`; the real-window check
      stays in M5d).
- [x] AC-8 Diagram above the opening fence; source visible below it while editing; clicking the
      diagram reaches source in one click; keyboard entry works; leaving the block returns to
      diagram-only. Alternation was not needed: the spike measured stacking stable
      (`TestMermaidPreviewBlock`, `TestMermaidClickReachesSource`, `TestMermaidClickShieldWhileRevealed`,
      `TestMermaidKeyboardEntry`, `docs/research/MERMAID_BLOCK_SPIKE.md`).
- [x] AC-9 Copy is source-exact; rendered copy keeps the fenced Mermaid source; accessibility names
      the block; source stays ordinary editable text; no focus trap
      (`TestCopyRenderedAndSourceAcrossConstructs` Mermaid cases, `TestMermaidPreviewBlock` label,
      `TestMermaidClickShieldWhileRevealed`; a real screen-reader read stays in M5d).
- [x] AC-10 Tests cover renderer families/CJK/malformed/limits, projection ranges and reveal
      (CRLF/CR/EOF/unclosed/nested), shell async/stale/theme/error/click/copy/a11y, and
      `ui.ParseSVG(...).Unsupported() == nil` for every tested family
      (`TestMermaidFamiliesParseWhole`, `internal/projection/diagram_test.go`,
      `internal/shell/mermaid_test.go`). Live update is immediate and asynchronous, so a debounce
      test is replaced by the coalescing tests.
- [x] AC-11 `go build ./...`, `go vet ./...`, `go test ./...`, `gofmt -l .` clean; race run clean on
      `internal/shell` and `internal/projection`; `internal/boundary` still passes.
- [x] AC-12 ADR 0018, the research note and the block spike record the measurements, limitations and
      the pinned renderer baseline; `docs/PROJECT_STATE.md` and `docs/TESTING.md` carry the M5
      measurements and manual matrix.

## Scope

### In scope

- `internal/mermaid` Pele/goja engine and contract tests.
- `projection.Diagram` and whole-block reveal.
- Shell diagram block, loader, cache, theme, error card and click-to-source.
- Stacked live preview if the MyGo layout spike passes; alternation otherwise.
- Docs: ADR 0018, research note, project state/handoff/TESTING updates.

### Out of scope

- WebView/HTML/Mermaid.js runtime.
- Remote rendering services.
- Zoom/pan/full-screen diagram editor.
- Clickable diagram nodes or links.
- Exporting diagrams to image files.
- Rewriting Markdown source into image links.

## Validation

- `go build ./...`, `go vet ./...`, `go test ./...`, `gofmt -l .`
- Golden corpus: flowchart, sequence, class, state, ER, pie, gantt, mindmap, journey, gitGraph,
  timeline, quadrant, CJK — all render, and each SVG parses whole in MyGo
  (`TestMermaidFamiliesParseWhole`).
- `ui.ParseSVG` + `SVG.Unsupported()` for every tested family.
- Manual (M5d, still open): CJK IME inside a Mermaid block, dark mode in a real window, narrow
  window, large diagram, real pointer click/shield paths, screen-reader read.

## Implementation evidence (M5b/M5c)

- `internal/markdown/code.go` — Mermaid language detection, `Node.Code` (container prefixes
  stripped) and `Node.Open`; an open fence's last line is code, not a bogus closing fence.
- `internal/projection/projection.go` — `projection.Diagram`, whole-block hide, line-granular
  reveal, EOF-without-newline source-only fallback.
- `internal/shell/mermaid.go` — lazy one-worker loader, parsed-SVG LRU cache, coalesced renders and
  posts, palette theme boundary, stacked block, click shield, height clamp, placeholder and error
  cards.
- `internal/editing/copy.go` — rendered copy keeps a Mermaid block's fenced source.
- Tests: `internal/projection/diagram_test.go`, `internal/shell/mermaid_test.go`,
  `internal/markdown/code_test.go`, `internal/shell/rich_copy_test.go`,
  `internal/boundary/boundary_test.go`.
- Screenshots: `docs/images/m5-mermaid-block.png`, `docs/images/m5-mermaid-revealed.png`,
  `docs/images/m5-mermaid-dark.png`.

