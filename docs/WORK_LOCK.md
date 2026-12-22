# Worktree Write Lock

Default policy: one coding agent writes to one Git working tree at a time.

- Status: FREE
- Owner Session / Agent: root implementation session (production-readiness batch: file lifecycle,
  workspace file tree/preferences, image management, table keyboard selection, HTML export,
  HTML/CSS extensions, packaging, review hardening, docs)
- Issue: none (owner request: implement all production-readiness gaps, test, and push)
- Branch: main
- Worktree path: /home/nikki/Documents/go/paper
- Scope: all batch work merged on main and pushed 2026-12-22; parallel workstreams used separate
  git worktrees under /home/nikki/Documents/go/paper-wt (file-lifecycle, htmlcss-more,
  export-eof, packaging, table-keyboard, filetree-settings, image-management, export-menu,
  docs-manual, docs-project) and are merged.
- Released at: 2026-12-22 (Asia/Shanghai)
- Expected handoff: per-platform real-window manual matrix remains (see docs/TESTING.md and
  docs/HANDOFF.md); no active writer holds this worktree.

Before editing, claim this lock. Before another writer takes over, the current owner must hand off and release it. For parallel implementation, use separate Git worktrees rather than sharing one checkout.
