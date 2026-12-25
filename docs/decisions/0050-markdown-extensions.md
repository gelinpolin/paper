# ADR 0050: Markdown Extensions — Footnotes, GitHub Alerts, Front Matter and TOC

- Status: Accepted (2026-12-25)
- Date: 2026-12-25
- Related: ADR 0001 (Markdown source is authoritative), ADR 0003 (parser
  boundary), ADR 0004 (live preview reveal), ADR 0007 (copy filter),
  ADR 0011 (block quote reveal), ADR 0032 (native HTML/CSS rendering),
  ADR 0038 (HTML export UI), ADR 0039 (PDF export), ADR 0047 (standalone
  HTML export parity), `internal/markdown`, `internal/projection`,
  `internal/editing`, `internal/shell`, `internal/export`, MyGo
  `v1.0.0-beta.14` `ui/markdown/parser`

## Context

MyGo's parser already recognized footnotes (`ExtFootnotes`) and GitHub
alerts (`ExtAlerts`) in `parser.Default`, and offers `ExtFrontmatter`
for document-leading YAML/TOML metadata, but the application had no nodes,
projection, interaction or export for them; `[TOC]` was plain text. The
user manual listed footnotes, alerts, front matter and TOC as plain/source
only. The P1 gap audit asked for a coherent source-first feature set: the
Markdown source stays authoritative and byte-exact, all syntax/rendering is
derived, caret/selection reveals exact source, no silent rewriting, no
WebView/JS, and no unnecessary external dependencies.

## Decision

