package shell

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/i18n"
)

// newLangWindow mounts app as the active tab of a fresh document window and
// returns both so tests can drive live language changes through the stable
// Window API.
func newLangWindow(t *testing.T, app *App) (*Window, *ui.Tester) {
	t.Helper()
	win := NewDocumentWindow(nil, nil, nil)
	win.Register(1, app)
	win.SetTabs([]TabInfo{{ID: 1, Title: "note.md"}}, 1)
	tr := ui.NewTester(win.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.SetDark(false)
	tr.Frame()
	tr.Frame()
	if !app.WorkspaceTreeSettled() {
		settleTestWorkspaceTree(t, app, tr)
	}
	return win, tr
}

func hasBlockLabel(blocks []editor.Block, label string) bool {
	for _, b := range blocks {
		if b.Label == label {
			return true
		}
	}
	return false
}

// A live language change remounts the active app while it is still mounted.
// It must commit pending cell text once, close the cell cleanly, drop stale
// view caches, rebuild blocks/labels in the new language and leave the cell
// usable for a fresh click and edit.
func TestLiveLanguageSwitchFlushesActiveCellAndRebuildsTable(t *testing.T) {
	const src = "| a | b |\n| --- | --- |\n| 1 | 2 |\n\nend\n"
	const wantZh = "| a | b |\n| --- | --- |\n| 12 | 2 |\n\nend\n"
	const wantEn = "| a | b |\n| --- | --- |\n| 123 | 2 |\n\nend\n"
	app := New(document.New("table.md", src))
	app.SetViewReusable(true)
	win, tr := newLangWindow(t, app)
	app.Apply()
	tr.Frame()
	tr.Frame()

	if err := tr.Click("1"); err != nil {
		t.Fatalf("click cell: %v", err)
	}
	tr.Frame()
	if app.cellState == nil || !app.cellView.Valid() {
		t.Fatalf("cell did not activate: state=%v viewValid=%v", app.cellState != nil, app.cellView.Valid())
	}
	selBefore := app.State().Selection()
	// Type into the active cell field without running its source-sync effect,
	// so the remount itself has to flush the pending text.
	app.cellState.Buffer.Set("12")
	if strings.Contains(app.Document().Buffer().String(), "| 12 | 2 |") {
		t.Fatal("test setup synced the cell before the language switch")
	}

	win.SetLanguage(i18n.Chinese)
	tr.Frame()
	tr.Frame()

	if got := app.Document().Buffer().String(); got != wantZh {
		t.Fatalf("language switch source = %q, want %q", got, wantZh)
	}
	if app.cell != nil || app.cellState != nil {
		t.Fatalf("language switch left an active cell: cell=%v state=%v", app.cell, app.cellState)
	}
	if app.cellView.Valid() {
		t.Fatal("language switch left the old cell view marked valid")
	}
	if !app.mounted || !app.editor.Valid() {
		t.Fatalf("app view not remounted: mounted=%v editorValid=%v", app.mounted, app.editor.Valid())
	}
	if got := app.State().Selection(); got != selBefore {
		t.Fatalf("language switch moved main selection: %+v, want %+v", got, selBefore)
	}
	if !app.Document().Buffer().CanUndo() {
		t.Fatal("flushed pending cell text left no undo step")
	}
	blocks := app.State().Blocks()
	if !hasBlockLabel(blocks, "表格") || hasBlockLabel(blocks, "Table") {
		t.Fatalf("table block labels after Chinese switch = %+v, want 表格 only", blocks)
	}
	if _, ok := tr.AccessByRole(ui.RoleTable, "表格"); !ok {
		t.Fatalf("Chinese table accessibility name missing: %s", i18nAccessDump(tr))
	}

	// The fresh grid is editable: clicking and typing in the cell must sync
	// back to the source automatically.
	if err := tr.Click("12"); err != nil {
		t.Fatalf("click cell after language switch: %v", err)
	}
	tr.Frame()
	if app.cellState == nil || !app.cellView.Valid() {
		t.Fatalf("cell did not reactivate after Chinese switch: state=%v viewValid=%v", app.cellState != nil, app.cellView.Valid())
	}
	app.cellState.Buffer.Set("123")
	tr.Frame()
	tr.Frame()
	if got := app.Document().Buffer().String(); got != wantEn {
		t.Fatalf("typing after language switch source = %q, want %q", got, wantEn)
	}

	// Switch back while a cell is active again: the same cleanup runs and the
	// rebuilt labels return to English.
	win.SetLanguage(i18n.English)
	tr.Frame()
	tr.Frame()
	if got := app.Document().Buffer().String(); got != wantEn {
		t.Fatalf("English switch source = %q, want %q", got, wantEn)
	}
	if app.cell != nil || app.cellState != nil {
		t.Fatalf("English switch left an active cell: cell=%v state=%v", app.cell, app.cellState)
	}
	blocks = app.State().Blocks()
	if !hasBlockLabel(blocks, "Table") || hasBlockLabel(blocks, "表格") {
		t.Fatalf("table block labels after English switch = %+v, want Table only", blocks)
	}
	if _, ok := tr.AccessByRole(ui.RoleTable, "Table"); !ok {
		t.Fatalf("English table accessibility name missing: %s", i18nAccessDump(tr))
	}
}

func TestLiveLanguageSwitchClearsStaleStatusMessages(t *testing.T) {
	app := New(document.New("note.md", "body\n"))
	app.SetViewReusable(true)
	win, tr := newLangWindow(t, app)

	app.SetStatus(app.t("Saved"))
	tr.Frame()
	if !tr.HasText("Saved") {
		t.Fatalf("English status not shown: %q", tr.Texts())
	}
	win.SetLanguage(i18n.Chinese)
	tr.Frame()
	tr.Frame()
	if got := app.Status(); got != "" {
		t.Fatalf("Chinese switch kept stale status %q", got)
	}
	if tr.HasText("Saved") {
		t.Fatalf("stale English status remained visible: %q", tr.Texts())
	}

	app.SetStatus(app.t(tableSelectionHint))
	tr.Frame()
	if !tr.HasText(i18n.T(i18n.Chinese, tableSelectionHint)) {
		t.Fatalf("Chinese table hint not shown: %q", tr.Texts())
	}
	win.SetLanguage(i18n.English)
	tr.Frame()
	tr.Frame()
	if got := app.Status(); got != "" {
		t.Fatalf("English switch kept stale status %q", got)
	}
	if tr.HasText(i18n.T(i18n.Chinese, tableSelectionHint)) {
		t.Fatalf("stale Chinese table hint remained visible: %q", tr.Texts())
	}
}

func TestLiveLanguageSwitchRelocalizesPromptAndClearsError(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.md"), []byte("a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	app := New(document.New("note.md", "body\n"))
	app.SetViewReusable(true)
	app.SetPreferences(Preferences{
		Workspace: dir, SidebarVisible: true, SidebarTab: SidebarTabFiles,
		Zoom: 1, FontSize: 16, Theme: ThemeSystem,
	})
	win, tr := newLangWindow(t, app)

	app.promptNewFile()
	tr.Frame()
	tr.Frame()
	if !app.promptOpen.Peek() {
		t.Fatal("New File prompt did not open")
	}
	requireAccessText(t, tr, ui.RoleTextField, "Name")
	requireAccessButton(t, tr, "Create")
	if !tr.HasText("New File") {
		t.Fatalf("English prompt title missing: %q", tr.Texts())
	}
	app.promptFail("Move", errors.New(app.t("open a folder first")))
	tr.Frame()
	if !tr.HasText("open a folder first") {
		t.Fatalf("English prompt error missing: %q", tr.Texts())
	}

	win.SetLanguage(i18n.Chinese)
	tr.Frame()
	tr.Frame()
	if !app.promptOpen.Peek() {
		t.Fatal("language switch closed the prompt")
	}
	requireAccessText(t, tr, ui.RoleTextField, "名称")
	requireAccessButton(t, tr, "创建")
	if !tr.HasText("新建文件") {
		t.Fatalf("Chinese prompt title missing: %q", tr.Texts())
	}
	if got := app.promptError.Peek(); got != "" {
		t.Fatalf("Chinese switch kept stale prompt error %q", got)
	}
	if tr.HasText("open a folder first") {
		t.Fatalf("stale English prompt error remained visible: %q", tr.Texts())
	}
	if app.promptTitle.Peek() != "新建文件" || app.promptConfirm.Peek() != "创建" {
		t.Fatalf("prompt label signals = %q/%q, want 新建文件/创建", app.promptTitle.Peek(), app.promptConfirm.Peek())
	}

	// Chinese error -> English switch clears it and relabels again.
	app.promptFail("Move", errors.New(app.t("open a folder first")))
	tr.Frame()
	if !tr.HasText("请先打开文件夹") {
		t.Fatalf("Chinese prompt error missing: %q", tr.Texts())
	}
	win.SetLanguage(i18n.English)
	tr.Frame()
	tr.Frame()
	if !app.promptOpen.Peek() {
		t.Fatal("second language switch closed the prompt")
	}
	requireAccessText(t, tr, ui.RoleTextField, "Name")
	requireAccessButton(t, tr, "Create")
	if !tr.HasText("New File") {
		t.Fatalf("English prompt title missing after switch back: %q", tr.Texts())
	}
	if got := app.promptError.Peek(); got != "" {
		t.Fatalf("English switch kept stale prompt error %q", got)
	}
	if tr.HasText("请先打开文件夹") {
		t.Fatalf("stale Chinese prompt error remained visible: %q", tr.Texts())
	}
	if app.promptTitle.Peek() != "New File" || app.promptConfirm.Peek() != "Create" {
		t.Fatalf("prompt label signals = %q/%q, want New File/Create", app.promptTitle.Peek(), app.promptConfirm.Peek())
	}
}

func TestLiveLanguageSwitchRelocalizesWorkspaceError(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing")
	app := New(document.New("note.md", "body\n"))
	app.SetViewReusable(true)
	app.SetPreferences(Preferences{
		Workspace: missing, SidebarVisible: true, SidebarTab: SidebarTabFiles,
		Zoom: 1, FontSize: 16, Theme: ThemeSystem,
	})
	win, tr := newLangWindow(t, app)
	if got := app.workspaceError.Peek(); got != "Folder not found" {
		t.Fatalf("English workspace error = %q", got)
	}
	if !tr.HasText("Folder not found") {
		t.Fatalf("English Files-panel error missing: %q", tr.Texts())
	}

	win.SetLanguage(i18n.Chinese)
	tr.Frame()
	tr.Frame()
	if got := app.workspaceError.Peek(); got != "未找到文件夹" {
		t.Fatalf("Chinese workspace error = %q, want 未找到文件夹", got)
	}
	if !tr.HasText("未找到文件夹") || tr.HasText("Folder not found") {
		t.Fatalf("Chinese Files-panel error stale or missing: %q", tr.Texts())
	}

	win.SetLanguage(i18n.English)
	tr.Frame()
	tr.Frame()
	if got := app.workspaceError.Peek(); got != "Folder not found" {
		t.Fatalf("English workspace error after switch back = %q", got)
	}
	if !tr.HasText("Folder not found") || tr.HasText("未找到文件夹") {
		t.Fatalf("English Files-panel error stale or missing: %q", tr.Texts())
	}

	// Formatted error paths keep their raw OS detail and follow the language.
	app.workspaceErr = workspaceErrorState{kind: workspaceErrOpen, detail: "permission denied"}
	app.workspaceError.Set(app.workspaceErrorTextFor(app.workspaceErr))
	win.SetLanguage(i18n.Chinese)
	tr.Frame()
	tr.Frame()
	if got := app.workspaceError.Peek(); got != "无法打开文件夹：permission denied" {
		t.Fatalf("Chinese formatted workspace error = %q", got)
	}
	if !tr.HasText("无法打开文件夹：permission denied") {
		t.Fatalf("Chinese formatted Files-panel error missing: %q", tr.Texts())
	}
	app.workspaceErr = workspaceErrorState{kind: workspaceErrRead, detail: "io error"}
	win.SetLanguage(i18n.English)
	tr.Frame()
	tr.Frame()
	if got := app.workspaceError.Peek(); got != "Could not read folder: io error" {
		t.Fatalf("English formatted workspace error = %q", got)
	}
}

func TestLiveLanguageSwitchRelocalizesImageViewerDefaultAlt(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "pic.png"), testPNG(t, 80, 40), 0o644); err != nil {
		t.Fatal(err)
	}
	const src = "![](pic.png)\n\nend\n"
	app := New(document.New(filepath.Join(dir, "note.md"), src))
	app.SetViewReusable(true)
	win, tr := newLangWindow(t, app)
	app.State().Select(len(src), len(src))
	app.Apply()
	app.WaitImages()
	tr.Frame()
	tr.Frame()
	if _, ok := tr.AccessByRole(ui.RoleButton, "Open image viewer: Image"); !ok {
		t.Fatalf("English default-alt viewer button missing: %s", i18nAccessDump(tr))
	}
	if err := tr.Click("Open image viewer: Image"); err != nil {
		t.Fatalf("open image viewer: %v", err)
	}
	tr.Frame()
	tr.Frame()
	if !app.imageViewerOpen.Peek() {
		t.Fatal("image viewer did not open")
	}
	if app.imageViewer.alt != "" {
		t.Fatalf("viewer state kept a localized alt %q, want raw empty alt", app.imageViewer.alt)
	}
	if _, ok := tr.AccessByRole(ui.RoleDialog, "Image viewer"); !ok {
		t.Fatalf("English image viewer dialog missing: %s", i18nAccessDump(tr))
	}
	if _, ok := tr.AccessByRole(ui.RoleImage, "Image"); !ok {
		t.Fatalf("English image viewer picture label missing: %s", i18nAccessDump(tr))
	}
	rawBefore := string(app.Document().Bytes())
	verBefore := app.Document().Version()
	selBefore := app.State().Selection()
	undoBefore := app.Document().Buffer().CanUndo()

	win.SetLanguage(i18n.Chinese)
	tr.Frame()
	tr.Frame()
	if !app.imageViewerOpen.Peek() {
		t.Fatal("language switch closed the image viewer")
	}
	if _, ok := tr.AccessByRole(ui.RoleDialog, "图片查看器"); !ok {
		t.Fatalf("Chinese image viewer dialog missing: %s", i18nAccessDump(tr))
	}
	if _, ok := tr.AccessByRole(ui.RoleImage, "图片"); !ok {
		t.Fatalf("Chinese default image alt missing: %s", i18nAccessDump(tr))
	}
	if tr.HasText("Image viewer") || tr.HasText("Open image viewer: Image") {
		t.Fatalf("stale English image viewer text remained: %q", tr.Texts())
	}

	win.SetLanguage(i18n.English)
	tr.Frame()
	tr.Frame()
	if _, ok := tr.AccessByRole(ui.RoleDialog, "Image viewer"); !ok {
		t.Fatalf("English image viewer dialog missing after switch back: %s", i18nAccessDump(tr))
	}
	if _, ok := tr.AccessByRole(ui.RoleImage, "Image"); !ok {
		t.Fatalf("English default image alt missing after switch back: %s", i18nAccessDump(tr))
	}
	if got := string(app.Document().Bytes()); got != rawBefore {
		t.Fatalf("language switch changed image viewer source: %q, want %q", got, rawBefore)
	}
	if got := app.Document().Version(); got != verBefore {
		t.Fatalf("language switch changed image viewer version: %d, want %d", got, verBefore)
	}
	if got := app.State().Selection(); got != selBefore {
		t.Fatalf("language switch moved image viewer selection: %+v, want %+v", got, selBefore)
	}
	if got := app.Document().Buffer().CanUndo(); got != undoBefore {
		t.Fatalf("language switch changed image viewer undo: %v, want %v", got, undoBefore)
	}
}

