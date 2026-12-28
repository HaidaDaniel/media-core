# Task 0147 - Present quality and publish a selected translation version

State: todo
Owner: none
Mode: mvp
Lane: implementation
Type: feature
Scope: web
Risk: medium
Parallel: true
Depends on: 0145,0146,0143
Tags: uml,w2,p0

## Goal

Display selected version, language, provenance, missing, stale and warning states by key. Confirm publication or rollback and refresh readable state. Disable blocked choices.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- web/src/content/contentApi.ts
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/integration-contracts.md
- docs/unified-media-library/product/user-journeys.md

## Files allowed to edit

- web/src/content/ContentPage*
- web/src/content/Translation*
- web/src/content/translation*
- web/e2e/translation*.ts
- .tasks/0147-present-quality-and-publish-a-selected-translation-version.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read web/src/content/contentApi.ts at libraryTranslations. Aggregated translated counts can include stale drafts and do not show readiness.
2. Display selected version, language, provenance, missing, stale and warning states by key. Confirm publication or rollback and refresh readable state. Disable blocked choices.
3. Exercise with Playwright against a seeded temporary service and assert persistence after reload. Include component error and empty states.

## Acceptance criteria

- Requested chapter becomes selected after confirmation
- Held chapter remains hidden
- Repeat click idempotent
- Stale conflict reloads current selection
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access; no pipeline internals or automatic dispatch; no browser bearer or filesystem paths

## Required evidence

- Candidate SHA and sanitized proof for requested chapter becomes selected after confirmation / held chapter remains hidden / repeat click idempotent / stale conflict reloads current selection

## Review questions

- Does the change resolve this observable gap? Aggregated translated counts can include stale drafts and do not show readiness.

## Counterexample searches

- requested chapter becomes selected after confirmation / held chapter remains hidden / repeat click idempotent / stale conflict reloads current selection

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web typecheck","evidenceRef":"docs/progress.md"}`
- `{"id":"local-2","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec vitest run","evidenceRef":"docs/progress.md"}`
- `{"id":"local-3","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec playwright test","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Display selected version, language, provenance, missing, stale and warning states by key. Confirm publication or rollback and refresh readable state. Disable blocked choices. Verify requested chapter becomes selected after confirmation, held chapter remains hidden, repeat click idempotent, stale conflict reloads current selection. Record versions, observed outcomes and limitations.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record reviewui outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Coordinate with 0204. Reuse the existing publication service and controls for manual selections when extending review to worker receipts. Keep manual reading available with the worker disabled.

- Milestone: W2-A. Unified Media Library · media-core · P0 · complexity medium · lane C, React TypeScript and accessibility.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to web/src/content/ContentPage* and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
