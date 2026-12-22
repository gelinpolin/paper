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
   and CRLF/CR soft line endings are normalized for layout only.

4. **Embedded fonts and text coverage.** Two Apache-2.0 Droid Sans fonts are
   embedded with `go:embed`: `DroidSans.ttf` (Latin, digits, symbols) and
   `DroidSansFallbackFull.ttf` (CJK). They are declared as separate fpdf
   UTF-8 font families and runs are split by rune coverage for measurement and
   drawing, so mixed Chinese/English lines work. `golang.org/x/image/font/sfnt`
   checks the cmap before text reaches fpdf; runes neither font covers (e.g.
   emoji) become `?`, and zero-width/variation format characters are dropped.
   Bold uses PDF text rendering mode 2 (stroke+fill); italic is tracked as a
   style bit but not slanted; inline code uses a shaded background and smaller
   size; code blocks use the same proportional font (no monospace face or
   syntax colours). Links are drawn with an underline and clickable PDF link
   annotations for http/https/mailto/ftp URLs.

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
   unsupported SVG elements, and rasterizes it at 3× logical size (clamped to
   3600 px per side) onto an opaque white PNG. The PDF embeds that PNG and
   scales it to fit both the available content width and page height, centered,
   after reserving space; a tall diagram moves to a fresh page rather than
   being clipped. Results are cached by source within the export. If the
   callback is absent/fails or the image cannot be embedded, the fence falls
   back to a readable code block so no content is lost.

7. **Images and fallback content.** A paragraph that is a single image resolves
   relative references against `BaseDir` (the document's folder), reads local
   PNG/JPEG/GIF files up to 64 MiB (GIF is decoded and re-encoded as its first
   frame to PNG), and scales to fit the content area while preserving aspect
   ratio. Missing, remote/scheme, non-regular or unsupported images render as
   `[image: alt]`; inline images render similarly. Display math blocks,
   inline math, raw HTML blocks and inline raw HTML are not typeset; math and
   raw HTML appear as readable shaded code text, preserving source content
   rather than silently rewriting it.

8. **Synchronous export on the UI thread.** Rendering and writing run inside
   the menu click's `Window.Update` like HTML export. The PDF output is
   generated in memory and written atomically; no source/undo/state is
   modified.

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
  (BSD-3-Clause, used for sfnt), and Droid Sans / Droid Sans Fallback
  (Apache-2.0, with the NOTICE text in `internal/export/fonts/`).

## Limits and known risks

- PDF export is not a full typesetter: math is not rendered, raw HTML is
  literal text, code uses the proportional font without syntax coloring,
  italic is not visually slanted, and bold is simulated with stroke+fill.
- Only local PNG/JPEG/GIF images are embedded; remote/data URLs are not
  fetched. Relative images of an unsaved Untitled document have no base folder
  and fall back to alt text.
- Fonts lack emoji and some rare Unicode glyphs; such runes become `?`.
- Diagrams are rasterized (3×, capped at 3600 px per side) rather than
  embedded as vector PDF; extremely large diagrams will be softer.
- Rendering is synchronous on the UI thread; very large documents with many
  Mermaid diagrams can briefly block the window while exporting.
- Native save dialogs and the real menu click path are covered by headless
  tests/fakes; per-platform real-window manual verification remains pending.

## Tests

- `internal/export/pdf_test.go`: font coverage sanitize; mixed CJK/Latin run
  wrapping; column fitting and multi-line row expansion; full document with a
  70-row table (header repeated, all rows), long paragraph, lists/quotes,
  code/math/HTML and Mermaid; Mermaid fallback plus local image; empty and
  malformed input; rendered sample verified with `pdfinfo`/`pdftotext
  -layout`/`pdftoppm` (4 A4 pages, 45 rows, 45 second lines, 4 headers).
- `internal/export/file_test.go`: `TargetPathExt` and atomic
  `WriteFileBytes` default `.pdf`.
- `pdf_export_test.go`: default path/dialog options, cancel/error/success
  action flow, end-to-end `writePDFForDocument` with real Pele/MyGo Mermaid
  rasterization producing a multipage PDF with an embedded image, high-res
  PNG + cache check, menu item placement/dispatch, default extension.
- `menu_test.go`/`export_menu_test.go`: existing HTML menu tests still pass;
  menu order check ensures the PDF item follows HTML.
- Commands executed on 2026-12-23: `gofmt -l .`, `go build ./...`,
  `go vet ./...`, `go test -count=1 ./...`, `go test -race -count=1 ./...`,
  `go mod tidy -diff`, `git diff --check` (all clean/ok).
