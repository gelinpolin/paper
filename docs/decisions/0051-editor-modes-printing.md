# ADR 0051: Editor Modes (Typewriter, Focus), Print Preview Fallback and Split View

- Status: Accepted (2026-12-25)
- Date: 2026-12-25
- Related: ADR 0001 (Markdown source is authoritative), ADR 0029 (shortcut
  conventions), ADR 0033 (interaction motion), ADR 0039 (PDF export),
  ADR 0042 (tabbed document window), ADR 0044 (session/tabs), ADR 0049
  (file tree); MyGo `v1.0.0-beta.14` (`ui/editor.State.ScrollCursorCenter`,
  `SemanticTokens`, `Theme.Tokens`, `State.Composing`, `ui.Animated`,
  `mygo.Shell.OpenPath`, `mygo.Page.Print`)

## Context

The P1 gap list records no Focus Mode, Typewriter Mode, printing or general
split view. Focus Mode uses F8 and Typewriter Mode uses F9, following common
desktop editor conventions, and a Print command is expected. Paper must keep Markdown source as the only authoritative
document: view modes and printing may read derived state and the viewport, but
must never edit the buffer, selection, undo history, dirty flag or saved file.

MyGo `v1.0.0-beta.14` provides the primitives needed for the view modes:

- `editor.State.Run(editor.ScrollCursorCenter)` centers the newest caret's
  row using the existing caret geometry, and the shell already animates
  programmatic scroll jumps through one `ui.Animated` (`motionScroll`,
  reduced motion made instant by MyGo).
- `editor.SemanticToken` overrides a token kind's theme colour for arbitrary
  byte ranges without changing glyph faces, selection or source;
  `editor.Theme.Tokens[k]` sets each kind's colour. Only token *kinds* can be
  overridden, not arbitrary colours.
- `State.Theme` is swapped on the next frame when its pointer changes;
  `State.Composing()` reports an active IME composition; `LineStyles` only
  change fonts and `TextBackgrounds` paint under glyphs, so neither can dim
  text. `DrawOver` exists but painting over text would be a hack that also
  covers selections and embedded widgets.

For printing, MyGo beta.14 exposes `Page.Print()` only for WebView pages,
implemented with WebKit's GTK print dialog on Linux; native `ui/editor`
documents have no print API or print-preview callback. Paper has no WebView
and must not add one. The existing pure-Go `internal/export` A4 PDF pipeline
and `mygo.Shell.OpenPath` (system file opener, already used for local files)
are available.

## Decision

### 1. Typewriter Mode

- Persist `typewriter` (bool, default false, `omitempty`) in `settings.json`
  and `shell.Preferences.Typewriter`. Old settings files load both modes off.
- View menu checkbox **Typewriter Mode** (accelerator `F9`), also registered
  as `ui.Shortcut(0, ui.KeyF9)`; shell methods `Typewriter`,
  `SetTypewriter`, `ToggleTypewriter`; changes notify preferences,
  broadcast to other tabs and persist through the existing workbench store.
- Two mount effects keep the newest caret row at the viewport center:
  one follows `State.Version()`/`State.Selections()` and calls
  `scrollCursorCenter()` (the shared scroll glide, instant with reduced
  motion); the other follows the editor's laid-out size and jumps immediately
  with `State.Run(editor.ScrollCursorCenter)`, cancelling a stale glide. The
  bodies run under `ui.Untrack` because `ScrollY()` is a reactive reader for
  editor scroll changes; reading it inside the effect would retrigger the
  glide every frame. The size signal is also kept out of the gliding effect
  for the same reason.
- Guards: no centering while an active table cell exists, a table grid
  selection exists, an IME composition is active (`State.Composing()`),
  the Mermaid full-screen dialog, image viewer or the in-window prompt modal
  is open, or the window-level overlay callback
  (`DocumentCommands.OverlayOpen`, wired to Quick Open or the Settings
  dialog) reports visible. Composition already cancels any glide through
  the existing mount effect. Toggling off cancels the glide and leaves the
  editor's normal reveal-fit scrolling untouched. Resize recenters
  immediately; reduced motion jumps with no animation frames.
- Guard release resumes without another input: a `typewriterWake` counter
  signal is bumped by `endCell`, table-grid release paths
  (`clearTableSelectionKeyboard`, `clearTableSelection`,
  `dropStaleTableSelection`, paste/drag/delete/table-op releases), and the
  window's `ui.Watch` on Quick Open and Settings closing. The mount effect
  tracks the wake signal and re-checks all guards on the next frame, so a
  guard that is already replaced (for example Escape from a cell into a grid
  selection) does not cause a transient recenter. Modals tracked by the
  effect (Mermaid, image viewer, prompt) also re-check on close.
