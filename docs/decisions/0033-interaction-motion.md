# ADR 0033: Interaction Motion — Native, Derived, Interruptible Editing Feedback

- Status: Accepted — Phase 1 implemented and verified 2026-12-22 (Phase 2 deferred)
- Date: 2026-12-22
- Related: ADR 0004 (live-preview reveal), ADR 0024 (Mermaid interaction), ADR 0032
  (HTML/CSS native rendering), MyGo `v1.0.0-beta.14` (`ui.Transition`, `ui.Animation`,
  `ui.Animated`, `ui.Timeline`, `ui.DialogBase`, `ui.Menu.Style`, `ui.Tester`)

## Context

The editor is functionally complete across Markdown projection, tables, Mermaid, math, images and
native HTML/CSS, but every visual state change is instantaneous. `grep` across `internal/` finds
zero uses of MyGo's motion API (`ui.Animate`, `ui.Transition`, `ui.Animated`, `ui.AnimateTo`,
`ui.Timeline`, `s.Enter`, `s.Exit`). Interaction feedback exists only as hard style swaps:

- `internal/shell/shell.go` `outlineToggle` (lines 47-55): `s.Hover`/`s.Checked` snap.
- `internal/shell/table.go` styles (lines 70-102): `tableTool`, `tableRowGrip`,
  `tableColumnGrip`, `tableColumnResize` snap on hover/press; `tableToolMuted` snaps opacity.
- `internal/shell/mermaid.go` `diagramControlButtonStyle` (lines 1128-1130) snaps on hover.
- `internal/shell/mermaid.go` `drawDiagramFullscreen` (lines 1041-1064) uses `ui.DialogBase`
  with flat backdrop/panel styles; the modal appears and disappears in one frame.
- `internal/shell/shell.go` mounts the outline with `ui.Show(a.outlineVisible, a.outlineView)`
  (lines 405-406); opening/closing snaps the 220 DIP column and creates/destroys the sidebar.
- Programmatic viewport jumps call `a.st.ScrollTo(line)` or `ScrollCursorCenter` (shell.go
  lines 449, 557, 1361, 1425) and snap to the target line.
- Context menus are built without motion styling in `internal/shell/table.go`
  (`editorContextMenu`, `cellContextMenu`, `mainEditorContextMenu`, `tableMenu`).

MyGo 1.0 `v1.0.0-beta.14` already ships the primitives we need, natively and with no new
dependency:

- `ui.Animate(&ui.Transition{...})` in an element style animates resolved style changes
  (Hover/Pressed/Focused/Checked/Disabled), `Enter`/`Exit`, and theme changes. With no flags a
  `Transition` animates paint-only properties (colors, opacity, radius, shadow, clip inset,
  pose); `Position`/`Size`/`Width`/`Height` animate only when explicitly named.
  `ExitDuration`, `ExitEase` and `ExitDelay` time departures; exiting elements take no room,
  input or focus.
- `ui.Animation{Duration, Ease, Spring, Delay, NonMotion}`: zero value is `Smooth` spring;
  presets `Smooth`, `Snappy`, `Bouncy`; easings `Linear`, `EaseIn`, `EaseOut` (default for
  curves), `EaseInOut`, `CubicBezier`, `Bounce`.
- `ui.Animated`, `ui.AnimateTo`, `ui.Spring` drive derived values on the window frame clock;
  `ui.NewTimeline`/`ui.Tween` orchestrate sequences.
- `ui.DialogBase` fades its backdrop with the panel when the panel style carries
  `Enter`/`Exit` with a Transition (`ui/overlay.go:193-211`).
- `ui.Menu.Style` accepts `ui.Animate`, `s.Enter` and `s.Exit`
  (`ui/menu.go:150-158`).
- The desktop's reduced-motion preference (`Preferences.ReduceMotion`, `ui/material.go:14-16`)
  automatically makes pose/size/scroll jumps instant while color/opacity/radius/shadow changes
  still fade. `Context.DisableAnimations()` forces a change for one frame
  (`ui/transition.go:1894-1906`).
