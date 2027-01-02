package shell

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// themeSpec is one named coding palette: the MyGo UI chrome palette, the app's
// Markdown semantic colors (links, inline code, alerts) and the editor's
// syntax token colors. System, Light and Dark keep their existing MyGo/adaptive
// colors and are not listed here.
type themeSpec struct {
	id      string
	dark    bool
	palette ui.Theme
	link    s.Color
	code    s.Color
	alerts  [5]s.Color
	syntax  syntaxColors
}

type syntaxColors struct {
	keyword, typ, function, property, regexp, comment, deleted s.Color
}

type themeUIInput struct {
	background, surface, border, text, muted string
	accent, danger, warning, success         string
}

type alertInput struct {
	note, tip, important, warning, caution string
}

type syntaxInput struct {
	keyword, typ, function, property, regexp, comment, deleted string
}

// Alert kind order in themeSpec.alerts.
const (
	alertNote = iota
	alertTip
	alertImportant
	alertWarning
	alertCaution
)

func newThemeSpec(id string, dark bool, p themeUIInput, link, code string, a alertInput, syn syntaxInput) *themeSpec {
	base := *ui.LightTheme()
	if dark {
		base = *ui.DarkTheme()
	}
	th := base
	th.Dark = dark
	th.Background = s.Hex(p.background)
	th.Surface = s.Hex(p.surface)
	th.Text = s.Hex(p.text)
	th.TextMuted = s.Hex(p.muted)
	th.SurfaceHover = th.Surface.Mix(th.Text, 0.08)
	th.SurfacePressed = th.Surface.Mix(th.Text, 0.15)
	th.Border = s.Hex(p.border)
	th.Danger = s.Hex(p.danger)
	th.Warning = s.Hex(p.warning)
	th.Success = s.Hex(p.success)
	th.InactiveAccent = s.Hex(p.muted)
	themed := th.WithAccent(s.Hex(p.accent))
	return &themeSpec{
		id:      id,
		dark:    dark,
		palette: *themed,
		link:    s.Hex(link),
		code:    s.Hex(code),
		alerts: [5]s.Color{
			s.Hex(a.note), s.Hex(a.tip), s.Hex(a.important), s.Hex(a.warning), s.Hex(a.caution),
		},
		syntax: syntaxColors{
			keyword:  s.Hex(syn.keyword),
			typ:      s.Hex(syn.typ),
			function: s.Hex(syn.function),
			property: s.Hex(syn.property),
			regexp:   s.Hex(syn.regexp),
			comment:  s.Hex(syn.comment),
			deleted:  s.Hex(syn.deleted),
		},
	}
}

