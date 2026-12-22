# Project State — Canonical Snapshot

> This file is the durable handoff point between sessions. Keep it concise, factual and current.
> Update it at the end of every meaningful work session.

## Identity

- Project: Native Source-First Markdown editor (working title TBD; binary `paper`)
- Product model: Typora-style Live Preview; Markdown source is the only authoritative document.
- UI platform: **MyGo Native UI, pinned `github.com/egoist/mygo v1.0.0-beta.14`** (1.0 engine).
- Parser: **MyGo `ui/markdown/parser`, wrapped by `internal/markdown`** (ADR 0003).
- Module path: `github.com/gelinpolin/paper` (confirmed 2026-12-13).
- Last verified: 2026-12-22, after the **CI async-test race fix** (loader refresh posted before waking `WaitImages`/`WaitDiagrams`/`WaitMath` in `images.go`/`mermaid.go`/`math.go`; image recheck test drains frame-queued rechecks before rewriting the file; exact Linux `ci.yml` steps pass and image tests pass 100×) plus the 2026-12-21 **binding-read warning fix** (`*.Size().Peek()`, untracked `ctx.Theme()` in `diagramTheme`/`scriptReplacement`; the theme-change effect still tracks `ctx.Theme()`; tests `TestMermaidThemeChangeRendersAgain`/`TestMermaidPaletteOnlyThemeRendersAgain` pass), the **default typography bump** (`documentFontSize = 16` DIP
  for the main editor, table cells and inline math; headings 32/28/24/21/18/16; script ratios
  scaled; regression test `TestDocumentTypographyDefaults`) and the **per-table Expand/Collapse
  full-height option** (`tableExpanded` session state, toolbar/context-menu toggle, vertical wheel
  falls through when expanded, horizontal inner scroll kept; tests `TestTableExpandCollapseOption`,
  `TestTableExpandKeepsHorizontalScroll`) plus the **table ragged-TSV /
  source-preserving paste extension / EOL / selection-routing** batch plus the **second/third editing-round raw-row safety /
  compact-pipeless / task-prefix** and **second shell-round stale-selection / unavailable-clipboard**
  fixes (ADR 0030/0031 amendments) on local `main` (working tree still has uncommitted changes,
  see below). On top of the 2026-12-20 ADR 0030/0031 table work (`<br>`/`<br><br>` line breaks,
  CJK wrap, content-measured heights, 280 DIP grid viewport, rendered-row drag mapping, TSV
  multi-cell Copy/Cut/Paste, source-preserving row/column moves), the 2026-12-21 batches make
  `PasteTableCells` handle ragged grids (missing trailing elements leave source cells untouched;
  explicit `""` clears/writes), materialize short-row missing source cells (`Cell{-1,-1}`) for
  pasted values, align multi-column values, preserve header/delimiter/cell spelling/prefixes/outer
  pipes/extra cells, extend delimiter raw slots with default `---`, and fall back to full outer
  pipes for pipeless appended rows with empty edge cells. The second/third editing round centralizes
  `finalizeRawTableRow` across `MoveTableColumn`, `PasteTableCells`, `ClearTableCells` and
  `InsertTableColumn` (required leading/trailing pipes for empty edge slots, one parser-trimmed
  safe space when content ends in a backslash immediately before a structural pipe; valid full
  rows untouched), adds trailing-backslash safety to `SanitizeCellText` and raw-slot paths,
  rewrites `ClearTableCells` per raw row (returns false with no actual edit), makes
  `InsertTableColumn` raw-slot preserving with raw delimiter insertion when recoverable (fallback
  `formatDelimiter`; `DeleteTableColumn`/`SetTableColumnAlign`/`InsertTableRow` remain canonical
  content syntax), recognizes task-list table prefixes, returns false from `rawTableRowFor` on
  candidate mismatch, keeps compact short-row padding for existing-slot moves, and documents the
  byte-roundtrip exception for finalize-repaired rows. Generated rows and insert-row/insert-column
  preserve LF/CRLF/CR/EOF-no-newline line endings. The second shell round adds
  `tableSelectionValid`/`dropStaleTableSelection` (Apply and every input route drop stale
  selections and fall through to the document), reports `Copy failed: clipboard unavailable`
  without panic on copy/cut without UI context while keeping state, keeps empty/newline-only
  clipboard paste a no-op preserving the live selection without Apply/status changes, and emits
  exactly one context-menu separator when hovering a cell and none otherwise. The final round makes
  `tableSelectionValid` reject Source Code Mode and clears `tableSel` in `ToggleSourceMode` (and
  via `Apply`), so source-mode copy/cut/paste/delete/menu routes act on visible raw source rather
  than old TSV or hidden cells, and exiting does not revive selections; `DeleteTableRow` and
  `DeleteTable` at EOF without trailing newline start at the previous line's text end (or 0 at
  document start), removing the complete prior LF/CRLF/CR ending and target through EOF without
  stray line-ending bytes. Latest gates actually run after the final docs update: `gofmt -l .`
  (no output), `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...`, `go vet ./...`,
  `go mod tidy -diff` (no diff), `git diff --check` (no output), `go test -count=1 ./...` (all
  11 packages ok; editing 0.041s, shell 2.321s), focused `go test -race -count=1
  ./internal/editing ./internal/shell` (editing 1.121s, shell 13.154s) all exit 0. Not
  committed/pushed.
  Prior baseline: after upgrading MyGo to `v1.0.0-beta.14` and completing the editing
  kernel on local `main` (ADR 0005 second amendment, ADR 0029): full inline formatting (15
  combinations of bold/italic/strikethrough/inline code plus `<u>/<ins>` underline), Typora
  official-table shortcut alignment (format, paragraph, edit, view, source mode, hard break),
  `internal/editing/commands.go` source-edit commands (headings, quote, lists, fences, code, link,
  image, underline, clear format, select/delete word, table insertion, hard break) and Source
  Code Mode. Full gates (`gofmt -l .`, `go build ./...`, `go vet ./...`, `env -u DISPLAY go test
  -count=1 ./...`), focused `-race` and `go mod tidy -diff` are clean; changes are committed on
  local `main`. The earlier 2026-12-20 light-theme real-window check confirmed composed
  bold/italic/strikethrough styles, span reveal, combined active-cell styling and the strike
  command; screenshots `docs/images/strikethrough-rendered.png`, `strikethrough-revealed.png`,
  `strikethrough-active-cell.png`, `strikethrough-command.png` and new `docs/images/source-mode.png`
  were captured in this session (see the manual matrix for details). On 2026-12-20 the issue audit
  resolved GitHub #10–#13: #11/#12/#13 acceptance was re-verified on `main`, CJK IME composition
  tests cover a revealed Mermaid block and an active table cell, and M5d Linux real-window checks
  (light/dark via mock settings portal, narrow/large/short windows, click/shield/leave, error
  card, scroll, zoom/full-screen, AT-SPI names) completed with `docs/images/m5d-mermaid-*.png`.
  All four issues were closed on GitHub; no push was made. Prior work: Untie-backed native math rendering (ADR 0028,
  `docs/issues/0015-math-rendering.md`), math selection research
  (`docs/research/MATH_RENDERING_RESEARCH.md`), headless UI CI job, inline HTML script baseline
  (ADR 0027), image revalidation (ADR 0026), table drag/scroll (ADR 0025), Mermaid interaction
  (ADR 0024) and deferred cleanup batch 1 (ADR 0023).

## Latest session — HTML/CSS rendering extension (2026-12-22)

- Added `internal/htmlcss` (pure Go): HTML fragment parser, CSS stylesheet/declaration parser,
  selector matching (tag/class/id/compound/descendant/child/comma), specificity/order cascade
  with inline priority, inheritance, browser-like defaults, px/em/rem/percent resolution, common
  color formats and safe rejection of `expression()`/`javascript:`/`url()`/`@import`.
- `internal/projection`: parses HTML blocks once, collects `<style>` rules document-wide,
  computes styles and emits `HTMLBlock` / `HTMLInline` descriptors. Renderable blocks hide
  source when outside the caret and reveal on touch; style-only blocks never render as content;
  inline HTML with `style` or matched rules renders as a measured native inline object while
  away and reveals ordinary tags/text on touch.
- `internal/shell`: maps computed CSS to native MyGo `ui.Spans`/`ui.RichText` and
  `ui.Column`/`ui.Row` styles (text color/size/weight/style/decoration, inline background/
  padding/radius, block background/width/height/margin/padding/border/radius, flex direction/
  justify/align/gap). No WebView/JavaScript/external CSS/dependency added.
- Tests: `internal/htmlcss/htmlcss_test.go`; `internal/projection/htmlcss_test.go` (A-E);
  `internal/projection/html_inline_test.go`; `internal/shell/htmlcss_test.go` (A-D, F,
  source integrity/Undo-Redo, flex/script safety); `internal/shell/html_inline_test.go`.
  Old raw-HTML-block tests updated to the new projection contract (doctype stays source).
- Verification executed: `gofmt -l .` (no output), `go build ./...`, `go vet ./...`,
  `go test -count=1 ./...` (all 12 packages ok), `go test -race -count=1 ./internal/htmlcss
  ./internal/projection ./internal/shell` (all ok). ADR 0032 records the decision.
- Limits: no pseudo/media/attribute/sibling selectors, external CSS, full CSS grid/flex engine,
  `font-family`, `!important` priority, inline border/width/height/flex, or wrapping inline
  styled objects; percentage spacing/radius resolves against editor content width.
- Issue #14 follow-up fixed three review defects: HTML block height double-counting, inline
  HTML CSS forcing 16px/400 instead of inheriting heading/strong context, and `<pre>` whitespace/
  newline collapsing. Regression tests added in `internal/shell/html_issue14_test.go`,
  `internal/shell/html_internal_test.go` and `internal/projection/html_inline_test.go`; full
  gates and focused race tests pass; issue left open on GitHub.

## Latest session — interaction motion Phase 1 (ADR 0033, 2026-12-22)

- **Owner approved ADR 0033; Phase 1 is implemented, verified and committed/pushed on `main`.** New
  `internal/shell/motion.go` centralizes the motion tokens and helpers (quick 90 ms, control
  140 ms with 110 ms exit, overlay 160 ms in / 120 ms exit, scroll 180 ms) and the cancellable
  `scrollToLine`/`scrollCursorCenter`/`animateScroll`/`cancelScrollMotion` helpers.
- **Shell chrome, overlays, menus and scroll:** hover/checked paint transitions added to
  `outlineToggle`, outline rows, `tableTool`/`tableToolMuted`, row/column grips, column
  resize and `diagramControlButtonStyle`; shared Enter/Exit menu style through `menuMotion`
  on editor, cell, cell-editor and table menus; full-screen Mermaid viewer backdrop fade and
  panel fade+scale through `DialogBase`; outline sidebar Enter/Exit fade+8 DIP slide; outline
  click/repeat click, anchor links and `JumpToSelection` glide via one `ui.Animated` writing
  only `State.SetScrollY` on the frame clock; any wheel/pointer/key/text/command input, cell
  input or menu press cancels the glide; IME composition (`State.Composing()`) also cancels
  it; reduced motion makes scroll and modal scale land at once; nothing calls `Apply`/parse
  from an animation.
- **Tests:** new `internal/shell/motion_internal_test.go` (hover paint/ease/rest with no
  bindings or layout, table and diagram control hover, outline Enter/Exit, full-screen modal
  Enter/Exit, modal reduced-motion scale, programmatic scroll mid/land, wheel cancel, retarget,
  reduced-motion jump, IME cancellation, `JumpToSelection` glide, immediate menu edits, with
  source/version/selection invariants) and `motion_ext_test.go` (`settleMotion` helper);
  existing outline/anchor tests advance to settled motion before asserting final geometry.
- **Constraints unchanged/documented:** `SetReplacements` drops replacement elements and
  `SetBlocks` drops unkeyed block elements on every `Apply`; in-content motion (marker reveal
  fade, block enter/exit, Mermaid zoom easing, loading crossfades, table height, task micro
  feedback) stays deferred to Phase 2 with keyed blocks + reactive content or an upstream MyGo
  API. Marker reveal stays instantaneous.
