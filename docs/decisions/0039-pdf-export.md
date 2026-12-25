# ADR 0039: PDF Export in the File Menu

- Status: Accepted (2026-12-23); amended 2026-12-23 for native HTML/CSS layout,
  inline HTML/images and the emoji/rare-glyph font stack
- Date: 2026-12-23
- Related: ADR 0001 (Markdown source is authoritative), ADR 0018 (Mermaid
  preview), ADR 0032 (native HTML/CSS subset), ADR 0035 (desktop document
  lifecycle), ADR 0038 (HTML export menu; its "No PDF" note is superseded here),
  `internal/export`, `github.com/go-pdf/fpdf v0.9.0`, embedded PDF fonts, MyGo
  `v1.0.0-beta.14` `ui.ParseSVG` / `SVG.Image`.

## Context

Paper already exports Markdown as standalone HTML, but users need a printable
A4 PDF. The editor viewport intentionally collapses long tables and clamps tall
tables, so exporting the screen preview would lose rows; Mermaid diagrams can
also exceed the editor column. The PDF must therefore be rendered from the
authoritative Markdown source with its own full-document layout, keep Chinese
and Latin text readable offline, and add no browser/WebView runtime.

The editor preview now renders its supported raw HTML/CSS subset natively from
the pure `internal/htmlcss` style tree (ADR 0032 and amendments). The first
PDF cut still fell back to readable code panels for raw HTML and failed emoji
or rare glyphs to `?`; that left the exported document visibly different from
the editor for HTML/CSS documents and for multilingual/emoji text. The
amendment below closes those gaps without adding a WebView or a second
document model.

## Decision

1. **Menu path and label.** The File menu gets `Export to PDF…`
   (ID `file.export-pdf`), menu-only with no keyboard accelerator, placed
   directly after `Export to HTML…` (which sits after Revert). The
   RoleFileMenu platform roles and their order stay intact. Both clicks route
   through the owning/focused window registry like the HTML action.

2. **Authoritative source and dialog.** PDF export reuses
   `shell.App.ExportSource`: it flushes an active table cell, snapshots the
   source buffer without modifying it, and supplies `Title`, and `Path`.
   The native Save dialog is titled `Export to PDF`, filtered with `PDF`
   (`pdf`), and defaults to the document path beside the original with
   `.pdf` (`Untitled.pdf` in the documents folder for an untitled
   document). Cancel writes nothing and leaves status unchanged; dialog/write
   errors set `Export failed: <error>`; success sets
   `Exported to <basename>`. `export.WriteFileBytes` writes the rendered
   PDF atomically (temporary file + sync + rename, existing mode preserved,
   default `.pdf` appended when the chosen name has no extension).

3. **Pure-Go PDF renderer.** `export.PDF` in `internal/export` uses
   `github.com/go-pdf/fpdf v0.9.0` (MIT), a pure-Go PDF writer with no cgo,
   browser or external process. Output is A4 portrait in millimetres with
   16 mm margins, document metadata (title/author/creator/subject), and a
   footer `<title> · <page> / <total>`. The Markdown parser and inline/block
   traversal reuse the existing export helpers, so source bytes are only read
   and CRLF/CR soft line endings are normalized for layout only. Math blocks
   and inline formulas are typeset through `internal/math` (Untie + embedded
   STIX Two Math) and drawn as vector PDF paths (quadratic segments converted
   to cubic Béziers, rules filled as rectangles).

