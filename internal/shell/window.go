package shell

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"

	"github.com/gelinpolin/paper/internal/i18n"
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
	// docTabScroll keeps every tab reachable when the strip is wider than the
	// window; the active tab is scrolled into view on tab changes.
	docTabScroll = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Grow(1), s.MinWidth(0),
		s.Height(s.Fill), s.Overflow(s.ScrollX))
	docTabList = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(2), s.NoShrink(true))
	docTab     = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(2),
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
	// docTabsMenuButton is the compact overflow menu listing every open tab.
	docTabsMenuButton = s.Of(s.FontSize(12), s.Padding(2, 8), s.Radius(4), s.NoShrink(true),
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

	onSelect  func(id int)
	onClose   func(id int)
	onNew     func()
	onReorder func(id, to int)

	// tabEls maps tab ids to their row elements for drag hit-testing and
	// scrolling the active tab into view.
	tabEls map[int]ui.Element
	// dragTab, dragStart, dragActive and dragTarget track a pointer drag of
	// one tab; the strip reorders on release without touching any document.
	dragTab    int
	dragStart  ui.Point
	dragActive bool
	dragTarget int

	// quick is the in-window Quick Open palette. quickItems provides the
	// candidate rows (open tabs and workspace files); quickChoose receives the
	// chosen item id. quickRev bumps when candidates change while it is open.
	quick       *command.State
	quickRev    *ui.Signal[uint64]
	quickItems  func() []QuickOpenItem
	quickChoose func(id string)

	// commands are the window-level document tab shortcuts for when focus is
	// outside a document editor.
	commands DocumentCommands

	// settings is the in-window preferences dialog. The window owns its open
	// state; the workbench supplies the current values and persists/applies
	// changes from the controls.
	settingsOpen      *ui.Signal[bool]
	settingsFont      *ui.Signal[float64]
	settingsFontText  *ui.Signal[string]
	settingsFontErr   *ui.Signal[string]
	settingsZoom      *ui.Signal[float64]
	settingsZoomText  *ui.Signal[string]
	settingsZoomErr   *ui.Signal[string]
	settingsTheme     *ui.Signal[string]
	settingsSidebar   *ui.Signal[bool]
	settingsWorkspace *ui.Signal[string]
	settingsSession   *ui.Signal[string]
	settingsLanguage  *ui.Signal[string]
	settingsLoad      func() SettingsValues
	settingsApply     func(SettingsValues)
	settingsSnapshot  SettingsValues

	// lang is the effective interface language (English or Chinese) and
	// langRev bumps when it changes so the active document view and the
	// Settings dialog rebuild their labels. The workbench/app preferences
	// remain the source of truth; SetLanguage mirrors them here.
	lang    string
	langRev *ui.Signal[uint64]

	// overlayRefocus remembers that a language change rebuilt the active
	// document view while an overlay (Settings or Quick Open) was open,
	// invalidating its saved focus-return target; closing the overlay then
	// focuses the new editor.
	overlayRefocus bool
	// settingsFocusLang asks the rebuilt Settings form to put the keyboard
	// back on the Language selector, whose element the rebuild replaced.
	settingsFocusLang bool
}

// NewDocumentWindow returns a tabbed document window whose callbacks receive
// the chosen/closed tab id; onNew has no tab id. Callbacks run for user
// actions on the tab strip; nil callbacks are safe.
func NewDocumentWindow(onSelect, onClose func(int), onNew func()) *Window {
	lang := i18n.Resolve(i18n.System)
	quick := command.NewState()
	quick.Label = i18n.T(lang, "Quick Open")
	quick.Placeholder = i18n.T(lang, "Search open tabs and workspace files")
	quick.EmptyText = i18n.T(lang, "No matching documents")
	quick.Width = 560
	quick.Height = 300
	return &Window{
		lang:              lang,
		langRev:           ui.NewSignal[uint64](0),
		tabs:              ui.NewSignalFunc[[]TabInfo](nil, slices.Equal),
		active:            ui.NewSignal(0),
		apps:              make(map[int]*App),
		tabEls:            make(map[int]ui.Element),
		quick:             quick,
		quickRev:          ui.NewSignal[uint64](0),
		onSelect:          onSelect,
		onClose:           onClose,
		onNew:             onNew,
		settingsOpen:      ui.NewSignal(false),
		settingsFont:      ui.NewSignal(float64(documentFontSize)),
		settingsFontText:  ui.NewSignal("16"),
		settingsFontErr:   ui.NewSignal(""),
		settingsZoom:      ui.NewSignal[float64](1),
		settingsZoomText:  ui.NewSignal("1"),
		settingsZoomErr:   ui.NewSignal(""),
		settingsTheme:     ui.NewSignal(ThemeSystem),
		settingsSidebar:   ui.NewSignal(false),
		settingsWorkspace: ui.NewSignal(""),
		settingsSession:   ui.NewSignal(""),
		settingsLanguage:  ui.NewSignal(i18n.System),
	}
}

