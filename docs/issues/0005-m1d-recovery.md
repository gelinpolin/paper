# M1d — Crash-Recovery Baseline

- Status: Approved 2026-12-13 (owner: continue per plan, no further confirmations).
- Milestone: M1
- Type: feature slice
- Related: #2 (save guard), ADR 0001

## Context

A crash loses unsaved edits. MyGo ships a full document manager with autosave and recovery
(`Documents[T]`), but adopting it would hand saving to the framework: its autosave writes the
user's .md in place, displacing paper's atomic save. Paper keeps its own save path and adds a
sidecar that never touches the .md.

## Expected Behavior

- While the buffer has unsaved edits, a sidecar is written under the app's user-data directory:
  at most once a second of quiet, and at most every five seconds of continuous typing.
- When the buffer is back in sync with the file (saved, or undone to the saved text), the sidecar
  is deleted.
- On launch, if a sidecar exists and the file's size and mtime still match the ones recorded with
  it, the sidecar's text is loaded into the buffer as unsaved edits. If they differ, the sidecar
  is left alone and the app opens the file normally, reporting that a recovery copy exists.
- The .md is never written by recovery; only the user's save writes it.

## Acceptance Criteria

- [ ] AC-1 Store: a record (path, size, mtime, saved-at, text) is written atomically with mode
      0600 in a directory created 0700, and read back exactly.
- [ ] AC-2 Stamp: `Matches` is true only when size and mtime are equal.
- [ ] AC-3 Keeper: writes after a quiet period, not on every keystroke; waits at most five seconds
      under continuous edits; stops writing once the buffer is unmodified and removes the record.
- [ ] AC-4 Restore: a matching record replaces the buffer text as an unsaved edit (`Modified()` is
      true, `Undo` can still reach the file's text); a mismatching record restores nothing.
- [ ] AC-5 Save: a successful save discards the record.
- [ ] AC-6 No .md write: a test asserts the file's bytes are untouched while recovery runs.
- [ ] AC-7 Regression: full suite, build, vet, gofmt; no new dependency; the UI boundary holds
      (`recovery` imports no `ui`).

## Out of scope

- Restoring into a window with a dialog; conflicts are reported as a status line in M1.
- Multiple documents, sessions across instances, iCloud/network paths.
