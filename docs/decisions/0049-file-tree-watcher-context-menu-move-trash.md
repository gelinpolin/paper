# ADR 0049: File Tree Watcher, Row Context Menus, Guarded Moves and Native Trash

- Status: Accepted (2026-12-25)
- Date: 2026-12-25
- Related: ADR 0001 (Markdown source is authoritative), ADR 0036 (workspace file
  tree), ADR 0041 (tabbed sidebar and Workspace menu), ADR 0042 (Files panel and
  workspace isolation), ADR 0044 (session tabs and Quick Open), MyGo
  `v1.0.0-beta.14`: `mygo.WatchFiles`/`FileWatchOptions`, `ui.Element.ContextMenu`,
  `ui.Tree`/`TreeRow`/`MenuKeepsSelection` and list row context-menu key routing,
  `ui.Element.Drag`/`OnDrop`/`OnDragOver`/`OnDragging`, `mygo.Shell.TrashItem`,
  `mygo.Shell.RevealItem`, `mygo.Clipboard.WriteText`
- Amended by: ADR 0053 (lazy asynchronous file tree; tree refreshes now
  read the root and expanded folders instead of the whole depth-32 tree)
- Supersedes/amends: ADR 0036 limits (manual-refresh tree, permanent
  `os.RemoveAll` delete, no tree drag/drop) and ADR 0041/0042 Workspace menu
  action list (adds Move to…); all source-first, path-containment, prompt and
  workspace-isolation rules remain unchanged.

## Context

The workspace file tree was a manual-refresh snapshot: external file changes
needed Workspace > Refresh, Delete used permanent `os.RemoveAll` after a
confirmation, rows had no context menu and files/folders could not be moved
within the tree. MyGo beta.14 already supplies the primitives needed for a
cohesive upgrade: a cross-platform recursive `WatchFiles` watcher (with
debounce, ignore filter, polling fallback), native menus attached to arbitrary
elements (right-click and the context-menu key/Shift+F10 on the chosen row),
in-app typed drag/drop between elements, system trash/recycle-bin moves, file
manager reveal, and clipboard text.

## Decision

### 1. Debounced workspace watcher owned by the workbench

- The watcher lives in `workbench.go`, not `internal/shell`, because the shell
  package does not import the MyGo root package and because one workbench owns
  the shared workspace across all document tabs. Each watched change refreshes
  every tab's tree through the new `shell.App.RefreshWorkspaceTree`.
- The watch starts after the workbench view mounts when a workspace is
  configured and stops when the workspace changes, is cleared, the window
  closes (`closeAll`), or the view is disposed (`ui.OnCleanup`). Restart/stop
  waits for the previous goroutine to finish (`done` channel), cancels its
  context, and `FileWatcher.Close` runs on exit. Stale queued updates are
  ignored by checking the watcher pointer, closing/mounted state and current
  workspace root.
- `workspaceWatchOptions` uses `Recursive: true`, `Debounce: 150ms`,
  `MaxDelay: 500ms`, `PollInterval: 2s` (MyGo falls back to polling where the
  OS has no watch), and MyGo's default entry limit. `workspaceWatchIgnore`
  mirrors existing tree filters: hidden names (including `.git`) at any depth
  and non-Markdown files are skipped; directories stay watched so new folders
  and Markdown files appear. A `node_modules` directory row itself stays
  tracked (case-insensitive, matching `workspace.tree`) so creating/removing
  the row the tree renders refreshes it, while everything below
  `node_modules` is skipped and never watched/descended. A watch that fails
  (for example `ErrWatchLimit`) logs and leaves manual Refresh working; a
  runtime `Next` error with an uncancelled context is logged too.
- A finished watch (closed `done` channel: root removed, runtime error) is
  treated as stopped rather than running by `syncWorkspaceWatch`. Manual
  Refresh (via `workspaceEdited`/`syncWorkspaceTrees`), a same-root
  preferences update, a new tab or remount therefore restarts a fresh watch on
  the same root after it was recreated; stopping always cancels and waits for
  the old goroutine.
- `RefreshWorkspaceTree` re-reads `workspace.Tree` without changing sidebar
  visibility/tab, status text, preferences, selection or document buffers. It
  keeps expansion state, preserves the chosen row while it still exists
  (clearing a vanished choice), expands the bound document's ancestors and
  keeps the current-document highlight derived from host state. The watcher
  never edits or reloads document buffers; file-backed tab watchers keep their
  existing conflict/reload/deleted rules unchanged. Quick Open's workspace
  cache is invalidated.
