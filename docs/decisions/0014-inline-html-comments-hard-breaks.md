# ADR 0014: Inline HTML Hides Its Tags, Comments Hide, and Hard Breaks Hide Their Marker

- Status: Accepted for M2 (Markdown kernel K2b)
- Date: 2026-12-14
- Related: ADR 0001 (source is authoritative), ADR 0003 (parser boundary),
  ADR 0004 (span reveal), ADR 0007 (rendered copy), ADR 0013 (block images)

## Context

MyGo's parser reports raw inline HTML as `parser.HTML`, with `Text` the tag (or
comment) literal and `Start`/`End` the exact source bytes. It reports an HTML
block as `parser.HTMLBlock`, and a hard line break as `parser.LineBreak`. None
of those constructs had a node in `internal/markdown`, so the preview showed
every tag, every comment and every pair of hard-break spaces as source.

K2b is the rest of kernel K2 after K2a's block images. The editor has no HTML
renderer and no WebView, and adding one would violate the product's native-only
rule. The question is therefore not how to render HTML, but how much of it to
hide while keeping the bytes, and which raw forms must stay visible because
hiding them would lose content the native UI cannot draw.

## Decision

1. **Every inline HTML tag is a node with its exact range and literal.** The
   parser's inline is recorded as `markdown.InlineHTML`; `Text` is the literal
   and one marker covers the whole tag. The generic span reveal applies: a
   caret or selection touching the tag shows it again, exactly as it does for
   `**` or a code span. The text between tags is ordinary text and is never
   hidden, so `<kbd>Ctrl</kbd> + <kbd>Alt</kbd> + <kbd>B</kbd>` reads
   `Ctrl + Alt + B`.

2. **A tag whose visible effect the preview cannot draw stays source.** An
   inline `<img>` would become nothing if its tag hid, and a `<br>`, `<hr>`,
   `<input>` or embedded media element would lose its own content. Those tags,
   the raw-text elements (`script`, `style`, `textarea`, `title`) and the
   embedded-content elements (`svg`, `picture`, `object`, `video`, `audio`,
   `canvas`, `iframe`, `math`, form controls), are recorded with no marker, so
   their source stays visible and the reader can still edit it. The set is
   `htmlSourceTags` in `internal/markdown/html.go`. A
   **source-only context** follows an opening source-only element that has a
   closing tag: every tag, comment and entity until its matching close stays
   source, even a formatting tag that would otherwise hide. This keeps
   `<svg><rect/><text>T</text></svg>`
   and `<picture><source><img></picture>` whole; the stack pops at the matching
   close, so formatting after the subtree hides again. Declarations, processing
   instructions and CDATA sections (`<!DOCTYPE>`, `<?php … ?>`,
   `<![CDATA[…]]>`) have no element to draw and also stay source. This is the
   same principle as ADR 0005's unsupported strike-through staying source
   rather than hiding a marker with no visible replacement.

3. **A comment is its own node and hides exactly its bytes.** `parser.HTML`
   whose literal starts with `<!--` becomes `markdown.HTMLComment`; one marker
   covers the parser's whole range, so text after a `-->`-looking sequence is
   not part of the comment. Inline comments reveal span by span; a block
   comment (an `HTMLBlock` whose first non-space byte starts `<!--`) hides from
   the line's first byte through the last line's line ending, and reveals when
   any caret or selection touches one of its lines. If the line starts with a
   list bullet, task box or quote prefix, the hide starts after that prefix
   instead, so the marker or bar keeps its own construct. The parser's range is
   the only scanner: no hand-rolled `-->` search exists.

4. **A comment beside Markdown text never hides that text.** The parser reports
   `<!-- c -->` on its own lines as an `HTMLBlock` and the *following* text as a
   paragraph; only the comment block's lines carry a marker. An inline
   `a <!-- c --> b` hides the comment's bytes and leaves both text runs. Under
   CommonMark a line that starts with a comment is an HTML block, so raw text
   after the closing `-->` on that same line belongs to the block and hides with
   it; this is the parser's classification, not a projection choice.

