# Task 0145 - Review and publish attributed selections through a session

State: todo
Owner: none
Mode: mvp
Lane: implementation
Type: feature
Scope: internal
Risk: high
Parallel: true
Depends on: 0138,0142
Tags: uml,w2,p0

## Goal

Return version differences, provenance, source freshness and quality per key. Add session review and CAS select, supersede and rollback operations. Exclude blocked or partial receipts. Require explicit warning acknowledgement and manual selection protection.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/app/library_api.go
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/integration-contracts.md

## Files allowed to edit

- internal/app/translation_review*.go
- internal/httpapi/browser_library*.go
- internal/httpapi/translation_review*.go
- internal/library/publication*.go
- .tasks/0145-review-and-publish-attributed-selections-through-a-session.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read internal/app/library_api.go at LibraryTranslation. No owner-facing path selects a verified partial translation.
2. Return version differences, provenance, source freshness and quality per key. Add session review and CAS select, supersede and rollback operations. Exclude blocked or partial receipts. Require explicit warning acknowledgement and manual selection protection.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. No UI edits for this boundary.

## Acceptance criteria

- Owner may select a complete subset
- Crossed edition denied
- Stale comparison rejected
- Rollback keeps both drafts and manual choices
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access; no pipeline internals or automatic dispatch

## Required evidence

- Candidate SHA and sanitized proof for owner may select a complete subset / crossed edition denied / stale comparison rejected / rollback keeps both drafts and manual choices

## Review questions

- Does the change resolve this observable gap? No owner-facing path selects a verified partial translation.

## Counterexample searches

- owner may select a complete subset / crossed edition denied / stale comparison rejected / rollback keeps both drafts and manual choices

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/app ./internal/httpapi ./internal/library","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Return version differences, provenance, source freshness and quality per key. Add session review and CAS select, supersede and rollback operations. Exclude blocked or partial receipts. Require explicit warning acknowledgement and manual selection protection. Verify owner may select a complete subset, crossed edition denied, stale comparison rejected, rollback keeps both drafts and manual choices. Record versions, observed outcomes and limitations.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record pubapi outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Coordinate with 0204. Reuse the existing publication service and controls for manual selections when extending review to worker receipts. Keep manual reading available with the worker disabled.

- Milestone: W2-A. Unified Media Library · media-core · P0 · complexity medium · lane B, Go HTTP and session contracts.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to internal/app/translation_review*.go and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
