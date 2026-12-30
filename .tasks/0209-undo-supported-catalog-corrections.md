# Task 0209 - Reverse supported catalog corrections without deleting works

State: review
Owner: codex-next
Mode: mvp
Lane: implementation
Type: feature
Scope: internal,docs
Risk: high
Parallel: false
Depends on: 0201,0208
Tags: history,w6

## Goal

Support archive state, edition metadata and preferred or corrected titles when exact prior identity and invariants can be proven.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- internal/store/works.go
- internal/store/editions.go
- internal/app/mutation.go
- internal/app/addition.go

## Files allowed to edit

- internal/store/undo_catalog.go
- internal/store/undo_catalog_test.go
- internal/store/undo.go
- internal/store/works.go
- internal/store/editions.go
- internal/app/undo.go
- internal/app/undo_test.go
- docs/application-contract.md
- .tasks/0209-undo-supported-catalog-corrections.md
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

1. Read the relevant handoff section and completed dependency evidence (0201, 0208). Reproduce the case below in an isolated fixture before editing implementation.
2. Implement typed inverses using existing title preference, retirement, edition kind, identity and archive validators. Show both titles and scope in the preview.
3. Check all touched object revisions and dependent references. Offer explicitly confirmed archive for a newly created work only if safe. Preserve aliases, notes and linked editions. If an edition has no eligible previous state, report why without removing any associated files.
4. Mark ambiguous duplicates, merged discoveries, provider evidence and unsupported relationships as manual correction with a specific reason. Never purge a row to emulate undo.

## Acceptance criteria

- Archive → undo shows the same work with its previous edition and tags. Restoring title preference leaves an unrelated alias intact. Partial application is impossible.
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

- Could restoring an old identity violate a newer title, reference or duplicate decision?

## Counterexample searches

- Change the preferred title or attach a new reference after preview. Confirm the stale operation and verify no state changed.

## Verification

- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/store ./internal/app","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Demonstrate the counterexample in this card with an isolated fixture. Report the concrete before/after result and reference the test and candidate SHA. Reuse trusted automated output when it demonstrates the case.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record task status and evidence in docs/progress.md
- Update only the allowed documentation for the behavior actually verified.

## Notes

- Milestone: W6. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
