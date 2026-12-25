# ADR 0040: Outline and Navigation in the Editor and PDF Export

- Status: Accepted (2026-12-23)
- Related: ADR 0001 (Markdown source is authoritative), ADR 0008/0009
  (link affordance and link forms), ADR 0015 (editor outline and find),
  ADR 0032 (native HTML/CSS rendering), ADR 0039 (PDF export), `internal/markdown`,
  `internal/shell`, `internal/export`, `github.com/go-pdf/fpdf v0.9.0`.

## Context

The editor already has a derived outline sidebar and `#heading` anchor
navigation for Markdown links (ADR 0015 and the link affordance work): the
sidebar lists ATX/Setext headings in source order, clicks scroll without
moving the selection, and Ctrl/Cmd+click or F12 opens Markdown links while
`#fragment` scrolls to the matching heading. The preview now renders raw
HTML/CSS inline elements, but raw HTML `<a href>` tags were only text and
could not be hovered, opened or used to jump to a heading.

PDF export (ADR 0039) produced clickable external URL annotations, but it had
no viewer outline/bookmark tree and ignored `#fragment` links, so a PDF reader
could not jump between sections or show the document outline. A PDF outline
must navigate to the actual page and top position chosen by pagination, and
links may point forward to headings not laid out yet. Anchors must resolve
with the same GitHub-style slug, percent decoding, case folding and duplicate
suffix rules the editor already uses, without changing the source buffer or
introducing a second document model.

## Decision

1. **One anchor resolver in `internal/markdown`.** `AnchorIndex(fragment,
   labels)` is the shared implementation of the existing slug rules:
   optional leading `#`, percent-decoding, case-insensitive GitHub-style slug
   (lowercased letters/digits/underscore/hyphen, whitespace to one hyphen,
   punctuation dropped), duplicate suffixes `-1`, `-2`, ... and
   case-insensitive plain heading labels. `Doc.AnchorLine` now builds the
   labels from `Doc.Outline()` and delegates to `AnchorIndex`. The PDF engine
   calls the same function on its rendered heading labels, so editor and PDF
   agree on which heading a fragment names (including CJK and encoded links).
   No UI or export types enter `internal/markdown`.

2. **Editor raw HTML anchors are links without synthetic nodes.** `Doc`
   collects paired hidden inline `<a href="...">...</a>` tags per Markdown
   block as `htmlLinks` (`Start/End/Dest`). Only tags the parse hides
   (`Markers` present), with a non-empty entity-decoded `href`, paired by
   block and closed in order, become entries; tags inside source-only elements
   (SVG, script, etc.) and unclosed/unmatched tags are ignored. They are not
   appended to `Doc.Nodes()` as `markdown.Link` nodes, so HTML export,
   projection, link editing commands and outline derivation keep their
   existing node semantics. `Doc.LinkRangeAt`/`LinkAt` examine both Markdown
   Link nodes and raw anchors and return the innermost span. The existing
   shell hover status, Ctrl/Cmd-hover highlight, Ctrl/Cmd+click and F12 reuse
   `openURL`: `http`/`https`/`mailto` go to the system, `#fragment` scrolls to
   the heading without moving the caret/selection, other schemes or relative
   files do nothing. The editor outline itself remains the derived sidebar
   from ADR 0015; no new outline state or source edits are introduced.

3. **PDF bookmarks outline every rendered Markdown heading in document order** (headings inside footnote definitions and raw HTML headings are excluded from bookmarks/targets; see ADR 0050 and the limits below).
   `renderHeading` records the heading label (the same plain label as
   `Doc.Outline()`) and calls fpdf `Bookmark(title, level, y)` with the page
   and top position where the heading begins. Bookmark levels normalize gaps
   to valid nested levels (first heading at level 0, later levels never jump
   more than one deeper) so H1→H3 or quote/list headings still build a valid
   outline tree; empty headings use `(empty heading)`. Bookmark order follows
   render order, which includes headings inside quotes and lists. Raw HTML
   `<h1>`–`<h6>` inside HTML blocks are not Markdown outline entries and are
   not bookmarked.

