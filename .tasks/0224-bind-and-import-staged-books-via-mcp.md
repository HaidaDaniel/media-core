# Task 0224 - Bind sources and import staged books through MCP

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

Expose source binding, staged item listing, import preview and confirmed import by the same safe identifiers as the browser.

## Context files

- docs/engineering/web-mcp-matrix.md
- tests/contracts/fixtures/web_mcp_inventory.json
- tests/contracts/web_mcp_inventory_test.go
- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- internal/httpapi/browser_library.go
- internal/app/library_import.go
- internal/library/inbox.go
- internal/library/inbox_confirmation.go
- internal/library/inbox_picker.go
- web/src/content/InboxPicker.tsx

## Files allowed to edit

- internal/library/store.go
- internal/library/inbox.go
- internal/library/inbox_confirmation_test.go
- internal/app/library_import_test.go
- docs/engineering/web-mcp-matrix.md
- tests/contracts/fixtures/web_mcp_inventory.json
- internal/mcp/inbox.go
- internal/mcp/inbox_test.go
- internal/mcp/server.go
- internal/app/library_import.go
- internal/httpapi/browser_library.go
- internal/library/inbox_confirmation.go
- tests/contracts/inbox_actions_test.go
- docs/hermes.md
- internal/app/library_api.go
- .tasks/0224-bind-and-import-staged-books-via-mcp.md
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
2. Inspect BrowserInbox, BrowserInboxName and both preview modes. Keep work, edition, source, language and target selection explicit. Support a new work or an existing one according to actual UI options.
3. Return a short-lived opaque choice with a reviewable summary. Validate source/destination identity again on confirmation. Reuse the inbox service and original constraints. No model-supplied paths, commands or arbitrary uploads.
4. Check replay, duplicate, changed file, ambiguous selection and partial import with synthetic files. Emit the 0204 group and return a stable book/status link.
5. Resolve source binding, staged listing, preview and import. Keep inbox handles, target validation and immutable preview evidence in the contract. Synchronize the 0195 JSON and Markdown with the candidate, including dependent flow owners. Keep all existing contract checks active.

## Acceptance criteria

- An item can be selected by name without pasting internal IDs. Repeated confirmation cannot create duplicate books. The check and actual imported edition agree.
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

- Does preview prove the exact bytes and target that will be imported?

## Counterexample searches

- Replace the staged item between preview and confirm or choose an edition from another work. Verify rejection and preservation of the inbox.

## Verification

- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/mcp ./internal/app ./internal/library ./internal/httpapi ./tests/contracts","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Demonstrate the counterexample in this card with an isolated fixture. Report the concrete before/after result and reference the test and candidate SHA. Reuse trusted automated output when it demonstrates the case.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record task status and evidence in docs/progress.md
- Update only the allowed documentation for the behavior actually verified.

## Notes

- Reconciled before claim. The binding transaction is in store.go and InboxImportRequest in inbox.go. Recheck the selected work and edition in the same transaction as the source change, preserving existing browser and CLI contracts.
- Milestone: W6. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
