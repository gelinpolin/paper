package shell

import (
	"math"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/document"
	mathpkg "github.com/gelinpolin/paper/internal/math"
	"github.com/gelinpolin/paper/internal/projection"
)

func TestFontSizePreferenceScalesDerivedTypographyLive(t *testing.T) {
	src := "# 标题 Heading\n\n## Sub\n\nBody **粗体** `code` 中文\n\n| A | B |\n| --- | --- |\n| x | y |\n\n![a fairly long alt text](missing.png)\n"
	doc := document.New("t.md", src)
	app := New(doc)
	tr := ui.NewTester(app.Mount, 900, 700)
	defer tr.Close()
	tr.Frame()
	tr.Frame()

	// Select a range inside the body and remember every source invariant.
	app.State().Select(20, 26)
	app.Apply()
	tr.Frame()
	srcBefore := app.Document().Buffer().String()
	versionBefore := app.Document().Buffer().Version()
	selBefore := app.State().Selection()
	if app.Document().Buffer().Modified() || app.Document().Buffer().CanUndo() {
		t.Fatal("fresh document unexpectedly modified/undoable")
	}

	beforeImgWidth := app.inlineImagePlaceholderWidth("a fairly long alt text")

	app.SetFontSize(24)
	tr.Frame()
	tr.Frame()

	if got := app.FontSize(); got != 24 {
		t.Fatalf("FontSize = %v, want 24", got)
	}
	if got := app.State().Font.Size; got != 24 {
		t.Fatalf("editor body font = %v, want 24", got)
	}
	// Heading line styles scale from the body size.
	headings := map[int]float32{}
	for _, ls := range app.State().LineStyles() {
		if ls.Font.Weight == 700 {
			headings[ls.Line] = ls.Font.Size
		}
	}
	if got := headings[0]; got != 48 {
		t.Fatalf("h1 line style size = %v, want 48 (2x body)", got)
	}
	if got := headings[2]; got != 42 {
		t.Fatalf("h2 line style size = %v, want 42 (1.75x body)", got)
	}
	for level, want := range map[int]float32{1: 48, 2: 42, 3: 36, 4: 31.5, 5: 27, 6: 24} {
		if got := headingSizeFor(24, level); got != want {
			t.Errorf("headingSizeFor(24, %d) = %v, want %v", level, got, want)
		}
	}

	// Table cell styling and scripts use the body size; the active cell's
	// embedded editor follows it too.
	if got := style.Resolve(tableCellStyleFor(24)).FontSize(); got != 24 {
		t.Fatalf("table cell font = %v, want 24", got)
	}
	spanSize := float32(0)
	for _, sp := range cellSpansWithDefsBase("<sup>2</sup>", "", 24) {
		if sp.Text == "2" {
			spanSize = style.Resolve(sp.Style).FontSize()
			if shift := style.Resolve(sp.Style).BaselineShift(); shift != 24*scriptSuperShift {
				t.Fatalf("script baseline shift = %v, want %v", shift, 24*scriptSuperShift)
			}
		}
	}
	if want := float32(24 * scriptSizeScale); spanSize != want {
		t.Fatalf("table script size = %v, want %v", spanSize, want)
	}
	app.Apply()
	app.beginCell(tableCursor{table: 0, row: 1, col: 0})
	if app.cellState == nil {
		t.Fatal("active table cell editor not created")
	}
	if got := app.cellState.Font.Size; got != 24 {
		t.Fatalf("active cell editor font = %v, want 24", got)
	}
	app.endCell(false)
	tr.Frame()

	// Inline image row and chip geometry scale with the body size.
	if got := app.inlineRowHeight(0); got != 36 {
		t.Fatalf("inline row height = %v, want 36", got)
	}
	if got := inlineRowHeightFor(24, 1); got != 72 {
		t.Fatalf("heading inline row height = %v, want 72", got)
	}
	if got := inlineImageChipFontSizeFor(24); got != 22 {
		t.Fatalf("chip font = %v, want 22", got)
	}
	afterImgWidth := app.inlineImagePlaceholderWidth("a fairly long alt text")
	if beforeImgWidth <= 0 || afterImgWidth <= beforeImgWidth {
		t.Fatalf("inline image chip width did not scale: before=%v after=%v", beforeImgWidth, afterImgWidth)
	}

	// HTML inline heading base and math sizing follow the body size.
	if _, size := htmlInlineBaseSize(projection.HTMLInline{HeadingLevel: 1}, 24); size != 48 {
		t.Fatalf("HTML inline heading size = %v, want 48", size)
	}
	if got := mathInlineSizeFor(24); got != 24 {
		t.Fatalf("inline math size = %v, want 24", got)
	}
	if got := mathDisplaySizeFor(24); got != 30 {
		t.Fatalf("display math size = %v, want 30", got)
	}
	if mathInlineBaselineFor(36, 24) <= mathInlineBaselineFor(24, 16) {
		t.Fatal("inline math baseline did not grow with body size")
	}

	// No source, selection, undo or modification changed across font changes.
	if got := app.Document().Buffer().String(); got != srcBefore {
		t.Fatalf("font size change rewrote source:\n%s", got)
	}
	if got := app.Document().Buffer().Version(); got != versionBefore {
		t.Fatalf("font size change changed version to %d, want %d", got, versionBefore)
	}
	if got := app.State().Selection(); got != selBefore {
		t.Fatalf("font size change moved selection to %+v, want %+v", got, selBefore)
	}
	if app.Document().Buffer().Modified() || app.Document().Buffer().CanUndo() {
		t.Fatal("font size change created an undo entry or modified the buffer")
	}
}

