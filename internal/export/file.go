package export

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// TargetPath returns the file path an export writes for a chosen
// destination: dest unchanged when its base name has an extension, and
// dest+".html" when it has none (native save dialogs on GTK add none).
func TargetPath(dest string) string {
	if dest == "" {
		return ""
	}
	if filepath.Ext(dest) == "" {
		return dest + ".html"
	}
	return dest
}

// WriteFile renders source as a standalone HTML document and writes it to
// dest atomically: a temporary file in the destination directory is written,
// synced, given the existing file's mode (0o644 for a new file) and renamed
// over the target, so a failed write never truncates an existing file. A
// destination without an extension gets ".html". Parent directories are not
// created; the save dialog chooses an existing folder. It returns the path
// actually written.
func WriteFile(dest, source, title string) (string, error) {
	if dest == "" {
		return "", errors.New("export: empty destination path")
	}
	target := TargetPath(dest)
	data, err := HTML(source, Options{Title: title})
	if err != nil {
		return "", err
	}
	dir := filepath.Dir(target)
	tmp, err := os.CreateTemp(dir, ".paper-export-*")
	if err != nil {
		return "", fmt.Errorf("export: create temporary file in %s: %w", dir, err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return "", fmt.Errorf("export: write %s: %w", target, err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return "", fmt.Errorf("export: sync %s: %w", target, err)
	}
	if err := tmp.Close(); err != nil {
		return "", fmt.Errorf("export: close temporary file: %w", err)
	}
	mode := os.FileMode(0o644)
	if info, err := os.Stat(target); err == nil && info.Mode().IsRegular() {
		mode = info.Mode().Perm()
	}
	if err := os.Chmod(tmpName, mode); err != nil {
		return "", fmt.Errorf("export: set mode on %s: %w", target, err)
	}
	if err := os.Rename(tmpName, target); err != nil {
		return "", fmt.Errorf("export: replace %s: %w", target, err)
	}
	return target, nil
}
