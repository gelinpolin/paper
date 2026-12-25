package shell

import (
	"errors"
	"log"
	"os"
	"path/filepath"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	work "github.com/gelinpolin/paper/internal/workspace"
)

// maxTreeDepth bounds how deep the file tree reads a workspace. Folders past
// it keep no children; the normal project tree is far shallower.
const maxTreeDepth = 32

var (
	// filePanel fills the area above the bottom sidebar tabs: the Files
	// header, the tree (rooted at the workspace folder) and the Add Folder
	// footer. The sidebar pane supplies the width, surface and motion.
	filePanel = s.Of(s.Direction(s.Vertical), s.Gap(0),
		s.Grow(1), s.Width(s.Fill), s.MinHeight(0),
		s.BorderWidth(0, 1, 0, 0), s.BorderColor(s.Palette.Border))
	treeHeader = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(2), s.NoShrink(true), s.Padding(6, 10, 4, 10))
	treeTitle  = s.Of(s.FontSize(15), s.FontWeight(s.Semibold), s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.TextColor(s.Palette.Text))
	iconButton = s.Of(s.Padding(4), s.Radius(4), s.Cursor(s.CursorPointer), s.NoShrink(true),
		s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)))
	iconGlyph    = s.Of(s.Width(16), s.Height(16))
	treeRule     = s.Of(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border), s.NoShrink(true))
	treeEmpty    = s.Of(s.Direction(s.Vertical), s.Align(s.Center), s.Gap(8), s.Padding(16, 8))
	treeHint     = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Wrap(true), s.TextAlign(s.Center))
	treeList     = s.Of(s.Grow(1), s.MinHeight(0), s.Width(s.Fill), s.Padding(4, 6))
	treeRow      = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(5), s.Grow(1), s.Width(s.Fill), s.MinWidth(0), s.Padding(4, 2), s.Radius(5))
	treeIcon     = s.Of(s.Width(15), s.Height(15), s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
	treeName     = s.Of(s.FontSize(13), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
	currentBadge = s.Of(s.Padding(1, 5), s.Radius(9), s.FontSize(10), s.FontWeight(s.Semibold),
		s.SingleLine(true), s.NoShrink(true),
		s.Background(s.LightDark(s.RGBA(34, 160, 90, 0.16), s.RGBA(90, 204, 133, 0.20))),
		s.TextColor(s.LightDark(s.RGBA(23, 122, 66, 1), s.RGBA(122, 217, 158, 1))))
	rowMore = s.Of(s.Padding(2), s.Radius(4), s.Cursor(s.CursorPointer), s.NoShrink(true),
		s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)))
	addFolderRow = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.NoShrink(true),
		s.Width(s.Fill), s.Padding(6, 12), s.Cursor(s.CursorPointer),
		s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)))
	addFolderText = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))

	promptPanel = s.Of(s.Width(360), s.Direction(s.Vertical), s.Gap(10), s.Padding(16),
		s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(8))
	promptHeading = s.Of(s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
	promptInput   = s.Of(s.Width(s.Fill))
	promptError   = s.Of(s.FontSize(12), s.TextColor(s.Palette.Danger), s.Wrap(true))
	promptRow     = s.Of(s.Direction(s.Horizontal), s.Justify(s.End), s.Gap(8))
)

// WorkspaceHost is the desktop integration the file tree needs: native folder
// selection, delete confirmation, and opening a Markdown file in the
// editor's document lifecycle. main implements it with MyGo; tests use
// fakes, so the shell never needs MyGo's app, dialogs or document package.
type WorkspaceHost interface {
	ChooseFolder() (string, error)
	ConfirmDelete(path, name string) bool
	OpenFile(path string)
}

// WorkspaceTrasher is the optional host capability that moves a workspace
// entry to a recoverable trash (the system Trash/Recycle Bin in production).
// Delete never falls back to permanent removal when the host lacks it.
type WorkspaceTrasher interface {
	TrashItem(path string) error
}

// WorkspaceRevealer is the optional host capability that selects an entry in
// the system file manager.
type WorkspaceRevealer interface {
	RevealItem(path string) error
}

// WorkspacePathCopier is the optional host capability that copies an entry's
// absolute path to the clipboard.
type WorkspacePathCopier interface {
	CopyPath(path string) error
}

// SetWorkspaceHost installs the file tree's host integration.
func (a *App) SetWorkspaceHost(h WorkspaceHost) { a.workspaceHost = h }

// SetOnWorkspaceEdit sets what runs after a successful workspace tree edit
// (new file/folder, rename, delete or refresh), so other tabs sharing the
// workspace can reload their own trees.
func (a *App) SetOnWorkspaceEdit(fn func()) { a.onWorkspaceEdit = fn }

// SetOnWorkspaceRename sets what runs after a successful Files-panel rename
// or move, with the old and new absolute paths, so open documents, recovery
// copies and their session entries follow the moved or renamed file or
// folder.
func (a *App) SetOnWorkspaceRename(fn func(oldPath, newPath string)) {
	a.onWorkspaceRename = fn
}

func (a *App) workspaceEdited() {
	if a.onWorkspaceEdit != nil {
		a.onWorkspaceEdit()
	}
}

// ReloadWorkspaceTree re-reads the configured workspace folder into this
// app's tree without changing status text, sidebar selection or preferences.
// It is used to keep sibling tabs in sync after another tab edits the tree.
func (a *App) ReloadWorkspaceTree() {
	if normalizePath(a.workspaceRoot.Peek()) == "" {
		return
	}
	a.loadWorkspace()
	a.syncCurrentFile(a.currentFile())
}

// RefreshWorkspaceTree re-reads the configured workspace after an external
// filesystem change reported by the workbench watcher. It preserves expansion
// state and a chosen row that still exists (clearing a vanished choice),
// expands the bound document's ancestors, and keeps the current-document
// highlight derived from host state. It never reveals the Files tab, edits
// status text, changes preferences or touches a document buffer.
func (a *App) RefreshWorkspaceTree() {
	root := normalizePath(a.workspaceRoot.Peek())
	if root == "" {
		return
	}
	a.loadWorkspace()
	chosen := normalizePath(a.treeChosen.Peek())
	if chosen != "" && findEntry(a.treeRoots, chosen) == nil {
		a.treeChosen.Set("")
	}
	if cur := a.currentFile(); cur != "" && withinRoot(root, cur) {
		a.expandAncestors(cur)
	}
}

