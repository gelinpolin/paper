package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func accessSelectedItem(tr *ui.Tester) string {
	for _, a := range tr.AccessAll() {
		if a.Role == ui.RoleListItem && a.Selected {
			return a.Name
		}
	}
	return ""
}

func accessDialogNames(tr *ui.Tester) string {
	var out []string
	for _, a := range tr.AccessAll() {
		if a.Role == ui.RoleDialog || a.Role == ui.RoleComboBox || a.Role == ui.RoleList {
			out = append(out, fmt.Sprintf("%v:%q", a.Role, a.Name))
		}
	}
	return strings.Join(out, ", ")
}

func TestWorkbenchQuickOpenTabsWorkspaceKeyboardAndNoMutation(t *testing.T) {
	ws := t.TempDir()
	a := filepath.Join(ws, "a.md")
	b := filepath.Join(ws, "b.md")
	c := filepath.Join(ws, "c.md")
	sub := filepath.Join(ws, "sub", "d.md")
	cjk := filepath.Join(ws, "中文.md")
	writeTestDoc(t, a, "# A\n")
	writeTestDoc(t, b, "# B\n")
	writeTestDoc(t, c, "# C\n")
	writeTestDoc(t, sub, "# D\n")
	writeTestDoc(t, cjk, "# 中文\n")
	writeTestDoc(t, filepath.Join(ws, "note.txt"), "ignored")

	prefs := testWorkbenchPrefs(t, ws)
	wb := newWorkbench(prefs, nil)
	if err := wb.OpenFile(a); err != nil {
		t.Fatal(err)
	}
	if err := wb.OpenFile(b); err != nil {
		t.Fatal(err)
	}
	aVer := wb.tabs[0].app.Document().Buffer().Version()
	bVer := wb.tabs[1].app.Document().Buffer().Version()
	aSel := wb.tabs[0].app.State().Selection()
	bSel := wb.tabs[1].app.State().Selection()

	// Candidate rows: open tabs first, workspace files not open, no duplicate
	// of already-open workspace files, and no rejected extensions.
	items := wb.quickOpenItems()
	ids := map[string]bool{}
	var titles []string
	for _, it := range items {
		if it.ID == "" || ids[it.ID] {
			t.Fatalf("bad or duplicate quick open id %q in %+v", it.ID, items)
		}
		ids[it.ID] = true
		titles = append(titles, it.Title)
	}
	if got := strings.Join(titles, ","); got != "a.md,b.md,c.md,d.md,中文.md" {
		t.Fatalf("quick open candidates = %q", got)
	}

	tr := ui.NewTester(wb.Mount, 900, 700)
	defer tr.Close()
	tr.Frame()
	tr.Frame()

	// Ctrl/Cmd+P opens the modal Quick Open palette.
	tr.Key(ui.Cmd, ui.KeyP)
	tr.Frame()
	if !wb.shellWin.QuickOpenVisible() {
		t.Fatalf("Quick Open did not open; texts=%q", tr.Texts())
	}
	if _, ok := tr.AccessByRole(ui.RoleDialog, "Quick Open"); !ok {
		t.Fatalf("Quick Open dialog missing: %s", accessDialogNames(tr))
	}
	if _, ok := tr.AccessByRole(ui.RoleComboBox, "Quick Open"); !ok {
		t.Fatalf("Quick Open input missing: %s", accessDialogNames(tr))
	}

	// Typing filters to the workspace file; Enter opens it as a new tab.
	tr.Type("c")
	tr.Frame()
	if got := accessSelectedItem(tr); got != "c.md" {
		t.Fatalf("selected after query = %q, texts=%q", got, tr.Texts())
	}
	tr.Key(0, ui.KeyEnter)
	tr.Frame()
	if wb.shellWin.QuickOpenVisible() {
		t.Fatal("Quick Open stayed open after choosing")
	}
	if wb.activeTab().path != c || len(wb.tabs) != 3 {
		t.Fatalf("after choosing c: active=%q tabs=%d", wb.activeTab().title(), len(wb.tabs))
	}

	// Reopening focuses an existing open tab instead of duplicating it.
	tr.Key(ui.Cmd, ui.KeyP)
	tr.Frame()
	tr.Type("a")
	tr.Frame()
	if got := accessSelectedItem(tr); got != "a.md" {
		t.Fatalf("selected after query a = %q texts=%q", got, tr.Texts())
	}
	tr.Key(0, ui.KeyEnter)
	tr.Frame()
	if wb.activeTab().path != a || len(wb.tabs) != 3 {
		t.Fatalf("after choosing a: active=%q tabs=%d", wb.activeTab().title(), len(wb.tabs))
	}

	// Down chooses the next row (b.md) and Enter focuses it.
	tr.Key(ui.Cmd, ui.KeyP)
	tr.Frame()
	if got := accessSelectedItem(tr); got != "a.md" {
		t.Fatalf("initial quick open selection = %q", got)
	}
	tr.Key(0, ui.KeyDown)
	tr.Frame()
	if got := accessSelectedItem(tr); got != "b.md" {
		t.Fatalf("selection after Down = %q", got)
	}
	tr.Key(0, ui.KeyEnter)
	tr.Frame()
	if wb.activeTab().path != b {
		t.Fatalf("after Down+Enter active = %q, want b.md", wb.activeTab().title())
	}

	// Unicode filtering opens the CJK file.
	tr.Key(ui.Cmd, ui.KeyP)
	tr.Frame()
	tr.Type("中文")
	tr.Frame()
	if got := accessSelectedItem(tr); got != "中文.md" {
		t.Fatalf("CJK selection = %q texts=%q", got, tr.Texts())
	}
	tr.Key(0, ui.KeyEnter)
	tr.Frame()
	if wb.activeTab().path != cjk || len(wb.tabs) != 4 {
		t.Fatalf("after choosing 中文 active=%q tabs=%d", wb.activeTab().title(), len(wb.tabs))
	}

	// Escape closes without changing the active tab or any source.
	tr.Key(ui.Cmd, ui.KeyP)
	tr.Frame()
	tr.Key(0, ui.KeyEscape)
	tr.Frame()
	if wb.shellWin.QuickOpenVisible() {
		t.Fatal("Escape did not close Quick Open")
	}
	if wb.activeTab().path != cjk {
		t.Fatalf("Escape changed active to %q", wb.activeTab().title())
	}
	if wb.tabs[0].app.Document().Buffer().Version() != aVer || wb.tabs[1].app.Document().Buffer().Version() != bVer {
		t.Fatal("Quick Open mutated document source")
	}
	if wb.tabs[0].app.State().Selection() != aSel || wb.tabs[1].app.State().Selection() != bSel {
		t.Fatal("Quick Open mutated selection")
	}
	if wb.tabs[0].host.State().Edited || wb.tabs[1].host.State().Edited {
		t.Fatal("Quick Open marked documents edited")
	}

	// Quick Open also works with focus outside the editor via the window
	// shortcut.
	if err := tr.Focus("All Tabs"); err != nil {
		t.Fatalf("focus All Tabs: %v", err)
	}
	tr.Key(ui.Cmd, ui.KeyP)
	tr.Frame()
	if !wb.shellWin.QuickOpenVisible() {
		t.Fatal("window-level Ctrl/Cmd+P did not open Quick Open")
	}
	tr.Key(0, ui.KeyEscape)
	tr.Frame()
}

