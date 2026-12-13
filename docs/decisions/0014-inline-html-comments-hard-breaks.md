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
   and the raw-text elements (`script`, `style`, `textarea`, `title`), are
   recorded with no marker, so their source stays visible and the reader can
   still edit it. The set is `htmlSourceTags` in `internal/markdown/html.go`.
   This is the same principle as ADR 0005's unsupported strike-through staying
   source rather than hiding a marker with no visible replacement.

3. **A comment is its own node and hides exactly its bytes.** `parser.HTML`
   whose literal starts with `<!--` becomes `markdown.HTMLComment`; one marker
   covers the parser's whole range, so text after a `-->`-looking sequence is
   not part of the comment. Inline comments reveal span by span; a block
   comment (an `HTMLBlock` whose first non-space byte starts `<!--`) hides
   whole lines, indentation and line ending included, and reveals when any
   caret or selection touches one of its lines. The parser's range is the only
   scanner: no hand-rolled `-->` search exists.

4. **A block comment beside text never hides the text.** The parser reports
   `<!-- c -->` on its own lines as an `HTMLBlock` and the following text as a
   paragraph; only the comment block's lines carry a marker. An inline
   `a <!-- c --> b` hides the comment's bytes and leaves both text runs.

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
   marker.

7. **Entities keep the parser's decoding.** A text inline is scanned with the
   parser's own `parser.Entity` reader, so no second entity table exists. Each
   decoded reference becomes a `markdown.Entity` node whose marker is the
   source spelling (`&amp;`) and whose `Text` is the decoded character (`&`);
   the projection shows the decoded character while the caret is away from it
   and reveals the source spelling when the caret touches it, as any other
   inline construct does. An ampersand escaped by an odd run of backslashes is
   left alone, as the parser leaves it literal. Entities inside a code span, a
   destination or raw HTML are not decoded, because the parser does not decode
   them there either. A reference that decodes to a line ending (`&NewLine;`,
   `&#10;`) keeps its spelling: a one-line replacement cannot introduce a
   source line.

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
  an entity inside a table cell keeps its source spelling: the table block
  hides the cell's inline replacement with the rest of the row. Every other
  text context (paragraph, heading, quote, list) decodes.
- An inline comment that spans lines is one inline node; hiding it is a
  cross-line replacement, which MyGo supports but which can join the rows the
  comment covered. A comment block is the common multi-line form and hides
  whole lines cleanly.
- A line that *starts* with a comment is an HTML block under CommonMark; its
  whole line hides, including raw text after the closing `-->` on that line.
  Only a comment inside a paragraph hides exactly its own bytes. This follows
  the rule that a comment the parser reports as an HTML block hides the
  block's lines.
- A comment inside a raw HTML block stays source with the rest of the block:
  K2b does not scan raw HTML for comments it does not render.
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
  indentation, comments beside text and inside quotes, and every raw block
  form in the fixture's section 11.
- `internal/markdown/break_test.go` — two-space, three-space, backslash, CJK,
  CRLF, CR and end-of-source cases; the marker excludes the newline; soft
  breaks and a single trailing space are not hard breaks.
- `internal/markdown/entity_test.go` — the fixture's entity set, unknown and
  escaped references, escaped-backslash parity, code spans, and entities in
  emphasis, link text, image descriptions, headings and table cells.
- `internal/projection/html_test.go` — hide/reveal for tags, comments and hard
  breaks; source-stays-visible tags; raw blocks with no replacement; entity
  replacements; comments suppressing a quote bar; the new spans never
  overlapping; malformed input never panicking.
- `internal/markdown/corpus_test.go` — section 11's tags, comment block and raw
  blocks, and section 2's two-space hard break, with the source unchanged.
- `internal/shell/html_test.go` — the tagged line lays out exactly like the
  plain `Ctrl + Alt + B` line, the comment lays out as absent, raw blocks keep
  their source and draw no stand-in, the hard-break spaces take no width, and
  an entity lays out as its decoded character.
- `docs/images/k2b-html.png` — the headless render with the tagged text, the
  hidden comment, the source `<img>`, the hard break, and the raw `<details>`
  and `<div>` blocks.
