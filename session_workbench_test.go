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
func TestWorkbenchSaveAsRejectsNonMarkdownAndDuplicateOpenPath(t *testing.T) {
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
	tabB := wbTabByPath(t, wb, b)
	editWorkbenchTab(t, tabB, "edited ")
	// A non-Markdown Save As destination is rejected; nothing is written and
	// the tab/session stay on the original Markdown path.
	wb.chooseSavePath = func(string) (string, error) { return filepath.Join(dir, "notes.txt"), nil }
	if err := wb.saveTab(tabB, true); err == nil || !strings.Contains(err.Error(), ".md") {
		t.Fatalf("Save As notes.txt err = %v, want Markdown extension error", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "notes.txt")); !os.IsNotExist(err) {
		t.Fatalf("rejected Save As wrote notes.txt: %v", err)
	}
	if tabB.path != b || !tabB.host.State().Edited {
		t.Fatalf("rejected Save As changed tab: path=%q edited=%v", tabB.path, tabB.host.State().Edited)
	}
	assertSession(t, prefs, []string{a, b}, 1)
	// The menu path shows the clear rejection in the status bar too.
	wb.saveAsActive()
	if status := wb.ActiveApp().Status(); !strings.Contains(status, "save path must use .md or .markdown") {
		t.Fatalf("non-Markdown Save As status = %q", status)
	}
	if tabB.path != b || len(wb.tabs) != 2 {
		t.Fatalf("menu Save As rejection changed state: %q tabs=%d", tabB.path, len(wb.tabs))
	}
	assertSession(t, prefs, []string{a, b}, 1)

	// An extensionless Save As destination still gets .md, matching the default
	// save path and GTK behavior.
	extless := filepath.Join(dir, "newnote")
	wb.chooseSavePath = func(string) (string, error) { return extless, nil }
	if err := wb.saveTab(tabB, true); err != nil {
		t.Fatalf("Save As extensionless: %v", err)
	}
	newMD := extless + ".md"
	if tabB.path != newMD {
		t.Fatalf("extensionless Save As path = %q, want %q", tabB.path, newMD)
	}
	if data, err := os.ReadFile(newMD); err != nil || string(data) != "edited # B\n" {
		t.Fatalf("extensionless Save As data = %q err=%v", data, err)
	}
	assertSession(t, prefs, []string{a, newMD}, 1)

	// Saving onto a path already open in another tab is rejected with a clear
	// status; both tabs, files and session stay unchanged and no duplicate path
	// can enter the session.
	prefs2 := testWorkbenchPrefs(t, dir)
	wb2 := newWorkbench(prefs2, nil)
	if err := wb2.OpenFile(a); err != nil {
		t.Fatal(err)
	}
	if err := wb2.OpenFile(b); err != nil {
		t.Fatal(err)
	}
	wb2.selectTab(wb2.tabs[0].id)
	editWorkbenchTab(t, wb2.tabs[0], "edited a ")
	wb2.chooseSavePath = func(string) (string, error) { return b, nil }
	wb2.saveAsActive()
	status := wb2.ActiveApp().Status()
	if !strings.Contains(status, "already open") {
		t.Fatalf("collision status = %q, want clear already-open message", status)
	}
	if wb2.tabs[0].path != a || wb2.tabs[1].path != b || len(wb2.tabs) != 2 {
		t.Fatalf("collision changed tabs: %v", wbTabTitles(wb2))
	}
	if data, err := os.ReadFile(a); err != nil || string(data) != "# A\n" {
		t.Fatalf("collision wrote a.md: %q %v", data, err)
	}
	if data, err := os.ReadFile(b); err != nil || string(data) != "# B\n" {
		t.Fatalf("collision wrote b.md: %q %v", data, err)
	}
	assertSession(t, prefs2, []string{a, b}, 0)
	if err := wb2.saveTab(wb2.tabs[0], true); err == nil || !strings.Contains(err.Error(), "already open") {
		t.Fatalf("direct Save As collision err = %v", err)
	}
}

