# Task 0202 - Map manual translations to selected chapters before import

State: todo
Owner: none
Mode: mvp
Lane: implementation
Type: feature
Scope: web,docs
Risk: medium
Parallel: false
Depends on: 0139,0194,0196,0200
Tags: daily,library

## Goal

Replace the chapter-one form with explicit mapping and preview using 0139. Keep the same controls reusable for corrections in 0148 without depending on a live worker.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- docs/web-ui.md
- docs/daily-library.md
- internal/app/library_import.go
- web/src/content/ContentPage.tsx
- web/src/content/contentApi.ts
- web/src/content/content.test.tsx
- web/src/styles.css

## Files allowed to edit

- .tasks/0202-map-manual-translations-to-selected-chapters-before-import.md
- docs/implementation-plan.md
- docs/progress.md
- web/src/content/ContentPage*.tsx
- web/src/content/Translation*.tsx
- web/src/content/translation*.ts
- web/src/content/contentApi.ts
- web/src/content/content.test.tsx
- web/e2e/translation*.ts
- web/src/styles.css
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
2. Replace the chapter-one form with explicit mapping and preview using 0139. Keep the same controls reusable for corrections in 0148 without depending on a live worker.
3. Exercise the negative cases and record the committed candidate and results.

## Acceptance criteria

- Preview source, edition, language, revision, chosen key and label. Cover sparse aliases, a prologue and an extra. No automatic map by array position.
- Distinguish identical replay, changed sibling and correction of an explicit parent. A successful result refreshes the chosen edition only. Never publish on import.
- Keep typed text after a conflict, stale parent, changed source, lost response or rejected selection. Require an explicit new version for changed input.
- Run the session round trip on disposable fixtures. Verify the original remains readable and no provider or inference is contacted.

## Correctness assumptions

- An existing catalog can contain incomplete metadata, old revisions and multiple editions.

## Invariants

- Keep existing routes, manual history, publication choices and backups compatible.
- Use disposable state and local fixtures. Do not contact external providers or start real jobs.

## Required evidence

- Focused regression, candidate-bound required checks and a sanitized observation of the failure path.

## Review questions

- What happens when the data changes while this screen or operation is open?
- Does the change keep the following guarantee? Preview source, edition, language, revision, chosen key and label. Cover sparse aliases, a prologue and an extra. No automatic map by array position.

## Counterexample searches

- Keep typed text after a conflict, stale parent, changed source, lost response or rejected selection. Require an explicit new version for changed input.
- Run the session round trip on disposable fixtures. Verify the original remains readable and no provider or inference is contacted.

## Verification

- `{"id":"plan","type":"automated","required":true,"environment":"local","profile":"report","command":"git diff --check HEAD~1 HEAD && python3 scripts/check-planning.py","evidenceRef":"docs/progress.md"}`
- `{"id":"web","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec tsc --noEmit && pnpm --dir web exec vitest run","evidenceRef":"docs/progress.md"}`
- `{"id":"journey","type":"automated","required":true,"environment":"local","profile":"integration","command":"pnpm --dir web exec playwright test translation content.spec.ts","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Update docs/progress.md with evidence and remaining limits. Keep the inventory in sync.

## Notes

- Milestone: Daily. Required checks are planned and none is claimed to pass today.
