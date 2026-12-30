# Task 0202 - Track references, relationships and release binding changes

State: doing
Owner: codex-next
Mode: mvp
Lane: implementation
Type: feature
Scope: internal,docs
Risk: high
Parallel: false
Depends on: 0198
Tags: history,w6,migration

## Goal

Explain why links, origins and imported releases appeared or disappeared while keeping imported evidence immutable.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- internal/store/references.go
- internal/store/relations.go
- internal/store/releases.go
- internal/store/imports.go
- internal/app/imports.go

## Files allowed to edit

- internal/store/references.go
- internal/store/references_test.go
- internal/store/relations.go
- internal/store/relations_test.go
- internal/store/releases.go
- internal/store/releases_test.go
- internal/store/imports.go
- internal/store/imports_test.go
- internal/store/link_changes_test.go
- internal/app/imports.go
- internal/app/import_binding.go
- internal/store/change_log.go
- internal/store/editions.go
- internal/store/link_changes.go
- internal/store/migrations/0028_link_changes.sql
- internal/store/migrations_test.go
- internal/app/export.go
- internal/app/import_changes_test.go
- docs/application-contract.md
- docs/decisions.md
- .tasks/0202-track-relations-references-and-release-bindings.md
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
2. Capture reference addition/retirement, proposal/confirmation/revocation of edges and origins with typed endpoints and prior state. Include both ends in lookups without double counting.
3. Record binding, rebind and revoke with previous and next edition IDs. Summarize actual accepted event IDs in bounded groups. Preserve pending, replay and partial-conflict counts.
4. Mark cross-entity or irreversible effects with explicit reasons and supported correction actions. Keep publication observations separate from personal reading.

## Acceptance criteria

- A rebind can be explained from both editions. Replaying an envelope creates no extra imported changes. An invalid cyclic edge leaves no success row.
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

- Will the UI promise to unpublish external evidence or silently delete another work's edge?

## Counterexample searches

- Mix accepted, pending, conflicting and repeated imports in one batch. Verify stable event counts after replay.

## Verification

- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/store ./internal/app ./internal/mcp ./tests/migrations ./internal/backup","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Demonstrate the counterexample in this card with an isolated fixture. Report the concrete before/after result and reference the test and candidate SHA. Reuse trusted automated output when it demonstrates the case.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record task status and evidence in docs/progress.md

## Notes

- Reconciled before claim at 9947393. Publication writes use editions.go. Schema 27 has only one work target and requires revisions even for unbound imported events. Extend the typed writer and store secondary endpoints plus lifecycle states in migration 0028. Cover export, mixed import outcomes, migrations and archives.
- Milestone: W6. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
