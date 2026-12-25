package i18n

import (
	"fmt"
	"reflect"
	"regexp"
	"testing"
)

func TestNormalizeChoiceAndMatchPreferred(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"", System},
		{"  ", System},
		{"system", System},
		{"auto", System},
		{"default", System},
		{"跟随系统", System},
		{"en", English},
		{"English", English},
		{"en_US", English},
		{"en-GB", English},
		{"zh", Chinese},
		{"zh_CN", Chinese},
		{"zh-Hans", Chinese},
		{"zh-Hans-CN", Chinese},
		{"zh-Hant", Chinese},
		{"zh-SG", Chinese},
		{"chinese", Chinese},
		{"中文", Chinese},
		{"简体中文", Chinese},
		{"fr", System},
	}
	for _, c := range cases {
		if got := NormalizeChoice(c.in); got != c.want {
			t.Errorf("NormalizeChoice(%q) = %q, want %q", c.in, got, c.want)
		}
	}

	prefCases := []struct {
		in   []string
		want string
	}{
		{nil, English},
		{[]string{"en-US"}, English},
		{[]string{"zh-CN"}, Chinese},
		{[]string{"zh"}, Chinese},
		{[]string{"fr-FR", "zh-CN"}, Chinese},
		{[]string{"zh-CN", "en-US"}, Chinese},
		{[]string{"fr-FR"}, English},
		{[]string{"en_GB", "zh_CN"}, English},
	}
	for _, c := range prefCases {
		if got := MatchPreferred(c.in); got != c.want {
			t.Errorf("MatchPreferred(%v) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestResolveSystemPreferred(t *testing.T) {
	t.Cleanup(func() { SetSystemPreferred(nil) })
	SetSystemPreferred(func() []string { return []string{"zh-CN", "en-US"} })
	if got := Resolve(System); got != Chinese {
		t.Fatalf("Resolve(System) with zh preferred = %q, want %q", got, Chinese)
	}
	if got := Resolve("en"); got != English {
		t.Fatalf("explicit English choice overridden: %q", got)
	}
	SetSystemPreferred(func() []string { return []string{"fr-FR"} })
	if got := Resolve(System); got != English {
		t.Fatalf("unsupported preferred language = %q, want English fallback", got)
	}
	SetSystemPreferred(nil)
	if got := Resolve(System); got != English {
		t.Fatalf("default Resolve(System) = %q, want English", got)
	}
}

func TestTranslateFormatAndChoiceLabels(t *testing.T) {
	if got := T(Chinese, "Settings"); got != "设置" {
		t.Fatalf("T(Chinese, Settings) = %q", got)
	}
	if got := T(English, "Settings"); got != "Settings" {
		t.Fatalf("T(English, Settings) = %q", got)
	}
	if got := T("zh_CN", "Settings"); got != "设置" {
		t.Fatalf("T(zh_CN, Settings) = %q", got)
	}
	if got := T(Chinese, "missing message key"); got != "missing message key" {
		t.Fatalf("missing key = %q, want English fallback", got)
	}
	if got := F(Chinese, "Ln %d, Col %d", 2, 7); got != "行 2，列 7" {
		t.Fatalf("F(Chinese) = %q", got)
	}
	if got := F(English, "Ln %d, Col %d", 2, 7); got != "Ln 2, Col 7" {
		t.Fatalf("F(English) = %q", got)
	}
	labels := []struct {
		lang, choice, want string
	}{
		{English, System, "Follow System"},
		{Chinese, System, "跟随系统"},
		{Chinese, English, "English"},
		{English, Chinese, "简体中文"},
		{Chinese, "zh_CN", "简体中文"},
	}
	for _, c := range labels {
		if got := ChoiceLabel(c.lang, c.choice); got != c.want {
			t.Errorf("ChoiceLabel(%q, %q) = %q, want %q", c.lang, c.choice, got, c.want)
		}
	}
}

var fmtVerbRE = regexp.MustCompile(`%[-+#0-9.]*[a-zA-Z%]`)

func formatVerbs(s string) []string {
	return fmtVerbRE.FindAllString(s, -1)
}

// TestCatalogFormatVerbsMatch guards against a Chinese entry dropping,
// reordering or changing a fmt verb, which would corrupt a formatted message.
func TestCatalogFormatVerbsMatch(t *testing.T) {
	for key, value := range zh {
		want := formatVerbs(key)
		got := formatVerbs(value)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("format verbs mismatch for %q: English %v, Chinese %v (%q)", key, want, got, value)
		}
	}
}

func TestCatalogKeyIsEnglishAndNotBlank(t *testing.T) {
	for key, value := range zh {
		if key == "" {
			t.Error("empty catalog key")
		}
		if value == "" {
			t.Errorf("empty Chinese translation for %q", key)
		}
		if key == value && key != "HTML" && key != "PDF" {
			t.Logf("note: Chinese translation equals English key for %q", key)
		}
	}
}

func ExampleF() {
	fmt.Println(F(Chinese, "Ln %d, Col %d", 1, 1))
	// Output: 行 1，列 1
}
