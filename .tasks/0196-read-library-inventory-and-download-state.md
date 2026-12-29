# Task 0196 - Read library inventory and job state through MCP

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

Expose the existing browser summaries to any full MCP connection, including a configured library that temporarily cannot be read.

## Context files

- docs/engineering/web-mcp-matrix.md
- tests/contracts/fixtures/web_mcp_inventory.json
- tests/contracts/web_mcp_inventory_test.go
- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- internal/mcp/server.go
- internal/httpapi/browser_library.go
- internal/app/library_api.go
- internal/app/library_api_downloads.go
- web/src/content/contentApi.ts
- internal/runtime/runtime.go

## Files allowed to edit

- docs/engineering/web-mcp-matrix.md
- tests/contracts/fixtures/web_mcp_inventory.json
- internal/mcp/inventory.go
- internal/mcp/inventory_test.go
- internal/mcp/server.go
- docs/hermes.md
- internal/runtime/runtime.go
- internal/runtime/runtime_test.go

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
2. Compare browser status, work, edition, source, translation list, translation progress and single download-job responses. Select stable, named tools or explicit enum views. Preserve useful identifiers for chaining requests.
3. Delegate to the same app services. Page large chapter lists with an explicit continuation. Distinguish published, approved and draft metadata, counts, versions and local source language. Keep personal progress separate.
4. Test tools/list, tools/call and a reopened service with two languages. Reject identifiers from another edition. Do not send machine paths, raw manifests or draft text.
5. Resolve the seven 0196 inventory entries (status, work, edition, source, versions, translation progress and job). Distinguish standalone APIs from data already embedded in a browser summary. Leave download-plan paging to 0225. Synchronize the 0195 JSON and Markdown with the candidate, including dependent flow owners. Keep all existing contract checks active.

## Acceptance criteria

- Both clients can tell what is stored, missing or unavailable. Reading job status never schedules a job. No library root still permits catalog search.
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

- Does a draft count or a total silently turn into readable chapters?

## Counterexample searches

- A Russian source and an unrelated draft share a work. Empty sources and an unavailable volume must be different results.

## Verification

- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/mcp ./internal/runtime ./tests/contracts","evidenceRef":"docs/progress.md"}`

## Documentation updates

- APK manages .tasks/0196-read-library-inventory-and-download-state.md
- Integration owner updates docs/progress.md
- Update only the allowed documentation for the behavior actually verified.

## Notes

- Milestone: W6. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
