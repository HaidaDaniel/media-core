# Task 0137 - Fence chapter writes and finalization against source changes

State: doing
Owner: codex-next
Mode: mvp
Lane: bugfix
Type: bugfix
Scope: internal
Risk: high
Parallel: true
Depends on: 0089
Tags: uml,w2,p0

## Goal

Recheck bound current and chapter membership inside the write transaction for PUT and finalize. Preserve full-inventory semantics and restore the matching manifest on failure. Add deterministic interleaving tests.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/library/translations.go
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/integration-contracts.md

## Files allowed to edit

- internal/library/translations.go
- internal/library/concurrency_test.go
- internal/library/translation*_test.go
- internal/httpapi/library_api_test.go
- .tasks/0137-fence-chapter-writes-and-finalization-against-source-changes.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read internal/library/translations.go at FinalizeTranslationVersion. Checking current before the transaction leaves a race with publication or concurrent PUT.
2. Recheck bound current and chapter membership inside the write transaction for PUT and finalize. Preserve full-inventory semantics and restore the matching manifest on failure. Add deterministic interleaving tests.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. No UI edits for this boundary.

## Acceptance criteria

- Advance source between check and commit yields conflict
- delayed PUT cannot change approved bytes
- Identical replay leaves one consistent manifest
- Record the observed result and a negative or interrupted case for independent review.

## Correctness assumptions

- A reproducer or captured failing observation is usually available but not universally deterministic or economical.
- A plausible hypothesis and a successful patch alone do not establish root cause.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access; no pipeline internals or automatic dispatch

## Required evidence

- Candidate SHA and sanitized proof for advance source between check and commit yields conflict / delayed PUT cannot change approved bytes / identical replay leaves one consistent manifest

## Review questions

- Does the change resolve this observable gap? Checking current before the transaction leaves a race with publication or concurrent PUT.

## Counterexample searches

- advance source between check and commit yields conflict / delayed PUT cannot change approved bytes / identical replay leaves one consistent manifest

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/library ./internal/httpapi","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Recheck bound current and chapter membership inside the write transaction for PUT and finalize. Preserve full-inventory semantics and restore the matching manifest on failure. Add deterministic interleaving tests. Verify advance source between check and commit yields conflict, delayed PUT cannot change approved bytes, identical replay leaves one consistent manifest. Record versions, observed outcomes and limitations.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record atomic outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W2-A. Unified Media Library · media-core · P0 · complexity medium · lane A, Go SQLite and transactional recovery.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to internal/library/translations.go and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