func TestWorkbenchQuickOpenBoundsWorkspaceResults(t *testing.T) {
	ws := t.TempDir()
	for i := 0; i < 230; i++ {
		writeTestDoc(t, filepath.Join(ws, fmt.Sprintf("file%03d.md", i)), "# F\n")
	}
	outside := filepath.Join(t.TempDir(), "outside.md")
	writeTestDoc(t, outside, "# Outside\n")
	prefs := testWorkbenchPrefs(t, ws)
	wb := newWorkbench(prefs, nil)
	if err := wb.OpenFile(outside); err != nil {
		t.Fatal(err)
	}
	items := wb.quickOpenItems()
	workspaceCount := 0
	disabledNotice := 0
	ids := map[string]bool{}
	for _, it := range items {
		if IDs := it.ID; IDs == "" || ids[IDs] {
			t.Fatalf("bad or duplicate id %q", it.ID)
		}
		ids[it.ID] = true
		switch {
		case it.ID == "file:limit":
			disabledNotice++
			if !it.Disabled {
				t.Fatalf("limit notice is selectable: %+v", it)
			}
		case strings.HasPrefix(it.ID, "file:"):
			workspaceCount++
		}
	}
	if workspaceCount > maxQuickOpenWorkspaceFiles {
		t.Fatalf("workspace candidates = %d, cap %d", workspaceCount, maxQuickOpenWorkspaceFiles)
	}
	if workspaceCount != maxQuickOpenWorkspaceFiles {
		t.Fatalf("workspace candidates = %d, want cap %d", workspaceCount, maxQuickOpenWorkspaceFiles)
	}
	if disabledNotice != 1 {
		t.Fatalf("disabled limit notice count = %d, want 1", disabledNotice)
	}
	for _, it := range items {
		if it.ID == "file:"+outside {
			t.Fatalf("outside-workspace tab included as a workspace candidate: %+v", it)
		}
	}
}

