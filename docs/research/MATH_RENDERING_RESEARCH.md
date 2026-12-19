# Math Rendering Technical Selection (TeX / Math)

- Date: 2026-12-19
- Status: research complete — recommendation awaiting owner approval; no production code changed
- Scope: choose an open-source math rendering stack that fits the native, source-first
  MyGo editor, keeps Markdown bytes authoritative, and leaves room for later features and
  performance work
- Related: ADR 0001 (source is authoritative), ADR 0017 (math deferred), ADR 0018 (Mermaid
  preview uses a backend-neutral engine + derived cache/worker), ADR 0024/0025/0026
  (interaction/revalidation patterns), `internal/mermaid` (engine boundary precedent)

## Recommendation

**Use Untie v0.5.1 (`github.com/caelyreth/untie`) as the math engine core, behind a new
backend-neutral `internal/math` boundary, with our own thin MyGo adapter targeting the pinned
`mygo v1.0.0-beta.12` and an embedded STIX Two Math font (SIL OFL 1.1). Do not depend on
Untie's `contrib/mygo` adapter package directly.**

Untie is pure Go, has the right layered model (input language → canonical IR → OpenType MATH
layout → framework-neutral display list), already carries the editor features math needs (source
hit regions, caret stops, diagnostics, line breaking, accessibility text, Presentation MathML,
bounded caches), and has a compatible license. Its SVG output also parses cleanly in MyGo
beta.12 in our probe, but the primary draw path should be the display list directly through
MyGo's `Painter`, avoiding an SVG encode/parse round-trip and keeping hit/diagnostic data.

Untie's own MyGo adapter is built against MyGo v0.7.4. The pinned v1.0.0-beta.12 API has moved
(`ui.Box()` vs `ui.Box(c)`, `style.Color` vs `ui.Color`, etc.), so the adapter is not a drop-in
dependency. The adapter is small (~152 KB of source, 600–700 lines of drawing/element glue), and
its drawing contract is simple enough to port or reimplement in `internal/shell/math.go` while
keeping the pinned MyGo version.

## Evaluation criteria

1. **Source-first and native fit** — no WebView/DOM/HTML/JavaScript requirement; parse and
   render are derived state; Markdown source is never rewritten.
2. **Rendering substrate** — produces vector geometry/rules or a display list that MyGo can draw
   with its native `Painter` / `Path` APIs (or SVG that `ui.ParseSVG` supports whole).
3. **Syntax and layout quality** — TeX math coverage (KaTeX/AMS-style), fractions, roots,
   scripts, delimiters, matrices, aligned environments, chemistry extensions; inline vs display
   metrics (ascent/descent/baseline); line breaking/wrapping.
4. **Editor affordances** — source ranges for hit testing/caret entry, diagnostics/recovery,
   accessibility text, copy/MathML, selection behavior.
5. **Extensibility** — clean engine/result boundary, canonical IR/MathML interchange, host-paint
   resolution, font fallback roles, replaceable backend, no lock-in to a DOM or a theme.
6. **Optimizability** — parse/layout cache keys, bounded caches, deterministic output, worker
   offload, coalescing, limits/timeouts, low per-frame work, direct display-list draw.
7. **Dependency, license and maintenance cost** — Go toolchain compatibility, new direct
   dependencies, binary/font assets, permissive license and clear notices, activity/version
   maturity, cross-platform build simplicity (no CGO).

## Candidate survey