- `ui.Tester` provides `Advance(d)`, `Animating()`, `FrameRequested()`,
  `SetReduceMotion(bool)` and per-frame `Stats()` for deterministic tests.

### Hard platform constraint found during investigation

The app calls `Apply()` on every source-version or selection change (`internal/shell/shell.go`
effect around lines 386-405; `Apply` at 706+), and `Apply` sets both replacements and blocks.
In MyGo's editor:

- `State.SetReplacements` always calls `dropElems(false)`, destroying and rebuilding every
  replacement content element on each call (`ui/editor/state.go:829-834`,
  `ui/editor/elements.go:145-152`).
- `State.SetBlocks` drops every unkeyed block element (`ui/editor/state.go:854-859`,
  `elements.go:157-174`). Only `editor.Block.Key` keeps a block's element mounted across
  `SetBlocks`; a keyed block's `Content` runs once and is not called again
  (`ui/editor/blocks.go:35-45`, `ui/editor/elements.go:36-48`).
- The shell currently gives no block a `Key`; every `Content` closure captures `Apply`-time
  values (table, image, Mermaid, math, HTML blocks, e.g. `drawTable` in
  `internal/shell/table.go:112`, `imageBlock` in `images.go:558`, `diagramBlock` in
  `mermaid.go:768`). Giving them keys without converting their contents to read reactive state
  would freeze stale Markdown-derived content.

Consequently, motion attached to replacement or block internals cannot survive an `Apply`, and
reacting to marker reveal (a replacement-set change) would require per-frame `Apply` calls,
which would reparse/replace and fight typing, selection and IME. Phase 1 therefore stays outside
the editor's derived element rebuild path. In-content motion requires a separate identity and
reactive-content design (Phase 2, or an upstream MyGo API).

### Product and project constraints

- Markdown source in the buffer is the only authoritative document. Animation state is derived,
  disposable UI state: never serialized, never written to source, never part of undo history.
- All editing commands must still complete synchronously in the input/command that triggers
  them; motion is post-state presentation only.
- Native MyGo UI only: no WebView, CSS animation, JavaScript, or new dependencies.
- Coordinate/source mapping, selection, IME and save fidelity must not change.
- Accessibility roles, labels, focus transfer and keyboard behavior must remain unchanged.

## Decision

Adopt a small, centralized, native motion vocabulary in the shell, applied in two phases.
Phase 1 is self-contained in `internal/shell`; Phase 2 is deferred until element identity and
reactive block content are designed and verified.

### Motion vocabulary (code tokens in `internal/shell/motion.go`)

All durations/easings live in one file so tests, review and later pin bumps have a single
reference. No widget defines its own duration.

| Token | Definition | Use |
|---|---|---|
| `motionQuick` | `Animation{Duration: 90*time.Millisecond, Ease: ui.EaseOut}` | Hover/press/checked color, opacity, shadow feedback |
| `motionControl` | `Animation{Duration: 140*time.Millisecond, Ease: ui.EaseOut}` | Sidebar and menu Enter/Exit (Exit 110 ms) |
| `motionOverlay` | in 160 ms `EaseOut`, `ExitDuration: 120*time.Millisecond`, `ExitEase: ui.EaseIn` | Full-screen modal backdrop/panel Enter/Exit |
| `motionScroll` | `Animation{Duration: 180*time.Millisecond, Ease: ui.EaseOut}` | Cancellable programmatic viewport jumps |

Springs are reserved for retargetable future motion (for example Mermaid zoom in Phase 2);
Phase 1 uses short ease-out curves so text-adjacent motion never overshoots. Offsets are small:
menus 4 DIP, sidebar 8 DIP, modal scale 0.98, no large slides. No looping/ambient animation.

### Phase 1 — shell chrome, overlays, menus and programmatic scroll

1. **Hover/press/checked feedback.** Add `ui.Animate(&ui.Transition{Animation: motionQuick})`
   to the existing hover surfaces: `outlineToggle` (`shell.go:47-55`), `tableTool` and
   `tableToolMuted`, `tableRowGrip`, `tableColumnGrip`, `tableColumnResize`
   (`table.go:70-102`), and `diagramControlButtonStyle` (`mermaid.go:1128-1130`). Animate
   paint-only properties (colors/opacity), not size or position.
