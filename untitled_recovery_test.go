package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/recovery"
)

func newRecoveryTestStore(t *testing.T) (*recovery.Store, string) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "recovery")
	store, err := recovery.New(dir)
	if err != nil {
		t.Fatal(err)
	}
	return store, dir
}

func workbenchSnapshotBytes(t *testing.T, tab *docTab) string {
	t.Helper()
	var b bytes.Buffer
	if _, err := tab.host.snap.WriteTo(&b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// setWorkbenchTabBytes sets exact source bytes (including mixed line endings)
// and pushes the snapshot to the tab host, as editing the buffer does.
func setWorkbenchTabBytes(t *testing.T, tab *docTab, text string) {
	t.Helper()
	buf := tab.app.Document().Buffer()
	buf.EditWithLineEndings(editor.Edit{Start: 0, End: buf.Len(), Text: text})
	tab.app.FlushPending()
	if !tab.host.State().Edited {
		t.Fatal("edited untitled tab is not marked edited")
	}
	if got := workbenchSnapshotBytes(t, tab); got != text {
		t.Fatalf("buffer snapshot = %q, want %q", got, text)
	}
}

func waitForRecoveryCopyBytes(t *testing.T, store *recovery.Store, key, want string) recovery.Entry {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	var last []byte
	var lastEntry recovery.Entry
	for {
		text, entry, ok := store.Load(key)
		if ok {
			last, lastEntry = text, entry
			if string(text) == want {
				return entry
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for recovery copy %s with %q (last %q, entry %+v)", key, want, last, lastEntry)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func waitForRecoveryGone(t *testing.T, store *recovery.Store, key string) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for {
		if _, _, ok := store.Load(key); !ok {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for recovery copy %s to clear", key)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// stopWorkbenchTabs stops keepers/watchers without discarding sidecars, like
// the process ending without a clean close.
func stopWorkbenchTabs(wb *appWorkbench) {
	for _, tab := range append([]*docTab(nil), wb.tabs...) {
		wb.stopTab(tab)
	}
}

// An edited untitled tab is persisted byte-exact (mixed endings, CJK, no
// final newline) and restored after a crash as an edited Untitled draft;
// Save As then moves recovery to the new file path and drops the old sidecar.
func TestWorkbenchUntitledRecoveryRoundTripFidelityAndSaveAs(t *testing.T) {
	dir := t.TempDir()
	store, _ := newRecoveryTestStore(t)
	wb := newWorkbench(testWorkbenchPrefs(t, dir), store)
	t.Cleanup(func() { stopWorkbenchTabs(wb) })

	wb.NewDocument()
	tab := wb.activeTab()
	if tab == nil || tab.path != "" || tab.title() != "Untitled" {
		t.Fatalf("new untitled tab = %+v", tab)
	}
	if !recovery.IsUntitledKey(tab.untitledKey) {
		t.Fatalf("untitled key = %q", tab.untitledKey)
	}
	const text = "第一行\r\nsecond\r\nthird\nlast 中文"
	setWorkbenchTabBytes(t, tab, text)
	key := tab.untitledKey
	entry := waitForRecoveryCopyBytes(t, store, key, text)
	if entry.Path != "" || entry.Name != "Untitled" || entry.SavedAt == 0 {
		t.Fatalf("untitled entry = %+v", entry)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
		t.Fatalf("untitled recovery wrote files in the document directory: %v %v", entries, err)
	}

	// Simulate a crash: stop the tab without discarding its sidecar.
	wb.stopTab(tab)
	if _, _, ok := store.Load(key); !ok {
		t.Fatal("crash simulation lost the untitled sidecar")
	}

	wb2 := newWorkbench(testWorkbenchPrefs(t, dir), store)
	t.Cleanup(func() { stopWorkbenchTabs(wb2) })
	wb2.restoreRecovery()
	if len(wb2.tabs) != 1 {
		t.Fatalf("restored tabs = %d, want 1", len(wb2.tabs))
	}
	restored := wb2.tabs[0]
	if restored.path != "" || restored.title() != "Untitled" || restored.host.state.Name != "Untitled" {
		t.Fatalf("restored tab = path %q title %q name %q", restored.path, restored.title(), restored.host.state.Name)
	}
	if !restored.host.State().Edited || !restored.app.Document().Buffer().Modified() {
		t.Fatal("restored untitled draft is not marked edited/modified")
	}
	if got := workbenchSnapshotBytes(t, restored); got != text {
		t.Fatalf("restored snapshot = %q, want %q", got, text)
	}
	if got := string(restored.app.Document().Bytes()); got != text {
		t.Fatalf("restored document bytes = %q, want %q", got, text)
	}
	if restored.untitledKey != key {
		t.Fatalf("restored untitled key = %q, want %q", restored.untitledKey, key)
	}
	if _, _, ok := store.Load(key); !ok {
		t.Fatal("restored draft lost its protective sidecar")
	}
	wb2.restoreRecovery()
	if len(wb2.tabs) != 1 {
		t.Fatalf("second restore created %d tabs, want 1", len(wb2.tabs))
	}

	// Save As moves the draft to its new file: writes exact bytes, removes the
	// old untitled sidecar, and starts file-backed recovery for the new path.
	target := filepath.Join(dir, "saved.md")
	wb2.chooseSavePath = func(defaultPath string) (string, error) {
		if base := filepath.Base(defaultPath); base != "Untitled.md" {
			t.Errorf("Save As default = %q, want Untitled.md", defaultPath)
		}
		return target, nil
	}
	if err := wb2.saveTab(restored, false); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != text {
		t.Fatalf("saved file = %q, want %q", data, text)
	}
	if _, _, ok := store.Load(key); ok {
		t.Fatal("old untitled sidecar remained after Save As")
	}
	if restored.path != target || restored.title() != "saved.md" || restored.untitledKey != "" || restored.host.State().Edited {
		t.Fatalf("tab after Save As = path %q title %q key %q edited %v", restored.path, restored.title(), restored.untitledKey, restored.host.State().Edited)
	}
	if restored.keeper == nil {
		t.Fatal("Save As did not start a file-backed keeper")
	}
	if _, _, ok := store.Load(recovery.Key(target)); ok {
		t.Fatal("clean Save As left a file-backed recovery copy")
	}

	// Edit the same lines (keeping the mixed endings and missing final newline),
	// then append a CRLF line to prove the file-backed copy is byte-exact.
	const text2 = "第一行\r\nsecond\r\nthird\nlast 中文 more\r\n新的一行"
	setWorkbenchTabBytes(t, restored, text2)
	fileEntry := waitForRecoveryCopyBytes(t, store, recovery.Key(target), text2)
	stamp := stampOf(target)
	if fileEntry.Path != target || fileEntry.Size != stamp.size || fileEntry.Mod != stamp.mod {
		t.Fatalf("file-backed entry after Save As = %+v, stamp %+v", fileEntry, stamp)
	}

	// A later crash restores only the file-backed draft; the old untitled
	// sidecar is gone, so there is no stale duplicate Untitled tab.
	wb2.stopTab(restored)
	wb3 := newWorkbench(testWorkbenchPrefs(t, dir), store)
	t.Cleanup(func() { stopWorkbenchTabs(wb3) })
	wb3.restoreRecovery()
	if len(wb3.tabs) != 1 {
		t.Fatalf("after Save As restart tabs = %d, want 1", len(wb3.tabs))
	}
	back := wb3.tabs[0]
	if back.path != target || back.title() != "saved.md" || !back.host.State().Edited {
		t.Fatalf("file draft restored = path %q title %q edited %v", back.path, back.title(), back.host.State().Edited)
	}
	if got := workbenchSnapshotBytes(t, back); got != text2 {
		t.Fatalf("file draft snapshot = %q, want %q", got, text2)
	}
}

// File-backed recovery still restores the draft's exact bytes even when its
// per-line endings differ from the saved file on disk.
func TestWorkbenchFileRecoveryPreservesMixedLineEndings(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "draft.md")
	writeTestDoc(t, path, "disk\nline\n")
	store, _ := newRecoveryTestStore(t)
	st := recovery.StampOf(path)
	const draft = "disk\r\nline\r\n中文"
	if err := store.Save(recovery.Key(path), []byte(draft), recovery.Entry{Path: path, Size: st.Size, Mod: st.Mod}); err != nil {
		t.Fatal(err)
	}
	wb := newWorkbench(testWorkbenchPrefs(t, dir), store)
	t.Cleanup(func() { stopWorkbenchTabs(wb) })
	wb.restoreRecovery()
	if len(wb.tabs) != 1 {
		t.Fatalf("restored tabs = %d, want 1", len(wb.tabs))
	}
	tab := wb.tabs[0]
	if tab.path != path || !tab.host.State().Edited || !tab.app.Document().Buffer().Modified() {
		t.Fatalf("restored file draft = path %q edited %v modified %v", tab.path, tab.host.State().Edited, tab.app.Document().Buffer().Modified())
	}
	if got := workbenchSnapshotBytes(t, tab); got != draft {
		t.Fatalf("restored file draft snapshot = %q, want %q", got, draft)
	}
	if err := wb.saveTab(tab, false); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != draft {
		t.Fatalf("saved file bytes = %q, want %q", data, draft)
	}
	if _, _, ok := store.Load(recovery.Key(path)); ok {
		t.Fatal("file recovery copy remained after save")
	}
}

// Multiple untitled tabs recover distinctly with their original Untitled
// names and order; an untouched empty untitled tab never creates a sidecar.
func TestWorkbenchUntitledRecoveryMultipleNamesAndOrder(t *testing.T) {
	dir := t.TempDir()
	store, _ := newRecoveryTestStore(t)
	wb := newWorkbench(testWorkbenchPrefs(t, dir), store)
	t.Cleanup(func() { stopWorkbenchTabs(wb) })

	wb.NewDocument()
	first := wb.activeTab()
	wb.NewDocument()
	second := wb.activeTab()
	wb.NewDocument()
	untouched := wb.activeTab()
	if first.title() != "Untitled" || second.title() != "Untitled 2" || untouched.title() != "Untitled 3" {
		t.Fatalf("names = %q, %q, %q", first.title(), second.title(), untouched.title())
	}
	setWorkbenchTabBytes(t, first, "first\r\n")
	setWorkbenchTabBytes(t, second, "第二个\n")
	waitForRecoveryCopyBytes(t, store, first.untitledKey, "first\r\n")
	waitForRecoveryCopyBytes(t, store, second.untitledKey, "第二个\n")

	// Give the untouched tab's keeper several ticks: it must stay silent.
	time.Sleep(350 * time.Millisecond)
	if _, _, ok := store.Load(untouched.untitledKey); ok {
		t.Fatal("untouched empty untitled tab wrote a sidecar")
	}
	copies, err := store.All()
	if err != nil {
		t.Fatal(err)
	}
	if len(copies) != 2 {
		t.Fatalf("store copies = %d, want 2", len(copies))
	}

	wb.stopTab(first)
	wb.stopTab(second)
	wb.stopTab(untouched)
	wb2 := newWorkbench(testWorkbenchPrefs(t, dir), store)
	t.Cleanup(func() { stopWorkbenchTabs(wb2) })
	wb2.restoreRecovery()
	if len(wb2.tabs) != 2 {
		t.Fatalf("restored tabs = %d, want 2", len(wb2.tabs))
	}
	if wb2.tabs[0].title() != "Untitled" || workbenchSnapshotBytes(t, wb2.tabs[0]) != "first\r\n" {
		t.Fatalf("first restored = %q %q", wb2.tabs[0].title(), workbenchSnapshotBytes(t, wb2.tabs[0]))
	}
	if wb2.tabs[1].title() != "Untitled 2" || workbenchSnapshotBytes(t, wb2.tabs[1]) != "第二个\n" {
		t.Fatalf("second restored = %q %q", wb2.tabs[1].title(), workbenchSnapshotBytes(t, wb2.tabs[1]))
	}
	for _, tab := range wb2.tabs {
		if tab.path != "" || !tab.host.State().Edited {
			t.Fatalf("restored tab path=%q edited=%v", tab.path, tab.host.State().Edited)
		}
	}
}

// Restored untitled drafts avoid names already used by open tabs and by each
// other; file-backed drafts and existing tabs are restored alongside them.
func TestWorkbenchUntitledRecoveryNameCollisionsAndExistingTabs(t *testing.T) {
	dir := t.TempDir()
	store, _ := newRecoveryTestStore(t)
	seedUntitled := func(name, text string) string {
		key, err := recovery.NewUntitledKey()
		if err != nil {
			t.Fatal(err)
		}
		if err := store.Save(key, []byte(text), recovery.Entry{Name: name, SavedAt: time.Now().UnixNano()}); err != nil {
			t.Fatal(err)
		}
		return key
	}
	keyOne := seedUntitled("Untitled", "one")
	keyTwo := seedUntitled("Untitled 2", "two")
	keyNameless := seedUntitled("", "three")

	existingFile := filepath.Join(dir, "existing.md")
	writeTestDoc(t, existingFile, "# Existing\n")
	draftFile := filepath.Join(dir, "draft.md")
	writeTestDoc(t, draftFile, "saved\n")
	st := recovery.StampOf(draftFile)
	if err := store.Save(recovery.Key(draftFile), []byte("file draft\n"), recovery.Entry{Path: draftFile, Size: st.Size, Mod: st.Mod}); err != nil {
		t.Fatal(err)
	}

	wb := newWorkbench(testWorkbenchPrefs(t, dir), store)
	t.Cleanup(func() { stopWorkbenchTabs(wb) })
	if err := wb.OpenFile(existingFile); err != nil {
		t.Fatal(err)
	}
	wb.NewDocument()
	existingUntitled := wb.activeTab()
	if existingUntitled.title() != "Untitled" {
		t.Fatalf("existing untitled name = %q", existingUntitled.title())
	}
	wb.restoreRecovery()
	if len(wb.tabs) != 6 {
		t.Fatalf("tabs after restore = %d, want 6 (2 existing + 1 file draft + 3 untitled sidecars)", len(wb.tabs))
	}
	names := map[string]bool{}
	byText := map[string]*docTab{}
	for _, tab := range wb.tabs {
		if tab.path == existingFile {
			if tab.host.State().Edited {
				t.Fatal("existing clean file tab became edited")
			}
			continue
		}
		if tab.path == draftFile {
			if workbenchSnapshotBytes(t, tab) != "file draft\n" || !tab.host.State().Edited {
				t.Fatalf("file draft tab = %q edited=%v", workbenchSnapshotBytes(t, tab), tab.host.State().Edited)
			}
			continue
		}
		if names[tab.title()] {
			t.Fatalf("duplicate untitled name %q", tab.title())
		}
		names[tab.title()] = true
		byText[workbenchSnapshotBytes(t, tab)] = tab
	}
	if byText[""] != existingUntitled {
		t.Fatal("existing untitled tab changed content")
	}
	wantNames := map[string]string{
		"one":   "Untitled 2",
		"two":   "Untitled 3",
		"three": "Untitled 4",
	}
	for text, wantName := range wantNames {
		tab := byText[text]
		if tab == nil {
			t.Fatalf("restored untitled draft %q missing", text)
		}
		if tab.title() != wantName {
			t.Fatalf("restored %q name = %q, want %q", text, tab.title(), wantName)
		}
		if !tab.host.State().Edited || tab.path != "" {
			t.Fatalf("restored %q path=%q edited=%v", text, tab.path, tab.host.State().Edited)
		}
	}
	for key, text := range map[string]string{keyOne: "one", keyTwo: "two", keyNameless: "three"} {
		if byText[text] == nil || byText[text].untitledKey != key {
			t.Fatalf("restored %q lost stable key %q", text, key)
		}
	}
}

// Empty, invalid UTF-8, NUL, oversized, mismatched and corrupt untitled
// sidecars are skipped without blocking valid drafts.
func TestWorkbenchUntitledRecoverySkipsInvalidEmptyOversizedAndCorrupt(t *testing.T) {
	dir := t.TempDir()
	store, storeDir := newRecoveryTestStore(t)
	seed := func(text []byte, entry recovery.Entry) string {
		key, err := recovery.NewUntitledKey()
		if err != nil {
			t.Fatal(err)
		}
		entry.SavedAt = time.Now().UnixNano()
		if err := store.Save(key, text, entry); err != nil {
			t.Fatal(err)
		}
		return key
	}
	seed([]byte("valid 中文\r\n"), recovery.Entry{Name: "Untitled"})
	seed([]byte(""), recovery.Entry{Name: "Untitled 2"})
	seed([]byte{0xff, 0xfe, 'a'}, recovery.Entry{Name: "Untitled 3"})
	seed([]byte("a\x00b"), recovery.Entry{Name: "Untitled 4"})
	seed(bytes.Repeat([]byte("a"), recovery.MaxUntitledBytes+1), recovery.Entry{Name: "Untitled 5"})

	// Schema/key mismatches and corrupt files are ignored.
	legacyKey := recovery.Key(filepath.Join(dir, "legacy.md"))
	if err := store.Save(legacyKey, []byte("legacy"), recovery.Entry{Name: "Untitled 6"}); err != nil {
		t.Fatal(err)
	}
	otherFile := filepath.Join(dir, "other.md")
	writeTestDoc(t, otherFile, "disk\n")
	ost := stampOf(otherFile)
	mismatchKey, err := recovery.NewUntitledKey()
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Save(mismatchKey, []byte("mismatch"), recovery.Entry{Path: otherFile, Size: ost.size, Mod: ost.mod}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(storeDir, "untitled-bad.json"), []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}

	wb := newWorkbench(testWorkbenchPrefs(t, dir), store)
	t.Cleanup(func() { stopWorkbenchTabs(wb) })
	wb.restoreRecovery()
	if len(wb.tabs) != 1 {
		t.Fatalf("restored tabs = %d, want only the valid untitled draft", len(wb.tabs))
	}
	tab := wb.tabs[0]
	if tab.path != "" || tab.title() != "Untitled" || workbenchSnapshotBytes(t, tab) != "valid 中文\r\n" || !tab.host.State().Edited {
		t.Fatalf("valid restored tab = path %q title %q bytes %q edited %v", tab.path, tab.title(), workbenchSnapshotBytes(t, tab), tab.host.State().Edited)
	}
}

// Closing a clean untitled tab does not prompt or create a sidecar. Cancel
// keeps an edited tab and its copy; Don't Save discards both, and a restart
// finds no stale draft.
func TestWorkbenchUntitledCloseCancelAndDiscardRecovery(t *testing.T) {
	dir := t.TempDir()
	store, _ := newRecoveryTestStore(t)
	keep := filepath.Join(dir, "keep.md")
	writeTestDoc(t, keep, "# keep\n")
	wb := newWorkbench(testWorkbenchPrefs(t, dir), store)
	t.Cleanup(func() { stopWorkbenchTabs(wb) })
	if err := wb.OpenFile(keep); err != nil {
		t.Fatal(err)
	}

	wb.NewDocument()
	clean := wb.activeTab()
	if !wb.closeTab(clean.id) {
		t.Fatal("closing clean untitled tab failed")
	}
	if wb.findTab(clean.id) != nil || len(wb.tabs) != 1 {
		t.Fatalf("clean untitled tab still present: tabs=%d", len(wb.tabs))
	}
	if _, _, ok := store.Load(clean.untitledKey); ok {
		t.Fatal("clean untitled tab had a recovery copy")
	}

	wb.NewDocument()
	tab := wb.activeTab()
	setWorkbenchTabBytes(t, tab, "draft\r\n")
	key := tab.untitledKey
	waitForRecoveryCopyBytes(t, store, key, "draft\r\n")

	wb.promptClose = func(*docTab) closeDecision { return closeCancel }
	if wb.closeTab(tab.id) {
		t.Fatal("closeTab succeeded after Cancel")
	}
	if wb.findTab(tab.id) != tab || !tab.host.State().Edited || tab.keeper == nil {
		t.Fatal("Cancel did not keep the edited untitled tab and keeper")
	}
	if _, _, ok := store.Load(key); !ok {
		t.Fatal("Cancel removed the untitled recovery copy")
	}

	wb.promptClose = func(*docTab) closeDecision { return closeDiscard }
	if !wb.closeTab(tab.id) {
		t.Fatal("closeTab failed after Don't Save")
	}
	if wb.findTab(tab.id) != nil || tab.keeper != nil {
		t.Fatal("Don't Save did not release the untitled tab and keeper")
	}
	if _, _, ok := store.Load(key); ok {
		t.Fatal("Don't Save left the untitled recovery copy")
	}

	wb2 := newWorkbench(testWorkbenchPrefs(t, dir), store)
	t.Cleanup(func() { stopWorkbenchTabs(wb2) })
	wb2.restoreRecovery()
	if len(wb2.tabs) != 0 {
		t.Fatalf("restart restored %d stale drafts", len(wb2.tabs))
	}
}

// Quitting keeps every earlier Don't Save choice's untitled recovery copy
// intact until all later prompts are answered; a Cancel aborts the quit.
// Confirming every discard clears all untitled sidecars and keepers.
func TestWorkbenchUntitledCloseAllCancelKeepsRecovery(t *testing.T) {
	dir := t.TempDir()
	store, _ := newRecoveryTestStore(t)
	wb := newWorkbench(testWorkbenchPrefs(t, dir), store)
	t.Cleanup(func() { stopWorkbenchTabs(wb) })

	wb.NewDocument()
	a := wb.activeTab()
	setWorkbenchTabBytes(t, a, "a\r\n")
	wb.NewDocument()
	b := wb.activeTab()
	setWorkbenchTabBytes(t, b, "b\r\n")
	waitForRecoveryCopyBytes(t, store, a.untitledKey, "a\r\n")
	waitForRecoveryCopyBytes(t, store, b.untitledKey, "b\r\n")

	calls := 0
	wb.promptClose = func(*docTab) closeDecision {
		calls++
		if calls == 1 {
			return closeDiscard
		}
		return closeCancel
	}
	if wb.closeAll() {
		t.Fatal("closeAll succeeded after Cancel")
	}
	for _, tab := range wb.tabs {
		if tab.keeper == nil || !tab.host.State().Edited {
			t.Fatalf("%s lost keeper or edited state after canceled quit", tab.title())
		}
		if _, _, ok := store.Load(tab.untitledKey); !ok {
			t.Fatalf("%s lost its sidecar before the quit was confirmed", tab.title())
		}
	}

	wb.promptClose = func(*docTab) closeDecision { return closeDiscard }
	if !wb.closeAll() {
		t.Fatal("closeAll failed after all discards")
	}
	for _, tab := range wb.tabs {
		if tab.keeper != nil {
			t.Fatalf("%s keeper still running after quit", tab.title())
		}
		if _, _, ok := store.Load(tab.untitledKey); ok {
			t.Fatalf("%s sidecar remained after Don't Save quit", tab.title())
		}
	}

	wb2 := newWorkbench(testWorkbenchPrefs(t, dir), store)
	t.Cleanup(func() { stopWorkbenchTabs(wb2) })
	wb2.restoreRecovery()
	if len(wb2.tabs) != 0 {
		t.Fatalf("restart restored %d drafts after confirmed quit", len(wb2.tabs))
	}
}

// Choosing Save on an untitled close prompt runs Save As; canceling the dialog
// keeps the tab and sidecar, while saving writes the file and clears both old
// untitled and new file-backed recovery.
func TestWorkbenchUntitledCloseSaveAsClearsRecovery(t *testing.T) {
	dir := t.TempDir()
	store, _ := newRecoveryTestStore(t)
	keep := filepath.Join(dir, "keep.md")
	writeTestDoc(t, keep, "# keep\n")
	wb := newWorkbench(testWorkbenchPrefs(t, dir), store)
	t.Cleanup(func() { stopWorkbenchTabs(wb) })
	if err := wb.OpenFile(keep); err != nil {
		t.Fatal(err)
	}
	wb.NewDocument()
	tab := wb.activeTab()
	setWorkbenchTabBytes(t, tab, "draft\r\n")
	key := tab.untitledKey
	waitForRecoveryCopyBytes(t, store, key, "draft\r\n")

	wb.chooseSavePath = func(string) (string, error) { return "", nil }
	wb.promptClose = func(*docTab) closeDecision { return closeSave }
	if wb.closeTab(tab.id) {
		t.Fatal("closeTab succeeded after canceled Save As")
	}
	if wb.findTab(tab.id) != tab || tab.keeper == nil || !tab.host.State().Edited {
		t.Fatal("canceled Save As did not keep the edited untitled tab and keeper")
	}
	if _, _, ok := store.Load(key); !ok {
		t.Fatal("canceled Save As removed the untitled sidecar")
	}

	target := filepath.Join(dir, "named.md")
	wb.chooseSavePath = func(string) (string, error) { return target, nil }
	if !wb.closeTab(tab.id) {
		t.Fatal("closeTab failed after Save As")
	}
	if wb.findTab(tab.id) != nil {
		t.Fatal("tab remained after saved close")
	}
	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "draft\r\n" {
		t.Fatalf("saved file = %q", data)
	}
	if _, _, ok := store.Load(key); ok {
		t.Fatal("old untitled sidecar remained after close Save As")
	}
	if _, _, ok := store.Load(recovery.Key(target)); ok {
		t.Fatal("file sidecar remained after close Save As")
	}

	wb2 := newWorkbench(testWorkbenchPrefs(t, dir), store)
	t.Cleanup(func() { stopWorkbenchTabs(wb2) })
	wb2.restoreRecovery()
	if len(wb2.tabs) != 0 {
		t.Fatalf("restart restored %d drafts after close Save As", len(wb2.tabs))
	}
}

// Editing a restored untitled draft updates the same sidecar key without
// duplicates; clearing it back to the empty baseline drops the sidecar.
func TestWorkbenchUntitledRestoredEditsPersistAndClear(t *testing.T) {
	dir := t.TempDir()
	store, _ := newRecoveryTestStore(t)
	wb := newWorkbench(testWorkbenchPrefs(t, dir), store)
	t.Cleanup(func() { stopWorkbenchTabs(wb) })
	wb.NewDocument()
	tab := wb.activeTab()
	setWorkbenchTabBytes(t, tab, "v1\r\n")
	key := tab.untitledKey
	waitForRecoveryCopyBytes(t, store, key, "v1\r\n")
	wb.stopTab(tab)

	wb2 := newWorkbench(testWorkbenchPrefs(t, dir), store)
	t.Cleanup(func() { stopWorkbenchTabs(wb2) })
	wb2.restoreRecovery()
	if len(wb2.tabs) != 1 {
		t.Fatalf("restored tabs = %d, want 1", len(wb2.tabs))
	}
	restored := wb2.tabs[0]
	if restored.untitledKey != key || workbenchSnapshotBytes(t, restored) != "v1\r\n" {
		t.Fatalf("restored key=%q bytes=%q", restored.untitledKey, workbenchSnapshotBytes(t, restored))
	}
	wb2.restoreRecovery()
	if len(wb2.tabs) != 1 {
		t.Fatalf("second restore created %d tabs, want 1", len(wb2.tabs))
	}

	setWorkbenchTabBytes(t, restored, "v2 中文\r\n")
	entry := waitForRecoveryCopyBytes(t, store, key, "v2 中文\r\n")
	if entry.Name != "Untitled" || entry.Path != "" {
		t.Fatalf("updated entry = %+v", entry)
	}
	if copies, err := store.All(); err != nil || len(copies) != 1 {
		t.Fatalf("store copies after restored edit = %d %v, want 1", len(copies), err)
	}
	wb2.stopTab(restored)

	wb3 := newWorkbench(testWorkbenchPrefs(t, dir), store)
	t.Cleanup(func() { stopWorkbenchTabs(wb3) })
	wb3.restoreRecovery()
	if len(wb3.tabs) != 1 {
		t.Fatalf("restored after edit tabs = %d, want 1", len(wb3.tabs))
	}
	back := wb3.tabs[0]
	if back.untitledKey != key || back.title() != "Untitled" || workbenchSnapshotBytes(t, back) != "v2 中文\r\n" || !back.host.State().Edited {
		t.Fatalf("second restore = key %q title %q bytes %q edited %v", back.untitledKey, back.title(), workbenchSnapshotBytes(t, back), back.host.State().Edited)
	}

	// Clearing the restored draft back to its empty saved baseline removes the
	// sidecar and is not restored again.
	back.app.Document().Buffer().Set("")
	back.app.FlushPending()
	if back.host.State().Edited {
		t.Fatal("cleared untitled draft is still marked edited")
	}
	waitForRecoveryGone(t, store, key)
	wb3.stopTab(back)

	wb4 := newWorkbench(testWorkbenchPrefs(t, dir), store)
	t.Cleanup(func() { stopWorkbenchTabs(wb4) })
	wb4.restoreRecovery()
	if len(wb4.tabs) != 0 {
		t.Fatalf("restart restored %d drafts after clearing", len(wb4.tabs))
	}
}

// If the live untitled draft becomes unstorable (oversized, NUL or invalid
// UTF-8), its earlier sidecar is removed so a crash/restart cannot resurrect
// stale content; editing back to a storable draft makes it recoverable again.
func TestWorkbenchUntitledRecoveryDropsStaleCopyForUnstorableDrafts(t *testing.T) {
	cases := []struct {
		name string
		text string
	}{
		{"oversized", strings.Repeat("a", recovery.MaxUntitledBytes+1)},
		{"nul", "ok\x00bad"},
		{"invalid utf-8", string([]byte{0xff, 0xfe, 'a'})},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			store, _ := newRecoveryTestStore(t)
			wb := newWorkbench(testWorkbenchPrefs(t, dir), store)
			t.Cleanup(func() { stopWorkbenchTabs(wb) })
			wb.NewDocument()
			tab := wb.activeTab()
			key := tab.untitledKey

			setWorkbenchTabBytes(t, tab, "first\r\n")
			waitForRecoveryCopyBytes(t, store, key, "first\r\n")

			setWorkbenchTabBytes(t, tab, tc.text)
			waitForRecoveryGone(t, store, key)

			setWorkbenchTabBytes(t, tab, "second\r\n")
			waitForRecoveryCopyBytes(t, store, key, "second\r\n")

			setWorkbenchTabBytes(t, tab, tc.text)
			waitForRecoveryGone(t, store, key)

			// Crash/restart must not restore the earlier "first"/"second" draft,
			// while the newer unstorable draft is still in memory in the tab.
			wb.stopTab(tab)
			if !tab.host.State().Edited || workbenchSnapshotBytes(t, tab) != tc.text {
				t.Fatal("in-memory draft changed when its sidecar was removed")
			}
			wb2 := newWorkbench(testWorkbenchPrefs(t, dir), store)
			t.Cleanup(func() { stopWorkbenchTabs(wb2) })
			wb2.restoreRecovery()
			if len(wb2.tabs) != 0 {
				t.Fatalf("restart restored %d stale drafts", len(wb2.tabs))
			}
		})
	}
}

// Restored untitled drafts also avoid titles already used by file-backed tabs
// (for example an extensionless file named Untitled).
func TestWorkbenchUntitledRecoveryNameAvoidsFileTitledUntitled(t *testing.T) {
	dir := t.TempDir()
	store, _ := newRecoveryTestStore(t)
	seed := func(name, text string) {
		key, err := recovery.NewUntitledKey()
		if err != nil {
			t.Fatal(err)
		}
		if err := store.Save(key, []byte(text), recovery.Entry{Name: name, SavedAt: time.Now().UnixNano()}); err != nil {
			t.Fatal(err)
		}
	}
	seed("Untitled", "draft one")
	seed("Untitled 2", "draft two")

	fileTab := filepath.Join(dir, "Untitled")
	writeTestDoc(t, fileTab, "file content\r\n")
	wb := newWorkbench(testWorkbenchPrefs(t, dir), store)
	t.Cleanup(func() { stopWorkbenchTabs(wb) })
	if err := wb.OpenFile(fileTab); err != nil {
		t.Fatal(err)
	}
	if wb.activeTab().title() != "Untitled" {
		t.Fatalf("file tab title = %q, want Untitled", wb.activeTab().title())
	}
	wb.restoreRecovery()
	if len(wb.tabs) != 3 {
		t.Fatalf("tabs after restore = %d, want 3", len(wb.tabs))
	}
	titles := map[string]*docTab{}
	for _, tab := range wb.tabs {
		if _, dup := titles[tab.title()]; dup {
			t.Fatalf("duplicate tab title %q", tab.title())
		}
		titles[tab.title()] = tab
	}
	if got := titles["Untitled"]; got == nil || got.path != fileTab {
		t.Fatalf("Untitled title = %+v, want the file tab %q", got, fileTab)
	}
	for text, wantTitle := range map[string]string{"draft one": "Untitled 2", "draft two": "Untitled 3"} {
		tab := titles[wantTitle]
		if tab == nil {
			t.Fatalf("restored tab %q missing; titles=%v", wantTitle, titles)
		}
		if tab.path != "" || workbenchSnapshotBytes(t, tab) != text || !tab.host.State().Edited {
			t.Fatalf("restored %q = path %q bytes %q edited %v", wantTitle, tab.path, workbenchSnapshotBytes(t, tab), tab.host.State().Edited)
		}
	}
	wb.NewDocument()
	if got := wb.activeTab().title(); got != "Untitled 4" {
		t.Fatalf("NewDocument title = %q, want Untitled 4", got)
	}
}