var themeSpecs = map[string]*themeSpec{
	ThemeGitHubLight: newThemeSpec(ThemeGitHubLight, false,
		themeUIInput{
			background: "#ffffff", surface: "#f6f8fa", border: "#d0d7de",
			text: "#1f2328", muted: "#656d76", accent: "#0969da",
			danger: "#cf222e", warning: "#9a6700", success: "#1a7f37",
		}, "#0969da", "#0a3069",
		alertInput{note: "#0969da", tip: "#1a7f37", important: "#8250df", warning: "#9a6700", caution: "#cf222e"},
		syntaxInput{keyword: "#cf222e", typ: "#953800", function: "#8250df", property: "#0550ae", regexp: "#116329", comment: "#6e7781", deleted: "#82071e"},
	),
	ThemeGitHubDark: newThemeSpec(ThemeGitHubDark, true,
		themeUIInput{
			background: "#0d1117", surface: "#161b22", border: "#30363d",
			text: "#e6edf3", muted: "#8b949e", accent: "#58a6ff",
			danger: "#f85149", warning: "#d29922", success: "#3fb950",
		}, "#58a6ff", "#a5d6ff",
		alertInput{note: "#58a6ff", tip: "#3fb950", important: "#a371f7", warning: "#d29922", caution: "#f85149"},
		syntaxInput{keyword: "#ff7b72", typ: "#ffa657", function: "#d2a8ff", property: "#79c0ff", regexp: "#7ee787", comment: "#8b949e", deleted: "#ffa198"},
	),
	ThemeOneDark: newThemeSpec(ThemeOneDark, true,
		themeUIInput{
			background: "#282c34", surface: "#21252b", border: "#3e4451",
			text: "#abb2bf", muted: "#9097a5", accent: "#61afef",
			danger: "#e06c75", warning: "#d19a66", success: "#98c379",
		}, "#61afef", "#98c379",
		alertInput{note: "#61afef", tip: "#98c379", important: "#c678dd", warning: "#d19a66", caution: "#e06c75"},
		syntaxInput{keyword: "#c678dd", typ: "#e5c07b", function: "#61afef", property: "#e06c75", regexp: "#56b6c2", comment: "#8b92a0", deleted: "#e06c75"},
	),
	ThemeDracula: newThemeSpec(ThemeDracula, true,
		themeUIInput{
			background: "#282a36", surface: "#21222c", border: "#44475a",
			text: "#f8f8f2", muted: "#8b93b8", accent: "#bd93f9",
			danger: "#ff5555", warning: "#ffb86c", success: "#50fa7b",
		}, "#8be9fd", "#f1fa8c",
		alertInput{note: "#8be9fd", tip: "#50fa7b", important: "#bd93f9", warning: "#ffb86c", caution: "#ff5555"},
		syntaxInput{keyword: "#ff79c6", typ: "#8be9fd", function: "#50fa7b", property: "#bd93f9", regexp: "#ff79c6", comment: "#8b93b8", deleted: "#ff5555"},
	),
	ThemeNord: newThemeSpec(ThemeNord, true,
		themeUIInput{
			background: "#2e3440", surface: "#3b4252", border: "#4c566a",
			text: "#eceff4", muted: "#81a1c1", accent: "#88c0d0",
			danger: "#bf616a", warning: "#ebcb8b", success: "#a3be8c",
		}, "#88c0d0", "#a3be8c",
		alertInput{note: "#88c0d0", tip: "#a3be8c", important: "#b48ead", warning: "#ebcb8b", caution: "#bf616a"},
		syntaxInput{keyword: "#81a1c1", typ: "#8fbcbb", function: "#88c0d0", property: "#8fbcbb", regexp: "#ebcb8b", comment: "#7b88a1", deleted: "#bf616a"},
	),
	ThemeSolarizedLight: newThemeSpec(ThemeSolarizedLight, false,
		themeUIInput{
			background: "#fdf6e3", surface: "#eee8d5", border: "#d3cbb7",
			text: "#586e75", muted: "#657b83", accent: "#268bd2",
			danger: "#dc322f", warning: "#b58900", success: "#859900",
		}, "#268bd2", "#2aa198",
		alertInput{note: "#268bd2", tip: "#859900", important: "#6c71c4", warning: "#b58900", caution: "#dc322f"},
		syntaxInput{keyword: "#859900", typ: "#b58900", function: "#268bd2", property: "#cb4b16", regexp: "#d33682", comment: "#657b83", deleted: "#dc322f"},
	),
	ThemeSolarizedDark: newThemeSpec(ThemeSolarizedDark, true,
		themeUIInput{
			background: "#002b36", surface: "#073642", border: "#0f4a56",
			text: "#93a1a1", muted: "#7d9296", accent: "#268bd2",
			danger: "#dc322f", warning: "#b58900", success: "#859900",
		}, "#268bd2", "#2aa198",
		alertInput{note: "#268bd2", tip: "#859900", important: "#6c71c4", warning: "#b58900", caution: "#dc322f"},
		syntaxInput{keyword: "#859900", typ: "#b58900", function: "#268bd2", property: "#cb4b16", regexp: "#d33682", comment: "#7d9296", deleted: "#dc322f"},
	),
	ThemeMonokai: newThemeSpec(ThemeMonokai, true,
		themeUIInput{
			background: "#272822", surface: "#1e1f1c", border: "#49483e",
			text: "#f8f8f2", muted: "#8a8672", accent: "#a6e22e",
			danger: "#f92672", warning: "#e6db74", success: "#a6e22e",
		}, "#66d9ef", "#e6db74",
		alertInput{note: "#66d9ef", tip: "#a6e22e", important: "#ae81ff", warning: "#e6db74", caution: "#f92672"},
		syntaxInput{keyword: "#f92672", typ: "#66d9ef", function: "#a6e22e", property: "#fd971f", regexp: "#e6db74", comment: "#8a8672", deleted: "#f92672"},
	),
	ThemeTokyoNight: newThemeSpec(ThemeTokyoNight, true,
		themeUIInput{
			background: "#1a1b26", surface: "#16161e", border: "#3b4261",
			text: "#c0caf5", muted: "#828cb5", accent: "#7aa2f7",
			danger: "#f7768e", warning: "#e0af68", success: "#9ece6a",
		}, "#7aa2f7", "#9ece6a",
		alertInput{note: "#7aa2f7", tip: "#9ece6a", important: "#bb9af7", warning: "#e0af68", caution: "#f7768e"},
		syntaxInput{keyword: "#bb9af7", typ: "#2ac3de", function: "#7aa2f7", property: "#73daca", regexp: "#b4f9f8", comment: "#7a85b0", deleted: "#f7768e"},
	),
	ThemeCatppuccinMocha: newThemeSpec(ThemeCatppuccinMocha, true,
		themeUIInput{
			background: "#1e1e2e", surface: "#181825", border: "#313244",
			text: "#cdd6f4", muted: "#a6adc8", accent: "#cba6f7",
			danger: "#f38ba8", warning: "#f9e2af", success: "#a6e3a1",
		}, "#89b4fa", "#a6e3a1",
		alertInput{note: "#89b4fa", tip: "#a6e3a1", important: "#cba6f7", warning: "#f9e2af", caution: "#f38ba8"},
		syntaxInput{keyword: "#cba6f7", typ: "#f9e2af", function: "#89b4fa", property: "#89dceb", regexp: "#f5c2e7", comment: "#7f849c", deleted: "#f38ba8"},
	),
}

