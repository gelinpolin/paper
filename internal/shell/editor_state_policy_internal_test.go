package shell

import "testing"

// The main editor, active table-cell editor and full-screen Mermaid source
// editor all keep the pre-upgrade invisible-character display and opt into
// smooth caret motion.
func TestEditorStatesKeepInvisibleCharacterDisplayAndSmoothCaret(t *testing.T) {
	const src = "| A |\n| --- |\n| 1 |\n\n```mermaid\ngraph TD\nA-->B\n```\n"
	a, tr := newDiagramApp(t, src, &fakeDiagramEngine{})
	check := func(name string, noInvisible, smoothCaret bool) {
		t.Helper()
		if !noInvisible {
			t.Errorf("%s editor does not set NoInvisibleCharacters", name)
		}
		if !smoothCaret {
			t.Errorf("%s editor does not set SmoothCaret", name)
		}
	}

	st := a.State()
	if st == nil {
		t.Fatal("main editor state missing")
	}
	check("main", st.NoInvisibleCharacters, st.SmoothCaret)

	a.beginCell(tableCursor{table: 0, row: 1, col: 0})
	if a.cellState == nil {
		t.Fatal("active table cell editor not created")
	}
	check("active table cell", a.cellState.NoInvisibleCharacters, a.cellState.SmoothCaret)
	a.endCell(false)

	settle(a, tr)
	openMermaidFullScreen(t, a, tr)
	if a.diagramFull.source == nil {
		t.Fatal("full-screen Mermaid source editor missing")
	}
	check("full-screen Mermaid source", a.diagramFull.source.NoInvisibleCharacters, a.diagramFull.source.SmoothCaret)
}
