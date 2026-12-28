# Task 0204 - Review and publish manual chapters without a translation worker

State: todo
Owner: none
Mode: mvp
Lane: implementation
Type: feature
Scope: internal,web,docs
Risk: high
Parallel: false
Depends on: 0138,0139,0162,0163,0202
Tags: daily,library

## Goal

Let the owner review manual chapter versions, confirm an exact selection for the reader, replace it and roll back without a worker.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- docs/web-ui.md
- docs/daily-library.md
- internal/app/library_api.go
- web/src/content/ContentPage.tsx
- web/src/content/contentApi.ts
- web/src/styles.css
- docs/application-contract.md

## Files allowed to edit

- .tasks/0204-review-and-publish-manual-chapters-without-a-translation-worker.md
- docs/implementation-plan.md
- docs/progress.md
- internal/app/translation_review*.go
- internal/httpapi/browser_library*.go
- internal/httpapi/translation_review*.go
- internal/library/publication*.go
- web/src/content/ContentPage*.tsx
- web/src/content/Translation*.tsx
- web/src/content/translation*.ts
- web/src/content/contentApi.ts
- web/src/reader/**
- web/e2e/translation*.ts
- web/src/styles.css
- docs/web-ui.md
- docs/application-contract.md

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
2. Let the owner review manual chapter versions, confirm an exact selection for the reader, replace it and roll back without a worker.
3. Exercise the negative cases and record the committed candidate and results.

## Acceptance criteria

- Import two manual versions. Only the owner review screen may preview unselected text. Normal reading and readable counts must continue to use published choices alone.
- Show edition, source, chapter key, language, origin, old and proposed version, differences and revision freshness. Require explicit confirmation of the chosen subset before any publication.
- Reuse the 0138 publication history and selected-reader service. Enforce authenticated session, CSRF and compare-and-swap at commit. Reject stale source digests, other editions, missing keys and stale second-tab writes without partial updates.
- In a real browser import, publish one chapter, read it, switch versions and roll back. Confirm unrelated keys, languages and the original remain intact after restart. Preserve history and the existing anchor or explain a changed revision.
- No job dispatch or external call. Exercise missing translation and manual rollback from two browser sessions. Reuse these services in later attributed-worker tasks.

## Correctness assumptions

- An existing catalog can contain incomplete metadata, old revisions and multiple editions.

## Invariants

- Keep existing routes, manual history, publication choices and backups compatible.
- Use disposable state and local fixtures. Do not contact external providers or start real jobs.

## Required evidence

- Focused regression, candidate-bound required checks and a sanitized observation of the failure path.

## Review questions

- What happens when the data changes while this screen or operation is open?
- Does the change keep the following guarantee? Import two manual versions. Only the owner review screen may preview unselected text. Normal reading and readable counts must continue to use published choices alone.

## Counterexample searches

- In a real browser import, publish one chapter, read it, switch versions and roll back. Confirm unrelated keys, languages and the original remain intact after restart. Preserve history and the existing anchor or explain a changed revision.
- No job dispatch or external call. Exercise missing translation and manual rollback from two browser sessions. Reuse these services in later attributed-worker tasks.

## Verification

- `{"id":"plan","type":"automated","required":true,"environment":"local","profile":"report","command":"git diff --check HEAD~1 HEAD && python3 scripts/check-planning.py","evidenceRef":"docs/progress.md"}`
- `{"id":"service","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/library ./internal/app ./internal/httpapi","evidenceRef":"docs/progress.md"}`
- `{"id":"web","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec tsc --noEmit && pnpm --dir web exec vitest run","evidenceRef":"docs/progress.md"}`
- `{"id":"journey","type":"automated","required":true,"environment":"local","profile":"integration","command":"pnpm --dir web exec playwright test translation reader","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Update docs/progress.md with evidence and remaining limits. Keep the inventory in sync.

## Notes

- Milestone: Daily. Required checks are planned and none is claimed to pass today.