- Limits: this is a viewport anchor, not a source change. The caret can only
  center when the scroll clamp allows it (start/end of document may clamp);
  drag-scroll/pointer selection does not freeze the anchor, and an active
  table cell/grid selection explicitly leaves the viewport alone until it
  ends.

### 2. Focus Mode

- Persist `focusMode` (bool, default false, `omitempty`) in
  `settings.json` and `shell.Preferences.FocusMode`. View menu checkbox
  **Focus Mode** (accelerator `F8`), also registered as
  `ui.Shortcut(0, ui.KeyF8)`; shell methods `FocusMode`, `SetFocusMode`,
  `ToggleFocusMode`; same persistence/broadcast path as Typewriter Mode.
- `markdown.Doc.LeafBlocks()` exposes only true leaf block ranges
  (Paragraph, Heading, ThematicBreak, CodeBlock, HTMLBlock, Table as one unit,
  MathBlock and Frontmatter, nested blocks included), excluding containers
  (Quote/List/Item/FootnoteDefinition) and table sub-row/cell blocks. The
  shell expands the leaf block(s) touched by the current selections to whole
  source lines, so a list bullet or quote marker on the active line keeps full
  contrast. Link reference definitions are consumed by the parser and have no
  leaf block, so the shell also adds each `Definition` node's full line span
  (multi-line title/destination continuations included) as a candidate.
  Container-node lines outside leaf blocks are candidates too: alert marker
  lines (`Quote.Alert` `AlertStart..AlertEnd`) and footnote definition marker
  lines (`FootnoteDefinition` `MarkerStart..MarkerEnd`, including marker-only
  definitions whose body starts on a later line and same-line definitions).
  Candidates are sorted by source line before selection, so a caret on a blank
  line or a selection touching no candidate marks the nearest candidate and a
  tie prefers the earlier source candidate (not collection order); all marker
  candidates remain selection-driven and are not permanently active. Multiple
  selections/carets keep every touched block active; a selection spanning
  blocks keeps all of them at full contrast.
- Dimming is implemented only through supported MyGo editor primitives:
  `SemanticTokens` override every byte outside the active whole-line ranges
  with a dedicated muted token, and link/code-combo semantic overlays are kept
  only inside active ranges. The dim token reuses `TokenDeleted` (otherwise
  only a fenced diff deletion line) in a Focus-specific theme where its colour
  is `Palette.Text.Alpha(0.38)`, resolved against the light/dark theme. The
  active block keeps normal prose/code/link colours; `SetFocusMode(false)`
  restores the normal theme and clears the dim overlay. Focus Mode also works
  in Source Code Mode, where it emits only the active-block complement.
- Invariants: changing mode or moving the caret reconstructs only derived
  state; source bytes, version, selections, undo history, copy/find and IME
  are untouched. Edits in Focus Mode remain ordinary one-step edits.
- Limits (explicit Scheme B): semantic tokens colour editor glyphs only.
  Table grids/cells, raw HTML blocks, images, Mermaid diagrams/cards, math
  blocks, task checkboxes and all other `editor.Blocks` widgets are rendered
  as native controls and are **not dimmed** — they keep full contrast. Only
  editor text (headings, paragraphs, list/quote text, code glyphs, etc.) is
  muted. A headless pixel probe locks this: table/HTML regions are
  pixel-identical before and after Focus Mode while an inactive editor
  paragraph dims. A fenced diff code block's deletion lines share the muted
  slot and appear muted even inside the active block. The dim alpha is fixed
  (not a preference). There is no sentence-level focus.

### 3. Native printing / print preview fallback

- MyGo beta.14 has **no native print or print-dialog API for `ui/editor`**
  content; `Page.Print()` is WebView-only. Paper therefore does not claim a
  native OS print dialog. File menu item **Print (PDF Preview)…** with
  `CmdOrCtrl+Shift+P` (Quick Open already owns `CmdOrCtrl+P`) generates a
  temporary A4 PDF from the current source and opens it with
  `mygo.Shell.OpenPath` in the user's system PDF viewer, where the user can
  print. The label, tooltip, status message and documentation state this
  fallback explicitly. No network, WebView or JavaScript is involved.
