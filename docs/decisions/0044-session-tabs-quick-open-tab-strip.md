# ADR 0044: Session/Tab Restore, Quick Open and Tab Strip Overflow, Drag and Reopen

- Status: Accepted (2026-12-25)
- Date: 2026-12-25
- Amends: ADR 0036 (persisted settings fields), ADR 0041 (persisted settings
  fields), ADR 0042 (single-window document tabs, File/View menus, recovery and
  close lifecycle)
- Related: ADR 0001 (Markdown source is authoritative), ADR 0035 (desktop
  document lifecycle), MyGo `v1.0.0-beta.14` `ui/command.Palette`,
  `ui.ScrollView`/`ScrollIntoView`, `ui.PopoverMenuButton`, `ui.PointerEvent`

## Context

The P1 workflow gap audit found that Paper's single-window document tabs had no
session restore, no Quick Open or document switcher, and no answer for a tab
strip that overflows the window, reorders by drag or reopens a tab closed by
mistake. The owner asked for one cohesive document-workflow improvement while
keeping the source-first invariant, the single-window tab model, native MyGo
widgets and the existing close/recovery lifecycle.

## Decision

### 1. Session schema and persistence

- `internal/settings.Values` adds two backward-compatible JSON fields:
  - `sessionTabs` (`[]string`, omitempty): absolute paths of the open
    **file-backed** document tabs, in strip order.
  - `sessionActive` (`int`, omitempty): zero-based index into
    `sessionTabs` of the active tab.
- Only paths are stored. **Unsaved buffer text is never written to settings or
  a session file**, and untitled tabs are omitted because they have no stable
  path; edited untitled drafts are protected separately by the P0-3
  untitled recovery sidecar (`untitled-<16 hex>`, ≤1 MiB; see the ADR 0042
  amendment), not by the session.
- `settings.Normalize` drops empty and duplicate path strings, copies the
  slice, clamps `sessionActive` to `0..len-1` (0 for an empty list) and leaves
  older files without either field at an empty session. The file is still
  written atomically with `Save` (0600 temp file, sync, rename) through
  `preferencesStore.ApplySession`, which preserves font size, workspace,
  sidebar and zoom fields.
- `appWorkbench.persistSession` records `sessionState()`: the file-backed
  tabs in order plus the active tab index. If the active tab is untitled, the
  nearest file-backed neighbor (left first, then right) is saved active; with no
  file-backed tab the session is empty. Persistence runs after open, activate,
  reorder, close, Save As and Files-panel rename. Writes are suppressed during
  startup restore (`sessionSuspended`) and the final cleaned state is persisted
  once startup settles.
- Window close/quit **preserves** the open file-backed tabs in the session
  (`closeAll` persists the current state). An explicit Close Tab removes that
  tab from the session through `removeTab`. Closing the last tab through its
  close button/Cmd/Ctrl+W marks `explicitLastClose`; if the window close is
  confirmed the session is cleared, and if any prompt is Canceled the marker is
  reset and the session stays intact.

### 2. Startup restore, CLI precedence and recovery

- `main` calls `workbench.startup(opts.files)` once the window is ready.
  Startup order and precedence are:
  1. **No CLI files:** `restoreSession` validates each `sessionTabs` entry
     (non-empty, resolves to an absolute path, `.md`/`.markdown` extension,
     existing regular file; `OpenFile` additionally rejects unreadable files,
     invalid UTF-8 and NUL bytes), opens the surviving files in saved order and
     activates the saved active path when it survived (otherwise the first
     restored tab). Missing, directory, unsupported, unreadable or invalid
     entries are skipped with a `log.Printf` line and counted in the startup
     status `Skipped N unavailable tab(s) from last session`.
  2. **CLI files present:** the session is **not** restored. CLI files take
     precedence over the previous session; the final persist replaces the old
     session with the file-backed tabs actually open (so stale entries are
     cleared safely when startup has no usable old files).
  3. `restoreRecovery` then runs. A matching recovery draft for a file already
     restored from the session replaces that clean tab's buffer and marks it
     edited instead of being skipped, preserving saved tab order and the
     session's active tab. Drafts for files not in the session add tabs without
     stealing the session-active tab; draft-only startup keeps activating the
     restored drafts as before.
  4. Remaining CLI files are opened, an empty workbench gets one Untitled tab,
     and the final `persistSession` writes the cleaned session. If every
     session entry was unavailable (or startup failed) the session becomes empty
     rather than leaving stale paths behind.
