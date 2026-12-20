# M5 — Mermaid Preview Through a Native SVG Block

- Status: **Done 2026-12-20 — M5a–M5c merged on `main`; M5d Linux real-window checks and
  headless CJK IME composition coverage completed; GitHub issue #10 closed. Platform-level
  macOS/Windows manual checks remain in the general manual matrix.**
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
      (`TestGojaImportedOnlyByMermaid`).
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
      `TestMermaidRawErrorsDoNotLeak`, `TestMermaidTimeoutAndTooLargeCards`). Loading and error
      cards are named groups, not images (`TestMermaidErrorCard`).
- [x] **AC-7.** Theme uses the app palette through the renderer boundary, a full palette or
      font change renders again, and Pele CSS variable names do not leak into the shell
      (`TestMermaidThemeChangeRendersAgain`, `TestMermaidPaletteOnlyThemeRendersAgain`,
      `docs/images/m5-mermaid-block.png`, `docs/images/m5-mermaid-dark.png`). Linux light
      (`m5d-mermaid-light.png`) and dark (`m5d-mermaid-dark.png`, private settings portal) real
      windows are legible; macOS/Windows real-window legibility stays in the per-platform manual
      matrix.
      (`TestMermaidHeightFollowsResize` proves the real resize path in the headless harness.)
- [x] **AC-8.** Diagram above the opening fence; source visible below it while editing;
      clicking the diagram reaches its start in one click; keyboard entry works; leaving the block
      returns to diagram-only; a revealed container block shows its source with no parent bars,
      bullets or check boxes (`TestMermaidPreviewBlock`, `TestMermaidClickReachesSource`,
      `TestMermaidClickShieldWhileRevealed`, `TestMermaidKeyboardEntry`,
      `TestRevealedDiagramSuppressesContainerMarks`, `docs/research/MERMAID_BLOCK_SPIKE.md`).
      M5d real window (2026-12-20, Linux light): click reveals source below; shield keeps caret
      in source while pressing the revealed diagram; clicking a tail paragraph hides source again;
      tall diagram is height-clamped; wheel scroll moves the document; narrow (480×700), short
      (900×400) and large (1280×800) resizes re-fit; zoom/full-screen controls work
      (`m5d-mermaid-light/revealed/narrow/large/fullscreen/zoom.png`).
- [x] **AC-9.** Copy is source-exact; rendered copy keeps the fenced Mermaid source;
      accessibility names the block and gives loading/error cards a group role; source stays
      ordinary editable text; no focus trap (`TestCopyRenderedAndSourceAcrossConstructs` Mermaid
      cases, `TestMermaidPreviewBlock`, `TestMermaidClickShieldWhileRevealed`,
      `TestMermaidErrorCard`). Real AT-SPI tree check on Linux exposes `grouping`/`image`
      `Mermaid flowchart diagram`, the four named zoom/full-screen buttons and the `100%` label;
      audible VoiceOver/Narrator/macOS/Windows AT reads remain platform manual checks.
