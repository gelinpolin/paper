// Package assets imports images into a Markdown document's assets folder and
// builds safe Markdown image references. It is pure Go so both the desktop
// shell and tests can use it without any UI dependency.
package assets

import (
	"bytes"
	"encoding/xml"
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
	"unicode/utf8"

	_ "golang.org/x/image/webp"
)

// MaxImageBytes bounds an imported raster image file. It matches the
// renderer's conservative memory budget and keeps a paste or drop from
// duplicating huge files unexpectedly. SVG imports use the smaller MaxSVGBytes
// cap because MyGo parses them as documents.
const MaxImageBytes = 32 << 20

// MaxSVGBytes bounds an imported SVG document.
const MaxSVGBytes = 4 << 20

// MaxImagePixels and MaxImageSide match the editor's image renderer limits.
const (
	MaxImagePixels = 64_000_000
	MaxImageSide   = 16384
)

// ErrNoDocumentPath reports that an untitled document has no folder to import
// beside; the caller should ask the user to save it first.
var ErrNoDocumentPath = errors.New("assets: the document has no path")

// SupportedExt reports whether path has an extension the editor can render
// (PNG, JPEG, GIF, WebP or SVG, case-insensitive).
func SupportedExt(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg":
		return true
	}
	return false
}

// Validate checks image bytes: non-empty, within the size limits, safe and
// well-formed SVG or decodable PNG/JPEG/GIF/WebP within the renderer's
// dimension limits.
func Validate(data []byte) (ext string, err error) {
	if len(data) == 0 {
		return "", errors.New("image is empty")
	}
	if len(data) > MaxImageBytes {
		return "", fmt.Errorf("image is too large (%d bytes)", len(data))
	}
	if looksLikeSVG(data) {
		if err := ValidateSVG(data); err != nil {
			return "", err
		}
		return ".svg", nil
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("not a supported PNG/JPEG/GIF/WebP/SVG image: %w", err)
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
	case "webp":
		return ".webp", nil
	default:
		return "", fmt.Errorf("unsupported image format %q", format)
	}
}

// looksLikeSVG reports whether data begins with markup that can carry an SVG
// root. A plain image's magic bytes never start with '<'.
func looksLikeSVG(data []byte) bool {
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	data = bytes.TrimSpace(data)
	return len(data) > 0 && data[0] == '<'
}

// ValidateSVG parses an SVG document to check that it is well formed, bounded
// and safe. MyGo draws SVG without executing scripts or fetching resources,
// but both import and the image loader refuse scripts, foreignObject and
// external URLs up front so an unsafe document is never copied into assets or
// drawn. MyGo-specific rendering support is checked separately by the loader,
// which falls back to the alt placeholder for unsupported documents.
func ValidateSVG(data []byte) error {
	if len(data) > MaxSVGBytes {
		return fmt.Errorf("SVG is too large (%d bytes, max %d)", len(data), MaxSVGBytes)
	}
	if !utf8.Valid(data) {
		return errors.New("SVG is not valid UTF-8")
	}
	const (
		maxSVGElements = 1 << 17
		maxSVGDepth    = 256
	)
	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.Strict = true
	depth, elements := 0, 0
	rootSeen, rootClosed := false, false
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("SVG is not well-formed XML: %w", err)
		}
		switch t := tok.(type) {
		case xml.Directive:
			return errors.New("SVG directives are not allowed")
		case xml.ProcInst:
			if t.Target != "xml" {
				return fmt.Errorf("SVG processing instruction %q is not allowed", t.Target)
			}
		case xml.StartElement:
			if rootClosed {
				return errors.New("SVG has more than one root element")
			}
			if elements++; elements > maxSVGElements {
				return errors.New("SVG has too many elements")
			}
			depth++
			if depth > maxSVGDepth {
				return errors.New("SVG is nested too deeply")
			}
			name := strings.ToLower(t.Name.Local)
			if depth == 1 {
				if name != "svg" {
					return fmt.Errorf("SVG root is <%s>, want <svg>", t.Name.Local)
				}
				rootSeen = true
			}
			switch name {
			case "script", "foreignobject", "iframe", "object", "embed", "handler":
				return fmt.Errorf("SVG element <%s> is not allowed", t.Name.Local)
			}
			for _, a := range t.Attr {
				if a.Name.Local == "xmlns" || a.Name.Space == "xmlns" {
					continue
				}
				an := strings.ToLower(a.Name.Local)
				if strings.HasPrefix(an, "on") {
					return fmt.Errorf("SVG event attribute %q is not allowed", a.Name.Local)
				}
				if av := strings.TrimSpace(a.Value); av != "" && unsafeSVGValue(av) {
					return fmt.Errorf("SVG attribute %q uses an external or unsafe URL", a.Name.Local)
				}
			}
		case xml.EndElement:
			if depth > 0 {
				depth--
			}
			if depth == 0 && rootSeen {
				rootClosed = true
			}
		case xml.CharData:
			// Style sheets may reference external resources; refuse the
			// common forms up front (MyGo also reports @import unsupported).
			trimmed := strings.ToLower(string(bytes.TrimSpace(t)))
			if strings.Contains(trimmed, "@import") || strings.Contains(trimmed, "javascript:") {
				return errors.New("SVG style contains an unsupported external or script reference")
			}
		}
	}
	if !rootSeen {
		return errors.New("SVG has no <svg> root element")
	}
	if depth != 0 {
		return errors.New("SVG is not well-formed XML: unclosed element")
	}
	return nil
}

