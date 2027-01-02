// Package theme names Paper's appearance choices. It is pure Go so the
// settings store and shell share one canonical list without a UI dependency.
package theme

import "strings"

// Appearance choices persisted in settings.json. System follows the desktop's
// light or dark appearance; the remaining IDs select a fixed theme.
const (
	System          = "system"
	Light           = "light"
	Dark            = "dark"
	GitHubLight     = "github-light"
	GitHubDark      = "github-dark"
	OneDark         = "one-dark"
	Dracula         = "dracula"
	Nord            = "nord"
	SolarizedLight  = "solarized-light"
	SolarizedDark   = "solarized-dark"
	Monokai         = "monokai"
	TokyoNight      = "tokyo-night"
	CatppuccinMocha = "catppuccin-mocha"
)

var all = []string{
	System, Light, Dark,
	GitHubLight, GitHubDark, OneDark, Dracula, Nord,
	SolarizedLight, SolarizedDark, Monokai, TokyoNight, CatppuccinMocha,
}

// All returns every appearance choice in the order the Settings selector
// shows them.
func All() []string {
	return append([]string(nil), all...)
}

// Normalize maps a stored choice to its canonical ID. Empty, unknown and
// differently-cased values become System; known values match case-insensitively
// after trimming, as older settings files did.
func Normalize(value string) string {
	v := strings.ToLower(strings.TrimSpace(value))
	if Known(v) {
		return v
	}
	return System
}

// Known reports whether value is exactly one of the canonical appearance IDs.
func Known(value string) bool {
	switch value {
	case System, Light, Dark,
		GitHubLight, GitHubDark, OneDark, Dracula, Nord,
		SolarizedLight, SolarizedDark, Monokai, TokyoNight, CatppuccinMocha:
		return true
	}
	return false
}

// IsNamed reports whether value is one of the fixed coding themes rather than
// System, Light or Dark.
func IsNamed(value string) bool {
	return Known(value) && value != System && value != Light && value != Dark
}

// IsDarkNamed reports whether a fixed coding theme uses a dark palette. It is
// false for System, Light and Dark, whose appearance the shell resolves.
func IsDarkNamed(value string) bool {
	switch value {
	case GitHubDark, OneDark, Dracula, Nord, SolarizedDark, Monokai, TokyoNight, CatppuccinMocha:
		return true
	}
	return false
}
