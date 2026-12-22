// Package workspace lists folders for the editor's file sidebar and performs
// guarded file operations in a workspace. It is pure Go and has no UI
// dependencies; all user-facing confirmation stays in the shell.
package workspace

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// MarkdownExt reports whether name has a Markdown file extension (case
// insensitive). It is the filter used by the file tree and open dialog.
func MarkdownExt(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".md", ".markdown":
		return true
	}
	return false
}

// Entry is one row of the file tree. Children is nil for files and for
// collapsed or depth-limited directories.
type Entry struct {
	Name     string  `json:"name"`
	Path     string  `json:"path"`
	IsDir    bool    `json:"isDir"`
	Children []Entry `json:"children,omitempty"`
}

// ListDir lists one directory: non-hidden subdirectories and Markdown files,
// sorted with directories first and then by case-insensitive name. Entries
// that stat/read fail are skipped rather than failing the whole listing.
func ListDir(dir string) ([]Entry, error) {
	items, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	out := make([]Entry, 0, len(items))
	for _, item := range items {
		name := item.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		path := filepath.Join(dir, name)
		info, err := item.Info()
		if err != nil {
			continue
		}
		if info.IsDir() {
			// Do not descend into symlinked directories, which could form cycles.
			if info.Mode()&os.ModeSymlink != 0 {
				continue
			}
			out = append(out, Entry{Name: name, Path: path, IsDir: true})
			continue
		}
		if !info.Mode().IsRegular() || !MarkdownExt(name) {
			continue
		}
		out = append(out, Entry{Name: name, Path: path})
	}
	sortEntries(out)
	return out, nil
}

// Tree reads root recursively up to maxDepth levels below root (maxDepth <= 0
// returns only the root's children). Subdirectories deeper than maxDepth keep
// Children nil so the UI can load them on demand. The root itself is not
// included; each returned directory is prefixed by root. .git and
// node_modules are skipped as noise.
func Tree(root string, maxDepth int) ([]Entry, error) {
	if maxDepth < 1 {
		maxDepth = 1
	}
	return tree(root, maxDepth)
}

func tree(dir string, depth int) ([]Entry, error) {
	entries, err := ListDir(dir)
	if err != nil {
		return nil, err
	}
	if depth <= 1 {
		return entries, nil
	}
	for i := range entries {
		if !entries[i].IsDir {
			continue
		}
		base := strings.ToLower(entries[i].Name)
		if base == ".git" || base == "node_modules" {
			continue
		}
		children, err := tree(entries[i].Path, depth-1)
		if err != nil {
			continue
		}
		entries[i].Children = children
	}
	return entries, nil
}

func sortEntries(entries []Entry) {
	sort.SliceStable(entries, func(i, j int) bool {
		a, b := entries[i], entries[j]
		if a.IsDir != b.IsDir {
			return a.IsDir
		}
		la, lb := strings.ToLower(a.Name), strings.ToLower(b.Name)
		if la != lb {
			return la < lb
		}
		return a.Name < b.Name
	})
}

// ValidateName checks a single new file or folder name. It rejects empty
// names, path separators, NUL and the special "." / ".." entries; it does not
// reject names the platform itself would (the OS error is returned by the
// operation).
func ValidateName(name string) error {
	if name == "" {
		return errors.New("name is empty")
	}
	if name == "." || name == ".." {
		return fmt.Errorf("invalid name %q", name)
	}
	if strings.ContainsAny(name, "/\\\x00") {
		return fmt.Errorf("name %q contains a path separator", name)
	}
	return nil
}

// CreateMarkdownFile creates a new file in dir. If name has no extension,
// ".md" is appended. It fails if the file already exists.
func CreateMarkdownFile(dir, name, content string) (string, error) {
	if err := ValidateName(name); err != nil {
		return "", err
	}
	if filepath.Ext(name) == "" {
		name += ".md"
	}
	path := filepath.Join(dir, name)
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return "", err
	}
	if _, err := f.WriteString(content); err != nil {
		f.Close()
		os.Remove(path)
		return "", err
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	return path, nil
}

// CreateFolder creates a new directory in dir. It fails if the folder exists.
func CreateFolder(dir, name string) (string, error) {
	if err := ValidateName(name); err != nil {
		return "", err
	}
	path := filepath.Join(dir, name)
	if err := os.Mkdir(path, 0o755); err != nil {
		return "", err
	}
	return path, nil
}

// Rename renames oldPath within its directory to newName and returns the new
// path. The name is validated and an existing destination is not overwritten.
func Rename(oldPath, newName string) (string, error) {
	if err := ValidateName(newName); err != nil {
		return "", err
	}
	newPath := filepath.Join(filepath.Dir(oldPath), newName)
	if newPath == oldPath {
		return oldPath, nil
	}
	if _, err := os.Lstat(newPath); err == nil {
		return "", fmt.Errorf("destination already exists: %s", newName)
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	if err := os.Rename(oldPath, newPath); err != nil {
		return "", err
	}
	return newPath, nil
}

// Remove deletes a file or directory tree. The shell must confirm with the
// user before calling it.
func Remove(path string) error {
	if path == "" || filepath.Base(path) == "." || filepath.Base(path) == string(filepath.Separator) {
		return errors.New("refusing to remove an empty or root path")
	}
	return os.RemoveAll(path)
}

// UniquePath returns base with " 2", " 3", ... inserted before its extension
// until the path does not exist.
func UniquePath(base string) string {
	if _, err := os.Lstat(base); errors.Is(err, os.ErrNotExist) {
		return base
	}
	ext := filepath.Ext(base)
	stem := strings.TrimSuffix(base, ext)
	for n := 2; ; n++ {
		p := fmt.Sprintf("%s %d%s", stem, n, ext)
		if _, err := os.Lstat(p); errors.Is(err, os.ErrNotExist) {
			return p
		}
	}
}
