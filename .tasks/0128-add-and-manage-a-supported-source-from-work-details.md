# Task 0128 - Add and manage a supported source from work details

State: review
Owner: codex-uml-mc-w1
Mode: mvp
Lane: implementation
Type: feature
Scope: web
Risk: medium
Parallel: true
Depends on: 0124
Tags: uml,w1,p0

## Goal

Offer preview from Add and Work, aliases and matches, manual metadata fallback, existing watch selection, confirmation and monitoring settings. Separate permission denied from unavailable. Keep unsaved form across retries.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- web/src/work/WorkPage.tsx
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/integration-contracts.md
- docs/unified-media-library/product/user-journeys.md

## Files allowed to edit

- web/src/work/WorkPage*.tsx
- web/src/add/*.tsx
- web/src/content/Watch*
- web/src/content/watch*
- web/src/content/contentApi.ts
- web/e2e/watch*.ts
- .tasks/0128-add-and-manage-a-supported-source-from-work-details.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read web/src/work/WorkPage.tsx at WorkPage. Adding a URL as a reference cannot confirm watch ownership.
2. Offer preview from Add and Work, aliases and matches, manual metadata fallback, existing watch selection, confirmation and monitoring settings. Separate permission denied from unavailable. Keep unsaved form across retries.
3. Exercise with Playwright against a seeded temporary service and assert persistence after reload. Include component error and empty states.

## Acceptance criteria

- Supported link binds once
- Existing source retains title and language
- Unavailable watcher still permits local add
- Disconnect preserves content
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access; no browser bearer or filesystem paths

## Required evidence

- Candidate SHA and sanitized proof for supported link binds once / existing source retains title and language / unavailable watcher still permits local add / disconnect preserves content

## Review questions

- Does the change resolve this observable gap? Adding a URL as a reference cannot confirm watch ownership.

## Counterexample searches

- supported link binds once / existing source retains title and language / unavailable watcher still permits local add / disconnect preserves content

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web typecheck","evidenceRef":"docs/progress.md"}`
- `{"id":"local-2","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec vitest run","evidenceRef":"docs/progress.md"}`
- `{"id":"local-3","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec playwright test","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Offer preview from Add and Work, aliases and matches, manual metadata fallback, existing watch selection, confirmation and monitoring settings. Separate permission denied from unavailable. Keep unsaved form across retries. Verify supported link binds once, existing source retains title and language, unavailable watcher still permits local add, disconnect preserves content. Record versions, observed outcomes and limitations.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record watchui outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W1. Unified Media Library · media-core · P0 · complexity medium · lane C, React TypeScript and accessibility.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to web/src/work/WorkPage*.tsx and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
