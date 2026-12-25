package shell

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/document"
)

type settingsTestHost struct {
	win     *Window
	app     *App
	values  SettingsValues
	applied []SettingsValues
}

func newSettingsTestWindow(t *testing.T, values SettingsValues) (*settingsTestHost, *ui.Tester) {
	t.Helper()
	doc := document.New("note.md", "# 标题 Title\n\nCJK 正文 body text\n")
	app := New(doc)
	app.SetViewReusable(true)
	win := NewDocumentWindow(nil, nil, nil)
	win.Register(1, app)
	win.SetTabs([]TabInfo{{ID: 1, Title: "note.md"}}, 1)
	h := &settingsTestHost{win: win, app: app, values: values}
	win.SetSettings(func() SettingsValues { return h.values }, func(v SettingsValues) {
		h.applied = append(h.applied, v)
		h.values = v
	})
	tr := ui.NewTester(win.Mount, 900, 600)
	t.Cleanup(tr.Close)
	tr.SetDark(false)
	tr.Frame()
	tr.Frame()
	return h, tr
}

func accessNode(t *testing.T, tr *ui.Tester, role ui.AccessRole, name string) ui.AccessInfo {
	t.Helper()
	a, ok := tr.AccessByRole(role, name)
	if !ok {
		var got []string
		for _, n := range tr.AccessAll() {
			got = append(got, fmt.Sprintf("%v:%s", n.Role, n.Name))
		}
		t.Fatalf("access node %v %q missing; tree: %s", role, name, strings.Join(got, ", "))
	}
	return a
}

func lastApplied(t *testing.T, h *settingsTestHost) SettingsValues {
	t.Helper()
	if len(h.applied) == 0 {
		t.Fatal("settings apply callback was not called")
	}
	return h.applied[len(h.applied)-1]
}

