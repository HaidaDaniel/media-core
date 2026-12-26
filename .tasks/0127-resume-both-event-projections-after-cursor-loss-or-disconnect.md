# Task 0127 - Resume both event projections after cursor loss or disconnect

State: todo
Owner: none
Mode: mvp
Lane: worker
Type: async-worker
Scope: internal,tests
Risk: high
Parallel: true
Depends on: 0126,0119
Tags: uml,w1,p0

## Goal

Add bounded MCP mode to existing tick. Spool deduped events for both consumers, checkpoint only after durable disposition. Use periodic full reconciliation and unknown-cursor recovery. Keep existing file and CLI modes.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/cli/acquisition.go
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/integration-contracts.md

## Files allowed to edit

- internal/cli/acquisition*.go
- internal/acquisition/watch*.go
- internal/acquisition/replay*.go
- internal/app/imports*.go
- internal/library/watch_links*.go
- tests/acceptance/acquire_tick_test.go
- .tasks/0127-resume-both-event-projections-after-cursor-loss-or-disconnect.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read internal/cli/acquisition.go at acquireTickEvents. A persistent cursor alone cannot detect time rollback or a lost unbound event.
2. Add bounded MCP mode to existing tick. Spool deduped events for both consumers, checkpoint only after durable disposition. Use periodic full reconciliation and unknown-cursor recovery. Keep existing file and CLI modes.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. No UI edits for this boundary.

## Acceptance criteria

- Crash between projections resumes without duplicate
- replay same ID with changed payload quarantined
- Restored watcher with valid older cursor converges
- Unbound replay waits for bind
- Record the observed result and a negative or interrupted case for independent review.

## Correctness assumptions

- Delivery is at-least-once and a worker can stop between side effects.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access

## Required evidence

- Candidate SHA and sanitized proof for crash between projections resumes without duplicate / replay same ID with changed payload quarantined / restored watcher with valid older cursor converges / unbound replay waits for bind

## Review questions

- Does the change resolve this observable gap? A persistent cursor alone cannot detect time rollback or a lost unbound event.

## Counterexample searches

- crash between projections resumes without duplicate / replay same ID with changed payload quarantined / restored watcher with valid older cursor converges / unbound replay waits for bind

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/cli ./internal/acquisition ./internal/app ./internal/library ./tests/acceptance","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Add bounded MCP mode to existing tick. Spool deduped events for both consumers, checkpoint only after durable disposition. Use periodic full reconciliation and unknown-cursor recovery. Keep existing file and CLI modes. Verify crash between projections resumes without duplicate, replay same ID with changed payload quarantined, restored watcher with valid older cursor converges, unbound replay waits for bind. Record versions, observed outcomes and limitations.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record replay outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W1. Unified Media Library · media-core · P0 · complexity complex · lane A, Go SQLite and transactional recovery.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to internal/cli/acquisition*.go and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