- File-backed recovery sidecars still use their existing per-file stamp
  validation and close/save/discard clearing; the session stores no draft text.
  Edited untitled drafts use the separate P0-3 untitled sidecar (≤1 MiB) and
  are not represented in `sessionTabs`.

### 3. Quick Open palette

- `shell.Window` hosts MyGo's `ui/command.Palette`; the underlying
  `ui.Dialog` is modal, labelled `Quick Open`, with a labelled combo box input
  and virtualized list, Up/Down/PageUp/PageDown/Enter/Escape navigation and
  focus restoration. It is opened by `Cmd/Ctrl+P` through
  `App.handleShortcutKey` (intercepted before the editor keymap while a document
  editor has focus), a window-level `ui.Shortcut` fallback when focus is
  outside the editor, and `File > Quick Open…`.
- `appWorkbench.quickOpenItems` supplies candidates:
  - every open document tab first (including untitled tabs), id `tab:<id>`,
    title as shown on the tab (including the ` •` dirty marker when the tab is
    edited), detail `Open tab — <path>` or `Open untitled tab`, keywords the
    path;
  - workspace Markdown files not already open, id `file:<absolute path>`,
    title basename, detail workspace-relative path, keywords relative path.
- Workspace candidates come from `workspace.MarkdownFiles(root, 200)`: a
  deterministic depth-first walk in sorted directory order that skips hidden
  names, `.git`, `node_modules`, symlinks and non-Markdown files, skips
  unreadable subdirectories and stops at 200 files. When the walk is truncated,
  a non-selectable `file:limit` row `Showing first 200 workspace files` is
  included. Open tabs are never dropped by the workspace cap. The listing is
  cached per workspace and refreshed when Quick Open opens or the workspace
  changes.
- Choosing a row focuses the existing tab or opens the file through
  `OpenFile` (which updates the session). The palette never edits a document
  buffer, selection, undo history, dirty state or Markdown source. MyGo's
  subsequence ranking supplies filtering; empty queries keep the candidate
  order above.

### 4. Document switching, menu entries and shortcuts

- `Ctrl+Tab` activates the next tab and `Ctrl+Shift+Tab` the previous tab,
  wrapping at the ends and doing nothing with fewer than two tabs. They are
  handled in `App.handleShortcutKey` when a workbench wires
  `shell.DocumentCommands` and by window-level `ui.Shortcut` registrations
  when focus is elsewhere. Switching preserves each tab's buffer, selection and
  undo history and persists the new active index.
- File menu adds `Quick Open…` (`CmdOrCtrl+P`) and `Reopen Closed Tab`
  (`CmdOrCtrl+Shift+T`). View menu adds `Next Tab` (`Ctrl+Tab`),
  `Previous Tab` (`Ctrl+Shift+Tab`) and accelerator-free `Move Tab Left` /
  `Move Tab Right` as the keyboard-accessible alternative to pointer tab
  dragging. Existing menu items and roles are unchanged.

### 5. Tab strip overflow, active visibility and drag reorder

- `shell.Window` keeps the 34 DIP tab bar but puts the `RoleTabList`
  `Documents` row inside a horizontal `ui.ScrollView` (`Overflow(ScrollX)`)
  that grows to the remaining width; the `All Tabs` popover menu button and
  `New Tab` plus button stay fixed at the right. Every tab is listed in the
  `All Tabs` menu (the active tab checked), so tabs clipped by overflow remain
  reachable. An effect on the tabs/active signals prunes closed tab elements
  and calls `ScrollIntoView(Align Center)` on the active tab, keeping the active
  tab visible after menu selection, shortcuts, programmatic selection and
  reorder.
