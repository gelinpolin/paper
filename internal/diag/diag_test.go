package diag

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
)

type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

func (s *syncBuffer) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.b.Reset()
}

type discard struct{}

func (discard) Write(p []byte) (int, error) { return len(p), nil }

func fileSize(t *testing.T, path string) int64 {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info.Size()
}

func TestRotationAndCapDeterministic(t *testing.T) {
	dir := filepath.Join(t.TempDir(), DirName)
	const max = 100
	l, err := Open(Options{Dir: dir, MaxBytes: max, Stderr: &syncBuffer{}})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer l.Close()

	line := strings.Repeat("a", 40) + "\n" // 41 bytes
	for _, wantSize := range []int64{41, 82} {
		if _, err := l.Write([]byte(line)); err != nil {
			t.Fatalf("Write: %v", err)
		}
		if got := fileSize(t, filepath.Join(dir, FileName)); got != wantSize {
			t.Fatalf("active size = %d, want %d", got, wantSize)
		}
	}
	// A third line would exceed the cap: the two-line file becomes .1 and the
	// active log starts fresh with one line.
	if _, err := l.Write([]byte(line)); err != nil {
		t.Fatalf("Write: %v", err)
	}
	active, err := os.ReadFile(filepath.Join(dir, FileName))
	if err != nil {
		t.Fatal(err)
	}
	backup, err := os.ReadFile(filepath.Join(dir, FileName+".1"))
	if err != nil {
		t.Fatal(err)
	}
	if string(active) != line {
		t.Fatalf("active content = %q, want one line", active)
	}
	if string(backup) != line+line {
		t.Fatalf("backup content = %q, want two lines", backup)
	}
	// A fourth line rotates again and replaces the old backup with the newest
	// previous file (two lines total).
	if _, err := l.Write([]byte(line)); err != nil {
		t.Fatalf("Write: %v", err)
	}
	backup, err = os.ReadFile(filepath.Join(dir, FileName+".1"))
	if err != nil {
		t.Fatal(err)
	}
	if string(backup) != line+line {
		t.Fatalf("backup after second rotation = %q", backup)
	}
	if got := fileSize(t, filepath.Join(dir, FileName)); got > max {
		t.Fatalf("active file size %d exceeds cap %d", got, max)
	}
}

func TestOversizedEntryTruncatedToCap(t *testing.T) {
	dir := filepath.Join(t.TempDir(), DirName)
	l, err := Open(Options{Dir: dir, MaxBytes: 16, Stderr: &syncBuffer{}})
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	long := strings.Repeat("x", 100)
	if n, err := l.Write([]byte(long)); err != nil || n != len(long) {
		t.Fatalf("Write = (%d, %v), want (%d, nil)", n, err, len(long))
	}
	data, err := os.ReadFile(filepath.Join(dir, FileName))
	if err != nil {
		t.Fatal(err)
	}
	if len(data) != 16 || string(data) != strings.Repeat("x", 16) {
		t.Fatalf("log content length=%d %q, want 16 bytes", len(data), data)
	}
}

