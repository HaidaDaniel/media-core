# Task 0155 - Bound retries and share capacity across active books

State: todo
Owner: none
Mode: mvp
Lane: worker
Type: async-worker
Scope: internal,tests
Risk: high
Parallel: true
Depends on: 0154,0143
Tags: uml,w3,p1

## Goal

Apply priority and fair per-book rotation, capacity per profile and endpoint, space floor, retry budget, backoff and next eligible time. Keep unknown in-flight work parked until reconciliation. Avoid reimplementing TA retries.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/acquisition/engine.go
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/domain-ownership.md
- docs/unified-media-library/product/automation-policies.md

## Files allowed to edit

- internal/app/automation*.go
- internal/library/attempt*.go
- internal/library/request*.go
- internal/library/policy*.go
- internal/cli/acquisition*.go
- tests/acceptance/*automation*.go
- .tasks/0155-bound-retries-and-share-capacity-across-active-books.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read internal/acquisition/engine.go at RunQueued. One unavailable worker can otherwise starve other books or retry unboundedly.
2. Apply priority and fair per-book rotation, capacity per profile and endpoint, space floor, retry budget, backoff and next eligible time. Keep unknown in-flight work parked until reconciliation. Avoid reimplementing TA retries.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. No UI edits for this boundary.

## Acceptance criteria

- Offline consumes no inference retries
- Poison request held at budget
- Healthy book advances
- Restart retains retry time
- Manual promotion does not multiply work
- Record the observed result and a negative or interrupted case for independent review.

## Correctness assumptions

- Delivery is at-least-once and a worker can stop between side effects.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access

## Required evidence

- Candidate SHA and sanitized proof for offline consumes no inference retries / poison request held at budget / healthy book advances / restart retains retry time / manual promotion does not multiply work

## Review questions

- Does the change resolve this observable gap? One unavailable worker can otherwise starve other books or retry unboundedly.

## Counterexample searches

- offline consumes no inference retries / poison request held at budget / healthy book advances / restart retains retry time / manual promotion does not multiply work

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/app ./internal/library ./internal/cli ./tests/acceptance","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Apply priority and fair per-book rotation, capacity per profile and endpoint, space floor, retry budget, backoff and next eligible time. Keep unknown in-flight work parked until reconciliation. Avoid reimplementing TA retries. Verify offline consumes no inference retries, poison request held at budget, healthy book advances, restart retains retry time, manual promotion does not multiply work. Record versions, observed outcomes and limitations.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record budget outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W3. Unified Media Library · media-core · P1 · complexity medium · lane A, Go SQLite and transactional recovery.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to internal/app/automation*.go and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
