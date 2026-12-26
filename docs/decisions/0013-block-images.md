# ADR 0013: A Block Image Is a Picture Stand-In for One Source Line

- Status: Accepted for M2 (Markdown kernel K2a)
- Date: 2026-12-14
- Related: ADR 0001 (source is authoritative), ADR 0003 (parser boundary),
  ADR 0004 (reveal), ADR 0007 (rendered copy), ADR 0008 (link affordance)
- Amended by: ADR 0046 (WebP/SVG rendering and block-image viewer)

## Context

MyGo's parser already reports an image inline with its exact source range,
decoded description, destination and title (`parser.Image`). K1 and the M2
blocks hide whole lines and draw a stand-in in their place; until K2 an image
stayed source, so `![alt](pic.png)` showed as Markdown and never as a picture.

An image that is alone in its paragraph is drawn as a centered picture at
its own size, resolved against the document's directory, and shows its alt text
when the file is missing. The Markdown bytes are kept: putting the caret in the
line brings `![alt](pic.png)` back. That is exactly the source-first model of
`projection` and `editor.Block`, but it needs three things the existing
primitives do not provide on their own: a parser record with alt and title, a
way to read and decode a picture without blocking the UI thread, and a rule for
when the picture (not just a marker) is replaced.

## Decision

1. **The parser records every image inline, and only a paragraph's only image
   is a block candidate.** `markdown.Node` gains `Alt`, `Title`, `LinkStart`,
   `LinkEnd`, `LinkDest` and `ImageBlock`, and `Kind` gains `Image`. The node
   spans `![` through `)`, so its bytes slice back exactly from the source. A
   one-line paragraph whose entire content is one image, or one link whose only
   content is one image (`[![alt](src)](url)`), sets `ImageBlock`; leading
   spaces are allowed before the image, and nothing else may share the line,
   the link or the paragraph.
2. **Inline images stay source in K2a.** An image mixed with text, in a heading,
   a table cell, a list item or under a quote prefix is recorded but never
   drawn. Hiding those lines would eat another construct's marker or require a
   rich inline model with layout the editor does not have; K2b takes inline
   media and HTML. A list item's continuation paragraph that is only an image
   can still qualify, because its line has no marker to lose.
3. **The projection hides the line and returns a descriptor.** For an image
   that is not revealed, `projection.Build` emits one replacement covering the
   line from its first byte through its newline (the line's last byte when there
   is no newline) and one `projection.Image{Line, Start, End, Alt, Src, Title,
   Link}`. The shell draws a block on that line; the editor shows it in place of
   the hidden line, as it does a table. No source byte is edited and the
   descriptor carries no pixels: resolving a destination is the shell's job,
   because only the shell may import MyGo's image types.
4. **Reveal is line-granular.** A selection that touches the image's line,
   leading spaces and line end included, reveals the exact source; a caret on
   another line hides it again. This follows ADR 0004's rule for constructs
   that span a line (headings, list markers) rather than the span rule for
   inline syntax, because the construct being hidden is the whole line.
5. **Relative destinations resolve against the document's directory.** A
   destination starting with `http://`, `https://`, `//` or another URL scheme
   is not fetched in K2a: it is a placeholder with the alt text. A `data:` URL
   is decoded when it is base64 (the standard or raw alphabet); a non-base64
   data URL is unsupported rather than guessed at. A local file is read and
   decoded through `ui.DecodeBitmap`, so only PNG, JPEG and GIF load; no new
   format, dependency or network path is added. An absolute path needs no
   document directory; a document with no path (`Path() == ""`) has no base, so
   its relative images are placeholders. A missing, unreadable or undecodable
   file is a placeholder naming the alt text, never a panic or an error that
   stops the frame.
