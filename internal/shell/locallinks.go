package shell

import (
	"errors"
	"net/url"
	"path/filepath"
	"strings"
)

// LocalLinkOpener opens an absolute local file or directory referenced by a
// Markdown link, optionally at a fragment (without the leading "#") inside a
// Markdown document. The desktop host decides whether to open Markdown in a
// tab or hand other paths to the system.
type LocalLinkOpener func(path, fragment string) error

// SetLocalLinkOpener installs the host callback for local file links. Without
// one, local links leave the document and selection untouched and report a
// status message.
func (a *App) SetLocalLinkOpener(fn LocalLinkOpener) { a.openLocalLink = fn }

var errLocalLinkNoDocPath = errors.New("document has no path")

// localLinkTarget resolves dest against the document at docPath. It reports
// recognized=false for external web/mail addresses and unsupported schemes;
// a relative path in an unsaved document is recognized with an error.
func localLinkTarget(docPath, dest string) (path, fragment string, recognized bool, err error) {
	dest = strings.TrimSpace(dest)
	if dest == "" || strings.HasPrefix(dest, "#") {
		return "", "", false, nil
	}
	if strings.HasPrefix(dest, "//") {
		return "", "", false, nil
	}
	raw := dest
	if i := strings.IndexByte(raw, '#'); i >= 0 {
		fragment = raw[i+1:]
		raw = raw[:i]
	}
	if i := strings.IndexByte(raw, '?'); i >= 0 {
		raw = raw[:i]
	}
	if raw == "" {
		return "", "", false, nil
	}
	// A URL scheme is ASCII alphanumerics, '+', '-' or '.' before ':'. A
	// one-letter scheme is a Windows drive path when followed by a slash.
	if i := schemeEnd(raw); i > 0 {
		scheme := strings.ToLower(raw[:i])
		if scheme == "file" {
			u, err := url.Parse(raw)
			if err != nil {
				return "", "", true, err
			}
			p := u.Path
			if u.Host != "" && u.Host != "localhost" {
				if filepath.Separator == '\\' {
					p = "//" + u.Host + u.Path
				} else {
					return "", "", true, errors.New("file URL has an unsupported host")
				}
			}
			raw = p
		} else if !(i == 1 && len(raw) > 2 && raw[1] == ':' && (raw[2] == '/' || raw[2] == '\\')) {
			return "", "", false, nil
		}
	} else if decoded, err := url.PathUnescape(raw); err == nil {
		raw = decoded
	} else {
		return "", "", true, err
	}
	if raw == "" {
		return "", "", false, nil
	}
	p := filepath.FromSlash(raw)
	if !filepath.IsAbs(p) {
		if docPath == "" {
			return "", "", true, errLocalLinkNoDocPath
		}
		p = filepath.Join(filepath.Dir(docPath), p)
	}
	return filepath.Clean(p), fragment, true, nil
}

// schemeEnd returns the index of the ':' ending a URL scheme, or -1 when raw
// does not begin with one.
func schemeEnd(raw string) int {
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		switch {
		case c == ':':
			if i == 0 {
				return -1
			}
			return i
		case c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z':
		case i > 0 && (c >= '0' && c <= '9' || c == '+' || c == '-' || c == '.'):
		default:
			return -1
		}
	}
	return -1
}
