# Mermaid Rendering Research

- Evaluated at: 2026-12-14 (Asia/Shanghai)
- Question: how should this source-first native editor render fenced `mermaid` blocks, and which
  open-source renderer fits the existing MyGo block model?
- Status: research complete; architecture proposed, no production code changed.

## 1. Summary

The pinned MyGo (`v1.0.0-beta.12`) can draw a useful subset of SVG natively: paths, basic shapes,
groups, transforms, gradients, markers, CSS custom properties, `var()`, and SVG text. It cannot draw
`<foreignObject>`, filters, or CSS attribute selectors (`[data-look="neo"]`). That last point rules
out using Mermaid.js' default browser SVG directly.

Two in-process, browserless candidates were tested:

| Candidate | What it is | Result in this app |
|---|---|---|
| **Pele 1.13.0** (JavaScript, MIT) via **goja** | a dependency-free Mermaid 12.1 renderer that returns plain SVG | **works**: 13/13 sampled diagram families rendered correctly through `ui.ParseSVG`, including CJK and dark colors; 273 ms one-time engine load, 1–3 ms per render |
| **merman 0.12.3** (Rust) via `mermaid.go`'s `mermanwasm` (WASM) | a parity-focused Mermaid reimplementation | promising but not ready: 27 MB module, ~5.4 s startup, 0.4–2.3 s per raster render; flowcharts and sequence diagrams worked, but class/state/ER output was visibly incomplete in the tested version |

**Recommendation:** render fenced `mermaid` blocks through a new, UI-free `internal/mermaid` adapter
that embeds a pinned Pele bundle and runs it in goja, returns SVG, and lets the existing MyGo SVG
renderer display it. The preview is a derived block; Markdown source remains the only authoritative
document. Keep the renderer behind an interface so a native Go/Rust replacement can arrive later.

This adds a JavaScript interpreter to the binary. It is not a WebView, not a DOM, not a second
document model, and not part of the editor implementation. Pele is a pure SVG producer running in a
sandbox that exposes no host APIs. The trade-off is real: about 17 MB more binary and one generated
JavaScript asset. Section 8 records the alternative if that is unacceptable.

## 2. Constraints from the repository

- `AGENTS.md`: Markdown source is the single source of truth; native UI only; do not use a WebView,
  HTML or JavaScript as the *primary editor implementation*; avoid unnecessary dependencies.
- `docs/ARCHITECTURE.md`: `markdown` and `projection` must stay UI-free; the shell is the only package
  allowed to import `ui`, `style` and `editor.View`; every visible construct is derived state.
- Existing block model (`internal/markdown/code.go`, `internal/projection/projection.go`,
  `internal/shell/shell.go`): a fenced code block already has exact fence and inner ranges; the editor
  can hide a whole line range and place an `editor.Block` of a chosen height in its place.
- ADR 0017 deferred Mermaid because the pinned MyGo has no diagram renderer. This note changes the
  facts, not the invariants.

## 3. What MyGo can actually draw

Evidence from the pinned module:

- `ui.ParseSVG` / `ui.MustParseSVG` and `ui.SVG` are public (`ui/image.go`).
- The SVG implementation parses paths, rects, circles, ellipses, lines, polygons, groups, nested SVG,
  `use`/`symbol`, transforms, fills/strokes (joins, caps, dashes), gradients, opacity, clip paths,
  masks, markers, text with `tspan`/`text-anchor`/`dominant-baseline`, CSS stylesheets, custom
  properties, and `prefers-color-scheme` (`internal/svg/svg.go`).
- It explicitly does **not** draw `image`, `foreignObject`, `textPath`, filters, `mix-blend-mode`,
  `vector-effect`, or CSS attribute selectors (`internal/svg/dom.go`, `internal/svg/css.go`).
- `SVG.Unsupported()` reports what a document had that was left out. This is the cheapest
  compatibility gate we have.

