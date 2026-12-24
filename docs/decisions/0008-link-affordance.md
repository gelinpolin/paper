# ADR 0008: The Link Affordance Is the Link's, Not a Word's

- Status: Accepted for M1
- Date: 2026-12-13
- Related: ADR 0007, issue #2

## Context

The owner reported that holding Ctrl and moving over text highlights **one word**, whether or not it
is a link, Chinese included, and that clicking seems to do nothing.

That highlight is MyGo's *definition link*: `ui/editor/input.go` `linkAt` calls `wordAt` and returns
the word under the pointer whenever `Cmd` (Ctrl here) is held and an `OnDefinition` is installed. It
means "go to the definition of this word", in a code editor. In a prose editor it reads as "this
word is a link", which is false for every word of prose, and it hides the fact that the whole link
is clickable.

## Decision

1. Set `State.NoDefinitionLink`, turning the word highlight off.
2. Install `State.OnHover`: where the pointer rests on a **link**, show its destination in the
   editor's tooltip, with "Ctrl+click to open" below it. Where it rests on anything else, show
   nothing.
3. While `Cmd` is held over a link, fill the **link's bytes** with a light tint
   (`State.TextBackgrounds`, the accent at 18%), so the whole link is highlighted rather than one
   word. Moving off it or letting the key go clears the fill. The editor reads the fill from the
   state, so the app calls `State.Refresh` after changing it.
4. Keep `OnDefinition` for the click: a Ctrl+click anywhere inside a link's source range opens it,
   because `markdown.LinkAt` tests the node's range rather than a word.
4. The click also reports its result in the status bar (`Opening <url>` / `Not opened: …`), so a
   desktop that does not surface the browser is distinguishable from a click that did nothing.

## Consequences

- No highlight for plain words, in any script.
- The affordance appears after the tooltip delay (600 ms by default), and only over links.
- The tooltip is a tooltip, not a hand cursor; MyGo exposes no per-position cursor for the editor.
- Removing the word highlight does not affect the click path: `clickGoesToDefinition` checks
  `NoDefinitionClick`, not `NoDefinitionLink`.

## Evidence

- `internal/shell/hover_test.go`: `ui.Tester` moves the pointer over a link, advances past the
  delay, and finds both the destination and the hint; `TestCtrlHoverHighlightsTheLink` checks the
  filled range; `TestCtrlHoverPaints` compares the link's pixels before, during and after the
  highlight.
- `internal/shell/link_click_test.go`: Ctrl+click opens the link, over every link of
  `all-features.md`.

## 2026-12-24 amendment (ADR 0043)

- Link labels (Markdown visible label bytes and paired raw HTML `<a href>` inner text) are
  drawn in the link blue (`#0969da` light / `#58a6ff` dark) through semantic tokens and
  table-cell RichText styling, without changing hover/click affordances or export colours.
- `Ctrl/Cmd+click`/`F12` on a local file link resolves it against the document directory:
  `.md`/`.markdown` opens or focuses a document tab (plus `#anchor` jump), other existing
  files/directories go to the system opener, and missing paths/failures show
  `Open failed: <reason>`. Unsupported schemes and `#fragment` behavior stay as before.

## 2026-12-24 cursor amendment

- While Ctrl/Cmd is held over a real link (Markdown, raw HTML anchor, including CJK labels),
  the pointer becomes the hand cursor. `App.OnPointerMove` (`trackLinkPointer`) runs before
  MyGo's `PointerCursor` and switches `State.NoDefinitionLink` off only when `linkAtPoint`
  finds an app link; prose words keep the I-beam and no word is highlighted. `hover` mirrors
  the same state. MyGo's definition-link paint uses `TokenLink`, so its theme colour is set to
  `linkColor()` and `linkSemanticTokens` adds a `TokenCode` semantic overlay for the
  italic+strikethrough+code combination outside link labels (and no code overlay inside link
  ranges), keeping that combination's code colour.
- The underline covers the whole visible link label, not just the hovered word: `Apply`
  collects each link-label run, and `drawLinkUnderline` (editor `DrawOver`) paints one
  link-coloured line from the label's first caret position to its last, merging adjacent
  runs of formatted labels and handling wrapped labels per row; Source Code Mode underlines
  the whole link syntax instead. MyGo's own word underline has the same colour and row and
  is visually subsumed by this line.
- Limits: MyGo's definition-link cursor is word-based, so the hand shows over words/CJK
  characters in a link label but not over spaces or punctuation inside it (the underline
  itself spans the whole label). Cross-platform real-window cursor/underline checks remain
  manual.
- Evidence: `TestCtrlHoverShowsLinkPointerCursor`, `TestCtrlHoverUnderlinesWholeLink`,
  `TestLinkUnderlineRectsWholeLabelForms` (`internal/shell/hover_test.go`).
