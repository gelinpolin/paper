package shell

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TabInfo is one document tab shown in the window's tab strip.
type TabInfo struct {
	ID     int
	Title  string
	Edited bool
}

var (
	windowRoot = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0), s.MinWidth(0),
		s.Direction(s.Vertical), s.Background(s.Palette.Background))
	windowBody = s.Of(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.MinWidth(0), s.Direction(s.Vertical))
	docTabBar  = s.Of(s.Direction(s.Horizontal), s.Align(s.Stretch), s.Width(s.Fill),
		s.Height(34), s.NoShrink(true), s.Padding(4, 6, 0, 6), s.Gap(2),
		s.Background(s.Palette.Surface),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border))
	docTab = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(2),
		s.Padding(2, 4, 2, 4), s.Radius(5), s.MinWidth(0), s.NoShrink(true),
		s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
		s.Checked(s.Background(s.Palette.Background), s.TextColor(s.Palette.Text)))
	docTabTitle = s.Of(s.FontSize(12), s.SingleLine(true), s.MaxWidth(180), s.Padding(2, 4))
	// Close and new-tab buttons are square, centered hit targets so their
	// icons share one vertical center with the tab title text.
	docTabClose = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center),
		s.Width(22), s.Height(22), s.Padding(0), s.Radius(4),
		s.Cursor(s.CursorPointer), s.NoShrink(true),
		s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfacePressed), s.TextColor(s.Palette.Text)))
	docTabNew = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center),
		s.Width(24), s.Height(24), s.Padding(0), s.Radius(4),
		s.Cursor(s.CursorPointer), s.NoShrink(true),
		s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)))
)

// Window is the single application window's UI: a row of document tabs above
// the active document's shell.App. One App is mounted at a time and retains
// its document, undo history and signals when another tab is shown.
type Window struct {
	tabs   *ui.Signal[[]TabInfo]
	active *ui.Signal[int]
	apps   map[int]*App

	onSelect func(id int)
	onClose  func(id int)
	onNew    func()
}

// NewDocumentWindow returns a tabbed document window whose callbacks receive
// the chosen/closed tab id; onNew has no tab id. Callbacks run for user
// actions on the tab strip; nil callbacks are safe.
func NewDocumentWindow(onSelect, onClose func(int), onNew func()) *Window {
	return &Window{
		tabs:     ui.NewSignalFunc[[]TabInfo](nil, slices.Equal),
		active:   ui.NewSignal(0),
		apps:     make(map[int]*App),
		onSelect: onSelect,
		onClose:  onClose,
		onNew:    onNew,
	}
}

// Register adds or replaces app for tab id.
func (w *Window) Register(id int, app *App) {
	if id <= 0 || app == nil {
		return
	}
	w.apps[id] = app
}

// Unregister drops a tab's app after its tab was closed.
func (w *Window) Unregister(id int) {
	delete(w.apps, id)
}

// SetTabs updates the tab strip and the active document. Register the active
// tab's app before calling it.
func (w *Window) SetTabs(tabs []TabInfo, activeID int) {
	w.tabs.Set(tabs)
	w.active.Set(activeID)
}

// ActiveTab returns the active tab id.
func (w *Window) ActiveTab() int { return w.active.Peek() }

// SetActive switches the visible document to id, keeping the tab list.
func (w *Window) SetActive(id int) { w.active.Set(id) }

// Mount builds the window content. It runs once from the window's Content
// view; the active tab branch remounts as the active id changes.
func (w *Window) Mount() {
	ui.Column().Style(windowRoot).Children(func() {
		w.tabStrip()
		ui.Column().Style(windowBody).Children(func() {
			ui.DynamicOn(func() int { return w.active.Get() }, func(id int) {
				if app := w.apps[id]; app != nil {
					app.Mount()
				}
			})
		})
	})
}

func (w *Window) tabStrip() {
	ui.Row().Style(docTabBar).Role(ui.RoleTabList).Label("Documents").Children(func() {
		ui.For(w.tabs, func(t TabInfo) int { return t.ID }, func(t TabInfo) {
			w.tabRow(t)
		})
		ui.Box().Style(docTabNew).Role(ui.RoleButton).Label("New Tab").
			KeepFocus().OnClick(func() {
			if w.onNew != nil {
				w.onNew()
			}
		}).Children(func() {
			ui.Icon(plusIcon).Style(s.Of(s.Width(13), s.Height(13)))
		})
	})
}

func (w *Window) tabRow(t TabInfo) {
	id := t.ID
	ui.Row().Style(docTab).Role(ui.RoleTab).Label(t.Title).
		Checked(func() bool { return w.active.Get() == id }).
		Children(func() {
			ui.Box().Style(s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Grow(1), s.MinWidth(0))).
				Role(ui.RoleButton).Label("Show " + t.Title).
				OnClick(func() {
					if w.onSelect != nil {
						w.onSelect(id)
					}
				}).Children(func() {
				title := t.Title
				if t.Edited {
					title += " •"
				}
				ui.Text(title).Style(s.Of(docTabTitle, s.Dynamic(func() s.Attr {
					if w.active.Get() == id {
						return s.Of(s.TextColor(s.Palette.Text), s.FontWeight(s.Semibold))
					}
					return s.Of(s.TextColor(s.Palette.TextMuted))
				})))
			})
			ui.Box().Style(docTabClose).Role(ui.RoleButton).Label("Close " + t.Title).
				KeepFocus().OnClick(func() {
				if w.onClose != nil {
					w.onClose(id)
				}
			}).Children(func() {
				ui.Icon(closeIcon).Style(s.Of(s.Width(11), s.Height(11)))
			})
		})
}