This is enough for a diagram renderer that emits simple SVG text and shapes, and not enough for
Mermaid.js' default HTML-label SVGs. Any option that ships Mermaid.js' parity SVG must either
post-process labels out of `foreignObject` or rasterize elsewhere.

## 4. Candidate matrix

| Option | Mermaid coverage / fidelity | Runtime | Dependency cost | Latency | Native display | Verdict |
|---|---|---|---|---|---|---|
| Source-only (status quo) | none | — | 0 | 0 | — | no preview |
| **Pele in goja** | Pele claims every type in Mermaid 12.1.0; 13 families verified here | pure Go JS engine + JS bundle | ~17 MB binary + 713 KB asset | 273 ms load once, 1–3 ms/render | SVG through MyGo | **recommended** |
| Mermaid.js in a WebView | reference | browser engine | WebView, violates the native-UI rule | fast | HTML | reject |
| `@mermaid-js/mermaid-cli` (`mmdc`) | reference | Node + Chromium (~170 MB) + Puppeteer | external runtime; sandbox/security surface | ~1 s+ per cold render | PNG via bitmap | optional external fallback only |
| merman WASM (`mermaid.go` `mermanwasm`) | 35 families claimed | pure Go WASM runtime | 27 MB module | 5.4 s load, 0.4–2.3 s/render | SVG or PNG | not ready now |
| D2 | different syntax | Go | native | fast | SVG | wrong language; not Mermaid |
| Pure Go Mermaid subset (reported: flow/sequence only) | small subset | Go | none | fast | either | large effort; future option |

`beautiful-mermaid` (JavaScript, six diagram families) was also considered. It has a smaller
language surface than Pele, so it is not the first choice; it remains a fallback if Pele's full
package proves too large.

### 4.1 Pele

- Version inspected: 1.13.0, MIT, no runtime dependencies, 713 KB minified IIFE bundle.
- API used: `Pele.render(source, options) -> {svg, width, height, type}`. Synchronous; no DOM.
- README claims all diagram types in Mermaid 12.1.0; tested here: flowchart, sequence, class, state,
  ER, pie, gantt, mindmap, journey, gitGraph, timeline, quadrant, and CJK flowchart.
- Output is deliberately simple SVG: `rect`, `path`, `text`, markers, CSS variables such as
  `--pele-bg`, `--pele-fg`, `--pele-surface`, `--pele-border`. It contains no `foreignObject`; MyGo
  reported **zero** unsupported items for every tested diagram.
- The same SVG was drawn through the real `ui.Image` element path in `ui.Tester`, not only through
  `SVG.Image`; the frame matched the expected flowchart.
- Theme is controlled by CSS variables on the root, so light/dark can be injected without
  re-rendering the diagram; a dark override was verified.
- CJK works in the tested sample. Pele's default text measurer handled the labels, and MyGo drew the
  glyphs with the system font.
- A Pele failure arrives in goja as a `PeleError` with `code` (`syntax` or `unsupported-diagram`),
  `line`, `column` and `snippet`, so the error card can name the exact source line instead of a
  generic “render failed”.
- Security posture: Pele escapes label text, filters links/styles, and has source/output/edge limits.
  In goja there is no DOM, filesystem, network, timer or `require`, so a malicious diagram cannot
  reach host resources. We still cap source bytes, output bytes, edges and wall time.

### 4.2 goja

- Pure Go ECMAScript engine, MIT, no cgo. The precompiled minified Pele bundle (730 KB) costs about
  247 ms on first engine construction and executes `render` in 1.8–2.4 ms steady-state on the test
  machine. The bundle is compiled once per process; a post-timeout reload evaluates it in ~5 ms.
- Linking goja + the bundle adds about 15.2 MB to the app (the app + blank import measured 35.62 MB
  against a 20.47 MB base). This is the main cost.
