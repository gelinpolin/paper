# ADR 0041: Tabbed Sidebar, Unified Sidebar Switch and Workspace Menu

- Status: Accepted (2026-12-23)
- Date: 2026-12-23
- Related: ADR 0001 (Markdown source is authoritative), ADR 0015 (outline sidebar,
  2026-12-23 status-bar amendment), ADR 0033 (interaction motion), ADR 0036
  (workspace file tree, preferences, View menu and zoom), ADR 0038/0039 (export
  menus), MyGo `v1.0.0-beta.14` `ui.Tabs`, `ui.TabPanels`, `ui.RoleTabList`,
  `ui.RoleTab`, `ui.RoleTabPanel`, `mygo.MenuItem`
- Amended by: ADR 0053 (lazy asynchronous workspace tree)
- Supersedes: the mutually exclusive one-pane-at-a-time sidebar pane/switch
  rules in ADR 0036 §1 and the separate Files/Outline status switches in ADR
  0015's 2026-12-23 amendment; ADR 0015's outline derivation, click/keyboard
  behavior and ADR 0036's workspace host, file operations, prompts and settings
  persistence remain unchanged.

## Context

The sidebar had two separate panes (Outline and Files) mounted with two
`ui.Show` switches, two status-bar buttons (`Outline` and `Files`), and two
View-menu toggles. The Files pane also carried its own in-sidebar action rows:
`Open…`, `New File`, `New Folder`, `Rename`, `Delete` and `Refresh`, plus
`Open Folder…` buttons in the empty/error states. The owner asked to:

1. move the Files sidebar's operations (open, rename, delete and the rest) to
   the menu bar;
2. merge the status bar's Files and Outline buttons into one Sidebar button;
3. distinguish Outline and Files (and future sidebar panels) with tabs inside
   the single sidebar.

MyGo beta.14 supplies verified `ui.Tabs(*ui.Signal[int], labels...)` and
`ui.TabPanels(selected, panels...)` with a tab-list/tab/tab-panel accessibility
role model, checked tab state and Left/Right/Home/End keyboard choice. No
custom tab rendering or synthetic accessibility roles are needed.

## Decision

### 1. One tabbed 220 DIP sidebar

- `internal/shell` stores `sidebarVisible *ui.Signal[bool]` and
  `sidebarTab *ui.Signal[int]` (0 = Outline, 1 = Files). The old
  `outlineVisible`/`fileTreeVisible` signals are removed. `OutlineVisible()`
  and `FileTreeVisible()` remain derivations (`sidebarVisible && tab == ...`)
  so existing callers/tests express the shown panel; `SidebarVisible()`,
  `SidebarTab()` and `ToggleSidebar()` expose the unified state.
- `sidebarView()` is the only child mounted for the sidebar slot:
  `ui.Column().Style(sidebarPane)` containing
  `ui.Tabs(a.sidebarTab, "Outline", "Files").Label("Sidebar")` and
  `ui.TabPanels(a.sidebarTab, a.outlineView, a.fileTreeView)`. The outline
  panel keeps `ui.Sidebar` with its `Outline` named tree, heading levels,
  click/keyboard scrolling and chosen-row behavior. The Files panel keeps
  `ui.Tree` labeled `Files`, filters, expansion, current-file highlight and
  open-via-host behavior.
- The outer pane supplies the 220 DIP width, surface, vertical layout and
  enter/exit motion. The tab strip and both panels each paint their own right
  border (and the tab strip its bottom hairline); this keeps the right border
  continuous and preserves the accessible outline tree's 220 DIP width, which
  a border on the outer container would reduce by 1 DIP. Panels fill the area
  below the tab strip (`Grow(1)`, `Width(Fill)`, `MinHeight(0)`).
- A `ui.Tabs` click writes `sidebarTab` directly. A mount `ui.Effect` notices
  the changed index (compared with the non-reactive `sidebarTabNotified`
  field) and runs `sidebarTabActivated`: leaving Outline clears
  `outlineChosen`/`outlinePressed` (so returning starts fresh), opening Files
  calls `ensureWorkspaceLoaded` once and reports preferences. Programmatic
  paths (`ToggleOutline`, `ToggleFileTree`, `showSidebarTab`,
  `SetPreferences`) update `sidebarTabNotified` themselves so the side effects
  and preference callback run once.
- `ToggleSidebar` toggles the sidebar on its remembered tab, returning focus
  to the editor on hide and clearing the outline choice only when the active
  panel is Outline. `ToggleOutline`/`ToggleFileTree` show the named tab (or
  hide when that tab is already the visible panel); the existing
  `Cmd/Ctrl+Shift+L`, `Cmd/Ctrl+Shift+E`, `Cmd+Ctrl+1` (macOS) and
  `Ctrl+Shift+1` shortcuts keep working as tab-targeted toggles.

