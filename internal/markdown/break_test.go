package markdown_test

import (
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
)

// A hard break's marker is the syntax that makes it: the run of at least two
// trailing spaces or the backslash, never the newline. The parser reports the
// two-space form at the line ending, so the spaces are read back from there.
func TestHardBreakMarkers(t *testing.T) {
	for _, tc := range []struct {
		name   string
		src    string
		marker string
		line   int
	}{
		{"two spaces", "line one  \nline two\n", "  ", 0},
		{"three spaces", "line one   \nline two\n", "   ", 0},
		{"backslash", "line one\\\nline two\n", `\`, 0},
		{"two spaces CRLF", "line one  \r\nline two\r\n", "  ", 0},
		{"backslash CRLF", "line one\\\r\nline two\r\n", `\`, 0},
		{"two spaces CR", "line one  \rline two\n", "  ", 0},
		{"cjk two spaces", "第一行  \n第二行\n", "  ", 0},
		{"second line", "a\nb  \nc\n", "  ", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := markdown.Parse(tc.src)
			nodes := nodesOf(d, markdown.HardBreak)
			if len(nodes) != 1 {
				t.Fatalf("%d hard breaks in %q: %+v", len(nodes), tc.src, nodes)
			}
			n := nodes[0]
			if n.Line != tc.line {
				t.Fatalf("line %d, want %d", n.Line, tc.line)
			}
			if len(n.Markers) != 1 {
				t.Fatalf("markers %+v", n.Markers)
			}
			m := n.Markers[0]
			if got := tc.src[m.Start:m.End]; got != tc.marker {
				t.Fatalf("marker %q, want %q", got, tc.marker)
			}
			if n.Start != m.Start {
				t.Fatalf("node starts at %d, its marker at %d", n.Start, m.Start)
			}
			if m.End > n.End {
				t.Fatalf("marker %+v reaches past its node %+v", m, n)
			}
			// The marker never includes the line ending.
			if m.End > m.Start && (tc.src[m.End-1] == '\n' || tc.src[m.End-1] == '\r') {
				t.Fatalf("marker %q includes the line ending", tc.src[m.Start:m.End])
			}
		})
	}
}

// Soft breaks and a single trailing space are not hard breaks: their source
// stays exactly as a soft line ending does.
func TestNoHardBreakForSoftBreaks(t *testing.T) {
	for _, src := range []string{
		"line one\nline two\n",
		"line one \nline two\n",
		"line one\t\nline two\n",
		"line one  ", // no newline at the end of the source
		"plain",
	} {
		t.Run(src, func(t *testing.T) {
			if got := nodesOf(markdown.Parse(src), markdown.HardBreak); len(got) != 0 {
				t.Fatalf("%q became a hard break: %+v", src, got)
			}
			if got := markdown.Parse(src).Src(); got != src {
				t.Fatalf("source changed to %q", got)
			}
		})
	}
}

// The two forms can sit in one paragraph, and each hides only its own marker.
func TestTwoHardBreaks(t *testing.T) {
	const src = "a  \nb\\\nc\n"
	d := markdown.Parse(src)
	nodes := nodesOf(d, markdown.HardBreak)
	if len(nodes) != 2 {
		t.Fatalf("%d hard breaks: %+v", len(nodes), nodes)
	}
	for i, want := range []string{"  ", `\`} {
		m := nodes[i].Markers[0]
		if got := src[m.Start:m.End]; got != want {
			t.Fatalf("break %d marker %q, want %q", i, got, want)
		}
	}
}

// A hard break after a decoded entity still leaves the entity's bytes and the
// newline alone.
func TestHardBreakAfterEntity(t *testing.T) {
	const src = "a &amp;  \nb\n"
	d := markdown.Parse(src)
	breaks := nodesOf(d, markdown.HardBreak)
	if len(breaks) != 1 {
		t.Fatalf("%d hard breaks", len(breaks))
	}
	m := breaks[0].Markers[0]
	if got := src[m.Start:m.End]; got != "  " {
		t.Fatalf("marker %q", got)
	}
	entities := nodesOf(d, markdown.Entity)
	if len(entities) != 1 || entities[0].Text != "&" {
		t.Fatalf("entities %+v", entities)
	}
}

// The hard break's range ends after its own line ending. The parser can report
// an end that reaches into the next line's quote prefix; that prefix belongs to
// the quote, so a copy of the line's content still ends at the newline.
func TestHardBreakEndsBeforeNextLinePrefix(t *testing.T) {
	for _, tc := range []struct {
		name      string
		src       string
		nodeStart int
		nodeEnd   int
		marker    string
	}{
		{"two spaces in a quote", "> a  \n> b\n", 3, 6, "  "},
		{"backslash in a quote", "> a\\\n> b\n", 3, 5, `\`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := markdown.Parse(tc.src)
			nodes := nodesOf(d, markdown.HardBreak)
			if len(nodes) != 1 {
				t.Fatalf("%d hard breaks", len(nodes))
			}
			n := nodes[0]
			if n.Start != tc.nodeStart || n.End != tc.nodeEnd {
				t.Fatalf("node %d..%d, want %d..%d", n.Start, n.End, tc.nodeStart, tc.nodeEnd)
			}
			m := n.Markers[0]
			if got := tc.src[m.Start:m.End]; got != tc.marker {
				t.Fatalf("marker %q, want %q", got, tc.marker)
			}
			// The next byte is the quote prefix, not part of the break.
			if n.End >= len(tc.src) || tc.src[n.End] != '>' {
				t.Fatalf("the break ends at %d, not before the next quote prefix", n.End)
			}
		})
	}
}
