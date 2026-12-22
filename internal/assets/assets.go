// Package assets imports images into a Markdown document's assets folder and
// builds safe Markdown image references. It is pure Go so both the desktop
// shell and tests can use it without any UI dependency.
package assets

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// MaxImageBytes bounds an imported image file. It matches the renderer's
// conservative memory budget and keeps a paste or drop from duplicating huge
// files unexpectedly.
const MaxImageBytes = 32 << 20

// MaxImagePixels and MaxImageSide match the editor's image renderer limits.
const (
	MaxImagePixels = 64_000_000
	MaxImageSide   = 16384
)

// ErrNoDocumentPath reports that an untitled document has no folder to import
// beside; the caller should ask the user to save it first.
var ErrNoDocumentPath = errors.New("assets: the document has no path")

// SupportedExt reports whether path has an extension the editor can render
// (PNG, JPEG or GIF, case-insensitive).
func SupportedExt(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png", ".jpg", ".jpeg", ".gif":
		return true
	}
	return false
}

// Validate checks image bytes: non-empty, within MaxImageBytes, decodable by
// Go's PNG/JPEG/GIF decoders, and within the renderer's dimension limits.
func Validate(data []byte) (ext string, err error) {
	if len(data) == 0 {
		return "", errors.New("image is empty")
	}
	if len(data) > MaxImageBytes {
		return "", fmt.Errorf("image is too large (%d bytes)", len(data))
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("not a supported PNG/JPEG/GIF image: %w", err)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 {
		return "", errors.New("image has invalid dimensions")
	}
	if cfg.Width > MaxImageSide || cfg.Height > MaxImageSide {
		return "", fmt.Errorf("image is too wide or tall (%dx%d, max %d per side)", cfg.Width, cfg.Height, MaxImageSide)
	}
	if int64(cfg.Width)*int64(cfg.Height) > MaxImagePixels {
		return "", fmt.Errorf("image has too many pixels (%dx%d)", cfg.Width, cfg.Height)
	}
	switch format {
	case "png":
		return ".png", nil
	case "jpeg":
		return ".jpg", nil
	case "gif":
		return ".gif", nil
	default:
		return "", fmt.Errorf("unsupported image format %q", format)
	}
}

// AssetsDir is the folder beside a document that imports go into.
func AssetsDir(docPath string) string {
	return filepath.Join(filepath.Dir(docPath), "assets")
}

// RelativePath returns target relative to the document's directory with
// forward slashes. It errors if target lies outside the document's directory.
func RelativePath(docPath, target string) (string, error) {
	if docPath == "" {
		return "", ErrNoDocumentPath
	}
	docAbs, err := filepath.Abs(docPath)
	if err != nil {
		return "", err
	}
	targetAbs, err := filepath.Abs(target)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(filepath.Dir(docAbs), targetAbs)
	if err != nil {
		return "", err
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", fmt.Errorf("path %s is outside the document folder", target)
	}
	return filepath.ToSlash(rel), nil
}

// ImportBytes validates data as an image and writes it into
// <docDir>/assets/<name>, choosing a unique name if needed, and returns the
// folder-relative slash path (e.g. "assets/diagram.png").
func ImportBytes(docPath, name string, data []byte) (string, error) {
	if docPath == "" {
		return "", ErrNoDocumentPath
	}
	ext, err := Validate(data)
	if err != nil {
		return "", err
	}
	name = filepath.Base(strings.TrimSpace(name))
	if name == "" || name == "." || name == string(filepath.Separator) {
		name = "image" + ext
	}
	// Keep the user's stem but normalize the extension to the detected format
	// so the editor's renderer and Markdown agree on the file type.
	if filepath.Ext(name) == "" || !SupportedExt(name) {
		name += ext
	} else {
		name = strings.TrimSuffix(name, filepath.Ext(name)) + ext
	}
	dir, err := importDir(docPath)
	if err != nil {
		return "", err
	}
	for n := 1; n <= 1000; n++ {
		candidate := name
		if n > 1 {
			stem := strings.TrimSuffix(name, filepath.Ext(name))
			candidate = fmt.Sprintf("%s-%d%s", stem, n, filepath.Ext(name))
		}
		path := filepath.Join(dir, candidate)
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if err != nil {
			if errors.Is(err, os.ErrExist) {
				continue
			}
			return "", err
		}
		if _, err := f.Write(data); err != nil {
			f.Close()
			os.Remove(path)
			return "", err
		}
		if err := f.Close(); err != nil {
			os.Remove(path)
			return "", err
		}
		return pathToMarkdown(docPath, path)
	}
	return "", errors.New("could not choose a unique asset name")
}

// importDir creates and verifies the document's assets folder. A symlinked
// assets directory that resolves outside the document's folder is refused so
// imports cannot silently write outside the workspace.
func importDir(docPath string) (string, error) {
	docAbs, err := filepath.Abs(docPath)
	if err != nil {
		return "", err
	}
	docDir := filepath.Dir(docAbs)
	dir := filepath.Join(docDir, "assets")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	realDoc, err := filepath.EvalSymlinks(docDir)
	if err != nil {
		return "", err
	}
	realAssets, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(realDoc, realAssets)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", fmt.Errorf("assets folder %s is outside the document folder", dir)
	}
	return dir, nil
}

