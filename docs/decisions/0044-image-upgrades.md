# ADR 0044: Image Formats, Block-Image Viewer, Batch Cleanup and Untitled Insertion

- Status: Accepted (2026-12-25)
- Date: 2026-12-25
- Related: ADR 0001 (Markdown source is authoritative), ADR 0013 (block images),
  ADR 0026 (image revalidation), ADR 0032 (native HTML/CSS), ADR 0037 (image
  insertion and drop), ADR 0039 (PDF export), MyGo `v1.0.0-beta.14` `ui.ParseSVG`,
  `ui.Image`, `ui.DialogBase`, existing dependency `golang.org/x/image/webp`

## Context

The P1 image gap audit identified five gaps: local WebP was rejected, local SVG
was not rendered, block images had no viewer, imported assets leaked on a
partially failed multi-image batch and on undo, and Untitled tabs refused image
insertion. The Markdown buffer must stay the single source of truth: formats,
viewer operations and asset handling may add or derive state, but must never
rewrite source bytes, move the selection or corrupt undo/redo.

## Decision

1. **Local WebP.** The existing `golang.org/x/image/webp` dependency registers a
   Go image decoder for WebP; no new dependency is added. `internal/assets`
   accepts `.webp` (validated with `image.DecodeConfig`, same 32 MiB / 16384 px
   side / 64 Mi pixels limits), the shell's loader decodes WebP through MyGo's
   `DecodeBitmapScaled`, the image picker filter and drop classifier include
   `webp`, and the shared loader paths (block, float, inline, inactive table
   cell, HTML block `<img>`, `data:image/webp`) work unchanged. PDF export
   accepts local and base64 `data:image/webp` images, decodes them with Go and
   re-encodes to PNG before handing them to fpdf (like GIF). Clipboard paste
   stays PNG-only.

2. **Local SVG, native and safe.** Imported `.svg` files and local/data-URL SVG
   references are parsed once by MyGo `ui.ParseSVG` off the UI thread in the
   existing single image worker and drawn as `ui.Image(*ui.SVG)` in block,
   float, inline, inactive table-cell and HTML-block `<img>` paths. Security is
   enforced twice:
   - `assets.ValidateSVG` (pure Go, called on import and again by the loader
     for every SVG, including direct local files and data URLs) requires
     well-formed UTF-8 XML with an `<svg>` root, bounds the document to 4 MiB
     with element/depth limits, and rejects DOCTYPE/directives, non-`xml`
     processing instructions, `script`, `foreignObject`, iframe/object/embed/
     handler elements, `on*` event attributes, external URLs (`http:`,
     `https:`, `file:`, `//`, etc.) and `@import`/external `url()`.
   - The loader accepts the parsed SVG only when MyGo reports no unsupported
     features (`SVG.Unsupported()` is empty) and its natural size is positive
     and within the source dimension/pixel limits. MyGo never executes scripts
     or fetches resources; unsupported or unsafe documents fall back to the
     existing alt placeholder rather than drawing partially.
   SVG is not embedded in PDF export (rendering stays pure Go without MyGo UI in
   `internal/export`); PDF falls back to `[image: alt]`.

3. **Block-image viewer.** Ready block images (Markdown or standalone raw HTML
   `<img>`, bitmap or SVG) get an explicit top-right `⤢` button labelled
   `Open image viewer: <alt>`. The picture itself keeps its existing behavior
   (click-through to reveal source; linked images still open their URL), so the
   button is the only way to open the viewer. The block root becomes a named
   `RoleGroup` (with a labeled `RoleImage` child) because MyGo hides
   descendants of a `RoleImage` leaf, which would make the button unreachable
   to assistive technology; the accessible image name is preserved. The viewer
   is a `ui.DialogBase` modal named `Image viewer` with a focusable, labeled
   picture viewport, `Zoom out image` / `Zoom in image` / `Reset image zoom to
   fit` (Fit/Reset) / `Close image viewer` buttons, and 0.5–4× zoom (reusing
   `diagramMotion` clamping/fit math). The viewport supports drag pan,
   Ctrl/Cmd+wheel and pinch zoom around the pointer, plain/Shift wheel pan,
   double-click fit/2× toggle, and `+`/`=`/`-`/`0`/arrow keys while focused;
   Escape, Close and backdrop click dismiss it and restore editor focus. All
   viewer operations mutate only derived motion/epoch state: they never touch
   the document, selection or undo history. Scope is block images only; inline,
   table-cell and HTML-block `<img>` images have no viewer button.

