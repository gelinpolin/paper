## Summary

<!-- What changed and why, in 1–3 sentences. Link the issue/task if one exists. -->

## Related issue / task

- Issue/task:
- ADR(s) added or amended:

## Verification

Commands run (with actual results):

```sh
gofmt -l .
env -u DISPLAY -u WAYLAND_DISPLAY go build ./...
env -u DISPLAY -u WAYLAND_DISPLAY go vet ./...
go mod tidy -diff
env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...
env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...
```

- [ ] Documentation/ADR updated (code is authoritative; no stale claims)
- [ ] Regression test added for bug fixes; fixtures/fuzz seeds added where applicable
- [ ] Manual real-window checks recorded or explicitly left pending in `docs/TESTING.md`

## Source-first checklist

- [ ] Markdown source buffer remains the single source of truth
- [ ] Rendering/projection/commands do not silently rewrite or normalize source
- [ ] Byte/rune/grapheme/UTF-16 coordinates were not mixed implicitly
- [ ] No separate authoritative rich-text document model or WebView/HTML/JS editor path introduced

## Risks and limitations

<!-- Known limitations, unverified platforms, follow-up work, or "none". -->
