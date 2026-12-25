# ADR 0042: Single-Window Document Tabs, Redesigned Files Panel, Workspace Isolation and Icon Sidebar Switch

- Status: Accepted (2026-12-23)
- Date: 2026-12-23
- Supersedes/amends: ADR 0035 (one window per document), ADR 0036 (Files panel
  look and persisted workspace semantics), ADR 0041 (top sidebar tabs and
  Workspace menu placement of Files operations; sidebar footer now exposes the
  workspace switcher).

## Context

The owner asked for four coupled changes:

1. Move the sidebar's Outline/Files tab strip from the top to the bottom, share
   the sidebar width equally among the tabs, and give the Files panel the
   header/tree/current-file-badge/Add Folder layout shown in the owner's
   mockup.
2. Keep the workspace folder conceptually separate from independently opened
   files: only an explicit workspace switch changes it, and opening a file
   outside the workspace from the File menu must leave a persistent notice.
3. Stop opening one native window per document; multiple open files share one
   window as document tabs.
4. Make the status bar Sidebar switch a borderless, backgroundless icon
   instead of a text chip.

MyGo v1.0.0-beta.14's `mygo.Documents` controller binds every document to its
own `*mygo.Window` (`docBase.attach`, window close handling, per-document
menus). It cannot represent several documents in one window, so keeping it
would make requirement 3 impossible.

## Decision

### 1. Bottom, equal-width sidebar tabs and the Files panel

- `sidebarView` renders `ui.TabPanels` above `ui.Tabs`. The tab row has a top
  hairline, no gap, and each `ui.Tabs` choice is styled `Width(0), Grow(1),
  Justify(Center)`, so two tabs share the 220 DIP sidebar equally (the same
  rule scales with the tab count).
- The Files panel renders:
  - a header with the title `Files` and compact icon actions `New File`,
    `New Folder` and `Workspace actions` (ellipsis popover);
  - a root row synthesized around the workspace folder (name, folder icon,
    expansion arrow and its own ellipsis actions menu), with the existing
    recursive tree beneath it;
  - per-row file/folder icons, the current file's rounded highlight and green
    `Current` badge, and a persistent right-side ellipsis on the root row;
  - a footer separated by a hairline with a folder-plus `Add Folder` action
    that calls `OpenFolder` (the manual workspace switcher).
- Workspace tree edits (new file/folder, rename, delete and refresh) notify the
  workbench through `App.SetOnWorkspaceEdit`, and `syncWorkspaceTrees`
  reloads every sibling tab's tree with `ReloadWorkspaceTree` so creating a
  file (which opens a new tab) and then deleting it never leaves stale rows in
  another tab.
- File operations still never edit the Markdown source. Tree row activation
  still opens a Markdown file through the workspace host. Icons are inline
  Lucide-style SVG documents parsed with `ui.MustParseSVG` and drawn by
  `ui.Icon`, so they inherit the theme text color without assets.

### 2. Workspace isolation and persistent outside-workspace notice

- Opening a file (CLI, File > Open/Open Recent, tree click or drop) never
  changes `Preferences.Workspace`; only `OpenFolder` / the footer
  `Add Folder` action changes it, persists it and broadcasts it to all tabs.
- `shell.App.fileOutsideWorkspace` reports true when a workspace is configured
  and the active bound file path is not within it. The status bar shows a
  persistent `Not in workspace` badge while that condition holds, including
  when switching between tabs; it disappears for files inside the workspace and
  for untitled documents.

### 3. One window with document tabs

- `main` no longer creates `mygo.Documents`. A single `appWorkbench` owns the
  one window, an ordered list of `docTab` objects and the active tab id.
- Each tab keeps its own authoritative `internal/document` buffer,
  `shell.App` (undo history, selection, projection, editor state) and a
  `tabDocumentHost` implementing `shell.FileHost`.
- `shell.Window` renders the document tab strip (role tab list/tabs, title,
  dirty dot, close button, `New Tab` plus button) above the active tab's
  `shell.App`. `ui.DynamicOn(active)` mounts one `shell.App` at a time and
  disposes its view on switch; `App.teardownView` drops view element
  references, while the document, undo history and signals survive. Remounting
  rebuilds the editor and projection from the same buffer.
