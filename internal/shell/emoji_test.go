package shell_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestEmojiShortcodeTypingAndUndo(t *testing.T) {
	a, tr := blockApp(t, "")
	a.State().Select(0, 0)
	tr.Frame()
	tr.Type("say :tada:")
	tr.Frame()
	if got, want := a.Document().Buffer().String(), "say 🎉"; got != want {
		t.Fatalf("typed source %q, want %q", got, want)
	}
	tr.Type(" :+1:")
	tr.Frame()
	if got, want := a.Document().Buffer().String(), "say 🎉 👍"; got != want {
		t.Fatalf("second shortcode source %q, want %q", got, want)
	}
	// Each typed shortcode chunk and its replacement is one undo step.
	tr.Key(ui.Cmd, ui.KeyZ)
	tr.Frame()
	if got, want := a.Document().Buffer().String(), "say 🎉"; got != want {
		t.Fatalf("after one undo %q, want %q", got, want)
	}
	tr.Key(ui.Cmd, ui.KeyZ)
	tr.Frame()
	if got, want := a.Document().Buffer().String(), ""; got != want {
		t.Fatalf("after two undos %q, want %q", got, want)
	}
}

func TestEmojiShortcodePerCharacterTyping(t *testing.T) {
	a, tr := blockApp(t, "")
	a.State().Select(0, 0)
	tr.Frame()
	for _, r := range "say :tada:" {
		tr.Type(string(r))
	}
	tr.Frame()
	if got, want := a.Document().Buffer().String(), "say 🎉"; got != want {
		t.Fatalf("typed source %q, want %q", got, want)
	}
	// The closing colon and replacement are one undo step: undo restores the
	// buffer to its state before the closing colon was handled.
	tr.Key(ui.Cmd, ui.KeyZ)
	tr.Frame()
	if got, want := a.Document().Buffer().String(), "say :tada"; got != want {
		t.Fatalf("after one undo %q, want %q", got, want)
	}
}

func TestEmojiShortcodeLeavesUnknownAndCodeAlone(t *testing.T) {
	for _, tc := range []struct {
		name     string
		doc      string
		caret    int
		typeThis string
		want     string
	}{
		{"clock time", "", 0, "12:30:", "12:30:"},
		{"unknown name", "", 0, ":not_emoji:", ":not_emoji:"},
		{"cjk text", "你好", 6, ":smile:", "你好😄"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, tr := blockApp(t, tc.doc)
			a.State().Select(tc.caret, tc.caret)
			tr.Frame()
			tr.Type(tc.typeThis)
			tr.Frame()
			if got := a.Document().Buffer().String(); got != tc.want {
				t.Fatalf("source %q, want %q", got, tc.want)
			}
		})
	}
	// Inline code spans stay literal.
	{
		a, tr := blockApp(t, "x `code` y")
		a.State().Select(3, 3)
		tr.Frame()
		tr.Type(":tada:")
		tr.Frame()
		if got := a.Document().Buffer().String(); strings.Contains(got, "🎉") {
			t.Fatalf("shortcode converted inside inline code: %q", got)
		}
	}
	// Fenced code blocks stay literal, in both fence and body positions.
	for _, tc := range []struct {
		doc string
		off int
	}{
		{"```text\n\n```\n", 4},
		{"```text\nbody\n```\n", len("```text\n")},
	} {
		a, tr := blockApp(t, tc.doc)
		a.State().Select(tc.off, tc.off)
		tr.Frame()
		tr.Type(":tada:")
		tr.Frame()
		if strings.Contains(a.Document().Buffer().String(), "🎉") {
			t.Fatalf("shortcode converted inside fence %q: %q", tc.doc, a.Document().Buffer().String())
		}
	}
}

func TestEmojiShortcodeAtCodeBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name  string
		doc   string
		caret int
		want  string
	}{
		{"before inline code", "`code`", 0, "🎉`code`"},
		{"before inline code after text", "a `code`", 2, "a 🎉`code`"},
		{"after inline code", "a `code` b", 8, "a `code`🎉 b"},
		{"at end after inline code", "`code`", 6, "`code`🎉"},
		{"before fenced block", "```go\nx := 1\n```\n", 0, "🎉```go\nx := 1\n```\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, tr := blockApp(t, tc.doc)
			a.State().Select(tc.caret, tc.caret)
			tr.Frame()
			tr.Type(":tada:")
			tr.Frame()
			if got := a.Document().Buffer().String(); got != tc.want {
				t.Fatalf("source %q, want %q", got, tc.want)
			}
		})
	}
	// Still literal inside the span itself and on the closing backtick.
	for _, tc := range []struct {
		name  string
		doc   string
		caret int
	}{
		{"inside inline code", "a `code` b", 4},
		{"before closing backtick", "a `code` b", 7},
		{"inside fence body", "```go\nx := 1\n```\n", 7},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, tr := blockApp(t, tc.doc)
			a.State().Select(tc.caret, tc.caret)
			tr.Frame()
			tr.Type(":tada:")
			tr.Frame()
			if got := a.Document().Buffer().String(); strings.Contains(got, "🎉") {
				t.Fatalf("shortcode converted in code %q at %d: %q", tc.doc, tc.caret, got)
			}
		})
	}
}
