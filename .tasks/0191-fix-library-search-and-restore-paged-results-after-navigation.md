# Task 0191 - Fix library search and restore paged results after navigation

State: doing
Owner: codex-qa191
Mode: mvp
Lane: implementation
Type: bugfix
Scope: web,docs,scripts
Risk: medium
Parallel: false
Depends on: 0190
Tags: qa,web,library

## Goal

Fix the four catalog regressions reproduced through browser QA and make planning checks distinguish the APK backlog from runnable cards.

## Context files

- AGENTS.md
- docs/web-ui.md
- docs/task-system.md
- web/src/library/LibraryPage.tsx
- web/src/library/libraryApi.ts
- web/src/library/library.test.tsx
- scripts/check-planning.py

## Files allowed to edit

- .tasks/0191-fix-library-search-and-restore-paged-results-after-navigation.md
- docs/implementation-plan.md
- docs/progress.md
- docs/web-ui.md
- scripts/check-planning.py
- web/src/library/LibraryPage.tsx
- web/src/library/library.test.tsx

## Files forbidden to edit

- .agentic/**
- .github/**
- internal/**
- deploy/**
- narou-transfer/**

## Steps

1. Reproduce on desktop and mobile
2. Keep both search fields intact across delayed URL updates
3. Reset pending pagination on a changed listing
4. Restore loaded results and reading position in the catalog on Back
5. Check backlog separately
6. Verify regressions in tests and Chromium

## Acceptance criteria

- Pausing after a space preserves multiword input
- Typing a title and tag together keeps both filters
- Changing sort while loading a page leaves a usable button and ignores stale data
- Back from a later result restores the loaded range and viewport
- Planning accepts the deferred backlog while rejecting malformed executable cards

## Correctness assumptions

- A reproducer or captured failing observation is usually available but not universally deterministic or economical.
- A plausible hypothesis and a successful patch alone do not establish root cause.

## Invariants

- Preserve existing API and cursor limits
- No real user data edits or external calls during QA
- Keep the backlog deferred and independent of task lifecycle

## Required evidence

- Reproduction observations and automated web checks and packaged browser results in docs/progress.md

## Review questions

- Can a pending query clobber Back or reset
- Can a stale page survive sorting or block a retry
- Can a changed catalog display stale results

## Counterexample searches

- Rapid tag and title edits and whitespace
- Delayed cursor response across sort changes
- Back from multiple pages and a changed catalog

## Verification

- `{"id":"plan","type":"automated","required":true,"environment":"local","profile":"report","command":"git diff --check HEAD~1 HEAD && python3 scripts/check-planning.py","evidenceRef":"docs/progress.md"}`
- `{"id":"web","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec tsc --noEmit && pnpm --dir web exec vitest run","evidenceRef":"docs/progress.md"}`
- `{"id":"browser","type":"manual","required":true,"environment":"local","profile":"integration","instruction":"Use the packaged candidate in Chromium over a disposable catalog. Check mobile and desktop search, filters, delayed pagination and Back from later results. Validate the separate backlog with APK.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Document listing behavior and QA evidence
- Update the inventory and R10 coverage

## Notes

- Milestone: W1. Required checks are planned and none is claimed to pass today.
