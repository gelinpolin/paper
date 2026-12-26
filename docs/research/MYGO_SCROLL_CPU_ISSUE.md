# Upstream MyGo issue draft — Linux scroll CPU on first reveal

Status: draft, not filed. Prepared 2026-12-26 against `github.com/egoist/mygo v1.0.0-beta.16` (`0ead0c07`); `internal/text/pango_linux.go` is unchanged on `origin/main` as of `562c9873`. This file is intended to be pasted into a MyGo issue (and the patch notes shared with a PR); it was not posted automatically.

---

## Suggested issue title

Linux: first scroll through a rich document spends ~0.4 s CPU in Pango glyph rasterization, fontconfig and SVG text layout

## Issue body

### Summary

When scrolling through previously unseen content in a long native `ui/editor` document on Linux, the first full pass costs about 0.4 s CPU for a 88 KB / 865-line fixture at 1.5 device scale and 18 DIP editor text. A second pass over the same document costs about 0.07 s (about 6× less). During a quick scrollbar drag this appears as ~40% CPU in the process.

The profile is entirely inside MyGo's text/SVG paint path, not in the downstream app's callbacks:

| first pass, 240 full-document scroll frames | samples | share |
|---|---:|---:|
| `runtime.cgocall` (flat) | 230 ms | 47.9% |
| `internal/text.(*System).glyphMiss/rasterize` (cumulative) | 180 ms | 37.5% |
| `internal/text.(*pangoEngine).draw` (cumulative) | 170 ms | 35.4% |
| `ui.(*Painter).glyphs` (cumulative) | 190 ms | 39.6% |
| `internal/svg.(*Doc).Draw` (cumulative) | 90 ms | 18.8% |
| `internal/svg.(*renderer).text` (cumulative) | 60 ms | 12.5% |
| `internal/svg.(*textNode).layout` (cumulative) | 50 ms | 10.4% |
| `libfontconfig.so.1.17.0` (flat) | 70 ms | 14.6% |
| `internal/text.(*System).Shape` (cumulative) | 70 ms | 14.6% |
| `runtime.tryDeferToSpanScan` (flat, GC) | 40 ms | 8.3% |

Profile duration 401 ms, total samples 480 ms across threads (119.7% CPU). `go test` headless `ui.Tester` run; no GPU/driver threads are involved.

### Environment

- MyGo: `v1.0.0-beta.16` (`0ead0c07`); checked `origin/main` at `562c9873`, `internal/text/pango_linux.go` unchanged.
- OS: Fedora 45, kernel 7.3.4-300.fc45.x86_64, AMD Ryzen 5 5600.
- GTK 4.24.1, Pango 1.58.2, Cairo 1.18.6, fontconfig 2.18.3, FreeType 2.6.20, HarfBuzz 15.0.0.
- Window: 852×933 DIP, device scale 1.5 (GTK4 automatic font rendering: grayscale, slight hinting, unhinted metrics → `positions()` returns 4).
- Editor state: font size 18 DIP, soft wrap, line numbers off, one document tab with a 359 DIP sidebar.
- Document: Paper's `all-features.md` fixture (88,128 bytes, 865 lines; 12 Mermaid fenced blocks, 12 image references, 2 math blocks, tables, code fences, HTML/CSS, CJK/emoji/combining marks).
- Reproduction app: Paper (`github.com/gelinpolin/paper`) at `d8bc5ce` plus local memory-cache changes; probe is a headless `internal/shell` test using `shell.New(document.Open("all-features.md"))`, `ui.NewTesterWith(app.Mount, 852, 933, opts)`, `tr.SetScale(1.5)`, waiting for images/diagrams/math, then 240 frames of `state.SetScrollY(maxY * i / 239); tr.Frame()`.

Reference probe shape (downstream-specific types, easy to adapt to a standalone `ui/editor` test):