func TestWorkbenchDocumentSwitchShortcuts(t *testing.T) {
	ws := t.TempDir()
	a := filepath.Join(ws, "a.md")
	b := filepath.Join(ws, "b.md")
	c := filepath.Join(ws, "c.md")
	writeTestDoc(t, a, "# A\n")
	writeTestDoc(t, b, "# B\n")
	writeTestDoc(t, c, "# C\n")
	prefs := testWorkbenchPrefs(t, ws)
	wb := newWorkbench(prefs, nil)
	for _, p := range []string{a, b, c} {
		if err := wb.OpenFile(p); err != nil {
			t.Fatal(err)
		}
	}
	versions := make([]uint64, len(wb.tabs))
	selections := make([]any, len(wb.tabs))
	for i, tab := range wb.tabs {
		versions[i] = tab.app.Document().Buffer().Version()
		selections[i] = tab.app.State().Selection()
	}
	if wb.activeTab().path != c {
		t.Fatalf("initial active = %q, want c.md", wb.activeTab().title())
	}
	tr := ui.NewTester(wb.Mount, 900, 700)
	defer tr.Close()
	tr.Frame()
	tr.Frame()

	// Ctrl+Tab wraps from the last tab to the first.
	tr.Key(ui.Ctrl, ui.KeyTab)
	tr.Frame()
	if wb.activeTab().path != a {
		t.Fatalf("Ctrl+Tab from c active = %q, want a.md", wb.activeTab().title())
	}
	assertSession(t, prefs, []string{a, b, c}, 0)
	// Ctrl+Shift+Tab goes back to c, wrapping to the last tab.
	tr.Key(ui.Ctrl|ui.Shift, ui.KeyTab)
	tr.Frame()
	if wb.activeTab().path != c {
		t.Fatalf("Ctrl+Shift+Tab from a active = %q, want c.md", wb.activeTab().title())
	}
	assertSession(t, prefs, []string{a, b, c}, 2)
	// Ctrl+Shift+Tab then Ctrl+Tab move linearly.
	tr.Key(ui.Ctrl|ui.Shift, ui.KeyTab)
	tr.Frame()
	if wb.activeTab().path != b {
		t.Fatalf("previous active = %q, want b.md", wb.activeTab().title())
	}
	tr.Key(ui.Ctrl, ui.KeyTab)
	tr.Frame()
	if wb.activeTab().path != c {
		t.Fatalf("next active = %q, want c.md", wb.activeTab().title())
	}
	// Window-level shortcut when focus is outside the editor.
	if err := tr.Focus("All Tabs"); err != nil {
		t.Fatal(err)
	}
	tr.Key(ui.Ctrl, ui.KeyTab)
	tr.Frame()
	if wb.activeTab().path != a {
		t.Fatalf("focus-outside Ctrl+Tab active = %q, want a.md", wb.activeTab().title())
	}
	for i, tab := range wb.tabs {
		if tab.app.Document().Buffer().Version() != versions[i] || fmt.Sprint(tab.app.State().Selection()) != fmt.Sprint(selections[i]) {
			t.Fatalf("switching tabs mutated %s source or selection", tab.title())
		}
	}
}

