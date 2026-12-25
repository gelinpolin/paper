// Package diag writes Paper's local diagnostic log. The log stays on the
// local machine: there is no network or telemetry access. Each log line is
// written to the caller's stderr writer as well as the bounded log file, so
// existing standard-library log calls remain visible in terminals while also
// persisting where Windows GUI launches hide stderr.
package diag

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"sync"
)

const (
	// DirName is the log directory created inside the app's user-data directory.
	DirName = "logs"
	// FileName is the active log file name; a rotation keeps one ".1" backup.
	FileName = "paper.log"
	// DefaultMaxBytes caps each log file at 1 MiB. With the single .1 backup the
	// log directory stays below about 2 MiB.
	DefaultMaxBytes int64 = 1 << 20
)

// Options configures Open.
type Options struct {
	// Dir is the directory that holds paper.log. An empty Dir disables file
	// logging while keeping stderr fallback.
	Dir string
	// MaxBytes is the per-file size cap. Values <= 0 use DefaultMaxBytes.
	MaxBytes int64
	// Stderr receives every log line in addition to the file. Nil uses
	// os.Stderr.
	Stderr io.Writer
}

// Logger is a thread-safe log sink that mirrors every write to stderr and a
// size-capped, single-backup rotating file. A nil Logger is safe to use and
// discards writes. When the file cannot be opened or written, writes still go
// to stderr and never block or fail the caller.
type Logger struct {
	mu       sync.Mutex
	dir      string
	path     string
	maxBytes int64
	stderr   io.Writer
	file     *os.File
	size     int64
}

// Open prepares the log directory and opens paper.log for appending. It
// returns a usable Logger even when err is non-nil: in that case file logging
// is disabled and writes fall back to stderr.
func Open(opts Options) (*Logger, error) {
	maxBytes := opts.MaxBytes
	if maxBytes <= 0 {
		maxBytes = DefaultMaxBytes
	}
	stderr := opts.Stderr
	if stderr == nil {
		stderr = os.Stderr
	}
	l := &Logger{maxBytes: maxBytes, stderr: stderr}
	if opts.Dir == "" {
		return l, errors.New("diag: log directory unavailable")
	}
	l.dir = filepath.Clean(opts.Dir)
	l.path = filepath.Join(l.dir, FileName)
	if err := os.MkdirAll(l.dir, 0o700); err != nil {
		return l, err
	}
	// Tighten the directory when the platform and filesystem allow it; an
	// existing directory may have been created with another mode.
	_ = os.Chmod(l.dir, 0o700)
	f, err := os.OpenFile(l.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return l, err
	}
	_ = f.Chmod(0o600)
	size := int64(0)
	if info, err := f.Stat(); err == nil {
		size = info.Size()
	}
	l.file = f
	l.size = size
	return l, nil
}

// Dir returns the planned log directory, or "" when no log directory was
// configured. It stays set if opening the log file failed.
func (l *Logger) Dir() string {
	if l == nil {
		return ""
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.dir
}

// Path returns the planned or active log file path, or "" when no log
// directory was configured. It stays set if opening the log file failed.
func (l *Logger) Path() string {
	if l == nil {
		return ""
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.path
}

// Write mirrors p to stderr and the log file, rotating paper.log to paper.log.1
// first when appending p would exceed the size cap. A single write larger than
// the cap is truncated so each file stays bounded. File failures silently
// disable file logging while stderr output continues; Write always reports
// success so logging never breaks a caller.
func (l *Logger) Write(p []byte) (int, error) {
	if l == nil {
		return len(p), nil
	}
	n := len(p)
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.stderr != nil {
		_, _ = l.stderr.Write(p)
	}
	if l.file != nil && n > 0 {
		if l.maxBytes > 0 && int64(len(p)) > l.maxBytes {
			p = p[:l.maxBytes]
		}
		if l.maxBytes > 0 && l.size > 0 && l.size+int64(len(p)) > l.maxBytes {
			l.rotateLocked()
		}
		if l.file != nil {
			if _, err := l.file.Write(p); err != nil {
				// Keep stderr output; never recurse into logging from a log write.
				_ = l.file.Close()
				l.file = nil
			} else {
				l.size += int64(len(p))
			}
		}
	}
	return n, nil
}

// rotateLocked moves the current file to paper.log.1 and reopens a fresh,
// empty paper.log. If rotation cannot rename, it truncates the active file so
// the log stays bounded; if the fresh file cannot be opened, file logging is
// disabled and stderr fallback remains.
func (l *Logger) rotateLocked() {
	if l.file != nil {
		_ = l.file.Close()
		l.file = nil
	}
	backup := l.path + ".1"
	_ = os.Remove(backup)
	_ = os.Rename(l.path, backup)
	f, err := os.OpenFile(l.path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		l.size = 0
		return
	}
	_ = f.Chmod(0o600)
	l.file = f
	l.size = 0
}

// Close flushes and closes the log file. It is safe to call more than once.
func (l *Logger) Close() error {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file == nil {
		return nil
	}
	err := l.file.Close()
	l.file = nil
	return err
}
