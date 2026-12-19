# Mermaid interaction — responsive fit, zoom/pan, full screen

- Status: **Done — implemented, tested and merged into local `main` as merge commit `286db30`
  (2026-12-19, feature commit `b51ca8d` on `feat/mermaid-interaction`).** GitHub Issue not
  created (needs owner approval).
- Milestone: post-M5 deferred Mermaid interaction polish
- Type: Feature / interaction
- Decision: ADR 0024
- Related: ADR 0018 (Mermaid preview), ADR 0022/0023 (kernel/deferred cleanup),
  `docs/PROJECT_STATE.md`.

## Context

ADR 0018 delivered the stacked live Mermaid preview but left interaction limits: no zoom,
pan or full screen, fixed 640-DIP width that letterboxes in narrow windows, and click/press
only revealed source with no direct manipulation. Source remains the only authoritative
document; all viewer state is derived UI state.

## Scope

- Responsive diagram fit: cap width to the editor's current column width (up to 640 DIPs) and
  keep the 55% viewport height clamp; recompute on resize.
- Inline zoom/pan controls on ready diagrams: zoom out/in, reset 100%, zoom percentage,
  pointer-drag pan when zoomed, Ctrl/Cmd+wheel zoom; controls overlay the diagram without
  changing its block height. Click on the diagram face still reveals source in one click
  (while revealed, presses keep the caret/changes nothing).
- Full-screen dialog viewer: open from the inline control, modal overlay with zoom out/in,
  reset, current percentage, drag pan, Ctrl/Cmd+wheel zoom, Close button; Escape/backdrop
  close via MyGo DialogBase; focus restores to the editor; source and editing state unchanged.
- Tests: fit helper + narrow window resize, hidden click still reveals source (even though the
  ready block is now interactive for controls), revealed press shield behavior, inline zoom
  controls update transform/percentage without source edits, drag pan clamped, wheel zoom,
  fullscreen open/zoom/pan/close/escape and source unchanged, screenshot coverage.
- Docs: ADR 0024, issue/status/roadmap/testing/handoff/work lock.

Out of scope for this batch: clickable Mermaid nodes, EOF closing-fence without newline,
renderer/target changes, full-UI CI and real-window manual matrix.

## Acceptance

| Check | Status |
|---|---|
| responsive fit + narrow resize | done — `diagramFitTo` caps at editor column width; `TestMermaidNarrowWindowFit`, `TestMermaidFullScreenFit` |
| inline controls without height change | done — overlay corner controls, dynamic percentage; `TestMermaidInlineZoomPanAndReset` asserts block height and source unchanged |
| zoom/pan/reset + clamping | done — `diagramMotion` 0.5–4 zoom, clamped pan only >1, Reset 100%; inline test |
| Ctrl/Cmd+wheel vs plain wheel | done — inline via shell `InputScroll` over hovered diagram; modal via viewport `OnScroll`; both covered in tests |
| hidden click still reveals source; revealed shield | done — ready blocks interactive for controls while viewport click reveals once; existing reveal/shield tests updated and passing |
| full-screen dialog | done — `ui.DialogBase` modal with zoom/pan/wheel/Close, Escape/backdrop close, caret and source unchanged; `TestMermaidFullScreenViewer` |
| accessibility | done — outer `RoleGroup`, inner `RoleImage`, named `RoleButton` controls/tooltips; tests assert labels |
| docs/evidence | done — ADR 0024, issue/state/roadmap/testing/handoff/work lock; screenshots `docs/images/m5-mermaid-block.png`, `m5-mermaid-fullscreen.png`, dark/revealed refreshed |
| gates | done — gofmt/build/vet/tidy/full test/focused race all clean (2026-12-19) |

Manual real-window visual/assistive-technology checks remain part of the M5d manual matrix and
are not claimed by this batch.
