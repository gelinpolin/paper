package i18n

import (
	"strings"
	"testing"
)

func TestChineseAlertAndQuickOpenCopy(t *testing.T) {
	titles := map[string]string{
		"Note": "注意", "Tip": "提示", "Important": "重要",
		"Warning": "警告", "Caution": "小心",
	}
	for key, title := range titles {
		if got := T(Chinese, key); got != title {
			t.Errorf("T(zh, %q) = %q, want %q", key, got, title)
		}
		label := F(Chinese, "%s alert", title)
		if want := title + "（提醒）"; label != want {
			t.Errorf("alert label for %q = %q, want %q", key, label, want)
		}
		if strings.Contains(label, title+title) || strings.Contains(label, "提示提示") {
			t.Errorf("alert label for %q repeats its title: %q", key, label)
		}
	}
	if T(Chinese, "Caution") == "谨慎" {
		t.Error("Caution is still translated as the adjective 谨慎")
	}
	if !Known("Alert") {
		t.Error("Alert fallback key missing from the Chinese catalog")
	}
	if got := T(Chinese, "Open untitled tab"); got != "打开的未命名标签" {
		t.Errorf("Open untitled tab = %q, want 打开的未命名标签", got)
	}
	if got := F(Chinese, "Open tab — %s", "a.md"); got != "打开的标签 — a.md" {
		t.Errorf("Open tab detail = %q, want 打开的标签 — a.md", got)
	}
}
