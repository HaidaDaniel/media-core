# Task 0212 - Share batch edits and confirmed undo across web and MCP

State: doing
Owner: codex-next
Mode: mvp
Lane: implementation
Type: feature
Scope: internal,tests,docs
Risk: high
Parallel: false
Depends on: 0211
Tags: history,w6

## Goal

Give both transports equivalent typed preview, apply and undo for eligible individual changes and groups.

## Context files

- docs/engineering/web-mcp-matrix.md
- tests/contracts/fixtures/web_mcp_inventory.json
- tests/contracts/web_mcp_inventory_test.go
- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- internal/httpapi/routes.go
- internal/mcp/server.go
- internal/mcp/reading.go
- internal/httpapi/reading.go
- tests/contracts/parity_test.go

## Files allowed to edit

- internal/app/undo_group.go
- internal/app/undo_group_test.go
- docs/engineering/web-mcp-matrix.md
- tests/contracts/fixtures/web_mcp_inventory.json
- tests/contracts/web_mcp_inventory_test.go
- internal/httpapi/changes.go
- internal/httpapi/changes_test.go
- internal/mcp/changes.go
- internal/mcp/changes_test.go
- internal/httpapi/routes.go
- internal/mcp/server.go
- tests/contracts/changes_test.go
- docs/hermes.md
- docs/application-contract.md
- .tasks/0212-share-undo-between-web-and-mcp.md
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

1. Read the relevant handoff section and completed dependency evidence (0211). Reproduce the case below in an isolated fixture before editing implementation.
2. Add bounded batch preview/apply and undo preview/confirm routes and tools. Bind a short-lived plan to actor, target, revisions, operations and purpose. Never accept an arbitrary before-image as input.
3. Reuse 0211 validation and error semantics including unavailable, expired, stale, already reversed, locked, partial external and unsupported. Keep CSRF checks on web writes and request replay on both.
4. Return current state and history links after applying. Document a worked two-field example plus a conflict, with matching request IDs across retries.
5. Record the preview and application steps separately for one edit and a batch. Keep confirmation and replay semantics visible. Synchronize the 0195 JSON and Markdown with the candidate, including dependent flow owners. Keep all existing contract checks active.

## Acceptance criteria

- Both clients see the same diff and final state on equivalent fixtures. Old intent cannot approve a changed plan. A preview alone changes no library state.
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

- Are all operations reachable from either full client with the same checks?

## Counterexample searches

- Switch target, membership or actor between preview and apply and double-submit after timeout. Validate a single durable outcome.

## Verification

- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/httpapi ./internal/mcp ./tests/contracts","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Demonstrate the counterexample in this card with an isolated fixture. Report the concrete before/after result and reference the test and candidate SHA. Reuse trusted automated output when it demonstrates the case.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record task status and evidence in docs/progress.md
- Update only the allowed documentation for the behavior actually verified.

## Notes

- Reconciled before claim with 0211 to return one shared receipt, bounded committed values and history links in both clients. Cover the service through the transport tests.
- Milestone: W6. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