// activeTheme returns the selected named coding theme spec, or nil for System,
// Light and Dark, which follow MyGo's adaptive LightDark colors.
func (a *App) activeTheme() *themeSpec {
	if a == nil {
		return nil
	}
	return themeSpecs[normalizeTheme(a.theme)]
}

func alertSlot(kind string) int {
	switch kind {
	case "tip":
		return alertTip
	case "important":
		return alertImportant
	case "warning":
		return alertWarning
	case "caution":
		return alertCaution
	}
	return alertNote
}

// linkColorForTheme returns the link label colour for the active theme.
func (a *App) linkColor() s.Color {
	if t := a.activeTheme(); t != nil {
		return t.link
	}
	return linkColor()
}

// alertAccentForTheme returns the callout accent colour for the active theme.
func (a *App) alertAccent(kind string) s.Color {
	if t := a.activeTheme(); t != nil {
		return t.alerts[alertSlot(kind)]
	}
	return alertAccent(kind)
}

func (a *App) quoteBarFor(alert string) s.Attr {
	if alert == "" {
		return quoteBar
	}
	return s.Of(quoteBar, s.BorderColor(a.alertAccent(alert)))
}

// editorThemeForActive returns the editor theme template for the active theme.
func (a *App) editorTheme() *editor.Theme {
	if t := a.activeTheme(); t != nil {
		return t.editorTheme()
	}
	return editorTheme()
}

// editorTheme builds the named theme's editor template: MyGo's default layout
// colors derived from the palette, the app's prose combination faces, and the
// theme's syntax token colors.
func (t *themeSpec) editorTheme() *editor.Theme {
	th := editor.DefaultTheme(&t.palette)
	text := t.palette.Text
	code := t.code
	link := t.link
	syn := t.syntax

	th.Tokens[editor.TokenText] = editor.TokenStyle{Color: text}
	th.Tokens[editor.TokenStrong] = editor.TokenStyle{Color: text, Bold: true}
	th.Tokens[editor.TokenEmphasis] = editor.TokenStyle{Color: text, Italic: true}
	th.Tokens[editor.TokenVariable] = editor.TokenStyle{Color: text, Strikethrough: true}
	th.Tokens[editor.TokenPunctuation] = editor.TokenStyle{Color: text, Bold: true, Italic: true}
	th.Tokens[editor.TokenConstant] = editor.TokenStyle{Color: text, Bold: true, Strikethrough: true}
	th.Tokens[editor.TokenNumber] = editor.TokenStyle{Color: text, Italic: true, Strikethrough: true}
	th.Tokens[editor.TokenString] = editor.TokenStyle{Color: text, Bold: true, Italic: true, Strikethrough: true}
	th.Tokens[editor.TokenCode] = editor.TokenStyle{Color: code, Font: "monospace"}
	th.Tokens[editor.TokenEscape] = editor.TokenStyle{Color: code, Font: "monospace", Bold: true}
	th.Tokens[editor.TokenOperator] = editor.TokenStyle{Color: code, Font: "monospace", Italic: true}
	th.Tokens[editor.TokenTag] = editor.TokenStyle{Color: code, Font: "monospace", Strikethrough: true}
	th.Tokens[editor.TokenAttribute] = editor.TokenStyle{Color: code, Font: "monospace", Bold: true, Italic: true}
	th.Tokens[editor.TokenMeta] = editor.TokenStyle{Color: code, Font: "monospace", Bold: true, Strikethrough: true}
	th.Tokens[editor.TokenLink] = editor.TokenStyle{Color: link, Font: "monospace", Italic: true, Strikethrough: true}
	th.Tokens[editor.TokenInserted] = editor.TokenStyle{Color: code, Font: "monospace", Bold: true, Italic: true, Strikethrough: true}
	th.Tokens[editor.TokenInvalid] = editor.TokenStyle{Color: text, Underline: true}

	// Fenced code token kinds (see codeTokenKind): keyword/operator, type,
	// function/meta, property/constant/number/attribute/escape, string/link,
	// regexp/tag/inserted, comment, heading and deleted.
	th.Tokens[editor.TokenKeyword] = editor.TokenStyle{Color: syn.keyword}
	th.Tokens[editor.TokenType] = editor.TokenStyle{Color: syn.typ}
	th.Tokens[editor.TokenFunction] = editor.TokenStyle{Color: syn.function}
	th.Tokens[editor.TokenProperty] = editor.TokenStyle{Color: syn.property}
	th.Tokens[editor.TokenRegexp] = editor.TokenStyle{Color: syn.regexp}
	th.Tokens[editor.TokenComment] = editor.TokenStyle{Color: syn.comment}
	th.Tokens[editor.TokenDeleted] = editor.TokenStyle{Color: syn.deleted}
	// Heading's slot colors link labels (through SemanticTokens) and fenced
	// heading tokens alike.
	th.Tokens[editor.TokenHeading] = editor.TokenStyle{Color: link, Bold: true}
	return th
}
