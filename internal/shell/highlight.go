package shell

import (
	"crypto/sha256"
	"encoding/binary"

	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/markdown"
)

const (
	// codeCacheEntries and codeCacheBytes bound the per-app token cache, as
	// the Mermaid preview cache is bounded by similar limits.
	codeCacheEntries = 64
	codeCacheBytes   = 32 << 20
	// Approximate retained sizes for eviction accounting: a token slice's
	// struct plus its slice header. Exact sizes are platform-dependent; the
	// bound keeps memory in the same range without unsafe.
	codeTokenBytes = 16
	codeSliceBytes = 24
)

type codeCacheEntry struct {
	lines [][]editor.Token
	used  uint64
	bytes int
}

// codeTokenCache holds tokenized fenced code blocks keyed by language, line
// prefixes and content bytes. Apply reparses the document on every edit and
// selection change; reuse keeps unchanged blocks (and blocks moved on screen)
// from being tokenized again, while changed language/content/prefix misses.
// It lives on the UI thread with the App and is derived state only.
type codeTokenCache struct {
	entries map[[32]byte]*codeCacheEntry
	clock   uint64
	bytes   int
	builds  int
}

// tokenizeCodeBlock runs MyGo's tokenizer over one recognized fenced block,
// carrying state across its content lines and shifting token ends into
// source-line byte offsets (including the hidden container prefix).
func tokenizeCodeBlock(doc *markdown.Doc, n markdown.Node, lang *editor.Language, lines int, src string) ([][]editor.Token, bool) {
	toks := make([][]editor.Token, len(n.CodeLines))
	var state uint64
	var scratch []editor.Token
	first := doc.LineOf(n.CodeLines[0])
	for k, start := range n.CodeLines {
		line := first + k
		if line < 0 || line >= lines {
			return nil, false
		}
		lineStart, lineEnd := doc.LineStart(line), doc.LineTextEnd(line)
		if start < lineStart || start > lineEnd {
			return nil, false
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
			dst = append(dst, editor.Token{End: end, Kind: codeTokenKind(t.Kind)})
			at = end
		}
		if at < width {
			dst = append(dst, editor.Token{End: width, Kind: editor.TokenText})
		}
		// dst is non-nil even for a blank line (make yields a non-nil
		// empty slice), so the line still overrides inline runs.
		toks[k] = dst
	}
	return toks, true
}

// codeTokenKind maps fenced-code syntax tokens into the small category
// palette that shares MyGo's default colours, keeping the remaining token
// kinds free for composed prose faces. Every alias preserves the original
// default-theme colour: Variable/Punctuation/Invalid are ordinary text;
// Keyword/Operator red; Type orange; Function/Meta purple;
// Property/Constant/Number/Attribute/Escape blue; String/Link/Code cyan;
// Regexp/Tag/Inserted green; Comment gray; Heading blue bold; Deleted diff red;
// Strong/Emphasis keep bold/italic.
func codeTokenKind(k editor.TokenKind) editor.TokenKind {
	switch k {
	case editor.TokenVariable, editor.TokenPunctuation, editor.TokenInvalid:
		return editor.TokenText
	case editor.TokenKeyword, editor.TokenOperator:
		return editor.TokenKeyword
	case editor.TokenType:
		return editor.TokenType
	case editor.TokenFunction, editor.TokenMeta:
		return editor.TokenFunction
	case editor.TokenProperty, editor.TokenConstant, editor.TokenNumber, editor.TokenAttribute, editor.TokenEscape:
		return editor.TokenProperty
	case editor.TokenString, editor.TokenLink:
		return editor.TokenCode
	case editor.TokenRegexp, editor.TokenTag, editor.TokenInserted:
		return editor.TokenRegexp
	case editor.TokenHeading:
		return editor.TokenHeading
	case editor.TokenDeleted:
		return editor.TokenDeleted
	case editor.TokenStrong, editor.TokenEmphasis:
		return k
	case editor.TokenComment:
		return editor.TokenComment
	case editor.TokenCode:
		return editor.TokenCode
	}
	return editor.TokenText
}

