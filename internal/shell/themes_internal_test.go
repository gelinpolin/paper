package shell

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/document"
	apptheme "github.com/gelinpolin/paper/internal/theme"
)

func TestNamedThemesHaveCompleteSpecs(t *testing.T) {
	named := 0
	for _, id := range apptheme.All() {
		if !apptheme.IsNamed(id) {
			continue
		}
		named++
		spec := themeSpecs[id]
		if spec == nil {
			t.Fatalf("named theme %q has no themeSpec", id)
		}
		if spec.id != id {
			t.Fatalf("themeSpec id = %q, want %q", spec.id, id)
		}
		if spec.dark != apptheme.IsDarkNamed(id) {
			t.Fatalf("theme %q dark = %v, want %v", id, spec.dark, apptheme.IsDarkNamed(id))
		}
		if !spec.palette.Background.IsSet() || !spec.palette.Text.IsSet() ||
			!spec.palette.Surface.IsSet() || !spec.palette.Border.IsSet() ||
			!spec.palette.Accent.IsSet() || !spec.link.IsSet() || !spec.code.IsSet() {
			t.Fatalf("theme %q has unset palette/semantic colors", id)
		}
		app := New(document.New("t.md", ""))
		app.SetTheme(id)
		if got := app.Theme(); got != id {
			t.Fatalf("app.Theme() = %q, want %q", got, id)
		}
		if got := app.ThemeDark(); got != spec.dark {
			t.Fatalf("theme %q ThemeDark() before mount = %v, want %v", id, got, spec.dark)
		}
		if got := app.linkColor(); got != spec.link {
			t.Fatalf("theme %q linkColor = %+v, want %+v", id, got, spec.link)
		}
		for _, tc := range []struct {
			kind string
			slot int
		}{
			{"note", alertNote}, {"tip", alertTip}, {"important", alertImportant},
			{"warning", alertWarning}, {"caution", alertCaution},
		} {
			if got := app.alertAccent(tc.kind); got != spec.alerts[tc.slot] {
				t.Fatalf("theme %q alert %q = %+v, want %+v", id, tc.kind, got, spec.alerts[tc.slot])
			}
		}
		th := app.editorTheme()
		if th == nil {
			t.Fatalf("theme %q editorTheme is nil", id)
		}
		if got := th.Tokens[editor.TokenKeyword].Color; got != spec.syntax.keyword {
			t.Fatalf("theme %q keyword token = %+v, want %+v", id, got, spec.syntax.keyword)
		}
		if got := th.Tokens[editor.TokenType].Color; got != spec.syntax.typ {
			t.Fatalf("theme %q type token = %+v, want %+v", id, got, spec.syntax.typ)
		}
		if got := th.Tokens[editor.TokenFunction].Color; got != spec.syntax.function {
			t.Fatalf("theme %q function token = %+v, want %+v", id, got, spec.syntax.function)
		}
		if got := th.Tokens[editor.TokenProperty].Color; got != spec.syntax.property {
			t.Fatalf("theme %q property token = %+v, want %+v", id, got, spec.syntax.property)
		}
		if got := th.Tokens[editor.TokenRegexp].Color; got != spec.syntax.regexp {
			t.Fatalf("theme %q regexp token = %+v, want %+v", id, got, spec.syntax.regexp)
		}
		if got := th.Tokens[editor.TokenComment].Color; got != spec.syntax.comment {
			t.Fatalf("theme %q comment token = %+v, want %+v", id, got, spec.syntax.comment)
		}
		if got := th.Tokens[editor.TokenDeleted].Color; got != spec.syntax.deleted {
			t.Fatalf("theme %q deleted token = %+v, want %+v", id, got, spec.syntax.deleted)
		}
		if got := th.Tokens[editor.TokenCode].Color; got != spec.code {
			t.Fatalf("theme %q code token = %+v, want %+v", id, got, spec.code)
		}
		if got := th.Tokens[editor.TokenHeading].Color; got != spec.link {
			t.Fatalf("theme %q heading/link token = %+v, want %+v", id, got, spec.link)
		}
	}
	if want := len(apptheme.All()) - 3; named != want {
		t.Fatalf("named theme specs = %d, want %d", named, want)
	}
	for id := range themeSpecs {
		if !apptheme.IsNamed(id) {
			t.Fatalf("themeSpecs contains non-named theme %q", id)
		}
	}
}

func themeLuminance(c s.Color) float64 {
	lin := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= 0.04045 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(c.R) + 0.7152*lin(c.G) + 0.0722*lin(c.B)
}

func themeContrast(a, b s.Color) float64 {
	x, y := themeLuminance(a), themeLuminance(b)
	if x < y {
		x, y = y, x
	}
	return (x + 0.05) / (y + 0.05)
}

func TestNamedThemesKeepReadableContrast(t *testing.T) {
	for id, spec := range themeSpecs {
		bg := spec.palette.Background
		if got := themeContrast(spec.palette.Text, bg); got < 4.5 {
			t.Errorf("theme %q text contrast = %.2f, want >= 4.5", id, got)
		}
		if got := themeContrast(spec.palette.TextMuted, bg); got < 4.0 {
			t.Errorf("theme %q muted contrast = %.2f, want >= 4.0", id, got)
		}
	}
}