type i18nStatusHost struct{ state FileState }

func (h *i18nStatusHost) SetSnapshot(editor.Snapshot) {}
func (h *i18nStatusHost) Save() error                 { return nil }
func (h *i18nStatusHost) State() FileState            { return h.state }

func TestStatusBarLocalizesOnlyPathlessUntitledNames(t *testing.T) {
	cases := []struct {
		name, path, want string
	}{
		{"Untitled Report.md", "/tmp/Untitled Report.md", "Untitled Report.md"},
		{"Untitled", "/tmp/Untitled", "Untitled"},
		{"Untitled", "", "未命名"},
		{"Untitled 2", "", "未命名 2"},
		{"", "", "未命名"},
	}
	for _, tc := range cases {
		t.Run(tc.name+"|"+tc.path, func(t *testing.T) {
			app := New(document.New("", "body\n"))
			app.SetPreferences(Preferences{Language: i18n.Chinese, Zoom: 1, FontSize: 16, Theme: ThemeSystem})
			app.Bind(&i18nStatusHost{state: FileState{Name: tc.name, Path: tc.path}})
			tr := ui.NewTester(app.Mount, 900, 700)
			t.Cleanup(tr.Close)
			tr.SetDark(false)
			tr.Frame()
			tr.Frame()
			if !tr.HasText(tc.want) {
				t.Fatalf("status bar filename missing %q: %q", tc.want, tr.Texts())
			}
			if strings.HasPrefix(tc.name, "Untitled") && tc.path != "" && tr.HasText("未命名"+strings.TrimPrefix(tc.name, "Untitled")) {
				t.Fatalf("real filename was localized: %q", tr.Texts())
			}
		})
	}
}

