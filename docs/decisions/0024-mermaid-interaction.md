# ADR 0024: Mermaid Interaction — Responsive Fit, Inline Zoom/Pan and Full Screen

- Status: Accepted; amended by ADR 0034 (2026-12-22: full-stage viewport, pointer-anchored
  zoom/pan/wheel/keyboard gestures, inline zoom grows the block, Fit re-fits after resize) and
  amended 2026-12-25 (issue #23: full-screen split source editing and live preview)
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

## Amendment 2026-12-25 — Full-screen viewer is a source/preview split with live editing

Issue #23 changes the full-screen modal from a read-only preview into a left/right split. The
Markdown source buffer remains the sole authoritative document; the left pane edits it through
MyGo, and the right pane is derived output of the existing asynchronous loader. Opening, closing,
zooming, panning, Fit and wheel/pinch/keyboard viewer gestures still change only derived UI state.
They never edit the buffer, move the main editor's selection, or add an undo entry.

1. **Left pane is a second MyGo `editor.State` over the document buffer.** It has its own
   selection, scroll and replacements, while the document's one `editor.Buffer` owns text,
   line endings and undo/redo. Editing therefore writes the real Markdown source, shares the
   document history, and keeps edits after close; the main editor follows the shared buffer as it
   would any other second view (its selection maps through edits; view-only operations leave it
   untouched). The modal keeps no second document model.
2. **Source window strategy: labelled full-line replacements and clamped edit bounds.**
   The left state hides all lines outside the fenced block (while keeping quote/list prefixes
   inside it visible) with empty whole-line replacements tagged `mermaid-full-lead` /
   `mermaid-full-tail`. MyGo moves replacements through edits; the viewer recovers the visible
   window from their moved ranges each buffer version, so typing, newlines, undo/redo, fence
   edits/deletes/restores and window growth/shrink keep surrounding bytes unchanged. A final line
   without a newline cannot be hidden whole by beta.14 `replacedLines`; its content is hidden by a
   single-line replacement, leaving at most one blank bottom row (the EOF limitation in ADR 0018
   is unchanged). When a hidden trailing line follows the visible newline, the maximum editable
   caret is `end-1` (the end of the last visible line before its newline), never the hidden line
   start; at buffer EOF `len` is allowed. Every selection (primary and additional carets) is
   clamped to those bounds before commands and after selection changes; Select All selects only
   visible bytes inside the bounds. Backspace/Delete and their word/line/join/move-line chords
   whose MyGo implementations would consume a hidden boundary newline or the adjacent hidden line
   are guarded on the source editor's OnInput (the guards never consume typing keys). When the
   visible window has been emptied while hidden prefix or tail bytes remain (for example after
   Select All, deleting the visible block and cutting the last visible newline), every ordinary
   clipboard/line command would resolve against the hidden line next to the collapsed caret. In
   that state OnInput blocks all non-insertion key chords and InputCommand names except typing
   keys (mirroring MyGo's typingKey classification), paste, undo/redo, navigation/selection,
   plain Enter/Tab and Escape/close; typing, paste or undo restores visible bytes and the live
   preview. The source pane's context menu is replaced with a guarded Cut/Copy/Paste/Select All
   menu (Cut/Copy are no-ops in the empty-window state) so MyGo's default menu items, which call
   `ed.run` directly and bypass OnInput, cannot reach hidden lines. Verified limits: edits are
   tracked through the left editor window; arbitrary external programmatic edits while the modal
   is open are not a supported editing path; commands invoked by direct `State.Run` bypass
   OnInput guards, as do unusual custom bindings, so the pane relies on the default key bindings
   and guarded context menu documented here.
3. **Live preview extract and async policy.** Each buffer version consults the parsed full
   document (reusing the shell's cached parse) so list/quote container context is preserved, and
   accepts one closed, non-empty `mermaid` code block whose complete source line range lies
   inside the visible window (container prefixes stripped by the parser). Parsing with container
   context fixes valid fences indented 4+ spaces in lists/quote+list, while the line-range check
   keeps hidden text after a broken/unclosed fence out of the preview. A renamed, deleted or
   still-open fence (or an empty block) never renders stale or hidden text; it shows a stable
   shell error card `Mermaid preview unavailable — keep one complete fenced mermaid block` and
   makes no render request. Valid code goes through `diagramLoader.request` under a dedicated
   slot (-1), so typing coalesces queued renders and never collides with inline block slots. The
   displayed preview is only the result for the code requested now; results for older code land
   in the source-keyed cache but cannot overwrite the current state.
4. **Loading and failure policy.** While a newer code is rendering, the last ready preview stays
   visible with a header `Rendering…` indicator. If there is no ready preview (for example after
   an error), a loading card `Rendering Mermaid diagram…` shows. A syntax or renderer failure
   replaces the stale picture with an error card using `diagramFailureText` and the stable
   `diagramError` code/line/column (no goja/Pele text); fixing the source (or restoring the
   fence) returns to the preview. Errors never alter the source.
5. **Right-pane fit and gestures.** `diagramFull.stage` is now the right preview pane; Fit,
   measured viewport and the fit budget use that pane, not the whole modal. On a stage resize the
   fitted base is recomputed while zoom stays relative; zoom/pan/Fit, drag, wheel, Shift+wheel,
   Ctrl/Cmd+wheel, pinch, double-click, `+`/`-`/`0` and arrows behave as in ADR 0034.
6. **Focus and keyboard routing.** Opening focuses the left source editor (`Mermaid source`,
   RoleTextField). The viewer's keyboard zoom/pan gestures live on the focusable preview
   viewport's own `OnKey`, not on a modal-wide `OverlayShortcut`; clicking the preview focuses
   it (verified in headless tests), where `+`/Shift+=`, `-`, `0` and arrows operate the viewer.
   The source editor's OnInput/OnKey never consumes typing keys (`+`, `-`, `0`, `=`, letters
   or digits): on macOS/Windows a handled key suppresses platform text insertion, so typing keys
   must return false and insert normally through text input. Arrows remain source editor bindings
   while the source has focus. Escape and Close restore the main editor focus through
   `DialogBase` (Escape also works from the focused source editor or preview), and the modal
   continues to hold window-level app shortcuts. The header shows title and Rendering status; the
   split panes, source field, preview and error/loading cards are named for assistive technology.
7. **Accessible source value and upstream limits.** MyGo beta.14's editor root exposes the full
   rope through an `Element.Access` callback that runs after `Element.Value` props, so a Value
   prop alone cannot exclude hidden bytes. The shell installs its own accessibility callback on
   the source editor root that reports the visible window source as `Value`, reports the
   selection in runes relative to that value, and keeps the field multiline; the callback is
   bridged with reflection because MyGo's callback parameter type is internal. The custom
   callback clears `LineBoxes` (no line boxes are reported for the pane). MyGo's
   `TextInputClient.TextForRange` used by input methods/range APIs still reads the full shared
   buffer and cannot be narrowed from the app without an upstream hook; that remains a documented
   upstream limitation. Hidden bytes are thus absent from the accessible `Value` and visible
   rendering, while the input-method range API retains full-buffer access.

Headless evidence: `TestMermaidFullScreenSplitSourceEditing`,
`TestMermaidFullScreenSourceFidelityUndoAndClose`, `TestMermaidFullScreenWindowTracksLineEdits`,
`TestMermaidFullScreenLivePreviewStaleAndLoading`,
`TestMermaidFullScreenFenceErrorsAndStaleResult`,
`TestMermaidFullScreenErrorCardsAndRecovery`,
`TestMermaidFullScreenViewOpsLeaveDocumentUntouched`,
`TestMermaidFullScreenViewOpsCreateNoUndoEntries`,
`TestMermaidFullScreenKeyboardRoutingAndFocusModel`,
`TestMermaidFullScreenSelectionBoundariesAndClickOutside`,
`TestMermaidFullScreenHiddenTailCommands`,
`TestMermaidFullScreenEmptyWindowGuards`,
`TestMermaidFullScreenAccessibleValueExcludesHiddenText`,
`TestMermaidFullScreenIndentedContainerFences`, `TestMermaidFullScreenQuotedBlock`, plus
adapted `TestMermaidFullScreenViewer`, `TestMermaidFullScreenUsesWholeStage`,
`TestMermaidFullScreenPanZoomGestures`, `TestMermaidFullScreenFitAfterResize`. Real-window
Linux IME/focus/pixel/AT and physical-keyboard checks remain manual.
