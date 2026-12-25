# ADR 0037: Image Insertion, Clipboard Paste and File Drop

- Status: Accepted (2026-12-22)
- Date: 2026-12-22
- Related: ADR 0001 (Markdown source is authoritative), ADR 0035 (desktop
  document lifecycle), `internal/assets` import helpers, MyGo `v1.0.0-beta.14`
  `Dialog.Open`, `ui.Context.Clipboard` / `transfer`, `Window.OnFileDrop`,
  `Documents.Open`
- Amended by: ADR 0044 (WebP/SVG picker+drop formats, partial-batch rollback,
  Untitled Save As-first prompt)

## Context

The editor already rendered local Markdown images and `internal/assets` could
validate and import image files beside a document, but the editor had no way
to choose an image from disk, paste an image from the clipboard, or accept an
image dropped on a window. The Insert Image shortcut still inserted the
inline placeholder `![]()`. Desktop integration must not introduce a second
document model or rewrite source during rendering.

## Decision

1. **Source-first insertion.** Every image operation produces ordinary
   Markdown image syntax with `assets.MarkdownImage` (alt text escaped,
   destinations with spaces/parentheses wrapped in angle brackets) and inserts
   it at the current selection in one source-buffer transaction. In the main
   editor the selection is replaced and the caret lands after the inserted
   Markdown. One undo restores the exact source. Alt text is the image file
   stem; the destination is the path returned by `internal/assets`.
   When a table cell is active, insertion goes through the same inline-edit
   routing as other inline commands, so the Markdown is placed in the cell
   buffer and committed to the cell source range (pipes escaped and line
   breaks encoded by the existing cell sanitizer).

2. **Assets folder strategy.** The document path is resolved at insertion
   time, so Save As, Rename and Move To retarget later insertions. If the
   chosen/dropped image already lies inside the current document's folder,
   `assets.ImportFile` references it in place with a forward-slash relative path.
   Otherwise the image is validated and copied to `<docDir>/assets/` with
   unique naming (`name-N.ext` on collisions). Untitled documents
   (`Path == ""`) never invent a location: the status bar says
   `Save the document before inserting images` and the source is untouched.

3. **Native image picker.** `shell.App` accepts a small `MediaHost`
   (`PickImage() (string, error)`) through `BindMedia`. Without a media host,
   `InsertImage` keeps the existing inline placeholder behavior so standalone
   tests and unbound editing are unchanged. `main` binds a host backed by
   `mygo.Dialog.Open` with the document window as `Parent`, a single-image
   filter (`png`, `jpg`, `jpeg`, `gif`) and `Multiple: false`. Cancel is a
   silent no-op that leaves the previous status alone. Unsupported,
   oversized, unreadable or otherwise failing files show
   `Insert image failed: <error>` and leave the source unchanged.

4. **Clipboard image paste.** Paste is intercepted in the shell's input hook
   for the editor's `InputCommand` `paste` / `pasteAndMatchStyle` and
   for the `Cmd/Ctrl+V` key-down before the editor's default paste. The shell
   reads `ui.Context.Clipboard().Data(transfer.PNG, transfer.Text)` and prefers
   `transfer.PNG` when the clipboard offers it, even if text is also present
   (browser image copies commonly include text). The PNG bytes are imported
   with `assets.ImportBytes(docPath, "pasted image.png", ...)` and inserted
   as Markdown with alt text `pasted image`; the status reads
   `Image pasted` as one undo step. Untitled documents report
   `Save the document before pasting images` without editing. If no PNG is
   offered, or reading the PNG representation fails, the event falls through
   to the normal text paste unchanged. A live table grid selection or active
   table cell owns paste: table TSV paste and cell paste are unchanged and
   never trigger image paste. Invalid PNG bytes report
   `Insert image failed: <error>` and leave the source unchanged.

5. **Drag and drop.** Each document window registers `Window.OnFileDrop`.
   Dropped paths are classified through an injectable `stat`:
   - `.md`/`.markdown` files open or focus through the shared MyGo
     `Documents` instance captured in `main` (`documents.Open(path)`).
   - `.png`/`.jpg`/`.jpeg`/`.gif` files are inserted into the dropping
     window's own shell `App` through `App.InsertImageFiles` using
     `assets.ImportFile`. Multiple images are imported first and inserted
     in one transaction (newline-separated Markdown images), so one undo
     removes the whole drop; any failure leaves the source unchanged and
     reports `Insert image failed: <error>`.
   - Missing paths, directories and unsupported files report
     `File not found: ...`, `Folders are not supported: ...` or
     `Unsupported file type: ...` in the dropping window's status bar and do
     not edit.
   Mixed drops handle both documents and images. Classification is a pure
   helper and dispatch runs callback-based so it is testable without a window.
   The drop listener itself runs with the window; dispatch is posted through
   `win.Update` so shell state changes execute on the main thread with that
   window's UI context, and only the dropping window's `App` is touched.

## Consequences

- Choosing, pasting and dropping local PNG/JPEG/GIF images inserts standard
  Markdown that renders through the existing image pipeline; the source
  buffer remains authoritative and undo/redo stays one step per insertion.
- File drops can open Markdown documents in the existing multi-document
  framework and route images to the window they were dropped on.
- Imported assets copied to `assets/` remain on disk if the source edit is
  later undone or a multi-image import aborts after copying an earlier file;
  an orphan-asset cleanup policy would be a separate change.

## Limits

- No remote image download or HTML/URL image extraction from the clipboard.
- No SVG or WebP support; clipboard paste reads the PNG representation only
  (no JPEG/GIF clipboard fallback beyond the OS offering PNG).
- No drag-position insertion: dropped images insert at the current selection,
  not at the drop coordinates.
- No image resize, crop, caption or alt-text editing UI, and no asset
  management/cleanup UI.
- Native dialogs, real OS clipboard image formats and desktop file-drop
  gestures are verified by headless fakes/UI Tester tests; physical manual
  verification on each desktop platform remains for follow-up.

## Tests

- `internal/shell/imageinsert_test.go`: picker in-folder relative reference,
  outside copy with collision naming, CJK alt/selection, cancel, untitled,
  unsupported/invalid/oversized/missing/dialog failures, path resolution
  after Save As, active table cell insertion, multi-image drop with one
  undo, drop failure/untitled, clipboard PNG asset/undo, platform paste
  commands, text fallback, PNG-over-text precedence, untitled paste, read
  failure fallback, corrupt PNG, and table-selection/cell paste isolation.
- `media_test.go`: dialog filter options, drop path classification and
  dispatch outcomes (mixed documents/images/rejections, image failure and
  success status handling).
- Full `go test ./...` and focused `-race` runs cover the shell and main
  packages.
