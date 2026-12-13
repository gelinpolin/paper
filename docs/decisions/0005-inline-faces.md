# ADR 0005: Inline Faces Come From a Markdown Language's Tokens

- Status: Accepted for M1
- Date: 2026-12-13
- Related: ADR 0003 (parser boundary), ADR 0004 (reveal policy)

## Context

M0 hides Markdown's markers but draws their text in the editor's regular face: `**bold**` reads
as "bold", not **bold**. The product needs the rendered look, so the editor must draw runs of a
line in another face.

Three primitives could carry a face:

1. `editor.Replacement{Text, Color}` — shows different text, in the editor's font. It cannot
   change weight or slant, so it cannot render bold.
2. `State.TextBackgrounds` — fills a byte range with a colour, under the text. Colour only.
3. `editor.Language{Tokenizer}` → `editor.Token` → `Theme.Tokens[kind]TokenStyle{Color, Italic,
   Bold}` — per-run colour, weight and slant.

MyGo's editor maps tokens from source bytes to displayed bytes: `ui/editor/view.go` `facesOf`
takes each token's `End` and calls `l.toDisp(t.End, false)`, so a token that covers `**bold**`
including its markers still paints the four visible letters once the markers are hidden. Tokens
are `{End, Kind}` in order, each starting where the previous ended.

MyGo also ships a Markdown language (`LanguageFor("x.md")`), which would highlight the syntax
characters rather than the rendered runs, so the app must install a language of its own.

## Decision

1. `projection.Build` also returns **runs** for strong, emphasis and code, in **source bytes,
   delimiters included**, innermost run winning where they nest (`***a***` is strong inside
   emphasis). Runs do not depend on the caret: a face stays when its markers appear.
2. `internal/shell` installs a `*editor.Language` whose `Tokenizer` is an
   `editor.HighlighterFunc` returning a highlighter that reads the app's per-line runs and emits
   `TokenStrong`, `TokenEmphasis` and `TokenCode`. Gaps are `TokenText`.
3. Run ranges are split per line and made relative to the line's first byte inside the shell, so
   the highlighter's token offsets match what the editor passes it.
4. Faces are the theme's: MyGo's default theme already sets `TokenStrong.Bold`,
   `TokenEmphasis.Italic` and colours for `TokenCode` and `TokenLink`. The app adds no colour
   scheme of its own yet.

## Consequences

- Bold, italic and code read as rendered text while the source stays the buffer's.
- `TokenStyle` carries only colour, bold and italic, so **strikethrough, code backgrounds and a
  different family are not expressible** in this generation. `~~x~~` therefore stays source in
  M1: hiding its markers without striking the text would misrepresent it.
- Lines longer than the editor's tokenizing limit, and very long documents, may keep their text
  unstyled; the projection is still correct.
- The highlighter is a thin adapter over the projection: it holds no state of its own beyond the
  app's run table, and it never parses.

## Rejected alternatives

- **Render runs through replacements**: cannot change weight, so it cannot show bold at all.
- **Text backgrounds for emphasis**: colour without slant or weight; visually not emphasis.
- **Reuse MyGo's Markdown language**: it exists to highlight source syntax in a code editor, not
  to render prose.

## Evidence

- `internal/projection/projection_test.go` (`TestRuns`, `TestRunsDoNotDependOnReveal`).
- `internal/shell/token_test.go` (`TestTokenRuns`, `TestLineRuns`).
- `docs/images/m1a-faces.png`: the window with `# Title`, `A **bold** and *italic* and `code`
  word.` and a link, markers hidden, bold/italic/code in their faces.
