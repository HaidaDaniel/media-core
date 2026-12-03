#!/usr/bin/env bash
# Build a local, reproducible package of the maintained narou-text-downloader
# checkout. This script never publishes, pushes, installs system-wide or
# contacts the network beyond optional npm ci with an existing lockfile.
set -euo pipefail

usage() {
  echo "usage: $0 --source <checkout> --out <directory> [--no-install]" >&2
  exit 2
}

source_dir=""
out_dir=""
no_install=0
while [ "$#" -gt 0 ]; do
  case "$1" in
    --source)
      [ "$#" -ge 2 ] || usage
      source_dir="$2"; shift 2 ;;
    --out)
      [ "$#" -ge 2 ] || usage
      out_dir="$2"; shift 2 ;;
    --no-install)
      no_install=1; shift ;;
    *)
      usage ;;
  esac
done
[ -n "$source_dir" ] || usage
[ -n "$out_dir" ] || usage

source_dir="$(cd "$source_dir" && pwd -P)"
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
case "$out_dir" in
  "$root"/tmp/apk/*) ;;
  *)
    echo "output must be inside the repository's gitignored tmp/apk/ directory" >&2
    exit 2 ;;
esac

if [ -L "$source_dir" ] || [ ! -d "$source_dir" ]; then
  echo "source must be a real directory: $source_dir" >&2
  exit 1
fi
for required in package.json package-lock.json src tsconfig.json; do
  if [ ! -e "$source_dir/$required" ]; then
    echo "missing source file: $required" >&2
    exit 1
  fi
done

commit="$(git -C "$source_dir" rev-parse HEAD)"
if [ -n "$(git -C "$source_dir" status --porcelain)" ]; then
  echo "source checkout is dirty; commit or stash changes before packaging" >&2
  exit 1
fi
if [ "$no_install" -eq 0 ] && [ ! -d "$source_dir/node_modules" ]; then
  (cd "$source_dir" && npm ci --ignore-scripts)
fi
(cd "$source_dir" && npm test >/dev/null)
(cd "$source_dir" && npm run build >/dev/null)

stage="$out_dir/.stage"
rm -rf "$stage"
mkdir -p "$stage/dist" "$stage/node_modules"
cp -R "$source_dir/dist/." "$stage/dist/"
cp -R "$source_dir/node_modules/." "$stage/node_modules/"
cp "$source_dir/package.json" "$source_dir/package-lock.json" "$stage/"

version="$(node -p "require('$stage/package.json').version")"
{
  printf 'package=media-core-narou-downloader-local\n'
  printf 'version=%s\n' "$version"
  printf 'source_commit=%s\n' "$commit"
  printf 'built_at=%s\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)"
  printf 'entry=dist/index.js\n'
} > "$stage/PACKAGE.info"

(
  cd "$stage"
  find . -type f -not -name SHA256SUMS -print0 | sort -z | xargs -0 sha256sum > SHA256SUMS
)
rm -rf "$out_dir/current"
mv "$stage" "$out_dir/current"
echo "packaged $version at $commit into $out_dir/current"
