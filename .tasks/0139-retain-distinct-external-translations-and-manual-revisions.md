# Task 0139 - Retain distinct external translations and manual revisions

State: todo
Owner: none
Mode: mvp
Lane: bugfix
Type: bugfix
Scope: internal
Risk: high
Parallel: true
Depends on: 0138
Tags: uml,w2,p1

## Goal

Bind confirmed chapter keys to original hashes. Compare exact digests on replay. Offer a distinct origin identity for changed bytes and parent version for manual corrections through an additive session operation. Keep unbound imports unverified.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/library/import_external.go
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/integration-contracts.md

## Files allowed to edit

- internal/library/import_external*.go
- internal/library/translations*.go
- internal/library/publication*.go
- internal/app/library_import*.go
- internal/httpapi/browser_library*.go
- .tasks/0139-retain-distinct-external-translations-and-manual-revisions.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read internal/library/import_external.go at ImportExternalTranslation. The legacy identity rejects changed bytes after 0194. New siblings and source alignment are still missing.
2. Bind confirmed chapter keys to original hashes. Compare exact digests on replay. Offer a distinct origin identity for changed bytes and parent version for manual corrections through an additive session operation. Keep unbound imports unverified.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. No UI edits for this boundary.

## Acceptance criteria

- Consume the import identity and parent linkage from 0138. Verify migrated 0020 records alongside a distinct imported sibling with no invented translator_run_id.
- Same bytes idempotent
- Changed bytes never silently reused
- Stale parent rejected
- New machine draft cannot replace manual choice
- Record the observed result and a negative or interrupted case for independent review.

## Correctness assumptions

- A reproducer or captured failing observation is usually available but not universally deterministic or economical.
- A plausible hypothesis and a successful patch alone do not establish root cause.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access; no pipeline internals or automatic dispatch

## Required evidence

- Candidate SHA and sanitized proof for same bytes idempotent / changed bytes never silently reused / stale parent rejected / new machine draft cannot replace manual choice

## Review questions

- Does the change resolve this observable gap? The legacy identity rejects changed bytes after 0194. New siblings and source alignment are still missing.

## Counterexample searches

- same bytes idempotent / changed bytes never silently reused / stale parent rejected / new machine draft cannot replace manual choice

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/library ./internal/app ./internal/httpapi","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Bind confirmed chapter keys to original hashes. Compare exact digests on replay. Offer a distinct origin identity for changed bytes and parent version for manual corrections through an additive session operation. Keep unbound imports unverified. Verify same bytes idempotent, changed bytes never silently reused, stale parent rejected, new machine draft cannot replace manual choice. Record versions, observed outcomes and limitations.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record manualtx outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- The 0194 guard already distinguishes changed text from a replay for the legacy single-version identity. Keep those regressions and add explicit siblings and manual ancestry here.
- Milestone: W2-A. Unified Media Library · media-core · P1 · complexity medium · lane A, Go SQLite and transactional recovery.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to internal/library/import_external*.go and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
