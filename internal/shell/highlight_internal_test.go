package shell

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/markdown"
)

type tokenSpan struct {
	Text string
	Kind editor.TokenKind
}

// lineSpans returns the token spans of a source line after syntax
// highlighting, reconstructed from the contiguous token list the editor
// receives: each token's kind covers the bytes from the previous token's end
// to its own End, relative to the line's first byte.
func lineSpans(t *testing.T, src string, line int) []tokenSpan {
	t.Helper()
	doc := markdown.Parse(src)
	toks := codeLineTokens(doc)
	if line < 0 || line >= len(toks) || toks[line] == nil {
		t.Fatalf("line %d has no code tokens in %q (tokens %v)", line, src, toks)
	}
	ls, le := doc.LineStart(line), doc.LineTextEnd(line)
	text := doc.Src()[ls:le]
	at := 0
	var out []tokenSpan
	for _, tk := range toks[line] {
		if tk.End < at || tk.End > len(text) {
			t.Fatalf("line %d token end %d is out of order for %q (previous %d)", line, tk.End, text, at)
		}
		if tk.End > at {
			out = append(out, tokenSpan{Text: text[at:tk.End], Kind: tk.Kind})
		}
		at = tk.End
	}
	if at != len(text) {
		t.Fatalf("line %d tokens cover %d of %d bytes in %q", line, at, len(text), text)
	}
	return out
}

func kindOf(t *testing.T, spans []tokenSpan, text string) editor.TokenKind {
	t.Helper()
	for _, sp := range spans {
		if sp.Text == text {
			return sp.Kind
		}
	}
	t.Fatalf("no token %q in %+v", text, spans)
	return editor.TokenText
}

func TestCodeTokenKinds(t *testing.T) {
	cases := []struct {
		name string
		src  string
		line int
		want map[string]editor.TokenKind
	}{
		{
			name: "go",
			src:  "```go\nfunc main() {\n\tvar s string = \"hi\" // 注释\n\tx := 42\n}\n```\n",
			line: 2,
			want: map[string]editor.TokenKind{
				"var": editor.TokenKeyword, "string": editor.TokenType,
				"\"hi\"": editor.TokenString, "// 注释": editor.TokenComment,
			},
		},
		{
			name: "go function and number",
			src:  "```go\nfunc main() {\n\tvar s string = \"hi\" // 注释\n\tx := 42\n}\n```\n",
			line: 1,
			want: map[string]editor.TokenKind{"func": editor.TokenKeyword, "main": editor.TokenFunction},
		},
		{
			name: "rust",
			src:  "```rust\n// c\nlet mut x: usize = 1;\n```\n",
			line: 2,
			want: map[string]editor.TokenKind{
				"let": editor.TokenKeyword, "usize": editor.TokenType, "1": editor.TokenNumber,
			},
		},
		{
			name: "rust comment",
			src:  "```rust\n// c\nlet mut x: usize = 1;\n```\n",
			line: 1,
			want: map[string]editor.TokenKind{"// c": editor.TokenComment},
		},
		{
			name: "python",
			src:  "```python\ndef f(x):\n    s = \"hi\"  # c\n    return 1\n```\n",
			line: 1,
			want: map[string]editor.TokenKind{"def": editor.TokenKeyword, "f": editor.TokenFunction},
		},
		{
			name: "python string comment return",
			src:  "```python\ndef f(x):\n    s = \"hi\"  # c\n    return 1\n```\n",
			line: 2,
			want: map[string]editor.TokenKind{
				"\"hi\"": editor.TokenString, "# c": editor.TokenComment,
			},
		},
		{
			name: "javascript",
			src:  "```js\nconst a = `x${b}`;\nconsole.log(a); // c\n```\n",
			line: 1,
			want: map[string]editor.TokenKind{
				"const": editor.TokenKeyword, "`x": editor.TokenString,
				"${": editor.TokenEscape, "b": editor.TokenVariable,
				"`": editor.TokenString,
			},
		},
		{
			name: "json",
			src:  "```json\n{ \"kind\": \"Heading\", \"level\": 2 }\n```\n",
			line: 1,
			want: map[string]editor.TokenKind{
				"\"kind\"": editor.TokenProperty, "\"Heading\"": editor.TokenString, "2": editor.TokenNumber,
			},
		},
		{
			name: "html",
			src:  "```html\n<div class=\"x\">hi</div>\n<!-- c -->\n```\n",
			line: 1,
			want: map[string]editor.TokenKind{
				"div": editor.TokenTag, "class": editor.TokenAttribute, "\"x\"": editor.TokenString,
			},
		},
		{
			name: "html comment",
			src:  "```html\n<div class=\"x\">hi</div>\n<!-- c -->\n```\n",
			line: 2,
			want: map[string]editor.TokenKind{"<!-- c -->": editor.TokenComment},
		},
		{
			name: "css",
			src:  "```css\n.a { color: #fff; }\n/* c */\n```\n",
			line: 1,
			want: map[string]editor.TokenKind{
				"color": editor.TokenProperty, "#fff": editor.TokenNumber,
			},
		},
		{
			name: "sql",
			src:  "```sql\nSELECT a FROM t;\n```\n",
			line: 1,
			want: map[string]editor.TokenKind{"SELECT": editor.TokenKeyword, "FROM": editor.TokenKeyword},
		},
		{
			name: "yaml",
			src:  "```yaml\nkey: value\n# c\n```\n",
			line: 1,
			want: map[string]editor.TokenKind{"key": editor.TokenProperty},
		},
		{
			name: "toml",
			src:  "```toml\nkey = \"v\"\n```\n",
			line: 1,
			want: map[string]editor.TokenKind{"key": editor.TokenProperty, "\"v\"": editor.TokenString},
		},
		{
			name: "typescript",
			src:  "```ts\nconst x: number = 1;\n```\n",
			line: 1,
			want: map[string]editor.TokenKind{
				"const": editor.TokenKeyword, "number": editor.TokenType, "1": editor.TokenNumber,
			},
		},
		{
			name: "bash",
			src:  "```bash\necho \"hi\" # c\n```\n",
			line: 1,
			want: map[string]editor.TokenKind{
				"echo": editor.TokenFunction, "\"hi\"": editor.TokenString, "# c": editor.TokenComment,
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			spans := lineSpans(t, tc.src, tc.line)
			for text, kind := range tc.want {
				if got := kindOf(t, spans, text); got != kind {
					t.Errorf("token %q kind %v, want %v (spans %+v)", text, got, kind, spans)
				}
			}
		})
	}
}

