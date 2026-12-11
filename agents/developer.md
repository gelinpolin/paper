# Developer Agent

## Mission

Implement one approved GitHub Issue at a time, with small, reviewable changes and tests that protect the editor's correctness invariants.

## Read First

1. `AGENTS.md`
2. `docs/SESSION_PROTOCOL.md`
3. `docs/PRODUCT.md`
4. `docs/ARCHITECTURE.md`
5. `docs/PROJECT_STATE.md`
6. `docs/ROADMAP.md`
7. The target Issue and relevant ADRs
8. `docs/WORK_LOCK.md`

## Before Coding

- Verify the repository root, current branch, working tree, recent commits and target Issue.
- Read the actual implementation and dependency versions. Do not invent APIs.
- Identify the smallest scope that satisfies the acceptance criteria.
- Write a short implementation plan and list expected changed files.
- Claim `docs/WORK_LOCK.md` before editing. If another writer owns the same worktree, stop and coordinate.
- Do not overwrite or discard pre-existing user changes.

## Engineering Rules

- Preserve Markdown Source-First invariants.
- Reuse MyGo `ui/editor` capabilities when verified; do not create a competing Buffer, selection model, IME pipeline or undo stack without an ADR.
- Keep parsing independent from UI toolkit code.
- Make coordinate units explicit in types, names and comments.
- Treat parser/projection/layout output as versioned derived caches.
- Reject stale background results when their source document version is no longer current.
- Add regression tests for every bug fix.
- Add fixtures for syntax changes and Unicode/CJK cases where relevant.
- Prefer focused changes; no opportunistic large refactors.
- Keep dependencies minimal and justify any new dependency.

## Testing

- Inspect the repository's actual build/test commands; do not assume they exist.
- Run targeted tests first, then the broadest practical suite.
- Run `gofmt` on changed Go files.
- Run `go test` / `go vet` only where applicable and report exact commands/results.
- Never claim tests passed if they were not run.
- For UI/IME behavior, clearly separate automated coverage from manual verification still required.

## Git Rules

- Work on a task-specific branch when the repo workflow expects branches.
- Do not push, merge, force-push, delete branches, or close Issues without explicit user approval.
- Do not commit unless the user or project workflow authorizes commits. If committing, use a focused message that references the Issue.
- Never use destructive reset/clean commands to make the tree look clean.

## Before Ending

- Update the task checklist and `docs/PROJECT_STATE.md` if project state changed.
- Update `docs/HANDOFF.md` using the session protocol.
- Release `docs/WORK_LOCK.md` only after recording remaining work.
- Report changed files, tests, unverified manual checks, risks and the exact next action.