4. **Embedded fonts, faces and text coverage.** The PDF font stack is embedded
   with `go:embed` as separate fpdf UTF-8 families and every rune is mapped
   to the first family that covers it, then measured/drawn in coverage-based
   segments:
   - Droid Sans `DroidSans.ttf` (Latin/symbols regular) and
     `DroidSans-Bold.ttf` (real bold Latin cut), plus
     `DroidSansFallbackFull.ttf` for CJK;
   - `LiberationMono-Regular.ttf` for code/monospace;
   - DejaVu Sans for Latin Extended, Greek/Cyrillic, math and broad symbols;
   - Noto Sans Symbols 2 and Noto Sans Symbols for supplemental arrows,
     math and symbol coverage;
   - Noto Emoji (monochrome vector) for emoji;
   - Droid Sans Thai, Devanagari, Hebrew, Armenian, Georgian, Tamil and
     Ethiopic, plus NanumGothic for Korean.

   Emoji takes precedence over generic symbol fallbacks, and Latin/CJK cover
   ordinary text first; CJK bold and non-Latin bold are simulated with PDF
   text rendering mode 2 (real outlines are used for Latin bold). Italic runs
   are sheared 12° around the baseline so print output has slanted glyphs
   without separate italic cuts. `golang.org/x/image/font/sfnt` checks every
   embedded cmap before text reaches fpdf; only runes no embedded font can
   draw become `?`. Zero-width format characters (ZWJ/ZWNJ/BOM), variation
   selectors, control characters and unsupported invalid runes are dropped or
   sanitized.

   **Non-BMP remapping:** fpdf v0.9.0 UTF-8 fonts only accept BMP code points
   and panic on non-BMP runes in `generateCIDFontMap`. The embedded copies of
   `DroidSansFallbackFull.ttf`, `DejaVuSans.ttf`,
   `NotoSansSymbols2-Regular.ttf`, `NotoSansSymbols-Regular.ttf` and
   `NotoEmoji.ttf` therefore have generated cmap-format-4 tables mapping
   non-BMP code points to BMP Private Use Area slots (U+E000+); the matching
   `pdfRemapCJK/DejaVu/Symbols2/Symbols1/Emoji` tables live in
   `internal/export/pdf_font_remaps.go` and are generated together with the
   font copies. Glyph outlines and other tables are untouched; modified copies
   keep their original licenses (listed in `THIRD_PARTY_NOTICES.md`).

   Inline code keeps its shaded background; fenced code blocks are highlighted
   through an optional `PDFOptions.Code` callback (the desktop host tokenizes
   with MyGo's bundled language tokenizer and maps token kinds to print-safe
   colour tones), falling back to plain monospace for unknown languages or
   indented code. Links are drawn with an underline and clickable PDF link
   annotations for http/https/mailto/ftp URLs.

5. **Tables expand completely.** Tables are laid out independently of editor
   collapse/scroll state. Natural column widths are measured across every cell
   (including multiple lines, `<br>`, inline math and inline HTML/image
   atoms), fitted to the available width with a minimum column width, and
   every cell is wrapped by word / CJK / long-word breaking. Rows grow to the
   tallest cell, rows paginate across pages, and page breaks repeat the header
   row. A single oversized row splits across pages in line chunks instead of
   being clipped; each row tracks per-line extra ascent/descent so inline
   images and styled HTML boxes enlarge their line without overlapping
   neighbouring rows. Cell alignment (L/C/R), header shading, grid borders,
   inline styles and links are preserved.

6. **Mermaid diagrams are shown whole.** A Mermaid fence invokes the optional
   `PDFOptions.Mermaid` callback. The desktop host lazily creates a Pele
   engine through `internal/mermaid` (light theme, `MaxWidth: 1200`, SVG
   format, 8 s timeout), parses the SVG with MyGo `ui.ParseSVG`, rejects
   unsupported SVG elements, and rasterizes it at 8× logical size (clamped to
   3600 px per side) onto an opaque white PNG. At the renderer's 2.5× display
   cap this is about 307 DPI, and when fitted to A4 width the 3600 px cap is
   over 500 DPI, so diagrams print sharply. The PDF embeds that PNG and
   scales it to fit both the available content width and page height, centered,
   after reserving space; a tall diagram moves to a fresh page rather than
   being clipped. Results are cached by source within the export. If the
   callback is absent/fails or the image cannot be embedded, the fence falls
   back to a readable code block so no content is lost.

7. **Images and fallback content.** Block images and inline Markdown images
   either decode a base64 `data:image/png|jpeg|gif` URL (size-capped at
   64 MiB) or resolve a relative path against `BaseDir` (the document's
   folder), read local PNG/JPEG/GIF files up to 64 MiB (GIF is decoded and
   re-encoded as its first frame to PNG), and scale to fit their containing
   box/page while preserving aspect ratio. Inline images become inline atom
   boxes in text lines; HTML `<img>` tags resolve the same local/`data:`
   sources and honour CSS/HTML width and height with aspect-ratio fitting.
   Missing, remote/scheme, non-regular, malformed or unsupported images render
   as `[image: alt]` (or the alt text placeholder). Math is vector-typeset;
   a formula that cannot be typeset falls back to a readable code panel.

