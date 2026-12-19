package shell_test

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/shell"
)

// The headless render of the table toolbar and an active cell is kept as
// visual evidence when asked for by PAPER_SCREENSHOT=1.
func TestTableInteractionScreenshot(t *testing.T) {
	if os.Getenv("PAPER_SCREENSHOT") != "1" {
		t.Skip("set PAPER_SCREENSHOT=1 to write docs/images/table-interaction.png")
	}
	const src = "# 表格 / Tables\n\n" +
		"| 组件 | 用途 | 关键约束 |\n" +
		"| --- | :---: | ---: |\n" +
		"| **TextView** | 渲染态：`Markdown` 渲染器 | 没有 insert 光标 API |\n" +
		"| **Textarea** + `code` | 编辑态：自动增高的真输入框 | a \\| b 显示成 a | b |\n" +
		"| 第三行 | 空单元格也显示边框 | 右对齐 |\n\n" +
		"after the table\n"
	a, tr := blockApp(t, src)
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	if err := tr.Click("Textarea + code"); err != nil {
		t.Fatalf("click cell: %v", err)
	}
	tr.Frame()
	writeTableScreenshot(t, tr, "table-interaction.png")

	// A narrow window with many columns scrolls horizontally inside the block.
	var wide strings.Builder
	wide.WriteString("# Wide table\n\n|")
	for c := 1; c <= 8; c++ {
		fmt.Fprintf(&wide, " column %d |", c)
	}
	wide.WriteString("\n|")
	for c := 1; c <= 8; c++ {
		wide.WriteString(" --- |")
	}
	wide.WriteString("\n|")
	for c := 1; c <= 8; c++ {
		fmt.Fprintf(&wide, " value %d |", c)
	}
	wide.WriteString("\n")
	wideSrc := wide.String()
	wa := shell.New(document.New("wide.md", wideSrc))
	wtr := ui.NewTester(wa.Mount, 520, 520)
	t.Cleanup(wtr.Close)
	wtr.Frame()
	wa.State().Select(len(wideSrc), len(wideSrc))
	wa.Apply()
	wtr.Frame()
	wtr.Frame()
	h2, ok := wtr.Find("column 2")
	if !ok {
		t.Fatal("wide table header not found")
	}
	wtr.Scroll(ui.Point{X: h2.X + 12, Y: h2.Y + 12}, 320, 0)
	wtr.Frame()
	wtr.Frame()
	writeTableScreenshot(t, wtr, "table-horizontal-scroll.png")
}

func writeTableScreenshot(t *testing.T, tr *ui.Tester, name string) {
	t.Helper()
	dir := filepath.Join("..", "..", "docs", "images")
	path := filepath.Join(dir, name)
	f, err := os.CreateTemp(dir, "."+name+"-*.png")
	if err != nil {
		t.Fatal(err)
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if err := png.Encode(f, tr.Image()); err != nil {
		f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(tmp, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(tmp, path); err != nil {
		t.Fatal(err)
	}
}