6. **One worker decodes off the UI thread, and the cache is keyed by the
   resolved identity.** `imageLoader` holds a mutex-protected `map` from a
   cleaned `file:` path or a `data:` URL's SHA-256 to a loading/ready/failed
   entry, resolves each destination once (a large data URL is hashed once, not
   every frame), and serves a queue with one goroutine started on the first
   request. A frame only looks the entry up: it never reads a file or decodes.
   A finished job posts a refresh to the window with `Context.Post`, and at
   most one is posted at a time, so decodes that land together are drawn in one
   frame, not one frame each; that refresh re-runs `Apply` with the cache's new
   state and calls the editor element's `Relayout`, which asks for the frame
   that shows the picture. The
   cache is never bypassed, so repeated `Apply` and scrolling decode nothing
   again; a failure is cached too, so an unreadable file is not retried every
   frame. Closing the window ends the worker and drops the queue.
7. **The block is measured from the bitmap, centered, and not interactive.**
   `ui.DecodeBitmap` gives the bitmap's pixel size; the block shows it at that
   size in DIPs, narrowed to 640 DIPs at most and never enlarged, preserving
   the aspect ratio (a portrait stays a portrait). The block height is the
   picture's height plus 8 DIPs above and below, so it is stable before
   measurement; while loading, and for every failure, it is a 96 DIP
   placeholder. The row centers the picture, `editor.Block.Interactive` stays
   false so a press falls through to the text, and the source line stays
   clickable: a click puts the caret on the hidden line, which reveals it.

## Consequences

- The source remains the document. Dropping every descriptor and block and
  rebuilding from the buffer yields the same result; the `.md` is byte-identical
  after projecting, scrolling or decoding.
- Block image lines are hidden without a marker text run, like tables and
  rules, so the copy path is unchanged: Cmd+C on a hidden image line still
  copies its source syntax (ADR 0007 has no image rule, and K2a does not add
  one).
- The cache is process-lifetime and has no eviction; a large document of large
  pictures keeps their decoded pixels. It is also keyed by destination, not by
  file content: a file overwritten on disk keeps the picture decoded until the
  app restarts, and a file created after a failed load stays a placeholder.
  K2a accepts both, with `Apply` cheap and correct for the common case.
- Decoding is selective by design: only destinations the shell can resolve are
  requested, and only for images that are hidden. A revealed image is not
  decoded until its line hides again.
- The linked image's destination is recorded, and `projection.Image.Link`
  carries it, but clicking the picture does not open the link: that would need
  the block to take the press (`Interactive`), which would make the source line
  unclickable, and K2a adds no new UX for it. Opening links stays the Ctrl+click
  path on the source text (ADR 0008).
- The image title is parsed and carried, but K2a never shows it: the corpus's
  hover-title line (`all-features.md` section 9) stays unmet until K2b adds a
  title affordance.
- A picture wider than the editor column is **clipped, not scaled**: the block
  caps a picture at 640 DIPs and does not re-fit to a narrower window. The
  common window is wider than 640 DIPs; a narrow window crops the right edge
  (and a 640-wide picture inside a 300-DIP window keeps its height, so it is
  cut, not letterboxed). Width-aware re-fit is K2b.
- Reference-style images (`![alt][ref]` with `[ref]: pic.png`) are promoted to
  blocks like inline ones; the parser resolves the destination, and K2a does
  not distinguish the two source forms.
- Percent-encoded local destinations are not decoded in K2a: `pics%20one.png`
  resolves to a file literally named `pics%20one.png` and placeholders unless
  that file exists. Common editors decode `%20`; K2b can add `url.PathUnescape`.
- The loader's target cache is keyed by the destination and assumes one
  document per `App`; the app currently opens one document, but a future
  Open/Save-As must key by the document path too.
- A paragraph that is only an image and sits under a quote prefix is not a
  block: hiding its line would leave the quote's bar behind and K2a has no
  quote-image layout. It stays source, as does an image inside emphasis.
- The alt text is the decoded description: a `**bold**` description shows
  `bold`, code spans show their text, and a line break inside a description
  reads as a space.
- The screenshot `docs/images/k2-image.png` renders a landscape, a portrait and
  a missing picture under a heading.

## Evidence

- `internal/markdown/image_test.go` — exact image ranges, alt/title/destination,
  linked images, CJK alt, the block-candidate limits (mixed text, second line,
  list, quote, heading, table, emphasis), unfinished images, and section 9 of
  `all-features.md` with its six images and their projection.
