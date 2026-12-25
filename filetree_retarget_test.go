package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/gelinpolin/paper/internal/recovery"
	"github.com/gelinpolin/paper/internal/shell"
)

func stopWorkbenchTabsForTest(t *testing.T, wb *appWorkbench) {
	t.Helper()
	t.Cleanup(func() {
		for _, tab := range wb.tabs {
			wb.stopTab(tab)
		}
	})
}

// A folder move/rename must not clear a Conflict flag or reset the saved
// stamp baseline: Save must still ask before overwriting the external change.
func TestRetargetPreservesConflictAndPromptsOverwrite(t *testing.T) {
	ws := t.TempDir()
	oldDir := filepath.Join(ws, "docs")
	x := filepath.Join(oldDir, "x.md")
	writeTestDoc(t, x, "# X\n")
	store, err := recovery.New(filepath.Join(t.TempDir(), "recovery"))
	if err != nil {
		t.Fatal(err)
	}
	prefs := testWorkbenchPrefs(t, ws)
	wb := newWorkbench(prefs, store)
	stopWorkbenchTabsForTest(t, wb)
	if err := wb.OpenFile(x); err != nil {
		t.Fatal(err)
	}
	tab := wbTabByPath(t, wb, x)
	editWorkbenchTab(t, tab, "draft ")
	const drafted = "draft # X\n"
	if got := tab.app.Document().Buffer().String(); got != drafted {
		t.Fatalf("draft buffer = %q, want %q", got, drafted)
	}

	// External edit on disk: the edited tab enters Conflict with the original
	// saved baseline still in host.stamp.
	external := "# X external\n\nchanged outside\n"
	writeTestDoc(t, x, external)
	wb.checkTabDisk(tab)
	if !tab.host.state.Conflict || tab.host.state.Deleted {
		t.Fatalf("before move conflict=%v deleted=%v, want conflict only", tab.host.state.Conflict, tab.host.state.Deleted)
	}
	baseline := tab.host.stamp
	if baseline.same(stampOf(x)) {
		t.Fatal("test setup: baseline unexpectedly matches the external stamp")
	}

	// Move the folder into archive/ (same callback path as a tree move).
	archive := filepath.Join(ws, "archive")
	if err := os.Mkdir(archive, 0o755); err != nil {
		t.Fatal(err)
	}
	newDir := filepath.Join(archive, "docs")
	if err := os.Rename(oldDir, newDir); err != nil {
		t.Fatal(err)
	}
	wb.renameTabPaths(oldDir, newDir)
	newX := filepath.Join(newDir, "x.md")
	if tab.path != newX {
		t.Fatalf("tab path after move = %q, want %q", tab.path, newX)
	}
	if !tab.host.state.Conflict || tab.host.state.Deleted {
		t.Fatalf("after move conflict=%v deleted=%v, want conflict preserved", tab.host.state.Conflict, tab.host.state.Deleted)
	}
	if tab.host.stamp != baseline {
		t.Fatalf("after move stamp = %+v, want preserved baseline %+v (not current disk stamp %+v)", tab.host.stamp, baseline, stampOf(newX))
	}
	if !tab.host.State().Conflict {
		t.Fatal("host State() lost Conflict after move")
	}
	if tab.keeper == nil {
		t.Fatal("keeper was not restarted on moved path")
	}
	if got := tab.app.Document().Buffer().String(); got != drafted {
		t.Fatalf("move changed draft buffer to %q", got)
	}
	// A disk check after the move keeps the conflict marked and does not
	// reload or drop the draft.
	wb.checkTabDisk(tab)
	if !tab.host.state.Conflict || tab.host.state.Deleted {
		t.Fatalf("post-move check conflict=%v deleted=%v, want conflict preserved", tab.host.state.Conflict, tab.host.state.Deleted)
	}
	if got := tab.app.Document().Buffer().String(); got != drafted {
		t.Fatalf("post-move check changed buffer to %q", got)
	}

	// Saving asks first; Cancel leaves disk and state untouched.
	prompts := 0
	var promptTarget string
	wb.promptOverwrite = func(_ *docTab, target string) bool {
		prompts++
		promptTarget = target
		return false
	}
	if err := wb.saveTab(tab, false); !errors.Is(err, shell.ErrSaveCanceled) {
		t.Fatalf("save with conflict canceled = %v, want ErrSaveCanceled", err)
	}
	if prompts != 1 || promptTarget != newX {
		t.Fatalf("overwrite prompt calls=%d target=%q, want 1 at %q", prompts, promptTarget, newX)
	}
	if data, err := os.ReadFile(newX); err != nil || string(data) != external {
		t.Fatalf("canceled save changed disk: %q %v", data, err)
	}
	if tab.host.state.Conflict != true {
		t.Fatal("canceled save cleared Conflict")
	}

	// Overwrite writes the draft only after the prompt is confirmed.
	wb.promptOverwrite = func(_ *docTab, target string) bool {
		prompts++
		promptTarget = target
		return true
	}
	if err := wb.saveTab(tab, false); err != nil {
		t.Fatalf("confirmed overwrite save: %v", err)
	}
	if prompts != 2 || promptTarget != newX {
		t.Fatalf("overwrite prompt calls=%d target=%q, want 2 at %q", prompts, promptTarget, newX)
	}
	if data, err := os.ReadFile(newX); err != nil || string(data) != drafted {
		t.Fatalf("confirmed save disk = %q %v, want %q", data, err, drafted)
	}
	if tab.host.state.Conflict || tab.host.state.Deleted {
		t.Fatalf("saved tab conflict=%v deleted=%v, want both cleared", tab.host.state.Conflict, tab.host.state.Deleted)
	}
	if tab.host.stamp.same(baseline) || tab.host.stamp != stampOf(newX) {
		t.Fatalf("saved stamp = %+v, want fresh stamp %+v", tab.host.stamp, stampOf(newX))
	}
}

