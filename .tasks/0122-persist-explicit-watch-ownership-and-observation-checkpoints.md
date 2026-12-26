# Task 0122 - Persist explicit watch ownership and observation checkpoints

State: review
Owner: codex-uml-mc-w1
Mode: mvp
Lane: migration
Type: migration
Scope: internal,tests
Risk: high
Parallel: true
Depends on: 0121
Tags: uml,w1,p0

## Goal

Store normalized producer, source, edition, publication and watch references, desired and observed state, ownership flag, generation, bounded pending inbox and independent cursor. Detach without deletion. Refuse conflicting reassignment.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/library/store.go
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/integration-contracts.md

## Files allowed to edit

- internal/store/migrations/*_watch_links.sql
- internal/library/watch_links*.go
- internal/app/watch_links*.go
- internal/store/migrations_test.go
- internal/app/export.go
- internal/app/export_test.go
- tests/migrations/migrations_test.go
- .tasks/0122-persist-explicit-watch-ownership-and-observation-checkpoints.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read internal/library/store.go at BindSource. Publication binding and content source alone do not identify the external watch or its owner.
2. Store normalized producer, source, edition, publication and watch references, desired and observed state, ownership flag, generation, bounded pending inbox and independent cursor. Detach without deletion. Refuse conflicting reassignment.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. No UI edits for this boundary. Upgrade a populated previous schema twice. Prove rollback on migration failure and retained rows after reopen.

## Acceptance criteria

- Duplicate confirmation is a no-op
- Mismatched edition conflicts
- Old event reappearing after detach cannot reenable automation
- Record the observed result and a negative or interrupted case for independent review.

## Correctness assumptions

- Input data may contain older valid representations and partial prior work.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access; append one unused migration after inspecting the integrated ledger. Include schema pin and export coverage

## Required evidence

- Candidate SHA and sanitized proof for duplicate confirmation is a no-op / mismatched edition conflicts / old event reappearing after detach cannot reenable automation

## Review questions

- Does the change resolve this observable gap? Publication binding and content source alone do not identify the external watch or its owner.

## Counterexample searches

- duplicate confirmation is a no-op / mismatched edition conflicts / old event reappearing after detach cannot reenable automation

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/app ./internal/library ./internal/store ./tests/migrations","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Store normalized producer, source, edition, publication and watch references, desired and observed state, ownership flag, generation, bounded pending inbox and independent cursor. Detach without deletion. Refuse conflicting reassignment. Verify duplicate confirmation is a no-op, mismatched edition conflicts, old event reappearing after detach cannot reenable automation. Record versions, observed outcomes and limitations.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record watchstore outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W1. Unified Media Library · media-core · P0 · complexity medium · lane A, Go SQLite and transactional recovery.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to internal/store/migrations/*_watch_links.sql and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Return to the verified prior binary and matching snapshot. Preserve failed evidence separately.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
