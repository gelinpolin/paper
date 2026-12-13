# ADR 0010: Link Reference Definitions Are Hidden

- Status: Accepted for M1
- Date: 2026-12-13
- Related: ADR 0003 (parser), ADR 0009 (link forms)

## Context

A link reference definition — `[GPUI]: https://… "title"` — is not content. MyGo's parser consumes
it into its reference table and emits **no block**, so nothing in the parse marks it: the line
showed up as raw source in the preview, and clicking it did nothing (correctly, it is not a link).

## Decision

`internal/markdown` scans the source after parsing: a line that is not inside a fenced code block, is
not covered by any **leaf** block of the parse (a quote, list or item container's prefix alone does
not make a definition line content), and has the shape of a definition (up to three spaces, a
bracketed label, a colon, a destination) becomes a `Definition` node whose marker hides **the line
and its newline**. Quote prefixes are stripped before the shape is checked, so a definition inside
a quote hides with its `>` markers. The projection hides it as it hides any marker, so a
definition disappears and takes its line with it.

Reveal follows the same rule as everything else (ADR 0004): with the caret on the line, the source
shows again.

## Consequences

- The preview no longer shows the definition; the reference link it defines still renders and opens.
- The detection is a heuristic on the source, because the parse leaves nothing behind. It is fenced
  code aware and defers to the parser for every line a leaf block covers, which covers indented code
  and paragraphs. A pathological line inside an HTML block could still be mistaken for a definition.
- A definition at the very end without a newline hides only its bytes; nothing else is affected.

## Evidence

- `internal/markdown/definition_test.go`: a definition becomes a node whose replacement spans the
  line and its newline, the caret reveals it, a line inside a fence is never a definition, and a
  definition inside a quote hides its whole line, prefixes included.
- `docs/images/section10-no-definition.png`: the real window, section 10, with the definition gone.
