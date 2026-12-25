# ADR 0044: Local Diagnostics Log and Menu Access

- Status: Accepted (2026-12-25)
- Date: 2026-12-25
- Related: ADR 0035 (desktop document lifecycle), ADR 0036 (settings/preferences), ADR 0042 (single-window workbench)

## Context

Paper reported runtime failures through the standard-library `log` package,
which writes only to stderr. Windows release builds use `-H=windowsgui`, so
stderr is hidden; user-visible failures often appeared only as a transient
status message. Users and maintainers had no local file to retrieve after a
failed open, save, export, recovery or image import, and no diagnostics entry
in the native menus. This was a P1 delivery/process gap from the maturity
audit: no local log/diagnostics file, and Windows GUI hides stderr.

The project has no bug-reporting/telemetry channel and must keep the source
buffer as the single authoritative document. Diagnostics must therefore stay
local, avoid network access, never include document content, clipboard content
or secrets, and never block startup when the filesystem is unavailable.

## Decision

### Local bounded log

- `internal/diag` provides a small, pure-Go, thread-safe `Logger` (a
  mutex-protected `io.Writer`) with no MyGo or network dependency.
- `main.initLogging` resolves the application data directory through the same
  MyGo helper used by preferences (`mygo.App.Path(mygo.PathUserData)`) and
  places the log at `<userData>/logs/paper.log`. It reuses the existing
  user-data directory instead of creating a separate application directory.
- The active file is capped at **1 MiB** (`diag.DefaultMaxBytes`). On the next
  write that would exceed the cap, the active file is renamed to
  `paper.log.1` and a fresh active file is started. Only one backup is kept,
  so the log directory is bounded to about 2 MiB. A single log entry larger
  than the cap is truncated to the cap so each file remains bounded.
- On POSIX platforms the log directory is created/kept `0700` and the log file
  `0600` (rotation recreates the fresh file `0600`). Windows ignores these
  mode bits.
- Every write mirrors to stderr and the file. If the directory/file cannot be
  opened, or a later file write fails, file logging is disabled silently and
  stderr output continues; startup is never blocked. `initLogging` still
  returns a usable stderr-only logger and main logs the open error before
  continuing. A rotation rename failure falls back to truncating the active
  file; a failed fresh-file open leaves stderr-only logging.
- Standard-library `log` is redirected to this logger, so all existing and new
  `log.Printf`/`log.Fatal` calls persist. Startup logs one line with build
  `version`, OS/architecture, data directory and log path; normal exit logs
  `paper: exit`. Main's post-init body runs inside `runWithLogging`, which
  registers the sink-close defer before the recover defer. LIFO order therefore
  logs `paper: panic` plus the stack trace while `paper.log` is still open,
  then closes the sink before re-panicking (so the stack reaches the file when
  stderr is hidden). Panics before `initLogging` (CLI validation and path
  resolution) and panics in non-main goroutines remain stderr-only and are not
  captured in the file.

### What is logged

Key failure paths add bounded error messages (paths and error strings are
acceptable; document source, buffer contents, clipboard contents and secrets
are not):

- recovery keeper/store/restore failures, recovery import/setup failures,
  ignored recovery-copy removal failures, and watcher setup/reload failures;
- save/save-as failures (read-only, atomic write, save dialogs) at the shell
  and workbench boundaries;
- open/read failures (file menu, recent documents, drag/drop open, workspace
  file-tree open/read and local-link resolution). CLI argument validation
  (`checkFiles` for missing/directory/unsupported paths) runs before
  `initLogging` and stays stderr-only; post-launch `OpenFile` read errors are
  logged;
- HTML and PDF export dialog/write/render failures;
- image/asset import, file picker and clipboard-PNG paste failures;
- settings load and save failures;
- diagnostics menu action failures.

No code logs `snap.Source`, `editor.Buffer` text, `shell.ExportData.Source`,
clipboard reads, or document content. Tests pin that save and export failures
log their errors without a sentinel document body.

### User-facing access

- The existing custom `View` menu gains, after a separator following Toggle
  Full Screen, two unaccelerated items: **Open Log Folder** and **Copy
  Diagnostics**. They dispatch through the existing window registry to the
  active shell app's status bar, matching the Workspace/View action wiring, so
  they work across platforms without modal UI or accelerator conflicts.
- `Open Log Folder` verifies that logging opened without error, that the log
  directory exists as a directory (not a regular file blocking the path) and
  that an opener is installed, then opens it through `mygo.Shell.OpenPath`
  (injectable in tests). Success shows `Opened log folder`; an unavailable
  directory shows `Open log folder failed: log folder unavailable`, while
  opener/host errors show `Open log folder failed: <reason>` and log the
  failure.
- `Copy Diagnostics` copies a short plain-text summary containing only build
  version, OS, architecture, Go version, log file path and log status
  (active/unavailable) through `mygo.Clipboard.Write` (`transfer.TextData`).
  Success shows `Diagnostics copied`; failure shows `Copy diagnostics
  failed: <reason>` and logs the error. It never includes workspace paths,
  open document names or document content.

### Privacy and platform behavior

- Local only: no telemetry, network request, upload or automatic bug report.
- Logs contain runtime diagnostics only. Users can open/copy them manually.
- On Windows GUI builds stderr is hidden as before, but the same messages are
  written to `<userData>/logs/paper.log` and the log folder can be opened
  from View.
- The log is plain UTF-8/OS text with standard `log` timestamps.

## Consequences and Limits

- Adds `internal/diag` (17 Go packages total) and `diagnostics.go` in the
  root package. No new external dependencies.
- There is no in-app log viewer, log-level UI, per-day rotation, size setting
  or retention beyond the single `.1` backup; the log is best-effort and may
  lose entries written during an abnormal process termination.
- Logging is not a replacement for fixing silent failure paths: failures that
  only update status remain status-only unless listed above.
- Headless tests cover deterministic rotation/cap, permissions (where
  portable), open/write-failure fallback, concurrent multi-writer/stderr
  mirroring, startup/exit entries, panic stack written to `paper.log` before
  the sink closes, workbench save/open/export logging without document content,
  and menu action status with injected opener/clipboard hooks including
  unavailable/missing/blocked log directories. Real-window menu clicks, OS
  file-manager opening, system clipboard copy and Windows `-H=windowsgui`
  log-file visibility remain manual matrix items.