2. **Menus.** Apply a shared menu look through `m.Style(ui.Animate(&ui.Transition{Animation:
   motionControl}), s.Enter(s.Opacity(0), s.Y(-4)), s.Exit(s.Opacity(0), s.Y(-2)))` in the shell
   menu builders (`editorContextMenu`, `cellContextMenu`, `mainEditorContextMenu`,
   `tableMenu`). Menu items, actions, separators, keyboard navigation and native system menus
   are unchanged (`Menu.Style` affects only in-window panels).
3. **Full-screen Mermaid viewer.** In `drawDiagramFullscreen`, give the backdrop and panel
   `ui.Animate(&ui.Transition{Animation: motionOverlay})` with `s.Enter(s.Opacity(0),
   s.Scale(0.98))` and `s.Exit(s.Opacity(0), s.Scale(0.98))` on the panel (backdrop:
   `Enter(Opacity(0))`, `Exit(Opacity(0))`). `ui.DialogBase` then fades the backdrop and
   panel together and holds exiting elements out of input/accessibility. Zoom/pan state, focus
   restoration, Escape/backdrop close and source reveal behavior stay unchanged.
4. **Outline sidebar.** Give `outlinePane` `ui.Animate(&ui.Transition{Animation:
   motionControl})` with `Enter(Opacity(0), X(-8))` and `Exit(Opacity(0), X(-8))`; add paint
   transitions to outline rows if the row style supports states. The `ui.Show` ownership,
   chosen-row effect, repeat-click scroll and focus handoff in `ToggleOutline` stay as they are.
   The editor column's one-shot width change remains instantaneous in Phase 1 (animating width
   would relayout the whole document every frame and could disturb caret/reveal/IME geometry).
5. **Smooth programmatic scroll.** Route only app-initiated jumps (outline click, outline
   repeat click, anchor links, `JumpToSelection`) through a single cancellable scroll animator
   in the shell:
   - Compute the target viewport offset from the current layout (line start via
     `State.Rect`/line start, or capture-and-restore via `ScrollTo` + `ScrollY`); keep the
     existing target semantics (line at top, caret centered for `ScrollCursorCenter`).
   - Animate a derived scroll position with MyGo's frame clock (one `ui.Animated` or a
     single-tween `ui.Timeline` owned at `Mount` and released in `ui.OnCleanup`), writing
     only `a.st.SetScrollY`; never touch the buffer, selection, parse cache or `Apply`.
   - User input always wins: cancel immediately on wheel/scroll input, pointer press/drag,
     key input and IME composition (`State.Composing()` is watched so candidate placement or
     reveal never fights a glide); a new jump retargets/cancels the previous one.
   - With reduced motion (or `Context.DisableAnimations()`) jump in one step. Skip animation
     when the distance is negligible; centering a visible selection still re-centers as before.
   - If the spike shows `SetScrollY`-driven frames conflict with editor reveal/scroll tracking
     or cause jitter, ship items 1-4 and keep this item behind the same ADR amendment; do not
     work around it with layout animation.
6. **Source of truth and constraints for Phase 1.** No parser, projection, markdown,
   document, editing or storage changes. All new code is in `internal/shell` (`motion.go`
   and the existing shell/table/mermaid files). No new dependency. No goroutines or timers for
   animation.

### Phase 2 — in-content motion (deferred; requires identity design first)

Only after a separate verified spike:

- Give editor blocks stable `editor.Block.Key` identities where motion is wanted (Mermaid,
  image, math, HTML, table) and convert their `Content` to read reactive descriptor/state
  signals so keyed elements update without `Apply` recreating them. This touches
  `drawTable`/cell activation, `imageBlock`, `diagramBlock`, `mathBlockFor` and HTML block
  rendering, and must preserve active-cell editor focus, measurement and scroll behavior.
- Then consider: Mermaid zoom/pan easing (drag stays 1:1; animate button/wheel zoom and release
  only), image/math/diagram loading-to-ready crossfades, task-box micro-feedback, table
  expand/collapse height, and hover feedback inside table/chart controls that survive `Apply`.
