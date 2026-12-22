# ADR 0018: Mermaid Preview Through a Native SVG Block

- Status: Accepted; amended by ADR 0034 (2026-12-22: ready diagrams show source in
  place while editing, not a stacked diagram-plus-source view)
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
  process. The measured cost is about 247 ms first-engine load and 1.8–2.4 ms per steady render,
  plus about 15.2 MB of linked binary and a 730 KB asset.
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
   not see a goja value, a Pele type or a Pele error string. The returned SVG bytes are opaque to
   the shell: they contain Pele's own `--pele-*` variables and classes, but no shell code may parse
   or depend on those names.

3. **The initial backend is Pele 1.13.0 running in goja, emitting SVG.** The bundle and licenses are
   pinned and vendored with the exact build command recorded. `goja` is imported only by
   `internal/mermaid`; `markdown`, `projection` and the shell do not import it.

4. **MyGo draws the SVG natively.** `internal/mermaid` returns SVG bytes; the shell parses it with
   `ui.ParseSVG` and caches the resulting `*ui.SVG` by source hash, theme and font. The loader that
   owns the cache serves exactly one engine, and every entry records that engine's name and version,
   so a replaced renderer cannot reuse an old parsed SVG. This is how the renderer identity is part
   of the cache key without a load-before-first-frame. Rebuilding a new `*ui.SVG` every frame is
   forbidden because it defeats MyGo's picture cache. A backend whose SVG `Unsupported()` is
   non-empty is a failure for this path, not a silent partial drawing.

   The cache is bounded (64 parsed SVGs / 32 MiB in the implementation), but entries the current
   projection still shows are pinned: evicting one would make the next frame ask for it again and
   churn renders. A document with more diagrams on screen than the bound therefore keeps their
   parsed SVGs until they leave the document; the bound limits stale entries, not the live set.

5. **Rendering is asynchronous and versioned.** A worker owns the engine; results are keyed by a
   hash of the current block source. A result is applied only if the current block's hash still
   matches. Rendering never blocks typing; queued requests coalesce to the latest source, and a
   stale result cannot overwrite a newer block. Source size, edge count, output bytes, pixels and
   wall time are bounded; a timeout interrupts and discards the runtime. The per-render deadline
   also covers reloading the precompiled bundle after a discard. A call already waiting for the
   engine mutex is not cancellable by context; it returns after the in-flight render, which is
   bounded by the same deadline.

6. **Interaction is a stacked live preview.** The diagram block sits `Above` the opening fence. With
   the caret outside the block, the source is hidden and the diagram remains. With the caret inside,
   the original source expands below the diagram and the preview keeps updating. Clicking the diagram
   reaches the source in one click. Loading uses a stable placeholder; invalid syntax gets a compact
   error card with the source one click away; a renderer failure falls back to editable source, never
   a blank block.

   The MyGo block spike (ADR evidence below) measured this as stable: one block, no duplicates,
   stable scroll anchor, exact source growth below, and measured-height survival. Three rules are
   part of the decision: keep `Above: true` (Below splits the opening fence from its body); make the
   block `Interactive` with a press shield only while the source is revealed (otherwise a press maps
   into the fence's info string); and clamp the preview to a fraction of the viewport (55% in the
   implementation) so a tall diagram cannot push the revealed source off-screen after a press, which
   never scrolls. Alternation is reserved for the tall-block case or a future click-mapping change,
   not the general interaction. A closing fence that is the file's final byte with no trailing
   newline stays source-only, because MyGo cannot hide an unterminated final line and appending a
   newline would rewrite the source.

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
  15.2 MB plus a 730 KB embedded asset.
- Markdown files remain ordinary Markdown. There is no user-data migration when the renderer changes;
  only preview cache entries and visual output may differ.
- Mermaid preview fidelity follows Pele's Mermaid 12.1.0 target, not Mermaid.js pixel-for-pixel.
  Unknown syntax or a render error is shown as an error card, never as corrupted source.