func TestNamedThemeAppliesLiveAndPreservesSource(t *testing.T) {
	const src = "# Title\n\n[link](https://example.com) and `code`\n\n> [!TIP]\n> tip\n\n```go\nfunc f() { return 1 }\n```\n"
	doc := document.New("t.md", src)
	app := New(doc)
	tr := ui.NewTester(app.Mount, 900, 700)
	defer tr.Close()
	tr.SetDark(false)
	tr.Frame()
	tr.Frame()
	if app.activeTheme() != nil {
		t.Fatal("system preference unexpectedly selected a named theme")
	}
	app.State().Select(1, 4)
	app.Apply()
	tr.Frame()
	srcBefore := app.Document().Buffer().String()
	versionBefore := app.Document().Buffer().Version()
	selBefore := app.State().Selection()

	spec := themeSpecs[ThemeOneDark]
	app.SetTheme(ThemeOneDark)
	tr.Frame()
	tr.Frame()
	if got := app.Theme(); got != ThemeOneDark {
		t.Fatalf("Theme() = %q, want %q", got, ThemeOneDark)
	}
	if !app.ThemeDark() {
		t.Fatal("One Dark did not report dark")
	}
	if got := app.ctx.Theme().Background; got != spec.palette.Background {
		t.Fatalf("window background = %+v, want %+v", got, spec.palette.Background)
	}
	if got := app.linkColor(); got != spec.link {
		t.Fatalf("linkColor = %+v, want %+v", got, spec.link)
	}
	if got := app.State().Theme.Tokens[editor.TokenKeyword].Color; got != spec.syntax.keyword {
		t.Fatalf("mounted editor keyword token = %+v, want %+v", got, spec.syntax.keyword)
	}
	if got := app.State().Theme.Tokens[editor.TokenCode].Color; got != spec.code {
		t.Fatalf("mounted editor code token = %+v, want %+v", got, spec.code)
	}

	// A light named theme switches the palette and dark flag live, then System
	// returns to following the desktop appearance.
	light := themeSpecs[ThemeSolarizedLight]
	app.SetTheme(ThemeSolarizedLight)
	tr.Frame()
	if app.ThemeDark() {
		t.Fatal("Solarized Light reported dark")
	}
	if got := app.ctx.Theme().Background; got != light.palette.Background {
		t.Fatalf("Solarized Light background = %+v, want %+v", got, light.palette.Background)
	}
	app.SetTheme(ThemeSystem)
	tr.Frame()
	if app.activeTheme() != nil {
		t.Fatal("System still had a named theme after switching back")
	}
	tr.SetDark(true)
	tr.Frame()
	if !app.ThemeDark() {
		t.Fatal("System did not follow dark desktop after leaving a named theme")
	}
	tr.SetDark(false)
	tr.Frame()

	if got := app.Document().Buffer().String(); got != srcBefore {
		t.Fatalf("theme changes rewrote source: %q", got)
	}
	if got := app.Document().Buffer().Version(); got != versionBefore {
		t.Fatalf("theme changes changed version to %d, want %d", got, versionBefore)
	}
	if got := app.State().Selection(); got != selBefore {
		t.Fatalf("theme changes moved selection to %+v, want %+v", got, selBefore)
	}
	if app.Document().Buffer().Modified() || app.Document().Buffer().CanUndo() {
		t.Fatal("theme changes modified the document or undo history")
	}
}

func TestSettingsShowsNamedTheme(t *testing.T) {
	h, tr := newSettingsTestWindow(t, SettingsValues{
		FontSize: 16, Theme: ThemeCatppuccinMocha, Zoom: 1, SidebarTab: SidebarTabOutline,
	})
	h.win.OpenSettings()
	tr.Frame()
	tr.Frame()
	if got := accessNode(t, tr, ui.RolePopUpButton, "Appearance").Value; got != "Catppuccin Mocha" {
		t.Fatalf("appearance shows %q, want Catppuccin Mocha", got)
	}
}

func TestThemeDisplayNames(t *testing.T) {
	want := map[string]string{
		ThemeSystem: "System", ThemeLight: "Light", ThemeDark: "Dark",
		ThemeGitHubLight: "GitHub Light", ThemeGitHubDark: "GitHub Dark",
		ThemeOneDark: "One Dark", ThemeDracula: "Dracula", ThemeNord: "Nord",
		ThemeSolarizedLight: "Solarized Light", ThemeSolarizedDark: "Solarized Dark",
		ThemeMonokai: "Monokai", ThemeTokyoNight: "Tokyo Night",
		ThemeCatppuccinMocha: "Catppuccin Mocha",
	}
	for id, label := range want {
		if got := themeDisplayName(id); got != label {
			t.Errorf("themeDisplayName(%q) = %q, want %q", id, got, label)
		}
		if got := settingsThemeName(id); got != label {
			t.Errorf("settingsThemeName(%q) = %q, want %q", id, got, label)
		}
	}
}
