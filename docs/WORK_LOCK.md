# Worktree Write Lock

Default policy: one coding agent writes to one Git working tree at a time.

- Status: FREE
- Owner Session / Agent: root architect/developer session
- Issue: P0-3 + P1 delivery batch (untitled draft recovery, session/tabs/Quick Open, docs drift + CI/governance, local diagnostics log, image upgrades, standalone HTML export parity, settings/theme/font UI, file-tree upgrades, Markdown extensions, editor modes/printing)
- Branch: main (all feature branches merged/fast-forwarded into `main`; final feature commit `a554d78`; final root state-docs commit follows)
- Worktree path: /home/nikki/Documents/go/paper
- Scope: integration of independently verified worktree branches (ADR 0042 amendment + ADRs 0044–0051), update of canonical `docs/PROJECT_STATE.md` / `docs/HANDOFF.md` / `docs/ROADMAP.md` / `docs/WORK_LOCK.md`, minor verifier doc nits, final full headless verification and push to `main/main`. Feature branches used isolated worktrees under `/home/nikki/Documents/go/paper-wt/`.
- Released at: 2026-12-25 (Asia/Shanghai); real-window manual matrix, stateful incremental parsing, general split view and cleanup of old merged local worktrees/branches (owner approval required) remain pending.

Before editing, claim this lock. Before another writer takes over, the current owner must hand off and release it. For parallel implementation, use separate Git worktrees rather than sharing one checkout.
