package shell

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/htmlcss"
	"github.com/gelinpolin/paper/internal/markdown"
)

func settingsWithApp(t *testing.T, src string, applied *[]SettingsValues) (*App, *Window, *ui.Tester) {
	t.Helper()
	app := New(document.New("t.md", src))
	app.SetViewReusable(true)
	win := NewDocumentWindow(nil, nil, nil)
	win.Register(1, app)
	win.SetTabs([]TabInfo{{ID: 1, Title: "t.md"}}, 1)
	values := SettingsValues{FontSize: 16, Theme: ThemeSystem, Zoom: 1, SidebarTab: SidebarTabOutline}
	cmds := DocumentCommands{OpenSettings: func() { win.OpenSettings() }}
	win.SetDocumentCommands(cmds)
	app.SetDocumentCommands(cmds)
	win.SetSettings(func() SettingsValues { return values }, func(v SettingsValues) {
		values = v
		if applied != nil {
			*applied = append(*applied, v)
		}
		app.SetPreferences(Preferences{
			Workspace: v.Workspace, SidebarVisible: v.SidebarVisible, SidebarTab: v.SidebarTab,
			Zoom: v.Zoom, FontSize: v.FontSize, Theme: v.Theme,
		})
	})
	tr := ui.NewTester(win.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.SetDark(false)
	tr.Frame()
	tr.Frame()
	return app, win, tr
}

func TestSettingsFromActiveTableCellPreservesSourceAndModalFocus(t *testing.T) {
	const src = "| A | B |\n| --- | --- |\n| x | y |\n"
	var applied []SettingsValues
	app, win, tr := settingsWithApp(t, src, &applied)
	if err := tr.Click("x"); err != nil {
		t.Fatalf("activate cell: %v", err)
	}
	tr.Frame()
	if app.cell == nil || !tr.Focused("Row 2, column 1") {
		t.Fatalf("cell not active/focused: cell=%v texts=%q", app.cell, tr.Texts())
	}
	srcBefore := app.Document().Buffer().String()
	versionBefore := app.Document().Buffer().Version()
	selBefore := app.State().Selection()
	undoBefore := app.Document().Buffer().CanUndo()
	modifiedBefore := app.Document().Buffer().Modified()

	tr.Key(ui.Cmd, ui.KeyComma)
	tr.Frame()
	tr.Frame()
	if !win.SettingsVisible() {
		t.Fatal("Cmd/Ctrl+, from active cell did not open Settings")
	}
	if app.cell != nil {
		t.Fatal("opening Settings left the table cell active")
	}
	if !tr.Focused("Appearance") {
		t.Fatal("Settings did not take focus after ending the active cell")
	}

	// Change theme with the keyboard; Settings must stay open with modal focus.
	tr.Key(0, ui.KeyDown)
	tr.Frame()
	tr.Key(0, ui.KeyD)
	tr.Frame()
	tr.Key(0, ui.KeyEnter)
	tr.Frame()
	if got := app.Theme(); got != ThemeDark || !app.ThemeDark() {
		t.Fatalf("theme after selecting Dark = %q dark=%v", got, app.ThemeDark())
	}
	if !win.SettingsVisible() || !tr.Focused("Appearance") {
		t.Fatal("theme change stole focus or closed Settings")
	}
	if got := app.Document().Buffer().String(); got != srcBefore {
		t.Fatalf("theme change edited document: %q", got)
	}

	// Change body font size; typing must stay inside the dialog and never edit
	// the document or reactivate the cell.
	tr.Key(0, ui.KeyTab)
	tr.Frame()
	if !tr.Focused("Body font size") {
		t.Fatal("Tab did not reach Body font size")
	}
	tr.Key(ui.Cmd, ui.KeyA)
	tr.Type("24")
	tr.Frame()
	tr.Frame()
	if got := app.FontSize(); got != 24 {
		t.Fatalf("FontSize after dialog edit = %v, want 24", got)
	}
	if !win.SettingsVisible() || !tr.Focused("Body font size") {
		t.Fatal("font change stole focus or closed Settings")
	}
	if app.cell != nil {
		t.Fatal("font change reactivated the table cell")
	}
	// Extra typing in the dialog (now invalid) must still not touch source.
	tr.Type("5")
	tr.Frame()
	if got := app.Document().Buffer().String(); got != srcBefore {
		t.Fatalf("typing in dialog edited document: %q", got)
	}

	// Escape closes the dialog and restores editor focus.
	tr.Key(0, ui.KeyEscape)
	tr.Frame()
	if win.SettingsVisible() {
		t.Fatal("Escape did not close Settings")
	}
	if !tr.Focused("Code editor") {
		t.Fatal("Escape close did not restore editor focus")
	}
	if app.cell != nil {
		t.Fatal("closing Settings revived the active cell")
	}
	// Reopen and close with the Close button too.
	tr.Key(ui.Cmd, ui.KeyComma)
	tr.Frame()
	if !win.SettingsVisible() {
		t.Fatal("reopening Settings failed")
	}
	if err := tr.Click("Close"); err != nil {
		t.Fatalf("click Close: %v", err)
	}
	tr.Frame()
	if win.SettingsVisible() || !tr.Focused("Code editor") {
		t.Fatal("Close did not dismiss Settings or restore editor focus")
	}
	if got := app.Document().Buffer().String(); got != srcBefore {
		t.Fatalf("settings dialog modified source: %q", got)
	}
	if got := app.Document().Buffer().Version(); got != versionBefore {
		t.Fatalf("settings dialog changed version to %d, want %d", got, versionBefore)
	}
	if got := app.State().Selection(); got != selBefore {
		t.Fatalf("settings dialog moved selection to %+v, want %+v", got, selBefore)
	}
	if app.Document().Buffer().CanUndo() != undoBefore || app.Document().Buffer().Modified() != modifiedBefore {
		t.Fatalf("settings dialog changed undo/dirty: undo=%v modified=%v", app.Document().Buffer().CanUndo(), app.Document().Buffer().Modified())
	}
}

func TestFontAndThemeWhileActiveCellKeepCellFocusUntilLeft(t *testing.T) {
	const src = "| A | B |\n| --- | --- |\n| x | y |\n"
	app := New(document.New("t.md", src))
	tr := ui.NewTester(app.Mount, 900, 700)
	defer tr.Close()
	tr.SetDark(false)
	tr.Frame()
	tr.Frame()
	if err := tr.Click("x"); err != nil {
		t.Fatalf("activate cell: %v", err)
	}
	tr.Frame()
	if app.cell == nil || !tr.Focused("Row 2, column 1") {
		t.Fatalf("cell not active/focused: %q", tr.Texts())
	}
	srcBefore := app.Document().Buffer().String()
	versionBefore := app.Document().Buffer().Version()
	selBefore := app.State().Selection()

	app.SetFontSize(24)
	tr.Frame()
	tr.Frame()
	if app.cell == nil || !tr.Focused("Row 2, column 1") {
		t.Fatalf("font change while cell active stole focus or ended cell: %q", tr.Texts())
	}
	if app.State().Font.Size != 24 || app.cellState == nil || app.cellState.Font.Size != 24 {
		t.Fatalf("font change did not update editors: state=%v cell=%v", app.State().Font.Size, app.cellState)
	}
	app.SetTheme(ThemeDark)
	tr.Frame()
	tr.Frame()
	if app.cell == nil || !tr.Focused("Row 2, column 1") {
		t.Fatalf("theme change while cell active stole focus or ended cell: %q", tr.Texts())
	}
	if !app.ThemeDark() {
		t.Fatal("dark theme not applied while cell active")
	}
	if got := app.Document().Buffer().String(); got != srcBefore {
		t.Fatalf("font/theme while active changed source: %q", got)
	}
	if got := app.Document().Buffer().Version(); got != versionBefore {
		t.Fatalf("font/theme while active changed version to %d, want %d", got, versionBefore)
	}
	if got := app.State().Selection(); got != selBefore {
		t.Fatalf("font/theme while active moved selection to %+v, want %+v", got, selBefore)
	}

	// Leaving the cell applies the deferred rebuild and keeps focus sensible.
	app.endCell(true)
	tr.Frame()
	tr.Frame()
	if app.cell != nil || !tr.Focused("Code editor") {
		t.Fatalf("endCell did not return to editor focus: cell=%v %q", app.cell, tr.Texts())
	}
	if got := app.Document().Buffer().String(); got != srcBefore {
		t.Fatalf("leaving cell changed source: %q", got)
	}
	// Re-entering the cell uses the new body size.
	if err := tr.Click("x"); err != nil {
		t.Fatalf("reactivate cell: %v", err)
	}
	tr.Frame()
	if app.cellState == nil || app.cellState.Font.Size != 24 {
		t.Fatalf("reactivated cell font = %v, want 24", app.cellState)
	}
}

func TestSettingsOpenFlushesActiveCellTextWithoutLoss(t *testing.T) {
	const src = "| A | B |\n| --- | --- |\n| x | y |\n"
	app, win, tr := settingsWithApp(t, src, nil)
	if err := tr.Click("x"); err != nil {
		t.Fatalf("activate cell: %v", err)
	}
	tr.Frame()
	tr.Type("Z")
	tr.Frame()
	// Open Settings without the cell's deferred UI effect having committed;
	// opening must flush the typed text into the source rather than drop it.
	tr.Key(ui.Cmd, ui.KeyComma)
	tr.Frame()
	if !win.SettingsVisible() {
		t.Fatal("Settings did not open")
	}
	want := "| A | B |\n| --- | --- |\n| xZ | y |\n"
	got := app.Document().Buffer().String()
	if got != want {
		t.Fatalf("active cell text lost on Settings open: got %q want %q", got, want)
	}
	if err := tr.Click("Close"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	if win.SettingsVisible() || !tr.Focused("Code editor") {
		t.Fatal("Close did not restore editor focus")
	}
	if got := app.Document().Buffer().String(); got != want {
		t.Fatalf("source changed after closing Settings: %q", got)
	}
}

func TestSettingsZoomFieldAppliesHighZoomWithoutClippingDialog(t *testing.T) {
	app, win, tr := settingsWithApp(t, "# Title\n\nbody\n", nil)
	win.OpenSettings()
	tr.Frame()
	tr.Frame()
	if !tr.Focused("Appearance") {
		t.Fatal("Appearance did not take focus")
	}
	// Appearance -> Body font size -> Decrease body -> Increase body -> Zoom.
	for i := 0; i < 4; i++ {
		tr.Key(0, ui.KeyTab)
		tr.Frame()
	}
	if !tr.Focused("Zoom") {
		t.Fatalf("Tab did not reach Zoom: %q", tr.Texts())
	}
	tr.Key(ui.Cmd, ui.KeyA)
	tr.Type("3")
	tr.Frame()
	tr.Frame()
	if got := app.Zoom(); got != 3 {
		t.Fatalf("Zoom after dialog edit = %v, want 3", got)
	}
	if !win.SettingsVisible() || !tr.Focused("Zoom") {
		t.Fatal("typing zoom 3 stole focus or closed Settings")
	}
	closeInfo, ok := tr.AccessByRole(ui.RoleButton, "Close")
	if !ok || closeInfo.Bounds.W <= 0 || closeInfo.Bounds.H <= 0 {
		t.Fatalf("Close unusable after zoom 3: %+v ok=%v", closeInfo.Bounds, ok)
	}
	if closeInfo.Bounds.X < 0 || closeInfo.Bounds.Y < 0 || closeInfo.Bounds.X+closeInfo.Bounds.W > 900.5 || closeInfo.Bounds.Y+closeInfo.Bounds.H > 700.5 {
		t.Fatalf("Close outside window after zoom 3: %+v", closeInfo.Bounds)
	}
	if err := tr.Click("Close"); err != nil {
		t.Fatalf("click Close after zoom 3: %v", err)
	}
	tr.Frame()
	if win.SettingsVisible() || !tr.Focused("Code editor") {
		t.Fatal("Close after zoom 3 did not restore editor focus")
	}
}

func TestWindowSettingsShortcutWorksOutsideEditor(t *testing.T) {
	app, win, tr := settingsWithApp(t, "# Title\n\nbody\n", nil)
	// Clear document commands so the window shortcut's default fallback opens
	// the dialog, then focus a non-editor control.
	win.SetDocumentCommands(DocumentCommands{})
	focusedOutside := ""
	for _, candidate := range []string{"All Tabs", "Show t.md", "New Tab"} {
		if err := tr.Focus(candidate); err == nil && tr.Focused(candidate) {
			focusedOutside = candidate
			break
		}
	}
	if focusedOutside == "" {
		for _, a := range tr.AccessAll() {
			t.Logf("access role=%v name=%q focusable=%v", a.Role, a.Name, a.Focusable)
		}
		t.Fatalf("could not focus a non-editor control")
	}
	tr.Frame()
	if tr.Focused("Code editor") || tr.Focused("Appearance") {
		t.Fatal("focus setup failed")
	}
	tr.Key(ui.Cmd, ui.KeyComma)
	tr.Frame()
	if !win.SettingsVisible() {
		t.Fatal("window shortcut fallback did not open Settings outside the editor")
	}
	if err := tr.Click("Close"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()

	// With an installed window callback, the shortcut calls it.
	called := 0
	win.SetDocumentCommands(DocumentCommands{OpenSettings: func() {
		called++
		win.OpenSettings()
	}})
	if err := tr.Focus(focusedOutside); err != nil {
		t.Fatalf("focus %q again: %v", focusedOutside, err)
	}
	tr.Frame()
	tr.Key(ui.Cmd, ui.KeyComma)
	tr.Frame()
	if called != 1 || !win.SettingsVisible() {
		t.Fatalf("window OpenSettings callback called=%d visible=%v", called, win.SettingsVisible())
	}
	_ = app
}

func TestSettingsDialogUsableAtHighZoomAndSmallWindow(t *testing.T) {
	cases := []struct {
		name       string
		width      float32
		height     float32
		zoom       float32
		backdropOK bool
	}{
		{"zoom2", 900, 700, 2, true},
		{"zoom3", 900, 700, 3, true},
		{"small", 500, 450, 1, true},
		{"small-zoom2", 500, 450, 2, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var applied []SettingsValues
			app, win, tr := settingsWithApp(t, "# Title\n\nbody\n", &applied)
			tr.Resize(tc.width, tc.height)
			tr.SetZoom(tc.zoom)
			tr.Frame()
			tr.Frame()
			win.OpenSettings()
			tr.Frame()
			tr.Frame()
			if !win.SettingsVisible() {
				t.Fatal("Settings did not open")
			}
			closeInfo, ok := tr.AccessByRole(ui.RoleButton, "Close")
			if !ok {
				t.Fatal("Close button missing")
			}
			r := closeInfo.Bounds
			if r.W <= 0 || r.H <= 0 {
				t.Fatalf("Close button has empty bounds: %+v", r)
			}
			if r.X < -0.5 || r.Y < -0.5 || r.X+r.W > tc.width+0.5 || r.Y+r.H > tc.height+0.5 {
				t.Fatalf("Close button outside window %.0fx%.0f zoom %.1f: %+v", tc.width, tc.height, tc.zoom, r)
			}
			// Keyboard focus moves into the scrollable form and reveals the
			// body-size row so its controls are clickable.
			if !tr.Focused("Appearance") {
				t.Fatal("Appearance did not take initial focus")
			}
			tr.Key(0, ui.KeyTab)
			tr.Frame()
			tr.Frame()
			if !tr.Focused("Body font size") {
				t.Fatalf("Tab did not focus Body font size: %q", tr.Texts())
			}
			bodyField, ok := tr.AccessByRole(ui.RoleTextField, "Body font size")
			if !ok || bodyField.Bounds.W <= 0 || bodyField.Bounds.H <= 0 {
				t.Fatalf("Body font size not revealed in viewport: %+v ok=%v", bodyField.Bounds, ok)
			}
			if err := tr.Click("Increase body font size"); err != nil {
				for _, a := range tr.AccessAll() {
					if a.Role == ui.RoleButton || a.Role == ui.RoleTextField || a.Role == ui.RolePopUpButton {
						t.Logf("access role=%v name=%q value=%q bounds=%+v", a.Role, a.Name, a.Value, a.Bounds)
					}
				}
				t.Fatalf("click Increase body font size: %v", err)
			}
			tr.Frame()
			if got := app.FontSize(); got != 17 {
				t.Fatalf("font after Increase = %v, want 17", got)
			}
			if _, ok := tr.AccessByRole(ui.RoleTextField, "Body font size"); !ok {
				t.Fatal("Body font size field missing")
			}
			// Lower controls are reachable too: tab to the sidebar switch,
			// confirm it is on screen, then click it.
			reachedSidebar := false
			for i := 0; i < 20; i++ {
				tr.Key(0, ui.KeyTab)
				tr.Frame()
				if tr.Focused("Show sidebar") {
					reachedSidebar = true
					break
				}
			}
			if !reachedSidebar {
				t.Fatalf("Tab did not reach Show sidebar at %.0fx%.0f zoom %.1f", tc.width, tc.height, tc.zoom)
			}
			tr.Frame()
			sw, ok := tr.AccessByRole(ui.RoleSwitch, "Show sidebar")
			if !ok || sw.Bounds.W <= 0 || sw.Bounds.H <= 0 {
				t.Fatalf("Show sidebar not visible after focus: %+v ok=%v", sw.Bounds, ok)
			}
			if err := tr.Click("Show sidebar"); err != nil {
				t.Fatalf("click Show sidebar: %v", err)
			}
			tr.Frame()
			if err := tr.Click("Close"); err != nil {
				t.Fatalf("click Close: %v", err)
			}
			tr.Frame()
			if win.SettingsVisible() {
				t.Fatal("Close did not dismiss Settings")
			}
			// Backdrop click and Escape both close.
			win.OpenSettings()
			tr.Frame()
			if tc.backdropOK {
				tr.ClickAt(ui.Point{X: 2, Y: 2})
				tr.Frame()
				if win.SettingsVisible() {
					t.Fatal("backdrop click did not dismiss Settings")
				}
			}
			win.OpenSettings()
			tr.Frame()
			tr.Key(0, ui.KeyEscape)
			tr.Frame()
			if win.SettingsVisible() {
				t.Fatal("Escape did not dismiss Settings")
			}
		})
	}
}

func TestHTMLAndCellImageGeometryFollowsBodySizeExtremes(t *testing.T) {
	root := htmlcss.ParseFragment("<div>" + strings.Repeat("wrapped text ", 20) + "</div>")
	h := map[float32]float32{}
	for _, base := range []float32{10, 16, 24} {
		htmlcss.Compute(root, nil, base)
		h[base] = htmlBlockHeightFor(root, 120, nil, base)
	}
	if !(h[10] < h[16] && h[16] < h[24]) {
		t.Fatalf("HTML block heights do not scale: 10=%v 16=%v 24=%v", h[10], h[16], h[24])
	}
	// The same block at the default helper base matches the body-size path.
	if got, want := htmlBlockHeightFor(root, 120, nil, 16), htmlBlockHeight(root, 120, nil); got != want {
		t.Fatalf("default HTML height = %v, want %v", got, want)
	}
	// Raw HTML <img style="width: 2em"> in a cell resolves em against the
	// current body size, not the fixed default 16.
	node := markdown.Node{Kind: markdown.Image, Style: "width: 2em"}
	w10, _ := cellImageNodeHintsBase(node, 10)
	w24, _ := cellImageNodeHintsBase(node, 24)
	if !w10.set || !w24.set || w10.value != 20 || w24.value != 48 {
		t.Fatalf("cell image em hints = %+v / %+v, want 20 / 48", w10, w24)
	}
	wDef, _ := cellImageNodeHints(node)
	if !wDef.set || wDef.value != 32 {
		t.Fatalf("default cell image em hint = %+v, want 32", wDef)
	}
}
