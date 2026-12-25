package shell

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SettingsValues is the snapshot the Settings dialog shows and reports back.
// The shell dialog edits appearance, typography, zoom and sidebar visibility;
// workspace and session are read-only context supplied by the desktop host.
type SettingsValues struct {
	FontSize       float32
	Theme          string
	Zoom           float32
	SidebarVisible bool
	SidebarTab     string
	Workspace      string
	Session        string
}

var (
	settingsPanel = s.Of(s.Width(430), s.MaxWidth(s.Percent(96)), s.MaxHeight(s.Percent(96)),
		s.MinHeight(0), s.Direction(s.Vertical), s.Gap(12))
	settingsTitle  = s.Of(s.FontSize(18), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text), s.NoShrink(true))
	settingsScroll = s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
	settingsForm   = s.Of(s.Width(s.Fill), s.MinWidth(0))
	settingsRow    = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6), s.MinWidth(0))
	settingsInput  = s.Of(s.Width(80), s.MinWidth(0))
	settingsRead   = s.Of(s.TextColor(s.Palette.TextMuted), s.Wrap(true))
	settingsFoot   = s.Of(s.Direction(s.Horizontal), s.Justify(s.End), s.Gap(8), s.NoShrink(true))
)

// SetSettings installs the callbacks that load the current preference values
// when the dialog opens and apply a changed snapshot. Nil callbacks leave the
// dialog disabled.
func (w *Window) SetSettings(load func() SettingsValues, apply func(SettingsValues)) {
	w.settingsLoad = load
	w.settingsApply = apply
}

// OpenSettings shows the Settings dialog after loading the current values.
func (w *Window) OpenSettings() {
	if w == nil || w.settingsOpen == nil || w.settingsOpen.Peek() {
		return
	}
	// Flush and leave an active table cell before the modal opens, returning
	// the keyboard to the editor. The dialog then records the editor as the
	// focus to restore on close, and rebuilding blocks while typing in the
	// dialog cannot recreate or refocus the cell.
	if app := w.apps[w.active.Peek()]; app != nil && app.cell != nil {
		app.endCell(true)
	}
	var v SettingsValues
	if w.settingsLoad != nil {
		v = w.settingsLoad()
	}
	w.loadSettings(v)
	w.settingsOpen.Set(true)
}

// SettingsVisible reports whether the Settings dialog is showing.
func (w *Window) SettingsVisible() bool {
	return w != nil && w.settingsOpen != nil && w.settingsOpen.Peek()
}

func (w *Window) loadSettings(v SettingsValues) {
	v.FontSize = clampFontSize(v.FontSize)
	v.Theme = normalizeTheme(v.Theme)
	v.Zoom = clampZoom(v.Zoom)
	v.SidebarTab = normalizeSidebarTab(v.SidebarTab)
	w.settingsSnapshot = v
	w.settingsFont.Set(float64(v.FontSize))
	w.settingsFontText.Set(formatSettingNumber(float64(v.FontSize)))
	w.settingsFontErr.Set("")
	w.settingsZoom.Set(float64(v.Zoom))
	w.settingsZoomText.Set(formatSettingNumber(float64(v.Zoom)))
	w.settingsZoomErr.Set("")
	w.settingsTheme.Set(v.Theme)
	w.settingsSidebar.Set(v.SidebarVisible)
	w.settingsWorkspace.Set(v.Workspace)
	w.settingsSession.Set(v.Session)
}

