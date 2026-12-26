# Task 0115 - Verify paired recovery on a completely empty destination

State: doing
Owner: codex-uml-mc-w1
Mode: mvp
Lane: implementation
Type: feature
Scope: docs,internal,tests
Risk: high
Parallel: true
Depends on: 0114
Tags: uml,w1,p0

## Goal

Stage paired restore to a fresh volume, reject wrong schema or hashes and check Reconcile before offering a cutover. Keep the old pair untouched and dispatch disabled. Preserve catalog-only compatibility.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/app/library_api_test.go
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/integration-contracts.md

## Files allowed to edit

- internal/backup/content*.go
- internal/backup/restore*.go
- internal/app/restore*.go
- internal/cli/restore*.go
- tests/acceptance/*restore*.go
- docs/engineering/backup-restore.md
- .tasks/0115-verify-paired-recovery-on-a-completely-empty-destination.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read internal/app/library_api_test.go at TestLibraryAPIStateSurvivesBackupRestore. The old restore test reuses the original root.
2. Stage paired restore to a fresh volume, reject wrong schema or hashes and check Reconcile before offering a cutover. Keep the old pair untouched and dispatch disabled. Preserve catalog-only compatibility.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. No UI edits for this boundary.

## Acceptance criteria

- Restore without original disk reads old and current bytes plus notes and edits
- Missing or tampered blob aborts before switch
- Interrupted retry sees one consistent pair
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access

## Required evidence

- Candidate SHA and sanitized proof for restore without original disk reads old and current bytes plus notes and edits / missing or tampered blob aborts before switch / interrupted retry sees one consistent pair

## Review questions

- Does the change resolve this observable gap? The old restore test reuses the original root.

## Counterexample searches

- restore without original disk reads old and current bytes plus notes and edits / missing or tampered blob aborts before switch / interrupted retry sees one consistent pair

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/backup ./internal/app ./internal/cli ./tests/acceptance","evidenceRef":"docs/engineering/backup-restore.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Stage paired restore to a fresh volume, reject wrong schema or hashes and check Reconcile before offering a cutover. Keep the old pair untouched and dispatch disabled. Preserve catalog-only compatibility. Verify restore without original disk reads old and current bytes plus notes and edits, missing or tampered blob aborts before switch, interrupted retry sees one consistent pair. Record versions, observed outcomes and limitations.","evidenceRef":"docs/engineering/backup-restore.md"}`

## Documentation updates

- Record restore outcomes, command results, versions and outstanding limitations in docs/engineering/backup-restore.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W1. Unified Media Library · media-core · P0 · complexity complex · lane I, Linux systemd and recovery.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to internal/backup/content*.go and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