- Marker reveal fade and per-replacement element persistence are **not** implemented by calling
  `Apply` per frame; they need an upstream MyGo per-replacement paint-transition or persistent
  replacement-element capability (or an approved fork). Until then marker reveal remains
  instantaneous by design (ADR 0004).
- Evaluate `Transition.Match`/`Fly` for inline-to-fullscreen diagram continuity only after
  verifying it against `DialogBase` layering and reduced motion.

### Invariants for all motion

1. Motion is derived presentation state; it never edits Markdown, never allocates source
   offsets, never calls `Apply`/parse/reparse, and never changes selection, undo, saved state
   or clipboard behavior.
2. State changes complete synchronously; motion never delays a command or input.
3. No layout-affecting transitions (`Size`, `Width`, `Height`, `Position`) on text-editing
   surfaces in Phase 1; paint-only transforms only there. Never animate marker/reveal geometry.
4. Respect `Preferences.ReduceMotion`, `Context.DisableAnimations()` and `Animated`
   `NonMotion` semantics. Position/scale/scroll animations complete in one step under reduced
   motion; color/opacity fades may remain per MyGo policy.
5. Motion uses MyGo's frame clock only and settles: when at rest, `Animating()` and
   `FrameRequested()` are false and no app-owned timer/goroutine runs.
6. Cancel or retarget scroll motion on any user input or composition; never fight typing, IME
   or pointer scrolling.
7. Keep accessibility structure, focus behavior and labels identical; moving elements keep
   accurate pointer hit-testing through MyGo poses; exiting elements remain non-interactive.

## Test plan and acceptance criteria

Deterministic headless tests use `ui.Tester` with explicit `Advance`. Existing tests that
depend on immediate final colors should either keep checking state (unchanged) or run with
`SetReduceMotion(true)` when asserting resolved paint; only motion tests advance time.

New tests (in `internal/shell`):

1. **Hover/press transition** — hover the outline toggle (and one table/diagram control): assert
   `Animating()` right after hover, a mid-frame color between the start and end palettes at
   `Advance(45*time.Millisecond)` (or equivalent), final palette after settle, no bindings /
   measure / arrange churn in `Stats()` during the transition, and `Animating() == false`
   after settle.
2. **Reduced motion** — with `tt.SetReduceMotion(true)`, modal scale and programmatic scroll
   land at their final geometry on the opening frame, and no frames are requested at rest;
   color/opacity fades may still animate per MyGo policy.
3. **Full-screen Mermaid modal** — open via the existing fullscreen button: panel/backdrop exist
   while entering, mid-frame opacity is between 0 and 1, settle reaches full opacity; Close and
   Escape leave the modal through Exit and remove it after `ExitDuration`; source bytes,
   selection and caret are unchanged across open/close.
4. **Menus** — context menu opens with the shared style, all existing menu entries still invoke
   the same source edits immediately (no transition delay), and source integrity/Undo tests
   still pass.
5. **Outline motion** — show/hide toggles with the Enter/Exit animation, focus returns to the
   editor after hide as before, repeat click still scrolls, and the sidebar is removed after
   exit settles.
6. **Programmatic scroll** — outline click/anchor/JumpToSelection: after one frame and mid
   `Advance`, `ScrollY` is between start and target; after `motionScroll` duration it equals
   the target; wheel/pointer/key/IME input cancels mid-flight and leaves the user's scroll
   position; reduced motion jumps immediately; a second jump retargets cleanly; buffer content
   and version do not change from animation frames.
7. **IME/selection regression** — a composition started while a scroll animation is active
   cancels the animation and commits expected text; existing CJK IME, table, Mermaid and math
   tests remain green.

Acceptance criteria:

- All Phase 1 surfaces above use only the centralized tokens in `internal/shell/motion.go`;
  no per-widget durations, no new dependencies, no non-shell package changes.
- Hover/press feedback animates on outline toggle, table controls and Mermaid controls;
  full-screen modal, in-window menus, outline show/hide and app programmatic jumps animate as
  specified (or the scroll item is explicitly deferred by ADR amendment with evidence).
