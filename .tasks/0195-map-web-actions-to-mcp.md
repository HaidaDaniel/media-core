# Task 0195 - Map web operations to MCP contracts and fixtures

State: doing
Owner: codex-review195
Mode: mvp
Lane: testing
Type: test
Scope: docs,tests
Risk: low
Parallel: false
Depends on: 0194
Tags: parity,w6,INTERACTIVE

## Goal

Give each library operation a stable identifier and a testable mapping from UI action through HTTP to the shared use case and MCP tool or action.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- docs/hermes.md
- internal/httpapi/routes.go
- internal/httpapi/browser_library.go
- internal/httpapi/watch.go
- internal/mcp/server.go
- tests/contracts/parity_test.go
- web/src/App.tsx

## Files allowed to edit

- docs/engineering/web-mcp-matrix.md
- tests/contracts/web_mcp_inventory_test.go
- tests/contracts/fixtures/web_mcp_inventory.json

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

1. Read the relevant handoff section and completed dependency evidence (0194). Reproduce the case below in an isolated fixture before editing implementation.
2. Enumerate the handlers in routes.go, browser_library.go and watch.go plus the UI buttons and composed flows. Split shared POST paths and multi-action tools. Include Quick Add discovery, release imports, cover preview, inbox, policy, downloads, reader and monitoring.
3. Store operation, method, route template, tool/action, side effect, validation, failure, fixture and owner task. Mark a missing tool pending with one ID. Separate browser mechanics (CSRF, login, navigation, device settings) and machine-only/CLI operations with reasons.
4. Use Go syntax inspection or registered route fixtures to compare route sets. Handle methodless registrations. Assert that accidentally dropping an operation or adding an unowned pending row fails the contract. Keep the fixture extensible for later features.

## Acceptance criteria

- Map the initial 10 read and 16 write tools by actual action. Demonstrate why list_releases cannot satisfy watch history and why a saved cover URL does not prove an image can be retrieved.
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

- Can every visible product action be traced without inventing UI equivalents for login, TLS or secret storage?

## Counterexample searches

- One path with GET and POST plus the cover-discovery request after creation. Delete one mapping in a test copy and assert the diagnostic names it.

## Verification

- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./tests/contracts","evidenceRef":"docs/progress.md"}`

## Documentation updates

- APK manages .tasks/0195-map-web-actions-to-mcp.md
- Integration owner updates docs/progress.md
- Update only the allowed documentation for the behavior actually verified.

## Notes

- Milestone: W6. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