func TestWorkbenchReopenClosedTabShortcut(t *testing.T) {
	ws := t.TempDir()
	a := filepath.Join(ws, "a.md")
	b := filepath.Join(ws, "b.md")
	writeTestDoc(t, a, "# A\n")
	writeTestDoc(t, b, "# B\n")
	prefs := testWorkbenchPrefs(t, ws)
	wb := newWorkbench(prefs, nil)
	if err := wb.OpenFile(a); err != nil {
		t.Fatal(err)
	}
	if err := wb.OpenFile(b); err != nil {
		t.Fatal(err)
	}
	tr := ui.NewTester(wb.Mount, 900, 700)
	defer tr.Close()
	tr.Frame()
	tr.Frame()
	if err := tr.Click("Close b.md"); err != nil {
		t.Fatalf("close b.md: %v", err)
	}
	tr.Frame()
	if wbTabByPath(t, wb, a) == nil || len(wb.tabs) != 1 {
		t.Fatalf("after closing b tabs=%v", wbTabTitles(wb))
	}
	tr.Key(ui.Cmd|ui.Shift, ui.KeyT)
	tr.Frame()
	tr.Frame()
	if got, want := strings.Join(wbTabTitles(wb), ","), "a.md,b.md"; got != want {
		t.Fatalf("after Ctrl/Cmd+Shift+T tabs = %q, want %q", got, want)
	}
	if wb.activeTab().path != b {
		t.Fatalf("reopened active = %q", wb.activeTab().title())
	}
	if got := wb.activeTab().app.Document().Buffer().String(); got != "# B\n" {
		t.Fatalf("reopened source = %q", got)
	}
	if wb.activeTab().host.State().Edited {
		t.Fatal("reopened tab is marked edited")
	}
	if wbTabByPath(t, wb, a).app.Document().Buffer().String() != "# A\n" {
		t.Fatal("reopening mutated the other tab")
	}
	assertSession(t, prefs, []string{a, b}, 1)
}

func TestWorkbenchTabDragReorderAndMoveMenuSessionOnly(t *testing.T) {
	ws := t.TempDir()
	a := filepath.Join(ws, "a.md")
	b := filepath.Join(ws, "b.md")
	c := filepath.Join(ws, "c.md")
	writeTestDoc(t, a, "# A\n")
	writeTestDoc(t, b, "# B\n")
	writeTestDoc(t, c, "# C\n")
	prefs := testWorkbenchPrefs(t, ws)
	wb := newWorkbench(prefs, nil)
	for _, p := range []string{a, b, c} {
		if err := wb.OpenFile(p); err != nil {
			t.Fatal(err)
		}
	}
	versions := map[string]uint64{}
	for _, tab := range wb.tabs {
		versions[tab.path] = tab.app.Document().Buffer().Version()
	}
	tr := ui.NewTester(wb.Mount, 900, 700)
	defer tr.Close()
	tr.Frame()
	tr.Frame()
	if _, ok := tr.AccessByRole(ui.RoleTabList, "Documents"); !ok {
		t.Fatalf("document tab list missing: %q", tr.Texts())
	}

	showA, ok := tr.AccessByRole(ui.RoleTab, "a.md")
	if !ok {
		t.Fatalf("a.md tab missing: %q", tr.Texts())
	}
	showC, ok := tr.AccessByRole(ui.RoleTab, "c.md")
	if !ok {
		t.Fatalf("c.md tab missing: %q", tr.Texts())
	}
	from := ui.Point{X: showA.Bounds.X + showA.Bounds.W/2, Y: showA.Bounds.Y + showA.Bounds.H/2}
	to := ui.Point{X: showC.Bounds.X + showC.Bounds.W/2, Y: showC.Bounds.Y + showC.Bounds.H/2}
	tr.Drag(from, to)
	tr.Frame()
	if got, want := strings.Join(wbTabTitles(wb), ","), "b.md,c.md,a.md"; got != want {
		t.Fatalf("after drag tabs = %q, want %q", got, want)
	}
	if wb.activeTab().path != c {
		t.Fatalf("drag changed active tab to %q", wb.activeTab().title())
	}
	assertSession(t, prefs, []string{b, c, a}, 1)
	for _, tab := range wb.tabs {
		if tab.app.Document().Buffer().Version() != versions[tab.path] {
			t.Fatalf("drag mutated %s source", tab.title())
		}
		if tab.host.State().Edited {
			t.Fatalf("drag marked %s edited", tab.title())
		}
	}
	// Accessible tab roles remain named and the active tab checked.
	tabC, ok := tr.AccessByRole(ui.RoleTab, "c.md")
	if !ok || !tabC.Selected {
		t.Fatalf("active tab c.md access = %+v found=%v", tabC, ok)
	}

	// The deterministic move action (also the View menu keyboard alternative)
	// moves the active tab left.
	wb.MoveActiveTab(-1)
	if got, want := strings.Join(wbTabTitles(wb), ","), "c.md,b.md,a.md"; got != want {
		t.Fatalf("after MoveActiveTab tabs = %q, want %q", got, want)
	}
	assertSession(t, prefs, []string{c, b, a}, 0)
	// Moving past the edge clamps.
	wb.MoveActiveTab(-1)
	if got, want := strings.Join(wbTabTitles(wb), ","), "c.md,b.md,a.md"; got != want {
		t.Fatalf("clamped move tabs = %q, want %q", got, want)
	}
	for _, tab := range wb.tabs {
		if tab.app.Document().Buffer().Version() != versions[tab.path] {
			t.Fatalf("reorder mutated %s source", tab.title())
		}
	}
}

