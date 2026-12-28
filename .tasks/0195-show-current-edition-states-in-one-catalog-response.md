# Task 0195 - Show current edition states in one catalog response

State: doing
Owner: codex-daily-library
Mode: mvp
Lane: implementation
Type: feature
Scope: internal,web,docs
Risk: medium
Parallel: false
Depends on: 0192,0193
Tags: daily,library

## Goal

Reuse the current status and intention already loaded for the catalog. Eliminate browser requests for each edition detail and label saved editions.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- docs/web-ui.md
- internal/store/consumption.go
- internal/store/intention.go
- web/src/library/libraryApi.ts
- internal/app/contracts.go
- internal/app/library.go
- internal/app/library_test.go
- internal/store/library.go

## Files allowed to edit

- .tasks/0195-show-current-edition-states-in-one-catalog-response.md
- docs/implementation-plan.md
- docs/progress.md
- internal/app/contracts.go
- internal/app/library.go
- internal/app/library_test.go
- internal/store/library.go
- internal/store/library_test.go
- web/src/library/LibraryPage.tsx
- web/src/library/WorkCardView.tsx
- web/src/library/libraryApi.ts
- web/src/library/library.test.tsx
- web/src/library/LibraryView.test.tsx
- web/e2e/library.spec.ts
- web/e2e/dark-ui.spec.ts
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
2. Reuse the current status and intention already loaded for the catalog. Eliminate browser requests for each edition detail and label saved editions.
3. Exercise the negative cases and record the committed candidate and results.

## Acceptance criteria

- Catalog summaries carry separate consumption and intention values using the existing filter semantics. Keep other summary payloads compatible.
- Loading a catalog with multiple editions makes no individual edition detail requests. Count real requests in Chromium.
- A saved unread edition remains distinct from a completed adaptation. Check state retraction and return from a detail view.
- Missing optional state on an old payload shows unknown and never borrows a badge from another edition.

## Correctness assumptions

- An existing catalog can contain incomplete metadata, old revisions and multiple editions.

## Invariants

- Keep existing routes, manual history, publication choices and backups compatible.
- Use disposable state and local fixtures. Do not contact external providers or start real jobs.

## Required evidence

- Focused regression, candidate-bound required checks and a sanitized observation of the failure path.

## Review questions

- What happens when the data changes while this screen or operation is open?
- Does the change keep the following guarantee? Catalog summaries carry separate consumption and intention values using the existing filter semantics. Keep other summary payloads compatible.

## Counterexample searches

- A saved unread edition remains distinct from a completed adaptation. Check state retraction and return from a detail view.
- Missing optional state on an old payload shows unknown and never borrows a badge from another edition.

## Verification

- `{"id":"plan","type":"automated","required":true,"environment":"local","profile":"report","command":"git diff --check HEAD~1 HEAD && python3 scripts/check-planning.py","evidenceRef":"docs/progress.md"}`
- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/store ./internal/app ./internal/cli ./internal/mcp ./tests/contracts && go test -count=1 ./internal/httpapi -run TestHTTPLibrary","evidenceRef":"docs/progress.md"}`
- `{"id":"web","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec tsc --noEmit && pnpm --dir web exec vitest run","evidenceRef":"docs/progress.md"}`
- `{"id":"browser","type":"automated","required":true,"environment":"local","profile":"integration","command":"pnpm --dir web exec playwright test library.spec.ts dark-ui.spec.ts history.spec.ts","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Update docs/progress.md with evidence and remaining limits. Keep the inventory in sync.

## Notes

- Milestone: Daily. Required checks are planned and none is claimed to pass today.
