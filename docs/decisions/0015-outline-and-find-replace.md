# ADR 0015: The Outline Is Derived Navigation, and Find/Replace Is the Editor's Own Bar

- Status: Accepted for M2 (outline and find/replace check)
- Date: 2026-12-14
- Related: ADR 0001 (source is authoritative), ADR 0003 (parser boundary),
  ADR 0004 (span reveal), ADR 0011 (block quote), ADR 0012 (task check boxes)

## Context

M2's last two items were an outline sidebar and a check that find/replace works
in the app. Both are navigation or search over the source, not new document
state.

The application currently lays out one vertical column: the editor above a
status row that shows the filename, the caret and the hint. MyGo 1.0 supplies
`ui.Sidebar` and `ui.SidebarItem`, where the item's click writes an item ID to
the caller's `*ui.Signal[string]` and paints the chosen row itself, and
`editor.State.ScrollTo(line)`, which scrolls a line to the top of the editor
without moving a selection. The editor also supplies its own find bar: Cmd+F
opens find, Cmd+Alt+F (on macOS) or Ctrl+H (elsewhere) opens replace, and
`State.Find`, `FindQuery` and `FindMatches` read it.

Two facts constrain the solution. First, the outline is derived and disposable:
the buffer is the authority, so the list must never write source and must
rebuild from the same parse the projection uses. Second, `markdown` and
`projection` must stay independent of `ui`, `style` and `editor.View`
(ARCHITECTURE §3, enforced by `internal/boundary`); only the shell may lay out
a sidebar or make a heading label clickable.

## Decision

1. **The outline is a derived value of the parse, in `internal/markdown`.**
   `Doc.Outline() []OutlineEntry` walks the same nodes `Build` already receives
   and returns each heading's `Line`, `Level` and plain `Text`, in source
   order. ATX and setext headings, CJK, and headings inside a quote or a list
   item are included because the parser classified them as headings; a `#`
   line inside a fence or comment is not, because the parse did not. No second
   Markdown parser exists: markers already recorded by the parse delimit an
   ATX heading's content (opening hash run and any closing run are outside it)
   and a setext heading's underline is its one marker. `plainLabel` only strips
   the simple inline markers the preview draws as faces — emphasis, strong,
   strike and code delimiters in pairs, link and image destinations with the
   label kept, inline HTML tags — and folds the whitespace of a multi-line
   setext heading to single spaces. A delimiter that occurs once (`snake_case`,
   a lone `*`) stays as written. `markdown`/`projection` still import no UI.

2. **The shell adds a left pane and keeps the status row under the editor.**
   The app root stays a column; inside it a horizontal row holds the sidebar
   and an editor column, and the existing status row is the editor column's
   second child. The sidebar is 220 DIP wide, no-shrink, fills the height, and
   has a 1 DIP right border in `s.Palette.Border`; `ui.Sidebar` supplies the
   surface background, padding and scrolling. The editor keeps `Grow(1)` and
   `MinWidth(0)`, so it takes every DIP the sidebar does not, and the status row
   spans that same column at the bottom. At the default 900-wide test window
   the editor keeps 680 DIPs.

3. **Each heading is one `ui.SidebarItem`, indented by level.** The item's ID is
   its heading line as a decimal string (unique within a document), its label is
   the plain text, and its left padding is `8 + 12×(level−1)` DIPs. The level is
   therefore visible as indentation without putting leading spaces in the
   label, which the label layout would collapse. A document with no headings
   shows a muted "No headings" note in the same pane.

4. **A click scrolls; it never selects, reveals or writes.** The item click is
   `ui.Sidebar`'s: it sets `App.outlineChosen` and paints the row chosen. One
   `ui.Effect` follows that signal. On a change it parses the ID back to a line,
   calls `editor.State.ScrollTo(line)`, and returns the keyboard to the editor
   with `a.editor.Focus()`. ScrollTo moves only the viewport; the caret,
   selection, buffer, document-modified state and projection are untouched, so
   the clicked heading does not turn into source and typing continues where the
   user left off. The effect remembers the last ID it acted on, so re-creating
   the view does not move the editor by itself. The row stays highlighted after
   the focus returns to the editor because the selected ID remains set; the
   sidebar's own style paints the choice in the unfocused colour then.

5. **The outline updates from the same parse as the projection.** `Apply` reads
   `Doc.Outline()` after parsing and writes it to a slice signal with
   structural equality. The signal is `OwnedWrite` because it is app machinery
   derived from the buffer, not user state; without it the write would be
   reported as a write in an owned scope. The sidebar's `ui.For` is keyed by
   heading line, so a text change remakes the row, an added or removed heading
   adds or removes one, and a line that stops being a heading disappears. The
   list is updated in the same reactive flush as the projection — the tests
   assert it after a single frame — so there is no stale one-frame list.

