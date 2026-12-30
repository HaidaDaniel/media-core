# Task 0239 - Download verified EPUB and TXT before retranslation support

State: doing
Owner: codex-next
Mode: mvp
Lane: implementation
Type: feature
Scope: web,docs,tests
Risk: medium
Parallel: false
Depends on: 0168,0233,0163
Tags: reader,w8,INTERACTIVE

## Goal

Use the 0168 service for immediate export of a verified selection. Keep the 0169 retranslation controls and prerequisite 0148 separate.

## Context files

- docs/engineering/web-mcp-matrix.md
- tests/contracts/fixtures/web_mcp_inventory.json
- tests/contracts/web_mcp_inventory_test.go
- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- web/src/reader/Reader.tsx
- web/src/api/client.ts
- web/e2e/reader.spec.ts
- .tasks/0168-export-a-verified-selection-as-epub-or-plain-text.md
- .tasks/0169-offer-book-exports-and-targeted-retranslation-from-reader.md

## Files allowed to edit

- docs/engineering/web-mcp-matrix.md
- tests/contracts/fixtures/web_mcp_inventory.json
- tests/contracts/web_mcp_inventory_test.go
- web/src/reader/BookExport.tsx
- web/src/reader/BookExport.test.tsx
- web/src/reader/Reader.tsx
- web/src/reader/exportApi.ts
- web/e2e/readerExport.spec.ts
- docs/web-ui.md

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

1. Read the relevant handoff section and completed dependency evidence (0168, 0233, 0163). Reproduce the case below in an isolated fixture before editing implementation.
2. Expose explicit version, format, range and ordered chapter choices from the reader. Show included and omitted chapters and the pinned version before requesting a file.
3. Use the authenticated download route, respect size limits and stale plans, release object URLs and report actual success or failure. Keep export separate from the library backup and reading position.
4. Reuse 0169 controls if already present. Test the generated TXT and EPUB contents for UTF-8, TOC order, valid escaped title and selection. Do not generate a second EPUB implementation.
5. Run the packaged browser fixture locally on disposable data. Record viewport, browser build and the observed behavior.
6. Point the documented export entry to the real UI and include the verified 0168 preview and export routes. Keep these pending for MCP task 0240 until it proves byte-level agreement. Synchronize the 0195 JSON and Markdown with the candidate, including dependent flow owners. Keep all existing contract checks active.

## Acceptance criteria

- A Russian text and a Japanese title export with correct chapter order. A gap requires explicit review. A missing selected version cannot silently fall back to another one.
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

- Can someone use an external reader without first deploying Translator Agent?

## Counterexample searches

- Cancel download, expire the session after preview, or change the revision between preview and download. Verify no misleading success.

## Verification

- `{"id":"inventory","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./tests/contracts","evidenceRef":"docs/progress.md"}`
- `{"id":"web","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec tsc --noEmit && pnpm --dir web exec vitest run src/reader","evidenceRef":"docs/progress.md"}`
- `{"id":"browser","type":"automated","required":true,"environment":"local","profile":"integration","command":"pnpm --dir web exec playwright test e2e/readerExport.spec.ts --workers=1","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Demonstrate the counterexample in this card with an isolated fixture. Report the concrete before/after result and reference the test and candidate SHA. Reuse trusted automated output when it demonstrates the case.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- APK manages .tasks/0239-download-book-exports-before-retranslation.md
- Integration owner updates docs/progress.md
- Update only the allowed documentation for the behavior actually verified.

## Notes

- Milestone: W8. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
