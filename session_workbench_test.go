package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/recovery"
	"github.com/gelinpolin/paper/internal/settings"
)

func sessionPrefs(t *testing.T, workspace string, tabs []string, active int) *preferencesStore {
	t.Helper()
	prefs := testWorkbenchPrefs(t, workspace)
	if err := prefs.ApplySession(tabs, active); err != nil {
		t.Fatal(err)
	}
	return prefs
}

func wbTabTitles(wb *appWorkbench) []string {
	out := make([]string, 0, len(wb.tabs))
	for _, tab := range wb.tabs {
		out = append(out, tab.title())
	}
	return out
}

func wbTabByPath(t *testing.T, wb *appWorkbench, path string) *docTab {
	t.Helper()
	abs, err := filepath.Abs(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, tab := range wb.tabs {
		if tab.path == filepath.Clean(abs) {
			return tab
		}
	}
	t.Fatalf("tab %s not found in %v", path, wbTabTitles(wb))
	return nil
}

func assertSession(t *testing.T, prefs *preferencesStore, wantTabs []string, wantActive int) {
	t.Helper()
	v := prefs.Snapshot()
	if len(v.SessionTabs) != len(wantTabs) {
		t.Fatalf("session tabs = %v, want %v", v.SessionTabs, wantTabs)
	}
	for i := range wantTabs {
		if v.SessionTabs[i] != wantTabs[i] {
			t.Fatalf("session tabs = %v, want %v", v.SessionTabs, wantTabs)
		}
	}
	if v.SessionActive != wantActive {
		t.Fatalf("session active = %d, want %d (tabs %v)", v.SessionActive, wantActive, v.SessionTabs)
	}
	saved, err := settings.Load(prefs.path)
	if err != nil {
		t.Fatalf("reload settings: %v", err)
	}
	if len(saved.SessionTabs) != len(wantTabs) || saved.SessionActive != wantActive {
		t.Fatalf("persisted session = %v active %d, want %v active %d", saved.SessionTabs, saved.SessionActive, wantTabs, wantActive)
	}
}

func TestWorkbenchSessionRestoreOrderActiveAndMissing(t *testing.T) {
	dir := t.TempDir()
	ws := filepath.Join(dir, "ws")
	a := filepath.Join(ws, "a.md")
	b := filepath.Join(ws, "b.md")
	c := filepath.Join(ws, "c.markdown")
	missing := filepath.Join(ws, "missing.md")
	dirMD := filepath.Join(ws, "folder.md")
	txt := filepath.Join(ws, "note.txt")
	bad := filepath.Join(ws, "bad.md")
	writeTestDoc(t, a, "# A\n")
	writeTestDoc(t, b, "# B\n")
	writeTestDoc(t, c, "# C 中文\n")
	writeTestDoc(t, txt, "txt")
	if err := os.MkdirAll(dirMD, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bad, []byte("bad\xff"), 0o644); err != nil {
		t.Fatal(err)
	}
	prefs := sessionPrefs(t, ws, []string{b, missing, a, dirMD, txt, bad, c}, 2)
	wb := newWorkbench(prefs, nil)
	wb.startup(nil)
	if got, want := strings.Join(wbTabTitles(wb), ","), "b.md,a.md,c.markdown"; got != want {
		t.Fatalf("restored tabs = %q, want %q", got, want)
	}
	if wb.activeTab().path != a {
		t.Fatalf("active = %q, want a.md", wb.activeTab().title())
	}
	if got := wb.ActiveApp().Status(); !strings.Contains(got, "Skipped 4") {
		t.Fatalf("startup status = %q, want skipped count", got)
	}
	assertSession(t, prefs, []string{b, a, c}, 1)

	// Missing active entry falls back to the first restored tab.
	prefs2 := sessionPrefs(t, ws, []string{missing, b, a}, 0)
	wb2 := newWorkbench(prefs2, nil)
	wb2.startup(nil)
	if got, want := strings.Join(wbTabTitles(wb2), ","), "b.md,a.md"; got != want {
		t.Fatalf("restored tabs = %q, want %q", got, want)
	}
	if wb2.activeTab().path != b {
		t.Fatalf("fallback active = %q, want b.md", wb2.activeTab().title())
	}
	assertSession(t, prefs2, []string{b, a}, 0)
}

func TestWorkbenchSessionClearsWhenAllEntriesUnavailable(t *testing.T) {
	dir := t.TempDir()
	prefs := sessionPrefs(t, dir, []string{filepath.Join(dir, "gone.md"), filepath.Join(dir, "gone2.md")}, 1)
	wb := newWorkbench(prefs, nil)
	wb.startup(nil)
	if len(wb.tabs) != 1 || wb.activeTab().path != "" || wb.activeTab().title() != "Untitled" {
		t.Fatalf("startup tabs = %v, want one Untitled", wbTabTitles(wb))
	}
	if got := wb.ActiveApp().Status(); !strings.Contains(got, "Skipped 2") {
		t.Fatalf("startup status = %q", got)
	}
	assertSession(t, prefs, nil, 0)
}

func TestWorkbenchSessionCLIPrecedence(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	c := filepath.Join(dir, "c.md")
	writeTestDoc(t, a, "# A\n")
	writeTestDoc(t, b, "# B\n")
	writeTestDoc(t, c, "# C\n")
	prefs := sessionPrefs(t, dir, []string{a, b}, 1)
	wb := newWorkbench(prefs, nil)
	wb.startup([]string{c})
	if got, want := strings.Join(wbTabTitles(wb), ","), "c.md"; got != want {
		t.Fatalf("CLI startup tabs = %q, want %q", got, want)
	}
	if wb.activeTab().path != c {
		t.Fatalf("active = %q, want c.md", wb.activeTab().title())
	}
	assertSession(t, prefs, []string{c}, 0)
}

func TestWorkbenchSessionAndRecoveryMerge(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	d := filepath.Join(dir, "d.md")
	writeTestDoc(t, a, "# A\n")
	writeTestDoc(t, b, "# B\n")
	writeTestDoc(t, d, "# D\n")
	store, err := recovery.New(filepath.Join(t.TempDir(), "recovery"))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		path, draft string
	}{
		{a, "# A draft\n"},
		{d, "# D draft\n"},
	} {
		st := recovery.StampOf(tc.path)
		if err := store.Save(recovery.Key(tc.path), []byte(tc.draft), recovery.Entry{Path: tc.path, Size: st.Size, Mod: st.Mod}); err != nil {
			t.Fatal(err)
		}
	}
	prefs := sessionPrefs(t, dir, []string{a, b}, 1)
	wb := newWorkbench(prefs, store)
	wb.startup(nil)
	if got, want := strings.Join(wbTabTitles(wb), ","), "a.md,b.md,d.md"; got != want {
		t.Fatalf("tabs = %q, want %q", got, want)
	}
	tabA := wbTabByPath(t, wb, a)
	if got := tabA.app.Document().Buffer().String(); got != "# A draft\n" {
		t.Fatalf("recovery draft not merged into session tab: %q", got)
	}
	if !tabA.host.State().Edited {
		t.Fatal("merged draft is not marked edited")
	}
	tabD := wbTabByPath(t, wb, d)
	if got := tabD.app.Document().Buffer().String(); got != "# D draft\n" || !tabD.host.State().Edited {
		t.Fatalf("extra recovery draft tab = %q edited=%v", got, tabD.host.State().Edited)
	}
	if wb.activeTab().path != b {
		t.Fatalf("active = %q, want b.md from session", wb.activeTab().title())
	}
	assertSession(t, prefs, []string{a, b, d}, 1)
	// The strip includes the appended recovery tab, not just the session tabs.
	tr := ui.NewTester(wb.Mount, 900, 700)
	defer tr.Close()
	tr.Frame()
	tr.Frame()
	if _, ok := tr.AccessByRole(ui.RoleTab, "d.md"); !ok {
		t.Fatalf("recovery tab missing from strip: %q", tr.Texts())
	}
	if _, ok := tr.AccessByRole(ui.RoleTab, "a.md"); !ok {
		t.Fatalf("session tab missing from strip: %q", tr.Texts())
	}
}

