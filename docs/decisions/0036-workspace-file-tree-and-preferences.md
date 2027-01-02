# ADR 0036: Workspace File Tree, Persistent Preferences, View Menu and Zoom

- Status: Accepted (2026-12-22)
- Date: 2026-12-22
- Related: ADR 0001 (Markdown source is authoritative), ADR 0035 (desktop
  document lifecycle via MyGo Documents), MyGo `v1.0.0-beta.14` `ui.Tree`,
  `ui.DialogBase`, `ui.TextInput`, `ui.Context.SetZoom`, `mygo.App.SetMenu`,
  `mygo.Dialog`, `mygo.Documents.Open`
- Supersedes: the default-only menu and session-only sidebar visibility from
  ADR 0035
- Amended by: ADR 0053 (lazy asynchronous workspace tree; §2's eager
  `workspace.Tree(root, 32)` loading is replaced, file operations stay the same)

## Context

Paper had a working Outline sidebar and MyGo's document lifecycle, but no way
to browse a workspace, create/rename/delete files or folders, or persist view
preferences between launches. The default MyGo menu exposed the document File
and Edit roles but no View menu; zoom was unavailable to native UI windows.
The sidebar visibility was session-only and reset on every launch.

## Decision

1. **One sidebar slot, two mutually exclusive panes.**
   The file tree and the outline share the same 220 DIP sidebar surface.
   `ToggleFileTree` and `ToggleOutline` each set one on and the other off;
   the status bar has `Files` and `Outline` switches built with the same
   `KeepFocus`, `RoleButton`, `Label` and `Checked` pattern. The outline's
   existing behavior, accessible tree/levels, chosen-row scroll and tests are
   unchanged. Preference application resolves the degenerate "both visible"
   state to the file tree.

2. **File tree state lives in `internal/shell/filetree.go`.**
   It uses `internal/workspace` for listing (`workspace.Tree`, depth capped at
   32) and all file operations (`CreateMarkdownFile`, `CreateFolder`,
   `Rename`, `Remove`). The rendered tree is MyGo's `ui.Tree` (verified in
   beta.14): it supplies indentation, disclosure arrows, keyboard Left/Right
   expansion, accessible `RoleTree`/`RoleTreeItem` roles with levels, and
   is virtualized. Its rows are keyed by normalized absolute path; directories
   come from `workspace` and files are already filtered to `.md`/`.markdown`
   with hidden entries skipped by `workspace.ListDir`.

   A single pointer release toggles a folder or opens a file; the tree arrow
   and keyboard keys still expand/collapse. Files open only through the host
   callback (MyGo `Documents.Open`, which opens or focuses the document
   window). The file tree never touches a document buffer, selection or undo
   history. The current bound document path comes from `hostState`, is
   normalized with `filepath.Abs/Clean`, highlights its row, expands its
   ancestor folders, and is selected on bind/state-change. Selecting another
   row for Rename/Delete does not clear the bound-file highlight.

3. **Workspace host boundary.**
   `internal/shell.WorkspaceHost` is the only desktop integration the tree
   needs: `ChooseFolder() (string, error)`, `ConfirmDelete(path, name) bool`,
   and `OpenFile(path)`. `main` implements it with MyGo native dialogs and
   `Documents.Open`, so the shell does not import the MyGo root package and
   shell tests use fakes. Delete always confirms through a native message
   dialog with a Cancel button and a destructive Delete button; cancellation
   leaves the entry in place. Paths are guarded by `filepath.Rel` containment
   checks, and the workspace root itself cannot be renamed or deleted even if
   a caller bypasses the UI selection.

4. **In-window name prompt.**
   New File, New Folder and Rename use an in-window modal built from verified
   `ui.DialogBase` and `ui.TextInput(*Signal[string])`. Enter submits,
   Escape cancels, and buttons provide the same actions. Names are validated
   with `workspace.ValidateName`; errors stay inline in the dialog and are
   also reported in the status bar. New File creates an empty `.md` when no
   extension is given and then opens it via the host; Rename and Delete refresh
   the tree and report their result or failure in the status bar.

5. **Missing/removed workspace and welcome state.**
   No workspace shows "Open a folder to browse files" with an Open Folder
   button. A configured but missing/unreadable folder shows a friendly empty
   error state ("Folder not found" or the read error) with the same control
   instead of crashing. Refresh re-reads the workspace and reports errors.

6. **Persistent preferences.**
   `internal/settings` keeps its backward-compatible JSON and adds
   `Zoom float32` (default 1, normalized/clamped to 0.5..3; missing/zero in old
   files becomes 1). `Save` remains atomic through a 0600 temp file + rename
   and is serialized with a package mutex against concurrent writes.
   `main` loads `settings.json` from `mygo.App.Path(mygo.PathUserData)`
   before `mygo.NewDocuments` starts; a corrupt/unreadable file is logged and
   defaults start. A small `preferencesStore` in `main` guards values with a
   mutex, saves atomically, and preserves `FontSize` when shell-owned fields
   change.

   Every new document window initializes its shell App from the current
   settings before mounting. Each App reports user changes through
   `OnPreferencesChanged`; main persists them and broadcasts the shared
   values to other open windows with `Window.Update`. `SetPreferences`
   applies state without re-reporting, avoiding loops. The shell never reads
   or writes the settings file and has no MyGo root dependency.