// FileTreeVisible reports whether the Files tab is the shown sidebar panel.
func (a *App) FileTreeVisible() bool {
	return a.SidebarVisible() && a.sidebarTab.Peek() == sidebarTabFilesIndex
}

// ToggleFileTree shows the Files tab, or hides the sidebar when Files already
// is the shown panel.
func (a *App) ToggleFileTree() {
	if a.FileTreeVisible() {
		a.hideSidebar()
		return
	}
	a.showSidebarTab(sidebarTabFilesIndex)
}

// fileTreeView builds the Files tab panel: a Files header with new-file,
// new-folder and workspace actions, the collapsible tree rooted at the
// workspace folder with a current-file badge, and an Add Folder footer that
// opens or switches the workspace. The panel never edits the document source.
func (a *App) fileTreeView() {
	panel := ui.Column().Style(filePanel).ContextMenu(func(m *ui.Menu) { a.fileTreeBackgroundMenu(m) })
	panel.Children(func() {
		ui.Row().Style(treeHeader).Children(func() {
			ui.Text(a.t("Files")).Style(treeTitle)
			a.iconButton(a.t("New File"), filePlusIcon, a.NewFile)
			a.iconButton(a.t("New Folder"), folderPlusIcon, a.NewFolder)
			a.workspaceMoreButton(a.t("Workspace actions"))
		})
		ui.Box().Style(treeRule)
		ui.Show(func() bool { return a.workspaceRoot.Get() == "" && a.workspaceError.Get() == "" }, func() {
			ui.Column().Style(treeEmpty).Children(func() {
				ui.Text(a.t("Open a folder to browse files")).Style(treeHint)
			})
		})
		ui.Show(func() bool { return a.workspaceError.Get() != "" }, func() {
			ui.Column().Style(treeEmpty).Children(func() {
				ui.Text(func() string { return a.workspaceError.Get() }).Style(treeHint)
			})
		})
		ui.Show(func() bool {
			return a.workspaceRoot.Get() != "" && a.workspaceError.Get() == ""
		}, func() {
			ui.Tree(
				func() []work.Entry {
					a.treeVersion.Get()
					root := normalizePath(a.workspaceRoot.Get())
					if root == "" || a.workspaceError.Get() != "" {
						return nil
					}
					return []work.Entry{{
						Path:     root,
						Name:     a.workspaceTitle(),
						IsDir:    true,
						Children: a.treeRoots,
					}}
				},
				func(e work.Entry) string { return e.Path },
				func(e work.Entry) []work.Entry {
					if !e.IsDir {
						return nil
					}
					return e.Children
				},
				func(e work.Entry, r ui.TreeRow) { a.fileTreeRow(e, r) },
			).
				Expanded(a.treeExpanded).
				Select(a.treeChosen).
				RowLabel(func(e work.Entry) string { return e.Name }).
				OnActivate(func(e work.Entry) {
					if !e.IsDir {
						a.openEntry(e)
					}
				}).
				Indent(12).
				Style(treeList).
				Label(a.t("Files")).
				ContextMenu(func(m *ui.Menu) { a.fileTreeBackgroundMenu(m) })
		})
		ui.Box().Style(treeRule)
		ui.Box().Style(addFolderRow).Role(ui.RoleButton).Label(a.t("Add Folder")).
			OnClick(a.OpenFolder).Children(func() {
			ui.Icon(folderPlusIcon).Style(iconGlyph)
			ui.Text(a.t("Add Folder")).Style(addFolderText)
		})
	})
}

// iconButton is a compact icon-only action for the Files header.
func (a *App) iconButton(label string, icon *ui.SVG, fn func()) ui.Element {
	return ui.Box().Style(iconButton).Role(ui.RoleButton).Label(label).OnClick(fn).
		Children(func() {
			ui.Icon(icon).Style(iconGlyph)
		})
}

// workspaceMoreButton opens the workspace/file actions menu from an ellipsis
// icon, used in the Files header and on the workspace root row.
func (a *App) workspaceMoreButton(label string) ui.Element {
	return ui.Box().Style(iconButton).Role(ui.RoleButton).Label(label).
		PopoverMenuButton(func(m *ui.Menu) {
			m.Item(a.t("New File…")).OnClick(a.NewFile)
			m.Item(a.t("New Folder…")).OnClick(a.NewFolder)
			m.Separator()
			m.Item(a.t("Rename…")).OnClick(a.RenameSelected)
			m.Item(a.t("Move to…")).OnClick(a.MoveSelected)
			m.Item(a.t("Delete…")).Danger().OnClick(a.DeleteSelected)
			m.Separator()
			m.Item(a.t("Refresh")).OnClick(a.RefreshWorkspace)
			m.Item(a.t("Open Folder…")).OnClick(a.OpenFolder)
		}, ui.PopoverMenuButtonOptions{Placement: ui.Placement{Align: s.End}}).
		Children(func() {
			ui.Icon(ellipsisIcon).Style(iconGlyph)
		})
}

// workspaceTitle is the header's name: the workspace folder's base name, or
// "Files" before one is chosen.
func (a *App) workspaceTitle() string {
	root := a.workspaceRoot.Get()
	if root == "" {
		return a.t("Files")
	}
	if base := filepath.Base(root); base != "" && base != "." && base != string(filepath.Separator) {
		return base
	}
	return root
}

// treeDrag is the in-app drag value for a file or folder row moved within
// the tree; external OS file drops keep going to the window handler.
type treeDrag struct {
	path string
}

