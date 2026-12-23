package htmlcss

import (
	stdhtml "html"
	"strings"
)

// Node is an HTML element or a text node. Text nodes have an empty Tag; the
// artificial root has Tag "#root".
type Node struct {
	Tag      string
	Text     string
	Attrs    map[string]string
	ID       string
	Classes  []string
	Children []*Node
	Parent   *Node
	Style    Style
}

// IsText reports whether n is a text node.
func (n *Node) IsText() bool { return n.Tag == "" }

// Attr returns an attribute value, or "" when absent.
func (n *Node) Attr(name string) string {
	if n == nil || n.Attrs == nil {
		return ""
	}
	return n.Attrs[strings.ToLower(name)]
}

// HasClass reports whether the element carries the class.
func (n *Node) HasClass(name string) bool {
	for _, c := range n.Classes {
		if c == name {
			return true
		}
	}
	return false
}

// TextContent concatenates all descendant text, including this node's text.
func (n *Node) TextContent() string {
	if n == nil {
		return ""
	}
	if n.IsText() {
		return n.Text
	}
	var b strings.Builder
	var walk func(*Node)
	walk = func(x *Node) {
		if x.IsText() {
			b.WriteString(x.Text)
			return
		}
		for _, c := range x.Children {
			walk(c)
		}
	}
	walk(n)
	return b.String()
}

// ParseFragment parses an HTML fragment into a tree. It tolerates malformed
// input the same way the rest of the preview does: unknown closing tags are
// ignored and unmatched opens close at the end. Comments, doctypes and
// processing instructions are skipped.
func ParseFragment(src string) *Node {
	root := &Node{Tag: "#root"}
	stack := []*Node{root}
	// HTML ignores one newline immediately after <pre>, <listing> and
	// <textarea> start tags so authors can begin the content on the next line.
	var stripLFNode *Node
	appendText := func(text string) {
		if text == "" {
			return
		}
		top := stack[len(stack)-1]
		if top == stripLFNode {
			stripLFNode = nil
			text = stripHTMLPreNewline(text)
			if text == "" {
				return
			}
		}
		if n := len(top.Children); n > 0 && top.Children[n-1].IsText() {
			top.Children[n-1].Text += text
			return
		}
		top.Children = append(top.Children, &Node{Text: text, Parent: top})
	}
	i := 0
	for i < len(src) {
		if src[i] != '<' {
			j := strings.IndexByte(src[i:], '<')
			if j < 0 {
				appendText(stdhtml.UnescapeString(src[i:]))
				break
			}
			appendText(stdhtml.UnescapeString(src[i : i+j]))
			i += j
			continue
		}
		if strings.HasPrefix(src[i:], "<!--") {
			end := strings.Index(src[i+4:], "-->")
			if end < 0 {
				break
			}
			i += 4 + end + 3
			continue
		}
		if i+1 < len(src) && (src[i+1] == '!' || src[i+1] == '?') {
			end := strings.IndexByte(src[i:], '>')
			if end < 0 {
				break
			}
			i += end + 1
			continue
		}
		stripLFNode = nil
		if i+1 < len(src) && src[i+1] == '/' {
			j := i + 2
			k := j
			for k < len(src) && isTagNameByte(src[k]) {
				k++
			}
			name := strings.ToLower(src[j:k])
			gt := strings.IndexByte(src[i:], '>')
			if gt < 0 {
				break
			}
			i += gt + 1
			if name == "" {
				continue
			}
			for s := len(stack) - 1; s > 0; s-- {
				if strings.EqualFold(stack[s].Tag, name) {
					stack = stack[:s]
					break
				}
			}
			continue
		}
		if i+1 >= len(src) || !isTagNameStart(src[i+1]) {
			appendText("<")
			i++
			continue
		}
		// Open tag.
		j := i + 1
		k := j
		for k < len(src) && isTagNameByte(src[k]) {
			k++
		}
		name := strings.ToLower(src[j:k])
		attrs, selfClosing, next, ok := parseAttrs(src, k)
		if !ok {
			appendText("<")
			i++
			continue
		}
		node := &Node{Tag: name, Attrs: attrs, Parent: stack[len(stack)-1]}
		if id := attrs["id"]; id != "" {
			node.ID = id
		}
		if cl := attrs["class"]; cl != "" {
			node.Classes = strings.Fields(cl)
		}
		parent := stack[len(stack)-1]
		parent.Children = append(parent.Children, node)
		i = next
		if rawTextTag(name) && !selfClosing {
			idx := findClosingTag(src, i, name)
			if idx < 0 {
				if i < len(src) {
					content := src[i:]
					if name == "textarea" {
						content = stripHTMLPreNewline(content)
					}
					if content != "" {
						node.Children = append(node.Children, &Node{Text: content, Parent: node})
					}
				}
				break
			}
			content := src[i:idx]
			if name == "textarea" {
				content = stripHTMLPreNewline(content)
			}
			if content != "" {
				node.Children = append(node.Children, &Node{Text: content, Parent: node})
			}
			gt := strings.IndexByte(src[idx+2+len(name):], '>')
			if gt < 0 {
				i = len(src)
			} else {
				i = idx + 2 + len(name) + gt + 1
			}
			continue
		}
		if !selfClosing && !voidTag(name) {
			stack = append(stack, node)
			if name == "pre" || name == "listing" {
				stripLFNode = node
			}
		}
	}
	return root
}

