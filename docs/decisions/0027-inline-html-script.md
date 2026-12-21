# ADR 0027: Native Superscript and Subscript Baseline for Simple Inline HTML

- Status: Accepted
- Date: 2026-12-19
- Related: ADR 0014 (inline HTML), ADR 0026 (image revalidation),
  `docs/issues/0013-inline-html-script.md`

## Context

K2b hid inline HTML tags and rendered their inner text at the normal baseline:
`<sup>2</sup>`/"<sub>2</sub>" looked identical to plain text, documented as a MyGo limit because
editor tokens carry only faces and colors, not font size or baseline shift. The remaining
deferred item was `<sup>/<sub>` baseline support.

MyGo editor replacements can carry a `Content` element with an explicit DIP `Width`, and
`ui.Shape` measures text with the theme font. The Markdown parser already identifies inline HTML
tags as separate nodes, so simple pairs can be paired and rendered as measured objects without
adding a font/rich-text model to the editor or touching the source bytes.

## Decision

1. **Pair simple inline `<sup>`/`<sub>` spans in the Markdown parser.** During inline parsing
   each block's nodes are scanned for non-self-closing `<sup>`/`<sub>` tags whose matching close
   tag has the same name on a stack. A pair becomes a new additive `Script` node covering the
   whole span (both tags and inner text) with `Text` (inner plain text), `Super`, line and block
   metadata. The original `InlineHTML` tag nodes remain so reveal, copy, outline and existing
   tests are unchanged. A pair is accepted only when:
   - the inner source is non-empty after trimming, contains no `<`, `>` or line break;
   - no other node lies inside the inner range (so entities, emphasis, links, nested tags fall
     back);
   - the tag literals themselves have no line break and are not inside a source-only embedded
     context (their InlineHTML markers are present).
   Table cells participate too (their synthetic parse has the cell's inline nodes).
   Nodes are inserted into the block's node slice in source Start order.

2. **Projection yields a `Script` descriptor and one whole-span replacement.** For a Script
   node outside the selection (`revealed` with the projection's reveal mode), Build appends
   `projection.Script{Start, End, Text, Super}` and an empty whole-span replacement; this longer
   replacement wins over the inner tag/entity replacements when replacements are de-duplicated.
   When a selection touches the span (including a caret inside the inner text or on either tag),
   no Script is emitted and the ordinary inline HTML marker/reveal behavior applies, leaving the
   exact source editable. No overlapping replacement remains.

3. **The shell draws the Script as a measured, baseline-shifted text object.** For each
   `Script`, shell creates one `editor.Replacement` with `Content` and `Label`
   (`superscript …`/`subscript …`). The text is drawn at `theme.FontSize * 0.72` with
   `BaselineShift +theme.FontSize * 0.30` (super) or `-0.18` (sub) in the theme font; the
   replacement width is measured via `ui.Shape` at the reduced size so following text aligns.
   The source range itself remains the hidden authority; editing any part of the span reveals
   the original bytes through the existing inline HTML behavior.

4. **Table cells degrade gracefully.** An active cell's small editor has no measured object
   placement: its projection maps a Script span to a `Replacement{Text: inner}` (tags hidden,
   inner text editable) so nothing is blanked. Inactive cells render their RichText spans with
   the same smaller font and baseline shift (10 DIP, +3.5/−2.5) via `cellSpansWithDefs`.

5. **Unsupported forms stay source/plain as before.** Nested markup, entities, multi-line tags,
   mismatched/unclosed tags and scripts inside source-only embedded elements produce no Script
   node, leaving the existing inline HTML hiding behavior. Raw HTML blocks (`<div>`,
   `<details>`) remain source by the accepted ADR 0014 design; this ADR only adds the inline
   baseline effect.

## Consequences

- `<sup>2</sup>` and `<sub>2</sub>` now render smaller and shifted in normal document text and
  inactive table cells; the Markdown buffer stays byte-identical, and caret entry reveals the
  exact source.
- A Script replacement is an object: cursor movement steps over the whole span while it is
  rendered, and entering it turns the span back into its inline HTML source form.
- The parser gains one additive node kind (`Script`); fuzz kind bounds/tests were updated.
  Copy/outline behavior is unchanged because InlineHTML tag markers still hide the tags.
- Evidence: markdown/projection/shell tests plus updated `docs/images/k2b-html.png`.
- Remaining deferred items: Math, raw HTML `details/div` centering/folding, Mermaid clickable
  nodes and EOF closing fence, MyGo soft-wrap quote border, full-UI CI runner and real-window
  manual matrix.

## Amendment (2026-12-21)

Simple `<sup>/<sub>` objects and inactive table-cell script spans now derive their size and
baseline shift from the shared document body size (`documentFontSize` 16 DIP: 0.72× size,
+0.30×/−0.18× shift) instead of the window theme font size or fixed 10 DIP table values.