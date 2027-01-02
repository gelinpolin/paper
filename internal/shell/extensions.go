package shell

import (
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/markdown"
	"github.com/gelinpolin/paper/internal/projection"
)

// Alert callout icons, monochrome SVG inheriting the callout accent colour.
var (
	alertNoteIcon = svgIcon(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="M12 16v-4"/><path d="M12 8h.01"/></svg>`)
	alertTipIcon  = svgIcon(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M15 14c.2-1 .7-1.7 1.5-2.5 1-.9 1.5-2.2 1.5-3.5A6 6 0 0 0 6 8c0 1 .2 2.2 1.5 3.5.7.8 1.3 1.5 1.5 2.5"/><path d="M9 18h6"/><path d="M10 22h4"/></svg>`)
	alertImpIcon  = svgIcon(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 2 4 6v6c0 5 3.5 8.5 8 10 4.5-1.5 8-5 8-10V6Z"/><path d="M12 8v4"/><path d="M12 16h.01"/></svg>`)
	alertWarnIcon = svgIcon(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m21.7 18-8-14a2 2 0 0 0-3.4 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.7-3Z"/><path d="M12 9v4"/><path d="M12 17h.01"/></svg>`)
	alertCautIcon = svgIcon(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M7.86 2h8.28L22 7.86v8.28L16.14 22H7.86L2 16.14V7.86Z"/><path d="M12 8v4"/><path d="M12 16h.01"/></svg>`)
)

// alertAccent is one GitHub-style callout accent colour, light and dark.
func alertAccent(kind string) s.Color {
	switch kind {
	case "tip":
		return s.LightDark(s.Hex("#1a7f37"), s.Hex("#3fb950"))
	case "important":
		return s.LightDark(s.Hex("#8250df"), s.Hex("#a371f7"))
	case "warning":
		return s.LightDark(s.Hex("#9a6700"), s.Hex("#d29922"))
	case "caution":
		return s.LightDark(s.Hex("#cf222e"), s.Hex("#f85149"))
	}
	return s.LightDark(s.Hex("#0969da"), s.Hex("#58a6ff"))
}

func alertIcon(kind string) *ui.SVG {
	switch kind {
	case "tip":
		return alertTipIcon
	case "important":
		return alertImpIcon
	case "warning":
		return alertWarnIcon
	case "caution":
		return alertCautIcon
	}
	return alertNoteIcon
}

// quoteBarFor styles a quote prefix bar: the regular border for a quote, or
// the callout accent colour for a GitHub alert.
func quoteBarFor(alert string) s.Attr {
	if alert == "" {
		return quoteBar
	}
	return s.Of(quoteBar, s.BorderColor(alertAccent(alert)))
}

const (
	alertHeaderHeight = 32
	tocRowHeight      = 26
	footnoteLineH     = 20
	frontmatterMax    = 20
)

// alertBlock draws a GitHub alert's title row in place of its hidden marker
// line: accent left border, icon and title. Body lines keep their colored
// quote bar from the projection.
func (a *App) alertBlock(al projection.Alert) editor.Block {
	accent := a.alertAccent(al.Kind)
	title := al.Title
	if title == "" {
		title = markdown.AlertTitle(al.Kind)
	}
	icon := alertIcon(al.Kind)
	var label string
	if title == "" {
		// The fallback is a literal call so catalog coverage checks catch it.
		title = a.t("Alert")
		label = title
	} else {
		title = a.t(title)
		label = a.tf("%s alert", title)
	}
	return editor.Block{
		Line: al.Line, Above: true, Height: alertHeaderHeight, Label: label,
		Content: func(e ui.Element, _ editor.Block) {
			e.Style(s.Of(s.Width(s.Fill), s.Height(alertHeaderHeight),
				s.Direction(s.Horizontal), s.Align(s.Center),
				s.BorderWidth(0, 0, 0, quoteBorderWidth), s.BorderColor(accent),
				s.Padding(0, 0, 0, 15))).Children(func() {
				ui.Icon(icon).Style(s.Of(s.Width(16), s.Height(16), s.TextColor(accent)))
				ui.Text(title).Style(s.Of(s.FontSize(14), s.FontWeight(s.Bold),
					s.TextColor(accent), s.Padding(0, 0, 0, 6)))
			})
		},
	}
}

// footnoteRefReplacement draws a resolved "[^label]" reference as a small
// superscript link-like number in place of the hidden source. A click reveals
// and scrolls to the definition line by moving the caret there; the buffer is
// never edited.
func (a *App) footnoteRefReplacement(fr projection.FootnoteRef) editor.Replacement {
	text := "*"
	if fr.Number > 0 {
		text = strconv.Itoa(fr.Number)
	}
	size := documentFontSize * scriptSizeScale
	family := ""
	if a.ctx != nil {
		family = ui.Untrack(func() string { return a.ctx.Theme().Font })
	}
	shift := documentFontSize * scriptSuperShift
	width := scriptTextWidth(text, family, size)
	label := a.tf("Footnote %s: %s", text, fr.Label)
	return editor.Replacement{
		Start: fr.Start, End: fr.End, Width: width, Label: label, Interactive: true,
		Content: func(e ui.Element, _ editor.Replacement) {
			e.Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Direction(s.Horizontal),
				s.Align(s.Center), s.Justify(s.Start))).
				KeepFocus().Role(ui.RoleLink).Label(label).
				OnClick(func() { a.jumpToFootnote(fr.Label) }).Children(func() {
				ui.Text(text).Style(s.Of(s.Font(family), s.FontSize(size),
					s.BaselineShift(shift), s.TextColor(a.linkColor())))
			})
		},
	}
}

// footnoteBadgeReplacement draws the numbered badge that replaces a footnote
// definition's hidden "[^label]: " prefix. A click reveals and scrolls to the
// first reference line by moving the caret there; the buffer is never edited.
func (a *App) footnoteBadgeReplacement(fn projection.Footnote) editor.Replacement {
	text := "•"
	if fn.Number > 0 {
		text = strconv.Itoa(fn.Number) + "."
	}
	size := documentFontSize
	family := ""
	if a.ctx != nil {
		family = ui.Untrack(func() string { return a.ctx.Theme().Font })
	}
	width := scriptTextWidth(text, family, size*0.9) + 4
	label := a.tf("Footnote definition: %s", fn.Label)
	if fn.Number > 0 {
		label = a.tf("Footnote %d definition: %s", fn.Number, fn.Label)
	}
	return editor.Replacement{
		Start: fn.MarkerStart, End: fn.MarkerEnd, Width: width, Label: label, Interactive: true,
		Content: func(e ui.Element, _ editor.Replacement) {
			e.Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Direction(s.Horizontal),
				s.Align(s.Center), s.Justify(s.Start), s.Padding(0, 4, 0, 0))).
				KeepFocus().Role(ui.RoleLink).Label(label).
				OnClick(func() { a.jumpToFootnoteRef(fn.Label) }).Children(func() {
				ui.Text(text).Style(s.Of(s.Font(family), s.FontSize(size*0.9),
					s.FontWeight(s.Bold), s.TextColor(a.linkColor())))
			})
		},
	}
}

