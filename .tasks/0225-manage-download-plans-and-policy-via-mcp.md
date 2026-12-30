# Task 0225 - Manage download history, requests and acquisition policy over MCP

State: doing
Owner: codex-next
Mode: mvp
Lane: implementation
Type: feature
Scope: internal,tests,docs
Risk: high
Parallel: false
Depends on: 0196,0204
Tags: parity,w6

## Goal

Match the web plan, request, job creation and manual or automatic policy controls, with no additional execution privileges.

## Context files

- docs/engineering/web-mcp-matrix.md
- tests/contracts/fixtures/web_mcp_inventory.json
- tests/contracts/web_mcp_inventory_test.go
- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- internal/httpapi/download_plan.go
- internal/httpapi/browser_library.go
- internal/app/library_api_downloads.go
- internal/library/downloads_request.go
- internal/library/downloads_plan.go
- web/src/content/downloadApi.ts

## Files allowed to edit

- internal/mcp/inventory.go
- docs/engineering/web-mcp-matrix.md
- tests/contracts/fixtures/web_mcp_inventory.json
- internal/mcp/downloads.go
- internal/mcp/downloads_test.go
- internal/mcp/server.go
- internal/app/library_api_downloads.go
- internal/httpapi/download_plan.go
- tests/contracts/download_actions_test.go
- docs/hermes.md
- internal/app/library_api.go
- .tasks/0225-manage-download-plans-and-policy-via-mcp.md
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

1. Read the relevant handoff section and completed dependency evidence (0196, 0204). Reproduce the case below in an isolated fixture before editing implementation.
2. Expose page and independent jobs_before/runs_before cursors, coverage and gaps through BrowserDownloads. Use the existing typed request and expected snapshot to schedule selected chapters.
3. Provide job creation and explicit policy choice with the same ownership, permission and limits as browser routes. Return job IDs and current state with clear queued versus finished semantics.
4. Test duplicate delivery after timeout, stale plan and retry for missing chapters only. Use a fake engine and verify no shell, live download or extra translator step is introduced.
5. Map the four 0225 rows for plan/history, confirmed request, job creation and policy. Separate queueing from the existing job read. Synchronize the 0195 JSON and Markdown with the candidate, including dependent flow owners. Keep all existing contract checks active.

## Acceptance criteria

- The same sparse selection produces one equivalent typed job, visible via 0196. Policy changes are explicit and recorded. Merely requesting a plan never enqueues anything.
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

- Is scheduling clearly distinct from executing a download and changing a long-lived automation policy?

## Counterexample searches

- Supply chapter 210 as a count on a sparse sequence, two concurrent requests for one range and an unknown source. Compare accepted chapter IDs.

## Verification

- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/mcp ./internal/app ./internal/httpapi ./tests/contracts","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Demonstrate the counterexample in this card with an isolated fixture. Report the concrete before/after result and reference the test and candidate SHA. Reuse trusted automated output when it demonstrates the case.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record task status and evidence in docs/progress.md
- Update only the allowed documentation for the behavior actually verified.

## Notes

- Reconciled with 0196 before claim. Reuse the existing redacted job projection for typed creation and lookup.
- Milestone: W6. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
