# M1c — List Continuation and Indentation

- Status: Approved 2026-12-13 (owner: continue per plan, no further confirmations).
- Milestone: M1
- Type: feature slice
- Related: #3 (lists), ADR 0004, ADR 0005

## Context

Lists now render, but editing them is plain text editing: Enter ends the line without a marker, and
Tab inserts the editor's indentation rather than moving the item. Common Markdown editors continue the list.

## Expected Behavior

- Enter at the end of `- item` starts a new line with the same marker (`- `), and `1. item` starts
  `2. ` (a `)` list keeps `)`).
- Enter on an item with no content after its marker removes the marker and leaves an empty line,
  so the list ends.
- Enter elsewhere (paragraph, heading, code block, selection) behaves exactly as before.
- Tab on an item line indents it by two spaces; Shift+Tab removes up to two. The caret stays on its
  line.
- Each command is one source edit and one undo step; the buffer is the only thing changed.

## Acceptance Criteria

- [ ] AC-1 `markdown` exposes an item query: marker text, indentation, ordered/number, content
      start, and whether the item is empty, for a line.
- [ ] AC-2 Enter continues: bullet and ordered (with increment), CJK content, nested indentation
      kept.
- [ ] AC-3 Enter on an empty item ends the list: marker removed, caret at the line start.
- [ ] AC-4 Enter outside a list, or with a selection, is untouched (handler returns false).
- [ ] AC-5 Tab/Shift+Tab indent and outdent item lines by two spaces, never below zero.
- [ ] AC-6 One undo step per command; tests assert the buffer and the caret.
- [ ] AC-7 No regression: full suite, build, vet, gofmt; IME composition is not intercepted.

## Out of scope

- Renumbering later items when an item is inserted (some editors renumber lazily; ours keeps source
  numbers until edited).
- Tab inside a code block (the editor's own indentation stays).

## Validation

- Automated: markdown item query, editing commands, shell `OnInput` tests with synthetic key
  events where possible; the full suite.
- Manual: type a list with Enter, Tab, Shift+Tab, and with a Chinese IME.