func TestWorkbenchTabStripOverflowReachesEveryTabAndKeepsActiveVisible(t *testing.T) {
	ws := t.TempDir()
	var paths []string
	for i := 0; i < 25; i++ {
		p := filepath.Join(ws, fmt.Sprintf("file%02d.md", i))
		writeTestDoc(t, p, fmt.Sprintf("# %d\n", i))
		paths = append(paths, p)
	}
	prefs := testWorkbenchPrefs(t, ws)
	wb := newWorkbench(prefs, nil)
	for _, p := range paths {
		if err := wb.OpenFile(p); err != nil {
			t.Fatal(err)
		}
	}
	// Start on the visible first tab so choosing the last tab really has to
	// scroll the overflowing strip.
	wb.selectTab(wb.tabs[0].id)
	const width = 900
	tr := ui.NewTester(wb.Mount, width, 700)
	defer tr.Close()
	tr.Frame()
	tr.Frame()

	allTabs, ok := tr.AccessByRole(ui.RoleMenuButton, "All Tabs")
	if !ok {
		t.Fatalf("All Tabs button missing: %q", tr.Texts())
	}
	if allTabs.Bounds.X < 0 || allTabs.Bounds.X+allTabs.Bounds.W > width {
		t.Fatalf("All Tabs button clipped: %+v", allTabs.Bounds)
	}
	newTab, ok := tr.AccessByRole(ui.RoleButton, "New Tab")
	if !ok || newTab.Bounds.X+newTab.Bounds.W > width {
		t.Fatalf("New Tab button clipped: %+v found=%v", newTab.Bounds, ok)
	}

	// The overflow menu reaches every tab, including the last one scrolled off.
	if err := tr.Click("All Tabs"); err != nil {
		t.Fatalf("click All Tabs: %v", err)
	}
	tr.Frame()
	var menuNames []string
	lastItem := ui.AccessInfo{}
	foundLast := false
	for _, a := range tr.AccessAll() {
		if a.Role == ui.RoleMenuItem || a.Role == ui.RoleMenuItemCheckBox || a.Role == ui.RoleMenuItemRadio {
			menuNames = append(menuNames, a.Name)
			if a.Name == "file24.md" {
				lastItem, foundLast = a, true
			}
		}
	}
	if len(menuNames) == 0 {
		var labels []string
		for _, a := range tr.AccessAll() {
			labels = append(labels, fmt.Sprintf("%v:%q", a.Role, a.Name))
		}
		t.Fatalf("All Tabs menu items missing; access=%v", labels)
	}
	for _, p := range paths {
		title := filepath.Base(p)
		found := false
		for _, name := range menuNames {
			if name == title {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("overflow menu lacks %s: %v", title, menuNames)
		}
	}
	if !foundLast {
		t.Fatalf("overflow menu lacks file24.md: %v", menuNames)
	}
	tr.ClickAt(ui.Point{X: lastItem.Bounds.X + lastItem.Bounds.W/2, Y: lastItem.Bounds.Y + lastItem.Bounds.H/2})
	tr.Frame()
	tr.Frame()
	if wb.activeTab().path != paths[24] {
		t.Fatalf("menu choice active = %q, want file24.md", wb.activeTab().title())
	}
	activeTab, ok := tr.AccessByRole(ui.RoleTab, "file24.md")
	if !ok {
		t.Fatalf("active tab missing from accessibility tree: %q", tr.Texts())
	}
	if activeTab.Bounds.X < 0 || activeTab.Bounds.X+activeTab.Bounds.W > width || activeTab.Bounds.W <= 0 {
		t.Fatalf("active tab not scrolled into view: %+v (width %d)", activeTab.Bounds, width)
	}
	// Switching to the last tab programmatically also scrolls it into view.
	wb.selectTab(wb.tabs[0].id)
	tr.Frame()
	tr.Frame()
	wb.selectTab(wb.tabs[len(wb.tabs)-1].id)
	tr.Frame()
	tr.Frame()
	activeTab, ok = tr.AccessByRole(ui.RoleTab, "file24.md")
	if !ok || activeTab.Bounds.X < 0 || activeTab.Bounds.X+activeTab.Bounds.W > width {
		t.Fatalf("active tab not visible after switch: %+v found=%v", activeTab.Bounds, ok)
	}
}
