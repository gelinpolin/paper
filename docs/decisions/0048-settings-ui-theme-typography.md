# ADR 0048 — Settings UI, live theme switching, and body font-size scaling

## Status

Accepted — implemented on `feat/settings-theme-ui`.

Amended by ADR 0054 (2027-01-02, named coding theme presets): System, Light and
Dark keep their behavior below, and the Appearance selector additionally
offers fixed coding palettes. All settings/focus/source invariants in this ADR
remain unchanged.

## Context

Paper persisted `settings.json` values for workspace, sidebar, zoom and the
file-backed tab session, and already persisted a `fontSize` field (10–32 DIPs,
default 16), but:

- there was no user-facing Preferences/Settings surface or discoverable menu
  item/shortcut;
- the document body was fixed at 16 DIPs (`shell.documentFontSize`) and the
  persisted `fontSize` value was ignored;
- the appearance followed whatever MyGo's window default was, with no
  user-selectable light/dark/system preference.

MyGo v1.0.0-beta.14 provides the required native primitives: `ui.Dialog`
(accessible modal role, focus trap/Tab cycling, Escape/backdrop dismissal and
focus restoration), `ui.Form`/`ui.Field`, text inputs, switches and
`ui.SelectNamed`, plus runtime theme switching through
`ui.Context.SetTheme` / `SetThemes` and `editor.State.Refresh` for live
editor option changes.

## Decision

### 1. Persisted preferences and schema

- Extend `settings.Values` compatibly with `theme` (`system`/`light`/`dark`,
  default `system`). Old files without `theme` load as `system`; mixed-case
  and surrounding-whitespace values are trimmed and lowercased (`"  DARK "`
  normalizes to `dark`), while blank or unknown values normalize to `system`.
  No load rewrites files.
- `fontSize` keeps its existing 10–32 clamp and is now applied at runtime.
- `shell.Preferences` carries `FontSize` and `Theme`. The preferences store
  maps both directions; zero font size/empty theme in a partial
  `ApplyShellPreferences` call leaves the stored values untouched, preserving
  compatibility for callers that only carry older view fields.
- Saving remains atomic (0600 file, 0700 directory) and keeps the existing
  corrupt/missing/unwritable fallback behavior.

### 2. Native Settings dialog and menu/shortcut

- A window-level modal `ui.Dialog` (owned by `shell.Window`) presents
  Appearance, Body font size, Zoom, Sidebar, Workspace readout and Session
  readout. It uses MyGo's accessible controls and labels (`RoleDialog`,
  popup select, text fields, switch, named step buttons, Close); `ui.Dialog`
  provides Escape/backdrop dismissal and focus restoration.
- Number controls are validated text inputs with named step buttons: values
  outside 10–32 DIPs (font) or 0.5–3.0 (zoom) show an error, mark the input
  invalid, and leave the last valid applied value unchanged.
- The dialog is opened from `File > Settings…` with accelerator
  `CmdOrCtrl+,` and from `Cmd/Ctrl+,` through both `handleShortcutKey`
  (editor focused) and the window shortcut binding (focus elsewhere). The
  chord is free of existing editor/Quick Open bindings.
- The form sits in a vertically scrollable body with the title and Close
  footer pinned outside it, constrained by max width/height of the dialog
  backdrop, so controls remain reachable at 2×/3× zoom and in short windows.
- Opening Settings flushes and ends any active table cell first, returning
  keyboard focus to the editor so the modal records the editor as its focus
  to restore. Font/theme rebuilds also mirror the resize-effect active-cell
  guard, and an active cell view is focused only on its first draw after
  activation, never on later redraws.
- The workbench supplies load/apply callbacks: applying a change persists once
  through `preferencesStore.ApplyShellPreferences`, then applies the snapshot
  to every open tab with suppressed preference notifications. Opening the
  dialog never calls apply; closing never writes a document.

### 3. Live appearance

- `shell.App` applies `ThemeSystem` by calling `ctx.SetThemes(nil, nil)`
  (follow the desktop with MyGo's default themes/preferences), `ThemeLight`
  with `ctx.SetTheme(ui.LightTheme().WithPreferences(ctx.Preferences()))`, and
  `ThemeDark` with the dark equivalent. The theme is applied on mount and live
  on preference changes.
- Editor prose/faces follow the window theme through the existing palette
  token template and MyGo's editor theme following. Menus, dialogs, controls
  and custom widgets use `s.Palette` tokens. Math paints with
  `Painter.Theme()`; Mermaid keeps its existing theme-signature effect, so a
  theme change re-renders SVGs under a new cache key.

### 4. Live body font-size scaling

- Normalized body size drives `editor.State.Font.Size`; on change the app
  calls `State.Refresh`, rebuilds derived state with `Apply`, and asks the
  editor to relayout. Headings use `projection.HeadingFontSizeFor(body, level)`
  with the existing multipliers (H1–H6: 2.0, 1.75, 1.5, 1.3125, 1.125, 1.0),
  code/faces inherit the editor body size, and all derived geometry scales
  from the same base:
  - table cell fonts, scripts and active cell editor font;
  - inline math size and display math size (1.25× body), inline math baseline;
  - inline image row height and alt-chip font/height;
  - HTML/CSS base font via `projection.Build(..., baseFontSize)`, section
    roots, inline heading bases and table-cell HTML hints;
  - float-image paragraph height, link underline metrics and script
    replacements.
- Math requests already key on size, so changed body size produces new cache
  keys; existing line/code heights remain as placeholders until new results
  arrive.

### 5. Source-first invariants

Settings/theme/font changes only mutate derived state and UI preferences. They
must not edit the buffer, move selections, create undo entries, mark the
document modified, or trigger recovery writes. Tests assert byte/version/
selection/undo invariants across font and theme changes and across tab
broadcast.

## Consequences

- Users get a discoverable, keyboard-accessible Settings modal with live
  appearance, body typography, zoom and sidebar controls.
- Existing settings files remain valid; new files include `theme`.
- Theme support is bounded by MyGo's themes (light/dark/system with desktop
  preference following) plus the fixed named coding presets added by ADR 0054;
  there is no custom palette editor, custom font family preference, or shortcut
  customization. Native OS menu-bar appearance remains controlled by the
  platform.
- Real-window visual verification of the dialog, native menu accelerator and
  theme repaint remains part of the manual test matrix; headless tests cover
  schema, accessibility, live application, persistence and source invariants.

## Amendment (2026-12-30, MyGo v1.0.0-beta.19): stacked Settings fields

MyGo beta.19 keeps a dialog panel inside a narrow window (upstream #4618, `60e7e2ee`). At
500×450 with 2× zoom the Settings panel is about 194 DIP wide rather than overflowing the
window; with `ui.Form`'s side label column the remaining control column was too narrow for
the Body font size and Zoom rows, so the `+` step buttons were clipped and could not be
clicked (the existing `TestSettingsDialogUsableAtHighZoomAndSmallWindow` caught this).

The Settings dialog now lays its `ui.Field`s out in a vertical column with labels above
controls (the paragraph form style). Every field, label, description, validation error,
accessible name, tab order, persistence callback and source-first invariant is unchanged;
controls stay inside the scroll viewport at all supported sizes and zoom levels. A dynamic
side/stacked switch was tried and rejected because rebuilding the form on a width or zoom
change loses focus. The stacked layout was chosen to stay stable across resize and zoom.
