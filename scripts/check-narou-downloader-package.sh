#!/usr/bin/env bash
# Validate an existing locally packaged narou-text-downloader artifact without
# rebuilding it. Read-only; no network, no installation, no publication.
set -euo pipefail

usage() {
  echo "usage: $0 <package-directory>" >&2
  exit 2
}
[ "$#" -eq 1 ] || usage
dir="$(cd "$1" && pwd -P)"
for required in PACKAGE.info SHA256SUMS dist/index.js package.json package-lock.json node_modules; do
  if [ ! -e "$dir/$required" ]; then
    echo "package is missing $required" >&2
    exit 1
  fi
done
if [ -L "$dir/dist/index.js" ]; then
  echo "entry must not be a symlink" >&2
  exit 1
fi
grep -q '^package=media-core-narou-downloader-local$' "$dir/PACKAGE.info"
grep -q '^source_commit=[0-9a-f]\{40\}$' "$dir/PACKAGE.info"
grep -q '^entry=dist/index.js$' "$dir/PACKAGE.info"
(
  cd "$dir"
  sha256sum -c SHA256SUMS >/dev/null
)
echo "package ok: $dir"
