# ADR 0018: Mermaid Preview Through a Native SVG Block

- Status: Accepted
- Date: 2026-12-14
- Related: ADR 0001 (source is authoritative), ADR 0013 (block images),
  ADR 0017 (M4 audit, Mermaid deferred), `docs/research/MERMAID_RENDERING_RESEARCH.md`

## Context

ADR 0017 deferred Mermaid because the pinned MyGo had no diagram renderer. The research note
`docs/research/MERMAID_RENDERING_RESEARCH.md` changes the facts:

- MyGo can draw simple SVG natively, but not Mermaid.js' default HTML labels (`foreignObject`) or
  CSS attribute selectors.
- **Pele 1.13.0** produces plain SVG that MyGo parses with zero unsupported items for every tested
  diagram family, including CJK and dark colors.
- Running Pele in **goja**, a pure-Go JavaScript engine, needs no browser, DOM, network or external
  process. The measured cost is about 273 ms one-time load and 1–3 ms per render, plus about 17 MB
  of binary and a 713 KB asset.
- The merman WASM alternative is not ready: 27 MB, ~5.4 s startup, and visible class/state/ER
  defects in the tested version.

The product still requires Markdown source to remain the sole authoritative document. A diagram
preview is derived state and may be discarded at any time.

## Decision

1. **A fenced `mermaid` block is rendered as a preview block.** The block's source bytes are never
   rewritten, normalized or exported back into the document. The projection hides the whole source
   range only while the caret/selection is outside it; entering the block reveals the original
   fences and code.

2. **The renderer is isolated in a new `internal/mermaid` package.** It exposes a backend-neutral
   `Engine`:

   ```go
   type Engine interface {
       Describe() Capabilities
       Render(ctx context.Context, req Request) (Result, error)
       Close() error
   }
   ```

   `Request` carries source, theme, font family, width and limits. `Result` carries the format
   (SVG; PNG is reserved for a future raster backend), bytes, display width/height and diagram
   kind. Failures carry a stable `RenderError` with code, line, column and message. The shell must
   not see a goja value, a Pele type, a Pele error string or a Pele CSS variable name.

3. **The initial backend is Pele 1.13.0 running in goja, emitting SVG.** The bundle and licenses are
   pinned and vendored with the exact build command recorded. `goja` is imported only by
   `internal/mermaid`; `markdown`, `projection` and the shell do not import it.

4. **MyGo draws the SVG natively.** `internal/mermaid` returns SVG bytes; the shell parses it with
   `ui.ParseSVG` and caches the resulting `*ui.SVG` by source hash, theme and font. Rebuilding a new
   `*ui.SVG` every frame is forbidden because it defeats MyGo's picture cache. A backend whose SVG
   `Unsupported()` is non-empty is a failure for this path, not a silent partial drawing.

5. **Rendering is asynchronous and versioned.** A worker owns the engine; results are keyed by a
   hash of the current block source. A result is applied only if the current block's hash still
   matches. Rendering never blocks typing; typing updates a debounced preview, and a stale result
   cannot overwrite a newer block. Source size, edge count, output bytes, pixels and wall time are
   bounded; a timeout interrupts and discards the runtime.

6. **Interaction is a stacked live preview.** The diagram block sits above the opening fence. With
   the caret outside the block, the source is hidden and the diagram remains. With the caret inside,
   the original source expands below the diagram and the preview keeps updating. Clicking the diagram
   reaches the source in one click. Loading uses a stable placeholder; invalid syntax gets a compact
   error card with the source one click away; a renderer failure falls back to editable source, never
   a blank block. If the MyGo layout spike shows this cannot be made stable, alternation (diagram
   outside, source inside) is the permitted fallback; it is not a return to a WebView or a second
   document.

7. **No WebView, DOM, HTML editor, remote rendering service or second rich-text document is
   introduced.** Pele runs without host APIs. Diagram previews are disposable derived state;
   undo/redo, IME, selection, copy and save all continue to operate on the Markdown buffer.

8. **The renderer is replaceable.** Because the shell sees only the `Engine` contract, a future native
   Go/Rust renderer, a fixed merman, or an external raster backend can replace Pele without changing
   the projection, block interaction, cache or user-visible source behavior. The migration must run
   the same contract and visual corpus, include the renderer name/version in the cache key, and
   remove the old dependency and asset.

## Consequences

- `go.mod` gains `github.com/dop251/goja` and its transitive dependencies; `paper` grows by roughly
  17 MB plus a 713 KB embedded asset.
- Markdown files remain ordinary Markdown. There is no user-data migration when the renderer changes;
  only preview cache entries and visual output may differ.
- Mermaid preview fidelity follows Pele's Mermaid 12.1.0 target, not Mermaid.js pixel-for-pixel.
  Unknown syntax or a render error is shown as an error card, never as corrupted source.
- The source-first invariants and `internal/boundary` rule are unchanged. Only the app shell imports
  `ui`/`style`; only `internal/mermaid` imports goja.
- A new dependency and a JavaScript runtime require deliberate pinning, license notices and golden
  tests. A version bump is a reviewed change, not an automatic update.

## Alternatives considered

- **Mermaid.js in a WebView/browser**: rejected by the native-UI and source-first constraints.
- **mermaid-cli / Chromium**: rejected as the default; possible optional external backend later.
- **merman WASM**: not ready at the tested version; remains a future backend candidate.
- **Native Go subset**: too large for the first slice; the `Engine` boundary keeps it possible.

## Evidence

- `docs/research/MERMAID_RENDERING_RESEARCH.md`
- `internal/markdown/code.go`, `internal/projection/projection.go`, `internal/shell/images.go`
- MyGo `v1.0.0-beta.12`: `ui/image.go`, `internal/svg/`, `ui/editor/blocks.go`

