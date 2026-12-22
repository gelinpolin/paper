# ADR 0024: Mermaid Interaction — Responsive Fit, Inline Zoom/Pan and Full Screen

- Status: Accepted; amended by ADR 0034 (2026-12-22: full-stage viewport, pointer-anchored
  zoom/pan/wheel/keyboard gestures, inline zoom grows the block, Fit re-fits after resize)
- Date: 2026-12-19
- Related: ADR 0018 (Mermaid preview), ADR 0023 (deferred cleanup batch 1),
  `docs/issues/0010-mermaid-interaction.md`

## Context

ADR 0018 delivered a native SVG preview that reveals its exact Markdown source on click and
clamps tall diagrams to 55% of the editor viewport. It left the viewer fixed: wide diagrams used
a 640 DIP cap even when the window was narrower (letterboxing/clipping in a narrow column), and
there was no zoom, pan or full-screen view. A ready diagram was also non-interactive while its
source was hidden, so it had nowhere to host controls.

The authoritative document remains the Markdown source buffer. Every viewer control below only
changes derived UI state (`diagramMotion`), never the buffer, selection, undo history or save
bytes.

## Decision

1. **Responsive fit keeps the existing height clamp.** `diagramFitTo` caps the displayed width at
   `min(640 DIP, editor column width)` and still clamps height to 55% of the editor viewport,
   preserving aspect ratio. `diagramFit` stays as the old 640-capped helper for existing tests.
   The fit recomputes each frame from the editor's laid-out size, so resizing the window re-fits
   the diagram without touching the source. A ready block's height remains the fitted height.

2. **A ready diagram is interactive while its source is hidden.** The block becomes
   `Interactive` for ready diagrams so the inline controls can receive presses. A press on the
   picture itself still reveals the source in one click through the viewport's pointer handler
   (`revealDiagramAt` places the caret at the block start and focuses the editor). While the
   source is already revealed, a press without a drag changes nothing (the existing shield
   behavior); loading/error blocks keep the previous fall-through behavior.

3. **Inline zoom/pan state is a disposable per-diagram motion value.** `diagramMotion` stores
   zoom (0.5–4, step 1.25, 1 = fit), pan offsets clamped so the scaled picture always covers the
   viewport, and the current viewport size. Zoom below/at 1 clears pan. It is keyed by diagram
   source and lives only in the App; colors, SVG cache and source are unaffected. A monotonic
   `diagramEpoch` signal invalidates reactive image transforms and percentage labels without
   rebuilding blocks.

4. **Inline controls overlay the text-column corner, not the block height.** The stage spans the
   editor column at the fitted height, centers the clipped viewport, and pins a compact control
   row (Zoom out, percentage, Zoom in, Reset 100%, Open full screen) at the top-right. Placing
   the stage at the column width keeps the controls off narrow, tall diagrams while the block
   height stays the fitted diagram height. Pointer drag pans only when zoom > 1 (with a 3 px
   move threshold so a press is still a click); plain wheel keeps scrolling the document.

5. **Ctrl/Cmd+wheel zoom has two paths.** Inside the editor, the editor root consumes scroll
   events before descendant `OnScroll` handlers (the same limitation observed for the table
   ScrollView), so the inline viewport records the hovered motion and the shell `InputScroll`
   handler zooms it when Ctrl/Cmd is held, returning `true` so the document does not scroll. The
   full-screen modal is outside the editor and uses the viewport's own `OnScroll`. The
   full-screen motion is excluded from the editor scroll path so a stale hover cannot zoom a
   closed modal.

6. **Full screen uses MyGo's `ui.DialogBase`.** Opening captures the current ready view, computes
   a fresh upscale fit from the window size with a minimum budget, and shows a modal with a
   header (title, zoom controls, Close) and a clipped, pannable stage. Escape and backdrop close
   come from `DialogBase`, which restores focus; closing leaves the inline motion, caret,
   selection and source unchanged. The modal's image carries the same accessible diagram label.

7. **Accessibility structure separates the group from the picture.** The ready block is a named
   `RoleGroup`; the clipped picture viewport is a named `RoleImage`; control buttons are named
   `RoleButton` nodes with tooltips and `KeepFocus`. This keeps the buttons in the accessibility
   tree (a `RoleImage` parent would hide them) and preserves the existing label
   `Mermaid <kind> diagram`.

## Consequences

- Markdown bytes are never modified by fit, zoom, pan, reset, wheel or full screen; tests assert
  the source is byte-identical and the caret is unchanged after interaction.
- Inline motion is keyed by source and grows with distinct diagram sources in a session; like
  existing diagram height maps it is process-lifetime UI state.
- Zoom/pan/wheel and full screen are derived UI behavior; renderer cache keys, Pele output and
  projection descriptors are unchanged.
- Headless `ui.Tester` tests cover fit helpers, narrow resize, inline button/zoom/reset, drag
  clamping, Ctrl+wheel vs plain wheel, full-screen open/zoom/pan/Ctrl+wheel/Close/Escape and
  source fidelity. Real-window visual and assistive-technology checks remain part of the M5d
  manual matrix.
- Still out of scope: clickable Mermaid nodes and an EOF closing fence without a trailing
  newline (the latter remains source-only by ADR 0018).
- Screenshot evidence: `docs/images/m5-mermaid-block.png` (controls over the hidden block),
  `docs/images/m5-mermaid-fullscreen.png`, plus updated dark/revealed images.

## Alternatives considered

- **Adding viewport padding/height to fit inline controls**: rejected because it changes the
  block height and pushes revealed source further down; the overlay corner keeps the fitted
  height stable.
- **A separate rich viewer widget**: rejected; it would duplicate state outside the shell and
  risk becoming a second document model.
- **Making every hidden Mermaid block focusable for keyboard zoom**: rejected for now; the
  controls are accessible buttons, and focus/keyboard navigation for the diagram itself is part
  of the deferred clickable-node/manual accessibility work.
