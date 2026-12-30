# Task 0229 - Enforce explicit profiles and owner-controlled write locks

State: doing
Owner: codex-next
Mode: mvp
Lane: migration
Type: migration
Scope: internal,tests,docs
Risk: high
Parallel: false
Depends on: 0228,0212,0227
Tags: opt-in,w6

## Goal

Apply opt-in permissions at the server and support explicit global MCP write pause and per-work agent locks. Start unlocked.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- internal/mcp/server.go
- internal/mcp/http.go
- internal/runtime/runtime.go
- internal/store/api_keys.go
- internal/store/identity.go
- internal/library/watch_links.go

## Files allowed to edit

- internal/store/migrations/0036_write_policy.sql
- internal/mcp/batch_reads_test.go
- internal/mcp/client_profile_test.go
- internal/mcp/change_context_test.go
- internal/app/client_profile_test.go
- internal/mcp/inbox.go
- internal/mcp/downloads.go
- internal/mcp/translations.go
- internal/mcp/reading_position.go
- internal/mcp/relations.go
- internal/mcp/catalog_writes.go
- internal/store/maintenance.go
- internal/store/undo_group.go
- internal/store/undo_links.go
- internal/store/undo.go
- internal/store/undo_catalog.go
- internal/mcp/annotations.go
- internal/app/timeline.go
- internal/domain/values.go
- internal/store/migrations/*_write_policy.sql
- internal/store/migrations_test.go
- tests/migrations/migrations_test.go
- internal/store/write_policy.go
- internal/store/write_policy_test.go
- internal/app/write_policy.go
- internal/app/write_policy_test.go
- internal/store/client_profile.go
- internal/app/client_profile.go
- internal/mcp/server.go
- internal/mcp/http.go
- internal/mcp/policy.go
- internal/mcp/policy_test.go
- internal/runtime/runtime.go
- internal/store/identity.go
- internal/app/export.go
- internal/app/export_test.go
- internal/library/watch_links.go
- internal/mcp/imports.go
- tests/acceptance/client_policy_test.go
- docs/decisions.md
- docs/hermes.md
- internal/store/database.go
- internal/store/change_log.go
- internal/domain/change_context.go
- internal/mcp/changes.go
- internal/mcp/watch_commands.go
- internal/mcp/artwork_changes.go
- internal/cli/client_profile.go
- internal/cli/client_profile_test.go
- internal/app/undo_group.go
- .tasks/0229-enforce-explicit-profiles-and-write-locks.md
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

1. Read the relevant handoff section and completed dependency evidence (0228, 0212, 0227). Reproduce the case below in an isolated fixture before editing implementation.
2. Assign each tool/action an effect and resolved target set. Reader gets reads, editor adds explicitly allowed personal updates, assistant can submit proposals only once supported, full and admin cover all web operations. No automatic model-based branch.
3. Check at dispatch and again inside the actual write boundary or a shared durable fence. Cover stdio and HTTP, bulk, indirect IDs, retries, new targets and external effects. Refuse operations whose affected scope cannot be established under a lock.
4. Keep explicit owner recovery outside a paused write channel. Prevent self-escalation, lock removal by a blocked agent and stale authorization after revocation. Record changes and denials separately, without sensitive payloads.
5. Include a non-skipped test matching the prefix `TestClientPolicy` and verify that its name appears in the output.
6. Allocate exactly one unused next migration number at implementation time. Preserve previous SQL and pin tests. Prove repeated upgrade, rollback on injected failure, reopen and export on a populated fixture.

## Acceptance criteria

- Unlocked full-owner parity stays green. An explicitly locked work cannot change through an indirect edition, batch, provider or watch action. Manual web owner recovery remains possible.
- Cover both the normal path and the edge case in the focused checks. Preserve all unrelated behavior.

## Correctness assumptions

- Follow the actual interfaces at the integrated SHA. Some allowed files are new. If a prerequisite chose a different path, reconcile the task scope with the owner before editing outside it.

## Invariants

- An explicit grant or lock is the only reason for a difference in capabilities. Keep full access as the normal default. Never infer intent or skill from model identity.
- Local synthetic state only. Do not access the live library, send messages, run real external jobs, push or deploy.

## Required evidence

- Integration owner task. Keep review and deployment separate. Record verification against the committed candidate.
- Supply the exact test names, command outcomes, sanitized observed values and remaining limitations. No real credentials, book text or user records.

## Review questions

- Do the rules apply consistently to the resolved targets regardless of model, including claims of being the owner?

## Counterexample searches

- Change the policy between preview and apply and again while a job waits. Exercise both transports with clients that ignore tools/list hints. No effect starts after rejection.

## Verification

- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/store ./internal/app ./internal/mcp ./internal/runtime ./tests/migrations ./internal/cli","evidenceRef":"docs/progress.md"}`
- `{"id":"flows","type":"automated","required":true,"environment":"local","profile":"integration","command":"go test -count=1 -v -run '^TestClientPolicy' ./tests/acceptance","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Demonstrate the counterexample in this card with an isolated fixture. Report the concrete before/after result and reference the test and candidate SHA. Reuse trusted automated output when it demonstrates the case.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record task status and evidence in docs/progress.md
- Update only the allowed documentation for the behavior actually verified.

## Notes

- Reconcile integrated tool inputs, indirect targets, single and grouped undo. Use the existing maintenance lock implementation for a separate process-shared policy fence. Include focused legacy adapter regression checks and pin migration 0036.
- Milestone: W6. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