// t translates a window-level user-interface message into the current
// interface language. It is safe to call in event handlers and bindings.
func (w *Window) t(key string) string {
	if w == nil {
		return i18n.T(i18n.English, key)
	}
	if w.langRev != nil {
		// Reading the revision lets Label/Text bindings built once follow a
		// live language change.
		w.langRev.Get()
	}
	return i18n.T(w.lang, key)
}

// tf formats a translated window-level message with fmt verbs.
func (w *Window) tf(format string, args ...any) string {
	if w == nil {
		return i18n.F(i18n.English, format, args...)
	}
	if w.langRev != nil {
		w.langRev.Get()
	}
	return i18n.F(w.lang, format, args...)
}

// RefreshSettingsContext reloads the Settings dialog's read-only Workspace
// and Session texts (and values) while it is open, after a language change
// changes their localization. It leaves a closed dialog alone.
func (w *Window) RefreshSettingsContext() {
	if w == nil || w.settingsOpen == nil || !w.settingsOpen.Peek() || w.settingsLoad == nil {
		return
	}
	w.loadSettings(w.settingsLoad())
}

// Language returns the window's effective interface language (English or
// Chinese).
func (w *Window) Language() string {
	if w == nil {
		return i18n.English
	}
	return w.lang
}

// SetLanguage applies the effective interface language to the window and its
// registered document apps. A change rebuilds the active document view and
// the Settings dialog labels on the next frame; document buffers, selections
// and undo history are untouched.
func (w *Window) SetLanguage(lang string) {
	if w == nil {
		return
	}
	lang = i18n.Resolve(lang)
	for _, app := range w.apps {
		if app != nil {
			app.setLanguage(lang)
		}
	}
	if w.lang == lang {
		return
	}
	w.lang = lang
	if w.SettingsVisible() {
		w.settingsFocusLang = true
	}
	if w.SettingsVisible() || (w.quick != nil && w.quick.Open.Peek()) {
		w.overlayRefocus = true
	}
	if w.quick != nil {
		w.quick.Label = w.t("Quick Open")
		w.quick.Placeholder = w.t("Search open tabs and workspace files")
		w.quick.EmptyText = w.t("No matching documents")
	}
	if w.langRev != nil {
		w.langRev.Set(w.langRev.Get() + 1)
	}
}

// SetTabReorder sets what runs when a tab is dragged to a new strip index.
func (w *Window) SetTabReorder(fn func(id, to int)) { w.onReorder = fn }

// SetQuickOpen installs the Quick Open item provider and choice callback.
func (w *Window) SetQuickOpen(items func() []QuickOpenItem, choose func(id string)) {
	w.quickItems = items
	w.quickChoose = choose
}

// SetDocumentCommands installs the window-level shortcut callbacks.
func (w *Window) SetDocumentCommands(c DocumentCommands) { w.commands = c }

// OpenQuickOpen shows the Quick Open palette; it is safe to call when already
// open or without a provider.
func (w *Window) OpenQuickOpen() { w.quick.Open.Set(true) }

// QuickOpenVisible reports whether the Quick Open palette is showing.
func (w *Window) QuickOpenVisible() bool { return w.quick.Open.Peek() }

