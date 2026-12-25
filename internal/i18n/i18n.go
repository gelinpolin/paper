// Package i18n holds Paper's user-interface messages in English and
// Simplified Chinese. It has no UI dependencies so the settings, shell and
// desktop packages can share one small catalog.
//
// English text is the message key: T returns it unchanged when no
// translation exists, so a missing entry degrades to English instead of a
// blank label or a raw key. Format strings use ordinary fmt verbs and both
// languages must keep the same verbs in the same order.
package i18n

import (
	"fmt"
	"strings"
)

// Language choices persisted in settings.json. System follows the desktop
// preferred languages through the resolver installed by the desktop entry
// point; English and Chinese force one language.
const (
	System  = "system"
	English = "en"
	Chinese = "zh-Hans"
)

// Supported lists the interface languages in fallback order (English first).
var Supported = []string{English, Chinese}

var systemPreferred = func() []string { return nil }

// SetSystemPreferred installs the function returning the user's preferred
// BCP 47 language tags for the System choice. It is set once by the desktop
// entry point before preferences load; tests keep the default (no preferred
// languages, which resolves to English).
func SetSystemPreferred(f func() []string) {
	if f == nil {
		systemPreferred = func() []string { return nil }
		return
	}
	systemPreferred = f
}

// NormalizeChoice maps a stored language value to System, English or
// Chinese. Empty, unknown and auto values fall back to System; POSIX and
// regional variants (en_US, zh_CN, zh-Hans-CN, zh-Hant) map to their
// supported base language.
func NormalizeChoice(choice string) string {
	s := strings.ToLower(strings.TrimSpace(choice))
	switch s {
	case "", "system", "auto", "default", "跟随系统":
		return System
	case "en", "english", "英文", "英语":
		return English
	case "zh", "zh-hans", "zh-cn", "zh-sg", "zh-hans-cn", "chinese", "中文", "简体中文":
		return Chinese
	}
	s = strings.ReplaceAll(s, "_", "-")
	if strings.HasPrefix(s, "zh") {
		return Chinese
	}
	if strings.HasPrefix(s, "en") {
		return English
	}
	return System
}

// MatchPreferred returns Chinese when the first supported preferred language
// is Chinese, otherwise English. Only the two supported languages are
// matched; other languages fall back to English.
func MatchPreferred(preferred []string) string {
	for _, tag := range preferred {
		s := strings.ToLower(strings.TrimSpace(tag))
		s = strings.ReplaceAll(s, "_", "-")
		if s == "zh" || strings.HasPrefix(s, "zh-") {
			return Chinese
		}
		if s == "en" || strings.HasPrefix(s, "en-") {
			return English
		}
	}
	return English
}

// Resolve returns the effective interface language (English or Chinese) for
// a stored choice. System consults the installed system-preferred resolver.
func Resolve(choice string) string {
	c := NormalizeChoice(choice)
	if c != System {
		return c
	}
	return MatchPreferred(systemPreferred())
}

// isChinese reports whether lang names Chinese in any normalized spelling.
func isChinese(lang string) bool {
	s := strings.ToLower(strings.TrimSpace(lang))
	s = strings.ReplaceAll(s, "_", "-")
	return s == "zh" || strings.HasPrefix(s, "zh-") || s == "chinese"
}

// T returns the message for English text key in lang. lang may be an
// effective language tag or a stored choice; unknown/missing messages fall
// back to the English key.
func T(lang, key string) string {
	if isChinese(lang) {
		if s, ok := zh[key]; ok && s != "" {
			return s
		}
	}
	return key
}

// F formats the translated format string key with fmt.Sprintf. Both the
// English key and its translation must use the same verbs in the same order.
func F(lang, format string, args ...any) string {
	return fmt.Sprintf(T(lang, format), args...)
}

// ChoiceLabel returns the display name of a stored language choice for a
// Settings selector shown in lang. Language autonyms (English, 简体中文) are
// intentionally not translated.
func ChoiceLabel(lang, choice string) string {
	switch NormalizeChoice(choice) {
	case English:
		return "English"
	case Chinese:
		return "简体中文"
	default:
		return T(lang, "Follow System")
	}
}

// Known reports whether key has a Chinese translation. It is used by the
// catalog completeness test and callers that want to check coverage.
func Known(key string) bool {
	_, ok := zh[key]
	return ok
}
