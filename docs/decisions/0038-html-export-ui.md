# ADR 0038: HTML Export in the File Menu

- Status: Accepted (2026-12-22)
- Date: 2026-12-22
- Related: ADR 0001 (Markdown source is authoritative), ADR 0035 (desktop
  document lifecycle), ADR 0036 (workspace/file tree and View menu), ADR 0037
  (image insertion and drop), `internal/export`, MyGo `v1.0.0-beta.14`
  `mygo.Dialog.Save` / `SaveDialogOptions` / `FileFilter`

## Context

`internal/export` can turn Markdown source into a standalone HTML document,
but the desktop editor had no way to invoke it. Adding export must keep the
Markdown buffer as the single source of truth, keep MyGo's `RoleFileMenu`
document roles intact, and avoid writing a partially written or truncated
file when the destination already exists.

## Decision

1. **Menu path and label.** The File menu gets `Export to HTML…`
   (ID `file.export-html`), menu-only with no keyboard accelerator.
   `CmdOrCtrl+Shift+E` stays assigned to Toggle File Tree and the existing
   document/View roles keep their shortcuts. `RoleFileMenu` still expands
   through MyGo to the platform's document roles (New, Open, Open Recent,
   Save, Save As/Rename/Move To, Revert, Close, Quit); the Export item is
   inserted after Revert with a separator, preserving every role and its
   relative order.

2. **Authoritative source and title.** `shell.App.ExportSource` returns
   `ExportData{Source, Title, Path}`. It flushes an active table cell first,
   exactly as Save does, then reads the source directly from the buffer
   (exact line endings, no project) and never marks the document saved or
   edits it beyond the normal cell flush. It works in Source Code Mode,
   with an active cell, and for untitled documents. The display title is
   the bound file name minus its extension, else the document path's base
   name minus extension, else `Untitled`.

3. **Default filename and dialog.** The native `mygo.Dialog.Save` dialog is
   parented to the owning/focused window, titled `Export to HTML`, and
   filtered with `HTML` (`html`, `htm`). Its `DefaultPath` is the Markdown
   file's path beside the original with the extension replaced by `.html`,
   or `Untitled.html` in the user's documents folder for an untitled
   document. (MyGo treats a non-directory `DefaultPath` as a full path on
   macOS, Windows and GTK.)

4. **Target extension and atomic write.** `export.TargetPath` appends
   `.html` when the chosen destination has no extension and otherwise keeps
   the user's chosen path. `export.WriteFile` renders the HTML in memory and
   writes a temporary file in the destination directory, syncs it, applies
   the existing file's mode (`0644` for a new file), and renames it over the
   target. A failed write or rename removes the temporary file and leaves an
   existing target untouched. It does not create missing parent directories.
   Output is UTF-8; CRLF/CR source is folded by the existing export
   normalizer.

5. **Status and errors.** A canceled dialog (empty path, nil error) is a
   no-op: no file is written and the status bar is unchanged. A dialog or
   write error sets `Export failed: <error>`. Success sets
   `Exported to <basename of written file>`. The action runs on the UI
   thread through the window registry and `Window.Update`; with no window or
   document it is a safe no-op.

6. **No PDF or print at this stage (PDF superseded by ADR 0039).** This change
   adds only standalone HTML export. PDF export, native printing and
   batch/folder export were not included here; PDF export was later added by
   ADR 0039 and native printing/batch export remain out of scope.

## Consequences

- Export never mutates Markdown source, saved state, or undo history except
  for the normal active-cell flush.
- The File menu keeps all MyGo document roles and platform behavior; only
  the Export entry is Paper-owned.
- `internal/export` remains UI-independent; the file writer is testable
  with ordinary temp directories.

## Limits and known risks

- Native save dialog behavior and the menu bar click path are covered by
  headless fakes/unit tests; physical verification on each desktop platform
  remains for follow-up.
- Export is synchronous on the UI thread after the dialog closes; very
  large documents briefly block the window while rendering/writing.
- Images and links are not embedded or rewritten; relative references in
  the exported HTML still resolve beside the export location, not
  necessarily beside the Markdown source.
- Only the current focused/owning window's document is exported; there is
  no export-all or batch flow.

## Tests

- `internal/shell/export_internal_test.go`: title resolution, untitled and
  bound export data, exact source/no-mutation, undo preservation, Source
  Code Mode, active cell flush (unchanged and edited cell).
- `internal/export/file_test.go`: `TargetPath` extension handling, UTF-8/
  CJK/CRLF success, atomic overwrite with mode preservation, no-op errors,
  missing/unwritable directory and failed-rename cleanup.
- `export_menu_test.go`: default path, dialog options, cancel/error/success
  flow with injected dialog/writer/status, no-source no-op.
- `menu_test.go`: Export item in the template, no accelerator, Click
  dispatch, and RoleFileMenu role/order preservation.
