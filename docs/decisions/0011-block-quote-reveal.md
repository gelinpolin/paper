# ADR 0011: A Block Quote Reveals Its Prefixes Block by Block

- Status: Accepted for M2 (Markdown kernel K1)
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
2. **Draw one bar per level with a replacement.** A prefix is replaced by the
   two-character run `│ `, exactly as a bullet becomes `• `. Nested quotes
   therefore draw one bar each, in order, because each storey owns its own
   marker: `> > text` becomes `│ │ text`. No new editor API is introduced, and
   the source bytes stay in the buffer.
3. **A line another construct hides whole gets no bar.** Fence lines, table
   lines, setext underlines, thematic breaks and definitions hide from the
   line's first byte, so the quote's prefix is already inside that marker and
   is not added twice. The editor silently drops overlapping replacements, so
   the projection avoids making them.

## Consequences

- The quote is source-preserving: hiding a prefix is a `SetReplacements`
  range, never an edit.
- Hiding is block-level. A long quote shows all its `>` prefixes as soon as the
  caret enters any of its lines. ADR 0004's line-level rule still holds for
  headings and lists, and its span rule still holds for inline constructs.
- The bar is a text run, not a continuous border. It is one glyph wide per
  level, so nested bars are separated by the glyph's bearing rather than
  joined into a rectangle, and a quote's left edge is not padded like the
  fixture's native reference (16 px). This is the visual limit of
  `editor.Replacement` in MyGo 1.0.
- A lazy continuation line has no `>` in the source, so it draws no bar. A
  thematic break inside a quote hides whole and shows a full-width rule block,
  which therefore has no quote bar on that row.
- A quote inside a list item is supported by the first line's prefix offset;
  quotes nested in containers with changing indentation may miss a bar, and
  the source remains correct regardless.

## Evidence

- `internal/markdown/quote_test.go` — exact per-line, per-level prefixes,
  nesting, CJK, lazy and unclosed quotes, quotes around lists and fences, and
  quote-in-list indentation that does and does not form a marker.
- `internal/projection/blocks_test.go` — block reveal, bars, and no overlap
  between a quote's prefix and a setext underline or rule.
- `internal/shell/blocks_test.go` — the bars reach `editor.Replacement`.
- `internal/markdown/corpus_test.go` — section 5 of `all-features.md` is found
  and projected without changing a byte.
- `internal/markdown/definition_test.go` — a definition inside a quote hides
  its whole line, prefixes included, as this ADR says for definitions.