// ImportFile imports an image file. If src already lies inside the document's
// folder it is referenced in place instead of copied; otherwise it is copied
// to <docDir>/assets with a unique name. Only regular files up to
// MaxImageBytes are read. The returned path is relative to the document with
// forward slashes.
func ImportFile(docPath, srcPath string) (string, error) {
	if docPath == "" {
		return "", ErrNoDocumentPath
	}
	info, err := os.Stat(srcPath)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("%s is not a regular file", srcPath)
	}
	if info.Size() > MaxImageBytes {
		return "", fmt.Errorf("image is too large (%d bytes)", info.Size())
	}
	f, err := os.Open(srcPath)
	if err != nil {
		return "", err
	}
	data, err := io.ReadAll(io.LimitReader(f, MaxImageBytes+1))
	closeErr := f.Close()
	if err != nil {
		return "", err
	}
	if closeErr != nil {
		return "", closeErr
	}
	if len(data) > MaxImageBytes {
		return "", fmt.Errorf("image is too large (max %d bytes)", MaxImageBytes)
	}
	if _, err := Validate(data); err != nil {
		return "", err
	}
	if rel, err := RelativePath(docPath, srcPath); err == nil {
		return rel, nil
	}
	return ImportBytes(docPath, filepath.Base(srcPath), data)
}

// WriteStream imports from r with a size cap, without loading an unbounded
// stream into memory. It is used when the shell copies a chosen file.
func WriteStream(docPath, name string, r io.Reader) (string, error) {
	data, err := io.ReadAll(io.LimitReader(r, MaxImageBytes+1))
	if err != nil {
		return "", err
	}
	if len(data) > MaxImageBytes {
		return "", fmt.Errorf("image is too large (max %d bytes)", MaxImageBytes)
	}
	return ImportBytes(docPath, name, data)
}

func pathToMarkdown(docPath, target string) (string, error) {
	rel, err := RelativePath(docPath, target)
	if err != nil {
		return "", err
	}
	return rel, nil
}

// MarkdownImage builds a Markdown image reference. The alt text is escaped
// for brackets/backslashes and flattened to one line; the destination is
// wrapped in angle brackets when it contains whitespace or parentheses that
// would end the link.
func MarkdownImage(alt, dest string) string {
	alt = strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ").Replace(alt)
	alt = strings.ReplaceAll(alt, "\\", "\\\\")
	alt = strings.ReplaceAll(alt, "[", "\\[")
	alt = strings.ReplaceAll(alt, "]", "\\]")
	if strings.ContainsAny(dest, " \t()<>\n\r") {
		dest = "<" + strings.NewReplacer("<", "%3C", ">", "%3E", "\n", "", "\r", "").Replace(dest) + ">"
	}
	return "![" + alt + "](" + dest + ")"
}
