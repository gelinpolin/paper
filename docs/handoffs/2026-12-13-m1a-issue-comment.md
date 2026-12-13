# Issue #2 status comment (2026-12-13)

> Not posted: the GitHub CLI token expired (HTTP 401). Post with
> `gh issue comment 2 -R gelinpolin/paper --body-file docs/handoffs/2026-12-13-m1a-issue-comment.md`
> after `gh auth login`.


Commit `f4d08bc` (branch `main`, not pushed). `go build ./...`, `go vet ./...`, `gofmt -l .` and
`go test ./...` are clean.

| AC | Status |
|---|---|
| AC-1 runs in source bytes | done — `projection.Build` returns runs including delimiters; `TestRuns`, `TestRunsDoNotDependOnReveal` |
| AC-2 language + pure tokenizer | done — `shell.tokenRuns` is pure; `TestTokenRuns`, `TestLineRuns` (a run crossing a line splits per line) |
| AC-3 faces | done — screenshot committed at `docs/images/m1a-faces.png` (unpublished, since the branch is not pushed) |
| AC-4 reveal | done — runs are independent of the caret |
| AC-5 links | lookup (`markdown.LinkAt`) and scheme filter (`openableURL`: http/https/mailto only) tested; **the Cmd+click itself is pending** — needs a human and a browser |
| AC-6 external change | done — `CanSave`/`Save`/`Reload` table tests; a refused save leaves the other writer's file untouched |
| AC-7 status + reload | done — `TestSaveRefusesWhenFileChanged`, `TestReload` |
| AC-8 regression | done — full suite, no new direct dependency, boundary test still passes |

### Design note

Inline faces go through MyGo's token pipeline: `Token.End` is a **source** byte offset and the
editor maps it with `l.toDisp`, so a token covering `**bold**` still paints the whole visible word
once the markers are hidden. The highlighter is a thin adapter over the projection; it never
parses. Recorded in `docs/decisions/0005-inline-faces.md`.

### Limitation found

`TokenStyle` carries colour, bold and italic only. **Strikethrough cannot be rendered**, so
`~~x~~` stays source in M1 rather than having its markers hidden without a strike. Code spans get
a colour, not a background or another family.

Next: the manual Cmd+click check, then the rest of M1 (ordered lists, drawn bullets, recovery,
copy filter).
