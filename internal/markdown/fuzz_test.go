package markdown_test

import (
	"os"
	"reflect"
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
	"github.com/gelinpolin/paper/internal/markdowntest"
)

// maxFuzzSource bounds a single fuzz input. Seeds include a 64 KB document;
// the 1 MB case belongs to TestLargeDocumentInvariants in the projection
// package, where it is run once instead of once per fuzz iteration. The cap
// keeps a pathological mutation from turning one fuzz execution into a
// multi-second run.
const maxFuzzSource = 512 << 10

// FuzzParse checks the parser's contract on arbitrary bytes: parsing never
// panics, the document holds exactly the bytes it was given, and every range
// it reports is a valid range into those bytes.
func FuzzParse(f *testing.F) {
	for _, seed := range markdowntest.Seeds() {
		f.Add([]byte(seed.Src))
	}
	f.Add([]byte(corpus(f)))
	f.Add([]byte(markdowntest.Source(64 << 10)))
	f.Fuzz(func(t *testing.T, raw []byte) {
		if len(raw) > maxFuzzSource {
			t.Skipf("input is %d bytes; larger sources are covered by TestLargeDocumentInvariants", len(raw))
		}
		src := string(raw)
		checkDoc(t, src, markdown.Parse(src))
	})
}

// TestParseSeeds runs the same seed table and corpus as ordinary tests, so
// `go test ./...` covers them without the fuzz engine. The fuzz target also
// replays its seed corpus; this test states the invariants explicitly and
// checks determinism as well.
func TestParseSeeds(t *testing.T) {
	seeds := append(markdowntest.Seeds(), markdowntest.Seed{Name: "all-features", Src: corpus(t)})
	for _, seed := range seeds {
		t.Run(seed.Name, func(t *testing.T) {
			d := markdown.Parse(seed.Src)
			checkDoc(t, seed.Src, d)
			again := markdown.Parse(seed.Src)
			if !reflect.DeepEqual(d.Nodes(), again.Nodes()) {
				t.Fatal("two parses of the same source differ")
			}
			if d.Src() != seed.Src || again.Src() != seed.Src {
				t.Fatal("a parse changed the source")
			}
		})
	}
}

// corpus reads the repository's all-features.md, the same document
// internal/markdown/corpus_test.go treats as the kernel's regression net.
func corpus(t testing.TB) string {
	t.Helper()
	raw, err := os.ReadFile("../../all-features.md")
	if err != nil {
		t.Fatalf("the all-features corpus is missing: %v", err)
	}
	return string(raw)
}