// InvalidateQuickOpen tells the palette its provider's items changed.
func (w *Window) InvalidateQuickOpen() { w.quickRev.Set(w.quickRev.Peek() + 1) }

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
	delete(w.tabEls, id)
	if w.dragTab == id {
		w.dragTab, w.dragActive, w.dragTarget = 0, false, -1
	}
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
	w.bindShortcuts()
	ui.Column().Style(windowRoot).Children(func() {
		w.tabStrip()
		ui.Column().Style(windowBody).Children(func() {
			type tabViewKey struct {
				id   int
				lang uint64
			}
			ui.DynamicOn(func() tabViewKey {
				return tabViewKey{id: w.active.Get(), lang: w.langRev.Get()}
			}, func(k tabViewKey) {
				if app := w.apps[k.id]; app != nil {
					app.Mount()
				}
			})
		})
	})
	// Quick Open is a modal palette over the window; it never touches the
	// document buffers and closes on choose, Escape or a press outside. It
	// is rebuilt when the language changes so an already-open palette's
	// label and placeholder follow immediately.
	ui.DynamicOn(func() uint64 { return w.langRev.Get() }, func(_ uint64) {
		command.Palette(w.quick, w.quickCommandItems, w.chooseQuickOpen)
	})
	w.showSettings()
	// Closing a window-level overlay (Quick Open or Settings) releases the
	// Typewriter Mode guard; wake the apps so they recenter on the next frame
	// even when no source or selection changed.
	ui.Watch(func() bool { return w.quick.Open.Get() }, func(open, was bool) {
		w.wakeTypewriterAfterOverlay(open, was)
		w.refocusAfterOverlay(open, was)
	})
	ui.Watch(func() bool { return w.settingsOpen.Get() }, func(open, was bool) {
		w.wakeTypewriterAfterOverlay(open, was)
		w.refocusAfterOverlay(open, was)
	})
	// Keep the active tab reachable when the strip overflows.
	ui.Effect(func() {
		w.tabs.Get()
		w.active.Get()
		ui.Untrack(func() struct{} {
			w.keepActiveTabVisible()
			return struct{}{}
		})
	})
}

// wakeTypewriterAfterOverlay wakes the window's apps when Quick Open or the
// Settings dialog closes (open true -> false), so Typewriter Mode can recenter
// immediately after the overlay guard ends.
func (w *Window) wakeTypewriterAfterOverlay(open, was bool) {
	if !was || open {
		return
	}
	for _, app := range w.apps {
		app.wakeTypewriter()
	}
}

// refocusAfterOverlay gives the keyboard back to the active editor when a
// language change remounted the view while an overlay was open, so the
// overlay's saved focus target no longer exists.
func (w *Window) refocusAfterOverlay(open, was bool) {
	if !was || open || !w.overlayRefocus {
		return
	}
	w.overlayRefocus = false
	if app := w.apps[w.active.Peek()]; app != nil {
		app.focusEditor()
	}
}

func (w *Window) bindShortcuts() {
	ui.Shortcut(ui.Cmd, ui.KeyP, func() {
		if w.commands.QuickOpen != nil {
			w.commands.QuickOpen()
		}
	})
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyT, func() {
		if w.commands.ReopenClosedTab != nil {
			w.commands.ReopenClosedTab()
		}
	})
	ui.Shortcut(ui.Ctrl, ui.KeyTab, func() {
		if w.commands.NextTab != nil {
			w.commands.NextTab()
		}
	})
	ui.Shortcut(ui.Ctrl|ui.Shift, ui.KeyTab, func() {
		if w.commands.PreviousTab != nil {
			w.commands.PreviousTab()
		}
	})
	ui.Shortcut(ui.Cmd, ui.KeyComma, func() {
		if w.commands.OpenSettings != nil {
			w.commands.OpenSettings()
		} else {
			w.OpenSettings()
		}
	})
}

func (w *Window) quickCommandItems() []command.Item {
	// Reading the revision subscribes the palette to candidate changes while
	// it is open.
	w.quickRev.Get()
	if w.quickItems == nil {
		return nil
	}
	src := w.quickItems()
	out := make([]command.Item, 0, len(src))
	for _, it := range src {
		out = append(out, command.Item{
			ID:       it.ID,
			Title:    it.Title,
			Detail:   it.Detail,
			Keywords: it.Keywords,
			Disabled: it.Disabled,
		})
	}
	return out
}

func (w *Window) chooseQuickOpen(id string) {
	if w.quickChoose != nil {
		w.quickChoose(id)
	}
}

func (w *Window) tabStrip() {
	ui.Row().Style(docTabBar).Children(func() {
		ui.ScrollView().Style(docTabScroll).Children(func() {
			ui.Row().Style(docTabList).Role(ui.RoleTabList).Label(func() string { return w.t("Documents") }).Children(func() {
				ui.For(w.tabs, func(t TabInfo) int { return t.ID }, func(t TabInfo) {
					w.tabRow(t)
				})
			})
		})
		w.allTabsButton()
		ui.Box().Style(docTabNew).Role(ui.RoleButton).Label(func() string { return w.t("New Tab") }).
			KeepFocus().OnClick(func() {
			if w.onNew != nil {
				w.onNew()
			}
		}).Children(func() {
			ui.Icon(plusIcon).Style(s.Of(s.Width(13), s.Height(13)))
		})
	})
}

