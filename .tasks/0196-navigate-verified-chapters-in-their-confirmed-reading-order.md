# Task 0196 - Navigate verified chapters in their confirmed reading order

State: todo
Owner: none
Mode: mvp
Lane: implementation
Type: bugfix
Scope: internal,web,docs
Risk: medium
Parallel: false
Depends on: 0120,0160,0161
Tags: daily,library

## Goal

Use confirmed presentation order for the start link, contents, display labels, adjacent chapters and keyboard navigation. Keep old numbered URLs valid.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- docs/web-ui.md
- docs/daily-library.md
- internal/library/chapter_keys.go
- internal/library/chapter_keys_test.go
- internal/app/reader.go
- web/src/reader/OriginalLinks.tsx
- internal/httpapi/browser_library.go
- docs/application-contract.md
- web/src/styles.css
- internal/app/library_api.go

## Files allowed to edit

- .tasks/0196-navigate-verified-chapters-in-their-confirmed-reading-order.md
- docs/implementation-plan.md
- docs/progress.md
- internal/library/summaries_reader*.go
- internal/app/reader*.go
- internal/httpapi/reader*.go
- internal/httpapi/browser_library.go
- docs/application-contract.md
- web/src/reader/**
- web/src/styles.css
- web/e2e/reader*.ts
- docs/web-ui.md
- internal/library/chapter_keys*.go
- internal/app/library_api.go
- web/src/content/contentApi.ts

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
2. Use confirmed presentation order for the start link, contents, display labels, adjacent chapters and keyboard navigation. Keep old numbered URLs valid.
3. Exercise the negative cases and record the committed candidate and results.

## Acceptance criteria

- Verify immutable inventory and bytes before applying presentation order. Use a source-scoped key and pin the generation across pages. Never derive an external ID from a label.
- A fixture ordered 15, 1, 8, 9, 16, 3 starts at the prologue. From 1 the next chapter has label 1.5 and alias 8. Previous is reversible across page boundaries.
- A simultaneous reorder must not mix generations. Missing membership, duplicate aliases, digest mismatches and ambiguous order never select an unrelated chapter.
- Old numbered deep links still open exactly their member. TOC and prefetch do not write manual progress. Check 360 and 1280 px.

## Correctness assumptions

- An existing catalog can contain incomplete metadata, old revisions and multiple editions.

## Invariants

- Keep existing routes, manual history, publication choices and backups compatible.
- Use disposable state and local fixtures. Do not contact external providers or start real jobs.

## Required evidence

- Focused regression, candidate-bound required checks and a sanitized observation of the failure path.

## Review questions

- What happens when the data changes while this screen or operation is open?
- Does the change keep the following guarantee? Verify immutable inventory and bytes before applying presentation order. Use a source-scoped key and pin the generation across pages. Never derive an external ID from a label.

## Counterexample searches

- A simultaneous reorder must not mix generations. Missing membership, duplicate aliases, digest mismatches and ambiguous order never select an unrelated chapter.
- Old numbered deep links still open exactly their member. TOC and prefetch do not write manual progress. Check 360 and 1280 px.

## Verification

- `{"id":"plan","type":"automated","required":true,"environment":"local","profile":"report","command":"git diff --check HEAD~1 HEAD && python3 scripts/check-planning.py","evidenceRef":"docs/progress.md"}`
- `{"id":"service","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/library ./internal/app ./internal/httpapi","evidenceRef":"docs/progress.md"}`
- `{"id":"web","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec tsc --noEmit && pnpm --dir web exec vitest run","evidenceRef":"docs/progress.md"}`
- `{"id":"journey","type":"automated","required":true,"environment":"local","profile":"integration","command":"pnpm --dir web exec playwright test reader","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Update docs/progress.md with evidence and remaining limits. Keep the inventory in sync.

## Notes

- Milestone: Daily. Required checks are planned and none is claimed to pass today.
