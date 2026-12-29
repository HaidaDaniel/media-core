# Task 0219 - Summarize book availability without guessing

State: doing
Owner: opencode-work-20261229
Mode: mvp
Lane: implementation
Type: feature
Scope: internal,docs,tests
Risk: medium
Parallel: false
Depends on: 0196,0218
Tags: parity,w6,INTERACTIVE

## Goal

Answer «Какая глава вышла, что есть по-русски и где я остановился?» with one bounded get_book_status call.

## Context files

- docs/engineering/web-mcp-matrix.md
- tests/contracts/fixtures/web_mcp_inventory.json
- tests/contracts/web_mcp_inventory_test.go
- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- internal/app/library_api.go
- internal/app/watch_history.go
- internal/app/library.go
- internal/app/contracts.go
- internal/library/chapter_keys.go
- internal/mcp/server.go

## Files allowed to edit

- docs/engineering/web-mcp-matrix.md
- tests/contracts/fixtures/web_mcp_inventory.json
- tests/contracts/web_mcp_inventory_test.go
- internal/app/book_status.go
- internal/app/book_status_test.go
- internal/mcp/book_status.go
- internal/mcp/book_status_test.go
- internal/mcp/server.go
- docs/hermes.md
- internal/app/library_api.go

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- narou-transfer/**
- go.mod
- go.sum
- package.json
- pnpm-lock.yaml
- web/package.json
- web/pnpm-lock.yaml
- deploy/**

## Steps

1. Read the relevant handoff section and completed dependency evidence (0196, 0218). Reproduce the case below in an isolated fixture before editing implementation.
2. Accept a work or edition ID. Resolve exact edition, language, source, version and verified association. Return choices when ambiguous. Reuse shared views and handle local-only operation.
3. Return separate upstream latest active number with timestamp, local availability by edition/language including gaps, verified published translation availability, and personal progress per unit. Preserve stable keys and nullable unknowns.
4. Add compact examples in RU and EN. Limit source fan-out, indicate partial results and provide continuations to detail tools. No chapter bodies or automatic source fetches.
5. Represent get_book_status as a composition of verified web operations. Add a typed composite mapping with references to its existing component IDs and a negative test for a missing component. Do not invent an HTTP endpoint or mark a valid composition as a missing route. Synchronize the 0195 JSON and Markdown with the candidate, including dependent flow owners. Keep all existing contract checks active.

## Acceptance criteria

- On an invented work show upstream 210, JA through 205 with a gap, RU source through 180, draft through 190 and personal position 42. Do not call the RU source a published translation.
- Cover both the normal path and the edge case in the focused checks. Preserve all unrelated behavior.

## Correctness assumptions

- Follow the actual interfaces at the integrated SHA. Some allowed files are new. If a prerequisite chose a different path, reconcile the task scope with the owner before editing outside it.

## Invariants

- Equal web and MCP product access by default. Preserve existing validation and explicit confirmations. Never branch on model, vendor or perceived capability.
- Local synthetic state only. Do not access the live library, send messages, run real external jobs, push or deploy.

## Required evidence

- The supervised worker edits only the literal worker paths. The integration owner records lifecycle and verification.
- Supply the exact test names, command outcomes, sanitized observed values and remaining limitations. No real credentials, book text or user records.

## Review questions

- Are last known number, count, contiguous coverage, published status and personal progress distinguishable?

## Counterexample searches

- Repeat with Watcher down, a later removed chapter, no personal record and two possible originals. Never silently choose by title.

## Verification

- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/app ./internal/mcp ./tests/contracts","evidenceRef":"docs/progress.md"}`

## Documentation updates

- APK manages .tasks/0219-summarize-book-availability-without-guessing.md
- Integration owner updates docs/progress.md
- Update only the allowed documentation for the behavior actually verified.

## Notes

- Milestone: W6. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
