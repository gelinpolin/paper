package shell_test

import "testing"

func TestFencedCodeHasSurfaceBackground(t *testing.T) {
	const src = "```text\nplain\n```\n"
	a, tr := blockApp(t, src)
	tr.Frame()
	bgs := a.State().LineBackgrounds
	if len(bgs) != 1 || bgs[0].First != 1 || bgs[0].Last != 1 {
		t.Fatalf("code line backgrounds %+v, want line 1", bgs)
	}
	// A Mermaid block is drawn as a diagram block and gets no code background.
	const mermaidSrc = "```mermaid\ngraph TD\nA-->B\n```\n"
	b, tb := blockApp(t, mermaidSrc)
	tb.Frame()
	for _, bg := range b.State().LineBackgrounds {
		if bg.First <= 2 && bg.Last >= 1 {
			t.Fatalf("mermaid code got a surface background: %+v", b.State().LineBackgrounds)
		}
	}
}
