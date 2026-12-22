# ADR 0035: Desktop Document Lifecycle via MyGo Documents

- Status: Accepted (2026-12-22)
- Date: 2026-12-22
- Related: ADR 0001 (Markdown source is authoritative), ADR 0003 (parser boundary),
  MyGo `v1.0.0-beta.14` `mygo.NewDocuments` / `Document` API
- Supersedes: the single-path startup, manual `recovery.Keeper` wiring and
  `finish` exit save described in the legacy `main.go`

## Context

Paper previously opened at most one file from `os.Args`, saved only on an
explicit `Ctrl/Cmd+S` or during a clean exit, and ran its own recovery keeper
beside the editor. There was no File/Edit menu, no New/Open/Save As/Rename/Move
To/Revert, no untitled Save As dialog, no close/quit save prompt, and no file
watching or conflict prompt; external changes were only detected by
`document.CanSave` at save time.

MyGo `v1.0.0-beta.14` provides a native document framework
(`mygo.NewDocuments`) with per-document windows, the platform File menu,
autosave, recovery copies, close/quit prompts, native save/replace dialogs, and
external-change/rename/delete watching. This ADR adopts it without changing
Paper's source-first model.

## Decision

1. **The editor buffer remains the single authoritative source.**
   `internal/document.Document` still owns `*editor.Buffer`; the MyGo document
   content type is an immutable `editor.Snapshot` of that buffer, not a second
   editable model. `Read` is `io.ReadAll -> editor.NewBuffer(string(data)).Snapshot()`;
   `Write` is `Snapshot.WriteTo(w)`, preserving the exact source bytes and
   per-line endings. `Equal` compares content chunk-by-chunk plus every line's
   ending (LF/CRLF/CR/mixed, final-newline and CJK safe), so undo back to the
   file's text clears the edited state without rewriting source.

2. **CLI and app identity.** `main.go` parses `paper [flags] [file.md ...]`:
   `-h/--help`, `-v/--version`, unknown flags rejected with exit code 2, `--`
   ends flags, and missing files, directories or non-`.md`/`.markdown` paths
   rejected up front. After parsing,
   `os.Args` is replaced by the positional file list before `App.Run`, so
   Paper's flags can never be scanned as documents by MyGo's launch argument
   handling. `version` (default `"dev"`, overridable with
   `-ldflags "-X main.version=..."`) is passed to `App.SetVersion`, and
   `App.SetName("Paper")` is set before `Run`.

3. **Document options.**
   - Type: one `Markdown Document` with extensions `md`, `markdown`.
   - `New`: `editor.NewBuffer("").Snapshot()`.
   - `Autosave: mygo.AutosaveInPlace`, `AutosaveDelay: 2 * time.Second`.
     Saved, writable files write in place after a 2 s pause and on focus loss.
     Untitled documents prompt on close; read-only, conflicted, deleted or
     failed-write documents fall back to recovery copies and prompts.
   - `AskOnQuit: true`: quitting asks to save documents with unsaved changes
     rather than silently keeping them for next launch. MyGo still writes
     recovery copies for crashes/forced exits and restores them next launch.
   - A window per document (`Width/Height 900x700`, `StateKey "main"`,
     `Content: ui.View(app.Mount)`). MyGo sets window title, represented file
     and edited state; the shell does not hand-roll `SetTitle`.
   - Default MyGo File/Edit menus are used. Verified in the pinned module:
     the File menu exposes New, Open, Open Recent, Save, Save As, Revert,
     Close and Quit (macOS uses the document menu layout with Duplicate,
     Rename, Move To and Revert), and Open Recent is populated from
     `App.RecentDocuments`/`AddRecentDocument`. No custom menu is installed.

