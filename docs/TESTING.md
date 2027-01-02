# Testing

The source buffer is authoritative; every test that renders must also prove the
bytes were not rewritten. The automated suite is the gate; the UI matrix below
covers what a headless Go test cannot (a real display, the OS clipboard, IME,
Ctrl+click and a process crash).

## Automated

```sh
gofmt -l .
go build ./...
go vet ./...
go mod tidy -diff
go test -count=1 ./...
go test -race -count=1 ./...
```

README screenshots (2026-12-26):

```sh
PAPER_SCREENSHOT=1 env -u DISPLAY -u WAYLAND_DISPLAY \
  go test -count=1 . -run TestReadmeScreenshots -v -timeout 120s
```

Refresh the feature screenshots used by the README (table, code, math, Mermaid, HTML, outline, etc.):

```sh
PAPER_SCREENSHOT=1 env -u DISPLAY -u WAYLAND_DISPLAY \
  go test -count=1 ./internal/shell \
  -run 'TestCodeSyntaxHighlightScreenshot|TestK2bHTMLScreenshot|TestBlockImageScreenshot|TestMathScreenshot|TestMermaidScreenshot|TestOutlineScreenshot|TestTableInteractionScreenshot|TestQuoteTaskScreenshot' \
  -v -timeout 180s
```

Native packaging smoke (2026-12-29; MyGo CLI is pinned by `go.mod` `tool`):

```sh
MYGO_UPDATER_PRIVATE_KEY="$(cat path/to/mygo-update.key)" \
  MYGO_LDFLAGS='-X main.version=0.1.0' \
  go tool mygo build -platform linux/amd64,linux/arm64 -version 0.1.0
build/linux-amd64/paper --version   # => paper 0.1.0
file build/linux-amd64/paper build/linux-arm64/paper
ls build/linux-amd64/update-linux-amd64.json build/linux-arm64/update-linux-arm64.json
```

Omit `MYGO_UPDATER_PRIVATE_KEY` for a plain installable build without update manifests.

Local diagnostics (ADR 0045) focused checks:

```sh
env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./internal/diag -v
env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 . -run 'InitLogging|WorkbenchFailuresLogged|DiagnosticsMenuActions|ViewMenuDiagnostics' -v
```

Interface language (i18n, ADR 0052) focused checks:

```sh
env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./internal/i18n -v
env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./internal/shell -run 'TestChinese|TestSettingsLanguageSelector|TestQuickOpenLanguageChange|TestLiveLanguageSwitch|TestStatusBarLocalizesOnlyPathlessUntitledNames|TestChineseAlertsTitlesAndAccessibleLabels' -v
env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 . -run 'TestWorkbenchChinese|TestWorkbenchSettingsLanguageSelector' -v
```

Lazy asynchronous workspace tree (ADR 0053, 2027-01-02):

```sh
env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./internal/shell -run 'TestWorkspaceTreeLoadsOnlyRootUntilExpanded|TestWorkspaceMountDoesNotBlockOnListing|TestWorkspaceStaleListingIsIgnoredAfterSwitch' -v
env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./internal/workspace -v
env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 . -run 'TestWorkspaceWatcher|TestRefreshWorkspaceTree|TestWorkbenchWorkspaceTreeStaysInSyncAcrossTabs|TestWorkbenchMoveRetargets' -v
```

Named coding themes (ADR 0054, 2027-01-02):

```sh
env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./internal/theme ./internal/settings -v
env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./internal/shell -run 'TestNamedThemes|TestNamedThemeAppliesLiveAndPreservesSource|TestSettingsShowsNamedTheme|TestThemeDisplayNames|TestThemePreferencesApplyLiveAndPreserveSource|TestSettingsDialogEscapeBackdropAndThemeSelect|TestChineseWindowLabelsAndLiveLanguageSwitch' -v
env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 . -run 'TestPreferencesStorePersistsNamedThemeAndAppliesBeforeMount|TestSettingsUIAppliesPersistsAndBroadcastsAcrossTabs' -v
```

Sidebar resizable width (ADR 0042 2026-12-26 amendment):

```sh
env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./internal/shell -run 'TestSidebarResize|TestSidebarWidth|TestOutlineLayout|TestOutlineStatusRowSurvivesNarrowWindow' -v
env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./internal/settings . -run 'SidebarWidth|PreferencesStoreSidebarWidth|WorkbenchSidebarWidth' -v
```

Table grid insert + undo viewport (2026-12-26):

```sh
env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./internal/shell -run 'TestTableInsertFromGridUndoKeepsViewportAtTable|TestTableToolbarButtons|TestTableContextMenuInsertsAndAligns|TestTableMoveCommandsAndUndo' -v
```

MyGo v1.0.0-beta.16 upgrade / `AccessText` accessibility migration (2026-12-26):

```sh
env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./internal/shell -run 'TestMermaidFullScreenAccessibleValueExcludesHiddenText|TestTableClickKeepsGridAndEditsOneCell|TestTableTabMovesCellsAndAppendsRow' -v
```

MyGo v1.0.0-beta.16 follow-up small changes (2026-12-26):

```sh
env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./internal/shell -run 'TestEditorStatesKeepInvisibleCharacterDisplayAndSmoothCaret|TestEmojiShortcodeTypingAndUndo|TestEmojiShortcodePerCharacterTyping' -v
env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./internal/editing -run 'TestInsertEmojiBeforeTypedColon' -v
env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 . -run 'TestWorkbenchOpenFilesBatch' -v
```

Memory/scroll optimization — engine idle unload and Pele program release (2026-12-26):

```sh
env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./internal/mermaid -run 'TestPeleProgram' -v
env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./internal/shell -run 'TestDiagramLoaderUnloadsIdleEngineAndReloads|TestMathLoaderUnloadsIdleEngineAndReloads|TestDiagramLoaderCacheBound|TestMathLoaderCacheBound|TestDiagramLoaderCloseCancelsRender|TestMermaidEngineClosesWithWindow' -v
```

Focused and exploratory runs:

```sh
go test -count=5 ./internal/markdown ./internal/projection ./internal/shell ./internal/editing
go test ./internal/markdown -run '^$' -bench 'BenchmarkParse|BenchmarkMyGoParseAndEdit' -benchmem
go test ./internal/projection -run '^$' -bench BenchmarkProjectionBuild -benchmem
go test ./internal/markdown -run '^$' -fuzz FuzzParse -fuzztime=30s
go test ./internal/projection -run '^$' -fuzz FuzzProjection -fuzztime=30s
go test ./internal/shell -run 'Mermaid|Diagram' -v
go test ./internal/markdown ./internal/shell -run 'TestCode|TestFenced'
go test ./internal/shell -run '^$' -bench BenchmarkCodeLineTokens1MB -benchmem
go test ./internal/shell -run '^$' -bench 'BenchmarkCodeLineTokens1MB|BenchmarkCodeTokenCacheReuse1MB' -benchmem
go test ./internal/editing ./internal/shell -run 'SplitBlock|CtrlEnter'
go test ./internal/shell -run 'TableMove|TableMultiCell|TableDrag|TableRowDrag|TableColumnDrag|TableColumnResize|TableHorizontal|TableCustomWidth|TableWindowResize|TallTable|RawHTMLImage|ApplyReusesParsed|SourceVersion|TableInactive|TableActiveCellGrowth|TableColumnResizeReflows|TableTallMultiLine|TableMultiCellSelectionCopy|TableTSVPaste|TableSelectionContextMenu|TableColumnMovePreservesPaddedSpacing|TableColumnDragPreservesPaddedSpacing|TableRaggedAndExplicitEmptyPaste|TableClipboardLineEndingsAndEmptyNoOp|TableSingleValueFillAndTabDoesNotFill|TableShortRowPasteFromMissingCells|TableSelectionPlatformCutDeleteAndUndo|TableSelectionMenuOnUnselectedCellCopiesTSV|TableSelectionContextMenuNoHoverHasNoTrailingSeparator|ToggleSourceModeClearsTableSelection|SourceModeRoutesActOnSourceNotTableSelection|ParseTableClipboardRaggedAndLineEndings|PasteTableSelectionWithoutContextKeepsState|PasteTableSelectionEmptyClipboardKeepsSelection|ClearTableSelectionEmptyCellsIsHandled|DeleteKeyOnEmptySelectionDoesNotEditDocument|CopyAndCutTableSelectionWithoutContext|StaleTableSelection|EditingDocumentWhileTableSelectedDropsStaleSelection|TableExpandCollapseOption|TableExpandKeepsHorizontalScroll|DocumentTypographyDefaults' -v
go test ./internal/editing -run 'PasteTableCells|ClearTableCells|InsertTableRow|InsertTableColumn|MoveTable|TaskListTablePrefix|SanitizeCellText|DeleteTable(Row)?EOF' -v
go test ./internal/shell -run 'Mermaid(Inline|FullScreen|Narrow|FullScreenFit)' -v
go test ./internal/shell -run 'Image(FileChange|CacheRevalidates|Recheck|Stat|Load|Failure|Cache)' -v
go test ./internal/markdown ./internal/projection -run 'Script|SupSub' -v
go test ./internal/shell -run 'SupSub|TableCellSupSub' -v
go test ./internal/math -run 'Untie|Unicode|CJK|Display|Invalid|Empty|Key' -v
go test ./internal/markdown ./internal/projection -run 'Math|CJK' -v
go test ./internal/shell -run 'Math|TableCellMath' -v
go test ./internal/markdown ./internal/projection -run 'Extension|Footnote|Alert|FrontMatter|TOC' -v
go test ./internal/editing -run 'RenderedCopy' -v
go test ./internal/shell -run 'TestShellExtensions' -v
go test ./internal/export -run 'TestHTMLExtensions|TestPDFExtensions' -v
go test ./internal/shell -run '^$' -bench 'BenchmarkEnsureParsedUnchanged1MB' -benchmem
# Bounded CI smoke equivalents: -bench . -benchtime=1x and -fuzz=Fuzz... -fuzztime=10s
PAPER_SCREENSHOT=1 go test ./internal/shell -run 'TestCodeSyntaxHighlightScreenshot|TestTableInteractionScreenshot|TestMermaidScreenshot|TestMathScreenshot'
go test -race ./internal/shell ./internal/projection ./internal/mermaid ./internal/math
```

