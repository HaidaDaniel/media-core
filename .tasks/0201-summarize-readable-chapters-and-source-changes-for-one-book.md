# Task 0201 - Summarize readable chapters and source changes for one book

State: todo
Owner: none
Mode: mvp
Lane: implementation
Type: feature
Scope: internal,web,docs
Risk: medium
Parallel: false
Depends on: 0138,0162,0196,0197
Tags: daily,library

## Goal

Give the work page one book summary with Start or Continue, local availability, saved position and readable translations per language. Defer detailed source tools.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- docs/web-ui.md
- docs/daily-library.md
- internal/app/library_api.go
- internal/library/translations.go
- web/src/work/WorkPage.tsx
- web/src/reader/OriginalLinks.tsx
- internal/httpapi/browser_library.go
- web/src/content/contentApi.ts
- web/src/content/WatchSources.tsx
- web/src/styles.css

## Files allowed to edit

- .tasks/0201-summarize-readable-chapters-and-source-changes-for-one-book.md
- docs/implementation-plan.md
- docs/progress.md
- internal/library/summary*.go
- internal/library/publication*.go
- internal/app/reader*.go
- internal/httpapi/reader*.go
- internal/httpapi/browser_library.go
- web/src/work/WorkPage*.tsx
- web/src/reader/**
- web/src/content/contentApi.ts
- web/src/content/WatchSources.tsx
- web/src/styles.css
- web/e2e/reader*.ts
- docs/application-contract.md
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
2. Give the work page one book summary with Start or Continue, local availability, saved position and readable translations per language. Defer detailed source tools.
3. Exercise the negative cases and record the committed candidate and results.

## Acceptance criteria

- Batch a bounded number of editions. Render 3 editions with 1000 chapters each without downloading all inventories, histories, texts or one full detail per chapter. Count requests and bytes.
- A source with 210 local chapters, 12 selected RU chapters and an empty newer draft still shows 12 readable RU chapters. Show missing keys and stale choices separately from read status.
- Use verified selections and unique keys per language. Never sum across languages or treat a draft as readable. A missing worker cannot prevent local reading.
- For source updates distinguish added, revised, removed and newly readable. Unavailable observations show unknown. No implied read, approval or scan.

## Correctness assumptions

- An existing catalog can contain incomplete metadata, old revisions and multiple editions.

## Invariants

- Keep existing routes, manual history, publication choices and backups compatible.
- Use disposable state and local fixtures. Do not contact external providers or start real jobs.

## Required evidence

- Focused regression, candidate-bound required checks and a sanitized observation of the failure path.

## Review questions

- What happens when the data changes while this screen or operation is open?
- Does the change keep the following guarantee? Batch a bounded number of editions. Render 3 editions with 1000 chapters each without downloading all inventories, histories, texts or one full detail per chapter. Count requests and bytes.

## Counterexample searches

- Use verified selections and unique keys per language. Never sum across languages or treat a draft as readable. A missing worker cannot prevent local reading.
- For source updates distinguish added, revised, removed and newly readable. Unavailable observations show unknown. No implied read, approval or scan.

## Verification

- `{"id":"plan","type":"automated","required":true,"environment":"local","profile":"report","command":"git diff --check HEAD~1 HEAD && python3 scripts/check-planning.py","evidenceRef":"docs/progress.md"}`
- `{"id":"service","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/library ./internal/app ./internal/httpapi","evidenceRef":"docs/progress.md"}`
- `{"id":"web","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec tsc --noEmit && pnpm --dir web exec vitest run","evidenceRef":"docs/progress.md"}`
- `{"id":"journey","type":"automated","required":true,"environment":"local","profile":"integration","command":"pnpm --dir web exec playwright test reader","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Update docs/progress.md with evidence and remaining limits. Keep the inventory in sync.

## Notes

- Milestone: Daily. Required checks are planned and none is claimed to pass today.