// fileTreeRow renders one entry: an icon, its name and, for the active
// document, a rounded highlight and a Current badge. The workspace root also
// carries an ellipsis workspace-actions button. A single pointer click
// toggles a folder or opens a Markdown file; the tree's arrow and keyboard
// keys still expand and collapse. Rows carry the context menu (also opened
// by the menu key or Shift+F10 on the chosen row), and non-root entries drag
// within the tree onto folder/root rows; nothing touches a document buffer.
func (a *App) fileTreeRow(e work.Entry, r ui.TreeRow) {
	entry := e
	isRoot := entry.IsDir && normalizePath(entry.Path) == normalizePath(a.workspaceRoot.Peek())
	el := r.Element()
	el.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind != ui.PointerRelease || ev.Button != 0 || ev.Clicks != 1 {
			return
		}
		// Clicks on the root row's ellipsis button open its menu; they must
		// not also toggle the workspace folder.
		if isRoot && ev.X >= r.Element().Size().Peek().Width-28 {
			return
		}
		a.activateTreeEntry(entry)
	})
	el.ContextMenu(func(m *ui.Menu) { a.fileTreeRowMenu(m, entry, isRoot) })
	if !isRoot {
		el.Drag(treeDrag{path: normalizePath(entry.Path)})
		el.OnDragging(func(on bool) {
			if !on {
				a.treeDropHover.Set("")
			}
		})
	}
	if entry.IsDir {
		el.OnDragOver(func(d treeDrag, over bool) { a.setTreeDropHover(entry.Path, over) })
		el.OnDrop(func(d treeDrag, at ui.Point) { a.dropTreeEntry(d, entry) })
	}
	ui.Row().Style(s.Of(treeRow, s.Dynamic(func() s.Attr {
		if a.isCurrentFile(entry.Path) {
			return s.Of(s.Background(s.Palette.SurfacePressed))
		}
		if entry.IsDir && a.treeDropHover.Peek() == normalizePath(entry.Path) {
			return s.Of(s.Background(s.Palette.SurfaceHover))
		}
		return s.Of()
	}))).Children(func() {
		icon := fileTextIcon
		if entry.IsDir {
			icon = folderIcon
		}
		ui.Icon(icon).Style(treeIcon)
		ui.Text(entry.Name).Style(s.Of(treeName, s.Dynamic(func() s.Attr {
			if a.isCurrentFile(entry.Path) {
				return s.Of(s.TextColor(s.Palette.Text), s.FontWeight(s.Semibold))
			}
			return s.Of(s.TextColor(s.Palette.Text))
		})))
		ui.Show(func() bool { return !entry.IsDir && a.isCurrentFile(entry.Path) }, func() {
			ui.Box().Style(currentBadge).Children(func() {
				ui.Text(a.t("Current"))
			})
		})
		if isRoot {
			ui.Box().Style(rowMore).Role(ui.RoleButton).Label(a.t("Workspace folder actions")).
				PopoverMenuButton(func(m *ui.Menu) {
					m.Item(a.t("New File…")).OnClick(a.NewFile)
					m.Item(a.t("New Folder…")).OnClick(a.NewFolder)
					m.Separator()
					m.Item(a.t("Refresh")).OnClick(a.RefreshWorkspace)
					m.Item(a.t("Open Folder…")).OnClick(a.OpenFolder)
				}, ui.PopoverMenuButtonOptions{Placement: ui.Placement{Align: s.End}}).
				Children(func() {
					ui.Icon(ellipsisIcon).Style(s.Of(s.Width(14), s.Height(14)))
				})
		}
	})
}

// treeMenuTarget describes what a file-tree context menu acts on: a clicked
// row, or the selection (or workspace root when nothing is selected) for the
// background/panel menu. It never changes document source or undo history.
type treeMenuTarget struct {
	entry    work.Entry
	hasEntry bool
	row      bool
	isRoot   bool
	newDir   string
}

// fileTreeRowMenu builds the context menu for one row; actions target that
// clicked row even when another row is currently selected.
func (a *App) fileTreeRowMenu(m *ui.Menu, entry work.Entry, isRoot bool) {
	t := treeMenuTarget{entry: entry, hasEntry: true, row: true, isRoot: isRoot}
	if entry.IsDir {
		t.newDir = normalizePath(entry.Path)
	}
	a.buildFileTreeMenu(m, t)
}

// fileTreeBackgroundMenu builds the panel/tree background menu. It acts on
// the selected entry when there is one, otherwise offers disabled actions
// with explanatory tooltips plus Open Folder… and New File…/New Folder… at
// the workspace root.
func (a *App) fileTreeBackgroundMenu(m *ui.Menu) {
	t := treeMenuTarget{}
	if sel := a.selectedEntry(); sel != nil {
		t.entry = *sel
		t.hasEntry = true
	}
	if root := normalizePath(a.workspaceRoot.Peek()); root != "" {
		if t.hasEntry && t.entry.IsDir {
			t.newDir = normalizePath(t.entry.Path)
		} else {
			t.newDir = a.selectedDirectory()
		}
	}
	a.buildFileTreeMenu(m, t)
}