4. **Asset cleanup: rollback partial batches, keep undo assets.** `internal/assets`
   adds tracked imports (`ImportBytesTracked`, `ImportFileTracked`,
   `WriteStreamTracked`) returning `Import{Path, Created}`, where `Created` is
   the absolute path of a file newly written with `O_EXCL` into the document's
   `assets/` folder and is empty for an in-folder file referenced in place.
   `InsertImageFiles` records created paths for the batch; if any later file
   fails, `RemoveCreated` deletes only those paths. `RemoveCreated` refuses
   anything outside the document's `assets/` folder (symlink-aware), any
   non-regular file, and missing paths are ignored; pre-existing colliding files
   are never in the created list. The empty `assets/` folder may remain.
   Automatic deletion on undo is deliberately **not** implemented: redo needs
   the asset file to exist, the same asset may be referenced by another open
   tab or externally, edits that remove a reference are not necessarily undo,
   and the editor history has no redo-discard hook that would make deferred
   deletion provably safe. Undo/redo therefore keep copied assets (redo renders
   the picture with no broken reference). A future safe orphan-cleanup policy
   must add reference tracking across open documents and redo-safe restoration
   before deleting anything.

5. **Untitled image insertion: Save As first.** Instead of inventing a staging
   location, `prepareImageInsert` runs the existing Save flow (`App.Save` →
   bound `FileHost.Save`, which is the workbench's Untitled Save As prompt)
   before picker, drop or clipboard image import when `doc.Path()` is empty and
   a host is bound. A successful save sets the document path and the import
   proceeds into `<docDir>/assets/`; a canceled save shows the existing
   `Save the document before ... images` status and does not open the picker or
   change source; a failed save preserves `Save failed: <error>` and leaves
   source untouched. A multi-image drop saves once for the whole batch. An
   unbound standalone shell (tests/no host) keeps the save-first refusal and the
   existing picker placeholder fallback. No temp assets, no source rewrite and
   no migration step are needed.

## Consequences

- Image rendering/import accepts PNG, JPEG, GIF, WebP and SVG with the same
  dimension limits; SVG adds the 4 MiB document/XML safety rules and MyGo
  feature-support fallback; PDF embeds WebP (and GIF) through PNG but falls back
  for SVG.
- Block images expose a viewer button without breaking click-to-reveal or link
  clicks; the block's accessible root changes from an image leaf to a named
  group containing a named image and the button.
- A failed multi-image batch leaves no new copies; a colliding pre-existing
  asset and in-folder references are preserved. Undo/redo still leave copied
  assets on disk (documented limit; no automatic orphan cleanup).
- Untitled tabs with a workbench host can insert images after Save As; cancel
  and save errors leave source unchanged. Tests cover save success/cancel/error,
  multi-drop save-once, paste, and no-host fallback.
- Still out of scope: remote image download, clipboard JPEG/GIF/WebP fallback,
  image crop/resize/caption UI, viewer for inline/table/HTML-block images,
  automatic orphan cleanup on undo, PDF SVG embedding.

## Tests

- `internal/assets/assets_test.go`: WebP decode/validation, SVG valid/unsafe/
  malformed/external/oversized validation, tracked import paths, WebP/SVG import
  and extension normalization, `RemoveCreated` containment and preservation of
  pre-existing/outside files.
- `internal/shell/image_formats_test.go`: WebP/SVG block rendering (including
  pixels and viewer buttons), SVG data URL, unsupported/malformed/invalid WebP/
  oversized SVG fallbacks, inline/table/HTML-block SVG & WebP, CJK/CRLF byte
  fidelity, direct-document unsafe SVG fallback.
- `internal/shell/image_viewer_test.go`: dialog/image/button accessibility,
  focus, zoom/Fit/Close/Escape/backdrop, keyboard/wheel/pinch/drag/double-click,
  source/selection/version/undo invariants and no new undo entries, SVG viewer.
- `internal/shell/imageinsert_cleanup_test.go`: WebP/SVG picker import, partial
  batch rollback (pre-existing + in-folder preserved), undo/redo asset
  preservation, Untitled Save As-first picker/drop/paste/cancel/error/no-host.
- `internal/export/pdf_webp_test.go`: local and data-URL WebP embedding and
  invalid/SVG fallback.
- `media_test.go`: picker filter and drop classification include WebP/SVG.
