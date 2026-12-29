# Task 0246 - Fix MCP read results and reader position after batch review

State: doing
Owner: codex-batch-review-246
Mode: mvp
Lane: implementation
Type: bugfix
Scope: internal,web,docs,tasks
Risk: high
Parallel: false
Depends on: 0196,0218,0219,0220,0222,0214,0233
Tags: parity,reader,review

## Goal

Correct reproducible failures from the local review of cc2f248..2b11ffc without rewriting the seven completed tasks.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/architecture.md
- docs/decisions.md
- docs/engineering/agent-work-plan.md
- docs/hermes.md
- docs/engineering/web-mcp-matrix.md
- internal/app/library_api.go
- internal/app/watch_control.go
- internal/app/watch.go
- internal/app/watch_history.go
- internal/app/book_status.go
- internal/library/path.go
- internal/library/mount.go
- internal/library/summaries_reader.go
- internal/library/translations.go
- internal/mcp/library.go
- internal/mcp/inventory.go
- internal/mcp/watch_reads.go
- internal/mcp/book_status.go
- internal/mcp/artwork_reads.go
- web/src/reader/Reader.tsx
- web/src/reader/PlainRenderer.tsx

## Files allowed to edit

- .tasks/0246-fix-batch-reader-and-mcp-read-contracts.md
- docs/implementation-plan.md
- docs/progress.md
- docs/engineering/web-mcp-matrix.md
- docs/hermes.md
- internal/app/library_api.go
- internal/app/watch.go
- internal/app/watch_control.go
- internal/app/watch_history.go
- internal/app/watch_history_test.go
- internal/app/book_status.go
- internal/app/book_status_test.go
- internal/library/path.go
- internal/library/mount.go
- internal/library/summaries_reader.go
- internal/mcp/inventory.go
- internal/mcp/library.go
- internal/mcp/watch_reads.go
- internal/mcp/book_status.go
- internal/mcp/artwork_reads.go
- internal/mcp/batch_reads_test.go
- web/src/reader/PlainRenderer.tsx
- web/src/reader/Reader.tsx
- web/src/reader/Reader.test.tsx
- web/src/reader/PlainRenderer.test.tsx

## Files forbidden to edit

- .agentic/**
- .github/**
- narou-transfer/**
- deploy/**
- internal/store/migrations/**

## Steps

1. Compare every candidate, completion record and verification subject. Check actual MCP responses on synthetic data over both transports.
2. Reproduce failed job diagnostics, missing storage and translation data, uncertain Watcher inventory and stale reader callbacks. Add focused regression tests.
3. Protect reads from creating library directories. Preserve mount validation, explicit write initialization and normal empty libraries. Keep local progress when availability is unknown.
4. Return safe download status, honest external tool annotations, bounded verification of published translations, explicit incomplete inventory and useful continuations. Preserve missing versus zero.
5. Enforce component lifetime and viewport visibility for reader events. Update the operation count and documentation. Verify locally.

## Acceptance criteria

- No raw downloader diagnostics in the MCP job response, no missing volume initialization by the read tools.
- A published translation with missing or corrupt bytes cannot be reported verified. Keep verification work bounded. Preserve explicit choices between versions.
- Distinguish complete empty inventories from missing, partial and failed reads. Preserve a confirmed chapter 210 with no imported events.
- A stale renderer from chapter A cannot report its location after A to B to A. No fabricated position when the article is out of view.

## Invariants

- Synthetic fixtures only. No production access, new dependencies, schema changes, publication or deployment. Keep existing write permissions and recovery behavior.

## Required evidence

- Candidate, local checks and independent review in docs/progress.md.

## Review questions

- Can read-only operations write to an absent mount, misstate evidence or leak diagnostics?
- Does changing chapters still preserve navigation and ignore stale callbacks?

## Counterexample searches

- Empty and missing storage, two inventory outcomes with the same absent chapter, missing and corrupt translation data, oversized verification, detached renderer and offscreen article.

## Verification

- `{"id":"plan","type":"automated","required":true,"environment":"local","profile":"report","command":"git diff --check HEAD~1 HEAD && python3 scripts/check-planning.py && pnpm exec apk lint","evidenceRef":"docs/progress.md"}`
- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/library ./internal/app ./internal/httpapi ./internal/mcp ./internal/runtime ./tests/contracts","evidenceRef":"docs/progress.md"}`
- `{"id":"integrated","type":"automated","required":true,"environment":"local","profile":"integration","command":"go test -count=1 -v -run '^(TestHermes|TestPairedWindow)' ./tests/acceptance","evidenceRef":"docs/progress.md"}`
- `{"id":"web","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec tsc --noEmit && pnpm --dir web exec vitest run src/reader","evidenceRef":"docs/progress.md"}`
- `{"id":"browser","type":"automated","required":true,"environment":"local","profile":"integration","command":"pnpm --dir web exec playwright test e2e/reader.spec.ts --workers=1","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record the batch review and local corrections in progress, the implementation plan, Hermes and the operation matrix.

## Notes

- Milestone: W6. Required checks are planned and none is claimed to pass today.
