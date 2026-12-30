# Task 0243 - Undo tags, notes and ratings using immutable prior evidence

State: review
Owner: codex-next
Mode: mvp
Lane: implementation
Type: feature
Scope: internal,docs
Risk: high
Parallel: false
Depends on: 0200,0208
Tags: history,w6

## Goal

Extend single-change undo to annotations using exact historical rows while preserving newer personal edits.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- internal/store/tags.go
- internal/store/notes.go
- internal/store/ratings.go
- internal/app/notes.go
- internal/mcp/annotations_test.go

## Files allowed to edit

- internal/store/undo_annotations.go
- internal/store/undo_annotations_test.go
- internal/store/undo.go
- internal/store/tags.go
- internal/store/notes.go
- internal/store/ratings.go
- internal/app/undo.go
- internal/app/undo_test.go
- docs/application-contract.md
- .tasks/0243-undo-personal-tags-ratings-and-notes.md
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

1. Read the relevant handoff section and completed dependency evidence (0200, 0208). Reproduce the case below in an isolated fixture before editing implementation.
2. Resolve affected scope and normalized tag. Invert an effective attach/detach only if the assignment is still current. Differentiate a cleared rating from a previous numeric value.
3. Undo an added note by retraction and an edit by a fresh revision referencing the previous text. Restore a retracted note only when a supported correction preserves provenance. Never erase the historical body.
4. Use the 0208 preview, revision guard, replay and linked-event protocol. Reject unavailable evidence with an actionable reason. Test both work and edition scopes.

## Acceptance criteria

- Restoring a rating and prior note reproduces the exact prior values. A newly edited note blocks the old inverse. An unrelated same-named tag on another edition survives.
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

- Can a same-value but newer annotation be unintentionally removed?

## Counterexample searches

- Exercise a detached and reattached tag, a note edited twice, a cleared rating and lost response. Check effective state after reopen.

## Verification

- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/store ./internal/app","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Demonstrate the counterexample in this card with an isolated fixture. Report the concrete before/after result and reference the test and candidate SHA. Reuse trusted automated output when it demonstrates the case.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record task status and evidence in docs/progress.md
- Update only the allowed documentation for the behavior actually verified.

## Notes

- Milestone: W6. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
