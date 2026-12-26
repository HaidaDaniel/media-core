# Task 0114 - Capture a coherent library root beside the database archive

State: review
Owner: codex-uml-mc-w1
Mode: mvp
Lane: implementation
Type: feature
Scope: docs,internal,tests
Risk: high
Parallel: true
Depends on: 0086
Tags: uml,w1,p0

## Goal

Add opt-in offline paired snapshot manifest using a quiesced maintenance window. Pin table references, historical originals, translation blobs and manifests, inbox and manual edits, separately protected operator files. Detect capacity and concurrent drift before marking complete.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/app/backup.go
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/integration-contracts.md

## Files allowed to edit

- internal/backup/content*.go
- internal/backup/archive*.go
- internal/app/backup*.go
- internal/cli/backup*.go
- tests/acceptance/backup*.go
- docs/engineering/backup-restore.md
- .tasks/0114-capture-a-coherent-library-root-beside-the-database-archive.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read internal/app/backup.go at CreateBackup. The current DB and artwork archive cannot reconstruct an absent content tree.
2. Add opt-in offline paired snapshot manifest using a quiesced maintenance window. Pin table references, historical originals, translation blobs and manifests, inbox and manual edits, separately protected operator files. Detect capacity and concurrent drift before marking complete.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. No UI edits for this boundary.

## Acceptance criteria

- Two historical revisions and a user correction survive copy
- Missing blob and interrupted copy never marked complete
- Catalog only archive unchanged
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access

## Required evidence

- Candidate SHA and sanitized proof for two historical revisions and a user correction survive copy / missing blob and interrupted copy never marked complete / catalog only archive unchanged

## Review questions

- Does the change resolve this observable gap? The current DB and artwork archive cannot reconstruct an absent content tree.

## Counterexample searches

- two historical revisions and a user correction survive copy / missing blob and interrupted copy never marked complete / catalog only archive unchanged

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/backup ./internal/app ./internal/cli ./tests/acceptance","evidenceRef":"docs/engineering/backup-restore.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Add opt-in offline paired snapshot manifest using a quiesced maintenance window. Pin table references, historical originals, translation blobs and manifests, inbox and manual edits, separately protected operator files. Detect capacity and concurrent drift before marking complete. Verify two historical revisions and a user correction survive copy, missing blob and interrupted copy never marked complete, catalog only archive unchanged. Record versions, observed outcomes and limitations.","evidenceRef":"docs/engineering/backup-restore.md"}`

## Documentation updates

- Record backup outcomes, command results, versions and outstanding limitations in docs/engineering/backup-restore.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W1. Unified Media Library · media-core · P0 · complexity complex · lane I, Linux systemd and recovery.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to internal/backup/content*.go and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
