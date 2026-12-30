# Task 0223 - Select covers and discover titles and adaptations from MCP

State: review
Owner: codex-next
Mode: mvp
Lane: implementation
Type: feature
Scope: internal,tests,docs
Risk: high
Parallel: false
Depends on: 0203,0222
Tags: parity,w6

## Goal

Expose select/replace, discover-book, find-missing and clear-cache, including equivalent optional discovery during addition.

## Context files

- docs/engineering/web-mcp-matrix.md
- tests/contracts/fixtures/web_mcp_inventory.json
- tests/contracts/web_mcp_inventory_test.go
- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- internal/httpapi/artwork.go
- internal/artwork/catalog.go
- internal/artwork/service.go
- web/src/artwork/BookCatalog.tsx
- web/src/add/QuickAddPage.tsx
- internal/mcp/catalog_writes.go

## Files allowed to edit

- internal/artwork/requests.go
- internal/artwork/requests_test.go
- internal/store/artwork.go
- internal/store/catalog.go
- internal/store/artwork_requests.go
- internal/app/addition.go
- internal/app/mutation.go
- internal/mcp/artwork_reads.go
- internal/mcp/artwork_reads_test.go
- tests/contracts/web_mcp_inventory_test.go
- docs/engineering/web-mcp-matrix.md
- tests/contracts/fixtures/web_mcp_inventory.json
- internal/mcp/artwork_changes.go
- internal/mcp/artwork_changes_test.go
- internal/mcp/server.go
- internal/mcp/catalog_writes.go
- internal/runtime/runtime.go
- internal/artwork/service.go
- internal/artwork/catalog.go
- internal/httpapi/artwork.go
- tests/contracts/artwork_actions_test.go
- docs/hermes.md
- .tasks/0223-select-and-discover-artwork-via-mcp.md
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

1. Read the relevant handoff section and completed dependency evidence (0203, 0222). Reproduce the case below in an isolated fixture before editing implementation.
2. Match the web provider, permission, network disclosure and target checks. Keep legacy add local unless discovery is deliberately requested. Support skip-cover, alternative titles, bounded continuation and explicit replacement.
3. Report saved book separately from provider result. Protect manual covers, show ambiguous candidates and respect catalog identity. Distinguish cache cleanup from deleting a selection and report irreversibility.
4. Bind retries to requests, reuse the 0203 event group, preserve failed and partial results. Test two clients racing on a work and ensure discovery never overwrites an intervening manual edit.
5. Map the five 0223 rows including separate initial selection and replacement. Check the post-create discovery branch without turning offline add into a network call. Synchronize the 0195 JSON and Markdown with the candidate, including dependent flow owners. Keep all existing contract checks active.

## Acceptance criteria

- A synthetic Japanese add can receive RU/EN aliases, links and a cover exactly once on a confirmed match. Ambiguity, offline lookup and disabled artwork keep the saved title.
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

- Can an optional metadata failure be mistaken for a failed book save and cause a duplicate?

## Counterexample searches

- Repeat a selection with an expired handle after success, then retry missing-cover pagination while another work becomes covered.

## Verification

- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/mcp ./internal/runtime ./internal/artwork ./internal/httpapi ./internal/store ./internal/app ./tests/contracts","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Demonstrate the counterexample in this card with an isolated fixture. Report the concrete before/after result and reference the test and candidate SHA. Reuse trusted automated output when it demonstrates the case.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record task status and evidence in docs/progress.md
- Update only the allowed documentation for the behavior actually verified.

## Notes

- Reconciled before claim with 0203 and 0222. Atomic receipts use the existing mutation journal in the cover and discovery store transactions. Include the canonical add request hash so an offline replay cannot silently opt into a provider. Reuse the existing preview projection and fixtures.
- Milestone: W6. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