// jumpToFootnote reveals the first definition of label and scrolls to it.
func (a *App) jumpToFootnote(label string) {
	doc := a.ensureParsed()
	line, ok := doc.FootnoteLine(label)
	if !ok {
		return
	}
	off := doc.LineStart(line)
	a.st.SetSelections(editor.Selection{Anchor: off, Head: off})
	a.Apply()
	a.scrollToLine(line)
	if a.mounted {
		a.editor.Focus()
	}
}

// jumpToFootnoteRef reveals the first reference to label and scrolls to it.
func (a *App) jumpToFootnoteRef(label string) {
	doc := a.ensureParsed()
	rng, ok := doc.FootnoteRefRange(label)
	if !ok {
		return
	}
	line := doc.LineOf(rng.Start)
	a.st.SetSelections(editor.Selection{Anchor: rng.Start, Head: rng.Start})
	a.Apply()
	a.scrollToLine(line)
	if a.mounted {
		a.editor.Focus()
	}
}

// frontmatterBlock draws front matter as a distinct metadata card in place of
// its hidden source lines: a format header and the raw metadata lines. At most
// frontmatterMax lines show; the rest are summarized, and a caret in the block
// reveals the exact source.
func (a *App) frontmatterBlock(fm projection.Frontmatter) editor.Block {
	var lines []string
	if a.parsed != nil {
		if meta, ok := a.parsed.FrontMatter(); ok {
			lines = meta.Lines
		}
	}
	shown := lines
	more := 0
	if len(shown) > frontmatterMax {
		more = len(shown) - frontmatterMax
		shown = shown[:frontmatterMax]
	}
	rows := len(shown)
	if more > 0 {
		rows++
	}
	height := float32(34 + rows*footnoteLineH + 8)
	format := strings.ToUpper(fm.Format)
	if format == "" {
		format = "YAML"
	}
	header := a.tf("%s front matter", format)
	label := a.t("Front matter")
	if fm.Title != "" {
		label = a.tf("Front matter: %s", fm.Title)
	}
	return editor.Block{
		Line: fm.First, Above: true, Height: height, Label: label,
		Content: func(e ui.Element, _ editor.Block) {
			e.Style(s.Of(s.Width(s.Fill), s.Height(height))).Children(func() {
				ui.Column().Style(s.Of(s.Width(s.Fill), s.Direction(s.Vertical),
					s.Padding(8, 12, 8, 12), s.Background(s.Palette.Surface),
					s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(6))).Children(func() {
					ui.Text(header).Style(s.Of(s.FontSize(11), s.FontWeight(s.Bold),
						s.TextColor(s.Palette.TextMuted)))
					for _, raw := range shown {
						ui.Text(raw).Style(s.Of(s.Font("monospace"), s.FontSize(13),
							s.TextColor(s.Palette.Text)))
					}
					if more > 0 {
						ui.Text(a.tf("… %d more metadata line(s)", more)).
							Style(s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted)))
					}
				})
			})
		},
	}
}

