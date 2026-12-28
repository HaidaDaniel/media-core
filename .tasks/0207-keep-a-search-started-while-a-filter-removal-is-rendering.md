# Task 0207 - Keep a search started while a filter removal is rendering

State: doing
Owner: codex-daily-library
Mode: mvp
Lane: implementation
Type: bugfix
Scope: web,docs
Risk: medium
Parallel: false
Depends on: 0192,0193
Tags: daily,library

## Goal

Prevent an unrelated filter navigation from discarding characters typed while the catalog rerenders.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- docs/web-ui.md
- web/src/library/LibraryPage.tsx
- web/src/library/library.test.tsx
- web/e2e/dark-ui.spec.ts

## Files allowed to edit

- .tasks/0207-keep-a-search-started-while-a-filter-removal-is-rendering.md
- docs/implementation-plan.md
- docs/progress.md
- web/src/library/LibraryPage.tsx
- web/src/library/library.test.tsx
- web/e2e/dark-ui.spec.ts

## Files forbidden to edit

- .agentic/**
- .github/**
- deploy/**
- AGENTS.md
- package.json
- pnpm-lock.yaml
- web/package.json
- web/pnpm-lock.yaml

## Steps

1. Reproduce the first case on a disposable catalog and add a regression test.
2. Prevent an unrelated filter navigation from discarding characters typed while the catalog rerenders.
3. Exercise the negative cases and record the committed candidate and results.

## Acceptance criteria

- Use a deterministic case where filter removal and a new search edit occur in the same turn. Keep the edit through URL synchronization and observe the filtered result.
- Retain Back and Forward restoring the committed query and tag. Tag removal, Reset, trailing spaces and title edits still work.
- Keep the mobile empty-state check immediately after filter removal. Assert the typed value and URL too.
- No sleeps, weakened assertions, arbitrary timeout increases or blanket retries.

## Correctness assumptions

- An existing catalog can contain incomplete metadata, old revisions and multiple editions.

## Invariants

- Keep existing routes, manual history, publication choices and backups compatible.
- Use disposable state and local fixtures. Do not contact external providers or start real jobs.

## Required evidence

- Focused regression, candidate-bound required checks and a sanitized observation of the failure path.

## Review questions

- What happens when the data changes while this screen or operation is open?
- Does the change keep the following guarantee? Use a deterministic case where filter removal and a new search edit occur in the same turn. Keep the edit through URL synchronization and observe the filtered result.

## Counterexample searches

- Keep the mobile empty-state check immediately after filter removal. Assert the typed value and URL too.
- No sleeps, weakened assertions, arbitrary timeout increases or blanket retries.

## Verification

- `{"id":"plan","type":"automated","required":true,"environment":"local","profile":"report","command":"git diff --check HEAD~1 HEAD && python3 scripts/check-planning.py","evidenceRef":"docs/progress.md"}`
- `{"id":"web","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec tsc --noEmit && pnpm --dir web exec vitest run","evidenceRef":"docs/progress.md"}`
- `{"id":"browser","type":"automated","required":true,"environment":"local","profile":"integration","command":"pnpm --dir web exec playwright test dark-ui.spec.ts library.spec.ts history.spec.ts","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Update docs/progress.md with evidence and remaining limits. Keep the inventory in sync.

## Notes

- Milestone: Daily. Required checks are planned and none is claimed to pass today.
