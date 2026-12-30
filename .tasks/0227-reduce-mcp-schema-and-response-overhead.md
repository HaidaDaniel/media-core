# Task 0227 - Reduce MCP description and response overhead for every client

State: doing
Owner: codex-next
Mode: mvp
Lane: implementation
Type: feature
Scope: internal,tests,docs
Risk: medium
Parallel: false
Depends on: 0195,0196,0218,0219,0220,0221,0222,0223,0224,0225,0226
Tags: parity,w6,INTERACTIVE

## Goal

Help clients find and call the right action with concise contracts while all models retain equal access.

## Context files

- docs/engineering/web-mcp-matrix.md
- tests/contracts/fixtures/web_mcp_inventory.json
- tests/contracts/web_mcp_inventory_test.go
- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- internal/mcp/server.go
- internal/mcp/catalog_writes.go
- internal/mcp/library.go
- internal/mcp/errors.go
- internal/mcp/server_test.go
- tests/acceptance/hermes_test.go

## Files allowed to edit

- docs/engineering/mcp-tool-sizes.md
- internal/mcp/changes.go
- internal/mcp/inventory.go
- internal/mcp/book_export.go
- internal/mcp/published_reader.go
- internal/mcp/reading_position.go
- internal/mcp/batch_reads_test.go
- docs/engineering/web-mcp-matrix.md
- tests/contracts/fixtures/web_mcp_inventory.json
- tests/contracts/web_mcp_inventory_test.go
- internal/mcp/server.go
- internal/mcp/library.go
- internal/mcp/catalog_writes.go
- internal/mcp/relations.go
- internal/mcp/annotations.go
- internal/mcp/reading.go
- internal/mcp/imports.go
- internal/mcp/errors.go
- internal/mcp/size_test.go
- tests/acceptance/hermes_test.go
- docs/hermes.md
- internal/mcp/artwork_reads.go
- internal/mcp/artwork_changes.go
- internal/mcp/downloads.go
- internal/mcp/inbox.go
- internal/mcp/watch_commands.go
- internal/mcp/reader.go
- internal/mcp/translations.go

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

1. Read the relevant handoff section and completed dependency evidence (0195, 0196, 0218, 0219, 0220, 0221, 0222, 0223, 0224, 0225, 0226). Reproduce the case below in an isolated fixture before editing implementation.
2. Measure serialized input schema, output schema, description and representative result bytes per tool before changes. Distinguish what travels on the wire from what a particular client may include in context.
3. Remove redundant prose, retain action-specific required fields and failure guidance. Keep compatibility for existing names, structured output and validation. Prefer bounded summaries with IDs and explicit continuation over unsolicited large bodies.
4. Compare the same action set before and after on stdio and HTTP. Publish a repeatable per-tool size budget from measured fixtures. Correct destructive and open-world annotations for mixed, external or irreversible actions.
5. Include a non-skipped test matching the prefix `TestHermes` and verify that its name appears in the output.
6. Retain the 0195 role and action checks when reducing tool descriptions. Update the registry for any actual schema evolution. Preserve proof that release projection differs from Watcher history. Synchronize the 0195 JSON and Markdown with the candidate, including dependent flow owners. Keep all existing contract checks active.

## Acceptance criteria

- Show a measured decrease for the original 26 tools together and separately report the expanded set. Every full client can still discover and call every supported action.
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

- Could a smaller response silently truncate choices or hide a capability based on client identity?

## Counterexample searches

- Exercise a client that ignores hints, changes clientInfo or omits an optional field. Check identical capabilities and stable typed errors.

## Verification

- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/mcp ./tests/contracts","evidenceRef":"docs/progress.md"}`
- `{"id":"flows","type":"automated","required":true,"environment":"local","profile":"integration","command":"go test -count=1 -v -run '^TestHermes' ./tests/acceptance","evidenceRef":"docs/progress.md"}`

## Documentation updates

- APK manages .tasks/0227-reduce-mcp-schema-and-response-overhead.md
- Integration owner updates docs/progress.md
- Update only the allowed documentation for the behavior actually verified.

## Notes

- Reconciled with the new tools before claim. Cover their annotations and publish per-tool wire measurements as a tracked report. Preserve existing role and enum checks.
- Milestone: W6. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
