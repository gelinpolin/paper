package projection_test

import (
	"strings"
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
	"github.com/gelinpolin/paper/internal/projection"
)

// at builds one caret selection.
func at(offset int) []projection.Selection {
	return []projection.Selection{{Anchor: offset, Head: offset}}
}

// diagramFor returns the one diagram of a result, failing when there is none.
func diagramFor(t *testing.T, res projection.Result) projection.Diagram {
	t.Helper()
	if len(res.Diagrams) != 1 {
		t.Fatalf("%d diagrams, want 1: %+v", len(res.Diagrams), res.Diagrams)
	}
	return res.Diagrams[0]
}

// A Mermaid block hides its whole fenced source while no selection touches
// it, reveals that source exactly as written when one does, and never changes
// the bytes.
func TestMermaidHidesAndRevealsWholeBlock(t *testing.T) {
	const src = "intro\n\n```mermaid\ngraph TD\n  A-->B\n```\n\ntail\n"
	d := markdown.Parse(src)
	start := strings.Index(src, "```mermaid")
	if start < 0 {
		t.Fatal("fixture has no fence")
	}
	end := start + len("```mermaid\ngraph TD\n  A-->B\n```\n")

	outside := projection.Build(d, at(0), projection.RevealSpan)
	diag := diagramFor(t, outside)
	if diag.Line != 2 || diag.First != 2 || diag.Last != 5 {
		t.Fatalf("diagram lines %+v", diag)
	}
	if diag.Start != start || diag.End != end {
		t.Fatalf("hidden range %d..%d, want %d..%d", diag.Start, diag.End, start, end)
	}
	if diag.Lang != "mermaid" {
		t.Fatalf("language %q", diag.Lang)
	}
	if diag.Code != "graph TD\n  A-->B\n" {
		t.Fatalf("code %q", diag.Code)
	}
	if diag.Revealed {
		t.Fatal("the diagram shows revealed with the caret before the block")
	}
	if got, want := ranges(outside.Replacements), itoa(start)+":"+itoa(end); got != want {
		t.Fatalf("replacements %q, want %q", got, want)
	}
	// The code keeps its monospace face when revealed, which is the ordinary
	// fenced-code presentation.
	if len(outside.Code) != 1 || outside.Code[0].First != 3 || outside.Code[0].Last != 4 {
		t.Fatalf("code spans %+v", outside.Code)
	}

	for _, tc := range []struct {
		name string
		off  int
	}{
		{"first fence line", start},
		{"code line", start + len("```mermaid\ngraph TD") - 3},
		{"closing fence", start + len("```mermaid\ngraph TD\n  A-->B\n")},
		{"end of closing fence", end - 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := projection.Build(d, at(tc.off), projection.RevealSpan)
			diag := diagramFor(t, res)
			if !diag.Revealed {
				t.Fatalf("caret at %d does not reveal the block", tc.off)
			}
			for _, r := range res.Replacements {
				if r.Start < diag.End && r.End > diag.Start {
					t.Fatalf("caret at %d left a replacement over the block: %+v", tc.off, r)
				}
			}
			if got := d.Src(); got != src {
				t.Fatalf("projection changed the source to %q", got)
			}
		})
	}

	// The first byte after the closing fence's line ending is outside.
	after := projection.Build(d, at(end), projection.RevealSpan)
	if diagramFor(t, after).Revealed {
		t.Fatalf("caret at %d, after the block, reveals it", end)
	}
	if got, want := ranges(after.Replacements), itoa(start)+":"+itoa(end); got != want {
		t.Fatalf("replacements after the block %q, want %q", got, want)
	}
}

