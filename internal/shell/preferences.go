package shell

import (
	"math"
	"strings"

	"github.com/gelinpolin/paper/internal/i18n"
	apptheme "github.com/gelinpolin/paper/internal/theme"
)

// Sidebar tab identifiers shared with the settings store, menu and tests.
const (
	SidebarTabOutline = "outline"
	SidebarTabFiles   = "files"
)

// Appearance preferences shared with the settings package and desktop host.
// ThemeSystem follows the desktop's light or dark appearance; ThemeLight and
// ThemeDark force one; the named constants select common coding palettes.
const (
	ThemeSystem          = apptheme.System
	ThemeLight           = apptheme.Light
	ThemeDark            = apptheme.Dark
	ThemeGitHubLight     = apptheme.GitHubLight
	ThemeGitHubDark      = apptheme.GitHubDark
	ThemeOneDark         = apptheme.OneDark
	ThemeDracula         = apptheme.Dracula
	ThemeNord            = apptheme.Nord
	ThemeSolarizedLight  = apptheme.SolarizedLight
	ThemeSolarizedDark   = apptheme.SolarizedDark
	ThemeMonokai         = apptheme.Monokai
	ThemeTokyoNight      = apptheme.TokyoNight
	ThemeCatppuccinMocha = apptheme.CatppuccinMocha
)

const (
	minBodyFontSize float32 = 10
	maxBodyFontSize float32 = 32
)

// sidebar tab indices match the selected signal of ui.Tabs.
const (
	sidebarTabOutlineIndex = iota
	sidebarTabFilesIndex
	sidebarTabCount
)

// Preferences are the view preferences shared across document windows and
// persisted by the desktop host. The shell applies them and reports user
// changes through OnPreferencesChanged; it does not read or write settings
// files itself.
type Preferences struct {
	// Workspace is the folder shown in the File Tree sidebar, or "" for none.
	Workspace string
	// SidebarVisible reports whether the tabbed sidebar is open, on SidebarTab.
	SidebarVisible bool
	// SidebarTab names the open tab: SidebarTabOutline or SidebarTabFiles.
	SidebarTab string
	// SidebarWidth is the sidebar pane width in DIPs, clamped to 140..480;
	// zero is the default 220 when applied as a full Preferences snapshot.
	SidebarWidth float32
	// Zoom is the window content zoom, 1 for actual size, clamped to 0.5..3.
	Zoom float32
	// FontSize is the document body size in DIPs, clamped to 10..32; 0 is the
	// default 16 when applied as a full Preferences snapshot. (The desktop
	// preferences store treats zero as omitted for partial older callers.)
	// Headings, inline code, tables, math and image geometry scale from it.
	FontSize float32
	// Theme is ThemeSystem, ThemeLight, ThemeDark or a named coding theme;
	// empty or unknown follows the system when applied as a full Preferences
	// snapshot. (The store treats an empty theme as omitted for partial older
	// callers.)
	Theme string
	// Language is the interface language choice: i18n.System, i18n.English
	// or i18n.Chinese. Empty/unknown normalizes to System.
	Language string
	// Typewriter keeps the caret's line at the viewport center as it moves
	// or the document is edited. It never edits the source.
	Typewriter bool
	// FocusMode dims editor text outside the block holding the caret, so the
	// active paragraph stands out; embedded block widgets keep full contrast.
	// It never edits the source.
	FocusMode bool
}

const (
	zoomMin float32 = 0.5
	zoomMax float32 = 3
)

// zoomSteps are the stops Zoom In and Zoom Out move between. They stay in the
// settings' 0.5..3 range; a loaded zoom between stops steps to the next one.
var zoomSteps = []float32{0.5, 0.67, 0.75, 0.8, 0.9, 1, 1.1, 1.25, 1.5, 1.75, 2, 2.5, 3}

func clampFontSize(size float32) float32 {
	f := float64(size)
	if math.IsNaN(f) || math.IsInf(f, 0) || size == 0 {
		return documentFontSize
	}
	if size < minBodyFontSize {
		return minBodyFontSize
	}
	if size > maxBodyFontSize {
		return maxBodyFontSize
	}
	return size
}

func normalizeLanguage(lang string) string { return i18n.NormalizeChoice(lang) }

func normalizeTheme(theme string) string { return apptheme.Normalize(theme) }

func clampZoom(z float32) float32 {
	f := float64(z)
	if math.IsNaN(f) || math.IsInf(f, 0) || z <= 0 {
		return 1
	}
	if z < zoomMin {
		return zoomMin
	}
	if z > zoomMax {
		return zoomMax
	}
	return z
}

func normalizeSidebarTab(tab string) string {
	if tab == SidebarTabFiles {
		return SidebarTabFiles
	}
	return SidebarTabOutline
}

func sidebarTabIndex(tab string) int {
	if normalizeSidebarTab(tab) == SidebarTabFiles {
		return sidebarTabFilesIndex
	}
	return sidebarTabOutlineIndex
}

func sidebarTabName(index int) string {
	if index == sidebarTabFilesIndex {
		return SidebarTabFiles
	}
	return SidebarTabOutline
}

// setLanguage updates the app's effective interface language without
// changing the persisted choice; Window.SetLanguage calls it before
// rebuilding the active view. Localized derived text is refreshed here so an
// app that is not currently mounted (or is about to remount) never keeps text
// from the old language.
func (a *App) setLanguage(lang string) {
	lang = i18n.Resolve(lang)
	if lang == a.lang {
		return
	}
	a.lang = lang
	a.refreshLanguageText()
}