- **Verification executed (all exit 0):** `gofmt -l .` (no output), `env -u DISPLAY -u
  WAYLAND_DISPLAY go build ./...`, `go vet ./...`, `go test -count=1 ./...` (all 12
  packages ok), `go test -race -count=1 ./internal/shell`, `git diff --check`,
  `go mod tidy -diff` (no diff). Real-window Linux normal/reduced-motion visual check has not
  been run yet (manual matrix row added to `docs/TESTING.md`); macOS/Windows remain manual.
- **Git:** base `2988a0b`; Phase 1 changes committed and pushed to `main/main` on
  2026-12-22; no merge or GitHub Issue touched.

## Latest session — Mermaid viewer usability (ADR 0034, 2026-12-22)

- **Owner request:** "mermaid 放大会遮挡，现在 mermaid 还很难用，完善！对齐 typora". Implemented
  on local `main` (uncommitted working tree; no push/commit).
- **Full-screen viewer:** the picture viewport now fills the whole modal stage instead of the
  fitted-image-size keyhole. `diagramMotion` separates fitted image base (`iw/ih`) from the visible
  viewport (`vw/vh`) and clamps pan to `max(0, (iw*zoom - vw)/2)` per axis. Zoom is pointer-anchored
  via `zoomAt`; plain wheel pans (Shift+wheel horizontal), Ctrl/Cmd+wheel and pinch zoom around the
  pointer, drag pans, double click toggles fit/2x, keyboard +/-/0/arrows operate it, and `Fit`
  recomputes the fitted base from the current stage after resize. Visible reset text is `Fit`
  (accessible name remains `Reset ... zoom`).
- **Inline viewer:** zoom now grows the block height (`fitHeight*zoom`) and width up to the editor
  column through derived `Apply`, so the diagram is never vertically cropped inside a fixed-height
  keyhole; only width beyond the column clips sideways and drags. Ctrl/Cmd+wheel anchors at the
  pointer; pinch supported. Block height, source, selection and undo invariants unchanged.
- **Vector sharpness follow-up:** MyGo rasterizes `ui.Image(*ui.SVG)` at the element's laid-out
  size then applies `Pose`, so pose-only zoom was blurry. `diagramImageRaster` now lays the SVG image
  out at `base*zoom` (reactive `Width`/`Height` driven by `diagramEpoch`) with no pose scale while
  within MyGo's 4096-device-pixel per-side picture cap; past the cap it clamps the layout and
  applies a residual `Pose.Scale`, preserving visual size and never blanking. Tests
  `TestDiagramImageRaster` and `TestMermaidZoomRasterizesVectorAtZoomedSize` cover this (the latter
  checks the zoomed edge stays crisp).
- **Typora-aligned editing:** when the caret/selection is inside a **ready** Mermaid block, the shell
  no longer draws the preview block; the exact fenced source shows in place. Leaving restores the
  cached/ready preview (renders still run while editing). Loading/error cards keep their diagnostic
  card and source-below-card behavior.
- **Tests:** `TestMermaidFullScreenUsesWholeStage`, `TestMermaidFullScreenPanZoomGestures`,
  `TestMermaidFullScreenFitAfterResize`, `TestDiagramMotionZoomAtAnchor`; updated
  `TestMermaidInlineZoomPanAndReset`, `TestMermaidRevealReplacesDiagram` (replaces the old
  shield-while-revealed test), `TestMermaidClickReachesSource`, `TestMermaidKeyboardEntry`,
  `TestMermaidBlockInteractiveFollowsReveal` and `TestMermaidScreenshot`. Headless screenshots
  refreshed: `docs/images/m5-mermaid-fullscreen.png`, `m5-mermaid-fullscreen-zoom.png`,
  `m5-mermaid-inline-zoom.png`, `m5-mermaid-revealed.png`, `m5-mermaid-block.png`,
  `m5-mermaid-dark.png`.
- **Docs:** new `docs/decisions/0034-mermaid-viewer-usability.md` (amends ADR 0018 decision 6 and
  ADR 0024 decisions 1/3/4/5/6); updated USER_MANUAL §3/§6/§11/§17/§19, all-features Mermaid
  section, TESTING Mermaid rows/limits and ROADMAP M5c note.
- **Verification executed after final docs edit:** `gofmt -l .` (no output), `env -u DISPLAY -u
  WAYLAND_DISPLAY go build ./...`, `go vet ./...`, `go test -count=1 ./...` (all 12 packages ok;
  shell 2.423s), `go test -race -count=1 ./internal/shell` (14.501s), `go mod tidy -diff` (no
  diff), `git diff --check` (no output) — all exit 0. Real-window Linux visual/gesture pass is
  still manual; macOS/Windows and physical IME/AT checks remain per-platform manual items.

## Current Status

- Overall phase: **M4 complete; M5 Mermaid preview merged through M5c plus post-M5 Mermaid
  interaction polish; kernel completion, code highlighting, deferred cleanup batch 1, table
  drag/scroll, image revalidation, inline HTML script baseline, Untie-backed math rendering,
  complete inline formatting (15 bold/italic/strikethrough/code combinations plus underline) and
  Typora-aligned shortcuts/Source Code Mode (ADR 0029) are complete on local `main`; the
  ADR 0030/0031 table batch, its 2026-12-21 ragged/EOL/selection-routing amendments, the
  second/third editing-round / second shell-round raw-safety and stale-selection fixes, and the
  final Source Code Mode selection invalidation + EOF-without-newline row/table deletion fixes
  are implemented and verified but still uncommitted.** M5d Linux real-window checks are
  complete; macOS/Windows manual checks and later deferred batches remain.
- Active milestone: post-M5 deferred cleanup + math rendering + complete editing kernel,
  Typora shortcut alignment, table multi-line/auto-height/TSV range clipboard (ADR 0030),
  table row/column move source preservation (ADR 0031), the 2026-12-21 ragged-TSV /
  source-preserving paste / EOL / selection-routing amendments, and the second/third editing-round
  raw-row finalization/compact-pipeless/task-prefix fixes plus second shell-round stale-selection
  and unavailable-clipboard policy, and the final Source Code Mode selection invalidation /
  EOF-delete fixes.
  Untie display/inline math rendering (ADR 0028, issue 0015), Mermaid
  interaction, table drag/scroll, image revalidation, inline script baseline, headless UI CI,
  complete inline formatting (ADR 0005 amendment), Typora shortcuts (ADR 0029), the ADR 0030
  table batch, the ADR 0031 move-spacing fix and the 2026-12-21 amendments/rounds are done; M5d
  Linux real-window checks are complete; remaining deferred items and platform-level manual checks are below.