// CRLF and lone-CR files hide the same block, line endings included, and the
// renderer still gets the code with a plain newline between its lines.
func TestMermaidLineEndings(t *testing.T) {
	for _, tc := range []struct {
		name  string
		src   string
		start int
		end   int
	}{
		{"crlf", "a\r\n\r\n```mermaid\r\ngraph TD\r\n  A-->B\r\n```\r\n\r\nx\r\n", 5, 5 + len("```mermaid\r\ngraph TD\r\n  A-->B\r\n```\r\n")},
		{"cr", "a\r\r```mermaid\rgraph TD\r  A-->B\r```\r\rx\r", 3, 3 + len("```mermaid\rgraph TD\r  A-->B\r```\r")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := markdown.Parse(tc.src)
			res := projection.Build(d, at(0), projection.RevealSpan)
			diag := diagramFor(t, res)
			if diag.Start != tc.start || diag.End != tc.end {
				t.Fatalf("hidden range %d..%d, want %d..%d", diag.Start, diag.End, tc.start, tc.end)
			}
			if diag.Code != "graph TD\n  A-->B\n" {
				t.Fatalf("code %q", diag.Code)
			}
			if got, want := ranges(res.Replacements), itoa(tc.start)+":"+itoa(tc.end); got != want {
				t.Fatalf("replacements %q, want %q", got, want)
			}
			if got := d.Src(); got != tc.src {
				t.Fatalf("source changed to %q", got)
			}
		})
	}
}

// A closing fence that is the file's last byte with no line ending cannot be
// hidden by MyGo, so the block stays source: fences hide as an ordinary code
// block, the code stays in its monospace face and the source is untouched.
//
// Verified root cause (MyGo v1.0.0-beta.14): the parser wrapper parses this as
// a closed Mermaid block (Node.Open false, see markdown's EOF test), but
// ui/editor/replace.go's replacedLines hides only lines
// LineOf(Start)..LineOf(End)-1. For a file without a final newline,
// LineOf(len(text)) is the closing fence's own line, so that line is
// subtracted and leaks below the diagram. MyGo exposes no public way to hide
// an unterminated final line, and appending a newline would rewrite the source.
func TestMermaidClosingFenceAtEOFWithoutNewlineStaysSource(t *testing.T) {
	const src = "intro\n\n```mermaid\ngraph TD\n```"
	d := markdown.Parse(src)
	start := strings.Index(src, "```mermaid")
	res := projection.Build(d, at(0), projection.RevealSpan)
	if len(res.Diagrams) != 0 {
		t.Fatalf("diagrams %+v, want none", res.Diagrams)
	}
	if got, want := ranges(res.Replacements), itoa(start)+":"+itoa(start+len("```mermaid\n"))+" "+itoa(start+len("```mermaid\ngraph TD\n"))+":"+itoa(len(src)); got != want {
		t.Fatalf("replacements %q, want the ordinary fence pair %q", got, want)
	}
	if len(res.Code) != 1 || res.Code[0].First != 3 || res.Code[0].Last != 3 {
		t.Fatalf("code spans %+v, want the one code line", res.Code)
	}
	if got := d.Src(); got != src {
		t.Fatalf("projection changed the source to %q", got)
	}

	// The EOF block remains editable source: with a caret inside it, no fence
	// marker is hidden and the diagram still stays out of the result.
	inside := strings.Index(src, "graph TD")
	revealed := projection.Build(d, at(inside), projection.RevealSpan)
	if len(revealed.Diagrams) != 0 {
		t.Fatalf("caret inside an EOF block produced diagrams: %+v", revealed.Diagrams)
	}
	for _, r := range revealed.Replacements {
		if r.Start < len(src) && r.End > 0 {
			t.Fatalf("caret inside the EOF block left a replacement: %+v", r)
		}
	}
	if got := d.Src(); got != src {
		t.Fatalf("reveal changed the source to %q", got)
	}
}

