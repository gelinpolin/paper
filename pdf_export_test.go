package main

import (
	"bytes"
	"errors"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo"

	"github.com/gelinpolin/paper/internal/export"
	"github.com/gelinpolin/paper/internal/shell"
)

func TestPDFExportDefaultPathAndDialogOptions(t *testing.T) {
	cases := []struct {
		docPath, documentsDir, want string
	}{
		{filepath.Join("/work", "note.md"), "/docs", filepath.Join("/work", "note.pdf")},
		{filepath.Join("/work", "中文.markdown"), "/docs", filepath.Join("/work", "中文.pdf")},
		{filepath.Join("/work", "notes"), "/docs", filepath.Join("/work", "notes.pdf")},
		{"", "/docs", filepath.Join("/docs", "Untitled.pdf")},
		{"", "", "Untitled.pdf"},
	}
	for _, c := range cases {
		if got := exportDefaultPathExt(c.docPath, c.documentsDir, ".pdf"); got != c.want {
			t.Errorf("exportDefaultPathExt(%q,%q,.pdf) = %q, want %q", c.docPath, c.documentsDir, got, c.want)
		}
	}
	var parent mygo.Window
	snap := shell.ExportData{Title: "Hi", Path: filepath.Join("/work", "note.md")}
	opts := exportPDFDialogOptions(&parent, snap, "/docs")
	if opts.Parent != &parent || opts.Title != exportPDFDialogTitle {
		t.Fatalf("dialog basics = %+v", opts)
	}
	if want := filepath.Join("/work", "note.pdf"); opts.DefaultPath != want {
		t.Errorf("default path = %q, want %q", opts.DefaultPath, want)
	}
	if len(opts.Filters) != 1 || opts.Filters[0].Name != "PDF" || len(opts.Filters[0].Extensions) != 1 || opts.Filters[0].Extensions[0] != "pdf" {
		t.Fatalf("filters = %+v", opts.Filters)
	}
}

func TestRunPDFExportActionSuccessCancelAndErrors(t *testing.T) {
	dir := t.TempDir()
	snap := shell.ExportData{Source: "# 中文标题\n\n| A | B |\n| - | - |\n| 1 | 2 |\n", Title: "中文标题", Path: filepath.Join(dir, "笔记.md")}
	var status string
	var gotDest string
	written := runPDFExportAction(pdfExportAction{
		source:       func() shell.ExportData { return snap },
		documentsDir: dir,
		save: func(o mygo.SaveDialogOptions) (string, error) {
			if want := filepath.Join(dir, "笔记.pdf"); o.DefaultPath != want {
				t.Errorf("default = %q, want %q", o.DefaultPath, want)
			}
			return filepath.Join(dir, "导出"), nil
		},
		write: func(dest string, s shell.ExportData) (string, error) {
			gotDest = dest
			return filepath.Join(dir, "导出.pdf"), nil
		},
		setStatus: func(s string) { status = s },
	})
	if written != filepath.Join(dir, "导出.pdf") || gotDest != filepath.Join(dir, "导出") {
		t.Fatalf("written=%q dest=%q", written, gotDest)
	}
	if status != "Exported to 导出.pdf" {
		t.Fatalf("status = %q", status)
	}

	// Cancel: empty destination leaves status and writes nothing.
	status = ""
	var wrote bool
	got := runPDFExportAction(pdfExportAction{
		source: func() shell.ExportData { return snap },
		save:   func(mygo.SaveDialogOptions) (string, error) { return "", nil },
		write: func(string, shell.ExportData) (string, error) {
			wrote = true
			return "", nil
		},
		setStatus: func(s string) { status = s },
	})
	if got != "" || wrote || status != "" {
		t.Fatalf("cancel got=%q wrote=%v status=%q", got, wrote, status)
	}

	// Dialog error shows Export failed and does not write.
	got = runPDFExportAction(pdfExportAction{
		source: func() shell.ExportData { return snap },
		save:   func(mygo.SaveDialogOptions) (string, error) { return "", errors.New("dialog down") },
		write: func(string, shell.ExportData) (string, error) {
			t.Fatal("write called after dialog error")
			return "", nil
		},
		setStatus: func(s string) { status = s },
	})
	if got != "" || status != "Export failed: dialog down" {
		t.Fatalf("dialog error got=%q status=%q", got, status)
	}

	// Write error shows Export failed.
	status = ""
	got = runPDFExportAction(pdfExportAction{
		source: func() shell.ExportData { return snap },
		save:   func(mygo.SaveDialogOptions) (string, error) { return filepath.Join(dir, "x.pdf"), nil },
		write: func(string, shell.ExportData) (string, error) {
			return "", errors.New("disk full")
		},
		setStatus: func(s string) { status = s },
	})
	if got != "" || status != "Export failed: disk full" {
		t.Fatalf("write error got=%q status=%q", got, status)
	}

	// Missing action parts are a no-op.
	if got := runPDFExportAction(pdfExportAction{}); got != "" {
		t.Fatalf("empty action = %q", got)
	}
}