func TestPermissionsWhenPortable(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows does not enforce POSIX mode bits")
	}
	dir := filepath.Join(t.TempDir(), DirName)
	l, err := Open(Options{Dir: dir, Stderr: &syncBuffer{}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := l.Write([]byte("hello\n")); err != nil {
		t.Fatal(err)
	}
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	di, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := di.Mode().Perm(); got != 0o700 {
		t.Errorf("log dir mode = %o, want 700", got)
	}
	fi, err := os.Stat(filepath.Join(dir, FileName))
	if err != nil {
		t.Fatal(err)
	}
	if got := fi.Mode().Perm(); got != 0o600 {
		t.Errorf("log file mode = %o, want 600", got)
	}
	// Rotation creates a fresh 0600 file.
	l2, err := Open(Options{Dir: dir, MaxBytes: 8, Stderr: &syncBuffer{}})
	if err != nil {
		t.Fatal(err)
	}
	defer l2.Close()
	if _, err := l2.Write([]byte("0123456789")); err != nil {
		t.Fatal(err)
	}
	fi, err = os.Stat(filepath.Join(dir, FileName))
	if err != nil {
		t.Fatal(err)
	}
	if got := fi.Mode().Perm(); got != 0o600 {
		t.Errorf("rotated log file mode = %o, want 600", got)
	}
}

func TestOpenAndWriteFailureFallsBackToStderr(t *testing.T) {
	// A directory in place of paper.log makes opening the file fail.
	dir := filepath.Join(t.TempDir(), DirName)
	if err := os.MkdirAll(filepath.Join(dir, FileName), 0o700); err != nil {
		t.Fatal(err)
	}
	stderr := &syncBuffer{}
	l, err := Open(Options{Dir: dir, Stderr: stderr})
	if err == nil {
		t.Fatal("Open succeeded with a directory at the log file path")
	}
	if l == nil {
		t.Fatal("Open returned nil logger on failure")
	}
	if _, err := l.Write([]byte("still here\n")); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if got := stderr.String(); got != "still here\n" {
		t.Fatalf("stderr = %q, want fallback line", got)
	}
	if l.Path() == "" || !strings.HasSuffix(l.Path(), FileName) {
		t.Errorf("Path = %q, want planned log path", l.Path())
	}

	// Empty Dir also disables file logging but keeps stderr.
	stderr.Reset()
	empty, err := Open(Options{Dir: "", Stderr: stderr})
	if err == nil || empty == nil {
		t.Fatalf("Open(empty dir) = (%v, %v), want logger and error", empty, err)
	}
	_, _ = empty.Write([]byte("fallback\n"))
	if stderr.String() != "fallback\n" {
		t.Errorf("empty-dir stderr = %q", stderr.String())
	}

	// A runtime file write failure (closed descriptor) disables file logging
	// without affecting stderr or panicking.
	okDir := filepath.Join(t.TempDir(), DirName)
	stderr.Reset()
	lw, err := Open(Options{Dir: okDir, MaxBytes: 1 << 20, Stderr: stderr})
	if err != nil {
		t.Fatal(err)
	}
	_ = lw.file.Close()
	if _, err := lw.Write([]byte("after close\n")); err != nil {
		t.Fatalf("Write after close: %v", err)
	}
	if _, err := lw.Write([]byte("again\n")); err != nil {
		t.Fatalf("second write after failure: %v", err)
	}
	if got := stderr.String(); got != "after close\nagain\n" {
		t.Fatalf("stderr after write failure = %q", got)
	}
	if lw.file != nil {
		t.Fatal("file handle remained active after write failure")
	}
}

func TestConcurrentWritesAndStderrMirror(t *testing.T) {
	dir := filepath.Join(t.TempDir(), DirName)
	stderr := &syncBuffer{}
	l, err := Open(Options{Dir: dir, MaxBytes: 1 << 20, Stderr: stderr})
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()

	const workers, perWorker = 8, 40
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := 0; i < perWorker; i++ {
				if _, err := fmt.Fprintf(l, "worker %d line %d\n", w, i); err != nil {
					t.Errorf("Write: %v", err)
					return
				}
			}
		}(w)
	}
	wg.Wait()
	data, err := os.ReadFile(filepath.Join(dir, FileName))
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(string(data), "worker "); got != workers*perWorker {
		t.Fatalf("file contains %d lines, want %d", got, workers*perWorker)
	}
	if got := strings.Count(stderr.String(), "worker "); got != workers*perWorker {
		t.Fatalf("stderr contains %d lines, want %d", got, workers*perWorker)
	}
	for w := 0; w < workers; w++ {
		for i := 0; i < perWorker; i++ {
			line := fmt.Sprintf("worker %d line %d\n", w, i)
			if !strings.Contains(string(data), line) {
				t.Fatalf("file missing %q", line)
			}
			if !strings.Contains(stderr.String(), line) {
				t.Fatalf("stderr missing %q", line)
			}
		}
	}
}

func TestNilLoggerAndCloseSafety(t *testing.T) {
	var l *Logger
	if n, err := l.Write([]byte("x")); n != 1 || err != nil {
		t.Fatalf("nil Write = (%d, %v)", n, err)
	}
	if l.Path() != "" || l.Dir() != "" {
		t.Fatal("nil logger returned a path")
	}
	if err := l.Close(); err != nil {
		t.Fatalf("nil Close: %v", err)
	}
	dir := filepath.Join(t.TempDir(), DirName)
	real, err := Open(Options{Dir: dir, Stderr: discard{}})
	if err != nil {
		t.Fatal(err)
	}
	if err := real.Close(); err != nil {
		t.Fatal(err)
	}
	if err := real.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
}