8. **Non-blocking export with UI-thread status.** The native save dialog and
   source snapshot run on the UI thread; once a destination is chosen,
   rendering and atomic writing run on a background goroutine. Completion
   status (`Exported to <basename>` / `Export failed: <error>`) is posted back
   through `Window.Update`, so large documents and many diagrams keep the
   window responsive. Tests inject a launch function to verify the split
   synchronously. The PDF is rendered in memory and written atomically; no
   source/undo/state is modified.

9. **HTML/CSS layout reuses `internal/htmlcss` (amendment).** The PDF engine
   does not implement a second HTML parser or CSS cascade. `prepareHTML`
   pre-scans document HTML blocks for `<style>` stylesheets, and
   `renderHTMLBlock` parses each raw HTML block with `htmlcss.ParseFragment`,
   adds any nested `<style>` rules (including blocks inside quotes/lists) and
   calls `htmlcss.Compute` with the body CSS pixel size as root font size.
   `pdf_html.go` implements the layout/paint pass for the same computed
   subset the editor renders: block flow with anonymous inline paragraphs,
   inline text styles (colour, font size, weight, italic, underline,
   strike-through, light background, monospace family detection, links),
   text alignment, width/height, padding/margins (including auto horizontal
   centring), solid/dashed borders with alpha, border-radius, background
   colours/alpha, flex row/column with reverse/justify-content/align-items/
   gap, preserved whitespace for `<pre>`, `<br>`, `<hr>`, `<img>`, and
   style-only/metadata blocks skipped. Non-renderable non-style blocks keep
   the safe readable code-panel fallback; `display:none`/script/style content
   is not painted. Block HTML layouts paginate by slicing box backgrounds and
   borders across pages and continuing lines on the new page.

   **Inline HTML:** `pdf_html_inline.go` pairs inline HTML open/close tags per
   Markdown block. Unstyled, non-semantic paired tags are hidden and their
   inner Markdown renders normally; paired tags with inline `style`, a
   matching CSS rule, or semantic tags (`strong/b/em/i/cite/var/dfn/del/s/
   strike/mark/code/kbd/samp/tt/a[href]`) render through the HTML/CSS engine
   as measured inline atoms. The contents of such an atom are translated from
   Markdown inline source (emphasis, code, links, images, breaks, nested raw
   HTML) into an HTML fragment before `htmlcss` computes it, so styled spans
   containing Markdown show formatted text instead of literal markers.
   `<br>`, paired `<u>/<ins>` and other source-only tags keep their existing
   Markdown/reveal behavior. Inline HTML images and Markdown inline images
   become atom runs with width/baseline/height data; `wrapRuns` refits atoms
   to the available width and expands line ascent/descent when an atom is
   taller than the base line. Empty/atom-only/math-only paragraphs still
   count as visible. HTML parsing also applies the HTML rule that ignores one
   leading newline immediately inside `<pre>`/`<listing>`/`<textarea>`.

10. **PDF outline and internal jumps (2026-12-23 amendment, ADR 0040).**
   Every rendered Markdown heading calls fpdf `Bookmark` at its page/top with
   normalized nesting (empty labels use `(empty heading)`) so PDF viewers show
   the document outline; raw HTML headings are not Markdown outline entries.
   `#fragment` links (Markdown, HTML text/atom, table cells) resolve against
   the shared `markdown.AnchorIndex` rules and create deferred internal link
   annotations whose `SetLink(y,page)` targets are filled after all headings
   are laid out; missing anchors create no annotation, and external URLs keep
   URI annotations. Bookmarks and internal jumps use the same recorded
   destinations.

## Consequences

- Markdown source remains the sole authority; PDF export only reads it and
  derives a disposable document.
- Tables are never truncated by editor folding, Mermaid diagrams are always
  fitted as a whole, HTML/CSS renders like the editor subset, and emoji/rare
  scripts no longer fail to `?` merely because they are outside the BMP.
