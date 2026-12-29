# Task 0220 - Read verified original chapters and contents over MCP

State: doing
Owner: opencode-work-20261229
Mode: mvp
Lane: implementation
Type: feature
Scope: internal,docs,tests
Risk: medium
Parallel: false
Depends on: 0196
Tags: parity,w6,INTERACTIVE

## Goal

Give a full client the same verified chapter and table of contents as the embedded reader without sending a whole book into context.

## Context files

- docs/engineering/web-mcp-matrix.md
- tests/contracts/fixtures/web_mcp_inventory.json
- tests/contracts/web_mcp_inventory_test.go
- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- internal/app/reader.go
- internal/httpapi/reader.go
- internal/httpapi/reader_test.go
- web/src/reader/Reader.tsx
- internal/mcp/server.go

## Files allowed to edit

- docs/engineering/web-mcp-matrix.md
- tests/contracts/fixtures/web_mcp_inventory.json
- internal/mcp/reader.go
- internal/mcp/reader_test.go
- internal/mcp/server.go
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

1. Read the relevant handoff section and completed dependency evidence (0196). Reproduce the case below in an isolated fixture before editing implementation.
2. Expose explicit edition, source and immutable revision with TOC page or chapter number via app.ReadOriginal. Require deliberate text retrieval. Return previous/next references and title.
3. Provide bounded UTF-8 chunks with an opaque continuation tied to chapter identity and digest. Keep text in clearly labelled untrusted data separate from tool guidance. No filesystem identifiers.
4. Test direct read, repeated page, mixed scripts and missing or corrupt blobs. Compare reconstructed text to the HTTP fixture and check zero progress writes.
5. Resolve the 0220 original-reader action. Map both TOC and chunk retrieval to the actual pinned endpoint. Preserve the separation from drafts and position updates. Synchronize the 0195 JSON and Markdown with the candidate, including dependent flow owners. Keep all existing contract checks active.

## Acceptance criteria

- Read a sparse, multi-page original including Japanese and Cyrillic without skipped or repeated characters. A stale continuation cannot join two revisions.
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

- Do prefetch, paging or reading alone change a saved anchor or consumed status?

## Counterexample searches

- Move the current revision between chunks, use a foreign edition and try a non-book. Pinned valid content stays exact or fails explicitly.

## Verification

- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/mcp ./tests/contracts","evidenceRef":"docs/progress.md"}`

## Documentation updates

- APK manages .tasks/0220-read-verified-original-chapters-via-mcp.md
- Integration owner updates docs/progress.md
- Update only the allowed documentation for the behavior actually verified.

## Notes

- Milestone: W6. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
