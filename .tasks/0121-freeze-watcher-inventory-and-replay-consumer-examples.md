# Task 0121 - Freeze watcher inventory and replay consumer examples

State: review
Owner: codex-uml-mc-w1
Mode: mvp
Lane: testing
Type: test
Scope: docs,tests
Risk: medium
Parallel: true
Depends on: 0088
Tags: uml,w1,p0

## Goal

Define golden inventory v1, structuredContent and event v1.0 examples with RW. Pin canonical ncode mapping and identity mismatches, empty cursor, interrupted sequence and same-time replay. Test existing importer and a test-only decoder.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/acquisition/watch.go
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/integration-contracts.md

## Files allowed to edit

- tests/contracts/release-watcher/**
- tests/contracts/watcher*_test.go
- docs/integration-contract.md
- .tasks/0121-freeze-watcher-inventory-and-replay-consumer-examples.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read internal/acquisition/watch.go at eventSource. Silent baseline is missing from event-only imports.
2. Define golden inventory v1, structuredContent and event v1.0 examples with RW. Pin canonical ncode mapping and identity mismatches, empty cursor, interrupted sequence and same-time replay. Test existing importer and a test-only decoder.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. No UI edits for this boundary.

## Acceptance criteria

- fixtures round-trip exact IDs and counts
- Unsupported major fails before effects
- Count-only cannot infer download numbers
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access

## Required evidence

- Candidate SHA and sanitized proof for fixtures round-trip exact IDs and counts / unsupported major fails before effects / count-only cannot infer download numbers

## Review questions

- Does the change resolve this observable gap? Silent baseline is missing from event-only imports.

## Counterexample searches

- fixtures round-trip exact IDs and counts / unsupported major fails before effects / count-only cannot infer download numbers

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./tests/contracts","evidenceRef":"docs/integration-contract.md"}`

## Documentation updates

- Record wire outcomes, command results, versions and outstanding limitations in docs/integration-contract.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W1. Unified Media Library · media-core · P0 · complexity medium · lane E, wire compatibility and fixtures.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to tests/contracts/release-watcher/** and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