4. **Shell <-> host bridge.** `internal/shell` defines a small
   `FileHost` interface (`SetSnapshot(editor.Snapshot)`, `Save() error`,
   `State() FileState`) and `FileState` mirroring the fields the shell shows.
   `main` adapts `*mygo.Document[editor.Snapshot]` to it; shell tests use
   fakes. The shell never imports the MyGo root package.
   - On every buffer source-version change (including active table cell
     writes and undo/redo), the shell pushes `Buffer().Snapshot()` through
     `FileHost.SetSnapshot`; repeated `Apply`/selection frames push nothing.
   - `App.Save` in bound mode flushes an active cell, pushes the latest
     snapshot, delegates to `FileHost.Save` (MyGo handles untitled Save As,
     read-only, conflict and cancel dialogs), maps cancellation to `Not saved`,
     errors to `Save failed: ...`, success to `Saved`, and adopts the host's
     resulting state/path. Unbound unit-test mode keeps the existing
     `document.CanSave/Save` behavior and status strings.
   - **One save shortcut path.** In bound mode the shell does not register its
     `ui.Shortcut(Cmd+S)`; MyGo's File > Save role and its `Cmd/Ctrl+S`
     accelerator are the single save path, avoiding a double save. All other
     editor shortcuts remain `ui.Shortcut` registrations. Standalone shell
     tests (no MyGo menu) still register `Cmd+S`.
   - `OnStateChange` updates the shell status bar filename/dirty mark from
     `FileState`, updates `document.Document`'s path on Save As/Rename/Move To
     (so relative images/links resolve in the new folder) and re-applies
     layout, and shows conflict/deleted/read-only notices in the status bar.
   - `OnReload` (File > Revert or external reload of an unedited file) resets
     the existing `document.Document` buffer to the snapshot's exact bytes via
     `document.ResetSnapshot`/`ResetSource` (preserving line endings), clears
     active table cell/selection and line-keyed table UI state, then
     `Apply`/`Relayout`. Undo history resets, as a fresh file read does.
     The host's reloaded snapshot is not pushed back as a new edit.

5. **Document helpers.** `internal/document` gains minimal helpers:
   `NewFromSnapshot`, `SetPath`, `ResetSnapshot`, `ResetSource` and
   `MarkSaved`. The package still imports only `ui/editor` (plus stdlib), not
   the MyGo root package, `ui` or `style`.

6. **Legacy recovery wiring removed.** The old keeper/`finish` flow is gone
   from `main.go`; MyGo Documents owns recovery and prompts. The
   `internal/recovery` package and its tests are kept intact. On startup,
   `migrateLegacyRecovery` converts matching copies from the old
   `<userData>/recovery/` sidecar store into MyGo's `Recovery/Markdown-Document-md`
   session format and renames the old folder to `recovery.legacy` as a backup,
   so drafts from an earlier build are restored once rather than orphaned.

## Consequences

- New, Open, Open Recent, Save As, Duplicate, Rename, Move To, Revert, Close
  and Quit now work through native menus/dialogs and multiple documents are
  supported by the framework. The shell still shows one document per window.
- Untitled documents can be saved via the native Save As dialog; read-only
  files, external conflicts and deleted files get MyGo prompts/status rather
  than Paper's old save-refusal-only guard.
- Autosave writes after a 2 s pause and on blur; close/quit still prompts on
  `AskOnQuit` when a document cannot autosave or is untitled.
- Reloading clears undo history; this is accepted for Revert/external reload.
- File > Save (menu/accelerator) is handled by MyGo's document role directly;
  the shell's `App.Save` status text applies to saves initiated through the
  shell path (and tests). Document state, dirty mark and conflict notices
  update either way via `OnStateChange`. If a conflict prompt's Revert choice
  runs inside MyGo `Save`, MyGo returns success after reload; `OnReload`
  restores the file content, and the shell's transient status may briefly say
  `Saved` for that edge case.
- `internal/recovery` remains as dead production code with its own tests;
  removal or reuse is a follow-up clean-up.
- Documentation follow-up: `docs/USER_MANUAL.md` sections 15/16/17 still
  describe the old single-path startup, keeper recovery, no dialogs and no
  menu; they need updating separately. `docs/PROJECT_STATE.md` and
  `docs/HANDOFF.md` likewise need the lifecycle change recorded.

## Tests

- `internal/document/document_test.go`: `TestNewFromSnapshot`,
  `TestResetSnapshot`, `TestSetPath`.
- `main_test.go`: `TestSnapshotRoundTrip` (LF/CRLF/CR/mixed/no final
  newline/empty/CJK), `TestSnapshotsEqual` (content and ending differences),
  `TestParseArgs`, `TestFileStateOf`, `TestCheckFiles`.
- `internal/shell/lifecycle_test.go`: `TestBoundStatusFollowsFileState`,
  `TestBoundStatePathUpdate`, `TestBoundReloadResetsBufferExactly`,
  `TestBoundEditPushesSnapshotPerVersion`, `TestBoundSaveDelegation`.
- `internal/shell/lifecycle_internal_test.go`:
  `TestBoundCellWriteAndUndoPushSnapshots`.

## Known limits

- MyGo's native document framework is the owner of file watching, autosave
  timing and dialog wording; Paper can only surface its state.
- Physical Linux/macOS/Windows manual verification of dialogs, menus, autosave
  and recovery prompts was not run in this change (headless tests/fakes only).
- Existing `USER_MANUAL.md` behavior/shortcut/limits sections are stale until
  the follow-up documentation update.
