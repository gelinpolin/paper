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
// keeping FontSize and any future fields untouched.
func (s *preferencesStore) ApplyShellPreferences(p shell.Preferences) error {
	return s.Modify(func(v *settings.Values) {
		v.Workspace = p.Workspace
		v.OutlineVisible = p.OutlineVisible
		v.FileTreeVisible = p.FileTreeVisible
		v.Zoom = p.Zoom
	})
}

func shellPreferencesFromSettings(v settings.Values) shell.Preferences {
	return shell.Preferences{
		Workspace:       v.Workspace,
		OutlineVisible:  v.OutlineVisible,
		FileTreeVisible: v.FileTreeVisible,
		Zoom:            v.Zoom,
	}
}