- Animation leaves Markdown bytes, selection, undo history, save state and parse/version
  counters untouched (tests assert byte identity and unchanged version).
- With reduced motion enabled, positional/scale/scroll motion is instantaneous; with motion
  enabled, settles within the documented durations (quick 90 ms, control 140 ms, overlay 160 ms
  in / 120 ms out, scroll 180 ms).
- At rest no frames are requested and no app timers/goroutines exist; hover transitions cause
  no bindings/measure/arrange.
- Commands remain synchronous: typing/IME/clipboard/undo behave identically in existing tests;
  `gofmt -l .`, `go build ./...`, `go vet ./...`, `go test -count=1 ./...`, focused
  `go test -race -count=1 ./internal/shell`, `git diff --check` and
  `go mod tidy -diff` are clean after implementation.
- Manual Linux real-window check records normal and reduced-motion behavior; macOS/Windows
  remain in the per-platform manual matrix. No real-window visual check is claimed before it
  is run.

## Implementation record (2026-12-22, Phase 1)

- **Files:** new `internal/shell/motion.go` (tokens, transitions, menu style, cancellable
  scroll); `shell.go` (outline toggle/rows/sidebar motion, scroll animator/effects in
  `Mount`, outline/anchor/`JumpToSelection` routes); `input.go` (input cancels scroll
  motion); `table.go` (toolbar/grip/resize transitions and menu motion style);
  `mermaid.go` (control transitions, full-screen backdrop/panel Enter/Exit).
  No parser, projection, markdown, document, editing, storage or dependency change.
- **Scroll implementation:** target semantics stay those of `ScrollTo`/`ScrollCursorCenter`
  (call, capture resolved `ScrollY`, restore start); one `ui.Animated` created in `Mount`
  drives a single effect that writes only `State.SetScrollY` while active. Wheel, pointer
  press, key, text, command, cell input and menu press cancel it; an effect on
  `State.Composing()` cancels it on IME composition. Reduced motion settles it
  synchronously; a new jump retargets from the current viewport.
- **Tests added:** `internal/shell/motion_internal_test.go` (`TestMotionHoverTransition`,
  `TestMotionTableControlHover`, `TestMotionDiagramControlHover`,
  `TestMotionOutlineEnterExit`, `TestMotionFullScreenModalEnterExit`,
  `TestMotionModalReducedMotionSkipsScale`, `TestMotionProgrammaticScroll`,
  `TestMotionScrollCancelRetargetReduced`, `TestMotionScrollCancelsOnComposition`,
  `TestMotionJumpToSelectionGlides`, `TestMotionMenuActionsStayImmediate`) and
  `motion_ext_test.go` (`settleMotion`); existing outline/anchor tests advance to settled
  motion before final geometry/scroll assertions.
- **Verification executed (all exit 0):** `gofmt -l .` (no output), `go build ./...`,
  `go vet ./...`, `go test -count=1 ./...` (all 12 packages ok), focused
  `go test -race -count=1 ./internal/shell`, `git diff --check`, `go mod tidy -diff`
  (no diff), with `DISPLAY`/`WAYLAND_DISPLAY` unset for the UI tests.
- **Not yet verified:** a real-window Linux visual pass in normal and reduced motion; macOS
  and Windows remain in the manual matrix (`docs/TESTING.md`). No claim of manual visual
  verification is made here.
- **Real-window risk / resolved spike:** the `SetScrollY`-driven frame loop cooperated with
  editor scroll tracking and reveal in headless tests; if a real desktop reveals jitter, the
  fallback remains items 1-4 (chrome/overlay/menu motion) with this item amended by ADR
  addendum rather than adding layout animation.

## Consequences

- Editing feedback becomes smooth where it costs nothing in correctness: controls ease on
  hover, menus and the full-screen viewer enter/exit, the outline appears/disappears, and
  programmatic jumps glide; marker reveal, block insert/replace and table/chart internals stay
  instant in Phase 1.
- All motion logic stays in `internal/shell`, preserving the UI-generation boundary. A MyGo
  motion API change is confined to a few style calls and `motion.go`.