func TestWorkbenchSessionUpdatesAcrossLifecycle(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	c := filepath.Join(dir, "c.md")
	writeTestDoc(t, a, "# A\n")
	writeTestDoc(t, b, "# B\n")
	writeTestDoc(t, c, "# C\n")
	prefs := testWorkbenchPrefs(t, dir)
	wb := newWorkbench(prefs, nil)
	if err := wb.OpenFile(a); err != nil {
		t.Fatal(err)
	}
	assertSession(t, prefs, []string{a}, 0)
	if err := wb.OpenFile(b); err != nil {
		t.Fatal(err)
	}
	assertSession(t, prefs, []string{a, b}, 1)

	// Activate changes the saved active tab.
	wb.selectTab(wb.tabs[0].id)
	assertSession(t, prefs, []string{a, b}, 0)

	// Reorder changes order only; active stays the same tab.
	if !wb.moveTab(1, 0) {
		t.Fatal("moveTab did not move")
	}
	if got, want := strings.Join(wbTabTitles(wb), ","), "b.md,a.md"; got != want {
		t.Fatalf("after reorder tabs = %q, want %q", got, want)
	}
	if wb.activeTab().path != a {
		t.Fatalf("reorder changed active to %q", wb.activeTab().title())
	}
	assertSession(t, prefs, []string{b, a}, 1)

	// Closing an inactive tab removes it from the session.
	if !wb.closeTab(wb.tabs[0].id) {
		t.Fatal("closing b.md failed")
	}
	assertSession(t, prefs, []string{a}, 0)

	// Save As retargets the tab and the session.
	if err := wb.OpenFile(c); err != nil {
		t.Fatal(err)
	}
	tabC := wbTabByPath(t, wb, c)
	editWorkbenchTab(t, tabC, "edited ")
	newPath := filepath.Join(dir, "renamed.md")
	wb.chooseSavePath = func(string) (string, error) { return newPath, nil }
	if err := wb.saveTab(tabC, true); err != nil {
		t.Fatal(err)
	}
	if tabC.path != newPath {
		t.Fatalf("Save As path = %q, want %q", tabC.path, newPath)
	}
	data, err := os.ReadFile(newPath)
	if err != nil || string(data) != "edited # C\n" {
		t.Fatalf("Save As data = %q err=%v", data, err)
	}
	assertSession(t, prefs, []string{a, newPath}, 1)

	// A renamed file retargets open tabs and the session.
	if err := os.Rename(newPath, filepath.Join(dir, "moved.md")); err != nil {
		t.Fatal(err)
	}
	wb.renameTabPaths(newPath, filepath.Join(dir, "moved.md"))
	moved := filepath.Join(dir, "moved.md")
	if tabC.path != moved {
		t.Fatalf("renamed tab path = %q, want %q", tabC.path, moved)
	}
	if got := tabC.app.Document().Buffer().String(); got != "edited # C\n" {
		t.Fatalf("rename lost buffer: %q", got)
	}
	assertSession(t, prefs, []string{a, moved}, 1)

	// An untitled active tab is skipped in the session, with the nearest
	// file-backed neighbor saved active.
	wb.NewDocument()
	assertSession(t, prefs, []string{a, moved}, 1)
	settingsText, err := os.ReadFile(prefs.path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(settingsText), "Untitled") {
		t.Fatalf("untitled tab leaked into settings: %s", settingsText)
	}
}