// Language names use MyGo's case-insensitive aliases; unknown, empty, Mermaid
// and indented blocks stay plain, and fence lines are never tokenized.
func TestCodeHighlightLanguageChoice(t *testing.T) {
	recognized := []string{
		"go", "Go", "GOLANG", "go title=x", "js", "node", "ts", "py", "python3",
		"rs", "rust", "sh", "bash", "yml", "yaml", "toml", "json", "jsonc",
		"sql", "html", "xml", "css", "scss",
	}
	for _, lang := range recognized {
		sample := "var x = 1"
		if lang == "html" || lang == "xml" {
			sample = "<div class=\"x\">hi</div>"
		}
		src := "```" + lang + "\n" + sample + "\n```\n"
		doc := markdown.Parse(src)
		toks := codeLineTokens(doc)
		if len(toks) <= 1 || toks[1] == nil {
			t.Errorf("language %q produced no tokens", lang)
			continue
		}
		found := false
		for _, tk := range toks[1] {
			if tk.Kind != editor.TokenText {
				found = true
			}
		}
		if !found {
			t.Errorf("language %q produced only plain tokens: %v", lang, toks[1])
		}
		if toks[0] != nil || len(toks) > 2 && toks[2] != nil {
			t.Errorf("language %q tokenized a fence line: %v", lang, toks)
		}
	}
	for _, lang := range []string{"", "text", "plain", "mermaid", "notalanguage"} {
		src := "```" + lang + "\nvar x = 1\n```\n"
		if toks := codeLineTokens(markdown.Parse(src)); toks != nil {
			t.Errorf("language %q should stay plain, got %v", lang, toks)
		}
	}
	if toks := codeLineTokens(markdown.Parse("    var x = 1\n")); toks != nil {
		t.Errorf("indented code should stay plain, got %v", toks)
	}
}