5. **Raw HTML blocks are source.** `<div>`, `<details>`, `<summary>` and an
   `<img>` alone on its line are recorded as `markdown.HTMLBlock` with no
   marker, no block element and no state. K2b does not center a
   `<div align="center">`, does not fold `<details>`, and does not load an HTML
   image; those are explicit limits, not missing projection rules. The Markdown
   image of K2a is unaffected: `![alt](pic.png)` still becomes a block picture.

6. **A hard break hides its marker, never the newline.** The parser's
   `LineBreak` start is the backslash for the backslash form, but the line
   ending for the two-space form: it has already trimmed the spaces from the
   preceding text node. The node therefore derives its marker from the parser
   range plus the source: the backslash byte when the node starts at one, or
   the run of at least two spaces immediately before the node's start. The
   marker is line-granular: it shows while a caret or selection is on that
   line, and hides otherwise. Soft breaks have no node and keep their existing
   source. A source ending in spaces with no newline has no break and no
   marker. The node's range ends after its own line ending; the parser can
   report an end that reaches into the next line's quote prefix, and that
   prefix belongs to the quote or list, not to the break.

7. **Entities keep the parser's decoding.** A text inline is scanned with the
   parser's own `parser.Entity` reader, so no second entity table exists. Each
   decoded reference becomes a `markdown.Entity` node whose marker is the
   source spelling (`&amp;`) and whose `Text` is the decoded character (`&`);
   the projection shows the decoded character while the caret is away from it
   and reveals the source spelling when the caret touches it, as any other
   inline construct does. An ampersand escaped by an odd run of backslashes is
   left alone, as the parser leaves it literal. Entities inside a code span, a
   destination or raw HTML are not decoded, because the parser does not decode
   them there either. An autolink's label is built from the raw URL bytes, not
   decoded text, so it is never scanned: `&amp;` in a URL keeps its spelling in
   the copy and matches the click destination. A text inline whose bytes equal
   its `Text` was not decoded and is skipped for the same reason. A reference
   that decodes to a line ending (`&NewLine;`, `&#10;`) keeps its spelling: a
   one-line replacement cannot introduce a source line.

## Consequences

- The source is still the document: dropping every new node and rebuilding
  from the buffer gives the same result, and the `.md` is byte-identical after
  projecting, editing or copying source.
- Hidden tags and comments are ordinary replacements, so the editor's caret
  steps over each tag as one unit, exactly as it steps over `**`. A selection
  that cuts through a tag keeps the source, as ADR 0007 already says for every
  partial construct.
- `editing.RenderedText` is unchanged in algorithm: because the new nodes carry
  markers, a selected `<kbd>` loses its tag and a selected comment disappears
  in rendered copy. Cmd+Shift+C still copies the source, and a partial
  selection still copies it. Copying an entity gives the decoded character;
  copying a hard break's marker gives the newline without the spaces or the
  backslash.
- An entity reveals like other inline syntax, so its source spelling can be
  edited where the caret is. Backslash escapes in ordinary text keep the
  existing behavior and stay source.
- A table's cells are drawn from their source by the existing table block, so
  while the table is drawn as a block an entity inside a cell keeps its source
  spelling: the table block hides the cell's inline replacement with the rest
  of the row. When the table is revealed, its source line shows and the entity
  replacement applies there like any other decoded text. Every non-table text
  context (paragraph, heading, quote, list) decodes.
- An inline comment that spans lines is one inline node; hiding it is a
  cross-line replacement, which MyGo supports but which can join the rows the
  comment covered. A comment block is the common multi-line form and hides its
  lines cleanly, leaving any list or quote prefix to its own construct.
- A line that *starts* with a comment is an HTML block under CommonMark; its
  content hides through its line ending, including raw text after the closing
  `-->` on that line. Only a comment inside a paragraph hides exactly its own
  bytes. A list bullet or quote prefix before the block keeps its own marker or
  bar.
