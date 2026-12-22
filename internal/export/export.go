// Package export converts Markdown source into a standalone HTML document.
//
// The package is pure Go and independent of the UI: it imports only the
// standard library and internal/markdown, whose parser is the editor's parser,
// so block constructs such as tables, fences, math, headings and inline
// markup follow the editor's semantics. The Markdown source is only read; it
// is never rewritten.
//
// Safety policy: generated documents contain no JavaScript. Text and
// attributes are HTML-escaped. Raw HTML blocks and inline tags are escaped as
// visible text rather than passed through, except that the paired editor
// spans <u>/<ins> and <sup>/<sub> are rendered as those semantic elements.
// HTML comments are dropped like editor metadata. Link and image URLs are
// restricted to relative references and a small set of safe schemes; unsafe
// schemes such as javascript:, vbscript: and data: produce no URL attribute.
// The standalone CSS is a package constant and does not depend on the input.
package export

import (
	"strings"
)

// Options controls document-level output. Title is used verbatim (escaped)
// for the HTML title; when empty the first heading's plain text is used, or
// "Untitled" when the document has no heading.
type Options struct {
	Title string
}

// HTML renders src as a full standalone HTML document with embedded CSS.
// Malformed or incomplete Markdown degrades to escaped readable text and
// never panics. HTML always returns a valid UTF-8 document; the error return
// is reserved for API symmetry and is currently always nil.
func HTML(src string, opts Options) ([]byte, error) {
	src = normalizeSource(src)
	root := newRenderer(src, make(map[string]bool))
	title := strings.TrimSpace(opts.Title)
	if title == "" {
		if outline := root.doc.Outline(); len(outline) > 0 {
			title = strings.TrimSpace(outline[0].Text)
		}
	}
	if title == "" {
		title = "Untitled"
	}

	var body strings.Builder
	root.renderBlocks(&body, false)

	var out strings.Builder
	out.Grow(body.Len() + len(documentCSS) + 512)
	out.WriteString("<!DOCTYPE html>\n")
	out.WriteString("<html lang=\"en\">\n")
	out.WriteString("<head>\n")
	out.WriteString("<meta charset=\"utf-8\">\n")
	out.WriteString("<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n")
	out.WriteString("<title>")
	out.WriteString(escapeText(title))
	out.WriteString("</title>\n")
	out.WriteString("<style>\n")
	out.WriteString(documentCSS)
	out.WriteString("</style>\n")
	out.WriteString("</head>\n")
	out.WriteString("<body>\n")
	out.WriteString("<main class=\"markdown-body\">\n")
	out.WriteString(body.String())
	if body.Len() > 0 && !strings.HasSuffix(body.String(), "\n") {
		out.WriteString("\n")
	}
	out.WriteString("</main>\n")
	out.WriteString("</body>\n")
	out.WriteString("</html>\n")
	return []byte(out.String()), nil
}

// normalizeSource folds CRLF and lone CR line endings to LF, rejects invalid
// UTF-8 bytes into U+FFFD, and strips a leading UTF-8 BOM. Markdown parsing
// and the renderer then work on one canonical coordinate system while the
// caller's source string is untouched.
func normalizeSource(src string) string {
	src = strings.ToValidUTF8(src, "\uFFFD")
	src = strings.TrimPrefix(src, "\uFEFF")
	src = strings.ReplaceAll(src, "\r\n", "\n")
	src = strings.ReplaceAll(src, "\r", "\n")
	return src
}

