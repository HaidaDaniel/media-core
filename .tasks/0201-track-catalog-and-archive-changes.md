# Task 0201 - Track catalog creation, titles, metadata and archive changes

State: todo
Owner: none
Mode: mvp
Lane: implementation
Type: feature
Scope: internal
Risk: high
Parallel: false
Depends on: 0198
Tags: history,w6

## Goal

Close the demonstrated archive gap and retain the precise facts needed to reverse supported catalog edits.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- internal/store/works.go
- internal/store/editions.go
- internal/store/identity.go
- internal/app/addition.go
- internal/app/mutation.go

## Files allowed to edit

- internal/store/works.go
- internal/store/works_test.go
- internal/store/editions.go
- internal/store/editions_test.go
- internal/store/identity.go
- internal/app/addition.go
- internal/app/mutation.go
- internal/store/catalog_changes_test.go
- internal/app/catalog_changes_test.go
- .tasks/0201-track-catalog-and-archive-changes.md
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

1. Read the relevant handoff section and completed dependency evidence (0198). Reproduce the case below in an isolated fixture before editing implementation.
2. Trace all creation paths, including combined addition and edition creation. Group one user command. Keep a duplicate resolution or existing identity match free of phantom creation events.
3. Record title IDs, retired/active flags, preferred selection, kind, language and archive state before and after each executed action. Redact external identities as required by the contract.
4. Exercise correction, archive and unarchive by MCP and by the shared app on separate disposable stores, including an initially title-only work.

## Acceptance criteria

- Two archive transitions have distinct searchable events even though the pre-existing activity projection omits them. Creation is never undone by hard deletion.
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

- Does a combined add emit duplicated parent actions or discard the exact previous title choice?

## Counterexample searches

- Attempt a stale title retirement after making a different title preferred, then replay creation. Check revisions and event count.

## Verification

- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/store ./internal/app ./internal/mcp","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Demonstrate the counterexample in this card with an isolated fixture. Report the concrete before/after result and reference the test and candidate SHA. Reuse trusted automated output when it demonstrates the case.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record task status and evidence in docs/progress.md

## Notes

- Milestone: W6. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
