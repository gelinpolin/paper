package export

import (
	"strings"

	"github.com/egoist/mygo/ui/syntax"
)

// highlightCode converts a fenced code block to escaped HTML with token spans
// using MyGo's pure-Go syntax lexer. It returns false when the language is
// unknown or has no tokenizer, so the caller can emit plain escaped text.
// Token state carries across lines, matching the editor's fenced-code
// highlighting; offsets are UTF-8 byte offsets in the line.
func highlightCode(lang, code string) (string, bool) {
	if lang == "" || code == "" {
		return "", false
	}
	language := syntax.LanguageNamed(lang)
	if language == nil || language.Tokenizer == nil {
		return "", false
	}
	var b strings.Builder
	b.Grow(len(code) + len(code)/4)
	var state uint64
	var scratch []syntax.Token
	for pos := 0; pos < len(code); {
		end := len(code)
		if nl := strings.IndexByte(code[pos:], '\n'); nl >= 0 {
			end = pos + nl + 1
		}
		text := code[pos:end]
		line := text
		newline := strings.HasSuffix(line, "\n")
		if newline {
			line = line[:len(line)-1]
		}
		scratch, state = language.Tokenizer.Tokenize(line, state, scratch[:0])
		at := 0
		for _, tok := range scratch {
			stop := tok.End
			if stop > len(line) {
				stop = len(line)
			}
			if stop <= at {
				continue
			}
			class := highlightClass(tok.Kind)
			chunk := line[at:stop]
			if class == "" {
				b.WriteString(escapeText(chunk))
			} else {
				b.WriteString("<span class=\"")
				b.WriteString(class)
				b.WriteString("\">")
				b.WriteString(escapeText(chunk))
				b.WriteString("</span>")
			}
			at = stop
		}
		if at < len(line) {
			b.WriteString(escapeText(line[at:]))
		}
		if newline {
			b.WriteByte('\n')
		}
		pos = end
	}
	return b.String(), true
}

// highlightClass maps a MyGo syntax token kind to the export CSS class that
// matches the editor's default palette categories (shell.codeTokenKind keeps
// the same grouping).
func highlightClass(k syntax.TokenKind) string {
	switch k {
	case syntax.TokenKeyword, syntax.TokenOperator:
		return "hl-kw"
	case syntax.TokenType:
		return "hl-type"
	case syntax.TokenFunction, syntax.TokenMeta:
		return "hl-fn"
	case syntax.TokenProperty, syntax.TokenConstant, syntax.TokenNumber, syntax.TokenAttribute, syntax.TokenEscape:
		return "hl-prop"
	case syntax.TokenString, syntax.TokenLink, syntax.TokenCode:
		return "hl-str"
	case syntax.TokenRegexp, syntax.TokenTag, syntax.TokenInserted:
		return "hl-re"
	case syntax.TokenComment:
		return "hl-com"
	case syntax.TokenHeading:
		return "hl-head"
	case syntax.TokenDeleted:
		return "hl-del"
	case syntax.TokenStrong:
		return "hl-strong"
	case syntax.TokenEmphasis:
		return "hl-em"
	}
	return ""
}
