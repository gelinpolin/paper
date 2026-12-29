#!/bin/sh
# Compute SHA-256 checksums for the release artifacts MyGo uploaded from one
# build job. Scans build/<target>/ directories, keeps only files that
# `mygo build -upload` uploads for this project, and names them as GitHub
# Release assets (GitHub normalizes '~' to '.' in asset names).
#
# Usage: scripts/release-checksums.sh OUTPUT [BUILD_ROOT]
set -eu

out="${1:?usage: $0 OUTPUT [BUILD_ROOT]}"
root="${2:-build}"

fail() {
  echo "release-checksums: $*" >&2
  exit 1
}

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
    ghname="$(printf '%s' "$base" | tr '~' '.')"
    case "$ghname" in
      update-*.json|install.sh|install.ps1) ;;
      *.dmg|*-setup-*.exe|*.deb|*.rpm|*.tar.gz|*.delta|*.AppImage) ;;
      *) continue ;;
    esac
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
