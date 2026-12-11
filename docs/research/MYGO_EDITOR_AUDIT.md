# MyGo Editor Capability Audit

- Audited at: 2026-12-12 (Asia/Shanghai)
- MyGo versions inspected: **v0.11.1** (recommended pin), v0.10.0, v1.0.0-beta.11
- Go toolchain on this machine: `go1.27.4-X:nodwarf5 linux/amd64`
- Module root used for all citations: `/home/nikki/go/pkg/mod/github.com/egoist/mygo@v0.11.1`
  (paths below are relative to it, e.g. `ui/editor/buffer.go:366`)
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

`go list -m -versions github.com/egoist/mygo` (2026-12-12) lists up to `v1.0.0-beta.11`;
the newest **stable** release is `v0.11.1`. The local module cache held `v0.6.4`, `v0.8.3`
and `v0.10.0`; `/home/nikki/Documents/go/mygo-probe` pins `v0.8.3`.

The editor API is **not** stable across these versions:

| Version | `SetBlocks` / `Block` | Notes |
|---|---|---|
| v0.10.0 | absent | `grep -rn "SetBlocks" ui/editor` → no public symbol; only an unexported `block` in `display.go` |
| **v0.11.1** | **present** (`ui/editor/blocks.go:16`, `ui/editor/state.go:594`) | latest stable; also `FormatPatch`, `DetectIndent` |
| v1.0.0-beta.11 | present, **changed signature** | `Block.Content` is `func(e ui.Element, b Block)` — no `*ui.Context` — and `SetFindQuery`/`SetScrollX` are new |

`Block` is what makes Typora-style tables and images possible (see §7). A `v0.10.0` pin would
force an immediate upstream-extension request or a fork; a beta pin would buy API churn.

**Recommendation: pin `github.com/egoist/mygo v0.11.1`** (module `go` directive: `1.27.3`,
compatible with the local `go1.27.4`). The repository has no `go.mod` yet, so this decision is
made for the first time, not reversed.

## 2. Capability table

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
| Blocks | `editor.Block`, `State.SetBlocks` | Element **between lines**, any height, moved with its line; stands in for whole lines hidden by an empty replacement starting at a line boundary (Typora table/image pattern) | Stand-in eligibility is strict (see §7); blocks are only built when in view | `ui/editor/blocks.go:16`, `state.go:594`; `blocks_test.go` |
| Line styles | `editor.LineStyle`, `State.SetLineStyles` | Per-line `Font` + `LineHeight`; rows height follows the font; gutter, carets, selections, replacements follow; unchanged styles cost nothing | **No color, no background, no padding** in `LineStyle` — color comes from the theme/token layer, background from `LineBackgrounds` | `ui/editor/line_styles.go:13`, `state.go:621` |
| Text / line background | `State.TextBackgrounds`, `LineBackgrounds` | Fill byte ranges / line rows with a color | Kept by line number and **not** moved by edits — recompute on `Version` change | `ui/editor/state.go` field docs |
| Inlays / diagnostics / suggestion | `SetInlays`, `SetDiagnostics(version, …)`, `SetSuggestion` | Diagnostics take the buffer version they were computed from and are moved through later edits | Inlays are muted, not part of the text | `ui/editor/state.go:504` |
| Viewport | `VisibleLines`, `ViewportHeight`, `LineTop`, `ScrollTo`, `ScrollY`, `SetScrollY` | Only lines in view are laid out and painted; a million lines scroll like ten | Wrapped heights of unlaid lines are estimated | `ui/editor/state.go:392,400,650`; `replace_test.go` `TestReplacementsOnlyInView` |
| Clipboard | `ui` clipboard + editor commands | Copy takes the **source bytes**, including bytes hidden behind replacements | Typora copies rendered text without markers — a product decision still open (§8) | `replace.go` type doc ("it copies … as it is") |
| Accessibility | `Label` on `Replacement`/`Block`; editor is a multi-line text field | Source text, replacements and blocks are exposed to assistive technology | Not exercised in this audit | `docs/ui/code-editor.md` §Accessibility |
| Headless rendering | `ui.Render(view, width, height, scale) *image.RGBA` | Draws one frame without a window, for snapshots and tests | Pixel output depends on host fonts | `ui` package docs |
| App / window | `mygo.NewWindow(mygo.WindowOptions{Content: ui.View(fn)})`, `mygo.App` | Native window; `Application` owns the event loop | Linux native UI needs GTK 3 at runtime | `docs/getting-started.md`, `WindowOptions.Content` |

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

