# Release preparation commands

Status: commands are VERIFIED from each repository's files as of 2026-12-01. Run in the
repository root unless noted. Do not commit generated `release/` artifacts (git-ignored).

## media-core (M0 release with dark UI + artwork)

```sh
pnpm install --frozen-lockfile
pnpm --dir web install --frozen-lockfile

go build ./...
go vet ./...
go test ./...
go test -race ./...

pnpm --dir web exec tsc --noEmit
pnpm --dir web exec vitest run
pnpm --dir web exec playwright install --with-deps chromium
pnpm --dir web exec playwright test

python3 scripts/check-planning.py

# Build both architectures + embedded web assets + ELF identity checks
bash scripts/build-release.sh
```

After `build-release.sh`, regenerate/verify the local checksum manifest (the current checked-in
`release/SHA256SUMS` is STALE and does not match the binaries — VERIFIED):

```sh
(cd release && sha256sum media-core-linux-amd64 media-core-linux-arm64 > SHA256SUMS)
(cd release && sha256sum -c SHA256SUMS)
```

Cut the release via the existing tag-triggered gate (`.github/workflows/release-gate.yml`):

```sh
git tag v0.x.y            # from the reviewed main commit
git push origin v0.x.y
```

The gate runs full verification, builds both artifacts, checks embedded version/commit identity,
and publishes assets. Only the gate-produced artifacts + `SHA256SUMS` should be distributed.

## release-watcher

```sh
# Full pre-push verification (gofmt, secrets, go test, go vet, go build, apk lint)
scripts/verify-push.sh
# With race detector:
scripts/verify-push.sh --race

# Fast pre-commit check
scripts/verify-fast.sh
```

Optional live Narō smoke (opt-in, network):
```sh
RELEASE_WATCHER_LIVE_NARO=1 go test ./tests/e2e -run TestLiveNaroBaselineSmoke -v
```

No hosted CI; local Lefthook + verify scripts are the verification path.

## translator-agent

```sh
# Test + lint per pyproject.toml (dev extras)
pytest
ruff check src tests
# Focused (example):
pytest tests -k "source_import or narou"
```

Build/install for local DEV use (never a NAS runtime dependency):
```sh
pip install -e '.[dev,web]'
novel --help
```

## narou-text-downloader

```sh
npm install
npm run build          # tsc -p .
node dist/index.js episode --url https://ncode.syosetu.com/<ncode>/1/ --range 1-5 --out <dir>
```

No tests exist today (VERIFIED). NAROU-0001 must add unit + fixture-HTTP tests before release.
No APK/release tag exists; packaging is NAROU-0002.

## Cross-repository release order (PROPOSED)

1. MC-0090: clean media-core release (independent).
2. MC-0083..0088 + RW-0029 + NAROU-0001 + TA-0553/0554 land behind the accepted contract.
3. MC-0089 cross-repo acceptance green.
4. Tag/publish per-repo versions; record commit SHAs and artifact hashes.
5. MC-0091/NAROU-0002 packaging and runbook; NAS execution is a separate manual step.

## Guardrails

- Never `git add -A` or absorb unrelated dirty state; stage only task-attributable files.
- Never amend/rebase/squash a candidate commit bound to review/verification evidence.
- Never claim NAS deployment or verification from these commands; they are build/test only.
- Report commit SHA(s) and artifact hashes in the handoff.
