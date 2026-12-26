package main

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/settings"
	"github.com/gelinpolin/paper/internal/shell"
)

const readmeWelcome = "# Paper\n\n" +
	"**Native Markdown, without the web stack.** Paper keeps the Markdown source as the single source of truth while rendering a source-first live preview with native controls.\n\n" +
	"> [!TIP]\n> Every preview element is derived from the Markdown buffer — nothing is silently rewritten.\n\n" +
	"## Why Paper?\n\n" +
	"- [x] Native Go + MyGo UI — no WebView, no Electron\n" +
	"- [x] Source-first editing with exact line endings\n" +
	"- [ ] Add your next feature here\n\n" +
	"| Feature | What it means |\n| --- | --- |\n" +
	"| Live Preview | Syntax appears only where you edit |\n" +
	"| Tables | Edit cells directly in place |\n" +
	"| Math & Mermaid | Native rendering inside the document |\n\n" +
	"```go\nfunc main() {\n    fmt.Println(\"Hello, Markdown\")\n}\n```\n\n" +
	"## Everything in one buffer\n\n" +
	"Headings, quotes, lists, tables, code, links, images, HTML/CSS, math and Mermaid all stay ordinary Markdown.\n"

const readmeNotes = "# Architecture notes\n\n" +
	"- Markdown source is authoritative.\n" +
	"- Projection, layout and rendered widgets are derived state.\n" +
	"- Every formatting command edits the source buffer.\n"

const readmeChangelog = "# Changelog\n\n" +
	"## 0.1.0\n\n" +
	"- Native desktop editor for Linux, macOS and Windows.\n" +
	"- Tabs, workspace tree, outline, settings and localization.\n"

func writeReadmeScreenshot(t *testing.T, tr *ui.Tester, name string) {
	t.Helper()
	dir := filepath.Join("docs", "images")
	f, err := os.CreateTemp(dir, "."+name+"-*.png")
	if err != nil {
		t.Fatal(err)
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if err := png.Encode(f, tr.Image()); err != nil {
		f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(tmp, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(tmp, filepath.Join(dir, name)); err != nil {
		t.Fatal(err)
	}
}

func readmeWorkbench(t *testing.T, sidebarTab, theme string) (*appWorkbench, *ui.Tester) {
	t.Helper()
	ws := filepath.Join(t.TempDir(), "paper-demo")
	writeTestDoc(t, filepath.Join(ws, "welcome.md"), readmeWelcome)
	writeTestDoc(t, filepath.Join(ws, "architecture.md"), readmeNotes)
	writeTestDoc(t, filepath.Join(ws, "changelog.md"), readmeChangelog)
	writeTestDoc(t, filepath.Join(ws, "markdown-cheatsheet.md"), "# Markdown cheatsheet\n\n"+
		"**Bold**, *italic*, ~~strike~~, `code`, [link](https://example.com).\n")
	writeTestDoc(t, filepath.Join(ws, "roadmap.md"), "# Roadmap\n\n- More native workspace features.\n")

	prefs, err := loadPreferences(filepath.Join(t.TempDir(), "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := prefs.Modify(func(v *settings.Values) {
		v.Workspace = ws
		v.SidebarVisible = true
		v.SidebarTab = sidebarTab
		v.SidebarWidth = 220
		v.FontSize = 16
		v.Theme = theme
		v.Language = "en"
		v.Zoom = 1
	}); err != nil {
		t.Fatal(err)
	}
	wb := newWorkbench(prefs, nil)
	for _, name := range []string{"changelog.md", "architecture.md", "welcome.md"} {
		if err := wb.OpenFile(filepath.Join(ws, name)); err != nil {
			t.Fatal(err)
		}
	}
	tr := ui.NewTester(wb.Mount, 1180, 760)
	t.Cleanup(tr.Close)
	tr.SetDark(theme == settings.ThemeDark)
	tr.Frame()
	tr.Frame()
	tr.Frame()
	return wb, tr
}

// TestReadmeScreenshots regenerates the curated screenshots used by the
// public README when PAPER_SCREENSHOT=1. Ordinary runs write nothing.
func TestReadmeScreenshots(t *testing.T) {
	if os.Getenv("PAPER_SCREENSHOT") != "1" {
		t.Skip("set PAPER_SCREENSHOT=1 to write docs/images/readme-*.png")
	}
	wb, tr := readmeWorkbench(t, "outline", settings.ThemeLight)
	_ = wb
	writeReadmeScreenshot(t, tr, "readme-editor.png")

	_, files := readmeWorkbench(t, "files", settings.ThemeLight)
	writeReadmeScreenshot(t, files, "readme-workspace.png")

	settingsWB, settingsTr := readmeWorkbench(t, "outline", settings.ThemeLight)
	// Show a stable, neutral workspace path in the public screenshot instead
	// of the test's temporary directory.
	settingsWB.shellWin.SetSettings(func() shell.SettingsValues {
		v := settingsWB.settingsValues()
		v.Workspace = "~/Documents/paper-demo"
		return v
	}, settingsWB.applySettingsValues)
	settingsTr.Key(ui.Cmd, ui.KeyComma)
	settingsTr.Frame()
	settingsTr.Frame()
	writeReadmeScreenshot(t, settingsTr, "readme-settings.png")

	_, dark := readmeWorkbench(t, "outline", settings.ThemeDark)
	writeReadmeScreenshot(t, dark, "readme-dark.png")
}