7. **Application menu and View entries.**
   `main` installs an application menu after `NewDocuments` (required so
   MyGo expands `RoleFileMenu` with document roles) and before `App.Run`.
   The template keeps `RoleAppMenu` (macOS; hidden elsewhere by MyGo),
   `RoleFileMenu` (New, Open, Open Recent, Save, Save As/Rename/Move To,
   Revert, Close, Quit as appropriate for the platform), `RoleEditMenu`,
   a custom View menu and `RoleWindowMenu`. The View menu adds:
   - Toggle File Tree — `CmdOrCtrl+Shift+E`
   - Toggle Outline — `CmdOrCtrl+Shift+L` (same as the existing shortcut)
   - Zoom In — `CmdOrCtrl+Shift+=`
   - Zoom Out — `CmdOrCtrl+Shift+-`
   - Actual Size — `CmdOrCtrl+Shift+0`
   - Toggle Full Screen — `RoleToggleFullScreen` (platform accelerator/role)

   The zoom and file-tree chords are also registered as `ui.Shortcut` and
   handled in `handleShortcutKey` so standalone/unbound shells work. They are
   Shift-modified and do not collide with `Cmd/Ctrl+0` (paragraph),
   `Cmd/Ctrl+=` / `Cmd/Ctrl+-` (heading level) or `Cmd/Ctrl+Shift+1`
   (outline). Existing shortcuts remain unchanged.

8. **Zoom and full screen.**
   Zoom uses native `ui.Context.SetZoom` / `Zoom` (sharp layout scaling, not
   bitmap scaling) with stops 0.5, 0.67, 0.75, 0.8, 0.9, 1, 1.1, 1.25, 1.5,
   1.75, 2, 2.5, 3. `ZoomIn`/`ZoomOut` step between stops, `ResetZoom` sets
   1, and changes are clamped to 0.5..3 and persisted. Full screen uses
   MyGo's verified `RoleToggleFullScreen` role (native `SetFullScreen`).

9. **Window-to-app mapping and threading.**
   `main` keeps a mutex-guarded `*mygo.Window -> *shell.App` map populated at
   window creation and cleaned on `Window.OnClosed`. Menu clicks resolve their
   window (falling back to `mygo.FocusedWindow()`) and run shell mutations on
   the UI thread through `Window.Update`.

## Limits and known risks

- The tree is a recursive snapshot (depth 32), not a live watcher: external
  folder edits require Refresh. It does not load deeper lazily yet.
- Delete uses `os.RemoveAll`, not the OS trash. The confirmation dialog is the
  only guard; there is no undo for filesystem operations.
- Rename/Delete of the bound document does not directly call MyGo's Rename or
  Move To role; the existing MyGo file watcher updates the document state
  path/conflict/deleted markers after the filesystem change.
- File tree operations are navigation only; they never modify editor source.
- The zoom accelerators use Shift plus symbol keys. Symbol/shift layouts
  (including the exact macOS key equivalent for Shift+=) deserve manual
  verification on real windows alongside native menu accelerators.
- Drag-and-drop onto the file tree or editor, multi-select operations, and
  workspace-local file watching are out of scope for this change.

## Verification

- Headless tests cover workspace filtering/empty/missing states, nested
  collapse/expand with accessible levels, click-to-open via fake host,
  normalized current-file highlight and ancestor expansion, prompt validation
  /Create/Enter/Escape, rename/delete confirmation/refresh, root and path
  containment guards, preference apply/callback behavior, zoom shortcuts and
  clamping, settings old-file loading/normalization/concurrent save, main
  preference store persistence, shell Application preference application
  without real MyGo windows, menu template roles/accelerators and MyGo role
  expansion, plus focused race tests for `main` and `internal/shell`.

## Amendment (2026-12-23, ADR 0041): tabbed sidebar, Sidebar switch and Workspace menu

- The two mutually exclusive sidebar panes and status switches are superseded by one 220 DIP
  sidebar with MyGo `ui.Tabs`/`ui.TabPanels` (`Outline` and `Files` tabs) and a single status
  `Sidebar` switch. The Files operation rows/buttons (Open Folder, New File, New Folder,
  Rename, Delete, Refresh) were removed from the sidebar and now live in the top-level
  `Workspace` menu; View exposes `Toggle Sidebar`, `Toggle Outline` and `Toggle Files`.
  The workspace host, prompts, native delete confirmation, path containment guards, status
  messages, tree filtering/highlight and file-operation semantics are unchanged, and menu
  actions reveal the Files tab where applicable.
- Persistent preferences now store `sidebarVisible` and `sidebarTab` (`outline`/`files`) in
  `settings.json`; legacy `outlineVisible`/`fileTreeVisible` flags are read and migrated
  (files priority when both true, hidden outline otherwise) and cleared on save. See ADR 0041
  for the full decision, verification and consequences.


## Amendment (2026-12-25, ADR 0049): watcher, context menus, guarded moves and native trash

- The limits above are superseded by ADR 0049: the workbench now runs a
  debounced recursive \`mygo.WatchFiles\` watch while mounted with a configured
  workspace (ignoring hidden/.git/node_modules/non-Markdown changes, preserving
  expansion/selection/current highlight and keeping manual Refresh as fallback);
  rows/panels have context menus (right-click and menu key) with disabled states;
  files/folders move within the tree via guarded drag/drop and a workspace-
  relative Move to… prompt (\`workspace.MoveInto\`, UniquePath collisions, no
  symlink/root/outside/self-descendant traversal; open-tab Conflict/Deleted
  flags and saved stamp baselines survive moves/renames, and failed recovery
  sidecar migration keeps the old sidecar); and Delete confirms then moves
  the entry to the OS Trash/Recycle Bin through MyGo \`Shell.TrashItem\` instead of
  \`os.RemoveAll\`, with no permanent-delete fallback. The Workspace host interface
  adds optional trash/reveal/copy-path capabilities; existing containment,
  prompts, settings persistence and source-first invariants are unchanged.
