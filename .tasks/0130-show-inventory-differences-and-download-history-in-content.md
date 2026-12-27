# Task 0130 - Show inventory differences and download history in Content

State: doing
Owner: codex-uml-mc-w1
Mode: mvp
Lane: implementation
Type: feature
Scope: web
Risk: medium
Parallel: true
Depends on: 0129,0128
Tags: uml,w1,p0

## Goal

Render upstream certainty, gaps, local versions, unavailable states, last attempts and safe errors. Choose acquisition policy in both directions. Confirm sparse scope and poll bounded status only while visible.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- web/src/content/ContentPage.tsx
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/integration-contracts.md
- docs/unified-media-library/product/user-journeys.md
- web/e2e/watchFixture.ts

## Files allowed to edit

- web/e2e/watchFixture.ts
- web/src/content/ContentPage*
- web/src/content/content*
- web/src/content/Download*
- web/src/content/download*
- web/e2e/content*.ts
- .tasks/0130-show-inventory-differences-and-download-history-in-content.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read web/src/content/ContentPage.tsx at ContentPage. Displayed published and downloaded counts both use local inventory and automatic enable is one-way.
2. Render upstream certainty, gaps, local versions, unavailable states, last attempts and safe errors. Choose acquisition policy in both directions. Confirm sparse scope and poll bounded status only while visible.
3. Exercise with Playwright against a seeded temporary service and assert persistence after reload. Include component error and empty states.

## Acceptance criteria

- Empty source can request its first set
- Repeated click creates one job
- Refresh shows current revision and recovery
- Pause prevents new work
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access; no browser bearer or filesystem paths

## Required evidence

- Candidate SHA and sanitized proof for empty source can request its first set / repeated click creates one job / refresh shows current revision and recovery / pause prevents new work

## Review questions

- Does the change resolve this observable gap? Displayed published and downloaded counts both use local inventory and automatic enable is one-way.

## Counterexample searches

- empty source can request its first set / repeated click creates one job / refresh shows current revision and recovery / pause prevents new work

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web typecheck","evidenceRef":"docs/progress.md"}`
- `{"id":"local-2","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec vitest run","evidenceRef":"docs/progress.md"}`
- `{"id":"local-3","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec playwright test","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Render upstream certainty, gaps, local versions, unavailable states, last attempts and safe errors. Choose acquisition policy in both directions. Confirm sparse scope and poll bounded status only while visible. Verify empty source can request its first set, repeated click creates one job, refresh shows current revision and recovery, pause prevents new work. Record versions, observed outcomes and limitations.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record jobsui outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Execution clarification before claim. Extend the existing isolated Playwright watch fixture with opt-in sparse inventory and a temporary acquire tick. This reuses its authenticated server and loopback endpoint without duplicating the SPA and process harness. No external source or downloader.
- Milestone: W1. Unified Media Library · media-core · P0 · complexity medium · lane C, React TypeScript and accessibility.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to web/src/content/ContentPage* and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