4. **PDF internal links jump to heading destinations.** While drawing any
   clickable run/link (Markdown link run, HTML text run, HTML atom/link,
   table cell run), a `#fragment` destination is resolved against the
   precomputed document outline labels with `markdown.AnchorIndex`. If it does
   not match a heading, no annotation is created (matching the editor's
   no-op for missing anchors). A matched link allocates an fpdf internal link
   id, paints its annotation rectangle on the current page, and queues the
   id/fragment. After all pages and headings are laid out,
   `finishInternalLinks` resolves each queued fragment against the headings
   actually rendered (label/page/y), calls `SetLink(id, y, page)`, and falls
   back to the first page only defensively if an inconsistency is ever
   detected. External http/https/mailto/ftp links keep their URI
   annotations; relative non-anchor targets remain non-clickable text.
   Bookmarks and internal link destinations share the same recorded heading
   page/y, so both jump to the same place.

5. **Invariants and boundaries.** All of this is derived state over the
   source buffer: editor navigation never edits the document or marks it
   modified, and PDF export only reads the source snapshot. No new
   dependency, WebView, script runtime or font is added; PDF navigation uses
   only fpdf's bookmark/link APIs and the existing `internal/markdown`
   package.

## Consequences

- The editor outline and anchor jumps remain session/derived navigation;
  PDFs now open with an outline panel for Markdown headings and internal
  `#fragment` links work for Markdown, HTML and table content, including
  forward links resolved after layout.
- Raw HTML anchors in editor and PDF use the same percent/CJK/duplicate
  rules as Markdown anchors; raw HTML anchors do not add a parallel link node
  representation to the Markdown AST and do not affect export HTML or editing
  commands.
- PDF readers that show outlines and link annotations make navigation
  available without changing page content; PDF page output still contains
  only ordinary PDF objects.

## Limits and risks

- PDF bookmarks cover rendered Markdown headings only; headings inside raw HTML
  blocks and inside footnote definitions (ADR 0050) are not part of
  `Doc.Outline()` and therefore not bookmarked. There is no
  separate printed/visible TOC page; the outline is the PDF viewer outline.
- Internal links are same-document `#fragment` links only. Relative file
  links and non-http(s)/mailto schemes remain inert in both editor and PDF.
  Multi-word HTML anchor text may paint multiple link rectangles (one per
  text run), though all target the same destination.
- Editor raw HTML anchor hit testing over styled inline HTML replacement
  objects uses the editor's source offset mapping; the headless tests cover
  plain raw anchors and external URLs, and real-window pointer interaction
  remains part of the manual matrix.
- PDF bookmarks rely on viewer support for the outline panel; raw PDF
  destination structures are covered by headless tests, while real desktop
  viewer/menu verification is still pending.

## Tests

- `internal/export/pdf_nav_test.go`: PDF outline presence (`/Outlines`,
  `/PageMode /UseOutlines`), UTF-16 bookmark titles for every Markdown
  heading (including quote/list headings), bookmark destination page/y,
  internal links for Markdown, inline HTML, HTML block and table cell
  anchors landing on the same destination as the heading bookmark, duplicate
  `#dup`/`#dup-1`, percent-encoded CJK, missing-anchor omission, external URI
  preservation, and a headingless PDF emitting neither outline nor
  destination annotations.
- `internal/markdown/html_anchor_test.go` and
  `internal/markdown/anchor_test.go`: shared `AnchorIndex` rules, raw HTML
  anchor pairing/attributes/entities/nesting/source-only/unclosed cases, and
  unchanged Markdown Link node behavior.
- `internal/shell/html_anchor_test.go`: Ctrl+click on a raw HTML `#fragment`
  link scrolls to the heading while keeping source/selection, and an HTML
  `https` link opens its decoded href.
- Existing `internal/shell/outline_test.go` and `anchor_test.go` continue to
  pin the editor outline sidebar and Markdown anchor navigation.
- Commands executed on 2026-12-23 after this amendment are recorded in
  `docs/TESTING.md`.
