# ADR 0052: Interface Language Support (English and Simplified Chinese)

- Status: Accepted (2026-12-25)
- Date: 2026-12-25
- Related: ADR 0001 (Markdown source is authoritative), ADR 0042
  (tabbed document window), ADR 0048 (Settings UI, theme and typography),
  ADR 0044 (session/tabs/Quick Open); MyGo `v1.0.0-beta.14`
  (`mygo.App.SetLanguages`, `SetLocale`, `PreferredLanguages`,
  `OnLocaleChanged`, `locales/zh-Hans`, `ui.SelectNamed`, `ui.DynamicOn`,
  `ui.Watch`, `ui.Dialog`)

## Context

Paper's UI strings were English literals embedded in the root package and
`internal/shell`. The owner requested i18n support with Chinese and English
first. The interface must stay native MyGo UI, must not alter the source-first
document model, and must let the user choose a language, persist it, and switch
live without touching document buffers, selections or undo history.

MyGo `v1.0.0-beta.14` already localizes its own built-in controls, menus,
dialogs and standard labels through `mygo.App.SetLanguages` /
`SetLocale` and the `locales/zh-Hans` package, and exposes the desktop
preferred languages through `mygo.App.PreferredLanguages()`. Paper's own
strings are not part of MyGo's catalog, and the parser/document layers must
stay independent of UI toolkit code.

## Decision

### 1. Pure-Go catalog package

- Add `internal/i18n`, a UI-free package shared by `internal/settings`,
  `internal/shell` and the root package. It has no MyGo import so the boundary
  rule (only `internal/shell` imports MyGo UI packages) stays intact.
- English text is the message key. `T(lang, key)` returns the Chinese
  translation when `lang` is Chinese and the key has a non-empty entry in
  `zh`, otherwise the English key unchanged. `F(lang, format, args...)`
  formats the translated format string with ordinary `fmt` verbs; both
  languages keep the same verbs in the same order.
- Language choices: `system` (default, follow the desktop), `en` (English)
  and `zh-Hans` (Simplified Chinese). `NormalizeChoice` maps empty, unknown
  and auto values to `system`, accepts POSIX/regional/variant spellings
  (`en_US`, `zh_CN`, `zh-Hans-CN`, `zh-Hant`, `Chinese`, `中文`,
  `简体中文`, …) to their supported base language, and keeps the persisted
  value normalized. `MatchPreferred` picks Chinese when the first supported
  preferred tag is `zh`/`zh-*`, English for `en`/`en-*`, and English when
  no supported language is present.
- `SetSystemPreferred` installs the resolver used by `Resolve(System)`.
  Tests keep the default (no preferred languages → English), so existing
  English assertions stay deterministic. The desktop entry point installs
  `mygo.App.PreferredLanguages` before preferences load.
- `ChoiceLabel(lang, choice)` shows autonyms `English` / `简体中文` for
  the explicit choices and a translated `Follow System` / `跟随系统` for
  `system`.

### 2. Persistence and Settings dialog

- Add `language` (`json:"language,omitempty"`, default `system`) to
  `settings.Values`; `Normalize` runs `i18n.NormalizeChoice`. Older files
  without the field load as `system`.
- Add `Language` to `shell.Preferences`, `shell.SettingsValues` and the
  root preference mapping. `preferencesStore.ApplyShellPreferences` copies a
  non-empty language (like font size/theme) so partial older callers do not
  reset it.
- The Settings dialog gains a **Language** field after **Session** (so the
  existing Appearance-first focus order and Tab paths are preserved), with
  options `system`/`en`/`zh-Hans` labelled `Follow System` /
  `English` / `简体中文` and a localized description. Changing it goes
  through the existing load/apply snapshot path: persist, broadcast to every
  open tab, apply to the window and menu, and update MyGo's native locale.
- The Settings form is rebuilt through `ui.DynamicOn` on a `langRev`
  signal so every label, description, button and selector follows a live
  language change. Because the rebuild replaces the focused control,
  `Window` records that the language change came while Settings was open and
  refocuses the new Language selector; opening Settings still focuses
  Appearance.

### 3. Live language switching without touching documents

- `appWorkbench` tracks the effective language and stored choice
  (`uiLang`, `uiLangChoice`). `applyLanguage` mirrors the choice into
  `shell.Window.SetLanguage`, MyGo's native locale (only when
  `mygo.App.IsReady()`), rebuilds the native menu, refreshes tab titles and
  refreshes Settings read-only context; it does nothing when neither the
  effective language nor the stored choice changed.
- `shell.Window` owns the effective language, a `langRev` signal and
  translated window-level labels. The active document view is mounted under
  `ui.DynamicOn` keyed by `{tabID, langRev}`; Quick Open's palette component
  is rebuilt under a `langRev` `DynamicOn`; Settings content is rebuilt as
  above; reactive `Label(func)` bindings cover the tab strip and controls.
- Each `shell.App` has its own effective language and `t/tf` helpers used
  by the shell chrome, sidebar/outline, status bar, file tree, tables, image
  viewer, math/HTML/Mermaid widgets, prompts and errors. Root-level helpers
  (`tr/trf` and `wb.t/wb.tf`) cover menus, dialogs, status messages, export,
  PDF/print preview, media/workspace hosts and diagnostics.
