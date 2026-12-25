package i18n

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// messageCall reports the literal message key passed to a translation helper
// call: i18n.T/F, tr/trf, or a .t/.tf method call on the shell/workbench.
func messageCall(call *ast.CallExpr) (string, bool) {
	var name string
	switch fun := call.Fun.(type) {
	case *ast.Ident:
		name = fun.Name
		// menu.go uses a local t("...") closure over i18n.T for its labels.
		if name != "tr" && name != "trf" && name != "t" {
			return "", false
		}
	case *ast.SelectorExpr:
		if id, ok := fun.X.(*ast.Ident); ok && id.Name == "i18n" {
			if fun.Sel.Name != "T" && fun.Sel.Name != "F" {
				return "", false
			}
		} else if fun.Sel.Name != "t" && fun.Sel.Name != "tf" {
			return "", false
		}
	default:
		return "", false
	}
	if len(call.Args) == 0 {
		return "", false
	}
	lit, ok := call.Args[0].(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	s, err := strconv.Unquote(lit.Value)
	if err != nil {
		return "", false
	}
	return s, true
}

// TestCatalogCoverage scans production Go sources for literal translation
// calls and requires a non-empty Chinese translation for every key. Dynamic
// keys (constant hints, error texts and menu-label slices) are pinned in the
// map and checked by TestDynamicKeys.
func TestCatalogCoverage(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	missing := map[string]bool{}
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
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
		if filepath.Base(filepath.Dir(path)) == "i18n" {
			return nil
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			key, ok := messageCall(call)
			if ok && !Known(key) {
				missing[key] = true
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	keys := make([]string, 0, len(missing))
	for k := range missing {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		t.Errorf("missing Chinese translation for key %q", k)
	}
}

func TestChineseCatalogEntriesNonEmpty(t *testing.T) {
	for key, value := range zh {
		if strings.TrimSpace(value) == "" {
			t.Errorf("empty Chinese translation for %q", key)
		}
	}
}

// TestDynamicKeys pins keys passed indirectly (status constants, transform
// menu labels, error strings and hint constants) so refactors keep them
// translated.
func TestDynamicKeys(t *testing.T) {
	keys := []string{
		"Save the document before inserting images",
		"Save the document before pasting images",
		"Image inserted",
		"Image pasted",
		"Insert image failed",
		"Save failed",
		"Table selection: arrows move, Shift+arrows extend, Enter edit, Esc clear",
		"Uppercase", "Lowercase", "Title Case", "Snake Case", "Kebab Case", "Camel Case", "Pascal Case",
		"Sort Lines", "Reverse Lines", "Unique Lines", "Join Lines", "Trim Trailing Whitespace",
		"Default", "Left", "Center", "Right",
		"Move", "Name", "New File", "New Folder", "Rename",
		"document has no path", "file URL has an unsupported host",
		"local file links are unavailable", "desktop file opener unavailable",
		"system file opener unavailable", "log folder unavailable", "clipboard unavailable",
		"open a folder first", "no entry selected", "cannot modify the workspace folder itself",
		"path is outside the workspace", "target folder is outside the workspace",
		"target is not a folder", "enter a folder relative to the workspace",
		"delete is unavailable", "refusing to delete a symbolic link", "move to trash is unavailable",
		"trash is unavailable", "file manager is unavailable", "clipboard is unavailable",
		"Markdown file names must use .md or .markdown", "save path must use .md or .markdown",
		"file is already open in another tab: %s", "permission denied: file is read-only",
		"empty path", "not a Markdown file", "is a directory", "not a regular file", "no document",
		"documents unavailable",
		"Note", "Tip", "Important", "Warning", "Caution", "Alert",
	}
	for _, k := range keys {
		if !Known(k) {
			t.Errorf("missing Chinese translation for dynamic key %q", k)
		}
	}
}
