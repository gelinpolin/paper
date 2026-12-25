package shell

import (
	"errors"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// ErrSaveCanceled reports that a save was abandoned in a dialog or prompt.
var ErrSaveCanceled = errors.New("save canceled")

// FileState is the file lifecycle state a FileHost reports. It is the
// information the shell shows; main's tabDocumentHost reports workbench tab
// state as this type so the shell stays independent of MyGo.
type FileState struct {
	Name     string
	Path     string
	Edited   bool
	ReadOnly bool
	Conflict bool
	Deleted  bool
}

// FileHost is the file lifecycle behind a bound editor: main's per-tab
// workbench host in production, a fake in tests. It receives the authoritative
// buffer snapshot on edits and performs saving.
type FileHost interface {
	SetSnapshot(editor.Snapshot)
	Save() error
	State() FileState
}

// Bind connects the app to host. The host already holds the content the
// window opened with, so the current buffer version counts as pushed.
func (a *App) Bind(host FileHost) {
	a.host = host
	a.pushed = true
	a.pushedVersion = a.doc.Version()
	a.UpdateFileState(host.State())
}

// FlushPending commits an active table cell's typed text and pushes the
// current buffer snapshot to the bound host. It is synchronous so a menu Save,
// window close or quit sees edits that a deferred UI effect has not committed
// yet. It is a no-op on an unbound app apart from flushing the cell.
func (a *App) FlushPending() {
	a.flushCell()
	a.pushSnapshot()
}

// pushSnapshot sends the current buffer snapshot to the host when the source
// version changed since the last push. Selection changes and repeated
// Apply frames push nothing.
func (a *App) pushSnapshot() {
	if a.host == nil {
		return
	}
	v := a.doc.Version()
	if a.pushed && a.pushedVersion == v {
		return
	}
	a.pushed = true
	a.pushedVersion = v
	a.host.SetSnapshot(a.doc.Buffer().Snapshot())
}

// UpdateFileState applies a host's document state to the shell: the status
// bar filename and dirty mark, the document path used by relative images and
// links, and the buffer's saved marker.
func (a *App) UpdateFileState(st FileState) {
	pathChanged := st.Path != a.doc.Path()
	if pathChanged {
		a.doc.SetPath(st.Path)
	}
	if !st.Edited {
		a.doc.MarkSaved()
	}
	a.hostState.Set(st)
	a.syncCurrentFile(st.Path)
	if pathChanged && a.mounted {
		// Relative images and links resolve against the new path.
		a.Apply()
		a.editor.Relayout()
	}
}

// Reload replaces the buffer with snap's exact bytes after the host reloaded
// the file, dropping transient table UI state. Undo history resets.
func (a *App) Reload(snap editor.Snapshot) {
	// Drop the active cell without flushing its old text into the reloaded
	// source, and drop the table selection.
	if a.cell != nil {
		a.cell = nil
		a.cellState = nil
		a.cellRuns = nil
		a.cellView = ui.Element{}
		a.cellFocusPending = false
		a.cellSeq++
		a.cellWritten = ""
		a.cellEpoch.Set(a.cellSeq)
	}
	a.tableSel = nil
	a.tablePress = nil
	a.tableGesture = false
	a.tableDrag = tableDragState{}
	a.hoverCellSet = false
	// Line-keyed table presentation belonged to the old source.
	clear(a.tableScroll)
	clear(a.tableExpanded)
	clear(a.tableWidths)
	a.doc.ResetSnapshot(snap)
	a.pushed = true
	a.pushedVersion = a.doc.Version()
	a.Apply()
	if a.mounted {
		a.editor.Relayout()
		a.editor.Focus()
	}
}

// fileStateNotice is the warning the status bar shows for a bound document
// whose file needs care; empty when the file is normal.
func fileStateNotice(st FileState) string {
	switch {
	case st.Conflict:
		return "File changed on disk — Save asks or use File > Revert"
	case st.Deleted:
		return "File deleted on disk — Save writes it again"
	case st.ReadOnly:
		return "Read-only file — Save asks for another file"
	}
	return ""
}

// fileStateNotice is the status-bar notice in the app's interface language.
func (a *App) fileStateNotice(st FileState) string {
	switch {
	case st.Conflict:
		return a.t("File changed on disk — Save asks or use File > Revert")
	case st.Deleted:
		return a.t("File deleted on disk — Save writes it again")
	case st.ReadOnly:
		return a.t("Read-only file — Save asks for another file")
	}
	return ""
}