// A file deleted on disk before its folder is moved/renamed must keep its
// Deleted flag and baseline stamp; Save still asks and a cancelled save leaves
// the new path absent.
func TestRetargetPreservesDeletedStateAndPromptsSave(t *testing.T) {
	ws := t.TempDir()
	oldDir := filepath.Join(ws, "old")
	y := filepath.Join(oldDir, "y.md")
	writeTestDoc(t, y, "# Y\n")
	writeTestDoc(t, filepath.Join(oldDir, "sibling.md"), "sibling\n")
	prefs := testWorkbenchPrefs(t, ws)
	wb := newWorkbench(prefs, nil)
	stopWorkbenchTabsForTest(t, wb)
	if err := wb.OpenFile(y); err != nil {
		t.Fatal(err)
	}
	tab := wbTabByPath(t, wb, y)
	editWorkbenchTab(t, tab, "draft ")
	const drafted = "draft # Y\n"
	baseline := tab.host.stamp
	if !baseline.exists {
		t.Fatal("test setup: baseline has no existence stamp")
	}

	// External delete: the edited tab becomes Deleted (not Conflict) and keeps
	// its old existence baseline.
	if err := os.Remove(y); err != nil {
		t.Fatal(err)
	}
	wb.checkTabDisk(tab)
	if !tab.host.state.Deleted || tab.host.state.Conflict {
		t.Fatalf("before rename deleted=%v conflict=%v, want deleted only", tab.host.state.Deleted, tab.host.state.Conflict)
	}
	if tab.host.stamp != baseline {
		t.Fatalf("external delete changed baseline stamp = %+v, want %+v", tab.host.stamp, baseline)
	}

	// Rename the folder (retargetTab path used by both rename and move).
	newDir := filepath.Join(ws, "renamed")
	if err := os.Rename(oldDir, newDir); err != nil {
		t.Fatal(err)
	}
	wb.renameTabPaths(oldDir, newDir)
	newY := filepath.Join(newDir, "y.md")
	if tab.path != newY {
		t.Fatalf("tab path after rename = %q, want %q", tab.path, newY)
	}
	if !tab.host.state.Deleted || tab.host.state.Conflict {
		t.Fatalf("after rename deleted=%v conflict=%v, want deleted preserved", tab.host.state.Deleted, tab.host.state.Conflict)
	}
	if tab.host.stamp != baseline {
		t.Fatalf("after rename stamp = %+v, want preserved existence baseline %+v", tab.host.stamp, baseline)
	}
	if !tab.host.State().Deleted {
		t.Fatal("host State() lost Deleted after rename")
	}
	// Re-checking the missing file keeps Deleted set and does not clear the
	// baseline or draft.
	wb.checkTabDisk(tab)
	if !tab.host.state.Deleted || tab.host.state.Conflict {
		t.Fatalf("post-rename check deleted=%v conflict=%v, want deleted preserved", tab.host.state.Deleted, tab.host.state.Conflict)
	}
	if tab.host.stamp != baseline {
		t.Fatalf("post-rename check changed baseline stamp to %+v", tab.host.stamp)
	}

	// Saving asks before recreating the deleted file; Cancel leaves it absent.
	prompts := 0
	var promptTarget string
	wb.promptOverwrite = func(_ *docTab, target string) bool {
		prompts++
		promptTarget = target
		return false
	}
	if err := wb.saveTab(tab, false); !errors.Is(err, shell.ErrSaveCanceled) {
		t.Fatalf("save deleted canceled = %v, want ErrSaveCanceled", err)
	}
	if prompts != 1 || promptTarget != newY {
		t.Fatalf("prompt calls=%d target=%q, want 1 at %q", prompts, promptTarget, newY)
	}
	if _, err := os.Stat(newY); !os.IsNotExist(err) {
		t.Fatalf("canceled save created %s: %v", newY, err)
	}
	if !tab.host.state.Deleted {
		t.Fatal("canceled save cleared Deleted")
	}
	if got := tab.app.Document().Buffer().String(); got != drafted {
		t.Fatalf("canceled save changed buffer to %q", got)
	}

	// Confirmed save writes the draft at the new path and clears Deleted.
	wb.promptOverwrite = func(_ *docTab, target string) bool {
		prompts++
		promptTarget = target
		return true
	}
	if err := wb.saveTab(tab, false); err != nil {
		t.Fatalf("confirmed save of deleted file: %v", err)
	}
	if prompts != 2 || promptTarget != newY {
		t.Fatalf("prompt calls=%d target=%q, want 2 at %q", prompts, promptTarget, newY)
	}
	if data, err := os.ReadFile(newY); err != nil || string(data) != drafted {
		t.Fatalf("confirmed save disk = %q %v, want %q", data, err, drafted)
	}
	if tab.host.state.Deleted || tab.host.state.Conflict {
		t.Fatalf("saved tab deleted=%v conflict=%v, want both cleared", tab.host.state.Deleted, tab.host.state.Conflict)
	}
}