- The PDF renderer stays UI-independent inside `internal/export` (reusing the
  pure `internal/htmlcss` and `internal/math` packages); only the desktop host
  adapts Mermaid via MyGo's SVG rasterizer and code highlighting via MyGo's
  tokenizer callback. No browser or JavaScript runtime is added for PDF
  output (Mermaid still uses the existing embedded goja/Pele pipeline).
- New direct dependencies/embedded assets are recorded in
  `THIRD_PARTY_NOTICES.md`: fpdf v0.9.0 (MIT), `golang.org/x/image`
  (BSD-3-Clause, used for sfnt), Droid Sans family and scripts (Apache-2.0,
  NOTICE in `internal/export/fonts/`), Liberation Mono (SIL OFL 1.1),
  DejaVu Sans (Bitstream Vera/Arev license), Noto Sans Symbols 2, Noto Sans
  Symbols, Noto Emoji and NanumGothic (SIL OFL 1.1), with their license texts
  in `internal/export/fonts/`. The remapped font copies keep the same
  licenses.

## Limits and known risks

- The HTML/CSS renderer covers the documented `internal/htmlcss` subset, not
  a browser: no external stylesheets, media queries, `:hover`/state
  pseudo-classes, pseudo-elements, full CSS grid/positioned layout or
  `flex-wrap`; HTML tables follow the block-flow defaults of `htmlcss`
  rather than CSS table layout; `<details>` is non-interactive; scripts are
  never executed and unsafe values are ignored. Inline styled atoms taller
  than a whole page are not split across pages (block HTML boxes are).
