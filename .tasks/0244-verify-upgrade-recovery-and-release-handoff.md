# Task 0244 - Verify upgrade, recovery and an owner-controlled release handoff

State: doing
Owner: codex-next
Mode: mvp
Lane: testing
Type: test
Scope: docs,tests
Risk: high
Parallel: false
Depends on: 0217,0232,0241
Tags: handoff,w9

## Goal

Prepare the reviewed candidate and a rollback rehearsal for the owner. This task ends before publication or production changes.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- docs/engineering/deployment.md
- docs/engineering/backup-restore.md
- tests/acceptance/hermes_test.go
- tests/acceptance/paired_restore_test.go
- scripts/build-release.sh
- docs/decisions.md

## Files allowed to edit

- docs/engineering/parity-release-checklist.md
- tests/acceptance/parity_upgrade_test.go
- tests/contracts/web_mcp_inventory_test.go
- tests/contracts/fixtures/web_mcp_inventory.json
- docs/engineering/web-mcp-matrix.md
- .tasks/0244-verify-upgrade-recovery-and-release-handoff.md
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

1. Read the relevant handoff section and completed dependency evidence (0217, 0232, 0241). Reproduce the case below in an isolated fixture before editing implementation.
2. Record included tasks and exceptions. Verify equal-capability baseline and every additional action present at this SHA including later reader and any explicitly enabled optional modules. Recheck every task's trusted tests and unresolved findings.
3. Build and exercise an isolated upgrade from the last supported populated schema, preserve legacy history, do a v3 recovery with matching book bytes, and rehearse reverting to the correct pre-migration binary and data pair. Do not assume an older binary accepts a newer schema.
4. Provide separate checklists for code publication, installation, timer opt-in and post-deploy readback. Include exact artifact hashes, idle checks, mount capacity, restoration deadline, smoke and rollback triggers. Distinguish simulated and future real steps.
5. Include a non-skipped test matching the prefix `TestParityUpgrade` and verify that its name appears in the output.

## Acceptance criteria

- A reviewer can reproduce the checks and roll back on disposable data. Document missing feature flags or skipped optional modules and retain the plain renderer. No upload, live service change or production approval inferred.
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

- Can a future operator tell what is verified, what still needs authorization and what must be restored together?

## Counterexample searches

- Use a pre-upgrade binary with a later schema and simulate missing book storage and an interrupted capture. Exercise the documented safe recovery path.

## Verification

- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./tests/contracts","evidenceRef":"docs/progress.md"}`
- `{"id":"flows","type":"automated","required":true,"environment":"local","profile":"integration","command":"go test -count=1 -v -run '^TestParityUpgrade' ./tests/acceptance","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Demonstrate the counterexample in this card with an isolated fixture. Report the concrete before/after result and reference the test and candidate SHA. Reuse trusted automated output when it demonstrates the case.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record task status and evidence in docs/progress.md
- Update only the allowed documentation for the behavior actually verified.

## Notes

- Milestone: W9. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
