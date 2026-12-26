# Worktree Write Lock

Default policy: one coding agent writes to one Git working tree at a time.

- Status: FREE
- Owner Session / Agent: root architect/developer session (MyGo v1.0.0-beta.16 upgrade + follow-up small changes)
- Issue: owner requests "把mygo版本更到最新，看看有什么地方可以优化的" and "把建议后续处理的小改动都做一下" (no GitHub Issue filed; natural-language requests)
- Branch: main (single commit `feat: upgrade MyGo to v1.0.0-beta.16` on top of 5317d0d; not pushed)
- Worktree path: /home/nikki/Documents/go/paper
- Scope: `go.mod`/`go.sum`; `internal/shell` editor state policy, AccessText accessibility callback and tests; `main.go`/`workbench.go` `OnOpenFiles` batching and test; `internal/editing/emoji.go` + emoji tests; docs/CHANGELOG/ADR 0022 amendment.
- Released at: 2026-12-26 (Asia/Shanghai); real-window beta.16 text/IME/invisible-character/SmoothCaret/accessibility and desktop multi-file open event checks remain pending.
- Before editing, claim this lock. Before another writer takes over, the current owner must hand off and release it. For parallel implementation, use separate Git worktrees rather than sharing one checkout.
