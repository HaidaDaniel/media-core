# Task 0204 - Track inbox imports, acquisition and translation changes

State: review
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

Correlate the user's local content commands with their eventual results, including jobs scheduled by automation.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- internal/library/store.go
- internal/library/inbox.go
- internal/library/downloads_request.go
- internal/library/translations.go
- internal/app/library_import.go
- internal/app/library_api.go

## Files allowed to edit

- internal/library/store.go
- internal/library/inbox.go
- internal/library/import_external.go
- internal/library/acquisition.go
- internal/library/acquisition_dispatch.go
- internal/library/downloads.go
- internal/library/downloads_request.go
- internal/library/job_staging.go
- internal/library/translations.go
- internal/library/content_changes.go
- internal/library/content_changes_test.go
- internal/app/library_api.go
- internal/app/library_import.go
- internal/app/library_api_downloads.go
- internal/library/downloads_plan.go
- internal/library/acquisition_helpers.go
- internal/library/inbox_confirmation.go
- internal/library/acquisition_recovery.go
- internal/library/acquisition_snapshot.go
- internal/store/change_log.go
- internal/store/migrations/0031_content_changes.sql
- internal/store/migrations_test.go
- internal/app/export.go
- internal/library/publication.go
- internal/library/watch_links.go
- internal/library/acquisition_remainder.go
- internal/library/watch_links_replay.go
- docs/decisions.md
- docs/application-contract.md
- .tasks/0204-track-content-and-acquisition-state.md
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
2. Identify canonical commits for source binding, revision publication, named import, download requests, policy change, job outcome and translation version transitions. Use the shared writer on the same SQL connection.
3. Capture stable IDs, bounded counts, language, revision and stage. Group one import without recording every chapter body. Distinguish queued work from completed writes and partial external effects.
4. Use fake storage and interrupted publication fixtures. Report non-reversible file and external actions with a reason. Never relabel an approved draft as published.

## Acceptance criteria

- Following a queued job shows its actual result and actor. A duplicate job, repeated source revision or rejected inbox item adds no fake completion.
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

- Can a staged blob or queued job be mistaken for an available chapter?

## Counterexample searches

- Simulate a job that persists a request then fails. Retry with the same key and compare the number of jobs, files and outcomes.

## Verification

- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/library ./internal/app ./internal/store ./tests/migrations ./internal/backup ./internal/acquisition ./internal/httpapi","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Demonstrate the counterexample in this card with an isolated fixture. Report the concrete before/after result and reference the test and candidate SHA. Reuse trusted automated output when it demonstrates the case.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record task status and evidence in docs/progress.md

## Notes

- Scope reconciled by integration owner codex-next before claim. Include 0198 writer, typed migration and export, 0138 chapter selection, policy disable on disconnect and shared acquisition queue. Keep all original checks and expand migration and adapter coverage.
- Milestone: W6. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
