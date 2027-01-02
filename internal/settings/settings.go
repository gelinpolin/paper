// Package settings persists the desktop editor's user preferences as one small
// JSON file. It has no UI dependencies so the shell and the desktop entry point
// can share it across platforms and tests.
package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"sync"

	"github.com/gelinpolin/paper/internal/i18n"
	apptheme "github.com/gelinpolin/paper/internal/theme"
)

// DefaultFontSize is the document body size in DIPs when the settings file does
// not choose one. It matches the shell's historical default.
const DefaultFontSize float32 = 16

// DefaultSidebarWidth is the sidebar width in DIPs when the settings file does
// not choose one. It matches the shell default; Normalize clamps the width to
// minSidebarWidth..maxSidebarWidth.
const DefaultSidebarWidth float32 = 220

// DefaultZoom is the window content zoom when the settings file does not
// choose one. One shows the view at its native size.
const DefaultZoom float32 = 1

// Sidebar tab names persisted in settings.json. The sidebar has two tabs; an
// empty or unknown name falls back to SidebarTabOutline when normalized.
const (
	SidebarTabOutline = "outline"
	SidebarTabFiles   = "files"
)

// Appearance choices persisted as the Theme setting. "system" follows the
// desktop's light/dark appearance; the named themes select a fixed palette;
// an empty or unknown value falls back to System.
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
	minFontSize     float32 = 10
	maxFontSize     float32 = 32
	minSidebarWidth float32 = 140
	maxSidebarWidth float32 = 480
	minZoom         float32 = 0.5
	maxZoom         float32 = 3
)

// Values is the persisted user preference set. The zero values are normalized
// by Normalize, so older files that only contain some fields stay valid.
type Values struct {
	// FontSize is the document body size in DIPs, or 0 for DefaultFontSize.
	FontSize float32 `json:"fontSize,omitempty"`
	// Theme is the appearance choice: one of the theme package's canonical
	// IDs (system, light, dark, or a named coding theme). An empty or unknown
	// value normalizes to ThemeSystem.
	Theme string `json:"theme,omitempty"`
	// Language is the interface language choice: i18n.System, i18n.English or
	// i18n.Chinese. An empty or unknown value normalizes to System (follow
	// the desktop, falling back to English).
	Language string `json:"language,omitempty"`
	// SidebarVisible remembers whether the tabbed sidebar is open.
	SidebarVisible bool `json:"sidebarVisible,omitempty"`
	// SidebarTab remembers the open sidebar tab ("outline" or "files").
	SidebarTab string `json:"sidebarTab,omitempty"`
	// SidebarWidth is the sidebar width in DIPs, or 0 for
	// DefaultSidebarWidth; Normalize clamps it to 140..480.
	SidebarWidth float32 `json:"sidebarWidth,omitempty"`
	// OutlineVisible and FileTreeVisible are the pre-tab visibility flags. They
	// are read by Normalize to migrate old files into SidebarVisible/SidebarTab
	// and are cleared, so new saves write only the tabbed fields.
	OutlineVisible  bool `json:"outlineVisible,omitempty"`
	FileTreeVisible bool `json:"fileTreeVisible,omitempty"`
	// Workspace is the folder shown in the file tree, or "" for none.
	Workspace string `json:"workspace,omitempty"`
	// Zoom is the window content zoom, or 0 for DefaultZoom.
	Zoom float32 `json:"zoom,omitempty"`
	// Typewriter keeps the caret's line at a vertical anchor (the viewport
	// center) as it moves or the text is edited. It is off by default.
	Typewriter bool `json:"typewriter,omitempty"`
	// FocusMode dims editor text outside the block holding the caret, so the
	// active paragraph stands out. Embedded block widgets (tables, HTML,
	// images, math, Mermaid) keep full contrast. It is off by default.
	FocusMode bool `json:"focusMode,omitempty"`
	// SessionTabs are the file-backed document tabs to reopen at startup, in
	// tab order. Untitled drafts and unsaved buffer text are never stored
	// here; crash recovery keeps its own sidecar copies.
	SessionTabs []string `json:"sessionTabs,omitempty"`
	// SessionActive is the index into SessionTabs of the active tab. It is
	// clamped to the session in Normalize.
	SessionActive int `json:"sessionActive,omitempty"`
}

