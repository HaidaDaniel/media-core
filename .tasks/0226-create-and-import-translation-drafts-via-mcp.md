# Task 0226 - Create translation drafts and import staged translations via MCP

State: doing
Owner: codex-next
Mode: mvp
Lane: implementation
Type: feature
Scope: internal,tests,docs
Risk: high
Parallel: false
Depends on: 0196,0204,0224
Tags: parity,w6

## Goal

Support the existing web operations for local drafts and external translations under the same checks and no automatic dispatch.

## Context files

- docs/engineering/web-mcp-matrix.md
- tests/contracts/fixtures/web_mcp_inventory.json
- tests/contracts/web_mcp_inventory_test.go
- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- internal/httpapi/browser_library.go
- internal/app/library_import.go
- internal/library/import_external.go
- internal/library/translations.go
- web/src/content/contentInbox.tsx

## Files allowed to edit

- internal/mcp/inbox.go
- internal/library/import_external.go
- internal/library/inbox_confirmation.go
- internal/library/inbox_confirmation_test.go
- docs/engineering/web-mcp-matrix.md
- tests/contracts/fixtures/web_mcp_inventory.json
- internal/mcp/translations.go
- internal/mcp/translations_test.go
- internal/mcp/server.go
- internal/app/library_import.go
- internal/httpapi/browser_library.go
- tests/contracts/translation_actions_test.go
- docs/hermes.md
- internal/app/library_api.go
- .tasks/0226-create-and-import-translation-drafts-via-mcp.md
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

1. Read the relevant handoff section and completed dependency evidence (0196, 0204, 0224). Reproduce the case below in an isolated fixture before editing implementation.
2. Expose explicit language, edition, source revision and staged choice. Reuse existing service validation and inbox proof for external translation imports.
3. Return version identity, origin, status, counts and any unmatched chapters. Preserve manually imported revisions. Keep a draft out of the normal reader.
4. Verify retry and 0204 history with a changed source, duplicate, partial mapping and two languages. Reuse the current browser response mapping and typed errors.
5. Update draft creation and external translation import separately. Match the current browser form and preserve version identity and failure semantics. Synchronize the 0195 JSON and Markdown with the candidate, including dependent flow owners. Keep all existing contract checks active.

## Acceptance criteria

- On the same fixture, web and MCP show identical translation versions and progress. No inference, automatic publishing or replacement of manual work.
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

- Could a client assume a successful draft creation means a readable translation exists?

## Counterexample searches

- Import a Russian source book, then a Russian translation tied to an earlier Japanese revision. Verify that the two roles remain separate.

## Verification

- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/mcp ./internal/app ./internal/library ./internal/httpapi ./tests/contracts","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Demonstrate the counterexample in this card with an isolated fixture. Report the concrete before/after result and reference the test and candidate SHA. Reuse trusted automated output when it demonstrates the case.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record task status and evidence in docs/progress.md
- Update only the allowed documentation for the behavior actually verified.

## Notes

- Reconciled before claim with 0224. Keep inline imports, add a translation-only staged choice using the existing immutable snapshot and transaction guard. Include library verification.
- Milestone: W6. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
