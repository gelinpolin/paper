# Headless UI suite in CI

- Status: **Done — implemented, locally verified and merged into local `main` as merge commit
  `461041b` (2026-12-20, feature commit `e411cb0` on `ci/headless-ui-tests`).** GitHub Issue
  not created (no owner approval for GitHub mutation); the workflow has not been run on GitHub
  from this session.
- Milestone: M5d / deferred CI polish
- Type: CI / testing
- Related: ADR 0017, `docs/TESTING.md`, `docs/PROJECT_STATE.md`.

## Context

`.github/workflows/ci.yml` only runs the pure packages; the shell/UI suite runs only locally in
`docs/TESTING.md`. The shell tests use MyGo's headless `ui.Tester` and pass with no display
(`env -u DISPLAY go test ./internal/shell`), so the headless UI suite can become a Linux CI job
while the real-window/IME/clipboard/assistive-technology matrix stays manual.

## Scope

- Add a `ui` CI job on `ubuntu-latest` (gofmt, `go build ./...`, `go vet ./...`,
  `go test ./internal/shell ./internal/mermaid ./internal/boundary`, and focused race) alongside
  the existing pure-package matrix.
- Document the job and keep the real-window manual matrix separate.
- Verify locally the same commands with `DISPLAY` unset; validate workflow YAML syntax.

Out of scope: real-window/IME/clipboard/AT automation, macOS/Windows UI CI (headless tests not
verified there yet), Math/raw HTML block rendering/Mermaid clickable nodes/EOF fence.