func TestFontSizePreferenceRequestsMathAtBodySize(t *testing.T) {
	src := "Inline $x^2$ math\n"
	app := New(document.New("m.md", src))
	tr := ui.NewTester(app.Mount, 800, 600)
	defer tr.Close()
	tr.Frame()
	tr.Frame()
	app.SetFontSize(24)
	tr.Frame()
	app.Apply()
	key := mathpkg.Key(mathpkg.Request{Source: "x^2", Mode: mathpkg.Inline, Size: 24})
	app.math.mu.Lock()
	_, ok := app.math.entries[key]
	app.math.mu.Unlock()
	if !ok {
		t.Fatalf("math loader did not request inline formula at size 24; entries=%d", len(app.math.entries))
	}
}

func TestFontSizeClampsAndSourceScriptWidthScales(t *testing.T) {
	app := New(document.New("s.md", "x<sup>2</sup>\n"))
	tr := ui.NewTester(app.Mount, 800, 600)
	defer tr.Close()
	tr.Frame()
	tr.Frame()
	widthAt := func(size float32) float32 {
		app.SetFontSize(size)
		tr.Frame()
		app.Apply()
		tr.Frame()
		for _, r := range app.State().Replacements() {
			if r.Label == "superscript 2" {
				return r.Width
			}
		}
		t.Fatalf("superscript replacement missing at size %v", size)
		return 0
	}
	w16 := widthAt(16)
	w24 := widthAt(24)
	if w24 <= w16 || math.Abs(float64(w24/w16-1.5)) > 0.15 {
		t.Fatalf("superscript width at 16 = %v, at 24 = %v, want ~1.5x", w16, w24)
	}
	app.SetFontSize(99)
	if got := app.FontSize(); got != maxBodyFontSize {
		t.Fatalf("clamped high font = %v, want %v", got, maxBodyFontSize)
	}
	app.SetFontSize(1)
	if got := app.FontSize(); got != minBodyFontSize {
		t.Fatalf("clamped low font = %v, want %v", got, minBodyFontSize)
	}
	app.SetFontSize(0)
	if got := app.FontSize(); got != documentFontSize {
		t.Fatalf("zero font = %v, want default %v", got, documentFontSize)
	}
}

func TestFontSizeClampMatchesSettingsNegativeAndZero(t *testing.T) {
	if got := clampFontSize(-4); got != minBodyFontSize {
		t.Fatalf("clampFontSize(-4) = %v, want min %v", got, minBodyFontSize)
	}
	if got := clampFontSize(0); got != documentFontSize {
		t.Fatalf("clampFontSize(0) = %v, want default %v", got, documentFontSize)
	}
	app := New(document.New("t.md", "body\n"))
	app.SetPreferences(Preferences{FontSize: 22, Theme: ThemeDark})
	if app.FontSize() != 22 || app.Theme() != ThemeDark {
		t.Fatalf("explicit prefs = %+v", app.Preferences())
	}
	// A full zero Preferences snapshot normalizes to defaults.
	app.SetPreferences(Preferences{})
	if app.FontSize() != documentFontSize || app.Theme() != ThemeSystem {
		t.Fatalf("zero full snapshot = font %v theme %q, want %v %q", app.FontSize(), app.Theme(), documentFontSize, ThemeSystem)
	}
	// Negative font size clamps to the same minimum the settings package uses.
	app.SetPreferences(Preferences{FontSize: -4, Theme: "  DARK "})
	if app.FontSize() != minBodyFontSize || app.Theme() != ThemeDark {
		t.Fatalf("negative/theme prefs = font %v theme %q, want %v dark", app.FontSize(), app.Theme(), minBodyFontSize)
	}
}

