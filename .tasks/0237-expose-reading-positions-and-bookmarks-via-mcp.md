# Task 0237 - Expose reading positions and bookmarks through MCP

State: review
Owner: codex-next
Mode: mvp
Lane: implementation
Type: feature
Scope: internal,tests,docs,web
Risk: high
Parallel: false
Depends on: 0167,0198,0220,0236
Tags: reader,w8

## Goal

Provide equivalent deliberate resume, chapter completion and bookmark operations after the corresponding web contracts exist.

## Context files

- docs/engineering/web-mcp-matrix.md
- tests/contracts/fixtures/web_mcp_inventory.json
- tests/contracts/web_mcp_inventory_test.go
- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- internal/app/reader.go
- internal/httpapi/reader.go
- internal/app/progress.go
- internal/app/notes.go
- internal/mcp/server.go

## Files allowed to edit

- internal/mcp/reading_position.go
- internal/mcp/reading_position_test.go
- internal/mcp/server.go
- internal/app/reading_anchor*.go
- internal/store/reading_anchor*.go
- internal/store/bookmark*.go
- internal/app/bookmark*.go
- internal/httpapi/reader.go
- tests/contracts/reader_position_test.go
- docs/engineering/web-mcp-matrix.md
- tests/contracts/fixtures/web_mcp_inventory.json
- tests/contracts/web_mcp_inventory_test.go
- docs/hermes.md
- internal/mcp/reader.go
- internal/mcp/reader_test.go
- internal/store/change_log.go
- internal/app/timeline.go
- web/src/history/HistoryPage.tsx
- internal/httpapi/reader_anchor.go
- internal/httpapi/reader_anchor_test.go
- internal/httpapi/reader_bookmarks.go
- internal/httpapi/reader_bookmarks_test.go
- .tasks/0237-expose-reading-positions-and-bookmarks-via-mcp.md
- docs/progress.md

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

1. Read the relevant handoff section and completed dependency evidence (0167, 0198, 0220, 0236). Reproduce the case below in an isolated fixture before editing implementation.
2. Read the actual completed 0164, 0165 and 0167 interfaces and reuse their services, unit and key conventions. Map all exposed create/list/open/retire or completion actions into the parity matrix.
3. Require pinned version and current revision for edits. Saving a location, completing a chapter and bookmarking a passage are distinct commands. Attach trusted channel and timeline events to durable changes. Coalesce frequent automatic saves outside the manual edits list.
4. Compare reading the same passage across transports on a synthetic book and handle stale digest, cross-edition errors and replays.
5. Register the existing anchor and bookmark routes by their actual HTTP method and file, including any route added by a predecessor outside the original five scanned files. Guard against silently omitting the additional registrations. Synchronize the 0195 JSON and Markdown with the candidate, including dependent flow owners. Keep all existing contract checks active.

## Acceptance criteria

- Bookmarking never increments progress. The original and its published translation resolve separate anchors. Reading an anchor is side-effect free.
- Cover both the normal path and the edge case in the focused checks. Preserve all unrelated behavior.

## Correctness assumptions

- Follow the actual interfaces at the integrated SHA. Some allowed files are new. If a prerequisite chose a different path, reconcile the task scope with the owner before editing outside it.

## Invariants

- Preserve the immutable source, key and digest. No implicit progress on open, scroll initialization or prefetch. Keep chapter text out of logs.
- Local synthetic state only. Do not access the live library, send messages, run real external jobs, push or deploy.

## Required evidence

- Integration owner task. Keep review and deployment separate. Record verification against the committed candidate.
- Supply the exact test names, command outcomes, sanitized observed values and remaining limitations. No real credentials, book text or user records.

## Review questions

- Is the stored coordinate portable across renderers and independent of MCP client identity?

## Counterexample searches

- Attempt a save from a previous revision and a stale tab after a newer web update. Confirm no overwrite and no duplicate bookmark.

## Verification

- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/mcp ./internal/app ./internal/store ./internal/httpapi ./tests/contracts && pnpm --dir web typecheck && pnpm --dir web exec vitest run src/history","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Demonstrate the counterexample in this card with an isolated fixture. Report the concrete before/after result and reference the test and candidate SHA. Reuse trusted automated output when it demonstrates the case.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record task status and evidence in docs/progress.md
- Update only the allowed documentation for the behavior actually verified.

## Notes

- Reconciled before claim by codex-next. Original MCP chunks need the same chapter_key as web. Reader routes split into reader_anchor and reader_bookmarks in 0164/0167. Include their tests plus the event registry and labels for deliberate progress actions.
- Milestone: W8. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
