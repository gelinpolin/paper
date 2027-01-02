# Architecture Baseline

Status: baseline, verified through the M0 spike. MyGo **v1.0.0-beta.12** was the audited platform
(`docs/research/MYGO_EDITOR_AUDIT.md`); the current pin is **v1.0.0-beta.19** (2026-12-30 bump;
accessibility callback migrated to `ui.AccessText` on beta.16, Settings form stacked for narrow
dialogs and parser labels follow Unicode case folding on beta.19); the parser boundary is decided in
`docs/decisions/0003-markdown-parser-boundary.md` and the reveal policy in
`docs/decisions/0004-live-preview-reveal.md`. M0's code lives in `internal/markdown`,
`internal/projection`, `internal/document`, `internal/editing` and `internal/shell`.

## 1. Source-First Data Flow

```text
User input / commands
        |
        v
MyGo editor Buffer (authoritative Markdown source)
        |
        +---- edit/version events
                  |
                  v
            Markdown parser
                  |
            syntax tree + source ranges
                  |
                  v
            Projection builder <---- caret / selection / editor state
                  |
            replacements / blocks / line styles
                  |
                  v
            MyGo Native editor layout and renderer
```

All parser, projection and layout output is derived state. The buffer is authoritative.

## 2. Responsibilities

- `document/`: document lifecycle and a narrow adapter around the verified MyGo editor Buffer. Do not duplicate the Buffer or undo stack without an ADR.
- `markdown/`: Markdown parsing, syntax nodes, source ranges and parser invalidation. Its public API must stay independent of MyGo; internally it wraps MyGo's parser (ADR 0003), so no MyGo type may leak through it.
- `projection/`: convert syntax + caret/selection state into visual decorations/replacements/blocks. Never mutate the source.
- `editor/`: editor controller, commands and mapping between user operations and source-buffer transactions (implemented as `internal/editing` plus command routing in `internal/shell`).
- `layout/`: only custom layout behavior not already supplied by MyGo.
- `storage/`: load/save, atomic replacement where supported, recovery and external-change handling (implemented by `main`'s `workbench.go`, `internal/recovery`, `internal/settings`, `internal/workspace`, `internal/assets` and export paths in `internal/export`). The workspace file tree reads only single directories through `internal/workspace.ListDir`; `internal/shell` lazily materializes the root and expanded folders on worker goroutines and applies posted results on the UI thread (ADR 0053).
- `i18n/`: pure-Go interface message catalog (English text as key plus Simplified Chinese map) shared by `internal/settings`, `internal/shell` and `main`. It has no MyGo import; localization is derived presentation state and never edits Markdown source, selection or history (ADR 0052).
- `theme/`: pure-Go canonical appearance IDs (`system`, `light`, `dark` and named coding themes) shared by `internal/settings` and `internal/shell`; the shell's `themes.go` owns the named MyGo/editor palettes and derived Markdown colors (ADR 0054).

The exact package layout changed during implementation; the responsibilities above map to the packages listed in `docs/USER_MANUAL.md` section 3.2. `internal/boundary` checks import separation for the UI-generation boundary, the parser boundary and Untie/goja confinement (markdown, projection, document, editing, mermaid, math and export); it does not enforce every responsibility listed here.

## 3. MyGo Integration Strategy

Verified against `github.com/egoist/mygo` v0.11.1 and v1.0.0-beta.12; the current pin is
v1.0.0-beta.19 (2026-12-30 bump; beta.16 replaced `Element.Access` with `ui.AccessText` in
`internal/shell`; beta.19 keeps dialogs inside narrow windows). Citations are in
`docs/research/MYGO_EDITOR_AUDIT.md`. The projection surface is exactly four primitives:

- `editor.Buffer` — the authoritative source text: UTF-8 byte offsets, per-line line endings,
  undo/redo, `Transact` for one-step commands, `Snapshot` + `Version` for immutable reads.
- `SetReplacements` — show a byte range as text, an element, or nothing. The source bytes remain
  in the buffer; carets step over a range as one character and an empty range costs no step.
- `SetBlocks` — an element between lines, used to stand in for whole lines hidden by an empty
  replacement (table, image). This is the only way to render anything taller than one row.
- `SetLineStyles` — per-line font and line height, for headings.

`Selection` is byte offsets; IME composition, undo grouping and viewport-bounded layout are the
editor's responsibility and are verified by upstream tests. What is **not** provided and must be
ours: the projection itself, its version guard, and any copy filtering.

Do not assume the editor renders a rich document: replacements are one row high, blocks are
stand-ins for hidden lines, and line styles carry typography only (no colour, no padding).

**UI-generation boundary.** MyGo 1.0 replaced the immediate-mode `ui` engine with a retained,
signal-based one (`View(st)` instead of `View(c, st)`, `*ui.Signal`, `github.com/egoist/mygo/style`).
The editor primitives above are identical across the two, so exactly one package — the app shell —
may import `ui`, `style` or `editor.View`. `markdown` and `projection` must not, so a MyGo major
bump, or a fallback to the previous generation, is a one-file change.

## 4. Source Coordinates

Canonical coordinate: **UTF-8 byte offset**, matching `editor.Buffer` (`Pos{Line, Col}` with
`Col` in bytes) and the parser's `Block.Start/End` and `Inline.Start/End`. The only second
coordinate the application owns is the **line index**. Explicitly distinguish:

- UTF-8 byte offset: source slicing and parser ranges.
- Unicode scalar/rune index: code-point iteration.
- Grapheme cluster: user-perceived character movement/deletion.
- UTF-16 offset: only at an OS or clipboard boundary that actually demands it. None exists today.

Verified: the editor's cursor motion, word motion, backspace and IME commit are grapheme-aware
internally while every public offset is bytes, so the application never converts between grapheme
positions and offsets. Keep it that way. Tests must cover CJK, emoji, combining marks, ZWJ
sequences and mixed line endings.

## 5. Parser Strategy

Decided in ADR 0003: parse with MyGo's `ui/markdown/parser` behind the local `markdown` package.
It returns byte ranges that **include delimiters** for every block and inline, decoded text
alongside the raw range, `Block.Open` for incomplete input and `Inline.Pending` for a link being
typed. Goldmark is not a runtime dependency; it is at most a conformance oracle in a separate
test tool.

The M0 subset was headings, emphasis/strong, code spans, links and bullet lists. Later milestones
implemented tables, images, fenced code blocks, HTML/CSS, math and Mermaid (ADRs 0013, 0018,
0028, 0032); see `docs/USER_MANUAL.md` and `all-features.md` for the current coverage.

Incremental parsing is a later optimization; the parser exposes `Document.Edit`. A safe
implementation must:

- Receive a precise edit description and source document version.
- Determine a conservative dirty region.
- Expand invalidation across structural boundaries when needed (for example fenced code boundaries or list nesting).
- Reuse unaffected nodes only when their ranges and identities can be updated safely.
- Fall back to full parse when uncertain.
- Reject stale asynchronous results whose source version is no longer current.

## 6. Projection and Mapping

Projection computes how source ranges appear without changing source. It must account for:

- Markers hidden outside the active editing context.
- Markers revealed around the caret or selection.
- Atomic ranges and cursor movement over hidden syntax.
- Replacements that render visible text or widgets.
- Mapping hit-test and visual caret positions back to source positions.

Verified behaviour that the projection relies on: the editor keeps the source bytes behind a
replacement, steps carets over it as one character, skips empty ranges entirely, moves ranges
through edits, and reuses unchanged line layouts, so recomputing the whole document's
replacements is cheap. In the 1.0 engine that recomputation belongs in a `ui.Effect` that reads
`st.Version()` and `st.Selections()` — the same invalidation rule the parser gets from document
versions. What the editor does **not** do: clamp a programmatic selection out of a hidden range,
and keep a hidden range out of a copied selection.

**Decided — reveal granularity (ADR 0004).** Inline constructs reveal span by span: a construct's
markers show when a selection touches its range, boundaries included, and hide otherwise.
Headings and list markers span a line, so they reveal when the caret is on that line. Line- and
block-granularity were implemented and compared (`projection.RevealLine`,
`projection.RevealBlock`) and rejected: they show syntax the user is not editing.

**Decided — copy semantics (ADR 0007).** `Cmd/Ctrl+C` copies rendered text, removing markers
only for structures fully contained in the selection; `Cmd/Ctrl+Shift+C` copies exact source
text. The shell tests cover both paths (`TestCopyRenderedAndSourceAcrossConstructs`,
`TestCopyFiltered`), and copying never changes the source.

**Decided — inline faces (ADR 0005, 0029).** The projection returns runs for strong, emphasis,
strikethrough, inline code and `<u>/<ins>` underline, in source bytes with delimiters included,
and `resolveRuns` unions every covering face into one `Style` bitmask (15 combinations of
bold/italic/strike/code, plus underline). `internal/shell` maps each non-underline combination to a
dedicated `editor.TokenKind` and an `editorTheme` `TokenStyle` with matching Bold/Italic/
Strikethrough/Font flags and prose or code colour; `TokenCode` and code combinations use
monospace. MyGo still has only 25 token kinds, so underline uses the single spare slot
(`TokenInvalid`, `Palette.Text` + Underline) and underline compositions with other faces cannot
render simultaneously; inactive table cells use `ui.RichText` runs that can stack all faces.
Fenced-code syntax tokens are remapped by `codeTokenKind` into a category palette that keeps
MyGo's default colours and leaves prose combination slots free. `TokenDeleted` keeps its diff red.
The editor maps token ends from source bytes to displayed bytes, so faces survive hidden markers.
Shortcut alignment, Source Code Mode and the editing command layer are recorded in ADR 0029.

## 7. Editing Transactions

All user-visible operations must become edits against the source buffer. Examples: toggle bold inserts/removes Markdown delimiters; heading commands update the source prefix; task checkbox changes the task marker in source.

Reuse MyGo transaction/history functionality where suitable. Any custom transaction layer must have a documented reason and tests for atomic undo/redo, selection restoration and IME interaction.

## 8. Async Work and Versioning

Each committed source change must advance a monotonically increasing document version or use an equivalent stable identity. Background parse/layout results carry the version they were computed from. Apply only if the version is still current; otherwise discard/recompute.

Never let older work overwrite a newer projection.

## 9. Persistence

- Keep `.md` source as the document format.
- Preserve line endings and encoding policy explicitly.
- Save through a safe temporary-file/replace strategy where supported.
- Do not clear dirty state until the saved version is known to match the current source.
- A save failure must not discard in-memory edits.
- Crash recovery must be separate from the normal Markdown file and must be tested.

## 10. Performance Philosophy

Measure before optimizing. Establish fixtures and benchmarks for small, medium and large documents. Track input latency, parse cost, projection cost, layout cost, scroll frame stability and memory. Avoid claiming performance targets without a reproducible test setup.
