package shell

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/i18n"
)

func i18nAccessDump(tr *ui.Tester) string {
	var b strings.Builder
	for _, n := range tr.AccessAll() {
		if n.Name == "" {
			continue
		}
		fmt.Fprintf(&b, "%v:%q ", n.Role, n.Name)
	}
	return b.String()
}

func requireAccessButton(t *testing.T, tr *ui.Tester, name string) {
	t.Helper()
	if _, ok := tr.AccessByRole(ui.RoleButton, name); !ok {
		t.Fatalf("button %q missing; access: %s", name, i18nAccessDump(tr))
	}
}

func requireAccessText(t *testing.T, tr *ui.Tester, role ui.AccessRole, name string) ui.AccessInfo {
	t.Helper()
	a, ok := tr.AccessByRole(role, name)
	if !ok {
		t.Fatalf("%v %q missing; access: %s", role, name, i18nAccessDump(tr))
	}
	return a
}

func TestChineseWindowLabelsAndLiveLanguageSwitch(t *testing.T) {
	const src = "# 标题 Title\n\n正文 body\n\n## 第二节\n"
	app := New(document.New("note.md", src))
	app.SetViewReusable(true)
	// Give the buffer an unsaved edit and undo history so the test can prove
	// a language switch never touches source, selection or history.
	body := strings.Index(src, "body")
	app.Document().Replace(body, body+4, "BODY")
	app.State().Select(1, 3)
	app.Apply()
	app.SetPreferences(Preferences{
		Language: i18n.Chinese, Zoom: 1, FontSize: 16, Theme: ThemeSystem,
		SidebarVisible: true, SidebarTab: SidebarTabOutline,
	})

	win := NewDocumentWindow(nil, nil, nil)
	win.Register(1, app)
	win.SetTabs([]TabInfo{{ID: 1, Title: "note.md"}}, 1)
	win.SetLanguage(i18n.Chinese)
	values := SettingsValues{
		FontSize: 16, Theme: ThemeSystem, Language: i18n.Chinese, Zoom: 1,
		SidebarVisible: true, SidebarTab: SidebarTabOutline,
		Workspace: "/tmp/workspace",
		Session:   "2 个已打开标签；1 个文件标签将在下次启动时恢复",
	}
	win.SetSettings(func() SettingsValues { return values }, func(v SettingsValues) { values = v })

	tr := ui.NewTester(win.Mount, 900, 650)
	defer tr.Close()
	tr.SetDark(false)
	tr.Frame()
	tr.Frame()

	if got := win.Language(); got != i18n.Chinese {
		t.Fatalf("Window.Language() = %q, want %q", got, i18n.Chinese)
	}
	requireAccessText(t, tr, ui.RoleTabList, "文档")
	for _, name := range []string{"显示 note.md", "关闭 note.md", "所有标签"} {
		if _, ok := tr.Find(name); !ok {
			t.Fatalf("localized tab control %q missing; access: %s", name, i18nAccessDump(tr))
		}
	}
	for _, name := range []string{"新建标签", "侧栏"} {
		requireAccessButton(t, tr, name)
	}
	requireAccessText(t, tr, ui.RoleTabList, "侧栏")
	for _, name := range []string{"大纲", "文件"} {
		requireAccessText(t, tr, ui.RoleTab, name)
	}
	requireAccessText(t, tr, ui.RoleTree, "大纲")
	if !tr.HasText("行 1，列 4") {
		t.Fatalf("Chinese status position missing: %q", tr.Texts())
	}
	if tr.HasText("Ln 1, Col 4") || tr.HasText("Documents") {
		t.Fatalf("English shell labels leaked into Chinese UI: %q", tr.Texts())
	}

	// Open Settings: every control, description and read-only context is Chinese.
	tr.Key(ui.Cmd, ui.KeyComma)
	tr.Frame()
	tr.Frame()
	if !win.SettingsVisible() {
		t.Fatal("Cmd/Ctrl+, did not open Settings")
	}
	requireAccessText(t, tr, ui.RoleDialog, "设置")
	if !tr.Focused("外观") {
		t.Fatalf("Settings did not focus 外观: %s", i18nAccessDump(tr))
	}
	if a := requireAccessText(t, tr, ui.RolePopUpButton, "外观"); a.Value != "跟随系统" {
		t.Fatalf("外观 value = %q, want 跟随系统", a.Value)
	}
	if a := requireAccessText(t, tr, ui.RoleTextField, "正文字号"); a.Value != "16" {
		t.Fatalf("正文字号 value = %q, want 16", a.Value)
	}
	if a := requireAccessText(t, tr, ui.RoleTextField, "缩放"); a.Value != "1" {
		t.Fatalf("缩放 value = %q, want 1", a.Value)
	}
	if a := requireAccessText(t, tr, ui.RoleSwitch, "显示侧栏"); !a.Checked {
		t.Fatal("显示侧栏 switch not checked")
	}
	if a := requireAccessText(t, tr, ui.RolePopUpButton, "语言"); a.Value != "简体中文" {
		t.Fatalf("语言 value = %q, want 简体中文", a.Value)
	}
	for _, name := range []string{"减小正文字号", "增大正文字号", "减小缩放", "增大缩放", "关闭"} {
		requireAccessButton(t, tr, name)
	}
	for _, text := range []string{
		"设置", "外观", "正文字号", "缩放", "侧栏", "工作区", "会话", "语言",
		"跟随系统，或选择浅色、深色或编码主题。",
		"10 到 32 DIP；标题、行内样式、代码、表格、公式和图片会随之缩放。",
		"0.5 到 3.0；1 为实际大小。",
		"显示或隐藏大纲与文件侧栏。",
		"跟随系统语言，或选择一种语言。",
		"/tmp/workspace",
		"2 个已打开标签；1 个文件标签将在下次启动时恢复",
	} {
		if !tr.HasText(text) {
			t.Fatalf("Chinese Settings text %q missing: %q", text, tr.Texts())
		}
	}
	if tr.HasText("Appearance") || tr.HasText("Close") {
		t.Fatalf("English Settings labels leaked into Chinese dialog: %q", tr.Texts())
	}

	rawBefore := string(app.Document().Bytes())
	versionBefore := app.Document().Version()
	selBefore := app.State().Selection()
	undoBefore := app.Document().Buffer().CanUndo()
	modifiedBefore := app.Document().Buffer().Modified()

	// Switch to English live while Settings is open: window, shell, active
	// view and Settings rebuild in English without touching the document.
	win.SetLanguage(i18n.English)
	tr.Frame()
	tr.Frame()
	if got := win.Language(); got != i18n.English {
		t.Fatalf("Window.Language() after switch = %q, want English", got)
	}
	requireAccessText(t, tr, ui.RoleDialog, "Settings")
	for _, name := range []string{"Appearance", "Body font size", "Zoom", "Show sidebar", "Language", "Close"} {
		if name == "Close" {
			requireAccessButton(t, tr, name)
			continue
		}
		if _, ok := tr.AccessByRole(ui.RolePopUpButton, name); ok {
			continue
		}
		if _, ok := tr.AccessByRole(ui.RoleTextField, name); ok {
			continue
		}
		if _, ok := tr.AccessByRole(ui.RoleSwitch, name); ok {
			continue
		}
		t.Fatalf("English Settings control %q missing; access: %s", name, i18nAccessDump(tr))
	}
	if !tr.HasText("Follow the desktop language, or choose one.") {
		t.Fatalf("English Settings description missing: %q", tr.Texts())
	}

	if got := string(app.Document().Bytes()); got != rawBefore {
		t.Fatalf("language switch changed source: %q, want %q", got, rawBefore)
	}
	if got := app.Document().Version(); got != versionBefore {
		t.Fatalf("language switch changed version to %d, want %d", got, versionBefore)
	}
	if got := app.State().Selection(); got != selBefore {
		t.Fatalf("language switch moved selection to %+v, want %+v", got, selBefore)
	}
	if app.Document().Buffer().CanUndo() != undoBefore || app.Document().Buffer().Modified() != modifiedBefore {
		t.Fatalf("language switch changed undo/dirty: undo=%v modified=%v",
			app.Document().Buffer().CanUndo(), app.Document().Buffer().Modified())
	}

	// Closing Settings reveals the main window in English.
	if err := tr.Click("Close"); err != nil {
		t.Fatalf("click Close: %v", err)
	}
	tr.Frame()
	if win.SettingsVisible() {
		t.Fatal("Close did not dismiss Settings")
	}
	if !tr.Focused("Code editor") {
		t.Fatalf("closing Settings did not restore editor focus: %s", i18nAccessDump(tr))
	}
	requireAccessText(t, tr, ui.RoleTabList, "Documents")
	requireAccessButton(t, tr, "Sidebar")
	if !tr.HasText("Ln 1, Col 4") {
		t.Fatalf("English status position missing: %q", tr.Texts())
	}
	if tr.HasText("文档") || tr.HasText("行 1，列 4") {
		t.Fatalf("Chinese shell labels leaked after switching to English: %q", tr.Texts())
	}

	// Reopen Settings in English, switch back to Chinese while it is open,
	// then close it and confirm the main window and focus follow.
	tr.Key(ui.Cmd, ui.KeyComma)
	tr.Frame()
	requireAccessText(t, tr, ui.RoleDialog, "Settings")
	win.SetLanguage(i18n.Chinese)
	tr.Frame()
	tr.Frame()
	requireAccessText(t, tr, ui.RoleDialog, "设置")
	if !tr.HasText("跟随系统语言，或选择一种语言。") {
		t.Fatalf("Chinese Settings description missing after switching back: %q", tr.Texts())
	}
	if err := tr.Click("关闭"); err != nil {
		t.Fatalf("click 关闭: %v", err)
	}
	tr.Frame()
	if win.SettingsVisible() {
		t.Fatal("关闭 did not dismiss Settings")
	}
	if !tr.Focused("Code editor") {
		t.Fatalf("closing Settings did not restore editor focus: %s", i18nAccessDump(tr))
	}
	requireAccessText(t, tr, ui.RoleTabList, "文档")
	requireAccessButton(t, tr, "侧栏")
	if !tr.HasText("行 1，列 4") {
		t.Fatalf("Chinese status position missing after switching back: %q", tr.Texts())
	}
	if got := string(app.Document().Bytes()); got != rawBefore {
		t.Fatalf("closing Settings changed source: %q, want %q", got, rawBefore)
	}
}

