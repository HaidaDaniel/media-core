# Task 0142 - Accept attributed chapter results with repeatable receipts

State: todo
Owner: none
Mode: mvp
Lane: implementation
Type: feature
Scope: internal,tests
Risk: high
Parallel: true
Depends on: 0141,0137
Tags: uml,w2,p0

## Goal

Validate active attempt, run, profile, source revision and membership, UTF-8 bytes and length and both hashes. Persist attributed draft with provenance, quality and durable receipt through existing library services. Reject superseded work transactionally.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/app/library_api.go
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/integration-contracts.md

## Files allowed to edit

- internal/app/translation_result*.go
- internal/httpapi/translation_worker*.go
- internal/library/receipt*.go
- internal/library/request*.go
- internal/library/translations*.go
- tests/contracts/translation*_test.go
- .tasks/0142-accept-attributed-chapter-results-with-repeatable-receipts.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read internal/app/library_api.go at PutLibraryTranslationChapter. The machine PUT lacks the external request binding and repeated-delivery receipt.
2. Validate active attempt, run, profile, source revision and membership, UTF-8 bytes and length and both hashes. Persist attributed draft with provenance, quality and durable receipt through existing library services. Reject superseded work transactionally.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. No UI edits for this boundary.

## Acceptance criteria

- Bind every worker operation to a restoration epoch independent of the restored DB. Reject replay across epochs even with identical generation and key.
- Lost acknowledgement replays one receipt
- Changed digest conflicts
- Missing or extra key blocked
- Warning held for review
- No automatic visibility
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access; no pipeline internals or automatic dispatch

## Required evidence

- Candidate SHA and sanitized proof for lost acknowledgement replays one receipt / changed digest conflicts / missing or extra key blocked / warning held for review / no automatic visibility

## Review questions

- Does the change resolve this observable gap? The machine PUT lacks the external request binding and repeated-delivery receipt.

## Counterexample searches

- lost acknowledgement replays one receipt / changed digest conflicts / missing or extra key blocked / warning held for review / no automatic visibility

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/app ./internal/httpapi ./internal/library ./tests/contracts","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Validate active attempt, run, profile, source revision and membership, UTF-8 bytes and length and both hashes. Persist attributed draft with provenance, quality and durable receipt through existing library services. Reject superseded work transactionally. Verify lost acknowledgement replays one receipt, changed digest conflicts, missing or extra key blocked, warning held for review, no automatic visibility. Record versions, observed outcomes and limitations.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record receipt outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W2-A. Unified Media Library · media-core · P0 · complexity complex · lane B, Go HTTP and session contracts.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to internal/app/translation_result*.go and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
