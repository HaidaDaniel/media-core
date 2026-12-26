# Task 0156 - Reconcile publication after source changes without replacing edits

State: todo
Owner: none
Mode: mvp
Lane: implementation
Type: feature
Scope: internal
Risk: high
Parallel: true
Depends on: 0152,0145,0139,0120
Tags: uml,w3,p1

## Goal

Carry verified unchanged selections by stable key and source hash with original attribution. Mark changed keys stale. Permit automatic selection only on explicit policy and accepted quality. Protect manual choices and removed history.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/library/translations.go
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/domain-ownership.md
- docs/unified-media-library/product/automation-policies.md

## Files allowed to edit

- internal/library/publication*.go
- internal/library/translations*.go
- internal/app/automation*.go
- internal/app/translation_review*.go
- .tasks/0156-reconcile-publication-after-source-changes-without-replacing-edits.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read internal/library/translations.go at translationProgress. A new inventory hash need not invalidate every selected translation and drafts cannot imply readiness.
2. Carry verified unchanged selections by stable key and source hash with original attribution. Mark changed keys stale. Permit automatic selection only on explicit policy and accepted quality. Protect manual choices and removed history.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. No UI edits for this boundary.

## Acceptance criteria

- Append one new chapter causes one demand
- Warning or changed hash held
- Manual edit wins race
- Reappearance with same hash restores only after validation
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access

## Required evidence

- Candidate SHA and sanitized proof for append one new chapter causes one demand / warning or changed hash held / manual edit wins race / reappearance with same hash restores only after validation

## Review questions

- Does the change resolve this observable gap? A new inventory hash need not invalidate every selected translation and drafts cannot imply readiness.

## Counterexample searches

- append one new chapter causes one demand / warning or changed hash held / manual edit wins race / reappearance with same hash restores only after validation

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/library ./internal/app","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Carry verified unchanged selections by stable key and source hash with original attribution. Mark changed keys stale. Permit automatic selection only on explicit policy and accepted quality. Protect manual choices and removed history. Verify append one new chapter causes one demand, warning or changed hash held, manual edit wins race, reappearance with same hash restores only after validation. Record versions, observed outcomes and limitations.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record autopub outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W3. Unified Media Library · media-core · P1 · complexity medium · lane A, Go SQLite and transactional recovery.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to internal/library/publication*.go and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