func TestChineseAppPreferencesAndControls(t *testing.T) {
	app := New(document.New("note.md", "# 标题\n\n正文\n"))
	app.SetPreferences(Preferences{
		Language: i18n.Chinese, Zoom: 1, FontSize: 16, Theme: ThemeSystem,
		SidebarVisible: true, SidebarTab: SidebarTabOutline,
	})
	if got := app.Preferences().Language; got != i18n.Chinese {
		t.Fatalf("Preferences().Language = %q, want %q", got, i18n.Chinese)
	}
	if got := app.t("Settings"); got != "设置" {
		t.Fatalf("app.t(Settings) = %q, want 设置", got)
	}
	if got := app.tf("Ln %d, Col %d", 1, 2); got != "行 1，列 2" {
		t.Fatalf("app.tf(Ln) = %q, want 行 1，列 2", got)
	}

	tr := ui.NewTester(app.Mount, 900, 650)
	defer tr.Close()
	tr.SetDark(false)
	tr.Frame()
	tr.Frame()
	requireAccessButton(t, tr, "侧栏")
	requireAccessText(t, tr, ui.RoleTabList, "侧栏")
	for _, name := range []string{"大纲", "文件"} {
		requireAccessText(t, tr, ui.RoleTab, name)
	}
	requireAccessText(t, tr, ui.RoleTree, "大纲")
	if !tr.HasText("行 1，列 1") {
		t.Fatalf("Chinese status position missing: %q", tr.Texts())
	}
	if tr.HasText("Sidebar") || tr.HasText("Ln 1, Col 1") {
		t.Fatalf("English shell labels leaked into Chinese app: %q", tr.Texts())
	}

	// Regional/legacy spellings normalize to the stored choices.
	app.SetPreferences(Preferences{Language: "zh_CN", Zoom: 1, FontSize: 16, Theme: ThemeSystem})
	if got := app.Preferences().Language; got != i18n.Chinese {
		t.Fatalf("zh_CN normalized to %q, want %q", got, i18n.Chinese)
	}
	app.SetPreferences(Preferences{Language: "en_US", Zoom: 1, FontSize: 16, Theme: ThemeSystem})
	if got := app.Preferences().Language; got != i18n.English {
		t.Fatalf("en_US normalized to %q, want %q", got, i18n.English)
	}
	if got := app.t("Settings"); got != "Settings" {
		t.Fatalf("app.t(Settings) after English = %q", got)
	}
}

