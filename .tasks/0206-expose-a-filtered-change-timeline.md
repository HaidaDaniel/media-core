# Task 0206 - Expose a filtered change timeline on HTTP and MCP

State: doing
Owner: codex-next
Mode: mvp
Lane: implementation
Type: feature
Scope: internal,docs,tests
Risk: medium
Parallel: false
Depends on: 0199,0200,0201,0202,0203,0204,0205
Tags: history,w6,INTERACTIVE

## Goal

Provide list_changes and get_change plus matching authenticated browser reads. Keep the existing activity feed and public history payloads stable.

## Context files

- docs/engineering/web-mcp-matrix.md
- tests/contracts/fixtures/web_mcp_inventory.json
- tests/contracts/web_mcp_inventory_test.go
- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- internal/app/activity.go
- internal/httpapi/activity.go
- internal/mcp/activity.go
- internal/store/activity.go
- internal/httpapi/routes.go

## Files allowed to edit

- docs/engineering/web-mcp-matrix.md
- tests/contracts/fixtures/web_mcp_inventory.json
- tests/contracts/web_mcp_inventory_test.go
- internal/store/timeline.go
- internal/store/timeline_test.go
- internal/app/timeline.go
- internal/app/timeline_test.go
- internal/httpapi/timeline.go
- internal/httpapi/timeline_test.go
- internal/mcp/timeline.go
- internal/mcp/timeline_test.go
- internal/httpapi/routes.go
- internal/mcp/server.go
- docs/application-contract.md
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

1. Read the relevant handoff section and completed dependency evidence (0199, 0200, 0201, 0202, 0203, 0204, 0205). Reproduce the case below in an isolated fixture before editing implementation.
2. Build a single paged projection by descending committed sequence. Support work, edition, channel, actor, type, group and UTC range. Bind the cursor to its filters, page size and initial high-water mark.
3. Return event/group ID, UTC time, source, action, target, outcome, bounded before/after, correction links and undo availability with reason. Fetch large authorized detail only on demand.
4. Add the starting point of reliable coverage. Legacy activity stays accessible, explicitly incomplete and non-reversible. Test new response shape and redaction on both adapters.
5. Add HTTP and MCP rows for list and detail. Preserve the existing activity and per-entity history operations and their filters. Synchronize the 0195 JSON and Markdown with the candidate, including dependent flow owners. Keep all existing contract checks active.

## Acceptance criteria

- Two pages of equal-time rows remain gap-free as another client commits. An archived target stays identifiable. Detail resolves both old and new labels without trusting today's title as the historical one.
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

- Will users know which events predate the journal and which operation was reversed?

## Counterexample searches

- Reuse a cursor for a different work. Include a hidden draft, long note and unavailable cover. Verify list size, typed error and absence of bodies or secrets.

## Verification

- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/store ./internal/app ./internal/httpapi ./internal/mcp ./tests/contracts","evidenceRef":"docs/progress.md"}`

## Documentation updates

- APK manages .tasks/0206-expose-a-filtered-change-timeline.md
- Integration owner updates docs/progress.md
- Update only the allowed documentation for the behavior actually verified.

## Notes

- Milestone: W6. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
