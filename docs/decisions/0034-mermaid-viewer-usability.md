# ADR 0034: Mermaid Viewer Usability and Typora-Aligned In-Place Source Editing

- Status: Accepted (owner request, 2026-12-22); amended 2026-12-25 (issue #23 full-screen split
  source editing and live preview)
- Date: 2026-12-22
- Related: ADR 0018 (Mermaid preview), ADR 0024 (Mermaid interaction), ADR 0004 (reveal),
  `docs/WORK_LOCK.md` (owner request: "mermaid 放大会遮挡，现在 mermaid 还很难用，完善！对齐 typora")
- Amends: ADR 0018 decision 6 (stacked live preview), ADR 0024 decisions 1/3/4/5/6; amended by
  the 2026-12-25 full-screen split amendment below

## Context

ADR 0024 added inline zoom/pan and a full-screen viewer, but the viewer clipped the
picture inside a box sized to the diagram's fitted size while the modal stage around it
stayed mostly empty. Zooming a diagram to 244% therefore showed only a narrow center
keyhole of the enlarged image even though the stage had room for much more, and wheel
scroll, fit/refit and keyboard operation were missing. The inline "100%" button was
also indistinguishable from the current zoom percentage, and inline zoom kept the block
height fixed while cropping the enlarged diagram inside it.

Separately, ADR 0018 chose a stacked live preview: while the caret was inside a ready
Mermaid fence, the diagram stayed above and the source appeared below it. That differs
from Typora, where editing a diagram replaces the rendered preview with the source in
place, and it pushes the source away whenever the diagram is large.

The Markdown source stays the sole authoritative document. Every change below is
derived UI state or a projection choice; no viewer operation writes Markdown, changes
the caret or selection, or enters undo history.

## Decision

1. **Full-screen picture viewport fills the modal stage.** `diagramMotion` separates the
   fitted image base size (`iw`, `ih`) from the visible viewport size (`vw`, `vh`).
   The full-screen viewport fills the stage; zoom 1 centers the fitted picture and pan
   clamps to `max(0, (iw*zoom - vw)/2)` on each axis. The whole stage is the visible
   window, so zooming never traps the picture in a fitted-size center crop.

2. **Zoom is pointer-anchored and gestures are complete.** `zoomAt(factor, x, y)` keeps
   the image point under a wheel/pinch point where it is; buttons zoom around the
   viewport center. Full-screen plain wheel pans (Shift+wheel horizontally), Ctrl/Cmd+
   wheel and pinch zoom, drag pans, double click toggles fit and 2x, and keyboard
   `+`, `-`, `0`, and arrow keys operate zoom/pan. Fit recomputes the fitted base from
   the current stage after a window resize. The visible reset label is **Fit** while its
   accessible name remains `Reset ... zoom`.

3. **Inline zoom grows the block instead of cropping it vertically.** An inline
   diagram's visible height is `fitHeight*zoom` and its visible width is
   `min(fitWidth*zoom, editor column)`. Zooming therefore shows the whole diagram
   height; only a zoomed diagram wider than the editor column is clipped sideways and
   can be dragged horizontally. A zoom change rebuilds the block through `Apply`
   (derived layout only), keeping the inline percentage and Fit button in sync.

4. **Editing a ready Mermaid block shows the source in place (Typora-style).** The shell
   does not draw a ready diagram block while its source is revealed; the exact fenced
   source is the only representation shown for editing. Leaving the block brings the
   preview back from the cached/ready render (renders still run while editing). Loading
   and error cards keep their diagnostics and continue to show source below the card,
   because those are failure explanations rather than a rendered preview. The old
   ready-diagram source shield is no longer needed: no preview sits over the source.

5. **Zoomed SVG stays vector-sharp by re-rasterizing at the zoomed layout size.** MyGo's
   `ui.Image(*ui.SVG)` rasterizes an SVG once at the element's laid-out size (times device
   pixels) and then applies `Pose` to that bitmap, so scaling only the pose makes large
   diagrams blurry. The shell now lays the SVG image out at `base * zoom` (via reactive
   `Width`/`Height` bindings on `diagramEpoch`) and applies no pose scale while the picture
   fits MyGo's per-side 4096-pixel limit. If `base * zoom * deviceScale` would exceed that
   limit, the layout is capped just under it and the remaining factor is applied as a
   residual `Pose.Scale`, preserving exact visual size and still drawing (never blank).
   `diagramImageRaster` owns this calculation; inline and full-screen viewers share it.

6. **The derived state contract is unchanged.** Motion is keyed by diagram source and
   lives only for the session; cache keys, Pele output, projection descriptors and
   Markdown bytes are untouched. The loader still rejects stale/failed renders as before.

