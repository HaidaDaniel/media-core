# Task 0222 - Search, preview and retrieve covers via MCP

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

Enable existing artwork providers in the MCP runtime under the same configuration and expose useful image results.

## Context files

- docs/engineering/web-mcp-matrix.md
- tests/contracts/fixtures/web_mcp_inventory.json
- tests/contracts/web_mcp_inventory_test.go
- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- internal/httpapi/artwork.go
- internal/artwork/service.go
- internal/artwork/cache.go
- internal/runtime/runtime.go
- web/src/artwork/artworkApi.ts

## Files allowed to edit

- docs/engineering/web-mcp-matrix.md
- tests/contracts/fixtures/web_mcp_inventory.json
- internal/mcp/artwork_reads.go
- internal/mcp/artwork_reads_test.go
- internal/mcp/server.go
- internal/runtime/runtime.go
- internal/runtime/runtime_test.go
- internal/artwork/service.go
- docs/hermes.md
- internal/mcp/http.go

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
2. Compare runtime serve and runMCP initialization including artwork serving on work details. Share construction and provider availability. Keep disabled mode explicit without breaking catalog tools.
3. Implement provider list, explicit search using supplied titles and alternatives, preview and current image reads. Return compact provenance and short-lived selection handles. Retrieve bounded image content on demand using a supported SDK content type.
4. Keep the preview cache valid across separate HTTP calls to the same configured service. Enforce expiry and target restrictions. Distinguish provider lookup from local reads and never accept arbitrary fetch URLs.
5. Resolve the four 0222 rows for provider list, search, preview and saved bytes. Keep explicit selection and replacement with 0223. Preserve the missing-cache counterexample. Synchronize the 0195 JSON and Markdown with the candidate, including dependent flow owners. Keep all existing contract checks active.

## Acceptance criteria

- Using fictional provider fixtures, an EN alias resolves an image, a second request retrieves it and selection stays unchanged. A saved image is retrievable without a browser cookie.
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

- Can an MCP connection display the selected image independently of the web session?

## Counterexample searches

- Test provider disabled, expired handle, malformed image and a preview from another target with a local fake. Verify no automatic Internet calls on library list.

## Verification

- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/mcp ./internal/runtime ./internal/artwork ./tests/contracts","evidenceRef":"docs/progress.md"}`

## Documentation updates

- APK manages .tasks/0222-search-and-preview-artwork-via-mcp.md
- Integration owner updates docs/progress.md
- Update only the allowed documentation for the behavior actually verified.

## Notes

- Milestone: W6. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