// buildFileTreeMenu adds the applicable file-tree actions with disabled
// states for unavailable ones (no workspace, no selection, root row, or a
// host without trash/clipboard/file-manager support).
func (a *App) buildFileTreeMenu(m *ui.Menu, t treeMenuTarget) {
	root := normalizePath(a.workspaceRoot.Peek())
	hasWS := root != ""
	entryPath := ""
	if t.hasEntry {
		entryPath = normalizePath(t.entry.Path)
	}
	if t.hasEntry && !t.entry.IsDir {
		entry := t.entry
		m.Item(a.t("Open")).OnClick(func() { a.openEntry(entry) })
		m.Separator()
	}
	if !t.row || (t.hasEntry && t.entry.IsDir) {
		newDir := t.newDir
		canNew := hasWS && newDir != "" && withinRoot(root, newDir)
		tip := ""
		if !hasWS {
			tip = a.t("Open a folder first")
		}
		m.Item(a.t("New File…")).Disabled(!canNew).Tooltip(tip).OnClick(func() {
			if canNew {
				a.promptNewFileIn(newDir)
			}
		})
		m.Item(a.t("New Folder…")).Disabled(!canNew).Tooltip(tip).OnClick(func() {
			if canNew {
				a.promptNewFolderIn(newDir)
			}
		})
		m.Separator()
	}
	canManage := hasWS && t.hasEntry && !t.isRoot && entryPath != "" && entryPath != root
	manageTip := ""
	switch {
	case !hasWS:
		manageTip = a.t("Open a folder first")
	case !t.hasEntry:
		manageTip = a.t("Select a file or folder")
	case t.isRoot || entryPath == root:
		manageTip = a.t("The workspace folder cannot be modified")
	}
	entry := t.entry
	rename := m.Item(a.t("Rename…")).Disabled(!canManage).Tooltip(manageTip)
	if canManage {
		rename.OnClick(func() { a.promptRenameEntry(&entry) })
	}
	_, hasTrash := a.workspaceHost.(WorkspaceTrasher)
	deleteTip := manageTip
	if canManage && !hasTrash {
		deleteTip = a.t("Move to Trash is unavailable")
	}
	del := m.Item(a.t("Delete…")).Danger().Disabled(!canManage || !hasTrash).Tooltip(deleteTip)
	if canManage && hasTrash {
		del.OnClick(func() { a.deleteEntryAction(entry) })
	}
	move := m.Item(a.t("Move to…")).Disabled(!canManage).Tooltip(manageTip)
	if canManage {
		move.OnClick(func() { a.promptMoveEntry(&entry) })
	}
	m.Separator()

	_, canCopy := a.workspaceHost.(WorkspacePathCopier)
	_, canReveal := a.workspaceHost.(WorkspaceRevealer)
	hasPath := t.hasEntry && entryPath != ""
	pathTip := ""
	switch {
	case !hasWS:
		pathTip = a.t("Open a folder first")
	case !hasPath:
		pathTip = a.t("Select a file or folder")
	}
	copyTip := pathTip
	if copyTip == "" && !canCopy {
		copyTip = a.t("Clipboard unavailable")
	}
	copyItem := m.Item(a.t("Copy Path")).Disabled(!hasPath || !canCopy).Tooltip(copyTip)
	if hasPath && canCopy {
		copyItem.OnClick(func() { a.copyEntryPath(entryPath) })
	}
	revealTip := pathTip
	if revealTip == "" && !canReveal {
		revealTip = a.t("File manager unavailable")
	}
	revealItem := m.Item(a.t("Reveal in File Manager")).Disabled(!hasPath || !canReveal).Tooltip(revealTip)
	if hasPath && canReveal {
		revealItem.OnClick(func() { a.revealEntryPath(entryPath, entry.Name) })
	}
	refreshTip := ""
	if !hasWS {
		refreshTip = a.t("Open a folder first")
	}
	refresh := m.Item(a.t("Refresh")).Disabled(!hasWS).Tooltip(refreshTip)
	if hasWS {
		refresh.OnClick(a.RefreshWorkspace)
	}
	if t.isRoot || !t.row {
		m.Separator()
		m.Item(a.t("Open Folder…")).OnClick(a.OpenFolder)
	}
}

// setTreeDropHover records which folder row a tree drag is over, for the
// subtle drop-target highlight; leaving it clears only its own path.
func (a *App) setTreeDropHover(path string, over bool) {
	p := normalizePath(path)
	if over {
		a.treeDropHover.Set(p)
		return
	}
	if a.treeDropHover.Peek() == p {
		a.treeDropHover.Set("")
	}
}

// dropTreeEntry handles an in-tree drag dropped on a folder or root row.
func (a *App) dropTreeEntry(d treeDrag, target work.Entry) {
	a.treeDropHover.Set("")
	if !target.IsDir {
		return
	}
	if err := a.moveEntry(d.path, target.Path); err != nil {
		a.SetStatus(a.tf("Move failed: %s", err.Error()))
	}
}

// deleteEntryAction runs Delete for a specific context-menu row, reporting a
// failure in the status bar (the selected-row action reports through
// DeleteSelected's prompt path too).
func (a *App) deleteEntryAction(entry work.Entry) {
	if err := a.deleteEntry(entry.Path, entry.Name); err != nil {
		a.SetStatus(a.tf("Delete failed: %s", err.Error()))
	}
}

func (a *App) copyEntryPath(path string) {
	copier, ok := a.workspaceHost.(WorkspacePathCopier)
	if !ok {
		a.SetStatus(a.t("Copy path is unavailable"))
		return
	}
	if err := copier.CopyPath(path); err != nil {
		a.SetStatus(a.tf("Copy path failed: %s", err.Error()))
		return
	}
	a.SetStatus(a.t("Copied path"))
}

func (a *App) revealEntryPath(path, name string) {
	revealer, ok := a.workspaceHost.(WorkspaceRevealer)
	if !ok {
		a.SetStatus(a.t("Reveal is unavailable"))
		return
	}
	if err := revealer.RevealItem(path); err != nil {
		a.SetStatus(a.tf("Reveal failed: %s", err.Error()))
		return
	}
	a.SetStatus(a.tf("Revealed %s", name))
}

func (a *App) activateTreeEntry(e work.Entry) {
	if e.IsDir {
		a.treeExpanded.Toggle(e.Path)
		return
	}
	a.openEntry(e)
}

// openEntry asks the host to open or focus a Markdown file through the MyGo
// document lifecycle. It changes no buffer in this window.
func (a *App) openEntry(e work.Entry) {
	if e.IsDir {
		return
	}
	root := normalizePath(a.workspaceRoot.Peek())
	p := normalizePath(e.Path)
	if root == "" || !withinRoot(root, p) {
		a.SetStatus(a.t("Refusing to open a file outside the workspace"))
		return
	}
	if a.workspaceHost == nil {
		a.SetStatus(a.t("Opening files is unavailable"))
		return
	}
	a.workspaceHost.OpenFile(p)
	a.SetStatus(a.tf("Opening %s", e.Name))
}

// normalizePath returns an absolute, cleaned path for comparisons, or the
// cleaned path when it cannot be made absolute.
func normalizePath(p string) string {
	if p == "" {
		return ""
	}
	if abs, err := filepath.Abs(p); err == nil {
		return filepath.Clean(abs)
	}
	return filepath.Clean(p)
}

