# Task 0211 - Preview and reverse one command as a group

State: doing
Owner: codex-next
Mode: mvp
Lane: implementation
Type: feature
Scope: internal,docs
Risk: high
Parallel: false
Depends on: 0208,0209,0210,0243
Tags: history,w6

## Goal

Allow one deliberate command spanning several local edits to be reviewed and reversed together without guessing which calls belong together.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- internal/store/database.go
- internal/store/identity.go
- internal/app/mutation.go
- internal/app/progress.go

## Files allowed to edit

- internal/store/undo_annotations.go
- internal/store/undo_group.go
- internal/store/undo_group_test.go
- internal/app/undo_group.go
- internal/app/undo_group_test.go
- internal/store/undo.go
- internal/app/undo.go
- docs/application-contract.md
- .tasks/0211-preview-and-reverse-a-change-group.md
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

1. Read the relevant handoff section and completed dependency evidence (0208, 0209, 0210, 0243). Reproduce the case below in an isolated fixture before editing implementation.
2. Introduce a bounded explicit batch of supported typed personal edits with a server group ID, request ID, ordered members and base revisions. Do not infer groups from time or a free-form actor label.
3. Build a dry-run inverse in reverse dependency order. Simulate intermediate revisions for repeated targets. Return affected values and any unsupported member. Require fresh preview identity and explicit confirmation.
4. Use one transaction for all supported local changes. Reject mixed irreversible groups as a whole, offer independent eligible corrections and retain a reason. Recheck locks and write a single linked group with member receipts.

## Acceptance criteria

- Setting progress and rating on one edition can be undone together. A conflict on member two leaves both unchanged. A lost response and retry returns the same group.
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

- Can a partial failure or client-provided label reverse someone else's operation?

## Counterexample searches

- Use two edits of the same field, another client between preview and apply and a remote action in a mixed group. Check effects after restart.

## Verification

- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/store ./internal/app","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Demonstrate the counterexample in this card with an isolated fixture. Report the concrete before/after result and reference the test and candidate SHA. Reuse trusted automated output when it demonstrates the case.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record task status and evidence in docs/progress.md
- Update only the allowed documentation for the behavior actually verified.

## Notes

- Reconciled before claim with 0243. Reuse the rating inverse for repeated members after checking their immutable chain. Keep individual, batch and group confirmation in one guarded application API for 0212.
- Milestone: W6. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
