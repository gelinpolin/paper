package shell

import (
	"github.com/egoist/mygo/ui"
)

// bodyFontSize is the document body text size in DIPs from preferences,
// clamped to the supported range with the default when unset.
func (a *App) bodyFontSize() float32 {
	if a == nil {
		return documentFontSize
	}
	return clampFontSize(a.fontSize)
}

// themePreference returns the normalized appearance preference.
func (a *App) themePreference() string {
	if a == nil {
		return ThemeSystem
	}
	return normalizeTheme(a.theme)
}

// FontSize returns the document body text size in DIPs.
func (a *App) FontSize() float32 { return a.bodyFontSize() }

// Theme returns the appearance preference: ThemeSystem, ThemeLight, ThemeDark
// or one of the named coding themes.
func (a *App) Theme() string { return a.themePreference() }

// ThemeDark reports whether the mounted window is currently showing a dark
// theme. Before mount it reports the preference's appearance.
func (a *App) ThemeDark() bool {
	if a != nil && a.ctx != nil {
		return ui.Untrack(func() bool { return a.ctx.Theme().Dark })
	}
	if a == nil {
		return false
	}
	if t := a.activeTheme(); t != nil {
		return t.dark
	}
	return a.themePreference() == ThemeDark
}

// applyThemePreference applies the appearance preference to the mounted
// window: forcing light or dark, following the system's appearance, or
// selecting named coding palette. The editor themes are refreshed even before
// mount so an unmounted App already reports the selected preference's colors.
// It changes only window chrome, menus, dialogs and derived previews; the
// document source is never touched.
func (a *App) applyThemePreference() {
	if a == nil {
		return
	}
	if a.ctx != nil {
		switch a.themePreference() {
		case ThemeDark:
			a.ctx.SetTheme(ui.DarkTheme().WithPreferences(a.ctx.Preferences()))
		case ThemeLight:
			a.ctx.SetTheme(ui.LightTheme().WithPreferences(a.ctx.Preferences()))
		case ThemeSystem:
			a.ctx.SetThemes(nil, nil)
		default:
			if t := a.activeTheme(); t != nil {
				th := t.palette
				a.ctx.SetTheme(th.WithPreferences(a.ctx.Preferences()))
			} else {
				a.ctx.SetThemes(nil, nil)
			}
		}
	}
	a.refreshThemeEditors()
}

// refreshThemeEditors points every live editor state at the template for the
// active theme and normal/focus mode, without touching buffers or history.
func (a *App) refreshThemeEditors() {
	if a.st != nil {
		a.st.Theme = a.modeEditorTheme()
		a.st.Refresh()
	}
	if a.cellState != nil {
		a.cellState.Theme = a.editorTheme()
		a.cellState.Refresh()
	}
	if a.diagramFull.source != nil {
		a.diagramFull.source.Theme = a.editorTheme()
		a.diagramFull.source.Refresh()
	}
}

// applyFontSize updates the mounted editor's font and rebuilds the derived
// projection, table, math, HTML and image geometry for the new body size.
// The buffer, selections, undo history and recovery state are untouched.
func (a *App) applyFontSize() {
	if a == nil {
		return
	}
	size := a.bodyFontSize()
	if a.st != nil {
		a.st.Font.Size = size
	}
	if a.cellState != nil {
		a.cellState.Font.Size = size
	}
	if !a.mounted || a.st == nil {
		return
	}
	if a.cell != nil {
		// Mirror the resize effects: rebuilding blocks would recreate and
		// refocus the active cell view, stealing focus from a modal dialog.
		// Refresh the cell editor's font and leave the projection rebuild
		// until endCell's Apply.
		if a.cellState != nil {
			a.cellState.Refresh()
		}
		a.st.Refresh()
		return
	}
	if a.cellState != nil {
		a.cellState.Refresh()
	}
	a.st.Refresh()
	a.Apply()
	if a.editor.Valid() {
		a.editor.Relayout()
	}
}

// SetFontSize sets the document body text size, clamped to 10..32 DIPs, and
// reports the preference change.
func (a *App) SetFontSize(size float32) {
	size = clampFontSize(size)
	if size == a.bodyFontSize() {
		return
	}
	a.fontSize = size
	a.applyFontSize()
	a.notifyPreferences()
}

// SetTheme sets the appearance preference and reports the change.
func (a *App) SetTheme(theme string) {
	theme = normalizeTheme(theme)
	if theme == a.themePreference() {
		return
	}
	a.theme = theme
	a.applyThemePreference()
	a.notifyPreferences()
}
