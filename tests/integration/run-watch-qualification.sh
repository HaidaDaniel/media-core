#!/usr/bin/env bash
# Opt-in W1 qualification. Build only the two explicit source candidates.
set -euo pipefail
umask 077
fail() { printf 'W1 qualification failed: %s\n' "$*" >&2; exit 1; }
[[ $# == 3 || $# == 4 ]] || fail "usage: bash tests/integration/run-watch-qualification.sh /path/to/release-watcher MC_SHA RW_SHA [NAROU_ARCHIVE]"
if [[ $# == 4 ]]; then
  [[ $4 == /* && -f $4 && ! -L $4 ]] || fail "absolute Narou package archive required"
fi
[[ $2 =~ ^[0-9a-f]{40}$ && $3 =~ ^[0-9a-f]{40}$ ]] || fail "exact Media Core and Release Watcher SHAs required"
[[ $1 == /* && -f "$1/go.mod" && -d "$1/cmd/release-watcher" ]] || fail "Release Watcher checkout required"
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd -P)"
watcher="$(cd "$1" && pwd -P)"
cd "$root"
for tool in node pnpm git go mktemp; do command -v "$tool" >/dev/null || fail "missing $tool"; done
for key in "${!W1_@}" "${!MEDIA_CORE_@}" "${!RELEASE_WATCHER_@}" "${!QUALIFY_@}" "${!NOVEL_HARNESS_@}"; do
  [[ -z "$key" ]] || unset "$key"
done
unset INTEGRATION_REAL_NAROU GIT_DIR GIT_INDEX_FILE GIT_WORK_TREE GIT_COMMON_DIR GOFLAGS
export GOPROXY=off GOWORK=off
verify_inputs() {
  local changed
  [[ "$(git rev-parse HEAD)" == "$1" ]] || fail "Media Core SHA mismatch"
  [[ "$(git -C "$watcher" rev-parse HEAD)" == "$2" ]] || fail "Release Watcher SHA mismatch"
  changed="$(git status --porcelain --untracked-files=all -- cmd internal go.mod go.sum web/src web/public web/index.html web/vite.config.ts web/package.json web/pnpm-lock.yaml web/e2e/watchProcesses.ts web/e2e/watchQualification*.ts tests/integration/run-watch-qualification.sh tests/integration/fakenaro tests/integration/qualification/protocol-candidate.mjs tests/integration/qualification/loopback-narou.mjs scripts/check-narou-downloader-package.sh)"
  [[ -z "$changed" ]] || fail "dirty Media Core build inputs"
  changed="$(git -C "$watcher" status --porcelain --untracked-files=all -- cmd internal migrations go.mod go.sum)"
  [[ -z "$changed" ]] || fail "dirty Release Watcher build inputs"
}
verify_inputs "$2" "$3"
# Older candidates without the fixture endpoint overrides must never run.
for key in RELEASE_WATCHER_NARO_API_BASE RELEASE_WATCHER_NARO_CATALOG_BASE; do
  git -C "$watcher" grep -q -F "$key" "$3" -- internal/config/config.go || fail "missing loopback override $key"
done
node -e 'require("node:sqlite")' || fail "Node with node:sqlite required to interrupt the disposable database"
fixture="$root/tests/integration/qualification/protocol-candidate.mjs"
[[ -f "$fixture" ]] || fail "missing fixture downloader"

mkdir -p "$root/tmp/apk"
session="$(mktemp -d "$root/tmp/apk/watch-qualification.XXXXXXXX")"
mkdir -p "$session/bin" "$session/evidence"
printf 'W1 scratch %s\n' "$session"
export W1_SESSION="$session" W1_CORE_SHA="$2" W1_WATCHER_SHA="$3"
export W1_CORE="$session/bin/media-core" W1_WATCHER="$session/bin/release-watcher"
export W1_PROVIDER="$session/bin/fakenaro" W1_DOWNLOADER="$fixture"
if [[ $# == 4 ]]; then
  # Only the reviewed Linux x86-64 transfer. Never execute a replacement
  # package based solely on its self-reported commit or adjacent checksum.
  transfer="$session/transfer"
  mkdir "$transfer"
  trap 'rm -rf -- "$transfer"' EXIT
  [[ "$(stat -c %s -- "$4")" == 80088813 ]] || fail "unexpected Narou package size"
  cp -- "$4" "$transfer/package.tar.gz"
  export W1_ARCHIVE_SHA=de5372e83fb417f618605b974875a5dee0f30953bc99bc645693c88cab106c2d
  [[ "$(sha256sum < "$transfer/package.tar.gz" | cut -d " " -f1)" == "$W1_ARCHIVE_SHA" ]] || fail "unexpected Narou package digest"
  env -u TAR_OPTIONS tar -xzf "$transfer/package.tar.gz" --no-same-owner -C "$transfer"
  pkg="$transfer/narou-text-downloader-fe03821"
  bash scripts/check-narou-downloader-package.sh "$pkg"
  [[ -x "$pkg/bin/node" && "$(env -i "$pkg/bin/node" --version)" == v26.15.0 ]] || fail "missing bundled Node"
  export W1_DOWNLOADER="$transfer/loopback-narou.mjs"
  cp tests/integration/qualification/loopback-narou.mjs "$W1_DOWNLOADER"
fi

# The overlay embeds this build without overwriting a tracked dist file.
pnpm --dir web exec vite build --outDir "$session/dist"
node --input-type=module <<'NODE'
import path from "node:path";
import { readdirSync, writeFileSync } from "node:fs";
const root = process.env.W1_SESSION;
const dist = path.join(root, "dist");
const Replace = {};
for (const file of readdirSync(dist, { recursive: true, withFileTypes: true })) {
  if (!file.isFile()) continue;
  const absolute = path.join(file.parentPath, file.name);
  Replace[path.resolve("internal/webassets/dist", path.relative(dist, absolute))] = absolute;
}
if (!Replace[path.resolve("internal/webassets/dist/index.html")]) throw Error("missing SPA");
writeFileSync(path.join(root, "overlay.json"), JSON.stringify({ Replace }));
NODE
go build -mod=readonly -overlay="$session/overlay.json" -o "$W1_CORE" ./cmd/media-core
go build -mod=readonly -o "$W1_PROVIDER" ./tests/integration/fakenaro
go -C "$watcher" build -mod=readonly -o "$W1_WATCHER" ./cmd/release-watcher
for binary in "$W1_CORE" "$W1_PROVIDER" "$W1_WATCHER"; do
  [[ -x "$binary" ]] || fail "missing binary $binary"
done
verify_inputs "$2" "$3"
pnpm --dir web exec playwright test --config=e2e/watchQualification.config.ts
verify_inputs "$2" "$3"
[[ -s "$session/evidence/summary.json" ]] || fail "no completed W1 evidence"
printf 'W1 offline qualification passed. Evidence %s/evidence\n' "$session"
