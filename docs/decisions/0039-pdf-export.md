# ADR 0039: PDF Export in the File Menu

- Status: Accepted (2026-12-23)
- Date: 2026-12-23
- Related: ADR 0001 (Markdown source is authoritative), ADR 0018 (Mermaid
  preview), ADR 0035 (desktop document lifecycle), ADR 0038 (HTML export
  menu; its "No PDF" note is superseded here), `internal/export`,
  `github.com/go-pdf/fpdf v0.9.0`, embedded Droid Sans fonts, MyGo
  `v1.0.0-beta.14` `ui.ParseSVG` / `SVG.Image`.

## Context

Paper already exports Markdown as standalone HTML, but users need a printable
A4 PDF. The editor viewport intentionally collapses long tables and clamps tall
tables, so exporting the screen preview would lose rows; Mermaid diagrams can
also exceed the editor column. The PDF must therefore be rendered from the
authoritative Markdown source with its own full-document layout, keep Chinese
and Latin text readable offline, and add no browser/WebView runtime.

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

4. **Embedded fonts, faces and text coverage.** Four fonts are embedded with
   `go:embed`: Apache-2.0 `DroidSans.ttf` (Latin/symbols regular),
   `DroidSans-Bold.ttf` (Latin bold), `DroidSansFallbackFull.ttf` (CJK), and
   SIL OFL 1.1 `LiberationMono-Regular.ttf` (code). They are declared as
   separate fpdf UTF-8 families and runs are split by rune coverage for
   measurement and drawing: Latin bold uses the real bold cut; CJK/fallback
   bold is simulated with PDF text rendering mode 2; code uses real monospace
   glyphs with CJK/font fallbacks; italic is sheared 12° around the baseline
   with fpdf transforms (works for both Latin and CJK without an italic cut).
   `golang.org/x/image/font/sfnt` checks every embedded cmap before text
   reaches fpdf; runes none of the fonts cover (e.g. emoji) become `?`, and
   zero-width/variation format characters are dropped. Inline code keeps its
   shaded background; fenced code blocks are highlighted through an optional
   `PDFOptions.Code` callback (the desktop host tokenizes with MyGo's bundled
   language tokenizer and maps token kinds to print-safe colour tones),
   falling back to plain monospace for unknown languages or indented code.
   Links are drawn with an underline and clickable PDF link annotations for
   http/https/mailto/ftp URLs.

5. **Tables expand completely.** Tables are laid out independently of editor
   collapse/scroll state. Natural column widths are measured across every cell
   (including multiple lines and `<br>`), fitted to the available width with a
   minimum column width, and every cell is wrapped by word / CJK / long-word
   breaking. Rows grow to the tallest cell, rows paginate across pages, and
   page breaks repeat the header row. A single oversized row splits across
   pages in line chunks instead of being clipped. Cell alignment (L/C/R),
   header shading, grid borders, inline styles and links are preserved.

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