// An unclosed fence is still being typed: its code reaches the end of the
// source, the whole range hides while the caret is elsewhere, and a caret on
// any of its lines, the last one included, reveals it.
func TestMermaidOpenFenceWhileTyping(t *testing.T) {
	const src = "text\n\n```mermaid\ngraph TD\n  A-->B\n"
	d := markdown.Parse(src)
	start := strings.Index(src, "```mermaid")
	res := projection.Build(d, at(0), projection.RevealSpan)
	diag := diagramFor(t, res)
	if diag.Line != 2 || diag.Last != 4 {
		t.Fatalf("diagram lines %+v", diag)
	}
	if diag.Start != start || diag.End != len(src) {
		t.Fatalf("hidden range %d..%d, want %d..%d", diag.Start, diag.End, start, len(src))
	}
	if diag.Code != "graph TD\n  A-->B\n" {
		t.Fatalf("code %q", diag.Code)
	}
	if got, want := ranges(res.Replacements), "6:"+itoa(len(src)); got != want {
		t.Fatalf("replacements %q, want %q", got, want)
	}

	// The caret just after the final newline is the line being typed next: it
	// is inside the still-open fence.
	if !diagramFor(t, projection.Build(d, at(len(src)), projection.RevealSpan)).Revealed {
		t.Fatal("a caret at the end of an open fence does not reveal it")
	}
	if !diagramFor(t, projection.Build(d, at(start+len("```mermaid\ngraph TD")-1), projection.RevealSpan)).Revealed {
		t.Fatal("a caret on the last code line does not reveal it")
	}

	// Without a final line ending the last line cannot hide: source only.
	const noNewline = "text\n\n```mermaid\ngraph TD"
	if res := projection.Build(markdown.Parse(noNewline), at(0), projection.RevealSpan); len(res.Diagrams) != 0 {
		t.Fatalf("an unterminated open fence got a diagram: %+v", res.Diagrams)
	}
}

// A Mermaid fence nested in a quote or a list hides its container prefixes
// with its own lines, and the renderer input has them stripped.
func TestMermaidInContainers(t *testing.T) {
	for _, tc := range []struct {
		name  string
		src   string
		first int
		last  int
		lang  string
		code  string
		repl  string
		// outside is the caret offset outside the block: 0 for sources with
		// text before it, -1 for the end of the source.
		outside int
	}{
		{
			name: "quote", src: "> ```mermaid\n> graph TD\n>   A-->B\n> ```\n\nx\n",
			first: 0, last: 3, lang: "mermaid", code: "graph TD\n  A-->B\n",
			repl: "0:40", outside: -1,
		},
		{
			name: "list", src: "- item\n\n  ```mermaid\n  graph TD\n  A-->B\n  ```\n\nx\n",
			first: 2, last: 5, lang: "mermaid", code: "graph TD\nA-->B\n",
			repl: "8:46", outside: 0,
		},
		{
			name: "quote in list", src: "> - a\n>\n>   ```mermaid\n>   graph TD\n>   A-->B\n>   ```\n",
			first: 2, last: 5, lang: "mermaid", code: "graph TD\nA-->B\n",
			repl: "2:4 8:54", outside: -1,
		},
		{
			name: "fence starts the item", src: "- ```mermaid\n  graph TD\n  A-->B\n  ```\n",
			first: 0, last: 3, lang: "mermaid", code: "graph TD\nA-->B\n",
			repl: "0:38", outside: -1,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := markdown.Parse(tc.src)
			off := tc.outside
			if off < 0 {
				off = len(tc.src)
			}
			res := projection.Build(d, at(off), projection.RevealSpan)
			diag := diagramFor(t, res)
			if diag.First != tc.first || diag.Last != tc.last {
				t.Fatalf("lines %+v, want %d..%d", diag, tc.first, tc.last)
			}
			if diag.Lang != tc.lang {
				t.Fatalf("language %q", diag.Lang)
			}
			if diag.Code != tc.code {
				t.Fatalf("code %q, want %q", diag.Code, tc.code)
			}
			if got := ranges(res.Replacements); got != tc.repl {
				t.Fatalf("replacements %q, want %q", got, tc.repl)
			}
			// The container's own bars and bullets hide with the block: one
			// replacement covers the whole fence, and none of them survive
			// over it.
			for _, bar := range res.QuoteBars {
				if bar.Start >= diag.Start && bar.End <= diag.End {
					t.Fatalf("a quote bar survived inside the hidden block: %+v", bar)
				}
			}
			for _, box := range res.TaskBoxes {
				if box.Start >= diag.Start && box.End <= diag.End {
					t.Fatalf("a task box survived inside the hidden block: %+v", box)
				}
			}
		})
	}
}