- `goja.Runtime` is not goroutine-safe. Use one worker goroutine that owns the runtime and serializes
  renders. Rendering 1–3 ms means a queue is irrelevant in practice, but serialization is required.
- A pathological diagram can still run long inside Pele. Use `Runtime.Interrupt` from a watchdog and
  discard/recreate the runtime after a timeout. Pele's own `limit`/`maxEdges`/`outputLimit` options
  are the first line of defence.

### 4.3 merman

Tested through `github.com/dreampuf/mermaid.go v0.7.3`'s `mermanwasm` engine, module `merman 0.12.3`,
with `theme: neutral`, `look: classic`, and the `resvg-safe` SVG pipeline:

- Startup: ~5.4 s (compile 27 MB WASM).
- SVG render: 11–89 ms for simple diagrams; PNG render: 0.4–2.3 s.
- Flowchart and sequence: correct after the `resvg-safe` pipeline (labels become SVG text).
- Class: compartment text overlapped and was clipped.
- State: transition edges were missing.
- ER: entity labels were clipped at the left edge.
- CJK: rejected unless a CJK font is supplied to the engine; supplying one fixed the sample.
- The default parity SVG relies on `foreignObject` and attribute selectors MyGo does not implement;
  the `resvg-safe` pipeline removes `foreignObject`, but MyGo still reports many unsupported
  selectors. Rasterizing inside merman does not fix the class/state/ER defects observed above.

This may be a version-specific or sample-specific result; it is enough to say merman is not the safe
default today. It remains a candidate for a future native backend, especially if its SVG output
becomes MyGo-compatible or its class/state/ER output is fixed.

### 4.4 Mermaid.js / mermaid-cli

Mermaid.js is the reference, but its normal output uses HTML labels in `foreignObject` and CSS
attribute selectors. MyGo cannot draw those. A browser rasterization path would work, but it means
shipping or requiring Chromium, a much larger dependency and a different security model than the rest
of the editor. Keep it as an optional “external renderer” only if users need exact Mermaid.js output;
do not make it the default.

## 5. Proposed architecture

### 5.1 Packages and boundaries

```text
markdown
  CodeBlock already records Lang, Start/End, InnerStart/InnerEnd.
  (No parser change required; projection detects Lang == "mermaid".)

projection
  + Diagram{Line, First, Last, Start, End, CodeStart, CodeEnd, Lang}
  Result.Diagrams []Diagram
  A Mermaid block outside the caret/selection hides its whole line range
  and emits a Diagram; a caret inside reveals the whole block, fences included.

mermaid                      (new; imports no ui/style/editor)
  Render(source, theme, font) (svg string, width, height, type, error)
  Embeds a pinned pele.min.iife.js; owns one goja runtime and one worker.

shell
  diagramLoader: async, cache, debounce, coalesce, stale-result guard
  diagramBlock: ui.Image(parsed *ui.SVG), placeholder, error card
  Reuses the image loader's shape (internal/shell/images.go) but keys by
  source hash + theme + font, not by file path.
```

`mermaid` must not import `ui`; it returns SVG bytes and dimensions. The shell parses with
`ui.ParseSVG` and caches the resulting `*ui.SVG`. Caching the `*ui.SVG` pointer matters: MyGo's
picture cache is keyed by the parsed document, so rebuilding a new `*ui.SVG` on every frame would
re-rasterize the diagram every frame.

### 5.2 Source ranges and reveal

The Markdown parser already gives the fenced block's exact byte ranges (`internal/markdown/code.go`).
For a `Lang` of `mermaid` (trimmed, case-insensitive):

- Hidden state: hide from the opening fence's line start through the closing fence's line ending
  (the same whole-line range rule as a table, not just the fences), and emit one block.
- Revealed state: any selection touching any line of the block (fences included) shows the entire
  block exactly as written, including the info string.
- Never rewrite the info string, the fences, the code, or line endings.
- An unclosed fence while typing is still a code block; it must reveal as source and must not crash
  the renderer.