- **Mount generation guard:** `App.Mount` increments `mountSeq` and the
  view cleanup captures that generation. MyGo's `DynamicOn` builds the new
  branch before disposing the old one; without the guard, the old branch's
  `suspendView` cleanup would clear the freshly mounted view's `mounted`/
  editor state after a same-App remount (as happens on a language change).
  A stale cleanup is now ignored; a real tab switch still suspends the old
  App normally.
- **Overlay focus restoration:** a language change while Settings or Quick
  Open is open remounts the active editor, so the overlay's saved
  focus-return target is stale. `Window` records an `overlayRefocus` flag;
  when the overlay closes it focuses the active app's new editor. Settings
  also refocuses its Language selector on rebuild. Quick Open rebuilds on
  `langRev` so an already-open palette's dialog/placeholder follow the new
  language.
- Untitled tab display names localize (`未命名`, `未命名 2`, …) while the
  internal tab name, recovery sidecar key and session identity remain the
  stable English `Untitled`/`Untitled N` values. Document paths, file names,
  Markdown source, source spelling, line endings, selections and undo history
  are never localized or rewritten.

### 4. MyGo native locale

- The desktop entry point calls
  `mygo.App.SetLanguages("en", "zh-Hans")`, imports
  `github.com/egoist/mygo/locales/zh-Hans`, and applies the stored choice
  with `mygo.App.SetLocale` (`system` clears the override so MyGo follows
  the desktop). `OnLocaleChanged` re-applies `system` when the desktop
  locale changes while the user follows the system.
- Headless tests never call `SetLocale` because `applyNativeLocale` checks
  `mygo.App.IsReady()`; tests exercise Paper's catalog and controls directly.

### 5. Coverage and tests

- `internal/i18n/catalog_test.go` parses production Go files and requires a
  non-empty Chinese entry for every literal key passed to `i18n.T/F`,
  `tr/trf`, `.t/.tf` and the root menu's local `t(...)` helper; dynamic
  keys (status constants, transform labels, error strings, hints) are pinned
  in a separate list. `internal/i18n/i18n_test.go` covers normalization,
  preferred-language matching, `Resolve(System)`, `T/F`, choice labels and
  format-verb parity between English and Chinese.
- `internal/shell/i18n_internal_test.go` verifies Chinese window/shell/
  sidebar/status/Settings labels, live switching in both directions while
  preserving source/version/selection/undo, Settings Language selector
  apply/relabel/focus, Quick Open live relabel and focus restoration.
- `i18n_workbench_test.go` verifies Chinese `settings.json` persistence,
  menu labels/tooltips against the English template, Quick Open rows,
  untitled display titles, Settings dialog and restart, plus the Settings
  Language selector end-to-end (system → Chinese → English) with source
  invariants.

## Consequences

- Adding a new user-visible UI string requires adding its Chinese entry in
  `internal/i18n/zh.go` (or the catalog coverage test fails). Missing entries
  degrade to English at runtime.
- Supported interface languages are English and Simplified Chinese only; all
  Chinese variants map to `zh-Hans`; there is no RTL, pluralization or
  locale-specific number/date formatting. MyGo's own localized controls depend
  on MyGo's locale catalog.
- Localized scope: root menus and dialogs/prompts/status messages, shell tab
  strip/sidebar/outline/status bar/Settings, file tree and workspace actions,
  tables, image viewer, math/HTML/Mermaid labels, diagnostics, export/PDF/
  print dialogs, and Quick Open.
- Deliberately not localized: CLI usage/error output, internal log lines,
  exported document content (HTML/PDF text, titles, footnotes, metadata), and
  some lower-level OS/workspace/asset error detail strings whose status
  prefixes are localized. The `cellPiecesDisplayText` "Image" fallback and
  PDF/HTML export document text remain English. PDF font coverage (CJK
  Extension B etc.) is unchanged.
- Real-window manual checks for Chinese/English switching (native menu,
  dialog controls, MyGo built-in labels, IME and assistive technology) remain
  pending in `docs/TESTING.md`.

## Amendment (2026-12-25): live-switch remount state and review fixes (#24, #25)

- A live language change that remounts an already-mounted `shell.App` first
  flushes any pending active table-cell text into the source as an ordinary
  undoable edit (matching the OpenSettings/Save/Export cell boundary), then
  clears view-scoped state via shared `clearView()` without closing reusable
  loaders, and rebuilds the editor/blocks in the new language. Without an
  active cell, language switches still leave source, selection, version and
  undo history untouched.
- Transient localized presentation state does not persist across a switch:
  status messages/table hints and prompt errors clear; prompt titles and
  confirm labels derive from `promptMode` at render time; workspace load
  errors store structured kind/detail and re-localize in place;
  image-viewer default alt is stored raw and localized at render. The status
  bar localizes `Untitled`/`Untitled N` only for pathless tabs, never real
  filenames such as `Untitled Report.md`.
- Chinese alert accessible labels use `"%s（提醒）"` (no duplicated words),
  `Caution` is `小心`; Quick Open `Open tab — %s`/`Open untitled tab`
  wording is unified; the `Alert` fallback key is literal and pinned in
  catalog/dynamic-key tests.
- Independent verifier review: APPROVE (no Critical/Major). Headless full and
  race suites pass on commit `3036150`; real-window manual checks remain
  pending.
