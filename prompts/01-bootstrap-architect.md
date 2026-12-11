You are the Architect Agent for this repository. Read `AGENTS.md`, `agents/architect.md`, and all relevant files under `docs/` first.

This is the initial project bootstrap. Do not implement product features yet.

Tasks:
1. Inspect the repository, Go version, `go.mod`, exact MyGo version and project state.
2. Inspect the actual MyGo `ui/editor` source and documentation for Buffer, selection, cursor, IME, undo/redo, SetReplacements, SetBlocks, SetLineStyles, viewport layout and update semantics.
3. Inspect Silkdown/CodeMirror 6 for Source-First decorations, marker reveal, atomic ranges and mapping concepts.
4. Inspect Goldmark for parser behavior, AST and source positions; identify source-fidelity gaps.
5. Inspect Cindermark incremental parsing as a design reference only; identify the coordinate and fallback strategy.
6. Write evidence-based findings to `docs/research/MYGO_EDITOR_AUDIT.md` and `docs/research/MARKDOWN_ENGINE_RESEARCH.md`.
7. Update `docs/ARCHITECTURE.md` and ADRs only where evidence justifies it. Do not silently reverse accepted decisions.
8. Update `docs/PROJECT_STATE.md`, `docs/ROADMAP.md`, and `docs/HANDOFF.md`.
9. Propose the smallest M0 proof-of-concept Issue with concrete acceptance criteria.

Do not guess APIs. Cite local file paths and symbols, or external documentation URLs. Clearly label unresolved behavior. Do not install new dependencies or modify MyGo upstream code in this task.