// withinRoot reports whether path is root or a descendant of it. It works on
// cleaned absolute paths and does not let ".." escape the root.
func withinRoot(root, path string) bool {
	root, path = normalizePath(root), normalizePath(path)
	if root == "" || path == "" {
		return false
	}
	rel, err := filepath.Rel(root, path)
	if err != nil || filepath.IsAbs(rel) {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}

// currentFile is the bound document's normalized path from host state. In
// standalone tests it falls back to the document's own path.
func (a *App) currentFile() string {
	p := a.hostState.Get().Path
	if p == "" && a.host == nil {
		p = a.doc.Path()
	}
	return normalizePath(p)
}

// isCurrentFile reports whether path is the bound document. It is a reactive
// binding when read inside a binding, so hostState changes redraw the row.
func (a *App) isCurrentFile(path string) bool {
	cur := a.currentFile()
	return cur != "" && normalizePath(path) == cur
}

// fileOutsideWorkspace reports whether the active document is saved inside a
// configured workspace folder. Untitled documents and no-workspace states do
// not count as outside; the status bar shows a persistent notice otherwise.
func (a *App) fileOutsideWorkspace() bool {
	root := normalizePath(a.workspaceRoot.Get())
	cur := a.currentFile()
	return root != "" && cur != "" && !withinRoot(root, cur)
}

// syncCurrentFile selects the bound file in the tree and expands its parent
// folders so the highlighted row is visible.
func (a *App) syncCurrentFile(path string) {
	root := normalizePath(a.workspaceRoot.Peek())
	cur := normalizePath(path)
	if root == "" || cur == "" || !withinRoot(root, cur) {
		return
	}
	if findEntry(a.treeRoots, cur) == nil {
		return
	}
	a.expandAncestors(cur)
	a.treeChosen.Set(cur)
}

func (a *App) expandAncestors(path string) {
	root := normalizePath(a.workspaceRoot.Peek())
	rel, err := filepath.Rel(root, normalizePath(path))
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
		return
	}
	dir := filepath.Dir(rel)
	if dir == "." || dir == "" {
		return
	}
	acc := root
	for _, part := range strings.Split(dir, string(filepath.Separator)) {
		if part == "" || part == "." || part == ".." {
			continue
		}
		acc = filepath.Join(acc, part)
		a.treeExpanded.Add(acc)
	}
}

func findEntry(entries []work.Entry, target string) *work.Entry {
	if target == "" {
		return nil
	}
	for i := range entries {
		if normalizePath(entries[i].Path) == target {
			return &entries[i]
		}
		if entries[i].IsDir && len(entries[i].Children) > 0 {
			if found := findEntry(entries[i].Children, target); found != nil {
				return found
			}
		}
	}
	return nil
}

func (a *App) selectedEntry() *work.Entry {
	target := normalizePath(a.treeChosen.Peek())
	if target == "" {
		return nil
	}
	return findEntry(a.treeRoots, target)
}

func (a *App) selectedDirectory() string {
	root := normalizePath(a.workspaceRoot.Peek())
	if root == "" {
		return ""
	}
	if sel := a.selectedEntry(); sel != nil {
		p := normalizePath(sel.Path)
		if withinRoot(root, p) {
			if sel.IsDir {
				return p
			}
			return filepath.Dir(p)
		}
	}
	return root
}

// workspaceErrorState is the structured cause of a workspace load error. It
// is stored separately from the localized display signal so a live language
// change can re-localize the Files-panel message without reloading the tree.
type workspaceErrorKind uint8

const (
	workspaceErrNone workspaceErrorKind = iota
	workspaceErrNotFound
	workspaceErrNotFolder
	workspaceErrOpen
	workspaceErrRead
)

type workspaceErrorState struct {
	kind   workspaceErrorKind
	detail string
}

// workspaceErrorTextFor localizes a workspace error state in the app's
// current language. The format keys stay literal here so catalog coverage
// sees them.
func (a *App) workspaceErrorTextFor(st workspaceErrorState) string {
	switch st.kind {
	case workspaceErrNotFound:
		return a.t("Folder not found")
	case workspaceErrNotFolder:
		return a.t("Not a folder")
	case workspaceErrOpen:
		return a.tf("Could not open folder: %s", st.detail)
	case workspaceErrRead:
		return a.tf("Could not read folder: %s", st.detail)
	}
	return ""
}

// workspaceErrorText is the localized text of the last workspace load error.
func (a *App) workspaceErrorText() string {
	return a.workspaceErrorTextFor(a.workspaceErr)
}

// loadWorkspace reads the workspace folder into the tree. A missing or
// unreadable folder leaves an empty error state rather than crashing the UI.
func (a *App) loadWorkspace() {
	root := normalizePath(a.workspaceRoot.Peek())
	var roots []work.Entry
	var werr workspaceErrorState
	if root == "" {
		roots = nil
	} else if info, err := os.Stat(root); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			werr = workspaceErrorState{kind: workspaceErrNotFound}
		} else {
			werr = workspaceErrorState{kind: workspaceErrOpen, detail: err.Error()}
		}
	} else if !info.IsDir() {
		werr = workspaceErrorState{kind: workspaceErrNotFolder}
	} else if entries, err := work.Tree(root, maxTreeDepth); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			werr = workspaceErrorState{kind: workspaceErrNotFound}
		} else {
			werr = workspaceErrorState{kind: workspaceErrRead, detail: err.Error()}
		}
	} else {
		roots = entries
	}
	if werr.kind != workspaceErrNone {
		a.treeExpanded.Clear()
		log.Printf("paper: workspace %s: %s", root, a.workspaceErrorTextFor(werr))
	}
	if root != "" && werr.kind == workspaceErrNone {
		// The synthetic root row is open by default so the workspace
		// contents are visible as soon as a folder is chosen or loaded.
		a.treeExpanded.Add(root)
	}
	a.treeRoots = roots
	a.workspaceErr = werr
	a.workspaceError.Set(a.workspaceErrorTextFor(werr))
	a.treeVersion.Set(a.treeVersion.Peek() + 1)
}