### 2. One status Sidebar switch

- `statusBar()` builds one `Sidebar` `RoleButton` chip at the far left
  (`Checked(sidebarVisible)`, `KeepFocus`, `OnClick(ToggleSidebar)`) followed
  by the flexible spacer, caret position, hint/status and filename at the far
  right. The separate `Files` and `Outline` status buttons are removed.
- The chip keeps the button style from the 2026-12-23 ADR 0015 amendment
  (surface fill, 1 DIP border, radius 5, semibold 12 DIP text, pointer cursor,
  hover/pressed and accent checked states; renamed `sidebarToggle`).

### 3. View menu and shortcuts

- The custom `View` menu now lists:
  - `Toggle Sidebar` (`view.sidebar`, no accelerator) — toggles on the
    remembered tab;
  - `Toggle Outline` (`view.outline`, `CmdOrCtrl+Shift+L`) — shows or
    hides the Outline tab;
  - `Toggle Files` (`view.files`, `CmdOrCtrl+Shift+E`) — shows or hides the
    Files tab.
  - Existing Zoom In / Zoom Out / Actual Size / Toggle Full Screen entries
    and accelerators are unchanged.
- The shell keeps the matching `ui.Shortcut` and `handleShortcutKey` actions
  (`ToggleOutline`/`ToggleFileTree`), so standalone and bound windows behave
  the same.

### 4. Workspace menu carries the Files operations

- A top-level `Workspace` menu (placed after `View`, before `Window`)
  exposes the operations removed from the Files sidebar:
  - `Open Folder…` (`workspace.open-folder`);
  - separator;
  - `New File…` (`workspace.new-file`);
  - `New Folder…` (`workspace.new-folder`);
  - separator;
  - `Rename…` (`workspace.rename`);
  - `Delete…` (`workspace.delete`);
  - separator;
  - `Refresh` (`workspace.refresh`).
  Dialog-opening items use the ellipsis character, no accelerators are added
  (avoiding collisions with document roles, View switches, zoom or export),
  and dispatch through the existing per-window registry / UI thread
  (`withWindowApp`).
- `internal/shell` exports the menu-facing actions: `OpenFolder`,
  `NewFile`, `NewFolder`, `RenameSelected`, `DeleteSelected`;
  `RefreshWorkspace` remains the reload entry point. They reuse the existing
  workspace host, in-window prompts, path containment guards, native delete
  confirmation, status messages and tree refresh unchanged.
- `OpenFolder` reveals the Files tab only after a folder is chosen (cancel
  leaves the sidebar and workspace unchanged). `NewFile`, `NewFolder`,
  `RenameSelected` and `DeleteSelected` reveal the Files tab when a workspace
  is configured; `RefreshWorkspace` reveals it when a workspace is
  configured. `NewFile`/`NewFolder` still create in the selected tree entry's
  directory (or workspace root), rename/delete act on the selected tree entry,
  and all operations still report their existing status/error messages.
- The Files panel no longer renders `Open…`, `New File`, `New Folder`,
  `Rename`, `Delete`, `Refresh` or empty/error-state `Open Folder…` buttons.
  It shows the workspace basename, the empty/error note and the tree only.

### 5. Preferences and settings compatibility

- `shell.Preferences` replaces `OutlineVisible`/`FileTreeVisible` with
  `SidebarVisible bool` and `SidebarTab string` (`SidebarTabOutline =
  "outline"`, `SidebarTabFiles = "files"`; unknown/empty values normalize to
  Outline). `SetPreferences` applies them silently, loads/syncs the
  workspace as before and clears the outline choice when the outline is not
  the visible panel. `Preferences()` and `OnPreferencesChanged` report the
  unified fields; tab clicks, toggles and menu actions notify as before.
- `settings.Values` adds `sidebarVisible` and `sidebarTab` JSON fields.
  `OutlineVisible`/`FileTreeVisible` remain only as load-time legacy input:
  `Normalize` migrates any true legacy flag to visible=true with the file tree
  tab winning when both were true (matching the prior degenerate-preference
  rule), defaults to `sidebarTab: "outline"`, clears both legacy flags, and
  therefore new saves contain only the tabbed fields. The package still has
  no UI dependencies; root `preferences.go` maps the new fields and keeps
  atomic 0600 saves and cross-window broadcast.

## Consequences and limits

- The sidebar is still a single 220 DIP slot with no document tabs; a tab here
  means a sidebar panel, not a document tab. Future panels can be added to
  `ui.Tabs`/`ui.TabPanels` with a normalized tab id and preference value.
