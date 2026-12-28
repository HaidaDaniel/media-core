# Task 0200 - Choose content by title and edition without entering IDs

State: doing
Owner: codex-daily-library
Mode: mvp
Lane: implementation
Type: feature
Scope: web,docs
Risk: medium
Parallel: false
Depends on: 0182,0190
Tags: daily,library

## Goal

Start Content with a searchable title, edition and source picker. Reuse the staged-book selector and existing deep links. Move raw IDs and connection settings behind an advanced disclosure.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- docs/web-ui.md
- docs/daily-library.md
- web/src/content/ContentPage.tsx
- web/src/content/InboxPicker.tsx
- web/src/content/contentLinks.tsx
- web/src/styles.css
- web/src/library/libraryApi.ts
- web/e2e/watch.spec.ts

## Files allowed to edit

- .tasks/0200-choose-content-by-title-and-edition-without-entering-ids.md
- docs/implementation-plan.md
- docs/progress.md
- web/src/content/**
- web/src/styles.css
- web/src/library/libraryApi.ts
- web/e2e/content*.ts
- web/e2e/reader.spec.ts
- web/e2e/watch.spec.ts
- docs/web-ui.md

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
2. Start Content with a searchable title, edition and source picker. Reuse the staged-book selector and existing deep links. Move raw IDs and connection settings behind an advanced disclosure.
3. Exercise the negative cases and record the committed candidate and results.

## Acceptance criteria

- From Content find a Cyrillic alias, distinguish two book editions and select the requested source. Choose a staged file or read an existing copy without copying an ID.
- Use actual source language or require an explicit choice. Do not silently apply ja to other books. Never start a live download, scan or translation on selection.
- Preserve the unconfigured, missing, empty and stale-target states. Existing work and inbox links still validate the edition. Switching book cancels stale responses and protects entered text.
- At 360 px the first primary control is the picker or the correct recovery action. Distinguish local flags from last confirmed worker activity.

## Correctness assumptions

- An existing catalog can contain incomplete metadata, old revisions and multiple editions.

## Invariants

- Keep existing routes, manual history, publication choices and backups compatible.
- Use disposable state and local fixtures. Do not contact external providers or start real jobs.

## Required evidence

- Focused regression, candidate-bound required checks and a sanitized observation of the failure path.

## Review questions

- What happens when the data changes while this screen or operation is open?
- Does the change keep the following guarantee? From Content find a Cyrillic alias, distinguish two book editions and select the requested source. Choose a staged file or read an existing copy without copying an ID.

## Counterexample searches

- Preserve the unconfigured, missing, empty and stale-target states. Existing work and inbox links still validate the edition. Switching book cancels stale responses and protects entered text.
- At 360 px the first primary control is the picker or the correct recovery action. Distinguish local flags from last confirmed worker activity.

## Verification

- `{"id":"plan","type":"automated","required":true,"environment":"local","profile":"report","command":"git diff --check HEAD~1 HEAD && python3 scripts/check-planning.py","evidenceRef":"docs/progress.md"}`
- `{"id":"web","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec tsc --noEmit && pnpm --dir web exec vitest run","evidenceRef":"docs/progress.md"}`
- `{"id":"journey","type":"automated","required":true,"environment":"local","profile":"integration","command":"pnpm --dir web exec playwright test content watch.spec.ts reader.spec.ts","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Update docs/progress.md with evidence and remaining limits. Keep the inventory in sync.

## Notes

- Milestone: Daily. Required checks are planned and none is claimed to pass today.
