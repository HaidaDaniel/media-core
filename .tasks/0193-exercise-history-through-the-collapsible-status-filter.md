# Task 0193 - Exercise history through the collapsible status filter

State: doing
Owner: codex-daily-library
Mode: mvp
Lane: implementation
Type: test
Scope: web,docs
Risk: low
Parallel: false
Depends on: 0192
Tags: daily,library

## Goal

Exercise the retained anime history using the actual keyboard path through Filters.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- docs/web-ui.md
- web/src/library/LibraryPage.tsx
- web/e2e/history.spec.ts

## Files allowed to edit

- .tasks/0193-exercise-history-through-the-collapsible-status-filter.md
- docs/implementation-plan.md
- docs/progress.md
- web/e2e/history.spec.ts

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
2. Exercise the retained anime history using the actual keyboard path through Filters.
3. Exercise the negative cases and record the committed candidate and results.

## Acceptance criteria

- Use the alias and then the dropped status to find the item.
- Removing the status restores the catalog.
- The feed and retained opinions remain intact.

## Correctness assumptions

- An existing catalog can contain incomplete metadata, old revisions and multiple editions.

## Invariants

- Keep existing routes, manual history, publication choices and backups compatible.
- Use disposable state and local fixtures. Do not contact external providers or start real jobs.

## Required evidence

- Focused regression, candidate-bound required checks and a sanitized observation of the failure path.

## Review questions

- What happens when the data changes while this screen or operation is open?
- Does the change keep the following guarantee? Use the alias and then the dropped status to find the item.

## Counterexample searches

- Removing the status restores the catalog.
- The feed and retained opinions remain intact.

## Verification

- `{"id":"plan","type":"automated","required":true,"environment":"local","profile":"report","command":"git diff --check HEAD~1 HEAD && python3 scripts/check-planning.py","evidenceRef":"docs/progress.md"}`
- `{"id":"browser","type":"automated","required":true,"environment":"local","profile":"integration","command":"pnpm --dir web exec playwright test history.spec.ts","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Update docs/progress.md with evidence and remaining limits. Keep the inventory in sync.

## Notes

- Milestone: Daily. Required checks are planned and none is claimed to pass today.
