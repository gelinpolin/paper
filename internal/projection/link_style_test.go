package projection_test

import (
	"strings"
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
	"github.com/gelinpolin/paper/internal/projection"
)

func linkRuns(src string, res projection.Result) []projection.Run {
	var out []projection.Run
	for _, r := range res.Runs {
		if r.Style&projection.Link != 0 {
			out = append(out, r)
		}
	}
	return out
}

func TestLinkLabelRuns(t *testing.T) {
	for _, tc := range []struct {
		name  string
		src   string
		label string
	}{
		{"inline link", "a [label](https://e.test) b\n", "label"},
		{"reference link", "a [ref][r] b\n\n[r]: https://e.test\n", "ref"},
		{"autolink", "a <https://e.test> b\n", "https://e.test"},
		{"bare URL", "a https://e.test b\n", "https://e.test"},
		{"raw HTML anchor", "a <a href=\"https://e.test\">anchor</a> b\n", "anchor"},
		{"formatted label", "a [**bold** text](https://e.test) b\n", "**bold** text"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := tc.src
			res := projection.Build(markdown.Parse(src), nil, projection.RevealSpan)
			runs := linkRuns(src, res)
			if len(runs) == 0 {
				t.Fatalf("no link runs for %q", src)
			}
			labelAt := strings.Index(src, tc.label)
			labelEnd := labelAt + len(tc.label)
			covered := 0
			for _, r := range runs {
				if r.Start < labelAt || r.End > labelEnd {
					t.Fatalf("link run %+v escapes label %d..%d", r, labelAt, labelEnd)
				}
				covered += r.End - r.Start
			}
			if covered != len(tc.label) {
				t.Fatalf("link runs cover %d bytes of label %q (%d)", covered, tc.label, len(tc.label))
			}
		})
	}
}

func TestLinkLabelStaysColouredWhenRevealed(t *testing.T) {
	const src = "a [label](https://e.test) b\n"
	at := strings.Index(src, "label")
	res := projection.Build(markdown.Parse(src), []projection.Selection{{Anchor: at, Head: at}}, projection.RevealSpan)
	runs := linkRuns(src, res)
	if len(runs) == 0 {
		t.Fatal("revealed link lost its label colour run")
	}
	for _, r := range runs {
		if r.Start != at || r.End != at+len("label") {
			t.Fatalf("revealed link run %+v, want label only", r)
		}
	}
	if got := projection.Link.String(); got != "link" {
		t.Fatalf("Style String() = %q", got)
	}
	if got := (projection.Bold | projection.Link).String(); got != "bold+link" {
		t.Fatalf("Style String() = %q", got)
	}
}
