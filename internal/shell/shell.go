// Package shell is the only place that knows MyGo's UI.
//
// It mounts the editor, turns a projection into the editor's replacements,
// line styles and token faces, and binds the window's shortcuts. The Markdown
// and projection packages under it never import ui, style or editor.View, so a
// MyGo major version changes this package alone.
package shell

import (
	"fmt"
	"net/url"
	"sort"
	"time"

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

	// revision changes when the file's saved state does, so the filename's
	// unsaved mark follows a save: Buffer.MarkSaved does not change the
	// buffer version that mark otherwise reads.
	revision *ui.Signal[uint64]

	// parsed and runs are the projection's source: rebuilt by Apply, read by
	// the command shortcuts and the tokenizer. Everything runs on the UI
	// thread, so they need no lock.
	parsed *markdown.Doc
	runs   [][]projection.Run

	// onSaved runs after a successful save, for the recovery copy to discard.
	onSaved func()

	// hint is the destination of the link under the pointer, shown while the
	// pointer is on it, and hoverLink the link's bytes, filled while Cmd is
	// held over it.
	hint      *ui.Signal[string]
	hoverLink *ui.Signal[markdown.Range]

	// images reads and decodes block images off the UI thread; ctx and editor
	// are what a finished decode posts through to refresh them.
	images  *imageLoader
	ctx     *ui.Context
	editor  ui.Element
	mounted bool
}

// New returns an app editing doc, revealing syntax a construct at a time.
func New(doc *document.Document) *App {
	a := &App{
		doc:       doc,
		st:        &editor.State{Buffer: doc.Buffer(), SoftWrap: true, LineNumbers: editor.LineNumbersOff},
		mode:      projection.RevealSpan,
		status:    ui.NewSignal(""),
		revision:  ui.NewSignal[uint64](0),
		hint:      ui.NewSignal(""),
		hoverLink: ui.NewSignal[markdown.Range](markdown.Range{}),
		images:    newImageLoader(),
	}
	doc.Buffer().SetLanguage(&editor.Language{
		Name: "Markdown",
		Tokenizer: editor.HighlighterFunc(func(editor.Snapshot, func()) editor.Highlighter {
			return &faces{a: a}
		}),
	})
	return a
}

// State returns the editor's state, for the view and for tests.
func (a *App) State() *editor.State { return a.st }

// Document returns the document being edited.
func (a *App) Document() *document.Document { return a.doc }

// Status returns the message the status bar shows.
func (a *App) Status() string { return a.status.Get() }

// SetStatus shows a message in the status bar.
func (a *App) SetStatus(msg string) { a.status.Set(msg) }

// SetOnSaved sets what runs after a successful save.
func (a *App) SetOnSaved(fn func()) { a.onSaved = fn }