func TestWorkbenchFolderRenameRemapsTabsRecoveryReopenAndSession(t *testing.T) {
	ws := t.TempDir()
	oldDir := filepath.Join(ws, "old")
	x := filepath.Join(oldDir, "x.md")
	y := filepath.Join(oldDir, "sub", "y.md")
	z := filepath.Join(oldDir, "z.md")
	writeTestDoc(t, x, "# X\n")
	writeTestDoc(t, y, "# Y\n")
	writeTestDoc(t, z, "# Z\n")
	store, err := recovery.New(filepath.Join(t.TempDir(), "recovery"))
	if err != nil {
		t.Fatal(err)
	}
	prefs := testWorkbenchPrefs(t, ws)
	wb := newWorkbench(prefs, store)
	for _, p := range []string{x, y, z} {
		if err := wb.OpenFile(p); err != nil {
			t.Fatal(err)
		}
	}
	defer func() {
		for _, tab := range wb.tabs {
			wb.stopTab(tab)
		}
	}()
	tabX := wbTabByPath(t, wb, x)
	editWorkbenchTab(t, tabX, "draft ")
	// Stop x's keeper so the seeded sidecar is deterministic during the rename.
	wb.stopTab(tabX)
	oldSt := recovery.StampOf(x)
	if err := store.Save(recovery.Key(x), []byte("draft sidecar\n"), recovery.Entry{Path: x, Size: oldSt.Size, Mod: oldSt.Mod}); err != nil {
		t.Fatal(err)
	}
	// Close z so the reopen stack holds a path under the renamed folder.
	tabZ := wbTabByPath(t, wb, z)
	if !wb.closeTab(tabZ.id) {
		t.Fatal("close z.md failed")
	}
	if tabZ.path != "" && tabZ.path != filepath.Clean(z) {
		t.Fatalf("closed tab path = %q", tabZ.path)
	}

	newDir := filepath.Join(ws, "new")
	if err := os.Rename(oldDir, newDir); err != nil {
		t.Fatal(err)
	}
	wb.renameTabPaths(oldDir, newDir)
	newX := filepath.Join(newDir, "x.md")
	newY := filepath.Join(newDir, "sub", "y.md")
	newZ := filepath.Join(newDir, "z.md")
	tabY := wbTabByPath(t, wb, newY)
	if tabX.path != newX || tabY.path != newY {
		t.Fatalf("remapped paths = %q, %q; want %q, %q", tabX.path, tabY.path, newX, newY)
	}
	if !tabX.host.State().Edited || tabX.app.Document().Buffer().String() != "draft # X\n" {
		t.Fatalf("folder rename lost x draft: edited=%v buffer=%q", tabX.host.State().Edited, tabX.app.Document().Buffer().String())
	}
	if data, err := os.ReadFile(newX); err != nil || string(data) != "# X\n" {
		t.Fatalf("folder rename rewrote disk x.md: %q %v", data, err)
	}
	assertSession(t, prefs, []string{newX, newY}, 1)

	// Recovery sidecar moved from the old key to the new key and path/stamp.
	if _, _, ok := store.Load(recovery.Key(x)); ok {
		t.Fatal("old recovery sidecar remained after folder rename")
	}
	text, entry, ok := store.Load(recovery.Key(newX))
	if !ok || string(text) != "draft sidecar\n" {
		t.Fatalf("new recovery sidecar = %q ok=%v", text, ok)
	}
	if filepath.Clean(entry.Path) != newX || !recovery.Matches(entry, newX) {
		t.Fatalf("new recovery entry = %+v, want path/stamp for %s", entry, newX)
	}
	if tabX.keeper == nil {
		t.Fatal("keeper was not restarted on the renamed path")
	}

	// Reopen stack entries under the old folder remap too.
	if len(wb.reopenClosed) != 1 || wb.reopenClosed[0] != newZ {
		t.Fatalf("reopen stack = %v, want [%s]", wb.reopenClosed, newZ)
	}
	wb.ReopenClosedTab()
	if wb.activeTab().path != newZ {
		t.Fatalf("reopened path = %q, want %q", wb.activeTab().path, newZ)
	}
	assertSession(t, prefs, []string{newX, newY, newZ}, 2)
}