// stripHTMLPreNewline removes one leading LF or CRLF as HTML does for the
// first newline inside pre, listing and textarea elements.
func stripHTMLPreNewline(s string) string {
	if strings.HasPrefix(s, "\r\n") {
		return s[2:]
	}
	if strings.HasPrefix(s, "\n") {
		return s[1:]
	}
	return s
}

func parseAttrs(src string, i int) (attrs map[string]string, selfClosing bool, next int, ok bool) {
	attrs = map[string]string{}
	for i < len(src) {
		for i < len(src) && isSpace(src[i]) {
			i++
		}
		if i >= len(src) {
			return nil, false, 0, false
		}
		if src[i] == '>' {
			return attrs, false, i + 1, true
		}
		if src[i] == '/' && i+1 < len(src) && src[i+1] == '>' {
			return attrs, true, i + 2, true
		}
		j := i
		for j < len(src) && !isSpace(src[j]) && src[j] != '=' && src[j] != '>' && src[j] != '/' {
			j++
		}
		if j == i {
			// Skip an unexpected byte so a malformed tag does not spin.
			i++
			continue
		}
		name := strings.ToLower(src[i:j])
		i = j
		for i < len(src) && isSpace(src[i]) {
			i++
		}
		value := ""
		if i < len(src) && src[i] == '=' {
			i++
			for i < len(src) && isSpace(src[i]) {
				i++
			}
			if i < len(src) && (src[i] == '"' || src[i] == 39) {
				quote := src[i]
				i++
				start := i
				for i < len(src) && src[i] != quote {
					i++
				}
				value = src[start:i]
				if i < len(src) {
					i++
				}
			} else {
				start := i
				for i < len(src) && !isSpace(src[i]) && src[i] != '>' {
					i++
				}
				value = src[start:i]
			}
			value = stdhtml.UnescapeString(value)
		}
		attrs[name] = value
	}
	return nil, false, 0, false
}

func isTagNameStart(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func isTagNameByte(c byte) bool {
	return isTagNameStart(c) || c >= '0' && c <= '9' || c == '-' || c == ':' || c == '_'
}

// findClosingTag finds the closing tag of a raw-text element starting at
// from, comparing only ASCII case like HTML does. It works on bytes of the
// original string so non-ASCII characters whose case mapping changes byte
// length (such as U+023A) can never shift a slice out of range.
func findClosingTag(src string, from int, name string) int {
	for i := from; i+2+len(name) <= len(src); i++ {
		if src[i] != '<' || src[i+1] != '/' {
			continue
		}
		j := i + 2
		if !asciiEqualFoldTag(src[j:j+len(name)], name) {
			continue
		}
		k := j + len(name)
		if k < len(src) && !isSpace(src[k]) && src[k] != '>' {
			continue
		}
		return i
	}
	return -1
}

// asciiEqualFoldTag compares a tag name of equal length to a lower-case ASCII
// tag without changing byte lengths.
func asciiEqualFoldTag(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		c := a[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		if c != b[i] {
			return false
		}
	}
	return true
}

func rawTextTag(tag string) bool {
	switch tag {
	case "style", "script", "textarea", "title":
		return true
	}
	return false
}

// IsSkippedTag reports whether an element's source should never be drawn as
// preview content: style, script and document metadata.
func IsSkippedTag(tag string) bool {
	switch tag {
	case "style", "script", "head", "title", "meta", "link", "template", "noscript", "base", "param", "source", "track":
		return true
	}
	return false
}

func voidTag(tag string) bool {
	switch tag {
	case "area", "base", "br", "col", "embed", "hr", "img", "input", "link", "meta", "param", "source", "track", "wbr":
		return true
	}
	return false
}

// TagInfo is a parsed open or close tag.
type TagInfo struct {
	Name        string
	Attrs       map[string]string
	Closing     bool
	SelfClosing bool
	OK          bool
}

// ParseTag parses a single raw HTML tag such as <span style="color: red">.
// It reports OK false for comments, declarations and malformed input.
func ParseTag(raw string) TagInfo {
	if len(raw) < 3 || raw[0] != '<' {
		return TagInfo{}
	}
	i := 1
	closing := false
	if raw[i] == '/' {
		closing = true
		i++
	}
	if i >= len(raw) || !isTagNameStart(raw[i]) {
		return TagInfo{}
	}
	j := i
	for j < len(raw) && isTagNameByte(raw[j]) {
		j++
	}
	name := strings.ToLower(raw[i:j])
	if closing {
		return TagInfo{Name: name, Closing: true, OK: true}
	}
	attrs, selfClosing, _, ok := parseAttrs(raw, j)
	if !ok {
		return TagInfo{}
	}
	return TagInfo{Name: name, Attrs: attrs, SelfClosing: selfClosing, OK: true}
}
func StyleTexts(root *Node) []string {
	if root == nil {
		return nil
	}
	var out []string
	var walk func(*Node)
	walk = func(n *Node) {
		if n.IsText() {
			return
		}
		if strings.EqualFold(n.Tag, "style") {
			out = append(out, n.TextContent())
			return
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(root)
	return out
}
