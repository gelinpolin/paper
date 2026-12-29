#!/usr/bin/env python3
"""Prepare a draft release's assets for publishing.

- removes install.sh and install.ps1 (install scripts are no longer shipped)
- renames MyGo's fixed artifact names to grouped platform/distro names
- rewrites update-*.json manifest URLs to the renamed assets (signature fields
  are not touched and remain valid because URLs are not part of File statements)
- writes a checksum fragment for the rewritten manifests
"""
import argparse
import hashlib
import json
import pathlib
import re
import subprocess
import sys


def fail(message):
    print(f"prepare-release-assets: {message}", file=sys.stderr)
    sys.exit(1)


def gh(*args, capture=False):
    cmd = ["gh", *args]
    if capture:
        proc = subprocess.run(cmd, text=True, capture_output=True)
        if proc.returncode != 0:
            fail(f"{' '.join(cmd)} failed: {proc.stderr.strip()}")
        return proc.stdout
    proc = subprocess.run(cmd, text=True)
    if proc.returncode != 0:
        fail(f"{' '.join(cmd)} failed")
    return ""


def get_assets(repo, release_id):
    raw = gh(
        "api",
        f"repos/{repo}/releases/{release_id}/assets?per_page=100",
        capture=True,
    )
    return json.loads(raw)


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--repo", required=True)
    parser.add_argument("--tag", required=True)
    parser.add_argument("--release-id", required=True, type=int)
    parser.add_argument("--version", required=True)
    parser.add_argument("--manifests-dir", required=True)
    parser.add_argument("--manifest-checksums", required=True)
    args = parser.parse_args()

    release = json.loads(
        gh("api", f"repos/{args.repo}/releases/{args.release_id}", capture=True)
    )
    if not release.get("draft"):
        fail("release is not a draft; refusing to modify a published release")
    if release.get("tag_name") != args.tag:
        fail(f"release tag is {release.get('tag_name')!r}, want {args.tag!r}")

    v = re.escape(args.version)
    final_patterns = [
        re.compile(rf"^paper-{v}-linux-deb-(amd64|arm64)\.deb$"),
        re.compile(rf"^paper-{v}-linux-rpm-(x86_64|aarch64)\.rpm$"),
        re.compile(rf"^paper-{v}-linux-appimage-(x86_64|arm64)\.AppImage$"),
        re.compile(rf"^paper-{v}-linux-tar-(amd64|arm64)\.tar\.gz$"),
        re.compile(rf"^paper-{v}-macos-universal\.dmg$"),
        re.compile(rf"^paper-{v}-macos-universal\.tar\.gz$"),
        re.compile(rf"^paper-{v}-windows-installer-(amd64|arm64)\.exe$"),
        re.compile(rf"^paper-{v}-windows-update-(amd64|arm64)\.tar\.gz$"),
        re.compile(rf"^paper-{v}-(linux-delta-(amd64|arm64)|macos-delta-universal|windows-delta-(amd64|arm64))-from-.+\.delta$"),
    ]
    source_rules = [
        (re.compile(r"^paper_.*_(amd64|arm64)\.deb$"),
         lambda m: f"paper-{args.version}-linux-deb-{m.group(1)}.deb"),
        (re.compile(r"^paper-.*\.(x86_64|aarch64)\.rpm$"),
         lambda m: f"paper-{args.version}-linux-rpm-{m.group(1)}.rpm"),
        (re.compile(rf"^paper-{v}-linux-(x86_64|arm64)\.AppImage$"),
         lambda m: f"paper-{args.version}-linux-appimage-{m.group(1)}.AppImage"),
        (re.compile(rf"^paper-{v}-linux-(amd64|arm64)\.tar\.gz$"),
         lambda m: f"paper-{args.version}-linux-tar-{m.group(1)}.tar.gz"),
        (re.compile(rf"^paper-{v}\.dmg$"),
         lambda m: f"paper-{args.version}-macos-universal.dmg"),
        (re.compile(rf"^paper-{v}-darwin-universal\.tar\.gz$"),
         lambda m: f"paper-{args.version}-macos-universal.tar.gz"),
        (re.compile(rf"^paper-setup-{v}-(amd64|arm64)\.exe$"),
         lambda m: f"paper-{args.version}-windows-installer-{m.group(1)}.exe"),
        (re.compile(rf"^paper-{v}-windows-(amd64|arm64)\.tar\.gz$"),
         lambda m: f"paper-{args.version}-windows-update-{m.group(1)}.tar.gz"),
        (re.compile(rf"^paper-(.+)-to-{v}-linux-(amd64|arm64)\.delta$"),
         lambda m: f"paper-{args.version}-linux-delta-{m.group(2)}-from-{m.group(1)}.delta"),
        (re.compile(rf"^paper-(.+)-to-{v}-darwin-universal\.delta$"),
         lambda m: f"paper-{args.version}-macos-delta-universal-from-{m.group(1)}.delta"),
        (re.compile(rf"^paper-(.+)-to-{v}-windows-(amd64|arm64)\.delta$"),
         lambda m: f"paper-{args.version}-windows-delta-{m.group(2)}-from-{m.group(1)}.delta"),
    ]

    def normalize(name):
        if name in ("install.sh", "install.ps1"):
            return None
        if name == "SHA256SUMS" or re.match(r"^update-.*\.json$", name):
            return name
        for pat in final_patterns:
            if pat.match(name):
                return name
        for pat, fn in source_rules:
            m = pat.match(name)
            if m:
                return fn(m)
        fail(f"unknown release asset {name!r}; refusing to guess a grouped name")

    assets = get_assets(args.repo, args.release_id)
    planned = {}
    origin = {}
    deletes = []
    renames = []
    for asset in assets:
        old = asset["name"]
        new = normalize(old)
        if new is None:
            deletes.append(asset)
            continue
        if new in planned:
            fail(f"duplicate final asset {new!r} from {planned[new]!r} and {old!r}")
        planned[new] = old
        origin[new] = asset
        if new != old:
            renames.append((asset, old, new))

    for asset in deletes:
        gh("api", "--silent", "--method", "DELETE",
           f"repos/{args.repo}/releases/assets/{asset['id']}")
        print(f"deleted {asset['name']}")

    rename_map = {}
    for asset, old, new in renames:
        gh("api", "--silent", "--method", "PATCH",
           f"repos/{args.repo}/releases/assets/{asset['id']}",
           "-f", f"name={new}")
        rename_map[old] = new
        print(f"renamed {old} -> {new}")

    after = get_assets(args.repo, args.release_id)
    after_names = sorted(a["name"] for a in after)
    expected = sorted(planned.keys())
    if after_names != expected:
        fail(f"release assets after cleanup differ:\n  got: {after_names}\n  want: {expected}")
    final_set = set(expected)

    manifests_dir = pathlib.Path(args.manifests_dir)
    manifests_dir.mkdir(parents=True, exist_ok=True)
    for old in manifests_dir.glob("update-*.json"):
        old.unlink()
    manifest_names = [n for n in expected if n.startswith("update-") and n.endswith(".json")]
    if not manifest_names:
        fail("release has no update-*.json manifests")
    gh("release", "download", args.tag, "--repo", args.repo,
       "--pattern", "update-*.json", "--dir", str(manifests_dir), "--clobber")

    tag_path = f"/releases/download/{args.tag}/"

    def rewrite_url(url):
        if not isinstance(url, str) or "/" not in url:
            return url
        prefix, base = url.rsplit("/", 1)
        return f"{prefix}/{rename_map[base]}" if base in rename_map else url

    def walk_urls(value):
        if isinstance(value, dict):
            for key, item in value.items():
                if key == "url" and isinstance(item, str):
                    value[key] = rewrite_url(item)
                else:
                    walk_urls(item)
        elif isinstance(value, list):
            for item in value:
                walk_urls(item)

    def validate_urls(value, manifest):
        if isinstance(value, dict):
            for key, item in value.items():
                if key == "url" and isinstance(item, str) and tag_path in item:
                    base = item.split("?", 1)[0].rsplit("/", 1)[-1]
                    if base not in final_set:
                        fail(f"{manifest}: URL target {base!r} is not in the release")
                else:
                    validate_urls(item, manifest)
        elif isinstance(value, list):
            for item in value:
                validate_urls(item, manifest)

    for name in sorted(manifest_names):
        path = manifests_dir / name
        if not path.is_file():
            fail(f"manifest {name} was not downloaded")
        data = json.loads(path.read_text(encoding="utf-8"))
        if data.get("version") != args.version:
            fail(f"{name}: manifest version {data.get('version')!r} != {args.version!r}")
        walk_urls(data)
        validate_urls(data, name)
        path.write_text(json.dumps(data, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")

    gh("release", "upload", args.tag,
       *[str(manifests_dir / name) for name in sorted(manifest_names)],
       "--repo", args.repo, "--clobber")

    checksum_path = pathlib.Path(args.manifest_checksums)
    checksum_path.parent.mkdir(parents=True, exist_ok=True)
    lines = []
    for name in sorted(manifest_names):
        digest = hashlib.sha256((manifests_dir / name).read_bytes()).hexdigest()
        lines.append(f"{digest}  {name}")
    checksum_path.write_text("\n".join(lines) + "\n", encoding="utf-8")
    print(f"rewrote and uploaded {len(manifest_names)} update manifests")


if __name__ == "__main__":
    main()
