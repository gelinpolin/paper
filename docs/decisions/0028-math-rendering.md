# ADR 0028: Native Math Rendering with Untie

- Status: Accepted
- Date: 2026-12-20
- Related: ADR 0017 (M4 audit), ADR 0018 (Mermaid engine boundary), ADR 0027 (script
  replacement objects), `docs/issues/0015-math-rendering.md`,
  `docs/research/MATH_RENDERING_RESEARCH.md`

## Context

The source-first editor left math as raw source because the pinned MyGo
`v1.0.0-beta.12` has no math renderer. The owner approved the technical selection in
`docs/research/MATH_RENDERING_RESEARCH.md`: use the Untie v0.5.1 core behind a new
backend-neutral boundary, with an unmodified embedded STIX Two Math font and our own painter
adapter for MyGo beta.12. Untie's `contrib/mygo` targets MyGo v0.7.4 and is not a dependency.

The Markdown buffer must remain the only authoritative document. Formula parsing, layout,
vectors, heights, caches and accessibility names are derived state and may be discarded at any
time; rendering must never rewrite source bytes.

## Decision

1. **Backend boundary and asset.** `internal/math` exposes a small backend-neutral
   `Engine`/`Request`/`Result` contract and wraps `github.com/caelyreth/untie v0.5.1`.
   No MyGo type crosses this boundary, and `internal/math` is the only production package that
   may import Untie (enforced by `internal/boundary`). The unmodified
   `STIXTwoMath-Regular.otf` (SHA-256
   `3a5f3f26f40d5698b3c62dd085d48d6663696a3f80825aab8b553d5097518e8c`) is embedded with
   `//go:embed` together with `STIX-OFL-1.1.txt`; no system font lookup or font fallback
   chain is added. The identity `untie@v0.5.1/stix-two-math@2.13b171` is part of cache keys.
   Untie's display list is flattened into absolute box-coordinate path/rule commands with
   semantic paint roles and preserved explicit colors; the shell draws them directly through
   MyGo `Painter`/`Path` instead of an SVG round-trip. The SVG path remains a verified
   fallback only.

2. **Markdown nodes, no source rewrites.** `markdown.Parse` enables MyGo's
   `ExtMath` and `ExtDollarMath`. New additive node kinds are `MathBlock` (full-line display
   block, exact full-line range, stripped TeX `Code`, `Open` for an unclosed block) and
   `Math` (inline formula including its delimiters in `Start..End`, stripped body,
   `Display` flag). `$...$`, `$$...$$`, `\(...\)` and `\[...\]` are recognized subject
   to MyGo's dollar/currency heuristics (for example `$5 and $10` and escaped `\$5` stay
   literal text). Table cells are parsed through the same inline parser, so they can carry
   `Math` nodes.

3. **Projection descriptors and reveal.** `projection.Build` emits `MathBlock` descriptors
   for complete, non-empty display blocks with a newline-ending closing line, and `MathInline`
   descriptors for inline formulas outside selections. A hidden display block gets one
   whole-block empty replacement covering its full source lines; a hidden inline formula gets
   one span replacement. Any selection touching a formula reveals the exact source (the block
   descriptor stays with `Revealed=true` and no replacement; inline math emits no descriptor or
   replacement). Open, empty or EOF-without-newline display blocks stay ordinary source. All
   math whose range lies inside a GFM table is skipped by the main projection and by the table
   cell's projection, so cell math remains raw editable source.

4. **Display blocks use the stacked live preview.** The shell creates an `editor.Block` above
   the first line, labelled from Untie's spoken/text alternative (or `Math formula: <source>`).
   Before layout it is 72 DIP high; a ready block is `Bounds.Height + 2 * 10` DIP, centered in
   the editor column. Loading keeps the block's previous ready height (line-keyed, then
   source-keyed) so editing or moving does not collapse the page. A revealed block stays
   visible with the exact source below it and carries a pointer shield so pressing the formula
   does not move the caret. A failed formula drops both block and replacement, leaving the
   editable source visible; there is no error card and no raw renderer message.

5. **Inline formulas become measured replacement objects only when ready.** An inline formula
   is hidden and replaced by an `editor.Replacement` with measured `Width`, accessible
   `Label` and a `Content` painter that draws the display list on the surrounding text
   baseline. Until the layout is ready (or when it fails), the source stays visible and
   editable. This also respects a MyGo beta.12 layout rule discovered during the spike: a
   replacement's paint key includes the displayed text but not a changed `Content` width, so
   changing width in place does not repaint the row, whereas inserting the object replaces
   text with the object character and repaints correctly. The inline height remains the
   editor's single row; tall inline constructs are not given extra line box height.

6. **Asynchronous loader, cache and failure policy.** One math worker is started lazily per
   app. Requests are keyed by `math.Key` (renderer version, exact source, mode, size,
   alignment, max width). Display requests are not laid out until the editor column width is
   known; resize changes max width and re-renders. A current-frame-pinned LRU keeps up to 128
   entries, queued jobs for a replaced block slot are coalesced, out-of-date generations do
   not overwrite newer entries, and finished jobs post one coalesced UI refresh. The Untie
   engine and embedded font load on the worker, never on the UI thread. Closing the window
   cancels in-flight work and closes the engine; the worker is not joined. Theme colors are
   resolved at draw time (`Text`, `Danger`, `TextMuted`) while explicit formula colors pass
   through unchanged.

7. **Boundaries, tests and evidence.** The shell remains the only MyGo UI importer;
   `internal/math` imports neither MyGo nor projection/shell; only `internal/math` imports
   Untie. Untie is a direct module dependency and `golang.org/x/image` moves to `v0.47.0`.
   Tests cover the math contract (inline/display/matrix/chem, Unicode/CJK, invalid recovery,
   wrapping, cache keys), Markdown byte ranges/delimiters/table cells, projection hide/reveal
   and edge cases, shell display/inline rendering, loading/failure fallback, reveal/shield,
   table source preservation, coalescing/eviction, resize reflow, real Untie integration and
   headless screenshots `docs/images/math-rendering.png` and
   `docs/images/math-revealed.png`. CI includes `internal/math` in pure and headless UI jobs.

## Consequences

- Display and inline formulas now render natively with no WebView, HTML or JavaScript editor;
  Markdown bytes stay untouched and all rendered state can be rebuilt.
- Display math is centered and line-broken at the editor column. Inline math is measured and
  accessibility-named; selection reveals exact source for editing. Formulas inside tables,
  unclosed/open/empty display blocks and EOF blocks without a final newline remain source.
- `ExtDollarMath` is now enabled for the whole document, so a document with unescaped
  single-dollar pairs that look like math will be interpreted as formulas under MyGo's
  heuristics; escaped dollars and currency examples remain text.
- The pinned STIX font has no CJK glyphs: `\text{中文}` and similar inputs render through
  Untie's visible recovery/diagnostics instead of a CJK font fallback, and are documented as a
  known limit. There is no math-specific vertical expansion for tall inline formulas, no math
  source-map/caret mapping, no display-block height clamp, and no persistent render cache across
  launches.
- The loader cache is bounded by entry count (128), not by vector bytes; current-frame entries
  are pinned and may temporarily exceed the bound on a page with more simultaneous formulas,
  as Mermaid's cache does.