- Flow: on the UI thread `App.ExportSource()` snapshots the source. Without
  an active table cell this is strictly read-only (source, version, selection,
  dirty flag and undo unchanged). If an active table cell holds pending text,
  `ExportSource` calls `flushCell` first, which commits that cell text as an
  ordinary undoable edit (same semantics as Save/PDF export: the buffer and
  version change and an undo step exists; the main editor selection is
  unchanged), and the snapshot then contains the committed text. A background
  goroutine renders through the existing
  `writePDFForDocument` (`export.PDF` + shared Mermaid/font pipeline) into
  `os.TempDir()/paper-print-*/preview.pdf` with a private directory
  (`0700`), then opens it via `Shell.OpenPath`. Status messages:
  `Print preview PDF opened: preview.pdf (print from the system PDF viewer)`
  or `Print preview failed: <error>`. The status update is marshalled back to
  the UI thread through `Window.Update`.
- Cancel/failure/cleanup: there is no print dialog to cancel; any render,
  write, empty-path or opener failure removes the temporary directory and
  reports the error. On success the PDF is retained for the external viewer.
  Later successful prints prune `paper-print-*` snapshots older than 24 hours
  and keep at most 8 snapshots (including the current one); unrelated temp
  directories are never touched. There is no in-app print preview pane and no
  guarantee that an external viewer has finished reading a file older than
  the retention window.
- Limits: A4-only output inherits every PDF export limit (HTML/CSS subset,
  local images only, font/script limits, Mermaid rasterization, heading-only
  bookmarks). The system opener must be available; otherwise the action fails
  and cleans up. The user prints from the viewer's own dialog.

### 4. General split view — deferred

No general split view is implemented. The workbench mounts one active
`shell.App`/editor view per window (ADR 0042) and each tab owns one
`editor.State` with its own selections, scroll and derived projection;
session/recovery identity, tab focus routing, preview/settings/menu actions
and accessibility labels all assume one active view. A general split would
need a second pane coordinator over a shared buffer with independent
selection/scroll/focus, active-pane-aware commands, per-pane session state and
tests across every interactive subsystem (tables, IME, find, previews,
Mermaid full-screen) — a large architectural change, not a safe P1 addition.
The Mermaid full-screen viewer's left source/right preview split (ADR 0034
amendment) remains the only split view.

### 5. Settings, menus, shortcuts and docs

- `settings.Values` gains `Typewriter` and `FocusMode` with
  `json:"typewriter,omitempty"` and `json:"focusMode,omitempty"`; no
  migration is required beyond zero defaults. `preferencesStore` copies them
  in `ApplyShellPreferences` and `shellPreferencesFromSettings`; session
  writes and unrelated preference updates preserve them.
- View menu items are checkbox items with checked state from the current
  preferences; keyboard toggles update the existing menu item in place
  (`syncModeChecks`) without rebuilding the menu during a native click.
  Accelerators F8/F9 and `CmdOrCtrl+Shift+P` are unique in Paper's menu
  template (Quick Open keeps `CmdOrCtrl+P`).
- Docs: this ADR, README, `docs/USER_MANUAL.md` (menu/shortcut/settings/
  print preview/limitations), `all-features.md` and `docs/TESTING.md` manual
  matrix.

## Consequences

- Modes are derived view state only: Markdown source, selection, undo, dirty
  state and saved files are unchanged. Print preview is also read-only without
  an active table cell; with pending active-cell text it performs the same
  single undoable cell commit as Save/PDF export before sampling the snapshot.
  Tests assert these invariants.
- No new dependencies, no WebView/JS/network, no MyGo fork.
- Headless tests cover: settings legacy/round-trip/omission/corrupt; markdown
  leaf blocks; shell Typewriter centering across move/type/undo/IME, guards
  (modal/Mermaid/image-viewer/cell/grid/Quick Open/Settings), automatic
  resume on guard release without selection changes, resize, reduced motion
  and toggle off; markdown `LeafBlocks` true-leaf exclusions; shell Focus
  semantic tokens, active block kinds, Definition-node lines (single/multi-line
  and definitions-only), alert marker and footnote-definition marker lines
  (marker-only and same-line), source-order blank-line ties, nearest fallback,
  footnote body lines, multi-block selection, Source Mode, theme persistence, rendered light/dark
  pixel contrast, CJK/emoji/CRLF byte offsets and a pixel probe proving
  table/HTML block widgets stay full contrast; menu
  items/accelerators/uniqueness/checked sync; workbench
  persistence/broadcast/restart; print async snapshot, real A4 PDF, bounded
  pruning, failure cleanup, clean-document invariants and pending-active-cell
  flush behavior. Real-window
  behavior (native menu check marks, OS PDF viewer opening, real print
  dialogs from the viewer, physical IME/candidates and pointer scrolling)
  remains in the per-platform manual matrix.
