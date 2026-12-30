# Task 0240 - Share verified book exports over MCP

State: doing
Owner: codex-next
Mode: mvp
Lane: implementation
Type: feature
Scope: internal,tests,docs
Risk: medium
Parallel: false
Depends on: 0239,0238
Tags: reader,w8,INTERACTIVE

## Goal

Give full MCP clients the same explicit EPUB and TXT selection and bytes without exposing local file paths or browser secrets.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- internal/httpapi/browser_library.go
- internal/app/export.go
- internal/mcp/server.go
- .tasks/0168-export-a-verified-selection-as-epub-or-plain-text.md

## Files allowed to edit

- internal/app/book_export.go
- internal/app/book_export_test.go
- internal/mcp/book_export.go
- internal/mcp/book_export_test.go
- internal/mcp/server.go
- tests/contracts/mcp_book_export_test.go
- docs/engineering/web-mcp-matrix.md
- tests/contracts/fixtures/web_mcp_inventory.json
- tests/contracts/web_mcp_inventory_test.go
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

1. Read the relevant handoff section and completed dependency evidence (0239, 0238). Reproduce the case below in an isolated fixture before editing implementation.
2. Map preview to the same version, format, order, missing-key and byte limits as 0168. Preserve the user's explicit selection. Bind continuation to that immutable selection and authenticated caller. If current MCP transport helpers cannot carry bytes directly, use an explicit bounded chunk schema and exercise both client paths.
3. Deliver bounded binary chunks or client-supported resources with content type, total, digest and explicit end. Keep large books out of tool summaries and avoid arbitrary destination paths or public URLs.
4. Reassemble a multi-part fixture and compare with HTTP for identical pinned inputs, normalizing only documented nondeterministic packaging metadata. Update the operation matrix.

## Acceptance criteria

- A full client can save the same text and ordered EPUB as the browser. A caller cannot use an expired continuation to read other content.
- Cover both the normal path and the edge case in the focused checks. Preserve all unrelated behavior.

## Correctness assumptions

- Follow the actual interfaces at the integrated SHA. Some allowed files are new. If a prerequisite chose a different path, reconcile the task scope with the owner before editing outside it.

## Invariants

- Preserve the immutable source, key and digest. No implicit progress on open, scroll initialization or prefetch. Keep chapter text out of logs.
- Local synthetic state only. Do not access the live library, send messages, run real external jobs, push or deploy.

## Required evidence

- The supervised worker edits only the literal worker paths. The integration owner records lifecycle and verification.
- Supply the exact test names, command outcomes, sanitized observed values and remaining limitations. No real credentials, book text or user records.

## Review questions

- Is the transfer usable on stdio and stateless HTTP without a browser login?

## Counterexample searches

- Mix up two version handles, request the last chunk twice, and simulate an unavailable revision. Ensure a partial file is never reported complete.

## Verification

- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/mcp ./tests/contracts","evidenceRef":"docs/progress.md"}`

## Documentation updates

- APK manages .tasks/0240-share-verified-exports-via-mcp.md
- Integration owner updates docs/progress.md
- Update only the allowed documentation for the behavior actually verified.

## Notes

- Reconciled before claim against 0168. Reuse its service permission and current plan validation for each chunk without regenerating all EPUB bytes each time. Add deterministic expiry coverage at the service clock.
- Milestone: W8. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