### 5.3 Interaction design

The interaction goal is to keep the diagram visible while editing without inventing a second editor
or a modal document.

**Recommended: stacked live preview.**

- The diagram is an `editor.Block` always placed *above* the opening fence (`Above: true` at the
  block's first line).
- When the caret is outside the block, the source lines are hidden and the diagram stands where the
  block was. The document reads like a rendered diagram.
- When the caret enters the block, the fences and source appear **below the diagram**, so the user
  edits the real source while the preview stays visible above it.
- Pele renders in 1–3 ms, so the preview can update after a 100–150 ms typing pause. Keep the
  previous height until the new render is ready to avoid layout thrash; update the block in place.
- Clicking a diagram while resting places the caret at the block's opening fence and reveals the
  source. Make the block interactive with a click handler, or rely on the existing block click-through
  and set the selection explicitly; the former is more reliable and gives a pointer/hover affordance.
- A small “Edit source” hint on hover is optional. The block's accessible label should be
  `Mermaid <type> diagram`, with `accTitle`/`accDescr` used when present.
- Show source, never a blank card, when the source is invalid or the renderer cannot render it.
  An inline error card with the first error line is enough; clicking it edits the source.
- Keep the source order: diagram above, fence/code below. Do not move the preview to the bottom when
  editing, because that makes the caret jump over it and the scroll anchor unstable.

**Fallback if the block-above-visible-lines spike fails:** use alternation, exactly like a block
image: hide the source and show the diagram when outside; reveal the source and hide the diagram when
inside. This is simpler and already proven by the image/table blocks, but loses live feedback.

**Not in v1:** full-screen diagram editor, zoom/pan, clickable diagram nodes, exporting diagrams to
image files, or a side-by-side pane. Those are real features, but they are different from “render the
fenced source in place” and should not delay the source-first preview.

### 5.4 Rendering pipeline and cache

```text
edit/selection
    -> projection.Build (pure; Diagram descriptors)
    -> shell.diagramLoader.request(hash(source), theme, font)
         worker (goja + Pele) -> SVG + size
         coalesced Context.Post -> refresh
    -> shell.Apply reads latest buffer/selections; uses only results whose
       source hash still matches the current block
    -> ui.ParseSVG once per hash -> cached *ui.SVG
    -> ui.Image(*ui.SVG) in the block, height from scaled size
```

- Cache key: SHA-256 of the inner Mermaid source + theme id + font family + renderer version.
- Cache value: state (loading/ready/failed), SVG bytes, parsed `*ui.SVG`, width, height, type,
  error text.
- Debounce: 100–150 ms while typing; immediate on document open and on caret exit.
- Coalesce: at most one posted refresh at a time; render only the latest request per block.
- Stale guard: a result is applied only if the current block's source hash equals the result's hash.
  A moved/deleted block cannot resurrect old content.
- Height: scale to the text column's max width (start with the existing 640 DIP `imageMaxWidth`
  rule), preserve aspect, add 8 DIP vertical padding. Before the first render, use 96 DIP; after a
  failure, use an error-card height of ~64 DIP.
- Theme: override the Pele root CSS variables (`--pele-bg`, `--pele-fg`, `--pele-muted`,
  `--pele-line`, `--pele-surface`, `--pele-surface-alt`, `--pele-border`, `--pele-accent`,
  `--pele-font`) from the app palette. Keep two parsed SVGs (light/dark) or reparse on theme change;
  do not re-render the diagram for a color change.
- Worker shutdown: stop on window cleanup and wait for the in-flight render, as the image loader
  does. Do not leak the goja runtime.

### 5.5 Failure and security rules

- Pele errors: show a compact error card; keep the source reachable in one click. Do not keep a stale
  “successful” diagram without marking it stale.
