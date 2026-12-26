# Task 0153 - Compute bounded readable windows from ordered keys

State: todo
Owner: none
Mode: mvp
Lane: implementation
Type: feature
Scope: internal,tests
Risk: medium
Parallel: true
Depends on: 0120,0138
Tags: uml,w3,p1

## Goal

Build pure selection over ordered stable keys, confirmed completed position, language and verified selection hashes. Classify ready, reserved, needs source, needs translation and held. Do not skip failed slots to inflate coverage.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/app/progress.go
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/domain-ownership.md
- docs/unified-media-library/product/automation-policies.md

## Files allowed to edit

- internal/app/read_ahead*.go
- internal/library/read_ahead*.go
- tests/contracts/read_ahead*_test.go
- .tasks/0153-compute-bounded-readable-windows-from-ordered-keys.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read internal/app/progress.go at RecordProgress. Numeric edition progress and aggregate counts cannot measure the next readable chapters.
2. Build pure selection over ordered stable keys, confirmed completed position, language and verified selection hashes. Classify ready, reserved, needs source, needs translation and held. Do not skip failed slots to inflate coverage.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. No UI edits for this boundary.

## Acceptance criteria

- After 100 with 102 removed and 103 unavailable and 105.5 present the thirtieth key is 131
- 18 ready plus 5 active plus 2 held yields 5 candidates
- N zero does nothing
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access

## Required evidence

- Candidate SHA and sanitized proof for after 100 with 102 removed and 103 unavailable and 105.5 present the thirtieth key is 131 / 18 ready plus 5 active plus 2 held yields 5 candidates / N zero does nothing

## Review questions

- Does the change resolve this observable gap? Numeric edition progress and aggregate counts cannot measure the next readable chapters.

## Counterexample searches

- after 100 with 102 removed and 103 unavailable and 105.5 present the thirtieth key is 131 / 18 ready plus 5 active plus 2 held yields 5 candidates / N zero does nothing

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/app ./internal/library ./tests/contracts","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record window outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W3. Unified Media Library · media-core · P1 · complexity medium · lane A, Go SQLite and transactional recovery.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to internal/app/read_ahead*.go and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
