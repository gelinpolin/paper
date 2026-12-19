package shell

import (
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/markdown"
)

// codeLineTokens returns, per source line, the syntax tokens of fenced code
// blocks whose language MyGo's syntax package knows. The tokens are derived
// state like runs: a token's End is a source-byte offset from the line's
// first byte, including the hidden container prefix, and each list covers
// the whole line so the editor can map it through replacements. Lines of
// unknown, empty or Mermaid fences, indented code and every non-code line
// stay nil and keep the inline runs.
func codeLineTokens(doc *markdown.Doc) [][]editor.Token {
	if doc == nil {
		return nil
	}
	src := doc.Src()
	var out [][]editor.Token
	lines := lineCount(doc)
	for _, n := range doc.Nodes() {
		if n.Kind != markdown.CodeBlock || n.IsMermaid() || n.Lang == "" || len(n.CodeLines) == 0 {
			continue
		}
		lang := editor.LanguageNamed(n.Lang)
		if lang == nil || lang.Tokenizer == nil {
			continue
		}
		toks := make([][]editor.Token, len(n.CodeLines))
		var state uint64
		var scratch []editor.Token
		ok := true
		for k, start := range n.CodeLines {
			line := doc.LineOf(start)
			if line < 0 || line >= lines {
				ok = false
				break
			}
			lineStart, lineEnd := doc.LineStart(line), doc.LineTextEnd(line)
			if start < lineStart || start > lineEnd {
				ok = false
				break
			}
			text := src[start:lineEnd]
			scratch, state = lang.Tokenizer.Tokenize(text, state, scratch[:0])
			prefix := start - lineStart
			width := lineEnd - lineStart
			dst := make([]editor.Token, 0, len(scratch)+2)
			at := 0
			if prefix > 0 {
				dst = append(dst, editor.Token{End: prefix, Kind: editor.TokenText})
				at = prefix
			}
			for _, t := range scratch {
				end := prefix + t.End
				if end > width {
					end = width
				}
				if end <= at {
					continue
				}
				dst = append(dst, editor.Token{End: end, Kind: t.Kind})
				at = end
			}
			if at < width {
				dst = append(dst, editor.Token{End: width, Kind: editor.TokenText})
			}
			// dst is non-nil even for a blank line (make yields a non-nil
			// empty slice), so the line still overrides inline runs.
			toks[k] = dst
		}
		if !ok {
			continue
		}
		if out == nil {
			out = make([][]editor.Token, lines)
		}
		for k, start := range n.CodeLines {
			line := doc.LineOf(start)
			if line >= 0 && line < len(out) {
				out[line] = toks[k]
			}
		}
	}
	return out
}