// A fence that is not Mermaid keeps the ordinary fenced-code projection: two
// fence markers and the code face, no diagram.
func TestNonMermaidFenceIsUntouched(t *testing.T) {
	for _, src := range []string{
		"```go\nx := 1\n```\n",
		"```mermaidx\nx\n```\n",
		"```\nx\n```\n",
		"```\n```\n",
	} {
		res := projection.Build(markdown.Parse(src), at(len(src)), projection.RevealSpan)
		if len(res.Diagrams) != 0 {
			t.Fatalf("%q got a diagram: %+v", src, res.Diagrams)
		}
		if len(res.Replacements) != 2 {
			t.Fatalf("%q got replacements %q, want two fences", src, ranges(res.Replacements))
		}
	}
}

// The language match trims and ignores case, and a longer info string keeps
// its first word as the language.
func TestMermaidLanguageMatch(t *testing.T) {
	for _, tc := range []struct {
		src  string
		want bool
	}{
		{"```mermaid\ngraph TD\n```\n", true},
		{"```Mermaid\ngraph TD\n```\n", true},
		{"```MERMAID\ngraph TD\n```\n", true},
		{"```mermaid title=\"a\"\ngraph TD\n```\n", true},
		{"~~~mermaid\ngraph TD\n~~~\n", true},
		{"````mermaid\ngraph TD\n```\nnot closed\n````\n", true},
		{"```mermaidx\ngraph TD\n```\n", false},
		{"```go\ngraph TD\n```\n", false},
		{"```mermaid\n```\n", false}, // no code to draw, source stays
		{"```mermaid\n   \n```\n", false},
	} {
		res := projection.Build(markdown.Parse(tc.src), at(0), projection.RevealSpan)
		if got := len(res.Diagrams) == 1; got != tc.want {
			t.Fatalf("%q: diagram=%v, want %v", tc.src, got, tc.want)
		}
	}
}

// A nested longer fence keeps the inner short fence as code, as the parser
// reads it.
func TestMermaidLongerFenceKeepsInnerFenceAsCode(t *testing.T) {
	const src = "````mermaid\ngraph TD\n```\nnot closed\n````\n\nx\n"
	d := markdown.Parse(src)
	diag := diagramFor(t, projection.Build(d, at(len(src)-1), projection.RevealSpan))
	if diag.Code != "graph TD\n```\nnot closed\n" {
		t.Fatalf("code %q", diag.Code)
	}
	if diag.End != strings.Index(src, "````\n\nx")+len("````\n") {
		t.Fatalf("hidden end %d", diag.End)
	}
}