// escapeText escapes text for HTML character data. Quotes are left literal
// in text nodes; attributes use escapeAttr.
func escapeText(s string) string {
	if !strings.ContainsAny(s, "&<>") {
		return s
	}
	var b strings.Builder
	b.Grow(len(s) + 8)
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		default:
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

// escapeAttr escapes text for a double-quoted HTML attribute.
func escapeAttr(s string) string {
	if !strings.ContainsAny(s, "&<>\"'") {
		return s
	}
	var b strings.Builder
	b.Grow(len(s) + 8)
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '"':
			b.WriteString("&quot;")
		case '\'':
			b.WriteString("&#39;")
		default:
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

// documentCSS is deliberately small: a readable column, system fonts with
// CJK fallbacks, quiet rules for tables/code/quotes, and print adjustments.
const documentCSS = `:root {
  color-scheme: light dark;
  --fg: #1f2328;
  --bg: #ffffff;
  --muted: #5c6670;
  --border: #d0d7de;
  --surface: #f6f8fa;
  --accent: #0969da;
}
@media (prefers-color-scheme: dark) {
  :root {
    --fg: #e6edf3;
    --bg: #0d1117;
    --muted: #8b949e;
    --border: #30363d;
    --surface: #161b22;
    --accent: #58a6ff;
  }
}
* { box-sizing: border-box; }
html { font-size: 16px; }
body {
  margin: 0;
  color: var(--fg);
  background: var(--bg);
  font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Noto Sans",
    "Noto Sans CJK SC", "PingFang SC", "Microsoft YaHei", sans-serif;
  line-height: 1.7;
  -webkit-font-smoothing: antialiased;
}
.markdown-body {
  max-width: 52rem;
  margin: 0 auto;
  padding: 3rem 1.5rem 5rem;
  overflow-wrap: break-word;
}
h1, h2, h3, h4, h5, h6 {
  margin: 1.8em 0 0.6em;
  line-height: 1.25;
  font-weight: 650;
}
h1 { font-size: 2rem; border-bottom: 1px solid var(--border); padding-bottom: 0.3em; }
h2 { font-size: 1.55rem; border-bottom: 1px solid var(--border); padding-bottom: 0.25em; }
h3 { font-size: 1.3rem; }
h4 { font-size: 1.1rem; }
h5 { font-size: 1rem; }
h6 { font-size: 0.9rem; color: var(--muted); }
p, ul, ol, blockquote, pre, table, hr, figure { margin: 0 0 1em; }
a { color: var(--accent); text-underline-offset: 0.15em; }
code, pre, kbd, samp {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, "Liberation Mono", monospace;
  font-size: 0.9em;
}
code {
  background: var(--surface);
  border-radius: 4px;
  padding: 0.12em 0.35em;
}
pre {
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 6px;
  padding: 0.9em 1em;
  overflow-x: auto;
  line-height: 1.5;
}
pre code { background: transparent; padding: 0; border-radius: 0; }
blockquote {
  margin-left: 0;
  padding: 0.1em 1em;
  color: var(--muted);
  border-left: 4px solid var(--border);
}
blockquote > :last-child { margin-bottom: 0; }
ul, ol { padding-left: 1.8em; }
li > ul, li > ol { margin-top: 0.25em; }
li.task-list-item { list-style: none; }
li.task-list-item input[type="checkbox"] { margin: 0 0.45em 0 -1.35em; vertical-align: middle; }
table { border-collapse: collapse; width: auto; max-width: 100%; display: block; overflow-x: auto; }
th, td { border: 1px solid var(--border); padding: 0.45em 0.75em; text-align: left; }
th { background: var(--surface); font-weight: 600; }
hr { border: 0; border-top: 2px solid var(--border); margin: 2em 0; }
img { max-width: 100%; height: auto; border-radius: 4px; }
.math { font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; }
pre.math { white-space: pre-wrap; }
.raw-html { white-space: pre-wrap; color: var(--muted); }
::selection { background: #b6d7ff; color: #0b1f33; }
@media print {
  html { font-size: 11pt; }
  body { background: #fff; color: #000; }
  .markdown-body { max-width: none; padding: 0; }
  a { color: inherit; text-decoration: underline; }
  pre, blockquote, table, img { break-inside: avoid; }
  h1, h2, h3, h4, h5, h6 { break-after: avoid; }
}
`