6. **The switch starts hidden, as Typora's outline does, and lives in the
   session.** `outlineVisible` starts `false`, so the default window keeps the
   editor at full width; the status row carries a pressed-in "Outline" button
   (role button, `Checked` while shown) and Cmd+Shift+O toggles the same signal.
   The button uses `KeepFocus`, so pressing it never takes the keyboard from the
   editor. The state is an in-memory signal: it survives every frame, edit and
   selection change in the window's session, and is deliberately not persisted
   across launches — the app has no settings store yet, and inventing one is out
   of M2's scope.

7. **Find and replace are the editor's own bar, with one portability shortcut.**
   The app does not build a second find bar. Cmd+F and the bar's own query,
   match count and Escape come from `ui/editor` unchanged; a test opens the bar
   in the app (with the outline shown, so the narrower editor layout is
   covered), checks the seeded query and the match count, types a query without
   changing source, and checks Escape closes it and returns the keyboard. The
   replaced text is a source edit of the buffer: replacing one match is one undo
   step, and Replace All is one undo step. Because the editor's platform keymap
   opens replace with Cmd+Alt+F on macOS but Ctrl+H elsewhere, the shell also
   binds Cmd+Alt+F to `editor.FindReplace`; that adds the requested shortcut
   where the editor does not supply it and leaves the platform default in place.
   On Linux, where Cmd is Ctrl, a desktop may reserve Ctrl+Alt+Fn for virtual
   terminals; the editor's own Ctrl+H still opens replace there, so the action
   is never without a key.

## Consequences

- Navigation cannot corrupt the document. Every outline operation is a read of
  the buffer plus a viewport change; an outline click cannot create an edit,
  move the caret, reveal a marker, mark the document dirty or alter a save.
- The outline cannot drift from the preview. It is computed from the parse
  `Apply` already made, so a heading that the preview styles is exactly a
  heading the outline lists; no heading-specific scanner exists to fall out of
  date.
- The label helper is intentionally shallow. It strips markers it recognizes
  and leaves everything else as source: a heading with an entity, a footnote
  reference or an unusual construct shows its source spelling in the row rather
  than guessing. This is deliberate — a fuller rendering would be a second
  inline parser and could disagree with the preview.
- Rows are keyed by line, so an edit above a heading remakes the rows below it
  and moves the chosen ID. The selection highlight follows the ID, not the
  heading; after a structural shift the old highlight can land on a different
  heading at the same line, or on no row if that line is gone. The list is never
  wrong about the current document; only the remembered choice can be stale,
  and clicking a row corrects it.
- Clicking the row that is already chosen does not scroll again after a manual
  scroll: `ui.Sidebar` writes the item's ID through `setByUser`, which skips an
  equal value, so neither the selected signal nor `OnChange` fires. Choosing
  another row and coming back works. Fixing this needs a MyGo change or
  overriding the item's click, which this ADR rejects;
  `TestOutlineSameRowClickPinsMyGoLimit` pins it.
- The default is hidden, so the 900-wide window's editor column, the quote
  border and every existing coordinate-based test keep their previous geometry
  until the user asks for the pane. Showing the pane keeps the editor filling
  the remaining width and the status row under the editor, as the reference's
  section 14 expects.
- Find/replace change nothing in the document model: the bar calls the same
  buffer transactions as typing, so undo, line endings, source fidelity and the
  projection invariants apply unchanged.
- Limits: no per-level tree semantics in assistive technology (the rows are
  flat tree items, level shown visually and the row's line is the identity); no
  cross-session visibility preference; no heading bookmarks; the outline does
  not highlight the heading the caret is in.

## Evidence

- `internal/markdown/outline_test.go` — ATX levels, closing hashes, setext and
  multi-line setext, CJK, emphasis/strong/code/link/image labels, containers,
  code and comments ignored, empty documents, source unchanged, Unicode labels.
- `internal/shell/outline_test.go` — labels and indentation for ATX/setext/CJK,
  the empty note, click scrolls the heading to the editor's top and keeps
  selection/source/projection unchanged, the row stays selected, the keyboard
  stays in the editor and typing continues, the Cmd+Shift+O and status-bar
  toggles, the state surviving frames and edits, one-frame updates after text,
  addition, setext/ATX and removal, the pinned repeat-click limit, no source
  writes, and the PAPER_SCREENSHOT render.
- `internal/shell/find_test.go` — Cmd+F opens the bar with the word at the
  caret seeded, the count follows a typed query, the source does not change,
  Escape closes and refocuses the editor; Cmd+Alt+F opens replace, typing the
  replacement writes nothing, Enter replaces one match as one undo, Replace All
  replaces every match as one undo.
- `docs/images/m2-outline.png` — the 900×700 headless render, generated by
  `PAPER_SCREENSHOT=1 go test -run TestOutlineScreenshot ./internal/shell/`,
  with the highlighted row, the indented levels, the CJK setext heading, the
  path `outline.md` in the status row and the pressed "Outline" switch.
