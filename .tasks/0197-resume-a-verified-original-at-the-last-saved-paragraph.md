# Task 0197 - Resume a verified original at the last saved paragraph

State: todo
Owner: none
Mode: mvp
Lane: implementation
Type: feature
Scope: web,docs
Risk: medium
Parallel: false
Depends on: 0164,0166,0196
Tags: daily,library

## Goal

Use the 0164 session API to continue an original before the translation UI is available. Share the client and controls with 0165.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- docs/web-ui.md
- docs/daily-library.md
- web/src/reader/Reader.tsx
- web/src/reader/ReaderFrame.tsx
- web/e2e/reader.spec.ts
- web/src/styles.css
- web/src/work/WorkPage.tsx
- web/src/content/ContentPage.tsx
- web/src/library/LibraryPage.tsx

## Files allowed to edit

- .tasks/0197-resume-a-verified-original-at-the-last-saved-paragraph.md
- docs/implementation-plan.md
- docs/progress.md
- web/src/reader/**
- web/src/styles.css
- web/e2e/reader*.ts
- docs/web-ui.md
- web/src/work/WorkPage.tsx
- web/src/content/ContentPage.tsx
- web/src/library/LibraryPage.tsx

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
2. Use the 0164 session API to continue an original before the translation UI is available. Share the client and controls with 0165.
3. Exercise the negative cases and record the committed candidate and results.

## Acceptance criteria

- From the work page one action returns to the last acknowledged paragraph after reload, device change, new font size or orientation. Explicit deep links win over saved position.
- Show saving, saved, failed and conflict states. Flush on navigation and visibility changes, debounce scroll and keep a retryable unsaved position if the final request is lost.
- Device B must not overwrite a fresher save on A. Offer reload or an explicit superseding save. Never store book text or credentials in the browser.
- A changed edition, version or digest requires a visible relocation choice. Opening, preloading, short visits or clicking Back never mark a chapter finished.

## Correctness assumptions

- An existing catalog can contain incomplete metadata, old revisions and multiple editions.

## Invariants

- Keep existing routes, manual history, publication choices and backups compatible.
- Use disposable state and local fixtures. Do not contact external providers or start real jobs.

## Required evidence

- Focused regression, candidate-bound required checks and a sanitized observation of the failure path.

## Review questions

- What happens when the data changes while this screen or operation is open?
- Does the change keep the following guarantee? From the work page one action returns to the last acknowledged paragraph after reload, device change, new font size or orientation. Explicit deep links win over saved position.

## Counterexample searches

- Device B must not overwrite a fresher save on A. Offer reload or an explicit superseding save. Never store book text or credentials in the browser.
- A changed edition, version or digest requires a visible relocation choice. Opening, preloading, short visits or clicking Back never mark a chapter finished.

## Verification

- `{"id":"plan","type":"automated","required":true,"environment":"local","profile":"report","command":"git diff --check HEAD~1 HEAD && python3 scripts/check-planning.py","evidenceRef":"docs/progress.md"}`
- `{"id":"web","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec tsc --noEmit && pnpm --dir web exec vitest run","evidenceRef":"docs/progress.md"}`
- `{"id":"devices","type":"automated","required":true,"environment":"local","profile":"integration","command":"pnpm --dir web exec playwright test reader","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Update docs/progress.md with evidence and remaining limits. Keep the inventory in sync.

## Notes

- Milestone: Daily. Required checks are planned and none is claimed to pass today.