// OpenFolder shows the workspace host's folder picker and, when a folder is
// chosen, loads it and reveals the Files tab. Canceling leaves state and the
// sidebar as they were.
func (a *App) OpenFolder() { a.openFolderDialog() }

// RefreshWorkspace reloads the workspace tree from disk, reveals the Files
// tab when a workspace is configured, and reports any error in the status bar.
func (a *App) RefreshWorkspace() {
	if a.workspaceRoot.Peek() != "" {
		a.showSidebarTab(sidebarTabFilesIndex)
	}
	a.loadWorkspace()
	if errMsg := a.workspaceError.Peek(); errMsg != "" {
		a.SetStatus(errMsg)
		return
	}
	if root := a.workspaceRoot.Peek(); root != "" {
		a.SetStatus(a.tf("Refreshed %s", filepath.Base(root)))
	}
	a.workspaceEdited()
}

func (a *App) openFolderDialog() {
	if a.workspaceHost == nil {
		a.SetStatus(a.t("Open folder is unavailable"))
		return
	}
	dir, err := a.workspaceHost.ChooseFolder()
	if err != nil {
		log.Printf("paper: open folder: %v", err)
		a.SetStatus(a.tf("Open folder failed: %s", err.Error()))
		return
	}
	if strings.TrimSpace(dir) == "" {
		return
	}
	a.openWorkspace(dir)
	a.showSidebarTab(sidebarTabFilesIndex)
}

func (a *App) openWorkspace(dir string) {
	root := normalizePath(dir)
	if root == "" {
		return
	}
	a.workspaceRoot.Set(root)
	a.treeExpanded.Clear()
	a.loadWorkspace()
	if errMsg := a.workspaceError.Peek(); errMsg != "" {
		a.SetStatus(errMsg)
	} else {
		a.SetStatus(a.tf("Opened %s", filepath.Base(root)))
		a.syncCurrentFile(a.currentFile())
	}
	a.notifyPreferences()
}

// checkedWorkspacePath guards an operation to an existing workspace entry
// other than the workspace root itself.
func (a *App) checkedWorkspacePath(path string) (string, error) {
	root := normalizePath(a.workspaceRoot.Peek())
	if root == "" {
		return "", errors.New(a.t("open a folder first"))
	}
	p := normalizePath(path)
	if p == "" {
		return "", errors.New(a.t("no entry selected"))
	}
	if p == root {
		return "", errors.New(a.t("cannot modify the workspace folder itself"))
	}
	if !withinRoot(root, p) {
		return "", errors.New(a.t("path is outside the workspace"))
	}
	return p, nil
}

func (a *App) ensureWorkspaceDir(dir string) (string, error) {
	root := normalizePath(a.workspaceRoot.Peek())
	if root == "" {
		return "", errors.New(a.t("open a folder first"))
	}
	dir = normalizePath(dir)
	if dir == "" || !withinRoot(root, dir) {
		return "", errors.New(a.t("target folder is outside the workspace"))
	}
	info, err := os.Stat(dir)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", errors.New(a.t("target is not a folder"))
	}
	return dir, nil
}

type promptMode int

const (
	promptNone promptMode = iota
	promptNewFile
	promptNewFolder
	promptRename
	promptMove
)

// promptTitleText and promptConfirmText derive the fixed prompt labels from
// the mode in the current language, so an open prompt relabels on a live
// language switch instead of keeping a stored translated string.
func (a *App) promptTitleText() string {
	switch a.promptMode {
	case promptNewFile:
		return a.t("New File")
	case promptNewFolder:
		return a.t("New Folder")
	case promptRename:
		return a.t("Rename")
	case promptMove:
		return a.t("Move to Folder")
	}
	return ""
}

func (a *App) promptConfirmText() string {
	switch a.promptMode {
	case promptNewFile, promptNewFolder:
		return a.t("Create")
	case promptRename:
		return a.t("Rename")
	case promptMove:
		return a.t("Move")
	}
	return ""
}

// syncPromptLabels refreshes the prompt label signals from the mode.
func (a *App) syncPromptLabels() {
	if a.promptTitle != nil {
		a.promptTitle.Set(a.promptTitleText())
	}
	if a.promptConfirm != nil {
		a.promptConfirm.Set(a.promptConfirmText())
	}
}

func (a *App) openPrompt(mode promptMode, initial, target string) {
	a.promptMode = mode
	a.promptTarget = target
	a.promptError.Set("")
	a.syncPromptLabels()
	a.promptValue.Set(initial)
	a.promptOpen.Set(true)
}

func (a *App) cancelPrompt() {
	a.promptError.Set("")
	a.promptOpen.Set(false)
}

func (a *App) promptView(backdrop, panel ui.Element) {
	backdrop.Style(s.Of(s.Background(s.RGBA(0, 0, 0, 0.35))))
	panel.Style(promptPanel)
	panel.Children(func() {
		label, placeholder := a.t("Name"), a.t("Name")
		if a.promptMode == promptMove {
			label, placeholder = a.t("Folder"), a.t("Folder path relative to workspace")
		}
		ui.Text(func() string { return a.promptTitle.Get() }).Style(promptHeading)
		ui.TextInput(a.promptValue).
			Placeholder(placeholder).
			OnSubmit(a.confirmPrompt).
			OnTextKey(func(k ui.TextKey) bool {
				if k.Key == ui.KeyEscape {
					a.cancelPrompt()
					return true
				}
				return false
			}).
			Label(label).
			Style(promptInput)
		ui.Show(func() bool { return a.promptError.Get() != "" }, func() {
			ui.Text(func() string { return a.promptError.Get() }).Style(promptError)
		})
		ui.Row().Style(promptRow).Children(func() {
			ui.Button(a.t("Cancel")).OnClick(a.cancelPrompt)
			ui.Button(func() string { return a.promptConfirm.Get() }).OnClick(a.confirmPrompt)
		})
	})
}

func (a *App) promptFail(op string, err error) {
	if err == nil {
		return
	}
	log.Printf("paper: %s failed: %v", op, err)
	a.promptError.Set(a.t(err.Error()))
	a.SetStatus(a.tf("%s failed: %s", a.t(op), a.t(err.Error())))
}

