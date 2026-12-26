# Task 0120 - Keep stable chapter keys and snapshot order alongside integer aliases

State: review
Owner: codex-uml-mc-w1
Mode: mvp
Lane: migration
Type: migration
Scope: docs,internal,tests
Risk: high
Parallel: true
Depends on: 0084,0112
Tags: uml,w1,p1

## Goal

After identity approval add mapping and ordered snapshot side table. Backfill old source and integer aliases without digest changes. Classify volume, fractional label and prologue separately. Require confirmation on ambiguous remaps.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/library/store.go
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/integration-contracts.md

## Files allowed to edit

- internal/store/migrations/*_chapter_keys.sql
- internal/library/chapter_keys*.go
- internal/library/store*.go
- internal/library/summaries*.go
- tests/contracts/chapter_keys_test.go
- docs/engineering/content-library.md
- internal/store/migrations_test.go
- internal/app/export.go
- internal/app/export_test.go
- tests/migrations/migrations_test.go
- .tasks/0120-keep-stable-chapter-keys-and-snapshot-order-alongside-integer-aliases.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read internal/library/store.go at PublishRevision. Source number cannot preserve extras or renumbered chapters across snapshots.
2. After identity approval add mapping and ordered snapshot side table. Backfill old source and integer aliases without digest changes. Classify volume, fractional label and prologue separately. Require confirmation on ambiguous remaps.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. No UI edits for this boundary. Upgrade a populated previous schema twice. Prove rollback on migration failure and retained rows after reopen.

## Acceptance criteria

- Gaps and 1.5 and extra survive resort
- Integer reads unchanged
- different external ID at same number is held
- No unsupported fetch
- Record the observed result and a negative or interrupted case for independent review.

## Correctness assumptions

- Input data may contain older valid representations and partial prior work.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access; append one unused migration after inspecting the integrated ledger. Include schema pin and export coverage

## Required evidence

- Candidate SHA and sanitized proof for gaps and 1.5 and extra survive resort / integer reads unchanged / different external ID at same number is held / no unsupported fetch

## Review questions

- Does the change resolve this observable gap? Source number cannot preserve extras or renumbered chapters across snapshots.

## Counterexample searches

- gaps and 1.5 and extra survive resort / integer reads unchanged / different external ID at same number is held / no unsupported fetch

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/library ./tests/contracts ./internal/store ./internal/app ./tests/migrations","evidenceRef":"docs/engineering/content-library.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. After identity approval add mapping and ordered snapshot side table. Backfill old source and integer aliases without digest changes. Classify volume, fractional label and prologue separately. Require confirmation on ambiguous remaps. Verify gaps and 1.5 and extra survive resort, integer reads unchanged, different external ID at same number is held, no unsupported fetch. Record versions, observed outcomes and limitations.","evidenceRef":"docs/engineering/content-library.md"}`

## Documentation updates

- Record keys outcomes, command results, versions and outstanding limitations in docs/engineering/content-library.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W1. Unified Media Library · media-core · P1 · complexity complex · lane A, Go SQLite and transactional recovery.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to internal/store/migrations/*_chapter_keys.sql and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract. Obtain explicit disposition of the relevant ADR-0023/25 exclusion before enabling this capability.
- Return to the verified prior binary and matching snapshot. Preserve failed evidence separately.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