func TestChineseAlertsTitlesAndAccessibleLabels(t *testing.T) {
	cases := []struct {
		kind, title string
	}{
		{"NOTE", "注意"},
		{"TIP", "提示"},
		{"IMPORTANT", "重要"},
		{"WARNING", "警告"},
		{"CAUTION", "小心"},
	}
	for _, tc := range cases {
		t.Run(tc.kind, func(t *testing.T) {
			src := fmt.Sprintf("> [!%s]\n> Body\n\nend\n", tc.kind)
			app := New(document.New("alert.md", src))
			app.SetPreferences(Preferences{Language: i18n.Chinese, Zoom: 1, FontSize: 16, Theme: ThemeSystem})
			tr := ui.NewTester(app.Mount, 900, 700)
			t.Cleanup(tr.Close)
			tr.SetDark(false)
			tr.Frame()
			app.State().Select(len(src), len(src))
			app.Apply()
			tr.Frame()
			tr.Frame()
			blocks := app.State().Blocks()
			if len(blocks) != 1 {
				t.Fatalf("alert blocks = %+v, want 1", blocks)
			}
			wantLabel := tc.title + "（提醒）"
			if blocks[0].Label != wantLabel {
				t.Fatalf("alert label = %q, want %q", blocks[0].Label, wantLabel)
			}
			if strings.Contains(blocks[0].Label, tc.title+tc.title) || strings.Contains(blocks[0].Label, "提示提示") {
				t.Fatalf("alert label repeats its title: %q", blocks[0].Label)
			}
			if !tr.HasText(tc.title) {
				t.Fatalf("alert title %q not shown: %q", tc.title, tr.Texts())
			}
			texts := strings.Join(tr.Texts(), "\n")
			if strings.Contains(texts, "提示提示") || strings.Contains(texts, "谨慎") {
				t.Fatalf("Chinese alert wording leaked old/duplicate copy: %q", tr.Texts())
			}
			if tc.kind == "CAUTION" && !strings.Contains(blocks[0].Label, "小心") {
				t.Fatalf("Caution label = %q, want 小心", blocks[0].Label)
			}
		})
	}
}