- `internal/projection/images_test.go` — the descriptor's fields and hidden
  line, line-granular reveal from every caret position on the line, linked
  descriptors, inline images staying source, three images apart with no
  overlap, a last line without a newline, and no content replacement.
- `internal/shell/images_test.go` — relative resolution, aspect-ratio block
  heights and painted dimensions, centering, data URL, JPEG, missing,
  undecodable and remote placeholders, CJK alt, a document with no path,
  source reveal, a click entering the source, a linked image, and the
  screenshot.
- `internal/shell/images_internal_test.go` — one decode for repeated `Apply`
  and two references to one file, a frame and `Apply` returning while a decode
  is blocked, a cached failure, one decode at a time, destination resolution
  and data URL units, the aspect-ratio fit, and a closed loader.

## Amendment (ADR 0022, 2026-12-19)

- Local destinations are percent-decoded (`url.PathUnescape`); decoding uses
  `ui.DecodeBitmapScaled(data, 4096)` and source headers are bounded to 16384 pixels per side and
  64 Mi pixels with a placeholder on refusal.
- Block images fit the current editor width (capped at 640 DIPs) through `imageFitTo`; the width
  effect is deferred while a table cell is active. Title tooltips show via native `Tooltip`;
  linked images are interactive and open their destination; only linked images get a pointer
  cursor.
- Local images reload when existence/size/mtime changes (with a generation guard against stale
  async reads), including deleted/recreated files. Same-size rewrites that preserve mtime keep
  the cached bitmap; `statFile` runs per local image per `Apply` (documented limits).
- An image alone in a quote, list or task item paragraph is now a block candidate.
- The "clipped, not scaled", "no title", "percent paths not decoded", "linked image does not
  open" and "overwritten file needs restart" limits above are resolved by this amendment.

## Amendment (ADR 0023, 2026-12-19)

A standalone raw HTML `<img src=... alt=... title=...>` block line is now parsed as a block
image node with decoded attributes and drawn through this image pipeline (percent paths,
tooltip, source-size limits, reload, line reveal). Inline HTML images mixed with text,
empty-src, trailing-text and multi-line tags remain source.

## Amendment (#18, 2026-12-24): raw HTML image sizing and alignment

- A standalone raw HTML `<img>` block now honors `width`/`height` attributes (numeric px or
  percentages), inline `style` `width`/`height`/`max-width`, natural aspect-ratio
  preservation and `align="left|center|right"` (also `style="text-align: ..."`). Markdown
  images and raw HTML images with no sizing attributes keep the natural size capped at
  640/column and centered; explicit sizes clamp to the editor column width and scale
  proportionally. Missing/remote/loading fallbacks stay 96 DIP alt placeholders.
- `markdown.Node` records the decoded raw attributes (`Width`, `Height`, `Align`, `Style`),
  `projection.Image` carries `htmlcss`-resolved `Width`/`Height`/`MaxWidth`/`Align` plain
  data, and the shell resolves sizes/alignment without touching source bytes. Reveal remains
  line-granular: a caret touching the HTML image line shows source with no block.
- Evidence: `internal/markdown` `TestHTMLImageBlockDisplayAttributes`,
  `internal/htmlcss` `TestAlignAndImagePresentationAttributes`, `internal/projection`
  `TestHTMLImageBlockDisplayAttrsProject`, `internal/shell`
  `TestHTMLImageBlockREADMEIcon` / `TestHTMLImageBlockSizingAndAlignment` and
  `internal/shell/html_image_internal_test.go`.

## Amendment (2026-12-24): images in inactive table cells

Table cells are the exception to "inline images stay source": inactive table cells render
Markdown images (including reference-style and link-wrapped forms) and standalone raw HTML
`<img ...>` tags as native inline objects through the same async loader, while active cells
keep raw-source editing. Details, sizing rules, limits and tests are recorded in the ADR 0030
amendment "Images in Inactive Table Cells". Block image behavior in this ADR is unchanged.

## Amendment (#20, 2026-12-24): inline Markdown and raw HTML images

