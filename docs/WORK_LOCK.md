# Worktree Write Lock

Default policy: one coding agent writes to one Git working tree at a time.

- Status: FREE
- Owner Session / Agent: root implementation session (production-readiness batch + PDF export:
  file lifecycle, workspace file tree/preferences, image management, table keyboard selection,
  HTML/PDF export, HTML/CSS extensions, packaging, review hardening, docs)
- Issue: none (owner requests: implement all production-readiness gaps; add PDF export with
  expanded tables and complete Mermaid diagrams; outline/anchor navigation; move Files sidebar
  actions to menus, unify the Sidebar switch and use sidebar tabs; test and push)
- Branch: main
- Worktree path: /home/nikki/Documents/go/paper
- Scope: production batch merged on main and pushed 2026-12-22; PDF export (ADR 0039) and its
  limit-removal follow-up (bold/italic/mono fonts, syntax-highlighted code, vector math, data-URL
  images, 8× Mermaid, non-blocking background export) committed/pushed 2026-12-23; PDF HTML/CSS
  layout (reusing `internal/htmlcss`), inline Markdown/HTML images and emoji/rare-glyph font
  fallback stack with BMP PUA remapping (ADR 0039 2026-12-23 amendment) completed/tested with
  visual checks 2026-12-23; PDF bookmark outline/internal link jumps and editor raw HTML
  `<a href>` navigation (ADR 0040) completed/tested 2026-12-23; status bar Outline/filename swap and
  styled Files/Outline switch chips completed/tested 2026-12-23 (ADR 0015 amendment); tabbed
  Outline/Files sidebar, single Sidebar status switch and Workspace menu file operations
  completed/tested 2026-12-23 (ADR 0041); parallel workstreams used separate
  git worktrees under /home/nikki/Documents/go/paper-wt (file-lifecycle, htmlcss-more,
  export-eof, packaging, table-keyboard, filetree-settings, image-management, export-menu,
  docs-manual, docs-project) and are merged.
- Released at: 2026-12-23 (Asia/Shanghai)
- Expected handoff: per-platform real-window manual matrix remains (see docs/TESTING.md and
  docs/HANDOFF.md); no active writer holds this worktree.

Before editing, claim this lock. Before another writer takes over, the current owner must hand off and release it. For parallel implementation, use separate Git worktrees rather than sharing one checkout.