// Tokenizer state carries across content lines for multi-line strings and
// block comments, and starts fresh in another block.
func TestCodeHighlightMultiLineState(t *testing.T) {
	t.Run("go raw string", func(t *testing.T) {
		src := "```go\ns := `first\nsecond` // end\n```\n"
		line1 := lineSpans(t, src, 1)
		if got := kindOf(t, line1, "`first"); got != editor.TokenString {
			t.Fatalf("first line raw string kind %v (spans %+v)", got, line1)
		}
		line2 := lineSpans(t, src, 2)
		if got := kindOf(t, line2, "second`"); got != editor.TokenString {
			t.Fatalf("second line raw string kind %v (spans %+v)", got, line2)
		}
		if got := kindOf(t, line2, "// end"); got != editor.TokenComment {
			t.Fatalf("second line trailing comment kind %v (spans %+v)", got, line2)
		}
	})
	t.Run("go block comment", func(t *testing.T) {
		src := "```go\n/* first\nsecond */ var x = 1\n```\n"
		if got := kindOf(t, lineSpans(t, src, 1), "/* first"); got != editor.TokenComment {
			t.Fatalf("first comment line kind %v", got)
		}
		line2 := lineSpans(t, src, 2)
		if got := kindOf(t, line2, "second */"); got != editor.TokenComment {
			t.Fatalf("second comment line kind %v (spans %+v)", got, line2)
		}
		if got := kindOf(t, line2, "var"); got != editor.TokenKeyword {
			t.Fatalf("code after comment kind %v (spans %+v)", got, line2)
		}
	})
	t.Run("js template", func(t *testing.T) {
		src := "```js\nconst s = `a\nplain`; // after\n```\n"
		line2 := lineSpans(t, src, 2)
		if got := kindOf(t, line2, "plain`"); got != editor.TokenString {
			t.Fatalf("template continuation kind %v (spans %+v)", got, line2)
		}
		if got := kindOf(t, line2, "// after"); got != editor.TokenComment {
			t.Fatalf("trailing comment kind %v (spans %+v)", got, line2)
		}
	})
	t.Run("two blocks", func(t *testing.T) {
		src := "```go\n/* broken\n```\n\n```go\nvar y = 1\n```\n"
		line := lineSpans(t, src, 5)
		if got := kindOf(t, line, "var"); got != editor.TokenKeyword {
			t.Fatalf("second block did not start in a fresh state: %+v", line)
		}
	})
}

// Hidden container prefixes are plain text in the source-line token list,
// and CJK/emoji tokens keep byte-accurate source offsets.
func TestCodeHighlightContainersAndCJK(t *testing.T) {
	t.Run("quote", func(t *testing.T) {
		src := "> ```go\n> var 名称 = \"你好\" // 注释\n> ```\n"
		spans := lineSpans(t, src, 1)
		if len(spans) == 0 || spans[0].Text != "> " || spans[0].Kind != editor.TokenText {
			t.Fatalf("quote prefix token %+v (spans %+v)", spans[0], spans)
		}
		if got := kindOf(t, spans, "var"); got != editor.TokenKeyword {
			t.Fatalf("var kind %v", got)
		}
		if got := kindOf(t, spans, "\"你好\""); got != editor.TokenString {
			t.Fatalf("CJK string kind %v", got)
		}
		if got := kindOf(t, spans, "// 注释"); got != editor.TokenComment {
			t.Fatalf("CJK comment kind %v", got)
		}
	})
	t.Run("list", func(t *testing.T) {
		src := "- item\n\n  ```go\n  x := 1\n  ```\n\n"
		spans := lineSpans(t, src, 3)
		if len(spans) == 0 || spans[0].Text != "  " || spans[0].Kind != editor.TokenText {
			t.Fatalf("list prefix token %+v (spans %+v)", spans[0], spans)
		}
		if got := kindOf(t, spans, "x"); got != editor.TokenVariable {
			t.Fatalf("x kind %v", got)
		}
		if got := kindOf(t, spans, "1"); got != editor.TokenNumber {
			t.Fatalf("number kind %v", got)
		}
	})
	t.Run("quote in list", func(t *testing.T) {
		src := "> - item\n>\n>   ```go\n>   x := 1\n>   ```\n"
		spans := lineSpans(t, src, 3)
		if len(spans) == 0 || spans[0].Text != ">   " || spans[0].Kind != editor.TokenText {
			t.Fatalf("quote list prefix token %+v (spans %+v)", spans[0], spans)
		}
		if got := kindOf(t, spans, "x"); got != editor.TokenVariable {
			t.Fatalf("x kind %v", got)
		}
	})
	t.Run("emoji", func(t *testing.T) {
		src := "```python\ns = \"😀\"  # 🚀\n```\n"
		spans := lineSpans(t, src, 1)
		if got := kindOf(t, spans, "\"😀\""); got != editor.TokenString {
			t.Fatalf("emoji string kind %v (spans %+v)", got, spans)
		}
		if got := kindOf(t, spans, "# 🚀"); got != editor.TokenComment {
			t.Fatalf("emoji comment kind %v (spans %+v)", got, spans)
		}
	})
}

