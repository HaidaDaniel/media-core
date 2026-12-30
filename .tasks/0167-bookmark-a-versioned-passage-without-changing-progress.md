# Task 0167 - Bookmark a versioned passage without changing progress

State: review
Owner: codex-next
Mode: mvp
Lane: migration
Type: migration
Scope: internal,tests,web,docs
Risk: medium
Parallel: true
Depends on: 0165
Tags: uml,w4,p2

## Goal

Persist named bookmarks against a checked anchor with list, add and explicit removal through browser services. Preserve notes and current progress. Report stale bookmarks after a change.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/app/notes.go
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/domain-ownership.md

## Files allowed to edit

- internal/store/migrations/*_reader_bookmarks.sql
- internal/store/bookmark*.go
- internal/app/bookmark*.go
- internal/httpapi/reader*.go
- web/src/reader/**
- web/e2e/reader*.ts
- internal/store/migrations_test.go
- internal/app/export.go
- internal/app/export_test.go
- tests/migrations/migrations_test.go
- internal/httpapi/browser_library.go
- internal/store/change_log.go
- internal/app/timeline.go
- web/src/history/HistoryPage.tsx
- tests/contracts/fixtures/web_mcp_inventory.json
- docs/engineering/web-mcp-matrix.md
- tests/contracts/web_mcp_inventory_test.go
- .tasks/0167-bookmark-a-versioned-passage-without-changing-progress.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read internal/app/notes.go at AddWorkNote. Existing edition notes cannot return to a particular text version.
2. Persist named bookmarks against a checked anchor with list, add and explicit removal through browser services. Preserve notes and current progress. Report stale bookmarks after a change.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. Drive the mounted view and verify the client payload plus visible error recovery through Playwright. Upgrade a populated previous schema twice. Prove rollback on migration failure and retained rows after reopen.

## Acceptance criteria

- Double tap creates one entry
- Reopening restores position
- Stale marker offers old version
- Removal leaves history unchanged
- Record the observed result and a negative or interrupted case for independent review.

## Correctness assumptions

- Input data may contain older valid representations and partial prior work.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access; append one unused migration after inspecting the integrated ledger. Include schema pin and export coverage; preserve edition history and non-book consumers

## Required evidence

- Candidate SHA and sanitized proof for double tap creates one entry / reopening restores position / stale marker offers old version / removal leaves history unchanged

## Review questions

- Does the change resolve this observable gap? Existing edition notes cannot return to a particular text version.

## Counterexample searches

- double tap creates one entry / reopening restores position / stale marker offers old version / removal leaves history unchanged

## Verification

- `{"id":"client","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web typecheck && pnpm --dir web exec vitest run","evidenceRef":"docs/progress.md"}`
- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/store ./internal/app ./internal/httpapi ./tests/migrations ./tests/contracts","evidenceRef":"docs/progress.md"}`
- `{"id":"local-2","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec playwright test","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Persist named bookmarks against a checked anchor with list, add and explicit removal through browser services. Preserve notes and current progress. Report stale bookmarks after a change. Verify double tap creates one entry, reopening restores position, stale marker offers old version, removal leaves history unchanged. Record versions, observed outcomes and limitations.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record marks outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Reconciled before claim by codex-next. Register actual session routes and include the 0195 inventory, timeline operations and labels required for consistent parity. The bookmark revision stays separate from progress.
- Milestone: W4. Unified Media Library · media-core · P2 · complexity medium · lane G, reader and accessibility.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to internal/store/migrations/*_reader_bookmarks.sql and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Return to the verified prior binary and matching snapshot. Preserve failed evidence separately.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
