package shell

// DocumentCommands are the window-level document tab actions the workbench
// wires into each document app so shortcuts work while the editor owns the
// keyboard. Nil callbacks are safe no-ops and leave the key to the editor.
type DocumentCommands struct {
	QuickOpen       func()
	NextTab         func()
	PreviousTab     func()
	ReopenClosedTab func()
	OpenSettings    func()
	// OverlayOpen reports whether a window-level overlay such as Quick Open
	// is showing, so editor modes can leave the viewport and caret alone.
	OverlayOpen func() bool
}

// QuickOpenItem is one selectable row of the Quick Open palette. ID must be
// unique and non-empty; Disabled rows stay visible but cannot be chosen.
type QuickOpenItem struct {
	ID       string
	Title    string
	Detail   string
	Keywords string
	Disabled bool
}

// SetDocumentCommands installs the window-level document tab actions this app
// invokes from handleShortcutKey.
func (a *App) SetDocumentCommands(c DocumentCommands) { a.docCommands = c }