// unsafeSVGValue reports whether an attribute value points at an external or
// script URL. Fragment references (#id) and data: URLs are allowed; MyGo never
// fetches a resource over the network and marks unsupported image sources.
func unsafeSVGValue(v string) bool {
	l := strings.ToLower(strings.TrimSpace(v))
	if strings.HasPrefix(l, "data:") || strings.HasPrefix(l, "#") {
		return false
	}
	if strings.HasPrefix(l, "//") || strings.HasPrefix(l, "javascript:") ||
		strings.HasPrefix(l, "vbscript:") || strings.HasPrefix(l, "file:") {
		return true
	}
	if strings.Contains(l, "://") {
		return true
	}
	if idx := strings.Index(l, "url("); idx >= 0 {
		rest := strings.TrimSpace(l[idx+4:])
		if !strings.HasPrefix(rest, "#") && !strings.HasPrefix(rest, "data:") {
			return true
		}
	}
	return false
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

// Import identifies one imported asset. Path is the forward-slash
// destination relative to the document; Created is the absolute path of a file
// newly written into assets/, or "" when an existing in-folder file was
// referenced in place.
type Import struct {
	Path    string
	Created string
}

// ImportBytes validates data as an image and writes it into
// <docDir>/assets/<name>, choosing a unique name if needed, and returns the
// folder-relative slash path (e.g. "assets/diagram.png").
func ImportBytes(docPath, name string, data []byte) (string, error) {
	imp, err := ImportBytesTracked(docPath, name, data)
	return imp.Path, err
}

// ImportBytesTracked is ImportBytes plus the newly created file path, so a
// caller can roll back a partially failed multi-image import without ever
// touching files that predate the batch.
func ImportBytesTracked(docPath, name string, data []byte) (Import, error) {
	if docPath == "" {
		return Import{}, ErrNoDocumentPath
	}
	ext, err := Validate(data)
	if err != nil {
		return Import{}, err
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
		return Import{}, err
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
			return Import{}, err
		}
		if _, err := f.Write(data); err != nil {
			f.Close()
			os.Remove(path)
			return Import{}, err
		}
		if err := f.Close(); err != nil {
			os.Remove(path)
			return Import{}, err
		}
		rel, err := pathToMarkdown(docPath, path)
		if err != nil {
			os.Remove(path)
			return Import{}, err
		}
		return Import{Path: rel, Created: path}, nil
	}
	return Import{}, errors.New("could not choose a unique asset name")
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
	imp, err := ImportFileTracked(docPath, srcPath)
	return imp.Path, err
}

