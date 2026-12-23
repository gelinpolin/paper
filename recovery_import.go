package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gelinpolin/paper/internal/recovery"
)

// recoveryImportMarker records that startup already scanned the older
// recovery layouts, so copies kept there are never imported twice after a
// successful save removed the new store's copy.
const recoveryImportMarker = "recovery.imported"

// mygoRecoveryKind is MyGo's sanitized document-kind directory name for
// "Markdown Document" + "md" (the layout used by the prior MyGo Documents
// build).
const mygoRecoveryKind = "Markdown-Document-md"

type mygoRecoveryStamp struct {
	ModTime int64 `json:"modTime"`
	Size    int64 `json:"size"`
}

type mygoRecoveryEntry struct {
	ID    string            `json:"id"`
	Path  string            `json:"path,omitempty"`
	Name  string            `json:"name,omitempty"`
	Stamp mygoRecoveryStamp `json:"stamp"`
}

// importLegacyRecovery copies still-valid file-backed drafts from the
// previous MyGo Documents recovery layout (Recovery/Markdown-Document-md/<id>)
// and from a pre-Documents internal store renamed to recovery.legacy* into
// store once. Sources are left untouched; a marker makes the scan one-time.
// Drafts whose original file changed, whose text is invalid, or whose key
// already exists in store are skipped. Untitled MyGo drafts stay out of scope
// (internal/recovery is keyed by file path).
func importLegacyRecovery(userDataDir string, store *recovery.Store) (int, error) {
	if userDataDir == "" || store == nil {
		return 0, nil
	}
	marker := filepath.Join(userDataDir, recoveryImportMarker)
	if _, err := os.Stat(marker); err == nil {
		return 0, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return 0, err
	}
	n, err := importMygoRecovery(filepath.Join(userDataDir, "Recovery", mygoRecoveryKind), store)
	if err != nil {
		return n, err
	}
	m, err := importLegacyStores(userDataDir, store)
	if err != nil {
		return n + m, err
	}
	if err := os.WriteFile(marker, []byte("1\n"), 0o600); err != nil {
		return n + m, err
	}
	return n + m, nil
}

func importMygoRecovery(root string, store *recovery.Store) (int, error) {
	sessions, err := os.ReadDir(root)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return 0, nil
		}
		return 0, err
	}
	n := 0
	for _, session := range sessions {
		if !session.IsDir() {
			continue
		}
		dir := filepath.Join(root, session.Name())
		data, err := os.ReadFile(filepath.Join(dir, "index.json"))
		if err != nil {
			if !errors.Is(err, os.ErrNotExist) {
				log.Printf("paper: recovery import: %s: %v", dir, err)
			}
			continue
		}
		var entries []mygoRecoveryEntry
		if err := json.Unmarshal(data, &entries); err != nil {
			log.Printf("paper: recovery import: %s: invalid index: %v", dir, err)
			continue
		}
		for _, e := range entries {
			if e.Path == "" || e.ID == "" || strings.ContainsAny(e.ID, `/\\.`) {
				continue
			}
			abs, err := filepath.Abs(e.Path)
			if err != nil {
				continue
			}
			abs = filepath.Clean(abs)
			key := recovery.Key(abs)
			if _, _, ok := store.Load(key); ok {
				continue
			}
			stamp := recovery.Entry{Path: abs, Size: e.Stamp.Size, Mod: e.Stamp.ModTime}
			if !recovery.Matches(stamp, abs) {
				continue
			}
			text, err := os.ReadFile(filepath.Join(dir, e.ID))
			if err != nil {
				continue
			}
			if !validRecoveryText(abs, text) {
				continue
			}
			if err := store.Save(key, text, recovery.Entry{Path: abs, Size: e.Stamp.Size, Mod: e.Stamp.ModTime, SavedAt: time.Now().UnixNano()}); err != nil {
				return n, err
			}
			n++
		}
	}
	return n, nil
}

func importLegacyStores(userDataDir string, store *recovery.Store) (int, error) {
	items, err := os.ReadDir(userDataDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return 0, nil
		}
		return 0, err
	}
	n := 0
	for _, item := range items {
		name := item.Name()
		if !item.IsDir() || (name != "recovery.legacy" && !strings.HasPrefix(name, "recovery.legacy.")) {
			continue
		}
		src, err := recovery.New(filepath.Join(userDataDir, name))
		if err != nil {
			log.Printf("paper: recovery import: %s: %v", name, err)
			continue
		}
		copies, err := src.All()
		if err != nil {
			log.Printf("paper: recovery import: %s: %v", name, err)
			continue
		}
		for _, c := range copies {
			if c.Entry.Path == "" {
				continue
			}
			abs, err := filepath.Abs(c.Entry.Path)
			if err != nil {
				continue
			}
			abs = filepath.Clean(abs)
			key := recovery.Key(abs)
			if _, _, ok := store.Load(key); ok {
				continue
			}
			stamp := recovery.Entry{Path: abs, Size: c.Entry.Size, Mod: c.Entry.Mod}
			if !recovery.Matches(stamp, abs) {
				continue
			}
			if !validRecoveryText(abs, c.Text) {
				continue
			}
			savedAt := c.Entry.SavedAt
			if savedAt == 0 {
				savedAt = time.Now().UnixNano()
			}
			if err := store.Save(key, c.Text, recovery.Entry{Path: abs, Size: c.Entry.Size, Mod: c.Entry.Mod, SavedAt: savedAt}); err != nil {
				return n, err
			}
			n++
		}
	}
	return n, nil
}

// validRecoveryText accepts a draft only when it is valid UTF-8 without NUL,
// parses as an editor snapshot, and actually differs from the file on disk.
func validRecoveryText(path string, text []byte) bool {
	if !utf8.Valid(text) || bytes.IndexByte(text, 0) >= 0 {
		return false
	}
	draft, err := readSnapshot(bytes.NewReader(text))
	if err != nil {
		return false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	saved, err := readSnapshot(bytes.NewReader(data))
	if err != nil {
		return false
	}
	return !snapshotsEqual(draft, saved)
}
