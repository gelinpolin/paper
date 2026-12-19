package editing_test

import (
	"testing"

	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/editing"
)

func TestEmojiShortcode(t *testing.T) {
	for _, tc := range []struct {
		name, want string
		ok         bool
	}{
		{"tada", "🎉", true},
		{"TADA", "🎉", true},
		{"+1", "👍", true},
		{"thumbsup", "👍", true},
		{"heart", "❤️", true},
		{"cat", "🐱", true},
		{"rocket", "🚀", true},
		{"not_an_emoji", "", false},
		{"", "", false},
		{"12", "", false},
	} {
		got, ok := editing.EmojiShortcode(tc.name)
		if ok != tc.ok || got != tc.want {
			t.Errorf("EmojiShortcode(%q) = %q, %v; want %q, %v", tc.name, got, ok, tc.want, tc.ok)
		}
	}
}

func TestInsertEmojiBeforeTypedColon(t *testing.T) {
	buf := editor.NewBuffer("say :tada")
	sel := editor.Selection{Anchor: buf.Len(), Head: buf.Len()}
	got, ok := editing.InsertEmojiBeforeTypedColon(buf, sel)
	if !ok {
		t.Fatal("known shortcode not replaced")
	}
	if s := buf.String(); s != "say 🎉" {
		t.Fatalf("buffer %q, want %q", s, "say 🎉")
	}
	if want := 4 + len("🎉"); got != (editor.Selection{Anchor: want, Head: want}) {
		t.Fatalf("selection %+v, want caret %d", got, want)
	}
	// One undo restores the typed shortcode including its final colon; a
	// second removes the colon the user typed.
	if !buf.Undo() || buf.String() != "say :tada:" {
		t.Fatalf("after one undo: %q", buf.String())
	}
	if !buf.Undo() || buf.String() != "say :tada" {
		t.Fatalf("after two undos: %q", buf.String())
	}

	for _, src := range []string{"12:30", ":unknown", ":tada"} {
		b := editor.NewBuffer(src)
		sel := editor.Selection{Anchor: b.Len(), Head: b.Len()}
		if src == "12:30" || src == ":unknown" {
			if _, ok := editing.InsertEmojiBeforeTypedColon(b, sel); ok {
				t.Errorf("%q was replaced", src)
			}
			continue
		}
		// ":tada" is a known shortcode; the helper only looks at the text
		// before the closing colon.
		if _, ok := editing.InsertEmojiBeforeTypedColon(b, sel); !ok || b.String() != "🎉" {
			t.Errorf("known shortcode %q -> %q, ok=%v", src, b.String(), ok)
		}
	}
	b := editor.NewBuffer(":tada")
	sel = editor.Selection{Anchor: 0, Head: 5}
	if _, ok := editing.InsertEmojiBeforeTypedColon(b, sel); ok {
		t.Fatal("non-empty selection was replaced")
	}
}