// ImportFileTracked is ImportFile plus the newly created file path, so a
// failed batch can remove only copies it made and never an in-folder source.
func ImportFileTracked(docPath, srcPath string) (Import, error) {
	if docPath == "" {
		return Import{}, ErrNoDocumentPath
	}
	info, err := os.Stat(srcPath)
	if err != nil {
		return Import{}, err
	}
	if !info.Mode().IsRegular() {
		return Import{}, fmt.Errorf("%s is not a regular file", srcPath)
	}
	if info.Size() > MaxImageBytes {
		return Import{}, fmt.Errorf("image is too large (%d bytes)", info.Size())
	}
	f, err := os.Open(srcPath)
	if err != nil {
		return Import{}, err
	}
	data, err := io.ReadAll(io.LimitReader(f, MaxImageBytes+1))
	closeErr := f.Close()
	if err != nil {
		return Import{}, err
	}
	if closeErr != nil {
		return Import{}, closeErr
	}
	if len(data) > MaxImageBytes {
		return Import{}, fmt.Errorf("image is too large (max %d bytes)", MaxImageBytes)
	}
	if _, err := Validate(data); err != nil {
		return Import{}, err
	}
	if rel, err := RelativePath(docPath, srcPath); err == nil {
		return Import{Path: rel}, nil
	}
	return ImportBytesTracked(docPath, filepath.Base(srcPath), data)
}

// RemoveCreated deletes files created by a failed import batch. It refuses
// anything that is not a regular file directly inside the document's
// assets folder (following symlinks the same way imports do), so a bad path
// can never remove a pre-existing or user-owned file. It returns the removal
// errors; a missing file is not an error.
func RemoveCreated(docPath string, created []string) []error {
	if docPath == "" || len(created) == 0 {
		return nil
	}
	docAbs, err := filepath.Abs(docPath)
	if err != nil {
		return []error{err}
	}
	assetsAbs := filepath.Join(filepath.Dir(docAbs), "assets")
	realDoc, docErr := filepath.EvalSymlinks(filepath.Dir(docAbs))
	realAssets, assetsErr := filepath.EvalSymlinks(assetsAbs)
	var errs []error
	for _, p := range created {
		if p == "" {
			continue
		}
		abs, err := filepath.Abs(p)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		abs = filepath.Clean(abs)
		if filepath.Dir(abs) != filepath.Clean(assetsAbs) {
			errs = append(errs, fmt.Errorf("refusing to remove %s: not inside the assets folder", p))
			continue
		}
		if docErr == nil && assetsErr == nil {
			realPath, err := filepath.EvalSymlinks(abs)
			if err == nil {
				rel, rerr := filepath.Rel(realDoc, realPath)
				if rerr != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) ||
					filepath.Dir(realPath) != filepath.Clean(realAssets) {
					errs = append(errs, fmt.Errorf("refusing to remove %s: outside the document folder", p))
					continue
				}
			}
		}
		info, err := os.Lstat(abs)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			errs = append(errs, err)
			continue
		}
		if !info.Mode().IsRegular() {
			errs = append(errs, fmt.Errorf("refusing to remove %s: not a regular file", p))
			continue
		}
		if err := os.Remove(abs); err != nil && !errors.Is(err, os.ErrNotExist) {
			errs = append(errs, err)
		}
	}
	return errs
}

// WriteStream imports from r with a size cap, without loading an unbounded
// stream into memory. It is used when the shell copies a chosen file.
func WriteStream(docPath, name string, r io.Reader) (string, error) {
	imp, err := WriteStreamTracked(docPath, name, r)
	return imp.Path, err
}

// WriteStreamTracked is WriteStream plus the newly created file path.
func WriteStreamTracked(docPath, name string, r io.Reader) (Import, error) {
	data, err := io.ReadAll(io.LimitReader(r, MaxImageBytes+1))
	if err != nil {
		return Import{}, err
	}
	if len(data) > MaxImageBytes {
		return Import{}, fmt.Errorf("image is too large (max %d bytes)", MaxImageBytes)
	}
	return ImportBytesTracked(docPath, name, data)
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
