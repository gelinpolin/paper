# M0 Spike — Single-File Live Preview over MyGo v1.0.0-beta.12

- Status: **Approved 2026-12-13; tracked as [gelinpolin/paper#1](https://github.com/gelinpolin/paper/issues/1).**
- Milestone: M0 (no GitHub milestone exists; tracked in `docs/ROADMAP.md`)

> GitHub issue #1 is the tracker and the copy a Developer session claims. This file is the
> repository copy of the approved scope, kept so the acceptance criteria survive independently of
> the issue tracker. When the scope changes, update both.
- Type: technical spike
- Related: ADR 0001, ADR 0002 (verified), ADR 0003 (Proposed)
- Evidence base: `docs/research/MYGO_EDITOR_AUDIT.md`,
  `docs/research/MARKDOWN_ENGINE_RESEARCH.md`

## Context

The platform and parser audits are complete. MyGo (pinned `v1.0.0-beta.12`; the editor primitives
are the same as the v0.11.1 baseline) provides the primitive set the product needs (`Buffer`, `Selection`, IME, undo, `SetReplacements`, `SetBlocks`, `SetLineStyles`), and
MyGo's Markdown parser returns byte ranges that include delimiters. What remains unproven is the
**interaction loop**: does a source-first projection over these primitives behave like a Live Preview editor for
caret movement, selection, deletion, undo and IME — and can the document round-trip byte-exactly?

This spike answers that with the smallest end-to-end slice. It is not a product feature and not a
parser project.

## Problem / Desired Outcome

One Markdown file, opened from a path, edited in a native MyGo window with Live Preview marker
hiding on a five-construct subset, saved back without a single byte changed other than the user's
edits.

## Expected Behavior

- `paper <file.md>` opens the file in a native window.
- Headings render in larger type; `#` markers are visible when editing that line and hidden
  otherwise.
- `**bold**`, `*italic*`, `` `code` `` and `[text](url)` hide their markers unless the caret or
  selection is in the relevant span (final granularity: see AC-6).
- Bullet `- ` hides and shows the same way; no custom bullet glyph is required in M0.
- Arrow keys never stop inside hidden bytes; Backspace/Delete act on visible characters only
  (this is the editor's verified behaviour, and the spike confirms our projections do not break
  it).
- Typing, deleting, undo/redo and Chinese IME composition work with markers nearby.
- `Cmd/Ctrl+S` writes the file; closing and reopening yields the same bytes as the saved buffer.

## Acceptance Criteria

Each criterion is verifiable without a GPU unless marked manual.

- [ ] **AC-1 Build**: `go.mod` exists (module `github.com/gelinpolin/paper`, per the git remote)
      and pins `github.com/egoist/mygo v1.0.0-beta.12`; no other direct dependency;
      `go build ./...`, `go vet ./...` and `gofmt -l .` are clean.
- [ ] **AC-2 Parse → project**: a pure function maps (`Buffer.Snapshot`, selections) to the
      project's own span model for the five constructs, using MyGo's parser through the local
      `markdown` package, and a shell adapter converts that to `[]editor.Replacement` +
      `[]editor.LineStyle`. No MyGo type escapes `markdown`, and only the app shell imports
      `ui`, `style` or `editor.View`.
- [ ] **AC-3 Span precision**: table-driven tests assert exact byte ranges for each construct on
      a fixture set, including: `*a*`, `**a**`, `***a***`, `` `a` ``, `[t](u)`, `[t](<u v>)`,
      `# h`, `## h`, `- x`, CJK inside each, and an incomplete `**a` at end of file.
- [ ] **AC-4 No second document model**: deleting every derived structure and rebuilding from the
      `Snapshot` produces byte-identical replacement/line-style output. Asserted as a test.
- [ ] **AC-5 Byte-exact persistence**: for fixtures covering LF, CRLF, lone CR, mixed endings, a
      missing final newline, CJK, emoji with ZWJ, and combining marks, `Buffer.WriteTo` output
      equals the input bytes. A round-trip test asserts `bytes.Equal`. Editing commands use
      `EditWithLineEndings` so inserted breaks keep the document's ending.
- [ ] **AC-6 Reveal decision recorded**: the spike compares (a) caret-line reveal, (b) enclosing
      block reveal, (c) span-adjacent reveal, on a fixture with nested emphasis and a link inside
      a heading, with projection recomputed in a `ui.Effect` over `st.Version()` and
      `st.Selections()`; the chosen policy and its consequences are written in a new ADR.
- [ ] **AC-7 Caret and selection**: tests assert right/left arrow steps over `**` as one stop,
      Shift+Right across a hidden range, Backspace at a hidden range deletes the visible character
      before it, and vertical movement across a hidden line behaves.
- [ ] **AC-8 Undo granularity**: toggling emphasis over a selection is one undo step, restores the
      exact previous bytes and selection, and leaves `Modified()` correct.
- [ ] **AC-9 IME (manual, required)**: composing `你好` immediately before and after a `**`
      delimiter produces the expected bytes, commits in one undo step, and cancels cleanly.
      Result recorded in the handoff with the IME used.
- [ ] **AC-10 Copy semantics recorded**: the spike documents what `Cmd+C` yields over hidden
      markers and records a decision (source or rendered) for M1.
- [ ] **AC-11 Scope guard**: no tables, images, fenced code rendering, storage recovery, settings,
      multiple documents or custom text editing. If MyGo lacks something required for AC-1..AC-10,
      record it as an upstream limitation instead of working around it with a second text model.

## Scope

### In scope

- `go.mod`, a `main.go`, a `markdown` adapter package and a `projection` package.
- The five inline/line constructs above and caret-driven reveal.
- Byte-exact save and round-trip tests.
- Two short ADRs (reveal policy, copy semantics) and a handoff.

### Out of scope

- Tables, images, block quotes, nested lists, task lists, code-block rendering, maths.
- Find/replace, outline, settings, themes, animation.
- Crash recovery, external-change detection, multi-file windows.
- Any performance work beyond "does not obviously stall while typing".

## Technical Notes

Verified constraints (see audit; do not re-derive). The pin is the 1.0 engine, so the hosting
API is `editor.View(st)`, `*ui.Signal`, and `github.com/egoist/mygo/style`; the editor primitives
are the same as the v0.11.1 baseline:

- Offsets are UTF-8 bytes everywhere; `Pos{Line, Col}` has `Col` in bytes.
- `Buffer.Edit` offsets are in the pre-edit text; `Transact` groups edits into one undo step.
- Replacements keep the source bytes; `Content` is one row high; taller elements need `Block`.
- `LineStyle` carries font and line height only — heading colour is not settable there.
- MyGo's parser yields delimiter-inclusive byte spans, decoded text and `Open`/`Pending` flags.
- `ui.Render(func(), w, h, scale)` draws a frame without a window, for optional screenshot tests.

Hypotheses to test, not constraints:

- That span-adjacent reveal feels better than line reveal for inline markers.
- That composing next to a hidden marker is safe without an explicit "freezing" mechanism.

## Dependencies / Related Work

- Depends on: approval of this issue.
- Related: ADR 0002 (platform), ADR 0003 (parser boundary).
- Blocks: M1.

## Validation

- Automated: `go test ./...` (unit tests for spans, reveal selection, undo step, round-trip),
  `go vet ./...`, `gofmt -l .`.
- Manual: open a real file, type CJK with an IME, save, `sha256sum` before/after.
- Measurements: none required; record any visible typing stall as a note.

## Labels / Milestone

Milestone: none exists in `gelinpolin/paper` (checked 2026-12-12); do not invent one.

Labels: the repository has only GitHub's default labels. `enhancement` fits; no project-specific
label exists. The repository had zero issues at that time, so there was no duplicate to link.

GitHub state inspected read-only on 2026-12-12: `gh repo view gelinpolin/paper` (issues enabled,
default branch `main`), `gh issue list --state all` (empty), `gh api
repos/gelinpolin/paper/milestones` (`[]`).