- The source-first invariants and `internal/boundary` rule are unchanged. Only the app shell imports
  `ui`/`style`; only `internal/mermaid` imports goja.
- A new dependency and a JavaScript runtime require deliberate pinning, license notices and golden
  tests. A version bump is a reviewed change, not an automatic update.
- The first `New` is synchronous (~247 ms) and must run on the worker, not the UI thread. Only 13 of
  Pele's 33 advertised diagram kinds are covered by the initial golden corpus; the rest degrade to
  the error/source fallback until added to the corpus.
- Tall diagrams are scaled to 55% of the viewport; there is no inner scroll, zoom or pan in this
  slice. A wide diagram is fitted to the 640 DIP text-column cap. (Interactive fit, zoom/pan and
  full screen are added by ADR 0024.)

## Alternatives considered

- **Mermaid.js in a WebView/browser**: rejected by the native-UI and source-first constraints.
- **mermaid-cli / Chromium**: rejected as the default; possible optional external backend later.
- **merman WASM**: not ready at the tested version; remains a future backend candidate.
- **Native Go subset**: too large for the first slice; the `Engine` boundary keeps it possible.

## Evidence

- `docs/research/MERMAID_RENDERING_RESEARCH.md`
- `docs/research/MERMAID_BLOCK_SPIKE.md` (stacked/alternation geometry, click mapping, EOF case)
- `internal/markdown/code.go`, `internal/projection/projection.go`, `internal/shell/images.go`,
  `internal/shell/mermaid.go`
- `docs/images/m5-mermaid-block.png`, `docs/images/m5-mermaid-revealed.png`,
  `docs/images/m5-mermaid-dark.png`
- MyGo `v1.0.0-beta.12`: `ui/image.go`, `internal/svg/`, `ui/editor/blocks.go`

## Amendment 2026-12-22 — EOF fence limitation verified

The limitation recorded in decision 6 is confirmed against MyGo `v1.0.0-beta.14`,
and the root cause is in the editor line-hiding layer, not in the Markdown parser
wrapper or projection calculation:

- `internal/markdown` parses a fenced Mermaid block whose closing fence is the file's
  last bytes with no trailing newline as a **closed** `CodeBlock` node (`Open == false`,
  `End == len(src)`, both fence markers present, `Code == "graph TD\n"`). Regression test:
  `internal/markdown.TestMermaidClosingFenceAtEOFWithoutNewlineParsed`.
- MyGo's `ui/editor/replace.go` (`replacedLines`) hides only the lines
  `LineOf(Start) .. LineOf(End)-1`. `internal/rope/text.go`'s `LineOf(len(text))` on a
  file without a final newline is the last line itself, so a whole-range replacement
  through EOF cannot hide the closing fence line; that line remains below the diagram.
  This was measured in `docs/research/MERMAID_BLOCK_SPIKE.md` and is unchanged in beta.14.
- `projection.diagramBlock` therefore rejects that EOF shape, falling back to ordinary
  fenced-code source. The projection and shell regression tests make the fallback explicit:
  `internal/projection.TestMermaidClosingFenceAtEOFWithoutNewlineStaysSource` and
  `internal/shell.TestMermaidClosingFenceAtEOFWithoutNewlineStaysSource`. The block stays
  editable/revealable, no render is requested, the buffer bytes are unchanged, and only a
  user edit adding the missing newline enables the preview.
- `State` has no public API for hiding an arbitrary unterminated final line, and the only
  editor mechanisms that hide lines (folds, diff-collapsed lines, replacements) are either
  user folding or diff-only. Appending a newline to the buffer for rendering would rewrite
  Markdown source and violate ADR 0001. A small shell workaround would require a private
  fold hack or zero-height line styling, neither is a clean public contract.

Resolution: keep the source-only fallback and the explicit tests until MyGo's
`replacedLines` hides an unterminated final line covered completely by an empty
whole-line replacement. That upstream change would also fix images, tables and display
math ending at EOF without a newline; no fork or source rewrite is introduced here.
