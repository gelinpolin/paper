# Security Policy

Paper is a local native Markdown editor written in Go with MyGo Native UI. This file describes how to report security vulnerabilities, which versions are supported, and how dependencies are kept up to date.

## Supported versions

Paper is pre-1.0 and has no published release tags yet. Security fixes are developed on `main` and the current development branch; no older release line is maintained. Once tagged releases are published, this section will list the supported release line(s).

## Reporting a vulnerability

**Do not open a public issue for a suspected vulnerability.**

Use GitHub's private vulnerability reporting for this repository:

1. Open <https://github.com/gelinpolin/paper/security> and choose **Report a vulnerability**.
2. Include as much of the following as you can:
   - affected commit, branch or release;
   - platform and runtime (Linux/macOS/Windows, Go version, GTK/runtime notes);
   - reproduction steps or a minimal proof of concept;
   - impact and any suggested mitigation.

Please do not attach real documents, credentials, access tokens or personal data. If private reporting is unavailable, open a minimal public issue asking the maintainer for a private channel and omit exploit details until a private channel is established.

Maintainers will acknowledge the report, investigate, and coordinate a fix and disclosure. Please allow reasonable time for a fix before public disclosure.

## Security-relevant scope

Areas worth reviewing when reporting or fixing issues include:

- document loading/saving (UTF-8 checks, atomic replacement, file permissions);
- recovery sidecar files under the MyGo user data directory;
- HTML/CSS parsing and standalone HTML export escaping and unsafe-URL filtering;
- embedded renderers and scripts (MyGo Markdown parser, Untie math, Pele/goja Mermaid) including resource limits and timeouts;
- local file links, workspace file-tree path containment and deletion guards;
- image clipboard/drag-drop import validation and `assets/` writes;
- dependency pinning and release artifact integrity.

Issues in pinned upstream modules (`github.com/egoist/mygo`, `caelyreth/untie`, Pele/goja, `fpdf`, `golang.org/x/image`, etc.) should also be reported upstream; mention them here if they affect Paper's threat model.

## Dependency and security update process

- Runtime dependencies are pinned in `go.mod` / `go.sum`; the MyGo platform pin is an exact version and is changed only with a verified build/test/race run and an ADR when the platform contract changes. Do not add unpinned runtime dependencies or fork MyGo without an ADR and owner approval.
- Update workflow:
  1. bump the dependency in `go.mod`;
  2. run `go mod tidy` (commit `go.mod`/`go.sum` together);
  3. run `gofmt -l .`, `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...`, `env -u DISPLAY -u WAYLAND_DISPLAY go vet ./...`, `go mod tidy -diff`, and the full test/race suites;
  4. update `THIRD_PARTY_NOTICES.md` when versions, licenses or embedded fonts change;
  5. record user-visible or compatibility changes in `CHANGELOG.md`.
- Vulnerability scanning is documented as an optional local check because it needs network access to the Go vulnerability database:
  `go run golang.org/x/vuln/cmd/govulncheck@latest ./...`.
  It is not a required CI job in this repository; run it when updating dependencies or preparing a release and track/fix reported findings. `go mod verify` checks downloaded module sums offline.
- Release artifacts are currently unsigned Go binaries in tar.gz archives (see `docs/INSTALL.md`); signing/notarization and platform installers are tracked as a known delivery gap in `docs/PROJECT_STATE.md`.