func TestSettingsDialogAccessibleControlsApplyAndValidate(t *testing.T) {
	h, tr := newSettingsTestWindow(t, SettingsValues{
		FontSize: 18, Theme: ThemeDark, Zoom: 1.25, SidebarVisible: true,
		SidebarTab: SidebarTabFiles, Workspace: "/tmp/workspace", Session: "2 open tabs; 1 file-backed tab reopens at next launch",
	})
	if !tr.Focused("Code editor") {
		t.Fatal("editor did not start focused")
	}
	tr.Key(ui.Cmd, ui.KeyComma)
	tr.Frame()
	if !h.win.SettingsVisible() {
		t.Fatal("Cmd/Ctrl+, did not open Settings")
	}
	if len(h.applied) != 0 {
		t.Fatalf("opening Settings applied changes: %+v", h.applied)
	}

	// Accessible dialog and controls, loaded from the current preferences.
	accessNode(t, tr, ui.RoleDialog, "Settings")
	if !tr.Focused("Appearance") {
		t.Fatal("Settings did not focus its first control")
	}
	appearance := accessNode(t, tr, ui.RolePopUpButton, "Appearance")
	if appearance.Value != "Dark" {
		t.Fatalf("appearance value = %q, want Dark", appearance.Value)
	}
	font := accessNode(t, tr, ui.RoleTextField, "Body font size")
	if font.Value != "18" {
		t.Fatalf("body font field = %q, want 18", font.Value)
	}
	if !strings.Contains(font.Description, "10 to 32") {
		t.Fatalf("body font description = %q", font.Description)
	}
	zoom := accessNode(t, tr, ui.RoleTextField, "Zoom")
	if zoom.Value != "1.25" {
		t.Fatalf("zoom field = %q, want 1.25", zoom.Value)
	}
	if a := accessNode(t, tr, ui.RoleSwitch, "Show sidebar"); !a.Checked {
		t.Fatal("sidebar switch not checked")
	}
	for _, name := range []string{
		"Decrease body font size", "Increase body font size",
		"Decrease zoom", "Increase zoom", "Close",
	} {
		accessNode(t, tr, ui.RoleButton, name)
	}
	if !tr.HasText("/tmp/workspace") || !tr.HasText("2 open tabs; 1 file-backed tab reopens at next launch") {
		t.Fatalf("workspace/session readouts missing: %q", tr.Texts())
	}

	// Step buttons change the value and apply immediately.
	if err := tr.Click("Increase body font size"); err != nil {
		t.Fatalf("click increase body font size: %v", err)
	}
	tr.Frame()
	if got := lastApplied(t, h).FontSize; got != 19 {
		t.Fatalf("after Increase FontSize = %v, want 19", got)
	}
	if err := tr.Click("Decrease body font size"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	if got := lastApplied(t, h).FontSize; got != 18 {
		t.Fatalf("after Decrease FontSize = %v, want 18", got)
	}

	// Typed valid text applies; out-of-range text reports an error, marks the
	// control invalid and leaves the last valid value applied.
	if err := tr.Click("Body font size"); err != nil {
		t.Fatalf("focus body font size: %v", err)
	}
	tr.Frame()
	tr.Key(ui.Cmd, ui.KeyA)
	tr.Type("24")
	tr.Frame()
	if got := lastApplied(t, h).FontSize; got != 24 {
		t.Fatalf("typed 24: FontSize = %v, want 24", got)
	}
	tr.Key(ui.Cmd, ui.KeyA)
	tr.Type("99")
	tr.Frame()
	if got := lastApplied(t, h).FontSize; got != 24 {
		t.Fatalf("typed 99 changed FontSize to %v", got)
	}
	invalid := accessNode(t, tr, ui.RoleTextField, "Body font size")
	if !invalid.Invalid || !strings.Contains(strings.Join(invalid.ErrorMessage, " "), "10") {
		t.Fatalf("invalid font field = %+v", invalid)
	}
	tr.Key(ui.Cmd, ui.KeyA)
	tr.Type("20")
	tr.Frame()
	valid := accessNode(t, tr, ui.RoleTextField, "Body font size")
	if valid.Invalid || len(valid.ErrorMessage) > 0 {
		t.Fatalf("corrected font field still invalid: %+v", valid)
	}
	if got := lastApplied(t, h).FontSize; got != 20 {
		t.Fatalf("typed 20: FontSize = %v, want 20", got)
	}

	// Zoom uses the same validation and clamps through the host.
	if err := tr.Click("Zoom"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	tr.Key(ui.Cmd, ui.KeyA)
	tr.Type("9")
	tr.Frame()
	if got := lastApplied(t, h).Zoom; got != 1.25 {
		t.Fatalf("invalid zoom changed applied Zoom to %v", got)
	}
	tr.Key(ui.Cmd, ui.KeyA)
	tr.Type("1.5")
	tr.Frame()
	if got := lastApplied(t, h).Zoom; got != 1.5 {
		t.Fatalf("typed zoom 1.5: Zoom = %v", got)
	}
	if err := tr.Click("Increase zoom"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	if got := lastApplied(t, h).Zoom; got != 1.55 {
		t.Fatalf("Increase zoom: Zoom = %v, want 1.55", got)
	}

	// The sidebar switch reports its checked state.
	if err := tr.Click("Show sidebar"); err != nil {
		t.Fatalf("click sidebar switch: %v", err)
	}
	tr.Frame()
	if got := lastApplied(t, h).SidebarVisible; got {
		t.Fatal("sidebar switch left SidebarVisible true")
	}

	// Keyboard Tab stays within the modal dialog.
	tr.Key(0, ui.KeyTab)
	tr.Frame()
	focusedInside := false
	for _, a := range tr.AccessAll() {
		if a.Focused && (a.Role == ui.RoleComboBox || a.Role == ui.RolePopUpButton || a.Role == ui.RoleTextField || a.Role == ui.RoleSwitch || a.Role == ui.RoleButton) {
			focusedInside = true
		}
	}
	if !focusedInside {
		t.Fatal("Tab moved focus out of the Settings dialog")
	}

	// Close restores the editor's focus.
	if err := tr.Click("Close"); err != nil {
		t.Fatalf("click Close: %v", err)
	}
	tr.Frame()
	if h.win.SettingsVisible() {
		t.Fatal("Close did not dismiss Settings")
	}
	if !tr.Focused("Code editor") {
		t.Fatal("closing Settings did not restore editor focus")
	}
}

func TestSettingsDialogEscapeBackdropAndThemeSelect(t *testing.T) {
	h, tr := newSettingsTestWindow(t, SettingsValues{
		FontSize: 16, Theme: ThemeSystem, Zoom: 1, SidebarTab: SidebarTabOutline,
	})
	open := func() {
		t.Helper()
		h.win.OpenSettings()
		tr.Frame()
		if !h.win.SettingsVisible() {
			t.Fatal("Settings did not open")
		}
	}
	open()
	// Escape closes and restores focus.
	tr.Key(0, ui.KeyEscape)
	tr.Frame()
	if h.win.SettingsVisible() {
		t.Fatal("Escape did not dismiss Settings")
	}
	if !tr.Focused("Code editor") {
		t.Fatal("Escape close did not restore editor focus")
	}

	// A press outside the panel (on the backdrop) closes it.
	open()
	tr.ClickAt(ui.Point{X: 4, Y: 4})
	tr.Frame()
	if h.win.SettingsVisible() {
		t.Fatal("backdrop click did not dismiss Settings")
	}

	// Appearance select changes the reported theme through the keyboard.
	open()
	if !tr.Focused("Appearance") {
		t.Fatal("Appearance did not take focus")
	}
	tr.Key(0, ui.KeyDown)
	tr.Frame()
	tr.Key(0, ui.KeyL)
	tr.Frame()
	tr.Key(0, ui.KeyEnter)
	tr.Frame()
	if got := lastApplied(t, h).Theme; got != ThemeLight {
		t.Fatalf("selected theme = %q, want %q", got, ThemeLight)
	}
	if got := accessNode(t, tr, ui.RolePopUpButton, "Appearance").Value; got != "Light" {
		t.Fatalf("appearance shows %q, want Light", got)
	}
}
