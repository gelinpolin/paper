# ADR 0029: Typora Shortcut Alignment, Editing Commands and Source Code Mode

- Status: Accepted
- Date: 2026-12-20
- Related: ADR 0004 (reveal policy), ADR 0005 (inline faces), ADR 0015 (outline/find), ADR 0019/0020 (tables)

## Context

The owner asked for a complete editing kernel whose shortcuts follow Typora's official shortcut
table, after the earlier session had delivered only strikethrough/format toggles. The app is a
single-document MyGo editor with a Markdown source buffer; several Typora chords collide with MyGo
`DefaultBindings` (for example `Ctrl/Cmd+D` Select Next, `Ctrl/Cmd+U` UndoSelection,
`Ctrl/Cmd+E` UseSelectionForFind, `Ctrl/Cmd+J` JoinLines on Linux, `Ctrl+Cmd+[/]` Indent/Outdent
on macOS, `Ctrl+Shift+K` DeleteLine, `Ctrl+Shift+L` SelectAllMatches, `Ctrl/Cmd+/` ToggleComment),
and MyGo handles its own keymap before `ui.Shortcut` callbacks.

## Decision

1. The authoritative shortcut source is Typora's official table
   `https://support.typora.io/Shortcut-Keys/`. Platform branches follow that table (for example
   Strike is Alt+Shift+5 on Linux/Windows and Ctrl+Shift+` on macOS; Image is Ctrl/Cmd+Shift+I on
   Linux/Windows and Cmd+Ctrl+I on macOS; Table is Ctrl+T or Cmd+Alt+T).
2. Typora chords for implemented features are intercepted in `App.handleShortcutKey` at the start
   of the editor's `onInput` and the active cell's `cellInput`, before MyGo's keymap. The same
   actions are also registered with `ui.Shortcut` for the editor-unfocused fallback. Chords that
   MyGo already matches (Ctrl/Cmd+L SelectLine, Ctrl+H Replace on Linux, Ctrl+Home/End, F3/Shift+F3
   on Linux, Shift+Enter newline fallback) are left to MyGo.
3. The editing commands live in `internal/editing/commands.go` and operate only on
   `editor.Buffer` + `editor.Selection` with `applyEdits` in one `Transact` (one undo step,
   selection mapping). Inline commands route to the active table cell through
   `applyInlineEdit`; block commands use `applyBlockEdit` and are ignored while a cell has focus.
   Implemented commands: SetHeading, AdjustHeading, ToggleQuote, ToggleList, ToggleFence (code
   fences and math blocks, removing fences from inside), ToggleWrap, ToggleCode (longest backtick
   delimiter, padded spans, code-node-aware unwrap), ToggleLink, InsertImage, ToggleUnderline,
   SelectWord/DeleteWord (Unicode/CJK), ClearInlineFormat (merges nested marker deletions and
   removes paired `<u>/<ins>` tags), InsertTable (standalone line block, replaces selection),
   InsertHardBreak. Container prefixes (`>`) are preserved by heading and list commands.
4. Source Code Mode is a derived UI flag (`App.sourceMode`), toggled by `Ctrl/Cmd+/` (replacing
   the old ToggleComment binding). `Apply` clears replacements, blocks, line styles, line/text
   backgrounds, runs and code tokens while the source stays untouched; toggling off rebuilds the
   normal projection. Switching exits an active table cell first. It currently shows plain source
   without syntax colours (documented limitation).
5. Shift+Enter in the document (not inside code/math or Source Code Mode, not in an active table
   cell) inserts a Markdown hard break (`\` before the line break) as one undo step; inside code,
   math and Source Code Mode it falls back to MyGo's plain newline, and active cells keep their
   `<br>` local line-break path.
6. Removed/rebound shortcuts are documented: old Strikethrough `Ctrl/Cmd+Shift+X`, old Outline
   `Cmd+Shift+O`, and ToggleComment's `Cmd/Ctrl+/` binding (item remains in the context menu
   without a shortcut label; Select Next/All Occurrences menu items lose conflicting labels).
7. Typora shortcuts for features the single-document app does not have (File New/Open/Save As/
   Close/Preference, Articles/File Tree panels, Focus/Typewriter mode, fullscreen, zoom, document
   switching, DevTools) are deliberately not bound to fake no-ops; they are listed in the manual
   as unimplemented. Only File Save exists.

## Consequences

- Format, Paragraph, Edit and View shortcuts that map to implemented features match Typora's
  table on Linux/Windows and macOS branches; the manual and `all-features.md` carry the full table.
- Menu shortcut labels never claim a chord that is intercepted by a different Typora action.
- The underline composition limit and Source Code Mode's plain rendering remain explicit known
  limits in ADR 0005's second amendment and the user manual; removing the underline limit requires
  an upstream MyGo token-kind change.
- Tests: `internal/editing/commands_test.go` (all commands, nested clear, CRLF preservation,
  hard break, one-undo checks), `internal/shell/shortcuts_test.go` (Typora format/paragraph/
  editing/view shortcuts, source mode, hard break, cell routing) and the existing shell suites.

## Evidence

- `internal/shell/shell.go`: `handleShortcutKey`, `applyInlineEdit`, `applyBlockEdit`, all
  `Toggle*`/`SetHeading`/`AdjustHeading`/`Select*`/`Delete*`/`IndentBlock`/`OutdentBlock`/
  `JumpToSelection`/`PastePlain`/`ToggleSourceMode` methods and `Mount` registrations.
- `internal/editing/commands.go`, `internal/shell/table.go` (cell routing/context menus).
- `docs/USER_MANUAL.md` §4.7–4.9, §6.3, §14.3 and §17; `docs/TESTING.md`.