- Hiding the sidebar remembers the active tab (persisted in settings); the
  selected outline row remains session-only and is cleared when leaving or
  hiding the Outline panel. Workspace file operations remain permanent for
  delete (`os.RemoveAll`), with no trash, filesystem undo, watcher,
  multi-select, drag-to-tree or lazy loading; this list describes the
  2026-12-23 state (later amended by ADR 0049 for watcher/move/trash and by
  ADR 0053 for lazy root-and-expanded-folder loading; the eager depth-32
  snapshot is no longer used).
- Menu items are always enabled; invoking a Files operation without a workspace
  or selected entry keeps the existing status messages rather than showing a
  disabled menu state. `Rename…`/`Delete…` act on the tree's selected entry,
  not on the text editor selection; `Open Folder…`, workspaces and file
  operations still never edit the Markdown source.
- No new dependency, font or asset was added. MyGo beta.14 supplies all tab
  roles/behavior; native menu appearance, tab hover/focus, keyboard navigation
  and real dialogs still require the per-platform manual matrix.
- Real-window manual verification for this change has not been run; headless
  `ui.Tester` tests and inspected 900×700 renders cover the tab strip, panels,
  status chip and menu structure.

## Verification

- Headless shell tests:
  - `TestFileTreeShowsWorkspaceFiltersAndTabsWithoutButtons` — sidebar tab
    list labeled Sidebar, Files selected/Outline unselected, tree filtering and
    width, absence of all old sidebar action buttons and status Files/Outline
    switches, single checked Sidebar button, source unchanged.
  - `TestSidebarTabsSwitchAndStatusToggle` — CJK workspace/file names, tab
    clicks switch Outline/Files trees in place, status Sidebar hides/reopens on
    the remembered tab, toggle methods and shortcut semantics.
  - `TestSidebarTabClickReportsPreferencesAndClearsOutlineChoice` — tab click
    preference callbacks and outline chosen-row clearing across tabs.
  - `TestSidebarHiddenRemembersTabAndPreferences` — hidden tab persistence,
    callback sequence and unknown-tab normalization.
  - `TestWorkspaceActionsWithoutWorkspaceReportStatus` — exported menu actions
    without a workspace keep existing statuses and do not open the sidebar.
  - Updated `TestFileTreePromptValidationAndCreate`,
    `TestFileTreeRenameDeleteAndRefresh`,
    `TestFileTreeEmptyAndMissingWorkspaceStates` — menu-facing action methods
    drive prompts/create/rename/delete/refresh/open folder; New File reveals
    Files from Outline; Refresh reveals Files after hiding; cancel leaves state
    and workspace unchanged; no sidebar buttons.
  - `TestOutlineLayout`, `TestAccessibilityOutlineTree`,
    `TestOutlineToggle`, `TestOutlineStatusRowSurvivesNarrowWindow`,
    `TestStatusBarSidebarFirstFilenameLastAndButtonStyled`,
    `TestAccessibilityOutlineTree` — 220 DIP border/layout, accessible tabs,
    single Sidebar chip ordering/style/checked paint, narrow status row.
- Root menu tests:
  - `TestAppMenuTemplateRolesAndViewAccelerators` — View has Toggle Sidebar,
    Toggle Outline, Toggle Files and zoom/fullscreen entries; Workspace menu
    has Open Folder…, New File…, New Folder…, Rename…, Delete…, Refresh with
    Click handlers, no accelerators and no roles.
  - `TestAppMenuWorkspaceAndSidebarDispatch` — each new Workspace/View item
    dispatches to its injected action with the chosen window and remains safe
    with nil actions.
  - `TestApplicationMenuExpandsDocumentRoleMenus` — document role expansion and
    Save/Export placement remain intact alongside the custom menus.
- Settings/preferences tests: legacy JSON migration (outline only, file tree
  only, both flags with files priority, hidden tab, unknown tab), new fields
  round-trip, new saves omit legacy keys, root preference store mapping and
  headless app application.
- Executed from the repository root on 2026-12-23: `gofmt -l .` (no output); `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...`, `go vet ./...`, `go mod tidy -diff` (no diff) and `git diff --check` exit 0; `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` all 16 packages ok (root 0.621s, export 1.705s, shell 3.085s); `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` all 16 packages ok (root 7.190s, export 14.686s, shell 16.820s).
- Headless 900×700 renders were inspected for the Files and Outline tabs (MyGo tab strip/underline, 220 DIP pane with continuous border, CJK workspace/tree, Outline indentation, single accented `Sidebar` chip left and filename/path right, no sidebar buttons). Real-window tab/menu/pointer verification remains manual. Full results are recorded in `docs/TESTING.md`, `docs/PROJECT_STATE.md` and `docs/HANDOFF.md`.
