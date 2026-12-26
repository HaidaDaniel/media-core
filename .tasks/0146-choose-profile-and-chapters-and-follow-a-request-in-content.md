# Task 0146 - Choose profile and chapters and follow a request in Content

State: todo
Owner: none
Mode: mvp
Lane: implementation
Type: feature
Scope: web
Risk: medium
Parallel: true
Depends on: 0144
Tags: uml,w2,p0

## Goal

Implement paged range, selected and whole-book preview, profile expiry and confirmation. Show queued versus running versus review per key from status projection. Persist request link across navigation and reconnect.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- web/src/content/ContentPage.tsx
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/integration-contracts.md
- docs/unified-media-library/product/user-journeys.md

## Files allowed to edit

- web/src/content/ContentPage*
- web/src/content/Translation*
- web/src/content/translation*
- web/e2e/translation*.ts
- .tasks/0146-choose-profile-and-chapters-and-follow-a-request-in-content.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read web/src/content/ContentPage.tsx at ContentPage. Draft creation has no capability selection or progress feedback.
2. Implement paged range, selected and whole-book preview, profile expiry and confirmation. Show queued versus running versus review per key from status projection. Persist request link across navigation and reconnect.
3. Exercise with Playwright against a seeded temporary service and assert persistence after reload. Include component error and empty states.

## Acceptance criteria

- Honor TA sample approval when required. Show waiting and rejection. Bind explicit approval to snapshot and profile digest. Drift invalidates approval. Disable whole-book launch without support and never continue on timeout.
- Sparse selection payload matches preview
- Offline cannot launch
- Lost response recovered
- Refresh resumes one status stream without secrets
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access; no pipeline internals or automatic dispatch; no browser bearer or filesystem paths

## Required evidence

- Candidate SHA and sanitized proof for sparse selection payload matches preview / offline cannot launch / lost response recovered / refresh resumes one status stream without secrets

## Review questions

- Does the change resolve this observable gap? Draft creation has no capability selection or progress feedback.

## Counterexample searches

- sparse selection payload matches preview / offline cannot launch / lost response recovered / refresh resumes one status stream without secrets

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web typecheck","evidenceRef":"docs/progress.md"}`
- `{"id":"local-2","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec vitest run","evidenceRef":"docs/progress.md"}`
- `{"id":"local-3","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec playwright test","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Implement paged range, selected and whole-book preview, profile expiry and confirmation. Show queued versus running versus review per key from status projection. Persist request link across navigation and reconnect. Verify sparse selection payload matches preview, offline cannot launch, lost response recovered, refresh resumes one status stream without secrets. Record versions, observed outcomes and limitations.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record translationui outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W2-A. Unified Media Library · media-core · P0 · complexity medium · lane C, React TypeScript and accessibility.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to web/src/content/ContentPage* and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
