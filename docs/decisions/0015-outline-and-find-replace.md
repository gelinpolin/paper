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
   and a setext heading's underline is its one marker.
   Inside the content the label is assembled by masking the ranges the parser
   called syntax and keeping every other byte: strong, emphasis and code
   contribute their delimiter ranges; a link its brackets and destination,
   with its label kept; an image its whole range, replaced by the parser's
   decoded `Alt`; an inline HTML tag its tag; and an entity the character it
   decodes to. A bare URL, `www` address or mail address is a link the parser
   found with no markers at all: its source bytes are its visible label, so
   nothing is masked and the URL stays in the row. An angle autolink keeps the
   same rule with markers on its `<` and `>`. A byte the parser did not mark as syntax is content and stays,
   so `<b>` inside a code span is the label `<b>` while a `<b>` tag disappears,
   and `a < b > c`, `a_b`, `2 * 3 * 4`, `my_var` and a lone `*` are unchanged.
   `~~strike~~` stays source: strikethrough is not among the parser extensions
   the app enables, so it is text to this parse, as ADR 0005 already says for
   the preview. A multi-line setext heading folds its whitespace to one line.
   `markdown`/`projection` still import no UI.

2. **The shell adds a left pane and keeps the status row under the editor.**
   The app root stays a column; inside it a horizontal row holds the sidebar
   and an editor column, and the existing status row is the editor column's
   second child. The sidebar is 220 DIP wide, no-shrink, fills the height, and
   has a 1 DIP right border in `s.Palette.Border`; `ui.Sidebar` supplies the
   surface background, padding and scrolling. The editor keeps `Grow(1)` and
   `MinWidth(0)`, so it takes every DIP the sidebar does not, and the status row
   spans that same column at the bottom. At the default 900-wide test window
   the editor keeps 680 DIPs. Every status text is `SingleLine`, so it elides
   instead of wrapping, and the switch is `NoShrink`: at 600×500 the row stays
   one line with a long path and hint, and at 360×320 the switch stays inside
   the window while the texts give way to it. At very narrow widths the
   filename and the `Ln`/`Col` text elide to zero and only the switch remains;
   the row never overlaps its own controls.
   `TestOutlineStatusRowSurvivesNarrowWindow` covers both sizes.

3. **Each heading is one `ui.SidebarItem`, indented by level.** The item's ID is
   its heading line as a decimal string (unique within a document), its label is
   the plain text, and its left padding is `8 + 12×(level−1)` DIPs. The level is
   therefore visible as indentation without putting leading spaces in the
   label, which the label layout would collapse. A document with no headings
   shows a muted "No headings" note in the same pane. A heading with no text
   gets the row "(empty heading)": an empty label would otherwise be a blank,
   unreadable row, and the row still scrolls like any other.