// NewFile opens the in-window New File prompt for the selected tree entry's
// directory (or the workspace root) and reveals the Files tab.
func (a *App) NewFile() {
	if a.workspaceRoot.Peek() != "" {
		a.showSidebarTab(sidebarTabFilesIndex)
	}
	a.promptNewFile()
}

// NewFolder opens the New Folder prompt and reveals the Files tab.
func (a *App) NewFolder() {
	if a.workspaceRoot.Peek() != "" {
		a.showSidebarTab(sidebarTabFilesIndex)
	}
	a.promptNewFolder()
}

// RenameSelected opens the rename prompt for the selected tree entry and
// reveals the Files tab.
func (a *App) RenameSelected() {
	if a.workspaceRoot.Peek() != "" {
		a.showSidebarTab(sidebarTabFilesIndex)
	}
	a.promptRename()
}

// DeleteSelected confirms and moves the selected tree entry to the trash
// after revealing the Files tab.
func (a *App) DeleteSelected() {
	if a.workspaceRoot.Peek() != "" {
		a.showSidebarTab(sidebarTabFilesIndex)
	}
	a.promptDelete()
}

// MoveSelected opens the Move to Folder prompt for the selected tree entry
// and reveals the Files tab. It is the keyboard/menu alternative to dragging
// a row onto a folder.
func (a *App) MoveSelected() {
	if a.workspaceRoot.Peek() != "" {
		a.showSidebarTab(sidebarTabFilesIndex)
	}
	a.promptMove()
}

func (a *App) promptNewFile() { a.promptNewFileIn(a.selectedDirectory()) }

func (a *App) promptNewFileIn(dir string) {
	root := normalizePath(a.workspaceRoot.Peek())
	if root == "" {
		a.SetStatus(a.t("Open a folder first"))
		return
	}
	dir = normalizePath(dir)
	if dir == "" || !withinRoot(root, dir) {
		a.SetStatus(a.t("New File: target folder is outside the workspace"))
		return
	}
	a.openPrompt(promptNewFile, "", dir)
}

func (a *App) promptNewFolder() { a.promptNewFolderIn(a.selectedDirectory()) }

func (a *App) promptNewFolderIn(dir string) {
	root := normalizePath(a.workspaceRoot.Peek())
	if root == "" {
		a.SetStatus(a.t("Open a folder first"))
		return
	}
	dir = normalizePath(dir)
	if dir == "" || !withinRoot(root, dir) {
		a.SetStatus(a.t("New Folder: target folder is outside the workspace"))
		return
	}
	a.openPrompt(promptNewFolder, "", dir)
}

func (a *App) promptRename() { a.promptRenameEntry(a.selectedEntry()) }

func (a *App) promptRenameEntry(entry *work.Entry) {
	if entry == nil {
		a.SetStatus(a.t("Select a file or folder to rename"))
		return
	}
	if _, err := a.checkedWorkspacePath(entry.Path); err != nil {
		a.SetStatus(a.tf("Rename: %s", a.t(err.Error())))
		return
	}
	a.openPrompt(promptRename, entry.Name, normalizePath(entry.Path))
}

func (a *App) promptDelete() { a.promptDeleteEntry(a.selectedEntry()) }

func (a *App) promptDeleteEntry(entry *work.Entry) {
	if entry == nil {
		if a.workspaceRoot.Peek() == "" {
			a.SetStatus(a.t("Open a folder first"))
		} else {
			a.SetStatus(a.t("Select a file or folder to delete"))
		}
		return
	}
	if err := a.deleteEntry(entry.Path, entry.Name); err != nil {
		a.SetStatus(a.tf("Delete failed: %s", a.t(err.Error())))
	}
}

func (a *App) promptMove() { a.promptMoveEntry(a.selectedEntry()) }

func (a *App) promptMoveEntry(entry *work.Entry) {
	if entry == nil {
		if a.workspaceRoot.Peek() == "" {
			a.SetStatus(a.t("Open a folder first"))
		} else {
			a.SetStatus(a.t("Select a file or folder to move"))
		}
		return
	}
	if _, err := a.checkedWorkspacePath(entry.Path); err != nil {
		a.SetStatus(a.tf("Move: %s", a.t(err.Error())))
		return
	}
	root := normalizePath(a.workspaceRoot.Peek())
	initial := "."
	if rel, err := filepath.Rel(root, filepath.Dir(normalizePath(entry.Path))); err == nil && rel != "" && rel != "." && !strings.HasPrefix(rel, "..") {
		initial = filepath.ToSlash(rel)
	}
	a.openPrompt(promptMove, initial, normalizePath(entry.Path))
}

// confirmMovePrompt resolves the Move to Folder prompt's workspace-relative
// destination and moves the prompt target there.
func (a *App) confirmMovePrompt() {
	root := normalizePath(a.workspaceRoot.Peek())
	if root == "" {
		a.promptFail("Move", errors.New(a.t("open a folder first")))
		return
	}
	rel := strings.TrimSpace(a.promptValue.Get())
	if rel == "" {
		rel = "."
	}
	if filepath.IsAbs(rel) {
		a.promptFail("Move", errors.New(a.t("enter a folder relative to the workspace")))
		return
	}
	target := normalizePath(filepath.Join(root, filepath.FromSlash(rel)))
	if !withinRoot(root, target) {
		a.promptFail("Move", errors.New(a.t("target folder is outside the workspace")))
		return
	}
	if _, err := a.ensureWorkspaceDir(target); err != nil {
		a.promptFail("Move", err)
		return
	}
	if err := a.moveEntry(a.promptTarget, target); err != nil {
		a.promptFail("Move", err)
		return
	}
	a.promptOpen.Set(false)
}

