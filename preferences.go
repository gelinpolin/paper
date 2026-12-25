package main

import (
	"errors"
	"sync"

	"github.com/gelinpolin/paper/internal/settings"
	"github.com/gelinpolin/paper/internal/shell"
)

// preferencesStore is the single process-wide preference controller. It
// loads once before MyGo's document controller starts, serializes updates from
// every window, and saves atomically through the settings package.
type preferencesStore struct {
	mu     sync.Mutex
	path   string
	values settings.Values
}

// loadPreferences reads path into a store. A missing file is an ordinary
// default; a corrupt or unreadable file returns its error with defaults so the
// app still starts.
func loadPreferences(path string) (*preferencesStore, error) {
	if path == "" {
		return &preferencesStore{values: settings.Default()}, errors.New("settings path unavailable")
	}
	v, err := settings.Load(path)
	if err != nil {
		return &preferencesStore{path: path, values: settings.Default()}, err
	}
	return &preferencesStore{path: path, values: v}, nil
}

// Snapshot returns a copy of the current persisted values.
func (s *preferencesStore) Snapshot() settings.Values {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.values
}

// Modify updates the values under the store lock, normalizes and saves them.
// The in-memory values still change when saving fails, so the current session
// keeps the user's choice.
func (s *preferencesStore) Modify(fn func(*settings.Values)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	v := s.values
	fn(&v)
	v = settings.Normalize(v)
	s.values = v
	if s.path == "" {
		return errors.New("settings path unavailable")
	}
	return settings.Save(s.path, v)
}

// ApplyShellPreferences copies the shell-owned preferences into the settings,
// keeping future fields untouched. A zero FontSize or empty Theme leaves the
// stored value unchanged so partial callers carrying only older view fields
// do not reset typography or appearance; shell.App.SetPreferences applies a
// full snapshot where zero/empty normalize to the defaults (16 DIP, system).
func (s *preferencesStore) ApplyShellPreferences(p shell.Preferences) error {
	return s.Modify(func(v *settings.Values) {
		v.Workspace = p.Workspace
		v.SidebarVisible = p.SidebarVisible
		v.SidebarTab = p.SidebarTab
		v.Zoom = p.Zoom
		v.Typewriter = p.Typewriter
		v.FocusMode = p.FocusMode
		// Zero values leave the existing typography and appearance alone, so
		// callers that only carry older view fields do not reset them.
		if p.FontSize != 0 {
			v.FontSize = p.FontSize
		}
		if p.Theme != "" {
			v.Theme = p.Theme
		}
		if p.Language != "" {
			v.Language = p.Language
		}
		if p.SidebarWidth != 0 {
			v.SidebarWidth = p.SidebarWidth
		}
	})
}

// ApplySession persists the open file-backed document tabs and active index,
// preserving every other preference. Undefined paths are stored as given; the
// workbench only records file-backed tabs and validates them when restoring.
func (s *preferencesStore) ApplySession(paths []string, active int) error {
	var copied []string
	if len(paths) > 0 {
		copied = append([]string(nil), paths...)
	}
	return s.Modify(func(v *settings.Values) {
		v.SessionTabs = copied
		v.SessionActive = active
	})
}

func shellPreferencesFromSettings(v settings.Values) shell.Preferences {
	return shell.Preferences{
		Workspace:      v.Workspace,
		SidebarVisible: v.SidebarVisible,
		SidebarTab:     v.SidebarTab,
		SidebarWidth:   v.SidebarWidth,
		Zoom:           v.Zoom,
		FontSize:       v.FontSize,
		Theme:          v.Theme,
		Language:       v.Language,
		Typewriter:     v.Typewriter,
		FocusMode:      v.FocusMode,
	}
}