- Unknown/too-large source: source stays visible; no rendering.
- Limits: cap source (e.g. 100 KB), edges (Pele `maxEdges`), output SVG bytes, diagram pixels
  (e.g. 16 MP after scaling), and wall time (e.g. 2 s). On timeout, interrupt goja, discard the
  runtime, and show the error card.
- No network, no filesystem, no host callbacks inside goja. Do not enable Pele links or images in
  v1; there is no native link activation path for SVG nodes yet.
- Never write the rendered SVG or a PNG back into the Markdown source.

## 6. Interaction acceptance criteria

1. A Mermaid block's source bytes are identical before and after preview, editing, save and reload;
   all line endings and the info string survive.
2. Caret outside: the block shows the diagram, not the fences. Caret inside: the source is visible
   and editable; the preview remains visible in stacked mode.
3. Clicking the diagram while resting reaches the source in one click, with the caret at the opening
   fence; keyboard Up/Down into the block does the same.
4. Typing in the block never blocks on rendering; the last preview stays until a new one is ready,
   and no frame shows a stale diagram as current.
5. Invalid syntax produces an error card and a one-click path to the source; the app never loses
   edits, never invents syntax, and never shows a blank block.
6. Light/dark theme switch keeps diagrams legible; CJK, emoji and mixed-direction labels are not
   clipped in the tested fixtures.
7. Copy: source copy is byte-exact; rendered copy keeps the fenced Mermaid source (decide and test
   this explicitly, because a diagram has no text rendering to copy).
8. Accessibility: the block has a name; the source remains ordinary editable text; no focus trap.
9. `go build ./...`, `go vet ./...`, `go test ./...`, `gofmt -l .` clean; `internal/boundary` still
   passes; no `ui`/`style` import in `markdown`, `projection` or `mermaid`.

## 7. Test plan

- **Renderer unit tests (`internal/mermaid`)**:
  - golden renders for the 13 sampled families: non-empty SVG, expected width/height, no
    `foreignObject`, no `<script>`, no external `href`;
  - CJK, emoji/ZWJ, long labels, empty block, unclosed fence, malformed syntax;
  - `limit`/`maxEdges`/`outputLimit` behavior, timeout/interrupt, runtime re-use and shutdown;
  - deterministic output for the same source/theme/font (Pele may include generated IDs; normalize
    them in the test or assert structure, not bytes).
- **MyGo compatibility tests**: for every golden SVG, `ui.ParseSVG` succeeds and
  `Unsupported()` is empty; a `ui.Tester` frame is non-blank and labels are present in the expected
  regions.
- **Projection tests**: Mermaid detection (case/whitespace), whole-line hide range, fence reveal,
  CRLF/CR/EOF, nested quote/list, overlap with table/rule/quote markers, non-Mermaid code untouched.
- **Shell tests**: block-above-source layout; click-to-source; selection/caret mapping; live preview
  debounce and coalescing; stale result rejection after move/delete; theme switch; error card;
  copy; accessibility label; screenshot in light/dark.
- **Performance tests**: engine load once, first render, steady render, 50 diagrams in one document,
  memory after cache eviction, typing latency with preview enabled; assert budgets, not wall-clock
  equality.
- **Manual matrix**: CJK IME while typing inside a diagram, high-DPI rendering, narrow window,
  huge diagram, missing renderer failure injection.

## 8. Consequences and risks

**Accepted costs**

- About 17 MB larger binary (goja) plus a 713 KB generated asset.
- A JavaScript interpreter inside a Go native app. It is sandboxed, not a UI runtime, and is
  isolated behind `internal/mermaid`.
- Pele is a reimplementation of Mermaid, not Mermaid.js. Layout and visual details may differ from
  other tools; the source is still standard Mermaid text.
- Pele/goja must be pinned, vendored with their licenses, and upgraded deliberately; golden tests are
  the compatibility contract.

**Why this is still the recommended trade-off**

