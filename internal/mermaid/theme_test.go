package mermaid

import (
	"strings"
	"testing"
)

func TestApplyThemeMissingStyle(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"></svg>`
	out, err := applyTheme(svg, Theme{}, "sans-serif")
	if err != nil {
		t.Fatal(err)
	}
	validateXML(t, []byte(out))
	style := rootStyle(t, []byte(out))
	if !strings.Contains(style, "--pele-bg:#ffffff;") {
		t.Errorf("style = %q", style)
	}
	if !strings.Contains(out, `width="10"`) {
		t.Errorf("width attribute was lost: %s", out)
	}
}

func TestApplyThemeSelfClosing(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg"/>`
	out, err := applyTheme(svg, Theme{}, "sans-serif")
	if err != nil {
		t.Fatal(err)
	}
	validateXML(t, []byte(out))
	if !strings.Contains(out, ` style="`) {
		t.Errorf("no style attribute inserted: %s", out)
	}
}

func TestApplyThemeQuotedStyle(t *testing.T) {
	for _, svg := range []string{
		`<svg style='color:red'></svg>`,
		`<svg style="color:red"></svg>`,
		`<svg style=color:red></svg>`,
	} {
		out, err := applyTheme(svg, Theme{}, "sans-serif")
		if err != nil {
			t.Fatalf("%s: %v", svg, err)
		}
		validateXML(t, []byte(out))
		style := rootStyle(t, []byte(out))
		if !strings.Contains(style, "--pele-bg:#ffffff;") || !strings.Contains(style, "color:red") {
			t.Errorf("%s: style = %q", svg, style)
		}
	}
}

func TestApplyThemeEscapesFont(t *testing.T) {
	svg := `<svg style="color:red"></svg>`
	out, err := applyTheme(svg, Theme{}, `"Noto Sans", sans-serif`)
	if err != nil {
		t.Fatal(err)
	}
	validateXML(t, []byte(out))
	if !strings.Contains(out, "&quot;") {
		t.Errorf("double quote was not escaped: %s", out)
	}
	style := rootStyle(t, []byte(out))
	if !strings.Contains(style, `--pele-font:"Noto Sans", sans-serif;`) {
		t.Errorf("style = %q", style)
	}
}

func TestApplyThemePreservesExistingEntities(t *testing.T) {
	svg := `<svg style="font-family:&quot;A B&quot;"></svg>`
	out, err := applyTheme(svg, Theme{}, "sans-serif")
	if err != nil {
		t.Fatal(err)
	}
	validateXML(t, []byte(out))
	if strings.Contains(out, "&amp;quot;") {
		t.Errorf("existing entity was double-escaped: %s", out)
	}
	style := rootStyle(t, []byte(out))
	if !strings.Contains(style, `font-family:"A B"`) {
		t.Errorf("style = %q", style)
	}
}

func TestApplyThemeSkipsProlog(t *testing.T) {
	svg := `<!-- <svg fake="1"> --><?xml-stylesheet type="text/css" href="theme.css"?><svg width="5" height="5"></svg>`
	out, err := applyTheme(svg, Theme{}, "sans-serif")
	if err != nil {
		t.Fatal(err)
	}
	validateXML(t, []byte(out))
	if !strings.Contains(out, "<!-- <svg fake=\"1\"> -->") {
		t.Errorf("prolog comment was changed: %s", out)
	}
	if strings.Contains(out, `fake="1" style=`) {
		t.Errorf("style was injected into the comment: %s", out)
	}
	style := rootStyle(t, []byte(out))
	if !strings.Contains(style, "--pele-bg:#ffffff;") {
		t.Errorf("root style = %q", style)
	}
}

func TestApplyThemeRejectsUnusableRoot(t *testing.T) {
	tests := []string{
		`<html></html>`,
		`<svgx></svgx>`,
		`<svg style></svg>`,
		`<svg style="color:red`,
	}
	for _, svg := range tests {
		if _, err := applyTheme(svg, Theme{}, "sans-serif"); err == nil {
			t.Errorf("%q: expected an error", svg)
		}
	}
}

func TestApplyThemeSkipsUnsafeColors(t *testing.T) {
	out, err := applyTheme(
		`<svg></svg>`,
		Theme{Background: "red;--x:url(http://example.test/x)"},
		"sans-serif",
	)
	if err != nil {
		t.Fatal(err)
	}
	validateXML(t, []byte(out))
	if strings.Contains(out, "example.test") {
		t.Errorf("unsafe color was injected: %s", out)
	}
}

func TestSafeColor(t *testing.T) {
	valid := []string{"#fff", "#ffff", "#ffffff", "#ffffffff", "rebeccapurple", "rgb(1, 2, 3)", "hsl(10 20% 30%)"}
	for _, value := range valid {
		if got := safeColor(value); got != value {
			t.Errorf("safeColor(%q) = %q", value, got)
		}
	}
	invalid := []string{"", "red;blue", "url(http://x)", "#ggg", "#12345", "rgb(1,2,3);x"}
	for _, value := range invalid {
		if got := safeColor(value); got != "" {
			t.Errorf("safeColor(%q) = %q, want empty", value, got)
		}
	}
}

func TestSafeFontFamily(t *testing.T) {
	valid := []string{"sans-serif", "Inter, sans-serif", `"Noto Sans"`, "思源黑体"}
	for _, value := range valid {
		if got := safeFontFamily(value); got != value {
			t.Errorf("safeFontFamily(%q) = %q", value, got)
		}
	}
	invalid := []string{"", "sans;background:red", "a} b", "x(y)", "a\\b"}
	for _, value := range invalid {
		if got := safeFontFamily(value); got != "" {
			t.Errorf("safeFontFamily(%q) = %q, want empty", value, got)
		}
	}
}
