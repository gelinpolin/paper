package shell_test

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// coloredPixels counts painted pixels with a visibly chromatic color.
func coloredPixels(img *image.RGBA) int {
	n := 0
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			p := img.RGBAAt(x, y)
			lo, hi := p.R, p.R
			if p.G < lo {
				lo = p.G
			}
			if p.G > hi {
				hi = p.G
			}
			if p.B < lo {
				lo = p.B
			}
			if p.B > hi {
				hi = p.B
			}
			if p.A > 0 && int(hi)-int(lo) > 32 {
				n++
			}
		}
	}
	return n
}

// A recognized language paints token colors through the editor's theme;
// an unknown language with the same text stays monochrome, and neither
// render changes source bytes.
func TestCodeSyntaxHighlightRendersColors(t *testing.T) {
	const body = "func main() {\n\tx := 42 // 注释\n}\n"
	knownSrc := "```go\n" + body + "```\n"
	plainSrc := "```text\n" + body + "```\n"
	a, ta := blockApp(t, knownSrc)
	b, tb := blockApp(t, plainSrc)
	if got := a.Document().Buffer().String(); got != knownSrc {
		t.Fatalf("highlighted render changed source: %q", got)
	}
	if got := b.Document().Buffer().String(); got != plainSrc {
		t.Fatalf("plain render changed source: %q", got)
	}
	known, plain := ta.Image(), tb.Image()
	if bytes.Equal(known.Pix, plain.Pix) {
		t.Fatal("known-language and unknown-language renders are pixel-identical")
	}
	coloredKnown, coloredPlain := coloredPixels(known), coloredPixels(plain)
	if coloredKnown <= coloredPlain+100 {
		t.Fatalf("highlighted render has %d chromatic pixels, plain %d; expected a clear increase",
			coloredKnown, coloredPlain)
	}
}

// Changing a fence's language reparses and repaints; undo restores both the
// source and the colors.
func TestCodeSyntaxHighlightFollowsEditAndUndo(t *testing.T) {
	const src = "```go\nfunc main() { x := 42 }\n```\n"
	a, tr := blockApp(t, src)
	before := append([]byte(nil), tr.Image().Pix...)
	a.Document().Replace(3, 5, "text")
	a.Apply()
	tr.Frame()
	if bytes.Equal(before, tr.Image().Pix) {
		t.Fatal("changing the language from go to text did not change the render")
	}
	if !a.Document().Buffer().Undo() {
		t.Fatal("undo refused")
	}
	a.Apply()
	tr.Frame()
	if !bytes.Equal(before, tr.Image().Pix) {
		t.Fatal("undo did not restore the highlighted render")
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("undo left source %q, want %q", got, src)
	}
}

// Highlighting the source of quoted, list and CRLF documents never rewrites
// their exact bytes or line endings.
func TestCodeSyntaxHighlightKeepsExactBytes(t *testing.T) {
	for _, tc := range []struct {
		name string
		src  string
	}{
		{"go", "```go\nfunc main() {\n\tx := 42 // 注释\n}\n```\n"},
		{"quote", "> ```go\n> var 名称 = \"你好\"\n> ```\n"},
		{"list", "- item\n\n  ```html\n  <div class=\"x\">hi</div>\n  ```\n"},
		{"crlf", "```rust\r\nlet x = 1; // 注释\r\n```\r\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, tr := blockApp(t, tc.src)
			a.State().Select(len(tc.src), len(tc.src))
			a.Apply()
			tr.Frame()
			if got := string(a.Document().Bytes()); got != tc.src {
				t.Fatalf("bytes changed:\n got %q\nwant %q", got, tc.src)
			}
		})
	}
}

// Highlighting stays visible when the caret enters the block and reveals
// its fences, and the source stays unchanged.
func TestCodeSyntaxHighlightVisibleWhileRevealed(t *testing.T) {
	const src = "```go\nfunc main() { x := 42 } // 注释\n```\n"
	a, tr := blockApp(t, src)
	at := strings.Index(src, "func")
	a.State().Select(at, at)
	a.Apply()
	tr.Frame()
	if got := coloredPixels(tr.Image()); got <= 100 {
		t.Fatalf("revealed code block has only %d chromatic pixels", got)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("revealing changed source to %q", got)
	}
}

// Headless visual evidence of fenced code colors when asked for with
// PAPER_SCREENSHOT=1.
func TestCodeSyntaxHighlightScreenshot(t *testing.T) {
	if os.Getenv("PAPER_SCREENSHOT") != "1" {
		t.Skip("set PAPER_SCREENSHOT=1 to write docs/images/code-syntax-highlighting.png")
	}
	bt := "```"
	src := "# 代码高亮 / Syntax highlighting\n\n" +
		bt + "go\nfunc main() {\n\tx := 42 // 注释\n}\n" + bt + "\n\n" +
		bt + "javascript\nconst s = `hi ${name}`; // comment\nconsole.log(s)\n" + bt + "\n\n" +
		bt + "json\n{ \"kind\": \"Heading\", \"level\": 2 }\n" + bt + "\n\n" +
		bt + "html\n<div class=\"card\">你好</div> <!-- comment -->\n" + bt + "\n\n" +
		bt + "text\nplain fence stays plain\n" + bt + "\n"
	a, tr := blockApp(t, src)
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	dir := filepath.Join("..", "..", "docs", "images")
	path := filepath.Join(dir, "code-syntax-highlighting.png")
	f, err := os.CreateTemp(dir, ".code-syntax-highlighting-*.png")
	if err != nil {
		t.Fatal(err)
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if err := png.Encode(f, tr.Image()); err != nil {
		f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(tmp, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(tmp, path); err != nil {
		t.Fatal(err)
	}
}