4. **A pointer click scrolls and returns the keyboard; a keyboard choice keeps
   the sidebar focused.** The item click is `ui.Sidebar`'s: it sets
   `App.outlineChosen` and paints the row chosen. One `ui.Effect` follows that
   signal. On a change it parses the ID back to a line and calls
   `editor.State.ScrollTo(line)`. A row's `OnPress` marks a pointer press;
   when that mark is set the effect also calls `a.editor.Focus()` and clears
   it, so typing continues where the caret was. A choice made with Down, Up,
   Home, End, a first letter or assistive technology leaves the mark clear, so
   the sidebar keeps the keyboard and browsing goes on. ScrollTo moves only the
   viewport; the caret, selection, buffer, document-modified state and
   projection are untouched, so the clicked heading does not turn into source.
   The effect remembers the last ID it acted on, so re-creating the view does
   not move the editor by itself. The row stays highlighted after the focus
   moves because the selected ID remains set; the sidebar's own style paints
   the choice in the unfocused colour then.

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
   of M2's scope. Hiding the outline clears the chosen ID; opening it again and
   clicking the same heading is therefore a fresh choice that scrolls, while
   the repeat-click limit below still applies within one showing. Hiding also
   gives the keyboard back to the editor when the sidebar had it from browsing,
   so a Cmd+Shift+O while tabbing through the list does not strand typing in a
   gone pane.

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
   On macOS the editor already takes Cmd+Alt+F, so the app binding is a harmless
   duplicate; the platform shortcut is itself tested (Control+H where it is the
   editor's binding, Command+Shift+H on macOS). On Linux, where Cmd is Ctrl, a
   desktop may reserve Ctrl+Alt+Fn for virtual terminals; the editor's own
   Ctrl+H still opens replace there, so the action is never without a key.

## Consequences

- Navigation cannot corrupt the document. Every outline operation is a read of
  the buffer plus a viewport change; an outline click cannot create an edit,
  move the caret, reveal a marker, mark the document dirty or alter a save.
- Hiding the outline always focuses the editor, so browsing with the keyboard
  cannot strand typing in a gone pane. If the find bar is open, the same
  shortcut moves focus from the query to the document; MyGo's public `State`
  does not expose find-open state to guard it yet, so this remains a documented
  edge.
- The outline cannot drift from the preview about which headings exist: it is
  computed from the parse `Apply` already made, so a heading the preview styles
  is exactly a heading the outline lists. The row **text** is presentation: it
  masks the recorded syntax, decodes entities, folds some whitespace (including
  U+3000/NBSP runs to a space), and uses `(empty heading)` when no content
  remains, so spacing can differ from the rendered line without dropping
  content the parser kept.
- The label is not a second inline parser: it removes only the ranges the parse
  recorded as syntax and keeps everything else. A construct the parser did not
  mark (an unresolved reference such as `[x][missing]`, strikethrough in this
  configuration, a footnote reference) therefore shows its source spelling in
  the row rather than being guessed at. That is deliberate, and it means the
  outline can never disagree with the preview about what is content.
- Rows are keyed by line, so an edit above a heading remakes the rows below it
  and the chosen ID moves with the line, not with the heading. After a
  structural shift the highlight can land on a different heading at that line,
  or on no row if the line is gone. The list is never wrong about the current
  document; only the remembered choice can be stale, and choosing another row
  corrects it. Choosing the stale row itself is the repeat-click limit below,
  because the ID does not change.
- Clicking the row that is already chosen does not scroll again after a manual
  scroll: `ui.Sidebar` writes the item's ID through `setByUser`, which skips an
  equal value, so neither the selected signal nor `OnChange` fires. Choosing
  another row and coming back works, and hiding then reopening the outline
  clears the choice, so the same heading clicked after a toggle scrolls again.
  The keyboard still comes back after a repeat press — a posted handler sees
  that the chosen row was pressed again and refocuses the editor — so typing is
  never stranded in the sidebar. Fixing the scroll needs a MyGo change or
  overriding the item's click, which this ADR rejects;
  `TestOutlineSameRowClickPinsMyGoLimit` pins it and
  `TestOutlineSameRowAfterToggle` covers the fresh choice after a toggle.
- The status row gives way before the switch: its texts are single-line and
  elide, and the switch never shrinks. A very narrow window therefore loses
  the filename and hint before it loses the only always-visible outline control.
- A heading with no text is shown as "(empty heading)"; the fallback is a row
  label, not a source edit.
- Pointer and keyboard choices differ only in where the keyboard goes: both
  scroll and highlight, and neither selects or writes. Down/Up, Home/End and
  the first letters keep browsing because the sidebar keeps the focus.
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
  not highlight the heading the caret is in. M4 closes the first limit: the
  tree is named "Outline" and each row exposes its heading level, with no visual
  change (ADR 0017).

## Evidence

- `internal/markdown/outline_test.go` — ATX levels, closing hashes, setext and
  multi-line setext, CJK, emphasis/strong/code/link/image labels, containers,
  code and comments ignored, empty documents, source unchanged, Unicode labels,
  and the exact marker shapes the review names: `<b>` in a code span, `a < b > c`,
  `a_b [x](u_v_w)`, `2 * 3 * 4`, `my_var and your_var`, a lone `*`, an inline
  HTML tag, a decoded entity, a resolved and an unresolved reference, a link
  and an image label with nested markers, bare URLs/`www`/mail links and their
  angle forms, strikethrough left as source, and an empty heading.
- `internal/shell/outline_test.go` — labels and indentation for ATX/setext/CJK,
  the empty note and the empty-heading fallback, click scrolls the heading to
  the editor's top and keeps selection/source/projection unchanged, the row
  stays selected, the keyboard returns to the editor and typing continues,
  keyboard browsing keeps the sidebar focused, the Cmd+Shift+O and status-bar
  toggles, the state surviving frames and edits, one-frame updates after text,
  addition, setext/ATX and removal, the pinned repeat-click limit and the fresh
  choice after a toggle, the bare-link labels, hiding the outline while the
  sidebar has the keyboard returning it to the editor, the 220 DIP pane with its
  right border beside an editor that fills the rest and a status row under it,
  the single-line status row at 600×500 and 360×320 with the switch still inside
  the window, no source writes, and the PAPER_SCREENSHOT render.
- `internal/shell/find_test.go` — Cmd+F opens the bar with the word at the
  caret seeded, the count follows a typed query, the source does not change,
  Escape closes and refocuses the editor; Cmd+Alt+F opens replace, typing the
  replacement writes nothing, Enter replaces one match as one undo, Replace All
  replaces every match as one undo; the editor's own platform replace shortcut
  (Control+H, or Command+Shift+H on macOS) opens the same bar.
- `docs/images/m2-outline.png` — the 900×700 headless render, generated by
  `PAPER_SCREENSHOT=1 go test -run TestOutlineScreenshot ./internal/shell/`,
  with the highlighted row, the indented levels, the CJK setext heading, the
  path `outline.md` in the status row and the pressed "Outline" switch.

## Amendment (ADR 0022, 2026-12-19)

- Repeat-clicking the already-selected outline row now scrolls again: the row's press handler
  posts a direct `ScrollTo` bypassing MyGo's equal-signal skip. The repeat-click limit above is
  resolved.
- Heading anchors resolve labels/slugs (CJK, percent decoding, duplicate suffixes with used-slug
  collision handling) and internal `#fragment` links scroll the editor.
- Remaining limits: line-keyed selection can move after structural edits; outline visibility is
  session-only; accessibility rows stay flat; hiding while find is open focuses the editor; very
  narrow widths elide status text.

## Amendment (2026-12-23): status bar placement and switch styling

- The status row now places the **Outline** switch at the far left (the old filename slot) so the
  sidebar control is discoverable immediately, moves `Files` next to the far-right filename, and
  leaves the filename at the far right. This keeps the same `KeepFocus`/`Checked`/mutual-exclusion
  behavior and does not change outline derivation or source handling.
- Both `Files` and `Outline` switches use a distinct button-chip style (surface background, 1 DIP
  border, radius, semibold 12 DIP text, pointer cursor, hover/pressed/checked states using the
  theme palette) rather than muted plain status text, so they read as clickable controls. Checked
  uses the accent fill and accent text.
- Existing outline click/keyboard/scroll/generation tests continue to pass;
  `TestStatusBarOutlineFirstFilenameLastAndButtonStyled` pins the left Outline / right filename
  ordering and checks that the switch paint differs from the status row and changes in the
  checked state.

## Amendment (2026-12-23, ADR 0041): tabbed sidebar and single Sidebar switch

- The separate `Outline` and `Files` status switches are replaced by one `Sidebar` button at the
  far left (same button-chip styling and `KeepFocus`/checked state), and the single 220 DIP
  sidebar now uses MyGo `ui.Tabs` (`Outline`/`Files`) with `ui.TabPanels`. The status button
  toggles the sidebar on its remembered tab; the View menu offers `Toggle Sidebar`,
  `Toggle Outline` (`CmdOrCtrl+Shift+L`) and `Toggle Files` (`CmdOrCtrl+Shift+E`), while the
  outline shortcut chords remain tab-targeted toggles.
- Outline derivation, labels, click/keyboard scrolling, chosen-row clearing and the 220 DIP
  layout are unchanged; leaving or hiding the Outline panel clears the chosen row, and the
  outline tree remains named `Outline` with its heading levels. Visibility and the chosen tab
  persist as `sidebarVisible`/`sidebarTab` in `settings.json`, migrating the earlier
  `outlineVisible`/`fileTreeVisible` flags (file tree priority when both were true). All Files
  actions moved to the top-level Workspace menu; see ADR 0041.