```go
a := shell.New(doc)
a.SetPreferences(shell.Preferences{
    FontSize: 18, SidebarVisible: true, SidebarTab: shell.SidebarTabFiles,
    SidebarWidth: 359, Zoom: 1, Theme: shell.ThemeSystem, Language: "zh-Hans",
})
tr := ui.NewTesterWith(a.Mount, 852, 933, ui.TesterOptions{})
defer tr.Close()
tr.SetScale(1.5)
a.Apply(); tr.Frame()
a.WaitImages(); a.WaitDiagrams(); a.WaitMath()
for i := 0; i < 5; i++ { tr.Frame() }
a.State().SetScrollY(1e9); maxY := a.State().ScrollY()
a.State().SetScrollY(0); tr.Frame()
for i := 0; i < 240; i++ {
    a.State().SetScrollY(maxY * float64(i) / 239)
    tr.Frame()
}
```

### Measurements

- First full pass: 240 frames, wall 401 ms, **1.85 ms CPU/frame**, total CPU 0.436–0.480 s (sampling runs vary slightly).
- Second pass with warm glyph/picture caches: 0.295 ms wall/frame, **0.298 ms CPU/frame**, total 0.072 s.
- Steady scroll inside an already-visited region: ~0.07 ms/frame.
- A plain MyGo-only document with 111 KB of single-style text (600 repeated CJK/ASCII paragraphs, same window/scale) costs only **0.30 ms/frame** on its first pass, i.e. close to cached. So raw text size alone does not reproduce it; the cost tracks the number of distinct fonts/faces/sizes plus SVG pictures first exposed while scrolling.

### What the profile indicates

