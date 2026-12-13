# M1b — Lists: Drawn Bullets, Ordered Markers, Task Items Left Alone

- Status: **Approved 2026-12-13; tracked as [gelinpolin/paper#3](https://github.com/gelinpolin/paper/issues/3).**
- Milestone: M1
- Type: feature slice (small)
- Related: ADR 0004 (reveal), issue #2

## Context

M0 hid the marker of every unordered item, including task items. In the window that means:

- `- item` renders as "item" with no bullet at all — it reads as a paragraph.
- `- [ ] task` renders as "[ ] task", which is Markdown syntax leaking into the preview.
- `1. item` renders as "1. item", which is already the rendered form; nothing hides it.

The editor's `Replacement` can show text in place of a range, so a bullet can be drawn rather than
hidden. The M0 issue deliberately excluded a custom glyph ("no custom bullet glyph is required in
M0"); this slice adds it.

## Problem / Desired Outcome

A list reads as a list: a bullet where the source has `-`/`*`/`+`, an ordered item keeps its number,
and a task item keeps its source until M2 draws check boxes.

## Expected Behavior

- `- item` shows "• item" when the caret is elsewhere; on the caret's line it shows "- item".
- `1. item` and `3) item` show exactly what the source says, with no replacement.
- `- [ ] task` shows "- [ ] task" with no replacement, so nothing is hidden that M1 cannot draw.
- Nested lists keep their indentation and draw their own bullets.
- Marker reveal still uses the M0 rule: span mode, the item's block touching the caret.

## Acceptance Criteria

- [ ] **AC-1 Bullet**: `projection` returns a replacement *with text* for a plain unordered item's
      marker, and no replacement for a task item's. The shell converts the text; a test asserts the
      replacement's text and range.
- [ ] **AC-2 Ordered**: `1. x`, `1) x` and nested ordered items produce no replacement and are not
      styled as bullets.
- [ ] **AC-3 Reveal**: with the caret on the item's line the replacement disappears and the source
      shows; with the caret elsewhere it returns. Asserted for a document with two lists.
- [ ] **AC-4 Length**: the rendered line's length does not matter to the editor (a text replacement
      may be shorter than the range); a test with `- ` → "•" asserts the buffer is unchanged.
- [ ] **AC-5 Regression**: all existing tests pass; `go build`, `go vet`, `gofmt` clean; no new
      dependency; the copy test still shows source markers.
- [ ] **AC-6 Screenshot**: a window screenshot with an unordered, an ordered and a task list is
      committed under `docs/images/`.

## Scope

### In scope

- Drawn bullets, ordered markers untouched, task items untouched, reveal, tests, screenshot.

### Out of scope

- Task check boxes and toggling them (M2).
- Renumbering or reindenting on Enter/Tab — MyGo's editor already indents; list continuation is M1c.
- Nested-list styling beyond what indentation gives.

## Technical Notes

- `parser.Item` has a `Task` field (`NoTask`, `Unchecked`, `Checked`), so the distinction is
  available from the parse without re-reading the line.
- `editor.Replacement{Text: "•"}` renders in the editor's font; its width need not match the hidden
  range (the editor measures the text it shows).
- The projection's `Hidden` list currently carries ranges only; this slice needs text, so `Hidden`
  becomes `[]Replacement{Start, End, Text}` or gains a parallel list. Prefer changing the type: the
  shell already maps it, and it keeps one ordered result.

## Dependencies / Related Work

- Depends on: approval; #2 accepted (M1a).

## Validation

- Automated: projection and shell tests as above; the whole suite.
- Manual: look at a file with all three list kinds; screenshot for AC-6.
- Measurements: none.

## Labels / Milestone

Milestone: none exists. Labels: `enhancement`.
