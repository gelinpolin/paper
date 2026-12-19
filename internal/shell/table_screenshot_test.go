package shell_test

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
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
	dir := filepath.Join("..", "..", "docs", "images")
	path := filepath.Join(dir, "table-interaction.png")
	f, err := os.CreateTemp(dir, ".table-interaction-*.png")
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