func TestWorkbenchSessionPreservedOnWindowCloseAndClearedOnExplicitLastClose(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	writeTestDoc(t, a, "# A\n")
	writeTestDoc(t, b, "# B\n")
	prefs := testWorkbenchPrefs(t, dir)
	wb := newWorkbench(prefs, nil)
	if err := wb.OpenFile(a); err != nil {
		t.Fatal(err)
	}
	if err := wb.OpenFile(b); err != nil {
		t.Fatal(err)
	}
	if !wb.closeAll() {
		t.Fatal("closeAll failed on clean tabs")
	}
	assertSession(t, prefs, []string{a, b}, 1)

	// Explicitly closing the last tab clears the saved session when the window
	// close is confirmed, and a canceled close resets the marker.
	wb2 := newWorkbench(prefs, nil)
	if err := wb2.OpenFile(a); err != nil {
		t.Fatal(err)
	}
	wb2.promptClose = func(*docTab) closeDecision { return closeCancel }
	editWorkbenchTab(t, wb2.tabs[0], "dirty ")
	wb2.explicitLastClose = true
	if wb2.closeAll() {
		t.Fatal("closeAll succeeded after Cancel")
	}
	if wb2.explicitLastClose {
		t.Fatal("explicitLastClose not reset after Cancel")
	}
	assertSession(t, prefs, []string{a}, 0)

	wb2.promptClose = func(*docTab) closeDecision { return closeDiscard }
	wb2.explicitLastClose = true
	if !wb2.closeAll() {
		t.Fatal("closeAll failed after Discard")
	}
	assertSession(t, prefs, nil, 0)
}