// If migrating a recovery sidecar to the new path fails, the old sidecar is
// the only copy of the draft and must be retained (not removed).
func TestRetargetRecoverySaveFailureKeepsOldSidecar(t *testing.T) {
	ws := t.TempDir()
	oldDir := filepath.Join(ws, "old")
	x := filepath.Join(oldDir, "x.md")
	writeTestDoc(t, x, "# X\n")
	recoveryDir := filepath.Join(t.TempDir(), "recovery")
	store, err := recovery.New(recoveryDir)
	if err != nil {
		t.Fatal(err)
	}
	prefs := testWorkbenchPrefs(t, ws)
	wb := newWorkbench(prefs, store)
	stopWorkbenchTabsForTest(t, wb)
	if err := wb.OpenFile(x); err != nil {
		t.Fatal(err)
	}
	tab := wbTabByPath(t, wb, x)
	editWorkbenchTab(t, tab, "draft ")
	// Stop the keeper so the seeded sidecar is deterministic and is not
	// overwritten while the test arranges the failure.
	wb.stopTab(tab)
	oldSt := recovery.StampOf(x)
	const sidecar = "draft sidecar\n"
	if err := store.Save(recovery.Key(x), []byte(sidecar), recovery.Entry{Path: x, Size: oldSt.Size, Mod: oldSt.Mod}); err != nil {
		t.Fatal(err)
	}

	newDir := filepath.Join(ws, "new")
	newX := filepath.Join(newDir, "x.md")
	if err := os.Rename(oldDir, newDir); err != nil {
		t.Fatal(err)
	}
	// Make the new key's sidecar path a directory so Store.Save's final rename
	// fails (a portable Save failure without chmod/privilege assumptions).
	blocker := filepath.Join(recoveryDir, recovery.Key(newX)+".json")
	if err := os.Mkdir(blocker, 0o755); err != nil {
		t.Fatal(err)
	}
	wb.renameTabPaths(oldDir, newDir)

	if tab.path != newX {
		t.Fatalf("tab path = %q, want %q", tab.path, newX)
	}
	text, entry, ok := store.Load(recovery.Key(x))
	if !ok || string(text) != sidecar {
		t.Fatalf("old recovery sidecar after failed migration = %q ok=%v, want retained %q", text, ok, sidecar)
	}
	if filepath.Clean(entry.Path) != filepath.Clean(x) {
		t.Fatalf("old sidecar entry path = %q, want %q", entry.Path, x)
	}
	if _, _, ok := store.Load(recovery.Key(newX)); ok {
		t.Fatal("blocked new-key sidecar unexpectedly loaded")
	}
	if tab.keeper == nil {
		t.Fatal("keeper was not restarted after retarget")
	}
}
