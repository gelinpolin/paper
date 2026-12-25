// Package boundary enforces the architecture's UI-generation boundary: the
// packages below the app shell must not depend on MyGo's UI, so that a MyGo
// major version, or a fallback to the previous one, changes the shell alone.
package boundary_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

// uiImports are the packages only the shell may import.
func forbidden(path string) bool {
	switch {
	case path == "github.com/egoist/mygo/ui",
		path == "github.com/egoist/mygo",
		strings.HasPrefix(path, "github.com/egoist/mygo/style"):
		return true
	}
	return false
}

func TestShellOnlyImportsUI(t *testing.T) {
	for _, dir := range []string{"../markdown", "../projection", "../document", "../editing", "../mermaid", "../math", "../export"} {
		files, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil {
			t.Fatal(err)
		}
		if len(files) == 0 {
			t.Fatalf("no Go files in %s", dir)
		}
		for _, path := range files {
			if strings.HasSuffix(path, "_test.go") {
				continue
			}
			f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
			if err != nil {
				t.Fatalf("%s: %v", path, err)
			}
			for _, imp := range f.Imports {
				p := strings.Trim(imp.Path.Value, `"`)
				if forbidden(p) {
					t.Errorf("%s imports %s; only the shell may", path, p)
				}
			}
		}
	}
}

// The Markdown package may use MyGo's parser and nothing else from MyGo; the
// projection and math must not import MyGo. The standalone HTML exporter may
// additionally use MyGo's pure-Go syntax lexer (ui/syntax, which imports only
// regexp and does not depend on package ui) to share the editor's fenced-code
// tokenization without pulling in the UI stack (ADR 0044).
func TestParserBoundary(t *testing.T) {
	for _, tc := range []struct {
		dir  string
		want []string
	}{
		{"../markdown", []string{"github.com/egoist/mygo/ui/markdown/parser"}},
		{"../projection", nil},
		{"../math", nil},
		{"../export", []string{"github.com/egoist/mygo/ui/syntax"}},
	} {
		files, err := filepath.Glob(filepath.Join(tc.dir, "*.go"))
		if err != nil {
			t.Fatal(err)
		}
		allowed := make(map[string]bool, len(tc.want))
		for _, w := range tc.want {
			allowed[w] = true
		}
		for _, path := range files {
			if strings.HasSuffix(path, "_test.go") {
				continue
			}
			f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
			if err != nil {
				t.Fatalf("%s: %v", path, err)
			}
			for _, imp := range f.Imports {
				p := strings.Trim(imp.Path.Value, `"`)
				if !strings.HasPrefix(p, "github.com/egoist/mygo") {
					continue
				}
				if !allowed[p] {
					t.Errorf("%s imports %s, want one of %v", path, p, tc.want)
				}
			}
		}
	}
}

// The Mermaid renderer must stay independent of MyGo's UI and of the app's
// projection/shell layers. goja is its only external runtime dependency.
func TestMermaidImports(t *testing.T) {
	files, err := filepath.Glob("../mermaid/*.go")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no Go files in ../mermaid")
	}
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		for _, imp := range f.Imports {
			p := strings.Trim(imp.Path.Value, `"`)
			switch {
			case p == "github.com/egoist/mygo", strings.HasPrefix(p, "github.com/egoist/mygo/"):
				t.Errorf("%s imports %s; internal/mermaid must not import MyGo", path, p)
			case p == "github.com/gelinpolin/paper/internal/projection",
				p == "github.com/gelinpolin/paper/internal/shell":
				t.Errorf("%s imports %s; internal/mermaid must stay below projection/shell", path, p)
			}
		}
	}
}

// Only internal/math may import Untie. Every other package must reach the
// math renderer through the Engine contract.
func TestUntieImportedOnlyByMath(t *testing.T) {
	const untie = "github.com/caelyreth/untie"
	var importer string
	err := filepath.WalkDir("../..", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			switch entry.Name() {
			case ".git", "vendor", "node_modules":
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imp := range f.Imports {
			p := strings.Trim(imp.Path.Value, "\"")
			if p == untie || strings.HasPrefix(p, untie+"/") {
				importer = path
				if filepath.Base(filepath.Dir(path)) != "math" {
					t.Errorf("%s imports %s; only internal/math may", path, p)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if importer == "" {
		t.Fatal("no production package imports untie; internal/math should")
	}
}

// Only internal/mermaid may import goja. Every other package must reach the
// renderer through the Engine contract.
func TestGojaImportedOnlyByMermaid(t *testing.T) {
	const goja = "github.com/dop251/goja"
	var importer string
	err := filepath.WalkDir("../..", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			switch entry.Name() {
			case ".git", "vendor", "node_modules":
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imp := range f.Imports {
			if strings.Trim(imp.Path.Value, `"`) == goja {
				importer = path
				if filepath.Base(filepath.Dir(path)) != "mermaid" {
					t.Errorf("%s imports goja; only internal/mermaid may", path)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if importer == "" {
		t.Fatal("no production package imports goja; internal/mermaid should")
	}
}