- Tests inject a watch factory (the real `mygo.WatchFiles` on a temp dir) and a
  post queue to marshal UI updates onto the test goroutine. Production uses
  `mygo.WatchFiles` with `Window.Update`. Headless tests without injection stay
  inert when no window is available, like the existing file-tab watcher.

### 2. Row and panel context menus

- Every tree row attaches `ui.Element.ContextMenu` to the row element; the
  Files panel and the tree attach a background menu. MyGo's list row-menu
  routing opens the chosen row's menu with the context-menu key or Shift+F10,
  and right-click selects no unrelated row for single selection.
- Actions capture the clicked row (background menu acts on the current
  selection) in the menu's actual order: Open (files), New File…/New Folder…
  (folder or root rows, and workspace root for the background menu), Rename…,
  Delete…, Move to…, Copy Path, Reveal in File Manager, Refresh, and Open
  Folder… on root/panel menus. Delete… is marked with `MenuItem.Danger()` in
  the header ellipsis popover and the row/panel context menus; MyGo's Danger
  color applies only to menus drawn in the window, not native system menus.
- Unavailable actions are disabled with explanatory tooltips: no workspace,
  no selection, root row (rename/delete/move), host without trash (Delete),
  host without clipboard/path-copy (Copy Path), host without reveal (Reveal in
  File Manager). Actions never edit document source/selection/undo and keep
  the existing root/outside-workspace containment guards.

### 3. Guarded in-tree moves (drag/drop and keyboard)

- `internal/workspace.MoveInto(root, path, targetDir)` performs one guarded
  rename. It refuses empty paths, paths containing "..", the root itself,
  source/target outside root (after `EvalSymlinks` of the root, existing
  folders and source parent), symlinked source entries or target folders,
  folders moved into themselves/descendants, and non-Markdown files (the tree
  lists only Markdown files and folders). Moving into the current folder is a
  no-op returning the source path.
- Destination collisions never overwrite: `UniquePath` adds " 2", " 3", … before
  the extension (like existing UniquePath rules) and the chosen path is
  rechecked before the rename. As with `Rename`, the check and rename are not
  atomic on filesystems without a no-replace primitive.
- Rows are `ui.Element.Drag` sources of a private `treeDrag` value; folder and
  root rows are `OnDrop` targets with hover highlight (`OnDragOver`) cleared on
  leave/drag end. Dropping onto a plain file row or outside does nothing. The
  pointer drag path shares `moveEntry` with the keyboard alternative:
  Workspace > Move to…, the header ellipsis menu, and row/background context
  menus open an in-window "Move to Folder" prompt with a workspace-relative
  Folder field (defaulting to the current parent, `.` for root); invalid paths
  keep the prompt open with an inline/status error. External OS file drops
  still use the existing window `OnFileDrop` behavior (Markdown tabs, image
  import, rejection messages).
- A successful move updates the chosen row (including descendants), expands
  ancestors, reloads the tree, reports `Moved to <workspace-relative path>`,
  invokes the existing `onWorkspaceRename` callback (workbench
  `renameTabPaths`) so open tabs, recovery sidecars, keepers, file watchers,
  session and reopen stack follow the moved file/folder, and calls
  `workspaceEdited` so sibling tabs reload. No document buffer is rewritten.
- The retarget keeps an open tab's Conflict/Deleted flags and pre-move saved
  stamp baseline: moving a file or its folder never clears an unresolved
  external change or deletion, so Save still prompts "File changed on disk"
  (Cancel writes nothing; Overwrite writes only after confirmation) and a
  missing file stays marked Deleted. Recovery sidecar migration updates the
  new key before removing the old key; if `Store.Save` fails, the old sidecar
  is kept (and the failure logged) as the only copy of the draft.

### 4. Delete moves to native trash

- `WorkspaceHost` gains optional capabilities `WorkspaceTrasher`
  (`TrashItem(path) error`), `WorkspaceRevealer` (`RevealItem(path) error`) and
  `WorkspacePathCopier` (`CopyPath(path) error`). The desktop host implements
  them with `mygo.Shell.TrashItem`, `mygo.Shell.RevealItem` and
  `mygo.Clipboard.WriteText`.
