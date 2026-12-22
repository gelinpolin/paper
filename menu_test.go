package main

import (
	"runtime"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui/editor"
)

func menuSubmenu(t *testing.T, items []*mygo.MenuItem, label string) []*mygo.MenuItem {
	t.Helper()
	for _, it := range items {
		if it.Label == label {
			return it.Submenu
		}
	}
	t.Fatalf("menu %q not found", label)
	return nil
}

func viewItem(t *testing.T, items []*mygo.MenuItem, id string) *mygo.MenuItem {
	t.Helper()
	for _, it := range items {
		if it.ID == id {
			return it
		}
	}
	t.Fatalf("menu item %q not found", id)
	return nil
}

func TestAppMenuTemplateRolesAndViewAccelerators(t *testing.T) {
	items := appMenuTemplate(makeMenuActions())
	roles := map[mygo.MenuRole]int{}
	for _, it := range items {
		roles[it.Role]++
	}
	for _, want := range []mygo.MenuRole{
		mygo.RoleAppMenu, mygo.RoleFileMenu, mygo.RoleEditMenu, mygo.RoleWindowMenu,
	} {
		if roles[want] != 1 {
			t.Errorf("top-level role %q count = %d, want 1", want, roles[want])
		}
	}
	view := menuSubmenu(t, items, "View")
	cases := []struct {
		id, label, accel string
		role             mygo.MenuRole
	}{
		{"view.files", "Toggle File Tree", accelToggleFileTree, ""},
		{"view.outline", "Toggle Outline", accelToggleOutline, ""},
		{"view.zoom-in", "Zoom In", accelZoomIn, ""},
		{"view.zoom-out", "Zoom Out", accelZoomOut, ""},
		{"view.actual-size", "Actual Size", accelActualSize, ""},
		{"view.fullscreen", "Toggle Full Screen", "", mygo.RoleToggleFullScreen},
	}
	for _, c := range cases {
		it := viewItem(t, view, c.id)
		if it.Label != c.label {
			t.Errorf("%s label = %q, want %q", c.id, it.Label, c.label)
		}
		if it.Accelerator != c.accel {
			t.Errorf("%s accelerator = %q, want %q", c.id, it.Accelerator, c.accel)
		}
		if it.Role != c.role {
			t.Errorf("%s role = %q, want %q", c.id, it.Role, c.role)
		}
		if c.role == "" && it.Click == nil {
			t.Errorf("%s has no Click handler", c.id)
		}
	}
	for _, accel := range []string{accelZoomIn, accelZoomOut, accelActualSize} {
		if accel == "CmdOrCtrl+0" || accel == "CmdOrCtrl+=" || accel == "CmdOrCtrl+-" {
			t.Errorf("zoom accelerator %q collides with heading/paragraph shortcuts", accel)
		}
	}
}

func TestApplicationMenuExpandsDocumentRoleMenus(t *testing.T) {
	// NewDocuments is what makes MyGo expand RoleFileMenu with the document
	// roles; production calls it before installAppMenu for the same reason.
	mygo.NewDocuments(mygo.DocumentsOptions[editor.Snapshot]{
		Types:  []mygo.DocumentType{{Name: "Markdown Document", Extensions: []string{"md", "markdown"}}},
		New:    func() editor.Snapshot { return editor.NewBuffer("").Snapshot() },
		Read:   readSnapshot,
		Write:  writeSnapshot,
		Window: func(*mygo.Document[editor.Snapshot]) *mygo.Window { return nil },
	})
	menu := mygo.NewMenu(appMenuTemplate(makeMenuActions()))
	top := menu.Items()
	findTop := func(role mygo.MenuRole) *mygo.MenuItem {
		for _, it := range top {
			if it.Role == role {
				return it
			}
		}
		t.Fatalf("top menu role %q missing after expansion", role)
		return nil
	}
	file := findTop(mygo.RoleFileMenu)
	if len(file.Submenu) == 0 {
		t.Fatal("RoleFileMenu did not expand")
	}
	fileRoles := map[mygo.MenuRole]bool{}
	for _, it := range file.Submenu {
		fileRoles[it.Role] = true
	}
	required := []mygo.MenuRole{mygo.RoleNew, mygo.RoleOpen, mygo.RoleOpenRecent, mygo.RoleSave, mygo.RoleRevert, mygo.RoleClose}
	if runtime.GOOS == "darwin" {
		required = append(required, mygo.RoleDuplicate, mygo.RoleRename, mygo.RoleMoveTo)
	} else {
		required = append(required, mygo.RoleSaveAs, mygo.RoleQuit)
	}
	for _, role := range required {
		if !fileRoles[role] {
			t.Errorf("File menu missing role %q", role)
		}
	}

	edit := findTop(mygo.RoleEditMenu)
	if len(edit.Submenu) == 0 {
		t.Fatal("RoleEditMenu did not expand")
	}
	window := findTop(mygo.RoleWindowMenu)
	if len(window.Submenu) == 0 {
		t.Fatal("RoleWindowMenu did not expand")
	}
	app := findTop(mygo.RoleAppMenu)
	if len(app.Submenu) == 0 {
		t.Fatal("RoleAppMenu did not expand")
	}
}