| Candidate | Language / build | License | Output / MyGo fit | Syntax & layout | Editor features | Maturity / dependencies | Verdict |
|---|---|---|---|---|---|---|---|
| **Untie v0.5.1** (`caelyreth/untie`) | Pure Go, `CGO_ENABLED=0`, Go 1.27.3 | MIT OR Apache-2.0 | Framework-neutral display list of glyph paths/rules; host supplies OpenType MATH font; optional SVG/PNG/MathML; MyGo v0.7.4 adapter exists; beta.12 adapter needs port | TeX (KaTeX-shaped tested subset) + Typst; fractions/roots/scripts/limits/matrices/cases/aligned/arrays/accents/color/\ce/mhchem; inline+display; line breaking; overflow bounds | Source hits, caret stops, diagnostics with ranges, recovery modes, accessibility Alt/text/speech trees, MathML export/import subset, clipboard helpers, streaming transitions | 203 non-test Go files / 194 test files; documented stability tiers, versioned layout revision + font identity, bounded caches; deps: `go-text/typesetting v0.3.5` (already in paper), `go-typeset/bidi v0.3.1`, `x/image v0.47.0` (minor bump from paper's v0.46.0) | **Recommended core** |
| **go-tex** (`luo-studio/go-tex`) | Pure Go, Go 1.25.0 | MIT (includes RaTeX MIT notice) | Display list + text-mode SVG/PNG (tdewolff/canvas) + PDF (fpdf); embedded KaTeX TTFs (~556 KB) | Direct Go port of RaTeX: lexer 100%, parser ~99.09% vs upstream KaTeX cases, mhchem 100%; layout engine is a partial port | Minimal: diagnostics/source helper exist, no full editor hit/caret/line-break/accessibility/cache contract; display list comment warns many box variants currently emit no items | Pseudo-version `v0.0.0-20260508...`, module 16 MB incl. golden data; full render pulls tdewolff/canvas/fpdf and more indirect deps; README says SVG byte parity ~99% text-mode, pixel parity not guaranteed | **Second choice / KaTeX parity fallback**; not production-ready enough yet |
| **RaTeX** (`erweixin/RaTeX`) | Rust core, C ABI / WASM / CLI/SVG/PDF | Repo metadata says "Other"/NOASSERTION; go-tex LICENSE asserts upstream MIT — verify directly before use | Native Rust display list, SVG/PDF/PNG/WASM; no Go SDK; needs CGO or a WASM runtime and per-platform packaging | Highest KaTeX alignment claim (99.5% syntax), mhchem, prooftree, stretchy delimiters; benchmark-oriented | Host must build hit/caret/diagnostics/accessibility layers itself (some editor support may exist in wrappers, not Go) | Active (1.6k stars), but cross-platform Go integration complexity and license ambiguity | **Future high-parity backend candidate**, not first integration |
| **okage/texmath** (`xo/okage/texmath`) | Pure Go, Go 1.27.3, `CGO_ENABLED=0` | MIT (okage); STIX Two Math OFL | OpenType MATH layout with bundled STIX Two Math; draws via okage pixmap/PDF; part of a larger 2D renderer | TeX math layout by TeX Appendix G; port of `go-tex/math` fork; no Typst/chemistry; fewer editor/media features documented | No MyGo adapter, no source hit/caret/diagnostics/accessibility/line-break/cache API documented | Larger general-purpose repo (SVG/Lottie/PDF/etc.); small direct dep list but broader surface than needed | **Lightweight fallback** for simple display formulas only |
| **MathJax SVG via goja** | JavaScript (reuse existing goja) | Apache-2.0 | SVG uses paths/use/text; our probe shows generated SVGs from a similar vector engine are MyGo-parseable, but MathJax itself needs a DOM/adaptor shim and large JS bundle | Very high TeX coverage (MathJax) | No native source-hit/caret/diagnostics; would need custom mapping | Adds large JS asset + DOM shim/runtime cost/startup to existing goja; brittle vs native UI | **Not preferred**; keep as fallback only |
| **KaTeX via goja/QuickJS** | JS | MIT | HTML + MathML DOM tree; requires CSS/HTML layout; MyGo has no HTML renderer | High web math coverage | N/A | Needs DOM/CSS implementation or conversion to vector; double renderer | **Rejected** for native UI |
| **go-latex/latex** | Pure Go | BSD-style (repo) | `drawtex` graphics interface; mover/ttf backends; no MyGo adapter | TeX math subset; GitHub repo archived, moved to Codeberg v0.3.0; go-tex README calls it not a complete typesetting system | No modern editor/caching/accessibility/source-hit stack | Archived GitHub history; lower momentum/features | **Not recommended** |
| **shibukawa/bdf `image/formula`** | Pure Go | MIT; STIX Two Math OFL | LaTeX/MathML → BDF vector paths (BDF is a browser-oriented document format) | Formula layout available, but tied to BDF document model | No MyGo adapter/editor integration/caching contract | Broad converter project, heavier conceptual surface | **Not recommended** for editor core |

### Why Untie wins for this repository

- **Best architectural fit:** display list + host frame boundary matches ADR 0018's Mermaid
  `Engine` pattern. We can wrap Untie in `internal/math` so `markdown`/`projection` never import
  UI or Untie types, and the shell draws native paths. If RaTeX/go-tex later becomes better, the
  `internal/math` contract (source in → box metrics/display commands/diagnostics/alt out) stays
  stable.
- **Native editor features already designed:** `Box.Hits`, `CaretStops`, diagnostics ranges,
  `Alt` accessibility descriptions, line boxes/overflow, and Presentation MathML are exactly the
  hooks needed for a source-first editor with click-to-enter, error overlays, copy and screen
  readers. go-tex/okage would require building these later.
- **Best extensibility/optimization surface:** canonical IR, parse/layout caches, font identity
  hashes, configurable limits, deterministic layout, streaming updates, paint resolvers, and
  explicit stability tiers. Host-supplied OpenType MATH fonts keep the font asset replaceable
  (STIX Two Math now; Latin Modern/New CM later).
- **Low incremental dependency risk:** pure Go and Go 1.27.3; `go-text/typesetting v0.3.5` is
  already an indirect dependency of paper via MyGo; `go-typeset/bidi` is small;
  `x/image` moves from v0.46.0 to v0.47.0 (needs a build/test check, expected minor bump).
  No CGO, no WebView, no WASM runtime, no system font discovery.
- **Verified MyGo interop evidence:** in a temporary probe with MyGo
  `v1.0.0-beta.12`, Untie's SVG output for `E=mc^2`, quadratic formula, sum, matrix and integral
  parsed via `ui.ParseSVG` with **`Unsupported() == []`**. Direct display-list drawing is still
  preferred, but this gives a safe SVG fallback path.

### Why not the others now

- **go-tex** has excellent KaTeX parser parity and a simple display list, but its own comment
  says the display-list emitter is a "starting port; many BoxContent variants currently emit no
  items"; it is a pseudo-version with no tagged release and lacks the editor/caching/line-break
  stack. Good to keep on the watchlist if KaTeX syntax corners become a hard requirement.
- **RaTeX** is the strongest native non-JS engine at KaTeX parity, but integration would add
  CGO/WASM build complexity and license verification, while Untie already covers the tested TeX
  surface in pure Go. A future `internal/math` backend swap is cheap if needed.
- **MathJax/KaTeX in JS** conflicts with native UI simplicity and DOM-free architecture; it
  would add a large JS/DOM shim to goja for no benefit over a pure-Go display list.
- **go-latex/okage/bdf** lack the combined editor + caching + accessibility + MyGo-ready design.

## Probe evidence

Environment: Linux x86_64, Go 1.27.3, MyGo `v1.0.0-beta.12`, Untie `v0.5.1`,
STIXTwoMath-Regular.otf (SIL OFL 1.1, 819 KB, SHA-256
`3a5f3f26f40d5698b3c62dd085d48d6663696a3f80825aab8b553d5097518e8c`). Run in temporary
modules outside the repo; source bytes untouched.

```text
# untie core probe (root + encode/svg)
load font:                 29.8 ms (first load)
E = mc^2:                   247 us, box 71.4 x 17.4 (A 16.6, D 0.2), SVG 2653 B
quadratic formula:          351 us, box 139.2 x 47.9 (A 34.9, D 13.0), SVG 4021 B
sum formula:                536 us, box 208.4 x 47.4, SVG 6733 B
2x2 matrix product:         194 us, box 83.7 x 47.7, SVG 4595 B
integral formula:           571 us, box 159.4 x 55.8, SVG 6751 B
mhchem \ce{...}:            466 us, box 319.2 x 17.6, SVG 5705 B
1000 steady renders (quadratic): 29.1 ms total (~29 us each)
standalone probe binary:    10 MB (includes Go runtime; paper already contains MyGo + go-text)
SVG parse with MyGo beta.12: all 5 formulas parsed, Unsupported() == []

# module/layout facts
untie module download:      6.1 MB (includes docs/testdata)
non-test Go files:          203; test files: 194
untie go.mod direct deps:   go-text/typesetting v0.3.5 (paper already has), go-typeset/bidi v0.3.1, x/image v0.47.0
untie contrib/mygo v0.5.1:  go.mod pins mygo v0.7.4 (not beta.12)
go-tex module download:     16 MB; go.mod pulls tdewolff/canvas, fpdf, regexp2 etc.; no release tag
```

Caveats: numbers are machine-specific single-run probes and not a benchmark commitment. The
standalone 10 MB binary overstates the marginal paper binary growth because paper already links
MyGo and `go-text/typesetting`; measure the integrated delta in the spike. Untie's
`contrib/mygo` v0.5.1 was downloaded and inspected; its source uses the v0.7.4 API
(`ui.Box(c)`, `ui.Text(c, ...)`, `ui.Color`), so it must be ported rather than added as-is.

## Proposed integration architecture (after approval)

### 1. Boundary and packages

```text
internal/math/               new backend-neutral engine boundary (like internal/mermaid)
  Engine interface:
    Describe() Capabilities
    Render(ctx, Request) (Result, error)
    Close() error
  Request:  Source string, Dialect, Mode (Inline/Display), Style size, MaxWidth,
            Limits, Theme-independent PaintPolicy hints
  Result:   Width, Height, Ascent, Descent, Italic, Overflow,
            DisplayList commands (paths/rules with semantic paints),
            Diagnostics (code, range, severity), Alt text/MathML (optional),
            CacheKey/FontID/RendererVersion
  Untie backend behind this boundary; no MyGo/style/parser import escapes.
internal/markdown/           add MathBlock + inline Math Node kinds around parser.MathBlock /
                             parser.Math (already enabled by MyGo parser Default ExtMath);
                             optional ExtDollarMath for $...$ requires a product decision.
projection/                  pure descriptors: MathBlock (source range, TeX, revealed) and
                             inline Math span (range, TeX, revealed) — no UI types.
internal/shell/math.go       async loader/cache/worker + MyGo painter adapter + editor blocks/
                             replacements + theme paint resolver; only shell imports MyGo.
```

Keep the boundary aligned with ADR 0018/0024: backend-neutral result, cache key includes
renderer name/version/layout revision/font identity + source hash + dialect + mode + size +
width/style keys; theme colors should be resolved at draw time via a paint resolver (Untie
semantic roles) so light/dark changes redraw from the same cached geometry unless explicit
colors demand a new key.

### 2. Source-first Markdown and projection

- Add `MathBlock` and `Math` node kinds to `internal/markdown` using MyGo's already-parsed
  nodes; preserve exact ranges (including delimiter bytes) and expose TeX with container
  prefixes stripped for quotes/lists, as Mermaid does.
- Display blocks get a `projection.MathBlock` descriptor with `Start/End`, `Tex`, `Revealed`
  (stacked live preview like Mermaid, or alternation; recommend stacked preview matching
  Mermaid/ADR 0024, with source hidden only while selection is outside). Inline math gets a
  descriptor and an editor replacement object; selection touching the formula reveals the exact
  source (same reveal semantics as inline HTML/Mermaid).
- Unclosed or invalid delimiters stay ordinary source; parse errors from Untie become a compact
  error card/diagnostic while keeping the source editable, never rewriting bytes.
- Table cells: defer inline math rendering until the editor inline geometry spike; keep source
  or plain text fallback initially.

### 3. Native MyGo drawing adapter

- Implement only the small adapter surface needed by paper, targeting MyGo `beta.12`:
  `ui.Box().Draw(func(p *ui.Painter, r ui.Rect) { ... })`, `ui.Path` MoveTo/LineTo/QuadTo/
  CubeTo/Close, `Painter.FillPath`, `Painter.Fill`, clip/transform, and
  `p.Theme()` paint resolution. Port/adapt the concepts from Untie's `contrib/mygo` draw.go
  rather than depending on its old MyGo version.
- Use `DisplayList` commands → `ui.Path`; rules → `Painter.Fill`; resolve semantic paints via
  `untie.Paint` roles to MyGo palette (`Text`, `TextMuted`, `Danger`), preserve explicit
  `#rrggbb` colors unless the host policy rejects them. Keep the SVG encoder as an optional
  debug/fallback path; if used, it already parses cleanly in beta.12.
- Expand/shrink behavior for display math: fit to editor content width like Mermaid (scale
  down, optional wrapping via Untie line breaking); fixed-height block measured from box;
  inline math requires an editor-geometry spike (MyGo editor replacements are row-height
  objects, but tall fractions/integrals need baseline-relative placement and hit testing; see
  risks).

### 4. Fonts and assets

- Embed **STIXTwoMath-Regular.otf** unmodified (819 KB, SIL OFL 1.1) with its license notice;
  use `untie.LoadMathFont` once on the worker and reuse the immutable `*untie.FontSet`.
  Keep the font asset replaceable (adapter takes bytes/path); document SHA-256 and OFL notice
  in `docs/decisions/` and `internal/math/` assets.
- Optional text/CJK fallback: Untie's `FontSetConfig.Fallbacks` can add a CJK text face if
  `\text{中文}` is required; do not embed a large CJK font by default; decide product scope
  (fallback host font discovery would break deterministic output, so either ship a subset or
  show missing-glyph diagnostics).

### 5. Async, caching and optimization plan

P0 correctness first, then optimization with benchmarks:
- **Single worker + coalescing** mirroring `diagramLoader`: render on a background goroutine;
  requests coalesce by source hash; stale results are rejected by current block hash/version;
  UI never waits; bounded queue/time/size limits; cancel on close.
- **Layered caches:** Untie's parsed-expression cache keyed by source+dialect+macros; app-level
  LRU of immutable `Result`/display boxes bounded by entries + bytes, keyed by source hash,
  dialect, mode, size, max width, font-set identity, layout revision and style/color policy.
  Pin entries used by the current frame like Mermaid so eviction cannot churn each Apply.
- **Theme decoupling:** resolve semantic paint at draw time so theme switch does not trigger
  re-layout; only explicit color/style changes invalidate cached boxes.
- **Cheap frames:** cache the display list/commands and path templates; no layout in
  `Content` closures; build `ui.Path` only when painting; avoid SVG serialization/parse in the
  hot path.
- **Warmup:** font load ~30 ms and first render ~0.2–0.6 ms from the probe; perform font load
  lazily on the worker (off UI thread) and optionally prewarm after mount. Steady ~29 µs per
  cached formula means per-frame cost is dominated by path rasterization, not parsing; profile
  after integration and target <1 ms for a page of formulas.
- **Limits and recovery:** configure Untie limits (source size, macros, nodes, output size,
  wall time); use its recovery diagnostics (visible error placeholders / danger color /
  selectable source) instead of panics; map diagnostic codes/ranges to project diagnostics.
- **Observability:** benchmark parse/layout/draw separately (cold/warm), cache hit ratio and
  bounded-cache eviction tests, include a 100-formula document and large formula corpus.
- **Future backend replacement:** if RaTeX or go-tex becomes preferable, swap only the
  `internal/math` backend; the request/result descriptor (paths/rules/diagnostics/hits/alt) is
  the compatibility contract, and the cache key records renderer version.

### 6. Phases and acceptance gates

1. **Spike / P0:** add `internal/math` with Untie v0.5.1 + STIX font; prove beta.12 adapter
   draws display math through MyGo `Painter` (no SVG round-trip required), with cold/warm
   timings and binary delta measurements; prove parser/projection descriptors for
   `$$...$$` and `\[...\]` blocks with exact source preservation.
2. **P1 display math:** `editor.Block` stacked preview + source reveal/edit, error card,
   theme paint resolver, async loader/cache + tests (source untouched, stale results, CJK in
   text/\ce, error recovery, screenshots, benchmark).
3. **P2 inline math:** run the MyGo editor inline-geometry spike first (baseline placement,
   row overflow, hit/caret mapping, copy); decide single-dollar `$...$` support
   (`ExtDollarMath`) and currency edge cases; add diagnostics/hover/copy/MathML hooks.
4. **P3 optimization/extensions:** line wrapping for long display formulas, table-cell inline
   math, font fallback policy, MathML/clipboard/accessibility localization, replace-backend
   test double, performance budgets.

## Risks and mitigations

- **Untie is pre-1.0 (v0.5.1):** pin the exact version and treat updates as reviewed changes;
  wrap it behind `internal/math` so a breaking upgrade or backend swap is contained; freeze
  layout corpus fixtures.
- **Adapter mismatch with MyGo beta.12:** confirmed `contrib/mygo` targets v0.7.4; do not add
  it as a dependency. Port the small draw/element layer; keep only MyGo beta.12 APIs and add
  a boundary test that `internal/math`/markdown/projection import no UI packages.
- **Inline math geometry in editor:** replacements are row-height objects; tall inline
  formulas may need baseline overflow handling or a different MyGo editor hook. Mitigate with
  a spike before promising inline support; initially display blocks are safe. If inline cannot
  be done cleanly, show inline math as styled source/reveal until MyGo exposes an inline object
  slot (or contribute a MyGo upstream feature).
- **Font coverage/CJK:** STIX Two Math covers math Latin/Greek/Cyrillic symbols but not CJK
  text; `\text{中文}` needs an OFL CJK fallback face or visible missing-glyph diagnostics.
  Keep font asset replaceable and document licenses (OFL 1.1; no reserved-name misuse).
- **Dependency drift:** `x/image` minor bump v0.46.0→v0.47.0 and new `go-typeset/bidi`;
  verify `go mod tidy`, full build/vet/test, and binary size delta in the spike; no CGO.
- **License audit:** Untie MIT OR Apache-2.0 and STIX OFL are compatible; keep third-party
  notices. RaTeX upstream repo license metadata says "Other" despite go-tex's MIT assertion;
  verify before ever using RaTeX directly.
- **Compatibility with KaTeX corners:** Untie is a KaTeX-shaped subset, not a complete LaTeX
  compiler; unsupported commands/macros must show diagnostics/source fallback, and fixtures
  should track the supported table. If 99.5%+ parity becomes a hard requirement, revisit
  go-tex (when its display list matures) or RaTeX via a backend swap.

## Sources

- Untie repository and docs: <https://github.com/caelyreth/untie> (v0.5.1; README,
  `docs/mygo.md`, `docs/fonts.md`, `docs/rendering.md`, `docs/stability.md`,
  `docs/tex-support.md`; retrieved 2026-12-19)
