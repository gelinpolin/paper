package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/i18n"
	"github.com/gelinpolin/paper/internal/settings"
	"github.com/gelinpolin/paper/internal/shell"
)

// assertMenuChineseLabels compares an English menu template with its Chinese
// counterpart and requires every visible label and tooltip to have a Chinese
// catalog entry that renders to the translated item.
func assertMenuChineseLabels(t *testing.T, en, zh []*mygo.MenuItem) {
	t.Helper()
	if len(en) != len(zh) {
		t.Fatalf("menu item count mismatch: English %d, Chinese %d", len(en), len(zh))
	}
	for i := range en {
		a, b := en[i], zh[i]
		if a == nil || b == nil {
			continue
		}
		if a.Label != "" {
			if !i18n.Known(a.Label) {
				t.Errorf("menu item %q (id %q) has no Chinese catalog entry", a.Label, a.ID)
			} else if want := i18n.T(i18n.Chinese, a.Label); b.Label != want {
				t.Errorf("menu item %q (id %q) translated to %q, want %q", a.Label, a.ID, b.Label, want)
			}
		}
		if a.ToolTip != "" {
			if !i18n.Known(a.ToolTip) {
				t.Errorf("menu tooltip %q (id %q) has no Chinese catalog entry", a.ToolTip, a.ID)
			} else if want := i18n.T(i18n.Chinese, a.ToolTip); b.ToolTip != want {
				t.Errorf("menu tooltip %q (id %q) translated to %q, want %q", a.ToolTip, a.ID, b.ToolTip, want)
			}
		}
		assertMenuChineseLabels(t, a.Submenu, b.Submenu)
	}
}

func menuItemLabel(t *testing.T, items []*mygo.MenuItem, id string) string {
	t.Helper()
	for _, it := range items {
		if it != nil && it.ID == id {
			return it.Label
		}
	}
	t.Fatalf("menu item %q missing", id)
	return ""
}

