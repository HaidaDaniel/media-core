# Task 0119 - Respect manual policy and a single acquisition budget per tick

State: review
Owner: codex-uml-mc-w1
Mode: mvp
Lane: bugfix
Type: bugfix
Scope: internal,tests
Risk: high
Parallel: true
Depends on: 0092,0118
Tags: uml,w1,p0

## Goal

Separate sync planning from draining in tick. Re-read mode at claim. Only explicit user jobs and eligible automatic work count against one limit. Skip blocked sources without starving others. Preserve explicit CLI run semantics.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/cli/acquisition.go
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/integration-contracts.md
- internal/library/store.go
- internal/library/acquisition.go
- internal/acquisition/engine.go

## Files allowed to edit

- internal/library/store.go
- internal/library/acquisition*.go
- internal/cli/acquisition*.go
- internal/acquisition/watch*.go
- internal/acquisition/engine*.go
- internal/library/downloads*.go
- tests/acceptance/acquire_tick_test.go
- .tasks/0119-respect-manual-policy-and-a-single-acquisition-budget-per-tick.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read internal/cli/acquisition.go at acquireTick. Manual sync may queue an event job which generic RunQueued then executes.
2. Separate sync planning from draining in tick. Re-read mode at claim. Only explicit user jobs and eligible automatic work count against one limit. Skip blocked sources without starving others. Preserve explicit CLI run semantics.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. No UI edits for this boundary.

## Acceptance criteria

- Recheck policy and fencing on claim and at publication. Hold queued work after pause or permission revocation. Reconcile a crash after publication and before FinishAcquisitionRun without a second download.
- Manual event remains idle through two ticks
- Explicit manual action works once
- Limit one includes inline events
- Failing first source leaves next eligible on subsequent tick
- Record the observed result and a negative or interrupted case for independent review.

## Correctness assumptions

- A reproducer or captured failing observation is usually available but not universally deterministic or economical.
- A plausible hypothesis and a successful patch alone do not establish root cause.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access

## Required evidence

- Candidate SHA and sanitized proof for manual event remains idle through two ticks / explicit manual action works once / limit one includes inline events / failing first source leaves next eligible on subsequent tick

## Review questions

- Does the change resolve this observable gap? Manual sync may queue an event job which generic RunQueued then executes.

## Counterexample searches

- manual event remains idle through two ticks / explicit manual action works once / limit one includes inline events / failing first source leaves next eligible on subsequent tick

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/acquisition ./internal/cli ./internal/library ./tests/acceptance","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Separate sync planning from draining in tick. Re-read mode at claim. Only explicit user jobs and eligible automatic work count against one limit. Skip blocked sources without starving others. Preserve explicit CLI run semantics. Verify manual event remains idle through two ticks, explicit manual action works once, limit one includes inline events, failing first source leaves next eligible on subsequent tick. Record versions, observed outcomes and limitations.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record manual outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Execution clarification before claim. PublishRevision returns before PostCASGuard when a digest was already stored or a concurrent CAS picked the same digest. The acquisition lease, policy and completion receipt must be checked and written in the same transaction for all guarded paths. Preserve ordinary unguarded publication behavior and immutable history.
- Milestone: W1. Unified Media Library · media-core · P0 · complexity medium · lane A, Go SQLite and transactional recovery.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to internal/cli/acquisition*.go and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