- Untie MyGo adapter: <https://github.com/caelyreth/untie/tree/main/contrib/mygo> (raw
  `contrib/mygo/README.md`, `go.mod`; inspected from module cache v0.5.1, pins
  `mygo v0.7.4`)
- go-tex: <https://github.com/luo-studio/go-tex> (README, `go.mod`, `LICENSE`;
  module version `v0.0.0-20260508062349-60635a3613c5`)
- RaTeX: <https://github.com/erweixin/RaTeX> (README; repository metadata via GitHub API)
- okage/texmath: <https://github.com/xo/okage> and
  <https://pkg.go.dev/github.com/xo/okage/texmath> (README, `go.mod`)
- go-latex/latex (archived): <https://github.com/go-latex/latex> (README redirects to
  <https://codeberg.org/go-latex/latex>)
- bdf/formula: <https://github.com/shibukawa/bdf> (README; STIX Two Math license note)
- STIX Two Math font: <https://github.com/stipub/stixfonts> (tag `v2.13b171`,
  `fonts/static_otf/STIXTwoMath-Regular.otf`, SIL OFL 1.1)
- MyGo pinned source: `github.com/egoist/mygo v1.0.0-beta.12` (SVG parser, `ui` Painter/Path,
  `ui/markdown/parser` ExtMath; local module cache)