- Delete keeps confirmation through `ConfirmDelete`, now titled "Move <name> to
  Trash?" with Cancel / "Move to Trash"; after confirmation `deleteEntry`
  validates workspace containment, refuses workspace roots (existing guard),
  rejects symlink entries via `Lstat`, and calls the host trash capability. If
  the host lacks trash support or trashing fails, the entry stays in place and
  the failure is reported; there is no permanent-delete fallback. The tree
  clears selection inside the removed path, reloads and reports
  `Moved to Trash: <name>`.
- Restoration is through the system Trash/Recycle Bin (MyGo
  `TrashItemResult` exists upstream for a future in-app trash UI). This change
  intentionally adds no app-level trash store, metadata file or Trash panel.

## Limits and known risks

- The watcher refreshes every tab's tree per debounced batch; since ADR 0053
  that refresh loads lazily (root and expanded folders, not the whole depth-32
  tree). The watcher itself still recursively scans the root in the background;
  very large trees may hit MyGo's entry limit (`ErrWatchLimit`) or OS watch
  limits, in which case the failure is logged and manual Refresh remains
  available. Root deletion logs the runtime watch end and closes the watch
  goroutine; a recreated root needs a same-root resync (manual Refresh,
  workspace preferences update, new tab or remount) to restart the watch,
  which `syncWorkspaceWatch` now does because a closed `done` channel counts
  as stopped. Symlink creation/removal at the root may not be reported
  independently, matching the tree's symlink filtering. `node_modules` rows
  are watched only as directory entries (their children are ignored), so
  churn inside `node_modules` stays off the refresh path.
- Context menus are verified headlessly through the native menu fake; actual
  platform menu placement, tooltips on native menus and screen-reader
  announcement of the menu items still need real-window checks.
- In-tree drag is pointer-only in MyGo's drag gesture (4 DIP threshold, copy of
  the row follows the pointer, no custom drop animation beyond the folder-row
  hover highlight); Move to… is the keyboard alternative. Dragging rows to
  non-folder targets or outside the tree cancels without moving.
- No in-app trash/undo for filesystem operations; restoration uses the OS
  trash. Trashing fails safely when the OS cannot trash an item (network
  drives, recycle-bin limits). Moving/copying across filesystems is not
  implemented beyond `os.Rename`'s error behavior.
- Single-row operations only: no multi-select/batch move or delete. Moving a
  folder into a descendant or itself, symlinked entries/targets and non-
  Markdown files are refused. File-name extension rules for Rename remain:
  files must stay `.md`/`.markdown`; Move preserves names (only Markdown files
  and folders are movable).
- Real-window checks remain pending for native dialogs ("Move to Trash"),
  real OS trash/restore, file-manager reveal, clipboard copy path, pointer
  drag/drop and OS file-drop coexistence on Linux, macOS and Windows.

## Verification

- `internal/workspace`: MoveInto successful file/folder/root moves, same-folder
  no-op, UniquePath collisions without overwrite, traversal/root/outside/
  self/descendant/non-Markdown/missing guards, symlinked source/target/parent
  rejection, read-only target failure preserving source, and all prior tests.
- `internal/shell`: row context menus (file/folder/root) with labels, action
  callbacks and disabled states/tooltips for no workspace/no selection/root/
  missing host capabilities; keyboard context-menu key and Move to Folder
  prompt validation; drag/drop file/folder/root moves, collisions, folder
  self/descendant refusal and no-op drops on files/root; trash confirmation,
  declined/failed/restored entry and no permanent deletion; symlink delete
  refusal; RefreshWorkspaceTree preserving expansion, chosen row and current
  badge while leaving source/status intact.
- Root package: real temp-dir `WatchFiles` refresh with debounce, external
  create/rename/modify/delete, expansion/selection/current badge preservation,
  ignored hidden/.git/non-Markdown and symlink changes plus `node_modules`
  row create/remove refresh with ignored child changes (lower and mixed
  case), workspace switch/clear stopping and restarting without leaks, root
  deletion runtime-error logging and same-root resync after manual Refresh,
  watch failure with manual Refresh fallback, retarget preservation of
  Conflict/Deleted flags and stamp baseline with Save Cancel/Overwrite prompt
  checks, retention of the old recovery sidecar when migration Save fails, and
  UI move retargeting open tabs, recovery sidecars, keepers, session and
  reopen stack without rewriting disk/source.
- Commands/results are recorded in docs/TESTING.md (gofmt, headless build/vet,
  go mod tidy -diff, full `go test -count=1 ./...` and `-race`, `git diff
  --check`).