// refreshLanguageText updates derived text stored outside reactive t/tf
// bindings after the interface language changes: transient status and prompt
// error messages are cleared, open prompt labels are re-derived, and a
// structured workspace error is re-localized in place.
func (a *App) refreshLanguageText() {
	if a.status != nil && a.status.Peek() != "" {
		a.status.Set("")
	}
	if a.promptError != nil && a.promptError.Peek() != "" {
		a.promptError.Set("")
	}
	if a.promptOpen != nil && a.promptOpen.Peek() {
		a.syncPromptLabels()
	}
	if a.workspaceError != nil {
		if msg := a.workspaceErrorText(); msg != a.workspaceError.Peek() {
			a.workspaceError.Set(msg)
		}
	}
}

// SetPreferences applies shared view preferences to the shell without
// reporting them back as a user change.
func (a *App) SetPreferences(p Preferences) {
	a.applyingPrefs = true
	defer func() { a.applyingPrefs = false }()

	root := normalizePath(strings.TrimSpace(p.Workspace))
	changed := root != a.workspaceRoot.Peek()
	if changed {
		a.workspaceRoot.Set(root)
		a.treeExpanded.Clear()
	}
	if changed || (root != "" && !a.hasTreeRootState(root)) {
		a.loadWorkspace()
	}
	if changed {
		a.syncCurrentFile(a.currentFile())
	}

	tab := normalizeSidebarTab(p.SidebarTab)
	index := sidebarTabIndex(tab)
	a.sidebarTab.Set(index)
	a.sidebarTabNotified = index
	a.sidebarVisible.Set(p.SidebarVisible)
	a.sidebarWidth.Set(normalizeSidebarWidth(p.SidebarWidth))
	if !(p.SidebarVisible && tab == SidebarTabOutline) {
		a.outlineChosen.Set("")
		a.outlinePressed = ""
	}
	a.storeZoom(clampZoom(p.Zoom))

	oldSize, oldTheme := a.bodyFontSize(), a.themePreference()
	a.fontSize = clampFontSize(p.FontSize)
	a.theme = normalizeTheme(p.Theme)
	oldLang := a.lang
	a.languageChoice = normalizeLanguage(p.Language)
	a.lang = i18n.Resolve(a.languageChoice)
	if a.lang != oldLang {
		a.refreshLanguageText()
	}
	if a.theme != oldTheme {
		a.applyThemePreference()
	}
	if a.bodyFontSize() != oldSize {
		a.applyFontSize()
	}
	a.setTypewriterMode(p.Typewriter)
	a.setFocusMode(p.FocusMode)
}

// Preferences returns the shell's current view preferences.
func (a *App) Preferences() Preferences {
	return Preferences{
		Workspace:      a.workspaceRoot.Peek(),
		SidebarVisible: a.sidebarVisible.Peek(),
		SidebarTab:     sidebarTabName(a.sidebarTab.Peek()),
		SidebarWidth:   a.SidebarWidth(),
		Zoom:           a.Zoom(),
		FontSize:       a.bodyFontSize(),
		Theme:          a.themePreference(),
		Language:       normalizeLanguage(a.languageChoice),
		Typewriter:     a.typewriterMode,
		FocusMode:      a.focusMode,
	}
}

// OnPreferencesChanged sets fn to run when the user changes a preference in
// this window. Applying preferences with SetPreferences does not call it.
func (a *App) OnPreferencesChanged(fn func(Preferences)) { a.onPrefs = fn }

func (a *App) notifyPreferences() {
	if a.applyingPrefs || a.onPrefs == nil {
		return
	}
	a.onPrefs(a.Preferences())
}

// Zoom returns the content zoom: 1 at actual size.
func (a *App) Zoom() float32 {
	if a.ctx != nil {
		return a.ctx.Zoom()
	}
	if a.zoom <= 0 {
		return 1
	}
	return a.zoom
}

// storeZoom records z and applies it to the mounted window when there is one.
func (a *App) storeZoom(z float32) {
	z = clampZoom(z)
	a.zoom = z
	if a.ctx != nil {
		a.ctx.SetZoom(z)
	}
}

// SetZoom sets the content zoom, clamped to 0.5..3, and reports the change.
func (a *App) SetZoom(z float32) {
	z = clampZoom(z)
	if z == a.Zoom() {
		return
	}
	a.storeZoom(z)
	a.notifyPreferences()
}

// ZoomIn steps to the next zoom stop.
func (a *App) ZoomIn() { a.SetZoom(nextZoomStop(a.Zoom(), 1)) }

// ZoomOut steps to the previous zoom stop.
func (a *App) ZoomOut() { a.SetZoom(nextZoomStop(a.Zoom(), -1)) }

// ResetZoom returns the content to actual size (1).
func (a *App) ResetZoom() { a.SetZoom(1) }

// nextZoomStop returns the next stop above (dir > 0) or below (dir < 0) cur.
func nextZoomStop(cur float32, dir int) float32 {
	if dir > 0 {
		for _, z := range zoomSteps {
			if z > cur+0.001 {
				return z
			}
		}
		return zoomSteps[len(zoomSteps)-1]
	}
	for i := len(zoomSteps) - 1; i >= 0; i-- {
		if zoomSteps[i] < cur-0.001 {
			return zoomSteps[i]
		}
	}
	return zoomSteps[0]
}
