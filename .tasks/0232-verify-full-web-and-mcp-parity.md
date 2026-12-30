# Task 0232 - Verify complete web and MCP product parity

State: doing
Owner: codex-next
Mode: mvp
Lane: testing
Type: test
Scope: internal,tests,docs
Risk: medium
Parallel: false
Depends on: 0206,0212,0213,0227
Tags: parity,w6,INTERACTIVE

## Goal

Close the 0195 baseline with executable evidence, without waiting for any optional client policy or reader replacement.

## Context files

- docs/engineering/web-mcp-matrix.md
- tests/contracts/fixtures/web_mcp_inventory.json
- tests/contracts/web_mcp_inventory_test.go
- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- tests/contracts/parity_test.go
- tests/acceptance/hermes_test.go
- internal/httpapi/routes.go
- internal/httpapi/browser_library.go
- internal/httpapi/watch.go
- docs/hermes.md

## Files allowed to edit

- internal/mcp/relations.go
- internal/mcp/relations_test.go
- internal/mcp/size_test.go
- docs/engineering/mcp-tool-sizes.md
- tests/contracts/fixtures/web_mcp_inventory.json
- tests/contracts/web_mcp_inventory_test.go
- tests/contracts/web_mcp_flows_test.go
- tests/acceptance/mcp_parity_test.go
- docs/engineering/web-mcp-matrix.md
- docs/hermes.md
- docs/web-ui.md
- docs/scope.md
- tests/contracts/parity_test.go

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

1. Read the relevant handoff section and completed dependency evidence (0206, 0212, 0213, 0227). Reproduce the case below in an isolated fixture before editing implementation.
2. Resolve every 0193 operation and the new timeline and undo actions to exact tools. Remove pending markers for this baseline. Document how to register later reader/profile pairs and detect untracked operations. Track capabilities from the existing reader roadmap by their explicit follow-up ID until that pair lands.
3. Run browser HTTP, MCP stdio and authenticated MCP HTTP against equivalent private seeds. Compare IDs through fixture mappings, effective state, eligibility, side effects and typed errors. Use fake providers, downloader and Watcher.
4. Test two different client and model strings with identical credentials for identical capability lists and outcomes. Update outdated docs for reader, deployment examples, external effects and optional profiles without claiming a production run.
5. Include a non-skipped test matching the prefix `TestMCPParity` and verify that its name appears in the output.
6. Explicitly check direct state=confirmed creation for both relations and origins. Two MCP calls can leave a proposal behind. Report a remaining functional gap to the owner before closure. Never delete an unmet baseline operation, waive it or claim atomic equivalence by editing the fixture alone.

## Acceptance criteria

- No missing baseline operations. Include multilingual lookup, failed cover lookup after successful add, 210 vs zero imports, archive, chapter reads, correction 42 → 142 → 42 and explicit job scheduling.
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

- Would removing a feature, weakening checks, or filtering by model still make this test pass?

## Counterexample searches

- Temporarily omit one operation in a fixture. Ensure the comparison reports the exact gap. Retry a lost response and test a stale revision over both transports.

## Verification

- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/mcp ./tests/contracts","evidenceRef":"docs/progress.md"}`
- `{"id":"flows","type":"automated","required":true,"environment":"local","profile":"integration","command":"go test -count=1 -v -run '^TestMCPParity' ./tests/acceptance","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Demonstrate the counterexample in this card with an isolated fixture. Report the concrete before/after result and reference the test and candidate SHA. Reuse trusted automated output when it demonstrates the case.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- APK manages .tasks/0232-verify-full-web-and-mcp-parity.md
- Integration owner updates docs/progress.md
- Update only the allowed documentation for the behavior actually verified.

## Notes

- Include both confirmed-at-creation commands through the existing shared service before asserting parity. Verify the MCP package and retain the explicit list of MCP-only capabilities.
- Milestone: W6. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
