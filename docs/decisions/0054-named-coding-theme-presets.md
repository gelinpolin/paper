# ADR 0054: Named Coding Theme Presets

- Status: Accepted (2027-01-02)
- Date: 2027-01-02
- Related: ADR 0048 (Settings UI, live theme switching and body font-size
  scaling), ADR 0033 (interface motion/surfaces), ADR 0053 (lazy async file
  tree), MyGo `v1.0.0-beta.19`: `ui.Theme` fields and `WithPreferences`,
  `Context.SetTheme`/`SetThemes`, `style.Palette`, `editor.Theme` /
  `editor.DefaultTheme` token slots
- Supersedes/amends: ADR 0048's limit that appearance is bounded to
  System/Light/Dark; its Settings/theme application, persistence, active-cell
  focus preservation and source-immutability rules remain unchanged.

## Context

Settings previously offered only System, Light and Dark. The owner asked for
common online coding color schemes. Adding named palettes touches four color
surfaces that were not all driven by the MyGo window theme:

1. MyGo UI chrome (menus, dialogs, controls, scrollbars) via `ui.Theme`
   palette tokens.
2. App semantic Markdown colors: link labels/underline, inline code and
   fenced string code, alert accents, table cell link spans — previously
   hard-coded `s.LightDark` GitHub blue/green/purple/yellow values that only
   followed light/dark.
3. The editor token template (`editorTheme`) and its prose combination vs
   fenced-syntax token slots; System/Light/Dark rely on MyGo's adaptive
   `LightDark`/`Palette` tokens, whereas a named theme needs fixed token colors
   that update when the preference changes.
4. Derived previews: Mermaid already maps the active `ui.Theme` palette into
   its renderer theme; math/HTML/CSS draw from palette tokens.

## Decision

1. **Canonical IDs in a pure package.**
   New `internal/theme` owns the appearance IDs, `All()` (Settings order),
   `Normalize`, `Known`, `IsNamed` and `IsDarkNamed`. IDs are:
   `system`, `light`, `dark`, `github-light`, `github-dark`, `one-dark`,
   `dracula`, `nord`, `solarized-light`, `solarized-dark`, `monokai`,
   `tokyo-night`, `catppuccin-mocha`. `internal/settings` and
   `internal/shell` alias the same constants; persisted `theme` remains a
   string, normalized case-insensitively after trimming, with empty/unknown
   falling back to `system`. Existing settings files remain valid.

2. **Per-theme spec in `internal/shell/themes.go`.**
   Each named theme is a `themeSpec` with:
   - a complete `ui.Theme` palette built from MyGo's Light/Dark template
     (retaining radius/font/spacing/focus metrics), with background, surface,
     hover/pressed derivation, border, text/muted, accent (with derived
     hover/pressed/selection/focus/accent-text via `WithAccent`), danger,
     warning, success and inactive accent;
   - Markdown semantic colors: link, inline/fenced-string code and the five
     alert accents (note/tip/important/warning/caution);
   - syntax colors: keyword, type, function, property, regexp, comment and
     deleted diff tokens.
   The palette values are curated approximations of the widely known schemes
   (GitHub Primer, One Dark, Dracula, Nord, Solarized, Monokai, Tokyo Night,
   Catppuccin Mocha); they are offline constants, not downloaded theme files.
   System, Light and Dark keep `activeTheme() == nil` and the existing MyGo
   default/adaptive behavior exactly.

3. **Applying a theme.**
   `App.applyThemePreference` keeps `SetThemes(nil, nil)` for System,
   `LightTheme()/DarkTheme().WithPreferences(...)` for Light/Dark and uses
   `spec.palette.WithPreferences(ctx.Preferences())` for named themes.
   `ThemeDark()` before mount uses `spec.dark`; after mount it reads the
   window theme's `Dark` flag. `refreshThemeEditors` updates the main
   editor state, any active table-cell state and an open full-screen Mermaid
   source state via `modeEditorTheme()` (respecting Focus Mode) and calls
   `Refresh`; it never edits source, selection or undo.

4. **Semantic/syntax colors follow the active theme.**
   `App.linkColor`, `App.alertAccent` and `App.quoteBarFor` select the named
   spec's colors or fall back to the legacy `LightDark` helpers for
   System/Light/Dark. Table cell spans/pieces accept the active link color
   (`cellSpansWithDefsColor`, `cellPiecesWithImagesColor`,
   `appendCellLinePiecesColor`) while existing standalone helpers keep the
   legacy default for their tests. The named editor template starts from
   `editor.DefaultTheme(&palette)` and explicitly sets every prose-combination
   token (text/code/link colors with Bold/Italic/Strikethrough/monospace) and
   every fenced-code token category (keyword/type/function/property/regexp/
   comment/deleted; heading/link labels share the link slot). The existing
   theme-change effect rebuilds Markdown blocks/replacements and re-renders
   Mermaid under the new palette signature. The active-cell guard still waits
   until the cell ends before rebuilding blocks, preserving cell focus.

5. **Settings selector.**
   The Appearance `ui.SelectNamed` lists `theme.All()`. System/Light/Dark
   labels stay localized (`System`/`Light`/`Dark`,
   跟随系统/浅色/深色); coding theme names are shown as their brand names in all
   interface languages. The description copy mentions coding themes and has a
   Chinese translation.

## Limits / known risks

- Only preset palettes are selectable; there is no user-authored palette,
  theme import/export, per-token editor UI, or live theme download. Exports
  (standalone HTML/PDF) keep their fixed light presentation (ADR 0047/0039).
- System/Light/Dark continue to use MyGo default GitHub syntax token colors;
  named themes use the spec token colors. Non-semantic decorations that use
  `LightDark` (e.g. the Files panel's green Current badge, mark highlight)
  follow only the dark/light side, not every accent hue.
- Palette values are manually curated; tests check every named theme has a
  complete spec and that body text/muted text meet 4.5/4.0 contrast thresholds
  against its background, but there is no full visual contrast or
  color-blindness audit. Real-window visual inspection on Linux/macOS/Windows
  remains a manual test-matrix item.
- A named theme's window palette is applied when mounted/active; inactive
  tabs keep their state/theme preference and apply it when selected, as with
  existing preferences.

## Verification

- `internal/theme`: `TestAllThemeIDsAreUniqueAndKnown`, `TestNormalizeTheme`.
- `internal/settings`: extended `TestThemeNormalizeAndValid` and
  `TestThemeRoundTripAndLegacyFallback` to all 13 IDs, case-insensitive
  normalization and unknown fallback.
- `internal/shell`: `TestNamedThemesHaveCompleteSpecs` (spec completeness,
  dark flags, link/alert/editor token colors for every named theme),
  `TestNamedThemesKeepReadableContrast` (text 4.5 / muted 4.0 contrast against
  each palette background),
  `TestNamedThemeAppliesLiveAndPreservesSource` (live palette/editor theme
  switch, light named theme, System fallback, source/version/selection/undo
  unchanged), `TestSettingsShowsNamedTheme`, `TestThemeDisplayNames`; the
  updated Chinese Settings test covers the new description.
- Root: `TestPreferencesStorePersistsNamedThemeAndAppliesBeforeMount`
  (persistence through `settings.json`, mapping to shell Preferences and
  pre-mount `ThemeDark`).