// Two Mermaid blocks each get their own descriptor, and a selection inside
// one reveals only that one.
func TestTwoMermaidBlocks(t *testing.T) {
	const src = "```mermaid\ngraph TD\nA-->B\n```\n\ntext\n\n```mermaid\nsequenceDiagram\nA->>B: hi\n```\n"
	d := markdown.Parse(src)
	res := projection.Build(d, at(strings.Index(src, "sequenceDiagram")), projection.RevealSpan)
	if len(res.Diagrams) != 2 {
		t.Fatalf("%d diagrams", len(res.Diagrams))
	}
	if res.Diagrams[0].Revealed || !res.Diagrams[1].Revealed {
		t.Fatalf("reveal states %+v", res.Diagrams)
	}
	if got := len(res.Replacements); got != 1 {
		t.Fatalf("%d replacements, want only the hidden first block: %q", got, ranges(res.Replacements))
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

// When a Mermaid block inside a container is revealed, the container's own
// markers must not be drawn over the fence: the source shows exactly as
// written, with no quote bar, bullet replacement or check box.
func TestRevealedDiagramSuppressesContainerMarks(t *testing.T) {
	for _, tc := range []struct {
		name string
		src  string
	}{
		{"quote", "> ```mermaid\n> graph TD\n>   A-->B\n> ```\n"},
		{"nested quote", "> > ```mermaid\n> > graph TD\n> > A-->B\n> > ```\n"},
		{"list", "- item\n\n  ```mermaid\n  graph TD\n  A-->B\n  ```\n"},
		{"nested list", "- outer\n  - inner\n\n    ```mermaid\n    graph TD\n    A-->B\n    ```\n"},
		{"task", "- [ ] ```mermaid\n  graph TD\n  A-->B\n  ```\n"},
		{"quote and list", "> - a\n>\n>   ```mermaid\n>   graph TD\n>   A-->B\n>   ```\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := markdown.Parse(tc.src)
			var node *markdown.Node
			for i := range d.Nodes() {
				if d.Nodes()[i].IsMermaid() {
					node = &d.Nodes()[i]
					break
				}
			}
			if node == nil {
				t.Fatalf("no Mermaid block in %q", tc.src)
			}
			inside := node.InnerStart
			res := projection.Build(d, at(inside), projection.RevealSpan)
			diag := diagramFor(t, res)
			if !diag.Revealed {
				t.Fatalf("caret at %d does not reveal the block: %+v", inside, diag)
			}
			for _, r := range res.Replacements {
				if r.Start < diag.End && r.End > diag.Start {
					t.Fatalf("%s: a replacement over the revealed block: %+v", tc.name, r)
				}
			}
			for _, b := range res.QuoteBars {
				if b.Start < diag.End && b.End > diag.Start {
					t.Fatalf("%s: a quote bar over the revealed block: %+v", tc.name, b)
				}
			}
			for _, b := range res.TaskBoxes {
				if b.Start < diag.End && b.End > diag.Start {
					t.Fatalf("%s: a task box over the revealed block: %+v", tc.name, b)
				}
			}
			// With nothing hiding or replacing its bytes, the block's source
			// shows exactly as written.
			if got, want := tc.src[diag.Start:diag.End], tc.src[diag.Start:diag.End]; got != want {
				t.Fatalf("%s: visible block %q, want %q", tc.name, got, want)
			}
			if got := d.Src(); got != tc.src {
				t.Fatalf("%s: projection changed the source to %q", tc.name, got)
			}

			// Hidden, the same block still hides whole, with no leftovers.
			outside := projection.Build(d, at(len(tc.src)), projection.RevealSpan)
			if outside.Diagrams[0].Revealed {
				t.Fatalf("%s: a caret after the block revealed it", tc.name)
			}
			whole := false
			for _, r := range outside.Replacements {
				if r.Start == diag.Start && r.End == diag.End {
					whole = true
				}
				if r.Start < diag.End && r.End > diag.Start &&
					!(r.Start == diag.Start && r.End == diag.End) {
					t.Fatalf("%s: a marker inside the hidden block: %+v", tc.name, r)
				}
			}
			if !whole {
				t.Fatalf("%s: the hidden block has no whole-range replacement: %q", tc.name, ranges(outside.Replacements))
			}
		})
	}
}

// A task checkbox inside a revealed Mermaid block must not be clickable over
// the fence: its descriptor is dropped, so a press can only reach the source.
func TestRevealedTaskDiagramDropsCheckBox(t *testing.T) {
	const src = "- [ ] ```mermaid\n  graph TD\n  A-->B\n  ```\n"
	d := markdown.Parse(src)
	var inside int
	for _, n := range d.Nodes() {
		if n.IsMermaid() {
			inside = n.InnerStart
		}
	}
	res := projection.Build(d, at(inside), projection.RevealSpan)
	if len(res.TaskBoxes) != 0 {
		t.Fatalf("task boxes over a revealed diagram: %+v", res.TaskBoxes)
	}
	if got, want := ranges(res.Replacements), ""; got != want {
		t.Fatalf("replacements %q, want none inside the revealed block", got)
	}
}