## Consequences

- Full-screen zoom/pan now uses the whole stage; small diagrams still fit into the
  available budget and may be enlarged, and zoom percentage remains relative to the
  fitted base (Fit = 100%).
- Inline zoom can temporarily grow a diagram taller than the viewport; the document
  scrolls normally and Fit restores the fitted height in place. Zoom below 1 shrinks the
  block.
- Editing no longer shows a live diagram beside the source; leaving the fence shows the
  latest render. This intentionally reverses ADR 0018's stacked-preview choice for
  ready diagrams.
- Zoomed SVG rasterizes at the zoomed layout size up to MyGo's 4096-pixel side cap, so
  zoomed paths and text stay sharp; past the cap on high-DPI displays a residual pose scale
  keeps the diagram visible (slightly softer rather than blank).
- Tests: `TestMermaidFullScreenUsesWholeStage`,
  `TestMermaidFullScreenPanZoomGestures`, `TestMermaidFullScreenFitAfterResize`,
  `TestDiagramMotionZoomAtAnchor`, `TestDiagramImageRaster`,
  `TestMermaidZoomRasterizesVectorAtZoomedSize`, updated `TestMermaidInlineZoomPanAndReset`,
  `TestMermaidRevealReplacesDiagram`, `TestMermaidClickReachesSource`,
  `TestMermaidKeyboardEntry`, `TestMermaidBlockInteractiveFollowsReveal` and
  `TestMermaidScreenshot` (headless evidence `docs/images/m5-mermaid-fullscreen.png`,
  `m5-mermaid-fullscreen-zoom.png`, `m5-mermaid-inline-zoom.png`,
  `m5-mermaid-revealed.png`).
- Real-window Linux visual checks of the new viewer/gestures are still a manual pass;
  macOS/Windows and physical IME/AT-SPI speech remain per-platform manual items.

## Alternatives considered

- **Keep the fitted-size full-screen viewport and add scrollbars**: rejected; it leaves
  most of the stage blank while zoomed and duplicates the pan gesture with scrollbars.
- **Keep stacked live preview but cap the diagram smaller**: rejected; the owner asked
  for Typora alignment and it still pushes the editable source away.
- **Remove inline zoom and use only full screen**: rejected; inline magnification remains
  useful and now grows the diagram instead of cropping it.

## Amendment 2026-12-25 — Full-screen split editing and live preview (issue #23)

The full-screen viewer from decisions 1–2 is now a left/right split: the left pane edits the
fenced block's complete Markdown source (opening/closing fence lines, indentation and container
prefixes) through a second `editor.State` over the document's one source buffer and undo
history; the right pane renders the current code asynchronously with the existing loader. The
right preview pane is now the stage whose measured size drives Fit and gestures (rather than the
whole modal); opening still captures the current ready view and the zoom/pan/Fit behavior from
decisions 2 and 5 is preserved.

The focus model is deliberate: opening focuses the source editor, where typing `+`, `-`, `0`,
`=` and arrows edits/moves the source (source OnInput/OnKey never consumes typing keys, which
would suppress platform text insertion on macOS/Windows) and never triggers viewer gestures;
clicking the preview (a focusable named RoleImage) focuses it, where the preview viewport's own
OnKey handles viewer `+`/`-`/`0`/arrows; the modal no longer has keyboard OverlayShortcuts.
Escape/Close restore the main editor and the modal holds app-level window shortcuts. Source
window hiding uses empty whole-line replacements labelled for tracking, with every selection
clamped inside the editable bounds (max caret `end-1` before a hidden trailing line), Select All
scoped to visible bytes, edge deletion/line-move/join chords guarded, and an empty visible window
over hidden neighbors blocks all non-insertion key chords and InputCommand clipboard/line
commands while typing, paste and undo/redo recover; the source context menu is replaced with a
guarded Cut/Copy/Paste/Select All menu so MyGo's default direct `ed.run` line/transform items
cannot bypass the boundaries; container-aware code
extraction handles 4+ space indented list/quote fences; broken, renamed or open fences show a
stable unavailable card. Syntax/render failures replace the last picture with a diagnostic card;
while a newer render loads, the last ready picture stays visible with a `Rendering…` header
indicator (or a loading card). The accessible source value reports only the visible window with rune-relative
SelStart/SelEnd (CJK and reversed selections covered; via an app-level MyGo accessibility
bridge; LineBoxes omitted, TextForRange remains full-buffer upstream). No viewer operation writes source or creates undo entries; closing keeps edits and
dirty/undo state, and reopening reflects them. See ADR 0024's amendment for the replacement,
loading/error, stale-result, accessibility and remaining-limit details; headless coverage is
listed there, and real-window Linux checks remain manual.