- [x] AC-10 Tests cover renderer families/CJK/malformed/limits, projection ranges and reveal
      (CRLF/CR/EOF/unclosed/nested/container, including a revealed container's parent markers),
      shell async/stale/theme/palette-only/error/click/copy/a11y/resize/close/eviction/two
      diagrams/CRLF, and `ui.ParseSVG(...).Unsupported() == nil` for every tested family
      (`TestMermaidFamiliesParseWhole`, `TestRevealedDiagramSuppressesContainerMarks`,
      `TestMermaidHeightFollowsResize`, `TestDiagramLoaderCloseCancelsRender`,
      `TestMermaidCacheKeepsLoadingEntries`, `internal/projection/diagram_test.go`,
      `internal/shell/mermaid_test.go`). Live update is immediate and asynchronous, so a debounce
      test is replaced by the coalescing tests.
- [x] AC-11 `go build ./...`, `go vet ./...`, `go test ./...`, `gofmt -l .` and
      `go mod tidy -diff` clean; race run clean on `internal/shell`, `internal/projection` and
      `internal/mermaid`; `internal/boundary` still passes.
- [x] AC-12 ADR 0018, the research note and the block spike record the measurements, limitations and
      the pinned renderer baseline; `docs/PROJECT_STATE.md` and `docs/TESTING.md` carry the M5
      measurements and manual matrix.

## Integration review fixes (2026-12-14)

The first integration review requested changes; this branch now fixes them:

1. A revealed Mermaid block suppresses the parent quote bars, list/bullet replacements and task
   boxes inside its range, so the source shows exactly as written in a quote, nested quote, list,
   nested list, task or quote+list container (`TestRevealedDiagramSuppressesContainerMarks`).
2. The height clamp follows a real `Tester.Resize`: an editor-size effect re-applies and re-lays out
   after the new layout, so a 900×700 fit becomes the 900×400 fit and back
   (`TestMermaidHeightFollowsResize`).
3. Loader shutdown is cancellable: `close()` cancels the render context, the worker exits and closes
   the engine; the UI does not join a render on its thread (`TestDiagramLoaderCloseCancelsRender`,
   `TestMermaidEngineClosesWithWindow`).
4. Docs are aligned with `main`'s ADR 0018/research note; AC-7/8/9 are marked partial pending the
   M5d real-window checks.
5. Theme invalidation compares the full palette-and-font signature, not only dark/font; a
   palette-only change renders again (`TestMermaidPaletteOnlyThemeRendersAgain`).
6. Eviction never drops a loading entry, and entries the current projection shows are pinned, so a
   document with more diagrams than the cache bound neither loses a pending render nor churns
   (`TestMermaidCacheKeepsLoadingEntries`).
7. Loading and error cards are named groups (`Mermaid diagram rendering`, `Mermaid diagram error`)
   instead of image-role blocks; a ready SVG keeps the image role.
8. ADR 0018 now records that the renderer name/version is part of the cache identity through the
   one-engine loader and per-entry binding.

Extra coverage from the review: two diagrams in one document, a CRLF document (LF snapshot for
ranges, CRLF kept on save), timeout/too-large cards, and the palette-only theme change.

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
- Manual (M5d, completed on Linux 2026-12-20): light/dark real windows, narrow/short/large
  windows, tall diagram clamp, real pointer click/shield/leave paths, error card reveal, wheel
  scroll, zoom/full-screen controls, AT-SPI accessible names; CJK IME composition inside the
  revealed block is covered by `TestMermaidCJKIMECompositionInRevealedBlock`; macOS/Windows and
  audible speech remain per-platform manual passes.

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

## M5d verification (2026-12-20)

- Linux light real window (900×700, XWayland `GDK_BACKEND=x11`): tall CJK flowchart renders; click
  reveals source while diagram stays above; shield keeps caret at Ln 7 Col 12 while the diagram is
  pressed; clicking a tail paragraph hides source; error card shows `Unsupported Mermaid diagram`
  and click reveals the exact fenced source.
- Dark real window: launched under a private D-Bus session with a mock settings portal
  (`org.freedesktop.appearance color-scheme=1`), background `rgb(24,24,27)`, CJK labels and
  controls legible.
- Resizes 480×700, 900×400, 900×700, 1280×800 re-fit the diagram (55% height clamp / editor
  column cap) with controls reachable; wheel scroll moves the document; full-screen modal opens
  and Escape closes; `+` zooms to 125%.
- Real AT-SPI tree read: `paper` exposes `grouping`/`image` `Mermaid flowchart diagram`, buttons
  `Zoom out Mermaid diagram`, `Zoom in Mermaid diagram`, `Reset Mermaid diagram zoom`,
  `Open Mermaid diagram full screen`, and label `100%`.
- CJK IME composition commit in the focused revealed block covered by
  `TestMermaidCJKIMECompositionInRevealedBlock` (compose `中文`, commit, verify byte-exact source
  around it, undo one step).
- Screenshots: `docs/images/m5d-mermaid-light.png`, `m5d-mermaid-revealed.png`,
  `m5d-mermaid-dark.png`, `m5d-mermaid-narrow.png`, `m5d-mermaid-large.png`,
  `m5d-mermaid-error.png`, `m5d-mermaid-error-revealed.png`,
  `m5d-mermaid-fullscreen.png`, `m5d-mermaid-zoom.png`.