- Pointer drag reorder is handled on the tab title surface with
  `OnPointer`: a press captures the pointer; moving past 4 DIP starts a drag;
  the tab whose row center is nearest the pointer X becomes the drop target; a
  release calls `Window.SetTabReorder` with the dragged tab id and target final
  index; cancel clears the gesture. `appWorkbench.moveTab` / `MoveActiveTab`
  move the slice entry, keep the active tab id, refresh the strip and persist
  the new order in the session. Reordering is session UI order only and never
  touches source, selection, undo history or edited state. Tabs keep
  `RoleTab`/selected state, `Show <title>` / `Close <title>` buttons and the
  `Documents` tab list. There is no drag preview image or drop line.

### 6. Reopen closed tab and untitled limit

- `appWorkbench.reopenClosed` is a session-only LIFO stack of at most 20
  file-backed paths (deduplicated with the most recent close on top). A
  confirmed `removeTab` pushes a file-backed tab's path; normal window
  close/quit does not push. `Cmd/Ctrl+Shift+T` / `File > Reopen Closed Tab`
  pops the most recent path and focuses it if already open, opens it as a new
  tab and shows `Reopened <basename>`, or skips a missing/unreadable path with
  a log and continues to older entries, ending with `Reopen failed: <error>`
  when all fail or `No closed tab to reopen` when the stack is empty.
- **Untitled tabs are never recorded** and cannot be reopened: their text has
  no second content store and unsaved buffer text is deliberately not written to
  settings/session; edited untitled drafts are protected only by the separate
  P0-3 recovery sidecar (≤1 MiB). Closing an untitled tab while others remain
  shows `Closed untitled tab (cannot be reopened)`. Reopened file-backed tabs
  load the current file bytes; edits discarded when closing are not recovered
  from the reopen stack.

### 7. Save As and Files-panel rename follow session

- Save As updates the tab path/name and persists the session. It enforces a
  Markdown destination: an extensionless destination gets `.md` appended
  (consistent with the default Save As name and GTK behavior), while any other
  extension is rejected with `save path must use .md or .markdown` and no file,
  tab path or session change. Saving onto a path already open in another tab is
  rejected before writing with `file is already open in another tab: <basename>`
  (shown as `Save failed: ...`), so two tabs can never share one path and
  `settings.Normalize` never has to drop a duplicate on restart.
- Save As to a new path stops the old watcher/keeper, removes the old recovery
  sidecar, starts a fresh keeper on the new path and updates the session.
- `shell.App.SetOnWorkspaceRename` is called by the Files-panel rename after a
  successful rename. Files-panel file renames also enforce a Markdown extension:
  an extensionless name gets `.md`, an unsupported extension is rejected inline
  and in the status bar with `Markdown file names must use .md or .markdown`
  without renaming on disk or firing the callback, and directories keep
  arbitrary names. The workbench retargets open tabs whose path matches the old
  file or is under the old folder prefix (defensively skipping non-Markdown
  paths), migrates an existing recovery sidecar to the new key with the new
  path/stamp, restarts the watcher/keeper, updates the session and remaps the
  reopen stack. The File menu still exposes no macOS Duplicate/Rename/Move To
  document roles.

## Consequences and limits

- Session restore covers file-backed tabs only. Untitled tabs are skipped when
  saving and cannot be reopened; unsaved buffer text never appears in
  `settings.json`. Edited untitled drafts still crash-recover separately through
  the P0-3 untitled recovery sidecar (≤1 MiB), not through the session. A dirty
  file-backed tab is restored from disk, with its recovery draft merged only
  when the sidecar still matches the file stamp.
- CLI file arguments override session restore; opening only CLI files replaces
  the saved session. Invalid/missing session entries are skipped and removed
  from the saved session, with a status count and log lines rather than a dialog.
- Quick Open workspace scanning is capped at 200 files per open with a disabled
  notice; open tabs are always included. Workspace files are not watched while
  the palette is open. Filtering uses MyGo's built-in command ranking (no custom
  pinyin/fuzzy scoring). Untitled tabs appear in Quick Open as open tabs, with
  the same ` •` dirty marker as the tab strip.
