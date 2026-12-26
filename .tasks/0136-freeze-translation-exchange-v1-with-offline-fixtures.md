# Task 0136 - Freeze translation exchange v1 with offline fixtures

State: todo
Owner: none
Mode: mvp
Lane: testing
Type: test
Scope: docs,tests
Risk: medium
Parallel: true
Depends on: 0103
Tags: uml,w2,p0

## Goal

Pin capability, claim, input, control, observation and result envelopes. Include positive and negative serialized golden pairs, exact raw byte digests, retry rules, redaction and mixed versions. Publish fixture checksums for the TA owner.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/httpapi/library_api.go
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/integration-contracts.md

## Files allowed to edit

- tests/contracts/translation/**
- tests/contracts/translation*_test.go
- docs/engineering/translation-exchange.md
- .tasks/0136-freeze-translation-exchange-v1-with-offline-fixtures.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read internal/httpapi/library_api.go at registerLibraryAPIRoutes. A direct runner mock proves neither a bounded request nor return to the library.
2. Pin capability, claim, input, control, observation and result envelopes. Include positive and negative serialized golden pairs, exact raw byte digests, retry rules, redaction and mixed versions. Publish fixture checksums for the TA owner.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. No UI edits for this boundary.

## Acceptance criteria

- Bind every worker operation to a restoration epoch independent of the restored DB. Reject replay across epochs even with identical generation and key. Honor TA sample approval when required. Show waiting and rejection. Bind explicit approval to snapshot and profile digest. Drift invalidates approval. Disable whole-book launch without support and never continue on timeout.
- Disjoint 1 3 7 survives encode and decode
- Stale run and wrong hash rejected
- old Library API fixtures still pass
- Unsupported capability disables action
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access; no pipeline internals or automatic dispatch

## Required evidence

- Candidate SHA and sanitized proof for disjoint 1 3 7 survives encode and decode / stale run and wrong hash rejected / old Library API fixtures still pass / unsupported capability disables action

## Review questions

- Does the change resolve this observable gap? A direct runner mock proves neither a bounded request nor return to the library.

## Counterexample searches

- disjoint 1 3 7 survives encode and decode / stale run and wrong hash rejected / old Library API fixtures still pass / unsupported capability disables action

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./tests/contracts","evidenceRef":"docs/engineering/translation-exchange.md"}`

## Documentation updates

- Record exchange outcomes, command results, versions and outstanding limitations in docs/engineering/translation-exchange.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W2-B. Unified Media Library · media-core · P0 · complexity medium · lane E, wire compatibility and fixtures.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to tests/contracts/translation/** and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
