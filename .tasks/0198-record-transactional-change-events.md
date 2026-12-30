# Task 0198 - Append durable history in the same SQLite transaction

State: review
Owner: codex-next
Mode: mvp
Lane: migration
Type: migration
Scope: internal,tests,docs
Risk: high
Parallel: false
Depends on: 0197
Tags: history,w6

## Goal

Implement the minimal shared event writer and stable sequence for the timeline while retaining existing mutation_journal replay semantics.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- internal/store/identity.go
- internal/store/database.go
- internal/store/migrations.go
- internal/store/migrations/0004_identity.sql
- internal/app/export.go
- internal/store/activity.go

## Files allowed to edit

- internal/store/migrations/*_change_log.sql
- internal/store/migrations_test.go
- tests/migrations/migrations_test.go
- internal/domain/change_context.go
- internal/store/change_log.go
- internal/store/change_log_test.go
- internal/store/identity.go
- internal/store/database.go
- internal/app/export.go
- internal/app/export_test.go
- docs/decisions.md
- docs/application-contract.md
- internal/backup/content_references.go
- internal/backup/content_test.go
- .tasks/0198-record-transactional-change-events.md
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

1. Read the relevant handoff section and completed dependency evidence (0197). Reproduce the case below in an isolated fixture before editing implementation.
2. Compare the existing transaction types in store and library. Add the next unused migration with sequence, unique operation part, UTC time, channel/actor, group, operation, targets, revisions, bounded versioned before/after or immutable row references, outcome, undo eligibility and link to the reversed event.
3. Make append accept an existing transaction or pinned SQL executor. No secondary connection or asynchronous success write. Add indexes for work, group and descending sequence. Include schema checks, readable export and old data behavior.
4. Prove rollback via a forced append error, commit then replay, and reopen. Record the decision in decisions.md. Use a typed allowlist of fields. Unavailable prior data stays explicitly unknown.
5. Verify the archive coverage checks against the new schema. Keep private credentials and technical diagnostics out of history and public export.
6. Allocate exactly one unused next migration number at implementation time. Preserve previous SQL and pin tests. Prove repeated upgrade, rollback on injected failure, reopen and export on a populated fixture.

## Acceptance criteria

- A domain update and its history succeed together or roll back together. An identical retry creates no second event. Upgrade and reopen a populated database twice. Existing activity and journal still work.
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

- Can the caller commit durable state with a missing event or serialize a credential, book body or raw tool payload?

## Counterexample searches

- Inject failure after modifying the row. Compare domain row, event count and replay record before and after. Use equal timestamps and concurrent commits.

## Verification

- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/store ./internal/app ./tests/migrations ./internal/backup","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Demonstrate the counterexample in this card with an isolated fixture. Report the concrete before/after result and reference the test and candidate SHA. Reuse trusted automated output when it demonstrates the case.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record task status and evidence in docs/progress.md
- Update only the allowed documentation for the behavior actually verified.

## Notes

- Milestone: W6. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
