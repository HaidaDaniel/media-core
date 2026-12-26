# Task 0143 - Reconcile monotone worker progress and interruption states

State: todo
Owner: none
Mode: mvp
Lane: implementation
Type: feature
Scope: internal,tests
Risk: high
Parallel: true
Depends on: 0141
Tags: uml,w2,p0

## Goal

Accept generation and sequence checked heartbeat, per-key states and bounded redacted diagnostics. Deliver pause and resume intent only when supported. Separate withdrawn from cancelled. Recover via lookup before retrying.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/httpapi/library_api.go
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/integration-contracts.md

## Files allowed to edit

- internal/app/translation_status*.go
- internal/httpapi/translation_worker*.go
- internal/library/request*.go
- internal/library/attempt*.go
- tests/contracts/translation*_test.go
- .tasks/0143-reconcile-monotone-worker-progress-and-interruption-states.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read internal/httpapi/library_api.go at requireAPIKey. Users cannot distinguish an offline endpoint from an incomplete run.
2. Accept generation and sequence checked heartbeat, per-key states and bounded redacted diagnostics. Deliver pause and resume intent only when supported. Separate withdrawn from cancelled. Recover via lookup before retrying.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. No UI edits for this boundary.

## Acceptance criteria

- Bind every worker operation to a restoration epoch independent of the restored DB. Reject replay across epochs even with identical generation and key. Honor TA sample approval when required. Show waiting and rejection. Bind explicit approval to snapshot and profile digest. Drift invalidates approval. Disable whole-book launch without support and never continue on timeout.
- Older message ignored
- Partial keys retained
- Late result after withdraw cannot publish
- Offline worker does not spawn another run
- Unsupported cancel explicit
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access; no pipeline internals or automatic dispatch

## Required evidence

- Candidate SHA and sanitized proof for older message ignored / partial keys retained / late result after withdraw cannot publish / offline worker does not spawn another run / unsupported cancel explicit

## Review questions

- Does the change resolve this observable gap? Users cannot distinguish an offline endpoint from an incomplete run.

## Counterexample searches

- older message ignored / partial keys retained / late result after withdraw cannot publish / offline worker does not spawn another run / unsupported cancel explicit

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/app ./internal/httpapi ./internal/library ./tests/contracts","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Accept generation and sequence checked heartbeat, per-key states and bounded redacted diagnostics. Deliver pause and resume intent only when supported. Separate withdrawn from cancelled. Recover via lookup before retrying. Verify older message ignored, partial keys retained, late result after withdraw cannot publish, offline worker does not spawn another run, unsupported cancel explicit. Record versions, observed outcomes and limitations.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record observe outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W2-A. Unified Media Library · media-core · P0 · complexity medium · lane B, Go HTTP and session contracts.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to internal/app/translation_status*.go and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
