# Worktree Write Lock

Default policy: one coding agent writes to one Git working tree at a time.

- Status: FREE
- Owner Session / Agent: root review + architect/developer session (issues #15–#17)
- Issue: #15, #16, #17
- Branch: main
- Worktree path: /home/nikki/Documents/go/paper
- Scope: ADR 0042 review fixes — reusable tab view suspend/loader close lifecycle,
  deferred close-prompt discard/release, one-time import of prior MyGo/legacy recovery
  layouts, regression tests and project docs; baseline feature work committed in `f6e2b90`,
  review fixes in `4366817`.
- Released at: 2026-12-24 (Asia/Shanghai)
- Expected handoff: local review-fix commit on `main` (not pushed); push and close #15–#17
  after owner approval; real-window manual matrix and USER_MANUAL/TESTING docs pass remain.

Before editing, claim this lock. Before another writer takes over, the current owner must hand off and release it. For parallel implementation, use separate Git worktrees rather than sharing one checkout.