- GitHub Issues: [#10](https://github.com/gelinpolin/paper/issues/10) (Mermaid M5d),
  [#11](https://github.com/gelinpolin/paper/issues/11) (interactive tables),
  [#12](https://github.com/gelinpolin/paper/issues/12) (modifier-key cell regression) and
  [#13](https://github.com/gelinpolin/paper/issues/13) (active cell raw Markdown) were audited
  against current `main`, their evidence recorded and closed on 2026-12-20. No push was made.
  Local issues `docs/issues/0008-kernel-completion.md` and `docs/issues/0009-deferred-items.md` record
  local work; they were not created on GitHub.
- Branches: `main` contains merged `feat/table-interaction`, `feat/mermaid-preview`,
  `feat/code-syntax-highlighting`, `feat/kernel-completion`, `feat/deferred-items`,
  `feat/mermaid-interaction`, `feat/table-drag-scroll`, `feat/image-revalidation`,
  `feat/inline-html-script`, `ci/headless-ui-tests` and `feat/math-rendering` (merged in
  `2e0a8d4`; feature commit `2e19922`). Local only: no push, PR or remote merge.
- Local Issues: `docs/issues/0015-math-rendering.md` (done),
  `docs/issues/0014-headless-ui-ci.md` (done),
  `docs/issues/0013-inline-html-script.md` (done),
  `docs/issues/0012-image-revalidation.md` (done),
  `docs/issues/0011-table-drag-scroll.md` (done), `docs/issues/0010-mermaid-interaction.md`
  (done), `docs/issues/0009-deferred-items.md` (batch 1 done),
  `docs/issues/0008-kernel-completion.md` and `docs/issues/0007-code-syntax-highlighting.md`
  (resolved locally; not created on GitHub).
- Working tree: **dirty (uncommitted) on `main`** after the ADR 0030 table session, the ADR 0031
  move-spacing follow-up, the 2026-12-21 ragged/EOL/selection-routing fix, the second/third
  editing-round + second shell-round fixes, and the final Source Code Mode selection /
  EOF-without-newline deletion fixes with their final docs sync: source changes in
  `internal/shell/{table.go,table_test.go,table_internal_test.go,table_drag_internal_test.go,input.go,shell.go}`,
  `internal/editing/{table.go,table_test.go,table_move_test.go}`, the preserved owner edit plus
  section-8 updates in `all-features.md`, new/updated
  `docs/decisions/0030-table-multiline-autosize-range-clipboard.md` and
  `docs/decisions/0031-table-move-source-preservation.md` (2026-12-21 amendments including
  second/third-round raw-safety/scope clarifications and final Source Code Mode/EOF-delete
  amendments added), new screenshot
  `docs/images/table-multiline.png`, and updated docs (`PROJECT_STATE`, `ROADMAP`, `HANDOFF`,
  `TESTING`, `USER_MANUAL`, `WORK_LOCK`). Earlier issue-audit/M5d commits remain
  local. Built `paper` binary is ignored (needs rebuild after final code). No commit, push or
  merge was made; GitHub issues #10–#13 remain closed.
- Current work owner: none after this handoff; `docs/WORK_LOCK.md` is free.
## What exists

```text
main.go                      the window, one file from os.Args
internal/markdown/           MyGo parser → byte ranges, delimiters included; no MyGo type escapes
internal/projection/         pure Build(doc, selections, mode) → hidden ranges + heading lines
internal/document/           open/save/edit with per-line line endings; atomic save
internal/editing/            emphasis, copy filter, list indent/table cells, emoji shortcodes and block splitting
internal/mermaid/            Pele 1.13 in goja behind the backend-neutral Engine (ADR 0018)
internal/math/               Untie v0.5.1 behind the backend-neutral Engine, embedded STIX Two Math (ADR 0028)
internal/shell/              the only package importing ui/style/editor.View
internal/boundary/           a test that fails if that boundary is crossed
docs/USER_MANUAL.md          user-facing 100% operation manual + kernel design (2026-12-20)
all-features.md              current-feature demo / regression fixture (launch with ./paper all-features.md)
```

Verified by tests: span precision (fresh parse of every construct, CJK included), byte-exact
round-trip (LF, CRLF, CR, mixed, no final newline, CJK, emoji/ZWJ, combining marks), atomic save,
one-step undo with selection restoration, invisible-marker caret stepping, and span-by-span
reveal. `go build ./...`, `go vet ./...`, `go test ./...`, `gofmt -l .` are clean.

## Confirmed Decisions

1. Markdown source is the single source of truth (ADR 0001).
2. Typora-style Live Preview, not a canonical rich-text model (ADR 0001, `docs/PRODUCT.md`).
3. MyGo Native UI is the platform; the current pin is `v1.0.0-beta.14` (M0 started at
   `v1.0.0-beta.12`), the product baseline waits for `v1.0.0` (ADR 0002 verification section).
4. Only the app shell may import `ui`, `style` or `editor.View`; `markdown`, `projection`,
   `document` and `editing` stay independent of the UI generation (ARCHITECTURE §3, enforced by
   `internal/boundary`).
5. Markdown parsing uses MyGo's source-preserving parser behind a local boundary; Goldmark is not
   a runtime dependency (ADR 0003).
6. Inline syntax reveals span by span; line and block reveal were implemented and rejected
   (ADR 0004). Inline faces come from a Markdown language's tokens fed by the projection
   (ADR 0005).
7. Canonical coordinate is the UTF-8 byte offset; the only other coordinate the app owns is the
   line index (ARCHITECTURE §4).
8. **Mermaid preview is derived and replaceable** (ADR 0018): fenced `mermaid` blocks render through
   `internal/mermaid` (Pele 1.13 in goja) to SVG drawn natively by MyGo; source is never rewritten;
   the shell sees only the backend-neutral `Engine` contract.
9. **Math rendering uses Untie core behind a backend-neutral boundary** (ADR 0028): display and
   inline TeX formulas render from Untie's display list directly through MyGo `Painter`/`Path`
   with an embedded unmodified STIX Two Math font (SIL OFL 1.1); `internal/math` is the only
   Untie importer and exposes no MyGo types. Formula bytes remain source; table cells stay source;
   selections reveal source; failed/loading formulas show editable source.
10. **Inline faces compose through MyGo token styles** (ADR 0005 second amendment, ADR 0029):
    projection runs carry a `Style` bitmask (`Bold`, `Italic`, `Strikethrough`, `Code`,
    `Underline`); `resolveRuns` unions every covering face (including code) so all 15 non-underline
    combinations and underline draw together where slots permit. The shell maps each non-underline
    combination to a dedicated token kind and `editorTheme` flags (prose `Palette.Text`, code
    colour + `monospace` + matching flags; `TokenDeleted` keeps diff red); fenced-code syntax
    tokens are remapped by `codeTokenKind` into a category palette. `<u>/<ins>` uses the single
    spare `TokenInvalid` underline slot; because MyGo has only 25 token kinds, underline combined
    with other faces renders underline only. `internal/editing/commands.go` holds the source-edit
    commands and Typora shortcuts are intercepted in `App.handleShortcutKey`/`ui.Shortcut`
    (`docs/decisions/0029-typora-shortcuts.md`); Source Code Mode is a derived flag that clears
    projection without editing source. Source markers stay in the buffer and hide/reveal span by
    span.
11. **Tables render multi-line wrapped cells and support TSV range clipboard** (ADR 0030 and
    2026-12-21 amendments): inactive cells decode canonical `<br>` outside code spans like the
    active cell, project all local lines and soft-wrap at the derived column width; rows have a
    28 DIP minimum and natural height; the table block is measured from content (initial estimate
    rows×28+38) with a 280 DIP grid viewport and fixed toolbar; `bumpTableLayout` and active-cell
    sync call `editor.Relayout()` so content below moves; row drags resolve the target from
    rendered cell bounds. Multi-cell selections copy/cut/paste TSV: missing ragged elements leave
    source cells untouched, explicit `""` clears/writes, short-row missing source cells
    materialize with standard single-space padding when targeted, column extension uses the
    widest grid row, existing header/delimiter/cell spelling and extra source cells stay raw, and
    only an exact 1x1 clipboard grid fills a multi-cell selection. `finalizeRawTableRow` adds only
    required leading/trailing pipes for empty edge slots and a safe space when a slot ends in a
    backslash before a structural pipe; `SanitizeCellText` appends the same safe trailing space;
    `ClearTableCells` rewrites raw rows and returns false when nothing changes. `tableSelectionValid`
    requires version match, valid parsed table index and no active cell; `Apply` and every input
    route drop stale selections so stale commands fall through to the normal document editor.
    Empty/newline-only clipboard paste is a no-op that preserves the live selection, unavailable
    clipboards report `Copy failed: clipboard unavailable` / `Paste failed: clipboard unavailable`
    without panicking, and the table selection menu has exactly one separator with hover and none
    without. Source Code Mode invalidates table selections (`tableSelectionValid` rejects
    `sourceMode`; `ToggleSourceMode` clears `tableSel`; `Apply` drops invalid selections), and
    source-mode copy/cut/paste/delete/menu routes act on visible raw source rather than old TSV or
    hidden table cells; exiting does not revive the selection. One transaction/undo for normal
    edits.
12. **Table row/column moves preserve source spelling** (ADR 0031 and 2026-12-21 amendments):
    column moves scan raw rows mirroring parser pipe rules and move trimmed cell content between
    positional slots while keeping left/right padding, empty-cell fill, per-row outer pipes,
    delimiter dash/alignment spelling and quote/list/task-list prefixes; parser cell ranges select
    the row prefix candidate, and a candidate mismatch falls back safely instead of using
    unvalidated slots. Row moves preserve raw line text and positional line-ending bytes
    (LF/CRLF/CR/mixed, EOF without final newline). `InsertTableRow`, `InsertTableColumn` and
    `PasteTableCells` appended rows also preserve the detected line ending; `PasteTableCells`
    uses raw delimiter/header slot extension, and `InsertTableColumn` now inserts raw slots and
    preserves existing delimiter spelling when raw-recoverable (fallback `formatDelimiter`).
    Short-row moves keep padding untouched unless a new separator is materialized, where only
    that row gets standard single-space padding; `DeleteTableColumn`/`SetTableColumnAlign` and
    generated `InsertTableRow` rows still generate canonical content syntax while preserving
    prefix/outer-pipe style. A row repaired by `finalizeRawTableRow` (added pipe or backslash safe
    space) preserves structure/values on reverse move, not necessarily bytes; valid/padded rows
    and existing-slot moves remain byte-exact. At EOF without a trailing line ending,
    `DeleteTableRow`/`DeleteTable` start at the previous line's text end (or 0 at document start),
    removing the complete prior LF/CRLF/CR ending and target through EOF while keeping preceding
    text intact without orphan line-ending bytes; non-EOF deletion is unchanged.

## Acceptance status for issue #1

| AC | Status |
|---|---|
| AC-1 build, pin, vet, gofmt | done |
| AC-2 parse → project, boundary kept | done (`internal/boundary` enforces it) |
| AC-3 span precision, CJK, incomplete input | done |
| AC-4 no second document model | done (`TestApplyRebuildsFromSource`, `TestRebuildIsIdentical`) |
| AC-5 byte-exact persistence, endings kept | done |
| AC-6 reveal decision recorded | done (ADR 0004 + `TestRevealModes`) |
| AC-7 caret/selection around hidden markers | done; the hidden-line sub-case cannot arise in M0 (no blocks) |
| AC-8 one undo step, selection restored | done |
| AC-9 CJK IME, manual | done — human check 2026-12-13, no dropped characters |
| AC-10 copy semantics recorded | done (ADR 0004, `TestCopyCarriesSourceMarkers`) |
| AC-11 scope guard | kept: no tables, images, blocks, settings or custom text editing |

## Acceptance status for issue #2 (M1a)

| AC | Status |
|---|---|
| AC-1 runs in source bytes | done (`TestRuns`, `TestRunsDoNotDependOnReveal`, `TestTokenEndSurvivesHiddenMarkers`) |
| AC-2 language + pure tokenizer | done (`TestTokenRuns`, `TestLineRuns`) |
| AC-3 bold/italic/code faces | done, screenshot `docs/images/m1a-faces.png` |
| AC-4 faces steady across reveal | done (`TestRunsDoNotDependOnReveal`) |
| AC-5 links | done — inline, titled, reference, autolink, mail and bare-URL links all open; definitions are hidden (ADR 0010) (`TestSection10LinksOpen`); the word-level definition highlight is off; Ctrl+hover fills the link and names it. Review also found and fixed a Cmd+C panic on a definition line (`TestCopyDefinitionLine`, `TestRenderedTextNeverPanics`) |
| AC-6 external change guard | done (table test in `internal/document`); `CanSave` refuses a changed file and never overwrites it |
| AC-7 status + reload | **scope reduced by the owner**: the Ctrl+Shift+R shortcut and the "Opening …" status were removed. The save-refusal status remains; the reload half of this AC is waived. |
| AC-8 regression | done: build, vet, gofmt, all tests clean; no new direct dependency |

## Fix for issue #9 (recovery keeper data race)

| Check | Status |
|---|---|
| race on `wrote`/`writtenVersion` | fixed with one mutex covering the state and the save/remove sequence (`TestKeeperDiscardRace`) |
| Discard vs in-flight write | fixed; `Discard` waits and no sidecar survives (`TestDiscardWaitsForInflightWrite`) |
| Stop lifecycle | fixed; safe before Start, repeated, concurrent, and waits for a write (`TestStopBeforeStart`, `TestStopWaitsForInflightWrite`, `TestConcurrentStops`) |
| keeper error path | `OnError` documented as keeper-goroutine; `main.go` marshals through `Window.Update` |
| regression | build, vet, gofmt, full suite and `go test -race ./...` clean; no new dependency |

Not verified by hand: the crash-recovery check (kill the app with unsaved edits, reopen) and the
real OS Ctrl+click path. Unit and integration tests cover the code paths. A normal close now saves
the edits instead of leaving a recovery copy; the owner's 2026-12-13 test found the old behavior
(reopen showed the cache while the file was unchanged) and `finish` is the fix.

## Markdown kernel K1 — block structure

Status: merged 2026-12-13 (`1f3cd79`); reviewed (Approve).

| Check | Status |
|---|---|
| block quotes | `Quote` nodes with exact `>` prefixes; hidden outside, revealed for the quote block; a continuous 4 DIP left border per nesting level (ADR 0011); all lines of one quote share the bar x, list-item continuations included |
| nested lists | unordered nesting keeps bullets; ordered numbers stay source; indentation preserved |
| task items | a real interactive 14×14 check box in a 20 DIP cell; clicking the cell toggles `[ ]`/`[x]` in the source as one undo step, `[X]` counts as checked; ordered tasks keep `1.` and replace only the box (ADR 0012) |
| setext headings | underline hidden/revealed, heading style kept; distinct from `---` rules |
| thematic breaks | `***`/`---`/`___` become a 17 DIP rule block; source hides/reveals |
| CRLF | `LineTextEnd` treats a trailing `\r` as line ending for setext, tasks, ATX closing hashes and definitions |
| overlap | whole-line markers win over contained bullet/task/quote markers (`- ***`, `- [ ] ***`, `> ***`) |
| corpus | `all-features.md` parses/projects; constructs found; markers in source; no overlap; bytes unchanged |
| regression | full suite and `go test -race ./...` clean; no new dependency; boundary holds |

Visual limits: quote text is not muted (`editor.Font` has no colour); a soft-wrapped quote line
paints its border on the source line's first row only, because MyGo 1.0's `wrapIndent` reads
leading spaces of the displayed text and a replacement displays an object character (pinned by
`TestSoftWrappedQuoteBorderPinsMyGoLimit`, ADR 0011). A column-0 quote's wrapped rows start at the
bar's column; an indented or list quote's wrapped rows start at the line's left, inside the
border. Lazy continuation lines, and a four-space line inside a list item whose `>` is literal
content, have no bar; a rule inside a quote has none either. A quote starting a task item is not
width-padded on its continuation lines (its bar is 20 DIPs off, the check-box cell's width). The
rule block is 17 DIP. A definition on a list item's first line
(`- [a]: /x`) is not detected; a fence/table as an item's first block loses that item's bullet/box
because the whole-line marker wins (documented behavior). ADR 0007/0010/0011/0012 record the
copy/reveal/definition and quote/task rules. Screenshots (headless `ui.Tester`):
`docs/images/markdown-kernel-k1.png` (pre-Typora K1, text bars and glyphs) and
`docs/images/typora-quote-task.png` (the border and real check boxes).

## Markdown kernel K2a — block images

Status: merged 2026-12-14 (`777d208`); reviewed (code approved; the review items were an ADR
addendum and a reproducible screenshot).

| Check | Status |
|---|---|
| image node | exact range, decoded alt, destination and title; no MyGo type escapes (`internal/markdown/image.go`) |
| block candidate | one-line paragraph with only one image, or one link wrapping only that image; leading spaces allowed; inline/multi-line/quote/list/heading/table images stay source |
| projection | hidden whole line plus `projection.Image`; line-granular reveal; source unchanged; no overlap with rules/tables/quotes/tasks |
| resolution | relative to the document directory; absolute paths; `data:` base64; local PNG/JPEG/GIF; missing/unreadable/remote/no-doc-path placeholders with alt; no network |
| loader | one worker off the UI thread, cache by resolved identity, one coalesced `Context.Post` refresh, failures cached; no frame reads/decodes; closed on window cleanup |
| render | centered `ui.Image` at bitmap size, max 640 DIPs, aspect preserved, 96 DIP placeholder, non-interactive so a click reveals the source line |
| tests | generated PNG/JPEG/data/missing/CJK, off-UI blocking decoder, decode-once cache, aspect/symmetry pixels, reveal/click-through, CRLF/last-line, screenshot |
| docs | ADR 0013, this snapshot, `docs/images/k2-image.png` |

Limits: an image title is not shown (the fixture's hover-title is K2b); a picture wider than a
narrow window is clipped, not re-fit; inline images mixed with text remain source; reference-style
images are promoted like inline ones; percent-encoded local paths are not decoded; the cache is
process-lifetime and keyed by destination (an overwritten file needs a restart); a linked image's
destination is recorded but clicking the picture does not open it; very large images decode at full
size. See ADR 0013.

## Markdown kernel K2b — inline HTML, comments, hard breaks, entities

Status: merged 2026-12-14 (`af43737`); reviewed (Request changes on autolink entities and the
source-only context, fixed; re-review Approve).

| Check | Status |
|---|---|
| inline HTML | tags hide/reveal and their text shows (`<kbd>Ctrl</kbd>` → `Ctrl`); `<img>/<br>/<hr>/<input>/media/script/style/textarea/title/svg` stay source |
| embedded context | a source-only element (`svg`, `picture`, `object`, `video`, …) keeps its whole subtree source; formatting after the matching close hides again |
| comments | inline and block comments are invisible; a block comment after a list/task/quote prefix keeps that marker; comments inside raw HTML blocks stay source |
| raw HTML blocks | `<div>`, `<details>/<summary>`, block `<img>` stay source; no centering or folding (explicit native-UI limit) |
| hard breaks | two trailing spaces or `\` hide the marker, reveal at the caret, keep the source newline; soft breaks untouched; CRLF/CR/EOF |
| entities | parser-decoded text shows (`&amp;` → `&`), source reveals at the caret; autolink labels stay raw (`&amp;` is not decoded into the URL); escaped and line-ending entities stay source |
| projection/copy | spans/line reveal, no overlaps with images/quotes/tasks/rules; rendered copy filters the markers, source copy unchanged |
| tests/docs | table and corpus tests, `ui.Tester` layout, screenshot `docs/images/k2b-html.png`, ADR 0014 |

Limits: `<mark>` has no highlight and `<sup>/<sub>` sit on the baseline; raw `<div align=center>`
is not centered and `<details>` does not fold; HTML `<img>` stays source (Markdown images are the
only image path); inline `<br>/<hr>/<input>/media` stay source; optional-end HTML elements may keep
the source-only context longer than expected; entities in table cells stay source at rest; a
comment on a list/quote line copies with the marker joined in rendered copy. See ADR 0014.

## M2 — outline and find/replace

Status: merged 2026-12-14 (`1f47b3d`); reviewed (three rounds: label masking, bare links,
hide-focus; final Approve).

| Check | Status |
|---|---|
| outline | 220 DIP sidebar, ATX/setext/CJK headings, level indentation, empty note; hidden by default; status switch + Ctrl+Shift+1 (macOS Cmd+Ctrl+1) + Ctrl/Cmd+Shift+L |
| labels | derived from the parsed heading nodes: marker ranges masked, image Alt, entities decoded, bare URLs/emails kept; empty fallback `(empty heading)`; no source writes |
| navigation | click scrolls the heading to the top, highlights it, keeps the caret/selection/buffer/modified state, focuses the editor; keyboard browsing keeps the sidebar focused; hide returns the keyboard |
| update | one reactive frame after typing/add/remove/setext↔ATX/level/CJK; line-keyed selection |
| find/replace | editor's built-in Cmd+F/Cmd+Alt+F (Ctrl+H fallback); query/matches, one replace, Replace All, one undo, Escape closes/refocuses |
| tests/docs | outline/find/layout/narrow/keyboard/platform tests; screenshot `docs/images/m2-outline.png`; ADR 0015 |

Limits: repeat-clicking the already-selected row after a manual scroll does not scroll again
(MyGo's equal-signal guard); rows are keyed by line, so structural edits can move the remembered
choice; visibility is session-only; rows are visually indented but flat for assistive technology;
hiding while the find bar is open focuses the editor (the next keys edit the document); at very
narrow widths the filename/Ln/Col elide to zero and only the switch remains. See ADR 0015.

## M3 — correctness, fuzz and performance

Status: merged 2026-12-14 (`524b889`); reviewed (Approve; the reviewer independently reproduced the
five fixes and the projection digests).

| Check | Status |
|---|---|
| fuzz/property | `FuzzParse`/`FuzzProjection` plus seed tests and `testdata` crashers; source, ranges, lines, replacement order/non-overlap, descriptors, all reveal modes |
| corpus/seeds | `all-features.md`, rules/setext/fences/tables/quotes/tasks/images/HTML/comments/hard breaks/entities/links/autolinks/CJK/CRLF/CR/NUL/invalid UTF-8/unclosed |
| bugs fixed | setext/ATX classification, empty-quote End, lone-CR line model, lone-CR definition line ending, quadratic definitions and projection runs |
| performance | 1 MB Parse 42.8 ms / 86.6 MB / 128,938 allocs; Build 9.25 ms / 15.6 MB / 219 allocs; roughly 14–22× parse and 10–13× build faster than the base |
| large document | deterministic 1 MB parse+project invariant test, no wall-clock assertion |
| incremental | measured and **deferred** (ADR 0016); full parse stays until cache/version-guard work |
| docs | ADR 0016 with method, numbers, bugs, limits and revisit conditions |

Limits: fuzz caps 512 KB parse / 64 KB projection (1 MB covered once); fuzz checks paper invariants,
not CommonMark conformance (MyGo owns the grammar); the generator is synthetic; Parse still
allocates ~86 MB per 1 MB document; multi-line reference definitions hide only their first line;
nested empty quotes can leave the outer bar in span mode; benchmark numbers are machine-specific.

## M4 — advanced audit, clipboard, accessibility, recovery, CI

Status: merged 2026-12-14 (`afa70fa`, `64ad9f8`); reviewed (M4 audit Approve; clipboard fixes
Request changes on the coalescing proof/table endings, then Approve).

| Check | Status |
|---|---|
| cache/async | no projection/layout cache; the image loader caches by resolved path/data digest and its coalesced post refreshes the latest source; held-decode moved/deleted/destination-changed and one-refresh tests |
| rich clipboard | whole table copies as TSV (header/body, tabs, rows, CRLF/CR, empty/CJK cells, prefix excluded); partial selection keeps source; Cmd+Shift+C byte-exact; block image keeps Markdown syntax |
| accessibility | outline tree named "Outline", rows carry levels 1–6; task names include their text and state; image alt; find bar fields/buttons; tests |
| recovery fault | keeper write/clear failures, store failure, corrupt/stale copy, removed-file clean-exit refusal; no sleeps/permission tricks |
| CI/manual | `.github/workflows/ci.yml` pure-package matrix (Ubuntu/macOS/Windows, Linux race); `docs/TESTING.md` full UI matrix and commands |
| docs | ADR 0017 (no cache, image async, clipboard/a11y/recovery, remaining M4) |

Limits at M4 time: math and Mermaid stayed source (ADR 0017); Mermaid moved to M5 and math
landed post-M5 in ADR 0028. Raw HTML blocks, image title and narrow-window clipping remain as
ADR 0013/0014; the app's copy uses the LF buffer snapshot, so
CRLF/CR file copy is LF-normalized; task names repeat for identical text/state; the shell/UI suite
is manual because a headless CI runner is not a desktop; the real Ctrl+click, IME, OS clipboard,
crash recovery and accessibility checks remain human.

## Acceptance status for issue #3 (M1b)

| AC | Status |
|---|---|
| AC-1 drawn bullet, task item untouched | done (`TestBullets`, `TestBulletTextReachesEditor`) |
| AC-2 ordered markers untouched | done (`TestMarkers` ordered case, `TestBullets`) |
| AC-3 reveal | done (`TestBulletReveals`) |
| AC-4 buffer unchanged by a shorter text | done (projection never edits; `TestApplyRebuildsFromSource`) |
| AC-5 regression | done: build, vet, gofmt, full suite |
| AC-6 screenshot | done, `docs/images/m1b-lists.png` |

## Acceptance status for issue #5 (M1d)

| AC | Status |
|---|---|
| AC-1 store | done — `TestStoreRoundTrip`: atomic write, file 0600, directory 0700, read back |
| AC-2 stamp | done — `TestMatches` (changed size and a removed file both stop matching) |
| AC-3 keeper | done — `TestKeeperWritesAndClears`: writes after the quiet period, clears when saved |
| AC-4 restore | done — `TestRestore`: matching copy loads as an unsaved edit, stale copy is refused |
| AC-5 save discards | done — `App.Save` calls the keeper's `Discard` |
| AC-6 file untouched | done — `TestKeeperWritesAndClears` asserts the .md bytes stay as they were |
| AC-7 regression | done: full suite, boundary test holds (`recovery` imports only `editor`) |
| clean exit | done — `finish` saves unsaved edits on a normal close and drops the copy; a crash keeps it (`TestFinishSavesAndDiscardsOnCleanExit`, `TestFinishKeepsCopyWhenSaveIsRefused`) |

## M2b — tables (issue #8)

| Check | Status |
|---|---|
| table recorded with rows, header, aligns | done (`TestTableNode`) |
| whole block hidden, grid returned | done (`TestTableHidesAndReveals`) |
| one block per table, buffer unchanged | done (`TestTableRendersAsBlock`) |
| height matches the drawn rows | measured 89 DIP at a 92 estimate after dropping the cells' `Width(0)` |
| screenshot | `docs/images/m2b-table.png` |

## Table interaction (owner request, 2026-12-15)

Status: implemented on `feat/table-interaction`; ADR 0019, active-cell editor in ADR 0020 (issue #13).

| Check | Status |
|---|---|
| click a cell edits it in place | done; block stays installed, grid not replaced by source (`TestTableClickKeepsGridAndEditsOneCell`, `TestTableAtDocumentStartGridAndTypingEntersCell`) |
| cell source sync | embedded cell editor writes its text to the cell's UTF-8 byte range through `document.Replace`; `|` escaped as `\|`, line breaks as `<br>`; tested CJK and pipe (`TestTableCellSanitizesPipeAndCJK`) |
| inline rendering | inactive cells use `RichText` spans from the same inline projection (bold/italic/code/entity text), so formatting stays after leaving a cell; the active cell is an embedded MyGo editor with that projection, hiding markers and styling runs (`TestTableRendersInlineMarkdownInInactiveCells`, `TestCellSpansRenderInlineStyles`, `TestActiveCellShowsInlineProjection`, ADR 0020) |
| keyboard | Tab/Shift+Tab; Tab on last cell adds a row; Enter goes down / adds a row at the end; Shift+Enter inserts `<br>`; Cmd/Ctrl+Enter adds a row; Cmd/Ctrl+Shift+Backspace deletes a row; Escape returns to the editor; Cmd/Ctrl+Z and Shift+Cmd/Ctrl+Z use the buffer and resync the field |
| toolbar / menu | toolbar above table: Add row, Add column, Delete row, Delete column; right-click via editor context menu: insert row above/below, column left/right, delete row/column/table, alignment submenu; alignment rewrites only the delimiter row and renders via `TextAlign` |
| boundary / keyboard entry | table boundary caret keeps the grid; typing at a rendered boundary opens the cell; Up/Down from the adjacent line enters the first/last row; a selection strictly inside still reveals source |
| modifier keys / focus | Shift/Ctrl (and their modified keys) stay in the focused cell; only Escape, a pointer press, switching cells, or an editor key event after focus escaped leave it (`TestTableModifierKeysStayInCell`, `TestTableFocusLeavesToOutlineEndsCell`, issue #12) |
| shortcuts / paste / save | Cmd/Ctrl+B edits the cell, not the hidden editor selection; pasted line breaks become `<br>`; Save flushes the field first; platform Edit commands and cell-menu Cut/Copy/Paste/Select All sync immediately (`TestTableBoldShortcutEditsCellNotEditor`, `TestTablePasteNewlinesBecomeBreaks`, `TestTablePlatformEditCommandsSyncCell`, `TestSaveFlushesActiveCell`) |
| menus / spelling | active-cell pointer menu acts on the cell; a press outside ends the cell with document focus and the document menu, keeping an other-cell hover target; untouched `\|`/`\\|` runs, alternate `<br>` spellings and code-span bytes survive edits (`TestTableActiveCellContextMenuActsOnCell`, `TestTableRightClickOutsideActiveCellUsesDocumentMenu`, `TestTableRightClickAnotherCellKeepsTableMenu`, `TestCellSourceSpellingRoundTrip`, `TestActiveCellKeepsSourceSpelling`) |
| end boundary / stale menus | typing at a table end without a trailing newline edits the last cell; an old hover no longer offers table commands on plain text after table deletion (`TestTableEndBoundaryTypingUsesLastCell`, `TestTableStaleHoverDoesNotOfferTableMenuOnText`) |
| source edits | multiple edits in one `Buffer.Transact`; generated rows preserve header prefix/outer pipes; deleting a table takes its trailing blank separator |
| tests | editing, markdown, projection and shell tests as listed above; `go test ./... -count=1`, `-race`; screenshot `docs/images/table-interaction.png` (active cell shows bold + code rendered) |
| limits | cell-local projection parses a cell in isolation (document reference definitions are not resolved while editing); the main editor menu is a local mirror of pinned MyGo's default menu for active-cell dispatch; no drag reorder/resize, multi-cell selection deletion, or inner table scrolling; toolbar is always visible (no hover-only handles) |

## M2a — fenced code blocks (issue #7)

| Check | Status |
|---|---|
| fenced block node with language and inner range | done (`TestCodeBlockNode`) |
| both fences hidden, code lines named | done (`TestCodeBlockFences`) |
| code in a monospace face, buffer unchanged | done (`TestFencedCodeBlock`) |
| reveal when the caret is inside | done |
| indented code untouched, no Markdown inside a fence | done |
| screenshot | `docs/images/m2a-code-block.png` |

## Code syntax highlighting (ADR 0021, docs/issues/0007)

Status: implemented on `feat/code-syntax-highlighting`; independent verifier review requested
changes, which were addressed, then approved; merged into local `main` via
`feat/kernel-completion` (ADR 0022 extends it with a bounded token cache and code background).
GitHub Issue not created.

| Check | Status |
|---|---|
| Node.CodeLines source offsets without copying code bytes | done (`TestCodeLinesOffsets`, `TestCodeLinesPaddedTabFallback`) |
| shell tokenizes known fence languages via MyGo syntax; aliases/case/info first word | done (`TestCodeTokenKinds`, `TestCodeHighlightLanguageChoice`) |
| container prefixes, CJK/emoji byte offsets, blank-line override | done (`TestCodeHighlightContainersAndCJK`, `TestCodeHighlightBlankLineOverride`) |
| multi-line tokenizer state, open fences, separate blocks | done (`TestCodeHighlightMultiLineState`, `TestCodeHighlightOpenFence`) |
| malformed UTF-8, NULs, long lines, bad language bytes | done (`TestCodeHighlightMalformedInput`) |
| CRLF/CR normalized snapshot with exact bytes kept | done (`TestCodeHighlightNormalizedLineEndings`, `TestCodeSyntaxHighlightKeepsExactBytes`) |
| theme-colored render, language edit/undo, reveal colors | done (`TestCodeSyntaxHighlightRendersColors`, `TestCodeSyntaxHighlightFollowsEditAndUndo`, `TestCodeSyntaxHighlightVisibleWhileRevealed`) |
| unknown/empty/Mermaid/indented/padded-tab stay plain | done (`TestCodeHighlightLanguageChoice`, `TestCodeHighlightPaddedTabStaysPlain`) |
| fixture corpus and fence lines stay uncolored | done (`TestCodeHighlightCorpus`) |
| screenshot / benchmark | `docs/images/code-syntax-highlighting.png`; `BenchmarkCodeLineTokens1MB`: 26.5 ms, 13.87 MB, 68,393 allocs per 1 MB Go code (Ryzen 5 5600) |

Limits: tokenization runs synchronously on first build per changed block; ADR 0022 adds a
bounded per-App LRU cache (64 entries / 32 MiB) that reuses unchanged/moved blocks across
selection/caret `Apply`, plus a `Palette.Surface` code background (Mermaid excluded). Unknown/
indented/padded-tab blocks stay monospace plain; Mermaid keeps its preview; token colors are
MyGo's default editor-theme `TokenKind` colors only (no custom themes or languages outside
MyGo's `ui/syntax`); manual real-window light/dark visual check remains optional.

## Kernel completion (ADR 0022, docs/issues/0008)

Status: implemented on `feat/kernel-completion`; independent verifier review returned Request
changes, all findings were addressed and tested, and the branch was merged into local `main`.
GitHub Issue not created.

| Check | Status |
|---|---|
| bounded code-token cache | done — per-App `codeTokenCache` (64 entries / 32 MiB LRU, language + line prefixes + content SHA-256, offsets excluded, over-budget block not cached); reuse/invalidation/byte/LRU tests (`TestCodeTokenCacheReuseAndInvalidation`, `TestCodeTokenCacheBounded`, `TestCodeTokenCacheSingleBlockOverBudget`, `TestCodeTokenCacheByteBoundEvictsOldest`, `TestCodeTokenCacheLRUOrder`) |
| safe Cmd/Ctrl+Enter block split | done — `editing.SplitBlock` handles paragraph/quote/list/task/ordered/ATX/setext/fenced/open fence, preserves container and heading prefixes, refuses structural markers, closes open fences before paragraph; shell consumes refused key; tests in `split_test.go` (editing + shell) |
| emoji shortcodes | done — typed closing colon converts in prose, literal in code spans/fences; strict boundary tests before/after code and before fences (`TestEmojiShortcodeAtCodeBoundaries`); dead helpers removed |
| heading anchors & outline | done — GitHub-style unique slugs with collision handling (`AnchorLine`), percent/CJK labels, internal `#fragment` scroll; repeat outline click scrolls again; tests `anchor_test.go`, `anchor_test.go` shell, `outline_test.go` |
| block images | done — percent-decoded local paths, scaled decode 4096 + source limits 16384 px/64 Mi px, narrow-window fit, deferred width effect while a cell is active, linked-image open + pointer cursor only for links, title tooltips, file-stamp reload with generation guard, sole images in quote/list/task; tests images kernel/internal/async + table resize |
| definitions & table refs | done — complete multi-line definitions, list/quote-nested definitions (`listItemContentStart`), cached `defsText`, cell projection resolves document references; tests definitions_text/table_refs/table_internal |
| quote/mark/code styling | done — muted quote plain text via `faces.Tokens` base `TokenComment` (fenced/indented/open-fence code excluded), `<mark>` background combined with hover, code block surface background excluding Mermaid, nested empty quotes reveal, prefixed comment copy newline; tests quote_style/marks/code_background/projection nested |
| regression review fixes | Critical Setext/marker split, Major open-fence close, Major emoji boundaries, Minor quote/mark/definitions/slug/container/image/cache/emoji items and review test gaps all addressed; full gates/race clean |
| benchmark evidence | `BenchmarkCodeLineTokens1MB`: 23.97 ms/op, 13.87 MB/op, 68,396 allocs/op; cache reuse `BenchmarkCodeTokenCacheReuse1MB`: 2.78 ms/op, 1.65 MB/op, 2 allocs/op (Ryzen 5 5600, -benchtime=3x) |
| remaining limits | soft-wrap quote border first-row only (MyGo); raw HTML/details/HTML images stay source; simple `<sup>/<sub>` baseline implemented in ADR 0027; image same-size same-mtime rewrites and UI-thread stat resolved in ADR 0026; M3 incremental parse deferred; real-window manual matrix not run |

## Deferred cleanup batch 1 (ADR 0023, docs/issues/0009)

Status: implemented on `feat/deferred-items`, full gates/race clean, merged into local `main`.
GitHub Issue not created.

| Check | Status |
|---|---|
| source snapshot cache by buffer version | done — `Document.SrcVersion` caches normalized source by buffer version; `Src` reuses it; `TestSourceVersionCache` |
| parsed Doc/derived reuse on unchanged source | done — `App.ensureParsed` reuses parsed Doc, outline, defsText, quote lines, mark ranges and code tokens; selection-only `Apply` skips parse/token rebuild, edits fall back to full parse; `TestApplyReusesParsedDocUntilSourceChanges`; `BenchmarkEnsureParsedUnchanged1MB` ~360 ns/op, 0 allocs |
| table row/column moves | done — `editing.MoveTableRow/MoveTableColumn` reorder source whole rows/cells with alignment, prefix and outer-pipe preservation; context menu "Move" items; active cell follows, one undo; editing/shell tests |
| tall table inner scrolling | done — >10-row grids are clipped to a 280 DIP viewport inside a 318 DIP block; shell `InputScroll` over a hovered table moves a persistent `ScrollState` and yields at ends; toolbar stays fixed and the last cell is reachable |
| multi-cell selection deletion | done — Shift+click and pointer drag select an inclusive cell rectangle highlighted with `Palette.SurfacePressed`; Delete/Backspace calls `editing.ClearTableCells` as one undo step; Escape/outside press clears; tests cover both gestures |
| standalone raw HTML `<img>` | done — `markdown/html_image.go` parses a single-line `<img src alt title>` HTML block into a block Image node with decoded attributes; existing image pipeline renders it (percent paths, tooltip, reveal, reload); inline/mixed/empty-src/trailing/multi-line stay source; markdown/projection/shell tests |
| remaining limits | stateful incremental parse still deferred (unchanged-source reuse only); raw `<details>/<div>` centering/folding, Mermaid clickable nodes/EOF fence, soft-wrap quote border and real-window manual matrix remain (Mermaid zoom/pan/full-screen landed in ADR 0024; table drag/resize/horizontal scroll landed in ADR 0025; image content revalidation/off-UI stat landed in ADR 0026; `<sup>/<sub>` baseline landed in ADR 0027; headless UI CI job landed in issue 0014; Untie math rendering landed in ADR 0028 / issue 0015) |

## Mermaid interaction (ADR 0024, docs/issues/0010)

Status: implemented on `feat/mermaid-interaction` (commit `b51ca8d`), all gates and focused race
clean, merged into local `main` as merge commit `286db30`. GitHub Issue not created.

| Check | Status |
|---|---|
| responsive fit | done — `diagramFitTo` caps width at the editor column (≤640 DIP) and keeps the 55% viewport height clamp; width/height recompute on resize (`TestMermaidNarrowWindowFit`) |
| inline controls and motion | done — ready blocks are interactive while hidden for their controls; stage spans the column at fitted height so corner controls (zoom out/percentage/zoom in/reset/full screen) do not change height or cover tall diagrams; derived `diagramMotion` clips zoom 0.5–4 and pan; `TestMermaidInlineZoomPanAndReset` |
| wheel zoom | done — inline Ctrl/Cmd+wheel via shell `InputScroll` over the hovered diagram (editor root consumes descendant scroll); full-screen via viewport `OnScroll`; plain wheel still scrolls the document |
| click reveal and shield | done — a press on a ready picture still reveals the source in one click; while revealed, presses keep the caret; loading/error cards keep fall-through reveal; updated interactivity tests |
| full-screen dialog | done — `ui.DialogBase` modal from the inline control, fresh upscale fit, zoom/pan/Ctrl/Cmd+wheel/Close, Escape/backdrop close, focus restoration; caret and source unchanged (`TestMermaidFullScreenViewer`, `TestMermaidFullScreenFit`) |
| accessibility | done — outer `RoleGroup` named `Mermaid <kind> diagram`, inner `RoleImage` and named `RoleButton` controls with tooltips/`KeepFocus`; modal panel labelled and image named |
| evidence/docs | done — ADR 0024; refreshed `m5-mermaid-block/dark/revealed.png` plus `m5-mermaid-fullscreen.png`; full gates and focused `-race` clean |
| remaining limits | clickable Mermaid nodes and EOF closing fence without trailing newline remain; inline motion map is process-lifetime UI state keyed by source; Linux real-window visual/AT checks completed 2026-12-20 (`m5d-mermaid-*.png`); macOS/Windows and audible speech remain manual |
## Table drag/scroll batch (ADR 0025, docs/issues/0011)

Status: implemented on `feat/table-drag-scroll` (commit `dc37e44`), all gates and focused race
clean, merged into local `main` as merge commit `3737770`. GitHub Issue not created.

| Check | Status |
|---|---|
| row drag reorder | done — gutter handles (`Move row N`), vertical target by `round(dy/28)` clamped to body rows, one source transaction/undo; works while a cell is active; `TestTableRowDragReorderAndUndo`, `TestTableRowDragTallIndexAndResizeActiveCell` |
| column drag reorder | done — header grips (`Move column N`), nearest-centre target, custom widths rotate with the column, one undo; `TestTableColumnDragReorderAndUndo`, `TestTableCustomWidthsFollowColumnMove` |
| column resize | done — header border handles (`Resize column N`), derived widths clamped 88–1200 DIPs, live via `tableLayoutEpoch`, source/height/undo untouched, active cell ends cleanly; `TestTableColumnResizeIsDerivedAndBounded`, active-cell test |
| narrow fit and horizontal scroll | done — default widths recompute from editor content width (gutter + min 88 DIP columns); ScrollBox uses `Overflow(ScrollBoth)` with one dual-axis `ScrollState`; wheel dx/Shift+wheel scrolls X, clamps and yields at ends; far cells remain clickable; `TestTableHorizontalScrollAndNarrowFit`, `TestTableCustomWidthOverflowScrolls`, `TestTableWindowResizeRefitsUnlessCustom` |
| shared content width | done — `editorContentWidth` mirrors MyGo block width (editor width − TextX − 10 DIP track − 4 DIP inset) and is used by table/image/Mermaid fit; fixes the 38 DIP overshoot that produced a spurious table scrollbar |
| docs/evidence | done — ADR 0025; refreshed `table-interaction.png` plus new `table-horizontal-scroll.png` |
| remaining limits | widths keyed by table first line (reset on line shift/column-count change); custom widths are session-only; header drag/resize handles are omitted while that header cell is active; horizontal scrollbar is MyGo's overlay bar |

## Table multi-line/TSV and move source-preservation batch (ADR 0030/0031, 2026-12-20/21)

Status: implemented and verified, **uncommitted** on local `main`. ADR 0030/0031 (2026-12-20)
plus their 2026-12-21 amendments; no commit, push or merge.

| Check | Status |
|---|---|
| multi-line cells, heights, drag mapping | done — canonical `<br>`/`<br><br>` display breaks outside code spans, CJK/English soft wrap in derived column widths, content-measured rows/block (280 DIP grid viewport, fixed toolbar), rendered-row-bounds drag mapping, active growth reflow, source round-trip |
| TSV range clipboard | done — multi-cell Shift+click/drag selection, TSV Copy/Cut/Paste (parser-trimmed source cells), one transaction/undo, selection context menu; 2026-12-21 amendment: ragged grid leaves missing source cells untouched, explicit `""` clears/writes, short-row missing `Cell{-1,-1}` materializes with single-space padding, column width = widest row, exact-1x1-only fill, CRLF/CR normalization, one trailing newline dropped, empty/newline-only no-op, missing `ctx` status `Paste failed: clipboard unavailable`, clear/cut/delete and platform Delete/Backspace route to table selection without falling through, context menu acts on selection even over an unselected same-table cell; Source Code Mode invalidates/clears the selection and routes copy/cut/paste/delete/menu to visible raw source without reviving it on exit |
| row/column moves | done — raw slot permutation preserving padding/tabs, empty-cell fill, per-row outer pipes, delimiter dash/alignment spelling, quote/list/task-list prefixes and extra cells; row moves keep positional LF/CRLF/CR/mixed and EOF-no-newline bytes; reverse move byte-exact for valid/padded/existing-slot moves, structure/values preserved (not necessarily bytes) when `finalizeRawTableRow` adds a required pipe or backslash safe space |
| paste/insert source fidelity and EOL | done — `PasteTableCells` extends delimiter/header raw slots (default `---` for new columns), preserves container prefixes/untouched bytes/extra cells, finalizes compact/pipeless rows safely, pipeless appended row with empty edge cell falls back to full outer pipes; `ClearTableCells` rewrites raw rows and returns false when no edit; `InsertTableColumn` inserts raw slots in rows and delimiter (default `---`, existing spelling kept, fallback `formatDelimiter`); `InsertTableRow` generates canonical empty row; all preserve anchor/nearest line endings; canonical fallback only for abnormal/unmatchable or pipeless short rows |
| tests / evidence | done — `TestPasteTableCellsShortRows`, `TestPasteTableCellsColumnExtensionAlignsValues`, `TestPasteTableCellsRaggedGrid`, `TestPasteTableCellsExtraSourceCellsPreserved`, `TestPasteTableCellsPreservesDelimiterAndHeaderSpelling`, `TestPasteTableCellsQuotedAndListShortRows`, `TestPasteTableCellsLineEndings`, `TestInsertTableRowLineEndings`, `TestInsertTableColumnLineEndings`, `TestPasteTableCellsClearsCompactPipelessCells`, `TestPasteTableCellsTrailingBackslash`, `TestClearTableCellsCompactPipeless`, `TestClearTableCellsNoEditReturnsFalse`, `TestPasteTableCellsMixedLineEndings`, `TestInsertTableRowMixedAndEOFAboveLineEndings`, `TestInsertTableColumnMixedLineEndings`, `TestInsertTableRowAndColumnPreserveContainerPrefix`, `TestInsertTableColumnPipeless`, `TestTaskListTablePrefixPreserved`, `TestPasteTableCellsAppendsTrailingBackslashRows`; `TestMoveTableColumnCompactEmptyCells`, `TestMoveTableColumnTrailingBackslash`, `TestClearTableCellsTrailingBackslashNeighbor`, `TestMoveTableColumnCompactShortRowRoundtrip`; `TestParseTableClipboardRaggedAndLineEndings`, `TestPasteTableSelectionWithoutContextKeepsState`, `TestClearTableSelectionEmptyCellsIsHandled`, `TestDeleteKeyOnEmptySelectionDoesNotEditDocument`, `TestCopyAndCutTableSelectionWithoutContext`, `TestStaleTableSelectionCommandsFallThrough`, `TestStaleTableSelectionPlatformCommandsFallThrough`, `TestEditingDocumentWhileTableSelectedDropsStaleSelection`, `TestPasteTableSelectionEmptyClipboardKeepsSelection`; `TestTableRaggedAndExplicitEmptyPaste`, `TestTableClipboardLineEndingsAndEmptyNoOp`, `TestTableSingleValueFillAndTabDoesNotFill`, `TestTableShortRowPasteFromMissingCells`, `TestTableSelectionPlatformCutDeleteAndUndo`, `TestTableSelectionMenuOnUnselectedCellCopiesTSV`, `TestTableSelectionContextMenuNoHoverHasNoTrailingSeparator`, `TestToggleSourceModeClearsTableSelectionAndRestoresPreview`, `TestSourceModeRoutesActOnSourceNotTableSelection`; `TestDeleteTableRowEOFNoTrailingNewline`, `TestDeleteTableEOFNoTrailingNewline`; ADR 0030/0031 tests; `docs/images/table-multiline.png` |
| remaining limits | finalize-repaired rows do not byte-roundtrip (structure/values preserved); compact/pipeless/abnormal raw rows safely fall back; tabs in cell content make TSV ambiguous; single empty value cannot be represented via clipboard text (Delete/Cut clears); selection TSV copy is LF-normalized (source not rewritten); no keyboard grid range selection; only canonical `<br>` outside code spans; inline math/images stay source; `DeleteTableColumn`/`SetTableColumnAlign` and `InsertTableRow` still generate canonical content syntax (prefix/outer-pipe preserved); table selection/cell editing unavailable in Source Code Mode (exiting requires fresh selection); real-window/physical-platform manual matrix not rerun |

## Image revalidation batch (ADR 0026, docs/issues/0012)

Status: implemented on `feat/image-revalidation` (commit `97ef979`), all gates and focused race
clean, merged into local `main` as merge commit `453c8fa`. GitHub Issue not created.

| Check | Status |
|---|---|
| no UI-thread file I/O | done — `bitmap` only resolves the cached target key and updates/read entry under lock; stat/read/hash/decode all run on the image worker; injectable `stat` hook proves the UI path never stats; `TestImageStatRunsOffTheUICallPath` |
| coalesced rechecks | done — existing entries return cached snapshot immediately and queue at most one recheck (`entry.checking`); request-driven, no timers/watcher; `WaitImages` waits for queued/in-flight work |
| stamp changes reload | done — worker stats; changed size/mtime/existence or missing->recreated reads, hashes and decodes; missing->failed->ready lifecycle covered by `TestImageFileChangeReloads` |
| same-size/same-mtime content check | done — after `recheckEvery` (default 2s, injectable clock) the worker re-reads and SHA-256 hashes bytes; different digest decodes and reloads, identical digest updates stamp/digest/hashedAt without re-decoding; `TestImageCacheRevalidatesSameSizeSameMtime`, `TestImageRecheckSwapsBitmapAfterContentChange` |
| refresh discipline | done — worker applies results only for the current entry generation and posts a refresh only when state or bitmap pointer changed; stamp-only/unchanged rechecks cause no frame loop |
| docs/limits | done — ADR 0026; request-driven rechecks mean an idle window does not poll and rewrites are observed on the next request after cooldown; large visible images are re-read/hashed periodically on the worker; data URLs never recheck |
## Inline HTML script baseline batch (ADR 0027, docs/issues/0013)

Status: implemented on `feat/inline-html-script` (commit `235a075`), all gates and focused race
clean, merged into local `main` as merge commit `7f03c2b`. GitHub Issue not created.

| Check | Status |
|---|---|
| parser pairing | done — additive `Script` node over simple paired `<sup>/<sub>` spans; InlineHTML tag nodes kept for reveal/copy; rejects nested nodes, markup, entities, line breaks, source-only contexts; nodes stay in source order; `TestInlineHTMLScriptPairs` |
| projection | done — `Script` descriptor + whole-span hidden replacement outside selection; touching the span (inner text or tag) emits no Script and falls back to ordinary inline HTML/plain source editing; `TestSupSubProjectToScripts` |
| shell rendering | done — measured `editor.Replacement.Content` object using theme font via `ui.Shape` at 0.72× size, baseline shift +0.30×/−0.18×, accessible labels `superscript/subscript …`, source unchanged; `TestSupSubRenderAsShiftedObjectsAndReveal`; refreshed `k2b-html.png` visual evidence |
| table cells | done — active cell maps script spans to inner-text replacements; inactive cells style shifted 10 DIP RichText spans; `TestTableCellSupSubProjectionAndStyles` |
| limits | nested/entity/multiline/mismatched tag pairs fall back to ordinary inline HTML hiding; raw HTML blocks (`details`, `div`) stay source; active table-cell editor shows inner text at normal baseline |
## Headless UI CI job (docs/issues/0014)

Status: implemented on `ci/headless-ui-tests` (commit `e411cb0`), verified locally with
`DISPLAY` unset, merged into local `main` as merge commit `461041b`. GitHub Issue not created;
workflow change not run on GitHub from this session.

| Check | Status |
|---|---|
| workflow job | done — `.github/workflows/ci.yml` adds an `ubuntu-latest` `ui` job: whole-tree gofmt, `go build ./...`, `go vet ./...`, `go test ./internal/shell ./internal/mermaid ./internal/boundary`, and `go test -race` over shell and pure packages |
| local verification | done — YAML parses; `env -u DISPLAY go test ./internal/shell ./internal/mermaid ./internal/boundary` and `env -u DISPLAY go test -race ./internal/shell` pass |
| limits | macOS/Windows UI suites remain unverified there; real-window/GL/IME/clipboard/AT matrix stays manual; workflow itself has not run on GitHub from this session |
## M1e — copy filter (ADR 0007)

| Check | Status |
|---|---|
| Cmd+C copies rendered text | done (`TestCopyFiltered`): `**bold**` → `bold` |
| Partial selection keeps syntax | done (`TestCopyPartialConstruct`): `**bo` |
| Cmd+Shift+C copies source | done (`TestCopyFiltered`) |
| Menu Copy follows | done through the `InputCommand` path (same function) |
| Cut unchanged | source in M1, recorded in ADR 0007 |

Not verified by hand: the launch wiring (`startRecovery` in `main.go`) — it needs a real crash or a
manually planted copy; unit tests cover the store, the keeper and restore.

## Acceptance status for issue #4 (M1c)

| AC | Status |
|---|---|
| AC-1 item query | done (`markdown.ItemAt`, `TestItemAt`) |
| AC-2 Enter continues | done by the **editor** (ADR 0006): `TestEditorContinuesLists` runs `editor.Newline` through the app — bullets, `1.`/`2)` increment, CJK, nesting |
| AC-3 empty item ends the list | done by the editor; covered in `TestEditorContinuesLists` |
| AC-4 Enter untouched elsewhere | no interception at all: every Enter goes to the editor |
| AC-5 Tab/Shift+Tab | done (`TestIndentItem`, `TestTabIndentsAndOutdents`); never below the margin |
| AC-6 one undo step | done (`TestContinuationIsOneUndoStep`, `TestListCommandIsOneUndoStep`) |
| AC-7 regression / IME | suite, build, vet, gofmt clean; IME is safe by construction — nothing of ours sees a composition key |

## Math rendering (ADR 0028, docs/issues/0015)

Status: implemented on `feat/math-rendering` (feature commit `2e19922`) and merged into
local `main` as merge commit `2e0a8d4`; ADR 0028 accepted, issue 0015 done, full gates and
focused `-race` clean.

| Check | Status |
|---|---|
| engine boundary | `internal/math` wraps `github.com/caelyreth/untie v0.5.1` behind `Engine`/`Request`/`Result`; no MyGo types and no MyGo imports; only `internal/math` imports Untie (`internal/boundary`) |
| font asset | unmodified `STIXTwoMath-Regular.otf` (819 KB, SHA-256 `3a5f3f26...7518e8c`) embedded with `STIX-OFL-1.1.txt`; version key `untie@v0.5.1/stix-two-math@2.13b171`; no system fallback |
| markdown nodes | `MathBlock`/`Math` nodes preserve full-line/delimiter ranges, stripped TeX body, open/display flags; `ExtMath`+`ExtDollarMath`; currency/escaped dollar heuristics and CJK offsets tested; table cells parse Math nodes |
| projection | complete display blocks get a descriptor and whole-block replacement; inline formulas get descriptors and span replacements; selection reveals exact source; open/empty/EOF-no-newline blocks stay source; math inside tables is skipped by main and cell projections |
| display shell | `editor.Block Above` first line, native display list drawn through `ui.Painter`/`ui.Path`, centered at column width, 72 DIP placeholder, previous ready height kept across edits, reveal shield, resize reflow, source fallback on error |
| inline shell | measured `editor.Replacement` with accessible label drawn on the editor baseline only once ready; loading/failed formulas stay editable source; selection reveals source; other formulas stay rendered; insertion avoids MyGo's width-only row repaint cache limit |
| async/cache | one lazily started worker, lazy engine/font load, coalesced per-slot queue, coalesced UI post refresh, 128-entry frame-pinned LRU keyed by version/source/mode/size/width/align, generation guard, cleanup cancel/close |
| failure fallback | render or engine-init failure drops display block and replacements so source shows; no error card or raw renderer text |
| evidence | `internal/math/math_test.go`, `internal/markdown/math_test.go`, `internal/projection/math_test.go`, `internal/shell/math_test.go`; screenshots `docs/images/math-rendering.png`, `docs/images/math-revealed.png`; real Untie integration test; CI includes `internal/math` |
| limits | table-cell math stays raw source; no CJK font fallback (`\text{中文}` uses Untie visible recovery); inline tall formulas stay one row; no display height clamp; single-dollar math uses MyGo heuristics; cache bounded by entry count; worker not joined; TeX dialect only |

## MyGo v1.0.0-beta.14, complete inline formatting and Typora shortcuts (2026-12-20)

Status: implemented and committed on local `main`; ADR 0005 second amendment and ADR 0029 added;
full gates clean (automated results in `docs/HANDOFF.md` and the manual §18.1).

| Check | Status |
|---|---|
| MyGo pin bump | `go get github.com/egoist/mygo@v1.0.0-beta.14`; `go.mod`/`go.sum` updated; `go build ./...` clean |
| markdown | `Kind` adds `Strikethrough` and `Underline`; `Strikethrough` from `parser.Strikethrough` with `~` delimiter runs; `<u>/<ins>` pairs in `html.go` become `Underline` nodes over plain-text inner ranges (attributes allowed; nested/markup/multiline fall back to ordinary inline HTML); markers exact for `~~x~~`, `~x~`, CJK, nesting and incomplete source; `TestMarkers`, `TestInlineUnderlinePairs` |
| projection/copy/outline | Runs carry a five-bit `Style` (`Bold/Italic/Strikethrough/Code/Underline`); `resolveRuns` unions every covering face including code (15 combinations + underline); fuzz invariant checks valid/non-zero styles; `RenderedText` strips markers for whole spans and keeps partial source; outline labels mask markers; `TestRuns`, `TestResolveRunsComposesFaces`, `FuzzProjection`, `TestRenderedText`, `TestOutlineMarkerShapes` |
| editor/token face | `tokenKind` maps all 15 non-underline combinations to `Strong/Emphasis/Variable/Punctuation/Constant/Number/String/Code/Escape/Operator/Tag/Attribute/Meta/Link/Inserted`; `editorTheme` sets prose `Palette.Text` or code colour + `Font:"monospace"` with matching Bold/Italic/Strikethrough flags; `TokenDeleted` restored to MyGo default diff red; `TokenInvalid` = underline; `codeTokenKind` remaps fenced syntax tokens into a colour-preserving category palette; document editor and active cell share the template; `TestTokenRuns`, `TestProseThemeCombinesFaces`, `TestCodeTokensUseCategoryPalette`, `TestBoldCode…`, `TestUnderline…` |
| commands/menus | `internal/editing/commands.go` adds SetHeading/AdjustHeading/ToggleQuote/ToggleList/ToggleFence/ToggleWrap/ToggleCode/ToggleLink/InsertImage/ToggleUnderline/SelectWord/DeleteWord/ClearInlineFormat/InsertTable/InsertHardBreak, all single-transaction and selection-mapped; inline commands route to active cells, block commands ignore cells; `Strikethrough` menu items use platform Typora chord; `Test…` in `commands_test.go` and `shortcuts_test.go` |
| Typora shortcuts & source mode | `Mount` and `App.handleShortcutKey` implement Typora's official format/paragraph/edit/view table with platform branches (Strike Alt+Shift+5 / mac Ctrl+Shift+`; Image Ctrl+Shift+I / mac Cmd+Ctrl+I; Ordered/Unordered etc.), replacing old `Ctrl/Cmd+Shift+X` Strike and `Cmd+Shift+O` Outline bindings and taking `Ctrl/Cmd+/` from Toggle Comment for Source Code Mode; Source Code Mode clears derived projection/runs/tokens without editing source; `Shift+Enter` inserts a document hard break (plain newline in code/math/source mode and active cells); `TestTypora*`, `TestTyporaSourceModeShortcut`, `TestTyporaHardBreakShortcut` |
| table cells | active cells project combined runs and use `cellFaces.Tokens` (including underline slot); inactive cells apply every face in `cellRunStyle` including Underline; keyboard shortcuts intercept first; `TestCellSpansRenderInlineStyles`, `TestActiveCellStrikethroughProjectionAndTheme` |
| table block clip fix | removed the extra vertical padding on the table block content so the block's allocated height matches its toolbar + rows; the last row is no longer clipped (verified in the refreshed screenshots and table tests) |
| fixture | `all-features.md` section 3 shows composed examples including code combinations and `<u>/<ins>` underline; `TestCorpusAllFeatures` covers Strikethrough/Underline nodes |
| real-window manual check (2026-12-20) | Light-theme 900×700 real `paper` window (GNOME Wayland, XWayland capture) verified composed styles, span reveal, combined active-cell styling and the strike command; screenshots `docs/images/strikethrough-rendered.png`, `strikethrough-revealed.png`, `strikethrough-active-cell.png`, `strikethrough-command.png`. Dark theme and other platforms remain unchecked manually |
| limits | Bold/italic/strikethrough/inline-code combinations are complete; underline uses the single spare `TokenInvalid` slot, so underline composed with other faces renders underline only (25 MyGo token kinds; inactive table cells can stack all RichText faces); `<u>/<ins>` inner must be plain text; Source Code Mode is plain source without syntax colouring; Typora File/Article/FileTree/Focus/Typewriter/Fullscreen/Zoom/Doc-switch/DevTools shortcuts have no feature and are listed as unimplemented; single- and double-tilde matching follows MyGo's `ExtStrikethrough` |


## Issue resolution audit (2026-12-20)

All four open GitHub issues were audited against current `main` and closed after verification:

| Issue | Evidence on current `main` |
|---|---|
| #10 Mermaid preview (M5d) | Light/dark real windows, narrow/short/large resize, tall clamp, click/shield/leave, wheel scroll, error-card reveal, zoom/full-screen controls and real AT-SPI names checked on Linux 2026-12-20; CJK IME composition added (`TestMermaidCJKIMECompositionInRevealedBlock`); screenshots `docs/images/m5d-mermaid-{light,revealed,dark,narrow,large,error,error-revealed,fullscreen,zoom}.png`; `docs/issues/0006-mermaid-preview.md` AC-7/8/9 checked; macOS/Windows and audible speech remain per-platform manual matrix items |
| #11 Interactive tables | All acceptance criteria checked in ADR 0019/0020 and shell tests; later ADR 0025/0023 added drag reorder, resize, multi-cell selection and inner scroll; active-cell rendering is covered by #13; `TestTableClickKeepsGridAndEditsOneCell`, `TestTableMoveCommandsAndUndo`, `TestTableMultiCellSelectionAndDelete`, `TestTableTabMovesCellsAndAppendsRow`, `TestTableToolbarDeletesRowAndColumn` |
| #12 Modifier keys leave cell | `TestTableModifierKeysStayInCell`, `TestTableBoldShortcutEditsCellNotEditor`, `TestTableFocusLeavesToOutlineEndsCell` pass; `onInput` only ends the cell on editor pointer press or key/text/command when the editor itself has focus |
| #13 Active cell raw Markdown | Active cell embedded editor projection tests `TestActiveCellShowsInlineProjection`, `TestActiveCellKeepsSourceSpelling`, `TestCellSourceSpellingRoundTrip`, `TestCellSpansRenderInlineStyles`, `TestTableCellCJKIMEComposition`; real-window active-cell screenshot `docs/images/strikethrough-active-cell.png` |

Additional regression coverage added in this session: `TestMermaidCJKIMECompositionInRevealedBlock`
and `TestTableCellCJKIMEComposition` (Tester.Compose + Type commits `中文`, source stays exact,
one undo restores). Full gates are recorded in `docs/HANDOFF.md` and the user manual §18.1.
## User manual (2026-12-20)

Docs-only session produced `docs/USER_MANUAL.md`: a Chinese user-facing 100% operation manual
covering the current implementation (intro/quick reference, window/CLI, kernel design, editing,
Live Preview rules, every Markdown feature, full table/code/image/math/Mermaid guides, find/
outline/clipboard, menus and shortcut tables, save/exit/recovery, status/troubleshooting, known
limits, test/verification map, and appendices). It was written from current source and ADRs,
cross-checked against docs, and did not modify production code or ADRs. Verification actually
run this session (2026-12-20, `main`, DISPLAY unset for tests): `gofmt -l .` (no output),
`go build ./...`, `go vet ./...`, and `env -u DISPLAY go test -count=1 ./...` (all 11
packages ok, exit 0). Race, screenshot, CI-on-GitHub and real-window manual checks were not
re-run. A same-day follow-up refreshed `all-features.md` to the current implementation and
corrected the stale `docs/TESTING.md` rows (launch-argument opening; rendered vs source copy
shortcuts) and the manual's documentation note.

## Fixture and docs correction (2026-12-20)

`all-features.md` was rewritten from the current source/ADR behavior: launch via
`./paper all-features.md`; real relative images under `docs/images/`; 12 tested Mermaid families
(Pele/goja); math examples (Untie/STIX); current tables/code/HTML/links/outline/edit checks;
old Rust/gpui/mermaid-render descriptions removed. Fixture-dependent tests were updated:
- `internal/markdown/image_test.go` — new image alts/destinations under `docs/images/`
  (still exactly 7 section-9 block images).
- `internal/markdown/corpus_test.go` — hard-break check now ORs multiple section-2 hard breaks
  instead of letting the backslash form overwrite the two-space form.
- `internal/shell/link_click_test.go` — waits for images, diagrams, and math before measuring
  links in the richer fixture.
- `docs/TESTING.md` — corrected open/save row (launch argument; no Ctrl/Cmd+O) and clipboard
  row (Cmd/Ctrl+C rendered, Cmd/Ctrl+Shift+C source with LF snapshot).
- `docs/USER_MANUAL.md` — 19.5 updated to state the fixture/rows are now current.

Verification on 2026-12-20: `gofmt -l .` (no output), `go build ./...`, `go vet ./...`,
`env -u DISPLAY go test -count=1 ./...` (all 11 packages ok, exit 0), `git diff --check` clean.
Race, screenshot tests, CI-on-GitHub and real-window manual matrix were not re-run.

## Next Action

- **Current:** ADR 0034 Mermaid viewer usability is implemented, verified and uncommitted on
  local `main` (full-stage full-screen viewport, pointer-anchored zoom/pinch/wheel/keyboard,
  inline zoom grows the block, Typora in-place source editing for ready diagrams). Run the
  Linux real-window Mermaid visual/gesture pass and the normal/reduced-motion pass
  (`docs/TESTING.md`); commit or push only with owner approval.
- Defer Phase 2 (keyed blocks + reactive content or upstream MyGo replacement-element/motion
  hooks) until Phase 1 lands and an identity spike is approved.
- Optional/deferred thereafter: raw HTML details/div centering/folding, Mermaid clickable nodes
  and EOF fence, MyGo soft-wrap quote border (upstream change).
- Run the per-platform manual matrix on macOS/Windows (real-window light/dark legibility, Mermaid
  pointer/shield/resize, audible screen-reader output, physical OS IME composition, math manual
  pass and shell/clipboard/IME checks, plus normal/reduced-motion passes) when those platforms
  are available; Linux M5d rows and headless composition tests are already recorded in
  `docs/TESTING.md`.
- If underline composed with bold/italic/strikethrough/code in the editor becomes required,
  extend MyGo `ui/syntax.TokenKind`/token style upstream or introduce a documented local
  extension; the current 25-kind limit is recorded in ADR 0005/0029.
- Later: re-check MyGo `v1.0.0` before any pin bump; re-evaluate the replacement width repaint
  workaround and math limits when moving to a newer MyGo. Clean up merged local
  branches/worktrees if desired.

## Blockers / Unknowns

- **Physical OS CJK IME still needs a desktop.** Headless `Tester.Compose` + `Type` now covers
  composition inside a revealed Mermaid block and an active table cell
  (`TestMermaidCJKIMECompositionInRevealedBlock`, `TestTableCellCJKIMEComposition`), and MyGo
  covers editor composition upstream; a physical input method on each platform remains a manual
  matrix item.
- **Reload has no UI shortcut.** The owner asked for Ctrl+Shift+R to be removed, together with the
  "Opening …" status after Ctrl+click. An external change plus local edits therefore has no in-app
  resolution; the buffer and the .md are left alone. Revisit if a conflict dialog is wanted.
- **A clean exit saves; a crash recovers.** `finish` writes unsaved edits when the window closes
  normally and then drops the recovery copy. If the save is refused because the file changed
  underneath, the copy stays for the next launch. There is no close prompt yet.
- **Beta pin**: `v1.0.0-beta.14` is a beta with near-daily releases; the shell boundary keeps a
  bump to `v1.0.0` cheap. Re-check for the final release before any MyGo bump.
- **Recovery keeper follow-ups** (non-blocking): `Stop` from inside `OnError` self-deadlocks and is
  only documented as forbidden; `internal/boundary` does not include `recovery`; quiet/maxWait have
  no direct test.
- **Deferred MyGo visual gap** (soft-wrap quote border): a soft-wrapped quote line paints its
  border only on the source line's first row because MyGo's `wrapIndent` ignores replacement
  widths (pinned by `TestSoftWrappedQuoteBorderPinsMyGoLimit`, ADR 0011/0022). Quote plain text
  is now muted through the `TokenComment` base token face; no MyGo fork is needed for that.
- **Markdown kernel K1 limits** (non-blocking): lazy continuation lines and rules inside quotes
  still have no bar; a four-space `>` line inside a list item is literal content; a quote starting
  a task item has no continuation pad; an item whose first block is a fence/table loses its
  bullet/box to the whole-line marker. Definition detection on list-item first lines and nested
  empty quote reveal are resolved by ADR 0022.
- **K2a block image limits** (non-blocking): inline images mixed with text and images in
  headings or table cells stay source; reference-style images are promoted like inline ones;
  source images are bounded to 16384 px per side / 64 Mi pixels and decoded at a 4096 px max
  side. Percent paths, narrow-window fit, title tooltips, linked image open, quote/list/task
  block images, overwritten/deleted reload, off-UI stat and same-size/same-mtime content
  revalidation are implemented (ADR 0022/0023/0025/0026). Revalidation is request-driven: a
  same-size/same-mtime rewrite is noticed on a later request after the 2s recheck interval;
  large visible images are re-read and hashed periodically on the worker; the cache is
  process-lifetime keyed by resolved path/data digest.
- **K2b HTML limits** (non-blocking): simple inline `<sup>/<sub>` pairs render smaller and
  baseline-shifted (ADR 0027; nested/entity/multiline/mismatched pairs fall back to plain text;
  active table-cell editors show normal baseline); raw HTML blocks (`div`, `details`) stay
  source (no centering/folding); inline `br`/`hr`/`input`/media stay source; optional-end elements
  can extend the source-only context; table-cell entities stay source at rest. `<mark>`
  background, prefixed-comment copy newline (ADR 0022) and standalone `<img>` block rendering
  (ADR 0023) are implemented; inline/mixed HTML images remain source.
- **M2 outline limits** (non-blocking): rows are line-keyed so structural edits can move the
  remembered highlight; visibility is session-only; accessibility rows stay flat; hiding while
  the find bar is open focuses the editor; very narrow widths elide status text. Same-row
  repeat click now scrolls via direct `ScrollTo` (ADR 0022).
- **M3 parser/performance limits** (non-blocking): Parse allocates ~86 MB per 1 MB; stateful
  incremental parser diffing remains deferred. ADR 0022/0023 cache the source snapshot by buffer
  version and reuse the parsed Doc/derived caches while the source is unchanged (~360 ns/op,
  0 allocs), with full-parse fallback on every edit. Fuzz is not a conformance oracle;
  benchmarks are machine-specific; multi-line/list definitions, cached `DefinitionsText`,
  nested empty quotes and the bounded code-token LRU cache are resolved.
- **Table interaction limits** (ADR 0019/0020/0023/0025/0030/0031): row/column drag reorder, derived
  column resize, horizontal/vertical inner scrolling, multi-line `<br>`/soft-wrapped cells with
  auto row/block heights, variable-row drag mapping, ragged TSV multi-cell Copy/Cut/Paste
  (exact-1x1 fill, missing vs explicit empty, short-row missing-cell materialization, row/column
  extension, untouched spelling, clear/cut/delete/menu routing), source-preserving row/column
  moves (positional padding/pipes/delimiter spelling/line endings, task-list prefixes) and
  raw-row finalization/backslash-safe/copy-cut-without-context/stale-selection policy are
  implemented. An in-grid range-selection keyboard mode remains deferred; the toolbar is always
  visible; a main-editor selection strictly inside a table still reveals source as the
  direct-editing fallback. Custom column widths are session-only and reset on column-count changes
  or line shifts; drag handles are omitted on the active header cell. Remaining table limits:
  only canonical `<br>` outside code spans is a display break (`<br/>`/`<BR>`/`<br />` and
  code-span `<br>` stay source); inline math/images in cells stay source; tabs inside cell content
  make TSV ambiguous; empty or newline-only clipboard paste is a no-op and a single empty value
  cannot be represented via clipboard text (Delete/Cut clears cells); table-selection TSV copy is
  LF-normalized (source is never rewritten); no merged cells or structural delete of selected
  rows/columns; compact/pipeless/abnormal raw rows fall back safely and rows repaired by
  `finalizeRawTableRow` (required pipe or backslash safe space) no longer guarantee byte-identical
  reverse moves although structure and cell values are preserved; paste/insert column extension
  keeps existing raw spelling when recoverable and appends default-aligned columns; a short row
  needing a newly generated inner slot gets standard single-space padding on that row;
  `InsertTableColumn` preserves raw rows/delimiter when recoverable, while
  `DeleteTableColumn`/`SetTableColumnAlign`/`InsertTableRow` still generate canonical content
  syntax (prefix/outer-pipe and line-ending style preserved); multi-cell table selection and cell
  editing are unavailable in Source Code Mode (entering clears the selection; exiting does not
  restore it, and all copy/cut/paste/delete/menu routes act on visible raw source); EOF-without-
  newline deletion of the last row or EOF table removes the preceding line ending cleanly;
  real-window/physical-platform manual checks were not rerun for the 2026-12-21 amendments.
- **Code syntax highlighting limits** (ADR 0021/0022): languages come from MyGo `ui/syntax`
  (case-insensitive names/aliases); unknown, empty, Mermaid, indented and padded-tab blocks stay
  plain monospace. Tokenization is synchronous on first build per changed block; a per-App
  bounded LRU cache (64 entries / 32 MiB, keyed by language + line prefixes + content hash)
  reuses unchanged/moved blocks across selection/caret `Apply`. Colors are MyGo's default editor
  theme tokens; code lines get a `Palette.Surface` background (Mermaid excluded); no custom
  themes or non-MyGo languages. Without a cache hit the first build measured ~24 ms / 13.87 MB
  / 68k allocs per 1 MB Go code on Ryzen 5 5600; reuse measured ~2.78 ms / 1.65 MB / 2 allocs.
- **Kernel completion limits** (ADR 0022): Cmd/Ctrl+Enter refuses structural markers and hidden
  blocks; multi-line setext titles only open after the block (not split in two); open fences are
  closed before the paragraph; image same-size same-mtime revalidation and off-UI stat are now
  handled by ADR 0026; heading slugs follow GitHub-style lowercase/percent/duplicate rules.
- **M5 Mermaid limits** (ADR 0018/0024): a fence whose closing fence is the file's last byte
  with no trailing newline stays source-only; clickable nodes are not implemented; wide diagrams
  now fit the editor column on narrow windows and tall diagrams clamp to 55% of the viewport;
  inline zoom/pan/reset, Ctrl/Cmd+wheel zoom and the full-screen viewer are implemented with
  derived per-source motion state; the renderer cache is process-lifetime (64 entries / 32 MiB,
  current-frame entries pinned); Pele's Mermaid 12.1.0 target is not pixel-identical to
  Mermaid.js; closing the window cancels in-flight renders without joining them.
- **Math limits** (ADR 0028, non-blocking): math inside table cells stays raw source; the
  embedded STIX Two Math font has no CJK glyphs so `\text{中文}` uses Untie's visible recovery
  diagnostics rather than a system fallback; inline tall formulas stay one editor row high
  (baseline drawn without extra line-box height); loading inline formulas show their source
  until the first layout lands; display blocks have no height clamp; single-dollar math uses
  MyGo `ExtDollarMath` heuristics; math cache is bounded by entry count (128, current-frame
  pinned) not bytes; window close cancels but does not join the worker; loading depends on an
  editor-column width and re-renders on resize; only the TeX dialect is enabled; `$$...$$`
  inline parses as a display-flagged inline formula; no math source-map/caret editing or
  persistent cross-launch cache; MyGo's row paint cache (observed on beta.12, not re-audited on
  beta.14) did not repaint a row for a Content replacement width change alone, so inline objects
  are inserted only when ready.
- **Inline-face limits**: bold, italic, strikethrough and inline code compose across all 15
  non-underline combinations; `<u>/<ins>` underline uses the remaining `TokenInvalid` slot, so
  underline with other faces draws underline only in the editor/active cell (inactive table cells
  can stack all RichText faces), and nested/markup `<u>` inner falls back to ordinary inline HTML.
  MyGo has only 25 token kinds; lifting the underline composition limit needs an upstream change.
  Fenced-code syntax tokens are remapped into a default-colour category palette; `TokenDeleted`
  keeps its diff red; single- and double-tilde matching follows MyGo's `ExtStrikethrough`.
- **Shortcut/source-mode limits** (ADR 0029): Typora File/Articles/FileTree/Focus/Typewriter/
  Fullscreen/Zoom/Actual Size/document-switch/DevTools shortcuts have no feature in this
  single-document app (only Save exists); Source Code Mode renders plain source without syntax
  colours; `Ctrl+Tab` is not document switching; the menu `Toggle Comment` item has no shortcut.
- **M4 advanced limits** (by design/deferred): raw HTML blocks source (math landed post-M5 in
  ADR 0028);
  LF-normalized copy for CRLF/CR files; duplicate task names for identical text/state; the UI suite
  and real-window/clipboard/IME/crash checks are manual; the Linux CI job runs the headless
  `ui.Tester` shell/mermaid/boundary suites and focused race, while real-window checks stay manual.

## Last Session Handoff

See `docs/HANDOFF.md`.