func TestWorkbenchReopenClosedTabBoundedAndUntitledLimit(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	c := filepath.Join(dir, "c.md")
	writeTestDoc(t, a, "# A\n")
	writeTestDoc(t, b, "# B\n")
	writeTestDoc(t, c, "# C\n")
	prefs := testWorkbenchPrefs(t, dir)
	wb := newWorkbench(prefs, nil)
	for _, p := range []string{a, c, b} {
		if err := wb.OpenFile(p); err != nil {
			t.Fatal(err)
		}
	}
	// Close b.md: it becomes eligible for reopen; the session loses it.
	tabB := wbTabByPath(t, wb, b)
	if !wb.closeTab(tabB.id) {
		t.Fatal("close b.md failed")
	}
	assertSession(t, prefs, []string{a, c}, 1)
	wb.ReopenClosedTab()
	if got, want := strings.Join(wbTabTitles(wb), ","), "a.md,c.md,b.md"; got != want {
		t.Fatalf("after reopen tabs = %q, want %q", got, want)
	}
	if wb.activeTab().path != b {
		t.Fatalf("reopened tab not active: %q", wb.activeTab().title())
	}
	if got := wb.ActiveApp().Document().Buffer().String(); got != "# B\n" {
		t.Fatalf("reopened buffer = %q", got)
	}
	assertSession(t, prefs, []string{a, c, b}, 2)

	// Untitled tabs are not recorded; closing one cannot be reopened.
	wb.NewDocument()
	untitled := wb.activeTab()
	if !wb.closeTab(untitled.id) {
		t.Fatal("close untitled failed")
	}
	if len(wb.reopenClosed) != 0 {
		t.Fatalf("closed stack after untitled = %v", wb.reopenClosed)
	}
	if got := wb.ActiveApp().Status(); !strings.Contains(got, "untitled") {
		t.Fatalf("untitled close status = %q", got)
	}
	wb.ReopenClosedTab()
	if got := wb.ActiveApp().Status(); got != "No closed tab to reopen" {
		t.Fatalf("empty reopen status = %q", got)
	}

	// A closed path that vanished is dropped with a status message.
	victim := wbTabByPath(t, wb, c)
	if !wb.closeTab(victim.id) {
		t.Fatal("close c.md failed")
	}
	if err := os.Remove(c); err != nil {
		t.Fatal(err)
	}
	wb.ReopenClosedTab()
	if got := wb.ActiveApp().Status(); !strings.HasPrefix(got, "Reopen failed:") {
		t.Fatalf("missing reopen status = %q", got)
	}
	if len(wb.reopenClosed) != 0 {
		t.Fatalf("failed reopen path left on stack: %v", wb.reopenClosed)
	}

	// The reopen stack is bounded; the oldest closed paths drop off.
	dir2 := t.TempDir()
	paths := make([]string, 25)
	for i := range paths {
		paths[i] = filepath.Join(dir2, fmt.Sprintf("file%02d.md", i))
		writeTestDoc(t, paths[i], fmt.Sprintf("# %d\n", i))
	}
	prefs2 := testWorkbenchPrefs(t, dir2)
	wb2 := newWorkbench(prefs2, nil)
	for _, p := range paths {
		if err := wb2.OpenFile(p); err != nil {
			t.Fatal(err)
		}
	}
	for i := 1; i < len(paths); i++ {
		tab := wbTabByPath(t, wb2, paths[i])
		if !wb2.closeTab(tab.id) {
			t.Fatalf("close %s failed", paths[i])
		}
	}
	if len(wb2.tabs) != 1 || wb2.tabs[0].path != paths[0] {
		t.Fatalf("remaining tabs = %v", wbTabTitles(wb2))
	}
	if len(wb2.reopenClosed) != maxReopenClosedTabs {
		t.Fatalf("reopen stack len = %d, want %d", len(wb2.reopenClosed), maxReopenClosedTabs)
	}
	for i := 0; i < maxReopenClosedTabs; i++ {
		wb2.ReopenClosedTab()
	}
	if len(wb2.tabs) != 1+maxReopenClosedTabs {
		t.Fatalf("reopened tabs count = %d, want %d", len(wb2.tabs), 1+maxReopenClosedTabs)
	}
	// paths[1..4] fell off the bounded stack; only paths[5..24] reopened.
	for _, old := range paths[1:5] {
		for _, tab := range wb2.tabs {
			if tab.path == old {
				t.Fatalf("oldest closed tab %s beyond the bound was reopened", old)
			}
		}
	}
	wb2.ReopenClosedTab()
	if got := wb2.ActiveApp().Status(); got != "No closed tab to reopen" {
		t.Fatalf("drained reopen status = %q", got)
	}
}