// Mount builds the window's view. It runs once: the editor is a retained
// element, and the projection is an effect that runs again when the text or
// the selections change.
func (a *App) Mount() {
	a.ctx = ui.Current()
	a.images.setPost(func() {
		a.ctx.Post(func() {
			a.images.refreshPosted()
			a.refreshImages()
		})
	})
	ui.OnCleanup(func() {
		a.mounted = false
		a.images.close()
	})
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
	a.st.OnInput = a.onInput
	a.st.OnDefinition = a.openLink
	a.st.NoDefinitionLink = true
	ui.Column().Style(page).Children(func() {
		a.editor = editor.View(a.st).Style(fill)
		a.editor.Focus()
		a.mounted = true
		ui.Row().Style(statusRow).Children(func() {
			ui.Text(func() string {
				a.st.Version()
				a.revision.Get()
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
			ui.Text(func() string {
				if h := a.hint.Get(); h != "" {
					return h
				}
				return a.status.Get()
			}).Style(small)
		})
	})
}

// WaitImages waits until every block image asked for so far has been read and
// decoded. It is for tests and shutdown; the UI never waits on a decode.
func (a *App) WaitImages() { a.images.wait() }

// refreshImages redraws the editor after a decode landed: Apply reads the
// cache and hands the new block heights over, and the relayout asks for the
// frame that shows the picture. It runs on the UI thread, posted by the
// loader, once per finished image.
func (a *App) refreshImages() {
	if !a.mounted {
		return
	}
	a.Apply()
	a.editor.Relayout()
}

// Apply recomputes the projection from the buffer and the selections and hands
// it to the editor. It reads the buffer, never writes it.
func (a *App) Apply() {
	doc := markdown.Parse(a.doc.Src())
	a.parsed = doc
	sels := a.st.Selections()
	selections := make([]projection.Selection, 0, len(sels))
	for _, sel := range sels {
		selections = append(selections, projection.Selection{Anchor: sel.Anchor, Head: sel.Head})
	}
	res := projection.Build(doc, selections, a.mode)

	rs := make([]editor.Replacement, 0, len(res.Replacements)+len(res.QuoteBars)+len(res.TaskBoxes))
	for _, r := range res.Replacements {
		rep := editor.Replacement{Start: r.Start, End: r.End, Text: r.Text}
		if r.Invisible {
			// Painted in the editor's background: the text holds its width
			// without ink. A quote is revealed whenever a selection touches
			// it, so the pad never shows through a selection.
			rep.Color = s.Palette.Background
		}
		rs = append(rs, rep)
	}
	// A quote prefix becomes a continuous left border, as Typora draws it: a
	// bar fills the row, so adjacent quote lines join, and a press falls
	// through to the text because the replacement is not interactive.
	for _, b := range res.QuoteBars {
		rs = append(rs, editor.Replacement{
			Start: b.Start, End: b.End, Width: quoteBarWidth,
			Content: func(e ui.Element, _ editor.Replacement) {
				e.Children(func() { ui.Box().Style(quoteBar) })
			},
		})
	}
	// A task's box becomes a real check box, which a click toggles in the
	// source through the editor's buffer, one undo step for one click.
	for _, b := range res.TaskBoxes {
		box := b
		checked := box.Checked
		rs = append(rs, editor.Replacement{
			Start: box.Start, End: box.End, Width: taskBoxWidth,
			Interactive: true,
			Content: func(e ui.Element, r editor.Replacement) {
				a.drawTaskBox(e, r, checked)
			},
		})
	}
	sort.SliceStable(rs, func(i, j int) bool {
		if rs[i].Start != rs[j].Start {
			return rs[i].Start < rs[j].Start
		}
		return rs[i].End > rs[j].End
	})
	a.st.SetReplacements(rs)

	styles := make([]editor.LineStyle, 0, len(res.Headings))
	for _, h := range res.Headings {
		styles = append(styles, editor.LineStyle{
			Line: h.Line,
			Font: editor.Font{Size: headingSize(h.Level), Weight: 700},
		})
	}
	for _, c := range res.Code {
		for line := c.First; line <= c.Last; line++ {
			styles = append(styles, editor.LineStyle{Line: line, Font: editor.Font{Family: "monospace"}})
		}
	}
	blocks := make([]editor.Block, 0, len(res.Tables)+len(res.Rules)+len(res.Images))
	for _, t := range res.Tables {
		table := t
		blocks = append(blocks, editor.Block{
			Line:    table.First,
			Height:  float32(len(table.Rows))*28 + 8,
			Label:   "Table",
			Content: func(e ui.Element, _ editor.Block) { drawTable(e, table) },
		})
	}
	for _, r := range res.Rules {
		blocks = append(blocks, editor.Block{
			Line:   r.Line,
			Height: 17,
			Label:  "Thematic break",
			Content: func(e ui.Element, _ editor.Block) {
				e.Style(ruleBox).Children(func() {
					ui.Box().Style(ruleLine)
				})
			},
		})
	}
	for _, img := range res.Images {
		blocks = append(blocks, a.imageBlock(img))
	}
	a.st.SetBlocks(blocks)
	a.st.SetLineStyles(styles)
	a.runs = lineRuns(doc, res.Runs)
}

// lineRuns splits runs that cross a line into per-line runs, relative to the
// line's first byte, which is what a token of a line counts from.
func lineRuns(doc *markdown.Doc, runs []projection.Run) [][]projection.Run {
	out := make([][]projection.Run, lineCount(doc))
	for _, r := range runs {
		first := doc.LineOf(r.Start)
		last := doc.LineOf(max(r.Start, r.End-1))
		for line := first; line <= last && line < len(out); line++ {
			start := max(r.Start, doc.LineStart(line))
			end := min(r.End, doc.LineEnd(line))
			if end <= start {
				continue
			}
			out[line] = append(out[line], projection.Run{
				Start: start - doc.LineStart(line),
				End:   end - doc.LineStart(line),
				Kind:  r.Kind,
			})
		}
	}
	return out
}

func lineCount(doc *markdown.Doc) int {
	return doc.LineOf(len(doc.Src())) + 1
}

// ToggleBold wraps or unwraps the current selection in "**" as one undo step.
func (a *App) ToggleBold() {
	sel := editing.ToggleEmphasis(a.doc.Buffer(), a.st.Selection(), "**")
	a.st.SetSelections(sel)
	a.Apply()
}

// Save writes the document back, unless the file changed on disk under it.
func (a *App) Save() {
	if err := a.doc.CanSave(); err != nil {
		a.status.Set("Not saved: " + err.Error())
		return
	}
	if err := a.doc.Save(); err != nil {
		a.status.Set("Save failed: " + err.Error())
		return
	}
	a.bumpRevision()
	a.status.Set("Saved")
	if a.onSaved != nil {
		a.onSaved()
	}
}

// bumpRevision tells the filename that the saved state changed.
func (a *App) bumpRevision() { a.revision.Set(a.revision.Get() + 1) }

// openLink opens the link under the byte offset, for Cmd+click and F12. Only
// addresses a browser or mail client takes are opened; a relative path or an
// anchor is left alone in M1.
func (a *App) openLink(offset int) {
	dest, ok := a.linkAt(offset)
	if !ok {
		return
	}
	a.openURL(dest)
}

// openURL hands an address to the system. It says nothing in the status bar:
// opening a link is an action, not a command result worth leaving behind.
func (a *App) openURL(dest string) {
	if url, ok := openableURL(dest); ok {
		ui.Current().OpenURL(url)
	}
}

// linkAt returns the destination of the link at the offset.
func (a *App) linkAt(offset int) (string, bool) {
	if a.parsed == nil {
		return "", false
	}
	return a.parsed.LinkAt(offset)
}

// openableURL reports whether an address is one to hand to the system: a web
// page or a mail address, and nothing else in M1.
func openableURL(dest string) (string, bool) {
	u, err := url.Parse(dest)
	if err != nil {
		return "", false
	}
	switch u.Scheme {
	case "http", "https", "mailto":
		return dest, true
	}
	return "", false
}

// drawTable shows a table's grid in place of its source lines: a header row
// in bold, then one row per line, columns of equal share.
func drawTable(e ui.Element, t markdown.Table) {
	e.Style(s.Padding(6, 0)).Children(func() {
		ui.Column().Style(tableBox).Children(func() {
			for i, row := range t.Rows {
				ui.Row().Style(tableLine).Children(func() {
					for _, cell := range row {
						style := tableCell
						if i == 0 && t.Header {
							style = s.Of(style, s.FontWeight(s.Bold))
						}
						ui.Text(cell).Style(style)
					}
				})
			}
		})
	})
}

var (
	tableBox  = s.Of(s.Width(s.Fill), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(6))
	tableLine = s.Of(s.Direction(s.Horizontal), s.Padding(4, 8), s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(s.Palette.Border))
	tableCell = s.Of(s.Grow(1), s.FontSize(13))
	ruleBox   = s.Of(s.Width(s.Fill), s.Padding(8, 0))
	ruleLine  = s.Of(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))

	// quoteBar fills a quote line's row with Typora's 4 DIP left border. The
	// replacement is 19 DIPs wide, so the text keeps 15 DIPs of padding after
	// the border.
	quoteBar = s.Of(s.Width(s.Fill), s.Height(s.Fill),
		s.BorderWidth(0, 0, 0, quoteBorderWidth), s.BorderColor(s.Palette.Border))
	taskCell = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Direction(s.Horizontal),
		s.Align(s.Center), s.Justify(s.Start), s.Cursor(s.CursorPointer))
	checkMark = s.Of(s.FontSize(10), s.FontWeight(s.Bold), s.TextColor(s.Palette.AccentText))
)

