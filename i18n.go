package main

import (
	"github.com/egoist/mygo"

	"github.com/gelinpolin/paper/internal/i18n"
)

// appLanguage returns the effective interface language (English or Chinese)
// for the current workbench preferences. Before the workbench exists or in
// tests without a configured system resolver it resolves System to English.
func appLanguage() string {
	if workbench != nil {
		return workbench.language()
	}
	return i18n.Resolve(i18n.System)
}

// tr translates a root-package user-interface message into the current
// interface language.
func tr(key string) string { return i18n.T(appLanguage(), key) }

// trf formats a translated root-package message with fmt verbs.
func trf(format string, args ...any) string { return i18n.F(appLanguage(), format, args...) }

// applyNativeLocale tells MyGo's own controls/dialogs which language to use
// for the stored choice. System clears the override so MyGo follows the
// desktop. It runs only once the MyGo app is ready, so headless tests never
// touch user data.
func applyNativeLocale(choice string) {
	if !mygo.App.IsReady() {
		return
	}
	if i18n.NormalizeChoice(choice) == i18n.System {
		mygo.App.SetLocale("")
		return
	}
	mygo.App.SetLocale(i18n.NormalizeChoice(choice))
}
