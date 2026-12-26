# Task 0154 - Reconcile download and translation demand in bounded ticks

State: todo
Owner: none
Mode: mvp
Lane: implementation
Type: feature
Scope: internal,tests
Risk: high
Parallel: true
Depends on: 0152,0153,0127,0129,0164
Tags: uml,w3,p1

## Goal

Make one dry-run-capable planning pass over bindings. Honor storage only, watch, acquisition, manual, new, missing, read ahead and pause. Commit if revision, order and policy still match. Use existing requests and fencing. No resident loop.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/cli/acquisition.go
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/domain-ownership.md
- docs/unified-media-library/product/automation-policies.md

## Files allowed to edit

- internal/cli/acquisition*.go
- internal/app/automation*.go
- internal/library/policy*.go
- internal/library/request*.go
- internal/library/automation*.go
- tests/acceptance/acquire_tick_test.go
- .tasks/0154-reconcile-download-and-translation-demand-in-bounded-ticks.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read internal/cli/acquisition.go at acquireTick. Current tick handles acquisition only and lacks policy watermarks.
2. Make one dry-run-capable planning pass over bindings. Honor storage only, watch, acquisition, manual, new, missing, read ahead and pause. Commit if revision, order and policy still match. Use existing requests and fencing. No resident loop.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. No UI edits for this boundary.

## Acceptance criteria

- New ignores pre-enable backlog
- Missing targets exact holes
- Manual and automatic race yields one active intent
- Paused books drain nothing
- Restart after checkpoint converges
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access

## Required evidence

- Candidate SHA and sanitized proof for new ignores pre-enable backlog / missing targets exact holes / manual and automatic race yields one active intent / paused books drain nothing / restart after checkpoint converges

## Review questions

- Does the change resolve this observable gap? Current tick handles acquisition only and lacks policy watermarks.

## Counterexample searches

- new ignores pre-enable backlog / missing targets exact holes / manual and automatic race yields one active intent / paused books drain nothing / restart after checkpoint converges

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/app ./internal/cli ./internal/library ./tests/acceptance","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Make one dry-run-capable planning pass over bindings. Honor storage only, watch, acquisition, manual, new, missing, read ahead and pause. Commit if revision, order and policy still match. Use existing requests and fencing. No resident loop. Verify new ignores pre-enable backlog, missing targets exact holes, manual and automatic race yields one active intent, paused books drain nothing, restart after checkpoint converges. Record versions, observed outcomes and limitations.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record plan outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W3. Unified Media Library · media-core · P1 · complexity complex · lane A, Go SQLite and transactional recovery.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to internal/cli/acquisition*.go and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