func (a *App) confirmPrompt() {
	if a.promptMode == promptMove {
		a.confirmMovePrompt()
		return
	}
	name := strings.TrimSpace(a.promptValue.Get())
	if err := work.ValidateName(name); err != nil {
		a.promptFail("Name", err)
		return
	}
	switch a.promptMode {
	case promptNewFile:
		dir, err := a.ensureWorkspaceDir(a.promptTarget)
		var path string
		if err == nil {
			path, err = work.CreateMarkdownFile(dir, name, "")
		}
		if err != nil {
			a.promptFail("New File", err)
			return
		}
		a.promptOpen.Set(false)
		a.expandAncestors(path)
		a.loadWorkspace()
		a.treeChosen.Set(normalizePath(path))
		a.SetStatus(a.tf("Created %s", filepath.Base(path)))
		a.workspaceEdited()
		if a.workspaceHost != nil {
			a.workspaceHost.OpenFile(normalizePath(path))
		}
	case promptNewFolder:
		dir, err := a.ensureWorkspaceDir(a.promptTarget)
		var path string
		if err == nil {
			path, err = work.CreateFolder(dir, name)
		}
		if err != nil {
			a.promptFail("New Folder", err)
			return
		}
		a.promptOpen.Set(false)
		a.expandAncestors(path)
		a.loadWorkspace()
		a.treeChosen.Set(normalizePath(path))
		a.SetStatus(a.tf("Created folder %s", name))
		a.workspaceEdited()
	case promptRename:
		if err := a.renameEntry(a.promptTarget, name); err != nil {
			a.promptFail("Rename", err)
			return
		}
		a.promptOpen.Set(false)
	case promptNone:
		a.promptOpen.Set(false)
	}
}

func (a *App) renameEntry(oldPath, newName string) error {
	old, err := a.checkedWorkspacePath(oldPath)
	if err != nil {
		return err
	}
	info, err := os.Stat(old)
	if err != nil {
		return err
	}
	newName = strings.TrimSpace(newName)
	if err := work.ValidateName(newName); err != nil {
		return err
	}
	if !info.IsDir() {
		// Files-panel files are Markdown documents; keep that true so an open
		// tab's session path is restored on the next launch. Extensionless
		// names get .md like New File; other extensions are rejected clearly.
		switch {
		case filepath.Ext(newName) == "":
			newName += ".md"
		case !work.MarkdownExt(newName):
			return errors.New(a.t("Markdown file names must use .md or .markdown"))
		}
	}
	newPath, err := work.Rename(old, newName)
	if err != nil {
		return err
	}
	newPath = normalizePath(newPath)
	if chosen := normalizePath(a.treeChosen.Peek()); chosen != "" {
		if remapped, ok := remapEntryPath(old, newPath, chosen); ok {
			a.treeChosen.Set(remapped)
		}
	}
	a.expandAncestors(newPath)
	a.loadWorkspace()
	a.SetStatus(a.tf("Renamed to %s", filepath.Base(newPath)))
	if a.onWorkspaceRename != nil {
		a.onWorkspaceRename(old, newPath)
	}
	a.workspaceEdited()
	return nil
}

// remapEntryPath maps p when it is oldPath or a descendant of it to the
// corresponding path under newPath.
func remapEntryPath(oldPath, newPath, p string) (string, bool) {
	oldP, newP, cur := normalizePath(oldPath), normalizePath(newPath), normalizePath(p)
	if cur == "" {
		return "", false
	}
	if cur == oldP {
		return newP, true
	}
	prefix := oldP + string(filepath.Separator)
	if strings.HasPrefix(cur, prefix) {
		return filepath.Join(newP, strings.TrimPrefix(cur, prefix)), true
	}
	return "", false
}

// workspaceRelative shows p as a slash-separated path relative to the
// workspace root, falling back to its base name.
func (a *App) workspaceRelative(p string) string {
	root := normalizePath(a.workspaceRoot.Peek())
	if rel, err := filepath.Rel(root, normalizePath(p)); err == nil && rel != "" && !strings.HasPrefix(rel, "..") {
		return filepath.ToSlash(rel)
	}
	return filepath.Base(p)
}

// moveEntry moves path into targetDir inside the workspace through
// workspace.MoveInto (guarded containment, no overwrite, unique-name
// collision handling). The moved entry's chosen row, open tabs, recovery
// copies, session and watchers follow via onWorkspaceRename; sibling tabs
// reload through workspaceEdited. It edits no document buffer.
func (a *App) moveEntry(path, targetDir string) error {
	old, err := a.checkedWorkspacePath(path)
	if err != nil {
		return err
	}
	root := normalizePath(a.workspaceRoot.Peek())
	target, err := a.ensureWorkspaceDir(targetDir)
	if err != nil {
		return err
	}
	newPath, err := work.MoveInto(root, old, target)
	if err != nil {
		return err
	}
	newPath = normalizePath(newPath)
	if newPath == old {
		a.SetStatus(a.tf("Already in %s", filepath.Base(target)))
		return nil
	}
	if chosen := normalizePath(a.treeChosen.Peek()); chosen != "" {
		if remapped, ok := remapEntryPath(old, newPath, chosen); ok {
			a.treeChosen.Set(remapped)
		}
	}
	a.expandAncestors(newPath)
	a.loadWorkspace()
	a.SetStatus(a.tf("Moved to %s", a.workspaceRelative(newPath)))
	if a.onWorkspaceRename != nil {
		a.onWorkspaceRename(old, newPath)
	}
	a.workspaceEdited()
	return nil
}

func (a *App) deleteEntry(path, name string) error {
	p, err := a.checkedWorkspacePath(path)
	if err != nil {
		return err
	}
	if a.workspaceHost == nil {
		return errors.New(a.t("delete is unavailable"))
	}
	info, err := os.Lstat(p)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return errors.New(a.t("refusing to delete a symbolic link"))
	}
	trasher, ok := a.workspaceHost.(WorkspaceTrasher)
	if !ok {
		return errors.New(a.t("move to trash is unavailable"))
	}
	if !a.workspaceHost.ConfirmDelete(p, name) {
		return nil
	}
	if err := trasher.TrashItem(p); err != nil {
		return err
	}
	if chosen := normalizePath(a.treeChosen.Peek()); chosen != "" && withinRoot(p, chosen) {
		a.treeChosen.Set("")
	}
	a.treeExpanded.Delete(p)
	a.loadWorkspace()
	a.SetStatus(a.tf("Moved to Trash: %s", name))
	a.workspaceEdited()
	return nil
}