- It is the only tested option that gives good Mermaid coverage, correct CJK, native vector display,
  dark theming, and millisecond renders without a browser, a 27 MB WASM module, or an external
  runtime.
- It preserves every source-first invariant: the renderer only reads source and returns a disposable
  image.

**If the JavaScript interpreter is unacceptable**

Do not fall back to a WebView. Either (a) wait for merman's output to become MyGo-compatible and its
family defects to be fixed, or (b) invest in a native Go renderer for a deliberately small subset
(flowchart and sequence first), accepting a long implementation and a much smaller language surface.
Keep the same `internal/mermaid` interface and block interaction so the backend can be replaced.

## 9. Exit strategy: replacing goja later

The switching cost depends entirely on where the boundary is drawn. If the shell calls goja or Pele
directly, replacing it is an application-wide change. With the boundary proposed here, it is mostly
one package plus its fixtures.

### 9.1 Stable contract

`internal/mermaid` should expose only types the shell can understand without knowing the backend:

```go
package mermaid

type Format uint8

const (
	SVG Format = iota
	PNG
)

type Theme struct {
	Dark                   bool
	Background, Foreground string
	Muted, Line            string
	Surface, SurfaceAlt    string
	Border, Accent         string
	FontFamily             string
}

type Request struct {
	Source     string
	Theme      Theme
	FontFamily string
	MaxWidth   int
	Limits     Limits
}

type Result struct {
	Format       Format
	Data         []byte // SVG text or PNG bytes
	Width, Height float32
	Kind         string // "flowchart", "sequence", …; for the block label
}

type RenderError struct {
	Code          string // "syntax", "unsupported", "timeout", "too-large"
	Line, Column  int
	Message       string
}

type Engine interface {
	Describe() Capabilities // name, version, formats, supported kinds
	Render(ctx context.Context, req Request) (Result, error)
	Close() error
}
```

Only `Result`, `RenderError` and `Capabilities` cross the package boundary. The shell never sees a
Pele error, a goja value, a CSS variable name, or a DOM node.

`Format` costs almost nothing to add now and makes a future PNG-only backend (an external
`mermaid-cli`, a rasterizing native engine) fit the same contract. If v1 implements only SVG, the
shell rejects any other format with a clear error rather than silently drawing nothing.

### 9.2 What changes and what does not

Unchanged when the backend changes:

- `projection.Diagram` and the whole-block hide/reveal rules;
- the block interaction, height fitting, debounce, cache, stale-result guard and theme plumbing;
- copy, accessibility, error-card and source-fallback behavior;
- the shell's tests, if they use a fake `mermaid.Engine` rather than the real Pele engine.

Changed:

- the `internal/mermaid` implementation and its golden fixtures;
- the renderer name/version in the cache key (it must be there, so a switch cannot reuse stale
  renders);
- licenses/notices and the vendored bundle.

Removed when goja/Pele goes away:

- the goja import and its `go.mod`/`go.sum` entries;
- the ~713 KB Pele asset and the ~17 MB binary cost;
- the JavaScript runtime entirely.

### 9.3 Migration checklist

1. Implement the `Engine` adapter; map theme, limits and errors to the shared types.
2. Run the backend-independent contract tests: SVG/PNG bytes are valid, dimensions match, no
   `<script>`, no external resources, no `foreignObject` for the SVG path, timeouts work.
3. Run the shell suite against a fake engine; it should require no changes.
4. Compare the visual corpus (all supported families, CJK, dark theme); accept or document layout
   differences.
5. Flip the constructor in `internal/mermaid`; run `ui.ParseSVG`/`Unsupported()` and the full app
   suite.
6. Delete the old adapter and asset, run `go mod tidy`, update notices and ADR 0018.

### 9.4 Effort estimate

- **Another engine producing the same simple SVG** (a fixed merman, a Go/Rust renderer): about
  **0.5–2 days**, mostly fixtures and visual comparison. Shell, projection and interaction do not
  change.
