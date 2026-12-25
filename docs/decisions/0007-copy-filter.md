# ADR 0007: Copy Shows What the Preview Shows

- Status: Accepted for M1
- Date: 2026-12-13
- Related: ADR 0004 (reveal), issue #6

## Context

ADR 0004 left copying open: M0 copies the buffer's bytes, so Cmd+C on a rendered
**bold** word yields `**bold**`. A WYSIWYG editor's users expect the clipboard to hold what they
see, and Markdown's markers are not content.

The editor copies source itself (`ui/editor/edit.go` `copy`), and Cmd+C arrives at
`State.OnInput` first as a key event (`InputKeyDown`, `KeyC`, `Cmd`), so the app can take the key
before the editor's Copy command runs.

## Decision

1. **Cmd+C copies rendered text**: a construct wholly inside the selection loses its markers
   (strong, emphasis, code, link destination, heading prefix, trailing hashes, quote prefixes,
   setext underlines and thematic-break lines). A bullet becomes `• `, a task box becomes `☐ `
   or `☑ `, and a quote prefix becomes `│ `. An ordered item's number stays as written, as in
   the preview. A construct the selection cuts through keeps its syntax, so a partial selection
   is copied byte for byte.
2. **Cmd+Shift+C copies the source bytes**, for pasting into another Markdown file.
3. The edit menu's Copy does the same as Cmd+C, through the `InputCommand` path.
4. **Cut (Cmd+X) is unchanged and copies source** in M1, and is documented as such: cutting must
   also edit the buffer, and a filtered cut would have to reconcile the two selections.
5. An empty selection is left to the editor, which copies whole lines as before.

## Consequences

- Copying `**bold**` and pasting into a plain-text target gives `bold`; pasting back into Paper
  loses the bold. Cmd+Shift+C exists for that case.
- Multi-cursor copy still copies only the primary selection, because the app reads
  `State.Selection()`, not `Selections()`. Recorded as a limitation.
- The filter works on the parsed document, not on the projection, so the clipboard does not depend
  on where the caret is: markers are filtered by containment in the selection.
- A setext underline or thematic-break line is a whole-line marker. A selection that includes the
  line and its newline copies no bytes from it; a selection that stops before the newline cuts
  through the marker and keeps the source, like a definition line.

## Evidence

- `internal/editing/copy_test.go` (`TestRenderedText`): strong, emphasis, code, link, heading,
  bullet, task (`☐`/`☑`), quote and nested quote bars, setext and rule lines, partial selection,
  CJK.
- `internal/shell/copy_test.go`: Cmd+C → `bold`, Cmd+Shift+C → `**bold**`, partial → `**bo`,
  task and quote selections through the real app.

## Amendment (ADR 0050, 2026-12-25)

Markdown extensions add rendered-copy rules for new constructs: a complete
footnote reference becomes `[n]` (or `*` when unnumbered inside an
unreferenced/duplicate definition, matching the preview), a footnote
definition prefix becomes `n. ` (or `• ` when unnumbered), and an alert
marker token becomes its title (`│ Note`). Front matter and `[TOC]` have
no markers and keep their source in rendered copies. Source copy remains
byte-exact and partial selections cutting a construct keep its source.