// allTabsButton opens a menu listing every open tab, including tabs scrolled
// out of the strip, so every document stays reachable.
func (w *Window) allTabsButton() {
	ui.DynamicOn(func() uint64 { return w.langRev.Get() }, func(_ uint64) {
		ui.PopoverMenuButton(w.t("All Tabs"), func(m *ui.Menu) {
			tabs := w.tabs.Peek()
			if len(tabs) == 0 {
				m.Item(w.t("No open documents")).Disabled(true)
				return
			}
			active := w.active.Peek()
			for _, t := range tabs {
				tab := t
				m.Item(tab.Title).Checked(active == tab.ID).OnClick(func() {
					if w.onSelect != nil {
						w.onSelect(tab.ID)
					}
				})
			}
		}).Style(docTabsMenuButton)
	})
}

func (w *Window) tabRow(t TabInfo) {
	id := t.ID
	row := ui.Row().Style(docTab).Role(ui.RoleTab).Label(t.Title).
		Checked(func() bool { return w.active.Get() == id })
	w.tabEls[id] = row
	row.Children(func() {
		show := ui.Box().Style(s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Grow(1), s.MinWidth(0))).
			Role(ui.RoleButton).Label(func() string { return w.tf("Show %s", t.Title) }).
			OnClick(func() {
				if w.onSelect != nil {
					w.onSelect(id)
				}
			}).
			OnPointer(func(ev ui.PointerEvent) { w.tabDragPointer(ev, id) })
		show.Children(func() {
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
		ui.Box().Style(docTabClose).Role(ui.RoleButton).Label(func() string { return w.tf("Close %s", t.Title) }).
			KeepFocus().OnClick(func() {
			if w.onClose != nil {
				w.onClose(id)
			}
		}).Children(func() {
			ui.Icon(closeIcon).Style(s.Of(s.Width(11), s.Height(11)))
		})
	})
}

// tabDragPointer reorders tabs with a pointer drag. A press on the tab title
// captures the pointer; after a small threshold the nearest tab under the
// pointer is the drop target and release reports it. Clicking still selects
// the tab when no drag starts.
func (w *Window) tabDragPointer(ev ui.PointerEvent, id int) {
	if ev.Button != 0 && ev.Kind != ui.PointerRelease && ev.Kind != ui.PointerCancel {
		return
	}
	switch ev.Kind {
	case ui.PointerPress:
		w.dragTab = id
		w.dragStart = ev.Window
		w.dragActive = false
		w.dragTarget = -1
	case ui.PointerMove:
		if w.dragTab != id {
			return
		}
		if !w.dragActive {
			dx, dy := ev.Window.X-w.dragStart.X, ev.Window.Y-w.dragStart.Y
			if dx*dx+dy*dy < 16 {
				return
			}
			w.dragActive = true
		}
		w.dragTarget = w.tabIndexAtX(ev.Window.X)
	case ui.PointerRelease:
		if w.dragTab != id {
			return
		}
		moved, target := w.dragActive, w.dragTarget
		w.dragTab, w.dragActive, w.dragTarget = 0, false, -1
		if moved && target >= 0 && w.onReorder != nil {
			w.onReorder(id, target)
		}
	case ui.PointerCancel:
		if w.dragTab == id {
			w.dragTab, w.dragActive, w.dragTarget = 0, false, -1
		}
	}
}

// tabIndexAtX returns the index of the tab whose row center is nearest x.
func (w *Window) tabIndexAtX(x float32) int {
	tabs := w.tabs.Peek()
	best, bestDist := -1, float32(0)
	for i, t := range tabs {
		el, ok := w.tabEls[t.ID]
		if !ok || !el.Valid() {
			continue
		}
		r := el.Bounds()
		d := x - (r.X + r.W/2)
		if d < 0 {
			d = -d
		}
		if best < 0 || d < bestDist {
			best, bestDist = i, d
		}
	}
	return best
}

// keepActiveTabVisible drops closed tabs from the element map and scrolls
// the active tab into the strip's viewport.
func (w *Window) keepActiveTabVisible() {
	tabs := w.tabs.Peek()
	live := make(map[int]bool, len(tabs))
	for _, t := range tabs {
		live[t.ID] = true
	}
	for id := range w.tabEls {
		if !live[id] {
			delete(w.tabEls, id)
		}
	}
	if el, ok := w.tabEls[w.active.Peek()]; ok && el.Valid() {
		el.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Center})
	}
}
