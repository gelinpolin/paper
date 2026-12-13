package markdown

import (
	"reflect"
	"testing"
)

func TestOutline(t *testing.T) {
	const src = "# 一级标题 H1\n" +
		"\n" +
		"## **二级** heading ##\n" +
		"\n" +
		"Setext 标题\n" +
		"===\n" +
		"\n" +
		"Setext 二级\n" +
		"---\n" +
		"\n" +
		"### *斜体* and `code`\n" +
		"\n" +
		"#### [链接](https://example.com) and ![图](a.png)\n" +
		"\n" +
		"##### C_雅\n" +
		"\n" +
		"######\n"
	want := []OutlineEntry{
		{Line: 0, Level: 1, Text: "一级标题 H1"},
		{Line: 2, Level: 2, Text: "二级 heading"},
		{Line: 4, Level: 1, Text: "Setext 标题"},
		{Line: 7, Level: 2, Text: "Setext 二级"},
		{Line: 10, Level: 3, Text: "斜体 and code"},
		{Line: 12, Level: 4, Text: "链接 and 图"},
		{Line: 14, Level: 5, Text: "C_雅"},
		{Line: 16, Level: 6, Text: ""},
	}
	got := Parse(src).Outline()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Outline() = %+v, want %+v", got, want)
	}
}

// Brackets with no destination after them are ordinary heading text, not a
// link to strip.
func TestOutlineBareBrackets(t *testing.T) {
	got := Parse("## [draft] notes and ![sketch]\n").Outline()
	want := []OutlineEntry{{Line: 0, Level: 2, Text: "[draft] notes and ![sketch]"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Outline() = %+v, want %+v", got, want)
	}
}

// Inline, reference and image labels keep their text and lose the destination,
// even when the destination holds parentheses of its own.
func TestOutlineLinkLabels(t *testing.T) {
	const src = "## [Wiki](https://x/Go_(language)) and [ref][r] and ![alt](a.png)\n\n[r]: /u\n"
	want := []OutlineEntry{{Line: 0, Level: 2, Text: "Wiki and ref and alt"}}
	if got := Parse(src).Outline(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Outline() = %+v, want %+v", got, want)
	}

	// A reference with no definition is not a link to this parse, so its
	// brackets are ordinary text.
	got := Parse("## [ref][missing]\n").Outline()
	if want := []OutlineEntry{{Line: 0, Level: 2, Text: "[ref][missing]"}}; !reflect.DeepEqual(got, want) {
		t.Fatalf("unresolved reference = %+v, want %+v", got, want)
	}
}

// A setext heading's text may run over more than one line; the underline stays
// out of the label.
func TestOutlineSetextMultiline(t *testing.T) {
	got := Parse("one\ntwo\n===\n").Outline()
	want := []OutlineEntry{{Line: 0, Level: 1, Text: "one two"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Outline() = %+v, want %+v", got, want)
	}
}

// Headings inside a quote or a list item are headings too, and their label
// holds the content only.
func TestOutlineInContainers(t *testing.T) {
	got := Parse("> ## Quoted\n\n- ### Item\n").Outline()
	want := []OutlineEntry{
		{Line: 0, Level: 2, Text: "Quoted"},
		{Line: 2, Level: 3, Text: "Item"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Outline() = %+v, want %+v", got, want)
	}
}

// A heading is only a heading where the parse says so: a fence or a comment
// holding a # line adds nothing to the outline.
func TestOutlineIgnoresCodeAndComments(t *testing.T) {
	const src = "# Real\n\n```md\n# Not a heading\n```\n\n<!--\n## Also not\n-->\n"
	got := Parse(src).Outline()
	want := []OutlineEntry{{Line: 0, Level: 1, Text: "Real"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Outline() = %+v, want %+v", got, want)
	}
}

func TestOutlineEmpty(t *testing.T) {
	for _, src := range []string{"", "just a paragraph\n", "***\n", "```\n# x\n```\n"} {
		if got := Parse(src).Outline(); len(got) != 0 {
			t.Errorf("Outline(%q) = %+v, want none", src, got)
		}
	}
}

// Outline reads the parse, not the source: it never edits anything.
func TestOutlineDoesNotChangeSource(t *testing.T) {
	const src = "# One\n\n## Two\n"
	d := Parse(src)
	d.Outline()
	if d.Src() != src {
		t.Fatalf("Outline changed the source to %q", d.Src())
	}
}

// Labels are plain text over the source bytes, so CJK, emoji and combining
// marks come through unchanged.
func TestOutlineUnicodeLabels(t *testing.T) {
	const src = "# 中文标题\n\n## e\u0301 and 👩‍👩‍👧\n"
	got := Parse(src).Outline()
	want := []OutlineEntry{
		{Line: 0, Level: 1, Text: "中文标题"},
		{Line: 2, Level: 2, Text: "e\u0301 and 👩‍👩‍👧"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Outline() = %+v, want %+v", got, want)
	}
}

// A label removes exactly what the parse marked as syntax. The same bytes in
// ordinary text are content and stay, so the outline never loses text the
// preview itself shows.
func TestOutlineMarkerShapes(t *testing.T) {
	cases := []struct {
		src  string
		want string
	}{
		{"## `<b>`\n", "<b>"},
		{"## a < b > c\n", "a < b > c"},
		{"## a_b [x](u_v_w)\n", "a_b x"},
		{"## 2 * 3 * 4\n", "2 * 3 * 4"},
		{"## my_var and your_var\n", "my_var and your_var"},
		{"## lone * star\n", "lone * star"},
		{"## ~~strike~~\n", "~~strike~~"}, // not syntax in this parser's extensions
		{"## A &amp; B &#65;\n", "A & B A"},
		{"## <b>bold</b> and <i>it</i>\n", "bold and it"},
		{"## a <!-- note --> b\n", "a b"},
		{"## [**bold** label](u) and ![alt **x**](img)\n", "bold label and alt x"},
		{"## https://ex.com\n", "https://ex.com"},
		{"## See https://ex.com\n", "See https://ex.com"},
		{"## www.ex.com\n", "www.ex.com"},
		{"## me@example.com\n", "me@example.com"},
		{"## https://ex.com and https://y.org\n", "https://ex.com and https://y.org"},
		{"## <https://ex.com>\n", "https://ex.com"},
		{"## <me@example.com>\n", "me@example.com"},
		{"## **bold _inside_**\n", "bold inside"},
		{"##\n", ""},
	}
	for _, c := range cases {
		got := Parse(c.src).Outline()
		if len(got) != 1 || got[0].Text != c.want {
			t.Errorf("Outline(%q) = %+v, want label %q", c.src, got, c.want)
		}
	}
}
