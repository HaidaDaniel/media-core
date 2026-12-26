# Task 0158 - Configure automation and resolve blocked chapters in Activity

State: todo
Owner: none
Mode: mvp
Lane: implementation
Type: feature
Scope: web
Risk: medium
Parallel: true
Depends on: 0157,0130,0148,0131
Tags: uml,w3,p1

## Goal

Add book override and effective default summary, budget and window input, preview and explicit opt-in for all missing. Render pause, held reason, controls and durable Activity links.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- web/src/content/ContentPage.tsx
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/domain-ownership.md
- docs/unified-media-library/product/user-journeys.md
- docs/unified-media-library/product/automation-policies.md

## Files allowed to edit

- web/src/content/ContentPage*
- web/src/content/Automation*
- web/src/content/automation*
- web/src/activity/*.tsx
- web/e2e/automation*.ts
- .tasks/0158-configure-automation-and-resolve-blocked-chapters-in-activity.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read web/src/content/ContentPage.tsx at ContentPage. Manual actions cannot maintain a stock of translated chapters unattended.
2. Add book override and effective default summary, budget and window input, preview and explicit opt-in for all missing. Render pause, held reason, controls and durable Activity links.
3. Exercise with Playwright against a seeded temporary service and assert persistence after reload. Include component error and empty states.

## Acceptance criteria

- Eight modes persist after reload
- Window preview matches exact candidate set
- Offline shows next action
- Pause and retry remain accessible on mobile
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access; no browser bearer or filesystem paths

## Required evidence

- Candidate SHA and sanitized proof for eight modes persist after reload / window preview matches exact candidate set / offline shows next action / pause and retry remain accessible on mobile

## Review questions

- Does the change resolve this observable gap? Manual actions cannot maintain a stock of translated chapters unattended.

## Counterexample searches

- eight modes persist after reload / window preview matches exact candidate set / offline shows next action / pause and retry remain accessible on mobile

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web typecheck","evidenceRef":"docs/progress.md"}`
- `{"id":"local-2","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec vitest run","evidenceRef":"docs/progress.md"}`
- `{"id":"local-3","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec playwright test","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Add book override and effective default summary, budget and window input, preview and explicit opt-in for all missing. Render pause, held reason, controls and durable Activity links. Verify eight modes persist after reload, window preview matches exact candidate set, offline shows next action, pause and retry remain accessible on mobile. Record versions, observed outcomes and limitations.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record policyui outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W3. Unified Media Library · media-core · P1 · complexity medium · lane C, React TypeScript and accessibility.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to web/src/content/ContentPage* and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