func TestWorkbenchChineseLanguagePersistsMenuAndUI(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	writeTestDoc(t, a, "# A\n\nalpha 中文\n")
	settingsPath := filepath.Join(dir, "settings.json")
	prefs, err := loadPreferences(settingsPath)
	if err != nil {
		t.Fatalf("loadPreferences: %v", err)
	}
	if err := prefs.Modify(func(v *settings.Values) {
		v.Workspace = dir
		v.SidebarVisible = true
		v.SidebarTab = settings.SidebarTabFiles
		v.Zoom = 1
	}); err != nil {
		t.Fatal(err)
	}

	wb := newWorkbench(prefs, nil)
	wb.NewDocument()
	if err := wb.OpenFile(a); err != nil {
		t.Fatal(err)
	}
	if len(wb.tabs) != 2 {
		t.Fatalf("tabs = %d, want 2", len(wb.tabs))
	}
	if got := wb.language(); got != i18n.English {
		t.Fatalf("default language = %q, want English", got)
	}
	if got := wb.shellWin.Language(); got != i18n.English {
		t.Fatalf("default window language = %q, want English", got)
	}
	if got := wb.displayTitle(wb.tabs[0]); got != "Untitled" {
		t.Fatalf("default untitled title = %q, want Untitled", got)
	}

	// Edit the active file so language changes can be checked against source,
	// selection and undo history.
	src := wb.ActiveApp().Document().Buffer().String()
	idx := strings.Index(src, "alpha")
	wb.ActiveApp().Document().Replace(idx, idx+5, "ALPHA")
	wb.ActiveApp().State().Select(1, 3)
	wb.ActiveApp().Apply()
	rawBefore := string(wb.ActiveApp().Document().Bytes())
	versionBefore := wb.ActiveApp().Document().Version()
	selBefore := wb.ActiveApp().State().Selection()
	undoBefore := wb.ActiveApp().Document().Buffer().CanUndo()
	if !undoBefore {
		t.Fatal("fixture edit left no undo history")
	}

	// Switch to Chinese through the same Settings snapshot path the dialog
	// uses: it must persist, broadcast to the window, and localize everything.
	v := wb.settingsValues()
	v.Language = i18n.Chinese
	wb.applySettingsValues(v)

	if got := wb.language(); got != i18n.Chinese {
		t.Fatalf("language after Chinese apply = %q, want %q", got, i18n.Chinese)
	}
	if got := wb.shellWin.Language(); got != i18n.Chinese {
		t.Fatalf("window language after Chinese apply = %q, want %q", got, i18n.Chinese)
	}
	if wb.uiLang != i18n.Chinese || wb.uiLangChoice != i18n.Chinese {
		t.Fatalf("ui language state = %q/%q, want %q/%q", wb.uiLang, wb.uiLangChoice, i18n.Chinese, i18n.Chinese)
	}
	saved, err := settings.Load(settingsPath)
	if err != nil {
		t.Fatalf("reload settings: %v", err)
	}
	if saved.Language != i18n.Chinese {
		t.Fatalf("persisted language = %q, want %q", saved.Language, i18n.Chinese)
	}
	rawSettings, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(rawSettings), `"language": "zh-Hans"`) {
		t.Fatalf("settings.json missing Chinese language: %s", rawSettings)
	}
	if got := wb.displayTitle(wb.tabs[0]); got != "未命名" {
		t.Fatalf("Chinese untitled title = %q, want 未命名", got)
	}
	if got := wb.displayTitle(wb.tabs[1]); got != "a.md" {
		t.Fatalf("file tab title = %q, want a.md", got)
	}
	sv := wb.settingsValues()
	if sv.Language != i18n.Chinese {
		t.Fatalf("settings snapshot language = %q, want %q", sv.Language, i18n.Chinese)
	}
	wantSession := i18n.F(i18n.Chinese, "%d open tab(s); %d file-backed tab(s) reopen at next launch", 2, 1)
	if sv.Session != wantSession {
		t.Fatalf("Chinese session text = %q, want %q", sv.Session, wantSession)
	}

	// Quick Open candidates use localized untitled names and details.
	items := wb.quickOpenItems()
	byID := map[string]shell.QuickOpenItem{}
	for _, it := range items {
		byID[it.ID] = it
	}
	if got := byID["tab:1"]; got.Title != "未命名" || got.Detail != "已打开的未命名标签" {
		t.Fatalf("Chinese Quick Open untitled row = %+v", got)
	}
	if got := byID["tab:2"]; got.Title != "a.md •" || got.Detail != "已打开标签 — "+a {
		t.Fatalf("Chinese Quick Open file row = %+v", got)
	}

	// Every menu label and tooltip is localized; representative items are
	// translated rather than left as English keys.
	menu := appMenuTemplate(menuActions{language: wb.language()})
	assertMenuChineseLabels(t, appMenuTemplate(menuActions{language: i18n.English}), menu)
	file := menuSubmenu(t, menu, "文件")
	view := menuSubmenu(t, menu, "视图")
	workspace := menuSubmenu(t, menu, "工作区")
	for _, c := range []struct {
		items []*mygo.MenuItem
		id    string
		want  string
	}{
		{file, "file.new", "新建"},
		{file, "file.open", "打开…"},
		{file, menuQuickOpenID, "快速打开…"},
		{file, saveMenuItemID, "保存"},
		{file, "file.save-as", "另存为…"},
		{file, "file.revert", "还原"},
		{file, exportMenuItemID, "导出为 HTML…"},
		{file, exportPDFMenuItemID, "导出为 PDF…"},
		{file, menuPrintID, "打印（PDF 预览）…"},
		{file, "file.close", "关闭标签"},
		{file, menuReopenClosedID, "重新打开关闭的标签"},
		{file, menuSettingsID, "设置…"},
		{view, menuNextTabID, "下一个标签"},
		{view, menuSidebarID, "切换侧栏"},
		{view, menuToggleOutlineID, "切换大纲"},
		{view, menuToggleFilesID, "切换文件"},
		{view, "view.zoom-in", "放大"},
		{view, menuOpenLogID, "打开日志文件夹"},
		{view, menuCopyDiagID, "复制诊断信息"},
		{workspace, menuOpenFolderID, "打开文件夹…"},
		{workspace, menuNewFileID, "新建文件…"},
		{workspace, menuRenameID, "重命名…"},
		{workspace, menuMoveID, "移动到…"},
		{workspace, menuDeleteID, "删除…"},
		{workspace, menuRefreshID, "刷新"},
	} {
		if got := menuItemLabel(t, c.items, c.id); got != c.want {
			t.Errorf("menu %s label = %q, want %q", c.id, got, c.want)
		}
	}
	printItem := viewItem(t, file, menuPrintID)
	if want := "生成临时 A4 PDF 并在系统 PDF 查看器中打开后打印"; printItem.ToolTip != want {
		t.Errorf("Print tooltip = %q, want %q", printItem.ToolTip, want)
	}

	// The mounted window shows Chinese tab strip, sidebar, status bar and
	// Settings dialog; the document state captured above is untouched.
	tr := ui.NewTester(wb.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.SetDark(false)
	tr.Frame()
	tr.Frame()
	tr.Advance(250 * time.Millisecond)
	tr.Frame()
	if _, ok := tr.AccessByRole(ui.RoleTabList, "文档"); !ok {
		t.Fatalf("Chinese tab list missing: %q", tr.Texts())
	}
	if _, ok := tr.AccessByRole(ui.RoleTab, "未命名"); !ok {
		t.Fatalf("Chinese untitled tab missing: %q", tr.Texts())
	}
	if tab, ok := tr.AccessByRole(ui.RoleTab, "a.md"); !ok || !tab.Selected {
		t.Fatalf("a.md tab selected=%v found=%v", tab.Selected, ok)
	}
	if _, ok := tr.AccessByRole(ui.RoleButton, "侧栏"); !ok {
		t.Fatalf("Chinese Sidebar button missing: %q", tr.Texts())
	}
	if _, ok := tr.AccessByRole(ui.RoleTree, "文件"); !ok {
		t.Fatalf("Chinese file tree missing: %q", tr.Texts())
	}
	if !tr.HasText("行 1，列 4") {
		t.Fatalf("Chinese status position missing: %q", tr.Texts())
	}
	if tr.HasText("Documents") || tr.HasText("Ln 1, Col 4") {
		t.Fatalf("English shell labels leaked into Chinese workbench: %q", tr.Texts())
	}

	tr.Key(ui.Cmd, ui.KeyComma)
	tr.Frame()
	tr.Frame()
	if !wb.shellWin.SettingsVisible() {
		t.Fatal("Settings did not open")
	}
	if _, ok := tr.AccessByRole(ui.RoleDialog, "设置"); !ok {
		t.Fatalf("Chinese Settings dialog missing: %q", tr.Texts())
	}
	if !tr.Focused("外观") {
		t.Fatalf("Settings did not focus 外观: %q", tr.Texts())
	}
	if lang, ok := tr.AccessByRole(ui.RolePopUpButton, "语言"); !ok || lang.Value != "简体中文" {
		t.Fatalf("语言 selector = %+v ok=%v, want 简体中文", lang, ok)
	}
	if !tr.HasText(wantSession) {
		t.Fatalf("Chinese session readout missing: %q", tr.Texts())
	}
	if err := tr.Click("关闭"); err != nil {
		t.Fatalf("click 关闭: %v", err)
	}
	tr.Frame()
	if wb.shellWin.SettingsVisible() {
		t.Fatal("关闭 did not dismiss Settings")
	}
	if !tr.Focused("Code editor") {
		t.Fatal("closing Settings did not restore editor focus")
	}

	if got := string(wb.ActiveApp().Document().Bytes()); got != rawBefore {
		t.Fatalf("language switch changed source: %q, want %q", got, rawBefore)
	}
	if got := wb.ActiveApp().Document().Version(); got != versionBefore {
		t.Fatalf("language switch changed version to %d, want %d", got, versionBefore)
	}
	if got := wb.ActiveApp().State().Selection(); got != selBefore {
		t.Fatalf("language switch moved selection to %+v, want %+v", got, selBefore)
	}
	if wb.ActiveApp().Document().Buffer().CanUndo() != undoBefore {
		t.Fatalf("language switch changed undo history: %v", wb.ActiveApp().Document().Buffer().CanUndo())
	}

	// Switching back to System resolves to English in tests (no preferred
	// language resolver installed) and persists the System choice.
	v = wb.settingsValues()
	v.Language = i18n.System
	wb.applySettingsValues(v)
	if got := wb.language(); got != i18n.English {
		t.Fatalf("System language in tests = %q, want English", got)
	}
	if got := wb.shellWin.Language(); got != i18n.English {
		t.Fatalf("window language after System = %q, want English", got)
	}
	saved, err = settings.Load(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Language != i18n.System {
		t.Fatalf("persisted language after System = %q, want %q", saved.Language, i18n.System)
	}
	if got := wb.displayTitle(wb.tabs[0]); got != "Untitled" {
		t.Fatalf("English untitled title = %q, want Untitled", got)
	}
	if sv := wb.settingsValues(); sv.Session != "2 open tab(s); 1 file-backed tab(s) reopen at next launch" {
		t.Fatalf("English session text = %q", sv.Session)
	}
	tr.Frame()
	tr.Frame()
	if _, ok := tr.AccessByRole(ui.RoleTabList, "Documents"); !ok {
		t.Fatalf("English tab list missing after switching back: %q", tr.Texts())
	}
	if _, ok := tr.AccessByRole(ui.RoleButton, "Sidebar"); !ok {
		t.Fatalf("English Sidebar button missing after switching back: %q", tr.Texts())
	}
	if !tr.HasText("Ln 1, Col 4") {
		t.Fatalf("English status position missing after switching back: %q", tr.Texts())
	}
	if got := string(wb.ActiveApp().Document().Bytes()); got != rawBefore {
		t.Fatalf("switching back changed source: %q, want %q", got, rawBefore)
	}

	// A restart loads the saved Chinese language and starts localized.
	v = wb.settingsValues()
	v.Language = i18n.Chinese
	wb.applySettingsValues(v)
	restarted, err := loadPreferences(settingsPath)
	if err != nil {
		t.Fatalf("loadPreferences restart: %v", err)
	}
	if got := restarted.Snapshot().Language; got != i18n.Chinese {
		t.Fatalf("restarted settings language = %q, want %q", got, i18n.Chinese)
	}
	wb2 := newWorkbench(restarted, nil)
	wb2.NewDocument()
	if got := wb2.language(); got != i18n.Chinese {
		t.Fatalf("restarted language = %q, want %q", got, i18n.Chinese)
	}
	if got := wb2.shellWin.Language(); got != i18n.Chinese {
		t.Fatalf("restarted window language = %q, want %q", got, i18n.Chinese)
	}
	if got := wb2.displayTitle(wb2.tabs[0]); got != "未命名" {
		t.Fatalf("restarted untitled title = %q, want 未命名", got)
	}
	if sv := wb2.settingsValues(); sv.Language != i18n.Chinese || !strings.Contains(sv.Session, "个已打开标签") {
		t.Fatalf("restarted settings snapshot = %+v", sv)
	}
	assertMenuChineseLabels(t, appMenuTemplate(menuActions{language: i18n.English}),
		appMenuTemplate(menuActions{language: wb2.language()}))
	tr2 := ui.NewTester(wb2.Mount, 900, 700)
	t.Cleanup(tr2.Close)
	tr2.SetDark(false)
	tr2.Frame()
	tr2.Frame()
	if _, ok := tr2.AccessByRole(ui.RoleTabList, "文档"); !ok {
		t.Fatalf("restarted Chinese tab list missing: %q", tr2.Texts())
	}
	if !tr2.HasText("行 1，列 1") {
		t.Fatalf("restarted Chinese status position missing: %q", tr2.Texts())
	}
	_ = editor.Selection{}
}

func TestWorkbenchSettingsLanguageSelectorPersistsAndRelabels(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	writeTestDoc(t, a, "# A\n\nbody\n")
	settingsPath := filepath.Join(dir, "settings.json")
	prefs, err := loadPreferences(settingsPath)
	if err != nil {
		t.Fatalf("loadPreferences: %v", err)
	}
	wb := newWorkbench(prefs, nil)
	if err := wb.OpenFile(a); err != nil {
		t.Fatal(err)
	}
	tr := ui.NewTester(wb.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.SetDark(false)
	tr.Frame()
	tr.Frame()
	if got := wb.language(); got != i18n.English {
		t.Fatalf("default language = %q, want English", got)
	}
	rawBefore := wb.ActiveApp().Document().Buffer().String()

	tr.Key(ui.Cmd, ui.KeyComma)
	tr.Frame()
	tr.Frame()
	if !wb.shellWin.SettingsVisible() {
		t.Fatal("Settings did not open")
	}
	if _, ok := tr.AccessByRole(ui.RoleDialog, "Settings"); !ok {
		t.Fatalf("English Settings dialog missing: %q", tr.Texts())
	}
	if lang, ok := tr.AccessByRole(ui.RolePopUpButton, "Language"); !ok || lang.Value != "Follow System" {
		t.Fatalf("Language selector = %+v ok=%v, want Follow System", lang, ok)
	}

	// Tab to Language, open the selector and choose Chinese (the third option).
	reached := false
	for i := 0; i < 30; i++ {
		if tr.Focused("Language") {
			reached = true
			break
		}
		tr.Key(0, ui.KeyTab)
		tr.Frame()
	}
	if !reached {
		t.Fatalf("Tab did not reach Language: %q", tr.Texts())
	}
	tr.Key(0, ui.KeyDown)
	tr.Frame()
	tr.Key(0, ui.KeyDown)
	tr.Frame()
	tr.Key(0, ui.KeyDown)
	tr.Frame()
	tr.Key(0, ui.KeyEnter)
	tr.Frame()
	tr.Frame()

	if got := wb.language(); got != i18n.Chinese {
		t.Fatalf("language after selector choice = %q, want %q", got, i18n.Chinese)
	}
	saved, err := settings.Load(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Language != i18n.Chinese {
		t.Fatalf("persisted language = %q, want %q", saved.Language, i18n.Chinese)
	}
	if _, ok := tr.AccessByRole(ui.RoleDialog, "设置"); !ok {
		t.Fatalf("Settings dialog did not relabel in Chinese: %q", tr.Texts())
	}
	if lang, ok := tr.AccessByRole(ui.RolePopUpButton, "语言"); !ok || lang.Value != "简体中文" {
		t.Fatalf("语言 selector after choice = %+v ok=%v, want 简体中文", lang, ok)
	}
	if !tr.HasText("跟随系统语言，或选择一种语言。") {
		t.Fatalf("Chinese Settings description missing: %q", tr.Texts())
	}
	if !wb.shellWin.SettingsVisible() {
		t.Fatal("language change closed Settings")
	}
	if got := wb.ActiveApp().Preferences().Language; got != i18n.Chinese {
		t.Fatalf("active app language preference = %q, want %q", got, i18n.Chinese)
	}
	if got := wb.ActiveApp().Document().Buffer().String(); got != rawBefore {
		t.Fatalf("language selector edited source: %q, want %q", got, rawBefore)
	}

	// Choose English back from the Chinese dialog: options are Follow System,
	// English, 简体中文 with Chinese selected; opening and moving up reaches
	// English.
	if !tr.Focused("语言") {
		t.Fatalf("language switch did not keep focus on 语言: %q", tr.Texts())
	}
	reached = false
	for i := 0; i < 30; i++ {
		if tr.Focused("语言") {
			reached = true
			break
		}
		tr.Key(0, ui.KeyTab)
		tr.Frame()
	}
	if !reached {
		t.Fatalf("Tab did not reach 语言: %q", tr.Texts())
	}
	tr.Key(0, ui.KeyDown)
	tr.Frame()
	tr.Key(0, ui.KeyUp)
	tr.Frame()
	tr.Key(0, ui.KeyEnter)
	tr.Frame()
	tr.Frame()
	if got := wb.language(); got != i18n.English {
		t.Fatalf("language after selecting English = %q, want English", got)
	}
	saved, err = settings.Load(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Language != i18n.English {
		t.Fatalf("persisted language after English = %q, want %q", saved.Language, i18n.English)
	}
	if _, ok := tr.AccessByRole(ui.RoleDialog, "Settings"); !ok {
		t.Fatalf("Settings dialog did not relabel in English: %q", tr.Texts())
	}
	if lang, ok := tr.AccessByRole(ui.RolePopUpButton, "Language"); !ok || lang.Value != "English" {
		t.Fatalf("Language selector after English = %+v ok=%v, want English", lang, ok)
	}
	if err := tr.Click("Close"); err != nil {
		t.Fatalf("click Close: %v", err)
	}
	tr.Frame()
	if wb.shellWin.SettingsVisible() {
		t.Fatal("Close did not dismiss Settings")
	}
	if !tr.Focused("Code editor") {
		t.Fatal("closing Settings did not restore editor focus")
	}
	if got := wb.ActiveApp().Document().Buffer().String(); got != rawBefore {
		t.Fatalf("English switch edited source: %q, want %q", got, rawBefore)
	}
}
