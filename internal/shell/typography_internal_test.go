package shell

import (
	"testing"

	"github.com/egoist/mygo/style"

	"github.com/gelinpolin/paper/internal/document"
)

// The default document body font is shared by the editor, table cells,
// inline math and scripts, and headings scale above it.
func TestDocumentTypographyDefaults(t *testing.T) {
	a := New(document.New("t.md", "x\n"))
	if got := a.State().Font.Size; got != documentFontSize {
		t.Fatalf("editor default font size %v, want %v", got, documentFontSize)
	}
	if mathInlineSize != documentFontSize {
		t.Fatalf("inline math size %v, want body size %v", mathInlineSize, documentFontSize)
	}
	wantHeadings := []float32{32, 28, 24, 21, 18, documentFontSize}
	for i, want := range wantHeadings {
		if got := headingSize(i + 1); got != want {
			t.Errorf("heading level %d size %v, want %v", i+1, got, want)
		}
	}
	if got := style.Resolve(tableCellStyle).FontSize(); got != documentFontSize {
		t.Fatalf("inactive table cell font size %v, want %v", got, documentFontSize)
	}
	spanSize := float32(0)
	for _, sp := range cellSpansWithDefs("<sup>2</sup>", "") {
		if sp.Text == "2" {
			spanSize = style.Resolve(sp.Style).FontSize()
		}
	}
	if want := documentFontSize * scriptSizeScale; spanSize != want {
		t.Fatalf("table script font size %v, want %v", spanSize, want)
	}

	const src = "| a |\n| --- |\n| 1 |\n"
	ta := New(document.New("t.md", src))
	ta.Apply()
	ta.beginCell(tableCursor{table: 0, row: 1, col: 0})
	if ta.cellState == nil {
		t.Fatal("active cell editor was not created")
	}
	if got := ta.cellState.Font.Size; got != documentFontSize {
		t.Fatalf("active table cell font size %v, want %v", got, documentFontSize)
	}
}
