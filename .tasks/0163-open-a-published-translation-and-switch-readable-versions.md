# Task 0163 - Open a published translation and switch readable versions

State: doing
Owner: codex-next
Mode: mvp
Lane: implementation
Type: feature
Scope: web
Risk: medium
Parallel: true
Depends on: 0162,0161
Tags: uml,w4,p0

## Goal

Open approved selection from Content, switch source and translation by key, show pinned version and quality state. Do not silently fall back to another chapter or auto-scroll to an invalid offset.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- web/src/content/ContentPage.tsx
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/domain-ownership.md
- docs/unified-media-library/product/user-journeys.md

## Files allowed to edit

- web/src/reader/**
- web/src/content/ContentPage.tsx
- web/src/content/Translation*.tsx
- web/e2e/reader*.ts
- .tasks/0163-open-a-published-translation-and-switch-readable-versions.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read web/src/content/ContentPage.tsx at ContentPage. There is no way to continue from version selection into text.
2. Open approved selection from Content, switch source and translation by key, show pinned version and quality state. Do not silently fall back to another chapter or auto-scroll to an invalid offset.
3. Exercise with Playwright against a seeded temporary service and assert persistence after reload. Include component error and empty states.

## Acceptance criteria

- Switch between original and two approved versions
- Stale and pending states distinguishable
- Reader opens correct chapter after reload
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access; preserve edition history and non-book consumers; no browser bearer or filesystem paths

## Required evidence

- Candidate SHA and sanitized proof for switch between original and two approved versions / stale and pending states distinguishable / reader opens correct chapter after reload

## Review questions

- Does the change resolve this observable gap? There is no way to continue from version selection into text.

## Counterexample searches

- switch between original and two approved versions / stale and pending states distinguishable / reader opens correct chapter after reload

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web typecheck","evidenceRef":"docs/progress.md"}`
- `{"id":"local-2","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec vitest run","evidenceRef":"docs/progress.md"}`
- `{"id":"local-3","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec playwright test","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Open approved selection from Content, switch source and translation by key, show pinned version and quality state. Do not silently fall back to another chapter or auto-scroll to an invalid offset. Verify switch between original and two approved versions, stale and pending states distinguishable, reader opens correct chapter after reload. Record versions, observed outcomes and limitations.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record switch outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W4. Unified Media Library · media-core · P0 · complexity medium · lane G, reader and accessibility.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to web/src/reader/** and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
