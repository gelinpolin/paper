# ADR 0012: A Task Check Box Is an Interactive Replacement

- Status: Accepted for M2
- Date: 2026-12-13
- Related: ADR 0001 (source is authoritative), ADR 0007 (rendered copy), ADR 0011 (quote border)

## Context

K1 drew a task item's box as the text `☐ ` or `☑ ` in place of the source
marker. That reads as a check box but is not one: it has no control, no
accessible role, and no way to change the item's state, and the owner
explicitly rejected it in favour of Typora's interactive check box.

The product invariants leave one mechanism: the control must edit the Markdown
source, through the editor's own buffer and undo stack, and the drawn box must
remain derived state that can be thrown away and rebuilt. MyGo's
`editor.Replacement` already supports content elements, an `Interactive`
switch that keeps a press away from the text, and `ui.RoleCheckBox` /
`Checked` / `Label` for the control.

## Decision

1. **The parser records the box separately from the full marker.**
   `markdown.Node.BoxStart`..`BoxEnd` spans the `[ ]` or `[x]` and the space
   after it up to the item content. `Node.Markers` still spans the whole
   marker, bullet included, so reveal and copy keep their existing rules.
2. **The projection returns a `TaskBox`, not a glyph.** For a task that is not
   revealed, `projection.Build` emits `TaskBox{Start, End, Checked}`. An
   unordered item also gets an empty text replacement for its bullet
   (`Start..BoxStart`), so the box starts where the item's text does; an
   ordered task keeps its number and gets no bullet replacement. A revealed
   task shows its source exactly as before.
3. **The shell draws a real control.** The replacement is 20 DIPs wide and
   `Interactive`. Its content is a cell filling those 20 DIPs, with a 14×14
   box in the app palette flush to the cell's left edge: a 1 DIP border when
   unchecked, the accent fill and a `✓` in `AccentText` when checked. The
   inner box is the named control: `ui.RoleCheckBox`, `Checked` and a
   "Done"/"Not done" label. The replacement element itself carries no label,
   so the accessibility tree has one check box, not a named group and a
   control with the same name.
4. **A click anywhere in the 20 DIP cell edits one source byte, as one undo
   step.** `OnClick` sits on the cell, so the 6 DIP gap after the 14 DIP box
   is not dead; a press on the inner box reaches the cell too. It calls
   `Buffer.Edit` on the byte between the brackets, toggling `x` and the space
   (`X` also counts as checked). The buffer's `Edit` is documented as one step
   of undo, so one undo restores the box. `Interactive` plus `KeepFocus`
   keeps the keyboard in the editor; the click neither reveals the marker nor
   moves the caret into it.
5. **Every Apply rebuilds the cells with the source's current state.**
   `State.SetReplacements` drops the replacement elements, and `Apply` sets the
   replacements again on every buffer version and selection change, so the
   cell's `Checked`, label and fill are read from that Apply's `TaskBox`.
   There is no captured binding to go stale: a click edits the buffer, the
   effect runs `Apply`, and the new cell shows the new state. The tests use the
   keyboard's Cmd+Z rather than `State.Run`, so they cover the same frame path
   a user takes.
6. **Quote bars and task boxes still lose to a whole-line construct.**
   Overlap filtering runs on the text replacements first, then drops every
   `QuoteBar` or `TaskBox` that overlaps one, so `- [ ] ***`, `> ***`, a
   definition inside a quote, and a table or fence line keep their existing
   stand-ins and the editor never receives two entries for the same bytes.

## Consequences

- The box is a control, not a glyph: the pointer can click the whole cell and
  assistive technology reads one named check box with its checked state. It is
  not keyboard-focusable, so Tab stays in the editor and typing is unaffected;
  the pointer is the activation path. Its state is the Markdown source, so
  undo, save and reload all agree with the document.
- Copy is unchanged (ADR 0007): `RenderedText` still fills the box with `☐ ` or
  `☑ ` because the clipboard is text.
- A checked item's text is not struck through. MyGo 1.0 has no strike-through
  token, and Typora's default task style does not strike either.
- The control appears while the item is not being edited. Putting the caret in
  the item reveals the source `[ ]` / `[x]`, as every other construct does, so
  the marker can still be edited by hand.
- The cell is unlabelled; only the inner check box is named. That keeps one
  accessible control per task and still lets `ui.Tester`'s label lookup find
  the inner box while a press anywhere in the cell toggles it.

## Evidence

- `internal/markdown/task_test.go` — `BoxStart`/`BoxEnd` for every bullet
  character, checked case, ordered and parenthesised items, nested and CJK
  tasks, and the incomplete-task cases.
- `internal/projection/blocks_test.go` — `TaskBox` descriptors, no `☐`/`☑`
  text replacements, ordered tasks, reveal, continuation lines, CRLF, and
  combined non-overlap with rules, tables and fences.
- `internal/markdown/crlf_test.go` — the CRLF projections of task boxes and
  quote bars.
- `internal/shell/typora_test.go` — `ui.Tester.Click("Not done")` toggles
  `- [ ]` to `- [x]`, keeps the caret and focus, and one Cmd+Z restores the
  source and the drawn state; `[X]`, a margin press in the cell, ordered,
  CRLF and shifted-line cases. The accessible state is read with
  `ui.Tester.AccessByRole`.
- `docs/images/typora-quote-task.png` — headless render of the continuous
  quote border and both checkbox states.
