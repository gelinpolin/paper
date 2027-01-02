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
		// The directory entry's type is enough for directories and to filter
		// out non-Markdown files, so listing a large folder does not stat
		// every unrelated file. Stat only ambiguous or Markdown-named entries.
		if item.IsDir() {
			out = append(out, Entry{Name: name, Path: path, IsDir: true})
			continue
		}
		if !MarkdownExt(name) && item.Type() != 0 {
			continue
		}
		info, err := item.Info()
		if err != nil {
			continue
		}
		if info.IsDir() {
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
// included; each returned directory is prefixed by root. Symlinked entries are
// skipped by ListDir; tree does not descend into .git or node_modules.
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

// MarkdownFiles lists up to limit Markdown files under root for bounded
// lookups such as Quick Open. Entries are visited in sorted directory order
// and the returned paths are sorted lexicographically. Hidden names, .git,
// node_modules and symlinked entries are skipped; unreadable subdirectories
// are skipped rather than failing the whole listing. truncated reports that
// another Markdown file exists past limit. A missing or unreadable root
// returns its error.
func MarkdownFiles(root string, limit int) (files []string, truncated bool, err error) {
	if limit <= 0 {
		return nil, false, errors.New("limit must be positive")
	}
	stop := errors.New("stop")
	var walk func(dir string, root bool) error
	walk = func(dir string, isRoot bool) error {
		items, err := os.ReadDir(dir)
		if err != nil {
			if isRoot {
				return err
			}
			return nil
		}
		for _, item := range items {
			name := item.Name()
			if strings.HasPrefix(name, ".") || item.Type()&os.ModeSymlink != 0 {
				continue
			}
			path := filepath.Join(dir, name)
			if item.IsDir() {
				base := strings.ToLower(name)
				if base == ".git" || base == "node_modules" {
					continue
				}
				if err := walk(path, false); err != nil {
					return err
				}
				continue
			}
			// Filter by name before statting: a large workspace has far more
			// non-Markdown files than the bounded Markdown candidates Quick
			// Open needs.
			if !MarkdownExt(name) {
				continue
			}
			info, err := item.Info()
			if err != nil || !info.Mode().IsRegular() {
				continue
			}
			if len(files) >= limit {
				truncated = true
				return stop
			}
			files = append(files, path)
		}
		return nil
	}
	if err := walk(root, true); err != nil && !errors.Is(err, stop) {
		return nil, false, err
	}
	sort.Strings(files)
	return files, truncated, nil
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
// path. The name is validated and an existing unrelated destination is not
// overwritten. A case-only rename of the same file (on a case-insensitive
// filesystem) is allowed. The check and rename are not atomic on filesystems
// without a no-replace primitive.
func Rename(oldPath, newName string) (string, error) {
	if err := ValidateName(newName); err != nil {
		return "", err
	}
	newPath := filepath.Join(filepath.Dir(oldPath), newName)
	if newPath == oldPath {
		return oldPath, nil
	}
	oldInfo, err := os.Lstat(oldPath)
	if err != nil {
		return "", err
	}
	if info, err := os.Lstat(newPath); err == nil {
		if !os.SameFile(oldInfo, info) {
			return "", fmt.Errorf("destination already exists: %s", newName)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	if err := os.Rename(oldPath, newPath); err != nil {
		return "", err
	}
	return newPath, nil
}

// hasParentComponent reports whether path names a ".." component. filepath.Clean
// would resolve it away and let a delete escape its intended folder, so the
// original components are checked first.
func hasParentComponent(path string) bool {
	for _, part := range strings.FieldsFunc(path, func(r rune) bool {
		return r == '/' || r == filepath.Separator
	}) {
		if part == ".." {
			return true
		}
	}
	return false
}

// Remove deletes a file or directory tree. The shell must confirm with the
// user before calling it. Paths with "..", the current directory and filesystem
// roots are refused so a bad caller cannot delete a parent tree.
func Remove(path string) error {
	if path == "" {
		return errors.New("refusing to remove an empty path")
	}
	if hasParentComponent(path) {
		return errors.New("refusing to remove a path containing ..")
	}
	clean := filepath.Clean(path)
	if clean == "." || clean == ".." || clean == string(filepath.Separator) {
		return errors.New("refusing to remove the current directory or root")
	}
	vol := filepath.VolumeName(clean)
	if vol != "" && (clean == vol || clean == vol+string(filepath.Separator)) {
		return errors.New("refusing to remove a volume root")
	}
	if base := filepath.Base(clean); base == "." || base == ".." || base == string(filepath.Separator) {
		return errors.New("refusing to remove a root path")
	}
	return os.RemoveAll(clean)
}

// UniquePath returns base with " 2", " 3", ... inserted before its extension
// until the path does not exist. It never loops on an unreadable path: if the
// filesystem cannot answer, base is returned unchanged.
func UniquePath(base string) string {
	if _, err := os.Lstat(base); errors.Is(err, os.ErrNotExist) {
		return base
	}
	ext := filepath.Ext(base)
	stem := strings.TrimSuffix(base, ext)
	for n := 2; n <= 10000; n++ {
		p := fmt.Sprintf("%s %d%s", stem, n, ext)
		_, err := os.Lstat(p)
		if errors.Is(err, os.ErrNotExist) {
			return p
		}
		if err != nil {
			return base
		}
	}
	return base
}

// MoveInto moves the file or folder at path into targetDir, both inside
// workspace root, and returns the new absolute path. The move is a single
// rename and never overwrites: when targetDir already holds an entry with the
// same name, the moved entry gets a unique " 2", " 3", ... name (UniquePath)
// before its extension. Moving an entry into its current folder is a no-op
// that returns the normalized source path.
//
// It refuses empty paths, paths containing "..", the workspace root itself,
// paths or target folders outside root, symbolic links (as the entry moved or
// as targetDir), moving a folder into itself or a descendant, and moving
// non-Markdown files (the file tree only shows Markdown files and folders).
// Paths are compared after resolving the workspace and existing folders with
// EvalSymlinks so a link cannot redirect a move outside root. The existence
// check and rename are not atomic on filesystems without a no-replace
// primitive, like Rename.
func MoveInto(root, path, targetDir string) (string, error) {
	rootAbs, err := absClean(root)
	if err != nil {
		return "", fmt.Errorf("workspace root: %w", err)
	}
	srcAbs, err := absClean(path)
	if err != nil {
		return "", err
	}
	targetAbs, err := absClean(targetDir)
	if err != nil {
		return "", err
	}
	if srcAbs == rootAbs || !pathWithin(rootAbs, srcAbs) {
		return "", errors.New("source is outside the workspace")
	}
	if !pathWithin(rootAbs, targetAbs) {
		return "", errors.New("target folder is outside the workspace")
	}
	realRoot, err := filepath.EvalSymlinks(rootAbs)
	if err != nil {
		return "", err
	}
	realRoot = filepath.Clean(realRoot)

	srcInfo, err := os.Lstat(srcAbs)
	if err != nil {
		return "", err
	}
	if srcInfo.Mode()&os.ModeSymlink != 0 {
		return "", errors.New("refusing to move a symbolic link")
	}
	if !srcInfo.IsDir() && !srcInfo.Mode().IsRegular() {
		return "", errors.New("can only move files and folders")
	}
	if !srcInfo.IsDir() && !MarkdownExt(srcAbs) {
		return "", errors.New("only Markdown files and folders can be moved")
	}
	realSrcParent, err := filepath.EvalSymlinks(filepath.Dir(srcAbs))
	if err != nil {
		return "", err
	}
	realSrcParent = filepath.Clean(realSrcParent)
	if !pathWithin(realRoot, realSrcParent) {
		return "", errors.New("source is outside the workspace")
	}
	realSrc := filepath.Join(realSrcParent, filepath.Base(srcAbs))
	if !pathWithin(realRoot, realSrc) {
		return "", errors.New("source is outside the workspace")
	}

	targetInfo, err := os.Lstat(targetAbs)
	if err != nil {
		return "", err
	}
	if targetInfo.Mode()&os.ModeSymlink != 0 {
		return "", errors.New("refusing to move into a symbolic link")
	}
	if !targetInfo.IsDir() {
		return "", errors.New("target is not a folder")
	}
	realTarget, err := filepath.EvalSymlinks(targetAbs)
	if err != nil {
		return "", err
	}
	realTarget = filepath.Clean(realTarget)
	if !pathWithin(realRoot, realTarget) {
		return "", errors.New("target folder is outside the workspace")
	}
	if realTarget == realSrcParent {
		return srcAbs, nil
	}
	if realTarget == realSrc || (srcInfo.IsDir() && pathWithin(realSrc, realTarget)) {
		return "", errors.New("cannot move a folder into itself")
	}

	dest := filepath.Join(targetAbs, filepath.Base(srcAbs))
	if dest == srcAbs {
		return srcAbs, nil
	}
	dest = UniquePath(dest)
	if _, err := os.Lstat(dest); err == nil {
		return "", fmt.Errorf("destination already exists: %s", filepath.Base(dest))
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	if err := os.Rename(srcAbs, dest); err != nil {
		return "", err
	}
	return filepath.Clean(dest), nil
}

// absClean returns an absolute cleaned path after refusing empty paths and
// paths containing a ".." component.
func absClean(path string) (string, error) {
	if strings.TrimSpace(path) == "" {
		return "", errors.New("path is empty")
	}
	if hasParentComponent(path) {
		return "", errors.New("refusing a path containing ..")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	return filepath.Clean(abs), nil
}

// pathWithin reports whether path is root or under root. Both must be
// absolute cleaned paths; ".." never escapes because callers clean first.
func pathWithin(root, path string) bool {
	if root == "" || path == "" {
		return false
	}
	rel, err := filepath.Rel(root, path)
	if err != nil || filepath.IsAbs(rel) {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}