- Fonts lack GSUB/GPOS shaping and bidi reordering: Arabic/Indic and other
  complex scripts draw isolated/unshaped glyph forms left-to-right, and emoji
  ZWJ/family, flag and skin-tone sequences render as their component glyphs
  (ZWJ/variation selectors are dropped). Emoji use the monochrome vector Noto
  Emoji face, not color bitmap glyphs. Code points not covered by any embedded font (for example
  most CJK Extension B ideographs beyond the bundled fallback's coverage)
  still become `?`.
- fpdf non-BMP support is achieved by PUA remapping, so copied/extracted text
  for remapped non-BMP glyphs yields PUA code points instead of the original
  Unicode scalar values; BMP text extracts normally.
- Only local PNG/JPEG/GIF files and `data:` base64 PNG/JPEG/GIF URLs are
  embedded; remote HTTP(S)/`file:`/other schemes are not fetched. Relative
  images of an unsaved Untitled document have no base folder and fall back to
  alt text.
- Bold is genuine only for Latin (other bold faces are stroke-simulated);
  italic uses a 12° shear transform; code highlighting depends on MyGo's
  bundled language tokenizer (unknown languages are plain monospace).
- Diagrams are rasterized (8×, capped at 3600 px per side, ~307 DPI at the 2.5×
  display cap and >500 DPI when fitted to A4 width) rather than embedded as
  vector PDF; very large diagrams may be softer.
- PDF is fixed A4 portrait; there are no page-size/orientation/print-dialog
  options and no batch export. PDF bookmarks cover rendered Markdown headings
  only (headings inside footnote definitions and HTML `<h1>`–`<h6>` inside raw
  HTML blocks are not bookmarked; see ADR 0050), and there is no printed TOC
  page; missing `#fragment` targets create no annotation.
- Native save dialogs and the real menu click path are covered by headless
  tests/fakes; per-platform real-window manual verification remains pending.

## Tests

- `internal/export/pdf_nav_test.go`: PDF bookmark outline, heading
  destinations, internal `#fragment` jumps across pages (Markdown, inline
  HTML, HTML block, table cells), duplicate/encoded CJK anchors, missing
  anchor omission and external URI preservation.
- `internal/export/pdf_html_test.go`: HTML block CSS layout (class rules,
  background/padding/border/radius, border box geometry, flex row
  space-between/gap/fixed width/colour, width 50% + auto margin centring,
  text-align right, display:none, pre whitespace + leading-newline rule,
  hr box); inline HTML CSS class/style/nested Markdown (bold/italic/code/link,
  red inherited colour, background box, mark highlight, kbd monospace, class
  rule); inline and HTML `<img>` embedding/aspect/data URLs and missing-image
  placeholders; atom/math-only visibility; style-only skip vs non-style
  fallback and quote-local `<style>` registration; long HTML box multi-page
  slicing; table row extra height from image atoms and table-image PDF;
  emoji/rare glyph sanitize/remap/family-selection and end-to-end PDF.
- `internal/export/pdf_test.go`: coverage sanitize (supported `Ⱥ`/`😀`
  retained, ZWJ/VS16 dropped, invalid replaced with `?`); mixed CJK/Latin
  wrapping; bold/mono/CJK family selection; highlighted code runs and rune
  wrapping; vector inline/display math and fallback; data-URL image decoding
  and fallback; column fitting and multi-line row expansion; full document
  with a 70-row table, lists/quotes, code/math/HTML and Mermaid; Mermaid
  fallback plus local image; empty/malformed input; `TestPDFUnderlineDoesNotRecurse`;
  and `TestPDFAllFeaturesCorpus` exporting the real corpus (23 A4 pages,
  509841 bytes after the navigation amendment, embedded local images; includes the
  section 10 raw HTML anchor and section 12 emoji/rare-glyph fixtures).
- `internal/htmlcss/html_pre_test.go`: leading newline stripping for
  `<pre>`/`<textarea>`/`<listing>` (LF, CRLF, keeping a second newline,
  nested elements preserved).
- `internal/export/file_test.go`: `TargetPathExt` and atomic
  `WriteFileBytes` default `.pdf`.
- `pdf_export_test.go`: default path/dialog options, cancel/error/success
  action flow, non-blocking async start flow, end-to-end `writePDFForDocument`
  with real Pele/MyGo Mermaid rasterization producing a multipage PDF with an
  embedded image, 8× high-res PNG + cache check, code-highlighter token/tone
  mapping, menu item placement/dispatch, default extension.
- `menu_test.go`/`export_menu_test.go`: existing HTML menu tests still pass;
  menu order check ensures the PDF item follows HTML.
- Commands executed on 2026-12-23 after the HTML/CSS + emoji/rare-glyph
  and navigation amendments: `gofmt -l .`, `env -u DISPLAY -u WAYLAND_DISPLAY
  go build ./...`, `go vet ./...`, `go test -count=1 ./...` (all packages ok),
  `go test -race -count=1 ./...` (all packages ok), `go mod tidy -diff`,
  `git diff --check` (all clean/ok). Visual/PDF checks: `pdftoppm` page renders
  for the HTML/CSS probe (backgrounds, borders, radius, flex, pre, hr,
  centred boxes, images) and the emoji/rare-glyph probe (all sample emoji and
  scripts rendered, no `?`); `pdfinfo`/`pdftotext` validated page counts and
  content; navigation tests validate bookmark outline/destinations and
  internal/external annotations (23-page all-features export with 34 bookmarks
  and 23 link annotations). Real-window menu/dialog/viewer-outline checks
  remain manual.

## Amendment (#21, 2026-12-24): HTML image CSS max-width

- `fitHTMLImageSize` now clamps HTML image atoms and boxes by the parsed `max-width` resolved
  against the containing width, scaling height by the natural aspect ratio the same way the
  editor does (for example `style="width: 240px; max-width: 120px"` exports at 120 px wide).
  Evidence: `internal/export` `TestPDFHTMLImageMaxWidth`.

## Amendment (2026-12-25): active-cell flush before snapshot

- `shell.App.ExportSource` flushes an active table cell with pending text
  before sampling the source: that flush commits the cell text as an ordinary
  undoable edit (buffer and version change, an undo step exists; the main
  editor selection is unchanged) and the resulting snapshot includes it,
  matching Save and print preview. Without an active table cell (or with an
  unchanged active cell) the snapshot is read-only: source, version,
  selection, undo and dirty state are unchanged. This clarifies point 2 above.
  Regression: `TestExportSourceFlushesActiveCell`,
  `TestPrintPreviewSnapshotFlushesActiveCell`,
  `TestPrintPreviewActiveCellFlushesPendingText`.