- **A raster or external-process engine** (`mmdc`, a browser, a native PNG renderer): about **1–3
  days**, assuming `Format`/PNG and lifecycle hooks are in the contract from day one; add 1–2 days
  if they are retrofitted.
- **A different JS engine** (Sobek, QuickJS) while keeping Pele: about **0.5–1 day**; only the
  runtime adapter changes.
- **An interactive/native engine with node hit-testing**: **weeks**, because `Result` would need
  optional node geometry/source mapping and the shell would need hit-testing. The current design
  intentionally does not promise that.
- **A CGO backend** (Graphviz, a native library): the Go adapter is still small, but cross-platform
  builds, CI and packaging need extra work.

### 9.5 Choices that would make switching expensive

- Letting `shell` or `projection` import `goja` or Pele types.
- Parsing Pele error strings in the shell instead of mapping them to `RenderError`.
- Rewriting Pele CSS variables outside the adapter.
- Asserting Pele-specific SVG IDs, dimensions or pixel positions in shell tests.
- Omitting the renderer version from the cache key.
- Deriving block layout from Pele's font metrics rather than from the returned dimensions.
- Promising clickable diagram nodes built on Pele's SVG structure.

The real lock-in is not goja. It is the **result contract** and the **interaction assumptions**.
Keep the result at the lowest common denominator (SVG text/shapes plus dimensions) and keep
interaction at the block level; then the renderer is replaceable.

## 10. Open questions

1. Is the ~17 MB goja cost acceptable for the product, or should this be an optional build tag
   (`-tags mermaid`) with a source-only default?
2. Does the stacked “preview above, source below” layout behave well in MyGo when the block is above a
   visible line range (scroll anchoring, caret entry, height changes)? Spike this before committing
   to it; alternation is the fallback.
3. Should rendered copy keep the fenced source or only the inner code? (The existing code-block rule
   drops fences; a diagram has no textual rendering.)
4. Which Pele version is the compatibility baseline? Pin 1.13.0 and record its Mermaid 12.1.0 target.
5. Do we need a setting to disable live preview per document, or is the always-visible stacked
   preview acceptable?

## 11. Proposed decision (for ADR 0018, not yet accepted)

> Mermaid preview is derived, asynchronous and optional. A fenced ` ```mermaid ` block is parsed as
> ordinary code; when the caret is outside it, the projection hides its whole source range and the
> shell draws a preview returned by `internal/mermaid`. The renderer is Pele 1.13.0 running in goja,
> pinned and vendored, returning SVG that MyGo parses and draws natively. The renderer never mutates
> source, never becomes authoritative, and is isolated behind an interface so it can be replaced by
> a native renderer. Rendering is off the UI thread, bounded and cached by source hash; failures fall
> back to an editable source block, never to blank content.

## 12. Evidence (commands run)

- `go build ./...`, `go vet ./...`, `go test ./...` and `gofmt -l .` are clean in the working tree
  after this note was added; the note is documentation only and changes no Go code.
- MyGo SVG subset inspected in
  `/home/nikki/go/pkg/mod/github.com/egoist/mygo@v1.0.0-beta.12/internal/svg/`.
- Pele 1.13.0 installed from npm; bundled with
  `npx esbuild@0.25.0 node_modules/pele/dist/pele.js --bundle --minify --format=iife --global-name=Pele --platform=neutral --main-fields=module,main --outfile=pele.min.iife.js`.
- Pele/goja spike: 13 diagram sources rendered; `ui.ParseSVG(svg).Unsupported()` empty for every
  output; `SVG.Image` produced the expected light and dark PNGs.
- merman spike: `mermaid.go v0.7.3` / `mermanwasm 0.12.3`; startup 5.41 s; flow SVG 33.9 KB,
  sequence 22.5 KB, class 21.8 KB under the default pipeline; class/state/ER defects reproduced in
  both the SVG and PNG paths.
