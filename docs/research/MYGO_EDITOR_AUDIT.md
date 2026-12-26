# MyGo Editor Capability Audit

- Audited at: 2026-12-12 (Asia/Shanghai); re-evaluated 2026-12-13 for `v1.0.0-beta.12`
- MyGo versions inspected: **v1.0.0-beta.12** (recommended pin for M0), v0.11.1 (previous
  recommendation, last stable), v0.10.0, v1.0.0-beta.11
- Go toolchain on this machine: `go1.27.4-X:nodwarf5 linux/amd64`
- Module roots used for citations: `$GOMODCACHE/github.com/egoist/mygo@v0.11.1` for
  §2–§8 (the editor semantics are unchanged in beta.12, see §2.1), and
  `…/mygo@v1.0.0-beta.12` for the version and API-surface findings in §1.1.
  Paths below are relative to a module root, e.g. `ui/editor/buffer.go:366`.
- Repository state at audit time: `main`, clean tree, single commit `431170c`, **no `go.mod`**
  (`ls go.mod` → not found; `git log --oneline` → one commit)
- Platform notes: Linux amd64, `DISPLAY=:0`, `WAYLAND_DISPLAY=wayland-0`, GTK 3 development
  headers **not** installed (`pkg-config --exists gtk+-3.0` → no). The `ui` and `ui/editor`
  packages still compile and their tests run headless on this host.

## 0. Evidence rules used here

Every claim below is either

- **VERIFIED–source**: read in the pinned module source or its in-module docs, cited by path/line;
- **VERIFIED–test**: executed in this session (command and result recorded in §9);
- **UNVERIFIED**: explicitly marked, with the experiment that would settle it.

No API name below was inferred from a demo or a web page. The in-module documentation
(`docs/ui/code-editor.md`) ships inside the same module version as the code it describes, so
documentation and implementation are version-matched.

## 1. Which MyGo version, and why it matters

`go list -m -versions github.com/egoist/mygo` (2026-12-13) lists up to `v1.0.0-beta.12`;
`go list -m github.com/egoist/mygo@latest` still resolves to **v0.11.1**, because Go orders a
pre-release below the stable release it precedes — so `go get` would silently pick the old engine.
Pin explicitly.

| Version | Published | UI engine | `SetBlocks` / `Block` |
|---|---|---|---|
| v0.10.0 | — | immediate mode (`func(c *ui.Context)`) | absent; only an unexported internal `block` |
| v0.11.1 | 2026-12-02 | immediate mode | present (`ui/editor/blocks.go:16`) |
| v1.0.0-beta.11 | 2026-12-11 | immediate mode | present; `Block.Content` drops `*ui.Context` |
| **v1.0.0-beta.12** | **2026-12-12** | **retained, signal-based** (`func()`, `ui.Signal`, `style` package) | present; same `Replacement`/`Block`/`LineStyle` semantics |

`Block` is what makes rendered tables and images possible (see §7). v0.10.0 lacks it
entirely; v0.11.1 is the last stable release, on the engine 1.0 replaces.

**Recommendation: pin `github.com/egoist/mygo v1.0.0-beta.12` for the M0 spike, and move to
`v1.0.0` when it ships.** This reverses the earlier v0.11.1 recommendation, on the evidence in
§1.1: the editor primitives we build on are unchanged, while the UI engine changed generation,
and writing the app shell on the old generation is the option with the larger one-way cost.

## 1.1 Re-evaluation for v1.0.0-beta.12

The first pass of this audit recommended v0.11.1 as the newest stable release with `Block`.
beta.12, published 2026-12-12 (09:44Z), changes the calculus:

1. **It is a different UI generation, not a point release.** `docs/ui/migration.md` (1,430 lines)
   states: *"MyGo 1.0 replaces the immediate-mode `ui` engine with a retained, signal-based
   engine… a view (`func()`) runs once… only the properties bound to changed signals update."*
   The guide is accompanied by a rewriter, `cmd/mygo/migrate_ui.go` (`mygo migrate-ui`).
   Building the shell on v0.11.1 means knowingly writing code that 1.0 removes and that only
   exists to be migrated.