- The File menu is built by Paper (not expanded from MyGo document roles):
  New, Open…, Open Recent (from `mygo.App.RecentDocuments`), Save, Save As…,
  Revert, Export HTML/PDF…, Close Tab (`CmdOrCtrl+W`), Quit. Menu actions
  dispatch through the single workbench and active tab; the active app stays
  registered for existing View/Workspace/Export actions.
- Focus history: activating a tab pushes the previously active tab id
  onto a LIFO focus-back stack. Closing the active tab pops that stack until a
  surviving tab is found (falling back to the adjacent tab only when the stack
  is empty); closing an inactive tab never consumes the stack.
- Close/quit prompting: closing a tab with edits, closing the last tab, closing
  the window, quitting, or using File > Close Tab prompts
  Cancel / Don't Save / Save synchronously through native message dialogs, after
  flushing an active table cell and pushing snapshots. The one window close
  listener prevents closing if any Cancel is chosen. Autosave remains off.
- Saving in `workbench.saveTab` writes the immutable snapshot atomically
  (temp file + fsync + chmod + rename), detects external conflict by file
  stamp, asks before overwriting, supports Save As for untitled/read-only
  files, adds recent documents, and updates the tab/window title. Revert asks
  before discarding edits.
- Crash recovery uses the existing pure-Go `internal/recovery` store at
  `PathUserData/recovery` with one `Keeper` per file-backed tab; startup
  restores matching file-backed drafts as unsaved tabs and saving/discarding/
  closing clears the sidecar copy. The obsolete MyGo recovery migration helper
  and test were removed because the store format is now read directly.
- External changes are followed with `mygo.WatchFiles` per file-backed tab plus
  a window-focus rescan: unedited tabs reload from disk, edited tabs are marked
  conflicted and ask on save, and deleted files are marked deleted until a
  save writes them again.

### 4. Borderless icon Sidebar switch

- `sidebarToggle` keeps role button, accessible label `Sidebar`, checked state
  and `KeepFocus`, but draws only a 16 DIP panel-left SVG icon with no fill or
  border. Hover/checked change icon color only; no background is painted.

## Consequences and limits

- One window is the only window; opening several files reuses it as tabs.
  macOS-specific MyGo document roles (Duplicate, Rename, Move To) are no
  longer in the File menu; Save As covers copying/moving to a new file.
- Crash recovery covers file-backed documents, not untitled documents (the
  recovery store requires a matching file stamp). External-change following is
  based on MyGo file watching and focus rescan; directory renames are reported
  as deletion and recreated on save rather than followed automatically.
- Document tab labels show basenames; two tabs with the same basename from
  different folders are distinguishable only by order/active state.
- The Files panel uses English labels consistent with the rest of the UI
  (`Files`, `New File`, `New Folder`, `Workspace actions`, `Add Folder`,
  `Current`, `Not in workspace`).
- MyGo `v1.0.0-beta.14` is unchanged. `ui.Tabs`/`ui.TabPanels`,
  `ui.PopoverMenuButton`, `ui.Icon`/`ui.MustParseSVG`, `ui.DynamicOn`,
  `mygo.Dialog`, `mygo.WatchFiles` and `mygo.App.RecentDocuments` are used
  directly.

## Verification

- Root tests in `workbench_test.go`:
  `TestWorkbenchTabsSwitchPreserveAndClose` (two CLI-opened files become tabs,
  tab click switches active buffer, edits survive switching and mark the tab
  dirty, Save writes the file and clears the dirty mark, close button removes a
  tab, New Tab opens an untitled tab),
  `TestWorkbenchRestoresRecoveryDraft` (matching sidecar restores an edited
  draft; save clears the copy), and
  `TestWorkbenchWorkspaceSeparateFromOpenedFiles` (opening an outside file
  never changes the workspace; outside notice appears/hides by tab, Add Folder
  action present).
- Root menu tests cover the custom File menu items, accelerators, Open Recent
  submenu, click dispatch and absence of stale MyGo document roles.
- Shell tests cover bottom equal-width sidebar tabs, Files header icon actions,
  rooted workspace row, `Current` badge, `Add Folder` footer, the borderless
  icon Sidebar switch with no background fill, and the persistent outside
  workspace status badge.
