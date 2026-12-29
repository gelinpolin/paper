#!/bin/sh
# Compute SHA-256 checksums for the release assets one build job uploaded.
# Scans build/<target>/ directories, maps MyGo's artifact names to the final
# grouped GitHub Release asset names, and skips install scripts (removed from
# releases) and update manifests (rewritten and checksummed by publish).
#
# Usage: scripts/release-checksums.sh OUTPUT VERSION [BUILD_ROOT]
set -eu

out="${1:?usage: $0 OUTPUT VERSION [BUILD_ROOT]}"
version="${2:?missing release version}"
root="${3:-build}"

fail() {
  echo "release-checksums: $*" >&2
  exit 1
}

case "$version" in
  ''|*/*|*' '*) fail "invalid release version: $version" ;;
esac
[ -d "$root" ] || fail "missing build directory $root"
mkdir -p "$(dirname "$out")"

hash_file() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | awk '{print $1}'
  elif command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "$1" | awk '{print $1}'
  else
    fail "no sha256sum or shasum found"
  fi
}

# Maps a local MyGo artifact basename to its published grouped Release name.
# Returns non-zero for files that are not published (install scripts, update
# manifests, top-level SHA256SUMS, or build-only files).
map_name() {
  case "$1" in
    paper_*_amd64.deb) printf 'paper-%s-linux-deb-amd64.deb' "$version" ;;
    paper_*_arm64.deb) printf 'paper-%s-linux-deb-arm64.deb' "$version" ;;
    paper-*.x86_64.rpm) printf 'paper-%s-linux-rpm-x86_64.rpm' "$version" ;;
    paper-*.aarch64.rpm) printf 'paper-%s-linux-rpm-aarch64.rpm' "$version" ;;
    paper-*-linux-x86_64.AppImage) printf 'paper-%s-linux-appimage-x86_64.AppImage' "$version" ;;
    paper-*-linux-arm64.AppImage) printf 'paper-%s-linux-appimage-arm64.AppImage' "$version" ;;
    paper-*-linux-amd64.tar.gz) printf 'paper-%s-linux-tar-amd64.tar.gz' "$version" ;;
    paper-*-linux-arm64.tar.gz) printf 'paper-%s-linux-tar-arm64.tar.gz' "$version" ;;
    paper-*.dmg) printf 'paper-%s-macos-universal.dmg' "$version" ;;
    paper-*-darwin-universal.tar.gz) printf 'paper-%s-macos-universal.tar.gz' "$version" ;;
    paper-setup-*-amd64.exe) printf 'paper-%s-windows-installer-amd64.exe' "$version" ;;
    paper-setup-*-arm64.exe) printf 'paper-%s-windows-installer-arm64.exe' "$version" ;;
    paper-*-windows-amd64.tar.gz) printf 'paper-%s-windows-update-amd64.tar.gz' "$version" ;;
    paper-*-windows-arm64.tar.gz) printf 'paper-%s-windows-update-arm64.tar.gz' "$version" ;;
    paper-*-to-"$version"-linux-amd64.delta)
      from="${1#paper-}"; from="${from%-to-"$version"-linux-amd64.delta}"
      printf 'paper-%s-linux-delta-amd64-from-%s.delta' "$version" "$from" ;;
    paper-*-to-"$version"-linux-arm64.delta)
      from="${1#paper-}"; from="${from%-to-"$version"-linux-arm64.delta}"
      printf 'paper-%s-linux-delta-arm64-from-%s.delta' "$version" "$from" ;;
    paper-*-to-"$version"-darwin-universal.delta)
      from="${1#paper-}"; from="${from%-to-"$version"-darwin-universal.delta}"
      printf 'paper-%s-macos-delta-universal-from-%s.delta' "$version" "$from" ;;
    paper-*-to-"$version"-windows-amd64.delta)
      from="${1#paper-}"; from="${from%-to-"$version"-windows-amd64.delta}"
      printf 'paper-%s-windows-delta-amd64-from-%s.delta' "$version" "$from" ;;
    paper-*-to-"$version"-windows-arm64.delta)
      from="${1#paper-}"; from="${from%-to-"$version"-windows-arm64.delta}"
      printf 'paper-%s-windows-delta-arm64-from-%s.delta' "$version" "$from" ;;
    *) return 1 ;;
  esac
}

tmp="$(mktemp "${TMPDIR:-/tmp}/paper-release-checksums.XXXXXX")"
sorted="$tmp.sorted"
dedup="$tmp.dedup"
trap 'rm -f "$tmp" "$sorted" "$dedup" "$out.tmp"' 0 1 2 15

found=0
for dir in "$root"/*/; do
  [ -d "$dir" ] || continue
  for f in "$dir"*; do
    [ -f "$f" ] || continue
    base="${f##*/}"
    ghname="$(map_name "$base")" || continue
    case "$ghname" in
      */*|*' '*) fail "unsafe release asset filename: $base" ;;
    esac
    h="$(hash_file "$f")"
    [ -n "$h" ] || fail "empty checksum for $f"
    printf '%s  %s\n' "$h" "$ghname" >> "$tmp"
    found=$((found + 1))
  done
done
[ "$found" -gt 0 ] || fail "no release files found under $root"

LC_ALL=C sort -k2,2 -k1,1 "$tmp" > "$sorted"
awk '
  function fail(msg) { print "release-checksums: " msg > "/dev/stderr"; exit 1 }
  {
    if (NF != 2) fail("invalid checksum line: " $0)
    h = $1
    n = $2
    if (length(h) != 64 || h ~ /[^0-9a-f]/) fail("invalid sha256 for " n)
    if (n in seen) {
      if (seen[n] != h) fail("conflicting checksums for " n)
    } else {
      seen[n] = h
      names[++count] = n
    }
  }
  END {
    for (i = 1; i <= count; i++) printf "%s  %s\n", seen[names[i]], names[i]
  }
' "$sorted" > "$dedup"
LC_ALL=C sort -k2,2 "$dedup" > "$out.tmp"

[ -s "$out.tmp" ] || fail "no checksums written"
mv "$out.tmp" "$out"