1. **Parser wrapper nodes (`internal/markdown`).** `Parse` enables
   `ExtFrontmatter` in addition to `Default | ExtDollarMath`. New node
   kinds: `FootnoteRef`, `FootnoteDefinition`, `Frontmatter`, `TOC`.
   `Quote` nodes gain `Alert` (lowercase kind) plus the marker line/token
   ranges. `FootnoteRef` nodes carry the label and a 1-based `Index`
   assigned in export render order: first every reference in the document
   body (outside footnote definitions) in source order, then the first
   definition of each numbered label in that order, dynamically numbering
   references inside its content and appending newly seen labels; cycles
   reuse the existing number and terminate. Only the first definition of a
   label is active: duplicate definitions, unreferenced definitions and
   references inside them keep `Index` 0 (the editor shows them unnumbered
   — `*` reference / `•` definition badge — and export omits them).
   Definitions carry their label, the label's number when they are the
   first definition of a referenced label (0 otherwise) and the
   `[^label]: ` marker range. `FootnoteRefLine`/`FootnoteRefRange` keep
   source-order first-reference semantics independent of numbering.
   `Doc` exposes `FrontMatter()`, `FootnoteLine`, `FootnoteRefLine`,
   `FootnoteRefRange`, `FootnoteDef`, `FootnoteContent` and
   `FootnotesText`. `FootnoteContent` strips up to four columns of
   continuation indentation, expanding tabs to four-column stops (a tab
   before column four is consumed whole; extra spaces/tabs beyond four
   columns stay content). `FootnotesText` emits every first definition,
   including empty `[^label]:` lines, so references to empty definitions
   resolve in synthetic parses. Empty definitions keep `Node.End` at or
   after their marker range. `ParseFragment` parses table cells, list/quote bodies
   and footnote content without document-only front matter or `[TOC]`
   recognition, so a fragment starting with `---` is never mistaken for
   metadata and a nested `[TOC]` is never promoted. No MyGo type leaves
   the package.

   Front matter is recognized only as a closed `---`/`+++` block at byte 0
   (MyGo's rule; an unclosed leading fence stays CommonMark). `FrontMatter`
   keeps the raw metadata lines unmodified and reads a minimal top-level
   `title` value (YAML `title: value`, TOML `title = value`, matching
   quotes removed, trailing comments ignored; block scalars, flow
   collections, triple-quoted strings, unterminated quotes, nested mappings
   and multiline values yield no title). No YAML/TOML dependency is added.

   `[TOC]`/`[toc]` is recognized only as a standalone top-level paragraph
   (surrounding spaces allowed), never inside a fence, quote, list or
   indented code. Alert markers are recognized by MyGo only for top-level
   quotes; unknown markers, nested quotes, list-nested quotes, markers with
   trailing text, a lone marker with no body and an indented-code marker
   (`>     [!NOTE]`) stay regular quotes. `Doc.Outline` excludes headings
   inside footnote definitions (they are footnote content rendered at the
   end) and renders a heading's `FootnoteRef` as its number, so outline,
   TOC, title and slug labels match the heading display.

2. **Projection (`internal/projection`).** `Result` gains `Alerts`,
   `FootnoteRefs`, `Footnotes`, `Frontmatter` and `TOCs`; `QuoteBar`
   gains `Alert`. Hidden ranges are whole lines for alerts/front matter/TOC
   and the `[^label]: ` prefix for definitions; footnote references hide
   their exact `[^label]` bytes. Reveal rules:
   - alert: reuses the existing quote reveal (a selection touching the quote
     shows the exact `> [!KIND]` source and removes bars/header);
   - footnote reference: span/line/block reveal like other inline constructs;
   - footnote definition, front matter and TOC: line-granular reveal (any
     selection touching their lines shows exact source), matching block
     images/comments;
   - a closing fence/TOC/front matter at EOF without a trailing newline
     stays source where MyGo cannot hide an unterminated final line (front
     matter/TOC), matching the Mermaid/math fallback; definitions still
     render their marker because only the prefix is hidden.
   Footnote references inside table cells stay source (table cells keep
   their own inline/source editing, like inline math and images). TOC
   entries are derived from `Doc.Outline()` on each projection, so heading
   edits update them; empty headings keep an empty text entry and duplicate
   headings keep their source order/line. Because `Doc.Outline()` excludes
   footnote-definition headings, outline order equals the order headings
   render, so TOC slugs and heading ids agree even when a footnote body
   contains a duplicate heading. Footnote numbering and TOC resolution are
   linear in document size (no per-node rescan).

3. **Editor shell (`internal/shell`).** New `extensions.go` draws:
   - alert header block (accent left border, kind icon, title) in place of
     the hidden marker line, with alert-coloured quote bars on body lines;
   - footnote references as measured superscript, link-styled interactive
     numbers; clicking moves the caret to the definition line (revealing
     its source) and scrolls, without editing the buffer;
   - footnote definitions with a numbered badge replacement for the hidden
     prefix, a surface line background, and click-to-first-reference
     navigation;
   - front matter as a distinct metadata card (format header + raw metadata
     lines, capped at 20 displayed lines with a summary row; caret reveals
     exact source);
   - TOC as an indented list of accessible link rows; clicking scrolls to
     the heading without moving the selection or editing the source.
   All elements expose accessible names (`Footnote N: label`,
   `Footnote N definition: label`, `Warning alert`, TOC entry labels).
   The editor buffer normalizes line endings for offsets (MyGo convention);
   CRLF/CR bytes remain intact on save and are verified through
   `Document.Bytes()`.

4. **Copy semantics (`internal/editing`).** `RenderedText` replaces a
   complete `[^label]` reference with `[n]`, a definition prefix with
   `n. ` (or `• ` when unreferenced/duplicate), and an alert marker token
   with its title (`│ Note`). An unnumbered reference (`Index` 0, inside an
   unreferenced or duplicate definition) renders as `*` in both the preview
   and rendered copy, matching the preview's unnumbered superscript. Front matter and `[TOC]` have no markers and keep
   their source in rendered copies; source copy (`Cmd/Ctrl+Shift+C`) stays
   byte-exact. Partial selections cutting a construct keep its source, as
   for every other construct.

5. **Export (`internal/export`).**
   - HTML: footnote references emit `sup.footnote-ref` links with numeric
     ids (`fn-N`, `fnref-N`, `fnref-N-2` for repeat references) and a
     trailing `section.footnotes` ordered list in first-reference order
     with backlinks; only referenced labels render, the first duplicate
     definition wins, unreferenced definitions are omitted, and content is
     rendered through a child renderer with escaping. Footnote bodies are
     rendered with a dynamic order loop: a reference inside a footnote body
     appends a new label that is rendered too, cycles reuse the existing
     number, and backlinks are emitted after all bodies so later references
     are included. Alerts emit
     `div.markdown-alert.markdown-alert-<kind>` with
     `p.markdown-alert-title`; export uses the parser's `Quote.Alert`
     classification (indexed by marker line) rather than re-detecting
     markers, so lone markers, indented-code markers, unknown markers and
     nested/list quotes stay `blockquote` exactly as in the editor. TOC
     emits `nav.table-of-contents` with links to the same heading slugs/ids
     (duplicate `-1` suffixes, empty heading `section` id and
     `(empty heading)` label, `No headings` empty state). Front matter is
     not emitted in the body; its minimal `title` is used for `<title>`
     when `Options.Title` is empty, before the first-heading fallback.
     Child renderers share footnote numbering/ids and append root footnote
     definitions only to the parse source (never to rendered lines), so
     references inside quotes, lists, tables and alert bodies resolve;
     nodes past the fragment source are ignored by indexing. Child
     fragments also inherit the root document's footnote numbers
     (`ApplyFootnoteNumbersFrom` copies both node indices and the
     `footnoteNumbers` map, and nested child renderers propagate it) so a
     heading inside footnote content or nested quote/list containers gets
     the same label/slug number as its visible superscript. Alerts and
     TOC are recognized only by the root document renderer, matching the
     parser's top-level rules.
   - PDF: alerts draw an accent-coloured left bar and bold title using the
     same parser `Quote.Alert` classification; TOC draws indented internal
     link runs resolved through the existing heading bookmark/anchor
     machinery (empty-heading slugs are not resolvable by `AnchorIndex` and
     draw as text); footnote references are superscript numbers and
     referenced footnotes are listed at the end after a separator rule,
     iterating the dynamic order so nested references are listed too and
     paginating through the normal layout. Headings inside footnote
     definitions render in the footnote section without adding a PDF
     bookmark or heading target, matching `Doc.Outline()`. Front matter is skipped in the
     body and supplies the PDF title fallback. PDF footnote references are
     not clickable and have no backlink annotations.

6. **Fixtures and tests.** `all-features.md` gains real front matter at
   byte 0 and section 18 with footnotes, all alert kinds, an unknown marker,
   a TOC and a fence containing all three; `internal/markdown/testdata/
   extensions.md` is a standalone fixture. Tests cover parser nodes/ranges
   (CJK, CRLF, EOF, duplicates, missing definitions, malformed front matter,
   nested/fenced markers), projection descriptors/reveal/source safety and a
   400-footnote bounded-time case, rendered copy, shell replacements/blocks/
   accessibility/navigation/click-scroll, HTML escaping/links/backlinks/
   containers/TOC-anchor parity, and PDF validity/title/internal links/
   footnote order/pagination. Regression coverage includes tab and
   spaces+tab footnote continuations, empty definitions in containers,
   lone/indented-code alert markers, nested/cyclic footnotes, heading
   footnote references and footnote-definition duplicate slugs, and
   front-matter title comments/triple quotes.

## Limits

- Footnote labels follow MyGo's rule (no whitespace); duplicate definitions
  render the first only; unreferenced definitions are omitted from export
  footnote lists; PDF footnote references are not clickable and have no
  backlinks.
- Front matter title parsing is intentionally minimal (single-line top-level
  `title` only; no YAML/TOML dependency, no block scalars, flow collections,
  triple-quoted strings, unterminated quotes or nested keys; trailing
  comments are ignored). Front matter at EOF without a trailing newline stays
  source in the editor (still metadata for export titles and still not
  misparsed as Markdown).
- The editor front matter card shows at most 20 metadata lines plus a
  summary; the caret reveals the full source.
- TOC is top-level only; entries are flat with level classes/indentation
  (no nested list markup in HTML); empty-heading TOC links in PDF are not
  clickable; TOC source is preserved in rendered copies.
- Footnote references inside table cells stay source in the editor; export
  renders them in cells. Nested footnote references inside footnote content
  are numbered as encountered and rendered in the footnote list; cycles
  reuse the existing number and terminate. Unreferenced definitions,
  duplicate definitions and references inside them stay unnumbered
  (`Index` 0; editor `*`/`•`, export omits them) and never shift the
  numbering of body or referenced footnotes. Headings inside footnote
  definitions are excluded from the document outline/TOC/title and render
  only in the footnote section (and add no PDF bookmark/heading target);
  a footnote reference in a heading contributes its number to the
  outline/TOC/title label. Unnumbered references render as `*` in both
  preview and rendered copy.
- Alert colours/icons are fixed GitHub-style accents in light/dark themes;
  no custom callout titles.
- No incremental parsing; the full parse on edit remains (ADR 0016).

## Consequences

- Markdown source remains the single source of truth; all new state is
  derived and disposable, and no source bytes are rewritten.
- `internal/markdown` stays pure Go and MyGo-type-free; `internal/boundary`
  passes unchanged.
- Existing behavior for regular quotes, tables, code fences, math, Mermaid
  and HTML/CSS is unchanged; `ExtFrontmatter` only changes documents whose
  first line is a closed `---`/`+++` fence at byte 0.
- Real-window visual/IME/accessibility checks for the new blocks remain part
  of the manual matrix.