- **Parser.** A complete single-line raw HTML `<img ...>` tag outside a source-only container
  (with a non-empty `src`) is now recorded as a non-block `Image` node with its exact tag range
  and decoded `width`/`height`/`align`/`style` attributes. Empty `src`, multi-line tags and
  `<img>` inside `<svg>`/`<picture>`/`<object>`/other source-only containers stay source
  (`markdown/html_test.go` `TestInlineHTMLImageNode`, updated `TestHTMLImageBlocks`,
  `TestHTMLTagsThatStaySource`). Markdown images in any non-block inline position (mixed text,
  headings, list/quote text, emphasis, link-wrapped badges) are no longer left as source.
- **Projection.** `projection.Result.ImageInlines []ImageInline` carries each non-block image's
  exact source range, line, decoded alt/src/title, the innermost enclosing link destination
  (`Doc.LinkAt`), and resolved raw HTML `width`/`height`/`max-width` bounds. A caret/selection
  touching the image range (inclusive edges, span reveal) emits no descriptor or replacement;
  otherwise the exact range gets an empty replacement that the shell replaces. Table cells are
  skipped (inactive cells keep `cellPiecesWithImages`/`cellImageRefs`; active cells keep raw
  source). Nested images (for example raw HTML in a Markdown image description) yield to the
  outer image; styled inline HTML spans containing image syntax keep their own descriptor and
  drop the image descriptor. No source byte changes.
- **Shell.** Inline images use the existing async `imageLoader` and one MyGo
  `editor.Replacement` per image, measured as one editor row high. The bitmap is fitted to the
  line's row height (body 24 DIP = 16x1.5; headings use their MyGo heading row height)
  preserving aspect ratio, keeping natural size when smaller; raw HTML `width`/`height`/
  `max-width` are maximum bounds capped to the row height. The bitmap is centered vertically in
  the row. Loading/missing/broken/remote/unsupported destinations draw a readable alt chip
  (measured width, deterministic placeholder) instead of raw source; when the decode lands the
  loader's post-refresh `Apply`+`Relayout` updates the replacement width and paints the bitmap.
  `Label` is alt (or `Image`), title becomes a native tooltip. A linked inline image is
  `Interactive` and opens the link on click; a plain inline image lets presses fall through to
  the text/caret. No UI-thread file I/O; never writes source bytes.
- **Known limitation (MyGo `v1.0.0-beta.14`).** `editor.Replacement` is always one text row
  high and exposes no height/wrap API, so an inline image cannot exceed its line's row height
  and tall images are scaled down; very wide short images can exceed the row width. Larger
  standalone pictures use the block image path. Reveal, copy/source behavior, CJK/emoji byte
  offsets and table cell behavior are unchanged.
- **Evidence.** `internal/markdown` (`TestInlineHTMLImageNode`, updated `TestHTMLImageBlocks`,
  `TestHTMLTagsThatStaySource`), `internal/projection` (`TestInlineImageDescriptors`,
  `TestInlineImageReveal`, `TestInlineImagesInTableCellsStayWithTheTable`,
  `TestInlineImageNestedAndStyledHTML`, updated `TestInlineHTMLSourceTagsStayVisible`),
  `internal/shell` (`TestInlineImagesInAllInlineContexts`,
  `TestInlineImageInHeadingRowHeight`, `TestLinkedInlineImageClickAndPlainFallthrough`,
  `TestInlineImageTitleTooltipAndCJKAlt`, `TestInlineImageMissingRemoteAndBrokenPlaceholders`,
  `TestInlineRawHTMLImageBoundsAndReveal`, `TestInlineImageSourceFidelityScrollAndReveal`,
  `TestInlineImageNoDocumentPath`, `TestInlineImageDisplaySizeAndRowHeight`,
  `TestInlineImageLoadsAsynchronouslyAndUpdatesLayout`, `TestCellProjectionKeepsImageSource`).

## 2026-12-24 amendment (ADR 0043)

- A standalone raw HTML block `<img>` whose computed style is right-aligned and which is
  followed (blank lines only) by one top-level paragraph, not itself a block image, now
  hides the image line through the paragraph and renders a derived left-text/right-image
  GitHub-style float block. Clicking/touching the region reveals both source parts
  together; left/center alignment and other adjacent blocks keep the existing block image
  path. See `internal/projection/float_test.go` and `internal/shell/float_image_test.go`.