// A blank code line gets an empty non-nil token list so it still overrides
// inline runs; the source bytes are never changed by tokenization.
func TestCodeHighlightBlankLineOverride(t *testing.T) {
	src := "```go\n\nvar x = 1\n```\n"
	doc := markdown.Parse(src)
	toks := codeLineTokens(doc)
	if len(toks) <= 2 || toks[1] == nil || len(toks[1]) != 0 {
		t.Fatalf("blank code line tokens %#v, want a non-nil empty list", toks[1])
	}
	if doc.Src() != src {
		t.Fatalf("source changed to %q", doc.Src())
	}
	if strings.Count(doc.Src(), "\n") != strings.Count(src, "\n") {
		t.Fatal("tokenization changed line count")
	}
}

// The full fixture parses and tokenizes without panicking, with colored
// tokens on its known-language fences and plain output for unknown fences.
func TestCodeHighlightCorpus(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "all-features.md"))
	if err != nil {
		t.Fatal(err)
	}
	src := string(data)
	doc := markdown.Parse(src)
	toks := codeLineTokens(doc)
	colored, plain := 0, 0
	for _, line := range toks {
		if line == nil {
			continue
		}
		hasKind := false
		for _, tk := range line {
			if tk.Kind != editor.TokenText {
				hasKind = true
				break
			}
		}
		if hasKind {
			colored++
		} else {
			plain++
		}
	}
	if colored < 10 {
		t.Fatalf("fixture has only %d colored code lines", colored)
	}
	if plain == 0 {
		t.Fatal("fixture's unknown/no-language/Mermaid fences produced no plain lines")
	}
	if doc.Src() != src {
		t.Fatal("tokenization changed the fixture source")
	}
}

// An open fence still tokenizes its content lines to the end of the source;
// the fence line itself has no override.
func TestCodeHighlightOpenFence(t *testing.T) {
	src := "a\n\n```python\ndef f():\n    return 1\n"
	spans := lineSpans(t, src, 4)
	if got := kindOf(t, spans, "return"); got != editor.TokenKeyword {
		t.Fatalf("open-fence return kind %v (spans %+v)", got, spans)
	}
	if got := kindOf(t, spans, "1"); got != editor.TokenNumber {
		t.Fatalf("open-fence number kind %v (spans %+v)", got, spans)
	}
	doc := markdown.Parse(src)
	toks := codeLineTokens(doc)
	if len(toks) <= 2 || toks[2] != nil {
		t.Fatalf("open fence line got tokens: %v", toks)
	}
}

// Invalid UTF-8, NULs, long lines and unknown language bytes stay safe and
// leave the source byte-identical.
func TestCodeHighlightMalformedInput(t *testing.T) {
	long := strings.Repeat("a", 100000)
	for _, tc := range []struct {
		name string
		src  string
	}{
		{"invalid utf8", "```go\nvar s = \"\xff\xfe\" // \x00\n```\n"},
		{"nul", "```go\n\x00\x01var\n```\n"},
		{"unclosed", "```go\nfunc f() {\n\treturn\n"},
		{"long line", "```go\nvar x = \"" + long + "\"\n```\n"},
		{"bad language", "```\xff\nvar x = 1\n```\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := markdown.Parse(tc.src)
			_ = codeLineTokens(doc)
			if doc.Src() != tc.src {
				t.Fatalf("source changed to %q", doc.Src())
			}
		})
	}
}

// The app parses normalized LF snapshots; CRLF and CR files still keep their
// own bytes and line endings while highlighting the normalized code line.
func TestCodeHighlightNormalizedLineEndings(t *testing.T) {
	for _, tc := range []struct {
		name string
		src  string
		lf   string
	}{
		{"crlf", "```go\r\nvar x = 1 // c\r\n```\r\n", "```go\nvar x = 1 // c\n```\n"},
		{"cr", "```go\rvar x = 1 // c\r```\r", "```go\nvar x = 1 // c\n```\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := document.New("", tc.src)
			if doc.Src() != tc.lf {
				t.Fatalf("normalized source %q, want %q", doc.Src(), tc.lf)
			}
			line := lineSpans(t, doc.Src(), 1)
			if got := kindOf(t, line, "var"); got != editor.TokenKeyword {
				t.Fatalf("var kind %v (spans %+v)", got, line)
			}
			if got := kindOf(t, line, "// c"); got != editor.TokenComment {
				t.Fatalf("comment kind %v (spans %+v)", got, line)
			}
			if got := string(doc.Bytes()); got != tc.src {
				t.Fatalf("bytes changed to %q, want %q", got, tc.src)
			}
		})
	}
}

