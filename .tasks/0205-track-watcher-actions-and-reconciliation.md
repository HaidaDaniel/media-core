# Task 0205 - Track Watcher commands and uncertain remote results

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

Capture watch intent, observed response and recovery status without a transaction spanning the external call.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- internal/app/watch.go
- internal/app/watch_control.go
- internal/library/watch_links.go
- internal/httpapi/watch.go
- internal/library/watch_links_replay.go

## Files allowed to edit

- internal/app/watch.go
- internal/app/watch_control.go
- internal/library/watch_links.go
- internal/library/watch_links_replay.go
- internal/library/watch_changes_test.go
- internal/app/watch_changes_test.go
- internal/httpapi/watch.go
- internal/library/watch_changes.go
- internal/httpapi/watch_mcp_test.go
- internal/httpapi/watch_changes_test.go
- internal/app/imports_watch.go
- internal/app/export.go
- internal/store/change_log.go
- internal/store/migrations/0032_watch_changes.sql
- internal/store/migrations_test.go
- docs/decisions.md
- docs/application-contract.md
- .tasks/0205-track-watcher-actions-and-reconciliation.md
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
2. Inspect the durable watch link and replay ledger. Correlate confirm, interval, pause, resume, explicit scan, disconnect and reconnect with the exact source and local edition. Preserve existing idempotency and revision rules.
3. Write local intent with the initiating change and label uncertain remote outcomes separately. Reuse reconciliation to record observed completion once. Do not repeat a remote effect on an uncertain timeout.
4. Distinguish a new remote mutation from a history refresh or passive scan. Expose a supported corrective action only when already offered by the watch contract.

## Acceptance criteria

- After a lost reply and restart there is one operation group with pending or reconciled state and no invented success. Status reads add no edits.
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

- Can an operator distinguish local intent, external success and the last observed snapshot?

## Counterexample searches

- Fake a committed remote pause with a dropped response followed by a delayed observation. Verify no cross-source reassignment and no extra command.

## Verification

- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/library ./internal/app ./internal/httpapi ./internal/store ./tests/migrations ./internal/backup ./internal/watcher","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Demonstrate the counterexample in this card with an isolated fixture. Report the concrete before/after result and reference the test and candidate SHA. Reuse trusted automated output when it demonstrates the case.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record task status and evidence in docs/progress.md

## Notes

- Scope matched by codex-next before claim to the integrated replay worker, transactional writer, export and the browser MCP fixture. Include storage, migration and provider checks.
- Milestone: W6. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