func TestWritePDFForDocumentTablesAndRealMermaid(t *testing.T) {
	dir := t.TempDir()
	var table strings.Builder
	table.WriteString("| 列一 | 列二 | 列三 |\n| :--- | :---: | ---: |\n")
	for i := 0; i < 45; i++ {
		table.WriteString("| 第" + strings.Repeat("中", i%7+1) + "行 | 说明文字 <br>第二行 | " + strings.Repeat("x", i%5+1) + " |\n")
	}
	src := "# PDF 测试\n\n" +
		"中文段落 **加粗** English mixed.\n\n" +
		"\x60\x60\x60mermaid\nflowchart TD\n  A[开始] --> B{判断}\n  B -->|是| C[完成节点]\n  B -->|否| D[重试节点]\n\x60\x60\x60\n\n" +
		table.String()
	docPath := filepath.Join(dir, "sample.md")
	snap := shell.ExportData{Source: src, Title: "PDF 测试", Path: docPath}
	written, err := writePDFForDocument(filepath.Join(dir, "out"), snap)
	if err != nil {
		t.Fatalf("writePDFForDocument: %v", err)
	}
	if written != filepath.Join(dir, "out.pdf") {
		t.Fatalf("written = %q", written)
	}
	data, err := os.ReadFile(written)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(data, []byte("%PDF-")) || !bytes.Contains(data, []byte("/Subtype /Image")) {
		t.Fatalf("PDF missing header or rendered Mermaid image (len=%d)", len(data))
	}
	if pages := strings.Count(string(data), "/Type /Page"); pages < 2 {
		t.Fatalf("expected multipage PDF with full table, page markers=%d", pages)
	}
	if out := os.Getenv("PAPER_PDF_MAIN_OUT"); out != "" {
		if err := os.WriteFile(out, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestPDFMermaidRendererProducesHighResPNG(t *testing.T) {
	m, err := newPDFMermaidRenderer()
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	img, err := m.Render("flowchart LR\n  A[开始] --> B[结束]")
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if img.Width <= 0 || img.Height <= 0 || len(img.Data) == 0 {
		t.Fatalf("empty diagram result: %+v", img)
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(img.Data))
	if err != nil {
		t.Fatalf("PNG decode: %v", err)
	}
	if cfg.Width != 3600 && cfg.Height != 3600 {
		if float64(cfg.Width) < float64(img.Width)*7.9 || float64(cfg.Height) < float64(img.Height)*7.9 {
			t.Fatalf("diagram raster too small: png %dx%d for logical %vx%v (want ~8x)", cfg.Width, cfg.Height, img.Width, img.Height)
		}
	}
	again, err := m.Render("flowchart LR\n  A[开始] --> B[结束]")
	if err != nil || !bytes.Equal(again.Data, img.Data) {
		t.Fatalf("cached render mismatch: err=%v", err)
	}
}

func TestPDFMenuItemsAndDispatch(t *testing.T) {
	var calls int
	var got *mygo.Window
	items := appMenuTemplate(menuActions{exportPDF: func(win *mygo.Window) {
		calls++
		got = win
	}})
	var file *mygo.MenuItem
	for _, it := range items {
		if it.Role == mygo.RoleFileMenu {
			file = it
			break
		}
	}
	if file == nil {
		t.Fatal("File menu missing")
	}
	pdfItem := viewItem(t, file.Submenu, exportPDFMenuItemID)
	if pdfItem.Label != exportPDFMenuItemLabel || pdfItem.Role != "" || pdfItem.Accelerator != "" || pdfItem.Click == nil {
		t.Fatalf("PDF item = %+v", pdfItem)
	}
	win := &mygo.Window{}
	pdfItem.Click(pdfItem, win)
	if calls != 1 || got != win {
		t.Fatalf("PDF click calls=%d win=%v", calls, got)
	}
	// Both export entries sit together after Revert.
	htmlAt, pdfAt, revertAt := -1, -1, -1
	for i, it := range file.Submenu {
		switch it.ID {
		case exportMenuItemID:
			htmlAt = i
		case exportPDFMenuItemID:
			pdfAt = i
		}
		if it.Role == mygo.RoleRevert {
			revertAt = i
		}
	}
	if htmlAt < 0 || pdfAt < 0 || pdfAt != htmlAt+1 {
		t.Fatalf("export menu items not adjacent: html=%d pdf=%d", htmlAt, pdfAt)
	}
	if revertAt >= 0 && pdfAt < revertAt {
		t.Fatalf("PDF export at %d, want after Revert at %d", pdfAt, revertAt)
	}
	// Nil action still has a safe click handler.
	empty := appMenuTemplate(menuActions{})
	var emptyFile *mygo.MenuItem
	for _, it := range empty {
		if it.Role == mygo.RoleFileMenu {
			emptyFile = it
		}
	}
	var emptyPDF *mygo.MenuItem
	for _, it := range emptyFile.Submenu {
		if it.ID == exportPDFMenuItemID {
			emptyPDF = it
		}
	}
	if emptyPDF == nil || emptyPDF.Click == nil {
		t.Fatal("nil PDF action item missing click")
	}
	emptyPDF.Click(emptyPDF, win)
}

func TestPDFWriteFileBytesDefaultExtension(t *testing.T) {
	dir := t.TempDir()
	written, err := export.WriteFileBytes(filepath.Join(dir, "noext"), ".pdf", []byte("%PDF-1.7\n"))
	if err != nil || written != filepath.Join(dir, "noext.pdf") {
		t.Fatalf("written=%q err=%v", written, err)
	}
	data, _ := os.ReadFile(written)
	if string(data) != "%PDF-1.7\n" {
		t.Fatalf("data = %q", data)
	}
}

func TestStartPDFExportActionIsNonBlockingAndReportsAsync(t *testing.T) {
	dir := t.TempDir()
	snap := shell.ExportData{Source: "# Hi\n", Title: "Hi", Path: filepath.Join(dir, "doc.md")}
	var status string
	sourceCalls := 0
	var work func()
	startPDFExportAction(pdfExportAction{
		source: func() shell.ExportData {
			sourceCalls++
			return snap
		},
		documentsDir: dir,
		save: func(o mygo.SaveDialogOptions) (string, error) {
			if o.DefaultPath != filepath.Join(dir, "doc.pdf") {
				t.Errorf("default path = %q", o.DefaultPath)
			}
			return filepath.Join(dir, "out"), nil
		},
		write: func(dest string, got shell.ExportData) (string, error) {
			if dest != filepath.Join(dir, "out") || got.Source != snap.Source {
				t.Errorf("write dest=%q snap=%+v", dest, got)
			}
			return filepath.Join(dir, "out.pdf"), nil
		},
		setStatus: func(s string) { status = s },
	}, func(fn func()) { work = fn })
	if sourceCalls != 1 || work == nil {
		t.Fatalf("sourceCalls=%d workNil=%v", sourceCalls, work == nil)
	}
	if status != "" {
		t.Fatalf("status changed before background work ran: %q", status)
	}
	work()
	if status != "Exported to out.pdf" {
		t.Fatalf("async success status = %q", status)
	}

	// Async write error reports Export failed.
	status = ""
	startPDFExportAction(pdfExportAction{
		source:    func() shell.ExportData { return snap },
		save:      func(mygo.SaveDialogOptions) (string, error) { return filepath.Join(dir, "x.pdf"), nil },
		write:     func(string, shell.ExportData) (string, error) { return "", errors.New("disk full") },
		setStatus: func(s string) { status = s },
	}, func(fn func()) { fn() })
	if status != "Export failed: disk full" {
		t.Fatalf("async error status = %q", status)
	}

	// Cancel and dialog error never launch background work.
	launched := 0
	startPDFExportAction(pdfExportAction{
		source: func() shell.ExportData { return snap },
		save:   func(mygo.SaveDialogOptions) (string, error) { return "", nil },
		write:  func(string, shell.ExportData) (string, error) { t.Fatal("write on cancel"); return "", nil },
	}, func(fn func()) { launched++ })
	status = ""
	startPDFExportAction(pdfExportAction{
		source:    func() shell.ExportData { return snap },
		save:      func(mygo.SaveDialogOptions) (string, error) { return "", errors.New("dialog down") },
		write:     func(string, shell.ExportData) (string, error) { t.Fatal("write on dialog error"); return "", nil },
		setStatus: func(s string) { status = s },
	}, func(fn func()) { launched++ })
	if launched != 0 || status != "Export failed: dialog down" {
		t.Fatalf("launched=%d status=%q", launched, status)
	}
	startPDFExportAction(pdfExportAction{}, func(fn func()) { launched++ })
}

func TestHighlightCodeForPDF(t *testing.T) {
	lines := highlightCodeForPDF("go", "func main() {\n\t// comment\n\tx := 42\n\tfmt.Println(x)\n}")
	if len(lines) != 5 {
		t.Fatalf("lines = %d, want 5", len(lines))
	}
	has := func(line []export.PDFCodeToken, tone export.PDFCodeTone) bool {
		for _, tok := range line {
			if tok.Tone == tone {
				return true
			}
		}
		return false
	}
	if !has(lines[0], export.PDFCodeKeyword) {
		t.Fatalf("func line missing keyword tone: %+v", lines[0])
	}
	if !has(lines[1], export.PDFCodeComment) {
		t.Fatalf("comment line missing comment tone: %+v", lines[1])
	}
	if !has(lines[2], export.PDFCodeProperty) {
		t.Fatalf("number line missing property tone: %+v", lines[2])
	}
	if got := highlightCodeForPDF("definitely-not-a-real-language", "x := 1"); got != nil {
		t.Fatalf("unknown language should return nil, got %+v", got)
	}
	if got := highlightCodeForPDF("go", ""); len(got) != 1 || len(got[0]) != 0 {
		t.Fatalf("empty code = %+v", got)
	}
}
