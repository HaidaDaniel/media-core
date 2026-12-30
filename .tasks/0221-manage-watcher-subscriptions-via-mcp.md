# Task 0221 - Manage Watcher subscriptions from MCP with web semantics

State: doing
Owner: codex-next
Mode: mvp
Lane: implementation
Type: feature
Scope: internal,tests,docs
Risk: high
Parallel: false
Depends on: 0205,0218
Tags: parity,w6

## Goal

Bring source preview, confirmation and all six current Watcher controls to full MCP clients.

## Context files

- docs/engineering/web-mcp-matrix.md
- tests/contracts/fixtures/web_mcp_inventory.json
- tests/contracts/web_mcp_inventory_test.go
- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- internal/httpapi/watch.go
- internal/app/watch.go
- internal/app/watch_control.go
- internal/library/watch_links.go
- internal/mcp/server.go

## Files allowed to edit

- internal/mcp/watch_reads.go
- internal/httpapi/watch_commands_test.go
- internal/library/watch_changes.go
- internal/watcher/client.go
- internal/watcher/watches.go
- internal/watcher/scan.go
- internal/watcher/client_test.go
- internal/watcher/scan_test.go
- docs/engineering/web-mcp-matrix.md
- tests/contracts/fixtures/web_mcp_inventory.json
- tests/contracts/web_mcp_inventory_test.go
- internal/mcp/watch_commands.go
- internal/mcp/watch_commands_test.go
- internal/mcp/server.go
- internal/app/watch.go
- internal/app/watch_control.go
- internal/httpapi/watch.go
- internal/library/watch_links.go
- internal/library/watch_links_replay.go
- tests/contracts/watch_actions_test.go
- docs/hermes.md
- internal/library/watch_links_inventory.go
- .tasks/0221-manage-watcher-subscriptions-via-mcp.md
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

1. Read the relevant handoff section and completed dependency evidence (0205, 0218). Reproduce the case below in an isolated fixture before editing implementation.
2. Map PreviewWatch, ConfirmWatch and ChangeWatch with typed fields. Respect the verified source, explicit existing-watch choice, permission evidence, current link revision and interval limits. Treat permission controls already enforced for each operation identically in the web and MCP surfaces. Never grant an action solely because the caller supplied a label.
3. Cover pause, resume, interval, disconnect, reconnect and explicit scan. Keep disconnect local and reconnect free of implicit downloads. Coordinate web and MCP processes using the durable link/intent mechanism rather than only a per-handler mutex.
4. Return remote uncertainty and a reconciliation path. Mark external commands honestly for clients and emit the 0205 events. Use a fake upstream with a counted call log.
5. Map preview, confirm and each of the six individual 0221 actions. Preserve the distinct roles and inputs even when several operations share a method and path. Synchronize the 0195 JSON and Markdown with the candidate, including dependent flow owners. Keep all existing contract checks active.

## Acceptance criteria

- A request from either transport produces the same local and remote transitions. Repeated confirmed commands do not accidentally start a second scan or a translation.
- Cover both the normal path and the edge case in the focused checks. Preserve all unrelated behavior.

## Correctness assumptions

- Follow the actual interfaces at the integrated SHA. Some allowed files are new. If a prerequisite chose a different path, reconcile the task scope with the owner before editing outside it.

## Invariants

- Equal web and MCP product access by default. Preserve existing validation and explicit confirmations. Never branch on model, vendor or perceived capability.
- Local synthetic state only. Do not access the live library, send messages, run real external jobs, push or deploy.

## Required evidence

- Integration owner task. Keep review and deployment separate. Record verification against the committed candidate.
- Supply the exact test names, command outcomes, sanitized observed values and remaining limitations. No real credentials, book text or user records.

## Review questions

- Can an ordinary status request initiate a costly scan or can an uncertain retry create a duplicate subscription?

## Counterexample searches

- Race web pause with MCP scan and deliver one remote success after timeout. Verify one reconciled effect and stale-revision errors.

## Verification

- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/mcp ./internal/app ./internal/library ./internal/httpapi ./internal/watcher ./tests/contracts","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Demonstrate the counterexample in this card with an isolated fixture. Report the concrete before/after result and reference the test and candidate SHA. Reuse trusted automated output when it demonstrates the case.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record task status and evidence in docs/progress.md
- Update only the allowed documentation for the behavior actually verified.

## Notes

- Reconciled before claim with 0205. Retain lost_scan on MCP status, use the HTTP counted fixture for two independent adapters, and include the durable command and remote preflight paths in verification.
- Milestone: W6. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
