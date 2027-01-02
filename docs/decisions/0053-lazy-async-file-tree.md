# ADR 0053: Lazy, Asynchronous Workspace File Tree

- Status: Accepted (2027-01-02)
- Date: 2027-01-02
- Related: ADR 0001 (Markdown source is authoritative), ADR 0016 (parser
  performance/tests), ADR 0036 (workspace file tree), ADR 0041 (tabbed sidebar
  and Workspace menu), ADR 0049 (file tree watcher, context menus, moves and
  trash), MyGo `v1.0.0-beta.19`: `ui.Tree` (non-nil empty `Children` keeps
  the disclosure arrow; virtualized rows), `ui.Context.Post`, `ui.Set`/`ui.Effect`
  reactivity
- Supersedes/amends: ADR 0036 §2 eager `workspace.Tree(root, 32)` listing,
  ADR 0041's deferred lazy-loading limit, and ADR 0049's limits stating that a
  refresh re-reads the whole depth-32 recursive tree. All source-first,
  path-containment, prompt, workspace-isolation and watcher behavior rules
  remain unchanged.

## Context

Opening Paper with a large workspace folder (for example the home directory
`~`) took a very long time before the main window appeared. The cause was on
the UI thread:

- `internal/shell/preferences.go` `App.SetPreferences` called
  `internal/shell/filetree.go` `App.loadWorkspace`.
- `loadWorkspace` synchronously called `internal/workspace.Tree(root, maxTreeDepth=32)`,
  which recursively called `workspace.ListDir` over every visible directory
  (hidden names were skipped, but visible trees such as `~/go/pkg/mod` were
  walked). `ListDir` also called `DirEntry.Info` for every non-hidden entry.
- `internal/workbench.go` `addTabWithKey` called `SetPreferences` for every
  restored tab, repeating that recursive scan before the first frame.
- The tree materialized the whole recursive `[]workspace.Entry` slice at once,
  and its rows were built from that recursively preloaded slice.

## Decision

1. **Materialize only the root and opened folders.**
   `App.treeRoots` holds the root's children; a folder row starts with a
   non-nil empty `Children` slice (MyGo `ui.Tree` draws an arrow for a non-nil
   empty slice) and has its `Children` replaced when its own listing lands.
   `treeLoadedDirs` records directories whose children are current,
   `treeLoadingDirs` records in-flight listings, and a mount `ui.Effect`
   watching `treeVersion` and `treeExpanded.Keys()` starts listings for expanded
   rows that are not loaded yet. Listings therefore proceed top-down: a child
   row exists only after its parent's fresh listing materialized it.

2. **No workspace filesystem I/O on the UI thread.**
   `loadWorkspace` only resets state and queues the root listing. When the view
   is not mounted yet (the normal startup path), `Mount` calls
   `startPendingWorkspaceLoad`; when mounted, a worker goroutine captures the
   directory path, `listDir` function, `ui.Context` and tree generation before
   calling `listWorkspaceDir` (stat for the root and `workspace.ListDir` for
   the listing), then posts a `workspaceDirResult` through `ctx.Post`. The UI thread
   applies the result in `applyDirLoad`. `SetPreferences`, `Mount`, `RefreshWorkspace`
   and `RefreshWorkspaceTree` never wait for a listing.

3. **Stale results are rejected by generation.**
   Every root load or refresh increments `treeLoadGen` and clears
   `treeLoadingDirs`/`treePending`. A posted result whose generation no longer
   matches is ignored, so switching workspaces or refreshing while an old
   directory is still being read cannot mix old rows into the new tree. A result
   that arrives after the view suspended leaves its folder unloaded so the
   remount effect reloads it (the root is queued as pending).

4. **Refresh preserves expansion/selection and validates vanished choices.**
   For the same root, the old tree stays visible until the new root listing
   arrives; a changed root clears the tree immediately. The root result replaces
   the root rows with placeholders and resets `treeLoadedDirs`; expanded keys
   remain in `treeExpanded` and reload asynchronously top-down. Chosen-row
   validation is deferred: it clears `treeChosen` only when every ancestor up
   to the missing entry has a fresh listing showing it absent
   (`treePathMissingNow`), and never clears a row that is merely behind an
   unloaded folder. The bound current-file reveal (`treeReveal`) similarly
   waits for its row to materialize, but a later user selection other than the
   reveal target cancels the deferred reveal so it can never steal the
   selection after the fact.