// The padded-tab fallback keeps the fence plain in the shell as well.
func TestCodeHighlightPaddedTabStaysPlain(t *testing.T) {
	for _, src := range []string{
		"- item\n\n\t```go\n\tx := 1\n\t```\n",
		"- item\n\n \t```go\n \tx := 1\n \t```\n",
	} {
		doc := markdown.Parse(src)
		if toks := codeLineTokens(doc); toks != nil {
			t.Fatalf("padded block was highlighted: %v", toks)
		}
		if doc.Src() != src {
			t.Fatalf("source changed to %q", doc.Src())
		}
	}
}

// The token cache reuses blocks whose language, line prefixes and content are
// unchanged even when lines move, and rebuilds on content/language/prefix
// changes or a different block.
func TestCodeTokenCacheReuseAndInvalidation(t *testing.T) {
	var c codeTokenCache
	const src = "```go\nvar x = 1 // c\n```\n\ntail\n"
	first := c.lines(markdown.Parse(src))
	if c.builds != 1 {
		t.Fatalf("first parse built %d blocks, want 1", c.builds)
	}
	if first == nil || first[1] == nil {
		t.Fatalf("no tokens: %v", first)
	}
	second := c.lines(markdown.Parse(src))
	if c.builds != 1 {
		t.Fatalf("unchanged parse rebuilt: %d", c.builds)
	}
	if len(second) != len(first) || len(second[1]) != len(first[1]) {
		t.Fatalf("cached output changed shape: %v vs %v", first, second)
	}
	for i := range first {
		if (first[i] == nil) != (second[i] == nil) {
			t.Fatalf("line %d nil mismatch", i)
		}
		if first[i] != nil && len(first[i]) != len(second[i]) {
			t.Fatalf("line %d token count changed", i)
		}
	}

	// The same block moved down two lines reuses the cached tokens.
	moved := c.lines(markdown.Parse("intro\n\n" + src))
	if c.builds != 1 {
		t.Fatalf("moved block rebuilt: %d", c.builds)
	}
	if moved[3] == nil || moved[2] != nil || moved[4] != nil {
		t.Fatalf("moved block landed on wrong lines: %v", moved)
	}

	// Editing code content, the language, or the hidden prefix invalidates.
	c.lines(markdown.Parse("```go\nlet x = 1 // c\n```\n"))
	if c.builds != 2 {
		t.Fatalf("content edit did not rebuild: %d", c.builds)
	}
	c.lines(markdown.Parse("```python\nlet x = 1 // c\n```\n"))
	if c.builds != 3 {
		t.Fatalf("language change did not rebuild: %d", c.builds)
	}
	c.lines(markdown.Parse("> ```python\n> let x = 1 // c\n> ```\n"))
	if c.builds != 4 {
		t.Fatalf("prefix change did not rebuild: %d", c.builds)
	}

	// Two identical blocks share one build and map to both line ranges.
	var dup codeTokenCache
	both := dup.lines(markdown.Parse("```go\nvar x = 1\n```\n\n```go\nvar x = 1\n```\n"))
	if dup.builds != 1 {
		t.Fatalf("identical blocks built %d times, want 1", dup.builds)
	}
	if both[1] == nil || both[5] == nil {
		t.Fatalf("duplicate block tokens missing: %v", both)
	}
	for i := range both[1] {
		if both[1][i] != both[5][i] {
			t.Fatalf("identical blocks disagree at token %d", i)
		}
	}
}

