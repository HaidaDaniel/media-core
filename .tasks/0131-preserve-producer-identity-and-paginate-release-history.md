# Task 0131 - Preserve producer identity and paginate release history

State: review
Owner: codex-uml-mc-w1
Mode: mvp
Lane: bugfix
Type: bugfix
Scope: web
Risk: medium
Parallel: true
Depends on: 0043
Tags: uml,w1,p1

## Goal

Pass namespace and handle omitted publication_id. Follow opaque cursors in both lists. Expose existing revoke and rebind with confirmation and refresh projection.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- web/src/activity/imports/PendingImportsPanel.tsx
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/integration-contracts.md
- docs/unified-media-library/product/user-journeys.md
- web/src/activity/ActivityPage.tsx

## Files allowed to edit

- web/src/activity/ActivityPage.tsx
- web/src/activity/imports/*.tsx
- web/src/work/releases/*.tsx
- web/src/api/releases.ts
- web/e2e/releases*.ts
- .tasks/0131-preserve-producer-identity-and-paginate-release-history.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read web/src/activity/imports/PendingImportsPanel.tsx at PendingImportsPanel. Pending binding drops namespace and oldest 50 items hide later events.
2. Pass namespace and handle omitted publication_id. Follow opaque cursors in both lists. Expose existing revoke and rebind with confirmation and refresh projection.
3. Exercise with Playwright against a seeded temporary service and assert persistence after reload. Include component error and empty states.

## Acceptance criteria

- 51st event accessible
- same ID from another namespace never rebound
- absent publication ID handled
- Personal progress unchanged
- Record the observed result and a negative or interrupted case for independent review.

## Correctness assumptions

- A reproducer or captured failing observation is usually available but not universally deterministic or economical.
- A plausible hypothesis and a successful patch alone do not establish root cause.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access; no browser bearer or filesystem paths

## Required evidence

- Candidate SHA and sanitized proof for 51st event accessible / same ID from another namespace never rebound / absent publication ID handled / personal progress unchanged

## Review questions

- Does the change resolve this observable gap? Pending binding drops namespace and oldest 50 items hide later events.

## Counterexample searches

- 51st event accessible / same ID from another namespace never rebound / absent publication ID handled / personal progress unchanged

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web typecheck","evidenceRef":"docs/progress.md"}`
- `{"id":"local-2","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec vitest run","evidenceRef":"docs/progress.md"}`
- `{"id":"local-3","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec playwright test","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Pass namespace and handle omitted publication_id. Follow opaque cursors in both lists. Expose existing revoke and rebind with confirmation and refresh projection. Verify 51st event accessible, same ID from another namespace never rebound, absent publication ID handled, personal progress unchanged. Record versions, observed outcomes and limitations.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record binding outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Execution clarification before claim. ActivityPage owns the mounted feed next to PendingImportsPanel. Allow the existing parent to refresh that projection after an explicit bind and retire a stale feed request. Keep all writes inside the existing release API.
- Milestone: W1. Unified Media Library · media-core · P1 · complexity medium · lane C, React TypeScript and accessibility.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to web/src/activity/imports/*.tsx and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
