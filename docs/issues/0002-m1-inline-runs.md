# M1a — Inline Runs, Links, and External-Change Guard

- Status: **Closed 2026-12-13** after the review fixes merged. The owner removed the Ctrl+Shift+R
  shortcut and the "Opening …" status, so AC-7's reload half is waived; the save-refusal status
  remains. See `docs/PROJECT_STATE.md` for the final acceptance notes.
- Milestone: M1
- Type: feature slice
- Related: ADR 0001, ADR 0003, ADR 0004, M0 issue #1
- Evidence base: `docs/research/MYGO_EDITOR_AUDIT.md`; a probe of MyGo's token pipeline
  (2026-12-13)

## Context

M0 hides Markdown markers but does not style what they wrap: `**bold**` renders as "bold" in the
editor's regular face, and links are inert. M0 also saves without noticing that the file changed
underneath it.

The audit and a follow-up probe show the editor can style runs of a line:

- `syntax.Token{End int, Kind TokenKind}` — tokens are appended in order, each starting where the
  previous ended, and **`End` is a source byte offset**: `ui/editor/view.go` `facesOf` maps it
  with `l.toDisp(t.End, false)`, so a token survives a replacement hiding bytes before it.
- `syntax.Language` has a `Tokenizer` field, so a Markdown language can be constructed with our
  own tokenizer.
- `Theme.Tokens [tokenKinds]TokenStyle`, and `TokenStyle{Color style.Color, Italic, Bold bool}` —
  enough for bold, italic and a colour for code spans.
- `State.OnDefinition func(offset int)` fires on Cmd+click over a byte offset, and
  `(*ui.Context).OpenURL` opens a URL; MyGo's `apptest.OpenedURLs` records what was opened, so the
  link path is testable.

## Problem / Desired Outcome

An editor where `**bold**` looks bold, `*italic*` looks italic, `` `code` `` is tinted, a
Cmd+click on a link opens it, and saving cannot silently overwrite a file someone else changed.

## Expected Behavior

- With the caret elsewhere, `**bold**` shows **bold**, `*italic*` shows *italic*, and `` `code` ``
  is tinted, with their markers still hidden.
- With the caret in a construct, its markers show as in M0 and the text keeps its face.
- Cmd+click on `[text](https://…)` opens the destination; `mailto:` opens the mail client; a
  relative path or `#anchor` does nothing in M1 (recorded as out of scope).
- If the file changed on disk since it was opened or last saved and the buffer has edits, saving
  refuses, says so, and leaves the buffer and the file alone. A `Reload` command (Cmd+Shift+R)
  rereads the file and clears the history, as `EditRemote` with a full replacement would not.
- Everything M0 guarantees still holds: byte-exact save, one-step undo, span reveal, and the
  shell-only UI boundary.

## Acceptance Criteria

- [ ] **AC-1 Runs**: `projection.Build` also returns, per line, the content runs to style
      (`Strong`, `Emphasis`, `Code`) with **source** byte ranges — the delimiters excluded, or the
      delimiters included if the editor maps them the same way; the choice is recorded in the PR
      with a test showing token ends survive a hidden marker.
- [ ] **AC-2 Language**: `internal/shell` installs a `*editor.Language` whose tokenizer is fed by
      those runs; the tokenizer is a pure function `func(line string, state uint64, tokens
      []editor.Token)` testable without a window, and tokens cover the line from 0 in order.
- [ ] **AC-3 Faces**: the shell's theme gives strong `Bold`, emphasis `Italic`, code a distinct
      colour; a screenshot of a fixture with all three is attached to the PR.
- [ ] **AC-4 Reveal**: with the caret inside a construct, M0's reveal still applies, and the run's
      face does not flicker or shift when markers appear.
- [ ] **AC-5 Links**: a pure `linkAt(doc, offset) (url string, ok bool)` returns the destination of
      the link containing the offset; only `http`, `https` and `mailto` are opened, through
      `Context.OpenURL`, and the M0 boundary test still passes.
- [ ] **AC-6 External change**: `internal/document` records the file's size and modification time
      at open and after each save; `CanSave` reports why a save would be unsafe. A table test
      injects the stat values (no real races) and asserts: unchanged → save allowed; changed and
      buffer unmodified → save allowed after reloading metadata; changed and buffer modified →
      refused with a message; `Reload` replaces the buffer through `Reset` and marks it saved.
- [ ] **AC-7 Status and commands**: the status bar shows "changed on disk" when AC-6 refuses, and
      `Cmd+Shift+R` reloads; both are exercised in a headless test where possible, and manually
      otherwise.
- [ ] **AC-8 Regression**: `go test ./...`, `go vet ./...`, `gofmt -l .` clean; every M0 test
      unchanged and passing; no new direct dependency.

## Scope

### In scope

- Inline runs for strong, emphasis and code spans; link destinations; stale-file guard and reload.
- Tests and one screenshot for the faces.

### Out of scope

- **Strikethrough as a face.** `TokenStyle` has no strikethrough, so `~~x~~` stays source in M1;
  hiding its markers without striking would misrepresent the text. Revisit if MyGo adds the style.
- Code span background or a different family: `TokenStyle` carries colour, bold and italic only.
- Heading inline runs (bold inside a heading) — follows once AC-1 is proven.
- Images, tables, block stand-ins, math, recovery, settings.
- Copy filtering (ADR 0004 leaves it open; not this slice).

## Technical Notes

Verified constraints:

- Tokens are sequential and end-anchored: `Token{End, Kind}`, each starting where the last ended.
- Token ends are source offsets, mapped to display by the editor (`view.go` `facesOf`).
- A `Language` needs a `Tokenizer`; `LanguageFor("x.md")` may return MyGo's own Markdown language,
  so the app must install its own language explicitly rather than rely on the filename.
- `OnDefinition` receives a byte offset; the editor also shows a link under Cmd, so the cursor
  affordance already exists.
- `Buffer.Reset(text)` starts a new document without history, which is what a reload wants;
  `EditRemote` is for external edits that should keep history.

Hypotheses to test, not constraints:

- That per-line runs can be recomputed on every projection without measurable cost.
- That the tokenizer can read the projection's runs without a lock (all on the UI thread).

## Dependencies / Related Work

- Depends on: approval; M0 accepted (issue #1).
- Related: ADR 0003 (parser boundary), ADR 0004 (reveal policy).

## Validation

- Automated: unit tests for runs, tokenizer coverage, `linkAt`, and the stale-file table; the
  boundary test; the whole M0 suite.
- Manual: Cmd+click a real link with a browser installed; edit the file in another program and try
  to save; screenshot for AC-3.
- Performance: none required; note any visible lag when typing in a large file.

## Labels / Milestone

Milestone: none exists in the repository. Labels: `enhancement` (the only fitting default label).