func TestTableGeometryRemeasuresAfterFontSizeChange(t *testing.T) {
	doc := document.New("table.md", "| A | B |\n| --- | --- |\n| x | y |\n")
	app := New(doc)
	tr := ui.NewTester(app.Mount, 900, 700)
	defer tr.Close()
	tr.Frame()
	tr.Frame()
	before, ok := tr.AccessByRole(ui.RoleCell, "x")
	if !ok || before.Bounds.H <= 0 {
		t.Fatalf("table cell x before font change: ok=%v bounds=%+v", ok, before.Bounds)
	}
	app.SetFontSize(28)
	tr.Frame()
	tr.Frame()
	after, ok := tr.AccessByRole(ui.RoleCell, "x")
	if !ok {
		t.Fatal("table cell x missing after font change")
	}
	if after.Bounds.H <= before.Bounds.H {
		t.Fatalf("table cell height did not grow with font: before=%v after=%v", before.Bounds.H, after.Bounds.H)
	}
}

func TestThemePreferencesApplyLiveAndPreserveSource(t *testing.T) {
	doc := document.New("t.md", "# 标题\n\nBody **bold**\n")
	app := New(doc)
	var notified []Preferences
	app.OnPreferencesChanged(func(p Preferences) { notified = append(notified, p) })
	tr := ui.NewTester(app.Mount, 800, 600)
	defer tr.Close()
	tr.SetDark(false)
	tr.Frame()
	tr.Frame()
	if app.ThemeDark() {
		t.Fatal("default system preference with a light system started dark")
	}
	app.State().Select(1, 4)
	app.Apply()
	tr.Frame()
	srcBefore := app.Document().Buffer().String()
	versionBefore := app.Document().Buffer().Version()
	selBefore := app.State().Selection()

	lightSig := app.diagramThemeSignature()
	app.SetTheme(ThemeDark)
	tr.Frame()
	if !app.ThemeDark() || app.Theme() != ThemeDark {
		t.Fatalf("dark theme not applied: pref=%q dark=%v", app.Theme(), app.ThemeDark())
	}
	if len(notified) == 0 || notified[len(notified)-1].Theme != ThemeDark {
		t.Fatalf("OnPreferencesChanged = %+v, want dark theme", notified)
	}
	// A dark theme must repaint the editor and previews with dark palette:
	// the rendered-diagram theme signature changes so SVGs re-render.
	if darkSig := app.diagramThemeSignature(); darkSig == "" || darkSig == lightSig {
		t.Fatalf("diagram theme signature did not change with dark theme: light=%q dark=%q", lightSig, darkSig)
	}
	app.SetTheme(ThemeLight)
	tr.Frame()
	if app.ThemeDark() || app.Theme() != ThemeLight {
		t.Fatalf("light theme not applied: pref=%q dark=%v", app.Theme(), app.ThemeDark())
	}
	// System preference follows the desktop appearance again.
	app.SetTheme(ThemeSystem)
	tr.Frame()
	if app.Theme() != ThemeSystem {
		t.Fatalf("theme = %q, want system", app.Theme())
	}
	tr.SetDark(true)
	tr.Frame()
	if !app.ThemeDark() {
		t.Fatal("system preference did not follow dark desktop")
	}
	tr.SetDark(false)
	tr.Frame()
	if app.ThemeDark() {
		t.Fatal("system preference did not follow light desktop")
	}
	if got := app.Document().Buffer().String(); got != srcBefore {
		t.Fatalf("theme changes rewrote source: %q", got)
	}
	if got := app.Document().Buffer().Version(); got != versionBefore {
		t.Fatalf("theme change changed version to %d, want %d", got, versionBefore)
	}
	if got := app.State().Selection(); got != selBefore {
		t.Fatalf("theme change moved selection to %+v, want %+v", got, selBefore)
	}
	if app.Document().Buffer().Modified() || app.Document().Buffer().CanUndo() {
		t.Fatal("theme change modified the document or undo history")
	}
}
