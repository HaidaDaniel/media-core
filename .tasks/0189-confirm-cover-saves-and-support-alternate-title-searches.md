# Task 0189 - Confirm cover saves and support alternate title searches

State: review
Owner: codex-cover-ui
Mode: mvp
Lane: implementation
Type: feature
Scope: web,docs
Risk: medium
Parallel: false
Depends on: 0188
Tags: ui,covers

## Goal

Let the user search by a different title and see when a cover was actually saved.

## Context files

- AGENTS.md
- docs/web-ui.md
- docs/decisions.md
- docs/engineering/artwork-providers.md
- web/src/artwork/CoverPicker.tsx
- web/src/artwork/FindMissingCovers.tsx
- web/src/artwork/artworkApi.ts
- web/src/work/WorkPage.tsx
- web/src/add/QuickAddPage.tsx
- web/src/shell/Shell.tsx
- web/src/styles.css

## Files allowed to edit

- .tasks/0189-confirm-cover-saves-and-support-alternate-title-searches.md
- docs/implementation-plan.md
- docs/progress.md
- docs/web-ui.md
- web/src/ui/Notifications.tsx
- web/src/ui/Notifications.test.tsx
- web/src/shell/Shell.tsx
- web/src/styles.css
- web/src/artwork/CoverPicker.tsx
- web/src/artwork/CoverPicker.test.tsx
- web/src/artwork/FindMissingCovers.tsx
- web/src/library/LibraryView.test.tsx
- web/src/work/WorkPage.tsx
- web/src/add/QuickAddPage.tsx
- web/src/add/QuickAddCover.test.tsx

## Files forbidden to edit

- .agentic/**
- .github/**
- internal/**
- deploy/**
- narou-transfer/**

## Steps

1. Confirm the current search title and missing feedback
2. Make the query editable with existing title choices and a light medium selector
3. Share accessible feedback in the authenticated shell
4. Check the release on a disposable catalog

## Acceptance criteria

- Explicitly search with a saved alias or temporary text without renaming the work
- Choose among available editions or a search medium for an untyped work
- Only a successful selection request shows saved feedback for work edition batch and Quick Add
- A draft and a failed attachment are distinguishable and navigation stays usable
- No automatic provider calls

## Invariants

- Bounded explicit lookups and no new hosts
- No automatic cover selection or replacement
- No production catalog writes by verification
- No dependencies or changes to providers

## Required evidence

- Web tests and isolated Chromium run including mobile

## Review questions

- Can an earlier search be selected after the query changes
- Does a failed or deferred selection appear to succeed

## Counterexample searches

- Different localized and romanized results
- Missing media kind
- Cancelled picker or stale candidates
- Rejected attachment after successful work creation

## Verification

- `{"id":"plan","type":"automated","required":true,"environment":"local","profile":"report","command":"git diff --check HEAD~1 HEAD && python3 scripts/check-planning.py","evidenceRef":"docs/progress.md"}`
- `{"id":"web","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec tsc --noEmit && pnpm --dir web exec vitest run src/ui src/shell src/artwork src/library src/add src/work src/edition","evidenceRef":"docs/progress.md"}`
- `{"id":"browser","type":"manual","required":true,"environment":"local","profile":"integration","instruction":"Verify a packaged candidate on an isolated catalog. Exercise manual alternative title search, selection confirmation, batch and quick add, and mobile layout. Use only public fixtures and never write the personal catalog.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Document explicit query controls and notice lifetime
- Record planning and verification

## Notes

- Milestone: W1. Follow-up to the operator cover hotfix workflow. Keep the personal catalog unchanged.
