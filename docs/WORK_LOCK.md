# Worktree Write Lock

Default policy: one coding agent writes to one Git working tree at a time.

- Status: FREE
- Owner Session / Agent: root session (Mermaid viewer usability fix)
- Issue: none (owner request: fix Mermaid zoom occlusion and align interaction with Typora)
- Branch: main
- Worktree path: /home/nikki/Documents/go/paper
- Scope: internal/shell/mermaid.go, internal/shell/shell.go, internal/shell/input.go, internal/projection/projection.go comments, Mermaid tests, ADR 0034 and docs updates; all completed and verified
- Released at: 2026-12-22 (Asia/Shanghai)
- Expected handoff: owner review/commit; run real-window Linux Mermaid gesture/edit visual pass

Before editing, claim this lock. Before another writer takes over, the current owner must hand off and release it. For parallel implementation, use separate Git worktrees rather than sharing one checkout.
