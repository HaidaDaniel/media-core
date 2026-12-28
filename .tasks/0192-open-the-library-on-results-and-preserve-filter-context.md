# Task 0192 - Open the library on results and preserve filter context

State: doing
Owner: codex-daily-library
Mode: mvp
Lane: implementation
Type: feature
Scope: web,docs
Risk: medium
Parallel: false
Depends on: 0191
Tags: daily,library

## Goal

Make the first result usable on phones, keep one catalog search and restore the selected link on return.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- docs/web-ui.md
- web/src/library/LibraryPage.tsx
- web/src/library/WorkCardView.tsx
- web/src/library/library.test.tsx
- web/src/library/LibraryView.test.tsx

## Files allowed to edit

- .tasks/0192-open-the-library-on-results-and-preserve-filter-context.md
- docs/implementation-plan.md
- docs/progress.md
- docs/web-ui.md
- web/src/library/LibraryPage.tsx
- web/src/library/WorkCardView.tsx
- web/src/library/library.test.tsx
- web/src/library/LibraryView.test.tsx
- web/src/shell/Shell.tsx
- web/src/styles.css
- web/e2e/library.spec.ts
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
2. Make the first result usable on phones, keep one catalog search and restore the selected link on return.
3. Exercise the negative cases and record the committed candidate and results.

## Acceptance criteria

- At 360 by 740 the first result starts in the top half, without page overflow. Keep dark grid and list, Add work and global search outside Library.
- Advanced controls collapse behind an accessible Filters button. Show removable active filters. Retain all supported fields.
- An empty unfiltered catalog leads to Quick add. A filtered miss offers reset.
- A work tag changes only the tag, including while a title edit is pending. Keep sort, page size and view.
- Back from a work or edition restores the correct visible link and loaded range without losing the scroll position. A removed link must not focus an unrelated card.

## Correctness assumptions

- An existing catalog can contain incomplete metadata, old revisions and multiple editions.

## Invariants

- Keep existing routes, manual history, publication choices and backups compatible.
- Use disposable state and local fixtures. Do not contact external providers or start real jobs.

## Required evidence

- Focused regression, candidate-bound required checks and a sanitized observation of the failure path.

## Review questions

- What happens when the data changes while this screen or operation is open?
- Does the change keep the following guarantee? At 360 by 740 the first result starts in the top half, without page overflow. Keep dark grid and list, Add work and global search outside Library.

## Counterexample searches

- A work tag changes only the tag, including while a title edit is pending. Keep sort, page size and view.
- Back from a work or edition restores the correct visible link and loaded range without losing the scroll position. A removed link must not focus an unrelated card.

## Verification

- `{"id":"plan","type":"automated","required":true,"environment":"local","profile":"report","command":"git diff --check HEAD~1 HEAD && python3 scripts/check-planning.py","evidenceRef":"docs/progress.md"}`
- `{"id":"web","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec tsc --noEmit && pnpm --dir web exec vitest run","evidenceRef":"docs/progress.md"}`
- `{"id":"browser","type":"automated","required":true,"environment":"local","profile":"integration","command":"pnpm --dir web exec playwright test dark-ui.spec.ts library.spec.ts","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Update docs/progress.md with evidence and remaining limits. Keep the inventory in sync.

## Notes

- Milestone: Daily. Required checks are planned and none is claimed to pass today.
