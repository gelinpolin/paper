// Package boundary enforces the architecture's UI-generation boundary: the
// packages below the app shell must not depend on MyGo's UI, so that a MyGo
// major version, or a fallback to the previous one, changes the shell alone.
package boundary_test

import (
	"go/parser"
	"go/token"
	"os"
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
	for _, dir := range []string{"../markdown", "../projection", "../document", "../editing"} {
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
// projection must not import MyGo at all.
func TestParserBoundary(t *testing.T) {
	for _, tc := range []struct {
		dir  string
		want string
	}{
		{"../markdown", "github.com/egoist/mygo/ui/markdown/parser"},
		{"../projection", ""},
	} {
		files, err := filepath.Glob(filepath.Join(tc.dir, "*.go"))
		if err != nil {
			t.Fatal(err)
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
				if p != tc.want {
					t.Errorf("%s imports %s, want %q", path, p, tc.want)
				}
			}
		}
	}
}

// Only internal/mermaid may import goja: the renderer is isolated behind its
// Engine contract, so the UI, parser and projection never see a JavaScript
// runtime. A new dependency on goja elsewhere is a boundary break.
func TestGojaOnlyInMermaid(t *testing.T) {
	const goja = "github.com/dop251/goja"
	root := filepath.Join("..", "..")
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "node_modules":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if strings.HasPrefix(rel, "internal"+string(filepath.Separator)+"mermaid") {
			return nil
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imp := range f.Imports {
			if strings.Trim(imp.Path.Value, `"`) == goja {
				t.Errorf("%s imports goja; only internal/mermaid may", rel)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