func formatSettingNumber(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return ""
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func roundSetting(v float64) float64 {
	return math.Round(v*100) / 100
}

func (w *Window) settingsCurrent() SettingsValues {
	v := w.settingsSnapshot
	v.FontSize = clampFontSize(float32(w.settingsFont.Peek()))
	v.Theme = normalizeTheme(w.settingsTheme.Peek())
	v.Zoom = clampZoom(float32(w.settingsZoom.Peek()))
	v.SidebarVisible = w.settingsSidebar.Peek()
	return v
}

// commitSettings reports a changed snapshot to the host. It runs on user
// edits only; loading the dialog sets the snapshot first so the initial
// watcher runs report nothing.
func (w *Window) commitSettings() {
	if w.settingsApply == nil {
		return
	}
	v := w.settingsCurrent()
	if v == w.settingsSnapshot {
		return
	}
	w.settingsSnapshot = v
	w.settingsApply(v)
}

func (w *Window) setFontValue(v float64) {
	v = float64(clampFontSize(float32(v)))
	w.settingsFontErr.Set("")
	w.settingsFont.Set(v)
	w.settingsFontText.Set(formatSettingNumber(v))
	w.commitSettings()
}

func (w *Window) fontTextChanged(text string) {
	v, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || v < float64(minBodyFontSize) || v > float64(maxBodyFontSize) {
		w.settingsFontErr.Set(fmt.Sprintf("Enter a number from %g to %g.", minBodyFontSize, maxBodyFontSize))
		return
	}
	w.settingsFontErr.Set("")
	if v != w.settingsFont.Peek() {
		w.settingsFont.Set(v)
		w.commitSettings()
	}
}

func (w *Window) stepFont(delta float64) {
	cur := w.settingsFont.Peek()
	w.setFontValue(clampFloat(cur+delta, float64(minBodyFontSize), float64(maxBodyFontSize)))
}

func (w *Window) setZoomValue(v float64) {
	v = float64(clampZoom(float32(v)))
	w.settingsZoomErr.Set("")
	w.settingsZoom.Set(v)
	w.settingsZoomText.Set(formatSettingNumber(v))
	w.commitSettings()
}

func (w *Window) zoomTextChanged(text string) {
	v, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || v < float64(zoomMin) || v > float64(zoomMax) {
		w.settingsZoomErr.Set(fmt.Sprintf("Enter a number from %g to %g.", zoomMin, zoomMax))
		return
	}
	w.settingsZoomErr.Set("")
	if v != w.settingsZoom.Peek() {
		w.settingsZoom.Set(v)
		w.commitSettings()
	}
}

func (w *Window) stepZoom(delta float64) {
	cur := w.settingsZoom.Peek()
	w.setZoomValue(roundSetting(clampFloat(cur+delta, float64(zoomMin), float64(zoomMax))))
}

func clampFloat(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func settingsThemeName(theme string) string {
	switch normalizeTheme(theme) {
	case ThemeLight:
		return "Light"
	case ThemeDark:
		return "Dark"
	default:
		return "System"
	}
}

// showSettings mounts the modal Settings dialog. ui.Dialog supplies the modal
// backdrop, dialog role, keyboard focus trap, Tab cycling, Escape/backdrop
// dismissal and focus restoration; the controls edit preferences only and
// never touch document buffers.
func (w *Window) showSettings() {
	ui.Dialog(w.settingsOpen, func(panel ui.Element) {
		panel.Label("Settings").Style(settingsPanel)
		ui.Text("Settings").Style(settingsTitle)
		// The form scrolls while the title and Close footer stay pinned, so
		// every control remains reachable at 2x/3x zoom and in short windows.
		ui.ScrollView().Style(settingsScroll).Children(func() {
			ui.Form(func() {
				ui.Field("Appearance", func() {
					ui.SelectNamed(w.settingsTheme, []string{ThemeSystem, ThemeLight, ThemeDark}, settingsThemeName).
						Label("Appearance")
				}).Description("Follow the desktop, or force light or dark.")

				ui.Field("Body font size", func() {
					ui.Row().Style(settingsRow).Children(func() {
						ui.TextInput(w.settingsFontText).Label("Body font size").Style(settingsInput)
						ui.Button("−").Label("Decrease body font size").OnClick(func() { w.stepFont(-1) })
						ui.Button("+").Label("Increase body font size").OnClick(func() { w.stepFont(1) })
					})
				}).Description("10 to 32 DIPs. Headings, inline faces, code, tables, math and images scale with it.").
					Error(w.settingsFontErr)

				ui.Field("Zoom", func() {
					ui.Row().Style(settingsRow).Children(func() {
						ui.TextInput(w.settingsZoomText).Label("Zoom").Style(settingsInput)
						ui.Button("−").Label("Decrease zoom").OnClick(func() { w.stepZoom(-0.05) })
						ui.Button("+").Label("Increase zoom").OnClick(func() { w.stepZoom(0.05) })
					})
				}).Description("0.5 to 3.0; 1 is actual size.").Error(w.settingsZoomErr)

				ui.Field("Sidebar", func() {
					ui.Switch(w.settingsSidebar, "Show sidebar")
				}).Description("Show or hide the Outline and Files sidebar.")

				ui.Field("Workspace", func() {
					ui.Text(func() string {
						if p := strings.TrimSpace(w.settingsWorkspace.Get()); p != "" {
							return p
						}
						return "No workspace folder"
					}).Style(settingsRead)
				})

				ui.Field("Session", func() {
					ui.Text(func() string {
						if s := strings.TrimSpace(w.settingsSession.Get()); s != "" {
							return s
						}
						return "No session information"
					}).Style(settingsRead)
				})
			}).Style(settingsForm)
		})
		ui.Row().Style(settingsFoot).Children(func() {
			ui.Button("Close").OnClick(func() { w.settingsOpen.Set(false) })
		})

		ui.Watch(w.settingsFontText.Get, func(text, _ string) { w.fontTextChanged(text) })
		ui.Watch(w.settingsZoomText.Get, func(text, _ string) { w.zoomTextChanged(text) })
		ui.Watch(w.settingsTheme.Get, func(theme, _ string) {
			if normalizeTheme(theme) != w.settingsTheme.Peek() {
				w.settingsTheme.Set(normalizeTheme(theme))
				return
			}
			w.commitSettings()
		})
		ui.Watch(w.settingsSidebar.Get, func(_, _ bool) { w.commitSettings() })
	})
}
