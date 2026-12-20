package shell

import (
	"reflect"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/document"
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
		{"around", "A **bold** c", []projection.Run{{Start: 2, End: 10, Style: projection.Bold}},
			[]editor.Token{{End: 2, Kind: editor.TokenText}, {End: 10, Kind: editor.TokenStrong}, {End: 12, Kind: editor.TokenText}}},
		{"from the start", "**b**", []projection.Run{{Start: 0, End: 5, Style: projection.Bold}},
			[]editor.Token{{End: 5, Kind: editor.TokenStrong}}},
		{"to the end", "a *b*", []projection.Run{{Start: 2, End: 5, Style: projection.Italic}},
			[]editor.Token{{End: 2, Kind: editor.TokenText}, {End: 5, Kind: editor.TokenEmphasis}}},
		{"strikethrough", "~~gone~~", []projection.Run{{Start: 0, End: 8, Style: projection.Strikethrough}},
			[]editor.Token{{End: 8, Kind: editor.TokenDeleted}}},
		{"strikethrough after text", "a ~~b~~", []projection.Run{{Start: 2, End: 7, Style: projection.Strikethrough}},
			[]editor.Token{{End: 2, Kind: editor.TokenText}, {End: 7, Kind: editor.TokenDeleted}}},
		{"bold italic", "**x**", []projection.Run{{Start: 0, End: 5, Style: projection.Bold | projection.Italic}},
			[]editor.Token{{End: 5, Kind: editor.TokenVariable}}},
		{"bold strikethrough", "~~x~~", []projection.Run{{Start: 0, End: 5, Style: projection.Bold | projection.Strikethrough}},
			[]editor.Token{{End: 5, Kind: editor.TokenPunctuation}}},
		{"italic strikethrough", "~~x~~", []projection.Run{{Start: 0, End: 5, Style: projection.Italic | projection.Strikethrough}},
			[]editor.Token{{End: 5, Kind: editor.TokenRegexp}}},
		{"bold italic strikethrough", "~~x~~", []projection.Run{{Start: 0, End: 5, Style: projection.Bold | projection.Italic | projection.Strikethrough}},
			[]editor.Token{{End: 5, Kind: editor.TokenInvalid}}},
		{"combined turns", "A ~~**b**~~ c", []projection.Run{
			{Start: 2, End: 4, Style: projection.Strikethrough},
			{Start: 4, End: 9, Style: projection.Bold | projection.Strikethrough},
			{Start: 9, End: 11, Style: projection.Strikethrough},
		}, []editor.Token{
			{End: 2, Kind: editor.TokenText}, {End: 4, Kind: editor.TokenDeleted},
			{End: 9, Kind: editor.TokenPunctuation}, {End: 11, Kind: editor.TokenDeleted},
			{End: 13, Kind: editor.TokenText},
		}},
		{"clipped", "ab", []projection.Run{{Start: 0, End: 10, Style: projection.Code}},
			[]editor.Token{{End: 2, Kind: editor.TokenCode}}},
		{"two runs", "`a` *b*", []projection.Run{
			{Start: 0, End: 3, Style: projection.Code},
			{Start: 4, End: 7, Style: projection.Italic},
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

// Strikethrough is parsed, its markers hide, and its run reaches the editor
// as MyGo's TokenDeleted with the theme's strikethrough face.
func TestStrikethroughReachesEditorTokens(t *testing.T) {
	const src = "A ~~gone~~ word\n"
	a := New(document.New("t.md", src))
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	a.Apply()
	tr.Frame()
	f := &faces{a: a}
	toks, _ := f.Tokens(0, "A ~~gone~~ word", nil)
	var strike bool
	for _, tk := range toks {
		if tk.Kind == editor.TokenDeleted {
			strike = true
		}
	}
	if !strike {
		t.Fatalf("strikethrough tokens %+v", toks)
	}
	hidden := 0
	for _, r := range a.st.Replacements() {
		if (r.Start == 2 && r.End == 4) || (r.Start == 8 && r.End == 10) {
			hidden++
		}
	}
	if hidden != 2 {
		t.Fatalf("strikethrough markers were not hidden: %+v", a.st.Replacements())
	}
	theme := a.st.Theme
	if theme == nil || !theme.Tokens[editor.TokenDeleted].Strikethrough {
		t.Fatal("editor theme has no strikethrough on TokenDeleted")
	}
	if theme.Tokens[editor.TokenDeleted].Color != s.Palette.Text {
		t.Fatalf("strikethrough token colour %+v, want the window text colour", theme.Tokens[editor.TokenDeleted].Color)
	}
}

// Every combined face kind in the app's theme carries exactly its flags in
// the window text colour, so nested styles compose rather than win one by one.
func TestProseThemeCombinesFaces(t *testing.T) {
	th := editorTheme()
	for _, tc := range []struct {
		kind                 editor.TokenKind
		bold, italic, strike bool
	}{
		{editor.TokenStrong, true, false, false},
		{editor.TokenEmphasis, false, true, false},
		{editor.TokenDeleted, false, false, true},
		{editor.TokenVariable, true, true, false},
		{editor.TokenPunctuation, true, false, true},
		{editor.TokenRegexp, false, true, true},
		{editor.TokenInvalid, true, true, true},
	} {
		ts := th.Tokens[tc.kind]
		if ts.Bold != tc.bold || ts.Italic != tc.italic || ts.Strikethrough != tc.strike {
			t.Errorf("token %d style %+v, want bold=%v italic=%v strike=%v", tc.kind, ts, tc.bold, tc.italic, tc.strike)
		}
		if ts.Color != s.Palette.Text {
			t.Errorf("token %d colour %+v, want the window text colour", tc.kind, ts.Color)
		}
	}
}

// Fenced-code syntax tokens never use the kinds reserved for combined prose
// faces, so code highlighting keeps its own colours.
func TestCodeTokensAvoidProseCombinationKinds(t *testing.T) {
	for _, k := range []editor.TokenKind{
		editor.TokenVariable, editor.TokenPunctuation, editor.TokenRegexp,
	} {
		got := codeTokenKind(k)
		if got == k {
			t.Errorf("codeTokenKind(%d) kept a prose combination kind", k)
		}
		switch got {
		case editor.TokenVariable, editor.TokenPunctuation, editor.TokenRegexp, editor.TokenInvalid:
			t.Errorf("codeTokenKind(%d) mapped to prose kind %d", k, got)
		}
	}
}

// A nested bold and strikethrough span reaches the editor as one combined
// token covering the visible text and hides all four marker runs.
func TestCombinedStrikethroughBoldReachesEditor(t *testing.T) {
	const src = "A ~~**bold**~~ word\n"
	a := New(document.New("t.md", src))
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	a.Apply()
	tr.Frame()
	f := &faces{a: a}
	toks, _ := f.Tokens(0, "A ~~**bold**~~ word", nil)
	var combined bool
	for _, tk := range toks {
		if tk.Kind == editor.TokenPunctuation {
			combined = true
		}
	}
	if !combined {
		t.Fatalf("nested bold strikethrough tokens %+v", toks)
	}
	hidden := map[int]bool{}
	for _, r := range a.st.Replacements() {
		hidden[r.Start] = true
	}
	for _, start := range []int{2, 4, 10, 12} {
		if !hidden[start] {
			t.Fatalf("marker at %d was not hidden: %+v", start, a.st.Replacements())
		}
	}
}

func renderPixelRows(t *testing.T, src string) [][]uint8 {
	t.Helper()
	a := New(document.New("t.md", src))
	tr := ui.NewTester(a.Mount, 500, 200)
	tr.Frame()
	a.Apply()
	tr.Frame()
	tr.Frame()
	img := tr.Image()
	tr.Close()
	b := img.Bounds()
	rows := make([][]uint8, b.Dy())
	for y := 0; y < b.Dy(); y++ {
		row := make([]uint8, 0, b.Dx()*4)
		for x := 0; x < b.Dx(); x++ {
			c := img.RGBAAt(x, y)
			row = append(row, c.R, c.G, c.B, c.A)
		}
		rows[y] = row
	}
	return rows
}

func pixelDiff(t *testing.T, a, b [][]uint8) int {
	t.Helper()
	if len(a) != len(b) {
		t.Fatal("window sizes differ between renders")
	}
	diff := 0
	for y := range a {
		if len(a[y]) != len(b[y]) {
			t.Fatal("window widths differ between renders")
		}
		for i := range a[y] {
			if a[y][i] != b[y][i] {
				diff++
			}
		}
	}
	return diff
}

// The strikethrough face paints a visible rule in the rendered window: the
// only source difference is the hidden tilde markers, so any pixel difference
// from plain text is the decoration itself.
func TestStrikethroughPaintsInDocumentWindow(t *testing.T) {
	struck := renderPixelRows(t, "head\n\n~~xxxxxxxxxxxx~~\n")
	plain := renderPixelRows(t, "head\n\nxxxxxxxxxxxx\n")
	if pixelDiff(t, struck, plain) == 0 {
		t.Fatal("strikethrough painted no pixels different from plain text")
	}
}

// Bold and strikethrough paint together: the combined span differs from both
// bold-only and strike-only renders, so neither face is lost to the other.
func TestCombinedBoldStrikethroughPaintsTogether(t *testing.T) {
	combo := renderPixelRows(t, "~~**xxxxxxxxxxxx**~~\n")
	bold := renderPixelRows(t, "**xxxxxxxxxxxx**\n")
	strike := renderPixelRows(t, "~~xxxxxxxxxxxx~~\n")
	if pixelDiff(t, combo, bold) == 0 {
		t.Fatal("combined bold+strikethrough lost the strikethrough face")
	}
	if pixelDiff(t, combo, strike) == 0 {
		t.Fatal("combined bold+strikethrough lost the bold face")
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
