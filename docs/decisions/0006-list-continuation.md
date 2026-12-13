# ADR 0006: List Continuation Is the Editor's, Not Ours

- Status: Accepted for M1
- Date: 2026-12-13
- Related: ADR 0002 (MyGo), issue #4, issue #5

## Context

M1c planned to implement Enter continuation and Tab indentation for Markdown lists. Before
shipping, the MyGo source was read again, as `AGENTS.md` requires ("reuse MyGo ui/editor before
implementing custom text editing").

`ui/editor/commands.go` routes Newline through `ed.markdownNewline()`
(`ui/editor/markdown.go:157-194`), which — when the buffer's language is **named** `"Markdown"` —
continues `-`/`1.`/`)` lists with the next number, keeps nesting and blockquotes, and clears an
empty item's marker in place. A probe through the app confirmed it: `- a` + Enter gives
`- a\n- `, `1. a` gives `2. `, `2) a` gives `3) `, `  - a` keeps its two spaces, CJK content
continues, and an empty `- ` ends the list.

Tab is different: `editor.Tab` inserts at the caret to the next tab stop (two columns in a Markdown
language) or indents selected lines; it does not move a list item. There is no command for that.

## Decision

1. **Enter is not intercepted.** The app's own list continuation, and its `ContinueItem`/`EndItem`
   helpers, are removed. The editor's Markdown newline owns the behavior.
2. The app's language stays **named `"Markdown"`**; a test asserts the name, because a rename would
   silently disable continuation.
3. **Tab is intercepted**, only on an item's line with no selection, to add or remove two spaces of
   indentation (`editing.IndentItem`). Every other Tab, and every Enter, goes to the editor.
4. The behavior is pinned by tests that run the editor's own commands (`editor.Newline`,
   `editor.Tab`) through the app, so an upstream change shows up as a failing test rather than a
   surprise.

## Consequences

- Less code: one duplicated behavior and its tests are gone; blockquotes, fenced-code exemption,
  nesting rules and incrementing numbers come from upstream.
- Enter during IME composition is safe by construction: the editor gives the key to the input
  method first, and drops keys while marked text exists, so nothing of ours sees it.
- A future MyGo change to `markdownNewline`, or to the language-name check, is a breaking change
  for paper; the language-name test and the continuation tests make it visible.
- Tab indentation of an item remains ours and is the only custom keyboard behavior in M1.

## Evidence

- `internal/shell/input_test.go`: `TestEditorContinuesLists`, `TestLanguageIsNamedMarkdown`,
  `TestContinuationIsOneUndoStep`, `TestTabIndentsAndOutdents`, `TestTabLeavesParagraphs`.
- `internal/editing/list_test.go`: `TestIndentItem`.
- MyGo `ui/editor/markdown.go:157-194`, `ui/editor/commands.go:246-252`,
  `ui/editor/keymap.go:250-256`.