1. **`pangoEngine.draw` / glyph miss rasterization (~35% cumulative, 170 ms)**. Every new glyph miss under `System.AppendGlyphs` locks `System.mu`, calls `System.glyphMiss → rasterize → pangoEngine.draw`, which calls `cairo_scaled_font_glyph_extents`, creates a cairo image surface/context, `cairo_show_glyphs`, flushes, reads pixels and copies them into Go memory. Many misses occur for the first time as new fonts/styles scroll into view.
2. **SVG first picture build (~19% cumulative, 90 ms)**. The 12 Mermaid-SVG blocks are lazily built as pictures the first time they enter the viewport: `ui.(*imageState).made` → `engine.picture` → `svg.Doc.Draw` (`internal/svg/text.go:217 textNode.layout` and `:299 renderer.text` account for ~50–60 ms). The second pass is fast because the picture cache is warm.
3. **fontconfig / shaping cold work (~15% fontconfig flat, 70 ms; Shape 70 ms)**. Fontconfig lookup/font loading happens while new scripts/faces first appear during the pass.
4. **GC scanning during scroll (~8%, 40 ms)** (`runtime.tryDeferToSpanScan`), indicating allocation pressure in the paint/layout path.
5. Four fractional glyph positions (`pangoEngine.positions() = 4, round=true`, changed by `c890dc70`/#4145) are real but **not the main factor** (see experiments).

### Experiments already tried (negative/partial results)

- **Force one glyph position** (`positions() { return 1, true }` in a local MyGo copy): total first-pass CPU 0.436 s → 0.404 s (**−7%**). Keeping 4 subpixel positions is not worth changing alone for CPU.
- **Hinted-metrics override** via existing Tester-only option `TesterOptions.FontRendering{Antialias:"gray", Hinting:"slight", HintMetrics:true}`: first pass **~16% lower wall/CPU** (1.73 → 1.41 ms wall/frame, 1.83 → 1.53 ms CPU/frame in the real-like probe). Useful as an opt-in mitigation, but not a complete fix.
- **Reuse a scratch cairo image surface/context** in `pangoEngine.draw` (clear the glyph rectangle with `cairo_set_operator(CLEAR)+fill` instead of creating/destroying a surface/context per glyph): 0.436 s → 0.443 s (**no improvement**). Surface/context creation is not the bottleneck; the raster/font work is.
- Replacing the downstream `OnPointerMove` callback with a no-op did not change drag CPU.

### Questions / requests for upstream

1. Is a public, non-Tester **font rendering override** for real windows acceptable (e.g., allow opting into hinted metrics)? It is the smallest safe knob we found (~16% in this probe), while keeping GTK4 automatic as default.
2. Could SVG picture creation/text layout be prepared off the paint path, or cached inside `svg.Doc` so first exposure does not pay `Doc.Draw` + `textNode.layout` on the UI thread? (`internal/svg` + `ui.Image(svg)` picture cache.)
3. Are there planned improvements for cold glyph rasterization / fontconfig lookups / paint-path allocations? We can provide the full pprof profile or rerun targeted measurements on request.

---

## Patch suggestions (for discussion / PR)

### A. App-level font-rendering override (small, backward compatible)

`ui.TesterOptions.FontRendering` already plumbs `Antialias/Hinting/Subpixels/HintMetrics` into `text.System.SetFontRendering` (see `ui/tester.go:263-265`). `windowHost.uiFont()` (`ui/window.go:456-463`) currently only reads `h.conn.FontRendering()` from the platform theme.

Sketch:

```go
// ui/font_rendering.go
var appFontRendering atomic.Pointer[FontRendering]

// SetFontRendering overrides the desktop's font rendering for native windows
// created after this call; nil restores the desktop setting. It is an opt-in
// performance/rendering tradeoff, not the default.
func SetFontRendering(r *FontRendering) { /* store copy or nil */ }
```

```go
// ui/window.go, windowHost.uiFont()
if r := appFontRendering.Load(); r != nil {
    sys.SetFontRendering(r.Antialias, r.Hinting, r.Subpixels, r.HintMetrics)
} else if h.conn.FontRendering != nil {
    r := h.conn.FontRendering()
    sys.SetFontRendering(r.Antialias, r.Hinting, r.Subpixels, r.HintMetrics)
}
```

Paper would call `ui.SetFontRendering(&ui.FontRendering{Antialias: "gray", Hinting: "slight", HintMetrics: true})` only when profiling shows it helps or as a user preference. Tradeoff: glyphs snap to whole pixels instead of GTK4's four fractional positions; default behavior is unchanged.

### B. Prepare/cache SVG pictures and text layouts (high impact for SVG-heavy documents)

Profile path: `ui/image.go:403 imageState.made` → `ui/image.go:813 (*engine).picture` → `internal/svg.(*Doc).Draw` → `internal/svg/text.go:299 renderer.text` → `:217 textNode.layout`.

Suggestions, in increasing scope:

1. **Cache per-`textNode` shaped layout** inside `svg.Doc` keyed by run/style/width (if SVG documents are redrawn or evicted from the picture cache, avoid re-shaping).
2. **Prebuild the `scene.Image` for SVG pictures off the paint path** (worker/raster team or an explicit `Prepare` hook), and have `engine.picture` use the prepared result. This moves the 90 ms first-exposure cost out of scroll paint, similar to how images are decoded off the UI thread.
3. Expose a small app-facing preparation hook if an app already knows content is about to appear (Paper's Mermaid loader could prepare its SVG picture when the async render lands, before the block scrolls into view).

### C. Glyph rasterization throughput / allocation pressure (largest hotspot, needs upstream direction)

The experiments above rule out surface reuse and subpixel-position count as the main lever. Remaining directions:

- Add lightweight counters/test hooks for glyph misses, `pangoEngine.draw` calls, subpixel-position distribution and raster time so regressions/optimizations are measurable.
- Investigate batching/prefetching visible glyph misses outside `AppendGlyphs`'s lock (e.g., a `System.PrepareGlyphs` pass on a worker or batched rasterization), so first exposure does not serialize all rasterization and GC inside each paint frame. Note this improves frame latency more than total CPU.
- Profile and reduce cold fontconfig work (70 ms) — check whether repeated Pango layout/font-selection queries for new styles can reuse fontconfig matches/font sets.
- Reduce allocations in the scroll/paint path (`runtime.tryDeferToSpanScan` 40 ms during the pass); a `-memprofile`/allocation profile during a long scroll benchmark would show the main buffers to pool/reuse.
- Add a scroll benchmark to MyGo that loads a long mixed-style document and measures first vs cached pass, so any patch is comparable.

### Notes

- No MyGo fork is used by the downstream app; all experiments ran against a temporary copy of the beta.16 module via `GOWORK`.
- Full raw profile is available from the reporter on request (`go tool pprof` top/tree captured above).
