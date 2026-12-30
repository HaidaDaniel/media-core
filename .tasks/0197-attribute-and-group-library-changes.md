# Task 0197 - Attribute library requests at trusted entry points

State: blocked
Owner: none
Mode: mvp
Lane: implementation
Type: feature
Scope: internal,docs
Risk: high
Parallel: false
Depends on: 0195
Tags: history,w6

## Goal

Carry a server-derived channel, authenticated actor, request correlation and optional operation group to the write transaction without changing existing domain history.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- internal/mcp/server.go
- internal/mcp/http.go
- internal/mcp/catalog_writes.go
- internal/httpapi/routes.go
- internal/app/contracts.go
- internal/runtime/runtime.go
- internal/app/mutation.go

## Files allowed to edit

- internal/domain/change_context.go
- internal/domain/change_context_test.go
- internal/app/contracts.go
- internal/app/mutation.go
- internal/httpapi/routes.go
- internal/httpapi/browser_library.go
- internal/httpapi/security.go
- internal/httpapi/server.go
- internal/httpapi/change_context_test.go
- internal/mcp/server.go
- internal/mcp/http.go
- internal/mcp/activity.go
- internal/mcp/catalog_writes.go
- internal/mcp/annotations.go
- internal/mcp/reading.go
- internal/mcp/imports.go
- internal/mcp/relations.go
- internal/mcp/change_context_test.go
- internal/runtime/runtime.go
- internal/cli/cli.go
- docs/application-contract.md
- internal/cli/add.go
- internal/cli/progress.go
- internal/cli/imports.go
- internal/app/imports.go
- internal/httpapi/library_api.go
- internal/cli/acquisition.go
- internal/cli/apikey.go
- internal/cli/consumption.go
- internal/cli/intention.go
- internal/cli/library.go
- internal/cli/library_content.go
- internal/cli/notes.go
- internal/cli/ratings.go
- internal/cli/references.go
- internal/cli/relations.go
- internal/cli/releases.go
- internal/cli/tags.go
- .tasks/0197-attribute-and-group-library-changes.md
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

1. Read the relevant handoff section and completed dependency evidence (0195). Reproduce the case below in an isolated fixture before editing implementation.
2. Define an immutable context value in a shared leaf package. Set it at HTTP session, MCP HTTP, stdio and local entry points. Give imports and automation distinct origins. Explicitly represent a shared owner identity as shared.
3. Preserve the V1 actor for display and replay compatibility, label supplied identity as claimed. Do not trust model, principal, clientInfo, group or origin strings as authorization. Pass request context through mutation paths. For legacy CLI writes use a single CLI service constructor or an explicit channel default only for the local command process.
4. Specify bounded server-owned group IDs for one command or explicit batch. Separate retries from unrelated requests. Document a bridge for CLI handlers without a context and test concurrent isolation.

## Acceptance criteria

- Web, stdio and HTTP calls with identical claims have correct distinct channel attribution, the same permissions, and compatible replay results. Unknown origin is explicit.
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

- Which process supplies each trusted field and does context survive callbacks without entering payload hashes?

## Counterexample searches

- Two concurrent clients reuse a label and request ID. Cancel one while the other commits. Verify no actor leakage and preserve existing conflict semantics.

## Verification

- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/domain ./internal/app ./internal/httpapi ./internal/mcp ./internal/runtime ./internal/cli","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Demonstrate the counterexample in this card with an isolated fixture. Report the concrete before/after result and reference the test and candidate SHA. Reuse trusted automated output when it demonstrates the case.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record task status and evidence in docs/progress.md
- Update only the allowed documentation for the behavior actually verified.

## Notes

- Scope reconciled at b174b22. The scoped API key boundary, release import service and legacy CLI commands create their own contexts outside the initially listed files. Include those entry points to keep CLI defaults local and associate imports with the actual transport.
- Milestone: W6. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
- block: Waiting on explicit approval of the expanded adapter file list for verification of 83e1dff. Focused checks and three race runs passed.