func TestWorkbenchExplicitLastTabCloseWiring(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	writeTestDoc(t, a, "# A\n")
	prefs := testWorkbenchPrefs(t, dir)
	wb := newWorkbench(prefs, nil)
	if err := wb.OpenFile(a); err != nil {
		t.Fatal(err)
	}
	accepted := false
	wb.requestCloseWindow = func() { accepted = wb.closeAll() }
	if wb.closeTab(wb.tabs[0].id) {
		t.Fatal("closing the last tab returned true")
	}
	if !accepted {
		t.Fatal("explicit last-tab close did not confirm the window close")
	}
	if wb.explicitLastClose {
		t.Fatal("explicitLastClose not reset after accepted close")
	}
	assertSession(t, prefs, nil, 0)

	// Canceling the close keeps the tab, its edit and the saved session.
	wb2 := newWorkbench(prefs, nil)
	if err := wb2.OpenFile(a); err != nil {
		t.Fatal(err)
	}
	editWorkbenchTab(t, wb2.tabs[0], "dirty ")
	wb2.promptClose = func(*docTab) closeDecision { return closeCancel }
	accepted = false
	wb2.requestCloseWindow = func() { accepted = wb2.closeAll() }
	wb2.closeTab(wb2.tabs[0].id)
	if accepted {
		t.Fatal("closeAll accepted after Cancel")
	}
	if wb2.explicitLastClose {
		t.Fatal("explicitLastClose not reset after canceled close")
	}
	if len(wb2.tabs) != 1 || !wb2.tabs[0].host.State().Edited {
		t.Fatal("canceled last-tab close lost the open tab or its edit")
	}
	assertSession(t, prefs, []string{a}, 0)
}

func TestWorkbenchReopenClosedTabLIFOAndDedupe(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	c := filepath.Join(dir, "c.md")
	writeTestDoc(t, a, "# A\n")
	writeTestDoc(t, b, "# B\n")
	writeTestDoc(t, c, "# C\n")
	prefs := testWorkbenchPrefs(t, dir)
	wb := newWorkbench(prefs, nil)
	for _, p := range []string{a, b, c} {
		if err := wb.OpenFile(p); err != nil {
			t.Fatal(err)
		}
	}
	// Close a then b: b is the most recent and must reopen first.
	tabA := wbTabByPath(t, wb, a)
	tabB := wbTabByPath(t, wb, b)
	if !wb.closeTab(tabA.id) || !wb.closeTab(tabB.id) {
		t.Fatal("closing a/b failed")
	}
	if len(wb.reopenClosed) != 2 || wb.reopenClosed[0] != a || wb.reopenClosed[1] != b {
		t.Fatalf("reopen stack = %v, want [%s %s]", wb.reopenClosed, a, b)
	}
	wb.ReopenClosedTab()
	if got, want := strings.Join(wbTabTitles(wb), ","), "c.md,b.md"; got != want || wb.activeTab().path != b {
		t.Fatalf("first LIFO reopen tabs=%q active=%q", got, wb.activeTab().title())
	}
	wb.ReopenClosedTab()
	if got, want := strings.Join(wbTabTitles(wb), ","), "c.md,b.md,a.md"; got != want || wb.activeTab().path != a {
		t.Fatalf("second LIFO reopen tabs=%q active=%q", got, wb.activeTab().title())
	}
	if len(wb.reopenClosed) != 0 {
		t.Fatalf("stack not drained: %v", wb.reopenClosed)
	}
	assertSession(t, prefs, []string{c, b, a}, 2)

	// Re-closing/re-remembering the same path keeps one entry, most recent.
	tabB = wbTabByPath(t, wb, b)
	if !wb.closeTab(tabB.id) {
		t.Fatal("closing b again failed")
	}
	wb.rememberClosedTab(tabB)
	wb.rememberClosedTab(tabB)
	if len(wb.reopenClosed) != 1 || wb.reopenClosed[0] != b {
		t.Fatalf("deduped reopen stack = %v, want [%s]", wb.reopenClosed, b)
	}
	wb.ReopenClosedTab()
	if wb.activeTab().path != b {
		t.Fatalf("reopened after dedupe = %q, want b.md", wb.activeTab().title())
	}
}
