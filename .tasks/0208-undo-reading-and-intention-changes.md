# Task 0208 - Undo reading, consumption and intention changes

State: review
Owner: codex-next
Mode: mvp
Lane: implementation
Type: feature
Scope: internal,docs
Risk: high
Parallel: false
Depends on: 0199,0206
Tags: history,w6

## Goal

Introduce shared preview and compensation for a single eligible observation. Keep all historical observations.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- internal/app/progress.go
- internal/store/progress.go
- internal/app/consumption.go
- internal/app/intention.go
- internal/mcp/reading_test.go

## Files allowed to edit

- internal/app/undo.go
- internal/app/undo_test.go
- internal/store/undo.go
- internal/store/undo_test.go
- internal/store/progress.go
- internal/store/consumption.go
- internal/store/intention.go
- internal/app/timeline.go
- docs/application-contract.md
- .tasks/0208-undo-reading-and-intention-changes.md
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

1. Read the relevant handoff section and completed dependency evidence (0199, 0206). Reproduce the case below in an isolated fixture before editing implementation.
2. Define typed inverse operations for progress per unit, consumption and intention. Distinguish ordinary append, retraction and supersession. Reject unsupported histories explicitly until a correct inverse exists.
3. Recompute the before value and expected resulting revision inside one short transaction. Reuse transaction-local domain helpers. Persist the correction, its link to the original and replay receipt atomically.
4. Reject intervening manual edits, stale preview, a second inverse of the same event and cross-target mismatch. Return the same receipt on identical request retry.

## Acceptance criteria

- 42 → mistaken 142 → undo yields 42 after reopening. A later manual 143 blocks the old undo. Neither path changes intention or completion unless selected.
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

- Does the inverse use the affected unit, actual current revision and immutable prior evidence?

## Counterexample searches

- After 142 write 143 and 142 again. Matching values alone cannot authorize undo. Race two requests from independent processes.

## Verification

- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/app ./internal/store","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Demonstrate the counterexample in this card with an isolated fixture. Report the concrete before/after result and reference the test and candidate SHA. Reuse trusted automated output when it demonstrates the case.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record task status and evidence in docs/progress.md
- Update only the allowed documentation for the behavior actually verified.

## Notes

- Milestone: W6. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
