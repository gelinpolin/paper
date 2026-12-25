# Contributing to Paper

Paper is a native, source-first Markdown editor written in Go with MyGo Native UI. Markdown source in the editor buffer is the single authoritative document; every parser node, projection, decoration, layout cache and rendered widget is derived and disposable.

## Before you start

Read `AGENTS.md`, `docs/SESSION_PROTOCOL.md`, `docs/PROJECT_STATE.md`, `docs/ROADMAP.md`, the relevant ADRs in `docs/decisions/`, and `docs/USER_MANUAL.md` / `docs/TESTING.md` for the area you are changing. Repository state, tests and Git history are authoritative over chat or old handoff notes.

For agent sessions, follow `docs/SESSION_PROTOCOL.md`: use a separate Git worktree and branch per writer, check `docs/WORK_LOCK.md`, and do not edit the same worktree concurrently. Do not push branches, merge, tag or close issues without explicit approval. Keep `docs/PROJECT_STATE.md`, `docs/HANDOFF.md` and (when milestone status changes) `docs/ROADMAP.md` updated at the end of a session.

## Source-first invariants

- Never introduce a separate authoritative rich-text document model.
- Never silently rewrite or normalize Markdown during rendering or saving; preserve line endings, delimiters, whitespace and source spelling.
- Formatting and structure commands must edit the source buffer; AST/projection/widgets are derived state.
- Keep Markdown parsing independent of MyGo UI types; respect `internal/boundary` rules.
- Source ranges are UTF-8 byte offsets. Do not implicitly mix byte, rune, grapheme and UTF-16 offsets; add Unicode/CJK tests for behavior changes.
- Native UI only for the editor surface: no WebView, HTML or JavaScript editor implementation.

## Build and test

Requirements are Go `1.27.3` or newer as declared in `go.mod`; Linux also needs GTK 4 at runtime. No cgo, Node.js or WebView toolchain is required.

```sh
gofmt -l .                                             # must print nothing
env -u DISPLAY -u WAYLAND_DISPLAY go build ./...
env -u DISPLAY -u WAYLAND_DISPLAY go vet ./...
go mod tidy -diff                                      # must show no diff
env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...
env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...
```

On a desktop session the `env -u DISPLAY -u WAYLAND_DISPLAY` prefix can be omitted. Useful Makefile targets: `make build`, `make test`, `make race`, `make vet`, `make fmt`, `make fmt-check`, `make tidy-check`, `make bench-smoke`, `make fuzz-smoke`, `make dist`.

Bounded exploratory gates (same as CI smoke jobs):

```sh
env -u DISPLAY -u WAYLAND_DISPLAY go test -run '^$' -bench . -benchtime=1x -benchmem ./...
env -u DISPLAY -u WAYLAND_DISPLAY go test ./internal/markdown -run '^$' -fuzz FuzzParse -fuzztime=10s
env -u DISPLAY -u WAYLAND_DISPLAY go test ./internal/projection -run '^$' -fuzz FuzzProjection -fuzztime=10s
```

CI (`.github/workflows/ci.yml`) runs gofmt, `go mod tidy -diff`, build/vet, pure-package tests on Linux/macOS/Windows, the headless UI suite plus race on Linux, a bounded benchmark smoke job and a bounded fuzz smoke job. Release tagging (`.github/workflows/release.yml`) runs formatting/tidy/build/vet/full tests/race before building archives; no release tags have been published yet.

## Tests and documentation

- Every bug fix needs a regression test. Every new syntax feature needs Markdown fixtures and `all-features.md` coverage where applicable.
- Keep tests deterministic and headless-friendly; real-window checks that cannot run in CI belong in the manual matrix in `docs/TESTING.md`.
- Rendering changes should prove source bytes were not rewritten. Preserve source fidelity for LF/CRLF/CR, missing final newline, CJK/emoji and IME behavior.
- Code is authoritative. When changing behavior, update the affected docs in the same change: `README.md`, `docs/USER_MANUAL.md`, `all-features.md`, `docs/TESTING.md`, `docs/INSTALL.md`, `docs/ARCHITECTURE.md`, `docs/PRODUCT.md`, and the ADR or amendment in `docs/decisions/`. Do not leave contradictory pre-ADR statements behind; do not claim unverified behavior.
- Architecture or contract changes require an ADR in `docs/decisions/` (new numbered file, or an amendment note in the existing ADR) and an update to the ADR index in the user manual.

## Issues, commits and pull requests

- Search existing issues/PRs first. Do not invent labels, milestones, assignees or issue numbers; inspect the repository.
- Keep changes small and scoped. Do not include unrelated refactors or modify another writer's files.
- Use clear commit messages (for example `fix: ...`, `feat: ...`, `docs: ...`, `ci: ...`) and separate documentation/CI commits when that makes review easier.
- Fill in `.github/PULL_REQUEST_TEMPLATE.md` with verification commands and actual results. Report limitations honestly; never claim a test passed unless it was executed.
- Leave the worktree clean (commit or report uncommitted work explicitly).

## Dependencies and licensing

Avoid unnecessary dependencies. Runtime dependencies are pinned in `go.mod` / `go.sum`; do not add unpinned runtime dependencies, and do not fork MyGo without an ADR and owner approval. Follow the dependency/security update checklist in `SECURITY.md`, update `THIRD_PARTY_NOTICES.md` for license or embedded-font changes, and note that optional vulnerability scanning (`govulncheck`) requires network access and is a documented local check rather than a required CI job.
