// Package assets imports images into a Markdown document's assets folder and
// builds safe Markdown image references. It is pure Go so both the desktop
// shell and tests can use it without any UI dependency.
package assets

import (
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/url"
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

// MaxSVGEmbeddedDepth bounds recursive data:image/svg+xml documents embedded
// in attributes.
const maxSVGEmbeddedDepth = 4

// ValidateSVG parses an SVG document to check that it is well formed, bounded
// and safe. MyGo draws SVG without executing scripts or fetching resources,
// but both import and the image loader refuse scripts, foreignObject, event
// attributes, external URLs and non-fragment url() references up front so an
// unsafe document is never copied into assets or drawn. Documents must be
// UTF-8 XML (legacy ISO-8859-1 declarations are refused, not transcoded).
// Embedded data:image/svg+xml URLs are decoded and validated recursively
// against the same rules; raster data URLs are allowed (MyGo marks <image>
// unsupported and the loader falls back to alt) while any other data type is
// refused. MyGo-specific rendering support is checked separately by the
// loader, which falls back to the alt placeholder for unsupported documents.
func ValidateSVG(data []byte) error {
	budget := MaxSVGBytes
	return validateSVGDepth(data, 0, &budget)
}

func validateSVGDepth(data []byte, embedded int, budget *int) error {
	if embedded > maxSVGEmbeddedDepth {
		return errors.New("SVG embeds too many nested SVG images")
	}
	if len(data) > MaxSVGBytes || len(data) > *budget {
		return fmt.Errorf("SVG is too large (%d bytes, max %d)", len(data), MaxSVGBytes)
	}
	*budget -= len(data)
	if !utf8.Valid(data) {
		return errors.New("SVG is not valid UTF-8")
	}
	const (
		maxSVGElements = 1 << 17
		maxSVGDepth    = 256
	)
	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.Strict = true
	depth, elements, styleDepth := 0, 0, 0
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
			if t.Target != "xml" || rootSeen {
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
			if name == "style" {
				styleDepth++
			}
			for _, a := range t.Attr {
				if a.Name.Local == "xmlns" || a.Name.Space == "xmlns" {
					continue
				}
				an := strings.ToLower(a.Name.Local)
				if strings.HasPrefix(an, "on") {
					return fmt.Errorf("SVG event attribute %q is not allowed", a.Name.Local)
				}
				av := strings.TrimSpace(a.Value)
				if av == "" {
					continue
				}
				// Only URL-bearing and style attributes receive URL/data
				// checks. Harmless text attributes (id, class, aria-*, data-*)
				// may legally contain strings such as "data:x" or "url(foo)".
				switch {
				case an == "style":
					if unsafeSVGStyleText(av) {
						return fmt.Errorf("SVG attribute %q uses an external or unsafe URL", a.Name.Local)
					}
					if err := validateSVGAttrData(av, embedded, budget); err != nil {
						return fmt.Errorf("SVG attribute %q: %w", a.Name.Local, err)
					}
				case an == "href" || an == "src":
					if unsafeSVGValue(av) {
						return fmt.Errorf("SVG attribute %q uses an external or unsafe URL", a.Name.Local)
					}
					if err := validateSVGAttrData(av, embedded, budget); err != nil {
						return fmt.Errorf("SVG attribute %q: %w", a.Name.Local, err)
					}
				case svgPresentationURLAttr(an):
					if unsafeSVGPresentationValue(av) {
						return fmt.Errorf("SVG attribute %q uses an external or unsafe URL", a.Name.Local)
					}
				}
			}
		case xml.EndElement:
			if depth > 0 {
				if strings.ToLower(t.Name.Local) == "style" && styleDepth > 0 {
					styleDepth--
				}
				depth--
			}
			if depth == 0 && rootSeen {
				rootClosed = true
			}
		case xml.CharData:
			if rootClosed {
				if len(bytes.TrimSpace(t)) > 0 {
					return errors.New("SVG has trailing content after </svg>")
				}
				continue
			}
			// Style sheets may reference external resources; refuse the
			// common forms up front (MyGo also reports @import unsupported).
			// Ordinary text/title/desc content is not CSS and is left alone.
			if styleDepth > 0 && unsafeSVGStyleText(string(t)) {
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
	if !rootClosed {
		return errors.New("SVG is not well-formed XML: missing closing </svg>")
	}
	return nil
}

// unsafeSVGValue reports whether an attribute value points at an external or
// script URL, or contains a non-fragment url(...) reference. Fragment
// references (#id) and a leading data: URL are allowed; data: URLs are checked
// by validateSVGAttrData, and MyGo never fetches a resource over the network.
func unsafeSVGValue(v string) bool {
	l := strings.ToLower(strings.TrimSpace(v))
	if l == "" || strings.HasPrefix(l, "#") {
		return false
	}
	if strings.HasPrefix(l, "//") || strings.HasPrefix(l, "javascript:") ||
		strings.HasPrefix(l, "vbscript:") || strings.HasPrefix(l, "file:") {
		return true
	}
	if strings.Contains(l, "://") {
		return true
	}
	for _, target := range svgURLTargets(l) {
		if !strings.HasPrefix(target, "#") {
			return true
		}
	}
	// A data: URL is only allowed as the whole value (href/src); a data: URL
	// embedded mid-value (for example in a style shorthand) is refused.
	if i := strings.Index(l, "data:"); i > 0 {
		return true
	}
	return false
}

// svgPresentationURLAttr reports whether an attribute may carry a paint/url
// reference (for example fill="url(#g)") and therefore needs fragment-only
// checking. Other attributes are not treated as URLs.
func svgPresentationURLAttr(name string) bool {
	switch name {
	case "fill", "stroke", "clip-path", "mask", "filter",
		"marker", "marker-start", "marker-mid", "marker-end",
		"cursor", "color-profile", "shape-inside", "offset-path":
		return true
	}
	return false
}

// unsafeSVGPresentationValue reports whether a paint/reference attribute has
// script text or a url(...) target that is not a fragment. Plain colour names
// and numeric values are always fine.
func unsafeSVGPresentationValue(v string) bool {
	l := strings.ToLower(strings.TrimSpace(v))
	if strings.Contains(l, "javascript:") || strings.Contains(l, "vbscript:") {
		return true
	}
	for _, target := range svgURLTargets(l) {
		if !strings.HasPrefix(target, "#") {
			return true
		}
	}
	return false
}

// unsafeSVGStyleText reports whether style text or a style attribute contains
// an @import, a script URL, or any url(...) reference that is not a fragment.
func unsafeSVGStyleText(s string) bool {
	l := strings.ToLower(s)
	if strings.Contains(l, "@import") || strings.Contains(l, "javascript:") ||
		strings.Contains(l, "vbscript:") || strings.Contains(l, "expression(") {
		return true
	}
	for _, target := range svgURLTargets(l) {
		if !strings.HasPrefix(target, "#") {
			return true
		}
	}
	return false
}

// svgURLTargets returns the trimmed target of each url(...) occurrence,
// lowering case and stripping one optional opening quote. A missing closing
// parenthesis reads to the end, which fails the fragment-only check unless it
// starts with #.
func svgURLTargets(s string) []string {
	var out []string
	for i := 0; i < len(s); {
		idx := strings.Index(s[i:], "url(")
		if idx < 0 {
			break
		}
		start := i + idx + len("url(")
		end := len(s)
		if closeIdx := strings.IndexByte(s[start:], ')'); closeIdx >= 0 {
			end = start + closeIdx
		}
		target := strings.TrimSpace(s[start:end])
		if len(target) > 0 && (target[0] == '"' || target[0] == '\'') {
			target = strings.TrimSpace(target[1:])
		}
		out = append(out, target)
		i = start
	}
	return out
}

// validateSVGAttrData scans an attribute value for data: URLs: every
// data:image/svg+xml payload is decoded and recursively validated; allowed
// raster data types are accepted (MyGo does not draw them and the loader
// falls back to alt); any other data type is refused.
func validateSVGAttrData(v string, embedded int, budget *int) error {
	for i := 0; i < len(v); {
		idx := strings.Index(strings.ToLower(v[i:]), "data:")
		if idx < 0 {
			break
		}
		start := i + idx
		end := len(v)
		for j := start; j < len(v); j++ {
			switch v[j] {
			case ')', ' ', '\t', '\r', '\n', '"', '\'':
				end = j
			}
			if end != len(v) {
				break
			}
		}
		if end <= start {
			end = start + len("data:")
		}
		if err := validateSVGDataURI(v[start:end], embedded, budget); err != nil {
			return err
		}
		i = end
		if i <= start {
			i = start + len("data:")
		}
	}
	return nil
}

// validateSVGDataURI validates one data: URL. Nested SVG documents are
// decoded (base64 or percent-encoded) and recursively checked with the same
// shared size budget and depth cap.
func validateSVGDataURI(raw string, embedded int, budget *int) error {
	if len(raw) < len("data:") || !strings.EqualFold(raw[:len("data:")], "data:") {
		return errors.New("malformed data URL")
	}
	comma := strings.IndexByte(raw, ',')
	if comma < 0 {
		return errors.New("SVG data URL has no data")
	}
	meta := raw[len("data:"):comma]
	payload := raw[comma+1:]
	parts := strings.Split(meta, ";")
	media := strings.ToLower(strings.TrimSpace(parts[0]))
	switch media {
	case "image/svg+xml":
		// validated below
	case "image/png", "image/jpeg", "image/jpg", "image/gif", "image/webp":
		// MyGo never draws raster <image> content; the loader reports the
		// document's <image> unsupported and falls back to alt.
		return nil
	default:
		return fmt.Errorf("SVG data URL type %q is not allowed", media)
	}
	isBase64 := false
	for _, part := range parts[1:] {
		if strings.EqualFold(strings.TrimSpace(part), "base64") {
			isBase64 = true
		}
	}
	var document []byte
	if isBase64 {
		var err error
		document, err = base64.StdEncoding.DecodeString(payload)
		if err != nil {
			document, err = base64.RawStdEncoding.DecodeString(strings.TrimRight(payload, "="))
		}
		if err != nil {
			return fmt.Errorf("SVG data URL base64: %w", err)
		}
	} else {
		decoded, err := url.PathUnescape(payload)
		if err != nil {
			return fmt.Errorf("SVG data URL payload: %w", err)
		}
		document = []byte(decoded)
	}
	if len(document) == 0 {
		return errors.New("SVG data URL is empty")
	}
	if len(document) > MaxSVGBytes || len(document) > *budget {
		return errors.New("SVG embedded data exceeds size limit")
	}
	return validateSVGDepth(document, embedded+1, budget)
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
