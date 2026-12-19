# ADR 0011: A Block Quote Reveals Its Prefixes Block by Block

- Status: Accepted for M2 (Markdown kernel K1); the bar is a border since the Typora-aligned pass
- Date: 2026-12-13
- Related: ADR 0004 (span reveal), ADR 0002 (MyGo primitives)

## Context

ADR 0004 reveals inline constructs span by span, while headings and list
markers reveal when the caret is on their line. A block quote is the first
construct whose syntax repeats on every line of a block: the `>` prefix of
each line belongs to one parse block, and a nested quote is a second block
inside it.

K1 records every `>` prefix, optional following space included, as a marker of
the quote's node, one marker per line and nesting level. The projection must
decide how much of that marker set one caret reveals, and how to draw a quote
with the editor primitives already in use.

## Decision

1. **Reveal the whole quote block.** A selection that touches any byte of the
   quote's range — its first `>` through its last content byte — reveals every
   prefix of that quote, and therefore every line's prefix. This is the block
   analogue of ADR 0004's "reveal the construct the caret touches"; the quote
   is one construct, not one construct per line.
2. **Draw one continuous bar per level with a replacement element.** A hidden
   prefix becomes a `projection.QuoteBar`, and the shell gives it an
   `editor.Replacement` whose content fills the row and carries a 4 DIP left
   border in `s.Palette.Border`. The replacement is 19 DIPs wide, so the text
   keeps 15 DIPs of padding after the border, and a row-filling bar makes
   adjacent quote lines join into one border without a gap. Nested quotes draw
   one bar per level, at successive x positions, because each storey owns its
   own prefix. No text run is drawn and no new editor API is introduced; the
   source bytes stay in the buffer.
   Every bar of one quote starts at that quote's leftmost prefix column: a
   more-indented line hides the extra spaces under its bar, so all its lines
   share the bar's x. A quote that starts a list item pads the spaces before
   its bar on the item's continuation lines with an inkless text replacement
   of the item marker's displayed width (`projection.Replacement.Invisible`),
   so the bullet's wider glyphs and the continuation spaces put the bar at
   the same x and the text at the same indent.
3. **A line another construct hides whole gets no bar.** Fence lines, table
   lines, setext underlines, thematic breaks and definitions hide from the
   line's first byte, so the quote's prefix is already inside that marker and
   is not added twice. The editor silently drops overlapping replacements, so
   the projection avoids making them.

## Consequences

- The quote is source-preserving: hiding a prefix is a `SetReplacements`
  range, never an edit.
- Copy is unchanged (ADR 0007): `RenderedText` still fills each prefix with
  `│ `, because the clipboard is text and has no border to carry.
- Hiding is block-level. A long quote shows all its `>` prefixes as soon as the
  caret enters any of its lines. ADR 0004's line-level rule still holds for
  headings and lists, and its span rule still holds for inline constructs.
- The bar is a continuous left border, as Typora draws a block quote: 4 DIPs
  wide with 15 DIPs of text padding. `editor.Replacement` content is one row
  high and can fill that row, which is what joins adjacent rows. The quote
  text itself is not muted: `editor.Font` has no colour, so a per-line text
  colour is not available through `SetLineStyles`; the border carries the
  affordance instead.
- A lazy continuation line has no `>` in the source, so it draws no bar. A
  thematic break inside a quote hides whole and shows a full-width rule block,
  which therefore has no quote bar on that row. A line indented four spaces
  inside a list item is a lazy continuation in MyGo's parse: its `>` is
  paragraph text, not a quote prefix, and it keeps no bar rather than hiding
  content. The projection test pins this case.
- A quote inside a list item shares one bar x across its lines, for unordered
  and ordered items and for continuations indented by two or three spaces; the
  inkless pad is painted in the window background and only exists while the
  quote is hidden, so it never shows through a selection. A quote starting a
  task item is not padded, because the task's check box has a width of its
  own; its bar may be a few DIPs off on continuation lines.
- The canonical column is a byte column, not a display column. Mixed tab and
  space indentation is not expanded, so such a quote can still jog; normal
  space-only indentation is aligned.
- **Soft-wrapped quote lines are the remaining Typora gap.** `editor.Replacement`
  content is one row high, and MyGo 1.0's `wrapIndent` reads the leading spaces
  of the displayed text. A replacement displays one object character, not
  spaces, so for a column-0 quote the wrapped rows start at the bar's column
  while an indented or list quote's wrapped rows start at the line's left,
  inside the border; the border is painted on the source line's first row
  only. There is no public API that drives the indent from a replacement's
  width; fixing it needs a MyGo change, not a projection or shell workaround.
  `TestSoftWrappedQuoteBorderPinsMyGoLimit` pins the current rows so a future
  MyGo fix fails loudly.

## Evidence

- `internal/markdown/quote_test.go` — exact per-line, per-level prefixes,
  nesting, CJK, lazy and unclosed quotes, quotes around lists and fences, and
  quote-in-list indentation that does and does not form a marker.
- `internal/projection/blocks_test.go` — block reveal, one `QuoteBar` per
  prefix, no `│ ` text run, the one-column rule and inkless continuation pad
  for quotes in lists, the four-space lazy line, and no overlap between a
  quote's prefix and a setext underline, rule, table or fence.
- `internal/shell/blocks_test.go` — the bars reach `editor.Replacement` as
  content elements 19 DIPs wide, not as text.
- `internal/shell/typora_test.go` — the rendered border's pixels are one
  continuous colour across two adjacent quote lines and the blank `>` line
  between them; list quotes with two- and three-space continuations share a
  bar x and a text indent with no second bullet; nested and quoted-task rows
  stay continuous; the soft-wrap limit is pinned.
- `internal/markdown/corpus_test.go` — section 5 of `all-features.md` is found
  and projected without changing a byte.
- `internal/markdown/definition_test.go` — a definition inside a quote hides
  its whole line, prefixes included, as this ADR says for definitions.

## Amendment (ADR 0022, 2026-12-19)

- Quote plain text is now drawn in the muted comment face through `faces.Tokens`' base
  `TokenComment` kind while preserving bold/italic/code runs; fenced, open-fence and indented
  code lines inside a quote are excluded from muting. The original "text cannot be muted" note
  is superseded by this token-base approach (no MyGo color API needed).
- A quote node's range is extended through nested empty quote descendants so a caret on an inner
  empty quote reveals the outer prefixes too; the nested-empty-quote limit in ADR 0016 is resolved.
- Soft-wrapped quote border rows remain a pinned MyGo limitation
  (`TestSoftWrappedQuoteBorderPinsMyGoLimit`); no MyGo fork was taken.
