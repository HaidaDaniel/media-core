# Task 0199 - Read large text chapters in verified bounded segments

State: todo
Owner: none
Mode: mvp
Lane: implementation
Type: bugfix
Scope: internal,web,docs
Risk: high
Parallel: false
Depends on: 0160,0161,0196
Tags: daily,library

## Goal

Keep the existing chapter size bound on each response. Add bounded reading for long single-chapter TXT, PDF and EPUB extracts without rewriting published revisions.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- docs/web-ui.md
- docs/daily-library.md
- internal/httpapi/reader_test.go
- internal/library/import_external.go
- internal/library/summaries_reader.go
- web/src/reader/Reader.tsx
- internal/httpapi/browser_library.go
- docs/application-contract.md
- web/src/styles.css
- web/src/content/contentInbox.tsx

## Files allowed to edit

- .tasks/0199-read-large-text-chapters-in-verified-bounded-segments.md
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
- internal/library/import_external*.go
- internal/library/inbox*.go
- web/src/content/contentInbox.tsx
- web/src/content/InboxPicker*.tsx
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
2. Keep the existing chapter size bound on each response. Add bounded reading for long single-chapter TXT, PDF and EPUB extracts without rewriting published revisions.
3. Exercise the negative cases and record the committed candidate and results.

## Acceptance criteria

- Reproduce 2 MiB plus one with the original revision first. Cover exact boundary, a multibyte character split, a long single paragraph, a corrupt tail and a canceled read.
- Delivery validates the full original before exposing text. No arbitrary path or unchecked byte range. Keep memory and response sizes bounded and handle a missing volume without writes.
- Consecutive windows reconstruct all text without overlap, gaps or replacement characters. Preserve stable chapter keys, logical offsets and normal links. Verify Back and restoring a paragraph across windows.
- Retain the legacy full-response size test. Describe any unsupported content before confirmation and give a precise recovery action instead of an infinite Retry.

## Correctness assumptions

- An existing catalog can contain incomplete metadata, old revisions and multiple editions.

## Invariants

- Keep existing routes, manual history, publication choices and backups compatible.
- Use disposable state and local fixtures. Do not contact external providers or start real jobs.

## Required evidence

- Focused regression, candidate-bound required checks and a sanitized observation of the failure path.

## Review questions

- What happens when the data changes while this screen or operation is open?
- Does the change keep the following guarantee? Reproduce 2 MiB plus one with the original revision first. Cover exact boundary, a multibyte character split, a long single paragraph, a corrupt tail and a canceled read.

## Counterexample searches

- Consecutive windows reconstruct all text without overlap, gaps or replacement characters. Preserve stable chapter keys, logical offsets and normal links. Verify Back and restoring a paragraph across windows.
- Retain the legacy full-response size test. Describe any unsupported content before confirmation and give a precise recovery action instead of an infinite Retry.

## Verification

- `{"id":"plan","type":"automated","required":true,"environment":"local","profile":"report","command":"git diff --check HEAD~1 HEAD && python3 scripts/check-planning.py","evidenceRef":"docs/progress.md"}`
- `{"id":"service","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/library ./internal/app ./internal/httpapi","evidenceRef":"docs/progress.md"}`
- `{"id":"web","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec tsc --noEmit && pnpm --dir web exec vitest run","evidenceRef":"docs/progress.md"}`
- `{"id":"journey","type":"automated","required":true,"environment":"local","profile":"integration","command":"pnpm --dir web exec playwright test reader","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Update docs/progress.md with evidence and remaining limits. Keep the inventory in sync.

## Notes

- Milestone: Daily. Required checks are planned and none is claimed to pass today.
