package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/egoist/mygo"

	"github.com/gelinpolin/paper/internal/export"
	"github.com/gelinpolin/paper/internal/shell"
)

func TestExportDefaultPath(t *testing.T) {
	cases := []struct {
		name         string
		docPath      string
		documentsDir string
		want         string
	}{
		{"beside markdown file", filepath.Join("/work", "note.md"), "/docs", filepath.Join("/work", "note.html")},
		{"cjk stem", filepath.Join("/work", "中文笔记.markdown"), "/docs", filepath.Join("/work", "中文笔记.html")},
		{"no extension", filepath.Join("/work", "notes"), "/docs", filepath.Join("/work", "notes.html")},
		{"dotted directory", filepath.Join("/work.v1", "note.md"), "/docs", filepath.Join("/work.v1", "note.html")},
		{"untitled in documents", "", "/docs", filepath.Join("/docs", "Untitled.html")},
		{"untitled without documents dir", "", "", "Untitled.html"},
	}
	for _, c := range cases {
		if got := exportDefaultPath(c.docPath, c.documentsDir); got != c.want {
			t.Errorf("%s: exportDefaultPath(%q, %q) = %q, want %q", c.name, c.docPath, c.documentsDir, got, c.want)
		}
	}
}

func TestExportDialogOptions(t *testing.T) {
	var parent mygo.Window
	snap := shell.ExportData{Source: "# Hi\n", Title: "Hi", Path: filepath.Join("/work", "note.md")}
	opts := exportDialogOptions(&parent, snap, "/docs")
	if opts.Parent != &parent {
		t.Error("dialog parent was not propagated")
	}
	if opts.Title != "Export to HTML" {
		t.Errorf("title = %q", opts.Title)
	}
	if want := filepath.Join("/work", "note.html"); opts.DefaultPath != want {
		t.Errorf("default path = %q, want %q", opts.DefaultPath, want)
	}
	if len(opts.Filters) != 1 || opts.Filters[0].Name != "HTML" {
		t.Fatalf("filters = %+v", opts.Filters)
	}
	exts := opts.Filters[0].Extensions
	if len(exts) != 2 || exts[0] != "html" || exts[1] != "htm" {
		t.Errorf("filter extensions = %v, want [html htm]", exts)
	}

	untitled := exportDialogOptions(nil, shell.ExportData{Title: "Untitled"}, "/docs")
	if want := filepath.Join("/docs", "Untitled.html"); untitled.DefaultPath != want {
		t.Errorf("untitled default path = %q, want %q", untitled.DefaultPath, want)
	}
}

func TestRunExportActionSuccessWritesHTML(t *testing.T) {
	dir := t.TempDir()
	const src = "# 中文标题\r\n\r\n**粗体** 与 `代码`\r\n"
	snap := shell.ExportData{Source: src, Title: "中文标题", Path: filepath.Join(dir, "笔记.md")}
	var status string
	var opts mygo.SaveDialogOptions
	written := runExportAction(exportAction{
		source:       func() shell.ExportData { return snap },
		documentsDir: dir,
		save: func(o mygo.SaveDialogOptions) (string, error) {
			opts = o
			return filepath.Join(dir, "导出"), nil // no extension: WriteFile adds .html
		},
		write:     export.WriteFile,
		setStatus: func(s string) { status = s },
	})
	target := filepath.Join(dir, "导出.html")
	if written != target {
		t.Fatalf("written = %q, want %q", written, target)
	}
	if want := filepath.Join(dir, "笔记.html"); opts.DefaultPath != want {
		t.Errorf("dialog default path = %q, want %q", opts.DefaultPath, want)
	}
	if status != "Exported to 导出.html" {
		t.Errorf("status = %q", status)
	}
	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if !utf8.Valid(data) {
		t.Fatal("exported HTML is not valid UTF-8")
	}
	got := string(data)
	for _, want := range []string{
		"<!DOCTYPE html>",
		"<title>中文标题</title>",
		"<h1 id=\"中文标题\">中文标题</h1>",
		"<strong>粗体</strong>",
		"<code>代码</code>",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("exported HTML missing %q:\n%s", want, got)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "导出")); !os.IsNotExist(err) {
		t.Errorf("unexpected file without .html extension: %v", err)
	}
}

func TestRunExportActionCancelWritesNothing(t *testing.T) {
	dir := t.TempDir()
	statusCalls := 0
	wrote := false
	got := runExportAction(exportAction{
		source: func() shell.ExportData {
			return shell.ExportData{Source: "x", Title: "x", Path: filepath.Join(dir, "x.md")}
		},
		save: func(mygo.SaveDialogOptions) (string, error) { return "", nil },
		write: func(dest, src, title string) (string, error) {
			wrote = true
			return dest, nil
		},
		setStatus: func(string) { statusCalls++ },
	})
	if got != "" || wrote || statusCalls != 0 {
		t.Fatalf("cancel result=%q wrote=%v statusCalls=%d, want no write and no status", got, wrote, statusCalls)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("canceled export created files: %v", entries)
	}
}

func TestRunExportActionErrors(t *testing.T) {
	dir := t.TempDir()
	snap := shell.ExportData{Source: "# Hi\n", Title: "Hi", Path: filepath.Join(dir, "note.md")}

	status := ""
	wrote := false
	got := runExportAction(exportAction{
		source: func() shell.ExportData { return snap },
		save: func(mygo.SaveDialogOptions) (string, error) {
			return "", errors.New("dialog broke")
		},
		write: func(dest, src, title string) (string, error) {
			wrote = true
			return dest, nil
		},
		setStatus: func(s string) { status = s },
	})
	if got != "" || wrote || status != "Export failed: dialog broke" {
		t.Fatalf("dialog error result=%q wrote=%v status=%q", got, wrote, status)
	}

	status = ""
	got = runExportAction(exportAction{
		source: func() shell.ExportData { return snap },
		save: func(mygo.SaveDialogOptions) (string, error) {
			return filepath.Join(dir, "out.html"), nil
		},
		write: func(dest, src, title string) (string, error) {
			return "", errors.New("disk full")
		},
		setStatus: func(s string) { status = s },
	})
	if got != "" || status != "Export failed: disk full" {
		t.Fatalf("write error result=%q status=%q", got, status)
	}
}

func TestRunExportActionNoSourceNoOp(t *testing.T) {
	if got := runExportAction(exportAction{}); got != "" {
		t.Fatalf("empty action returned %q", got)
	}
	runExportWindow(nil, nil)
}
