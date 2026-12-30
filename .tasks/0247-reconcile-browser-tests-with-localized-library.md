# Task 0247 - Verify localized reading links, library titles and both Watcher panels

State: doing
Owner: codex-next
Mode: mvp
Lane: implementation
Type: bugfix
Scope: web,docs,tasks
Risk: medium
Parallel: false
Depends on: 0193,0246
Tags: web,acceptance

## Goal

Repair six browser acceptance failures observed in run 52710648749 on 9947393. Verify the actual user journeys through the packaged app with isolated seeds.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/implementation-plan.md
- web/playwright.config.ts
- web/src/reader/OriginalLinks.tsx
- web/src/library/WorkCardView.tsx
- web/src/work/WorkPage.tsx
- web/src/edition/EditionPage.tsx

## Files allowed to edit

- .tasks/0247-reconcile-browser-tests-with-localized-library.md
- docs/implementation-plan.md
- docs/progress.md
- web/e2e/contentDownloads.spec.ts
- web/e2e/contentInbox.spec.ts
- web/e2e/contentPicker.spec.ts
- web/e2e/library.spec.ts
- web/e2e/watch.spec.ts

## Files forbidden to edit

- .github/**
- .agentic/**
- deploy/**
- narou-transfer/**
- web/src/**

## Steps

1. Compare the failing assertions to the seeded languages, title policy and monitoring layout.
2. Require the right localized label and retain reading, retry, duplicate, sparse and monitoring checks. Verify both panels at mobile width.
3. Run the complete browser suite on the committed candidate. Investigate product failures separately.

## Acceptance criteria

- Users can find a book by both names, open its local title and identify its Japanese name.
- Local and downloaded originals open correctly. Both Watcher panels fit the viewport before disconnect.

## Invariants

- No skipped assertions, longer timeouts, retries or CI changes. Local synthetic state only.

## Review questions

- Can an absent localized link or an overflowing second panel escape detection?

## Counterexample searches

- Verify the missing original case independently of its label. Check the alias when the heading is localized.

## Verification

- `{"id":"planning","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"python3 scripts/check-planning.py","evidenceRef":"docs/progress.md"}`
- `{"id":"browser","type":"automated","required":true,"environment":"local","profile":"integration","command":"pnpm --dir web exec playwright test","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Add to docs/implementation-plan.md and record results in docs/progress.md.

## Notes

- Milestone: W6. Tests are planned and none is claimed to pass today.