- A comment inside a raw HTML block stays source with the rest of the block:
  K2b does not scan raw HTML for comments it does not render.
- The source-only element context is per block. Inline HTML is a block-level
  construct in practice; an embedded element split across two paragraphs is
  malformed and each block is classified on its own.
- HTML optional-end elements (`option`, `optgroup`, and other end tags the HTML
  parser may infer) do not pop the source-only context: a context opened inside
  a `<select>` can persist until a real close. This is a rare embedded-HTML
  edge; K2b keeps the source visible rather than half-rendering it.
- Inline `<mark>` keeps the text but has no highlight: MyGo 1.0's
  `editor.TokenStyle` has no background, so there is nothing to paint. Inline
  `<sup>` and `<sub>` keep their text but sit on the baseline: no inline
  vertical-align or size API exists. `<kbd>`, `<abbr>`, `<mark>`, `<b>`,
  `<i>` and similar formatting tags all read as their text; the visual face is
  whatever the surrounding Markdown gives.
- A raw `<div align="center">` is not centered and `<details>` does not fold.
  Both would be new block layout or interaction state, not a projection range.
- The `<img>` HTML tag stays visible in both its inline and its block form;
  K2b does not render HTML images. A Markdown image remains the only image
  path (ADR 0013).

## Evidence

- `internal/markdown/html_test.go` — exact tag and comment ranges, the
  source-stays-visible tag set, malformed and multiline tags, comment blocks,
  indentation, comments beside text and inside quotes, declarations/PIs/CDATA,
  source-only element nesting, and every raw block form in the fixture's
  section 11.
- `internal/markdown/break_test.go` — two-space, three-space, backslash, CJK,
  CRLF, CR and end-of-source cases; the marker excludes the newline; a quote's
  break ends before the next prefix; soft breaks and a single trailing space
  are not hard breaks.
- `internal/markdown/entity_test.go` — the fixture's entity set, unknown and
  escaped references, escaped-backslash parity, code spans, autolinks, source-
  only HTML, and entities in emphasis, link text, image descriptions, headings
  and table cells.
- `internal/projection/html_test.go` — hide/reveal for tags, comments and hard
  breaks; source-stays-visible tags; raw blocks with no replacement; entity
  replacements; autolink entities untouched; source-only contexts; comment
  blocks preserving list/quote markers; the new spans never overlapping;
  malformed input never panicking.
- `internal/markdown/corpus_test.go` — section 11's tags, comment block and raw
  blocks, and section 2's two-space hard break, with the source unchanged.
- `internal/shell/html_test.go` — the tagged line lays out exactly like the
  plain `Ctrl + Alt + B` line, the comment lays out as absent, raw blocks keep
  their source and draw no stand-in, the hard-break spaces take no width, and
  an entity lays out as its decoded character.
- `internal/editing/copy_test.go` — an autolink's copied label keeps its
  `&amp;`, a quote hard break copies to `a\n` rather than carrying the next
  prefix, and source-only SVG/picture/object subtrees copy as written.
- `docs/images/k2b-html.png` — the headless render with the tagged text, the
  hidden comment, the source `<img>`, the hard break, and the raw `<details>`
  and `<div>` blocks.

## Amendment (ADR 0022, 2026-12-19)

- `<mark>` spans now render a background fill through `editor.TextBackgrounds` (combining with
  the Cmd+hover link background). `MarkRanges` records block bounds and never pairs tags across
  block boundaries; stale opens are cleared. The "no mark highlight" limit is resolved.
- Rendered copy keeps a prefixed block comment's newline so the prefix and next line do not join.
- Remaining: `<sup>/<sub>` still sit on the baseline; raw HTML blocks/details/HTML images stay
  source as decided above.

## Amendment (ADR 0023, 2026-12-19)

A single-line raw HTML block that is exactly one `<img>` tag is now a native block image
(ADR 0023) rather than staying source. Inline or mixed HTML image tags, `<details>`, `<div>`
and the `<sup>/<sub>` baseline limit are unchanged.