func TestSettingsLanguageSelectorAppliesAndRebuildsDialog(t *testing.T) {
	const src = "# T\n\nbody\n"
	app := New(document.New("t.md", src))
	app.SetViewReusable(true)
	win := NewDocumentWindow(nil, nil, nil)
	win.Register(1, app)
	win.SetTabs([]TabInfo{{ID: 1, Title: "t.md"}}, 1)
	values := SettingsValues{FontSize: 16, Theme: ThemeSystem, Language: i18n.System, Zoom: 1, SidebarTab: SidebarTabOutline}
	var applied []SettingsValues
	win.SetSettings(func() SettingsValues { return values }, func(v SettingsValues) {
		values = v
		applied = append(applied, v)
		app.SetPreferences(Preferences{
			Workspace: v.Workspace, SidebarVisible: v.SidebarVisible, SidebarTab: v.SidebarTab,
			Zoom: v.Zoom, FontSize: v.FontSize, Theme: v.Theme, Language: v.Language,
		})
		win.SetLanguage(i18n.Resolve(v.Language))
	})
	tr := ui.NewTester(win.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.SetDark(false)
	tr.Frame()
	tr.Frame()
	if got := win.Language(); got != i18n.English {
		t.Fatalf("default System language = %q, want English in tests", got)
	}
	win.OpenSettings()
	tr.Frame()
	tr.Frame()
	requireAccessText(t, tr, ui.RoleDialog, "Settings")
	if a := requireAccessText(t, tr, ui.RolePopUpButton, "Language"); a.Value != "Follow System" {
		t.Fatalf("Language selector value = %q, want Follow System", a.Value)
	}

	// Tab through the form to the Language selector, then choose Chinese
	// (options: Follow System, English, 简体中文).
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
		t.Fatalf("Tab did not reach Language: %s", i18nAccessDump(tr))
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
	if len(applied) == 0 || applied[len(applied)-1].Language != i18n.Chinese {
		t.Fatalf("language selector apply = %+v, want Language %q", applied, i18n.Chinese)
	}
	if got := win.Language(); got != i18n.Chinese {
		t.Fatalf("Window.Language() after selector = %q, want %q", got, i18n.Chinese)
	}
	if got := app.Preferences().Language; got != i18n.Chinese {
		t.Fatalf("app Preferences().Language = %q, want %q", got, i18n.Chinese)
	}
	requireAccessText(t, tr, ui.RoleDialog, "设置")
	if a := requireAccessText(t, tr, ui.RolePopUpButton, "语言"); a.Value != "简体中文" {
		t.Fatalf("语言 selector value = %q, want 简体中文", a.Value)
	}
	if !tr.HasText("跟随系统语言，或选择一种语言。") {
		t.Fatalf("Chinese Settings description missing: %q", tr.Texts())
	}
	if !win.SettingsVisible() {
		t.Fatal("changing language closed Settings")
	}
	if got := app.Document().Buffer().String(); got != src {
		t.Fatalf("language selector edited source: %q, want %q", got, src)
	}
}

func TestQuickOpenLanguageChangeRelabelsAndRestoresFocus(t *testing.T) {
	app := New(document.New("note.md", "# 标题\n\nbody\n"))
	app.SetViewReusable(true)
	win := NewDocumentWindow(nil, nil, nil)
	win.Register(1, app)
	win.SetTabs([]TabInfo{{ID: 1, Title: "note.md"}}, 1)
	win.SetQuickOpen(func() []QuickOpenItem {
		return []QuickOpenItem{{ID: "tab:1", Title: "note.md", Detail: "Open tab — /tmp/note.md"}}
	}, func(string) {})
	win.SetDocumentCommands(DocumentCommands{QuickOpen: win.OpenQuickOpen})
	tr := ui.NewTester(win.Mount, 900, 650)
	defer tr.Close()
	tr.SetDark(false)
	tr.Frame()
	tr.Frame()

	tr.Key(ui.Cmd, ui.KeyP)
	tr.Frame()
	tr.Frame()
	if !win.QuickOpenVisible() {
		t.Fatalf("Quick Open did not open: %q", tr.Texts())
	}
	requireAccessText(t, tr, ui.RoleDialog, "Quick Open")
	requireAccessText(t, tr, ui.RoleComboBox, "Quick Open")

	win.SetLanguage(i18n.Chinese)
	tr.Frame()
	tr.Frame()
	if !win.QuickOpenVisible() {
		t.Fatal("language change closed Quick Open")
	}
	requireAccessText(t, tr, ui.RoleDialog, "快速打开")
	requireAccessText(t, tr, ui.RoleComboBox, "快速打开")
	if tr.HasText("Quick Open") {
		t.Fatalf("English Quick Open label leaked: %q", tr.Texts())
	}
	tr.Key(0, ui.KeyEscape)
	tr.Frame()
	if win.QuickOpenVisible() {
		t.Fatal("Escape did not close Quick Open")
	}
	if !tr.Focused("Code editor") {
		t.Fatalf("closing Quick Open after a language change did not restore editor focus: %s", i18nAccessDump(tr))
	}

	// Reopening in Chinese keeps the Chinese label and focus restore.
	tr.Key(ui.Cmd, ui.KeyP)
	tr.Frame()
	tr.Frame()
	requireAccessText(t, tr, ui.RoleDialog, "快速打开")
	tr.Key(0, ui.KeyEscape)
	tr.Frame()
	if !tr.Focused("Code editor") {
		t.Fatalf("closing Quick Open in Chinese did not restore editor focus: %s", i18nAccessDump(tr))
	}
	if got := app.Document().Buffer().String(); got != "# 标题\n\nbody\n" {
		t.Fatalf("Quick Open language change edited source: %q", got)
	}
}