7. **Images and fallback content.** A paragraph that is a single image either
   decodes a base64 `data:image/png|jpeg|gif` URL (size-capped at 64 MiB) or
   resolves a relative path against `BaseDir` (the document's folder), reads
   local PNG/JPEG/GIF files up to 64 MiB (GIF is decoded and re-encoded as its
   first frame to PNG), and scales to fit the content area while preserving
   aspect ratio. Missing, remote/scheme, non-regular, malformed or unsupported
   images render as `[image: alt]`; inline (non-block) images render similarly.
   Math is vector-typeset; raw HTML blocks and inline raw HTML are not
   rendered as HTML/CSS and remain readable shaded code text, preserving
   source content rather than silently rewriting it. A formula that cannot be
   typeset falls back to a readable code panel.

8. **Non-blocking export with UI-thread status.** The native save dialog and
   source snapshot run on the UI thread; once a destination is chosen,
   rendering and atomic writing run on a background goroutine. Completion
   status (`Exported to <basename>` / `Export failed: <error>`) is posted back
   through `Window.Update`, so large documents and many diagrams keep the
   window responsive. Tests inject a launch function to verify the split
   synchronously. The PDF is rendered in memory and written atomically; no
   source/undo/state is modified.

## Consequences

- Markdown source remains the sole authority; PDF export only reads it and
  derives a disposable document.
- Tables are never truncated by editor folding, and Mermaid diagrams are
  always fitted as a whole, satisfying the export requirements without
  changing editor behavior.
- The PDF renderer stays UI-independent inside `internal/export`; only the
  desktop host adapts Mermaid via MyGo's SVG rasterizer. No browser or
  JavaScript runtime is added for PDF output (Mermaid still uses the existing
  embedded goja/Pele pipeline).
- New direct dependencies/embedded assets are recorded in
  `THIRD_PARTY_NOTICES.md`: fpdf v0.9.0 (MIT), `golang.org/x/image`
  (BSD-3-Clause, used for sfnt), Droid Sans regular/bold + Droid Sans
  Fallback (Apache-2.0, with the NOTICE text in `internal/export/fonts/`),
  and Liberation Mono (SIL OFL 1.1, with `LICENSE-LiberationMono.txt`).

## Limits and known risks

- Raw HTML blocks and inline HTML tags are still literal text / shaded code
  panels rather than native HTML/CSS layout; this is the main remaining
  fidelity gap versus the editor.
- Only local PNG/JPEG/GIF files and `data:` base64 PNG/JPEG/GIF URLs are
  embedded; remote HTTP(S)/`file:`/other schemes are not fetched. Relative
  images of an unsaved Untitled document have no base folder and fall back to
  alt text; inline (non-paragraph) Markdown images show `[image: alt]`.
- Embedded fonts still lack emoji and some rare Unicode glyphs; such runes
  become `?` (zero-width/variation format characters are dropped).
- Bold is genuine only for Latin (CJK bold is stroke-simulated); italic uses
  a 12° shear transform; code highlighting depends on MyGo's bundled language
  tokenizer (unknown languages are plain monospace).
- Diagrams are rasterized (8×, capped at 3600 px per side, ~307 DPI at the 2.5×
  display cap and >500 DPI when fitted to A4 width) rather than embedded as
  vector PDF; very large diagrams may be softer.
- PDF is fixed A4 portrait; there are no page-size/orientation/print-dialog
  options and no batch export.
- Native save dialogs and the real menu click path are covered by headless
  tests/fakes; per-platform real-window manual verification remains pending.

## Tests

- `internal/export/pdf_test.go`: font coverage sanitize; font-face selection
  (bold Latin, monospace code with CJK fallback); mixed CJK/Latin run wrapping;
  highlighted code runs and rune wrapping; vector inline/display math and
  fallback; data-URL image decoding and fallback; column fitting and
  multi-line row expansion; full document with a 70-row table (header
  repeated, all rows), long paragraph, lists/quotes, code/math/HTML and
  Mermaid; Mermaid fallback plus local image; empty and malformed input;
  rendered samples verified with `pdfinfo`/`pdfimages`/`pdftotext
  -layout`/`pdftoppm` (4 A4 pages, 45 rows, 45 second lines, 4 headers,
  2048×2360 Mermaid at 307 DPI; feature probe checked real bold/italic,
  highlighted monospace code, vector inline/display math, data image);
  `TestPDFUnderlineDoesNotRecurse` pins `<u>/<ins>` Underline nodes to their
  inner plain text (a recursive collectInline bug previously overflowed the
  stack when exporting `all-features.md`), and `TestPDFAllFeaturesCorpus`
  exports the real 30-page corpus with embedded local images in ~0.1 s.
- `internal/export/file_test.go`: `TargetPathExt` and atomic
  `WriteFileBytes` default `.pdf`.
- `pdf_export_test.go`: default path/dialog options, cancel/error/success
  action flow, non-blocking async start flow, end-to-end `writePDFForDocument`
  with real Pele/MyGo Mermaid rasterization producing a multipage PDF with an
  embedded image, 8× high-res PNG + cache check, code-highlighter token/tone
  mapping, menu item placement/dispatch, default extension.
- `menu_test.go`/`export_menu_test.go`: existing HTML menu tests still pass;
  menu order check ensures the PDF item follows HTML.
- Commands executed on 2026-12-23 after the limit-removal follow-up and
  underline-recursion fix: `gofmt -l .`, `go build ./...`, `go vet ./...`,
  `go test -count=1 ./...` (all 16 packages ok, export 0.600s),
  `go test -race -count=1 ./...` (all 16 packages ok, export 4.518s),
  `go mod tidy -diff`, `git diff --check` (all clean/ok; concurrent background
  Mermaid export also race-checked). A real `writePDFForDocument` run on
  `all-features.md` produced 30 A4 pages (2281349 bytes, 13 Mermaid images)
  in 1.82 s with no stack overflow.
