package shell

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/projection"
)

func TestLinkSemanticTokensAndThemeColor(t *testing.T) {
	runs := []projection.Run{
		{Start: 2, End: 8, Style: projection.Link},
		{Start: 2, End: 5, Style: projection.Bold | projection.Link},
		{Start: 8, End: 12, Style: projection.Bold},
	}
	got := linkSemanticTokens(runs)
	if len(got) != 2 {
		t.Fatalf("semantic tokens = %+v, want 2 link runs", got)
	}
	for _, tok := range got {
		if tok.Kind != editor.TokenHeading || tok.Start < 2 || tok.End > 8 {
			t.Fatalf("semantic token %+v", tok)
		}
	}
	want := s.LightDark(s.Hex("#0969da"), s.Hex("#58a6ff"))
	if got := linkColor(); got != want {
		t.Fatalf("linkColor() = %+v, want %+v", got, want)
	}
	th := editorTheme()
	if got := th.Tokens[editor.TokenHeading].Color; got != want {
		t.Fatalf("link token colour = %+v, want %+v", got, want)
	}
	cell := s.Resolve(cellRunStyle(projection.Link))
	if got := cell.TextColor(); got != want {
		t.Fatalf("cell link text colour = %+v, want %+v", got, want)
	}
	// Link composes with other faces in a cell span without dropping them.
	both := s.Resolve(cellRunStyle(projection.Bold | projection.Link))
	if both.FontWeight() != s.Bold || both.TextColor() != want {
		t.Fatalf("bold link cell style = weight %v colour %+v", both.FontWeight(), both.TextColor())
	}
}
