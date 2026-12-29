# Task 0218 - Read Watcher subscriptions and verification logs over MCP

State: doing
Owner: opencode-work-20261229
Mode: mvp
Lane: implementation
Type: feature
Scope: internal,docs,tests
Risk: medium
Parallel: false
Depends on: 0195
Tags: parity,w6,INTERACTIVE

## Goal

Expose list_watches, get_watch_status and get_watch_history through the existing configured Watcher client. Keep list_releases unchanged.

## Context files

- docs/engineering/web-mcp-matrix.md
- tests/contracts/fixtures/web_mcp_inventory.json
- tests/contracts/web_mcp_inventory_test.go
- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- internal/httpapi/watch.go
- internal/app/watch_history.go
- internal/app/watch_control.go
- internal/runtime/runtime.go
- internal/config/config_watcher.go
- internal/app/watch_history_test.go
- internal/mcp/server.go

## Files allowed to edit

- docs/engineering/web-mcp-matrix.md
- tests/contracts/fixtures/web_mcp_inventory.json
- internal/mcp/watch_reads.go
- internal/mcp/watch_reads_test.go
- internal/mcp/server.go
- internal/runtime/runtime.go
- internal/runtime/runtime_test.go
- docs/hermes.md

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

1. Read the relevant handoff section and completed dependency evidence (0195). Reproduce the case below in an isolated fixture before editing implementation.
2. Share the validated Watcher configuration and app.WatchOverview, WatchStatus and WatchHistory. Support linked and unlinked entries, disabled configuration and unavailable producer. Do not eagerly contact Watcher at startup or when listing tools.
3. Return checked and next times, state, recent results, inventory completeness and the last confirmed active chapter number. Provide a stable link to the corresponding work. Keep private handles and upstream diagnostics internal.
4. Use the fake Watcher to compare web and MCP semantics for ten unchanged checks, missing history, removed or paused watches and a partial inventory. Test cancellation.
5. Resolve the three 0218 rows for overview, source status and history. Keep list_releases bound to imported events. The overview links to the work where controls and history live. Synchronize the 0195 JSON and Markdown with the candidate, including dependent flow owners. Keep all existing contract checks active.

## Acceptance criteria

- A synthetic n2166fe with zero imported releases and last chapter 210 reports both correctly. A failed refresh clears unconfirmed data. No scan, enqueue or subscription update occurs.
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

- Can a caller tell a saved association from an active subscription and an unknown answer from zero?

## Counterexample searches

- Use active chapters 1 and 210 with a tombstone for 211, a foreign NCODE on page two and a missing snapshot. The number is never derived from count.

## Verification

- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/mcp ./internal/runtime ./tests/contracts","evidenceRef":"docs/progress.md"}`

## Documentation updates

- APK manages .tasks/0218-read-watcher-subscriptions-and-history-via-mcp.md
- Integration owner updates docs/progress.md
- Update only the allowed documentation for the behavior actually verified.

## Notes

- Milestone: W6. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