- `TestWorkbenchShortWindowKeepsBottomBarsVisible` pins a 900×260 window with
  60 tree entries: the bottom Sidebar tabs, status Sidebar button, Add Folder
  footer and editor/status partition stay inside the window. The fix adds
  `MinHeight(0)` constraints to `page`, `workspace`, `editorCol` and
  `sidebarPane`, `NoShrink` to the status row, Files header and Add Folder
  footer, and a `Grow(1)/MinHeight(0)` window body wrapper around the active
  tab branch.

## 2026-12-23/24 review amendment (issues #15–#17)

- **View suspend vs resource close (#15):** `shell.App.Mount` registers one
  `suspendView` cleanup. `suspendView` clears `mounted`, `ctx`, the editor
  element, active table cell/state/views, table selection/press/drag,
  hover/tree scroll maps and outline press state, and stops scroll motion.
  For a tab (`SetViewReusable(true)`), it leaves the image/Mermaid/math
  loaders alive; `App.Close` closes them and is called by workbench
  `releaseTab` on tab removal, confirmed window close, and workbench root
  cleanup. Standalone apps keep auto-closing loaders on view cleanup.
  Loader post closures capture the mount's window `Context` (not `a.ctx`)
  and post `refreshPosted` + refresh to the main thread; the refresh checks
  `mounted` and returns while suspended, and the remount's `Apply` reads the
  updated cache. Regression tests: `TestReusableTabViewSwitchKeepsStateAndLoaders`,
  `TestWorkbenchTabSwitchKeepsImageLoader`.
- **Close prompts are side-effect free until the close succeeds (#16):**
  `confirmCloseTab` returns `closeDecision` (`closeCancel`/`closeDiscard`/
  `closeSave`); Don't Save no longer discards recovery or stops watcher/keeper.
  `removeTab` handles single-tab discard/release; `closeAll` after every
  prompt succeeds discards recovery and releases resources for all closing
  tabs. `appWorkbench.promptClose` is the test seam for prompt answers.
  Regression tests: `TestCloseAllCancelAfterDontSaveKeepsRecoveryAndKeeper`,
  `TestCloseAllConfirmedDiscardsAndSaves`.
- **One-time recovery import (#17):** startup calls `importLegacyRecovery`
  before `restoreRecovery`; it reads file-backed entries from previous
  `PathUserData/Recovery/Markdown-Document-md/<session>/index.json` sessions
  and renamed `recovery.legacy*` internal stores, validates size/modtime
  against the original file, rejects invalid IDs/UTF-8/NUL/unparseable or
  unchanged snapshots, skips keys already in the current store, writes
  non-destructively to `PathUserData/recovery`, and writes the
  `PathUserData/recovery.imported` marker so sources are never re-imported
  after a save clears the new copy. Untitled MyGo drafts stay out of scope.
  Regression tests: `TestImportLegacyRecoveryMygoLayout`,
  `TestImportLegacyRecoveryLegacyStoreAndExistingWins`,
  `TestImportLegacyRecoverySkipsMalformedSessions`.

## 2026-12-25 amendment (ADR 0044): session restore, Quick Open and tab strip

- File-backed document tabs and the active index are persisted in `settings.json`
  as `sessionTabs`/`sessionActive` (no unsaved buffer text; untitled tabs
  omitted). Startup restores them only without CLI files, skips invalid/missing
  paths with a status count/log, merges matching file-backed recovery drafts
  into restored tabs and appends untitled recovery drafts without stealing the
  session-active tab (P0-3 amendment above), and clears stale sessions safely;
  CLI files take precedence and replace the session. Window close/quit keeps
  the session while explicit Close Tab removes that tab and explicit last-tab
  close clears the confirmed session.
- The window tab strip now scrolls horizontally inside `ui.ScrollView`, keeps
  the active tab visible via `ScrollIntoView`, offers an `All Tabs` overflow
  menu and supports pointer drag reorder (plus View > Move Tab Left/Right).
- `ui/command.Palette` provides an in-window Quick Open palette
  (`Cmd/Ctrl+P`) over open tabs and capped workspace files; `Ctrl+Tab` /
  `Ctrl+Shift+Tab` switch documents and `Cmd/Ctrl+Shift+T` reopens a closed
  file-backed tab from a bounded 20-entry stack. Untitled tabs are not in the
  session and cannot be reopened (edited untitled drafts crash-recover through
  the P0-3 untitled recovery amendment above). See ADR 0044 for schema,
  precedence, Save As/rename Markdown-extension and duplicate-open-path rules,
  accessibility, limits and verification; File/View menus gain Quick Open,
  Reopen Closed Tab, Next/Previous Tab and Move Tab entries.

## 2026-12-25 amendment (P0-3: untitled draft crash recovery)

- **Untitled sidecar identity and names:** an untitled tab receives a random
  stable key `untitled-<16 hex>` when created; the prefix keeps it separate
  from the 16-hex `Key(path)` file keys in the same store. `recovery.Entry`
  gains an optional `Name` field (`omitempty`). Untitled entries have
  `Path == ""`, `Name` equal to the tab's display name (`Untitled`,
  `Untitled 2`, ...) and zero `Size`/`Mod`, so old sidecars still decode and
  old empty-path entries are ignored unless the key has the untitled prefix.
  `NewUntitledKeeper` writes without a file on disk; the keeper only writes
  non-empty, valid UTF-8, NUL-free snapshots up to `MaxUntitledBytes` (1 MiB),
  and `NoteExistingCopy` lets a restored keeper clear a pre-existing sidecar
  when the buffer returns to its empty saved baseline. Untouched empty untitled
  tabs never write a sidecar. If an untitled draft that already had a valid
  copy becomes unstorable (NUL, invalid UTF-8 or >1 MiB), the keeper removes
  the old copy on its next tick (not debounced; ≤200 ms), so a crash/restart
  after that tick cannot resurrect stale earlier content (a crash during the
  tick window may still restore the previous copy); the newer draft stays in
  memory, and a later valid edit writes a fresh copy.
- **Restore order and collisions:** `restoreRecovery` restores file-backed
  drafts first (unchanged matching size/modtime and byte-difference checks),
  then untitled drafts ordered naturally by stored name (`Untitled` before
  `Untitled 2`, ...) with the sidecar key as a deterministic tie-break. A
  stored name is kept only when it matches the generated `Untitled`/`Untitled
  N` pattern and is unused by any open tab's title (including file-backed
  tabs that happen to be titled `Untitled`) or another draft; collisions fall
  back to `uniqueUntitledName`. Restored untitled drafts use the saved empty
  baseline with the recovered bytes applied as an unsaved edit via
  `EditWithLineEndings` (so per-line endings stay byte-exact), are marked
  Edited, and are activated; existing open tabs and duplicate keys are skipped.
- **Cleanup:** Save/Save As on an untitled tab writes the exact bytes to the
  chosen file, stops the untitled keeper, removes the old `untitled-...`
  sidecar, clears the tab's untitled key, starts a file-backed keeper/watcher
  for the new path, and keeps the usual deferred-discard rule for Don't Save /
  Cancel-then-close / closeAll. Close Tab/Close/Quit discard sidecars only
  after confirmation; Revert on an untitled tab still reports `Not saved: the
  document has no path` and keeps its draft; clearing an untitled buffer back
  to empty removes its sidecar. Legacy `recovery.legacy*` and
  `Recovery/Markdown-Document-md` import and the `recovery.imported` marker
  are unchanged (file-backed only).
- **Limits and source-first:** untitled recovery stores only buffer snapshots
  in the app's private `recovery/` sidecar directory; it never writes a `.md`
  file or introduces a second document model, the buffer remains authoritative,
  and stores no sidecar when the live untitled draft is invalid UTF-8, contains
  NUL or exceeds 1 MiB (an existing sidecar for the same key is removed on the
  next keeper tick so a restart after that tick does not return stale content;
  a crash within the ≤200 ms tick window may still restore the previous copy;
  invalid/corrupt sidecars are also skipped on restore). Larger untitled drafts need Save As to be protected.
  Real-window kill/restart checks remain per-platform manual tests.

Verification: `internal/recovery/untitled_test.go` (`TestUntitledKeyHelpers`,
`TestUntitledKeeperWritesExactBytesAndClears`,
`TestUntitledKeeperSkipsEmptyUnmodifiedTabs`,
`TestUntitledKeeperRejectsInvalidAndOversizedDrafts`,
`TestUntitledKeeperRemovesStaleCopyForUnstorableDrafts`,
`TestUntitledKeeperExactMaxDraftRoundTrips`,
`TestStoreUntitledEntryCompatibilityAndCorruptSkip`) and root
`untitled_recovery_test.go`
(`TestWorkbenchUntitledRecoveryRoundTripFidelityAndSaveAs`,
`TestWorkbenchFileRecoveryPreservesMixedLineEndings`,
`TestWorkbenchUntitledRecoveryMultipleNamesAndOrder`,
`TestWorkbenchUntitledRecoveryNameCollisionsAndExistingTabs`,
`TestWorkbenchUntitledRecoveryNameAvoidsFileTitledUntitled`,
`TestWorkbenchUntitledRecoverySkipsInvalidEmptyOversizedAndCorrupt`,
`TestWorkbenchUntitledRecoveryDropsStaleCopyForUnstorableDrafts`,
`TestWorkbenchUntitledCloseCancelAndDiscardRecovery`,
`TestWorkbenchUntitledCloseAllCancelKeepsRecovery`,
`TestWorkbenchUntitledCloseSaveAsClearsRecovery`,
`TestWorkbenchUntitledRestoredEditsPersistAndClear`).

## Amendment (2026-12-26): resizable sidebar width

- The sidebar keeps its 220 DIP default but is mouse-resizable from its right
  edge. A 6 DIP absolutely-positioned divider handle straddles the boundary
  (workspace is position-relative; handle z-index 1, `CursorResizeEW`, accent
  hover fill, same enter/exit motion as the pane). It is `RoleSplitter` with
  localized label `Resize sidebar` / `调整侧边栏宽度`, `Range(140, 480)`,
  `Step(10)` and `Focusable`; it precedes the editor in tree order so Tab from
  the sidebar reaches it (the editor still consumes Tab for list indent).
- Dragging updates the reactive pane width and handle position live without
  editing document source/selection/undo. Press records the displayed
  (effective) width and stored width; PointerRelease reports one preference
  change only when the stored width changed (no `settings.json` write per
  pointer move); PointerCancel restores the stored width without reporting;
  double-click resets to 220; Left/Right move ±10 and Home/End jump to the
  current bounds. `SetSidebarWidth`/keyboard normalize zero/NaN/Inf to 220 and
  clamp finite values to 140..480, matching `settings.Normalize`.
- Stored width persists as `settings.json` `sidebarWidth` (default 220,
  `settings.DefaultSidebarWidth`; partial older store updates preserve it;
  Settings dialog changes and new/restarted tabs keep it; changes broadcast to
  sibling tabs on release). Layout clamps the effective width to
  `room - 160 DIP` (`sidebarMinEditorWidth`) so a stored width wider than a
  narrowed window never collapses the editor or puts the grip offscreen; the
  stored width is not rewritten and is restored when the window widens. At
  rooms below 300 DIP the sidebar keeps its 140 DIP minimum (down to the room
  width in tiny windows) so the accessible range stays valid and the handle
  reachable.
- Implementation: `internal/shell/shell.go` (`sidebarWidth`/`workspaceWidth`
  signals, `sidebarResizeHandle`, `effectiveSidebarWidth`/`layoutSidebarWidth`
  helpers, `clearView` resets drag state), `internal/shell/preferences.go`,
  `internal/settings/settings.go`, root `preferences.go`/`workbench.go`, and
  `internal/i18n/zh.go` (`Resize sidebar`). Tests:
  `internal/shell/sidebar_resize_test.go` (live drag without per-move notify,
  x=0 min clamp/no-op min drag, max clamp, real double-click sequence,
  keyboard, blur cancel, hide/show retention, 400/250-wide narrow clamp and
  handle reachability with stored-width restore, source/version/selection
  invariants, OwnedWrites clean), `sidebar_width_test.go` (persistence,
  partial store preservation, Settings survival, sibling broadcast, new tab
  and restart), and `internal/settings/settings_test.go` (clamp/default/NaN/
  Inf/legacy). Independent verifier: first review Request changes (drag x<=0
  reset to 220; narrow window collapsed editor/handle offscreen), both fixed and
  re-verified APPROVE; reactive `ui.Watch` (no Effect write) and tiny-room
  minimum follow-up covered by tests. Real-window pointer capture/hover/
  cursor/resize-manager checks remain manual.
