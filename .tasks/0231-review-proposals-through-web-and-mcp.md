# Task 0231 - Review optional proposals through web and MCP

State: doing
Owner: codex-next
Mode: mvp
Lane: implementation
Type: feature
Scope: internal,web,docs,tests
Risk: high
Parallel: false
Depends on: 0230,0213,0242
Tags: opt-in,w6

## Goal

Expose optional proposal creation, listing, diff, accept and decline on equal terms for authorized connections.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- internal/httpapi/routes.go
- internal/mcp/server.go
- web/src/ui/Dialog.tsx
- web/src/ui/Notifications.tsx
- web/src/activity/ActivityPage.tsx

## Files allowed to edit

- internal/mcp/policy.go
- internal/store/write_policy.go
- internal/mcp/batch_reads_test.go
- internal/mcp/size_test.go
- docs/engineering/mcp-tool-sizes.md
- tests/contracts/parity_test.go
- tests/contracts/proposals_test.go
- web/src/history/BatchEdit.tsx
- web/src/history/UndoDialog.tsx
- web/src/history/history.css
- web/src/history/ClientAccess.tsx
- internal/httpapi/proposals.go
- internal/httpapi/proposals_test.go
- internal/mcp/proposals.go
- internal/mcp/proposals_test.go
- internal/httpapi/routes.go
- internal/mcp/server.go
- web/src/history/Proposals.tsx
- web/src/history/Proposals.test.tsx
- web/src/history/HistoryPage.tsx
- web/src/history/historyApi.ts
- docs/hermes.md
- docs/web-ui.md
- docs/engineering/web-mcp-matrix.md
- tests/contracts/fixtures/web_mcp_inventory.json
- tests/contracts/web_mcp_inventory_test.go
- .tasks/0231-review-proposals-through-web-and-mcp.md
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

1. Read the relevant handoff section and completed dependency evidence (0230, 0213, 0242). Reproduce the case below in an isolated fixture before editing implementation.
2. Map the 0230 service to typed tools and session routes. Enable assistant proposal submission only when the proposal API works. Deny applying one's own restricted proposal at the service boundary.
3. Show proposer, affected works, expiry, current and proposed values, stale reason and final receipt in a separate history filter. Offer keyboard-accessible confirm and decline.
4. Test equivalent flows across clients. Show normal direct writes still available to full clients without mandatory pending status. Include a profile without decision rights.

## Acceptance criteria

- A request can be proposed in one client and reviewed in another. Approved changes link to undo. Pending, declined and expired proposals do not resemble completed edits.
- Cover both the normal path and the edge case in the focused checks. Preserve all unrelated behavior.

## Correctness assumptions

- Follow the actual interfaces at the integrated SHA. Some allowed files are new. If a prerequisite chose a different path, reconcile the task scope with the owner before editing outside it.

## Invariants

- An explicit grant or lock is the only reason for a difference in capabilities. Keep full access as the normal default. Never infer intent or skill from model identity.
- Local synthetic state only. Do not access the live library, send messages, run real external jobs, push or deploy.

## Required evidence

- Integration owner task. Keep review and deployment separate. Record verification against the committed candidate.
- Supply the exact test names, command outcomes, sanitized observed values and remaining limitations. No real credentials, book text or user records.

## Review questions

- Is a human-readable proposal distinguishable from a direct update without relying on the model's ability?

## Counterexample searches

- Reopen the same dialog after another reviewer declines. Submit twice after timeout. Verify actual state on refresh and one decision only.

## Verification

- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/httpapi ./internal/mcp ./tests/contracts","evidenceRef":"docs/progress.md"}`
- `{"id":"web","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec tsc --noEmit && pnpm --dir web exec vitest run src/history","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Demonstrate the counterexample in this card with an isolated fixture. Report the concrete before/after result and reference the test and candidate SHA. Reuse trusted automated output when it demonstrates the case.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record task status and evidence in docs/progress.md
- Update only the allowed documentation for the behavior actually verified.

## Notes

- Use the existing batch preview and diff renderer, MCP authorization and limits, and a shared database for real Web to MCP tests. Keep direct confirmation intact.
- Milestone: W6. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