// checkDoc asserts the parser's invariants for one source. It is shared by
// the fuzz target and the seed test so both check exactly the same contract.
func checkDoc(t testing.TB, src string, d *markdown.Doc) {
	t.Helper()
	if d.Src() != src {
		t.Fatalf("Doc.Src() differs from the parsed source (%d vs %d bytes)", len(d.Src()), len(src))
	}
	last := d.LineOf(len(src))
	if last < 0 {
		t.Fatalf("LineOf(%d) = %d", len(src), last)
	}
	for line := 0; line <= last; line++ {
		start, end, textEnd := d.LineStart(line), d.LineEnd(line), d.LineTextEnd(line)
		if start < 0 || start > end || end > len(src) {
			t.Fatalf("line %d is %d..%d, outside a %d-byte source", line, start, end, len(src))
		}
		if textEnd < start || textEnd > end {
			t.Fatalf("line %d text ends at %d, outside %d..%d", line, textEnd, start, end)
		}
		if got := d.LineOf(start); got != line {
			t.Fatalf("LineOf(line %d start %d) = %d", line, start, got)
		}
		if got := d.LineOf(textEnd); got != line {
			t.Fatalf("LineOf(line %d text end %d) = %d", line, textEnd, got)
		}
	}
	if got := d.LineEnd(last); got != len(src) {
		t.Fatalf("the last line ends at %d, want %d", got, len(src))
	}

	for i, n := range d.Nodes() {
		if n.Kind < markdown.Heading || n.Kind > markdown.TOC {
			t.Fatalf("node %d has unknown kind %d", i, n.Kind)
		}
		if n.Start < 0 || n.End > len(src) || n.Start > n.End {
			t.Fatalf("node %d (%s) is %d..%d, outside a %d-byte source", i, n.Kind, n.Start, n.End, len(src))
		}
		if n.Line < 0 || n.Line > last {
			t.Fatalf("node %d (%s) is on line %d, want 0..%d", i, n.Kind, n.Line, last)
		}
		if got := d.LineOf(n.Start); got != n.Line {
			t.Fatalf("node %d (%s) says line %d, LineOf(%d) = %d", i, n.Kind, n.Line, n.Start, got)
		}
		if n.BlockStart < 0 || n.BlockEnd > len(src) || n.BlockStart > n.BlockEnd {
			t.Fatalf("node %d (%s) block is %d..%d, outside a %d-byte source",
				i, n.Kind, n.BlockStart, n.BlockEnd, len(src))
		}
		if n.Kind == markdown.Heading && (n.Level < 1 || n.Level > 6) {
			t.Fatalf("node %d has heading level %d", i, n.Level)
		}
		if n.Kind == markdown.CodeBlock {
			if n.InnerStart < 0 || n.InnerEnd > len(src) || n.InnerStart > n.InnerEnd {
				t.Fatalf("node %d code block inner range is %d..%d", i, n.InnerStart, n.InnerEnd)
			}
		}
		if n.Kind == markdown.Task {
			if n.BoxStart < 0 || n.BoxEnd > len(src) || n.BoxStart+3 > n.BoxEnd {
				t.Fatalf("node %d task box is %d..%d, outside a %d-byte source", i, n.BoxStart, n.BoxEnd, len(src))
			}
			if src[n.BoxStart] != '[' || src[n.BoxStart+2] != ']' {
				t.Fatalf("node %d task box is %q, want [ ] or [x]", i, src[n.BoxStart:n.BoxEnd])
			}
			switch src[n.BoxStart+1] {
			case ' ', 'x', 'X':
			default:
				t.Fatalf("node %d task box is %q", i, src[n.BoxStart:n.BoxEnd])
			}
		}
		switch n.Kind {
		case markdown.FootnoteRef:
			// Index 0 marks a reference inside an unreferenced or duplicate
			// definition (unnumbered in the editor and omitted by export).
			if n.Label == "" || n.Index < 0 {
				t.Fatalf("node %d footnote ref label=%q index=%d", i, n.Label, n.Index)
			}
		case markdown.FootnoteDefinition:
			if n.Label == "" || n.MarkerStart < n.Start || n.MarkerEnd > n.End || n.MarkerStart > n.MarkerEnd {
				t.Fatalf("node %d footnote definition label=%q marker=%d..%d node=%d..%d",
					i, n.Label, n.MarkerStart, n.MarkerEnd, n.Start, n.End)
			}
		case markdown.Frontmatter:
			if n.Format != "yaml" && n.Format != "toml" {
				t.Fatalf("node %d front matter format=%q", i, n.Format)
			}
		case markdown.Quote:
			if n.Alert != "" {
				if n.AlertLine < 0 || n.AlertLine > last ||
					n.AlertStart < 0 || n.AlertEnd > len(src) || n.AlertStart > n.AlertTextStart ||
					n.AlertTextStart >= n.AlertTextEnd || n.AlertTextEnd > n.AlertEnd {
					t.Fatalf("node %d alert %q has bad marker ranges %d..%d text %d..%d line %d",
						i, n.Alert, n.AlertStart, n.AlertEnd, n.AlertTextStart, n.AlertTextEnd, n.AlertLine)
				}
			}
		}
		if n.LinkEnd > n.LinkStart {
			if n.LinkStart < 0 || n.LinkEnd > len(src) || n.LinkStart >= n.LinkEnd {
				t.Fatalf("node %d image link is %d..%d", i, n.LinkStart, n.LinkEnd)
			}
		}
		for _, m := range n.Markers {
			if m.Start < 0 || m.End > len(src) || m.Start > m.End {
				t.Fatalf("node %d (%s) marker is %d..%d, outside a %d-byte source",
					i, n.Kind, m.Start, m.End, len(src))
			}
			if !markerMayLeaveNode(n) && (m.Start < n.Start || m.End > n.End) {
				t.Fatalf("node %d (%s) is %d..%d but its marker is %d..%d",
					i, n.Kind, n.Start, n.End, m.Start, m.End)
			}
		}
	}
}

// markerMayLeaveNode reports whether a kind's markers may cover bytes outside
// the node's own Start/End. A rule, a fence and a definition hide whole lines,
// their line ending included, and a heading's marker is its ATX closing run or
// its setext underline, both on syntax the node's content range leaves out.
func markerMayLeaveNode(n markdown.Node) bool {
	switch n.Kind {
	case markdown.ThematicBreak, markdown.CodeBlock, markdown.Definition, markdown.Heading:
		return true
	}
	return false
}