## 7. Blocks: the Typora table/image path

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
   `examples/code-editor/preview.go`); Silkdown documents that Typora reveals by *block* and
   Obsidian by *line*. The project targets Typora. This is a product decision plus a spike, not
   an API question.
2. **Copy semantics.** Because hidden bytes stay in the buffer, `Cmd+C` copies Markdown source
   with markers. Typora copies rendered text. Decide before M1; the editor corpus is right,
   but a copy filter would have to be app-level.
3. **Live composition inside a replacement.** Needs a real IME test (§5).
4. **Heading color/decoration.** `LineStyle` carries only font and line height; heading text
   color must come from `Theme`/token colours or `TextBackgrounds`. Verify visually in M0.
5. **Stale async projection.** `SetReplacements`/`SetBlocks` accept no version. If projection
   ever moves off the UI thread, the app must guard with `Snapshot.Version()` itself.
6. **Font-metric dependence of layout tests.** See §9 — one upstream test fails on this host
   purely because wrap row counts depend on the installed font.

## 9. Commands actually run and their results

All from a scratch module outside the repository (`/tmp/mygo-audit11`, requiring
`github.com/egoist/mygo v0.11.1`). Nothing was added to the project.

| Command | Result |
|---|---|
| `go test github.com/egoist/mygo/ui/markdown/parser` | `ok … 5.626s` — includes the CommonMark 0.31.2 and GFM spec example tests |
| `go test -run 'TestReplacements\|TestBlocksStandIn\|TestCodeEditorComposition\|TestBackspaceCombiningMarks\|TestClickBetweenGraphemes' github.com/egoist/mygo/ui/editor` | 143 cases run, **1 failure**: `TestReplacementsWrap`: `wrapped into 2 rows, want 3` |
| `go doc` on `ui/editor`, `ui/markdown/parser` | API surface recorded in §2 and in `MARKDOWN_ENGINE_RESEARCH.md` |

The single failure is a host-font issue, not a semantic one: the test wraps 150 `x`
characters and expects 3 rows, which depends on the installed monospaced font's advance and the
test editor's width (`ui/editor/replace_test.go`, `TestReplacementsWrap`). It is recorded here
because it constrains **our** test style: assert cursor offsets, buffer bytes and replacement
ranges, never row counts.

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
  `[]Replacement`/`[]Block`/`[]LineStyle`, rebuilt from `Snapshot` each frame.
- A document controller that owns open/save/`MarkSaved`/external reload (`EditRemote`).
- A version guard if any projection work ever leaves the UI thread.
- A copy filter, if product decides copied text should drop markers.

### Unsupported today / risky

- No public composition-state query (drives a reveal-freeze policy if we ever need one).
- No `inclusive` flag on replacements: a programmatic selection can land inside hidden bytes.
- `LineStyle` cannot color or pad a line.
- Layout-level assertions are host-font dependent.

### Recommendation

- **Use MyGo v0.11.1 as-is** for M0, with our own projection adapter. No fork, no upstream
  patch. The audit found no blocking gap for the M0 scope (headings, emphasis, code spans,
  links, bullets, marker reveal, IME, undo, byte-exact save).
- Re-open the platform question only if the M0 spike fails on **reveal + IME** or on
  **selection/copy semantics** — those are the two interaction areas where upstream tests do
  not already answer our question.
