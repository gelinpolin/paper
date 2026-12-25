# ADR 0035: Desktop Document Lifecycle via MyGo Documents

- Status: Superseded for windowing by ADR 0042 (single-window document tabs, 2026-12-23); originally Accepted 2026-12-22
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
   - `Autosave: mygo.AutosaveOff`, `AskOnQuit: true`. No background autosave:
     edited documents are written to disk only by explicit Save (Ctrl/Cmd+S or
     File > Save) or after the close/quit prompt (Save / Don't Save / Cancel).
     Untitled documents prompt Save As when saved; read-only, conflicted,
     deleted or failed-write documents also prompt. MyGo still writes recovery
     copies of unsaved edits (including untitled ones) for crashes/forced exits
     and restores them next launch. **2026-12-22 correction:** an earlier
     revision used `AutosaveInPlace` with a 2 s delay, which made close/quit
     write silently before asking; replaced so an edited document always asks
     before saving on close or quit.
   - A window per document (`Width/Height 900x700`, `StateKey "main"`,
     `Content: ui.View(app.Mount)`). MyGo sets window title, represented file
     and edited state; the shell does not hand-roll `SetTitle`.
   - App menus are installed by ADR 0036 (`appMenuTemplate`), retaining the
     expanded File document roles (New/Open/Open Recent/Save As/Revert/Close/
     Quit, macOS Duplicate/Rename/Move To/Revert) and adding View items and
     ADR 0038 Export. The RoleSave item is replaced by a custom synchronous
     Save item calling the shell's `App.Save`.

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
     `ui.Shortcut(Cmd+S)`; the File menu's custom Save item (accelerator
     `CmdOrCtrl+S`) calls `App.Save`, which flushes the active cell, pushes the
     snapshot, and calls MyGo `Document.Save`. Replacing RoleSave avoids a
     double save through MyGo's role. All other editor shortcuts remain
     `ui.Shortcut` registrations. Standalone shell tests (no MyGo menu) still
     register `Cmd+S`.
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
- No background autosave (`AutosaveOff`): edits stay in memory plus MyGo
  recovery copies until explicit Save or the close/quit prompt; only unedited
  documents close without a prompt.
- Reloading clears undo history; this is accepted for Revert/external reload.
- File > Save (menu/accelerator) calls the shell's synchronous `App.Save`
  (flush cell, push snapshot, then `Document.Save`) and updates the status
  text. File > Save As/Revert and other roles still run through MyGo directly;
  document state, dirty mark and conflict notices update via `OnStateChange`
  and may not write the shell's transient `Saved` text. If a conflict
  prompt's Revert choice runs inside MyGo `Save`, MyGo returns success after
  reload; `OnReload` restores the file content, and the shell's transient
  status may briefly say `Saved` for that edge case.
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
  `TestParseArgs`, `TestFileStateOf`, `TestCheckFiles`,
  `TestDocumentOptionsPromptBeforeSaving` (`AutosaveOff` + `AskOnQuit`).
- `internal/shell/lifecycle_test.go`: `TestBoundStatusFollowsFileState`,
  `TestBoundStatePathUpdate`, `TestBoundReloadResetsBufferExactly`,
  `TestBoundEditPushesSnapshotPerVersion`, `TestBoundSaveDelegation`.
- `internal/shell/lifecycle_internal_test.go`:
  `TestBoundCellWriteAndUndoPushSnapshots`.

## Known limits

- MyGo's native document framework is the owner of file watching, save-prompt
  timing and dialog wording; Paper can only surface its state.
- Physical Linux/macOS/Windows manual verification of dialogs, menus,
  close/quit prompts and recovery was not run in this change (headless
  tests/fakes only). The `AutosaveOff` configuration is pinned by
  `TestDocumentOptionsPromptBeforeSaving`; real-window behavior follows
  MyGo's `documentsBeforeQuit` / `windowClosing` paths, which prompt for
  every edited document when autosave is off.
- MyGo recovery copies are still written after ~1 s of no edits, independent
  of autosave; they are not a disk save of the `.md` file.
