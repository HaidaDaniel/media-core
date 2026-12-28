# Task 0198 - Open recent reading or a saved shelf directly from Library

State: todo
Owner: none
Mode: mvp
Lane: implementation
Type: feature
Scope: internal,web,docs
Risk: medium
Parallel: false
Depends on: 0195,0197
Tags: daily,library

## Goal

Show one compact Continue reading action on an unfiltered library plus In progress and Saved views backed by real observations.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- docs/web-ui.md
- docs/daily-library.md
- web/src/library/LibraryPage.tsx
- web/e2e/dark-ui.spec.ts
- internal/httpapi/browser_library.go
- web/src/reader/OriginalLinks.tsx
- web/src/styles.css
- web/e2e/library.spec.ts

## Files allowed to edit

- .tasks/0198-open-recent-reading-or-a-saved-shelf-directly-from-library.md
- docs/implementation-plan.md
- docs/progress.md
- internal/store/reading_anchor*.go
- internal/app/reading_anchor*.go
- internal/httpapi/reader*.go
- internal/httpapi/browser_library.go
- web/src/library/**
- web/src/reader/OriginalLinks.tsx
- web/src/styles.css
- web/e2e/reader*.ts
- web/e2e/library.spec.ts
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
2. Show one compact Continue reading action on an unfiltered library plus In progress and Saved views backed by real observations.
3. Exercise the negative cases and record the committed candidate and results.

## Acceptance criteria

- Look up recent anchors across the library with a bounded summary query, including a work beyond the first page. A direct link names the work, edition, language and chapter. Keep the full search available.
- Use existing URL filters for status and intention. On search and on a filtered page, prioritize matching results. With no anchors, hide the section. With no content root, manual tracking still works.
- No per-card edition or manifest request. At 360 by 740 the continuation action and first result are reachable without a wall of controls. Preserve 0192 on a clean catalog.
- Do not offer a guessed position for a new edition or silently swap a changed revision. A slow summary never replaces newer results or blocks search.

## Correctness assumptions

- An existing catalog can contain incomplete metadata, old revisions and multiple editions.

## Invariants

- Keep existing routes, manual history, publication choices and backups compatible.
- Use disposable state and local fixtures. Do not contact external providers or start real jobs.

## Required evidence

- Focused regression, candidate-bound required checks and a sanitized observation of the failure path.

## Review questions

- What happens when the data changes while this screen or operation is open?
- Does the change keep the following guarantee? Look up recent anchors across the library with a bounded summary query, including a work beyond the first page. A direct link names the work, edition, language and chapter. Keep the full search available.

## Counterexample searches

- No per-card edition or manifest request. At 360 by 740 the continuation action and first result are reachable without a wall of controls. Preserve 0192 on a clean catalog.
- Do not offer a guessed position for a new edition or silently swap a changed revision. A slow summary never replaces newer results or blocks search.

## Verification

- `{"id":"plan","type":"automated","required":true,"environment":"local","profile":"report","command":"git diff --check HEAD~1 HEAD && python3 scripts/check-planning.py","evidenceRef":"docs/progress.md"}`
- `{"id":"service","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/store ./internal/app ./internal/httpapi","evidenceRef":"docs/progress.md"}`
- `{"id":"web","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec tsc --noEmit && pnpm --dir web exec vitest run","evidenceRef":"docs/progress.md"}`
- `{"id":"journey","type":"automated","required":true,"environment":"local","profile":"integration","command":"pnpm --dir web exec playwright test library.spec.ts reader dark-ui.spec.ts","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Update docs/progress.md with evidence and remaining limits. Keep the inventory in sync.

## Notes

- Milestone: Daily. Required checks are planned and none is claimed to pass today.
