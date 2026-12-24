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

## Amendment (2026-12-20, MyGo v1.0.0-beta.14): strikethrough renders (superseded by the second amendment below; kept as history)

MyGo beta.13 added `Underline`, `Strikethrough`, `Font`, `SizeScale` and `BaselineShift` to
`ui/editor.TokenStyle`, and the editor paints token decorations over shaped text. Paper now pins
`github.com/egoist/mygo v1.0.0-beta.14` and renders `~~text~~` / `~text~`:

1. `internal/markdown` records `Strikethrough` nodes from `parser.Strikethrough` with the tilde
   delimiter runs as markers; single and double tilde runs, nesting and CJK byte ranges are tested.
2. `projection.Build` returns runs with a `Style` bitmask (`Bold`, `Italic`,
   `Strikethrough`, `Code`). `resolveRuns` unions every face covering an interval, so nested
   marks compose: `***x***` is bold+italic, `~~**x**~~` is bold+strikethrough, `~~*x*~~` is
   italic+strikethrough and `~~***x***~~` is all three. A code span stays atomic: where a code
   run covers an interval it wins over surrounding faces, preserving the existing
   innermost-code behavior for inline code.
3. `internal/shell` maps each non-code prose combination to a token kind and installs an
   `editor.Theme` template with `Palette.Text` as the colour and the matching flags:
   `TokenStrong` bold, `TokenEmphasis` italic, `TokenDeleted` strikethrough,
   `TokenVariable` bold+italic, `TokenPunctuation` bold+strikethrough, `TokenRegexp`
   italic+strikethrough, `TokenInvalid` bold+italic+strikethrough. Zero fields still resolve from
   MyGo's `DefaultTheme` for the window's light or dark theme. `TokenStrong`, `TokenEmphasis`
   and `TokenDeleted` keep the same look as MyGo's default theme/Markdown source highlighter and
   fenced diff deletion lines.
4. MyGo gives a token one kind, so the combined kinds share names with syntax token kinds.
   `codeTokenKind` remaps fenced-code syntax tokens before they reach the editor:
   `TokenVariable`/`TokenPunctuation` become `TokenText` (they already draw as ordinary text
   in MyGo's default theme) and `TokenRegexp` becomes `TokenTag` (the same colour in both light
   and dark default themes). `TokenInvalid` is not emitted by MyGo's syntax lexers. This keeps
   code highlighting visually unchanged while freeing slots for prose combinations.
5. Table cells use the same pipeline: active cells map runs through `cellFaces.Tokens` and the
   cell's `editor.State` gets the same theme template; inactive cells apply every face in
   `cellRunStyle` (bold, italic, strikethrough, monospace code). Rendered copy strips the tilde
   markers through the ordinary marker filter (partial selections keep source), and outline
   labels mask them.
6. Editing command: `App.ToggleStrikethrough` (`Ctrl/Cmd+Shift+X`, matching MyGo's rich-text
   editor shortcut) calls `editing.ToggleEmphasis` with `~~`, supports selections and an empty
   caret, is one undo step, redirects to `toggleCellStrikethrough` while a table cell is active,
   and is offered in the main editor and active-cell context menus as `Strikethrough`.

The source stays authoritative: markers remain in the buffer and hide/reveal span by span. Nested
marks therefore keep their inner and outer delimiters while rendering every combined face. This
supersedes the M1 consequences above; the historical paragraph records the state before beta.13.

## Second amendment (2026-12-20): complete inline combinations, underline and code combos

The first amendment's mapping (`TokenDeleted` for prose strikethrough, seven non-code
combinations, atomic inline code) is superseded by the current kernel:

1. `projection.Style` has five bits: `Bold`, `Italic`, `Strikethrough`, `Code` and
   `Underline`. `resolveRuns` unions every covering face, including code: the 15 non-underline
   combinations (bold/italic/strikethrough/code) each render with all of their flags at once.
   Inline code is no longer atomic; it composes with bold, italic and strikethrough (monospace
   and the code colour stay, and the matching decoration is added).
2. `internal/shell` allocates one `editor.TokenKind` per non-underline combination:
   `TokenStrong`, `TokenEmphasis`, `TokenVariable`, `TokenPunctuation`, `TokenConstant`,
   `TokenNumber`, `TokenString`, `TokenCode`, `TokenEscape`, `TokenOperator`, `TokenTag`,
   `TokenAttribute`, `TokenMeta`, `TokenLink` and `TokenInserted`. `editorTheme` gives prose
   kinds `Palette.Text` plus the matching Bold/Italic/Strikethrough flags, and code kinds use the
   code colour (`#0a3069` light / `#a5d6ff` dark), `Font: "monospace"` and the same flags.
   `TokenDeleted` is no longer used for prose strikethrough and keeps MyGo's default diff red.
3. `codeTokenKind` remaps fenced-code syntax tokens into categories that preserve MyGo's default
   theme colours and keep the prose slots free: Variable/Punctuation/Invalid to Text;
   Operator to Keyword; Meta to Function; Constant/Number/Attribute/Escape to Property;
   String/Link to Code; Tag/Inserted to Regexp; Strong/Emphasis keep bold/italic; Keyword, Type,
   Function, Property, Regexp, Comment, Heading and Deleted keep their default styles.
4. `internal/markdown` records paired `<u>…</u>` and `<ins>…</ins>` inline HTML tags as an
   `Underline` node over the inner plain text only (attributes allowed, no nested nodes, tags
   or line breaks; other shapes fall back to ordinary inline HTML). The tags stay as
   `InlineHTML` markers for reveal/copy. Projection emits an Underline-style run for the node.
5. MyGo's `ui/syntax` defines 25 token kinds, and 16 are already committed to plain text + the
   15 non-underline combinations + 8 code syntax categories + the single spare slot; the
   arithmetic cannot fit 31 non-empty combinations of five faces. Underline therefore uses the
   spare `TokenInvalid` slot with `Palette.Text` + Underline; a source range carrying Underline
   together with other faces renders only the underline in the editor. Inactive table cells use
   `ui.RichText`, whose runs can stack Bold/Italic/Strikethrough/Underline/Code simultaneously;
   active cells share the editor token limitation. Lifting this requires an upstream MyGo change
   (more `TokenKind` slots or combined style runs), not another local slot shuffle.
6. Table cells, document text, copy filtering and outline labels use the same `Style`/marker
   model; code and math ranges and line endings are preserved by the non-mutating source edits.
   Editing commands that apply these faces (`internal/editing/commands.go`) and the Typora
   shortcut table are recorded in ADR 0029.

## 2026-12-24 amendment (ADR 0043 / ADR 0008 cursor amendment)

- `TokenLink` now uses `linkColor()` instead of the code colour because MyGo paints its
  definition-link hover cursor/underline with `TokenLink`. The italic+strikethrough+code
  combination keeps its code colour through a `TokenCode` semantic overlay emitted by
  `linkSemanticTokens` outside link ranges; other code combination slots still use the code
  colour.
