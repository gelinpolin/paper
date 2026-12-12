// Package shell is the only place that knows MyGo's UI.
//
// It mounts the editor, turns a projection into the editor's replacements and
// line styles, and binds the window's shortcuts. The Markdown and projection
// packages under it never import ui, style or editor.View, so a MyGo major
// version changes this package alone.
package shell

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/editing"
	"github.com/gelinpolin/paper/internal/markdown"
	"github.com/gelinpolin/paper/internal/projection"
)

var (
	page      = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Direction(s.Vertical))
	fill      = s.Of(s.Grow(1), s.Width(s.Fill), s.MinHeight(0))
	statusRow = s.Of(s.Direction(s.Horizontal), s.Gap(16), s.Padding(4, 12),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	small = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	grow  = s.Grow(1)
)

// App is one document in one window.
type App struct {
	doc    *document.Document
	st     *editor.State
	mode   projection.Mode
	status *ui.Signal[string]
}

// New returns an app editing doc, revealing syntax a construct at a time.
func New(doc *document.Document) *App {
	return &App{
		doc: doc,
		st: &editor.State{
			Buffer:      doc.Buffer(),
			SoftWrap:    true,
			LineNumbers: editor.LineNumbersOff,
		},
		mode:   projection.RevealSpan,
		status: ui.NewSignal(""),
	}
}

// State returns the editor's state, for the view and for tests.
func (a *App) State() *editor.State { return a.st }

// Document returns the document being edited.
func (a *App) Document() *document.Document { return a.doc }

// Mount builds the window's view. It runs once: the editor is a retained
// element, and the projection is an effect that runs again when the text or
// the selections change.
func (a *App) Mount() {
	ui.Shortcut(ui.Cmd, ui.KeyS, a.Save)
	ui.Shortcut(ui.Cmd, ui.KeyB, func() { a.ToggleBold() })
	ui.Effect(func() {
		a.st.Version()
		a.st.Selections()
		ui.Untrack(func() struct{} {
			a.Apply()
			return struct{}{}
		})
	})
	ui.Column().Style(page).Children(func() {
		editor.View(a.st).Style(fill).Focus()
		ui.Row().Style(statusRow).Children(func() {
			ui.Text(func() string {
				a.st.Version()
				name := a.doc.Path()
				if name == "" {
					name = "Untitled"
				}
				if a.doc.Modified() {
					name += " •"
				}
				return name
			}).Style(small)
			ui.Box().Style(grow)
			ui.Text(func() string {
				pos := a.st.CursorPos()
				return fmt.Sprintf("Ln %d, Col %d", pos.Line+1, pos.Col+1)
			}).Style(small)
			ui.Text(func() string { return a.status.Get() }).Style(small)
		})
	})
}

// Apply recomputes the projection from the buffer and the selections and hands
// it to the editor. It reads the buffer, never writes it.
func (a *App) Apply() {
	doc := markdown.Parse(a.doc.Src())
	sels := a.st.Selections()
	selections := make([]projection.Selection, 0, len(sels))
	for _, sel := range sels {
		selections = append(selections, projection.Selection{Anchor: sel.Anchor, Head: sel.Head})
	}
	res := projection.Build(doc, selections, a.mode)

	rs := make([]editor.Replacement, 0, len(res.Hidden))
	for _, h := range res.Hidden {
		rs = append(rs, editor.Replacement{Start: h.Start, End: h.End})
	}
	a.st.SetReplacements(rs)

	styles := make([]editor.LineStyle, 0, len(res.Headings))
	for _, h := range res.Headings {
		styles = append(styles, editor.LineStyle{
			Line: h.Line,
			Font: editor.Font{Size: headingSize(h.Level), Weight: 700},
		})
	}
	a.st.SetLineStyles(styles)
}

// ToggleBold wraps or unwraps the current selection in "**" as one undo step.
func (a *App) ToggleBold() {
	sel := editing.ToggleEmphasis(a.doc.Buffer(), a.st.Selection(), "**")
	a.st.SetSelections(sel)
	a.Apply()
}

// Save writes the document back to its path.
func (a *App) Save() {
	if err := a.doc.Save(); err != nil {
		a.status.Set("Save failed: " + err.Error())
		return
	}
	a.status.Set("Saved")
}

// headingSize is the size of a heading's line, by level. The editor's own font
// is 13 DIPs, so a first-level heading is a little over twice that.
func headingSize(level int) float32 {
	switch level {
	case 1:
		return 28
	case 2:
		return 24
	case 3:
		return 21
	case 4:
		return 18
	case 5:
		return 16
	default:
		return 14
	}
}