2. **The editor API we depend on did not change generation.** Diffing the exported API:
   - `Buffer` methods are identical, plus `EditWithLineEndings` (new, additive).
   - `State` gains `Version`, `Refresh`, `OffsetAt`, `ScrollX`/`SetScrollX`; only `ShowHover`
     and `ShowPopup` change signature (context argument removed).
   - `SetReplacements`, `SetBlocks`, `SetLineStyles`, `LineStyle`, `Block`, `Replacement`
     keep their fields and documented semantics; the only shape change is that the `Content`
     callbacks no longer take a `*ui.Context` (a shell delta, §2.1), and `LineStyle.Font` is the
     editor's own `Font` rather than `ui.Font`.
3. **The projection example transfers verbatim.** `examples/code-editor/preview.go` keeps the
   same `livePreview` logic between v0.11.1 and beta.12; only the view wiring in `main.go`
   changed. A Markdown projection written today is not throwaway work.
4. **Behaviour is unchanged on this host.** The same editor subset run gives the same result
   (143 cases, 1 host-font failure; §9), and the parser suite still passes (`ok … 5.920s`).
5. **beta.12 fixes a fidelity bug we care about.** Its release notes list *"buffer edits keep
   explicit line endings (#2836)"*, exposed as `EditWithLineEndings`: inserted or replaced line
   breaks can carry an explicit ending, so a CRLF document stays CRLF through editing.
6. **The 1.0 line has been in stabilisation since beta.8** (releases titled "stability release"),
   with near-daily betas and no published final date.

**Cost of being wrong, both ways.** If we start on beta.12 and it breaks: the failure is
confined to the shell adapter (one file), and we can fall back to v0.11.1 for the spike while
keeping `markdown`/`projection` untouched. If we start on v0.11.1 and 1.0 ships: every view,
signal, style call and window hook must be rewritten or run through `mygo migrate-ui`.

**Operating rule that makes the beta choice safe:** exactly one package (the app shell) may
import `ui`, `style` or `editor.View`; `markdown` and `projection` must not. A beta bump then
costs one file plus a test run.

## 2. Capability table

The table is the v0.11.1 baseline: those are the semantics we build on, and they are unchanged in
beta.12 (see §1.1 and §2.1 for the calls that differ).

| Capability | API / source symbol | Verified behavior | Limitations | Evidence |
|---|---|---|---|---|
| Source text | `editor.Buffer`, `editor.NewBuffer` | Persistent chunk tree; one version shared by frames/goroutines; no locks needed on `Snapshot` | Lives in memory; saving is the app's job | `ui/editor/buffer.go:162`, `docs/ui/code-editor.md` §Buffers |
| Coordinate unit | `Pos{Line, Col}`, `Offset`, `Pos`, `Slice` | Offsets count **UTF-8 bytes**; `Pos.Col` is bytes from line start; both from 0 | Grapheme/UTF-16 conversions are the app's job | `ui/editor/buffer.go` type docs; `editor.go` `snapshot` helpers |
| Edits | `Buffer.Edit(edits ...Edit)` | All offsets are in the **pre-edit** text; overlapping edits are cut to follow the previous one; one undo step | No transaction object handed back; the app never sees a "result" struct | `ui/editor/buffer.go:366`, `Edit` in `ui/editor/state.go` |
| Change notification | `editor.Change{OldStart,OldEnd,NewStart,NewEnd}` | Documented as the shape an incremental parser consumes (tree-sitter style); changes ordered, non-overlapping | Only delivered to a `Highlighter.Edit`; there is no `OnChange` on `State` | `ui/editor/buffer.go:1228`, `Highlighter.Edit` |
| Version | `Buffer.Version()`, `Snapshot.Version()` | Monotonic per buffer; snapshot is immutable | No version is attached to replacements/blocks | `ui/editor/buffer.go:264` |
| Undo / redo | `Buffer.Undo/Redo/CanUndo/CanRedo`, `Transact(func())` | `Transact` groups many edits into one step; IME composition coalesces into one step; cancelling a composition leaves none | History is per buffer, shared by all editors showing it | `ui/editor/buffer.go:374`; tests §5 |
| Remote edits | `Buffer.EditRemote` | Applies edits outside the history and rebases undo (Zed-style); overlapping steps leave history | Only needed for external file reload / future collaboration | `ui/editor/buffer.go:511` |
| Dirty state | `MarkSaved`, `Modified`, `Set`, `Reset` | `Modified` compares text **and** line endings against the saved text | App must call `MarkSaved` after a successful write | `ui/editor/buffer.go:288,318,330,348` |
| Line endings | `LineEnding`, `SetLineEnding`, `WriteTo` | Buffer stores `\n` internally, remembers **each line's** original ending, and writes them back; mixed endings round-trip; an edit changes only endings of lines it breaks/joins | A deliberate normalization by the user is the only way to change endings | `docs/ui/code-editor.md` §Buffers; `buffer.go:239` |
| Selection / caret | `Selection{Anchor,Head}`, `State.Selections`, `SetSelections`, `Select`, `Cursor`, `CursorPos` | Byte offsets; multi-caret list; anchor/head keeps direction | Programmatic `SetSelections` does **not** clamp against hidden ranges | `ui/editor/selection.go:16`, `ui/editor/state.go:327` |
| Grapheme handling | internal `grapheme` helpers | Backspace over combining marks and clicks between graphemes are tested | Byte offsets remain the API unit | `ui/editor/grapheme_test.go` (`TestBackspaceCombiningMarks`, `TestClickBetweenGraphemes`) |
| IME composition | `ui/editor/input.go:700+`, `paint.go:604` (`paintMarked`), `state.go:152` | Composition text lands in the buffer at every caret, is underlined, commits as one undo step; cancel leaves no step; typing during composition reaches the editor alone | **No public "is composing" query**; `NoInputMethod` exists to disable IMEs entirely | `ui/editor/editor_test.go` `TestCodeEditorComposition*`; `ui/ime_undo_test.go` |
| Replacements | `editor.Replacement`, `State.SetReplacements` | Shows a byte range as `Text`, an element `Content`, or nothing; source bytes stay in the buffer (copy/find/undo/accessibility see them); carets step over the range **as one character**; an empty range costs **no** step and Backspace/Delete act on visible text; ranges move with edits and vanish with their text; empty and overlapping entries are dropped | `Content` is **one row high**; no `inclusive` flag; no per-range version | `ui/editor/replace.go:13`, `state.go:573`; §6 |
| Blocks | `editor.Block`, `State.SetBlocks` | Element **between lines**, any height, moved with its line; stands in for whole lines hidden by an empty replacement starting at a line boundary (rendered table/image pattern) | Stand-in eligibility is strict (see §7); blocks are only built when in view | `ui/editor/blocks.go:16`, `state.go:594`; `blocks_test.go` |
| Line styles | `editor.LineStyle`, `State.SetLineStyles` | Per-line `Font` + `LineHeight`; rows height follows the font; gutter, carets, selections, replacements follow; unchanged styles cost nothing | **No color, no background, no padding** in `LineStyle` — color comes from the theme/token layer, background from `LineBackgrounds` | `ui/editor/line_styles.go:13`, `state.go:621` |
| Text / line background | `State.TextBackgrounds`, `LineBackgrounds` | Fill byte ranges / line rows with a color | Kept by line number and **not** moved by edits — recompute on `Version` change | `ui/editor/state.go` field docs |
| Inlays / diagnostics / suggestion | `SetInlays`, `SetDiagnostics(version, …)`, `SetSuggestion` | Diagnostics take the buffer version they were computed from and are moved through later edits | Inlays are muted, not part of the text | `ui/editor/state.go:504` |
| Viewport | `VisibleLines`, `ViewportHeight`, `LineTop`, `ScrollTo`, `ScrollY`, `SetScrollY` | Only lines in view are laid out and painted; a million lines scroll like ten | Wrapped heights of unlaid lines are estimated | `ui/editor/state.go:392,400,650`; `replace_test.go` `TestReplacementsOnlyInView` |
| Clipboard | `ui` clipboard + editor commands | Copy takes the **source bytes**, including bytes hidden behind replacements | Some editors copy rendered text without markers — a product decision still open (§8) | `replace.go` type doc ("it copies … as it is") |
| Accessibility | `Label` on `Replacement`/`Block`; editor is a multi-line text field | Source text, replacements and blocks are exposed to assistive technology | Not exercised in this audit | `docs/ui/code-editor.md` §Accessibility |
| Headless rendering | `ui.Render(view, width, height, scale) *image.RGBA` | Draws one frame without a window, for snapshots and tests | Pixel output depends on host fonts | `ui` package docs |
| App / window | `mygo.NewWindow(mygo.WindowOptions{Content: ui.View(fn)})`, `mygo.App` | Native window; `Application` owns the event loop | Linux native UI needs GTK 3 at runtime | `docs/getting-started.md`, `WindowOptions.Content` |

### 2.1 What the v1.0.0-beta.12 engine changes for us

Only the hosting surface. The projections are unchanged; the calls that mount them differ:

| Concern | v0.11.1 (immediate mode) | v1.0.0-beta.12 (retained, signals) |
|---|---|---|
| View function | `ui.View(func(c *ui.Context))`, runs every frame | `ui.View(func())`, runs once |
| Mount the editor | `editor.View(c, st).Fill()` | `editor.View(st).Style(s.Grow(1), s.Width(s.Fill)).Focus()` |
| Recompute projection | call `SetReplacements` every frame | `ui.Effect(func(){ st.Version(); st.Selections(); ui.Untrack(...) })` — recompute when either changes |
| Widgets inside `Content` | `func(c *ui.Context, e ui.Element, r Replacement)` | `func(e ui.Element, r Replacement)` |
| Line font | `ui.Font` | `editor.Font` |
| Option changes after mount | fields read on the next frame | `st.Refresh()` (state methods refresh themselves) |
| Styling | fluent `.Padding(16).Gap(8)` | `s.Padding(16)`, `s.Gap(8)` from `github.com/egoist/mygo/style` |

Consequences for the architecture: the reactive `Effect` is a *better* fit than per-frame polling —
projection recomputes on `Version()` or selection change, which is exactly the invalidation rule
this project wants — and `ui.Untrack` makes the "compute, don't subscribe" boundary explicit.

## 3. Coordinates

The audited contract is unambiguous and matches the project's choice:

- `editor.Edit{Start, End, Text}` — byte offsets into UTF-8 source (`ui/editor/state.go`, `Edit`).
- `editor.Buffer.Pos(offset) Pos` / `Offset(p Pos)` — `Pos{Line, Col}` with `Col` in **bytes**
  from the line start, both 0-based (`ui/editor/buffer.go`).
- `Selection{Anchor, Head}` — byte offsets (`ui/editor/selection.go:16`).
- `Replacement{Start, End}`, `Block{Line}`, `Inlay{Offset}`, `Diagnostic` ranges — bytes.
- Grapheme movement, word movement and IME are handled **inside** the editor and never leak a
  grapheme index through the API.

Consequence: the project's canonical coordinate is **UTF-8 byte offset**, and the only other
coordinate the app must handle is the **line index** (`Pos.Line`, `Block.Line`). UTF-16 must
not appear anywhere except a future OS/clipboard boundary, if one ever demands it.

## 4. Source fidelity: what the buffer guarantees

1. Edits never normalize `\r\n`/`\r`: they are stored as `\n` and the per-line ending table is
   written back by `WriteTo` (`docs/ui/code-editor.md` §Buffers). A file opened and saved with
   no edits is byte-identical.
2. Replacements and blocks never change the buffer. Their own docs state the text "stays the
   buffer's" (`replace.go:13`, `blocks.go:16`), and `TestBlocksStandInEligibility` asserts
   `buf.String()` is unchanged after a stand-in block is shown.
3. A Markdown parser can therefore be a pure function of `Buffer.Snapshot()`, and every derived
   artifact can be dropped and recomputed.

## 5. Undo, IME, and transactions

- `Buffer.Transact(fn)` groups edits into one undo step (`buffer.go:374`). A formatting command
  (toggle bold) must be one `Transact`.
- Composition is one step and cancellation leaves none — asserted by
  `TestCodeEditorCompositionCancelLeavesNoUndoStep` (`ui/editor/editor_test.go`), which also
  asserts the committed step "lets go of the text it found".
- `TestCodeEditorComposition` drives two carets through `Compose("に",1) → Compose("にほ",2) →
  Type("日本")` and asserts `a日本|b` / `c日本|d`, then one `Cmd+Z` restores both.
- IME candidate-window placement is a window-level concern and is covered by `ui` tests
  (`ui/ime_undo_test.go`, `TestWidgetCompositionUndoesOnce`), not by `ui/editor`.

**What is not proven:** whether a *replacement* that overlaps a live composition range is
handled gracefully. No upstream test composes inside a hidden range. Our design avoids the
case by revealing markers on the caret's editing region (§6), but the reveal policy must be
verified with a real IME in the M0 spike.

## 6. Replacements: the projection surface

`Replacement` is the primitive the whole Live Preview design rests on. Verified semantics
(`ui/editor/replace.go:13`, `state.go:573`, `docs/ui/code-editor.md` §Replacing ranges):

- A range can show `Text`, a `Content` element, or nothing.
- **Caret stepping**: with `a **b** c` and replacements hiding `**` at `[2,4)` and `[5,7)`, the
  caret walks `1 → 4 → 7 → 8` and back `5 → 2 → 1` — it never stops inside hidden bytes
  (`TestReplacementsHiddenCostNoStep`).
- **Deletion**: `Backspace` at 4 deletes the visible space at `[1,2)`, not the hidden `**`;
  `Delete` at 5 deletes the visible `b` at `[4,5)`. Result strings are asserted exactly.
- **Selection** across a hidden range includes the hidden bytes: `Shift+Right` from 2 selects
  `[2,6)` (`TestReplacementsCaretsStepOver`). Copy therefore yields source with markers — see §8.
- **Empty ranges are dropped, overlapping ranges are dropped** (`setReplacements` in
  `replace.go`, and `TestReplacementsNormalized`). This is why the example's `hide(2,4)` style
  helpers can be emitted naively.
- **Movement**: ranges move with edits and are removed when their text is deleted
  (`TestReplacementsMoveWithEdits`), and `State.Replacements()` hands them back as moved.
- **Cost**: only the lines in view are laid out, and only lines whose replacements changed are
  laid out again, so recomputing the whole document's replacements every frame is the intended
  usage (`docs/ui/code-editor.md` §Replacing ranges; `TestReplacementsOnlyInView`).
- **Height**: `Content` is placed at `H: l.rowHeight` (`replace.go:372`) — one row. Anything
  taller is a `Block`.

## 7. Blocks: the rendered table/image path

`editor.Block` (`ui/editor/blocks.go:16`) is an element **between** lines, with its own height.

Stand-in rules (verified in `blocks_test.go`):

- A block shows *in place of* lines only when an **empty** replacement covers those lines
  **from the start of a line through a newline**, and those lines are not currently shown
  (`TestBlocksStandInEligibility`: whole-line empty → stands; mid-line empty → does not;
  non-empty text → does not).
- Carets stop on a stand-in **once**, at the replacement's start; a press on the block puts the
  caret there; deleting next to it deletes all of it (`docs/ui/code-editor.md` §Blocks between
  lines).
- With a `LineStyle` and `CursorShape`, a bar/block caret spans the stand-in's height.
- `TestBlocksStandInReveal` asserts that clearing the replacement and the block restores the
  source lines — the reveal path is just "stop emitting the replacement".

The shipped example demonstrates the intended use for both tables and images
(`examples/code-editor/preview.go`, `tableBlock`, `imageBlock`) and asserts it in
`examples/code-editor/preview_test.go`.

## 8. Open questions this audit could not settle

1. **Reveal granularity.** The example reveals by *caret line* (`carets[i]` in
   `examples/code-editor/preview.go`); Silkdown documents that some editors reveal by *block*
   and others by *line*. The project chooses its own reveal granularity in ADR 0004; this is a
   product decision plus a spike, not an API question.
2. **Copy semantics.** Because hidden bytes stay in the buffer, `Cmd+C` copies Markdown source
   with markers. Some editors copy rendered text. Decide before M1; the editor corpus is right,
   but a copy filter would have to be app-level.
3. **Live composition inside a replacement.** Needs a real IME test (§5).
4. **Heading color/decoration.** `LineStyle` carries only font and line height; heading text
   color must come from `Theme`/token colours or `TextBackgrounds`. Verify visually in M0.
5. **Stale async projection.** `SetReplacements`/`SetBlocks` accept no version. If projection
   ever moves off the UI thread, the app must guard with `Snapshot.Version()` itself.
6. **Font-metric dependence of layout tests.** See §9 — one upstream test fails on this host
   purely because wrap row counts depend on the installed font.

## 9. Commands actually run and their results

All from scratch modules outside the repository (`/tmp/mygo-s11` requiring
`github.com/egoist/mygo v0.11.1`, `/tmp/mygo-b12` requiring `v1.0.0-beta.12`). Nothing was added
to the project.

| Command | Result |
|---|---|
| `go test github.com/egoist/mygo/ui/markdown/parser` (v0.11.1) | `ok … 5.626s` — includes the CommonMark 0.31.2 and GFM spec example tests |
| `go test -run 'TestReplacements\|TestBlocksStandIn\|TestCodeEditorComposition\|TestBackspaceCombiningMarks\|TestClickBetweenGraphemes' github.com/egoist/mygo/ui/editor` (v0.11.1) | 143 cases run, 40 top-level passes, **1 failure**: `TestReplacementsWrap`: `wrapped into 2 rows, want 3` |
| `go test github.com/egoist/mygo/ui/markdown/parser` (v1.0.0-beta.12) | `ok … 5.920s` |
| the same editor subset (v1.0.0-beta.12) | 143 cases run, 40 top-level passes, **the same single failure** `TestReplacementsWrap` |
| `go doc` on `ui/editor`, `ui/markdown/parser` | API surface recorded in §2 and in `MARKDOWN_ENGINE_RESEARCH.md` |
| `diff -rq` beta.11 vs beta.12 on `ui/editor`, `ui/markdown/parser`, `examples/code-editor` | editor: 17 files differ; parser: identical; `preview.go`: identical |

The single failure is a host-font issue, not a semantic one: the test wraps 150 `x`
characters and expects 3 rows, which depends on the installed monospaced font's advance and the
test editor's width (`ui/editor/replace_test.go`, `TestReplacementsWrap`). It is recorded here
because it constrains **our** test style: assert cursor offsets, buffer bytes and replacement
ranges, never row counts. Its recurrence with the identical message on beta.12 is also evidence
that the editor's layout behaviour did not change between the two generations.

## 10. Findings

### Safe to reuse as-is

- `Buffer` as the single authoritative text, including undo, dirty state and per-line endings.
- `Edit`/`Transact` as the only way commands mutate text.
- `Selection`/`Selections` in byte offsets.
- IME composition, including its undo grouping.
- `SetReplacements` for marker hiding, checkbox widgets and inline decorations.
- `SetBlocks` for table/image stand-ins.
- `SetLineStyles` for heading typography.
- `VisibleLines`/`LineTop` for viewport-bounded work.

### Requires a thin adapter (ours)

- A `projection` layer that maps a parser tree + selections into
  `[]Replacement`/`[]Block`/`[]LineStyle`, rebuilt from `Snapshot` whenever the buffer version or
  the selections change (`ui.Effect` in the 1.0 engine).
- An app-shell adapter that is the **only** place importing `ui`, `style` or `editor.View`, so a
  MyGo major bump is a one-file change.
- A document controller that owns open/save/`MarkSaved`/external reload (`EditRemote`).
- A version guard if any projection work ever leaves the UI thread.
- A copy filter, if product decides copied text should drop markers.

### Unsupported today / risky

- No public composition-state query (drives a reveal-freeze policy if we ever need one).
- No `inclusive` flag on replacements: a programmatic selection can land inside hidden bytes.
- `LineStyle` cannot color or pad a line.
- Layout-level assertions are host-font dependent.

### Recommendation

- **Pin `v1.0.0-beta.12` for M0**, with our own projection layer and a one-file shell adapter.
  No fork, no upstream patch. The audit found no blocking gap for the M0 scope (headings,
  emphasis, code spans, links, bullets, marker reveal, IME, undo, byte-exact save), and the
  editor primitives are identical across v0.11.1 and beta.12.
- **Do not ship on a beta.** Gate the product baseline on `v1.0.0`; treat the move from beta.12
  to final as a scheduled bump with the same spike tests re-run.
- If beta.12 blocks the spike, fall back to v0.11.1 **for the shell only** while keeping
  `markdown`/`projection` unchanged; do not migrate the whole project backwards.
- Re-open the platform question only if the M0 spike fails on **reveal + IME** or on
  **selection/copy semantics** — those are the two interaction areas where upstream tests do
  not already answer our question.
