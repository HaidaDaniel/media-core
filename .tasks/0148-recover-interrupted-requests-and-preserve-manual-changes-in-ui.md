# Task 0148 - Recover interrupted requests and preserve manual changes in UI

State: todo
Owner: none
Mode: mvp
Lane: implementation
Type: feature
Scope: web
Risk: medium
Parallel: true
Depends on: 0147,0139
Tags: uml,w2,p1

## Goal

Map imported chapters explicitly, preserve parent when saving a correction, and show supported pause, resume, withdraw and retry. Retranslation creates a new intent for selected problem keys without replacing the manual selection.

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
- .tasks/0148-recover-interrupted-requests-and-preserve-manual-changes-in-ui.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read web/src/content/ContentPage.tsx at ContentPage. The import form assumes one chapter and the UI cannot recover or retry a subset.
2. Map imported chapters explicitly, preserve parent when saving a correction, and show supported pause, resume, withdraw and retry. Retranslation creates a new intent for selected problem keys without replacing the manual selection.
3. Exercise with Playwright against a seeded temporary service and assert persistence after reload. Include component error and empty states.

## Acceptance criteria

- Unsupported cancellation never offered
- Only failed keys retried
- Duplicate imports visible
- Two concurrent edits leave both versions or conflict
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access; no pipeline internals or automatic dispatch; no browser bearer or filesystem paths

## Required evidence

- Candidate SHA and sanitized proof for unsupported cancellation never offered / only failed keys retried / duplicate imports visible / two concurrent edits leave both versions or conflict

## Review questions

- Does the change resolve this observable gap? The import form assumes one chapter and the UI cannot recover or retry a subset.

## Counterexample searches

- unsupported cancellation never offered / only failed keys retried / duplicate imports visible / two concurrent edits leave both versions or conflict

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web typecheck","evidenceRef":"docs/progress.md"}`
- `{"id":"local-2","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec vitest run","evidenceRef":"docs/progress.md"}`
- `{"id":"local-3","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec playwright test","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Map imported chapters explicitly, preserve parent when saving a correction, and show supported pause, resume, withdraw and retry. Retranslation creates a new intent for selected problem keys without replacing the manual selection. Verify unsupported cancellation never offered, only failed keys retried, duplicate imports visible, two concurrent edits leave both versions or conflict. Record versions, observed outcomes and limitations.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record controls outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Reuse the manual mapping component from 0202 if present. Keep interrupted worker requests and targeted retranslation separate from manual import.
- Milestone: W2-A. Unified Media Library · media-core · P1 · complexity medium · lane C, React TypeScript and accessibility.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to web/src/content/ContentPage* and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
