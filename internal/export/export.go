// Package export converts Markdown source into a standalone HTML document.
//
// The package is pure Go and independent of MyGo's UI stack: it imports the
// standard library, internal/markdown (the editor's parser, so block
// constructs follow editor semantics), internal/htmlcss, internal/math,
// internal/mermaid, and MyGo's pure-Go ui/syntax lexer (which imports only
// regexp and does not depend on package ui; the boundary test allows this
// single MyGo exception, documented in ADR 0047). PDF export additionally
// uses fpdf and x/image/sfnt. The Markdown source is only read; it is never
// rewritten.
//
// Rendering parity: raw HTML/CSS blocks and paired inline HTML reuse the
// editor's internal/htmlcss parser and cascade and emit a safe whitelist of
// tags with computed inline styles (editor-excluded mark/sup/sub/u/ins keep
// their semantic path without computed CSS); math is typeset statically as
// script-free inline SVG through internal/math; closed Mermaid fences render
// to static inline SVG through internal/mermaid after strict SVG
// element/attribute allowlist sanitization; fenced code uses MyGo's pure-Go
// syntax lexer with token CSS classes. Unsupported or unsafe raw HTML/CSS,
// math or Mermaid failures degrade to escaped source text.
//
// Safety policy: generated documents contain no JavaScript. Only whitelisted
// HTML tags and a small set of attributes are emitted; event handlers, <style>
// text and external loads are never copied. Text and attributes are
// HTML-escaped. HTML comments are dropped like editor metadata. Link, image
// and SVG URLs are restricted to relative references and a small set of safe
// schemes; unsafe schemes such as javascript:, vbscript: and data: produce no
// URL attribute or fall back to escaped text. Mermaid SVG is rebuilt from a
// strict allowlist (no active/embedded/HTML/MathML integration elements,
// non-local url()/href, CSS escapes or unsafe styles). The standalone CSS is a
// package constant and does not depend on the input (raw <style> rules only
// feed the computed styles that are serialized inline).
package export

import (
	"strings"
)

// Options controls document-level output. Title is used verbatim (escaped)
// for the HTML title; when empty the first heading's plain text is used, or
// "Untitled" when the document has no heading. Lang sets the HTML lang
// attribute as a BCP 47 tag; empty or invalid values fall back to "en".
type Options struct {
	Title string
	Lang  string
}

// normalizeLang validates a simple BCP 47-style language tag and falls back to
// "en" for empty or malformed input so the attribute can never inject markup.
func normalizeLang(lang string) string {
	lang = strings.TrimSpace(lang)
	if lang == "" || len(lang) > 35 {
		return "en"
	}
	for i := 0; i < len(lang); i++ {
		c := lang[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' {
			continue
		}
		return "en"
	}
	return lang
}

// HTML renders src as a full standalone HTML document with embedded CSS.
// Malformed or incomplete Markdown degrades to escaped readable text and
// never panics. HTML always returns a valid UTF-8 document; the error return
// is reserved for API symmetry and is currently always nil.
func HTML(src string, opts Options) ([]byte, error) {
	src = normalizeSource(src)
	root := newRenderer(src, make(map[string]bool))
	root.state.htmlRules = collectHTMLRules(root.doc)
	title := docTitle(root.doc, opts.Title)

	var body strings.Builder
	root.renderBlocks(&body, false)
	root.renderFootnotes(&body)

	var out strings.Builder
	out.Grow(body.Len() + len(documentCSS) + 512)
	out.WriteString("<!DOCTYPE html>\n")
	out.WriteString("<html lang=\"")
	out.WriteString(escapeAttr(normalizeLang(opts.Lang)))
	out.WriteString("\">\n")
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
  --danger: #cf222e;
  --hl-kw: #cf222e;
  --hl-type: #953800;
  --hl-fn: #8250df;
  --hl-prop: #0550ae;
  --hl-str: #0a3069;
  --hl-re: #116329;
  --hl-com: #6e7781;
  --hl-head: #0550ae;
  --hl-del: #82071e;
}
@media (prefers-color-scheme: dark) {
  :root {
    --fg: #e6edf3;
    --bg: #0d1117;
    --muted: #8b949e;
    --border: #30363d;
    --surface: #161b22;
    --accent: #58a6ff;
    --danger: #f85149;
    --hl-kw: #ff7b72;
    --hl-type: #ffa657;
    --hl-fn: #d2a8ff;
    --hl-prop: #79c0ff;
    --hl-str: #a5d6ff;
    --hl-re: #7ee787;
    --hl-com: #8b949e;
    --hl-head: #79c0ff;
    --hl-del: #ffa198;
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
.math-error { color: inherit; }
.math-inline.math-svg { max-width: 100%; height: auto; }
.math-display.math-svg { display: block; margin: 1em auto; max-width: 100%; height: auto; }
.raw-html { white-space: pre-wrap; color: var(--muted); }
.mermaid-diagram { margin: 1em 0; text-align: center; overflow-x: auto; }
.mermaid-diagram svg { max-width: 100%; height: auto; }
.hl-kw { color: var(--hl-kw); }
.hl-type { color: var(--hl-type); }
.hl-fn { color: var(--hl-fn); }
.hl-prop { color: var(--hl-prop); }
.hl-str { color: var(--hl-str); }
.hl-re { color: var(--hl-re); }
.hl-com { color: var(--hl-com); }
.hl-head { color: var(--hl-head); font-weight: 700; }
.hl-del { color: var(--hl-del); }
.hl-strong { font-weight: 700; }
.hl-em { font-style: italic; }
.markdown-alert { margin: 0 0 1em; padding: 0.15em 1em; border-left: 4px solid var(--accent); border-radius: 4px; background: var(--surface); }
.markdown-alert-note { border-left-color: #0969da; }
.markdown-alert-tip { border-left-color: #1a7f37; }
.markdown-alert-important { border-left-color: #8250df; }
.markdown-alert-warning { border-left-color: #9a6700; }
.markdown-alert-caution { border-left-color: #cf222e; }
.markdown-alert-title { margin: 0.45em 0 0.25em; font-weight: 650; }
.markdown-alert-note .markdown-alert-title { color: #0969da; }
.markdown-alert-tip .markdown-alert-title { color: #1a7f37; }
.markdown-alert-important .markdown-alert-title { color: #8250df; }
.markdown-alert-warning .markdown-alert-title { color: #9a6700; }
.markdown-alert-caution .markdown-alert-title { color: #cf222e; }
.markdown-alert > :last-child { margin-bottom: 0.55em; }
.footnotes { margin-top: 2.5em; padding-top: 1em; border-top: 1px solid var(--border); color: var(--muted); font-size: 0.92em; }
.footnotes ol { padding-left: 1.8em; }
.footnote-ref { font-size: 0.78em; line-height: 0; vertical-align: super; }
.footnote-ref a { text-decoration: none; }
.footnote-backref { text-decoration: none; }
.table-of-contents { margin: 0 0 1.4em; padding: 0.6em 1em; border: 1px solid var(--border); border-radius: 6px; background: var(--surface); }
.toc-list { list-style: none; margin: 0; padding: 0; }
.toc-item { margin: 0.15em 0; }
.toc-level-2 { padding-left: 1em; }
.toc-level-3 { padding-left: 2em; }
.toc-level-4 { padding-left: 3em; }
.toc-level-5 { padding-left: 4em; }
.toc-level-6 { padding-left: 5em; }
.toc-empty { margin: 0; color: var(--muted); }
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
