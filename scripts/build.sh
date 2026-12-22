#!/bin/sh
# Build Paper release archives for a set of GOOS/GOARCH targets.
#
# Usage: scripts/build.sh [version]
#
# Environment:
#   VERSION   version to inject with -X main.version (default: argument or "dev")
#   OUT_DIR   output directory (default: dist)
#   TARGETS   space-separated GOOS/GOARCH targets
#             (default: linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64)
#   GO        Go command (default: go)
#
# Each archive is named paper-<version>-<goos>-<goarch>.tar.gz and contains the
# executable plus README.md, LICENSE and THIRD_PARTY_NOTICES.md. A
# checksums.txt with SHA-256 digests is written beside the archives.
set -eu

cd "$(dirname "$0")/.."

VERSION="${1:-${VERSION:-dev}}"
VERSION="${VERSION#v}"
OUT_DIR="${OUT_DIR:-dist}"
TARGETS="${TARGETS:-linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64}"
GO="${GO:-go}"

case "$VERSION" in
  ''|*/*|*\\*|*' '*)
    echo "build.sh: invalid version: $VERSION" >&2
    exit 1
    ;;
esac

mkdir -p "$OUT_DIR"
rm -f "$OUT_DIR"/paper-*.tar.gz "$OUT_DIR/checksums.txt"
: > "$OUT_DIR/checksums.txt"

sha256() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1"
  elif command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "$1"
  elif command -v openssl >/dev/null 2>&1; then
    openssl dgst -sha256 -r "$1"
  else
    echo "build.sh: no sha256sum, shasum or openssl found" >&2
    exit 1
  fi
}

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' 0 2 15

for target in $TARGETS; do
  os="${target%%/*}"
  arch="${target##*/}"
  if [ "$os" = "$target" ] || [ -z "$arch" ]; then
    echo "build.sh: invalid target: $target (want GOOS/GOARCH)" >&2
    exit 1
  fi

  name="paper"
  if [ "$os" = "windows" ]; then
    name="paper.exe"
  fi
  pkg="paper-${VERSION}-${os}-${arch}"
  stage="$tmp/$pkg"
  mkdir -p "$stage"

  ldflags="-s -w -X main.version=$VERSION -X github.com/egoist/mygo.production=1"
  if [ "$os" = "windows" ]; then
    ldflags="$ldflags -H=windowsgui"
  fi

  echo "building $pkg"
  CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" "$GO" build -trimpath -ldflags "$ldflags" -o "$stage/$name" .
  cp README.md LICENSE THIRD_PARTY_NOTICES.md "$stage/"
  tar -czf "$OUT_DIR/$pkg.tar.gz" -C "$stage" .

  hash="$(sha256 "$OUT_DIR/$pkg.tar.gz" | awk '{print $1}')"
  printf '%s  %s\n' "$hash" "$pkg.tar.gz" >> "$OUT_DIR/checksums.txt"
done

echo "artifacts in $OUT_DIR:"
ls -l "$OUT_DIR"
