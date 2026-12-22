package main

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"unicode/utf8"

	"github.com/gelinpolin/paper/internal/recovery"
)

// mygoRecoveryStamp mirrors MyGo's fileStamp JSON for the recovery index this
// migration writes; only modTime and size are serialized.
type mygoRecoveryStamp struct {
	ModTime int64 `json:"modTime"`
	Size    int64 `json:"size"`
}

// mygoRecoveryEntry mirrors MyGo's recoveryEntry JSON.
type mygoRecoveryEntry struct {
	ID    string            `json:"id"`
	Path  string            `json:"path,omitempty"`
	Name  string            `json:"name,omitempty"`
	Stamp mygoRecoveryStamp `json:"stamp"`
}

// migrateLegacyRecovery moves sidecar copies from the pre-Documents recovery
// store (userData/recovery/<hash>.json) into MyGo's Recovery session layout so
// drafts from an earlier build are restored once instead of being orphaned.
// Only copies whose original file still matches the recorded size/modtime and
// whose text is valid UTF-8 without NUL are migrated. The whole legacy folder
// is renamed to a backup after the new session is written; nothing is deleted.
func migrateLegacyRecovery(userDataDir string) (int, error) {
	if userDataDir == "" {
		return 0, nil
	}
	legacyDir := filepath.Join(userDataDir, "recovery")
	info, err := os.Stat(legacyDir)
	if err != nil || !info.IsDir() {
		return 0, nil
	}
	store, err := recovery.New(legacyDir)
	if err != nil {
		return 0, err
	}
	copies, err := store.All()
	if err != nil {
		return 0, err
	}
	var entries []mygoRecoveryEntry
	var contents [][]byte
	used := map[string]bool{}
	for i, c := range copies {
		if c.Entry.Path == "" || !recovery.Matches(c.Entry, c.Entry.Path) {
			continue
		}
		if !utf8.Valid(c.Text) || bytes.IndexByte(c.Text, 0) >= 0 {
			continue
		}
		id := c.Key
		if id == "" || used[id] || filepath.Base(id) != id || id == "." || id == ".." {
			id = fmt.Sprintf("legacy-%d", i)
		}
		if used[id] {
			continue
		}
		used[id] = true
		entries = append(entries, mygoRecoveryEntry{
			ID:    id,
			Path:  c.Entry.Path,
			Stamp: mygoRecoveryStamp{ModTime: c.Entry.Mod, Size: c.Entry.Size},
		})
		contents = append(contents, c.Text)
	}
	if len(entries) == 0 {
		return 0, nil
	}
	root := filepath.Join(userDataDir, "Recovery", "Markdown-Document-md")
	if err := os.MkdirAll(root, 0o700); err != nil {
		return 0, err
	}
	sessionDir := ""
	for attempt := 0; attempt < 20; attempt++ {
		var rnd [8]byte
		if _, err := rand.Read(rnd[:]); err != nil {
			return 0, err
		}
		name := "legacy-" + hex.EncodeToString(rnd[:])
		dir := filepath.Join(root, name)
		if err := os.Mkdir(dir, 0o700); err == nil {
			sessionDir = dir
			break
		} else if !os.IsExist(err) {
			return 0, err
		}
	}
	if sessionDir == "" {
		return 0, fmt.Errorf("could not create recovery session directory")
	}
	cleanup := true
	defer func() {
		if cleanup {
			os.RemoveAll(sessionDir)
		}
	}()
	for i, e := range entries {
		if err := os.WriteFile(filepath.Join(sessionDir, e.ID), contents[i], 0o600); err != nil {
			return 0, err
		}
	}
	index, err := json.Marshal(entries)
	if err != nil {
		return 0, err
	}
	if err := os.WriteFile(filepath.Join(sessionDir, "index.json"), index, 0o600); err != nil {
		return 0, err
	}
	backup := filepath.Join(userDataDir, "recovery.legacy")
	for n := 1; ; n++ {
		if _, err := os.Lstat(backup); os.IsNotExist(err) {
			break
		}
		backup = filepath.Join(userDataDir, fmt.Sprintf("recovery.legacy.%d", n))
	}
	if err := os.Rename(legacyDir, backup); err != nil {
		return 0, err
	}
	cleanup = false
	return len(entries), nil
}
