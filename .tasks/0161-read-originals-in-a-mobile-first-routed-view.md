# Task 0161 - Read originals in a mobile first routed view

State: review
Owner: codex-uml-mc-w1
Mode: mvp
Lane: implementation
Type: feature
Scope: web
Risk: medium
Parallel: true
Depends on: 0160
Tags: uml,w4,p0

## Goal

Deep link from Work and Content into authenticated Reader. Render plain text with semantic paragraphs, paged TOC, keyboard and touch previous and next. Show explicit loading, empty, missing, session expiry and retry states.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- web/src/App.tsx
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/domain-ownership.md
- docs/unified-media-library/product/user-journeys.md

## Files allowed to edit

- web/src/App.tsx
- web/src/reader/**
- web/src/content/ContentPage.tsx
- web/src/work/WorkPage.tsx
- web/src/styles.css
- web/e2e/reader*.ts
- .tasks/0161-read-originals-in-a-mobile-first-routed-view.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read web/src/App.tsx at App. There is no route for reading stored bytes.
2. Deep link from Work and Content into authenticated Reader. Render plain text with semantic paragraphs, paged TOC, keyboard and touch previous and next. Show explicit loading, empty, missing, session expiry and retry states.
3. Exercise with Playwright against a seeded temporary service and assert persistence after reload. Include component error and empty states.

## Acceptance criteria

- Simulate a lost mount while reading. Show unavailable and retain last confirmed position without falling back to placeholder text.
- 360px has no horizontal text scroll
- Back and refresh preserve pinned chapter
- Focus follows navigation
- No progress change from prefetch
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access; preserve edition history and non-book consumers; no browser bearer or filesystem paths

## Required evidence

- Candidate SHA and sanitized proof for 360px has no horizontal text scroll / back and refresh preserve pinned chapter / focus follows navigation / no progress change from prefetch

## Review questions

- Does the change resolve this observable gap? There is no route for reading stored bytes.

## Counterexample searches

- 360px has no horizontal text scroll / back and refresh preserve pinned chapter / focus follows navigation / no progress change from prefetch

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web typecheck","evidenceRef":"docs/progress.md"}`
- `{"id":"local-2","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec vitest run","evidenceRef":"docs/progress.md"}`
- `{"id":"local-3","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec playwright test","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Deep link from Work and Content into authenticated Reader. Render plain text with semantic paragraphs, paged TOC, keyboard and touch previous and next. Show explicit loading, empty, missing, session expiry and retry states. Verify 360px has no horizontal text scroll, back and refresh preserve pinned chapter, focus follows navigation, no progress change from prefetch. Record versions, observed outcomes and limitations.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record shell outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W4. Unified Media Library · media-core · P0 · complexity medium · lane G, reader and accessibility.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to web/src/App.tsx and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
