package shell

import (
	"reflect"
	"testing"

	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/markdown"
	"github.com/gelinpolin/paper/internal/projection"
)

func TestTokenRuns(t *testing.T) {
	for _, tc := range []struct {
		name string
		text string
		runs []projection.Run
		want []editor.Token
	}{
		{"no runs", "plain", nil, nil},
		{"around", "A **bold** c", []projection.Run{{Start: 2, End: 10, Kind: markdown.Strong}},
			[]editor.Token{{End: 2, Kind: editor.TokenText}, {End: 10, Kind: editor.TokenStrong}, {End: 12, Kind: editor.TokenText}}},
		{"from the start", "**b**", []projection.Run{{Start: 0, End: 5, Kind: markdown.Strong}},
			[]editor.Token{{End: 5, Kind: editor.TokenStrong}}},
		{"to the end", "a *b*", []projection.Run{{Start: 2, End: 5, Kind: markdown.Emphasis}},
			[]editor.Token{{End: 2, Kind: editor.TokenText}, {End: 5, Kind: editor.TokenEmphasis}}},
		{"clipped", "ab", []projection.Run{{Start: 0, End: 10, Kind: markdown.Code}},
			[]editor.Token{{End: 2, Kind: editor.TokenCode}}},
		{"two runs", "`a` *b*", []projection.Run{
			{Start: 0, End: 3, Kind: markdown.Code},
			{Start: 4, End: 7, Kind: markdown.Emphasis},
		}, []editor.Token{{End: 3, Kind: editor.TokenCode}, {End: 4, Kind: editor.TokenText}, {End: 7, Kind: editor.TokenEmphasis}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tokenRuns(nil, tc.text, tc.runs); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("tokens %+v, want %+v", got, tc.want)
			}
		})
	}
}

// AC-1: the projection hides a strong's delimiters, and the token fed by its
// run still ends at the construct's source end, so the editor's face covers
// exactly the text it shows.
func TestTokenEndSurvivesHiddenMarkers(t *testing.T) {
	const src = "A **bold** word."
	doc := markdown.Parse(src)
	res := projection.Build(doc, nil, projection.RevealSpan)

	hidden := make(map[int]bool)
	for _, r := range res.Replacements {
		if r.Text == "" {
			hidden[r.Start] = true
		}
	}
	if !hidden[2] || !hidden[8] {
		t.Fatalf("the strong's delimiters are not hidden: %+v", res.Replacements)
	}

	perLine := lineRuns(doc, res.Runs)
	if len(perLine) != 1 || len(perLine[0]) != 1 {
		t.Fatalf("runs %+v", perLine)
	}
	const constructEnd = 10 // "A **bold**" ends at byte 10: the strong's source end
	if r := perLine[0][0]; r.Start != 2 || r.End != constructEnd {
		t.Fatalf("run %+v, want source bytes 2..%d", r, constructEnd)
	}

	tokens := tokenRuns(nil, src, perLine[0])
	end := -1
	for _, tok := range tokens {
		if tok.Kind == editor.TokenStrong {
			end = tok.End
		}
	}
	if end != constructEnd {
		t.Fatalf("tokens %+v, want a strong token ending at %d", tokens, constructEnd)
	}
}

// A run that crosses a line becomes one run per line, counted from the line's
// first byte, which is what a token of a line counts from.
func TestLineRuns(t *testing.T) {
	src := "*a\nb*"
	doc := markdown.Parse(src)
	res := projection.Build(doc, nil, projection.RevealSpan)
	if len(res.Runs) != 1 {
		t.Fatalf("runs %+v", res.Runs)
	}
	perLine := lineRuns(doc, res.Runs)
	if len(perLine) != 2 {
		t.Fatalf("lines %+v", perLine)
	}
	if got := perLine[0]; len(got) != 1 || got[0].Start != 0 || got[0].End != 2 {
		t.Fatalf("line 0 runs %+v", got)
	}
	if got := perLine[1]; len(got) != 1 || got[0].Start != 0 || got[0].End != 2 {
		t.Fatalf("line 1 runs %+v", got)
	}
}

func TestOpenableURL(t *testing.T) {
	for _, tc := range []struct {
		dest string
		want bool
	}{
		{"https://example.com", true},
		{"http://example.com/a?b", true},
		{"mailto:a@example.com", true},
		{"#heading", false},
		{"notes/other.md", false},
		{"file:///etc/passwd", false},
		{"javascript:alert(1)", false},
		{"", false},
	} {
		if _, ok := openableURL(tc.dest); ok != tc.want {
			t.Errorf("openableURL(%q) = %v, want %v", tc.dest, ok, tc.want)
		}
	}
}
