package shell

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalLinkTarget(t *testing.T) {
	doc := filepath.Join("/repo", "README.md")
	for _, tc := range []struct {
		name     string
		docPath  string
		dest     string
		wantPath string
		wantFrag string
		wantLoc  bool
		wantErr  bool
	}{
		{"relative markdown with fragment", doc, "docs/USER_MANUAL.md#17-已知限制清单", "/repo/docs/USER_MANUAL.md", "17-已知限制清单", true, false},
		{"percent-decoded path", doc, "docs/%E7%94%A8%E6%88%B7%E6%89%8B%E5%86%8C.md#x", "/repo/docs/用户手册.md", "x", true, false},
		{"relative file", doc, "LICENSE", "/repo/LICENSE", "", true, false},
		{"directory link", doc, "docs/images/", "/repo/docs/images", "", true, false},
		{"absolute path", doc, "/tmp/a.md#h", "/tmp/a.md", "h", true, false},
		{"file URL", doc, "file:///tmp/a%20b.md#top", "/tmp/a b.md", "top", true, false},
		{"query ignored", doc, "docs/a.md?plain=1#x", "/repo/docs/a.md", "x", true, false},
		{"web address", doc, "https://example.com/a.md", "", "", false, false},
		{"mail address", doc, "mailto:a@example.com", "", "", false, false},
		{"unsupported scheme", doc, "ftp://example.com/a", "", "", false, false},
		{"protocol-relative", doc, "//example.com/a", "", "", false, false},
		{"anchor only", doc, "#section", "", "", false, false},
		{"relative in untitled doc", "", "README.en.md#en", "", "", true, true},
		{"file URL with host", doc, "file://server/share/a.md", "", "", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path, frag, loc, err := localLinkTarget(tc.docPath, tc.dest)
			if loc != tc.wantLoc || (err != nil) != tc.wantErr {
				t.Fatalf("localLinkTarget(%q, %q) = %q, %q, loc=%v, err=%v; want loc=%v err=%v",
					tc.docPath, tc.dest, path, frag, loc, err, tc.wantLoc, tc.wantErr)
			}
			if !tc.wantLoc || tc.wantErr {
				return
			}
			if path != tc.wantPath || frag != tc.wantFrag {
				t.Fatalf("localLinkTarget(%q) = %q #%q, want %q #%q", tc.dest, path, frag, tc.wantPath, tc.wantFrag)
			}
		})
	}
	if got := schemeEnd("https://x"); got != 5 {
		t.Fatalf("schemeEnd(https) = %d", got)
	}
	if got := schemeEnd("a/b:c"); got != -1 {
		t.Fatalf("schemeEnd(a/b:c) = %d, want -1", got)
	}
	if path, _, _, _ := localLinkTarget(doc, "docs/a.md"); !strings.HasSuffix(path, "docs/a.md") {
		t.Fatalf("resolved path %q", path)
	}
}
