package math

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestUntieRendersInlineAndDisplay(t *testing.T) {
	e, err := NewUntie()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	if e.Describe().Name != "untie" || !strings.Contains(e.Describe().Version, "untie@v0.5.1") {
		t.Fatalf("describe = %+v", e.Describe())
	}
	for _, tc := range []struct {
		name string
		req  Request
	}{
		{"inline", Request{Source: "E = mc^2", Mode: Inline, Size: 13}},
		{"display", Request{Source: "\\frac{-b \\pm \\sqrt{b^2 - 4ac}}{2a}", Mode: Display, Size: 20, Align: AlignCenter}},
		{"matrix", Request{Source: "\\begin{pmatrix} a & b \\\\ c & d \\end{pmatrix}", Mode: Display, Size: 20}},
		{"chem", Request{Source: "\\ce{H2SO4 + 2NaOH -> Na2SO4 + 2H2O}", Mode: Inline, Size: 13}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res, err := e.Render(context.Background(), tc.req)
			if err != nil {
				t.Fatal(err)
			}
			if res.Width <= 0 || res.Ascent <= 0 || res.Bounds.Width <= 0 || res.Bounds.Height <= 0 {
				t.Fatalf("bad box metrics: %+v", res)
			}
			if len(res.Commands) == 0 {
				t.Fatalf("no draw commands: %+v", res)
			}
			for _, d := range res.Diagnostics {
				if d.Severity == SeverityError {
					t.Fatalf("unexpected error diagnostic: %+v", d)
				}
			}
			if res.AltSpeech == "" && res.AltText == "" {
				t.Fatalf("no accessible alternative text: %+v", res)
			}
			for _, c := range res.Commands {
				if c.Kind == CommandPath && len(c.Path) == 0 {
					t.Fatalf("empty path command: %+v", c)
				}
				if c.Kind == CommandRule && (c.Rect.Width <= 0 || c.Rect.Height <= 0) {
					t.Fatalf("empty rule command: %+v", c)
				}
			}
		})
	}
}

// Unicode and CJK formula text is laid out without panicking; diagnostic
// ranges stay within the formula source's UTF-8 byte length.
func TestUnicodeAndCJKFormula(t *testing.T) {
	e, err := NewUntie()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	for _, src := range []string{"α + β = γ", "x^2 + 中文", "\\text{中文}"} {
		res, err := e.Render(context.Background(), Request{Source: src, Mode: Inline, Size: 13})
		if err != nil {
			t.Errorf("%q: render error %v", src, err)
			continue
		}
		if res.Width <= 0 || len(res.Commands) == 0 {
			t.Errorf("%q rendered empty: %+v", src, res)
		}
		for _, d := range res.Diagnostics {
			if d.Start < 0 || d.End < d.Start || d.End > len(src) {
				t.Errorf("%q diagnostic range %d..%d outside %d UTF-8 bytes", src, d.Start, d.End, len(src))
			}
		}
	}
}

func TestDisplayMaxWidthWrapsAndAligns(t *testing.T) {
	e, err := NewUntie()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	src := "a+b+c+d+e+f+g+h+i+j+k+l+m+n+o+p"
	free, err := e.Render(context.Background(), Request{Source: src, Mode: Display, Size: 20})
	if err != nil {
		t.Fatal(err)
	}
	wrap, err := e.Render(context.Background(), Request{
		Source: src, Mode: Display, Size: 20, MaxWidth: 120, Align: AlignCenter,
	})
	if err != nil {
		t.Fatal(err)
	}
	if wrap.Bounds.Height <= free.Bounds.Height {
		t.Fatalf("constrained display did not wrap: free height %v, wrapped %v",
			free.Bounds.Height, wrap.Bounds.Height)
	}
	for _, c := range wrap.Commands {
		if c.Kind == CommandRule && (c.Rect.X+c.Rect.Width > 121) {
			t.Fatalf("rule outside max width: %+v", c.Rect)
		}
	}
}

func TestInvalidFormulaReportsDiagnosticsOrError(t *testing.T) {
	e, err := NewUntie()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	for _, src := range []string{"\\frac{1}", "\\notacommand{x", "\\begin{pmatrix} a & b"} {
		res, err := e.Render(context.Background(), Request{Source: src, Mode: Inline, Size: 13})
		if err == nil {
			hasDiag := false
			for _, d := range res.Diagnostics {
				if d.Severity == SeverityError {
					hasDiag = true
				}
			}
			if !hasDiag && len(res.Commands) == 0 {
				t.Fatalf("%q rendered with neither diagnostics nor commands: %+v", src, res)
			}
		}
	}
}

func TestEmptyAndClosedEngine(t *testing.T) {
	e, err := NewUntie()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.Render(context.Background(), Request{Source: "", Mode: Inline}); !errors.Is(err, ErrEmpty) {
		t.Fatalf("empty source error = %v, want ErrEmpty", err)
	}
	if _, err := e.Render(nil, Request{Source: "x", Mode: Inline}); err == nil {
		t.Fatal("nil context accepted")
	}
	if err := e.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Render(context.Background(), Request{Source: "x", Mode: Inline}); err == nil {
		t.Fatal("closed engine accepted a render")
	}
}

func TestKeyDistinguishesRequests(t *testing.T) {
	base := Request{Source: "x^2", Mode: Inline, Size: 13}
	k := Key(base)
	if k == Key(Request{Source: "x^3", Mode: Inline, Size: 13}) {
		t.Fatal("source not in key")
	}
	if k == Key(Request{Source: "x^2", Mode: Display, Size: 13}) {
		t.Fatal("mode not in key")
	}
	if k == Key(Request{Source: "x^2", Mode: Inline, Size: 14}) {
		t.Fatal("size not in key")
	}
	if k == Key(Request{Source: "x^2", Mode: Display, Size: 13, MaxWidth: 100}) {
		t.Fatal("width not in key")
	}
	if k != Key(base) {
		t.Fatal("key is not deterministic")
	}
}