- File-backed tabs therefore always use `.md` or `.markdown` after Save As or a
  Files-panel file rename, matching the startup restore filter; duplicate open
  paths are rejected rather than collapsed. Duplicate detection compares
  cleaned absolute paths, so a case-only alias on a case-insensitive filesystem
  is not separately resolved. Direct external renames outside the app remain
  outside this guarantee (a missing path is skipped on startup).
- Tab overflow relies on horizontal `ScrollView` plus the `All Tabs` menu;
  drag has no visual drop target/ghost and is pointer-only (keyboard users get
  `Move Tab Left` / `Move Tab Right`). Reopen history is bounded to 20 paths
  and is not persisted across launches.
- Real-window checks (native menu accelerators, physical Ctrl/Cmd+P, Ctrl+Tab,
  Ctrl/Cmd+Shift+T, drag on macOS/Windows/Linux, scroll behavior, pointer
  capture and accessibility announcements) remain a manual per-platform matrix.
- MyGo `v1.0.0-beta.14` is unchanged; the feature uses its existing
  `ui/command`, `ui.ScrollView`, `ui.ScrollIntoView`,
  `ui.PopoverMenuButton` and `ui.PointerEvent` APIs.

## Verification

- `internal/settings/settings_test.go`: session round-trip/normalization,
  duplicate/empty removal, active clamping, old-file defaults, corrupt-file
  fallback, atomic save.
- `internal/workspace/workspace_test.go`: `MarkdownFiles` sorting, hidden
  and dependency-directory filtering, limit/truncated flag, symlink skip,
  invalid limit/missing root.
- Root `session_workbench_test.go`: restore order/active/missing/invalid
  skips and status, all-unavailable session clearing, CLI precedence, recovery
  draft merge into a session tab, lifecycle updates (open/activate/reorder/
  close/Save As/rename/untitled omission), Save As non-Markdown rejection and
  extensionless `.md` append, duplicate-open-path collision status/rejection,
  folder rename remap of tabs/session/recovery sidecars/reopen stack,
  window-close preservation vs explicit-last-close clearing/cancel reset and
  closeTab hook wiring, reopen LIFO/dedupe, untitled limit, missing path failure
  and 20-entry bound.
- Root `document_tabs_ui_test.go`: Quick Open filtering open tabs + workspace
  files, CJK query, Up/Down/Enter/Escape, focus/open behavior, accessible
  dialog/input names, no source/selection/undo/edited mutation, focused editor
  typing after Escape/choose, untitled-only/no-workspace palette, dirty ` •`
  marker, focus-outside shortcut, bounded workspace results and disabled limit
  notice; Ctrl+Tab / Ctrl+Shift+Tab wrapping and outside-editor fallback; drag
  reorder (inactive and active tab) plus MoveActiveTab and session order;
  25-tab overflow All Tabs menu reaches every tab and active tab stays visible
  after menu selection and switching; reopen shortcut.
- Root `preferences_test.go`: `ApplySession` preserves other settings fields
  and clears session. Root `menu_test.go`: Quick Open/Reopen/Next/Previous/Move
  items, accelerators, no collisions, dispatch and nil-action safety.
- `internal/shell/document_commands_test.go`: app shortcut callbacks fire once
  per chord and leave source, version, selection and modified state untouched.
  `internal/shell/filetree_test.go`: successful Files-panel rename reports
  old/new paths to `SetOnWorkspaceRename`, rejects non-Markdown file extensions
  with inline/status error without moving the file, and appends `.md` for
  extensionless file names.
- Executed from the repository root on 2026-12-25: `gofmt -l .` no output;
  `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...` exit 0;
  `env -u DISPLAY -u WAYLAND_DISPLAY go vet ./...` exit 0;
  `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` all 16 packages
  ok (root 0.883s, export 1.842s, shell 3.823s);
  `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` all 16
  packages ok (root 7.593s, export 14.822s, shell 25.529s); `go mod tidy -diff`
  no diff; `git diff --check` clean. Real-window manual checks remain pending.