// codeBlockKey identifies the tokenizer input of one block: its language, and
// each content line's hidden prefix length and source bytes. Offsets are not
// part of the key, so a block moved by edits elsewhere keeps its cache entry.
func codeBlockKey(doc *markdown.Doc, n markdown.Node) ([32]byte, bool) {
	var zero [32]byte
	h := sha256.New()
	var lenbuf [8]byte
	write := func(s string) {
		binary.LittleEndian.PutUint64(lenbuf[:], uint64(len(s)))
		h.Write(lenbuf[:])
		h.Write([]byte(s))
	}
	write(n.Lang)
	src := doc.Src()
	first := doc.LineOf(n.CodeLines[0])
	lines := lineCount(doc)
	for k, start := range n.CodeLines {
		line := first + k
		if line < 0 || line >= lines {
			return zero, false
		}
		lineStart, lineEnd := doc.LineStart(line), doc.LineTextEnd(line)
		if start < lineStart || start > lineEnd {
			return zero, false
		}
		binary.LittleEndian.PutUint64(lenbuf[:], uint64(start-lineStart))
		h.Write(lenbuf[:])
		write(src[start:lineEnd])
	}
	var key [32]byte
	h.Sum(key[:0])
	return key, true
}

func estimateBlockBytes(block [][]editor.Token) int {
	n := 0
	for _, line := range block {
		n += len(line)*codeTokenBytes + codeSliceBytes
	}
	return n
}

// store caches one tokenized block, evicting the least recently used entries
// past the count or byte bound. A single block larger than the whole budget
// is not cached rather than flushing everything else.
func (c *codeTokenCache) store(key [32]byte, block [][]editor.Token) {
	bytes := estimateBlockBytes(block)
	if bytes > codeCacheBytes {
		return
	}
	if c.entries == nil {
		c.entries = make(map[[32]byte]*codeCacheEntry)
	}
	if old := c.entries[key]; old != nil {
		c.bytes -= old.bytes
	}
	c.clock++
	c.entries[key] = &codeCacheEntry{lines: block, used: c.clock, bytes: bytes}
	c.bytes += bytes
	for len(c.entries) > codeCacheEntries || c.bytes > codeCacheBytes {
		var oldestKey [32]byte
		var oldest *codeCacheEntry
		first := true
		for k, e := range c.entries {
			if first || e.used < oldest.used {
				oldestKey, oldest, first = k, e, false
			}
		}
		if oldest == nil {
			return
		}
		c.bytes -= oldest.bytes
		delete(c.entries, oldestKey)
	}
}

// lines returns per-source-line syntax tokens for recognized fenced code
// blocks, reusing cached token lists for unchanged blocks.
func (c *codeTokenCache) lines(doc *markdown.Doc) [][]editor.Token {
	if doc == nil {
		return nil
	}
	src := doc.Src()
	lines := lineCount(doc)
	var out [][]editor.Token
	for _, n := range doc.Nodes() {
		if n.Kind != markdown.CodeBlock || n.IsMermaid() || n.Lang == "" || len(n.CodeLines) == 0 {
			continue
		}
		lang := editor.LanguageNamed(n.Lang)
		if lang == nil || lang.Tokenizer == nil {
			continue
		}
		key, ok := codeBlockKey(doc, n)
		if !ok {
			continue
		}
		var block [][]editor.Token
		if e := c.entries[key]; e != nil {
			c.clock++
			e.used = c.clock
			block = e.lines
		} else {
			block, ok = tokenizeCodeBlock(doc, n, lang, lines, src)
			if !ok {
				continue
			}
			c.builds++
			c.store(key, block)
		}
		if out == nil {
			out = make([][]editor.Token, lines)
		}
		first := doc.LineOf(n.CodeLines[0])
		for k := range n.CodeLines {
			line := first + k
			if line >= 0 && line < len(out) {
				out[line] = block[k]
			}
		}
	}
	return out
}

// codeLineTokens returns, per source line, the syntax tokens of fenced code
// blocks whose language MyGo's syntax package knows. The tokens are derived
// state like runs: a token's End is a source-byte offset from the line's
// first byte, including the hidden container prefix, and each list covers
// the whole line so the editor can map it through replacements. Lines of
// unknown, empty or Mermaid fences, indented code and every non-code line
// stay nil and keep the inline runs. This uncached form is for one-shot
// callers and tests; App.Apply uses its bounded codeTokenCache.
func codeLineTokens(doc *markdown.Doc) [][]editor.Token {
	var c codeTokenCache
	return c.lines(doc)
}