- Roughly a handful of small style edits plus one small scroll-motion module and new Tester
  tests; no projection/parser regression surface.
- Known visible limitation: because `Apply` rebuilds unkeyed block elements and every
  replacement element, any hover transition on controls inside a table/diagram block resets
  when a source/selection change rebuilds the block; motion state inside the editor content
  needs Phase 2 identity work. Marker reveal remains binary by design.
- Sidebar hide keeps its one-shot editor column jump; if this reads poorly in real windows,
  persistent-width animation is a Phase 2 experiment with a reflow-cost decision, not a
  Phase 1 patch.

## Alternatives considered

- **No app-level motion (rely on MyGo defaults only).** Rejected: no editor chrome uses
  MyGo's motion API today, so nothing would change.
- **Animate everything at once, including marker reveal, block height and table expand/collapse.**
  Rejected for Phase 1: replacement elements are recreated every `Apply`, block elements are
  unkeyed, and per-frame layout of the text column risks caret/reveal/IME instability and
  performance regressions. Needs Phase 2 identity or upstream support.
- **Drive reveal fades by calling `Apply` each animation frame.** Rejected: reparse/replace/
  layout churn, IME interference and wasted frame budget; animation must not be on the editing
  critical path.
- **Animate sidebar width and table grid heights with `Transition`/`Size`.** Rejected for
  Phase 1: relayouts the editor every frame, may fight caret reveal and measurement, and
  changes the target geometry during interaction; paint-only sidebar Enter/Exit is safer.
- **Add a web CSS/JS animation layer or fork MyGo for motion.** Rejected: violates native-UI
  and no-fork-without-upstream-limitation rules; Phase 1 needs neither. Revisit an upstream
  per-replacement transition or persistent replacement-element API only with a concrete
  blocker.
- **Use `ui.Timeline` for coordinated sequences/staggers.** Deferred: most Phase 1 feedback is
  single-property, interruptible state; transitions and springs retarget more naturally. A
  timeline fits only delayed/sequenced effects, which are not needed now.

## Open questions / risks

- **Resolved in Phase 1:** smooth scroll through `State.SetScrollY` cooperated with editor
  scroll tracking/reveal and `ui.Tester` geometry (`TestMotionProgrammaticScroll`,
  `TestMotionScrollCancelRetargetReduced`, `TestMotionScrollCancelsOnComposition`,
  `TestMotionJumpToSelectionGlides`); target semantics reuse
  `ScrollTo`/`ScrollCursorCenter`, and input/IME cancels the glide.
- **Resolved in Phase 1:** menu/overlay Enter/Exit and outline Enter/Exit work in headless
  `ui.Tester`; exiting elements are ignored by accessibility and existing outline/anchor
  tests advance to settled geometry.
- **Partly resolved:** `Menu.Style` applies to the shell's in-window menus and menu actions
  stay synchronous (`TestMotionMenuActionsStayImmediate`); real-window menu appearance and
  system-menu behavior still need the manual pass.
- Phase 2 keyed blocks: content closures currently capture `Apply`-time values; converting
  table/cell activation, Mermaid, math, image and HTML blocks to reactive descriptors may be
  invasive. Keep it out of Phase 1; require its own ADR/spike if pursued.
- MyGo beta motion API may shift across pin bumps; keeping tokens and calls in the shell
  limits the repair surface. Re-check before any MyGo version bump.
- Real desktop reduced-motion detection on Linux/Windows/macOS and the visual restraint of
  the chosen timings need manual confirmation; screenshots/recordings from Linux are manual
  evidence, not automated proof.

## Amendment (2026-12-23, ADR 0041): tabbed sidebar and unified Sidebar switch

- The status switch styles and 220 DIP sidebar column are now `sidebarToggle` and the tabbed
  `sidebarPane` (MyGo `ui.Tabs`/`ui.TabPanels` with Outline/Files panels). The same hover and
  checked transitions, paint-only Enter/Exit on the sidebar, and outline click/keyboard scroll
  behavior apply; the outline panel keeps its own right border and scroll look. The motion
  tests (`TestMotionHoverTransition`) now target the `Sidebar` switch. No motion tokens or
  behavior changed.