// Default returns the built-in preferences.
func Default() Values {
	return Values{FontSize: DefaultFontSize, Theme: ThemeSystem, Language: i18n.System, SidebarTab: SidebarTabOutline, SidebarWidth: DefaultSidebarWidth, Zoom: DefaultZoom}
}

// Normalize clamps and fills a loaded value so callers never see zero or
// nonsensical sizes. It returns a copy.
func Normalize(v Values) Values {
	if math.IsNaN(float64(v.FontSize)) || math.IsInf(float64(v.FontSize), 0) || v.FontSize == 0 {
		v.FontSize = DefaultFontSize
	}
	if v.FontSize < minFontSize {
		v.FontSize = minFontSize
	}
	if v.FontSize > maxFontSize {
		v.FontSize = maxFontSize
	}
	z := float64(v.Zoom)
	if math.IsNaN(z) || math.IsInf(z, 0) || v.Zoom <= 0 {
		v.Zoom = DefaultZoom
	}
	if v.Zoom < minZoom {
		v.Zoom = minZoom
	}
	if v.Zoom > maxZoom {
		v.Zoom = maxZoom
	}
	v.Theme = apptheme.Normalize(v.Theme)
	v.Language = i18n.NormalizeChoice(v.Language)
	if math.IsNaN(float64(v.SidebarWidth)) || math.IsInf(float64(v.SidebarWidth), 0) || v.SidebarWidth == 0 {
		v.SidebarWidth = DefaultSidebarWidth
	}
	if v.SidebarWidth < minSidebarWidth {
		v.SidebarWidth = minSidebarWidth
	}
	if v.SidebarWidth > maxSidebarWidth {
		v.SidebarWidth = maxSidebarWidth
	}
	switch v.SidebarTab {
	case SidebarTabFiles:
	case SidebarTabOutline:
	default:
		// Files written before the tabbed sidebar stored one boolean per pane;
		// a file that named both showed the file tree. A new file with an
		// unknown tab name falls back to the outline.
		if v.SidebarTab == "" && (v.OutlineVisible || v.FileTreeVisible) {
			if v.FileTreeVisible {
				v.SidebarTab = SidebarTabFiles
			} else {
				v.SidebarTab = SidebarTabOutline
			}
			v.SidebarVisible = true
		} else {
			v.SidebarTab = SidebarTabOutline
		}
	}
	v.OutlineVisible = false
	v.FileTreeVisible = false
	if len(v.SessionTabs) > 0 {
		out := make([]string, 0, len(v.SessionTabs))
		seen := make(map[string]bool, len(v.SessionTabs))
		for _, path := range v.SessionTabs {
			if path == "" || seen[path] {
				continue
			}
			seen[path] = true
			out = append(out, path)
		}
		v.SessionTabs = out
	} else {
		v.SessionTabs = nil
	}
	if len(v.SessionTabs) == 0 {
		v.SessionActive = 0
	} else if v.SessionActive < 0 {
		v.SessionActive = 0
	} else if v.SessionActive >= len(v.SessionTabs) {
		v.SessionActive = len(v.SessionTabs) - 1
	}
	return v
}

// ValidFontSize reports whether size is in the supported body-size range.
func ValidFontSize(size float32) bool {
	f := float64(size)
	return !math.IsNaN(f) && !math.IsInf(f, 0) && size >= minFontSize && size <= maxFontSize
}

// ValidTheme reports whether theme is one of the persisted appearance choices.
func ValidTheme(theme string) bool {
	return apptheme.Known(theme)
}

// Load reads preferences from path. A missing file yields Default with no
// error. A corrupt file yields Default and an error so the caller can report
// it while still starting with safe defaults.
func Load(path string) (Values, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return Default(), nil
		}
		return Default(), err
	}
	var v Values
	if err := json.Unmarshal(data, &v); err != nil {
		return Default(), fmt.Errorf("settings: parse %s: %w", path, err)
	}
	return Normalize(v), nil
}

// Save writes v atomically through a temporary file in the destination
// directory, syncs it, and renames it over path. On POSIX platforms the file is
// private to the user (0600) because the workspace path can reveal local
// directory names; Windows does not enforce POSIX mode bits.
var saveMu sync.Mutex

func Save(path string, v Values) error {
	saveMu.Lock()
	defer saveMu.Unlock()
	if path == "" {
		return errors.New("settings: empty path")
	}
	v = Normalize(v)
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	tmp, err := os.CreateTemp(dir, ".settings-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(name, path); err != nil {
		return err
	}
	return nil
}