Prerelease workflow validation (2026-12-29, GitHub Actions [run 52503288600](https://github.com/gelinpolin/paper/actions/runs/52503288600), commit `b17abd2`, optimized workflow): the first `workflow_dispatch` attempt ([run 52500653538](https://github.com/gelinpolin/paper/actions/runs/52500653538)) created tag `v0.1.0-rc.4` and the draft release, then failed because the `macos-latest` job sat queued for 15 minutes and was cancelled by GitHub before starting; `verify` (1m15s step / 3m22s job), Linux (4m06s job) and Windows on Ubuntu (4m08s job) succeeded, and `publish` was skipped (all-build-success guard worked). A retry with the same `workflow_dispatch` inputs succeeded end to end, reusing the existing tag and draft release (validating the tag/published-release checks): all 7 jobs succeeded — `Ensure tag, version and draft release` (~8s), `Verify source` (1m04s: version check, gofmt, tidy diff, build, vet, test, no race), `package-linux` (7m51s job; runner variance versus 4m06s on the first attempt), `package-macos` (4m05s), `package-windows` on Ubuntu with NSIS (5m32s), `publish` (13s), total wall time 8m49s. Release `v0.1.0-rc.4` is prerelease (not draft) targeting `main`/`b17abd2` with 22 assets: `SHA256SUMS` has 21 entries (excludes itself), all downloaded files pass `sha256sum -c`, all 5 `update-*.json` have version `0.1.0-rc.4` and archive/AppImage URLs matching existing asset sizes, Ed25519 `signature` verified with OpenSSL for all 7 archives/AppImages and `signature2` is present, and CI `install.sh` installed/uninstalled `paper 0.1.0-rc.4`; CI deb and rpm installed/uninstalled and printed `paper 0.1.0-rc.4` in Debian and Fedora containers. Windows setup exe and macOS DMG are present and checksum/signature-valid; real Windows/macOS installer and Updater runtime flows were not executed, and the repository remains private.

Stable release validation (2026-12-29, GitHub Actions [run 52548902968](https://github.com/gelinpolin/paper/actions/runs/52548902968), commit `1d6a3fe`, `v0.1.0`): `workflow_dispatch` with `version=v0.1.0`, `prerelease=false` succeeded all 7 jobs (~6m14s: meta 3s, prepare-release 9s, verify 1m20s, Linux 4m06s, macOS 1m49s, Windows 5m15s, publish 23s). Release `v0.1.0` published as a stable release (not draft, not prerelease) targeting `main`/`1d6a3fe` with 20 assets: 14 grouped package/update assets, 5 `update-*.json` manifests and `SHA256SUMS`; `install.sh`/`install.ps1` are absent. Downloaded all assets with `gh release download`: `SHA256SUMS` (19 entries) passed `sha256sum -c`; all 5 manifests have version `0.1.0` with archive/AppImage URLs matching existing asset sizes; Ed25519 `signature2` verified with OpenSSL over the MyGo file statement for all 7 archives/AppImages (legacy `signature` over raw digest also verified); Windows installers and macOS DMG present with matching sizes/signatures. Real Windows/macOS installer and Updater runtime flows remain unverified; the repository remains private.

Release asset layout validation (2026-12-29, commit `f0e1bf3`): `scripts/release-checksums.sh` maps local MyGo outputs to final grouped names (`paper-<version>-linux-{deb,rpm,appimage,tar}-...`, `paper-<version>-macos-universal.{dmg,tar.gz}`, `paper-<version>-windows-{installer,update}-...`, and grouped `.delta` names), skips `install.sh`/`install.ps1`/update manifests/build-only files, and handles prerelease `~` filenames; synthetic build-tree runs produced 11 grouped entries per isolated target and a full three-platform synthetic release (`15` package/delta files + 5 manifests) merged via `scripts/merge-release-checksums.sh` to 20 verified entries. `scripts/prepare-release-assets.py` (py_compile clean) was tested end-to-end against a mocked `gh` on a synthetic draft release: deleted `install.sh`/`install.ps1`, renamed all package/delta assets (e.g. `paper-0.1.0-rc.4-to-0.1.0-rc.5-linux-amd64.delta` → `paper-0.1.0-rc.5-linux-delta-amd64-from-0.1.0-rc.4.delta`), rewrote current-release URLs in three `update-*.json` (archive, `appImage`, `deltas`) while preserving all `signature`/`signature2` fields and the old-release `previous` URL, generated the manifest checksum fragment, was idempotent on rerun, and refused a non-draft release. Workflow YAML parsed and all 13 `run` blocks passed `bash -n`; scripts pass `sh -n`. `git diff --check` clean; `gofmt -l .` no output; `go mod tidy -diff` clean; `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...`/`go vet ./...` exit 0; full `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` all 18 packages ok (root 16.948s, export 6.404s, shell 5.840s, projection 1.081s). Validated on GitHub Actions (2026-12-29, [run 52531077398](https://github.com/gelinpolin/paper/actions/runs/52531077398), commit `f0e1bf3`, `v0.1.0-rc.5`): all 7 jobs succeeded (~6m08s: meta 4s, prepare-release 11s, verify 1m14s, Linux 4m34s, macOS 1m48s, Windows 4m29s, publish 26s); Release `v0.1.0-rc.5` published as prerelease/not draft with 20 assets — 14 grouped package/update assets (`paper-0.1.0-rc.5-linux-{deb,rpm,appimage,tar}-...`, `paper-0.1.0-rc.5-macos-universal.{dmg,tar.gz}`, `paper-0.1.0-rc.5-windows-{installer,update}-...`), 5 `update-*.json` manifests and `SHA256SUMS`, with no `install.sh`/`install.ps1`. Downloaded all assets with `gh release download`: `SHA256SUMS` (19 entries) passed `sha256sum -c`; all 5 manifests have version `0.1.0-rc.5`, archive/AppImage URLs matching existing asset sizes, and Ed25519 `signature2` verified with OpenSSL over the MyGo file statement for all 7 archives/AppImages (legacy `signature` over the raw digest also verified); Windows installers and macOS DMG are present and checksum/signature-valid. Published `v0.1.0-rc.3`/`v0.1.0-rc.4` intentionally remain on the old layout. Real Windows/macOS installer and Updater runtime flows remain unverified; the repository remains private.

Latest recorded run (2026-12-29, release workflow optimization; changes in working tree on top of `b7915d3`): `.github/workflows/release.yml` now follows `meta → prepare-release → (verify ∥ package-linux ∥ package-macos ∥ package-windows) → publish`, with `actions/checkout@v7`, `actions/setup-go@v7`, `actions/upload-artifact@v7`, `actions/download-artifact@v8`; `verify` checks out the release tag and runs gofmt, `go mod tidy -diff`, build, vet and `go test -count=1 ./...` (full `-race` remains in `ci.yml`'s PR/push UI job); `prepare-release` ensures the tag exists, checks `v${mygo.json.version} == tag`, creates/reuses a draft release, and refuses already-published releases; package jobs explicitly check out the tag and omit `-version`; Windows is built on Ubuntu with `nsis`; each package job writes a small checksum artifact via `scripts/release-checksums.sh`; `publish` merges/validates fragments against the release asset list with `scripts/merge-release-checksums.sh` and never re-downloads large assets. Local validation: `gofmt -l .` clean; `go mod tidy -diff` clean; `git diff --check` clean; `go build ./...`/`go vet ./...` exit 0; full `go test -count=1 ./...` all 18 packages ok (root 16.917s, export 5.486s, shell 5.374s, projection 0.866s); workflow YAML parses and every `run` block passes `bash -n`; checksum scripts pass `sh -n`, fragment generation on real local Linux build output, prerelease `~`→`.` normalization, duplicate `install.sh`/`install.ps1` dedupe, conflict/missing/extra failure tests, and a synthetic three-platform 21-file merge; required-asset/count checks pass against the actual `v0.1.0-rc.3` asset list; `go tool mygo build` without `-version` succeeded using `mygo.json` (`paper 0.1.0`, signed manifest `signature2=true`); Ubuntu 26.04 container with `nsis` v3.10-2 built both `windows/amd64` and `windows/arm64` installers, update archives/manifests and `install.ps1` with `MYGO_UPDATER_PRIVATE_KEY` (PE32 NSIS installers verified with `file`). NOT YET VERIFIED: the optimized workflow has not been run on GitHub Actions (changes are uncommitted/unpushed); real Windows/macOS installer and Updater runtime flows remain pending; `mygo.json.version` is now set to `0.1.0-rc.4` for the next prerelease tag `v0.1.0-rc.4` (the old published `v0.1.0-rc.3` is refused by the published-release guard and version check).

Prerelease workflow validation (2026-12-29, GitHub Actions [run 52491875464](https://github.com/gelinpolin/paper/actions/runs/52491875464), commit `418ecb3`): `workflow_dispatch` with `version=v0.1.0-rc.3`, `prerelease=true` completed all jobs successfully (`meta`, `verify`, `prepare-release`, `package-linux`, `package-macos`, `package-windows`, `publish`); GitHub Release `v0.1.0-rc.3` was published as a prerelease (not draft) targeting `418ecb3` with 22 assets: `install.sh`, `install.ps1`, two deb (`paper_0.1.0.rc.3_{amd64,arm64}.deb`; GitHub normalized `~` to `.`), two rpm (`paper-0.1.0.rc.3-1.{x86_64,aarch64}.rpm`), two AppImages, two Linux update tar.gz, `paper-0.1.0-rc.3.dmg`, `paper-0.1.0-rc.3-darwin-universal.tar.gz`, two Windows setup exe (`paper-setup-0.1.0-rc.3-{amd64,arm64}.exe`), two Windows update tar.gz, five `update-*.json` manifests and `SHA256SUMS`. Downloaded all assets with `gh release download`: `sha256sum -c SHA256SUMS` passed for all 21 listed files; all five manifests have version `0.1.0-rc.3`, `signature2`, and archive/AppImage URLs whose filenames exist with matching sizes; Ed25519 `signature` values verified with OpenSSL against `mygo.json` public key for all 7 archives/AppImages (darwin-universal, linux-amd64/arm64 archives + AppImages, windows-amd64/arm64 archives); `signature2` is present for all 7. Downloaded CI `install.sh` (loopback manifest with rewritten URLs) downloaded, verified and installed `paper 0.1.0-rc.3`, then uninstalled cleanly; downloaded CI deb and rpm installed/uninstalled and printed `paper 0.1.0-rc.3` in Debian trixie and Fedora containers. Windows installer and macOS DMG/archive/`install.ps1` are present and `sha256sum`-valid (DMG has UDIF `koly` trailer), but real Windows/macOS install and Updater runtime flows were not executed here; repository remains private, so anonymous GitHub update downloads were not verified.

Latest recorded run (2026-12-29, repo root on `main` at `858800d` plus uncommitted free-distribution/MyGo Updater changes): `gofmt -l .` no output; `go mod tidy -diff` clean (after `go mod tidy` added missing `go.sum` hashes for the pinned `tool` dependencies); `git diff --check` clean; `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...` and `go vet ./...` exit 0; full `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` all 18 packages ok (root 16.962s, export 5.739s, shell 5.501s, projection 0.958s); full `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` all 18 packages ok (root 27.389s, export 45.518s, shell 34.326s); focused `TestFileMenuCheckForUpdatesDispatch`, `TestCatalogCoverage` and `TestWorkbenchChinese` pass. Signed local packaging with `MYGO_UPDATER_PRIVATE_KEY` and `go tool mygo build -platform linux/amd64,linux/arm64 -version 0.1.0` succeeded (47.1s): `build/linux-amd64/paper --version` => `paper 0.1.0`; `update-linux-amd64.json`/`update-linux-arm64.json` include `signature2` and `appImage.signature2`; all build artifacts match the SHA-256 values in `build/SHA256SUMS`. Linux package acceptance: in a Debian trixie container `apt-get install ./paper_0.1.0_amd64.deb` then `apt-get remove paper` verified `/opt/paper/paper`, `/usr/bin/paper`, `/usr/share/applications/paper.desktop` (`MimeType=text/markdown`), 512px icon, `paper --version` and removal cleanup; in a Fedora container `dnf install ./paper-0.1.0-1.x86_64.rpm` then `dnf remove paper` verified the same (the host's existing unrelated Fedora `paper-2.1.1` package was not touched). `install.sh` in an isolated HOME: local archive install verified `~/.local/paper.app/paper`, `~/.local/bin/paper` symlink, desktop `Exec`/`Icon`, `--uninstall` cleanup and reinstall, with settings preserved; download mode (script copied away from the archive, loopback HTTP manifest/archive) verified Ed25519 verification, rejection of a tampered archive and a tampered manifest `signature`, and that existing 0.1.0 stayed installed. Linux updater acceptance used a temporary build-tagged hook (removed after testing; normal builds/tests unaffected) calling the same `mygo.Updater.Check`/`Install` API against a loopback feed with signed 0.2.0 artifacts: check returned `UPDATE=0.2.0` with notes, tampered archive failed with `not signed` and left the 0.1.0 binary hash/version unchanged, valid archive installed 0.2.0 and refreshed the desktop entry, a first start with `GDK_BACKEND=invalid` failed before a window and the next start restored 0.1.0 (hash match, `.mygo-previous` removed, log `version 0.2.0 did not start well after its update`), and uninstall cleaned the installation. AppImage self-update under isolated HOME (tracking the AppImageLauncher-integrated path) rejected a tampered 0.2.0 AppImage, then replaced the running 0.1.0 AppImage with the signed 0.2.0 file (matching SHA-256, `paper 0.2.0`) and kept `.previous`; a non-writable parent directory (package-manager-like layout) reported `Updater.Enabled() == false`. Windows amd64 cross-build in a Debian container with NSIS produced the unsigned `Paper.exe`, `paper-setup-0.1.0-amd64.exe`, `install.ps1` and `SHA256SUMS`; `install.sh` passes `sh -n` and includes the macOS functions. NOT VERIFIED in this environment: Windows installer install/shortcuts/uninstall on a real Windows host/runner, macOS DMG build and `install.sh` install/uninstall/reinstall (requires macOS), Windows/macOS Updater check/download/install/relaunch flows, actual GitHub Actions runs/`-upload`/GitHub Release publication, and the existing real-window manual UI matrix; the repository remains private and no commit/push/tag was performed.

Latest recorded run (2026-12-31, `a15ab5a` heading Backspace reviewer follow-up): reviewer Approve; fixed duplicate empty-heading markers and added container reveal/Backspace regressions + stale-doc wording. `gofmt -l .` no output; `go mod tidy -diff` clean; `git diff --check` clean; `go build ./...`/`go vet ./...` exit 0; full `go test -count=1 ./...` all 18 packages ok (root 16.770s, export 5.730s, shell 5.791s, projection 0.929s); race on `./internal/markdown ./internal/projection ./internal/shell` ok (1.824s / 6.902s / 37.133s). New/fixed tests: `TestEmptyHeadingMarkersAreUnique`, `TestEmptyHeadingRevealsAcrossContainers` (all three reveal modes, quote/list/ordered/task/footnote/indented/tab/closing-hash), `TestHeadingBackspaceContainerAndTabFlow` (byte-by-byte Backspace in quote/list/task/tab/closing-hash). Real-window IME/manual checks remain NOT YET MANUALLY RUN.

Latest recorded run (2026-12-30, heading Backspace source-edit correction on base `c789b6f` — one-Backspace prefix removal reverted per owner decision; markers reveal and Backspace deletes one source byte at a time): `gofmt -l .` no output; `go mod tidy -diff` clean; `git diff --check` clean; `go build ./...`/`go vet ./...` exit 0; full `go test -count=1 ./...` all 18 packages ok (root 17.009s, export 5.956s, shell 5.600s, projection 0.937s); race on `./internal/editing ./internal/markdown ./internal/projection ./internal/shell` ok (1.127s / 1.852s / 6.895s / 36.666s). Tests: `TestHeadingMarkersIncludeTabSeparator`, `TestEmptyHeadingRevealsOnItsLine` (three modes), `TestTabHeadingRevealsOnItsLine`, `TestHeadingBackspaceDeletesSourceMarkersOneByOne` (levels 1/2/3/6, source bytes removed one by one), `TestBackspaceAtHeadingContentStartDeletesOneCharacter` (undo/redo/caret), `TestHeadingBackspacePreservesCRLFLineEndings` (`Document.Bytes()` CRLF). Real-window IME/manual checks remain NOT YET MANUALLY RUN.

Latest recorded run (2026-12-30, repo root on `main` at base `c3bc423` plus uncommitted MyGo v1.0.0-beta.16 → v1.0.0-beta.19 upgrade): `gofmt -l .` no output; `go mod tidy -diff` clean; `go build ./...`/`go vet ./...` exit 0; full `go test -count=1 ./...` all 18 packages ok (root 16.707s, export 5.643s, shell 5.538s, projection 0.862s); full `go test -race -count=1 ./...` all 18 packages ok (root 27.172s, export 43.762s, shell 33.604s). Upgrade changes: `go.mod`/`go.sum` MyGo beta.19 (+ transitive `klauspost/compress` v1.20.5); `internal/shell/settings.go` stacks `ui.Field` labels above controls in the Settings dialog (beta.19 dialogs fit narrow windows; side label column clipped the `+` step buttons at 500×450 zoom 2; ADR 0048 amendment); `internal/export/pdf_extensions_test.go` compares footnote keys through `markdown.NormalizeLabel` and `internal/markdown/extensions_test.go` adds `TestFootnoteUnicodeCaseFoldAliases` for beta.19's Unicode case-folded reference labels. Real-window stacked Settings layout checks remain NOT YET MANUALLY RUN.

Latest recorded run (2026-12-26, repo root on `main` at `d8bc5ce` plus uncommitted memory-optimization and open-source/packaging changes): `gofmt -l .` no output; `go mod tidy -diff` clean; `git diff --check` clean; `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...` and `go vet ./...` exit 0; full `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` all 18 packages ok (root 17.444s, export 7.040s, shell 6.595s, projection 1.504s); full `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` all 18 packages ok (root 29.033s, export 53.394s, shell 43.466s). README screenshots generated headless via `PAPER_SCREENSHOT=1 ... TestReadmeScreenshots` (docs/images/readme-editor.png, readme-workspace.png, readme-settings.png, readme-dark.png) and feature screenshots refreshed via the internal/shell screenshot tests; visually checked. Native packaging verified locally with MyGo CLI v1.0.0-beta.16: `MYGO_LDFLAGS='-X main.version=0.1.0' ... build -platform linux/amd64,linux/arm64 -version 0.1.0` succeeded (55.1s, including aarch64 AppImage runtime download); `build/linux-amd64/paper --version` => `paper 0.1.0`; `file` confirms x86-64 and ARM aarch64 ELF; a local simulation of the workflow's Linux asset collection produced the 11 Linux assets plus `SHA256SUMS`, `sha256sum -c SHA256SUMS` passed for every file, the Arch source bundle contains `PKGBUILD`/archive/icons, and the Linux tar.gz contains `paper`, `paper.desktop`, `paper.png`, `.mygo-files`; after adding `linux.command: "paper"`, the amd64 build/`install.sh`/`PKGBUILD` again verified the command link. macOS universal cross-build on Linux succeeded: `Paper.app` is a Mach-O universal binary (arm64 + x86_64) with `text/markdown` in `CFBundleDocumentTypes`; DMG skipped as expected (needs macOS). Windows amd64 cross-build produced PE32+ GUI `Paper.exe`; NSIS installer skipped as expected (needs NSIS/makensis). `.github/workflows/release.yml` parsed with PyYAML (actionlint/shellcheck not installed). Final sensitive-path scan found no local home-directory paths or usernames. NOT VERIFIED in this environment: actual GitHub Actions run, macOS/Windows packaging jobs, real macOS Developer ID signing/notarization or Windows Authenticode signing (no certificates/Secrets), GitHub Release creation, and the existing real-window manual matrix; no commit/push was performed.

Latest recorded run (2026-12-26, repo root on `main` — memory optimization: Mermaid/math engine idle unload + Pele program release; independent verifier result in `docs/HANDOFF.md`): `gofmt -l .` no output; `go mod tidy -diff` clean; `git diff --check` clean; `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...` and `go vet ./...` exit 0; full `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` all 18 packages ok (root 16.691s, export 5.463s, shell 5.075s, projection 0.865s); full `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` all 18 packages ok (root 26.456s, export 43.158s, shell 35.417s); focused `TestPeleProgramReleasedWithLastEngine`, `TestPeleProgramCacheDropsProgramAtZeroRefs`, `TestDiagramLoaderUnloadsIdleEngineAndReloads`, `TestMathLoaderUnloadsIdleEngineAndReloads` pass. Real Wayland launch with `all-features.md`: VmRSS 213.7 MB at 3 s → 157.4 MB at 6 s (5 s idle unload; baseline empty document ~150 MB). Headless real-like probe RSS 158 MB → 118 MB after idle unload. Scroll CPU profile at 1.5 scale: first pass ~1.7 ms/frame CPU vs ~0.32 ms/frame cached second pass; hotspot is MyGo/Pango glyph rasterization, not Paper callbacks. Real-window mouse-drag CPU after this change remains NOT MANUALLY RE-MEASURED.

Previous recorded run (2026-12-26, repo root on `main` — MyGo v1.0.0-beta.16 follow-up small changes; independent verifier APPROVE, report in `docs/HANDOFF.md`): `gofmt -l .` no output; `go mod tidy -diff` clean; `git diff --check` clean; `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...` and `env -u DISPLAY -u WAYLAND_DISPLAY go vet ./...` exit 0; full `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` all 18 packages ok (root 16.886s, export 6.048s, shell 5.982s, projection 1.020s); full `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` all 18 packages ok (root 25.413s, export 48.222s, shell 35.298s); focused `TestEditorStatesKeepInvisibleCharacterDisplayAndSmoothCaret`, `TestEmojiShortcodeTypingAndUndo`, `TestEmojiShortcodePerCharacterTyping`, `TestInsertEmojiBeforeTypedColon` and `TestWorkbenchOpenFilesBatch` pass. Changes: all three editor states set `NoInvisibleCharacters: true` and `SmoothCaret: true` (main, active table cell, full-screen Mermaid source); system opens use `OnOpenFiles` + `workbench.openFiles` in one window update; emoji completion uses `Buffer.Transact` for single-step undo; `DynamicOnFunc`/`TooltipAtPointer` evaluated and not adopted. Real-window Linux text metrics/IME/invisible-char/smooth-caret/inline accessibility checks remain NOT YET MANUALLY RUN.

Previous recorded run (2026-12-26, repo root on `main` — MyGo v1.0.0-beta.14 → v1.0.0-beta.16 upgrade + `AccessText` migration; independent verifier APPROVE, report in `docs/HANDOFF.md`): `gofmt -l .` no output; `go mod tidy -diff` clean; `git diff --check` clean; `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...` and `env -u DISPLAY -u WAYLAND_DISPLAY go vet ./...` exit 0; full `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` all 18 packages ok (root 16.318s, export 5.459s, shell 5.179s, projection 0.866s); full `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` all 18 packages ok (root 24.554s, export 43.252s, shell 31.054s); focused `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./internal/shell -run 'TestMermaidFullScreenAccessibleValueExcludesHiddenText|TestTableClickKeepsGridAndEditsOneCell|TestTableTabMovesCellsAndAppendsRow' -v` passes (0.119s). Upgrade changes: `go.mod`/`go.sum` beta.16 (`golang.org/x/net` indirect removed); `internal/shell/mermaid.go` `setDiagramFullSourceAccess` migrated from removed reflected `Element.Access` to public `ui.AccessText` (visible-window Value/rune selection, clears Runs/Lines); test helpers migrated to `Tester.AccessAll`/`AccessByRole`. Real-window Linux text metrics/IME/invisible-char/inline accessibility checks remain NOT YET MANUALLY RUN.

Previous recorded run (2026-12-26, repo root on `main` at `85179b1` — user-reported table grid insert + undo viewport jump fix): `gofmt -l .` no output; `git diff --check` clean; `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...` and `env -u DISPLAY -u WAYLAND_DISPLAY go vet ./...` exit 0; full `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` all 18 packages ok (root 16.712s, export 5.584s, shell 5.216s, i18n 0.090s); full `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` all 18 packages ok (root 24.979s, export 44.666s, shell 31.313s, i18n 1.460s); focused table run `go test -count=1 ./internal/shell -run 'TestTableInsertFromGridUndoKeepsViewportAtTable|TestTableToolbarButtons|TestTableContextMenuInsertsAndAligns|TestTableMoveCommandsAndUndo' -v` passes. Root cause: inactive-grid `tableOp` edits the source through `a.doc.Buffer().Transact` while the main editor selection stays stale (often offset 0), so MyGo's main-editor undo reveals it and scrolls to the top. Fix: `focusAfterTableOp` parks the main caret on the edited table's start boundary (`Start-1` when nonzero, clamped; deleted table uses old start), skips no-op selection writes, and `tableOp` restores the recorded `ScrollY` after `Apply` when focus changed. Regression test `TestTableInsertFromGridUndoKeepsViewportAtTable` covers column-left/row-above/row-below inserts and Cmd/Ctrl+Z on a scrolled long document (scroll retained, grid interactive, source restored). Real-window context-menu/toolbar undo scroll/caret checks remain NOT YET MANUALLY RUN in the matrix.

Latest recorded run (2026-12-26, repo root on `main` at `de9e300` — user-reported sidebar mouse resize fix; ADR 0042 2026-12-26 amendment; verifier APPROVE after Request-changes fixes): `gofmt -l .` no output; `git diff --check` clean; `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...` and `env -u DISPLAY -u WAYLAND_DISPLAY go vet ./...` exit 0; full `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` all 18 packages ok (root 16.759s, export 5.840s, shell 5.343s, i18n 0.092s, settings 0.023s); full `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` all 18 packages ok (root 25.458s, export 45.323s, shell 31.935s, i18n 1.458s); targeted `TestSidebarResizeHandleDragsClampsResetsAndRemembersWidth`, `TestSidebarWidthNormalizationMatchesSettings`, `TestSidebarWidthNormalizeAndLegacyDefault`, `TestWorkbenchSidebarWidthPersistsSurvivesSettingsAndBroadcasts`, `TestPreferencesStoreSidebarWidthDefaultsClampsAndPreservesPartial` pass. Verifier review rounds: first Request changes found drag x<=0 resetting to 220 and narrow-window collapse/offscreen handle; fixed and re-verified APPROVE, then reactive `ui.Watch` (no Effect-owned write), tiny-room minimum and OwnedWrites/NaN/Inf tests added. Resizable sidebar: 6 DIP absolute `RoleSplitter` handle on right edge (localized, Range 140..480, Step 10, hover accent; drag live with one preference report on release, cancel restores, double-click resets 220, Left/Right/Home/End), stored `sidebarWidth` in settings (default 220, clamps 140..480, legacy/partial preservation), narrow-window effective clamp keeps 160 DIP editor and handle reachable without rewriting stored width, sibling/new/restarted tabs share width. Real-window pointer capture/hover/cursor/resize-manager manual checks remain NOT YET MANUALLY RUN.\n\nPrevious recorded run (2026-12-25, repo root on `main` at `3036150` — i18n review fixes for issues #24/#25; independent verifier APPROVE): `gofmt -l .` no output; `git diff --check` clean; `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...` and `env -u DISPLAY -u WAYLAND_DISPLAY go vet ./...` exit 0; full `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` all 18 packages ok (root 17.243s, export 6.848s, shell 6.204s, i18n 0.134s); full `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` all 18 packages ok (root 27.360s, export 53.421s, shell 36.482s, i18n 1.630s); targeted `go test -count=1 ./internal/i18n ./internal/shell .` ok; new regressions `TestLiveLanguageSwitch*`, `TestStatusBarLocalizesOnlyPathlessUntitledNames`, `TestChineseAlertsTitlesAndAccessibleLabels`, `TestChineseAlertAndQuickOpenCopy` pass. Verifier independently probed both language directions, all prompt modes, workspace error details, image-viewer default/raw alt, in-flight reusable loader decode across remount, tab switching/Quick Open with an active cell, and source/selection/version/undo invariants. Review fixes: same-App remount on language change flushes pending active table-cell text and clears view state/loaders-safe (`clearView`) before rebuilding labels/blocks; stale status/table hints/prompt errors clear, prompt labels derive from mode, workspace errors re-localize, image-viewer default alt localizes at render; status bar localizes Untitled names only for pathless tabs; Chinese alert labels use `%s（提醒）`, Caution=`小心`, Quick Open wording unified, `Alert` key pinned. Real-window language/manual checks remain NOT YET MANUALLY RUN below.

Latest recorded run (2026-12-25, repo root on `main` at `60ee624` plus the interface language i18n change, ADR 0052): `gofmt -l .` no output; `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...`, `env -u DISPLAY -u WAYLAND_DISPLAY go vet ./...` and `git diff --check` exit 0; full `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` all 18 packages ok (root 16.500s, export 5.458s, i18n 0.093s, settings 0.008s, shell 4.848s); full `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` all 18 packages ok (root 25.089s, export 43.549s, i18n 1.454s, settings 1.020s, shell 30.344s); targeted `go test -count=1 ./internal/i18n -v` passed (catalog coverage incl. menu local `t(...)`, dynamic keys, normalization/preferred matching, format-verb parity); targeted Chinese shell/root tests passed (window/shell/Settings/Quick Open labels, live switching preserving source/version/selection/undo, Settings Language selector persistence/relabel/focus, Quick Open relabel/focus, workbench Chinese persistence/menu/Quick Open/untitled title/restart). Real-window Chinese/English checks remain NOT YET MANUALLY RUN in the matrix below.

Latest recorded run (2026-12-25, repo root on `main` at `a554d78` with the P0-3/P1 batch integrated and root state docs updated): `gofmt -l .` no output; `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...`, `env -u DISPLAY -u WAYLAND_DISPLAY go vet ./...`, `go mod tidy -diff` (no diff), `git diff --check` and conflict-marker scan (`^(<<<<<<< |>>>>>>> |=======$)`) clean; full `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` all 17 packages ok (root 17.116s, export 7.192s, markdown 0.340s, projection 1.500s, shell 6.558s); full `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` all 17 packages ok (root 28.332s, export 57.553s, markdown 2.620s, projection 10.097s, shell 38.704s); `env -u DISPLAY -u WAYLAND_DISPLAY go test -run '^$' -bench . -benchtime=1x -benchmem ./...` passed; 10 s fuzz smokes `FuzzParse` (614562 execs) and `FuzzProjection` (281780 execs) passed; `.github/workflows/ci.yml`, `.github/workflows/release.yml` and `.github/ISSUE_TEMPLATE/config.yml` parsed with PyYAML. This root run verifies the merged state of all workstreams (ADR 0042 amendment, 0044–0051); real-window manual rows below remain NOT YET MANUALLY RUN.

Latest recorded run (2026-12-25, worktree `p1-editor-modes` branch `feat/editor-modes`, verifier-fix pass on merge `da2fb3a`—main `b01486f` ADR 0050 plus editor modes/print preview ADR 0051): `gofmt -l .` no output; `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...`, `env -u DISPLAY -u WAYLAND_DISPLAY go vet ./...`, `go mod tidy -diff` (no diff), `git diff --check`/`git diff --cached --check` and conflict-marker scan (`^(<<<<<<< |>>>>>>> |=======$)`) exit 0/clean; focused stability reruns 3×: `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=3 ./internal/shell -run 'TestFocus|TestPrintPreviewSnapshotFlushesActiveCell'` ok (0.332s) and `... . -run 'TestPrintPreviewActiveCellFlushesPendingText|TestPrintPreviewSourceInvariants'` ok (0.096s); full `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` all 17 packages ok (root 17.156s, export 7.098s, markdown 0.400s, projection 1.476s, shell 6.413s); `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` all 17 packages ok (root 28.172s, export 57.142s, markdown 2.498s, projection 9.968s, shell 38.456s). Fixes: Focus candidates now include alert marker lines (`Quote.Alert` `AlertStart..AlertEnd`) and footnote-definition marker lines (`MarkerStart..MarkerEnd`, marker-only and same-line) and are sorted by source line before nearest-candidate selection so blank-line ties prefer the earlier source candidate (regressions `TestFocusExtensionMarkerLinesStayActive`, `TestFocusBlankLineTieUsesSourceOrder`); the action-level `TestPrintPreviewActiveCellFlushesPendingText` now holds genuine pending active-cell text in `App.ActiveCellState()` without a sync frame and asserts pre-action document omission, snapshot inclusion, version increase, `CanUndo`, unchanged main selection, read-only follow-up snapshot and undo restoration; docs synchronized for Focus marker candidates, PDF footnote-definition bookmark exclusions (`TESTING.md` nav tests/manual matrix/known limits and ADR 0039/0040), active-cell flush semantics on HTML/PDF export (`USER_MANUAL.md`, README, `all-features.md`, ADR 0039 amendment), and continuous ADR numbering `0001–0051` (USER_MANUAL §19.4). Real-window native menu check marks, OS PDF viewer opening/printing, physical IME candidate placement, resize/pointer scrolling and screen-reader checks remain pending in the manual matrix.

Latest recorded run (2026-12-25, `feat/settings-theme-ui` merged `refs/heads/main` (`989c045`, file-tree watcher/context menus/guarded moves/trash + diagnostics/export/session/untitled), Settings UI/theme/font + ADR 0048): `gofmt -l .` no output; `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...`, `go vet ./...`, `go mod tidy -diff` (no diff) and `git diff --check` exit 0; targeted `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./internal/settings ./internal/shell . -run 'Settings|Font|Theme|Menu|FileTree|Workspace|Move|Watch|Diag|Workbench'` ok (settings 0.004s, shell 0.546s, root 15.698s); full `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` all 17 packages ok (root 16.475s, export 2.862s, mermaid 0.517s, settings 0.011s, shell 4.850s, workspace 0.009s); full `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` all 17 packages ok (root 27.201s, export 28.814s, mermaid 5.947s, projection 8.682s, settings 1.026s, shell 34.275s, workspace 1.025s). Conflict resolution was documentation-only (README.md, all-features.md, docs/USER_MANUAL.md, docs/TESTING.md; menu.go/shell.go/workbench.go auto-merged) and kept main's file-tree watcher/context-menu/guarded-move/Trash/ADR 0049 docs, diagnostics (ADR 0045), HTML export parity (ADR 0047), session/untitled/Quick Open features alongside Settings/theme/font UI, ADR 0048, scrollable Settings dialog, active-cell safety, and geometry scaling docs/tests. No conflict markers remain; real-window dialog/accelerator/theme and filetree/watcher manual checks remain pending in the matrix.
Latest recorded run (2026-12-25, worktree `feat/filetree-upgrades` on merged main `be3e74f` (merge commit `6abc289`; verifier fixes commit `68cd025`), file-tree watcher + context menus + guarded moves + native-trash delete + conflict/deleted/retarget/watcher fixes, ADR 0049): `gofmt -l .` no output; `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...` and `env -u DISPLAY -u WAYLAND_DISPLAY go vet ./...` exit 0; `go mod tidy -diff` no diff; `git diff --check` clean; conflict-marker scan (`^(<<<<<<< |>>>>>>> |=======$)`) clean; `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` all 17 packages ok (root 16.908s, export 3.459s, shell 5.510s, workspace 0.016s); `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` all 17 packages ok (root 27.241s, export 27.158s, shell 32.579s, workspace 1.027s). Targeted runs: workspace `TestMoveInto` ok (0.004s), shell `TestFileTree|TestRefreshWorkspaceTree|TestDeleteEntryRefuses` ok (0.208s), root `TestRetarget` ok (0.009s), root `TestWorkspaceWatch|TestWorkspaceWatcher|TestWorkbenchMoveRetargets|TestWorkbenchFolderRename` ok (7.712s). New/updated tests: `internal/workspace` MoveInto moves/collisions/traversal/symlink/read-only guards; `internal/shell` context menus/disabled states/keyboard Move to Folder/drag-drop moves/trash delete/restore/RefreshWorkspaceTree plus `filetree_internal_test.go` symlink delete refusal and failed-trash preservation; root `filetree_retarget_test.go` `TestRetargetPreservesConflictAndPromptsOverwrite` (pre-move Conflict flag and stamp baseline kept; Save Cancel leaves external disk content, Overwrite writes draft after confirmation), `TestRetargetPreservesDeletedStateAndPromptsSave` (Deleted flag and existence baseline kept; Cancel leaves new path absent, Overwrite recreates and clears), `TestRetargetRecoverySaveFailureKeepsOldSidecar` (blocked new sidecar path keeps old draft sidecar and restarts keeper); root `workspace_watch_test.go` `TestWorkspaceWatchIgnoreNodeModulesEntryAndCase`, node_modules directory-row create/remove refresh (lower- and mixed-case, no tree descent, child changes ignored) in `TestWorkspaceWatcherFiltersAndSymlinkContainment`, `TestWorkspaceWatcherRootDeleteLogsAndResyncsAfterRefresh` (runtime Next error logged, stopped watcher replaced on same-root manual Refresh), debounced create/rename/modify/delete, state preservation, ignored hidden/.git/non-Markdown/symlink changes, workspace switch/clear stop checks, watch-failure manual Refresh fallback, UI move retargeting tabs/recovery/keepers/session/reopen; `menu_test.go` Move to…; header menu Delete danger marker. Real-window native context menus/tooltips, OS Trash/Recycle Bin restore, file-manager reveal, clipboard Copy Path, pointer drag/drop and external OS drop coexistence remain pending per platform.

Latest recorded run (2026-12-25, repo root, session/tab restore + Quick Open + tab overflow/drag/reopen, ADR 0044): `gofmt -l .` no output; `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...` and `go vet ./...` exit 0; `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` all 16 packages ok (root 0.883s, export 1.842s, shell 3.823s); `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` all 16 packages ok (root 7.593s, export 14.822s, shell 25.529s); `go mod tidy -diff` no diff; `git diff --check` clean. New/updated tests: `internal/settings` session round-trip/normalization/legacy/corrupt defaults, `internal/workspace` `MarkdownFiles` sorting/filtering/200-file cap/symlink skip, root `session_workbench_test.go` (restore order/active/missing-invalid skip/status, all-unavailable clearing, CLI precedence, recovery merge, open/activate/reorder/close/Save As/rename session updates, Save As non-Markdown rejection and extensionless `.md` append, duplicate-open-path collision status/rejection, folder rename remap of tabs/session/recovery sidecars/reopen stack, window-close preservation vs explicit-last-close clearing/cancel reset and closeTab hook wiring, reopen LIFO/dedupe, untitled limit/missing path/20-entry bound), root `document_tabs_ui_test.go` (Quick Open filters open tabs and workspace files, dirty ` •` marker, untitled-only/no-workspace palette, CJK query, Up/Down/Enter/Escape, focus restoration/editor typing after Escape or choose, accessibility/no source-selection-undo-dirty mutation, outside-editor shortcut, bounded candidates + disabled notice, Ctrl+Tab/Ctrl+Shift+Tab wrapping, drag reorder of inactive and active tabs + MoveActiveTab, 25-tab overflow All Tabs menu + active visibility, reopen shortcut), root `preferences_test.go` `ApplySession` preservation and `menu_test.go` new items/accelerators/dispatch, shell `document_commands_test.go` shortcut callbacks/no mutation and filetree rename callback/extension enforcement. Real-window checks remain pending.
Latest recorded run (2026-12-25, repo root, P1 Markdown extensions — footnotes, GitHub alerts, front matter, TOC; ADR 0050; merged main `71c2dec` and verifier fixes): `gofmt -l .` no output; `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...` and `go vet ./...` exit 0; `go mod tidy -diff` no diff; `git diff --check` exit 0; targeted `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./internal/markdown ./internal/projection ./internal/editing ./internal/export ./internal/shell -run 'Extension|Footnote|Alert|FrontMatter|TOC|RenderedCopy|TestShellExtensions|TestHTMLExtensions|TestPDFExtensions'` all ok (markdown 0.009s, projection 0.014s, editing 0.007s, export 2.468s, shell 0.232s); full `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` all 17 packages ok (root 16.639s, export 5.848s, shell 5.257s); `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` all 17 packages ok (root 24.331s, export 45.168s, shell 30.057s). New tests: `internal/markdown/extensions_test.go` + `testdata/extensions.md` (parser nodes/ranges, CJK/CRLF/EOF, duplicates, missing definitions, malformed front matter, alerts, TOC boundaries), `internal/projection/extensions_test.go` (descriptors/reveal/source safety, 400-footnote bounded-time case), `internal/editing/extensions_test.go` (rendered copy), `internal/shell/extensions_test.go` (replacements/blocks/accessibility/jump/click-scroll/CRLF byte fidelity), `internal/export/extensions_test.go` (HTML footnotes/alerts/front matter/TOC anchors/escaping/containers), `internal/export/pdf_extensions_test.go` (PDF validity/title/TOC links/footnote order/pagination); `all-features.md` gained real front matter at byte 0 and section 18 (footer moved after section 18 with a blank line before its rule so it is not a setext heading); corpus/fuzz invariants updated. Verifier-fix regressions cover tab and spaces+tab footnote continuations, empty definitions in containers, lone/indented-code alert markers, nested/cyclic footnotes, heading footnote references and footnote-definition duplicate slugs, front-matter title comments/triple quotes, and unified export-order footnote numbering (definitions before body, nested/duplicate/unreferenced definitions, heading/TOC/title/slug consistency in markdown/projection/HTML/PDF), plus third-round regressions for nested child-fragment numbering propagation (quote/list/footnote-content headings, `FootnoteNumber`/`Index` agreement), PDF bookmark exclusion for footnote-definition headings, and unnumbered rendered-copy `*` consistency. Real-window visual/IME/screen-reader checks for the new blocks remain pending.
Latest recorded run (2026-12-21, repo root, after the typography and table expand-option follow-ups):
`gofmt -l .` no output; `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...`, `go vet ./...`,
`go mod tidy -diff` (no diff) and `git diff --check` exit 0; `env -u DISPLAY -u
WAYLAND_DISPLAY go test -count=1 ./...` all 11 packages ok (editing 0.030s, shell 2.163s);
`env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./internal/editing ./internal/shell`
editing 1.116s, shell 12.158s, exit 0. No test failure occurred in that run.

Latest recorded run (2026-12-22, `feat/docs-project` worktree on base `c182105`; docs verification run for the production-readiness batch): `gofmt -l .` no output; `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...`, `go vet ./...` and `go mod tidy -diff` (no diff) exit 0; `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` all 16 packages ok (root 0.090s, assets 0.010s, boundary 0.022s, document 0.009s, editing 0.062s, export 0.009s, htmlcss 0.009s, markdown 0.107s, markdowntest 0.014s, math 0.332s, mermaid 0.600s, projection 0.861s, recovery 0.586s, settings 0.009s, shell 3.358s, workspace 0.003s); `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` all 16 packages ok (shell 20.371s), exit 0. These runs cover the new production-batch packages and headless paths; they do not replace the real-window manual matrix.

Latest recorded run (2026-12-23, repo root on `main`, PDF export + limit-removal follow-up / ADR 0039): `gofmt -l .` no output; `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...` and `go vet ./...` exit 0; `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` all 16 packages ok (root 0.598s, assets 0.006s, boundary 0.015s, document 0.007s, editing 0.036s, export 0.600s, htmlcss 0.005s, markdown 0.079s, markdowntest 0.014s, math 0.196s, mermaid 0.437s, projection 0.654s, recovery 0.589s, settings 0.005s, shell 2.585s, workspace 0.006s); `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` all 16 packages ok (root 6.618s, export 4.518s, shell 15.757s); `go mod tidy -diff` no diff; `git diff --check` clean. Real Pele/MyGo Mermaid export sample produced `/tmp/main_sample2.pdf` (4 A4 pages, 181902 bytes, 2048×2360 embedded PNG at 307 DPI) and was inspected with `pdfinfo`, `pdfimages -list`, `pdftotext -layout` (45 table rows, 45 `<br>` second lines, 4 repeated headers, no leaked Mermaid source) and `pdftoppm` page rendering (whole diagram centered, uncropped, CJK/Latin crisp). A comprehensive feature probe (192096 bytes) visually confirmed real bold/italic, Liberation Mono highlighted code, vector inline/display math, and `data:` PNG embedding (120×60 at 96 DPI); an independent 3-goroutine concurrent export passed under `-race`. The `<u>/<ins>` Underline stack-overflow regression is covered by `TestPDFUnderlineDoesNotRecurse` and the real `all-features.md` corpus test `TestPDFAllFeaturesCorpus` (0.10s); a full `writePDFForDocument` export of `all-features.md` produced 30 A4 pages (2281349 bytes, 13 Mermaid images) in 1.82s. These are headless/CLI checks; real-window menu/dialog verification is still pending.

Latest recorded run (2026-12-23, repo root on `main`, HTML/CSS layout + emoji/rare-glyph PDF follow-up): `gofmt -l .` no output; `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...`, `go vet ./...`, `go mod tidy -diff` (no diff) and `git diff --check` exit 0; `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` all 16 packages ok (root 0.741s, export 1.785s, shell 3.128s); `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` all 16 packages ok (root 7.538s, export 14.378s, shell 17.511s). New/extended tests: `TestPDFHTMLBlockLayout`, `TestPDFHTMLInlineCSSAndNestedMarkdown`, `TestPDFHTMLImagesAndPlaceholders`, `TestPDFHTMLBoundsPaginationAndFallbacks`, `TestPDFTableAtomRowHeight`, `TestPDFEmojiAndRareGlyphCoverage` in `internal/export/pdf_html_test.go`, plus `TestParseFragmentPreLeadingNewline` in `internal/htmlcss/html_pre_test.go`. Headless visual/metadata checks: HTML/CSS probe PDF rendered via `pdftoppm` (class background/border/radius, inline style inheritance, flex row space-between, dashed rounded box, `<pre>` spaces without leading blank line, `<hr>`, auto-margin 50% centre box, flex column boxes, link/mark/kbd); emoji/rare probe visually showed all sample emoji and scripts with 0 missing glyphs from a 1361-codepoint NotoColorEmoji cmap scan and no `?`; full `all-features.md` export (now including the section 12 emoji/rare fixture) produced 23 A4 pages, 500242 bytes; `pdftotext -layout` confirmed the new section and `pdftoppm` page 16 showed monochrome emoji, rare Latin/symbols and scripts (unshaped/unreordered RTL is documented). Real-window menu/dialog verification remains pending.

Latest recorded run (2026-12-23, repo root on `main`, PDF outline/internal navigation + editor raw HTML anchor links, ADR 0040): `gofmt -l .` no output; `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...` and `go vet ./...` exit 0; `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` all 16 packages ok (root 0.727s, export 1.851s, shell 3.038s); `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` all 16 packages ok (root 7.405s, export 15.401s, shell 17.641s); `go mod tidy -diff` no diff; `git diff --check` clean. New tests: `TestPDFBookmarksOutlineAndInternalLinks`, `TestPDFNavigationWithoutHeadingsOrAnchor` (`internal/export/pdf_nav_test.go`), `TestAnchorIndexSharedRules`, `TestRawHTMLAnchorLinkRangeAt`, `TestRawHTMLAnchorLinkAttributesAndEdges` (`internal/markdown/html_anchor_test.go`), `TestRawHTMLAnchorLinkJumpsToHeading`, `TestRawHTMLAnchorLinkOpensExternalURL` (`internal/shell/html_anchor_test.go`). Final `all-features.md` export produced 23 A4 pages / 509841 bytes with 34 Markdown heading bookmarks (`/Outlines`, `/PageMode /UseOutlines`) and 23 link annotations; `pdftotext -layout` confirmed the raw HTML anchor fixture and PDF navigation description. Real desktop PDF viewer outline inspection remains a manual matrix item.

Latest recorded run (2026-12-23, repo root on `main`, status bar Outline/filename swap + clickable button chips): `gofmt -l .` no output; `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...`, `go vet ./...`, `go mod tidy -diff` (no diff) and `git diff --check` exit 0; `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` all 16 packages ok (root 0.621s, export 1.717s, shell 2.981s); `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` all 16 packages ok (root 7.050s, export 14.756s, shell 16.744s). New test `TestStatusBarOutlineFirstFilenameLastAndButtonStyled` verifies the Outline switch at the far left, filename at the far right (after Files), that the Outline/Files chips paint a background distinct from the status row, and that the checked Outline state changes colour. Headless 900×700 renders inspected both with the outline hidden (surface/border chip at lower left) and shown (accent checked chip at lower left, Files chip before filename at right). Real-window pointer/hover checks remain manual.

Latest recorded run (2026-12-23, repo root on `main`, tabbed sidebar + single Sidebar switch + Workspace menu, ADR 0041): `gofmt -l .` no output; `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...`, `go vet ./...`, `go mod tidy -diff` (no diff) and `git diff --check` exit 0; `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` all 16 packages ok (root 0.621s, export 1.705s, shell 3.085s); `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` all 16 packages ok (root 7.190s, export 14.686s, shell 16.820s). New/updated tests: `TestFileTreeShowsWorkspaceFiltersAndTabsWithoutButtons`, `TestSidebarTabsSwitchAndStatusToggle`, `TestSidebarTabClickReportsPreferencesAndClearsOutlineChoice`, `TestSidebarHiddenRemembersTabAndPreferences`, `TestWorkspaceActionsWithoutWorkspaceReportStatus`, `TestStatusBarSidebarFirstFilenameLastAndButtonStyled`, updated filetree/filetree-internal/outline/accessibility/motion tests, `TestAppMenuWorkspaceAndSidebarDispatch` and root menu/settings/preferences tests. Headless 900×700 renders inspected for the Files and Outline tabs: MyGo tab strip (accent underline) inside the 220 DIP pane with continuous right border, CJK workspace/title/tree, Outline heading indentation, single accented Sidebar chip at the lower left and document path at the far right; no sidebar action buttons remain. Real-window menu/tab/pointer checks remain manual.

Latest recorded run (2026-12-24, repo root on `main` at `46589c6`, UX polish batch ADR 0043): `gofmt -l .` no output; `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...`, `env -u DISPLAY -u WAYLAND_DISPLAY go vet ./...`, `go mod tidy -diff` (no diff) and `git diff --check` clean; `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` all 16 packages ok (root 0.757s, export 1.769s, shell 3.497s); `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` all 16 packages ok (root 7.091s, export 14.558s, shell 23.771s). New/updated tests: `TestLocalLinkTarget`, `TestCtrlClickLocalFileLinkUsesHost`, `TestLocalFileLinkFailuresReportStatus`, `TestWorkbenchLocalMarkdownLinkOpensTabAndAnchor`, `TestWorkbenchLocalNonMarkdownAndMissingLinks`, `TestLinkLabelRuns`, `TestLinkLabelStaysColouredWhenRevealed`, `TestLinkSemanticTokensAndThemeColor`, `TestLinkLabelsRenderBlue`, `TestFloatRightImageWrapsFollowingParagraph`, `TestFloatRightImageNeedsImmediateParagraph`, `TestFloatRightImageMultiLineParagraphTextRange`, `TestHTMLImageFloatRightTextLeft`, `TestHTMLImageFloatRightMissingPlaceholderAndReveal`, `TestDocumentTabButtonsCenterIcons`, and default-expanded table updates (`TestTableExpandCollapseOption`, `TestTallTableScrollsInsideBlock`, `TestTableExpandKeepsHorizontalScroll`, `TestTableTallMultiLineRowsScroll`, `TestTableKeyboardScrollsFocusIntoView`, `TestTableImageTallTableScrollsAndKeepsSource`, `TestTableImageExpandedTableLayout`). Headless README probe confirmed the 128×128 right-floated icon beside its paragraph, blue link labels, rendered screenshot-table images and default-expanded table toolbar (`Collapse table`). Real-window local-link opening, default-expanded/collapse interactions, float reveal/resize and tab icon visual checks remain pending in the manual matrix.

Latest recorded run (2026-12-24, repo root on `main` at `4a5e105`, link hand pointer follow-up): `gofmt -l .` no output; `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...`, `env -u DISPLAY -u WAYLAND_DISPLAY go vet ./...`, `go mod tidy -diff` (no diff) and `git diff --check` clean; `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` all 16 packages ok (root 1.302s, export 2.876s, shell 5.450s); `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` all 16 packages ok (root 10.292s, export 20.508s, shell 30.085s). New/updated tests: `TestCtrlHoverShowsLinkPointerCursor` (hand over Markdown, raw HTML anchor and CJK link labels while Ctrl is held; I-beam over prose and after release; source bytes unchanged), `TestSemanticTokensPreserveCodeComboColour` (italic+strikethrough+code keeps code colour outside link labels), updated `TestLinkSemanticTokensAndThemeColor` and `TestProseThemeCombinesFaces` (`TokenLink` theme colour matches link blue). Real-window pointer/underline visual checks remain pending.

Latest recorded run (2026-12-24, repo root on `main` at `d93f216`, whole-link underline follow-up): `gofmt -l .` no output; `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...`, `env -u DISPLAY -u WAYLAND_DISPLAY go vet ./...`, `go mod tidy -diff` (no diff) and `git diff --check` clean; `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` all 16 packages ok (root 0.755s, export 1.784s, shell 3.555s); `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` all 16 packages ok (root 7.331s, export 14.659s, shell 23.514s). New tests: `TestCtrlHoverUnderlinesWholeLink` (multi-word label underline spans the second word at the painted pixel row; segment geometry and source fidelity) and `TestLinkUnderlineRectsWholeLabelForms` (formatted label merging adjacent Link runs, raw HTML anchor, CJK label). Real-window underline visuals remain pending.

Latest recorded run (2026-12-25, worktree `p1-images` on branch `feat/image-upgrades`, P1 image upgrades ADR 0046): `gofmt -l .` no output; `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...` and `go vet ./...` exit 0; `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` all 16 packages ok (root 8.400s, assets 0.017s, export 2.137s, shell 3.931s); `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` all 16 packages ok (root 15.630s, assets 1.145s, export 16.955s, shell 27.498s); `go mod tidy -diff` no diff; `git diff --check` clean. New/updated tests: `TestValidateSVGRejectsUnsafeAndMalformed`, `TestImportFileSupportsWebPAndSVG`, `TestRemoveCreatedOnlyRemovesBatchFiles` (`internal/assets`); `TestBlockImageWebPAndSVG`, `TestBlockImageSVGDataURL`, `TestBlockImageSVGAndWebPFallbacks`, `TestSVGAndWebPInInlineTableAndHTML`, `TestSVGWebPRenderingPreservesCJKAndCRLF`, `TestSVGUnsafeFallbackInDirectDocument`, `TestImageViewerControlsAndInvariants`, `TestImageViewerCloseButtonBackdropAndNoUndo`, `TestImageViewerSVGBlock`, `TestInsertImagePickerWebPAndSVG`, `TestInsertImageFilesRollsBackOnlyCreatedAssets`, `TestInsertImageUndoRedoKeepsAsset`, `TestInsertImageUntitledPromptsSaveAsFirst`, `TestUntitledNoHostStillSaveFirst` (`internal/shell`); `TestPDFWebPLocalAndDataURL` (`internal/export`); updated `TestImageOpenOptions`/`TestClassifyDropPaths` and image-insert failure/format expectations. Headless tests cover WebP/SVG rendering and fallbacks, viewer gestures/accessibility/source/selection/undo invariants, partial-batch rollback, undo/redo asset preservation and Untitled Save As-first success/cancel/error/no-host paths; real-window pointer/keyboard/focus and native Save As+picker/drop/clipboard sequences remain pending in the manual matrix.

Latest recorded run (2026-12-25, `feat/html-export-parity` worktree on base `6ff9241`, standalone HTML export parity follow-up / ADR 0047): `gofmt -l .` no output; `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...`, `env -u DISPLAY -u WAYLAND_DISPLAY go vet ./...`, `go mod tidy -diff` (no diff) and `git diff --check` clean; targeted `go test ./internal/export -v -count=1` ok (2.432s); `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` all 16 packages ok (root 1.050s, export 2.945s, shell 4.828s); `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` all 16 packages ok (root 8.780s, export 22.757s, shell 30.096s). New tests: `TestRawHTMLCSSBlocksRenderComputedStyles`, `TestRawHTMLUnsafeAndUnsupportedDegradeSafely`, `TestRawHTMLDisplayFlexAndImageAttrs`, `TestStyledInlineHTMLRuleAndNestedMarkdown`, `TestMathSVGInlineDisplayAndSafety`, `TestMermaidSVGEmbedDeterministicAndSafe`, `TestMermaidFallbacksToEscapedFence`, `TestCodeSyntaxHighlightingAndUnknownFallback`, `TestContainersRenderMermaidAndHTML`, `TestLangOptionAndInvalidFallback`, `TestStandaloneOutputIsSelfContained`, `TestCJKAndCRLFWithHighlightHTMLAndMath`, `TestRepeatedStylesheetKeepsCascadeOrder`, `TestMermaidEOFWithoutNewlineInContainersFallsBack`, `TestDisplayMathEmptyOpenAndEOFFallbacks`, `TestRawHTMLImageAlignEffective`, `TestInlineStyledExcludedTagsMatchEditor`, `TestMermaidSanitizerAcceptsRealDiagramFamilies` (`internal/export/parity_test.go`); `TestMathEngineFailureFallsBackToEscapedTeX`, `TestMermaidTimeoutAndEngineFailureFallBack`, `TestSanitizeMermaidSVGRejectsUnsafePayloads`, `TestSanitizeMermaidSVGAdversarialVectors` (`internal/export/parity_internal_test.go`); updated `internal/export/export_test.go` expectations and `internal/boundary/boundary_test.go` (export may import only MyGo `ui/syntax`). The strict SVG allowlist sanitizer rejects relative/external URLs, CSS escapes, MathML/HTML integration elements, CDATA/doctype and unsafe attributes/styles while accepting real Mermaid diagram families. These are headless checks; real-window export menu/dialog and visual inspection of exported HTML in browsers remain manual matrix items.

Latest recorded run (2026-12-25, worktree `feat/local-diagnostics` on base `9ed18a0`, ADR 0045 local diagnostics + verifier follow-up): `gofmt -l .` no output; `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...`, `env -u DISPLAY -u WAYLAND_DISPLAY go vet ./...` exit 0; targeted `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 . ./internal/diag ./internal/shell -run 'Log|Diag|Menu|Workbench|Panic|Initial'` exit 0; `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` all 17 packages ok (root 0.762s, diag 0.009s, export 1.780s, shell 3.700s); `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` all 17 packages ok (root 7.635s, diag 1.036s, export 14.968s, shell 25.703s); `go mod tidy -diff` no diff; `git diff --check` clean. New tests: `internal/diag` rotation/cap (`TestRotationAndCapDeterministic`), oversized truncation (`TestOversizedEntryTruncatedToCap`), portable modes (`TestPermissionsWhenPortable`), open/write failure stderr fallback (`TestOpenAndWriteFailureFallsBackToStderr`), concurrent stderr mirroring (`TestConcurrentWritesAndStderrMirror`), nil/close safety (`TestNilLoggerAndCloseSafety`); root `TestInitLoggingTempDataDirStartupAndShutdown`, `TestInitLoggingUnwritableFallsBackWithoutBlocking`, `TestPanicLoggedBeforeLogFileCloses` (panic + stack written to `paper.log` before LIFO close, then re-raised), `TestOpenLogFolderRequiresUsableDirectory` (recorded open error, missing dir, file blocking dir, usable dir), `TestWorkbenchFailuresLoggedWithoutDocumentContent`, `TestDiagnosticsMenuActions`, `TestViewMenuDiagnosticsItemsAndDispatch`. Real-window Open Log Folder/Clipboard/Windows GUI checks remain pending.

Latest recorded run (2026-12-25, `feat/local-diagnostics` merged `refs/heads/main` (`fbf60fc`), ADR 0045 local diagnostics + ADR 0044 session/Quick Open/tab strip): `gofmt -l .` no output; `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...`, `env -u DISPLAY -u WAYLAND_DISPLAY go vet ./...` exit 0; targeted `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./... -run 'Log|Diag|Menu|Workbench|Session|Untitled|Quick|Tab|Document|Panic|Initial'` exit 0; `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` all 17 packages ok (root 8.862s, diag 0.014s, export 1.834s, shell 3.748s); `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` all 17 packages ok (root 16.244s, diag 1.035s, export 15.091s, shell 25.601s); `go mod tidy -diff` no diff; `git diff --check` clean. Conflict resolution preserved main's session startup (`workbench.startup`), Quick Open/tab commands, menu items/tests and docs alongside diagnostics startup logging/`runWithLogging` panic/exit logging, failure logs, View Open Log Folder/Copy Diagnostics items and tests; diagnostics ADR renamed to `docs/decisions/0045-local-diagnostics-log.md`.

Latest recorded run (2026-12-25, worktree `p1-images` on `feat/image-upgrades`, ADR 0046 review fixes + merge of `refs/heads/main` at `1c8796d`): `gofmt -l .` no output; `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...` and `go vet ./...` exit 0; `go mod tidy -diff` no diff; `git diff --check` clean; `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` all 17 packages ok (root 9.251s, assets 0.039s, diag 0.011s, export 2.860s, shell 5.164s); `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` all 17 packages ok (root 19.199s, assets 1.175s, diag 1.036s, export 23.517s, shell 32.887s). Review-fix tests added: viewer stage-size resize re-fit/refit-larger and 0.5–4× clamping (`image_viewer_resize_test.go`), picture-corner button geometry for Markdown center/raw HTML left-center-right/standalone HTML block/float images, linked-image picture click vs button, tiny 16×16 button hiding and Tab/Enter/Space documenting behavior (`image_viewer_geometry_test.go`, `image_viewer_keyboard_test.go`), adversarial SVG validation (non-fragment style/data `url()`, entity-encoded scripts, nested `data:image/svg+xml` base64/percent scripts/external/depth, trailing junk/second root, ISO-8859-1), PDF oversized header-only WebP side/pixel rejection and alt fallback, cleanup-error status surfacing (`imageinsert_internal_test.go`), and real workbench Untitled Save As -> picker/drop -> asset import end-to-end (`workbench_image_test.go`). Merge conflict resolution preserved main's session/Quick Open/diagnostics docs and tests alongside ADR 0046 image docs; ADR renamed to `docs/decisions/0046-image-upgrades.md`. Real-window keyboard activation/focus of the `⤢` button and native save+picker sequences remain manual.

Latest recorded run (2026-12-25, `feat/html-export-parity` merged `refs/heads/main` (`1c8796d`), Mermaid `color-mix()` allowlist, empty display math wording and ADR 0047): `gofmt -l .` no output; `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...`, `env -u DISPLAY -u WAYLAND_DISPLAY go vet ./...` exit 0; `go mod tidy -diff` no diff; `git diff --check` clean; targeted `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./internal/export -v` ok (3.237s); `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` all 17 packages ok (root 9.006s, export 3.227s, shell 4.853s); `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` all 17 packages ok (root 19.525s, export 26.310s, shell 31.365s). New/updated tests: `TestMermaidSubgraphFlowchartRendersSVG` (canonical `all-features.md` subgraph flowchart with Pele `color-mix(in srgb,var(--_a) 50%,var(--_bg))` stroke renders SVG), `TestAllFeaturesExportHasNoMermaidFallbackOrUnsafeContent` (all 12 Mermaid blocks render with no `language-mermaid` fallback or unsafe markup), `TestValidColorMixRejectsUnsafeArguments` plus adversarial color-mix payloads (URLs/external schemes/escapes/comments/control chars/expression/attr/var fallback/nested URL/unbalanced parentheses) and safe nested color-mix cases; strict SVG allowlist now accepts only validated `color-mix()` paints/style functions, and `validSVGStyle` rejects unbalanced parentheses. Empty display math wording clarified across README/all-features/USER_MANUAL/TESTING (empty `$$` emits an empty `math-error` `code`; open/EOF-without-newline display blocks stay escaped source). Conflict resolution preserved main's session restore/Quick Open/tab strip, local diagnostics, untitled draft recovery, ADR 0044/0045 and menu/tests alongside HTML export parity and ADR 0047.

Latest recorded run (2026-12-25, worktree `p1-images` on `feat/image-upgrades`, ADR 0046 recheck residuals + merge of `refs/heads/main` at `be3e74f`): `gofmt -l .` no output; `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...`, `env -u DISPLAY -u WAYLAND_DISPLAY go vet ./...` and `go mod tidy -diff` exit 0; `git diff --check` clean; `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` all 17 packages ok (root 8.957s, assets 0.061s, diag 0.023s, export 4.307s, shell 5.968s); `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` all 17 packages ok (root 20.059s, assets 1.202s, diag 1.075s, export 31.288s, shell 35.445s). Residual-fix tests added: `TestTinyBlockImageHasNoViewerButton` (16×16 Markdown center-click reveal, 16×16 linked center-click opens link with no button, 20×20 threshold shows button), `TestImageViewerButtonHasNoKeyboardFocusActivation` (Tab stays editor input, Focus+Enter appends editor newline, Space is a no-op, pointer/AT press opens the viewer), `TestSVGAllowsHarmlessTextAndNonURIAttributes` (safe `url(foo)` text and `id="data:x"` render, viewer button on 40×20 SVG), and expanded adversarial SVG cases (presentation `fill`/`clip-path`/`filter` external/data URLs still rejected while non-URL attributes and ordinary text are accepted). Merge conflict resolution preserved main's ADR 0047 HTML export parity docs/tests alongside image docs; ADR index lists 0044/0045/0046/0047; USER_MANUAL baseline/version lines mention ADR 0046 and 0047. Real-window pointer activation/AT press and tiny-picture hit testing remain manual.

Latest recorded run (2026-12-25, worktree `p1-images` on `feat/image-upgrades`, ADR 0046 residuals merged with `refs/heads/main` at `989c045` / ADR 0049 file-tree watcher+context menu+move+trash): `gofmt -l .` no output; `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...`, `env -u DISPLAY -u WAYLAND_DISPLAY go vet ./...` and `go mod tidy -diff` exit 0; `git diff --check` clean; `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` all 17 packages ok (root 16.576s, assets 0.019s, diag 0.013s, export 2.963s, shell 4.294s); `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` all 17 packages ok (root 23.944s, assets 1.130s, diag 1.036s, export 24.532s, shell 29.420s). Merge conflicts limited to README.md, docs/TESTING.md and docs/USER_MANUAL.md; resolution preserved main's file-tree watcher/context-menu/move/native-trash docs, ADR 0049, HTML export parity ADR 0047, session/diagnostics content and tests alongside image upgrades/ADR 0046 docs and tests; ADR index updated to 48 ADRs (0001…0049, 0048 absent) and baseline/version lines mention ADR 0046/0047/0049.

The code highlighting tests cover `Node.CodeLines` offsets, language and alias token kinds across
Go/Rust/Python/JavaScript/TypeScript/JSON/HTML/CSS/SQL/YAML/TOML/Bash, multi-line tokenizer state,
container prefixes and CJK/emoji byte offsets, CRLF/CR normalized snapshots, malformed bytes,
open fences, reveal, language edit/undo, source fidelity and headless colored rendering. The
benchmark records synchronous tokenization cost (`BenchmarkCodeLineTokens1MB`); it runs only on
request.

Kernel-completion tests cover the bounded code-token cache (reuse, invalidation, entry/byte
bounds, single over-budget block, LRU order), safe Cmd/Ctrl+Enter splitting (paragraphs, quotes,
lists/tasks/ordered items, ATX/setext headings, nested containers, open fences closing before
paragraphs, refused structural markers, shell consumption of refused keys), emoji shortcode
boundaries around code spans/fences, heading anchors and slug collisions, outline repeat click,
block image percent paths/narrow fit/linked open/title tooltip/overwrite reload and same-size
same-mtime cache boundary, active-cell resize deferral, multi-line/list definitions, cached
definitions text in table cells, cross-block `<mark>` pairing, quote muting excluding code,
code backgrounds, nested empty quote reveal and prefixed comment copy.

Table drag/scroll tests cover row and column drag reorder with one undo (including a row
index beyond the column count and a drag while a cell is active), custom widths following a
moved column and resetting on column add/delete, derived column resize clamping to 88–1200
DIPs with unchanged source/height, narrow-window default refit vs custom widths, horizontal
wheel and Shift+wheel scrolling with end clamping and far-cell clicks, and custom-width
overflow creating a horizontal scroll. Headless screenshots are `docs/images/table-interaction.png`
and `docs/images/table-horizontal-scroll.png`.

Table multi-line/TSV tests (ADR 0030) cover canonical `<br>`/`<br><br>` line breaks in inactive
cells with inline styles across lines, soft wrapping of long CJK content inside derived column
widths, non-canonical `<br/>` and code-span `<br>` staying literal source, source round-trip and
accessible labels with newlines, live row/block growth and paragraph movement while typing in
the active cell, column resize causing wrapped-height reflow without source edits, tall tables
with mixed multi-line rows clamped to the 280 DIP viewport and scrolled to the far cell with a
fixed toolbar, variable-row-height drag reorder from rendered cell bounds with one undo,
rectangular cell selection Copy/Cut/Paste TSV (including CJK and Markdown cell spelling),
single-value fill, larger-grid row/column extension with untouched cells/alignment preserved and
one undo, selection context-menu Cut/Copy/Paste, and `PasteTableCells` unit cases (empty cells,
escaped pipes/line breaks, quoted table extension, invalid targets). Per-table Expand/Collapse
tests cover toolbar and context-menu toggling, full-height rendering with the last row directly
clickable, unchanged source, vertical wheel falling through to the document, Collapse restoring
the clamped viewport, and horizontal scroll preserved on expanded wide tables
(`TestTableExpandCollapseOption`, `TestTableExpandKeepsHorizontalScroll`). Headless screenshot:
`docs/images/table-multiline.png`.

Table move source-fidelity tests (ADR 0031) cover raw positional slot permutation for columns with
padded CJK cells, extra spaces/tabs, wide empty cells, non-three-dash/alignment delimiter
spelling, per-row mixed outer-pipe styles, escaped pipes, quoted/list/ordered-list/nested
container prefixes, CRLF/CR/mixed line endings and EOF without newline, short rows, extra cells
beyond table width, and byte-exact round trips. Row-move tests cover padded row text and
positional LF/CRLF/CR/mixed line endings with an unterminated EOF line. Shell tests cover
context-menu move and drag-handle reorder of padded tables plus undo, and the existing move
tests’ canonical outputs still pass.

Table grid insert + undo viewport tests (2026-12-26): `TestTableInsertFromGridUndoKeepsViewportAtTable` scrolls a long document to a table, performs inactive-grid right-click `Insert column left`, `Insert row above` and `Insert row below`, and verifies each action parks the main caret at the table-start boundary with the scroll position kept; Cmd/Ctrl+Z restores the exact source, keeps the rendered grid interactive and keeps the viewport at the table instead of jumping to the document top or revealing table source. Existing toolbar/context-menu/move undo tests (`TestTableToolbarButtons`, `TestTableContextMenuInsertsAndAligns`, `TestTableMoveCommandsAndUndo`) continue to pass.

Table ragged-TSV/EOL/selection-routing tests (ADR 0030/0031 amendments, 2026-12-21) cover:
`PasteTableCells` ragged grids (missing trailing elements leave existing source cells untouched,
explicit `""` clears/writes preserving padding), widest-row column extension aligning multi-column
values, short-row missing-source-cell (`Cell{-1,-1}`) materialization and intermediate
single-space padding, extra source cells beyond table width, header/delimiter/outer-pipe/prefix
spelling preservation on extension, quoted/list-prefixed short rows, LF/CRLF/CR and
EOF-without-newline paste/insert-row/insert-column endings, and parser-structure assertions
(`TestPasteTableCellsShortRows`, `TestPasteTableCellsColumnExtensionAlignsValues`,
`TestPasteTableCellsRaggedGrid`, `TestPasteTableCellsExtraSourceCellsPreserved`,
`TestPasteTableCellsPreservesDelimiterAndHeaderSpelling`,
`TestPasteTableCellsQuotedAndListShortRows`, `TestPasteTableCellsLineEndings`,
`TestInsertTableRowLineEndings`, `TestInsertTableColumnLineEndings`, with strengthened parse
assertions in `internal/editing/table_move_test.go`). Shell tests cover TSV clipboard parsing of
ragged rows/explicit empty/CRLF/CR/one-trailing-newline/empty-or-newline-only nil
(`TestParseTableClipboardRaggedAndLineEndings`), paste with no UI context reporting
`Paste failed: clipboard unavailable` and leaving source/selection unchanged
(`TestPasteTableSelectionWithoutContextKeepsState`), clear handling of all-empty, missing-source,
stale-version and invalid-table selections (`TestClearTableSelectionEmptyCellsIsHandled`),
Delete/Backspace on an empty table selection not editing the document or changing the main
editor selection (`TestDeleteKeyOnEmptySelectionDoesNotEditDocument`), UI ragged/explicit-empty
paste with undo (`TestTableRaggedAndExplicitEmptyPaste`), CRLF/CR/LF clipboard paste and
empty/newline-only no-op (`TestTableClipboardLineEndingsAndEmptyNoOp`), exact-1x1 fill vs
`"X\t"` 1x2 not filling (`TestTableSingleValueFillAndTabDoesNotFill`), short-row missing-cell
paste and column extension (`TestTableShortRowPasteFromMissingCells`), platform cut/delete on
table selection leaving the main editor selection/body alone with one undo
(`TestTableSelectionPlatformCutDeleteAndUndo`), and context-menu Copy on an unselected same-table
cell while a selection exists (`TestTableSelectionMenuOnUnselectedCellCopiesTSV`).

Table raw-safety and stale-selection tests (ADR 0030/0031 second/third editing round and second
shell round, 2026-12-21) cover: `SanitizeCellText` trailing-backslash safe space and raw-slot
finalization for compact/pipeless rows (`TestSanitizeCellText`,
`TestPasteTableCellsClearsCompactPipelessCells`, `TestPasteTableCellsTrailingBackslash`,
`TestPasteTableCellsAppendsTrailingBackslashRows`), compact/pipeless `ClearTableCells` keeping
table shape and returning false with no actual edit (`TestClearTableCellsCompactPipeless`,
`TestClearTableCellsNoEditReturnsFalse`, `TestClearTableCellsTrailingBackslashNeighbor`), mixed
LF/CRLF/CR and EOF-above insert/paste endings
(`TestPasteTableCellsMixedLineEndings`, `TestInsertTableRowMixedAndEOFAboveLineEndings`,
`TestInsertTableColumnMixedLineEndings`), raw-slot `InsertTableColumn` for pipeless left/middle/
right insertion and existing delimiter spelling (`TestInsertTableColumnPipeless`), container
prefix preservation across quote/list/task-list prefixes
(`TestInsertTableRowAndColumnPreserveContainerPrefix`, `TestTaskListTablePrefixPreserved`),
and compact column moves/trailing backslashes with explicit byte-roundtrip exceptions
(`TestMoveTableColumnCompactEmptyCells`, `TestMoveTableColumnTrailingBackslash`,
`TestMoveTableColumnCompactShortRowRoundtrip`).

Shell tests cover unavailable clipboard for copy/cut without panic and with state preserved
(`TestCopyAndCutTableSelectionWithoutContext`), stale table selection dropped with Cmd+X/V/C,
Backspace/Delete, PastePlain, and InputCommand copy/cut/delete/paste falling through to the
document editor (`TestStaleTableSelectionCommandsFallThrough`,
`TestStaleTableSelectionPlatformCommandsFallThrough`), Apply dropping a selection after a
document edit (`TestEditingDocumentWhileTableSelectedDropsStaleSelection`), empty/newline-only
clipboard paste keeping the same selection reference/rectangle without Apply/status changes
(`TestPasteTableSelectionEmptyClipboardKeepsSelection`), and the editor context menu with a table
selection and no hovered cell having no trailing separator
(`TestTableSelectionContextMenuNoHoverHasNoTrailingSeparator`).

Final-round tests (2026-12-21) cover Source Code Mode invalidating and clearing a live table
selection without touching source, restoring live preview on exit and allowing a fresh selection
(`TestToggleSourceModeClearsTableSelectionAndRestoresPreview`), and an injected version-matching
table selection being ignored in Source Code Mode so Cmd+C/X/V, PastePlain, Delete/Backspace and
InputCommand copy/cut/paste act on the visible raw source editor rather than table TSV/hidden
cells (`TestSourceModeRoutesActOnSourceNotTableSelection`). EOF-without-trailing-newline deletion
tests cover `DeleteTableRow` and `DeleteTable` for LF/CRLF/CR, preceding content, preceding blank
line and document-start boundaries with no orphan `\r`/`\n`
(`TestDeleteTableRowEOFNoTrailingNewline`, `TestDeleteTableEOFNoTrailingNewline`).

Inline HTML script tests cover paired `<sup>/<sub>` parsing with nested/entity/multiline/broken
fallbacks, projection descriptors and whole-span replacement with caret/tag reveal, shell
measured object width/labels and source-preserving reveal, and table-cell inner-text projection
plus inactive-cell shifted RichText spans. Screenshot evidence `docs/images/k2b-html.png` shows
raised superscript and lowered subscript text.

Inline-face and formatting tests cover `~~x~~` / `~x~` parsing and exact tilde markers (nesting,
CJK, incomplete input), `<u>/<ins>` pairing (plain text, attributes, CJK, uppercase, nested/markup
and newline fallbacks), composable projection `Style` masks for all 15 non-underline combinations
of bold/italic/strikethrough/code plus underline (`***x***`, `~~**x**~~`, `**~~x~~**`, `~~*x*~~`,
`~~***x***~~`, code combinations; fuzz invariants), rendered-copy marker stripping with
partial-selection source preservation, outline label masking, all prose token-kind/theme
combinations (prose text colour, code colour/monospace, Bold/Italic/Strikethrough flags, underline),
fenced-code token remapping categories, restored `TokenDeleted` default, active and inactive
combined table-cell styling, headless pixel checks that strike/bold/code/underline paint and that
combined faces paint together, `ToggleStrikethrough` as one undo step, strike shortcuts in
the editor and active cell, and the fixture corpus node.
`internal/editing/commands_test.go` covers SetHeading/AdjustHeading, ToggleQuote/ToggleList with
quote prefixes, ToggleFence (code + math, CRLF-preserving line endings), ToggleCode (multiple
spans, padded spans, whole-span unwrap), ToggleLink/InsertImage, ToggleWrap/ToggleUnderline,
SelectWord/DeleteWord (CJK), ClearInlineFormat (nested markers and `<u>/<ins>` pairs), InsertTable
(standalone lines, selection replacement, CRLF), InsertHardBreak, and one-undo assertions.
`internal/shell/shortcuts_test.go` covers format/paragraph/editing/view chords, hard break
with code/source-mode fallback, source mode clearing/restoring projection without source edits,
and cell routing. Real-window light-theme screenshots (900×700, XWayland):
`docs/images/strikethrough-rendered.png`, `docs/images/strikethrough-revealed.png`,
`docs/images/strikethrough-active-cell.png`, `docs/images/strikethrough-command.png`, and
`docs/images/source-mode.png` (raw Source Code Mode).

Image revalidation tests cover off-UI file stat (blocking stat hook), cached-snapshot while
rechecking, size/mtime/existence reload, delete/recreate ready->failed->ready, same-size
same-mtime content revalidation after the injected cooldown (digest change decodes, identical
digest/touch does not), coalesced rechecks, and no decode duplication on repeated Apply.

Deferred-cleanup batch 1 tests cover document source-version caching and shell parse reuse on
selection-only Apply (edit fallback reparses; code tokens are not rebuilt), table row/column
moves with active-cell follow and one undo, tall-table clamped height and inner wheel scrolling,
Shift+click/drag multi-cell clearing and its undo, and standalone raw HTML `<img>` parsing,
projection, height, tooltip and line reveal. `BenchmarkEnsureParsedUnchanged1MB` records the
unchanged-source parse reuse cost (~360 ns/op, 0 allocs).

The Mermaid preview tests use a fake engine for the cache/async/error cases, so a suite run pays
the real Pele load once per real-renderer test: `TestMermaidRealRendererIntegration`,
`TestMermaidFamiliesParseWhole` and the whole-fixture link test. The review-fix tests cover a
revealed container's parent markers, a real `Tester.Resize`, loader/engine close, a palette-only
theme change, eviction with more diagrams than the cache bound, two diagrams, a CRLF document and
timeout/too-large cards. Mermaid interaction tests cover responsive/narrow fit and full-screen
fit (`TestMermaidNarrowWindowFit`, `TestMermaidFullScreenFit`), inline accessible controls with
zoom clamping, percentage label, reset, drag-pan clamping, Ctrl/Cmd+wheel vs plain wheel and
unchanged block height/source (`TestMermaidInlineZoomPanAndReset`), and the full-screen modal
open/zoom/drag/Ctrl/wheel/Close/Escape with unchanged caret and source
(`TestMermaidFullScreenViewer`). Issue #23 adds the full-screen left/right split: the source
pane is a second MyGo `editor.State` over the document buffer with labelled replacement edges
hiding outside lines, live preview runs through the shared loader under slot -1 with stale
results rejected, errors/fence recovery replace or retain previews by a documented policy, and
focus/keyboard routing keeps typing keys unhandled while viewer shortcuts live on the focused
preview viewport (`TestMermaidFullScreenKeyboardRoutingAndFocusModel` also asserts the source
`OnInput` returns false for `+`/`-`/`0`/`=` and arrows). Following verifier findings,
`TestMermaidFullScreenHiddenTailCommands` covers Copy/Cut/DeleteLine/DeleteToLineStart-End/
MoveLines/JoinLines/DuplicateLines/word-delete edge chords and multi-cursor selection clamping
without clipboard or hidden-byte leaks; `TestMermaidFullScreenEmptyWindowGuards` covers emptied
visible windows over a hidden tail, EOF hidden prefixes (blank-line and single-newline) and
CRLF/mixed endings: non-insertion key chords, `InputCommand` copy/cut/delete and the guarded
source context menu's Cut/Copy leave source/clipboard intact while typing, paste, undo/redo
recover the window/preview and Escape still closes, and the source context menu replaces
MyGo's default so line/transform items cannot bypass the guards;
`TestMermaidFullScreenAccessibleValueExcludesHiddenText` covers the visible-only accessible
Value and rune-relative `SelStart`/`SelEnd` (including a reversed CJK selection and
edit/undo/redo updates), and `TestMermaidFullScreenIndentedContainerFences` covers 4/6-space
nested-list and quote+list fences when editing live. See
`TestMermaidFullScreen*` in `internal/shell/mermaid_fullscreen_test.go`. `go test -short ./...` skips those
dedicated real-engine tests and the screenshot; the fake-engine tests and the fixture link test
still run. Headless visual evidence is written only on request:

```sh
PAPER_SCREENSHOT=1 go test ./internal/shell -run TestMermaidScreenshot
```

Math rendering tests cover the `internal/math` Untie wrapper (inline/display/matrix/chem,
Unicode and CJK source, invalid-formula diagnostics, display wrapping, cache-key fields and
closed/empty engines), Markdown math nodes (multiline/single-line `$$`, `\[...\]`, CRLF,
open EOF, inline `$...$`/`\(...\)`/`$$...$$`, currency and escaped dollars, CJK byte ranges,
table cells), projection descriptors (block/inline hide, selection reveal, edge cases staying
source, table math excluded, CJK reveal), and shell behavior (display block height/placeholder/
previous-height retention, click reveal and shield, inline measured width/label and reveal,
loading source visibility, failure fallback for renders and engine init, coalesced queued edits
and stale results, cache bound and engine close, resize column reflow and real Untie integration).
The real Untie font load runs in `TestMathUntieIntegration` and the screenshot test, both skipped
in `-short`; the fake-engine tests cover the rest. Headless visual evidence is written only on
request:

```sh
PAPER_SCREENSHOT=1 go test ./internal/shell -run TestMathScreenshot
```

## Local diagnostics (ADR 0045)

- **Automated coverage:** `internal/diag` tests deterministic size-cap rotation
  (`paper.log` → `paper.log.1` with one backup, replacement on later rotation), oversized
  entry truncation, POSIX 0700 directory / 0600 file (and rotated file) modes where portable,
  open failure fallback (a directory blocking `paper.log`, empty dir), runtime write-failure
  fallback (closed handle, no panic, stderr continues), concurrent writes with stderr mirroring
  (race-safe), and nil/close safety. Root tests cover `initLogging` with a temporary user-data
  directory (path `<temp>/logs/paper.log`, startup version/OS/data/log line, exit line, file/
  dir modes), an unwritable `logs` path falling back to stderr without blocking startup and
  reporting `log status: unavailable` in diagnostics summary, panic logging through
  `runWithLogging` asserting `paper: panic` and the stack trace are written into
  `paper.log` before the sink closes and the panic is re-raised, workbench save/open/export
  failures logged to the file **without** a sentinel document body/export source, and the View
  menu's injected `OpenLogFolder`/`CopyDiagnostics` status messages on success and failure
  (missing/blocked log folder, recorded open failure, opener error, clipboard error) plus the
  copied summary fields. Menu tests
  pin the two View items (IDs, labels, no accelerators/roles, click dispatch, inert nil actions)
  and `makeMenuActions` wiring. Existing shell failure tests now also emit failure lines
  through the standard logger.
- **Manual checks (pending on Linux/macOS/Windows real windows):** trigger a main-goroutine
  panic after startup (or inspect the regression test) and confirm `paper: panic` + stack land
  in `paper.log`; open a document, trigger a failure (e.g. save to a read-only path, export to a unwritable path, insert an unsupported
  image) and confirm `<userData>/logs/paper.log` contains the error and timestamp while stderr
  (when attached) mirrors it; launch with `-H=windowsgui` or equivalent release build and
  confirm the file still appears; create >1 MiB of log entries and confirm rotation restores a
  fresh `paper.log` with one `paper.log.1` and bounded directory size; on POSIX verify
  `0700` directory/`0600` file; make the logs directory unwritable (or replace it with a
  file) and confirm startup/editing continue and stderr still shows logs; choose View > Open Log
  Folder (system file manager opens the log directory; status `Opened log folder`; inject/fail
  opener to see `Open log folder failed: …`); choose View > Copy Diagnostics and paste into a
  text field (version/OS/arch/Go/log path/status only — no workspace, document name, buffer or
  clipboard content); verify Edit/View accelerators and dialogs are unaffected.
- **Limits:** local plain-text log only; one `.1` backup, no daily rotation, log levels, in-app
  viewer or retention UI; best-effort writes can lose entries on abnormal termination; logs
  include error text and paths (inspect before sharing); rotation/file-open failures degrade to
  stderr-only; panic-to-file logging covers the main goroutine after `initLogging` only —
  panics before logging initialization (CLI validation/path resolution), non-main goroutine
  panics, and runtime fatal errors still print to stderr (hidden under `-H=windowsgui`).

## Production-readiness batch coverage (2026-12-22)

The desktop-hardening batch adds root-package and pure-Go tests plus headless shell tests:

- **Root package (`main_test.go`, `media_test.go`, `menu_test.go`, `preferences_test.go`,
  `settings_ui_test.go`)**:
  snapshot round-trip/equality (LF/CRLF/CR/mixed/no final newline/CJK), `parseArgs` (help/version,
  unknown flags, `--`, positional files), `fileStateOf`, `checkFiles` (missing/directory/wrong
  extension), image open dialog options, drop path classification/dispatch/status aggregation,
  menu template roles and View accelerators, MyGo document role expansion, preferences store
  loading old/corrupt/missing files, persisting shell preferences (including font size and
  theme, while partial older callers leave them untouched), applying preferences to a headless
  shell App, the Settings menu item/`CmdOrCtrl+,` accelerator uniqueness and dispatch, and
  `settings_ui_test.go` end-to-end headless Settings dialog flow (Ctrl/Cmd+, open, Tab to
  font size, validation, Escape/Close, theme selection, persistence, broadcast to both tabs,
  tab switching, restart reload, source/version/selection/undo invariants).
- **Root workspace watcher/move tests (`workspace_watch_test.go`)**: real temp-dir
  `mygo.WatchFiles` refresh with 150 ms debounce (burst coalesced into one batch), external
  create/rename/modify/delete, expansion/selection/current-document badge preservation,
  ignored hidden/.git/non-Markdown and symlink-target changes, `node_modules` directory-row
  create/remove refresh with child changes ignored and no tree descent (lower- and
  mixed-case, plus `workspaceWatchIgnore` unit table), workspace switch/clear
  stopping/restarting with goroutine `done` checks and no late refresh, root deletion
  logging its runtime `Next` error and closing the goroutine followed by same-root resync
  after manual Refresh (new watch replaces the stopped pointer), watch failure leaving
  manual Refresh working, and UI Move to… retargeting open tabs, recovery sidecars,
  keepers, session and reopen stack without rewriting disk/source.
- **Root retarget safety tests (`filetree_retarget_test.go`)**: moving/renaming a folder
  with a conflicting open tab keeps `Conflict` true and the pre-move stamp baseline; Save
  calls the overwrite prompt (Cancel leaves disk/external content and state untouched,
  Overwrite writes the draft after confirmation and clears Conflict); moving/renaming a
  folder with an externally deleted open tab keeps `Deleted` and the existence baseline;
  Save still prompts before recreating at the new path (Cancel leaves it absent, Overwrite
  writes and clears Deleted); failed recovery-sidecar migration (new key blocked by a
  directory) keeps the old sidecar intact and restarts the keeper.
- **`internal/settings`**: missing/corrupt files, save/load round-trip, normalization/clamping
  (font size and zoom), `theme` normalization (`system`/`light`/`dark` plus the ten named
  coding theme IDs from ADR 0054, trimmed/lowercased input, blank/unknown fallback), legacy files without `theme`/`zoom`, no rewrite on load,
  concurrent saves, and unwritable-directory atomic-save failure leaving the old file and no
  temp files.
- **`internal/workspace`** (15 tests): hidden/non-Markdown filtering, directory-first sorting,
  tree depth/children, name validation, create/rename/remove, unique paths, Markdown extension
  check; `MoveInto` file/folder/root moves, same-folder no-op, UniquePath collisions without
  overwrite, traversal/root/outside/self-descendant/non-Markdown/missing guards, symlinked
  source/target/parent rejection and read-only-target failure keeping the source.
- **`internal/assets`** (11 tests): PNG/JPEG/GIF/WebP/SVG validation and rejection (empty,
  wrong format, truncated/oversized, dimension/pixel limits), SVG well-formedness/safety
  (scripts/entity-encoded scripts, foreignObject, event attributes, external URLs, non-fragment
  `url()` in styles/attributes, DOCTYPE, trailing junk/second root, ISO-8859-1, recursive nested
  `data:image/svg+xml` scripts/external refs/encoding/depth, allowed fragment and raster data
  URLs, oversized),
  unique `assets/` naming, in-place references inside the document folder vs copying outside
  it, path containment rejection, tracked imports (`Import{Path, Created}`), `RemoveCreated`
  deleting only batch-created assets in the document `assets/` folder while preserving
  pre-existing/outside files, and escaped Markdown image references.
- **`internal/export`** (HTML + PDF tests): standalone document/title, headings, inline formatting/links/
  images/entities, nested lists/tasks/loose items, quotes/breaks/rules, code highlighting/
  math SVG/Mermaid SVG and fallbacks, Mermaid fence at EOF without newline (top level and
  quote/list containers), aligned tables, raw HTML/CSS whitelist rendering and unsafe script/
  event/URL/unsupported-tag fallback, repeated-stylesheet cascade order, inline styled HTML
  and editor-excluded tags, raw `<img align>` effective alignment, empty/open/EOF display math
  fallbacks, unsafe URLs omitted, CJK/emoji/CRLF, empty/malformed Markdown, comments dropped,
  bare autolinks/linked images, safe inline HTML spans, indented code/EOF fences, mixed list
  markers/continuation; `parity_internal_test.go` covers math/Mermaid engine failure and
  timeout fallbacks plus strict SVG sanitizer adversarial vectors; `file_test.go` covers `TargetPathExt` and atomic
  `WriteFileBytes`; PDF tests (`pdf_test.go`, `pdf_html_test.go`) cover embedded-font coverage/
  sanitization (supported rare/emoji runes kept, ZWJ/variation selectors dropped, unsupported
  invalid runes → `?`), non-BMP PUA remap/family selection (emoji, DejaVu, Symbols, Symbols 2,
  CJK), bold/mono/CJK font-family selection, highlighted code runs and rune wrapping, vector
  inline/display math and fallback, data-URL image decoding/fallback, CJK/Latin wrapping, column
  fitting, multi-line row heights, table-row extra ascent/descent for inline image/HTML atoms,
  full-document 70-row table pagination with repeated headers, block HTML/CSS layout (class
  rules, background, padding, border/radius geometry, flex row space-between/gap/fixed width,
  auto-margin centring, text alignment, display:none, pre whitespace + leading-newline rule, hr,
  long-box page slicing, quote-local style registration, style-only skip vs fallback), inline
  HTML/style/semantic atoms with nested Markdown, inline/HTML images and placeholders, atom/math-
  only visibility, local image embedding and alt fallback (including local/data-URL WebP and
  SVG fallback in `pdf_webp_test.go`), Mermaid fallback, empty/malformed
  input; `internal/htmlcss/html_pre_test.go` covers pre/listing/textarea leading newline rules.
- **`internal/export/pdf_nav_test.go`**: PDF bookmarks/outline (`/Outlines`, `/PageMode /UseOutlines`), UTF-16 titles for every rendered Markdown heading including quote/list headings (headings inside footnote definitions are excluded from outline/TOC/PDF bookmarks), bookmark destination page/y, internal link annotations for Markdown/inline-HTML/HTML-block/table-cell `#fragment` links landing on the matching bookmark destination, duplicate `#dup`/`#dup-1`, percent-encoded CJK anchors, missing-anchor omission and external `/URI` preservation; headingless PDF emits no outline or destination annotations.
- **`internal/markdown` outline/anchor tests** (`anchor_test.go`, `html_anchor_test.go`): shared `AnchorIndex` slug/duplicate/CJK rules (used by both editor `AnchorLine` and PDF), raw HTML `<a href>` pairing/attribute entity decoding, innermost Markdown-vs-HTML link selection, no-href/unclosed/source-only rejection, and no synthetic Markdown `Link` nodes.
- **`internal/shell` sidebar/status-bar tests** (`statusbar_test.go`, `sidebar_test.go`, `filetree_test.go`, `sidebar_resize_test.go`): single Sidebar switch at the far left with filename at the far right, no separate Files/Outline buttons, distinct chip background/checked paint; MyGo Tabs (`RoleTabList`/`RoleTab`/`RoleTabPanel`, label `Sidebar`) with Outline/Files panels in one default 220 DIP surface (resizable 140–480 via right-edge `RoleSplitter`), tab clicks and summaries/preference callbacks, hidden-tab persistence, CJK workspace/file names, absence of sidebar action buttons, and updated `outline_test.go` click/keyboard/toggle/narrow-window coverage. `sidebar_resize_test.go` covers live drag/live width with zero preference reports before release and one on release, max/min clamp including drag to x=0 and no-op at min, real two-press double-click reset to 220, keyboard arrows/Home/End, window-blur PointerCancel restore, hide/show retention, 400/250-wide narrow-window effective clamp with 160 DIP editor and reachable handle plus stored-width restore, document source/version/selection invariants, OwnedWrites clean, and normalization of 0/negative/NaN/Inf; root `sidebar_width_test.go` covers settings persistence, partial-store preservation, Settings-dialog width survival, sibling broadcast, new-tab inheritance and restart.
- **`internal/shell` HTML anchor tests** (`html_anchor_test.go`): Ctrl+click on raw HTML `#fragment` link scrolls to the heading while keeping source/selection, and raw HTML `https` link opens its decoded href; existing `outline_test.go`/`anchor_test.go` cover the sidebar and Markdown anchors.
- **Root PDF tests** (`pdf_export_test.go`): default `.pdf` path/dialog options, injected
  success/cancel/error action flow, non-blocking async start with status delivered after
  background work, `writePDFForDocument` end-to-end with real Pele + MyGo SVG rasterization
  embedding a PNG in a multipage PDF, 8× high-resolution PNG + cache identity, PDF code
  highlighter token/tone mapping, PDF menu item label/placement/click dispatch, and default
  `.pdf` extension.
- **`internal/shell` lifecycle tests**: bound status from FileState, path updates from a new FileState path
  (Save As or external rename), exact-byte reload resetting undo/table state, snapshot push per source version
  (including cell writes and undo), and Save delegation/cancellation.
- **`internal/shell` settings/appearance tests** (`settings_internal_test.go`,
  `settings_regression_internal_test.go`, `appearance_internal_test.go`): Settings dialog
  accessibility tree, step/typed validation and invalid-state error, Escape/backdrop/Close
  with focus restoration, keyboard theme selection, active-cell + Cmd/Ctrl+, + font/theme
  change + dialog typing preserving source/version/selection/undo/dirty and flushing pending
  cell text, direct font/theme changes with an active cell keeping cell focus until
  `endCell`, focus-outside-editor window shortcut fallback, scrollable Settings layout usable
  at 2×/3× zoom and 500×450 (Close pinned, Tab reaches lower controls, in-dialog zoom 3,
  Escape/backdrop), live font-size scaling (editor/headings/tables/active cell/scripts/math
  cache key/inline images/HTML base/clamping), table geometry remeasure, theme signature
  change, and HTML/cell-image geometry at body sizes 10/16/24.
- **`internal/shell` file-tree/preferences tests**: filters/sorting, tabbed Outline/Files
  panels and single Sidebar switch, nested folder expand/open via fake host, bound-file
  highlight and ancestor expansion, menu-facing `OpenFolder/NewFile/NewFolder/RenameSelected/
  MoveSelected/DeleteSelected/RefreshWorkspace` actions, prompt validation and Enter/Escape,
  rename/delete/refresh with native confirmation callbacks, empty/missing workspace states
  without sidebar buttons, path/root containment guards, zoom stops/clamping and shortcuts, and
  native `ui.Context.SetZoom` use. `filetree_internal_test.go` covers workspace root/outside
  refusal, symlink delete refusal and failed-trash source preservation. Root `menu_test.go`
  covers the Workspace menu items/dispatch (including Move to…) and View Toggle Sidebar/Toggle
  Outline/Toggle Files entries. `filetree_context_move_test.go` covers row/root context menus
  (labels, actions, memory/disk effects and disabled states + tooltips for no workspace/no
  selection/root/missing host capabilities), context-menu key opening, Move to Folder prompt
  validation, in-tree drag/drop file/folder/root moves, UniquePath collisions, self/descendant
  refusal, no-op drops on file/root rows, Delete confirmation/trash/restore/failure without
  permanent removal, and `RefreshWorkspaceTree` preserving expansion/selection/current badge,
  status and source.
- **`internal/shell` image tests**: picker inside/outside folder, collision naming, CJK alt and
  selection offsets, cancel/untitled/failure no-ops, Save As path retarget, active-cell insertion,
  multi-image drop as one undo, clipboard PNG preference over text, corrupt clipboard fallback,
  untitled rejection, text paste fallback, and table-selection/active-cell paste precedence;
  ADR 0046 additions: `image_formats_test.go` (WebP/SVG block/inline/table/HTML/data-URL rendering,
  unsupported/malformed/invalid/oversized fallbacks, CJK/CRLF fidelity, direct unsafe SVG
  fallback), `image_viewer_test.go` (dialog/chrome/button accessibility, focus, zoom/Fit/
  Close/Escape/backdrop, keyboard/wheel/pinch/drag/double-click, source/selection/version/undo
  invariants and no new undo entries, SVG viewer), `image_viewer_geometry_test.go` (picture-corner
  button bounds for Markdown center and raw HTML left/center/right, standalone HTML block and
  float viewer buttons, linked-image picture click vs button, tiny <20 DIP pictures hiding the button with center-click
  reveal/link and the 20×20 threshold, Tab/Enter/Space staying in the editor with pointer/AT press activation),
  `image_formats_test.go` also covers harmless SVG `url(foo)` text and `id="data:x"` rendering,
  `image_viewer_resize_test.go` (window shrink/grow re-fit while open, small-open grow re-fit,
  0.5–4× zoom clamping), `imageinsert_cleanup_test.go` and `imageinsert_internal_test.go` (WebP/SVG
  picker import, partial-batch rollback preserving pre-existing/in-folder files, rollback-error
  status surfacing, undo/redo asset preservation, bound Untitled Save As-first picker/drop/paste/
  cancel/error and no-host save-first); root `workbench_image_test.go` covers real workbench
  Save As -> picker/drop -> asset import end-to-end; `pdf_webp_test.go` covers oversized
  header-only WebP (side/pixels) rejection and alt fallback.
- **`internal/shell` table keyboard tests**: arrow navigation/clamping, Shift+arrow extension,
  Tab/Home/End and table-scoped Select All, Enter opens cell/Escape clears, copy/delete/undo,
  stale-selection fallthrough to document arrows, and scrolling focus into the grid viewport.
- **HTML/CSS tests**: `internal/htmlcss` parsing/cascade/unsafe values/units/defaults/flex,
  selector/`!important`/`font-family` extension tests and `html_pre_test.go` (leading newline
  ignored once after `pre`/`listing`/`textarea`, CRLF, nested elements); projection descriptor
  tests; shell tests for native block rendering, reveal, style elements, Markdown mixes, source
  integrity and undo/redo, script safety, inline border/font-family rendering and reveal.

## Interaction motion (ADR 0033)

Phase 1 motion runs natively through MyGo's `ui.Transition`, `ui.Animation`,
`ui.Animated`, `ui.Menu.Style` and `ui.DialogBase`; tokens live in
`internal/shell/motion.go`. Headless tests cover hover easing/rest without
bindings or layout, table and diagram control hover, outline Enter/Exit, the
full-screen Mermaid modal Enter/Exit and reduced-motion scale, programmatic
scroll animation/landing/wheel cancel/retarget/reduced-motion jump/IME
cancellation, `JumpToSelection` glide, immediate menu edits, and unchanged
source/version/selection:

```sh
go test ./internal/shell -run 'TestMotion' -v
```

The shell tests use MyGo's headless `ui.Tester`; they exercise the real editor,
projection and image loader without a window. A caught fuzz crasher is replayed
by the ordinary seed test and kept in `internal/*/testdata/fuzz/`.

## Editor modes and print preview (ADR 0051)

Typewriter Mode, Focus Mode and the File > Print (PDF Preview) fallback are
headless-tested against the real editor and settings/workbench paths:

```sh
env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./internal/settings -run TestEditorModes -v
env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./internal/markdown -run TestLeafBlocks -v
env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./internal/shell -run 'TestTypewriter|TestFocus|TestEditorMode|TestSetPreferencesAppliesModes|TestPrintPreviewSnapshotFlushesActiveCell' -v
env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 . -run 'TestPrintPreview|TestStartPrintPreview|TestWorkbenchEditorModes|TestPreferencesStore' -v
```

Coverage: settings legacy/partial/round-trip/omitted-off/corrupt modes;
markdown true leaf blocks (table rows/cells, footnote containers and
definition-only documents excluded) and Focus's separate node-line candidates:
Definition lines (single-line, multi-line title/destination, definitions-only),
alert marker lines (`Quote.Alert`), footnote definition marker lines
(marker-only and same-line), source-order blank-line ties, footnote body lines; Typewriter centering across moves, typing,
undo/redo and CJK IME commits with always-on source/selection/undo invariants;
Typewriter pauses for modal prompts, Mermaid full screen, image viewer,
Settings, active table cells, grid selections and the Quick Open overlay, and
**auto-resumes on guard release without a selection change** (`endCell`,
`clearTableSelectionKeyboard`, closing Quick Open/Settings; reduced motion
jumps with no glide); resize immediate recenter, reduced-motion jump,
toggle-off glide cancellation and normal reveal scrolling; Focus semantic
tokens around active whole-line blocks, definitions, alert and footnote marker lines, multi-caret/cross-block
selections, Source Mode, light/dark rendered pixel contrast with CJK/emoji and
CRLF byte offsets, theme restoration, and a headless pixel probe proving table
cells/HTML block widgets stay full contrast while inactive editor text dims;
F8/F9 dispatch and preference reporting; menu checkbox state, nil actions and
unique accelerators (F8/F9/CmdOrCtrl+Shift+P vs Quick Open's CmdOrCtrl+P);
workbench broadcast, persistence and restart; print snapshot taken
synchronously while render/open runs asynchronously, real A4 PDF output,
open/render failure cleanup, bounded pruning (24 h / newest 8) that leaves
unrelated temp directories alone, clean-document source/version/dirty/undo
invariants, and the documented pending-active-cell flush (a real pending cell held
in the active cell editor without a sync frame is committed by `ExportSource`
as an ordinary undoable edit: snapshot includes the cell text,
buffer/version/undo change, main selection stays fixed, undo restores the
table, and the action-level print preview path performs no further mutation).

## What CI covers

`.github/workflows/release.yml` runs on `v*` tags or `workflow_dispatch`: `meta` resolves the tag; `prepare-release` ensures the tag exists (creating it at the dispatched commit if absent), checks that `v$(jq -r .version mygo.json)` equals the tag, prepares or reuses a draft release, and refuses to continue if the release is already published; `verify` (Ubuntu) explicitly checks out the tag and runs gofmt, `go mod tidy -diff`, build, vet and `go test -count=1 ./...` (the full `-race` suite lives in `ci.yml`'s `ui` job on push/PR, not in Release); `package-linux` (Ubuntu, amd64+arm64), `package-macos` (macOS universal DMG, ad-hoc, no notarization) and `package-windows` (Ubuntu with `nsis`, amd64+arm64 NSIS installer, unsigned) all check out the same tag and run `go tool mygo build ... -upload` (no `-version` override) with `MYGO_UPDATER_PRIVATE_KEY` to upload installers, signed update archives and per-platform manifests (MyGo also uploads `install.sh`/`install.ps1`; `publish` removes them); each package job computes SHA-256 fragments for its uploaded files mapped to the final grouped asset names (`scripts/release-checksums.sh OUTPUT VERSION`, artifact `checksums-*`); `publish` waits for `verify` and all package jobs, confirms the release is a draft, runs `scripts/prepare-release-assets.py` to delete install scripts, rename assets to grouped platform/distro names (REST asset ids), rewrite current-release URLs in `update-*.json` (Ed25519 signatures unchanged) and checksum the rewritten manifests, checks the expected grouped assets via `gh release view --json assets` and that install scripts are absent, merges and validates checksum coverage against every release asset except `SHA256SUMS` (`scripts/merge-release-checksums.sh`), uploads `SHA256SUMS` without re-downloading large assets, re-checks that the release is still a draft, and publishes it (prerelease when the version contains `-` or `workflow_dispatch` requests it). Only `MYGO_UPDATER_PRIVATE_KEY` is used for update signing. The grouped-asset layout and delta mapping were validated locally (synthetic build tree/checksum mapping, temp draft release asset probe) but not yet on GitHub Actions; the prior prerelease run validated the `-upload`/Release path end to end with the old layout.

## Release installation and updater acceptance

Acceptance must exercise installed behavior, not just CI success:

- **Linux DEB/RPM:** install and remove in Debian/Ubuntu and Fedora/RHEL environments; check `/opt/paper/paper`, `/usr/bin/paper`, desktop entry/file association, icons, `--version`, and that removal cleans files. Do not replace an unrelated distro package named `paper` on a host. (Verified in containers 2026-12-29.)
- **Linux installer scripts:** `install.sh` is no longer published as a Release asset (installation steps live in README/`docs/INSTALL.md`). Historical isolated-`HOME` verification (2026-12-29, local archive and signed download install, `--uninstall`, settings preservation, reinstall, tampered archive/manifest rejection) applied when it was shipped.
- **Linux AppImage:** run under an isolated `HOME`, verify signed check/install replaces the AppImage and keeps the previous copy, and tampered AppImages are rejected. (Verified 2026-12-29 using the same `Check`/`Install` API; note AppImageLauncher may integrate moved paths.)
- **Linux user-directory updater:** verify signed 0.1.0→0.2.0 check (notes), download, install, desktop-entry refresh, relaunch/version after update, rollback when the updated version fails before its first window, and failure leaving the existing install runnable. (Verified 2026-12-29 with temporary hook removed afterward.)
- **Package manager vs in-app updates:** DEB/RPM under `/opt/paper` are root-owned, managed by APT/DNF and report `Updater.Enabled() == false`; AppImage and writable macOS/Windows app installs self-update; Linux tar.gz is a manual extract/run layout. (Read-only parent layout verified 2026-12-29; confirm on a real DEB/RPM desktop install before release.)
- **Windows:** installer installs per user, creates Start Menu/Desktop shortcuts, registers Add/Remove Programs uninstall entry and file association, runs `Paper.exe`, uninstalls cleanly; updater check/download/install/relaunch works; tampered update preserves the install. **NOT YET VERIFIED on a real Windows host/runner** (only unsigned `paper-setup-0.1.0-amd64.exe` cross-build verified 2026-12-29).
- **macOS:** DMG builds, drag-install and Gatekeeper right-click/XAttr flow; updater check/download/install/relaunch and tampered-update rejection. **NOT YET VERIFIED** (requires macOS host/runner).
- **GitHub source:** production in-app updates via `updates.github` require the repository to be public; verify a real published Release once public/CI-approved.

`.github/workflows/ci.yml` has a pure-package job on Ubuntu, macOS and Windows that runs
gofmt (Linux), `go mod tidy -diff` (Linux), `go build ./...`, `go vet` and
`go test -count=1` over every package except `internal/shell` (dynamically listed), plus
`go test -race -count=1` for those packages on Linux. A Linux `ui` job additionally runs
gofmt over the whole tree, `go mod tidy -diff`, `go build ./...`, `go vet ./...`,
`go test -count=1 ./...` and `go test -race -count=1 ./...` including the headless
`ui.Tester` suite; the same commands pass locally with `DISPLAY` and `WAYLAND_DISPLAY`
unset. Linux `perf-smoke` runs every benchmark once (`-run '^$' -bench . -benchtime=1x -benchmem`)
and `fuzz-smoke` replays seeds and explores `FuzzParse`/`FuzzProjection` for 10 s each;
both are deterministic/bounded and do not assert performance thresholds. Real-window
menus/dialogs/save prompts/drop/clipboard, OS clipboard, IME, real Ctrl/Cmd+click and
assistive-technology checks still need a desktop and stay in the manual matrix below rather
than pretending a headless runner is a desktop.

## Manual UI matrix

Use `all-features.md` (launch it with `./paper all-features.md`) as the document. Files can
also be opened from the native File > Open menu, OS open-file events or drag-and-drop; launch
arguments remain one entry point. Run the same checklist on Linux, macOS and Windows when
changing the shell, MyGo pin or platform code. Rows below that record a 2026-12-20 real-window
pass retain their historical evidence for those paths; the **Production-readiness native UI
matrix (2026-12-22 batch)** at the end of this section covers the new native lifecycle,
file-tree, image/export and keyboard paths and is **NOT YET MANUALLY RUN**.

| Area | Check |
|---|---|
| open/save (pre-lifecycle baseline) | launch `./paper all-features.md`; edit; Ctrl/Cmd+S writes; status shows `Saved` and the modified dot clears; no source normalization; in the pre-lifecycle build a file changed/removed on disk refused to save with `Not saved: …`. Current native File menu, close/quit save prompts (no background autosave), conflict/deleted/read-only prompts and recovery are listed in the production-readiness matrix below and have not yet been run manually. |
| rendering | headings, quotes (continuous bar), nested lists, tasks, setext, rules, code, tables, images (relative PNG/JPEG/GIF/WebP/SVG, missing, data, block-image `⤢` viewer), inline HTML/comments (simple `<sup>/<sub>` raised/lowered and smaller; `<u>/<ins>` plain-text underline; entering the span reveals source), hard breaks, entities, links |
| strikethrough/inline faces | **Checked 2026-12-20, Linux light theme, real 900×700 window**: `~~x~~`/`~x~` render struck in ordinary text colour with tildes hidden; bold/italic/strikethrough/code compose across the 15 non-underline combinations (`***Bold Italic***`, `~~**Bold Strike**~~`, `**~~Strike Bold~~**`, `~~*Italic Strike*~~`, `~~***All Three***`, bold/italic/strike + code, CJK forms) in document and table cells; `<u>under</u>` renders underlined with tags hidden; clicking inside `~~**粗体删除线**~~` reveals its `**~~…~~**` markers while neighbours stay rendered; clicking the combined table cell activates it and keeps bold+strike with markers hidden; a 5-row table shows its last row after removing the extra vertical padding; real `Alt+Shift+5` on caret 0 inserts `~~~~`, typing `strike` yields source `~~strike~~abc def`, and `Ctrl+S` saves those exact bytes (shown rendered once the caret leaves the span). Screenshots: `docs/images/strikethrough-rendered.png`, `docs/images/strikethrough-revealed.png`, `docs/images/strikethrough-active-cell.png`, `docs/images/strikethrough-command.png`; underline compositions, dark theme and other platforms remain unchecked manually |
| code highlighting | recognized fenced-language blocks color comments/strings/numbers/keywords/types/functions and HTML tags/attributes in light and dark themes; unknown/no-language/Mermaid/indented fences stay plain monospace; entering the fence still reveals source with no byte changes |
| editing | typing, IME CJK, undo/redo (Cmd/Ctrl+Z, Shift), format shortcuts (B/I/U/code/strike/link/image/clear), heading/paragraph/quote/list/fence/math/table commands, select/delete word, select scope, indent/outdent, paste plain, Shift+Enter hard break, Source Code Mode toggle without source edits, list continuation, Tab/Shift+Tab, task toggle as one undo, image click reveals its line |
| source mode | **Checked 2026-12-20, Linux light theme, real window**: Ctrl/Cmd+/ turns the rendered document into raw source (headings, markers, `<u>` tags, table pipes all visible, plain text without projection) without changing bytes; Ctrl/Cmd+/ again restores the preview; screenshot `docs/images/source-mode.png`. With a live table selection, entering Source Code Mode clears the selection (including highlight), Cmd+C/X/V, Delete/Backspace, Paste Plain and menu commands copy/cut/paste/delete the visible raw source instead of old TSV, and exiting does not revive the selection (a fresh live-preview selection works) |
| tables | click a cell edits it in place while the grid stays; both inactive and active cells show inline rendered text and styles (bold/italic/code remain after leaving a cell; the active cell hides markers at its boundaries, reveals them around a caret inside a construct, and keeps its inspected source spelling); canonical `<br>`/`<br><br>` show as real line breaks/blank lines and long CJK/English cell content wraps inside the column width, with row height, table block height and text below growing/moving live; `<br/>`/`<BR>`/`<br />` and code-span `<br>` stay literal; Tab/Shift+Tab move cells, Tab on the last cell adds a row; Enter goes down / adds a row at the end; Shift+Enter inserts `<br>`; Cmd/Ctrl+Enter adds a row; Cmd/Ctrl+Shift+Backspace deletes a row; toolbar add/delete row/column (inserted rows/columns and paste-appended rows keep LF/CRLF/CR/EOF-no-newline line endings; inserting a column preserves raw row/delimiter spelling when recoverable; compact/pipeless edge clears stay valid GFM; task-list-prefixed tables keep their prefixes); context menu "Move" moves rows/columns with the active cell following; right-click on the active cell offers cell Cut/Copy/Paste/Select All plus inserts rows/columns, deletes the table and sets alignment, while a right-click outside leaves the cell for the document menu; Escape returns to the editor; Shift+click / drag selects multiple cells, Delete/Backspace clears them as one undo (an all-empty or missing-source selection is still cleared and consumed without editing document text), Ctrl/Cmd+C/X or context Cut/Copy copies/cuts the rectangle as TSV (parser-trimmed cell source, LF-normalized rows; source not rewritten), platform cut/delete act on the table selection without touching the main editor selection/body, and Ctrl/Cmd+V / Paste Plain / context Paste pastes TSV from the selection top-left (missing ragged elements leave source cells untouched, explicit empty fields clear cells, short-row missing cells materialize with single-space padding, only an exact 1x1 value fills the selection, `"X\t"` is 1x2 and does not fill, larger TSV extends rows/columns with untouched cells/header/delimiter spelling preserved, CRLF/CR/LF clipboard rows paste alike, empty or newline-only clipboard is a no-op, one undo); right-clicking any cell in the table while a selection exists (even an unselected cell) offers selection Cut/Copy/Paste (exactly one separator before table commands when hovering a cell, none without hover); editing the document or another action invalidates/stales the selection, after which Cmd+X/V/C, Backspace/Delete, Paste Plain and platform copy/cut/delete/paste fall through to the normal document editor; copy/cut without a UI context report `Copy failed: clipboard unavailable` without panic and keep source/selection; empty/newline-only paste keeps the selection unchanged; Source Code Mode clears/invalidates table selection and routes all clipboard/delete/menu commands to visible raw source (no TSV copy or hidden-cell edits; exiting requires a fresh selection); EOF-without-newline last-row/table deletion removes the preceding LF/CRLF/CR ending cleanly with no stray newline bytes; drag a row gutter handle to reorder body rows (one undo, header fixed, variable row heights respected); drag a header grip to reorder a column (one undo, alignment follows); drag a header border to resize that column without changing the source, clamped to 88–1200 DIPs, reflowing wrapped rows and moving the content below; in a narrow window with many columns the table scrolls sideways with horizontal wheel or Shift+wheel (clamped, yielding at ends) and far cells remain clickable; tables open fully expanded showing every row at full block height without changing source (toolbar/context menu shows Collapse table); Collapse table switches a tall/multi-line table into the 280 DIP inner-scroll viewport while the toolbar stays fixed, resets inner scroll and consumes vertical wheel inside; Expand table restores all rows, turns the button back to Collapse, leaves vertical wheel to the document and preserves horizontal scroll; Reload resets tables to expanded; undo/redo inside and outside the cell (with the grid inactive, right-click "Insert column left"/"Insert row above/below" or toolbar insert then Cmd/Ctrl+Z in a long scrolled-to-table document keeps the caret at the table boundary, keeps the table grid interactive and leaves ScrollY at the table instead of jumping to the document top or revealing the table source; cell-active undo stays inside the cell); holding Shift/Ctrl and Cmd/Ctrl+B stay in the cell; pasted line breaks become `<br>`; save includes the active field; typing `|`, CJK and pasted newlines keep valid GFM |
| reveal | caret in a heading/quote/list/task/rule/image/HTML line shows the exact source; leaving hides it; a table boundary caret keeps the grid, a selection strictly inside a table falls back to its source |
| find/replace | Cmd/Ctrl+F, Ctrl/Cmd+H (macOS Cmd+H), Cmd/Ctrl+Alt+F, next/previous, one replace, Replace All, Escape, one undo |
| outline / sidebar | Sidebar has bottom equal-width `Outline` and `Files` tabs (`RoleTabList`/`RoleTab`, clicked or arrow/Home/End when focused) in one 220 DIP pane; status row has one borderless 16 DIP icon `Sidebar` switch at the **far left** (no background fill; hover/checked change icon colour only; filename at the far right) that hides/reopens on the remembered tab; Ctrl+Shift+1 / macOS Cmd+Ctrl+1, Cmd/Ctrl+Shift+L and View > Toggle Outline target the Outline tab, Cmd/Ctrl+Shift+E and View > Toggle Files target Files, and View > Toggle Sidebar toggles the pane on its current tab; headings list; click scrolls and keeps the caret; keyboard browse; leaving/hiding Outline clears the chosen row and hiding returns typing; Files operations are only in the Workspace menu |
| sidebar width resize | Open the sidebar (Outline and Files): the divider on its right edge shows a resize cursor, hover accent line and accessible `Resize sidebar` `RoleSplitter` with min 140 / max 480 / step 10; drag right/left resizes the pane and editor live (editor always keeps at least 160 DIP in narrow windows; grip stays inside the window and stored width restores when widening), a release reports one preference and writes `sidebarWidth` (not every pointer move), drag to/past the left edge clamps to 140, right edge clamps to 480, double-click resets 220, window blur mid-drag restores the pre-drag width, Left/Right/Home/End move by 10/bounds once focused, hiding hides the handle and reopening remembers the width, language switch relabels the splitter (`调整侧边栏宽度`), and source/selection/version/undo are untouched. Settings changes, sibling tabs, new tabs and restart keep the width; old settings without `sidebarWidth` default to 220. Real-window pointer capture/hover/cursor and OS resize-manager behavior remain manual. |
| interaction motion | normal motion: hover Sidebar switch/table toolbar/diagram controls eases colours (~90 ms); in-window menus and the full-screen Mermaid viewer enter/exit with short fade/slide/scale; the sidebar (tabs + chosen panel) fades/slides in and out; outline click and anchor links glide the viewport (~180 ms) and wheel/pointer/key input cancels the glide mid-flight; switching the desktop's Reduce Motion preference makes scroll and modal scale jump at once while colour/opacity fades continue; source bytes, caret, selection and undo remain unchanged. Automated: `go test ./internal/shell -run 'TestMotion' -v`. **Not yet checked in a real window.** |
| clipboard | Cmd/Ctrl+C copies rendered text (complete constructs lose markers; whole table as TSV; Mermaid keeps fenced source); with a multi-cell table selection Cmd/Ctrl+C/X and context Copy/Cut write/cut the rectangle as TSV, and Cmd/Ctrl+V or context Paste fills/extends cells from the top-left as one undo; Cmd/Ctrl+Shift+C copies the source selection (LF-normalized snapshot for CRLF/CR files); link/HTML/image lines behave as documented; Ctrl/Cmd+V pastes plain text; active table cells use their own cell Cut/Copy/Paste |
| links | real OS Ctrl/Cmd+click a web/mail link opens it; F12; same-document `#anchor` scrolls to the heading; Ctrl/Cmd+click a local `.md`/`.markdown` relative or absolute link opens or focuses a tab and jumps to `#heading` when present; a local directory or other existing file goes to the system opener; missing paths/untitled relative links/unsupported `file://` hosts/opener failures show `Open failed: ...` without source/selection edits, `?query` is ignored; link labels (Markdown labels, bare URLs and paired raw HTML `<a href>` inner text) are blue, remain blue under bold/italic/strikethrough/code and in inactive table cells, while Source Code Mode/active cells show source and HTML/PDF export colours stay unchanged; raw HTML `<a href="#heading">` scrolls without moving the caret/selection, `<a href="https://…">` opens its entity-decoded href, missing anchors do nothing, and raw HTML tags remain hidden/source-reveal as before; holding Ctrl/Cmd over a real Markdown link, CJK link or paired raw HTML anchor shows the hand pointer over link words/CJK chars while prose and label spaces/punctuation keep the I-beam, underlines the whole visible link label across spaces/words/formatted runs/raw anchors/CJK (Source Code Mode underlines the link syntax), releasing Ctrl/Cmd returns the I-beam and source stays byte-identical; right-aligned standalone raw HTML `<img align="right">` followed by one top-level paragraph shows GitHub-style left text/right image, clicking reveals image line plus whole paragraph source together, and left/centre/heading/list/quote/table/fence/HTML-block/multi-paragraph/another-image cases do not float |
| Mermaid | **Headless verified 2026-12-22; Linux real-window recheck pending**: a tall CJK flowchart renders as native SVG under its heading; the whole fence is hidden; pressing the diagram reveals the exact source **in place** while the ready preview block stops drawing (in-place reveal; `docs/images/m5-mermaid-revealed.png`) with the caret at the block start; leaving the block restores the preview; wheel scrolling moves the document. Loading/error cards keep their diagnostic card and show source below it. Headless tests `TestMermaidPreviewBlock`, `TestMermaidClickReachesSource`, `TestMermaidRevealReplacesDiagram`, `TestMermaidKeyboardEntry`, `TestMermaidBlockInteractiveFollowsReveal` |
| Mermaid zoom/full screen | **Headless verified 2026-12-25; Linux real-window recheck pending**: inline controls sit at the text-column top-right with visible `Fit`; inline zoom grows the block height (no vertical crop; wider than the column clips sideways and drags) and shrinks back on `Fit` (`docs/images/m5-mermaid-inline-zoom.png`); full screen opens the `Mermaid flowchart diagram` split modal whose picture viewport fills the right preview stage; `Fit` re-fits after resize, zoomed images pan across that stage with drag/plain wheel/Shift+wheel/arrows, Ctrl/Cmd+wheel and pinch zoom around the pointer, double click toggles fit/2x and +/-/0/arrows operate it when the preview is focused; Escape/Close/backdrop close (`docs/images/m5-mermaid-fullscreen.png`, `m5-mermaid-fullscreen-zoom.png`); zoomed SVG re-rasterizes at the zoomed layout size so paths/text stay sharp (`TestDiagramImageRaster`, `TestMermaidZoomRasterizesVectorAtZoomedSize`); headless tests `TestMermaidInlineZoomPanAndReset`, `TestMermaidFullScreenViewer`, `TestMermaidFullScreenUsesWholeStage`, `TestMermaidFullScreenPanZoomGestures`, `TestMermaidFullScreenFitAfterResize`, `TestMermaidFullScreenFit`, `TestDiagramMotionZoomAtAnchor`; Markdown bytes and caret unchanged throughout |
| Mermaid full-screen split editing | **Headless verified 2026-12-25 (issue #23, ADR 0024/0034 amendment); Linux/macOS/Windows real-window checks pending**: opening the viewer shows equal panes and focuses the `Mermaid source` editor over the fenced block's full Markdown source (including opening/closing fences and quote/list prefixes); typing/IME edits the document's one source buffer, untouched bytes including CRLF/mixed endings and a missing final newline stay byte-exact, and undo/redo is shared; closing keeps edits, dirty and undo state and reopening reflects them; the right pane renders live through the loader with container-aware extraction (4-space/nested-list and quote+list fences work; hidden text after a broken/unclosed fence never renders), rejects stale results, retains the last ready picture with a `Rendering…` indicator while loading (or a loading card after error), replaces it with a stable error card on syntax/render failure without goja/Pele text, and shows `Mermaid preview unavailable — keep one complete fenced mermaid block` for renamed/deleted/open/empty fences without render requests while recovering when fixed; typing `+ - 0 =` and arrows in the source edits/moves source without triggering viewer gestures and source OnInput never consumes those typing keys (platform text insertion itself still needs real macOS/Windows verification); viewer shortcuts live on the preview viewport's OnKey after clicking/focusing the preview; `Ctrl/Cmd+A` selects only visible block bytes, the caret/selection bounds are clamped to `end-1` before a hidden trailing line for all carets, clicking blank source space cannot leak into hidden lines, and Copy/Cut/DeleteLine/DeleteToLineStart/DeleteToLineEnd/MoveLines/JoinLines/DuplicateLines/word-delete edge chords never copy/cut/delete hidden bytes; emptying the visible window over hidden prefix/tail bytes (hidden tail, EOF hidden prefix, CRLF/mixed endings) blocks all non-insertion keys, `InputCommand` copy/cut/delete and source-context-menu Cut/Copy while typing/paste/undo/redo recover the pane and Escape still closes; the source context menu offers only guarded Cut/Copy/Paste/Select All (no default line/transform items); open/close/zoom/pan/Fit/wheel/pinch/drag leave source, main caret/selection and undo history untouched and Escape/Close restore main focus. Headless tests `TestMermaidFullScreenSplitSourceEditing`, `TestMermaidFullScreenSourceFidelityUndoAndClose`, `TestMermaidFullScreenWindowTracksLineEdits`, `TestMermaidFullScreenLivePreviewStaleAndLoading`, `TestMermaidFullScreenFenceErrorsAndStaleResult`, `TestMermaidFullScreenErrorCardsAndRecovery`, `TestMermaidFullScreenViewOpsLeaveDocumentUntouched`, `TestMermaidFullScreenViewOpsCreateNoUndoEntries`, `TestMermaidFullScreenKeyboardRoutingAndFocusModel`, `TestMermaidFullScreenSelectionBoundariesAndClickOutside`, `TestMermaidFullScreenHiddenTailCommands`, `TestMermaidFullScreenEmptyWindowGuards`, `TestMermaidFullScreenAccessibleValueExcludesHiddenText`, `TestMermaidFullScreenIndentedContainerFences`, `TestMermaidFullScreenQuotedBlock` |
| Mermaid containers | a `mermaid` fence in a quote, nested quote, list, nested list, task or quote+list: clicking it reveals the exact source with no `│`, `•` or check box drawn over the fence; the buffer bytes do not change |
| Mermaid resize | with a tall diagram, resize the window shorter and taller: the diagram keeps its aspect at about 55% of the editor height, the revealed source stays on screen, and switching light/dark or editing keeps the previous height until the new render lands; narrowing the window re-fits the diagram to the editor column width without clipping or covering it with controls |
| Mermaid errors | **Checked 2026-12-20, Linux light real window**: an unsupported diagram shows the compact `Unsupported Mermaid diagram` / `Press the diagram to edit the source` card (`docs/images/m5d-mermaid-error.png`); pressing the card reveals the exact fenced source below it (`docs/images/m5d-mermaid-error-revealed.png`); headless tests cover syntax/line-position cards, timeout/too-large and raw-error non-leak (`TestMermaidErrorCard`, `TestMermaidRawErrorsDoNotLeak`, `TestMermaidTimeoutAndTooLargeCards`); full-screen split errors use the same stable sentences, replace the stale preview with an error card, and recover when the source/fence is fixed (`TestMermaidFullScreenErrorCardsAndRecovery`, `TestMermaidFullScreenFenceErrorsAndStaleResult`); no blank block or raw goja/Pele text |
| Mermaid theme/height | **Checked 2026-12-20, Linux real window**: light (`docs/images/m5d-mermaid-light.png`) and dark via a private settings portal (`docs/images/m5d-mermaid-dark.png`) both draw legible CJK diagrams in their palette with readable controls; a tall diagram is clamped to about 55% of the editor viewport with source reachable; resizing to 480×700, 900×400, 900×700 and 1280×800 re-fits the diagram to the editor column and keeps controls reachable (`docs/images/m5d-mermaid-narrow.png`, `m5d-mermaid-large.png`); `TestMermaidHeightClamp`, `TestMermaidHeightFollowsResize`, `TestMermaidNarrowWindowFit`, `TestMermaidThemeChangeRendersAgain`, `TestMermaidPaletteOnlyThemeRendersAgain` |
| Mermaid CJK/IME | CJK labels render and edit in the revealed source; headless IME composition commit (`Tester.Compose` + `Type`) inside a revealed block inserts `中文` at the caret, keeps the fence source byte-exact and undoes in one step (`TestMermaidCJKIMECompositionInRevealedBlock`); the full-screen left pane commits CJK IME through the same shared buffer and undo history while keeping CRLF/mixed endings exact (`TestMermaidFullScreenSourceFidelityUndoAndClose`); a physical OS input method in either place remains a per-platform manual pass |
| Mermaid copy | Cmd/Ctrl+C over a whole Mermaid block copies the full fenced source (fences and any quote/list prefix); Cmd/Ctrl+Shift+C copies the selected bytes; paste into another Mermaid-aware editor renders |
| Mermaid accessibility | **Checked 2026-12-20, real AT-SPI tree on Linux; split-pane names/value fixed 2026-12-25 headless**: application `paper` exposes `grouping`/`image` named `Mermaid flowchart diagram`, buttons `Zoom out Mermaid diagram`, `Zoom in Mermaid diagram`, `Reset Mermaid diagram zoom`, `Open Mermaid diagram full screen`, label `100%`, and the error/loading cards as named groups; the full-screen dialog adds named panes `Mermaid source pane`/`Mermaid preview pane`, a focused multiline `Mermaid source` text field, focusable preview image, and error/loading group names; the source field's accessible `Value` now reports only the visible window source and updates after edits/undo/redo, with `SelStart`/`SelEnd` as rune offsets relative to that Value (reversed CJK selection covered; hidden prefix/tail secrets absent; MyGo's `Element.Value` prop alone loses to the editor Access callback, so the shell installs a custom app-level callback; `LineBoxes` are omitted and MyGo's `TextInputClient.TextForRange` still reads the full shared buffer upstream) (`TestMermaidFullScreenSplitSourceEditing`, `TestMermaidFullScreenAccessibleValueExcludesHiddenText`, `TestMermaidFullScreenErrorCardsAndRecovery`); modal opens and Escape restores focus (real window check); audible VoiceOver/Narrator speech and macOS/Windows AT checks remain platform manual passes; headless tests cover the same roles/names and no focus trap |
| Math | `$$...$$` and `\[...\]` blocks render centered as native formulas with no syntax visible; move the caret into any line and the exact TeX source appears below the still-drawn formula, leave and it hides; click the hidden formula once reaches the source and pressing the revealed formula does not move the caret; narrow/wide window resize re-wraps long display formulas and centers them; inline `$...$`/`\(...\)` render on the text baseline with readable spacing and source reveal on caret entry while neighboring formulas stay drawn; unclosed/empty/EOF-no-newline blocks stay source; table-cell math stays raw `$...$` text; `$5 and $10`/escaped `\$5` stay currency text; invalid formulas fall back to editable source; light/dark switch keeps the formula colors legible (theme semantic ink, danger and placeholder); copy from a rendered block/line follows source semantics; VoiceOver/Narrator names formulas from Untie alt text (or `Math formula: …`) |
| Math CJK/resize | put CJK near/inside math: source bytes stay unchanged and reveal works; `\text{中文}` shows Untie's visible recovery placeholder (no CJK font fallback) without corrupting the source; switch light/dark and resize while a formula is loading; a tall display formula is not clipped by a fixed block and a revealed source remains reachable |
| recovery | kill the process with unsaved edits, reopen: the draft returns and the `.md` is unchanged; normal close saves and drops the draft; a refused save keeps it |
| accessibility | VoiceOver/Narrator: sidebar tab list named `Sidebar` with checked/selected Outline/Files tabs and tab panel, outline tree named with levels, Files tree, task names/states, image alts, find bar fields, single status Sidebar switch |
| narrow window | status row stays one line/elides; leftmost Sidebar icon remains reachable and styled; filename still right-aligned; a right-floated image shrinks to leave at least 160 DIP text (down to an 8 DIP minimum image when the column is too narrow); sidebar tabs/panels stay usable within their room-clamped width (default 220, resizable 140–480, leaving at least 160 DIP editor and keeping the divider handle reachable); a wide image re-fits or clips without breaking layout; Mermaid re-fits to the narrower editor column with reachable controls; a multi-column table re-fits its default column widths and scrolls horizontally with wheel/Shift+wheel |

The crash-recovery kill and the real OS Ctrl+click are manual by design; both
were checked by the owner (the #9 crash check is closed). The wider matrix stays
manual for each platform/MyGo pin. The M5d Mermaid rows and the table-cell CJK IME
row were checked on Linux real windows / AT-SPI and headless composition tests on
2026-12-20; the issue #23 full-screen split rows are headless-verified on
2026-12-25 and need a Linux real-window pass (physical IME, focus, visual split,
real shortcuts). Audible OS speech, physical IMEs and macOS/Windows real windows
remain per-platform manual passes when those platforms are available.

### Production-readiness native UI matrix (2026-12-22 batch) — NOT YET MANUALLY RUN

These native paths have headless/unit coverage (see **Production-readiness batch coverage**
above) but have **not** been checked in real Linux, macOS or Windows windows. Run them on each
platform with a display before marking them complete.

| Area | Check |
|---|---|
| Native File/Edit/View/Workspace menus | Launch `./paper` and a file; inspect the native menu bar and platform accelerators. File is Paper's custom cross-platform menu: New (`CmdOrCtrl+N`), Open… (`CmdOrCtrl+O`, multi-select Markdown), Open Recent (with Clear Recent), Quick Open… (`CmdOrCtrl+P`), Save (`CmdOrCtrl+S`), Save As… (`CmdOrCtrl+Shift+S`), Revert, Export to HTML…, Export to PDF…, Close Tab (`CmdOrCtrl+W`), Reopen Closed Tab (`CmdOrCtrl+Shift+T`) and Quit. No platform provides Duplicate/Rename/Move To document roles (use Save As or the Workspace file-tree operations); Edit uses the platform default roles (with table/cell routing); View shows Next Tab (`Ctrl+Tab`), Previous Tab (`Ctrl+Shift+Tab`), Move Tab Left/Right (no accelerator), Toggle Sidebar (no accelerator), Toggle Outline (`CmdOrCtrl+Shift+L`), Toggle Files (`CmdOrCtrl+Shift+E`), Zoom In (`CmdOrCtrl+Shift+=`), Zoom Out (`CmdOrCtrl+Shift+-`), Actual Size (`CmdOrCtrl+Shift+0`) and Toggle Full Screen (native role), Open Log Folder and Copy Diagnostics (both without accelerators); Workspace shows Open Folder…, New File…, New Folder…, Rename…, Move to…, Delete… and Refresh (all without accelerators; Delete moves to the system Trash after confirmation). Menu commands act on the single window's active tab; Save has one path (no double save/prompt); view/document chords do not shadow heading (`Cmd/Ctrl+0…6`), paragraph, outline or Source Code Mode shortcuts, including Shift+= on symbol/layout variants. |
| Document lifecycle, prompts, recovery | Single-window document tabs (ADR 0042/0044). With a saved writable file, edit and pause ≥2 s, then blur the window: **no background autosave** — the file and its mtime stay unchanged while the dirty mark remains. Press Ctrl/Cmd+S (or File > Save): the file writes in place with exact source bytes, status shows `Saved`, and the dirty mark clears; File > Save As shows `Saved` after writing. Undo back to the saved text clears edited state without rewriting. File > New adds an Untitled tab in the same window (`Untitled`, `Untitled 2`…); File > Open multi-select adds tabs; re-opening an already open file (CLI, OS event, menu, local link, file tree, drop) focuses the existing tab, with no second window. On no-arg launch the saved file-backed session tabs restore first (see Session restore row); CLI file arguments override and replace the session. Closing an edited tab (×, Ctrl/Cmd+W or File > Close Tab) prompts Cancel / Don't Save / Save (Untitled Save enters the native Save As dialog); Cancel keeps the tab and content, Don't Save discards it, Save writes then closes; closing the last tab closes the window through the normal close path. Closing the window or quitting runs `closeAll`: each edited tab is prompted in turn (Cancel / Don't Save / Save); any Cancel aborts closing/quit and keeps all tabs, while a completed close clears each tab's recovery copy; unedited tabs close without a prompt. Read-only Save switches to the native Save As dialog (cancel writes nothing). Saving an externally modified file shows `File changed on disk` with Cancel / Overwrite (cancel leaves disk untouched; no automatic merge); a deleted file is written again (stamp is still checked first). File > Revert confirms Cancel / Revert for edited tabs, reloads exact bytes, clears undo/active-table state, clears conflict/deleted state and the recovery copy, shows `Reverted` (ReadOnly stays as opened until a successful Save/Save As); an unedited tab reloads directly; Untitled shows `Not saved: the document has no path`. Kill/crash with unsaved edits in file-backed and Untitled tabs and relaunch: a file draft whose original file still exists with matching size/mtime and differs from disk reopens as edited (merging into a clean session-restored tab for the same path instead of duplicating); an edited Untitled draft (non-empty, valid UTF-8, NUL-free, ≤1 MiB) reopens as an edited `Untitled`/`Untitled N` tab with byte-exact content (existing file-tab titles are avoided); empty/unchanged untitled tabs and invalid/oversized drafts are not restored, and a draft that becomes unstorable loses its earlier sidecar on the next keeper tick (≤200 ms) so a later restart does not resurrect stale content (larger drafts need Save As); save/Save As/discard/Revert/close clears or migrates the recovery copy. Single-window app: verify there is no separate window or automatic new Untitled window on any platform. Verify on Linux, macOS and Windows. |
| Local diagnostics (ADR 0045) | Trigger open/save/export/image-import/settings/recovery failures and inspect `<userData>/logs/paper.log` (stderr mirrored when attached); confirm no document source, clipboard contents or secrets appear; grow over 1 MiB and verify rotation to one `paper.log.1` and bounded sizes; on POSIX check 0700 directory/0600 file; block the logs path (file instead of directory or unwritable) and verify the app still starts/edits and stderr logging continues; View > Open Log Folder opens the directory in the system file manager (success `Opened log folder`, failure `Open log folder failed: …`); View > Copy Diagnostics copies only version/OS/arch/Go/log path/status (`Diagnostics copied`, failure `Copy diagnostics failed: …`); no network/telemetry traffic; existing View/Workspace/File accelerators and dialogs unchanged; Windows `-H=windowsgui` still writes the log file. |
| Native OS dialogs | File > Open (Markdown filter, cancel, invalid/missing path), Save As (default name/folder, overwrite prompt, cancel), Open Folder for the workspace (directory picker, cancel), image picker (PNG/JPEG/GIF/WebP/SVG filter, single select, cancel; Untitled insert first opens Save As), and Delete confirmation (Cancel vs destructive Delete) each attach to the correct window; cancel leaves state/source unchanged; errors appear in the status bar or native error dialog. |
| OS open-with and drag-drop | Packaged with MyGo CLI (`fileAssociations`): Finder/Explorer/Linux desktop lists Paper for `.md`/`.markdown`; opening a file launches/focuses the single window and opens/focuses its tab. Dropping `.md` files opens/focuses tabs in the same window; dropping one/multiple PNG/JPEG/GIF/WebP/SVG images inserts Markdown at the active tab's selection (one undo for multiple; a partial batch failure rolls back only newly copied assets; an Untitled tab prompts Save As once first), mixed docs+images do both, unsupported files/folders/missing paths report status on the active tab and leave source unchanged; drops never edit another tab's document. Plain `go build` binaries do not register file associations. |
| OS clipboard PNG paste | Copy a real PNG from a browser/image editor and paste into a saved document: `<docDir>/assets/pasted image.png` (unique name) plus Markdown image at the caret as one undo, status `Image pasted`. Clipboard containing both PNG and text prefers PNG; text-only clipboard pastes text normally; an unbound untitled document reports save-first status while a bound Untitled tab prompts Save As first (cancel reports save-first and leaves source unchanged; save failure preserves `Save failed: ...`); corrupt/oversized PNG reports failure and leaves source unchanged; live table selection and active table cell paste remain table TSV/cell paste, not image paste. Test platform Edit/Paste as well as Cmd/Ctrl+V. |
| Image formats, viewer, cleanup, Untitled (ADR 0046) | Local WebP and SVG render in block, inline, inactive table-cell and HTML-block `<img>` paths; unsafe/unsupported/malformed SVG (script, foreignObject, event handler, external/non-fragment `url()`, entity-encoded script, nested script SVG data URL, trailing junk/second root, ISO-8859-1, filter, oversized >4 MiB) and bad WebP show alt placeholders; ready block/float images show a compact `⤢` button at the **picture's own top-right corner** (tracks left/center/right alignment) labelled `Open image viewer: <alt>`, activated by pointer click or AT press only (Tab/Enter/Space stay in the editor; no keyboard-focus path or global shortcut; pictures under 20 DIP on either side hide the button) while clicking the picture center still reveals source (or opens its link; tiny 16×16 Markdown/linked cases covered); harmless SVG text `url(foo)` and `id="data:x"` validate and render; opening the `Image viewer` modal focuses the alt-named viewport, Zoom in/out/Fit/Close buttons, +/−/0/arrows, drag, Ctrl/Cmd+wheel, pinch and double-click update and clamp the 0.5–4× view, Escape/Close/backdrop close restores editor focus, window shrink/grow (including small-open grow) re-fits at Fit, standalone HTML block and SVG images work, and source/selection/undo history stay untouched; a partially failed multi-image drop/insert leaves no newly copied assets while keeping pre-existing and in-folder files, and rollback errors append `cleanup failed` after the import error; undo/redo keep assets; PDF export rejects oversized WebP headers before decode/embed; inserting/pasting/dropping into a bound Untitled tab first shows Save As (cancel/error unchanged source, picker not called, save-once for a batch; workbench end-to-end picker/drop verified) while no-host standalone shells keep save-first. Headless verified by the ADR 0046 tests above; real-window pointer activation/AT press, tiny-picture hit testing, and native save+picker sequences remain pending. |
| Native zoom/fullscreen/settings | View zoom in/out steps through stops to 0.5–3, Actual Size returns to 1, Toggle Full Screen enters/exits the native full-screen state; zoom scales layout sharply and persists across restart together with workspace, sidebar visibility, the active Outline/Files tab, body font size, appearance theme and the file-backed tab session (`sessionTabs`/`sessionActive`) in user-data `settings.json` (0600); a legacy settings file with `outlineVisible`/`fileTreeVisible` migrates to `sidebarVisible`/`sidebarTab` (files wins when both were true) and saves only the new fields, and a legacy file without `theme` loads as `system`; the shared values apply to all open tabs; corrupt/missing/unwritable settings start or keep defaults safely. Verify menu and shortcut paths and a symbol-heavy keyboard layout on each platform. |
| Settings dialog, font size and theme | File > Settings… or `Cmd/Ctrl+,` opens the modal Settings dialog (accessible RoleDialog `Settings`; Appearance popup with System/Light/Dark and the named coding themes GitHub Light/Dark, One Dark, Dracula, Nord, Solarized Light/Dark, Monokai, Tokyo Night, Catppuccin Mocha, Body font size and Zoom text fields with named `Decrease/Increase …` step buttons, `Show sidebar` switch, workspace/session readouts, Close). Opening flushes/ends an active table cell; font/theme rebuilds keep modal focus and do not edit document/cell content. The scrollable form and pinned Close footer stay usable at 2×/3× zoom and 500×450; Tab cycles within the dialog and lower controls remain reachable; Escape/backdrop/Close dismiss it and restore editor focus; invalid/out-of-range text shows an error and leaves the last valid value applied; typing zoom 2–3 in the dialog keeps it open, focused and unclipped. Valid changes persist to `settings.json` and apply to every open tab. Font size 10–32 scales body/headings/inline faces/code/tables/active cell editor/math/inline images/HTML-CSS/geometry live without clipping or stale heights (including HTML block and cell-image em geometry at extremes), never changes source/selection/undo/dirty state. System/Light/Dark switches the live window, menus, dialogs, controls, editor colors and Mermaid re-renders; system follows the desktop appearance. Named coding themes also switch the MyGo UI palette, link/inline-code/alert/table-link colors and editor prose/syntax tokens live without changing source/selection/undo; their visual quality on real windows remains to be checked manually. Verify menu accelerator and symbol-heavy layouts on each platform. |
| Workspace file tree operations | Status bar has one Sidebar switch (far left; filename far right) toggling the tabbed default-220 DIP sidebar (right-edge draggable divider 140–480, persisted `sidebarWidth`); Outline/Files tabs switch panels and remember the active tab while hidden; no sidebar action buttons remain. No workspace shows the welcome hint only; missing/unreadable workspace shows the error text only; folders expand/collapse via arrow, click and keyboard, Markdown files only, hidden entries skipped, bound document highlighted with ancestors expanded. Workspace menu (Open Folder… folder picker; New File…, New Folder…, Rename…, Move to…, Delete…, Refresh) and row/panel/context-menu-key menus act on the Files tree: Open, New File…/New Folder… target the clicked folder/root, Rename…/Delete…/Move to…, Copy Path, Reveal in File Manager, Refresh, Open Folder…; unavailable actions are disabled with tooltips (no workspace, no selection, root row, host without trash/clipboard/file manager) and actions never edit source/selection/undo. In-window prompts validate names or workspace-relative destination folders, Enter submits, Escape cancels, errors stay inline/status; file rename enforces `.md/.markdown` (extensionless gets `.md`; other extensions rejected inline/status without moving the file), directories allow arbitrary names; moving preserves names and uses UniquePath ` 2`, ` 3`… on collisions without overwriting. Drag a file/folder row onto a folder or root row (row copy follows pointer, target folder row highlights; pointer-only, keyboard/menu Move to… prompt is the alternative); moves refuse roots, outside paths, `..`, symlinks, folders into themselves/descendants and non-Markdown files; dropping on a file row or outside does nothing. Successful rename/move updates open tab paths, recovery sidecars, keepers, session and reopen stack and reloads sibling trees; the document source and disk bytes are not rewritten; an open tab already in Conflict/Deleted keeps that state and its pre-move stamp baseline so Save still shows `File changed on disk` (Cancel keeps external/missing state, Overwrite only after confirmation), and a failed recovery migration keeps the old sidecar. Delete shows the native `Move <name> to Trash?` confirm and Cancel keeps the entry; confirming calls the OS Trash/Recycle Bin (no in-app trash/undo; restore from the OS; a failing/unsupported trash leaves the entry and reports), never `os.RemoveAll`; root/outside/symlink refusals stay. Refresh still works and reveals Files; the workspace watcher auto-refreshes on external create/rename/delete/modify with debounce while preserving expansion/selection/current highlight without touching source (ignored hidden/.git/non-Markdown/symlink changes and node_modules children, while creating/removing a node_modules row itself refreshes with no descent, case-insensitive; workspace switch/clear/close stops it; huge-tree/watch failure falls back to manual Refresh; root deletion logs the runtime end and a recreated root restarts after manual Refresh; context-menu Delete danger color only applies to in-window menus); external OS file drops still open Markdown/insert images. Opening a file opens/focuses its tab in the single window. Verify native context menus/tooltips, real OS trash + restore, file-manager reveal, clipboard path and pointer drag/drop on Linux, macOS and Windows. |
| HTML/CSS native rendering | Supported raw HTML blocks and inline styles render natively (colors, fonts, sizes, decorations, background, border/radius, flex basics, attribute/structural/sibling selectors, `!important`, `font-family`); `<style>` rules apply without being drawn; caret entry reveals exact source and leaving restores preview; editing/undo changes only source bytes; script/unsafe values ignored; style-only blocks hide; resize/theme switches keep legible layout; unsupported HTML remains source. |
| Session restore, Quick Open, document switcher, tab overflow/drag/reopen | No-arg launch restores existing file-backed tabs in saved order with the saved active tab; missing/directory/non-Markdown/unreadable/invalid files are skipped with a log and `Skipped N unavailable tab(s) from last session`, and stale sessions are cleared; Save As rejects a non-Markdown destination (`Save failed: save path must use .md or .markdown`) and appends `.md` to an extensionless name, and rejects a destination already open in another tab (`Save failed: file is already open in another tab: <basename>`) without writing or changing tabs/session; closing/relaunching after normal quit restores tabs, while explicitly closing a tab removes it and closing the last tab then confirming the window close clears the session (Cancel keeps it); CLI files override and replace the session. Untitled tabs never appear in `sessionTabs` (no unsaved buffer text in settings) and cannot be reopened; edited untitled drafts are crash-recovered separately by `internal/recovery` (≤1 MiB; see Document lifecycle row). Ctrl/Cmd+P opens the modal Quick Open palette (combobox/list labelled `Quick Open`), filters open tabs (edited tabs show the ` •` dirty marker) and workspace Markdown files (workspace relative path shown, cap 200 with disabled notice), supports Up/Down/Enter/Escape/click-outside, restores editor focus so typing works immediately after Escape or choosing, focuses existing tabs or opens files without changing source/selection/undo/dirty state, and also works when focus is outside the editor or with only untitled tabs/no workspace. Ctrl+Tab/Ctrl+Shift+Tab or View > Next/Previous Tab wrap through tabs and update the session active index; Cmd/Ctrl+Shift+T or File > Reopen Closed Tab reopens up to the last 20 closed file-backed tabs in LIFO order (already-open focuses; missing/unreadable candidates are logged and skipped, and `Reopen failed: ...` appears only when all remaining candidates fail; empty reports `No closed tab to reopen`; untitled shows `Closed untitled tab (cannot be reopened)`). The tab strip scrolls horizontally, keeps the active tab visible after menu/shortcut/programmatic switches, lists every tab in `All Tabs`, and keeps `New Tab` visible; dragging a tab title to another tab's center reorders tabs (no drag ghost/drop line) without editing source/selection/undo/active tab, and View > Move Tab Left/Right clamps at the ends. Verify physical chords, scrolling, drag capture and screen-reader announcements on Linux, macOS and Windows. |
| Markdown extensions (ADR 0050) | Open `all-features.md` section 18 in a real window: footnote references show clickable superscript numbers (first-reference numbering, duplicates share a number), clicking jumps to the definition line and reveals its exact `[^label]: ` source, definitions show a numbered badge and surface background, CJK labels/CRLF files keep exact bytes on save, undefined references and fenced/code-span references stay source, table-cell references stay source; alert quotes show five distinct accent borders/icons/titles, body Markdown renders, caret/selection reveals exact `> [!KIND]` source, unknown/nested/list/fenced markers stay regular quotes; front matter at byte 0 shows a metadata card (max 20 lines + summary), caret reveals exact source, unclosed `---` stays ordinary Markdown, EOF-without-newline stays source; `[TOC]` shows an indented accessible link list (empty heading `(empty heading)`, no headings `No headings`), clicking scrolls without moving selection or editing source, heading edits update it, fenced/quoted/list `[TOC]` stays source; rendered copy yields `[n]`/`n. `/alert title while source copy stays byte-exact. Export HTML and check footnote section/backlinks/escaping, alert classes/titles, TOC anchors matching heading ids (duplicates `-1`, empty `section`), front matter title fallback/override and no body leak; export PDF and check alert accent bars/titles, TOC internal link jumps, end-of-document footnote list pagination, front matter title fallback, and that PDF footnote references are superscript text without clickable backlinks. Verify screen-reader names for footnote links/definition badges/alerts/TOC entries. |
| Table keyboard grid selection | Shift+click/drag or Escape from an active cell starts a live grid selection with status hint; arrows move and clamp, Shift+arrows extend a rectangle, plain arrows collapse to focus, Tab/Shift+Tab move within the row, Home/End reach row edges, Cmd/Ctrl+A selects the whole table only while a live selection exists; Enter opens the focused cell, Escape clears and returns to the editor; Cmd/Ctrl+C/X/V and Delete act on the rectangle; moving document selection/editing/Source Code Mode makes it stale and falls through; focus scrolls into the grid viewport. No cross-table or column-resize keyboard shortcut expected. |
| HTML export save dialog and output | File > Export to HTML… (ADR 0038/0047) opens a native save dialog with a suggested `<document>.html` path (Untitled: `Untitled.html` in Documents); Cancel writes nothing; saving atomically writes a standalone HTML file opening in a browser with title, `lang` (default `en`), embedded CSS, headings/lists/tasks/quotes/tables, syntax-highlighted code, static SVG inline/display math (empty display blocks emit an empty `math-error` `code` fallback; failures, open blocks and EOF-without-newline remain escaped TeX/source), static inline SVG Mermaid for closed fences (with escaped `language-mermaid` fallback for failures/unsupported/timeout/EOF-without-newline including containers), whitelisted raw HTML/CSS with computed inline styles (style-only blocks consumed, unsupported/active tags escaped, `mark`/`sup`/`sub`/`u`/`ins` unstyled like the editor, raw `<img align>` effective block alignment), CJK/CRLF; no script, event handler, external CSS/font/image load or unsafe URL is emitted; without an active table cell the `.md` bytes, undo state and dirty state are untouched; with pending active-cell text the export flushes that cell as an ordinary undoable edit first (buffer/version/undo change, main selection unchanged); success shows `Exported to <basename>`, errors show `Export failed: <error>`. |
| PDF export save dialog and output | File > Export to PDF… (ADR 0039, immediately after HTML export) opens a native save dialog with a suggested `<document>.pdf` path (Untitled: `Untitled.pdf` in Documents); Cancel writes nothing; saving runs rendering/writing off the UI thread (window stays interactive) and atomically writes an A4 PDF opening in a system PDF viewer with an embedded font fallback stack (Droid Sans regular/bold/Fallback/scripts, Liberation Mono, DejaVu, Noto Sans Symbols/Symbols 2, Noto Emoji, NanumGothic; BMP PUA remap for non-BMP), title metadata and `title · page / total` footer; CJK/Latin paragraphs, headings, real Latin bold, sheared italics, simulated non-Latin bold, strike/underline/code, clickable links, quotes, lists/tasks, monospace syntax-highlighted code panels, vector inline/display math, block HTML/CSS layout (backgrounds, borders/radius, flex, pre, hr, long-box pagination), styled inline HTML with nested Markdown, emoji (monochrome vector; ZWJ/flag/skin-tone components) and rare/multilingual glyphs render (unsupported code points still `?`); the PDF viewer outline lists every rendered Markdown heading (including quote/list headings, nested levels, `(empty heading)` for empty labels; headings inside footnote definitions are excluded from outline/TOC/PDF bookmarks) and `#heading` links from Markdown, inline/block HTML `<a href>` and table cells jump to the same page/position as the matching bookmark (CJK/percent-encoded/duplicate `-1` anchors; missing anchors create no link annotation; external links remain URI annotations); local PNG/JPEG/GIF/WebP and base64 `data:` images render both as blocks and inline Markdown/HTML `<img>` (SVG falls back to `[image: alt]`); tables show **all** rows/cells and multi-line `<br>` content (no editor collapse/scroll clipping), paginate across pages with the header repeated, split very tall rows across pages without dropping lines, grow row heights for inline atoms, and honor column alignment; Mermaid fences render the **whole** diagram at 8× resolution centered and fitted inside the page (not cropped) and fall back to code if rendering fails; missing/remote images show `[image: alt]`; without an active table cell the `.md` bytes, undo state and dirty state are untouched; with pending active-cell text the export flushes that cell as an ordinary undoable edit first (buffer/version/undo change, main selection unchanged); success shows `Exported to <basename>`, errors show `Export failed: <error>` after completion. |

### Editor modes and print preview manual matrix (2026-12-25, ADR 0051) — NOT YET MANUALLY RUN

| Area | Check |
|---|---|
| Focus Mode (F8 / View > Focus Mode) | Open a multi-paragraph Markdown file with headings, quote, list, fenced code, table, raw HTML block, math, Mermaid and image in light and dark themes. Press F8: only the caret's block keeps normal contrast while other **editor text** mutes (~38% text alpha); the View menu checkbox checks; moving the caret between paragraphs moves the active block; a list bullet/quote marker on the active line stays normal; a caret on a blank line keeps the nearest (earlier on tie) candidate active; editing a link reference definition line (single/multi-line or definitions-only document), an alert marker line (with its body and adjacent paragraphs dim), or a marker-only footnote definition line (with its body and adjacent paragraphs dim) keeps that line full contrast while same-line footnote definitions and body editing behave normally; a blank line equidistant from a Definition and a following paragraph picks the earlier source candidate; a selection across paragraphs keeps all touched blocks readable. Verify table cells, raw HTML block text, images, Mermaid/math widgets and task boxes stay full contrast (documented limit, locked by the headless pixel probe); active-block code comments stay normal while a diff-fence deletion line mutes; Source Code Mode still dims outside the active block. With IME, find, copy, undo/redo and typing, verify source bytes, selection and undo are ordinary; F8 off restores all contrast and unchecks the menu. |
| Typewriter Mode (F9 / View > Typewriter Mode) | Open a long document; press F9 (menu checks). Move the caret with keyboard/mouse, type, paste, undo/redo and commit a CJK IME composition: the caret row glides to the viewport center (180 ms; with system Reduce Motion it jumps); the caret remains visible and centered near the top/bottom only as far as scroll clamps allow. While composing IME, the candidate window and marked text must not be pulled by centering; open New File/Rename prompt, Mermaid full-screen viewer, image viewer, Settings dialog and Quick Open: the viewport should not recenter; active table cell editing and a table grid selection should suppress centering until they end. **Release each guard without moving the selection** (Escape/leave the cell, clear the grid selection, close each modal/overlay): centering must resume automatically on the next frame, with no glide under Reduce Motion. Resize the window: the caret recenters immediately without a glide. Scroll with the wheel/pointer: the user's position wins. Press F9 off mid-glide: the glide stops, later caret moves use normal minimal reveal scrolling, and the menu unchecks. Source, selection and undo are unchanged; restart restores the checked mode. |
| Print (PDF Preview)… | File > Print (PDF Preview)… shows accelerator Cmd/Ctrl+Shift+P (not Cmd/Ctrl+P, which is Quick Open) and a tooltip stating it generates a temporary A4 PDF and opens the system PDF viewer. Invoke it: status shows `Print preview PDF opened: preview.pdf (print from the system PDF viewer)`, the OS PDF viewer opens the generated PDF showing the current cleaned-up snapshot (unsaved edits included; a pending active table cell is committed as an ordinary undoable edit first, same as Save/PDF export), and the Markdown document/source/selection/undo/dirty state is otherwise unchanged (without an active cell the snapshot is fully read-only). Print from the viewer's own dialog to confirm the file is usable. Verify a following print keeps the newest snapshot and, with old `paper-print-*` dirs in the temp root, removes snapshots older than 24 h or beyond 8 while leaving unrelated temp directories alone. Failure cases (read-only/full temp dir, missing system opener): status shows `Print preview failed: …`, the log records it, no `paper-print-*` temp dir is left behind, and no in-app crash/WebView/network activity occurs. Confirm continuously that this is a PDF preview/open fallback, not an OS-native print dialog. |
| Settings persistence | Toggle Focus/Typewriter from the View menu and F8/F9 with one and then two file tabs: both checkboxes and all tabs reflect the same state; `settings.json` contains `focusMode`/`typewriter` only when on and keeps workspace/sidebar/zoom/fontSize/theme/session fields; restart restores modes and menu checks; an older settings file without the fields starts both off. |

### Interface language i18n manual matrix (2026-12-25, ADR 0052) — NOT YET MANUALLY RUN

| Area | Check |
|---|---|
| Language selector and live switching | Open Settings (`Cmd/Ctrl+,`): the Language selector sits after Session with Follow System / English / 简体中文 and a localized description; selecting 简体中文 persists `"language": "zh-Hans"` in `settings.json`, keeps Settings open with focus on 语言, and immediately relabels the dialog, native menus (File/View/Workspace and items/tooltips), tab strip (Documents/New Tab/All Tabs/Show/Close), sidebar (Outline/Files/Sidebar), status bar (Ln/Col, file-state notices, status messages), file tree/context menus/workspace prompts, table menus, image viewer, math/HTML/Mermaid labels, diagnostics, export/PDF/print dialogs and Quick Open. Switching back to English and Follow System persists and relabels; on a Chinese desktop `system` follows MyGo's locale (`SetLocale("")` + `OnLocaleChanged`), on other desktops it falls back to English. Restart restores the saved choice; older settings without `language` start as `system`. Verify MyGo's own built-in controls/menus/dialogs (Cut/Copy/Paste, file pickers, close prompts) and real Chinese glyph rendering on Linux/macOS/Windows. |
| Language switching invariants and focus | Without an active table cell, switch language with a dirty document, selection and undo history: source bytes, version, selection, undo history, dirty marker and recovery copy are untouched; the active view rebuilds with the new labels; transient status messages/table-selection hints and prompt errors clear, prompt titles/buttons, workspace error banners and the image-viewer default alt follow the new language in both directions. When switching while a table cell has pending text (e.g., system locale change via `OnLocaleChanged` while typing), the pending cell text is committed as an ordinary undoable source edit first (matching OpenSettings/Save/Export), the cell closes cleanly with no orphaned editor, blocks/table labels rebuild in the new language and the table remains editable afterward; without an active cell the version/undo edit invariants above still hold. With Settings open, changing language keeps the dialog open and focus on the Language selector; Escape/backdrop/Close restores editor focus. With Quick Open open (or after a system-locale change), the palette relabels and Escape/choose restores editor focus. Untitled tabs display 未命名/未命名 2… while `settings.json` session/recovery keys and internal names stay `Untitled`; real file names/paths are never localized (e.g., `Untitled Report.md` keeps its exact name in the status bar). Typing Chinese/English and CJK IME in the rebuilt view works normally. Known unlocalized English: CLI usage/errors, logs, exported HTML/PDF document content/titles/footnotes/metadata and some lower-level OS/workspace/asset error detail strings. |
| Language limits | Only English and Simplified Chinese (`zh-Hans`); all Chinese variants normalize to Simplified, other system preferred languages fall back to English, no RTL/pluralization/regional number or date formatting; MyGo built-in strings depend on MyGo's locale catalog. |

## Known product limits

- Interface language (ADR 0052): only English and Simplified Chinese
  (`zh-Hans`) are supported; all Chinese variants normalize to Simplified,
  other preferred languages fall back to English, and there is no RTL,
  pluralization or locale-specific number/date formatting. Localized scope is
  Paper's own root menus/dialogs/prompts/status, shell window chrome/sidebar/
  outline/status bar/Settings, file tree/workspace actions, tables, image
  viewer, math/HTML/Mermaid labels, diagnostics, export/PDF/print dialogs and
  Quick Open. CLI usage/errors, internal log lines, exported document content
  (HTML/PDF text, titles, footnotes, metadata) and some lower-level
  OS/workspace/asset error detail strings remain English (status prefixes are
  localized); `cellPiecesDisplayText` keeps its "Image" fallback. MyGo's own
  built-in labels follow `mygo.App.SetLocale`/`locales/zh-Hans`; real-window
  Chinese/English menu/dialog/control/IME/AT checks remain pending.
- Editor modes and printing (ADR 0051): Focus Mode and Typewriter Mode are
  view-only and persisted in `settings.json` (`focusMode`, `typewriter`).
  Focus Mode only changes **editor glyphs** through `SemanticTokens` with a
  fixed 38% text alpha (no sentence-level focus, theme or strength setting);
  table and raw HTML blocks are `editor.Blocks` widgets and, like embedded
  images, Mermaid/math blocks and task widgets, keep full contrast and are not
  dimmed; a fenced diff code block's deletion lines share the `TokenDeleted`
  muted slot inside the active block. Reference-definition lines (`Definition`
  nodes, including multi-line definitions and definitions-only documents) stay
  active while edited. Typewriter Mode anchors the caret row through MyGo's
  `ScrollCursorCenter` (glide or instant with reduced motion), is clamped by
  scroll bounds, pauses in active table cells/grid selections, during IME
  composition, and while the Mermaid full-screen dialog, image viewer,
  Settings dialog, in-window prompt or Quick Open is open; guard release wakes
  the mount effect on the next frame so it recenters without another input,
  and toggling off stops the glide. MyGo beta.14 has no native print/print-
  dialog API for `ui/editor` (`Page.Print` is WebView-only), so File > Print
  (PDF Preview)… renders a temporary A4 PDF with the existing
  `internal/export` pipeline and opens it via `mygo.Shell.OpenPath`; it is not
  an OS print dialog, has no in-app preview pane or paper options, inherits
  every PDF export limit, removes temp directories on failure, keeps
  successful snapshots for the external viewer and prunes `paper-print-*`
  snapshots older than 24 h or beyond the newest 8 on later successful prints.
  Its snapshot is read-only without an active table cell; with pending active
  cell text `App.ExportSource` first commits that text as an ordinary
  undoable edit (same as Save/PDF export) and then samples the snapshot.
  General split view remains deferred (the Mermaid full-screen viewer is the
  only split source/preview; see ADR 0051).
- Math previews natively through `internal/math` (Untie v0.5.1, embedded unmodified STIX Two
  Math SIL OFL 1.1; ADR 0028). Display blocks and measured inline formulas draw from Untie's
  display list through MyGo `Painter`/`Path`; selection reveal, failure fallback to source,
  loading inline source, column resize reflow and Unicode/CJK tests are included. Limits: math
  inside table cells stays raw source; no CJK font fallback (`\text{中文}` uses Untie's visible
  recovery diagnostics); tall inline formulas keep one editor row; display blocks have no height
  clamp; single-dollar math uses MyGo `ExtDollarMath` currency heuristics; the cache is bounded
  by entry count (128, current-frame pinned) and the worker is cancelled but not joined on close;
  `$$...$$` in inline text parses as a display-flagged inline formula; no math source-map/caret
  editing or persistent cross-launch cache. Mermaid previews through `internal/mermaid` (Pele
  1.13.0 in goja) as native SVG; see ADR 0018 and M5 below.
- A Mermaid fence whose closing fence is the file's last byte with no trailing newline stays
  source-only, because MyGo cannot hide an unterminated final line; the app never appends a newline
  to the source to make it hideable.
- Mermaid clickable nodes and the EOF closing-fence-without-newline case remain unimplemented;
  responsive fit caps diagrams at the editor column (≤640 DIP) and tall diagrams are scaled to
  55% of the viewport rather than scrolled inside; zoomed SVG is re-rasterized at the zoomed
  layout size (sharp) until MyGo's 4096-device-pixel per-side picture cap, beyond which a
  residual pose scale keeps it visible but softer; inline/full-screen zoom (0.5–4, double-click 2×)
  and pan are derived UI state keyed by diagram source for the session; inline zoom grows the block
  height and clips only width beyond the editor column; the full-screen viewer is a left/right split
  whose source pane is a second `editor.State` over the document buffer (labelled empty
  replacements hide outside lines; all selections clamp to editable bounds ending at `end-1`
  before a hidden trailing line; Select All is scoped; edge deletion/move/join chords are guarded
  so Copy/Cut/line commands cannot touch hidden bytes; when the visible window is empty over
  hidden neighbors all non-insertion keys, InputCommand copy/cut/delete and the guarded source
  context menu's Cut/Copy are blocked while typing/paste/undo/redo recover; the source context
  menu replaces MyGo's default line/transform items; a final unterminated line may leave one
  blank row) and whose right preview pane is the fit canvas with pointer-anchored wheel/pinch
  zoom, wheel/Shift+wheel pan, double-click toggle and keyboard +/-/0/arrows via the preview
  viewport's own OnKey when the preview is focused (the source editor never consumes typing keys
  like `+ - 0 =`); code extraction parses the full document with container context and accepts
  only closed non-empty Mermaid blocks fully inside the visible window; accessible `Value`
  reports only the visible window with rune-relative SelStart/SelEnd (custom app callback;
  LineBoxes omitted; upstream TextForRange still reads the full buffer); ready-diagram editing shows source in place (ADR 0034)
  while loading/error cards keep their diagnostics; full-screen loading retains the last ready
  picture with a `Rendering…` indicator (or loading card after error), failures replace it with
  stable diagnostic cards and broken fences show unavailable without rendering, with stale
  results rejected by requested code; renders still update asynchronously with no debounce; Mermaid
  fidelity follows Pele's Mermaid 12.1.0 target, not Mermaid.js pixel-for-pixel; the parsed-SVG cache
  is process-lifetime and bounded to 64 entries / 32 MiB, but entries the current projection shows
  are pinned so a document with more simultaneous diagrams exceeds that bound until they leave it.
- Desktop document lifecycle, workspace tree, settings, image assets, HTML/CSS, table keyboard
  selection and HTML/PDF export (including background rendering, vector math, highlighted code
  and data-URL images) have headless tests and wired desktop hosts, but the native
  menus/dialogs/accelerators, OS finder/explorer open-with and drag-drop, OS clipboard PNG
  paste, real-window close/quit save prompts, conflict/deleted/read-only prompts and
  full-screen/zoom persistence are covered only by the pending manual matrix above (no
  real-window pass yet). The workbench owns close/quit prompts (`confirmCloseTab`/`closeAll`:
  one Save / Don't Save / Cancel prompt per edited tab) and has no background autosave. Live
  recovery belongs to `internal/recovery`: file-backed tabs and edited Untitled tabs run
  per-tab keepers (Untitled uses stable `untitled-<16 hex>` keys and `Entry.Name`, capped at
  1 MiB; empty/unchanged drafts write nothing; invalid UTF-8/NUL/oversized drafts are not
  stored and an earlier sidecar for the same key is removed on the next keeper tick (≤200 ms)
  so a restart after that tick cannot resurrect stale content; save/Save As/discard/close/Revert
  clears or migrates the copy). Save As stops the old keeper, removes the old path sidecar and
  starts a fresh keeper on the new path; Files-panel rename migrates an existing sidecar to the
  new key/path/stamp, retargets open tabs, restarts watchers/keepers and updates the session and
  reopen stack; session-restored clean file tabs merge a matching draft instead of duplicating.
  `recovery_import.go` performs a one-time non-destructive
  import from old `recovery.legacy`/`recovery.legacy.*` stores and legacy
  `Recovery/Markdown-Document-md` drafts into the live `<userData>/recovery` store (marked
  `recovery.imported`; source directories are left untouched; legacy untitled drafts are not
  imported). File-tree operations refresh through a debounced workspace watcher while mounted (hidden/.git/non-Markdown/symlink changes and node_modules children ignored, while creating/removing a node_modules row itself refreshes the tree; huge trees or watch failure fall back to manual Refresh; a removed root logs its runtime watch end and a recreated root restarts after manual Refresh or another same-root resync) and Delete moves entries to the OS Trash/Recycle Bin after confirmation (no in-app trash, no filesystem undo; trash failure leaves the entry in place); single-row guarded drag/drop and Move to… are supported with UniquePath collision naming, path/symlink/self-descendant guards, and Conflict/Deleted state plus stamp baselines preserved across moves/renames (Save still prompts; failed recovery migration keeps the old sidecar). The workspace, sidebar
  visibility, active tab (`sidebarVisible`/`sidebarTab`), zoom and file-backed tab session
  (`sessionTabs`/`sessionActive`) are persisted in `settings.json` under MyGo user data;
  there is no general settings/theme UI. Imported image copies are not removed on undo or after a partially failed
  multi-image import; clipboard paste accepts PNG only and untitled documents must be saved
  before image insertion. Standalone HTML/PDF export paths are `internal/export` with native
  `File > Export to HTML…` and `File > Export to PDF…` menu entries (ADR 0038/0039, **not yet
  manually verified**). PDF export is A4-only, renders/writes in a background goroutine with
  dialog on the UI thread, reuses `internal/htmlcss` for the documented HTML/CSS subset (box
  model/flex/pre/links/inline styled HTML with nested Markdown; no full grid/positioning/
  flex-wrap, HTML tables stay block flow, oversized inline styled atoms do not split across
  pages), embeds local PNG/JPEG/GIF and base64 `data:` PNG/JPEG/GIF (remote/missing show
  `[image: alt]`; inline Markdown/HTML images render), embeds a font fallback stack (Droid Sans
  family/scripts, DejaVu, Noto Sans Symbols/Symbols 2, monochrome vector Noto Emoji,
  NanumGothic, Liberation Mono) with BMP PUA remapping for non-BMP runes (`?` only outside all
  embedded fonts, e.g. most CJK Ext B; extracted remapped chars are PUA), performs no GSUB/GPOS
  shaping or bidi reordering (complex scripts unjoined, right-to-left text unreordered,
  ZWJ/flag/skin-tone emoji as components), uses real Latin
  bold + simulated non-Latin bold + 12° shear italics + monospace tokenizer-based highlighting
  (unknown languages plain), vector-typesets math through Untie, and rasterizes Mermaid at 8×
  (≤3600 px/side, ~307 DPI at the 2.5× display cap) as an opaque white PNG. PDF bookmarks
  cover rendered Markdown headings only (headings inside footnote definitions and raw HTML `<h1>`–`<h6>` are not bookmarked), there is no printed
  TOC page, missing `#fragment` anchors create no link annotation, and internal jumps are
  same-document only; outline display depends on the PDF viewer. HTML/CSS is a
  bounded native subset (common properties, selectors and flex basics; no external CSS, media
  queries, `:hover`/pseudo-elements, script execution, full flex/grid or nested inline boxes).
- Closing the window cancels an in-flight diagram render and the worker closes the engine; the UI
  does not join a render, so a renderer that ignored its context could delay that close by its own
  deadline (the real renderer honors it).
- HTML/CSS (ADR 0032 and its 2026-12-22 amendment) renders supported raw HTML blocks and inline
  tags natively with a bounded CSS subset: color, font-size, font-weight/style, text-decoration,
  background-color, width/height, margin/padding, border, border-radius, display, flex-direction,
  justify-content, align-items, gap, `font-family` (first family), attribute/basic structural/
  sibling selectors, `:not()`, `!important` and inline styles; `<style>` rules and `display:none`/
  metadata/script blocks are handled as documented. Scripts never execute and unsafe values are
  ignored; reveal shows source without changing bytes. Limits: no external stylesheets, media
  queries, pseudo-elements/`:hover` and other state pseudo-classes, full CSS flex/grid layout,
  wrapping inline styled boxes, inline width/height/flex or nested inline borders; doctype and
  unsupported raw HTML blocks/tags stay source. Inline/mixed Markdown images and single-line raw
  HTML `<img>` render as one-row inline image objects (row-height capped; remote/missing show alt
  chips), standalone raw HTML `<img>` blocks honor width/height/align/style/max-width, images
  inside renderable HTML blocks use the shared loader with alt fallback, and a right-aligned
  standalone raw HTML `<img>` followed by one top-level paragraph floats beside a derived
  read-only paragraph (ADR 0043; no other float/wrap cases). `<mark>` spans paint a background and quote text is muted (code lines excluded);
  simple inline `<sup>/<sub>` pairs render smaller and baseline-shifted via measured replacement
  objects (ADR 0027), while nested markup/entities/multiline pairs fall back to plain inline text
  and active table-cell editors show the inner text at normal baseline.
- Standalone HTML export (ADR 0038/0047) is a safe whitelist renderer, not a browser: raw
  HTML/CSS emits only allowlisted tags/attributes with computed inline styles (no user
  `<style>` text; unsupported/active tags fall back to escaped `pre.raw-html`; descendant
  selectors across separate inline spans are not matched; styled block-level inline tags map
  to `span`; default `display:block/inline` is omitted to preserve browser list/table layout;
  `mark`/`sup`/`sub`/`u`/`ins` do not receive computed CSS, matching the editor projection);
  `data:` image URLs remain rejected and raw HTML images are not embedded. Math is static SVG
  with `math-error` fallback (recoverable Untie diagnostics stay visible glyphs;
  empty display blocks emit an empty `code` fallback, while open/EOF-without-newline
  display blocks stay escaped source; no MathML). Mermaid is
  static light-theme SVG rebuilt through a strict SVG element/attribute allowlist (comments/PI
  dropped; CDATA/doctype, foreign/MathML/HTML integration elements, external/relative URLs,
  CSS escapes and unsafe styles rejected; unusual backend output outside the allowlist falls
  back to escaped `language-mermaid`; EOF-without-newline fences fall back inside quotes/lists
  too). Code highlighting covers only MyGo lexer languages; `lang` is not auto-detected
  (default `en`, API `Options.Lang`); no native print/image export, template/theme options or
  batch export.
- A block image decodes percent paths, fits the editor content width (width refit deferred
  while a table cell is active), shows its title as a native tooltip, opens when linked, and
  reloads when file existence/size/mtime changes without touching the source. Validation runs
  off the UI thread: requests return the cached bitmap immediately while one coalesced recheck
  runs on the worker, and file bytes are re-read and SHA-256 hashed after a 2-second cooldown
  so a same-size/same-mtime rewrite is detected on a later request (identical bytes only update
  metadata). Limits: rechecks are request-driven (no filesystem watcher; an idle window does
  not poll), large visible images are re-read/hashed periodically on the worker, data URLs are
  not rechecked, and source headers over 16384 px side / 64 Mi pixels placehold. Images render
  as blocks, one-row inline objects (mixed text, headings, lists, quotes, emphasis,
  link-wrapped), or native images in inactive table cells (active cells stay source); formats
  are local PNG/JPEG/GIF only (no WebP/SVG; remote/missing placehold).
- Kernel limits: Cmd/Ctrl+Enter is refused inside structural markers/hidden blocks; multi-line
  setext titles only open after the block; code tokenization is synchronous on a changed block
  (bounded LRU cache reuses unchanged blocks); heading slugs are lowercase/percent/duplicate
  mapped. Source snapshots and parsed docs/derived caches are reused while the source version is
  unchanged (~360 ns/op); any edit still falls back to a full parse (stateful incremental parser
  diffing deferred).
- Table limits: row/column drag reorder (`Move row N`/`Move column N` grips) and derived
  column resize (`Resize column N`, 88–1200 DIPs) are implemented, plus horizontal inner
  scrolling via wheel/Shift+wheel; custom widths are session-only, keyed by the table's first
  line and reset on column-count changes or line shifts; drag handles are omitted while that
  header cell is active; the horizontal scrollbar is MyGo's overlay bar. Cells render canonical
  `<br>` breaks and soft-wrap from content, rows grow automatically, the table block is measured
  from content and tables default fully expanded (all rows, mixed single/multi-line rows at
  actual pixel height); each table has a session-only Collapse/Expand toggle (toolbar and
  context menu, keyed by first line like widths; resets on line shifts/reload/restart) that
  clamps to a 280 DIP inner-scroll viewport, keeps horizontal inner scroll and consumes
  vertical wheel inside when collapsed, while expanded tables leave vertical wheel to the
  document; row reorder maps pointer Y through rendered cell bounds. Multi-cell
  selection uses Shift+click or pointer drag with TSV Copy/Cut/Paste (single-value fill and
  automatic row/column extension, one undo) and Delete/Backspace clearing; a live grid selection
  owns keyboard navigation (arrows/Tab/Home/End move, Shift extends, Enter edits, Escape clears
  and returns to the editor, Ctrl/Cmd+A selects the table only while selected, focus scrolls into
  the grid viewport) and becomes stale when the document selection moves. There is no keyboard
  navigation across tables, keyboard column resize or row/column reorder shortcut, and Tab does
  not wrap between rows (ADR 0030 2026-12-22 amendment). Row/column moves preserve spacing, per-row outer pipes,
  delimiter token spelling, task-list prefixes and positional line endings (ADR 0031); a short row
  that needs a newly materialized inner slot uses standard single-space padding for that row
  only; `finalizeRawTableRow` adds required leading/trailing pipes for empty edge cells and a
  parser-trimmed safe space for trailing backslashes before structural pipes, so repaired rows
  keep structure/values on reverse moves but not necessarily bytes. `InsertTableColumn` now
  preserves raw rows/delimiter spelling when recoverable; `InsertTableRow`, `DeleteTableColumn`
  and `SetTableColumnAlign` still generate canonical row/delimiter content syntax (prefix/outer-pipe
  and line-ending style preserved). `tableSelectionValid`/`dropStaleTableSelection` make `Apply`
  and all input routes drop stale selections and fall through to the document editor; copy/cut
  without a UI context report `Copy failed: clipboard unavailable` without panic and keep state;
  empty/newline-only paste keeps the live selection unchanged, and the context menu has exactly
  one separator with hover and no trailing separator without hover. Remaining limits: non-canonical
  `<br/>`/`<BR>`/`<br />` spellings and code-span `<br>` stay source text; math in table cells
  stays source (inactive cells render Markdown/reference/link-wrapped and standalone raw HTML
  images); tab characters inside cell content make TSV ambiguous; empty/newline-only
  clipboard paste is a no-op and a single empty value cannot be represented via clipboard text
  (Delete/Cut clears); TSV copy is LF-normalized; no merged cells or structural delete of
  selected rows/columns from the range selection; table selection/cell editing is unavailable in
  Source Code Mode (entering clears the selection; exiting requires reselecting); EOF-without-
  newline row/table deletion removes the preceding line ending cleanly; real-window/physical-
  platform manual matrix not rerun.
- ADR 0043: local file links resolve relative to the document directory (percent-decoded,
  query ignored, local `file://` only) and route Markdown targets to tabs (+`#anchor`) and
  other existing paths through the system opener; missing paths/untitled relative
  links/opener failures show `Open failed: ...`. Link labels are blue only in previews
  (SemanticTokens/table RichText; source/active cells unchanged; exports unchanged), tables
  default expanded, and right-aligned standalone raw HTML images float only beside the
  immediately following single top-level paragraph as a read-only derived RichText block
  (links inside are not clickable until reveal; left/centre/heading/list/quote/table/fence/
  HTML-block/multi-paragraph/another-image cases do not float). Document tab close/new
  buttons are fixed 22×22/24×24 centered targets with 11/13 icons. Real-window checks for
  these remain pending.
- ADR 0044: session persistence stores only file-backed tab paths and the active index (no
  unsaved buffer text; untitled tabs omitted and not reopenable). CLI files take precedence and
  replace the saved session; missing/invalid session paths are skipped and cleared with a status
  count. Save As and Files-panel file rename enforce `.md/.markdown` (extensionless appends
  `.md`; unsupported extensions rejected with a clear status and no write/rename), and Save As
  rejects a destination already open in another tab so duplicate paths never reach
  `sessionTabs`. Quick Open lists open tabs (with the ` •` dirty marker) plus at most 200
  workspace Markdown files per open (hidden names, `.git`, `node_modules` and symlinks skipped;
  disabled limit notice; workspace watch invalidates the cache; MyGo command ranking), restores editor focus on
  close, and never edits source/selection/undo/dirty state. Ctrl+Tab/Ctrl+Shift+Tab switch tabs;
  drag reorder is pointer-only with a 4 DIP threshold, no drag ghost/drop line, session-only
  order persisted in the session (the active tab id is preserved), and View > Move Tab
  Left/Right as the keyboard alternative. Reopen history is a bounded 20-entry session-only LIFO
  stack of file-backed paths; reopening loads current disk bytes and cannot recover discarded
  edits or untitled content. Real-window checks for shortcuts, drag/scroll/pointer capture and
  accessibility announcements remain pending.
- ADR 0045: local diagnostics log at `<userData>/logs/paper.log` with 1 MiB cap, single
  `.1` backup rotation, oversized-entry truncation, POSIX 0700/0600 best-effort modes, stderr
  mirroring and stderr-only fallback on open/write failure; standard `log` calls (existing and
  new key failure paths) persist, startup/exit/panic lines are written, and View > Open Log
  Folder / Copy Diagnostics report status. No telemetry/network and no document, clipboard or
  secret content logged; no in-app viewer/level/retention UI. Real-window menu/file-manager/
  clipboard/Windows GUI checks remain in the pending manual matrix.
- Rendered copy through the app uses the LF buffer snapshot, so a CRLF/CR file's
  copy is LF-normalized; direct `editing` tests cover CRLF/CR preservation.
- The outline's expanded/scroll presentation is session state and its rows are visually
  indented; task names can repeat when two tasks share text and state. Outline/Files visibility,
  the selected workspace, zoom and file-backed tab session are persisted in user-data
  `settings.json`.