5. **Listing cost is reduced for single directories.**
   `workspace.ListDir` uses `DirEntry.IsDir` and the entry type bits instead of
   calling `Info` for unrelated non-Markdown files; it still stats
   Markdown-named entries (including a directory named `notes.md`), skips
   hidden, symlink and non-regular entries, and sorts directories first then
   case-insensitive names as before. `workspace.Tree` remains for bounded
   callers/tests but is no longer used by the shell tree.

6. **Existing behavior and boundaries are kept.**
   Workspace errors still use `workspaceErrorKind` and localize live; root
   listing errors still clear expansion and log `paper: workspace <root>: ...`.
   The optimistic statuses of `Open Folder`/`Refresh` are applied when the root
   listing settles (error status on failure). File operations, context menus,
   drag/move, trash, Quick Open invalidation and watcher refresh callbacks are
   unchanged; only their tree reload is now lazy/asynchronous. The tree remains
   derived state and never edits the Markdown source.

## Alternatives considered

- **Keep recursive listing but move it to a goroutine.** Faster startup, but
  still walks the whole huge tree, allocates millions of entries, and delays
  folder rows until the whole walk completes; a refresh still pays the full
  cost. Rejected in favor of lazy materialization.
- **Lazy loading on the UI thread.** Eliminates the full walk, but a root or
  expanded directory on a slow/remote/large filesystem still freezes the window
  on `Mount` or click. Rejected by the non-blocking requirement.
- **Replace the tree with `ui.TreeBase` custom loading.** More control but
  unnecessary: `ui.Tree` already handles virtualization, keyboard/assistive
  behavior and disclosure arrows, and accepts our placeholder `Children`.
- **Incremental per-directory watchers.** Would avoid the background recursive
  watch scan on huge roots, but changes ADR 0049's watcher architecture and
  tests; left as a follow-up (see Limits).

## Limits / known risks

- The workspace **watcher** still starts MyGo's recursive `WatchFiles` in a
  background goroutine (ADR 0049 unchanged). On a huge root it can spend
  background I/O and hit MyGo's entry limit (`ErrWatchLimit`), which is logged;
  manual Refresh remains available. It does not block startup or the UI thread,
  but it is not lazily scoped to expanded folders.
- **Quick Open** still calls `workspace.MarkdownFiles` recursively and
  synchronously when the palette opens; that walk can block the UI on a huge
  workspace. It is not part of startup and is left for a future follow-up.
- Only the root and **expanded** folders are materialized; refreshing drops
  collapsed folders' cached children (they reload when opened). During a
  refresh of an expanded folder its children are briefly placeholders until the
  background read returns. Root listing is off-thread, so for one or more frames
  after mount the Files panel shows the workspace root row without children;
  there is no separate loading row.
- Listings for multiple expanded folders run concurrently. A directory listing
  itself is still one worker read; a pathological flat directory with hundreds
  of thousands of entries will take time on that worker (the UI stays
  responsive, the folder fills in when done).
- Test determinism requires pumping posted results
  (`WaitWorkspaceTree`/`WorkspaceTreeSettled` in tests); the production UI
  never waits on a listing.

## Verification

- `internal/shell` new regression tests:
  `TestWorkspaceTreeLoadsOnlyRootUntilExpanded` (counts `listDir` calls; root
  only at mount, one call per expanded folder, nested folder not read early),
  `TestWorkspaceMountDoesNotBlockOnListing` (Mount/first frame complete while
  the root listing is blocked on a channel; tree fills after release), and
  `TestWorkspaceStaleListingIsIgnoredAfterSwitch` (old-root result released
  after a switch never appears). Existing file-tree tests wait via
  `settleWorkspaceTree`; context menu, move, delete, refresh and reveal tests
  pass.
- `internal/workspace`: existing `ListDir`/`Tree`/`MarkdownFiles` tests plus
  `TestListDirDirectoryNamedLikeMarkdown`.
- Root package: existing workspace watcher, cross-tab tree sync and move
  retarget tests pass with posted-result waits.
- Local headless probe on 2027-01-02 with workspace set to the real home
  directory (`/home/nikki`, 141 entries, 38 visible tree roots): `ui.NewTester`
  mount 37.7 ms, first frame 43.3 ms, lazily settled 43.3 ms (temporary probe
  removed afterward). This is single-machine evidence, not a timing gate.