// tocBlock draws an in-place table of contents from the document's current
// headings. Entries are link-styled rows indented by heading level; a click
// scrolls to the heading without moving the selection or editing the source.
func (a *App) tocBlock(t projection.TOC) editor.Block {
	rows := len(t.Entries)
	if rows == 0 {
		rows = 1
	}
	height := float32(16 + rows*tocRowHeight)
	entries := t.Entries
	label := a.t("Table of contents")
	return editor.Block{
		Line: t.Line, Above: true, Height: height, Label: label, Interactive: true,
		Content: func(e ui.Element, _ editor.Block) {
			e.Style(s.Of(s.Width(s.Fill), s.Height(height))).Children(func() {
				ui.Column().Style(s.Of(s.Width(s.Fill), s.Direction(s.Vertical),
					s.Padding(8, 0, 8, 0))).Children(func() {
					if len(entries) == 0 {
						ui.Row().Style(s.Of(s.Width(s.Fill), s.Height(tocRowHeight),
							s.Direction(s.Horizontal), s.Align(s.Center), s.Padding(0, 0, 0, 8))).Children(func() {
							ui.Text(a.t("No headings")).Style(s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted)))
						})
						return
					}
					for _, entry := range entries {
						ent := entry
						text := a.outlineLabel(ent.Text)
						level := max(1, min(ent.Level, 6))
						indent := float32(8) + float32(level-1)*outlineIndentStep
						ui.Row().Style(s.Of(s.Width(s.Fill), s.Height(tocRowHeight),
							s.Direction(s.Horizontal), s.Align(s.Center),
							s.Padding(0, 0, 0, indent), s.Cursor(s.CursorPointer))).
							KeepFocus().Role(ui.RoleLink).Label(text).
							OnClick(func() {
								a.scrollToLine(ent.Line)
								if a.mounted {
									a.editor.Focus()
								}
							}).Children(func() {
							ui.Text(text).Style(s.Of(s.FontSize(14), s.TextColor(a.linkColor())))
						})
					}
				})
			})
		},
	}
}
