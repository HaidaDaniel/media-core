# Task 0093 - Package maintained Narou downloader locally with reproducible artifacts

State: done
Owner: opencode-media-core-pack-20261202
Mode: mvp
Lane: implementation
Scope: packaging,docs,tests
Risk: medium
Parallel: true
Depends on: 0091
Tags: m3,packaging,downloader

## Goal

Create local, reproducible packaging for the maintained narou-text-downloader fork at /home/nodecall/projects/personal/narou-text-downloader (commit fe03821, protocol v1, tests): bundle the built dist/ and the locked node_modules closure into a gitignored local artifact directory with a version/commit manifest and SHA-256 sums, and document the absolute MEDIA_CORE_NAROU_DOWNLOADER and MEDIA_CORE_NODE examples. Public fork, license, credentials and NAS installation remain explicit operator decisions; no secrets are stored or committed.

## Context files

- AGENTS.md
- docs/engineering/configuration.md
- docs/engineering/content-library.md
- docs/progress.md
- .tasks/0091-remediate-m3-residual-risks.md

## Files allowed to edit

- scripts/package-narou-downloader.sh
- scripts/check-narou-downloader-package.sh
- tests/packaging/narou_downloader_package_test.go
- docs/engineering/downloader-packaging.md
- docs/progress.md
- .tasks/0093-package-downloader-locally.md

## Files forbidden to edit

- cmd/**
- internal/**
- web/**
- deploy/**
- go.mod
- go.sum
- .github/workflows/**
- release/**
- docs/proposals/**
- docs/architecture.md

## Steps

1. Read the external repository at /home/nodecall/projects/personal/narou-text-downloader (commit fe03821) without modifying it; confirm the protocol-v1 entry point, the lockfile and the test suite location.
2. Write scripts/package-narou-downloader.sh: verify the pinned commit, run the downloader's own build and tests, bundle dist/ plus the locked node_modules closure into a gitignored local artifact directory outside the repository tree, and write a manifest with version, commit, build time and per-file SHA-256 sums.
3. Write scripts/check-narou-downloader-package.sh: re-verify the artifact directory against the manifest (complete file set, matching SHA-256 sums, no extra files) and fail on any mismatch.
4. Add tests/packaging/narou_downloader_package_test.go: a Go test that runs the check script against a staged fixture package, verifies the manifest checksums, and performs a media-core config acceptance check that MEDIA_CORE_NAROU_DOWNLOADER resolves to the staged script path (absolute, regular, non-symlink) with MEDIA_CORE_NODE set.
5. Write docs/engineering/downloader-packaging.md: the pinned commit, the packaging and check workflow, the absolute MEDIA_CORE_NAROU_DOWNLOADER and MEDIA_CORE_NODE examples, the gitignored artifact location, and the statement that public fork, license, credentials and NAS installation remain operator decisions.
6. Ensure the artifact directory is gitignored and that no secret, credential or upstream remote URL is written into any committed file.

## Acceptance criteria

- scripts/package-narou-downloader.sh builds and tests the pinned fork (commit fe03821) and produces a gitignored local artifact with dist/, the locked node_modules closure, a version/commit manifest and SHA-256 sums.
- scripts/check-narou-downloader-package.sh verifies the artifact against the manifest and fails on any missing, extra or mismatched file.
- The Go packaging test runs the check against a staged fixture and passes a media-core config acceptance check against the staged script path.
- docs/engineering/downloader-packaging.md documents the workflow, the env examples and the operator-decision boundary (fork, license, credentials, NAS).
- The external downloader repository is not modified; no secrets are committed.

## Invariants

- The external repository is read-only input; its commit is pinned in the manifest, never patched here.
- Artifacts live in a gitignored local directory; the repo stores only scripts, the test and the doc.
- The downloader remains operator configuration for media-core; no request path accepts it.
- No secret, credential or token is written anywhere.

## Review questions

- Does the check script catch a tampered, missing or extra artifact file?
- Is the pinned commit verified before packaging, so a drifted checkout cannot be packaged silently?
- Do the documented env examples match the existing config validation (absolute script, node or absolute path)?
- Is the artifact directory actually gitignored?
- Did the external repository change?

## Counterexample searches

- Corrupt one artifact file and run the check script; assert failure.
- Remove a manifest entry or add an extra file; assert failure.
- Point MEDIA_CORE_NAROU_DOWNLOADER at a symlink or relative path; assert config rejection.
- Run the package script against a different commit; assert the pin check fails.

## Verification

- `{"id":"bash-syntax","type":"automated","required":true,"environment":"local","profile":"report","command":"bash -n scripts/package-narou-downloader.sh && bash -n scripts/check-narou-downloader-package.sh"}`
- `{"id":"packaging-test","type":"automated","required":true,"environment":"local","profile":"report","command":"go test ./tests/packaging/... -run Narou -race"}`
- `{"id":"go-build","type":"automated","required":true,"environment":"local","profile":"report","command":"go build ./... && go vet ./..."}`
- `{"id":"planning","type":"automated","required":true,"environment":"local","profile":"report","command":"python3 scripts/check-planning.py"}`

## Documentation updates

- docs/engineering/downloader-packaging.md: new packaging workflow, manifest and checksum rules, env examples, operator-decision boundary.
- docs/progress.md: record evidence when the task changes lifecycle.

## Notes

- Milestone: M3. Local packaging only; no NAS installation, no fork publication, no license decision.
- Candidate 1e824d2c3fd6566c6fb348084aca72beae9da76f: all required checks passed; independent review passed. See .agentic/evidence.jsonl for candidate-bound evidence.
- The external repository at /home/nodecall/projects/personal/narou-text-downloader is read-only for this task.
