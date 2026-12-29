#!/bin/sh
# Merge per-job checksum fragments into one SHA256SUMS and verify that every
# asset currently in the draft release (except SHA256SUMS itself) has exactly
# one checksum entry, with no duplicate or stale entries.
#
# Usage: scripts/merge-release-checksums.sh PARTS_DIR ASSETS_FILE OUTPUT
set -eu

parts="${1:?usage: $0 PARTS_DIR ASSETS_FILE OUTPUT}"
assets="${2:?missing assets file}"
out="${3:?missing output file}"

fail() {
  echo "merge-release-checksums: $*" >&2
  exit 1
}

[ -d "$parts" ] || fail "missing checksum parts directory $parts"
[ -f "$assets" ] || fail "missing release assets list $assets"
mkdir -p "$(dirname "$out")"

work="$(mktemp -d "${TMPDIR:-/tmp}/paper-release-merge.XXXXXX")"
trap 'rm -rf "$work"' 0 1 2 15

found=0
for f in "$parts"/*.txt; do
  [ -f "$f" ] || continue
  cat "$f" >> "$work/all"
  found=$((found + 1))
done
[ "$found" -gt 0 ] || fail "no checksum fragments found in $parts"
[ -s "$work/all" ] || fail "no checksum entries found in $parts"

LC_ALL=C sort -k2,2 -k1,1 "$work/all" | awk -v out="$work/SHA256SUMS" '
  function fail(msg) { print "merge-release-checksums: " msg > "/dev/stderr"; exit 1 }
  {
    if (NF != 2) fail("invalid checksum line: " $0)
    h = $1
    n = $2
    if (length(h) != 64 || h ~ /[^0-9a-f]/) fail("invalid sha256 for " n)
    if (n == "SHA256SUMS") fail("fragment must not contain SHA256SUMS")
    if (n in seen) {
      if (seen[n] != h) fail("conflicting checksums for " n)
    } else {
      seen[n] = h
      names[++count] = n
    }
  }
  END {
    for (i = 1; i <= count; i++) printf "%s  %s\n", seen[names[i]], names[i] > out
  }
'
[ -s "$work/SHA256SUMS" ] || fail "no merged checksums written"
LC_ALL=C sort -k2,2 "$work/SHA256SUMS" > "$work/final"

awk '$0 != "" && $0 != "SHA256SUMS"' "$assets" | LC_ALL=C sort > "$work/assets"
if uniq -d "$work/assets" | grep -q .; then
  fail "duplicate names in release assets list"
fi
awk '{print $2}' "$work/final" | LC_ALL=C sort > "$work/names"
if ! diff -u "$work/assets" "$work/names"; then
  fail "release assets and checksum entries differ (see diff above)"
fi

mv "$work/final" "$out"
