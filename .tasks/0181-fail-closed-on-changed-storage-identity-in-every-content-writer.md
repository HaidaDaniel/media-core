# Task 0181 - Fail closed on changed storage identity in every content writer

State: review
Owner: codex-uml-resume
Mode: mvp
Lane: implementation
Type: feature
Scope: internal,tests,docs
Risk: high
Parallel: true
Depends on: 0113,0114
Tags: uml,w1,p0

## Goal

Add an opt-in expected root and volume identity guard before ensureLayout and at writes under the configured root including CLI, MCP and HTTP. Fail safely across replacement and remount. Keep unconfigured catalog use available. Inject identity in temporary tests.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/library/path.go
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/integration-contracts.md

## Files allowed to edit

- internal/library/acquisition.go
- internal/library/import_external.go
- internal/library/summaries_reader.go
- internal/acquisition/engine.go
- internal/acquisition/manifest.go
- internal/acquisition/mount_test.go
- internal/app/mutation.go
- internal/app/reader.go
- internal/backup/archive.go
- internal/cli/backup.go
- internal/library/translations.go
- internal/library/job_staging.go
- internal/library/acquisition_helpers.go
- internal/library/inbox.go
- docs/engineering/configuration.md
- internal/app/backup*.go
- internal/backup/content*.go
- internal/library/path*.go
- internal/library/store*.go
- internal/library/mount*.go
- internal/config/config*.go
- internal/runtime/runtime*.go
- internal/app/library_api*.go
- internal/cli/library*.go
- internal/cli/acquisition*.go
- tests/acceptance/library*_test.go
- .tasks/0181-fail-closed-on-changed-storage-identity-in-every-content-writer.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read internal/library/path.go at ensureLayout. Unit conditions alone cannot prevent direct CLI or a running service from recreating a directory on the wrong volume.
2. Add an opt-in expected root and volume identity guard before ensureLayout and at writes under the configured root including CLI, MCP and HTTP. Fail safely across replacement and remount. Keep unconfigured catalog use available. Inject identity in temporary tests.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. No UI edits for this boundary.

## Acceptance criteria

- Pin the verified root across operations. Inject replacement during quarantine, staging, blob writes, translation manifest update and backup. Prove no fallback writes even through a cached service.
- Missing before start never calls mkdir on the parent disk
- Changed mount after start prevents publication and backup
- Reader reports unavailable without initialization
- Unconfigured local tests unaffected
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access

## Required evidence

- Candidate SHA and sanitized proof for missing before start never calls mkdir on the parent disk / changed mount after start prevents publication and backup / reader reports unavailable without initialization / unconfigured local tests unaffected

## Review questions

- Does the change resolve this observable gap? Unit conditions alone cannot prevent direct CLI or a running service from recreating a directory on the wrong volume.

## Counterexample searches

- missing before start never calls mkdir on the parent disk / changed mount after start prevents publication and backup / reader reports unavailable without initialization / unconfigured local tests unaffected

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/library ./internal/config ./internal/runtime ./internal/app ./internal/cli ./tests/acceptance ./internal/backup ./internal/acquisition","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Add an opt-in expected root and volume identity guard before ensureLayout and at writes under the configured root including CLI, MCP and HTTP. Fail safely across replacement and remount. Keep unconfigured catalog use available. Inject identity in temporary tests. Verify missing before start never calls mkdir on the parent disk, changed mount after start prevents publication and backup, reader reports unavailable without initialization, unconfigured local tests unaffected. Record versions, observed outcomes and limitations.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record mount outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W1. Unified Media Library · media-core · P0 · complexity medium · lane A, Go SQLite and transactional recovery.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to internal/library/path*.go and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
