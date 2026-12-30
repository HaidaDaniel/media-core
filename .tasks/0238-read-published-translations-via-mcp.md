# Task 0238 - Read published translations and compare versions via MCP

State: doing
Owner: codex-next
Mode: mvp
Lane: implementation
Type: feature
Scope: internal,tests,docs
Risk: medium
Parallel: false
Depends on: 0162,0163,0220,0219
Tags: reader,w8,INTERACTIVE

## Goal

Match the published-version picker and reading experience with explicit immutable version choices and bounded text.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- internal/app/reader.go
- internal/app/library_api.go
- internal/httpapi/reader.go
- web/src/reader/Reader.tsx
- internal/mcp/server.go

## Files allowed to edit

- internal/mcp/published_reader.go
- internal/mcp/published_reader_test.go
- internal/mcp/server.go
- internal/mcp/reader.go
- tests/contracts/reader_version_test.go
- docs/engineering/web-mcp-matrix.md
- tests/contracts/fixtures/web_mcp_inventory.json
- tests/contracts/web_mcp_inventory_test.go
- docs/hermes.md
- internal/mcp/book_status.go
- internal/app/book_status.go
- internal/app/book_status_test.go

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

1. Read the relevant handoff section and completed dependency evidence (0162, 0163, 0220, 0219). Reproduce the case below in an isolated fixture before editing implementation.
2. Reuse 0162 resolution and 0163 version selection semantics. Expose available published versions with language, origin, coverage and immutable IDs per chapter.
3. Use the original-reader chunk contract for a selected translation. Pin source and selected digest. Support comparing two explicitly chosen versions by stable chapter key using two pinned reads. Include absence and mismatch reasons. Connect get_book_status to the verified publication selector.
4. Exercise drafts, approved-only rows, unaligned manual imports and revised source text. Keep translation requests and publication outside ordinary reads.

## Acceptance criteria

- The same selected translation yields the same text as the web reader. No automatic substitution, no silent exposure of draft bytes and no changed progress.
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

- Can the caller distinguish translation availability from a separate native-language source?

## Counterexample searches

- Remove one version or publish a different one between chunks. The next chunk continues the original selection or clearly requires reselection.

## Verification

- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/mcp ./tests/contracts ./internal/app","evidenceRef":"docs/progress.md"}`

## Documentation updates

- APK manages .tasks/0238-read-published-translations-via-mcp.md
- Integration owner updates docs/progress.md
- Update only the allowed documentation for the behavior actually verified.

## Notes

- Milestone: W8. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
