# Task 0138 - Select an immutable readable translation per verified chapter

State: todo
Owner: none
Mode: mvp
Lane: migration
Type: migration
Scope: docs,internal,tests
Risk: high
Parallel: true
Depends on: 0137,0112
Tags: uml,w2,p0

## Goal

After reader scope approval persist immutable per-key selection history, snapshot the accepted digest and bind source, language, version, layer and actor. CAS on current revision and previous choice. Preserve unselected chapters. Block draft mutation of selected bytes.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/library/translations.go
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/integration-contracts.md

## Files allowed to edit

- internal/library/import_external*.go
- internal/store/migrations/*_chapter_publications.sql
- internal/library/publication*.go
- internal/library/translations*.go
- tests/contracts/publication*_test.go
- docs/engineering/content-library.md
- internal/store/migrations_test.go
- internal/app/export.go
- internal/app/export_test.go
- tests/migrations/migrations_test.go
- .tasks/0138-select-an-immutable-readable-translation-per-verified-chapter.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read internal/library/translations.go at ReadTranslationChapter. Full revision approval cannot publish just a requested subset or protect manual selection.
2. After reader scope approval persist immutable per-key selection history, snapshot the accepted digest and bind source, language, version, layer and actor. CAS on current revision and previous choice. Preserve unselected chapters. Block draft mutation of selected bytes.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. No UI edits for this boundary. Upgrade a populated previous schema twice. Prove rollback on migration failure and retained rows after reopen.

## Acceptance criteria

- Extend the migration for legacy 0020 uniqueness with a distinct immutable import identity and parent lineage. Preserve machine run uniqueness and legacy rows, never mint a fictitious TA run. Prove two imported siblings survive export and restore.
- Use existing source plus immutable positive number as the v1 key before 0120. Hold ambiguous labels or renumbering. Never infer order from a contiguous count.
- One of ten readable without finalizing all
- Stale and incomplete blocked
- Old full finalize compatible
- Repeated selection and rollback retain history and user choice
- Record the observed result and a negative or interrupted case for independent review.

## Correctness assumptions

- Input data may contain older valid representations and partial prior work.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access; append one unused migration after inspecting the integrated ledger. Include schema pin and export coverage; no pipeline internals or automatic dispatch

## Required evidence

- Candidate SHA and sanitized proof for one of ten readable without finalizing all / stale and incomplete blocked / old full finalize compatible / repeated selection and rollback retain history and user choice

## Review questions

- Does the change resolve this observable gap? Full revision approval cannot publish just a requested subset or protect manual selection.

## Counterexample searches

- one of ten readable without finalizing all / stale and incomplete blocked / old full finalize compatible / repeated selection and rollback retain history and user choice

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/library ./tests/contracts ./internal/store ./internal/app ./tests/migrations","evidenceRef":"docs/engineering/content-library.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. After reader scope approval persist immutable per-key selection history, snapshot the accepted digest and bind source, language, version, layer and actor. CAS on current revision and previous choice. Preserve unselected chapters. Block draft mutation of selected bytes. Verify one of ten readable without finalizing all, stale and incomplete blocked, old full finalize compatible, repeated selection and rollback retain history and user choice. Record versions, observed outcomes and limitations.","evidenceRef":"docs/engineering/content-library.md"}`

## Documentation updates

- Record visible outcomes, command results, versions and outstanding limitations in docs/engineering/content-library.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Update the 0194 conflict target and replay lookup atomically with the identity index. Retain the existing no-overwrite behavior for legacy clients. Exercise the 0194 simultaneous submissions against the migrated store.
- Milestone: W2-A. Unified Media Library · media-core · P0 · complexity complex · lane A, Go SQLite and transactional recovery.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to internal/store/migrations/*_chapter_publications.sql and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract. Obtain explicit disposition of the relevant ADR-0023/25 exclusion before enabling this capability.
- Return to the verified prior binary and matching snapshot. Preserve failed evidence separately.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