func TestCodeTokenCacheBounded(t *testing.T) {
	var b strings.Builder
	for i := 0; i < codeCacheEntries+8; i++ {
		fmt.Fprintf(&b, "```go\nx := %d\n```\n\n", i)
	}
	doc := markdown.Parse(b.String())
	var c codeTokenCache
	if got := c.lines(doc); got == nil {
		t.Fatal("no tokens for bounded doc")
	}
	if c.builds != codeCacheEntries+8 {
		t.Fatalf("built %d blocks, want %d", c.builds, codeCacheEntries+8)
	}
	if len(c.entries) > codeCacheEntries {
		t.Fatalf("cache holds %d entries, bound %d", len(c.entries), codeCacheEntries)
	}
	if c.bytes > codeCacheBytes {
		t.Fatalf("cache holds %d bytes, bound %d", c.bytes, codeCacheBytes)
	}
}

// A single block whose estimated tokens exceed the whole cache budget is not
// cached at all and does not flush existing entries.
func TestCodeTokenCacheSingleBlockOverBudget(t *testing.T) {
	var c codeTokenCache
	small := [][]editor.Token{{{End: 1, Kind: editor.TokenText}}}
	keySmall := [32]byte{99}
	c.store(keySmall, small)
	before := c.bytes

	big := make([][]editor.Token, 1)
	big[0] = make([]editor.Token, codeCacheBytes/codeTokenBytes+2)
	keyBig := [32]byte{100}
	if estimateBlockBytes(big) <= codeCacheBytes {
		t.Fatalf("test block estimate %d is not over budget %d", estimateBlockBytes(big), codeCacheBytes)
	}
	c.store(keyBig, big)
	if _, ok := c.entries[keyBig]; ok {
		t.Fatal("over-budget block was cached")
	}
	if _, ok := c.entries[keySmall]; !ok || c.bytes != before {
		t.Fatalf("over-budget store disturbed existing cache: bytes %d -> %d, entries %d", before, c.bytes, len(c.entries))
	}
}

// Byte-bound eviction removes the least recently used entry when a new block
// would push the cache past codeCacheBytes.
func TestCodeTokenCacheByteBoundEvictsOldest(t *testing.T) {
	var c codeTokenCache
	// Reuse one token slice for both synthetic blocks: only the cache's own
	// estimate matters here, so the test allocates half the budget once.
	tokens := make([]editor.Token, codeCacheBytes/(2*codeTokenBytes)+1)
	blockA := [][]editor.Token{tokens}
	blockB := [][]editor.Token{tokens}
	if b := estimateBlockBytes(blockA); b > codeCacheBytes {
		t.Fatalf("half-budget block estimate %d exceeds budget %d", b, codeCacheBytes)
	}
	if estimateBlockBytes(blockA)+estimateBlockBytes(blockB) <= codeCacheBytes {
		t.Fatal("two half-budget blocks do not exceed the cache budget")
	}
	keyA, keyB := [32]byte{1}, [32]byte{2}
	c.store(keyA, blockA)
	if len(c.entries) != 1 || c.bytes > codeCacheBytes {
		t.Fatalf("first block not cached within budget: entries %d bytes %d", len(c.entries), c.bytes)
	}
	c.store(keyB, blockB)
	if _, ok := c.entries[keyA]; ok {
		t.Fatal("oldest byte-bound entry was not evicted")
	}
	if _, ok := c.entries[keyB]; !ok {
		t.Fatal("newest byte-bound entry was not kept")
	}
	if c.bytes > codeCacheBytes {
		t.Fatalf("cache bytes %d exceed bound %d", c.bytes, codeCacheBytes)
	}
}

// Entry-bound eviction drops the least recently used block; re-storing an
// existing key refreshes its recency.
func TestCodeTokenCacheLRUOrder(t *testing.T) {
	var c codeTokenCache
	block := [][]editor.Token{{{End: 1, Kind: editor.TokenText}}}
	var keys [][32]byte
	for i := 0; i < codeCacheEntries; i++ {
		var k [32]byte
		k[0], k[1] = byte(i), byte(i>>8)
		keys = append(keys, k)
		c.store(k, block)
	}
	// Refresh the first entry, so the second is now the oldest.
	c.store(keys[0], block)
	var extra [32]byte
	extra[0], extra[1] = 0xff, 0xff
	c.store(extra, block)
	if len(c.entries) != codeCacheEntries {
		t.Fatalf("cache holds %d entries, want %d", len(c.entries), codeCacheEntries)
	}
	if _, ok := c.entries[keys[0]]; !ok {
		t.Error("refreshed entry was evicted")
	}
	if _, ok := c.entries[keys[1]]; ok {
		t.Error("oldest unrefreshed entry survived eviction")
	}
	if _, ok := c.entries[extra]; !ok {
		t.Error("new entry was evicted")
	}
}