const (
	// quoteBarWidth is the gap from a quote's border to its text: Typora's
	// 4 px border and 15 px padding.
	quoteBarWidth = 19
	// quoteBorderWidth is the width of the quote's left border.
	quoteBorderWidth = 4
	// taskBoxWidth is the room a task's check box takes before its text.
	taskBoxWidth = 20
	// taskBoxSize is the side of the check box itself.
	taskBoxSize = 14
)

// taskLabel names a task's check box: what a click should do, as Typora's
// checkbox does and assistive technology reads.
func taskLabel(checked bool) string {
	if checked {
		return "Done"
	}
	return "Not done"
}

// drawTaskBox draws a task's check box as a real control: an empty outlined
// box, or one filled with the accent and a check mark. The whole 20 DIP cell
// toggles, margins included, so no part of it is dead; the check box itself is
// the named control assistive technology reads. The replacements are set anew
// on every Apply, which builds the cell with the source's current state.
func (a *App) drawTaskBox(e ui.Element, r editor.Replacement, checked bool) {
	label := taskLabel(checked)
	box := s.Of(s.Width(taskBoxSize), s.Height(taskBoxSize), s.Radius(3),
		s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
		s.Cursor(s.CursorPointer))
	if checked {
		box = s.Of(box, s.Background(s.Palette.Accent))
	} else {
		box = s.Of(box, s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	}
	e.Style(taskCell).KeepFocus().OnClick(func() { a.toggleTask(r.Start) }).Children(func() {
		ui.Box().Style(box).Role(ui.RoleCheckBox).Label(label).Checked(checked).
			Children(func() {
				if checked {
					ui.Text("✓").Style(checkMark)
				}
			})
	})
}

// toggleTask flips a task's check box in the source as one undo step, the
// caret and selection staying where they are: the edit is the editor's, not a
// command that moves the caret.
func (a *App) toggleTask(start int) {
	buf := a.doc.Buffer()
	if start < 0 || start+3 > buf.Len() {
		return
	}
	box := buf.Slice(start, start+3)
	if box[0] != '[' || box[2] != ']' {
		return
	}
	text := "x"
	switch box[1] {
	case ' ':
	case 'x', 'X':
		text = " "
	default:
		return // not a check box the parser gave us
	}
	buf.Edit(editor.Edit{Start: start + 1, End: start + 2, Text: text})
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

// faces styles the runs of each line as bold, italic or code, through the
// editor's token pipeline: a token's End is a source byte of its line, which
// the editor maps onto the text it shows once markers are hidden.
type faces struct{ a *App }

func (f *faces) Edit(editor.Snapshot, editor.Snapshot, []editor.Change) {}

func (f *faces) Highlight(int, time.Duration) bool { return true }

func (f *faces) Tokens(i int, text string, dst []editor.Token) ([]editor.Token, bool) {
	if i < 0 || i >= len(f.a.runs) {
		return dst[:0], true
	}
	return tokenRuns(dst[:0], text, f.a.runs[i]), true
}

// tokenRuns turns a line's runs into the editor's tokens: each token ends where
// the next begins, and the gaps between runs are plain text.
func tokenRuns(dst []editor.Token, text string, runs []projection.Run) []editor.Token {
	at := 0
	for _, r := range runs {
		start, end := max(0, min(r.Start, len(text))), max(0, min(r.End, len(text)))
		if end <= at {
			continue
		}
		if start > at {
			dst = append(dst, editor.Token{End: start, Kind: editor.TokenText})
		}
		dst = append(dst, editor.Token{End: end, Kind: tokenKind(r.Kind)})
		at = end
	}
	if at > 0 && at < len(text) {
		dst = append(dst, editor.Token{End: len(text), Kind: editor.TokenText})
	}
	return dst
}

func tokenKind(k markdown.Kind) editor.TokenKind {
	switch k {
	case markdown.Strong:
		return editor.TokenStrong
	case markdown.Emphasis:
		return editor.TokenEmphasis
	case markdown.Code:
		return editor.TokenCode
	}
	return editor.TokenText
}
